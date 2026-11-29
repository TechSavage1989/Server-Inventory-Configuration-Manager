package main

// Hands-off first boot for new Hyper-V nodes (Build Hyper-V hosts). For each
// node of a plan this writes Windows Setup answer files from the plan and the
// ESXi host's saved network layout (hvbuild_layout.go) and packs them as a
// small ISO (isowrite.go) that is attached beside the Windows Server ISO:
//
//   - Autounattend.xml: the edition, the install disk (erased only when the
//     operator ticked it), the computer name, the time zone and locale, the
//     local Administrator password, Remote Desktop on, and, when asked, an
//     offline domain join made with djoin.exe on the admin computer, so no
//     domain account or password is ever written anywhere;
//   - SIMM-FirstBoot\SetupComplete.cmd and FirstBoot.ps1: copied into
//     %WINDIR%\Setup\Scripts during setup and run once by Windows at the end
//     of setup: the management port found by its MAC address gets its VLAN,
//     static address, gateway and DNS servers, WinRM is enabled so Build
//     Hyper-V hosts can read the node at once, and the iSCSI initiator
//     service is set to start automatically so the node's initiator name
//     exists.
//
// Everything is previewed first (the files with the password and the domain
// join data masked) and built only after approval; the preview's hash must
// match. The password and product key are used for that one build and never
// saved or logged. This file is untagged so the files are tested anywhere;
// hvbuild_firstboot_windows.go runs djoin.exe and writes the ISO.

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// hvBuildFirstBoot is one node's first boot settings, saved in the plan
// without any secret.
type hvBuildFirstBoot struct {
	Node         string   `json:"node"`
	ComputerName string   `json:"computerName"`
	MAC          string   `json:"mac"`
	IP           string   `json:"ip"`
	Gateway      string   `json:"gateway"`
	DNS          []string `json:"dns"`
	VLAN         string   `json:"vlan"`
	TimeZone     string   `json:"timeZone"`
	Locale       string   `json:"locale"`
	// ImageIndex is the image in install.wim: 1 Standard (Server Core),
	// 2 Standard (Desktop Experience), 3 Datacenter (Server Core),
	// 4 Datacenter (Desktop Experience) on Windows Server 2016 to 2025.
	ImageIndex int    `json:"imageIndex"`
	Firmware   string `json:"firmware"`
	// InstallDisk is the disk number Windows is installed on. Setup erases
	// it only when EraseDisk is ticked; otherwise it stops at the disk page.
	InstallDisk  int    `json:"installDisk"`
	EraseDisk    bool   `json:"eraseDisk"`
	JoinDomain   bool   `json:"joinDomain"`
	Domain       string `json:"domain"`
	OU           string `json:"ou,omitempty"`
	ReuseAccount bool   `json:"reuseAccount,omitempty"`
	// NoRDP, NoWinRM and NoISCSI turn off what is on by default.
	NoRDP   bool `json:"noRdp,omitempty"`
	NoWinRM bool `json:"noWinrm,omitempty"`
	NoISCSI bool `json:"noIscsi,omitempty"`
	// Folder is where the answer ISO is written (a full path on this
	// computer or a UNC share the server's controller can reach).
	Folder string `json:"folder"`
	// WindowsISO is the Windows Server ISO this computer reads to check its
	// SHA-256 (a full path, a UNC path or an https URL); WindowsSHA256 is
	// the hash the operator expects (from Microsoft's download page).
	WindowsISO    string `json:"windowsIso,omitempty"`
	WindowsSHA256 string `json:"windowsSha256,omitempty"`
	// BMC is the server's iDRAC or iLO address; WindowsMedia and
	// AnswerMedia the two images as the controller reaches them ("" uses
	// WindowsISO and the written answer ISO when they are UNC or https).
	BMC          string `json:"bmc,omitempty"`
	WindowsMedia string `json:"windowsMedia,omitempty"`
	AnswerMedia  string `json:"answerMedia,omitempty"`
	// Suggested lists the fields still filled by the application; a field
	// the operator changes leaves the list and is never filled again.
	Suggested []string `json:"suggested,omitempty"`
}

// hvBuildFirstBootEnv is what the admin computer knows that the plan does
// not: its own domain and time zone and the output folder.
type hvBuildFirstBootEnv struct {
	LocalDomain   string
	LocalTimeZone string
	OutputRoot    string
}

// hvBuildFirstBootPort is one port of the ESXi host's saved layout, for the
// management port choice.
type hvBuildFirstBootPort struct {
	Device  string   `json:"device"`
	MAC     string   `json:"mac"`
	SpeedMb int      `json:"speedMb"`
	Link    bool     `json:"link"`
	Switch  string   `json:"switch,omitempty"`
	Roles   []string `json:"roles,omitempty"`
}

// hvBuildFirstBootSecrets are typed for one build and never saved.
type hvBuildFirstBootSecrets struct {
	AdminPassword string
	ProductKey    string
	// JoinBlob is djoin.exe's offline domain join data for this computer.
	JoinBlob string
}

// hvBuildFirstBootPreview is what the page shows before a build.
type hvBuildFirstBootPreview struct {
	FirstBoot hvBuildFirstBoot       `json:"firstBoot"`
	Why       map[string]string      `json:"why"`
	Ports     []hvBuildFirstBootPort `json:"ports"`
	Layout    string                 `json:"layout,omitempty"`
	Files     []hvBuildFirstBootFile `json:"files"`
	Changes   []string               `json:"changes"`
	Blocks    []string               `json:"blocks"`
	Notes     []string               `json:"notes"`
	Hash      string                 `json:"hash"`
}

type hvBuildFirstBootFile struct {
	Path string `json:"path"`
	Text string `json:"text"`
}

const (
	hvBuildFirstBootFolder   = "SIMM-FirstBoot"
	hvBuildFirstBootMasked   = "********"
	hvBuildFirstBootJoinHint = "(offline domain join data: made by djoin.exe on this computer when the ISO is built)"
)

