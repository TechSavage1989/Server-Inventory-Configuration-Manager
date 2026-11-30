package main

// Facts the checks judge (rule 99). Build-HyperVHost.ps1's Check mode reads
// them from each computer over WinRM and writes them in this shape; nothing
// it reads changes anything. Fields a computer cannot answer stay empty and
// the reason is in Warnings, so a check can say "not read" instead of
// guessing.

// hvCheckNode is one computer as the Check mode read it.
type hvCheckNode struct {
	Computer string `json:"computer"`
	// Reached is false when the computer did not answer; Error says why.
	Reached bool   `json:"reached"`
	Error   string `json:"error,omitempty"`

	Identity hvCheckIdentity `json:"identity"`
	ISCSI    hvCheckISCSI    `json:"iscsi"`
	Adapters []hvCheckNIC    `json:"adapters"`
	HostNICs []hvCheckNIC    `json:"hostNics"`
	Switches []hvCheckSwitch `json:"switches"`
	Reach    hvCheckReach    `json:"reach"`
	Pings    []hvCheckPing   `json:"pings"`
	Disks    []hvCheckDisk   `json:"disks"`
	MPIO     hvCheckMPIO     `json:"mpio"`
	Host     *hvCheckHost    `json:"host"`
	// ShieldedCerts and VTPMVMs as Read nodes reads them (rule 43).
	ShieldedCerts []hvBuildShieldedCert `json:"shieldedCerts"`
	VTPMVMs       []string              `json:"vtpmVMs"`
	// ClusterUser says whether the local CLIUSR account exists (a cluster
	// member has it; a node before joining does not).
	ClusterUser bool `json:"clusterUser"`
	// Tools are the Windows features check 18 (Management tools) reads.
	Tools    hvCheckTools `json:"tools"`
	Cluster  string       `json:"cluster"`
	Warnings []string     `json:"warnings"`
}

type hvCheckIdentity struct {
	Name           string `json:"name"`
	DNSHostName    string `json:"dnsHostName"`
	Domain         string `json:"domain"`
	PartOfDomain   bool   `json:"partOfDomain"`
	Caption        string `json:"caption"`
	Edition        string `json:"edition"`
	Build          int    `json:"build"`
	UBR            int    `json:"ubr"`
	DisplayVersion string `json:"displayVersion"`
	TimeZone       string `json:"timeZone"`
	Manufacturer   string `json:"manufacturer"`
	Model          string `json:"model"`
	BIOSVersion    string `json:"biosVersion"`
	BIOSDate       string `json:"biosDate"`
	CPUModel       string `json:"cpuModel"`
	Sockets        int    `json:"sockets"`
	Cores          int    `json:"cores"`
	Logical        int    `json:"logical"`
	// HyperThreading is on when there are more logical processors than
	// cores.
	HyperThreading bool `json:"hyperThreading"`
	// VBS is Win32_DeviceGuard's VirtualizationBasedSecurityStatus: 0 off,
	// 1 configured but not running, 2 running; -1 not read.
	VBS             int  `json:"vbs"`
	CredentialGuard bool `json:"credentialGuard"`
	// LastUpdate is the newest installed update (HotFixID) and its date.
	LastUpdate     string `json:"lastUpdate"`
	LastUpdateDate string `json:"lastUpdateDate"`
	PendingRestart bool   `json:"pendingRestart"`
	// BootTime is the last boot, read through a WSMan CIM session
	// (yyyy-MM-ddTHH:mm:ss, the computer's own time).
	BootTime string `json:"bootTime"`
}

type hvCheckISCSI struct {
	ServicePresent bool   `json:"servicePresent"`
	ServiceStatus  string `json:"serviceStatus"`
	StartType      string `json:"startType"`
	Initiator      string `json:"initiator"`
	Port           bool   `json:"port"`
	// Sessions lists each connection: target, initiator address, target
	// portal address and port, connected and persistent.
	Sessions []hvCheckISCSISession `json:"sessions"`
	// Logins lists each persistent login.
	Logins []hvCheckISCSILogin `json:"logins"`
}

type hvCheckISCSISession struct {
	Target        string `json:"target"`
	InitiatorIP   string `json:"initiatorIp"`
	TargetIP      string `json:"targetIp"`
	TargetPort    int    `json:"targetPort"`
	Connected     bool   `json:"connected"`
	Persistent    bool   `json:"persistent"`
	SessionID     string `json:"sessionId"`
	InitiatorPort string `json:"initiatorPort"`
}

type hvCheckISCSILogin struct {
	Target      string `json:"target"`
	TargetIP    string `json:"targetIp"`
	TargetPort  int    `json:"targetPort"`
	InitiatorIP string `json:"initiatorIp"`
	// Port is the initiator port number or name when the address is not
	// recorded.
	Port string `json:"port"`
}

// hvCheckNIC is a physical adapter (Adapters) or a host adapter on a
// virtual switch (HostNICs).
type hvCheckNIC struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	MAC         string   `json:"mac"`
	Status      string   `json:"status"`
	SpeedMb     int      `json:"speedMb"`
	IPs         []string `json:"ips"`
	APIPA       []string `json:"apipa"`
	DHCP        bool     `json:"dhcp"`
	DHCPServer  string   `json:"dhcpServer"`
	MTU         int      `json:"mtu"`
	// Jumbo is the *JumboPacket value, -1 when the driver has none.
	Jumbo       int    `json:"jumbo"`
	VLAN        int    `json:"vlan"`
	Switch      string `json:"switch"`
	SwitchBound bool   `json:"switchBound"`
	Gateway     bool   `json:"gateway"`
}

