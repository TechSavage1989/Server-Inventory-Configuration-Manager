//go:build linux

package main

// Runs Fixup-LinuxGuest.sh itself against a made-up root folder for each
// distribution family. The tools it calls (dracut, update-initramfs, blkid,
// the package managers, grub) are small stand-ins on PATH that record how
// they were called, so every branch of the real script runs here without a
// real Linux guest.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type lxTestRoot struct {
	t    *testing.T
	root string
	bin  string
}

func (r lxTestRoot) write(path, content string) {
	r.t.Helper()
	full := filepath.Join(r.root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		r.t.Fatal(err)
	}
}

func (r lxTestRoot) read(path string) string {
	raw, _ := os.ReadFile(filepath.Join(r.root, path))
	return string(raw)
}

func (r lxTestRoot) exists(path string) bool {
	_, err := os.Stat(filepath.Join(r.root, path))
	return err == nil
}

func (r lxTestRoot) tool(name, body string) {
	r.t.Helper()
	text := "#!/bin/sh\necho \"" + name + " $*\" >> \"$SIMM_TEST_ROOT/calls\"\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(r.bin, name), []byte(text), 0755); err != nil {
		r.t.Fatal(err)
	}
}

// run runs the script as lxFixupScript writes it, with env added.
func (r lxTestRoot) run(options lxFixupOptions, env ...string) []guestAutoFixStep {
	r.t.Helper()
	script, err := lxFixupScript(options)
	if err != nil {
		r.t.Fatal(err)
	}
	path := filepath.Join(r.t.TempDir(), "fixup.sh")
	if err := os.WriteFile(path, []byte(script), 0700); err != nil {
		r.t.Fatal(err)
	}
	command := exec.Command("/bin/sh", path)
	command.Env = append(os.Environ(), append([]string{"SIMM_TEST_ROOT=" + r.root, "SIMM_TEST_PATH=" + r.bin}, env...)...)
	out, _ := command.CombinedOutput()
	steps := []guestAutoFixStep{}
	for _, line := range strings.Split(string(out), "\n") {
		if parsed := lxParseLine(line); parsed.Step != nil {
			steps = append(steps, *parsed.Step)
		}
	}
	r.t.Logf("%s:\n%s", options.Mode, out)
	return steps
}

func (r lxTestRoot) calls() string { return r.read("calls") }

func lxStep(steps []guestAutoFixStep, name string) guestAutoFixStep {
	for _, step := range steps {
		if step.Step == name {
			return step
		}
	}
	return guestAutoFixStep{Status: "missing"}
}

// newLXTestRoot makes a guest with one kernel holding the Hyper-V drivers as
// modules, an initramfs without them, one adapter and the usual stand-ins.
func newLXTestRoot(t *testing.T, osRelease, initramfs string) lxTestRoot {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no shell")
	}
	r := lxTestRoot{t: t, root: t.TempDir(), bin: t.TempDir()}
	r.write("etc/os-release", osRelease)
	for _, module := range []string{"hv_vmbus", "hv_storvsc", "hv_netvsc", "hv_utils"} {
		r.write("lib/modules/6.1.0-9/kernel/drivers/hv/"+module+".ko.xz", "")
	}
	r.write("lib/modules/6.1.0-9/modules.builtin", "kernel/fs/ext4/ext4.ko\n")
	r.write("boot/vmlinuz-6.1.0-9", "")
	r.write(initramfs, "usr/lib/modules/6.1.0-9/kernel/drivers/scsi/vmw_pvscsi.ko.xz\n")
	r.write("sys/class/net/ens192/address", "00:50:56:aa:bb:cc\n")
	r.write("sys/class/dmi/id/sys_vendor", "VMware, Inc.\n")
	r.write("dev/sda1", "")
	r.write("dev/sda3", "")
	r.write("etc/fstab", "/dev/mapper/vg-root / xfs defaults 0 0\n/dev/sda1   /boot   xfs   defaults   0 0\n# /dev/sdb1 /old ext4 defaults 0 0\n/dev/sda3 none swap defaults 0 0\n")
	r.write("etc/default/grub", "GRUB_TIMEOUT=5\nGRUB_CMDLINE_LINUX=\"crashkernel=auto resume=/dev/sda3 quiet\"\n")
	r.tool("systemd-detect-virt", `echo "${VIRT:-vmware}"`)
	r.tool("blkid", `case "$*" in *sda1*) echo 1111-aaaa;; *sda3*) echo 3333-swap;; esac`)
	addAll := `k=""; while [ $# -gt 0 ]; do [ "$1" = --kver ] || [ "$1" = -k ] && k=$2; shift; done
for m in hv_vmbus hv_storvsc hv_netvsc; do echo "usr/lib/modules/$k/kernel/drivers/hv/$m.ko.xz" >> "$SIMM_TEST_ROOT/` + filepath.Dir(initramfs) + `/$(basename ` + initramfs + ` | sed "s/6.1.0-9/$k/")"; done`
	r.tool("dracut", addAll)
	r.tool("update-initramfs", addAll)
	r.tool("lsinitrd", `cat "$1"`)
	r.tool("lsinitramfs", `cat "$1"`)
	for _, name := range []string{"grub2-mkconfig", "update-grub", "shutdown", "systemctl"} {
		r.tool(name, "")
	}
	r.write("boot/grub2/grub.cfg", "menu\n")
	return r
}