var (
	hvBuildNetBIOSPattern    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,14}$`)
	hvBuildTimeZonePattern   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ().+,'-]{1,63}$`)
	hvBuildLocalePattern     = regexp.MustCompile(`^[a-z]{2,3}-[A-Za-z]{2,4}$`)
	hvBuildDomainPattern     = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]{0,62}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,62}[a-z0-9])?)+$`)
	hvBuildOUPattern         = regexp.MustCompile(`^(?i)(OU|CN)=[^\x00-\x1f"]{1,500}$`)
	hvBuildSHA256Pattern     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	hvBuildMediaPattern      = regexp.MustCompile(`^(?i)(https?://[^\s"<>]{3,500}|\\\\[A-Za-z0-9][A-Za-z0-9.-]{0,252}\\[^\x00-\x1f"<>|*?]{1,500})$`)
	hvBuildProductKeyPattern = regexp.MustCompile(`^[A-Z0-9]{5}(-[A-Z0-9]{5}){4}$`)
	hvBuildJoinBlobPattern   = regexp.MustCompile(`^[A-Za-z0-9+/=]+$`)
)

// hvBuildFirstBootEditions are the images of Windows Server 2016 to 2025
// media, by index.
var hvBuildFirstBootEditions = map[int]string{1: "Standard (Server Core)", 2: "Standard (Desktop Experience)", 3: "Datacenter (Server Core)", 4: "Datacenter (Desktop Experience)"}

// hvBuildFirstBootFor is the saved settings of a node, or empty ones.
func hvBuildFirstBootFor(plan hvBuildPlan, node hvBuildNode) hvBuildFirstBoot {
	for _, fb := range plan.FirstBoot {
		if (node.Name != "" && strings.EqualFold(fb.Node, node.Name)) || (node.ESXi != "" && strings.EqualFold(fb.Node, node.ESXi)) {
			return fb
		}
	}
	return hvBuildFirstBoot{}
}

func hvBuildFirstBootNode(plan hvBuildPlan, name string) (hvBuildNode, bool) {
	for _, node := range plan.Nodes {
		if name != "" && (strings.EqualFold(node.Name, name) || strings.EqualFold(node.ESXi, name)) {
			return node, true
		}
	}
	return hvBuildNode{}, false
}

// hvBuildFirstBootPortsOf lists the layout's ports, management ports first.
func hvBuildFirstBootPortsOf(layout *hvBuildESXiLayout) []hvBuildFirstBootPort {
	ports := []hvBuildFirstBootPort{}
	if layout == nil {
		return ports
	}
	for _, nic := range layout.NICs {
		if nic.MAC == "" {
			continue
		}
		ports = append(ports, hvBuildFirstBootPort{Device: nic.Device, MAC: nic.MAC, SpeedMb: nic.SpeedMb, Link: nic.Link, Switch: nic.Switch, Roles: append([]string{}, nic.Roles...)})
	}
	sort.SliceStable(ports, func(i, j int) bool {
		mi, mj := hvBuildContains(ports[i].Roles, "management"), hvBuildContains(ports[j].Roles, "management")
		if mi != mj {
			return mi
		}
		if ports[i].Link != ports[j].Link {
			return ports[i].Link
		}
		return hvBuildDeviceLess(ports[i].Device, ports[j].Device)
	})
	return ports
}

