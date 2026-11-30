# Server Inventory and Migration Manager: Linux guest fix-up (AGENTS rule 105).
#
# Prepares a Linux machine for Hyper-V and fixes it up after the move, for
# the RHEL family (RHEL, CentOS, Rocky, AlmaLinux, Oracle Linux, Fedora), the
# Debian family (Debian, Ubuntu) and SUSE (SLES, openSUSE). The console puts
# the settings in front of this text as shell variables and runs it as root
# over SSH; nothing is installed and the script removes itself afterwards.
#
# Modes (SIMM_MODE):
#   check    reads only and reports what a fix-up would change.
#   prepare  on the source before the cutover (still on VMware): adds the
#            Hyper-V drivers to every kernel's initramfs, names each network
#            adapter by its MAC address so it keeps its name (and the settings
#            bound to that name) on Hyper-V, and turns disk device names in
#            fstab and the boot loader into UUIDs. VMware Tools stay.
#   fixup    on the new VM after the cutover (refused on VMware): the same,
#            plus the recorded static IP settings where no configuration
#            holds them, removal of VMware Tools and the Hyper-V daemons;
#            restarts once when an adapter name changes at boot.
#   offline  on a Linux helper computer with the moved disk attached
#            (SIMM_DISK): mounts it, runs the fix-up inside it with chroot
#            and unmounts it again. Nothing is installed from the network.
#   undo     puts back every file the newest fix-up saved and removes the
#            files it created, then rebuilds the initramfs and boot loader.
#            Removed packages are not installed again.
#
# Every file is copied to /var/lib/simm-fixup/<time>/files before it is
# changed. Each step prints one line: SIMM-STEP<tab>step<tab>status<tab>text
# with status done, skipped, note, warning or failed.

set -u
umask 022
R="${SIMM_TEST_ROOT:-}"
PATH="/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
if [ -n "${SIMM_TEST_PATH:-}" ]; then PATH="$SIMM_TEST_PATH:$PATH"; fi
export PATH LC_ALL=C
SIMM_MODE="${SIMM_MODE:-check}"
SIMM_STAMP="${SIMM_STAMP:-$(date -u +%Y%m%d-%H%M%S)}"
SIMM_REMOVE_TOOLS="${SIMM_REMOVE_TOOLS:-1}"
SIMM_INSTALL_DAEMONS="${SIMM_INSTALL_DAEMONS:-1}"
SIMM_RESTART="${SIMM_RESTART:-1}"
SIMM_NICS="${SIMM_NICS:-}"
SIMM_DISK="${SIMM_DISK:-}"
SIMM_MOUNTS="${SIMM_MOUNTS:-}"
SIMM_INNER="${SIMM_INNER:-0}"
BOOT_MODULES="hv_vmbus hv_storvsc hv_netvsc hv_utils"
RULES=/etc/udev/rules.d/70-simm-net-names.rules
DRACUT_CONF=/etc/dracut.conf.d/90-simm-hyperv.conf
BACKUP_ROOT=/var/lib/simm-fixup
BACKUP="$BACKUP_ROOT/$SIMM_STAMP"
RESTART=0
TAB=$(printf '\t')

step() { printf 'SIMM-STEP\t%s\t%s\t%s\n' "$1" "$2" "$(printf '%s' "$3" | tr '\t\n' '  ')"; }
say() { printf 'SIMM-LOG\t%s\n' "$(printf '%s' "$*" | tr '\t\n' '  ')"; }
have() { command -v "$1" >/dev/null 2>&1; }
lower() { printf '%s' "$1" | tr 'A-Z' 'a-z'; }
short() { printf '%s' "$1" | tr '\n' ' ' | cut -c1-300; }

# --- backups ---------------------------------------------------------------

backup_start() {
	mkdir -p "$R$BACKUP/files" && chmod 700 "$R$BACKUP_ROOT" "$R$BACKUP" && : >>"$R$BACKUP/manifest"
}
in_manifest() { grep -qxF "$1" "$R$BACKUP/manifest" 2>/dev/null; }
save_file() {
	f="$1"
	[ "$SIMM_MODE" = undo ] && return 0
	if in_manifest "saved $f" || in_manifest "created $f"; then return 0; fi
	if [ -e "$R$f" ]; then
		mkdir -p "$R$BACKUP/files$(dirname "$f")" && cp -p "$R$f" "$R$BACKUP/files$f" || return 1
		echo "saved $f" >>"$R$BACKUP/manifest"
	else
		echo "created $f" >>"$R$BACKUP/manifest"
	fi
}
# write_file path mode < content
write_file() {
	save_file "$1" || return 1
	mkdir -p "$R$(dirname "$1")" && cat >"$R$1.simm-new" && chmod "$2" "$R$1.simm-new" && mv -f "$R$1.simm-new" "$R$1"
}

# --- what is this machine --------------------------------------------------

osval() { sed -n "s/^$1=//p" "$R/etc/os-release" 2>/dev/null | head -n 1 | tr -d "\"'"; }

detect() {
	OS_ID=$(lower "$(osval ID)")
	OS_LIKE=$(lower "$(osval ID_LIKE)")
	OS_NAME=$(osval PRETTY_NAME)
	FAMILY=""
	case "$OS_ID" in
	rhel | centos | rocky | almalinux | ol | fedora | cloudlinux | eurolinux | circle) FAMILY=rhel ;;
	sles | sled | sle* | opensuse*) FAMILY=suse ;;
	debian | ubuntu | linuxmint | raspbian) FAMILY=debian ;;
	esac
	if [ -z "$FAMILY" ]; then
		case " $OS_LIKE " in
		*" suse "* | *opensuse*) FAMILY=suse ;;
		*" rhel "* | *" fedora "* | *" centos "*) FAMILY=rhel ;;
		*" debian "* | *" ubuntu "*) FAMILY=debian ;;
		esac
	fi
	PLATFORM=unknown
	if [ "$SIMM_INNER" = 1 ]; then
		PLATFORM=offline
	else
		virt=""
		if have systemd-detect-virt; then virt=$(systemd-detect-virt 2>/dev/null); fi
		vendor=$(cat "$R/sys/class/dmi/id/sys_vendor" 2>/dev/null)
		product=$(cat "$R/sys/class/dmi/id/product_name" 2>/dev/null)
		case "$virt" in
		vmware) PLATFORM=vmware ;;
		microsoft) PLATFORM=hyperv ;;
		kvm | qemu) PLATFORM=kvm ;;
		none) PLATFORM=physical ;;
		*)
			case "$vendor" in
			*VMware*) PLATFORM=vmware ;;
			*Microsoft*) PLATFORM=hyperv ;;
			*QEMU*) PLATFORM=kvm ;;
			esac ;;
		esac
		if [ "$PLATFORM" = hyperv ] && [ -n "$product" ] && [ "$product" != "Virtual Machine" ]; then PLATFORM=unknown; fi
	fi
}