const lxRocky = "NAME=\"Rocky Linux\"\nID=\"rocky\"\nID_LIKE=\"rhel centos fedora\"\nPRETTY_NAME=\"Rocky Linux 9.3 (Blue Onyx)\"\n"

func TestLinuxFixupPreparesAndFixesUpARHELGuest(t *testing.T) {
	r := newLXTestRoot(t, lxRocky, "boot/initramfs-6.1.0-9.img")
	r.write("etc/sysconfig/network-scripts/ifcfg-ens192", "DEVICE=ens192\nBOOTPROTO=none\nIPADDR=192.0.2.15\nPREFIX=24\n")
	r.tool("rpm", `case " $INSTALLED " in *" $2 "*) exit 0;; esac; exit 1`)
	r.tool("dnf", "")
	nics := []lxNIC{{OldMAC: "00:50:56:aa:bb:cc", Addresses: []string{"192.0.2.15/24"}, Gateway: "192.0.2.1", DNS: []string{"192.0.2.53"}}}

	// Check changes nothing.
	steps := r.run(lxFixupOptions{Mode: lxModeCheck, NICs: nics}, "INSTALLED=open-vm-tools")
	if lxStep(steps, "Hyper-V drivers").Status != "warning" || lxStep(steps, "Disk names").Status != "note" {
		t.Fatalf("check: %+v", steps)
	}
	if r.exists("var/lib/simm-fixup") || r.exists("etc/udev/rules.d/70-simm-net-names.rules") || strings.Contains(r.calls(), "dracut -f") {
		t.Fatalf("check changed something: %s", r.calls())
	}

	// Prepare on VMware: drivers, names, disks; VMware Tools stay.
	steps = r.run(lxFixupOptions{Mode: lxModePrepare, NICs: nics, Stamp: "20261130-100000"}, "INSTALLED=open-vm-tools")
	for _, name := range []string{"Adapter names", "Disk names", "Boot loader", "Hyper-V drivers", "Boot configuration"} {
		if lxStep(steps, name).Status != "done" {
			t.Fatalf("prepare %s: %+v", name, steps)
		}
	}
	if lxStep(steps, "VMware Tools").Status != "note" || strings.Contains(r.calls(), "dnf") {
		t.Fatalf("prepare touched VMware Tools: %+v %s", steps, r.calls())
	}
	rules := r.read("etc/udev/rules.d/70-simm-net-names.rules")
	if !strings.Contains(rules, `ATTR{address}=="00:50:56:aa:bb:cc", ATTR{type}=="1", NAME="ens192"`) {
		t.Fatalf("rules: %s", rules)
	}
	if fstab := r.read("etc/fstab"); !strings.Contains(fstab, "UUID=1111-aaaa   /boot") || !strings.Contains(fstab, "UUID=3333-swap none swap") || !strings.Contains(fstab, "# /dev/sdb1 /old") || !strings.Contains(fstab, "/dev/mapper/vg-root /") {
		t.Fatalf("fstab: %s", fstab)
	}
	if grub := r.read("etc/default/grub"); !strings.Contains(grub, "resume=UUID=3333-swap quiet") {
		t.Fatalf("grub: %s", grub)
	}
	if !strings.Contains(r.calls(), "dracut -f --kver 6.1.0-9 --add-drivers") || !strings.Contains(r.calls(), "grub2-mkconfig -o /boot/grub2/grub.cfg") {
		t.Fatalf("calls: %s", r.calls())
	}
	if conf := r.read("etc/dracut.conf.d/90-simm-hyperv.conf"); !strings.Contains(conf, "hv_storvsc") {
		t.Fatalf("dracut conf: %s", conf)
	}
	if saved := r.read("var/lib/simm-fixup/20261130-100000/files/etc/fstab"); !strings.Contains(saved, "/dev/sda1   /boot") {
		t.Fatalf("fstab was not saved first: %q", saved)
	}

	// Fix up is refused while the machine still runs on VMware.
	steps = r.run(lxFixupOptions{Mode: lxModeFixup, NICs: nics, RemoveTools: true, InstallDaemons: true, Restart: true}, "INSTALLED=open-vm-tools")
	if lxStep(steps, "Platform").Status != "failed" || lxFixupState(steps) != guestFixFailed {
		t.Fatalf("fixup on VMware: %+v", steps)
	}

	// On Hyper-V, with the adapter named eth0 by the kernel: VMware Tools
	// go, the daemons come, and Linux restarts for the name.
	os.RemoveAll(filepath.Join(r.root, "sys/class/net/ens192"))
	r.write("sys/class/net/eth0/address", "00:50:56:aa:bb:cc\n")
	r.write("sys/class/dmi/id/sys_vendor", "Microsoft Corporation\n")
	r.write("calls", "")
	steps = r.run(lxFixupOptions{Mode: lxModeFixup, NICs: nics, RemoveTools: true, InstallDaemons: true, Restart: true, Stamp: "20261130-110000"}, "VIRT=microsoft", "INSTALLED=open-vm-tools")
	if lxStep(steps, "VMware Tools").Status != "done" || lxStep(steps, "Hyper-V daemons").Status != "done" || lxStep(steps, "Restart").Status != "done" || lxStep(steps, "IP settings").Status != "done" {
		t.Fatalf("fixup: %+v", steps)
	}
	if calls := r.calls(); !strings.Contains(calls, "dnf -y remove --noautoremove open-vm-tools") || !strings.Contains(calls, "dnf -y install hyperv-daemons") || !strings.Contains(calls, "shutdown -r +1") {
		t.Fatalf("calls: %s", calls)
	}
	if state := lxFixupState(steps); state != guestFixDone {
		t.Fatalf("state %s: %+v", state, steps)
	}

	// Undo puts back the newest run's files, then the one before.
	r.run(lxFixupOptions{Mode: lxModeUndo})
	r.run(lxFixupOptions{Mode: lxModeUndo})
	if fstab := r.read("etc/fstab"); !strings.Contains(fstab, "/dev/sda1   /boot") {
		t.Fatalf("undo left fstab: %s", fstab)
	}
	if r.exists("etc/udev/rules.d/70-simm-net-names.rules") || r.exists("etc/dracut.conf.d/90-simm-hyperv.conf") {
		t.Fatal("undo left the files the fix-up created")
	}
	if grub := r.read("etc/default/grub"); !strings.Contains(grub, "resume=/dev/sda3 quiet") {
		t.Fatalf("undo left grub: %s", grub)
	}
}

