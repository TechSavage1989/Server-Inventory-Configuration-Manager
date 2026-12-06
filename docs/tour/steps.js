// The tour chapters. A pin names the control it points at with a CSS selector (or "css@@text");
// scripts/capture_tour.cjs finds where it sits on the screenshot and scripts/check_tour.py checks the two agree.
window.TOUR_STEPS = [
 {
  "id": "this-server",
  "group": "Discover",
  "title": "Document a server",
  "where": "Discovery → Servers",
  "runs": "the server being documented",
  "lede": "Pick what to capture and the app collects it into an HTML report, a Word document, a text summary and raw exports, all in one timestamped folder and ZIP.",
  "shots": [
   {
    "name": "this-server",
    "label": "Overview",
    "screen": "Discovery → Servers",
    "pins": [
     [
      "#discoveryNav [data-tool=\"server\"]",
      "Discovery tools",
      "Servers documents the computer the app runs on, or other Windows servers you pick (Other servers at the top); VMware and Hyper-V reads a whole estate. The selected tool says where it runs."
     ],
     [
      "#outputPath",
      "Where it saves",
      "Every collection gets its own timestamped folder and ZIP under this folder. VMware and Hyper-V discovery saves here too."
     ],
     [
      "#presetMaximum",
      "Profiles",
      "Maximum capture, Inventory only or Core server, then adjust. Choices are saved when a collection starts, or with Save choices."
     ],
     [
      "#scopeSearch",
      "Category search",
      "Search by name or description (DNS or backup, for example) without changing what is ticked."
     ],
     [
      "#inventoryCategories .category-group-head",
      "Grouped categories",
      "34 inventory categories in groups. \"+ export\" marks the ones that also save a configuration export that Restore can use later."
     ],
     [
      "#startButton",
      "Start collection",
      "Runs the built-in Windows PowerShell collector. Progress and a filterable live log follow on the Collection tab."
     ]
    ]
   }
  ],
  "say": [
   "Show the profile buttons, then search \"SQL\" to show the search does not untick anything.",
   "Point out \"+ export\": DHCP, NPS, print, IIS, DNS, firewall and registry exports are what Restore uses.",
   "Tick \"Prepare this package for a new server\" further down: it adds certificates, accounts and website files, sealed with a passphrase, so the package can be restored onto a different server."
  ],
  "guard": [
   "Collection only reads.",
   "Sensitive exports (NPS full export, permission saves) must be ticked again each session and are never remembered.",
   "The collector is byte-pinned to the original v3.0.10 baseline and verified in CI."
  ]
 },
 {
  "id": "report",
  "group": "Discover",
  "title": "Server report",
  "where": "Server report (HTML, also Word and text)",
  "runs": "any computer, offline",
  "lede": "The report opens on an executive summary: who the server is, what roles it runs, how complete the collection was and what needs attention first.",
  "shots": [
   {
    "name": "server-report",
    "label": "Overview",
    "screen": "Server report (HTML, also Word and text)",
    "pins": [
     [
      ".profile-card",
      "Server profile",
      "OS, activation, addresses, gateway, DNS, DHCP or static, domain, memory and CPU on one card."
     ],
     [
      ".health-card",
      "Collection health",
      "Percentage of collectors that completed, with links straight to each issue and recovery gap."
     ],
     [
      ".metric-has-link",
      "Counts that jump",
      "Every tile is a link to its dataset."
     ],
     [
      ".attention",
      "Needs attention",
      "Failures and warnings stay expanded at the top; routine data expands on demand."
     ],
     [
      "#report-search-input",
      "Search and copy",
      "Search includes collapsed sections. Copy a value, a table, a section or the full report."
     ]
    ]
   }
  ],
  "say": [
   "Open the report in the Report Viewer tab and search for a hotfix number or an IP address.",
   "Show Print all: printing includes every retained row.",
   "Mention it works fully offline: no external fonts or scripts."
  ],
  "guard": [
   "Self-contained HTML with a strict content security policy; no external requests.",
   "Word and text outputs are produced alongside the HTML."
  ]
 },
 {
  "id": "restore",
  "group": "Discover",
  "title": "Restore configuration",
  "where": "Restore",
  "runs": "the server receiving the configuration",
  "lede": "Put roles, IIS sites, website files, certificates, local accounts, shares, DNS, DHCP and other settings back from a package, onto the same or a new server, or move a running server's roles live. You choose what moves: nothing is ticked for you.",
  "shots": [
   {
    "name": "restore-package",
    "label": "From a package",
    "screen": "Restore",
    "pins": [
     [
      "#restoreWhat",
      "What to restore",
      "Nothing is ticked for you. Tick categories, or Select all; each says how many of its items are chosen."
     ],
     [
      "#restoreMismatch",
      "Different server",
      "This package came from FS-OLD-07 and is being restored onto HV01. The app says so before anything else."
     ],
     [
      "#restoreIntegrityNotice",
      "Package integrity",
      "All 231 export files match SHA256-Manifest.csv, and they are checked again at restore time."
     ],
     [
      "#restoreChanges",
      "Changes for this server",
      "The old server's address 10.0.0.5 and drive E: do not exist here; each is mapped to the closest match, with the reason, and can be changed."
     ],
     [
      "#restoreReviewButton",
      "Review restore",
      "A review lists every change before you confirm."
     ]
    ]
   },
   {
    "name": "restore-live",
    "label": "Move a server live",
    "screen": "Restore",
    "pins": [
     [
      "#rlOld",
      "Old server",
      "Read through PowerShell remoting with your current sign-in or another account. Nothing is installed on it."
     ],
     [
      "#rlLook",
      "Look at the old server",
      "Lists what the old server has in each category. It only reads."
     ],
     [
      "#restoreCats",
      "Pick what moves",
      "Roles and features, IIS, website folders, certificates, accounts, shares, DNS and DHCP, item by item. Picking a website folder picks IIS with it."
     ],
     [
      "#rlRead",
      "Copy what I picked",
      "Only the picked items are packaged and copied; a second copy sends only what changed."
     ]
    ]
   }
  ],
  "say": [
   "Use \"Use latest collection\", tick a few categories under What to restore and open the review.",
   "Switch to \"Another server, live\", type web01.example.com and press Look at the old server: every category lists what it has, none ticked.",
   "Point out GPO and registry items are never ticked by default."
  ],
  "guard": [
   "The current configuration of each item is saved to a rollback folder before it is changed.",
   "Components run in a fixed order and stop at the first failure.",
   "Registry restores are HKLM only and never delete keys."
  ]
 },
 {
  "id": "vmware",
  "group": "Discover",
  "title": "VMware and Hyper-V inventory",
  "where": "Discovery → VMware and Hyper-V",
  "runs": "your admin computer",
  "lede": "Read vCenter, ESXi or a Hyper-V host or cluster and browse it like vSphere: hosts, VMs, storage and networks, each with its own page.",
  "shots": [
   {
    "name": "vmware-host",
    "label": "Host page",
    "screen": "Discovery → VMware and Hyper-V",
    "pins": [
     [
      "#vmInvTree",
      "Inventory tree",
      "Hosts and clusters, VMs, storage and networking views. Coloured dots show each VM's readiness."
     ],
     [
      "#vmObjTabs",
      "Object pages with tabs",
      "Summary, Monitor, Configure, VMs, Datastores, Networks. Every name links to its own page."
     ],
     [
      "#vmDrawerBody",
      "Host details",
      "Hardware, ESXi build, management address, cluster and license (keys masked to their first and last group)."
     ],
     [
      "#vmTargetSelect",
      "Moving to",
      "Pick the target platform; readiness, sizing and the runbook follow it."
     ]
    ]
   },
   {
    "name": "vmware-vm",
    "label": "VM page",
    "screen": "Discovery → VMware and Hyper-V",
    "pins": [
     [
      "#vmDrawerTitle",
      "A VM's page",
      "Guest OS, hardware, disks, adapters with their recorded IP settings, and what it is related to."
     ],
     [
      "#vmObjTabs",
      "Readiness tab",
      "Every finding for the chosen target with its fix, and the optional SQL Server and domain controller checks."
     ],
     [
      "#vmMoveLinkButton",
      "Move this VM",
      "Discovery only reads; this opens the VM in Move VMs."
     ]
    ]
   },
   {
    "name": "vmware-utilization",
    "label": "VMware utilization",
    "screen": "Discovery → VMware and Hyper-V",
    "pins": [
     [
      "#hvuData [data-hvu-tile=\"cpu\"]",
      "Live tiles",
      "CPU, memory, datastores, network, disk and VMs for vCenter, a cluster, a host, a datastore or a VM, refreshed every 20 seconds with a short history. Each tile opens the table behind it."
     ],
     [
      "#hvuHosts",
      "Every host",
      "Each ESXi host's CPU in percent and GHz, memory, network and disk, with links to its host and cluster pages."
     ],
     [
      "#hvuStatus",
      "Read only",
      "Read through vSphere's own statistics with the Discovery sign-in; nothing is installed or changed."
     ]
    ]
   },
   {
    "name": "hyperv-utilization",
    "label": "Live utilization",
    "screen": "Discovery → VMware and Hyper-V",
    "pins": [
     [
      "#vmConnTabs [data-conn-server]:not([aria-selected=\"true\"])",
      "One tab per connection",
      "Any number of vCenters, ESXi hosts and Hyper-V hosts or clusters stay open together, each in its own tab with its own counts, VMware and Hyper-V in separate rows; click a tab to show it without reading again, or close it with its ×."
     ],
     [
      "#hvuData [data-hvu-tile=\"cpu\"]",
      "Live tiles",
      "CPU, memory, Cluster Shared Volumes, network and VMs for the cluster, a host or a VM, refreshed every few seconds with a short history. Each tile opens the table behind it."
     ],
     [
      "#hvuHosts",
      "Every host",
      "Each host's CPU, memory, network and disk, with links to its page. Reading changes nothing and installs nothing on the hosts."
     ]
    ]
   },
   {
    "name": "recorded-hosts",
    "label": "Discovered systems",
    "screen": "Discovery → Discovered systems",
    "pins": [
     [
      "#haTiles [data-ha-filter=\"removed\"]",
      "Removed hosts stay",
      "Every host and cluster ever read is kept across restarts. A host its server no longer lists is marked Removed, not forgotten."
     ],
     [
      "#haSearch",
      "Search by MAC or address",
      "Find a host by name, server, model, serial, management address or any adapter's MAC address."
     ],
     [
      "#haDetail",
      "Everything it had",
      "Adapters with MACs, VMkernel ports with full subnet masks, switches, storage adapters and datastores. Build Hyper-V hosts can draft new nodes from it."
     ]
    ]
   },
   {
    "name": "directory",
    "label": "Directory and Exchange",
    "screen": "Discovery → Directory and Exchange",
    "pins": [
     [
      "#dxAddAD",
      "Three kinds of source",
      "Active Directory over LDAP, Exchange Server through its own PowerShell endpoint, and Exchange Online through a Microsoft 365 sign-in in your browser. Each only reads."
     ],
     [
      "#dxTiles",
      "What needs attention",
      "Failing replication, an old Exchange version, expiring certificates, databases with no backup, over-assigned licenses: each with what to do."
     ],
     [
      "#dxTable",
      "One line per source",
      "Each source shows its last read and its findings; the details pane holds the findings, the report and Read again."
     ]
    ]
   }
  ],
  "say": [
   "Click from a host to a datastore to a VM and back (Escape goes back).",
   "Switch \"Moving to\" between Hyper-V and Proxmox VE to show readiness change.",
   "Open the vCenter's Utilization tab, then a cluster, a datastore and a VM, each with its own live figures.",
   "Read a Hyper-V host beside the vCenter and open its Utilization tab; click a tile to sort the VMs behind it.",
   "Read a cluster by its name or address: every node is listed with its own VMs, and the first figures show with a progress bar while the nodes are read side by side.",
   "Open Discovered systems and press Removed: the host taken out of vCenter last week still shows its adapters and addresses.",
   "Open Directory and Exchange: the domain, the Exchange organization and the Microsoft 365 tenant each list what needs attention, and their reports join the as-built report."
  ],
  "guard": [
   "Reading changes nothing on vCenter, ESXi or Hyper-V.",
   "After a restart or an update the last server, user and inventory are open again, and a sign-in you chose to remember is used by itself.",
   "Untrusted certificates are shown with their SHA-256 thumbprint and trusted only for that exact thumbprint.",
   "Hyper-V is read through CIM/WMI only; the Hyper-V module is not needed.",
   "Active Directory and Exchange are read with built-in Windows tools only, back to Windows Server 2012; passwords and Microsoft 365 sign-ins stay in memory."
  ]
 },
 {
  "id": "readiness",
  "group": "Discover",
  "title": "Readiness",
  "where": "Discovery → VMware and Hyper-V",
  "runs": "your admin computer",
  "lede": "Every VM gets a readiness verdict for the chosen target, with every reason and its fix. Tiles filter the list; bulk selection works across hosts, clusters, folders and waves.",
  "shots": [
   {
    "name": "vmware-readiness",
    "label": "VMs",
    "screen": "Discovery → VMware and Hyper-V",
    "pins": [
     [
      "#vmCountBlocked",
      "Clickable counts",
      "All VMs, Blocked, Review first, Ready and Not moved. Each opens the list filtered to those VMs."
     ],
     [
      "#vmNwScopeButton",
      "Migrate",
      "Starts New migration with the VMs this page shows (only the ones that can move are ticked)."
     ],
     [
      "#vmOpenReportDocx",
      "Reports",
      "Readiness and discovery reports in HTML, Word and PDF."
     ],
     [
      "#vmListBulk",
      "Select by and act",
      "Tick by host, cluster, folder, wave, readiness or power, then put them in a wave, acknowledge warnings or check SQL Server and domain controllers."
     ],
     [
      "#vmTableBody td.vm-reasons",
      "Every reason",
      "Each finding for the chosen target, with the ways out."
     ]
    ]
   }
  ],
  "say": [
   "Click Blocked, then open LEGACY-ERP to show the reasons and the ways out.",
   "Show that a warning can be acknowledged per VM so a reviewed VM counts as ready."
  ],
  "guard": [
   "Optional SQL Server and domain controller checks read a server over WinRM and change nothing (dcdiag, repadmin, SELECT queries only).",
   "Blocked VMs can never be acknowledged into a plan."
  ]
 },
 {
  "id": "reports",
  "group": "Discover",
  "title": "Discovery and readiness reports",
  "where": "Readiness report (HTML, also Word and PDF)",
  "runs": "any computer",
  "lede": "One model, three outputs. The HTML report is interactive like the app; the Word and PDF versions have a linked contents page, bookmarks and the same colours.",
  "shots": [
   {
    "name": "vmware-report",
    "label": "Overview",
    "screen": "Readiness report (HTML, also Word and PDF)",
    "pins": [
     [
      "nav.side",
      "Inventory tree",
      "Hosts, VMs, storage and networks, each with its own page in the report."
     ],
     [
      ".tile",
      "Overview tiles",
      "VMs, ready, to review, blocked and not moved. Each filters the VM list."
     ],
     [
      "h3@@Readiness by target",
      "Readiness by target",
      "One bar per platform. Click a segment to list those VMs."
     ]
    ]
   }
  ],
  "say": [
   "Open the readiness report and click the Blocked segment of the Hyper-V bar.",
   "Open the Word version and click a VM name in the contents to jump to it."
  ],
  "guard": [
   "No requests, no external files; one script, allowed only by its exact hash.",
   "Readable with scripts turned off.",
   "License keys stay masked."
  ]
 },
 {
  "id": "wizard",
  "group": "Plan and migrate",
  "title": "New migration",
  "where": "Migration and replication → New migration",
  "runs": "the Hyper-V host, or an admin computer connected to it",
  "lede": "One sequence of screens: What, Where, How, When, Review, Status. Only the chosen method's options appear, and any fix a VM needs (snapshots, decryption, VDDK) is offered inside the step.",
  "shots": [
   {
    "name": "new-migration",
    "label": "What",
    "screen": "Migration and replication → New migration",
    "pins": [
     [
      "#nwStepper",
      "Six steps",
      "Next is turned off with the reason beside it. Finished steps show what you chose and open again on click."
     ],
     [
      "#nwHere",
      "This computer",
      "Name, administrator rights, Hyper-V host, the inventory open and whether it is receiving. Each fact opens its tool."
     ],
     [
      "[data-nw-source=\"vms\"]",
      "What are you moving?",
      "VMs, Windows or Linux servers, file shares, disk images, SQL Server databases, a Windows server's roles or a domain controller."
     ],
     [
      "#nwVmList",
      "Sortable VM table",
      "Search, Select by and Tick every ready VM shown, with readiness and notes per VM."
     ],
     [
      "#nwVmOff",
      "Folded away with the reason",
      "VMs that cannot be ticked (already in a plan, blocked or not moved) are listed with why."
     ],
     [
      "#nwNext",
      "Next",
      "Where asks for the folders and the network map, filled in from the host. How recommends the method."
     ]
    ]
   },
   {
    "name": "new-migration-how",
    "label": "How",
    "screen": "Migration and replication → New migration",
    "pins": [
     [
      "#nwStepper",
      "Finished steps",
      "Finished steps show what you chose: 2 VMs, to this Hyper-V host. Click one to change it."
     ],
     [
      "[data-nw-method]",
      "Ways that fit",
      "Only the ways that move these VMs to this target are listed. Migration plans is recommended and runs start to finish here; the others continue in their own tool."
     ],
     [
      "#nwMarkSource",
      "Options for that way",
      "Keep MAC addresses, start the new VMs, disconnect and rename the old VMware VMs after cutover. Each is on by default and can be unticked."
     ],
     [
      "#nwFixUp",
      "Fix up automatically",
      "Once Windows starts in each new VM, its IP settings, subnet mask, gateway and DNS are put back (recorded from vCenter, or from the old Hyper-V host for VMs moved from Hyper-V), the hidden old adapters and VMware Tools are removed and Windows is activated."
     ],
     [
      "#nwGaUser",
      "Guest account",
      "Your sign-in is filled in; PowerShell Direct still needs its password. It stays in memory unless you tick Remember."
     ]
    ]
   },
   {
    "name": "new-migration-review",
    "label": "Review",
    "screen": "Migration and replication → New migration",
    "pins": [
     [
      "#nwStep h3, #nwStep h2",
      "Check and start",
      "Every choice on one page, each with Change."
     ],
     [
      "#nwStep *@@Checks",
      "Checks",
      "This host, the vCenter sign-in, every network's switch, Cluster Shared Volumes and free space. Start stays off until every check passes, with the fix shown inside the check."
     ],
     [
      "#pfNwPanel",
      "SQL Server and domain controller checks",
      "Optional and read only: dcdiag, repadmin and SELECT queries over WinRM."
     ],
     [
      "#nwConfirmTick",
      "Confirm",
      "A tick box that says exactly what Start does (or a prompt, a typed name or none, as set in Help → Settings)."
     ]
    ]
   }
  ],
  "say": [
   "Tick APP02 and BR-APP01, press Next and show the network map filled in from the host's switches.",
   "On How, show only the chosen method's options; on When, waves and a cutover time; on Review, the checks.",
   "Mention saved defaults per customer (folders, network map, sync interval, bandwidth; never a password)."
  ],
  "guard": [
   "Review blocks Start until every check passes, each with its fix inline.",
   "VMware VMs with a virtual TPM need VDDK or \"copy at cutover\"; the wizard decides per VM and one plan mixes both.",
   "Other sources and targets hand off with \"Continue in\" and list their steps, each naming the computer it runs on."
  ]
 },
 {
  "id": "wizard-status",
  "group": "Plan and migrate",
  "title": "Watching a migration",
  "where": "Migration and replication → New migration",
  "runs": "the Hyper-V host",
  "lede": "After Start the same screen shows the migration live: tiles, waves, seeding progress, test and cutover.",
  "shots": [
   {
    "name": "new-migration-status",
    "label": "Status",
    "screen": "Migration and replication → New migration",
    "pins": [
     [
      "#nwStepper",
      "What you chose",
      "Each finished step shows what was chosen. Status stays open while the migration runs."
     ],
     [
      "#nwStep .vm-tile, #nwStep [data-nw-filter]",
      "Tiles that filter",
      "Waiting, copying, in sync, testing, cut over and failed."
     ],
     [
      "#nwStep [data-nw-wave], #nwStep [data-nw-pickwave]",
      "Waves",
      "Select a wave to test or cut it over together."
     ],
     [
      "#nwStep table, #nwStep .mp-rows",
      "Each VM live",
      "Seeding progress, the status track (Copy, In sync, Tested, Cut over, Fixed up) and the next step."
     ],
     [
      "#nwStep button@@Open in All servers",
      "Open in All servers",
      "The same migration among every other job and server, for bulk actions."
     ],
     [
      "#nwCutOpen",
      "Cut over",
      "Tick VMs (or a wave), then Cut over selected VMs opens its own window to choose now or a time and confirm: each guest is shut down cleanly, its last changes are copied and verified, and the Hyper-V VM is created."
     ]
    ]
   }
  ],
  "say": [
   "Press Test on a VM that is in sync to start NAME-TEST on an isolated copy.",
   "Show the cutover tick text: it names exactly what will be shut down."
  ],
  "guard": [
   "A test VM runs on differencing disks with adapters disconnected unless you pick a test switch, never with the source MAC or VLAN.",
   "Syncs for a VM under test are held until End test."
  ]
 },
 {
  "id": "plans",
  "group": "Plan and migrate",
  "title": "Migration plans and waves",
  "where": "Migration and replication → Migration plans",
  "runs": "the Hyper-V host (or an admin computer for a remote host or cluster)",
  "lede": "Seed many VMs from a start time, keep them in sync every 5 to 1440 minutes, test any VM, then cut over now or on a schedule, wave by wave. SQL Server and domain controller VMs are copied in full at cutover and checked inside Windows before they count as fixed up; All plans lists every VM of every plan at once, plans are picked from one dropdown, and each row shows what runs now as a short step, a thin bar and its time left.",
  "shots": [
   {
    "name": "migration-plans",
    "label": "Plan",
    "screen": "Migration and replication → Migration plans",
    "pins": [
     [
      "#mpDetailSettings",
      "Plan settings",
      "Source, sync interval, VMs at once, bandwidth by time of day, start time and what happens to the old VM after cutover."
     ],
     [
      "#mpSummary",
      "Tiles that filter",
      "Waiting, copying, in sync, testing, cutover scheduled, cut over and failed."
     ],
     [
      "#mpRows .vm-track",
      "One line per VM",
      "Copy, In sync, Tested, Cut over, Fixed up, with what it needs or does next, its fix button and a live bar while a step runs. A SQL Server or domain controller shows Fixed up only after read-only role checks inside Windows pass; a failure offers Roll back."
     ],
     [
      "#mpRows .dp-read",
      "How it was read",
      "A tick means the last sync read only what changed; ! means a full read. The details say how (VDDK, datastore, export or Hyper-V change tracking) and why."
     ],
     [
      "#mpPane",
      "Details of the selected VM",
      "Click a row to see its messages, the checklist after its cutover, its actions and settings here. Drag the top edge to resize it, or hide it."
     ],
     [
      "#mpPane .dp-tasks",
      "Tasks and the per-VM log",
      "Every action for the selected VM, including its Log: rounds, cutover, test and fix-up, live, with Copy all, Save as and Open log folder."
     ]
    ]
   },
   {
    "name": "migration-plans-waves",
    "label": "Wave by wave",
    "screen": "Migration and replication → Migration plans",
    "pins": [
     [
      "#mpGoTitle",
      "Ready to cut over?",
      "Each wave still to cut over shows Go, Check first or Not yet. Click to see its checks (whole copies, recent syncs, failures, tests, SQL Server and domain controller checks), mark a test done another way, and cut that wave over."
     ],
     [
      "#mpGoPills [data-mp-gopill]",
      "A wave",
      "Cut over wave in its checks selects that wave's VMs for the cutover below; it is the same cutover, not a second path."
     ],
     [
      "#mpCutOpen",
      "Cut over",
      "Opens its own window: cut over now or at a time, and a confirmation that says exactly what happens. Scheduled cutovers run in wave order; a cutover whose first copy is not finished at that time is cancelled with a note, never run late."
     ]
    ]
   }
  ],
  "say": [
   "Point at the wave check: each wave says what still stands in its way before it is cut over.",
   "Mention changed-block reads: each VM says how it was read (VDDK, datastore, export or Hyper-V RCT) and why if it read in full.",
   "Open a VM's Log: its rounds, cutover, test and fix-up, live, with Copy all, Save as and Open log folder."
  ],
  "guard": [
   "Up to 4 VMs copy at once per plan; failed rounds retry after 5, 10 and 20 minutes.",
   "A failed cutover is never retried by itself, and the Hyper-V VM is created only after a successful verified final round.",
   "After cutover the old VMware VM's adapters are set to not connect (default on), with their settings saved first.",
   "The old VM is renamed MIGRATED - DO NOT POWER ON with a note; Roll back renames it back first.",
   "A running cutover shows its phase (shutdown, copy, verify with its percentage, create), so a long verify never looks stuck.",
   "Fixed up shows only for a fix-up that really finished, kept across restarts; Mark as fixed up records work done by hand, and activation that has to wait is a note that is checked again after the final restart.",
   "The IP settings recorded from vCenter are kept even if settings are recorded again on the new VM, and a fix-up that could not put a static address back says so."
  ],
  "limits": [
   "Plans run while the application is open on that host.",
   "VMware changed-block reads while a VM runs need VDDK, which each operator downloads from Broadcom (its license forbids shipping it)."
  ]
 },
 {
  "id": "rolling",
  "group": "Plan and migrate",
  "title": "Rolling ESXi to Hyper-V conversion",
  "where": "Migration and replication → Plan and runbook",
  "runs": "your admin computer",
  "lede": "Convert the existing ESXi hosts to Hyper-V on the same hardware, one host at a time: empty a host onto the others, rebuild it as a Hyper-V node, then move the next wave onto the nodes rebuilt so far.",
  "shots": [
   {
    "name": "plan-rolling",
    "label": "Stages",
    "screen": "Migration and replication → Plan and runbook",
    "pins": [
     [
      "#vmCapAuto",
      "Sized from the hosts",
      "One node per host being reused, with the smallest host's cores and memory. Typing any value turns this off."
     ],
     [
      "#vmSuggestStages",
      "Suggest stages",
      "Drafts one stage per host, least loaded first, with waves sized to what the rebuilt nodes can hold."
     ],
     [
      "#vmStages select",
      "Fully editable stages",
      "Change the host each stage rebuilds, the wave it moves, the order, or move the wave before the host is emptied."
     ],
     [
      "#vmStages *@@VMware hosts left once",
      "Old side check",
      "Will the hosts still on ESXi hold the load, with one kept free for a failure (N+1)? VMs on storage only that host has are named."
     ],
     [
      "#vmStages *@@Hyper-V nodes after the wave",
      "New side check",
      "Will the nodes rebuilt so far hold the wave? Tight says why."
     ]
    ]
   }
  ],
  "say": [
   "Pick \"Reuse the existing hosts\" at the top, then press Suggest stages.",
   "Change a stage's wave and watch both fit checks update.",
   "Mention the stages also fill Build Hyper-V hosts (nodes named after their hosts), Migration plans (select a stage's wave) and the runbook. New migration offers the same choice on its When screen."
  ],
  "guard": [
   "Planning only: nothing changes on any host.",
   "A host is rebuilt by at most one stage, and the runbook adds a rollback step before each host is emptied."
  ],
  "limits": [
   "A real rolling conversion has not yet been field-validated end to end."
  ]
 },
 {
  "id": "hvbuild",
  "group": "Plan and migrate",
  "title": "Build Hyper-V hosts and clusters",
  "where": "Migration and replication → Build Hyper-V hosts",
  "runs": "your admin computer, changing the new nodes over PowerShell remoting",
  "lede": "Start with a Windows server or build a failover cluster. Guided setup walks through the networks, VM storage, host settings, review and verification. VMware settings are optional.",
  "shots": [
   {
    "name": "hvbuild",
    "label": "Guided setup",
    "screen": "Migration and replication → Build Hyper-V hosts",
    "pins": [
     [
      "#hbModeNew",
      "Standalone host",
      "Start with one Windows server and choose its network and VM storage."
     ],
     [
      "#hbModeCluster",
      "New failover cluster",
      "Start with two nodes, then configure shared storage and quorum."
     ],
     [
      "#hbUseVmware",
      "Optional VMware settings",
      "Import a selected host or cluster when moving from ESXi."
     ],
     [
      "#hbBlank",
      "Start the plan",
      "Enter the Windows server names on the next page. Starting the plan changes no server."
     ]
    ]
   }
  ],
  "say": [
   "Select Start host plan or Start cluster plan, enter the server names and select Read nodes.",
   "Further down, Preview each step: it lists exactly what each node would change; Approve and apply makes only those changes.",
   "Show \"Add hosts to an existing Hyper-V cluster\": it reads the cluster and matches the new node to it, including its MPIO policy and adapter names.",
   "For iSCSI, each node's card lists the sessions the storage step will make (every iSCSI address with every array port on its subnet) and shows the node's initiator name with Copy, to add to the array's host group first.",
   "Switches and storage array: add a switch (HPE Aruba, Cisco, Dell OS10 or Juniper) and the ME4/ME5 array. The checks then compare each new node's switch ports and LUN access with the existing nodes; switch fixes are shown as commands to run yourself, and array steps run only after Preview array steps and your approval.",
   "Converting an ESXi host: the next-host panel checks its network layout is saved before you remove it from vCenter. After the rebuild its ports, iSCSI and live migration addresses are filled from that layout by MAC address, and each port shows what it was under ESXi.",
   "A step that needs an earlier one says Waits for step N on its row; applying shows each change live with its time and output.",
   "Joining a cluster, the new node matches the existing node's adapter settings by name, and Compare with existing nodes checks BIOS, processors, update level and time zone before Validate; validation warnings are explained in plain words.",
   "Host settings start at recommended values with reasons; Check every step previews everything and changes nothing.",
   "Built-in checks replace hand-typed PowerShell: each shows Pass, Review or Fail with the value expected, the value found and the evidence. Verify on a step or Verify everything runs them, Compare the nodes side by side lines the computers up, and Write report saves HTML and Word with a ticket note to copy.",
   "Live migration test moves one running clustered VM to a node and back while pinging it; Keep checking after the build repeats the checks for up to 30 days and says what started failing.",
   "Install Windows hands-off: Fill in and preview builds an answer ISO from the plan and the ESXi host's saved layout, and can attach it through iDRAC or iLO after your approval.",
   "Saved plans in step 1 lists each plan you saved with what it does and when it was saved; open one to carry on, or delete an old one."
  ],
  "guard": [
   "Steps only add what is missing; they never remove or replace a switch, address, disk, storage path or cluster. The one removal is extra saved iSCSI logins, after their own preview and approval, never the last login of a path.",
   "The MPIO policy is left at Windows' default unless you choose one. Storage validation runs only on a spare empty disk you pick.",
   "Apply needs a fresh preview of the same plan, checked by hash on each node.",
   "Checks only read. A failed check keeps its step from being approved or marked done, and a Fix only opens the step that fixes it for the usual preview and approval.",
   "Disks are touched only while RAW, never the boot or system disk. The restart step never restarts this computer."
  ],
  "limits": [
   "Real nodes, SANs and clusters are not yet field-validated."
  ]
 },
 {
  "id": "movevms",
  "group": "Move servers and data",
  "title": "Move VMs one at a time",
  "where": "Migration and replication → Move VMs",
  "runs": "the Hyper-V host, or an admin computer connected to it",
  "lede": "Copy a VMware or Hyper-V VM while it runs, as often as you like, then cut over: the guest shuts down cleanly, the last changes are copied and verified, and the new VM is created. For most moves, New migration does the same with a schedule.",
  "shots": [
   {
    "name": "move-vms",
    "label": "Move tab",
    "screen": "Migration and replication → Move VMs",
    "pins": [
     [
      "#vmPrepareButton",
      "Prepare on VMware",
      "Optional steps one VM needs first: remove snapshots, shut the guest down through VMware Tools, remove the virtual TPM, decrypt. Its settings are saved before each."
     ],
     [
      "#vmMove button@@This computer is the Hyper-V host",
      "This host or another",
      "Run here on the Hyper-V host, or from an admin computer over PowerShell remoting to another host or failover cluster."
     ],
     [
      "#vmMovePlanButton",
      "Move it with New migration",
      "Makes a migration plan of this one VM, kept in sync on a schedule and tested before cutover."
     ],
     [
      "#vmMove button@@Cluster Shared Volume",
      "Where its files go",
      "Each Cluster Shared Volume with its free space. A copy that does not fit is refused before it starts."
     ],
     [
      "#vmMoveFolder",
      "Folders",
      "The copied disks become the new VM's disks. Browse works for this host and, through its administrative shares, a remote node."
     ]
    ]
   }
  ],
  "say": [
   "Open APP02 and its Move tab.",
   "Switch \"Moving to\" to Proxmox VE: the Move tab becomes the platform panel (create the VM, boot receiver media, copy, cut over)."
  ],
  "guard": [
   "Only the app's own snapshot or checkpoint is created, and it is removed after every round.",
   "Nothing is installed in the VM or copied to the Hyper-V host.",
   "After cutover the old VM is left off, its adapters set to not connect and renamed MIGRATED - DO NOT POWER ON (each can be unticked); Roll back puts all three back."
  ],
  "limits": [
   "HyperCore, Nutanix and Proxmox clients are tested against fakes built from their public APIs, not yet real clusters."
  ]
 },
 {
  "id": "replicate",
  "group": "Move servers and data",
  "title": "Replicate whole servers",
  "where": "Migration and replication → Replicate servers",
  "runs": "your admin computer; the agent on each source server",
  "lede": "An agent keeps every disk of a Windows or Linux server, physical or virtual, copied to its new machine a few minutes behind until you cut over. Use it for physical servers, other hypervisors and anything that must stay in sync for days.",
  "shots": [
   {
    "name": "replicate",
    "label": "Servers and jobs",
    "screen": "Migration and replication → Replicate servers",
    "pins": [
     [
      "#rpSummary",
      "Tiles that filter",
      "Servers, not answering, jobs, up to date, behind, failing, paused, cut over and alerts."
     ],
     [
      "#rpSetupFold",
      "Add a server",
      "Folds away once agents are paired. Open the Windows or Linux instructions and run setup on the source server. Add the existing agent here with its key and certificate thumbprint. Remote installation is disabled."
     ],
     [
      "#rpReceiverLink",
      "Only sources get the agent",
      "The new machine runs a receiver instead: on a Hyper-V host, or receiver media on HyperCore, Nutanix, Proxmox or a physical server."
     ],
     [
      "#rpSummary [data-rp-filter=\"alerts\"]",
      "Alerts",
      "Open alerts show above the list: a recovery point older than its limit, three failed rounds in a row or a rolled-back cutover. Agents also write them to the Application event log."
     ],
     [
      "#rpRunbook",
      "Runbook",
      "Every job with its steps (test failover, cutover, verify, fail back) in HTML and Word."
     ],
     [
      "#rpAgents .rp-progress-text@@Ready to cut over",
      "A job",
      "One line per job: SQL01 to HV01 has its initial copy and is ready to cut over, with Test failover and Cut over beside it. Open, or a click on the row, shows the full progress, recovery point and what to do next."
     ]
    ]
   }
  ],
  "say": [
   "Open the SQL01 job: its schedule, compression, bandwidth limit, the services stopped at cutover and the receiver.",
   "Show Find receivers: receivers on the network are listed, and pairing shows a six-digit check number on both screens."
  ],
  "guard": [
   "No kernel driver: each round reads a fresh Volume Shadow Copy and sends only changed 4 MB chunks.",
   "The agent runs no PowerShell, never deletes a shadow copy and is signed; docs/EDR-EXCLUSIONS.md lists exclusions for SentinelOne, Defender and CrowdStrike.",
   "At cutover the listed services stop and a verified final round runs; any failure starts the services again and replication carries on."
  ],
  "limits": [
   "Local setup and pairing on real Windows and Linux servers, plus striped or mirrored dynamic Windows volumes, still need field validation."
  ]
 },
 {
  "id": "sql",
  "group": "Move servers and data",
  "title": "Move SQL databases",
  "where": "Migration and replication → Move SQL databases",
  "runs": "your admin computer; nothing installed on the SQL Servers",
  "lede": "Move databases to a new SQL Server with their logins, jobs and linked servers. Each database moves the way that suits it: log shipping that keeps a copy minutes behind, backup and restore at cutover, or a distributed availability group for databases already in one.",
  "shots": [
   {
    "name": "sql",
    "label": "Plan",
    "screen": "Migration and replication → Move SQL databases",
    "pins": [
     [
      "#sqPlans *@@Finance SQL to SQL22",
      "A plan",
      "Finance SQL from SQL12 to SQL22, with the log shipped every 15 minutes."
     ],
     [
      "#sqPlans *@@Log shipping",
      "How each moves",
      "Finance and HR are kept minutes behind by log shipping; Reports is backed up and restored at cutover. Each is suggested with the reason and can be changed."
     ],
     [
      "#sqPlans button@@Test",
      "Test, then cut over",
      "Test makes a separate copy you can open. Cutover takes a tail-log backup and brings the new copy online."
     ],
     [
      "#sqPlans button@@Move the alias now",
      "Move the alias",
      "A DNS alias still pointing at the old server moves when the last database is cut over."
     ],
     [
      "#sqPlans *@@Created 14 logins",
      "Logins and jobs",
      "Logins keep their SIDs and passwords; jobs are created turned off and turned on at cutover."
     ],
     [
      "#sqPlans button@@Roll back",
      "Roll back",
      "The new copy is taken offline (never dropped) and the old database made writable again."
     ]
    ]
   }
  ],
  "say": [
   "Tick Finance and HR and open the cutover confirmation: it names the databases that stop on one server and run on the other.",
   "Start a new plan below: Read both servers lists every database with the suggested method."
  ],
  "guard": [
   "Nothing is installed on either SQL Server; batches run from this computer or through PowerShell remoting.",
   "Restores never replace a database except this plan's own copy while it is restoring.",
   "Passwords stay in memory only and are never written to plans or logs. At most 4 databases work at once."
  ],
  "limits": [
   "Not yet tested against real SQL Servers across a domain, distributed availability groups or DNS alias moves."
  ]
 },
 {
  "id": "dc",
  "group": "Move servers and data",
  "title": "Move a domain controller",
  "where": "Migration and replication → Move a domain controller",
  "runs": "your admin computer; nothing installed on the domain controllers",
  "lede": "Replace a domain controller: build a new DC like the old one, promote it, move the FSMO roles, time source and DNS clients to it, then demote the old one. The domain is checked before every phase.",
  "shots": [
   {
    "name": "dc",
    "label": "Plan",
    "screen": "Migration and replication → Move a domain controller",
    "pins": [
     [
      "#dcPlans *@@Build the new DC",
      "Build the new DC",
      "Joins the domain if needed, adds AD DS, promotes it and waits until it replicates and shares SYSVOL and NETLOGON."
     ],
     [
      "#dcPlans *@@Move the roles",
      "Move the roles",
      "FSMO roles and the time source, then DNS clients pointed at the new DC."
     ],
     [
      "#dcPlans *@@Retire the old DC",
      "Retire the old DC",
      "Demotes the old DC and, if chosen, moves its IP address to the new one."
     ],
     [
      "#dcPlans button@@Check the domain",
      "Check the domain",
      "Runs the domain controller checks on every DC. It runs again before each phase and stops on a blocker."
     ],
     [
      "#dcPlans select",
      "Now or on a schedule",
      "A schedule that cannot start is cleared with a note, never run late."
     ],
     [
      "#dcPlans button@@Roll back",
      "Roll back",
      "Puts the recorded changes and the roles back until the old DC is demoted."
     ]
    ]
   }
  ],
  "say": [
   "Point at the build phase: done, and DC03 replicates with DC01 and DC02.",
   "Mention the two address options: take over the old address after retirement, or keep the new address and point DHCP and the other DCs at it."
  ],
  "guard": [
   "A domain controller is never copied, cloned or snapshotted; it is promoted fresh.",
   "Every setting is suggested from the old DC with the reason, and stays editable.",
   "Your current sign-in can read and check; building, moving roles and retiring need a Domain Admin account typed for this plan, held in memory only."
  ],
  "limits": [
   "Not yet tested on a real domain (promotion, role transfer, demotion and the address swap)."
  ]
 },
 {
  "id": "shares",
  "group": "Move servers and data",
  "title": "Move file shares",
  "where": "Migration and replication → Move file shares",
  "runs": "the new file server, or any admin computer",
  "lede": "Move shares, files, NTFS permissions and share settings from an old file server. Copy while users keep working, then cut over with one final pass.",
  "shots": [
   {
    "name": "shares",
    "label": "Choose shares",
    "screen": "Migration and replication → Move file shares",
    "pins": [
     [
      "#migrateParent",
      "A folder for all",
      "Puts each share in its own folder inside one folder, or Browse per share."
     ],
     [
      "#migrateShares input[type=text]",
      "Per-share destination",
      "New folder and share name per share."
     ],
     [
      "#migrateShares *@@Allow overwrite",
      "Overwrite is off",
      "Copies never run into a folder holding files the migration did not create unless you allow it for that share."
     ],
     [
      "#migrateShares *@@Permissions name local accounts",
      "Permission warnings",
      "Local accounts of the old server that do not exist here are named before copying."
     ],
     [
      "#migrateShares *@@3,821 files",
      "Checked",
      "Each share is measured and the free space checked before any copy."
     ]
    ]
   }
  ],
  "say": [
   "Show \"Keep copying until cutover\" under Copy (every 15 to 1440 minutes).",
   "Mention it can run between two other servers from an admin computer: the new server pulls from the old one with Robocopy, so files cross the network once."
  ],
  "guard": [
   "Robocopy mirrors only into folders the migration created, unless you allow overwrite per share.",
   "The old server changes only with the optional read-only step, and its permissions are saved first so Undo restores them."
  ]
 },
 {
  "id": "convert",
  "group": "Move servers and data",
  "title": "Convert disk images",
  "where": "Migration and replication → Convert disk images",
  "runs": "any Windows computer that reaches the files",
  "lede": "Convert between VMDK, VHD, VHDX, qcow2 and raw, merging snapshot chains, with Windows driver fix-ups and Send to a host as a new VM. Or copy this computer's own disks (P2V).",
  "shots": [
   {
    "name": "convert",
    "label": "Convert",
    "screen": "Migration and replication → Convert disk images",
    "pins": [
     [
      "#cvLocal",
      "This computer…",
      "Copy a disk of this computer through shadow copies (P2V). Free space is never read."
     ],
     [
      "#cvInfo",
      "Check disk first",
      "Format, size, data to copy, files in the chain and firmware (UEFI or BIOS) before converting."
     ],
     [
      "#cvFormats",
      "Seven outputs",
      "VHDX, VHD dynamic or fixed, qcow2, VMDK sparse, VMDK ESXi flat and raw, each with what it suits."
     ],
     [
      "#cvVerify",
      "Verified and resumable",
      "Read back and checked chunk by chunk. A stopped conversion continues; converting again rewrites only what changed."
     ],
     [
      "#cvFixSummary",
      "Prepare a Windows disk",
      "Boot drivers for the new platform, drivers you add and VMware Tools turned off, with a record so Undo puts every value back."
     ],
     [
      "#cvSendSummary",
      "Send to a host",
      "Upload to ESXi or vCenter, Hyper-V, Proxmox VE, Nutanix AHV or Scale HyperCore and create the VM."
     ]
    ]
   }
  ],
  "say": [
   "Check a VMDK, convert to VHDX with verify ticked.",
   "Open Send to a host and pick Proxmox VE."
  ],
  "guard": [
   "The source is only read; an existing file is never overwritten.",
   "Every output format is cross-checked against qemu-img in CI.",
   "Fix-ups change only the image."
  ]
 },
 {
  "id": "servers",
  "group": "Watch and recover",
  "title": "All jobs and servers",
  "where": "Migration and replication → All jobs and servers",
  "runs": "your admin computer, or the Hyper-V host for plans and tests",
  "lede": "One list of every server and job, whatever moves it: agent replication, migration plans, Move VMs copies, conversions, restores and file share moves, plus VMs that nothing moves yet. Tick many and act at once, or right-click a row for its actions; times show in local 12-hour format (Help > Settings switches to 24-hour).",
  "shots": [
   {
    "name": "all-servers",
    "label": "List",
    "screen": "Migration and replication → All jobs and servers",
    "pins": [
     [
      "#asSummary",
      "One state for every method",
      "Everything, not configured, agent with no job, initial copy, in sync, cut over. Each tile filters the list."
     ],
     [
      "#asMethod",
      "Moved by",
      "Filter by method; Select ticks by state, wave or method."
     ],
     [
      "#asActions",
      "Bulk actions",
      "Open local agent setup and pairing, create jobs, sync, pause, resume, test failover, set wave, cut over, cancel a scheduled cutover. Each runs through that method's own rules."
     ],
     [
      "#asRows *@@One step needs you",
      "Plain state and next step",
      "\"Moved to Hyper-V. One step needs you.\", with the status track, one line per step and how the last copy was read."
     ],
     [
      ".as-table [data-tsort-button]@@State",
      "Sort by any column",
      "Click a header to sort, again to reverse, a third time for the usual order. States sort in the order a migration goes through them, problems first; dates, sizes and addresses by value. The sort is kept after a restart."
     ],
     [
      "#asPane",
      "Details of the selected server",
      "Click a row to see its messages, actions and settings in the pane under the list. Open takes you to the tool that owns the row; the console buttons open the source or the new VM."
     ]
    ]
   }
  ],
  "say": [
   "Tick DC01 and FS01 and press Sync now: each runs through its own plan.",
   "Point out a bulk action skips rows it does not apply to and says why, and never stops at one failure.",
   "Click the State header to bring problems to the top; every table in the app sorts the same way."
  ],
  "guard": [
   "Cutover, test and end test confirm the number of servers.",
   "Bulk actions use each method's own API; there is no second path that changes a job."
  ]
 },
 {
  "id": "rollback",
  "group": "Watch and recover",
  "title": "Roll back a cutover",
  "where": "Migration and replication → Roll back",
  "runs": "the Hyper-V host or admin computer that cut it over",
  "lede": "If the migrated server does not work, bring the original back: the new VM is shut down and disconnected first, and only once it is confirmed off does the original get its own name back and start with its own disks, addresses and network.",
  "shots": [
   {
    "name": "rollback",
    "label": "Cutovers",
    "screen": "Migration and replication → Roll back",
    "pins": [
     [
      "#rbList *@@Can be rolled back",
      "Cutovers you can roll back",
      "Each cutover this computer made, with where it moved and when."
     ],
     [
      "#rbList button@@Roll back",
      "Roll back…",
      "Also beside every cut-over VM in Move VMs, migration plans, New migration and All jobs and servers."
     ],
     [
      "#rbMethod",
      "Every way of moving",
      "Written steps for methods without a one-click rollback: P2V, conversions, file shares, restores and rebuilt hosts."
     ]
    ]
   },
   {
    "name": "rollback-dialog",
    "label": "Roll back PRINT01",
    "screen": "Roll back PRINT01",
    "pins": [
     [
      "#rbDialogData",
      "What is lost",
      "Anything written on the new VM since the cutover is not on the old one."
     ],
     [
      "#rbDialogSteps",
      "Steps in order",
      "Shut the new VM down, read it again, rename the old VM back from MIGRATED, put its adapters back, start it."
     ],
     [
      "#rbTurnOff",
      "Choices",
      "Turn the new VM off if it has not shut down in 10 minutes, put the adapters back, start the original."
     ],
     [
      "#rbConfirmTick",
      "Confirm",
      "Domain controllers get a separate tick for the USN rollback risk, in every confirmation style."
     ]
    ]
   }
  ],
  "say": [
   "Open Roll back on PRINT01 to show the steps in order.",
   "Pick another way of moving in \"How was it moved?\" to show its written steps."
  ],
  "guard": [
   "The original is never started before the new VM is read back as off.",
   "The new VM, its disks and copies are never deleted by a rollback.",
   "Each rollback writes its own log."
  ]
 },
 {
  "id": "console",
  "group": "Watch and recover",
  "title": "VM consoles",
  "where": "VM consoles (the Console buttons on VM pages, plan rows and All jobs and servers rows)",
  "runs": "your admin computer",
  "lede": "Open the console of a source, test or migrated VM inside the app, for VMware, Hyper-V, Proxmox VE, Nutanix AHV and Scale HyperCore, in one window with tabs.",
  "shots": [
   {
    "name": "console",
    "label": "Console",
    "screen": "VM consoles",
    "pins": [
     [
      "#consoleDialog button@@Ctrl+Alt+Del",
      "Keys",
      "Ctrl+Alt+Del, a Keys menu, and Ctrl, Alt and Win held for the next key."
     ],
     [
      "#cnPasteButton",
      "Paste as typing",
      "Types text into the VM, so it works on sign-in screens. Ctrl+V on the screen does the same with this computer's clipboard."
     ],
     [
      "#cnClipButton",
      "Copy out",
      "Read text from the screen (recognised on this computer), or copy a text file out of the VM."
     ],
     [
      "#cnFilesButton",
      "Files",
      "Copy files in and out where the platform allows it. Nothing is ever replaced on either side."
     ],
     [
      "#cnNative",
      "Native console",
      "Virtual Machine Connection for Hyper-V, VMware Remote Console for VMware."
     ],
     [
      "#cnInfoButton",
      "What works here",
      "Says what this platform supports and why."
     ]
    ]
   }
  ],
  "say": [
   "Open a console from a plan row, send Ctrl+Alt+Del and paste a password.",
   "Use Copy out to read an ipconfig window."
  ],
  "guard": [
   "No power buttons on purpose: forced power-off is not allowed anywhere in the app.",
   "Uses the app's existing sign-ins only; the console never asks for or keeps a platform password.",
   "Hyper-V streams live over the host's own console connection (port 2179) at full resolution, through Windows' own TLS; if the live connection cannot open it falls back to pictures, and the status line and What works here say why."
  ],
  "limits": [
   "Consoles, Copy out and paste are covered by synthetic tests; real vCenter, Hyper-V, Proxmox, Prism and HyperCore hosts are not yet validated."
  ]
 },
 {
  "id": "guard",
  "group": "Safety",
  "title": "Protect production while copying",
  "where": "Help → Settings",
  "runs": "every computer that copies",
  "lede": "Copies never eat the datastore space or bandwidth production needs. Rounds wait for room, a running round stops before space runs out, and copies are capped and paced.",
  "shots": [
   {
    "name": "settings-production",
    "label": "Settings",
    "screen": "Help → Settings",
    "pins": [
     [
      "#pgReservePct",
      "Keep free",
      "Before a snapshot or checkpoint, the datastore or volume must keep this much free. Otherwise the round waits and retries; nothing changes on the VM."
     ],
     [
      "#pgStopPct",
      "Stop level",
      "A running copy is stopped and its snapshot removed if free space falls below this."
     ],
     [
      "#pgMaxCopies",
      "Copies at once",
      "In all, per source datastore, per source host and per destination host."
     ],
     [
      "#pgBizMbps",
      "Bandwidth",
      "A limit for business hours and another for other times, on top of each plan's and wave's own limit."
     ]
    ]
   }
  ],
  "say": [
   "Explain why: a forgotten snapshot filling a datastore is the classic way a migration takes production down.",
   "Show the hold reason in a plan row when a round waits for space."
  ],
  "guard": [
   "Never takes a snapshot before the space check, and never holds or stops a cutover.",
   "Waiting is never counted as a failure.",
   "Replication agents check their own volumes before taking shadow copies."
  ],
  "limits": [
   "Real datastore free space during concurrent snapshots is not yet field-validated."
  ]
 },
 {
  "id": "updates",
  "group": "Safety",
  "title": "Updates and signing",
  "where": "Help → About and updates",
  "runs": "every installed copy",
  "lede": "The portable EXE updates itself in place, only when you press Install. Every release is signed, and the previous version is kept for automatic rollback.",
  "shots": [
   {
    "name": "about",
    "label": "About and updates",
    "screen": "Help → About and updates",
    "pins": [
     [
      "#aboutUpdate",
      "Update status",
      "Up to date, checking, or a new version with its notes. When an update exists a bar appears at the top with the first release-note bullets."
     ],
     [
      "#updateCheckButton",
      "Check now",
      "The app also checks every few minutes. A cached, offline or failed check never claims to be up to date."
     ],
     [
      "#aboutChannel",
      "Channel",
      "Stable by default."
     ]
    ]
   }
  ],
  "say": [
   "Show the published release page: EXE, manifest, checksums and release notes."
  ],
  "guard": [
   "Nothing downloads or installs by itself, and installing waits while a collection, migration step or restore runs.",
   "Signed with Azure Artifact Signing; a release fails rather than ship unsigned.",
   "The download is checked by size, SHA-256 and its Windows version data before it runs, and a failed start puts the old version back."
  ]
 },
 {
  "id": "safety",
  "group": "Safety",
  "title": "Safety and honest limits",
  "lede": "What the app will never do, and what has and has not been proven on real hardware."
 }
];