// hvBuildFirstBootSuggest fills every field that is empty or still the
// application's suggestion, with the reason for each.
func hvBuildFirstBootSuggest(plan hvBuildPlan, nodeName string, env hvBuildFirstBootEnv) (hvBuildFirstBoot, map[string]string, []hvBuildFirstBootPort, *hvBuildESXiLayout, error) {
	node, ok := hvBuildFirstBootNode(plan, nodeName)
	if !ok {
		return hvBuildFirstBoot{}, nil, nil, nil, fmt.Errorf("%s is not a node of this plan", nodeName)
	}
	fb := hvBuildFirstBootFor(plan, node)
	fb.Node = nodeName
	why := map[string]string{}
	suggested, mine := map[string]bool{}, map[string]bool{}
	keep := []string{}
	for _, key := range fb.Suggested {
		if strings.HasPrefix(key, "!") {
			// "!key" is a value the operator set: never filled again, even
			// when they cleared it.
			mine[key[1:]] = true
			keep = append(keep, key)
		} else {
			suggested[key] = true
		}
	}
	set := func(key string, empty bool, apply func() bool, reason string) {
		if mine[key] || (!empty && !suggested[key]) {
			return
		}
		if apply() {
			why[key] = reason
			keep = append(keep, key)
		}
	}
	layout := hvBuildLayoutFor(plan, node.ESXi)
	ports := hvBuildFirstBootPortsOf(layout)
	var mgmt *hvBuildLayoutVMK
	if layout != nil {
		for index := range layout.VMkernel {
			if layout.VMkernel[index].Role == "management" && mgmt == nil {
				mgmt = &layout.VMkernel[index]
			}
		}
	}
	from := ""
	if layout != nil {
		from = " under ESXi (" + layout.Host + ", layout read " + layout.SavedAt.Local().Format("2006-01-02 15:04") + ")"
	}

	set("computerName", fb.ComputerName == "", func() bool {
		name := strings.TrimSpace(node.Name)
		if hvBuildNetBIOSPattern.MatchString(name) && !hvBuildAllDigits(name) {
			fb.ComputerName = strings.ToUpper(name)
			return true
		}
		return false
	}, "The node's name in this plan.")
	set("mac", fb.MAC == "", func() bool {
		for _, port := range ports {
			if hvBuildContains(port.Roles, "management") {
				fb.MAC = port.MAC
				why["macDevice"] = port.Device
				return true
			}
		}
		return false
	}, "The port that carried management"+from+".")
	if fb.MAC != "" && why["mac"] != "" {
		for _, port := range ports {
			if strings.EqualFold(port.MAC, fb.MAC) {
				why["mac"] = "Was " + port.Device + hvBuildParen(port.Switch) + ", the port that carried management" + from + "."
			}
		}
	}
	set("ip", fb.IP == "", func() bool {
		if mgmt != nil && mgmt.IP != "" {
			fb.IP = mgmt.IP
			return true
		}
		if strings.Contains(node.ManagementIP, "/") {
			fb.IP = node.ManagementIP
			return true
		}
		return false
	}, "The management address the host had"+from+": a rebuilt server keeps it.")
	set("gateway", fb.Gateway == "", func() bool {
		if layout != nil && net.ParseIP(layout.Gateway).To4() != nil {
			fb.Gateway = layout.Gateway
			return true
		}
		return false
	}, "The default gateway"+from+".")
	set("dns", len(fb.DNS) == 0, func() bool {
		if layout != nil && len(layout.DNSServers) > 0 {
			fb.DNS = append([]string{}, layout.DNSServers...)
			if len(fb.DNS) > 4 {
				fb.DNS = fb.DNS[:4]
			}
			return true
		}
		return false
	}, "The DNS servers"+from+".")
	set("vlan", fb.VLAN == "", func() bool {
		for _, sw := range plan.Switches {
			if sw.ManagementOS && hvBuildVLAN(sw.ManagementVLAN) != "" {
				fb.VLAN = hvBuildVLAN(sw.ManagementVLAN)
				why["vlanFrom"] = "switch"
				return true
			}
		}
		if mgmt != nil && mgmt.VLAN != "" {
			fb.VLAN = mgmt.VLAN
			return true
		}
		return false
	}, "The management VLAN"+from+".")
	if why["vlanFrom"] == "switch" {
		why["vlan"] = "The plan's management VLAN. The port is tagged at first boot so the node answers at once; the network step moves the tag to the switch's management adapter when it makes the switch."
		delete(why, "vlanFrom")
	}
	set("timeZone", fb.TimeZone == "", func() bool {
		if hvBuildTimeZonePattern.MatchString(env.LocalTimeZone) {
			fb.TimeZone = env.LocalTimeZone
			return true
		}
		return false
	}, "This computer's time zone. Cluster nodes should all use the same one.")
	set("locale", fb.Locale == "", func() bool { fb.Locale = "en-US"; return true }, "English (United States) setup and keyboard.")
	set("imageIndex", fb.ImageIndex == 0, func() bool { fb.ImageIndex = 4; return true }, "Datacenter with the Desktop Experience: unlimited Windows Server VMs on the host. Choose Standard if that is what you are licensed for.")
	set("firmware", fb.Firmware == "", func() bool { fb.Firmware = "uefi"; return true }, "Servers that ran ESXi 7 or later boot with UEFI.")
	set("domain", fb.Domain == "", func() bool {
		if hvBuildDomainPattern.MatchString(env.LocalDomain) {
			fb.Domain = strings.ToLower(env.LocalDomain)
			return true
		}
		return false
	}, "The domain this computer is in.")
	set("joinDomain", !fb.JoinDomain, func() bool {
		if plan.Cluster.Enabled && fb.Domain != "" && !fb.JoinDomain {
			fb.JoinDomain = true
			return true
		}
		return false
	}, "Cluster nodes must be in the domain. The join is prepared on this computer with your sign-in (offline domain join), so no account or password goes on the media.")
	set("folder", fb.Folder == "", func() bool {
		if env.OutputRoot != "" {
			fb.Folder = strings.TrimRight(env.OutputRoot, `\/`) + `\HyperV-Build-FirstBoot`
			return true
		}
		return false
	}, "The application's output folder. Choose a share the server's iDRAC or iLO can reach to attach it from there.")
	fb.Suggested = keep
	fb.MAC = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(fb.MAC), ":", "-"))
	return fb, why, ports, layout, nil
}

func hvBuildAllDigits(value string) bool {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return value != ""
}