func TestLinuxFixupWritesNetplanForAnUbuntuGuestWithoutTheAddress(t *testing.T) {
	r := newLXTestRoot(t, "NAME=\"Ubuntu\"\nID=ubuntu\nID_LIKE=debian\nPRETTY_NAME=\"Ubuntu 22.04.4 LTS\"\n", "boot/initrd.img-6.1.0-9")
	r.write("etc/netplan/50-cloud-init.yaml", "network:\n  version: 2\n  ethernets:\n    ens192:\n      dhcp4: true\n")
	r.write("etc/initramfs-tools/modules", "# modules\n")
	r.tool("netplan", "")
	r.tool("dpkg-query", `for p; do :; done; case " $INSTALLED " in *" $p "*) echo "install ok installed";; esac`)
	r.tool("apt-get", `case "$*" in *-s*) echo "Purg open-vm-tools [2:12]";; esac`)
	r.write("sys/class/dmi/id/sys_vendor", "Microsoft Corporation\n")
	os.RemoveAll(filepath.Join(r.root, "sys/class/net/ens192"))
	r.write("sys/class/net/eth0/address", "00:15:5d:01:02:03\n")
	nics := []lxNIC{{OldMAC: "00:50:56:aa:bb:cc", NewMAC: "00:15:5d:01:02:03", Addresses: []string{"192.0.2.20/24"}, Gateway: "192.0.2.1", DNS: []string{"192.0.2.53", "192.0.2.54"}, Suffix: "example.com"}}
	steps := r.run(lxFixupOptions{Mode: lxModeFixup, NICs: nics, RemoveTools: true, InstallDaemons: true, Restart: false}, "VIRT=microsoft", "INSTALLED=open-vm-tools")
	if lxStep(steps, "IP settings").Status != "done" || lxStep(steps, "Hyper-V drivers").Status != "done" || lxStep(steps, "VMware Tools").Status != "done" {
		t.Fatalf("steps: %+v", steps)
	}
	plan := r.read("etc/netplan/90-simm-ens192.yaml")
	for _, want := range []string{`macaddress: "00:15:5d:01:02:03"`, `set-name: "ens192"`, `- "192.0.2.20/24"`, `via: "192.0.2.1"`, `- "192.0.2.54"`, `- "example.com"`} {
		if !strings.Contains(plan, want) {
			t.Fatalf("netplan lacks %s:\n%s", want, plan)
		}
	}
	if modules := r.read("etc/initramfs-tools/modules"); !strings.Contains(modules, "\nhv_storvsc\n") {
		t.Fatalf("modules: %s", modules)
	}
	calls := r.calls()
	if !strings.Contains(calls, "update-initramfs -u -k 6.1.0-9") || !strings.Contains(calls, "apt-get -y install linux-cloud-tools-virtual") || !strings.Contains(calls, "apt-get -y purge open-vm-tools") {
		t.Fatalf("calls: %s", calls)
	}
	if lxStep(steps, "Restart").Status != "note" {
		t.Fatalf("no restart note: %+v", steps)
	}
}