type hvCheckSwitch struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Embedded bool     `json:"embedded"`
	Adapters []string `json:"adapters"`
	// LoadBalancing is the SET team's algorithm.
	LoadBalancing string `json:"loadBalancing"`
	ManagementOS  bool   `json:"managementOs"`
}

// hvCheckReach is the node's view of its management network.
type hvCheckReach struct {
	// Address is the address (with prefix) on the adapter holding the
	// default route, Adapter its name; Expected is the management address
	// the plan names and Held whether the node holds it.
	Adapter     string             `json:"adapter"`
	Expected    string             `json:"expected"`
	Held        bool               `json:"held"`
	Address     string             `json:"address"`
	Gateway     string             `json:"gateway"`
	GatewayOK   bool               `json:"gatewayOk"`
	Domain      string             `json:"domain"`
	DNSServers  []string           `json:"dnsServers"`
	SRVRecords  []string           `json:"srvRecords"`
	SRVError    string             `json:"srvError"`
	DCs         []hvCheckReachable `json:"dcs"`
	ClusterAddr []hvCheckReachable `json:"clusterAddr"`
}

type hvCheckReachable struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Note string `json:"note,omitempty"`
}

// hvCheckPing is one don't-fragment ping the node sent (check 7).
type hvCheckPing struct {
	From string `json:"from"`
	To   string `json:"to"`
	Size int    `json:"size"`
	OK   bool   `json:"ok"`
	Note string `json:"note,omitempty"`
}

type hvCheckDisk struct {
	Number     int    `json:"number"`
	Name       string `json:"name"`
	Serial     string `json:"serial"`
	UniqueID   string `json:"uniqueId"`
	SizeBytes  uint64 `json:"sizeBytes"`
	Bus        string `json:"bus"`
	Offline    bool   `json:"offline"`
	Clustered  bool   `json:"clustered"`
	Boot       bool   `json:"boot"`
	System     bool   `json:"system"`
	Partitions int    `json:"partitions"`
}

type hvCheckMPIO struct {
	Installed bool   `json:"installed"`
	Policy    string `json:"policy"`
	// Disks lists each MPIO disk as mpclaim -s -d and Get-MSDSM* report it.
	Disks []hvCheckMPIODisk `json:"disks"`
}

type hvCheckMPIODisk struct {
	Name     string   `json:"name"`
	UniqueID string   `json:"uniqueId"`
	Policy   string   `json:"policy"`
	DSM      string   `json:"dsm"`
	Paths    int      `json:"paths"`
	States   []string `json:"states"`
}

// hvCheckHost is the Hyper-V host's settings (check 12).
type hvCheckHost struct {
	VMPath          string   `json:"vmPath"`
	VHDPath         string   `json:"vhdPath"`
	MigrationOn     bool     `json:"migrationOn"`
	Auth            string   `json:"auth"`
	Performance     string   `json:"performance"`
	Max             int      `json:"max"`
	MaxStorage      int      `json:"maxStorage"`
	UseAnyNetwork   bool     `json:"useAnyNetwork"`
	Networks        []string `json:"networks"`
	NUMASpanning    string   `json:"numaSpanning"`
	EnhancedSession string   `json:"enhancedSession"`
	PowerPlan       string   `json:"powerPlan"`
}

// hvCheckCluster is the failover cluster as read from one member or this
// computer (check 15).
type hvCheckCluster struct {
	Name     string                `json:"name"`
	ReadFrom string                `json:"readFrom"`
	Error    string                `json:"error,omitempty"`
	Nodes    []hvCheckClusterNode  `json:"nodes"`
	Networks []hvCheckClusterNet   `json:"networks"`
	Groups   []hvCheckClusterGroup `json:"groups"`
	CSVs     []hvCheckClusterCSV   `json:"csvs"`
	Quorum   hvCheckClusterQuorum  `json:"quorum"`
}

type hvCheckClusterNode struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

type hvCheckClusterNet struct {
	Name    string `json:"name"`
	Role    int    `json:"role"`
	State   string `json:"state"`
	Address string `json:"address"`
}

type hvCheckClusterGroup struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	State string `json:"state"`
	Owner string `json:"owner"`
}

type hvCheckClusterCSV struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Owner string `json:"owner"`
	// PerNode is each node's access: Direct, FileSystemRedirected or
	// BlockRedirected.
	PerNode map[string]string `json:"perNode"`
}

type hvCheckClusterQuorum struct {
	Type     string `json:"type"`
	Resource string `json:"resource"`
	State    string `json:"state"`
}

// hvCheckTools is the install state of the roles and their management
// tools ("Installed", "Available", "InstallPending", "Removed"; a feature
// the edition does not offer is left out) and whether this is Server Core.
type hvCheckTools struct {
	ServerCore bool              `json:"serverCore"`
	Features   map[string]string `json:"features"`
}