// hvBuildFirstBootCheck lists what blocks a build and what to know.
func hvBuildFirstBootCheck(plan hvBuildPlan, fb hvBuildFirstBoot) (blocks, notes []string) {
	node, ok := hvBuildFirstBootNode(plan, fb.Node)
	if !ok {
		return []string{fb.Node + " is not a node of this plan."}, nil
	}
	if node.ExistingHost {
		blocks = append(blocks, fb.Node+" already runs Hyper-V; installing Windows on it again would erase it.")
	}
	if !hvBuildNetBIOSPattern.MatchString(fb.ComputerName) || hvBuildAllDigits(fb.ComputerName) {
		blocks = append(blocks, "Type a computer name of 1 to 15 letters, digits and hyphens, not only digits.")
	}
	if !hvBuildMACPattern.MatchString(fb.MAC) {
		blocks = append(blocks, "Choose the management port (its MAC address, such as 00-1A-2B-3C-4D-5E).")
	}
	ip, prefix, err := parseIPv4WithMask(fb.IP)
	if err != nil {
		blocks = append(blocks, "Type the management address with its subnet mask, such as 10.0.20.11 / 255.255.255.0.")
	} else if prefix < 8 || prefix > 30 {
		blocks = append(blocks, "The management subnet mask must be between 255.0.0.0 and 255.255.255.252.")
	}
	gateway := net.ParseIP(strings.TrimSpace(fb.Gateway)).To4()
	if gateway == nil {
		blocks = append(blocks, "Type the default gateway.")
	} else if err == nil {
		_, subnet, _ := net.ParseCIDR(ip + "/" + strconv.Itoa(prefix))
		if subnet != nil && !subnet.Contains(gateway) {
			blocks = append(blocks, "The gateway "+gateway.String()+" is not in the management subnet "+ipMaskText(subnet.String())+".")
		}
		if gateway.String() == ip {
			blocks = append(blocks, "The gateway cannot be the server's own address.")
		}
	}
	if len(fb.DNS) == 0 || len(fb.DNS) > 4 {
		blocks = append(blocks, "Type one to four DNS servers.")
	}
	for _, dns := range fb.DNS {
		if net.ParseIP(strings.TrimSpace(dns)).To4() == nil {
			blocks = append(blocks, strconv.Quote(dns)+" is not an IPv4 DNS server address.")
		}
	}
	if fb.VLAN != "" && hvBuildVLAN(fb.VLAN) == "" {
		blocks = append(blocks, "The management VLAN must be a number from 1 to 4094, or empty for untagged.")
	}
	if !hvBuildTimeZonePattern.MatchString(fb.TimeZone) {
		blocks = append(blocks, "Choose the time zone (its Windows name, such as Eastern Standard Time).")
	}
	if !hvBuildLocalePattern.MatchString(fb.Locale) {
		blocks = append(blocks, "Choose the language and keyboard, such as en-US.")
	}
	if hvBuildFirstBootEditions[fb.ImageIndex] == "" && (fb.ImageIndex < 1 || fb.ImageIndex > 16) {
		blocks = append(blocks, "Choose the Windows Server edition.")
	}
	if fb.Firmware != "uefi" && fb.Firmware != "bios" {
		blocks = append(blocks, "Choose UEFI or BIOS.")
	}
	if fb.InstallDisk < 0 || fb.InstallDisk > 31 {
		blocks = append(blocks, "The install disk number must be from 0 to 31.")
	}
	if fb.JoinDomain {
		if !hvBuildDomainPattern.MatchString(fb.Domain) {
			blocks = append(blocks, "Type the domain's full DNS name, such as corp.example.com.")
		}
		if fb.OU != "" && !hvBuildOUPattern.MatchString(fb.OU) {
			blocks = append(blocks, "Type the organizational unit as a distinguished name, such as OU=Hyper-V,DC=corp,DC=example,DC=com, or leave it empty.")
		}
	} else if plan.Cluster.Enabled {
		notes = append(notes, "The node is not joined to a domain at first boot; a cluster needs it. Join it yourself before the cluster steps.")
	}
	if _, err := cleanOutputRootChoice(fb.Folder); err != nil {
		blocks = append(blocks, "Answer ISO folder: "+err.Error())
	}
	if fb.WindowsSHA256 != "" && !hvBuildSHA256Pattern.MatchString(strings.ToLower(fb.WindowsSHA256)) {
		blocks = append(blocks, "The expected SHA-256 of the Windows ISO must be 64 hexadecimal characters.")
	}
	for _, media := range []string{fb.WindowsISO, fb.WindowsMedia, fb.AnswerMedia} {
		if media != "" && !hvBuildMediaPattern.MatchString(media) && !(media == fb.WindowsISO && hvBuildLocalPath(media)) {
			blocks = append(blocks, strconv.Quote(media)+" is not a UNC path (\\\\server\\share\\file.iso) or an http(s) address.")
		}
	}
	if fb.EraseDisk {
		notes = append(notes, fmt.Sprintf("Setup erases disk %d of the server without asking. Before you start, unmap or disconnect any SAN LUN the server can see (Fibre Channel LUNs show up during setup), or the wrong disk may be number %d.", fb.InstallDisk, fb.InstallDisk))
	} else {
		notes = append(notes, "Setup stops at the disk page so you choose where Windows goes; tick Erase the install disk to make it fully hands-off.")
	}
	if fb.VLAN != "" {
		notes = append(notes, "The management port is tagged with VLAN "+fb.VLAN+" at first boot: its switch port must carry VLAN "+fb.VLAN+" tagged. When the network step makes a switch on this port it moves the tag to the switch's management adapter.")
	}
	notes = append(notes, "The answer ISO holds the local Administrator password"+map[bool]string{true: " and the computer's domain join data", false: ""}[fb.JoinDomain]+": keep it where only administrators can read it and delete it once the server is built.")
	return blocks, notes
}

// hvBuildLocalPath says a value is a full local path (C:\...).
func hvBuildLocalPath(value string) bool {
	return len(value) > 3 && ((value[0] >= 'A' && value[0] <= 'Z') || (value[0] >= 'a' && value[0] <= 'z')) && value[1] == ':' && value[2] == '\\' && !strings.ContainsAny(value[3:], "\x00\"<>|*?:")
}

func hvBuildXML(value string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(value))
	return b.String()
}