kernels() {
	for d in "$R"/lib/modules/*; do
		[ -d "$d/kernel" ] || continue
		k=$(basename "$d")
		if [ -e "$R/boot/vmlinuz-$k" ] || [ -e "$d/vmlinuz" ]; then echo "$k"; fi
	done
}

# module_state kernel module: prints module, builtin or missing.
module_state() {
	if grep -q "/$2\.ko" "$R/lib/modules/$1/modules.builtin" 2>/dev/null; then echo builtin; return; fi
	if find "$R/lib/modules/$1" -name "$2.ko*" 2>/dev/null | grep -q .; then echo module; return; fi
	echo missing
}

initramfs_of() {
	case "$FAMILY" in
	debian) echo "/boot/initrd.img-$1" ;;
	suse) echo "/boot/initrd-$1" ;;
	*) echo "/boot/initramfs-$1.img" ;;
	esac
}

# initramfs_has kernel module: 0 when the module is in the kernel's image
# (or built in), 1 when not, 2 when the image cannot be listed.
initramfs_has() {
	[ "$(module_state "$1" "$2")" = builtin ] && return 0
	img=$(initramfs_of "$1")
	[ -e "$R$img" ] || return 1
	if have lsinitrd; then list=$(lsinitrd "$R$img" 2>/dev/null)
	elif have lsinitramfs; then list=$(lsinitramfs "$R$img" 2>/dev/null)
	else return 2; fi
	printf '%s\n' "$list" | grep -q "/$2\.ko" && return 0
	return 1
}

# --- network adapters ------------------------------------------------------

macre='^[0-9a-f][0-9a-f]:[0-9a-f][0-9a-f]:[0-9a-f][0-9a-f]:[0-9a-f][0-9a-f]:[0-9a-f][0-9a-f]:[0-9a-f][0-9a-f]$'
namere='^[A-Za-z0-9_.-]\{1,15\}$'

live_name_for_mac() {
	[ "$SIMM_INNER" = 1 ] && return 0
	for d in "$R"/sys/class/net/*; do
		[ -e "$d/address" ] || continue
		[ "$(lower "$(cat "$d/address" 2>/dev/null)")" = "$1" ] && { basename "$d"; return 0; }
	done
}

rule_name_for_mac() {
	[ -e "$R$RULES" ] || return 0
	sed -n "s/.*ATTR{address}==\"$1\".*NAME=\"\([^\"]*\)\".*/\1/p" "$R$RULES" | head -n 1
}

NET_DIRS="/etc/NetworkManager/system-connections /etc/sysconfig/network-scripts /etc/sysconfig/network /etc/netplan /etc/network"

# config_with text: the first network configuration file that holds text.
config_with() {
	for d in $NET_DIRS; do
		[ -d "$R$d" ] || continue
		f=$(grep -rlsF -- "$1" "$R$d" 2>/dev/null | grep -v '\.simm-' | head -n 1)
		[ -n "$f" ] && { printf '%s' "${f#$R}"; return 0; }
	done
	[ -f "$R/etc/network/interfaces" ] && grep -qsF -- "$1" "$R/etc/network/interfaces" && printf '%s' /etc/network/interfaces
	return 0
}

# config_name file address: the adapter name that configuration file gives
# the address to.
config_name() {
	f="$R$1"
	case "$1" in
	/etc/sysconfig/network-scripts/ifcfg-* | /etc/sysconfig/network/ifcfg-*)
		n=$(sed -n 's/^DEVICE=["'"'"']*\([^"'"'"']*\).*/\1/p' "$f" | head -n 1)
		[ -n "$n" ] || n=${1##*/ifcfg-}
		printf '%s' "$n" ;;
	/etc/NetworkManager/system-connections/*)
		sed -n 's/^interface-name=//p' "$f" | head -n 1 ;;
	/etc/netplan/*)
		awk -v a="$2" '
			/^[ \t]*#/ { next }
			match($0, /^[ ]+[A-Za-z0-9_.@-]+:[ ]*$/) { k=$0; sub(/^[ ]+/,"",k); sub(/:.*/,"",k)
				if (k !~ /^(ethernets|bonds|vlans|bridges|addresses|nameservers|routes|match|dhcp4-overrides|dhcp6-overrides|parameters|search|interfaces)$/) last=k }
			index($0, a) { print last; exit }' "$f" ;;
	/etc/network/interfaces*)
		awk -v a="$2" '$1=="iface" { n=$2 } index($0, a) && n!="" { print n; exit }' "$f" ;;
	esac
}