func TestLinuxFixupKeepsVMwareToolsWhenRemovingThemTakesMore(t *testing.T) {
	r := newLXTestRoot(t, "ID=debian\nPRETTY_NAME=\"Debian GNU/Linux 12\"\n", "boot/initrd.img-6.1.0-9")
	r.tool("dpkg-query", `for p; do :; done; case " $INSTALLED " in *" $p "*) echo "install ok installed";; esac`)
	r.tool("apt-get", `case "$*" in *-s*) echo "Purg open-vm-tools [2:12]"; echo "Remv task-server [1]";; esac`)
	steps := r.run(lxFixupOptions{Mode: lxModeFixup, RemoveTools: true}, "VIRT=microsoft", "INSTALLED=open-vm-tools")
	if step := lxStep(steps, "VMware Tools"); step.Status != "warning" || !strings.Contains(step.Message, "task-server") {
		t.Fatalf("tools: %+v", steps)
	}
	if strings.Contains(r.calls(), "apt-get -y purge") {
		t.Fatal("removed VMware Tools with another package")
	}
}

func TestLinuxFixupWritesWickedSettingsForASUSEGuest(t *testing.T) {
	r := newLXTestRoot(t, "NAME=\"SLES\"\nID=\"sles\"\nID_LIKE=\"suse\"\nPRETTY_NAME=\"SUSE Linux Enterprise Server 15 SP5\"\n", "boot/initrd-6.1.0-9")
	r.write("etc/sysconfig/network/config", "NETCONFIG_DNS_STATIC_SERVERS=\"\"\n")
	r.tool("rpm", "exit 1")
	r.tool("zypper", "")
	nics := []lxNIC{{OldMAC: "00:50:56:aa:bb:cc", Addresses: []string{"198.51.100.7/23"}, Gateway: "198.51.100.1", DNS: []string{"198.51.100.53"}}}
	// Prepare names the adapter; the fix-up after the cutover then finds the
	// name in that rule.
	r.run(lxFixupOptions{Mode: lxModePrepare, NICs: nics})
	r.write("sys/class/dmi/id/sys_vendor", "Microsoft Corporation\n")
	steps := r.run(lxFixupOptions{Mode: lxModeFixup, NICs: nics, InstallDaemons: true}, "VIRT=microsoft")
	if lxStep(steps, "IP settings").Status != "done" {
		t.Fatalf("steps: %+v", steps)
	}
	ifcfg := r.read("etc/sysconfig/network/ifcfg-ens192")
	if !strings.Contains(ifcfg, "IPADDR=198.51.100.7/23") || !strings.Contains(ifcfg, "BOOTPROTO=static") || !strings.Contains(ifcfg, "HWADDR=00:50:56:aa:bb:cc") {
		t.Fatalf("ifcfg: %s", ifcfg)
	}
	if route := r.read("etc/sysconfig/network/ifroute-ens192"); route != "default 198.51.100.1 - ens192\n" {
		t.Fatalf("route: %q", route)
	}
	if config := r.read("etc/sysconfig/network/config"); !strings.Contains(config, `NETCONFIG_DNS_STATIC_SERVERS="198.51.100.53"`) {
		t.Fatalf("dns: %s", config)
	}
	if !strings.Contains(r.calls(), "zypper -n in hyper-v") {
		t.Fatalf("calls: %s", r.calls())
	}
}

func TestLinuxFixupRefusesAnUnknownDistribution(t *testing.T) {
	r := newLXTestRoot(t, "ID=alpine\nPRETTY_NAME=\"Alpine Linux v3.19\"\n", "boot/initramfs-lts")
	steps := r.run(lxFixupOptions{Mode: lxModePrepare})
	if lxStep(steps, "Detect").Status != "failed" || r.exists("var/lib/simm-fixup") {
		t.Fatalf("steps: %+v", steps)
	}
}