// hvBuildUnattendPassword is how Windows Setup stores a password that is
// not plain text: Base64 of UTF-16LE(password + "AdministratorPassword").
// It only hides the text; the ISO must be kept private.
func hvBuildUnattendPassword(password string) string {
	units := utf16.Encode([]rune(password + "AdministratorPassword"))
	raw := make([]byte, len(units)*2)
	for i, unit := range units {
		raw[i*2] = byte(unit)
		raw[i*2+1] = byte(unit >> 8)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

const hvBuildUnattendComponent = `processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS" xmlns:wcm="http://schemas.microsoft.com/WMIConfig/2002/State" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"`

// hvBuildCopyScriptsCommand copies the first boot scripts from the answer
// media (found by its folder, whatever drive letter it got) into
// %WINDIR%\Setup\Scripts, where Windows runs SetupComplete.cmd once.
const hvBuildCopyScriptsCommand = `cmd.exe /c "for %d in (C D E F G H I J K L M N O P Q R S T U V W X Y Z) do @if exist %d:\SIMM-FirstBoot\FirstBoot.ps1 (mkdir %WINDIR%\Setup\Scripts 2>nul &amp; copy /y %d:\SIMM-FirstBoot\SetupComplete.cmd %WINDIR%\Setup\Scripts\ &amp; copy /y %d:\SIMM-FirstBoot\FirstBoot.ps1 %WINDIR%\Setup\Scripts\)"`

// hvBuildAutounattend writes Autounattend.xml. With masked set the
// password, product key and domain join data are shown as placeholders.
func hvBuildAutounattend(fb hvBuildFirstBoot, secrets hvBuildFirstBootSecrets, masked bool) string {
	var s strings.Builder
	locale := hvBuildXML(fb.Locale)
	s.WriteString(`<?xml version="1.0" encoding="utf-8"?>
<!-- Written by Server Inventory and Migration Manager for ` + hvBuildXML(fb.ComputerName) + `. It holds the local Administrator password: keep this media private and delete it once the server is built. -->
<unattend xmlns="urn:schemas-microsoft-com:unattend">
  <settings pass="windowsPE">
    <component name="Microsoft-Windows-International-Core-WinPE" ` + hvBuildUnattendComponent + `>
      <SetupUILanguage><UILanguage>` + locale + `</UILanguage></SetupUILanguage>
      <InputLocale>` + locale + `</InputLocale>
      <SystemLocale>` + locale + `</SystemLocale>
      <UILanguage>` + locale + `</UILanguage>
      <UserLocale>` + locale + `</UserLocale>
    </component>
    <component name="Microsoft-Windows-Setup" ` + hvBuildUnattendComponent + `>
`)
	windowsPartition := 2
	if fb.EraseDisk {
		fmt.Fprintf(&s, `      <DiskConfiguration>
        <Disk wcm:action="add">
          <DiskID>%d</DiskID>
          <WillWipeDisk>true</WillWipeDisk>
          <CreatePartitions>
`, fb.InstallDisk)
		if fb.Firmware == "bios" {
			s.WriteString(`            <CreatePartition wcm:action="add"><Order>1</Order><Type>Primary</Type><Size>500</Size></CreatePartition>
            <CreatePartition wcm:action="add"><Order>2</Order><Type>Primary</Type><Extend>true</Extend></CreatePartition>
          </CreatePartitions>
          <ModifyPartitions>
            <ModifyPartition wcm:action="add"><Order>1</Order><PartitionID>1</PartitionID><Format>NTFS</Format><Label>System Reserved</Label><Active>true</Active></ModifyPartition>
            <ModifyPartition wcm:action="add"><Order>2</Order><PartitionID>2</PartitionID><Format>NTFS</Format><Label>Windows</Label><Letter>C</Letter></ModifyPartition>
          </ModifyPartitions>
`)
		} else {
			windowsPartition = 3
			s.WriteString(`            <CreatePartition wcm:action="add"><Order>1</Order><Type>EFI</Type><Size>260</Size></CreatePartition>
            <CreatePartition wcm:action="add"><Order>2</Order><Type>MSR</Type><Size>16</Size></CreatePartition>
            <CreatePartition wcm:action="add"><Order>3</Order><Type>Primary</Type><Extend>true</Extend></CreatePartition>
          </CreatePartitions>
          <ModifyPartitions>
            <ModifyPartition wcm:action="add"><Order>1</Order><PartitionID>1</PartitionID><Format>FAT32</Format><Label>System</Label></ModifyPartition>
            <ModifyPartition wcm:action="add"><Order>2</Order><PartitionID>3</PartitionID><Format>NTFS</Format><Label>Windows</Label><Letter>C</Letter></ModifyPartition>
          </ModifyPartitions>
`)
		}
		s.WriteString(`        </Disk>
      </DiskConfiguration>
`)
	}
	fmt.Fprintf(&s, `      <ImageInstall>
        <OSImage>
          <InstallFrom><MetaData wcm:action="add"><Key>/IMAGE/INDEX</Key><Value>%d</Value></MetaData></InstallFrom>
`, fb.ImageIndex)
	if fb.EraseDisk {
		fmt.Fprintf(&s, "          <InstallTo><DiskID>%d</DiskID><PartitionID>%d</PartitionID></InstallTo>\n", fb.InstallDisk, windowsPartition)
	}
	s.WriteString(`        </OSImage>
      </ImageInstall>
      <UserData>
        <AcceptEula>true</AcceptEula>
`)
	if secrets.ProductKey != "" {
		key := secrets.ProductKey
		if masked {
			key = "XXXXX-XXXXX-XXXXX-XXXXX-" + key[len(key)-5:]
		}
		s.WriteString("        <ProductKey><Key>" + hvBuildXML(key) + "</Key><WillShowUI>OnError</WillShowUI></ProductKey>\n")
	}
	s.WriteString(`      </UserData>
    </component>
  </settings>
  <settings pass="specialize">
    <component name="Microsoft-Windows-Shell-Setup" ` + hvBuildUnattendComponent + `>
      <ComputerName>` + hvBuildXML(fb.ComputerName) + `</ComputerName>
      <TimeZone>` + hvBuildXML(fb.TimeZone) + `</TimeZone>
    </component>
`)
	if fb.JoinDomain {
		blob := secrets.JoinBlob
		if masked {
			blob = hvBuildFirstBootJoinHint
		}
		s.WriteString(`    <component name="Microsoft-Windows-UnattendedJoin" ` + hvBuildUnattendComponent + `>
      <Identification>
        <Provisioning><AccountData>` + hvBuildXML(blob) + `</AccountData></Provisioning>
      </Identification>
    </component>
`)
	}
	if !fb.NoRDP {
		s.WriteString(`    <component name="Microsoft-Windows-TerminalServices-LocalSessionManager" ` + hvBuildUnattendComponent + `>
      <fDenyTSConnections>false</fDenyTSConnections>
    </component>
    <component name="Microsoft-Windows-TerminalServices-RDP-WinStationExtensions" ` + hvBuildUnattendComponent + `>
      <UserAuthentication>1</UserAuthentication>
    </component>
`)
	}
	s.WriteString(`    <component name="Microsoft-Windows-ServerManager-SvrMgrNc" ` + hvBuildUnattendComponent + `>
      <DoNotOpenServerManagerAtLogon>true</DoNotOpenServerManagerAtLogon>
    </component>
    <component name="Microsoft-Windows-Deployment" ` + hvBuildUnattendComponent + `>
      <RunSynchronous>
        <RunSynchronousCommand wcm:action="add">
          <Order>1</Order>
          <Description>Copy the first boot scripts from the answer media</Description>
          <Path>` + hvBuildCopyScriptsCommand + `</Path>
        </RunSynchronousCommand>
      </RunSynchronous>
    </component>
  </settings>
  <settings pass="oobeSystem">
    <component name="Microsoft-Windows-International-Core" ` + hvBuildUnattendComponent + `>
      <InputLocale>` + locale + `</InputLocale>
      <SystemLocale>` + locale + `</SystemLocale>
      <UILanguage>` + locale + `</UILanguage>
      <UserLocale>` + locale + `</UserLocale>
    </component>
    <component name="Microsoft-Windows-Shell-Setup" ` + hvBuildUnattendComponent + `>
      <UserAccounts>
        <AdministratorPassword>
`)
	if masked {
		s.WriteString("          <Value>" + hvBuildFirstBootMasked + "</Value>\n")
	} else {
		s.WriteString("          <Value>" + hvBuildUnattendPassword(secrets.AdminPassword) + "</Value>\n")
	}
	s.WriteString(`          <PlainText>false</PlainText>
        </AdministratorPassword>
      </UserAccounts>
      <OOBE>
        <HideEULAPage>true</HideEULAPage>
      </OOBE>
      <TimeZone>` + hvBuildXML(fb.TimeZone) + `</TimeZone>
    </component>
  </settings>
</unattend>
`)
	return s.String()
}

// hvBuildSetupComplete is SetupComplete.cmd: it runs FirstBoot.ps1 once,
// visibly named, with no hidden window or encoded command.
func hvBuildSetupComplete(fb hvBuildFirstBoot) string {
	return "@echo off\r\n" +
		"rem Written by Server Inventory and Migration Manager for " + fb.ComputerName + ".\r\n" +
		"rem Windows runs this once, as SYSTEM, at the end of setup. It runs FirstBoot.ps1 beside it.\r\n" +
		"\"%WINDIR%\\System32\\WindowsPowerShell\\v1.0\\powershell.exe\" -NoProfile -NonInteractive -ExecutionPolicy RemoteSigned -File \"%WINDIR%\\Setup\\Scripts\\FirstBoot.ps1\" >> \"%WINDIR%\\Setup\\Scripts\\SIMM-FirstBoot.log\" 2>&1\r\n"
}

// hvBuildFirstBootScript is FirstBoot.ps1. Every value goes through
// vmPSQuote. It writes SIMM-FirstBoot.json beside it, which the network
// step reads to move the management VLAN tag off the port.
func hvBuildFirstBootScript(fb hvBuildFirstBoot) string {
	ip, prefix, _ := parseIPv4WithMask(fb.IP)
	vlan, _ := strconv.Atoi(hvBuildVLAN(fb.VLAN))
	dns := []string{}
	for _, d := range fb.DNS {
		dns = append(dns, vmPSQuote(strings.TrimSpace(d)))
	}
	var s strings.Builder
	fmt.Fprintf(&s, `# Written by Server Inventory and Migration Manager for %s.
# Windows runs this once, as SYSTEM, from SetupComplete.cmd at the end of setup.
# It changes only this server: its management port, Remote Desktop, WinRM and
# the iSCSI initiator service. Its record is SIMM-FirstBoot.json beside it.
$ErrorActionPreference = 'Continue'
$node = %s
$mac = %s
$ip = %s
$prefix = %d
$gateway = %s
$dns = @(%s)
$vlan = %d
$rdp = %s
$winrm = %s
$iscsi = %s
$record = @{ node = $node; mac = $mac; startedAt = (Get-Date).ToString('o'); steps = @(); vlanOnPort = ''; adapter = ''; initiator = '' }
function Step([string]$Name, [string]$Status, [string]$Detail) {
    [Console]::Out.WriteLine((Get-Date).ToString('s') + ' ' + $Name + ': ' + $Status + ' ' + $Detail)
    $script:record.steps += @(@{ name = $Name; status = $Status; detail = $Detail })
}
$adapter = $null
for ($i = 0; $i -lt 60 -and -not $adapter; $i++) {
    $adapter = Get-NetAdapter -Physical -ErrorAction SilentlyContinue | Where-Object { $_.MacAddress -eq $mac } | Select-Object -First 1
    if (-not $adapter) { Start-Sleep -Seconds 2 }
}
if (-not $adapter) {
    $seen = (Get-NetAdapter -Physical -ErrorAction SilentlyContinue | ForEach-Object { $_.Name + ' ' + $_.MacAddress }) -join ', '
    Step 'Management port' 'failed' ('No physical adapter has the MAC address ' + $mac + '. Adapters: ' + $seen)
} else {
    $name = [string]$adapter.Name
    $record.adapter = $name
    Step 'Management port' 'done' ($name + ' (' + $adapter.InterfaceDescription + ')')
    if ($vlan -gt 0) {
        try {
            $property = Get-NetAdapterAdvancedProperty -Name $name -RegistryKeyword 'VlanID' -ErrorAction Stop
            if ([string]$property.RegistryValue -ne [string]$vlan) { Set-NetAdapterAdvancedProperty -Name $name -RegistryKeyword 'VlanID' -RegistryValue ([string]$vlan) -ErrorAction Stop }
            $record.vlanOnPort = $mac
            Step 'VLAN' 'done' ('tagged with VLAN ' + $vlan)
        } catch { Step 'VLAN' 'failed' ('the adapter driver has no VLAN ID setting (' + $_.Exception.Message + '): make VLAN ' + $vlan + ' the untagged VLAN of its switch port') }
        for ($i = 0; $i -lt 30; $i++) { $a = Get-NetAdapter -Name $name -ErrorAction SilentlyContinue; if ($a -and [string]$a.Status -eq 'Up') { break }; Start-Sleep -Seconds 1 }
    }
    try {
        $index = [int]$adapter.ifIndex
        Set-NetIPInterface -InterfaceIndex $index -AddressFamily IPv4 -Dhcp Disabled -ErrorAction Stop
        $have = Get-NetIPAddress -InterfaceIndex $index -AddressFamily IPv4 -ErrorAction SilentlyContinue | Where-Object { $_.IPAddress -eq $ip }
        if (-not $have) { New-NetIPAddress -InterfaceIndex $index -AddressFamily IPv4 -IPAddress $ip -PrefixLength $prefix -DefaultGateway $gateway -ErrorAction Stop | Out-Null }
        Set-DnsClientServerAddress -InterfaceIndex $index -ServerAddresses $dns -ErrorAction Stop
        Step 'Address' 'done' ($ip + '/' + $prefix + ', gateway ' + $gateway + ', DNS ' + ($dns -join ', '))
    } catch { Step 'Address' 'failed' $_.Exception.Message }
    $answered = $false
    for ($i = 0; $i -lt 10 -and -not $answered; $i++) { $answered = Test-Connection -ComputerName $gateway -Count 1 -Quiet -ErrorAction SilentlyContinue; if (-not $answered) { Start-Sleep -Seconds 3 } }
    if ($answered) { Step 'Gateway' 'done' ($gateway + ' answers') } else { Step 'Gateway' 'warning' ($gateway + ' does not answer ping (check the VLAN and the switch port, or the gateway may not answer ping)') }
}
if ($rdp) {
    try {
        Set-ItemProperty -Path 'HKLM:\System\CurrentControlSet\Control\Terminal Server' -Name 'fDenyTSConnections' -Value 0 -ErrorAction Stop
        Enable-NetFirewallRule -Name 'RemoteDesktop-UserMode-In-TCP', 'RemoteDesktop-UserMode-In-UDP' -ErrorAction Stop
        Step 'Remote Desktop' 'done' 'on, with Network Level Authentication'
    } catch { Step 'Remote Desktop' 'failed' $_.Exception.Message }
}
if ($winrm) {
    try {
        Enable-PSRemoting -Force -SkipNetworkProfileCheck -ErrorAction Stop | Out-Null
        Enable-NetFirewallRule -Name 'WINRM-HTTP-In-TCP' -ErrorAction SilentlyContinue
        Step 'WinRM' 'done' 'PowerShell remoting is on'
    } catch { Step 'WinRM' 'failed' $_.Exception.Message }
}
if ($iscsi) {
    try {
        Set-Service -Name MSiSCSI -StartupType Automatic -ErrorAction Stop
        Start-Service -Name MSiSCSI -ErrorAction Stop
        $port = Get-InitiatorPort -ErrorAction SilentlyContinue | Where-Object { [string]$_.ConnectionType -eq 'iSCSI' } | Select-Object -First 1
        if ($port) { $record.initiator = [string]$port.NodeAddress }
        Step 'iSCSI initiator' 'done' ('service starts automatically; initiator name ' + $record.initiator)
    } catch { Step 'iSCSI initiator' 'failed' $_.Exception.Message }
}
$record.finishedAt = (Get-Date).ToString('o')
$record | ConvertTo-Json -Depth 4 | Set-Content -Path (Join-Path $PSScriptRoot 'SIMM-FirstBoot.json') -Encoding UTF8
`, fb.ComputerName, vmPSQuote(fb.ComputerName), vmPSQuote(fb.MAC), vmPSQuote(ip), prefix, vmPSQuote(strings.TrimSpace(fb.Gateway)), strings.Join(dns, ", "), vlan, psBool(!fb.NoRDP), psBool(!fb.NoWinRM), psBool(!fb.NoISCSI))
	return s.String()
}

func hvBuildFirstBootReadme(fb hvBuildFirstBoot) string {
	edition := hvBuildFirstBootEditions[fb.ImageIndex]
	if edition == "" {
		edition = "image " + strconv.Itoa(fb.ImageIndex)
	}
	lines := []string{
		"Hands-off first boot for " + fb.ComputerName + ", written by Server Inventory and Migration Manager.",
		"",
		"Attach this ISO beside the Windows Server ISO and start the server from the Windows Server ISO.",
		"Windows Setup reads Autounattend.xml from this disc: " + edition + ", disk " + strconv.Itoa(fb.InstallDisk) + map[bool]string{true: " (erased)", false: " (Setup asks)"}[fb.EraseDisk] + ".",
		"At the end of setup Windows runs SIMM-FirstBoot\\SetupComplete.cmd once, which runs FirstBoot.ps1:",
		"  management port " + fb.MAC + ", address " + ipMaskText(fb.IP) + ", gateway " + fb.Gateway + ", DNS " + strings.Join(fb.DNS, ", ") + map[bool]string{true: ", VLAN " + fb.VLAN, false: ""}[fb.VLAN != ""] + ".",
		"Its record is C:\\Windows\\Setup\\Scripts\\SIMM-FirstBoot.json and SIMM-FirstBoot.log.",
		"",
		"This disc holds the local Administrator password" + map[bool]string{true: " and the computer's domain join data", false: ""}[fb.JoinDomain] + ".",
		"Keep it where only administrators can read it and delete it once the server is built.",
	}
	return strings.Join(lines, "\r\n") + "\r\n"
}

// hvBuildFirstBootFiles are the files of the answer ISO.
func hvBuildFirstBootFiles(fb hvBuildFirstBoot, secrets hvBuildFirstBootSecrets, masked bool) []hvBuildFirstBootFile {
	return []hvBuildFirstBootFile{
		{Path: "Autounattend.xml", Text: hvBuildAutounattend(fb, secrets, masked)},
		{Path: hvBuildFirstBootFolder + "/SetupComplete.cmd", Text: hvBuildSetupComplete(fb)},
		{Path: hvBuildFirstBootFolder + "/FirstBoot.ps1", Text: hvBuildFirstBootScript(fb)},
		{Path: hvBuildFirstBootFolder + "/README.txt", Text: hvBuildFirstBootReadme(fb)},
	}
}

// hvBuildFirstBootChanges says what a build does.
func hvBuildFirstBootChanges(fb hvBuildFirstBoot) []string {
	changes := []string{}
	if fb.JoinDomain {
		account := "Create the computer account " + fb.ComputerName + " in " + fb.Domain
		if fb.OU != "" {
			account += " (" + fb.OU + ")"
		}
		account += " with your sign-in (djoin.exe /provision on this computer)"
		if fb.ReuseAccount {
			account += "; an existing account of that name is reused and its password reset"
		}
		changes = append(changes, account+".")
	}
	changes = append(changes, "Write the answer ISO "+hvBuildFirstBootISOName(fb)+" in "+fb.Folder+" (a new file; an existing file is never replaced).")
	return changes
}

func hvBuildFirstBootISOName(fb hvBuildFirstBoot) string {
	return "SIMM-FirstBoot-" + fb.ComputerName + ".iso"
}

// hvBuildFirstBootHashOf ties an approval to exactly what was previewed.
func hvBuildFirstBootHashOf(files []hvBuildFirstBootFile, changes []string) string {
	h := sha256.New()
	for _, file := range files {
		h.Write([]byte(file.Path + "\n" + file.Text + "\n"))
	}
	h.Write([]byte(strings.Join(changes, "\n")))
	return hex.EncodeToString(h.Sum(nil))
}

// hvBuildFirstBootPreviewFor builds the preview of one node.
func hvBuildFirstBootPreviewFor(plan hvBuildPlan, node string, env hvBuildFirstBootEnv) (hvBuildFirstBootPreview, error) {
	fb, why, ports, layout, err := hvBuildFirstBootSuggest(plan, node, env)
	if err != nil {
		return hvBuildFirstBootPreview{}, err
	}
	preview := hvBuildFirstBootPreview{FirstBoot: fb, Why: why, Ports: ports, Files: []hvBuildFirstBootFile{}, Changes: []string{}}
	if layout != nil {
		preview.Layout = layout.Host
	}
	preview.Blocks, preview.Notes = hvBuildFirstBootCheck(plan, fb)
	if preview.Blocks == nil {
		preview.Blocks = []string{}
	}
	if layout == nil {
		preview.Notes = append([]string{"No ESXi network layout is saved for this node, so its management port, address, gateway and DNS servers could not be filled in: type them."}, preview.Notes...)
	}
	if len(preview.Blocks) > 0 {
		return preview, nil
	}
	// The product key is optional and typed at build, so the preview (and
	// its hash) shows the files without it.
	preview.Files = hvBuildFirstBootFiles(fb, hvBuildFirstBootSecrets{}, true)
	preview.Changes = hvBuildFirstBootChanges(fb)
	preview.Hash = hvBuildFirstBootHashOf(preview.Files, preview.Changes)
	return preview, nil
}

// hvBuildFirstBootCheckSecrets checks the typed values of a build.
func hvBuildFirstBootCheckSecrets(fb hvBuildFirstBoot, secrets *hvBuildFirstBootSecrets) error {
	if len(secrets.AdminPassword) < 8 || len(secrets.AdminPassword) > 127 || strings.ContainsAny(secrets.AdminPassword, "\x00\r\n") {
		return errors.New("Type a local Administrator password of 8 to 127 characters (Windows also needs three of: upper case, lower case, digits, symbols).")
	}
	kinds := 0
	for _, test := range []func(rune) bool{func(r rune) bool { return r >= 'A' && r <= 'Z' }, func(r rune) bool { return r >= 'a' && r <= 'z' }, func(r rune) bool { return r >= '0' && r <= '9' }, func(r rune) bool { return !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9') }} {
		for _, r := range secrets.AdminPassword {
			if test(r) {
				kinds++
				break
			}
		}
	}
	if kinds < 3 {
		return errors.New("Windows refuses that Administrator password: use three of upper case, lower case, digits and symbols.")
	}
	if strings.Contains(strings.ToLower(secrets.AdminPassword), strings.ToLower(fb.ComputerName)) || strings.Contains(strings.ToLower(secrets.AdminPassword), "administrator") {
		return errors.New("Windows refuses an Administrator password that contains the computer name or the account name.")
	}
	secrets.ProductKey = strings.ToUpper(strings.TrimSpace(secrets.ProductKey))
	if secrets.ProductKey != "" && !hvBuildProductKeyPattern.MatchString(secrets.ProductKey) {
		return errors.New("Type the product key as XXXXX-XXXXX-XXXXX-XXXXX-XXXXX, or leave it empty.")
	}
	if fb.JoinDomain && !hvBuildJoinBlobOK(secrets.JoinBlob) {
		return errors.New("djoin.exe did not give domain join data for this computer.")
	}
	return nil
}

// hvBuildDecodeJoinBlob reads djoin.exe's save file: UTF-16LE text with a
// byte order mark (or plain text), one Base64 blob, perhaps NUL-terminated.
func hvBuildDecodeJoinBlob(data []byte) (string, error) {
	text := ""
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		units := make([]uint16, 0, len(data)/2)
		for i := 2; i+1 < len(data); i += 2 {
			units = append(units, uint16(data[i])|uint16(data[i+1])<<8)
		}
		text = string(utf16.Decode(units))
	} else {
		text = string(data)
	}
	text = strings.TrimSpace(strings.Trim(text, "\x00 \r\n\t"))
	if !hvBuildJoinBlobOK(text) {
		return "", errors.New("the domain join data from djoin.exe is not in the expected form")
	}
	return text, nil
}

// hvBuildDjoinArgs are djoin.exe's arguments for one computer.
func hvBuildDjoinArgs(fb hvBuildFirstBoot, saveFile string) []string {
	args := []string{"/provision", "/domain", fb.Domain, "/machine", fb.ComputerName, "/savefile", saveFile}
	if fb.OU != "" {
		args = append(args, "/machineou", fb.OU)
	}
	if fb.ReuseAccount {
		args = append(args, "/reuse")
	}
	return args
}

// hvBuildCleanFirstBoots keeps first boot settings of nodes that are in the
// plan, cleaned.
func hvBuildCleanFirstBoots(plan *hvBuildPlan) {
	clean := []hvBuildFirstBoot{}
	seen := map[string]bool{}
	for _, fb := range plan.FirstBoot {
		if _, ok := hvBuildFirstBootNode(*plan, fb.Node); !ok || seen[strings.ToLower(fb.Node)] || len(clean) >= 64 {
			continue
		}
		seen[strings.ToLower(fb.Node)] = true
		fb.MAC = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(fb.MAC), ":", "-"))
		fb.WindowsSHA256 = strings.ToLower(strings.TrimSpace(fb.WindowsSHA256))
		if len(fb.DNS) > 4 {
			fb.DNS = fb.DNS[:4]
		}
		fb.Suggested = hvBuildCleanSuggested(fb.Suggested)
		clean = append(clean, fb)
	}
	plan.FirstBoot = clean
}

// hvBuildJoinBlobOK says text looks like djoin.exe's base64 join data.
func hvBuildJoinBlobOK(text string) bool {
	return len(text) >= 100 && len(text) <= 65536 && hvBuildJoinBlobPattern.MatchString(text)
}