# only_config_name: the one adapter name the network configuration files
# name, when they name exactly one.
only_config_name() {
	{
		for f in "$R"/etc/sysconfig/network-scripts/ifcfg-* "$R"/etc/sysconfig/network/ifcfg-*; do
			[ -f "$f" ] || continue
			n=$(sed -n 's/^DEVICE=["'"'"']*\([^"'"'"']*\).*/\1/p' "$f" | head -n 1)
			[ -n "$n" ] || n=${f##*/ifcfg-}
			echo "$n"
		done
		for f in "$R"/etc/NetworkManager/system-connections/*; do
			[ -f "$f" ] && sed -n 's/^interface-name=//p' "$f"
		done
		for f in "$R"/etc/netplan/*.yaml; do
			[ -f "$f" ] && awk '/^[ \t]*#/ { next } /^  ethernets:/ { e=1; next } /^  [A-Za-z]/ { e=0 } e && match($0, /^    [A-Za-z0-9_.@-]+:[ ]*$/) { k=$0; sub(/^ +/,"",k); sub(/:.*/,"",k); print k }' "$f"
		done
		for f in "$R"/etc/network/interfaces "$R"/etc/network/interfaces.d/*; do
			[ -f "$f" ] && awk '$1=="iface" { print $2 }' "$f"
		done
	} 2>/dev/null | grep -v -e '^lo$' -e '^$' -e '^simm-' | sort -u | {
		read -r one || exit 0
		read -r two && exit 0
		printf '%s' "$one"
	}
}

# NIC lines: oldmac|newmac|addr/prefix,addr/prefix|gateway|dns,dns|suffix
nic_field() { printf '%s' "$1" | cut -d'|' -f"$2"; }

adapter_names() {
	[ -n "$SIMM_NICS" ] || { step "Adapter names" skipped "No network adapters were recorded for this VM."; return; }
	lines=""
	changed=0
	report=""
	problem=""
	while IFS= read -r nic <&3; do
		[ -n "$nic" ] || continue
		old=$(lower "$(nic_field "$nic" 1)")
		new=$(lower "$(nic_field "$nic" 2)")
		addrs=$(nic_field "$nic" 3)
		first=${addrs%%,*}
		first=${first%%/*}
		name=$(rule_name_for_mac "$old")
		[ -n "$name" ] || { [ -n "$new" ] && name=$(rule_name_for_mac "$new"); }
		if [ -z "$name" ] && [ "$SIMM_MODE" = prepare ]; then name=$(live_name_for_mac "$old"); fi
		if [ -z "$name" ] && [ -n "$first" ]; then
			file=$(config_with "$first")
			[ -n "$file" ] && name=$(config_name "$file" "$first")
		fi
		if [ -z "$name" ] && [ "$(printf '%s\n' "$SIMM_NICS" | grep -c .)" = 1 ]; then name=$(only_config_name); fi
		if [ -z "$name" ] || ! printf '%s' "$name" | grep -q "$namere" || [ "$name" = lo ]; then
			problem="$problem No adapter name was found for MAC $old;"
			continue
		fi
		for mac in $old $new; do
			printf '%s' "$mac" | grep -q "$macre" || continue
			case "$lines" in *"\"$mac\""*) continue ;; esac
			lines="${lines}SUBSYSTEM==\"net\", ACTION==\"add\", ATTR{address}==\"$mac\", ATTR{type}==\"1\", NAME=\"$name\"
"
			now=$(live_name_for_mac "$mac")
			if [ -n "$now" ] && [ "$now" != "$name" ]; then changed=1; report="$report $now becomes $name at the restart;"; fi
		done
		report="$report $old keeps the name $name;"
	done 3<<EOF
$SIMM_NICS
EOF
	if [ -z "$lines" ]; then
		step "Adapter names" warning "${problem# } Settings bound to an adapter name may not apply on Hyper-V."
		return
	fi
	content="# Written by Server Inventory and Migration Manager: each adapter keeps its
# name by MAC address after the move, so its settings still apply.
$lines"
	if [ -e "$R$RULES" ] && [ "$(cat "$R$RULES")" = "$(printf '%s' "$content")" ]; then
		[ "$changed" = 1 ] && [ "$SIMM_MODE" = fixup ] && RESTART=1
		step "Adapter names" done "Already named by MAC address:$report"
		return
	fi
	if [ "$SIMM_MODE" = check ]; then
		step "Adapter names" note "Would name the adapters by MAC address:$report"
		return
	fi
	if printf '%s' "$content" | write_file "$RULES" 0644; then
		[ "$changed" = 1 ] && RESTART=1
		status=done
		[ -n "$problem" ] && status=warning
		step "Adapter names" "$status" "Named by MAC address in $RULES:$report$problem"
	else
		step "Adapter names" failed "$RULES could not be written."
	fi
}

# --- IP settings -----------------------------------------------------------

stack() {
	if [ -d "$R/etc/netplan" ] && { have netplan || [ -n "$R" ]; } && ls "$R"/etc/netplan/*.yaml >/dev/null 2>&1; then echo netplan; return; fi
	if [ -d "$R/etc/NetworkManager" ] && { have nmcli || [ -n "$R" ]; } && { [ -e "$R/etc/systemd/system/multi-user.target.wants/NetworkManager.service" ] || [ "$FAMILY" = rhel ]; }; then echo nm; return; fi
	case "$FAMILY" in
	rhel) echo ifcfg ;;
	suse) echo wicked ;;
	*) if [ -d "$R/etc/netplan" ]; then echo netplan; else echo ifupdown; fi ;;
	esac
}

ip_settings() {
	[ -n "$SIMM_NICS" ] || { step "IP settings" skipped "No static IP settings were recorded for this VM."; return; }
	result=done
	report=""
	while IFS= read -r nic <&3; do
		[ -n "$nic" ] || continue
		old=$(lower "$(nic_field "$nic" 1)")
		new=$(lower "$(nic_field "$nic" 2)")
		addrs=$(nic_field "$nic" 3)
		gw=$(nic_field "$nic" 4)
		dns=$(nic_field "$nic" 5)
		suffix=$(nic_field "$nic" 6)
		[ -n "$addrs" ] || continue
		first=${addrs%%,*}
		first=${first%%/*}
		file=$(config_with "$first")
		if [ -n "$file" ]; then
			report="$report $first is set in $file;"
			continue
		fi
		if [ "$SIMM_MODE" = check ] || [ "$SIMM_MODE" = prepare ]; then
			report="$report $first is in no configuration file here (set by hand or by another tool?); the fix-up after the cutover writes one;"
			[ "$result" = done ] && result=note
			continue
		fi
		mac=$old
		[ -n "$new" ] && mac=$new
		name=$(rule_name_for_mac "$mac")
		[ -n "$name" ] || name=$(live_name_for_mac "$mac")
		kind=$(stack)
		if write_config "$kind" "$mac" "$name" "$addrs" "$gw" "$dns" "$suffix"; then
			report="$report $first written to $WROTE ($kind), used from the restart;"
			RESTART=1
		else
			report="$report $first could not be written: $WROTE;"
			result=failed
		fi
	done 3<<EOF
$SIMM_NICS
EOF
	[ -n "$report" ] || { step "IP settings" skipped "No static IP settings were recorded for this VM."; return; }
	step "IP settings" "$result" "${report# }"
}

mask_of() {
	p=$1; m=""; i=0
	while [ $i -lt 4 ]; do
		if [ "$p" -ge 8 ]; then o=255; p=$((p - 8)); else o=$((256 - (1 << (8 - p)))); [ "$p" = 0 ] && o=0; p=0; fi
		m="$m${m:+.}$o"; i=$((i + 1))
	done
	printf '%s' "$m"
}

# write_config stack mac name addrs gateway dns suffix; sets WROTE.
write_config() {
	kind=$1 mac=$2 name=$3 addrs=$4 gw=$5 dns=$6 suffix=$7
	safe=${name:-$(printf '%s' "$mac" | tr -d ':')}
	case "$kind" in
	nm)
		WROTE=/etc/NetworkManager/system-connections/simm-$safe.nmconnection
		{
			echo "[connection]"; echo "id=simm-$safe"; echo "type=ethernet"
			[ -n "$name" ] && echo "interface-name=$name"
			echo "[ethernet]"; echo "mac-address=$(printf '%s' "$mac" | tr 'a-f' 'A-F')"
			echo "[ipv4]"; echo "method=manual"
			i=1
			for a in $(printf '%s' "$addrs" | tr ',' ' '); do
				if [ $i = 1 ] && [ -n "$gw" ]; then echo "address$i=$a,$gw"; else echo "address$i=$a"; fi
				i=$((i + 1))
			done
			[ -n "$dns" ] && echo "dns=$(printf '%s' "$dns" | tr ',' ';');"
			[ -n "$suffix" ] && echo "dns-search=$suffix;"
			echo "[ipv6]"; echo "method=auto"
		} | write_file "$WROTE" 0600 ;;
	netplan)
		WROTE=/etc/netplan/90-simm-$safe.yaml
		{
			echo "network:"; echo "  version: 2"; echo "  ethernets:"; echo "    simm-$safe:"
			echo "      match:"; echo "        macaddress: \"$mac\""
			[ -n "$name" ] && echo "      set-name: \"$name\""
			echo "      dhcp4: false"; echo "      addresses:"
			for a in $(printf '%s' "$addrs" | tr ',' ' '); do echo "        - \"$a\""; done
			if [ -n "$gw" ]; then echo "      routes:"; echo "        - to: \"0.0.0.0/0\""; echo "          via: \"$gw\""; fi
			if [ -n "$dns$suffix" ]; then
				echo "      nameservers:"
				[ -n "$dns" ] && { echo "        addresses:"; for d in $(printf '%s' "$dns" | tr ',' ' '); do echo "          - \"$d\""; done; }
				[ -n "$suffix" ] && { echo "        search:"; echo "          - \"$suffix\""; }
			fi
		} | write_file "$WROTE" 0600 ;;
	ifcfg | wicked)
		dir=/etc/sysconfig/network-scripts
		[ "$kind" = wicked ] && dir=/etc/sysconfig/network
		WROTE=$dir/ifcfg-$safe
		{
			echo "# Written by Server Inventory and Migration Manager"
			[ -n "$name" ] && echo "DEVICE=$name"
			echo "HWADDR=$mac"; echo "TYPE=Ethernet"; echo "ONBOOT=yes"; echo "STARTMODE=auto"
			if [ "$kind" = wicked ]; then echo "BOOTPROTO=static"; else echo "BOOTPROTO=none"; fi
			i=0
			for a in $(printf '%s' "$addrs" | tr ',' ' '); do
				if [ "$kind" = wicked ]; then
					[ $i = 0 ] && echo "IPADDR=$a" || echo "IPADDR_$i=$a"
				else
					s=""; [ $i -gt 0 ] && s=$i
					echo "IPADDR$s=${a%/*}"; echo "PREFIX$s=${a#*/}"
				fi
				i=$((i + 1))
			done
			if [ "$kind" = ifcfg ]; then
				[ -n "$gw" ] && echo "GATEWAY=$gw"
				i=1
				for d in $(printf '%s' "$dns" | tr ',' ' '); do echo "DNS$i=$d"; i=$((i + 1)); done
				[ -n "$suffix" ] && echo "DOMAIN=$suffix"
			fi
		} | write_file "$WROTE" 0644 || return 1
		if [ "$kind" = wicked ] && [ -n "$gw" ] && [ -n "$name" ]; then
			printf 'default %s - %s\n' "$gw" "$name" | write_file "$dir/ifroute-$name" 0644 || return 1
		fi
		if [ "$kind" = wicked ] && [ -n "$dns" ] && [ -f "$R$dir/config" ] && grep -q '^NETCONFIG_DNS_STATIC_SERVERS=""' "$R$dir/config"; then
			save_file "$dir/config" && sed -i "s/^NETCONFIG_DNS_STATIC_SERVERS=\"\"/NETCONFIG_DNS_STATIC_SERVERS=\"$(printf '%s' "$dns" | tr ',' ' ')\"/" "$R$dir/config"
		fi ;;
	*)
		if [ -z "$name" ]; then WROTE="no adapter name is known for $mac"; return 1; fi
		WROTE=/etc/network/interfaces.d/simm-$name
		if ! grep -qs '^source.*interfaces\.d' "$R/etc/network/interfaces"; then WROTE="/etc/network/interfaces does not read interfaces.d"; return 1; fi
		{
			echo "# Written by Server Inventory and Migration Manager"
			echo "auto $name"; echo "iface $name inet static"
			set -- $(printf '%s' "$addrs" | tr ',' ' ')
			echo "    address ${1%/*}"; echo "    netmask $(mask_of "${1#*/}")"
			[ -n "$gw" ] && echo "    gateway $gw"
			[ -n "$dns" ] && echo "    dns-nameservers $(printf '%s' "$dns" | tr ',' ' ')"
			[ -n "$suffix" ] && echo "    dns-search $suffix"
		} | write_file "$WROTE" 0644 ;;
	esac
}

# --- disk names ------------------------------------------------------------

devre='^/dev/(sd|vd|xvd|hd)[a-z]{1,2}[0-9]*$|^/dev/disk/by-(id|path)/'

# mapped_uuid mountpoint: the UUID the offline helper saw at that mount point.
mapped_uuid() {
	printf '%s\n' "$SIMM_MOUNTS" | awk -F'|' -v m="$1" '$1==m { print $2; exit }'
}

# uuid_for device [mountpoint]: the file system or swap UUID of a device
# named by kernel name or by-id/by-path link, empty when unknown.
uuid_for() {
	if [ "$SIMM_INNER" = 1 ]; then
		[ -n "${2:-}" ] && mapped_uuid "$2"
		return 0
	fi
	dev=$1
	if [ -e "$R$dev" ] && have blkid; then
		u=$(blkid -s UUID -o value "$R$dev" 2>/dev/null)
		[ -n "$u" ] && { printf '%s' "$u"; return 0; }
	fi
	if [ -n "${2:-}" ] && [ "$2" != none ] && [ "$2" != swap ] && have findmnt; then
		src=$(findmnt -n -o SOURCE --target "$R$2" 2>/dev/null | head -n 1)
		if [ -n "$src" ] && have blkid; then blkid -s UUID -o value "$src" 2>/dev/null; fi
	fi
}

disk_names() {
	fstab="$R/etc/fstab"
	[ -f "$fstab" ] || { step "Disk names" skipped "There is no /etc/fstab."; return; }
	map=""
	missing=""
	n=0
	while IFS= read -r line || [ -n "$line" ]; do
		n=$((n + 1))
		case "$line" in "" | \#*) continue ;; esac
		set -f
		set -- $line
		set +f
		[ $# -ge 2 ] || continue
		printf '%s' "$1" | grep -Eq "$devre" || continue
		mp=$2
		[ "${3:-}" = swap ] && mp=swap
		u=$(uuid_for "$1" "$mp")
		if [ -n "$u" ]; then map="$map$n|$1|$u
"; else missing="$missing $1 ($2);"; fi
	done <"$fstab"
	if [ -z "$map" ]; then
		if [ -n "$missing" ]; then step "Disk names" warning "No UUID was found for:$missing they may not be found on Hyper-V."
		else step "Disk names" done "/etc/fstab names its file systems by UUID, label or LVM name, which stay the same on Hyper-V."; fi
		return
	fi
	if [ "$SIMM_MODE" = check ]; then
		step "Disk names" note "Would name these by UUID in /etc/fstab: $(printf '%s' "$map" | cut -d'|' -f2 | tr '\n' ' ')"
		return
	fi
	save_file /etc/fstab || { step "Disk names" failed "/etc/fstab could not be saved first."; return; }
	printf '%s' "$map" >"$R$BACKUP/fstab.map"
	awk -F'|' 'NR==FNR { dev[$1]=$2; id[$1]=$3; next }
		(FNR in dev) { i=index($0, dev[FNR]); if (i>0) $0=substr($0,1,i-1) "UUID=" id[FNR] substr($0,i+length(dev[FNR])) }
		{ print }' "$R$BACKUP/fstab.map" "$fstab" >"$fstab.simm-new" && cat "$fstab.simm-new" >"$fstab" && rm -f "$fstab.simm-new"
	status=done
	[ -n "$missing" ] && status=warning
	step "Disk names" "$status" "Named by UUID in /etc/fstab: $(printf '%s' "$map" | cut -d'|' -f2 | tr '\n' ' ')${missing:+ No UUID for:$missing}"
}

# --- boot loader -----------------------------------------------------------

BOOT_CHANGED=0

boot_args() {
	changed=""
	missing=""
	defaults="$R/etc/default/grub"
	for key in root resume; do
		for file in /etc/default/grub /etc/kernel/cmdline; do
			[ -f "$R$file" ] || continue
			values=$(grep -o "$key=[^ \"']*" "$R$file" | sed "s/^$key=//" | sort -u)
			for v in $values; do
				printf '%s' "$v" | grep -Eq "$devre" || continue
				mp=/
				[ "$key" = resume ] && mp=swap
				u=$(uuid_for "$v" "$mp")
				if [ -z "$u" ]; then missing="$missing $key=$v;"; continue; fi
				[ "$SIMM_MODE" = check ] && { changed="$changed $key=$v in $file;"; continue; }
				save_file "$file" || continue
				esc=$(printf '%s' "$v" | sed 's/[.+]/\\&/g')
				sed -i -E "s#(^|[ \"'=])$key=$esc([ \"']|\$)#\1$key=UUID=$u\2#g" "$R$file"
				changed="$changed $key=$v in $file;"
			done
		done
		if have grubby; then
			if :; then
				values=$(grubby --info=ALL 2>/dev/null | grep -o "$key=[^ \"']*" | sed "s/^$key=//" | sort -u)
				for v in $values; do
					printf '%s' "$v" | grep -Eq "$devre" || continue
					mp=/; [ "$key" = resume ] && mp=swap
					u=$(uuid_for "$v" "$mp")
					[ -n "$u" ] || { missing="$missing $key=$v;"; continue; }
					[ "$SIMM_MODE" = check ] && { changed="$changed $key=$v in the boot entries;"; continue; }
					for e in "$R"/boot/loader/entries/*.conf; do [ -f "$e" ] && save_file "${e#$R}"; done
					[ -f "$R/boot/grub2/grubenv" ] && save_file /boot/grub2/grubenv
					grubby --update-kernel=ALL --remove-args="$key=$v" --args="$key=UUID=$u" >/dev/null 2>&1 && changed="$changed $key=$v in the boot entries;"
				done
			fi
		fi
	done
	if [ -z "$changed" ]; then
		if [ -n "$missing" ]; then step "Boot loader" warning "No UUID was found for:$missing"
		else step "Boot loader" done "The kernel command line names no disk by kernel name."; fi
		return
	fi
	if [ "$SIMM_MODE" = check ]; then step "Boot loader" note "Would name by UUID:$changed"; return; fi
	BOOT_CHANGED=1
	step "Boot loader" done "Named by UUID:$changed${missing:+ No UUID for:$missing}"
}

grub_config() {
	if [ "$FAMILY" = debian ]; then
		if have update-grub; then out=$(update-grub 2>&1) || { echo "update-grub: $(short "$out")"; return 1; }
		elif have grub-mkconfig; then out=$(grub-mkconfig -o /boot/grub/grub.cfg 2>&1) || { echo "grub-mkconfig: $(short "$out")"; return 1; }
		fi
		return 0
	fi
	tool=grub2-mkconfig
	have $tool || tool=grub-mkconfig
	have $tool || return 0
	for cfg in /boot/grub2/grub.cfg /boot/efi/EFI/*/grub.cfg; do
		[ -f "$R$cfg" ] || continue
		# On RHEL 9 the EFI grub.cfg only loads /boot/grub2/grub.cfg.
		grep -q 'configfile' "$R$cfg" && [ "$cfg" != /boot/grub2/grub.cfg ] && continue
		save_file "$cfg"
		out=$($tool -o "$cfg" 2>&1) || { echo "$tool -o $cfg: $(short "$out")"; return 1; }
	done
	return 0
}

# --- drivers ---------------------------------------------------------------

DRIVERS_CHANGED=0

drivers() {
	ks=$(kernels)
	[ -n "$ks" ] || { step "Hyper-V drivers" failed "No installed kernel was found under /lib/modules."; return; }
	need=""
	bad=""
	ok=""
	all=""
	for k in $ks; do
		present=""
		for m in $BOOT_MODULES; do
			s=$(module_state "$k" "$m")
			[ "$s" = missing ] && { [ "$m" != hv_utils ] && bad="$bad $k has no $m;"; continue; }
			[ "$s" = module ] && present="$present $m"
			initramfs_has "$k" "$m"
			r=$?
			[ $r = 1 ] && case " $need " in *" $k "*) ;; *) need="$need $k" ;; esac
		done
		all="$all|$k:$present"
		[ -n "$present" ] || ok="$ok $k"
	done
	if [ -z "$need" ] && [ "$SIMM_MODE" != undo ]; then
		status=done
		[ -n "$bad" ] && status=warning
		step "Hyper-V drivers" "$status" "Every kernel's initramfs holds the Hyper-V storage and network drivers.${bad:+$bad}"
		return
	fi
	if [ "$SIMM_MODE" = check ]; then
		step "Hyper-V drivers" warning "The initramfs of$need lacks the Hyper-V drivers, so it would not find its disks on Hyper-V; prepare or fix up adds them.${bad:+$bad}"
		return
	fi
	failed=""
	case "$FAMILY" in
	debian)
		mods=/etc/initramfs-tools/modules
		if [ -f "$R$mods" ] || [ -d "$R/etc/initramfs-tools" ]; then
			add=""
			for m in $BOOT_MODULES; do grep -qx "$m" "$R$mods" 2>/dev/null || add="$add$m
"; done
			if [ -n "$add" ]; then
				save_file "$mods"
				{ [ -f "$R$mods" ] && cat "$R$mods"; printf '# Hyper-V drivers, added by Server Inventory and Migration Manager\n%s' "$add"; } >"$R$mods.simm-new" && mv -f "$R$mods.simm-new" "$R$mods"
			fi
		fi
		for k in $need; do
			out=$(update-initramfs -u -k "$k" 2>&1) || failed="$failed $k ($(short "$out"));"
		done ;;
	*)
		common=""
		for m in hv_vmbus hv_storvsc hv_netvsc; do
			every=1
			for k in $ks; do [ "$(module_state "$k" "$m")" = missing ] && every=0; done
			[ $every = 1 ] && common="$common $m"
		done
		if [ -n "$common" ]; then
			printf '# Hyper-V drivers, added by Server Inventory and Migration Manager\nadd_drivers+="%s "\n' "$common" | write_file "$DRACUT_CONF" 0644
		fi
		for k in $need; do
			mods=$(printf '%s' "$all" | tr '|' '\n' | sed -n "s/^$k://p")
			set -- -f --kver "$k"
			[ -n "$mods" ] && set -- "$@" --add-drivers "$mods"
			[ "$SIMM_INNER" = 1 ] && set -- "$@" -N
			img=$(initramfs_of "$k")
			[ -e "$R$img" ] && { mkdir -p "$R$BACKUP/initramfs" && cp -p "$R$img" "$R$BACKUP/initramfs/" 2>/dev/null; }
			out=$(dracut "$@" 2>&1) || failed="$failed $k ($(short "$out"));"
		done ;;
	esac
	DRIVERS_CHANGED=1
	still=""
	for k in $need; do
		initramfs_has "$k" hv_storvsc
		[ $? = 1 ] && still="$still $k"
	done
	if [ -n "$failed" ] || [ -n "$still" ]; then
		step "Hyper-V drivers" failed "The initramfs could not be rebuilt for:$failed${still:+ still without hv_storvsc:$still}"
		return
	fi
	status=done
	[ -n "$bad" ] && status=warning
	step "Hyper-V drivers" "$status" "Added the Hyper-V drivers to the initramfs of$need.${bad:+$bad}"
}

# --- VMware Tools and Hyper-V daemons --------------------------------------

installed() {
	case "$FAMILY" in
	debian) dpkg-query -W -f='${Status}' "$1" 2>/dev/null | grep -q 'install ok installed' ;;
	*) rpm -q "$1" >/dev/null 2>&1 ;;
	esac
}

vmware_tools() {
	pkgs=""
	for p in open-vm-tools-desktop open-vm-tools-sdmp open-vm-tools-salt-minion open-vm-tools-containerinfo open-vm-tools; do
		installed "$p" && pkgs="$pkgs $p"
	done
	tar=""
	[ -x "$R/usr/bin/vmware-uninstall-tools.pl" ] && tar=/usr/bin/vmware-uninstall-tools.pl
	if [ -z "$pkgs$tar" ]; then step "VMware Tools" done "VMware Tools are not installed."; return; fi
	if [ "$SIMM_MODE" = check ] || [ "$SIMM_MODE" = prepare ]; then
		step "VMware Tools" note "Installed:$pkgs${tar:+ $tar}; the fix-up removes them on Hyper-V."
		return
	fi
	if [ "$SIMM_REMOVE_TOOLS" != 1 ]; then step "VMware Tools" skipped "Left installed:$pkgs${tar:+ $tar}."; return; fi
	if [ "$PLATFORM" = vmware ]; then step "VMware Tools" skipped "Still running on VMware; they are removed after the move."; return; fi
	echo "packages$pkgs" >>"$R$BACKUP/manifest"
	out=""
	ok=1
	if [ -n "$pkgs" ]; then
		case "$FAMILY" in
		debian)
			sim=$(apt-get -s -y purge $pkgs 2>&1)
			others=$(printf '%s\n' "$sim" | sed -n 's/^\(Remv\|Purg\) \([^ ]*\).*/\2/p' | grep -vxF "$(printf '%s\n' $pkgs)")
			if [ -n "$others" ]; then step "VMware Tools" warning "Not removed: removing$pkgs would also remove $(printf '%s' "$others" | tr '\n' ' ')"; return; fi
			out=$(DEBIAN_FRONTEND=noninteractive apt-get -y purge $pkgs 2>&1) || ok=0 ;;
		suse) out=$(zypper -n rm $pkgs 2>&1) || ok=0 ;;
		*) if have dnf; then out=$(dnf -y remove --noautoremove $pkgs 2>&1) || ok=0; else out=$(yum -y remove $pkgs 2>&1) || ok=0; fi ;;
		esac
	fi
	if [ -n "$tar" ] && [ $ok = 1 ]; then
		out=$(timeout 300 "$tar" </dev/null 2>&1) || ok=0
	fi
	if [ $ok = 1 ]; then step "VMware Tools" done "Removed:$pkgs${tar:+ $tar}."
	else step "VMware Tools" warning "Not fully removed: $(short "$out")"; fi
}

daemons() {
	case "$FAMILY" in
	rhel) pkg=hyperv-daemons; services="hypervkvpd hypervvssd hypervfcopyd" ;;
	suse) pkg=hyper-v; services="" ;;
	*) pkg=hyperv-daemons; [ "$OS_ID" = ubuntu ] && pkg=linux-cloud-tools-virtual; services="" ;;
	esac
	if installed "$pkg"; then step "Hyper-V daemons" done "$pkg is installed (KVP, VSS and file copy)."; return; fi
	case "$SIMM_MODE" in
	check | prepare) step "Hyper-V daemons" note "$pkg is not installed; the fix-up after the cutover installs it from the distribution's repositories."; return ;;
	esac
	if [ "$SIMM_INSTALL_DAEMONS" != 1 ]; then step "Hyper-V daemons" skipped "$pkg was not installed (turned off)."; return; fi
	if [ "$SIMM_INNER" = 1 ]; then step "Hyper-V daemons" note "Install $pkg after the VM starts on Hyper-V (nothing is downloaded offline)."; return; fi
	if [ "$PLATFORM" != hyperv ]; then step "Hyper-V daemons" skipped "Not running on Hyper-V yet."; return; fi
	echo "installed $pkg" >>"$R$BACKUP/manifest"
	case "$FAMILY" in
	debian) out=$(DEBIAN_FRONTEND=noninteractive timeout 900 apt-get -y install "$pkg" 2>&1) ;;
	suse) out=$(timeout 900 zypper -n in "$pkg" 2>&1) ;;
	*) if have dnf; then out=$(timeout 900 dnf -y install "$pkg" 2>&1); else out=$(timeout 900 yum -y install "$pkg" 2>&1); fi ;;
	esac
	if [ $? != 0 ]; then step "Hyper-V daemons" note "$pkg could not be installed (no repository reachable?): $(short "$out")"; return; fi
	for s in $services; do systemctl enable --now "$s" >/dev/null 2>&1; done
	step "Hyper-V daemons" done "Installed $pkg."
}

# --- modes -----------------------------------------------------------------

finish_boot() {
	if [ "$BOOT_CHANGED" = 1 ]; then
		if msg=$(grub_config); then step "Boot configuration" done "Boot loader configuration written again."
		else step "Boot configuration" failed "$msg"; fi
	fi
}

run_local() {
	detect
	if [ -z "$FAMILY" ]; then step "Detect" failed "${OS_NAME:-This Linux} is not RHEL, Rocky, AlmaLinux, Oracle Linux, CentOS, Fedora, Debian, Ubuntu or SUSE."; return 1; fi
	where=$PLATFORM
	[ "$where" = offline ] && where="an attached disk"
	kernel=""
	[ "$SIMM_INNER" = 1 ] || kernel=", kernel $(uname -r 2>/dev/null)"
	step "Detect" done "${OS_NAME:-$OS_ID} ($FAMILY family) on $where$kernel."
	if [ "$SIMM_MODE" = fixup ] && [ "$PLATFORM" = vmware ]; then
		step "Platform" failed "This machine still runs on VMware. Use Prepare before the cutover, and Fix up once it runs on Hyper-V."
		return 1
	fi
	[ "$SIMM_MODE" = check ] || backup_start || { step "Backup" failed "$BACKUP could not be made."; return 1; }
	adapter_names
	ip_settings
	disk_names
	boot_args
	vmware_tools
	[ "$SIMM_MODE" = prepare ] || daemons
	drivers
	[ "$SIMM_MODE" = check ] || finish_boot
	[ "$SIMM_MODE" = check ] || echo complete >>"$R$BACKUP/manifest"
	if [ "$SIMM_MODE" = fixup ] && [ "$RESTART" = 1 ]; then
		if [ "$SIMM_RESTART" = 1 ]; then
			shutdown -r +1 "Finishing the move to Hyper-V" >/dev/null 2>&1 && step "Restart" done "Restarting in one minute so the adapter names and settings take effect." && echo "SIMM-RESTART"
		else
			step "Restart" note "Restart the machine so the adapter names and settings take effect."
		fi
	fi
	return 0
}

run_undo() {
	detect
	last=$(ls -1 "$R$BACKUP_ROOT" 2>/dev/null | grep -v '\.undone$' | sort | tail -n 1)
	[ -n "$last" ] || { step "Undo" failed "No fix-up was recorded on this machine."; return 1; }
	dir="$R$BACKUP_ROOT/$last"
	restored=""
	removed=""
	while IFS= read -r line; do
		case "$line" in
		"saved "*) f=${line#saved }; cp -p "$dir/files$f" "$R$f" && restored="$restored $f" ;;
		"created "*) f=${line#created }; rm -f "$R$f" && removed="$removed $f" ;;
		esac
	done <"$dir/manifest"
	pk=$(sed -n 's/^packages //p' "$dir/manifest" | tr '\n' ' ')
	step "Undo" done "From the fix-up of $last: put back$restored${removed:+; removed$removed}.${pk:+ Removed packages are not installed again: $pk}"
	if [ -d "$dir/initramfs" ]; then
		for img in "$dir"/initramfs/*; do [ -f "$img" ] && cp -p "$img" "$R/boot/"; done
		step "Initramfs" done "Initramfs images put back from before the fix-up."
	fi
	if msg=$(grub_config); then step "Boot configuration" done "Boot loader configuration written again."
	else step "Boot configuration" failed "$msg"; fi
	mv "$dir" "$dir.undone" 2>/dev/null
	return 0
}

# --- offline: a moved disk attached to this helper computer ------------------

OFFLINE_ROOT=""
OFFLINE_VGS=""

offline_cleanup() {
	if [ -n "$OFFLINE_ROOT" ]; then
		sync
		umount -R "$OFFLINE_ROOT" 2>/dev/null || umount -lR "$OFFLINE_ROOT" 2>/dev/null
		rmdir "$OFFLINE_ROOT" 2>/dev/null
	fi
	for vg in $OFFLINE_VGS; do vgchange -an "$vg" >/dev/null 2>&1; done
}

disk_devices() {
	lsblk -lnpo NAME "$SIMM_DISK" 2>/dev/null
}

# helper_dev spec: the device of the attached disk that a guest fstab
# entry names, or nothing.
helper_dev() {
	spec=$1
	case "$spec" in
	UUID=*) d=$(blkid -U "${spec#UUID=}" 2>/dev/null) ;;
	LABEL=*) d=$(blkid -L "${spec#LABEL=}" 2>/dev/null) ;;
	/dev/disk/by-uuid/*) d=$(blkid -U "${spec##*/}" 2>/dev/null) ;;
	/dev/mapper/* | /dev/*/*) d=$(readlink -f "$spec" 2>/dev/null) ;;
	/dev/[shvx]d[a-z]*[0-9] | /dev/xvd[a-z]*[0-9])
		num=$(printf '%s' "$spec" | sed 's/.*[a-z]\([0-9]*\)$/\1/')
		letter=$(printf '%s' "$spec" | sed 's/^\/dev\/x\{0,1\}[shv]d\([a-z]*\)[0-9]*$/\1/')
		[ "$letter" = a ] || return 0
		d=$(lsblk -lnpo NAME "$SIMM_DISK" | grep -E "^${SIMM_DISK}p?$num\$" | head -n 1) ;;
	*) return 0 ;;
	esac
	[ -n "${d:-}" ] || return 0
	for x in $(disk_devices); do [ "$(readlink -f "$x")" = "$(readlink -f "$d")" ] && { printf '%s' "$d"; return 0; }; done
	for vg in $OFFLINE_VGS; do
		case "$(lvs --noheadings -o vg_name "$d" 2>/dev/null | tr -d ' ')" in "$vg") printf '%s' "$d"; return 0 ;; esac
	done
}

run_offline() {
	[ -b "$SIMM_DISK" ] || { step "Attach" failed "$SIMM_DISK is not a disk on this computer."; return 1; }
	for t in lsblk blkid mount umount chroot; do have $t || { step "Attach" failed "$t is not installed on this helper computer."; return 1; }; done
	rootdisk=$(lsblk -lnpo PKNAME "$(findmnt -n -o SOURCE / 2>/dev/null)" 2>/dev/null | head -n 1)
	if [ "$(readlink -f "$SIMM_DISK")" = "$(readlink -f "${rootdisk:-/nonexistent}")" ]; then
		step "Attach" failed "$SIMM_DISK holds this computer's own system."; return 1
	fi
	for d in $(disk_devices); do
		if findmnt -n -S "$d" >/dev/null 2>&1; then step "Attach" failed "$d is mounted on this computer; unmount it first."; return 1; fi
	done
	trap offline_cleanup EXIT INT TERM
	if have pvs; then
		for d in $(disk_devices); do
			vg=$(pvs --noheadings -o vg_name "$d" 2>/dev/null | tr -d ' ')
			[ -n "$vg" ] || continue
			case " $OFFLINE_VGS " in *" $vg "*) continue ;; esac
			others=$(pvs --noheadings -o pv_name,vg_name 2>/dev/null | awk -v g="$vg" '$2==g { print $1 }')
			for p in $others; do
				mine=0
				for x in $(disk_devices); do [ "$(readlink -f "$x")" = "$(readlink -f "$p")" ] && mine=1; done
				[ $mine = 1 ] || { step "Attach" failed "This computer has its own volume group named $vg; use a helper computer without one."; return 1; }
			done
			vgchange -ay "$vg" >/dev/null 2>&1 || { step "Attach" failed "The volume group $vg could not be activated."; return 1; }
			OFFLINE_VGS="$OFFLINE_VGS $vg"
		done
	fi
	OFFLINE_ROOT=$(mktemp -d /mnt/simm-fixup.XXXXXXXX) || { step "Attach" failed "No mount folder could be made."; return 1; }
	found=""
	candidates=$(disk_devices)
	for vg in $OFFLINE_VGS; do candidates="$candidates $(lvs --noheadings -o lv_path "$vg" 2>/dev/null)"; done
	for d in $candidates; do
		case "$(blkid -s TYPE -o value "$d" 2>/dev/null)" in ext2 | ext3 | ext4 | xfs | btrfs) ;; *) continue ;; esac
		mount "$d" "$OFFLINE_ROOT" 2>/dev/null || mount -o nouuid "$d" "$OFFLINE_ROOT" 2>/dev/null || continue
		if [ -f "$OFFLINE_ROOT/etc/os-release" ] && [ -f "$OFFLINE_ROOT/etc/fstab" ]; then found=$d; break; fi
		umount "$OFFLINE_ROOT"
	done
	[ -n "$found" ] || { step "Attach" failed "No Linux system was found on $SIMM_DISK."; return 1; }
	mounts="/|$(blkid -s UUID -o value "$found")"
	mounted="$found on /"
	while read -r spec mp fs opts rest; do
		case "$spec" in "" | \#*) continue ;; esac
		case "$mp" in / | none) continue ;; /boot* | /usr* | /var* | /opt* | /srv* | /home* | /tmp*) ;; *) continue ;; esac
		case "$fs" in swap | nfs* | cifs | tmpfs | proc | sysfs | devpts | autofs) continue ;; esac
		d=$(helper_dev "$spec")
		[ -n "$d" ] || { say "Not mounted: $spec at $mp (not on the attached disk)."; continue; }
		o=$(printf '%s' "$opts" | tr ',' '\n' | grep -E '^(subvol|subvolid)=' | tr '\n' ',' | sed 's/,$//')
		mkdir -p "$OFFLINE_ROOT$mp"
		if mount ${o:+-o "$o"} "$d" "$OFFLINE_ROOT$mp" 2>/dev/null; then
			mounts="$mounts
$mp|$(blkid -s UUID -o value "$d")"
			mounted="$mounted, $d on $mp"
		fi
	done <"$OFFLINE_ROOT/etc/fstab"
	while read -r spec mp fs rest; do
		[ "$fs" = swap ] || continue
		d=$(helper_dev "$spec")
		[ -n "$d" ] && mounts="$mounts
swap|$(blkid -s UUID -o value "$d")"
	done <"$OFFLINE_ROOT/etc/fstab"
	for m in dev proc sys run; do mount --bind "/$m" "$OFFLINE_ROOT/$m" 2>/dev/null; done
	step "Attach" done "Mounted $mounted."
	inner=$(mktemp "$OFFLINE_ROOT/tmp/simm-fixup.XXXXXXXX") || { step "Attach" failed "The fix-up could not be copied onto the disk."; return 1; }
	cat "$0" >"$inner"
	SIMM_INNER=1 SIMM_MODE=fixup SIMM_MOUNTS="$mounts" SIMM_STAMP="$SIMM_STAMP" SIMM_NICS="$SIMM_NICS" SIMM_REMOVE_TOOLS="$SIMM_REMOVE_TOOLS" SIMM_INSTALL_DAEMONS=0 SIMM_RESTART=0 \
		chroot "$OFFLINE_ROOT" /bin/sh "/tmp/${inner##*/}"
	result=$?
	rm -f "$inner"
	offline_cleanup
	OFFLINE_ROOT=""
	OFFLINE_VGS=""
	trap - EXIT INT TERM
	step "Detach" done "The disk was unmounted; start the VM."
	return $result
}

case "$SIMM_MODE" in
check | prepare | fixup) run_local ;;
undo) run_undo ;;
offline) run_offline ;;
*) step "Detect" failed "Unknown mode $SIMM_MODE." ; exit 1 ;;
esac
