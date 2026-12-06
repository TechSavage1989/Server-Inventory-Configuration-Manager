## Release preparation for 3.5.5

3.5.5 release preparation (2026-12-02). Write reports lists every report again (#554). Role badges come from a read-only check of what Windows reports, with automatic detection that Help > Settings can turn off (#552, rule 169). Tools in Customize toolbar, rolling stages and the wave board's waves are put in order by dragging a grip, with a drop line, or by the arrow keys on the focused grip; the up and down arrow buttons are gone (#551, rule 171). The published upgrade starts from the signed v3.5.4 executable, SHA-256 eaae3ab5e7dca96ab722a4cd6049fa44f15b04729619cdf666b29c8265beeb2d. Dragging with a real mouse and touch screen on Windows still needs field validation.

## Release preparation for 3.5.17

Every report exports as an interactive web page, Word and PDF, the server inventory report gets Open PDF through a headless print in an app-owned temporary profile, and Directory and Exchange's Write report opens a format window that shows failures (#606, rule 186). Remote reads use DNS names and Kerberos and the collector starts no shells or temp compiles (#605, rule 185). The published upgrade starts from v3.5.8. Headless printing with Edge on a real Windows server still needs field validation.

## Release preparation for 3.5.15

Directory containers expand in the tree and open at a Contents tab (#596, rule 178). Servers is one list with This server first, What to collect has its own page, and Recorded hosts is Discovered devices (#597, rules 172 and 125). The published upgrade starts from v3.5.8. Both still need field validation on a real domain and Windows screen.

## Release preparation for 3.5.14

Directory and Exchange object pages let values be selected and copy key identifiers with one click (#590, rule 178). The Sources view fits the list to its rows, gives the rest to the details, and lists findings compactly, worst first (#591, rule 181). The published upgrade starts from v3.5.8. Both still need field validation on a real Windows screen.

## Release preparation for 3.5.13

v3.5.12 published 2026-12-05 23:41 UTC, signed. Its published-upgrade check (from v3.5.8) failed: the manifest named TechSavageWorks, which 3.5.10 and older refuse, so they never showed Download. 3.5.13's manifest names TechSavage1989 in its release and download addresses again (Build-ReleaseManifest.ps1 `$manifestOwner`); GitHub redirects them, and 3.5.11 and later accept both owners. The application is unchanged apart from the version.

## Release preparation for 3.5.12

The update feed, release listing, manifests, release scripts and README name TechSavageWorks now that 3.5.11, which accepts both owners, has shipped. Installs of 3.5.10 and older still read the old feed address through GitHub's redirect. The published upgrade starts from the signed v3.5.11 executable.

## Release preparation for 3.5.11

Directory and Exchange's tree manages Group Policy links, inheritance, OUs, accounts and Exchange databases through the guided fixes' preview, approval, record and undo (#582, rule 180). The tree asks once for a password, keeps it with remembered sign-ins, lists unreadable policies and has a right-click menu (#584, rule 178). Updates notify Explorer so no ghost desktop icon stays (#583, rule 12), and the updater accepts the TechSavageWorks repository (#578); the feed URLs stay on TechSavage1989 until a release accepting both owners has shipped, so they move in 3.5.12. Windows CI jobs can run on Server2025 runners (#580, rule 179). The published upgrade starts from the signed v3.5.10 executable, SHA-256 dc12d52a4c5776007fe5561e0a63b6f7b5b0119e786c18f879042bf5783c3fac. Each directory change on a real domain still needs field validation.

## Release preparation for 3.5.10

Discovery's This server and Other servers are one Servers tool with a switch at its top that opens the way used last (#572, rule 172). The Directory and Exchange report, and Write reports' directory kind, is an object tree with Directory, Group Policy and Exchange views, object pages, breadcrumbs and Back (#573, rule 177). The published upgrade starts from v3.5.9. Not field-validated on a real domain.

Directory and Exchange has a Tree view like Discovery's: OUs open on demand, Group Policy shows link order, enforced and link-off, and object pages offer the guided fixes (#576, rule 178). A VM keeps its old hardware identity on Hyper-V only when all of it fits there (#574). Your own Server2025 runner builds the Windows executable for pushes and manual CI runs (#575).

## Release preparation for 3.5.9

Directory and Exchange offers guided fixes on its findings: turn on the Active Directory Recycle Bin, add a global catalog, turn off ticked stale accounts and mount a dismounted Exchange database, each previewed, approved, recorded and undone where possible (#571, rule 176). A domain read refused by the domain ("An operations error occurred", a local account or a sign-in with no domain credentials) now says so in plain words with Change account (#571, rule 175). The published upgrade starts from v3.5.8. Not field-validated on a real domain or Exchange server.

## Published 3.5.8

v3.5.8 was published 2026-12-05 11:50 UTC from main 64c02e2 (batch #565 with #564, #566, #567 and #568). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/47515345073 passed: signed build, the whole Windows suite on the signed bytes, publication and the published upgrade from v3.5.7. Stable EXE SHA-256 4a267e34d9928f65695ecc99d7b7540b99eacd9e9b87bde0ef67b79910b5e431, 38110504 bytes.

## Release preparation for 3.5.8

Discovery's Directory and Exchange tool reads Active Directory over LDAP, Exchange Server through its own PowerShell endpoint and Exchange Online through Microsoft Graph, read only and from Windows Server 2012 (#567, rule 175). Entra ID joined VMs get a warning before the cutover and a read-only Work or school account step in the fix-up (#566, rule 174). Releases sign only the scripts whose source changed (#564, rule 26). The published upgrade starts from the signed v3.5.7 executable, SHA-256 53332cc56d7f2310afa8a2913932897a642851fff002be75352869ff57e95340. Reads of a real forest, Exchange Server and tenant still need field validation.

## Published 3.5.7

v3.5.7 was published 2026-12-02 22:08 UTC (5:08 PM Eastern) from main 2625fd4 (batch #563 with #561 and #562). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46979772278 passed: signed build, the whole Windows suite on the signed bytes, publication and the published upgrade from v3.5.6. Stable EXE SHA-256 53332cc56d7f2310afa8a2913932897a642851fff002be75352869ff57e95340, 37646632 bytes, the baseline for the next published-upgrade check.

## Release preparation for 3.5.7

A long reason, error or note folded to one line with Details now shows its whole text once when opened, ending in Less, instead of the short line above the full text (#561); it is the shared fold of every details pane, list and banner. The published upgrade starts from the signed v3.5.6 executable, SHA-256 dadc14ca4f7f46775764bcb6f6589dafa74552c9d77a246a3f0d1771260780a8. The fold on a real high-DPI screen still needs field validation.

## Published 3.5.6

v3.5.6 was published 2026-12-02 19:55 UTC (2:55 PM Eastern) from main d408b96a (batch #560 merge commit 908291f8 with #553, #556, #557 and #559). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46954959843 passed: signed build, the whole Windows suite on the signed bytes, publication and the published upgrade from v3.5.5. Stable EXE SHA-256 dadc14ca4f7f46775764bcb6f6589dafa74552c9d77a246a3f0d1771260780a8, 37646128 bytes, the baseline for the next published-upgrade check. Not field-validated: reports of a real customer estate with many clusters, and Other servers across a real domain.

## Release preparation for 3.5.6

Status, environment and operations reports look and work like the Discovery and readiness report: a side tree, a summary page, one page per cluster, vCenter or host, an environment read twice reported once, and empty tables and columns left out (#556, rule 170). Discovery's Other servers tool reads other Windows servers over PowerShell remoting, from typed names, Active Directory, recorded hosts or Discovery VMs, with checks that say how to fix each problem (#557, rule 172). Lists leave no empty space under their actions and every details pane's VM actions are in its Tasks column (#553, rule 173). The published upgrade starts from the signed v3.5.5 executable, SHA-256 f64cab864b9fc5a1f5a95a692ae0a06524a2fa2dd446bb6595e5e8cf581d97fe. Reports of a real customer estate with many clusters still need field validation.

## Published 3.5.5

v3.5.5 was published 2026-12-02 17:32 UTC (12:33 PM Eastern) from main dda5d9c0 (batch #558 merge commit 82b0510f with #551, #552, #554 and #555). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46932904817 passed: signed build, the whole Windows suite on the signed bytes, publication and the published upgrade from v3.5.4. The batch's tree was identical to the prep pull request's tested head, so its results were reused. Stable EXE SHA-256 f64cab864b9fc5a1f5a95a692ae0a06524a2fa2dd446bb6595e5e8cf581d97fe, 37392168 bytes, the baseline for the next published-upgrade check. Not field-validated: dragging with a real mouse and touch screen on Windows, and role detection on Windows Server 2012 R2 to 2025.

## Published 3.5.4

v3.5.4 was published 2026-12-02 16:03 UTC (11:03 AM Eastern) from main 58f4b419 (batch #550 merge commit 117f58c6 with #544, #546, #547 and #549). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46919622172 passed: signed build, the whole Windows suite on the signed bytes, publication and the published upgrade from v3.5.3. The batch reused every Windows and Linux result of the prep pull request. Stable EXE SHA-256 eaae3ab5e7dca96ab722a4cd6049fa44f15b04729619cdf666b29c8265beeb2d, 37333288 bytes, the baseline for the next published-upgrade check. Not field-validated: reports from a real customer's estate and the Excel files in older Excel versions.

## Release preparation for 3.5.4

3.5.4 release preparation (2026-12-02). All jobs and servers' Write reports writes migration, environment (as-built, capacity, hardware, storage, networks, licensing) and operations reports as an interactive web page, Word, PDF, Excel, CSV, Markdown or JSON, with an Options step, and every report on disk can be saved elsewhere with Save a copy (#544, #547, rule 170). CI reuses Linux checks for a tree that already passed them (#546, rule 85). The published upgrade starts from the signed v3.5.3 executable, SHA-256 dfdfeedeccaca3afd62e2101c3ad4fe9d3abc459f573ffc86974fe04a3f007ba. Reports from a real customer's estate and the Excel files in older Excel versions still need field validation.

## Published 3.5.3

v3.5.3 was published 2026-12-02 15:14 UTC (10:14 AM Eastern) from main 1cd01e41 (batch #545 merge commit c9898777 with #521, #536, #540, #542 and #543). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46909118390 passed: signed build, the whole Windows suite on the signed bytes, publication and the published upgrade from v3.5.2. Stable EXE SHA-256 dfdfeedeccaca3afd62e2101c3ad4fe9d3abc459f573ffc86974fe04a3f007ba, 36759336 bytes, the baseline for the next published-upgrade check. Not field-validated: the new icons and dark mode on a real high-DPI screen.

## Release preparation for 3.5.3

3.5.3 release preparation (2026-12-02). Every feature has its own icon and the status bar buttons follow light and dark mode; every greyed-out button and menu item says why on hover; a VMware VM a plan cut over opens its new VM's console and its plan row from Discovery (#536, rules 166 to 168). A VM has the same actions in Migration plans, All jobs and servers, Roll back and Discovery (#540, rule 165). The published upgrade starts from the signed v3.5.2 executable, SHA-256 bc3982d3e1c36156010976298ff2ac98d6d02ae2c3c4ae93cf43a6e0d601193e. The new icons on a real high-DPI screen still need field validation.

## Published 3.5.2

v3.5.2 was published 2026-12-02 13:59 UTC (8:59 AM Eastern) from main d45ca486 (batch #541 merge commit 8b1cf0c with #515, #528, #530, #531, #532, #533, #534, #535, #537, #538 and #539). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46894544616 passed: signed build, the whole Windows suite on the signed bytes, publication and the published upgrade from v3.5.1. Stable EXE SHA-256 bc3982d3e1c36156010976298ff2ac98d6d02ae2c3c4ae93cf43a6e0d601193e, 36718384 bytes, the baseline for the next published-upgrade check. Not field-validated: finding the owner node on a real cluster after a VM moved, and the SQL checks inside a real test VM.

## Release preparation for 3.5.2

3.5.2 release preparation (2026-12-02). Every step that acts on a Hyper-V VM by its ID asks which node holds it when it starts, instead of the host recorded at the cutover: fix-ups, role checks, roll back, checkpoints, Make highly available and Delete the new VM (#531, rule 160). The VM console of a clustered VM opens on the node that owns it, and Virtual Machine Connection and the enhanced session do too (#530, rule 68). The published upgrade starts from the signed v3.5.1 executable, SHA-256 e4b6b893e8c58a96916538de695c567948d249ad166aba00be9b0a2fe6a850fd. Finding the owner node on a real cluster after a VM moved still needs field validation.

## Published 3.5.1

v3.5.1 was published 2026-12-02 11:39 UTC (6:39 AM Eastern) from main ff4ab37 (batch #529 merge commit 9e2e332 with #510, #512, #513, #514, #516, #517, #518, #519, #525, #526 and #527). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46871514339 passed: signed build, the whole Windows suite on the signed bytes, publication and the published upgrade from v3.5.0. Stable EXE SHA-256 e4b6b893e8c58a96916538de695c567948d249ad166aba00be9b0a2fe6a850fd, 36340520 bytes. Not field-validated: the stacked row progress and Stop copies and install on a real Hyper-V host, and the Hyper-V memory balancer check (#525) during a real cutover.

## Release preparation for 3.5.1

3.5.1 release preparation (2026-12-02). Whatever runs for a row now shows in the row itself as a short label, a bar and its percentage, not only in the details pane: Migrate again checking the copies or deleting the new VM, a leftover VM's clean-up, Verify copy, adding the cluster role, a fix-up and the role checks in Migration plans and All jobs and servers, a running roll back and a SQL database's step (#510, rule 152). All plans lists every VM again (a VM in sync with no cutover scheduled stopped the list from drawing), Pause on one VM stops its running copy at once, Stop copies and install installs an update while plan copies run and carries on with them after the restart, plans are picked from one dropdown with a search, running work is stacked in one row cell and details panes list each action once in Tasks (#510, rules 132, 135 and 137). Light and dark mode, a customizable toolbar, compact General settings and consoles in VM right-click menus are in it too (#517, rule 151), with the snapshot check after each copy round (#516) and making room on the cluster for a VM that will not fit (#519) and the check of the old server before a SQL Server or domain controller cutover (#518), and a cutover that checks the memory Hyper-V can actually give the new VM before it shuts the old one down (#525). Per-VM plan settings (#513), the SQL Server and domain controller full-read setting (#512) and one running-VM read per source host and datastore (#514) are in the batch too. The published upgrade starts from the signed v3.5.0 executable, SHA-256 1a2b608e8d1115155edd568ebff863d58457b7dd3a50ff86160b7aa29a86d61d. The rows during a real Migrate again on a Hyper-V host still need field validation.

## Published 3.5.0

v3.5.0 was published 2026-12-02 08:41 UTC (3:41 AM Eastern) from main 299492c (fixes #497, #498, #500, #501, #502, #504, #506 and #507, folded in #508, batch #509). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46841886060: signed build, the whole Windows suite on the signed bytes and publish passed; the published upgrade from v3.4.17 passed. The executable's SHA-256 is 1a2b608e8d1115155edd568ebff863d58457b7dd3a50ff86160b7aa29a86d61d (36056880 bytes), the baseline for the next published-upgrade check. RoleCheck on a real SQL Server and domain controller after a cutover still needs field validation.

## Release preparation for 3.5.0

3.5.0 release preparation (2026-12-02). SQL Server and domain controller VMs of a migration plan are read in full at cutover, any VM is read in full after a failed round, a consolidation or an ESXi host restart, read-only role checks inside Windows gate Fixed up with Roll back offered on failure, and the old VM keeps its name until they pass (#497, rule 145). The published upgrade starts from the signed v3.4.17 executable, SHA-256 76ea82e8da6fb316e85067162ee89de0c70d390e7834e30720f379c70e2945d9. RoleCheck on a real SQL Server and domain controller after a cutover still needs field validation. It also ships the copy check that re-reads differing chunks (#501), All jobs and servers matching Migration plans with All plans (#500), right-click menus, a menu bar, icon toolbar and Tasks column (#504), local 12-hour times (#498), Mark as fixed up on a failed step (#502) and starting a plan's VM on any node of this computer's cluster (#507).

## Published 3.5.0

v3.5.0 was published 2026-12-02 08:41 UTC (3:41 AM Eastern) from main 299492c (fixes #497, #498, #500, #501, #502, #504 and #507, fold #508, batch #509 merge commit 299492c, release dispatched for 3.5.0 because main's release/VERSION already held it). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46841886060 passed: signed build, the whole Windows suite on the signed bytes, publish, and the published upgrade from v3.4.17. The executable's SHA-256 is 1a2b608e8d1115155edd568ebff863d58457b7dd3a50ff86160b7aa29a86d61d (36056880 bytes), the baseline for the next published-upgrade check. README screenshots of All jobs and servers and Migration plans were recaptured from the demo and the tour text mentions the role checks, All plans, right-click menus and 12-hour times. RoleCheck on a real SQL Server and domain controller after a cutover still needs field validation.

## Published 3.4.17

v3.4.17 was published 2026-12-01 15:04 UTC (10:04 AM Eastern) from main 9cafb8c (fixes #488, #492 and #493, preparation #494, batch #495 merge commit ccfa8c5, publication #496). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46672625903 passed: signed build, the whole Windows suite on the signed bytes, publish, and the published upgrade from v3.4.16. The executable's SHA-256 is 76ea82e8da6fb316e85067162ee89de0c70d390e7834e30720f379c70e2945d9 (35849512 bytes), the baseline for the next published-upgrade check. The new layouts on a real high-DPI screen still need field validation.

## Release preparation for 3.4.17

3.4.17 release preparation (2026-12-01). Roll back, Recorded hosts, Replicate servers and Alerts show one line per item with a details pane, list columns can be resized and are remembered, percentages are never cut off and rows carry only a short hint (#488, rule 137); Backups and identity and Move SQL databases use the same one-line rows and details pane (#493). Wave checks, cutover actions, agent setup and alert settings sit in pinned panels out of the lists (#492). The published upgrade starts from the signed v3.4.16 executable, SHA-256 79e2c50ed5dc87889e3482854359358c647be3d7b85fcfdfc1240758620bbead. The new layouts on a real high-DPI screen still need field validation.

## Published 3.4.16

v3.4.16 was published 2026-12-01 13:31 UTC (8:31 AM Eastern) from main 4f9efda3e6b43492097b3e0a75fe1100f5f5c13c (fixes #484, #485, #486 and #487, preparation #489, batch #490 merge commit 7a6803c, publication #491). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46655317644 passed: signed build, the whole Windows suite on the signed bytes, publish, and the published upgrade from v3.4.15. The executable's SHA-256 is 79e2c50ed5dc87889e3482854359358c647be3d7b85fcfdfc1240758620bbead (35815216 bytes), the baseline for the next published-upgrade check. The README, tour and demo were refreshed in #489. Reading the Shielded VM certificate store on real cluster nodes still needs field validation.

## Release preparation for 3.4.16

3.4.16 release preparation (2026-12-01). Tool headers and banners take one line, with About for the rest (#487); Migration plans keeps the action bar and details pane at the bottom of the window when the pane is resized or hidden (#484, rule 137); a VM with a virtual TPM starts only on a node whose Shielded VM local certificates every other node holds (#486, rule 140); Check the old VM shows its reading and a cluster role read as Offline is read again (#485). The published upgrade starts from the signed v3.4.15 executable, SHA-256 56cbb06a0c4f9dcab264c73f3fbb9a6196bd6ac4071bd60260bf63fdc6495304. Reading the Shielded VM certificate store on real cluster nodes still needs field validation.

## Published 3.4.15

v3.4.15 was published 2026-12-01 12:25 UTC (7:25 AM Eastern) from main b6cf244822bd1141083eb6c84f1a984dc36ebaa5 (fix #479, preparation #481, batch #482 merge commit 7a59250, publication #483). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46644090762 passed: signed build, the whole Windows suite on the signed bytes, publish, and the published upgrade from v3.4.14. The executable's SHA-256 is 56cbb06a0c4f9dcab264c73f3fbb9a6196bd6ac4071bd60260bf63fdc6495304 (35787568 bytes), the baseline for the next published-upgrade check. The README, tour and demo were refreshed in #481. Dynamic memory on a real Hyper-V host still needs field validation.

## Release preparation for 3.4.15

3.4.15 release preparation (2026-12-01). Dynamic memory on Hyper-V gets its own minimum and maximum per plan VM, and a cutover with no node that has room offers Turn on Dynamic Memory beside Start with less memory (#479, rule 141). The published upgrade starts from the signed v3.4.14 executable, SHA-256 34c2932d0281e7225c69bcb406a2ac9061ed1e9a08d4d3447725198418a00faa. Dynamic memory on a real Hyper-V host still needs field validation.

## Published 3.4.14

v3.4.14 was published 2026-12-01 11:35 UTC (6:35 AM Eastern) from main 9bc39afa16a6ecde3dbd9b1d77a4e1e72fa82a67 (fixes #466, #470, #471, #472, #475 and #476, batch #478 merge commit 97853e2, publication #480). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46635995131 passed: signed build, the whole Windows suite on the signed bytes, publish, and the published upgrade from v3.4.13. The executable's SHA-256 is 34c2932d0281e7225c69bcb406a2ac9061ed1e9a08d4d3447725198418a00faa (35772208 bytes), the baseline for the next published-upgrade check. The tour and demo were refreshed with the 3.4.15 preparation. Reading every node of a real cluster, creating on a node other than the plan's and dynamic memory on a real host still need field validation.

## Release preparation for 3.4.14

3.4.14 release preparation (2026-12-01). Migration plans and All jobs and servers show one line per VM or server with a details pane pinned under the list (#472), and New migration, Migration plans and Build Hyper-V hosts pick the source host or cluster in place (#471, rule 138). A migration plan's cutover reads each Hyper-V node's free memory and processors before it touches the source, starts the new VM on a node with room when its copies are on a Cluster Shared Volume, and otherwise stops with Start on another node or Start with less memory (#466, rule 140); each plan VM can get its own memory, dynamic memory and processors on Hyper-V without changing the VMware VM (#466, rule 141). When a cutover made the new VM but could not start it, the row says why and offers Use this VM and finish the cutover, and memory checks count the headroom a start takes (#475, rule 130); warnings and errors are plain with a fix button and Check now, and fix-ups find their old VM and host by themselves (#470, rule 136); Fix up without an account is offered in Prepare and fix up (#476). The published upgrade starts from the signed v3.4.13 executable, SHA-256 3ad5cfb6d9738a434139629e05aa2e1f662508abacd73a27ccc23d0ceaf40187. Reading every node of a real cluster, creating on a node other than the plan's and dynamic memory on a real host still need field validation.
## Published 3.4.13

v3.4.13 was published 2026-12-01 09:46 UTC (4:46 AM Eastern) from main 4b3e6abb31aa6cf067d5db7126359ceae673caaf (fixes #464 and #463, batch #467 merge commit fd4faad6, publication #469). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46617804613 passed: signed build, the whole Windows suite on the signed bytes, publish, and the published upgrade from v3.4.12. The executable's SHA-256 is 3ad5cfb6d9738a434139629e05aa2e1f662508abacd73a27ccc23d0ceaf40187 (35499304 bytes), the baseline for the next published-upgrade check. README screenshots of Migration plans and All jobs and servers were recaptured from the demo after publication; the tour and demo were refreshed in #464. The pinned layout on a real high-DPI screen still needs field validation.

## Release preparation for 3.4.13

3.4.13 release preparation (2026-12-01). Migration plans and All jobs and servers pin their summary, filters and plan actions at the top and the actions for selected rows at the bottom while the list scrolls; plans sit in one line of tabs with a done-of-total badge, New plan never moves, and the plan last shown opens again after a restart (#464, rule 135). All jobs and servers shows the plan row's live step and rollback box (#463, rule 52). The published upgrade starts from the signed v3.4.12 executable, SHA-256 f5dedbb65dc216bb0d099a3a8915c62864df1ff5f868a2ed9e6b22f65f736663. The pinned layout on a real high-DPI screen still needs field validation.

## Published 3.4.12

v3.4.12 was published 2026-12-01 09:05 UTC (4:05 AM Eastern) from main 025d379c3d62af2b87899c0518b496fd39146b2a (fixes #458, #460 and #459, release notes #462, batch #461 merge commit bb67f0f1, publication #465). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46611325957 passed: signed build, the whole Windows suite on the signed bytes, publish, and the published upgrade from v3.4.11. The executable's SHA-256 is f5dedbb65dc216bb0d099a3a8915c62864df1ff5f868a2ed9e6b22f65f736663 (35488040 bytes), the baseline for the next published-upgrade check. Still not field-validated: adding a role on a real Windows Server 2025 cluster through the fixed script, the guest UUID byte order on every VMware hardware version, and the Prepare and fix up wizard against a real Linux guest.

## Release preparation for 3.4.12

3.4.12 release preparation (2026-12-01). One VM of a migration plan pauses and resumes by itself, pausing the whole plan says what scheduled cutovers it holds and needs the plan's name, and an overdue scheduled cutover says why with Resume and cut over now and the Cutover overdue alert (#458, rule 132). Make highly available passes the node to Get-Cluster as -Name, because Windows Server 2025 bound -Cluster to its ClusterSet parameter and refused the role (#458, rule 127). The published upgrade starts from the signed v3.4.11 executable, SHA-256 f4f1a19f05328268dea6de5beef53d45a704a48d0870e5ff939a858c5b6280a9. Adding a role on a real Windows Server 2025 cluster through the fixed script still needs field validation. It also ships the guest UUID kept as Windows saw it on VMware with a UUID and serial check in the fix-up (#460), and the one-headline migrated VM row and the Prepare and fix up wizard (#459, rules 133 and 134).

## Published 3.4.11

v3.4.11 was published 2026-12-01 06:30 UTC (1:30 AM Eastern) from main e7cff6fb9736ba12cbf5575fcb7ebcf72c8a041f (fixes #450 and #446, prepare #454, batch #455 merge commit e9b812db, publication #456). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46589597946 passed: signed build, the whole Windows suite on the signed bytes, publish, and the published upgrade from v3.4.10. The executable's SHA-256 is f4f1a19f05328268dea6de5beef53d45a704a48d0870e5ff939a858c5b6280a9 (35429160 bytes), the baseline for the next published-upgrade check. On #446 the Build Hyper-V hosts guided-setup workspace check failed once on Windows, passed locally on the same tree and passed on its one re-run. It has not been reproduced. Still not field-validated: clean-up of a real leftover VM on a cluster node, the memory check against a real host, and tab reordering in the built-in WebView2 window.

## Release preparation for 3.4.11

3.4.11 release preparation (2026-12-01). A migration plan's cutover recognises a VM an earlier cutover left on the Hyper-V host and offers Clean up and cut over again, checks the host's free memory before it starts the new VM, and stops syncing over a new VM that already runs (#450, rule 130). Every tab strip can be reordered by dragging, Ctrl+Shift+arrows or a right-click menu, kept in the remembered places (#446, rule 131). The published upgrade starts from the signed v3.4.10 executable, SHA-256 cad78ac0bd4946634dccb92c5c74abd0fc8d925243334c859491678fb87a4026. Clean-up of a real leftover VM on a cluster node still needs field validation.

## Published 3.4.10

v3.4.10 was published 2026-12-01 05:18 UTC (12:18 AM Eastern) from main 2a8b06ba57653f05de29d4d014ca22ee7070c6d7 (fixes #440, #441, #447, #448, prepare #445, notes #449, batch #451 merge commit 442c8077, publication #452). Publish Release run https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46580707675 passed: signed build, the whole Windows suite on the signed bytes (four Go shards, three workspace parts, reports and native checks), publish, and the published upgrade from v3.4.9 (job 142419236426, passed 05:32 UTC). Executable SHA-256 cad78ac0bd4946634dccb92c5c74abd0fc8d925243334c859491678fb87a4026 (35352368 bytes); this is the baseline for the next published-upgrade check. The batch's Windows suite was reused from the earlier pass of the same files (rule 85). After publication the README describes the verify bar, high availability after cutover, the Rolled back state, Fix up without an account and plain checkpoint names; the tour and demo already show 3.4.10 (`check_tour.py` and `build_demo.py --check` pass). Not field-validated: read-back rates during a real cutover verify, adding a real cluster role, deleting a real rolled-back VM, and the offline fix-up on a domain-joined VM.

## Release preparation for 3.4.10

3.4.10 release preparation (2026-12-01). Verifying new copies now shows the same live bar as copying, with percent, bytes checked of the total, read speed and time left, in Migration plans, Verify copy, All jobs and servers, Move VMs and the transfer lists (#440, rule 126). The published upgrade starts from the signed v3.4.9 executable, SHA-256 73148b82afc3aa40140ac548621a848d6aff2efe8e3cf23573448242badf5fa4. Read-back rates during a real cutover verify on a Hyper-V host still need field validation. It also ships the release/next fixes for migration plans: VMs of a plan set up for high availability are added to the failover cluster right after their cutover, a rolled-back VM shows as Rolled back with Delete the new VM and Migrate again, and Fix up without an account fixes a moved Windows VM from its Hyper-V host when no guest password is known (#441, rules 127 to 129).

## Published 3.4.9

v3.4.9 (main 3b02a70) passed the Publish Release run 46567215659: signed build, Go tests in four shards, workspace and report browser checks, native Test-Binary and Test-UpdateInstall on the signed bytes, publication and the published upgrade from v3.4.8. Executable SHA-256 73148b82afc3aa40140ac548621a848d6aff2efe8e3cf23573448242badf5fa4. Recorded hosts and drafting from recorded hosts are covered by synthetic Go and workspace tests only.

## Release preparation for 3.4.9

3.4.9 release preparation (2026-12-01). Recorded hosts keeps every host and cluster read, removed ones included, across restarts, and Build Hyper-V hosts drafts plans from recorded ESXi and Hyper-V hosts (#437, rule 125); Build Hyper-V hosts shares the New migration wizard design (#436, rule 124). The published upgrade starts from the signed v3.4.8 executable, SHA-256 8886cff07f14ab7d91e6187d6357defe6fc1048daf782381020bd2da61f0d9d3. Recorded Hyper-V switch types, team members and drafting from a real removed host still need field validation.

## Release 3.4.8

Stable version 3.4.8 was published at 02:34 UTC on 2026-12-01 (9:34 PM Eastern, November 30) from commit 1d3778e668738c8580f5acd58d5e4349cc285198. [Release v3.4.8](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.4.8), fix [#430](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/pull/430), preparation [#431](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/pull/431), batch [#434](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/pull/434) (merge commit `2ffea95`), publication [#435](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/pull/435).

- Executable SHA-256 `8886cff07f14ab7d91e6187d6357defe6fc1048daf782381020bd2da61f0d9d3` (35,011,888 bytes), signed and timestamped with Azure Artifact Signing. This is the next release's upgrade baseline.
- The [release workflow](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46560508264) built, signed and tested the signed build (four Go shards, three workspace parts, reports and native checks), published it and verified the public feed and downloads. The update feed's notes are plain text.
- The published 3.4.7 executable downloaded 3.4.8 through the app and restarted into it; settings, the desktop shortcut, cleanup and rollback were verified ([Windows upgrade results](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46560508264/job/142352603932), passed 02:48 UTC).
- README describes the Linux cutover behaviour. The tour and demo already show 3.4.8 (`check_tour.py` and `build_demo.py --check` pass); no screen changed.
- Not field-validated: the after-cutover script and DNS changes on a real Linux guest on Hyper-V.

## Release preparation for 3.4.8

3.4.8 release preparation (2026-12-01). Linux cutover actions now run after the SSH fix-up finishes, fails or is skipped, Windows-only cutover options are turned off for Linux VMs, and update notes are plain text in the feed and the application (#430). The published upgrade starts from the signed v3.4.7 executable, SHA-256 0a2ddf9c8e38f022152829fd158a493dbed120a4be20a99fe3ceb86d12272871. The Linux post-cutover script path is covered by Windows CI only; real Linux guests on Hyper-V still need field validation.

## Release preparation for 3.4.7

3.4.7 release preparation (2026-11-30). Guided Hyper-V builds (#426), customer and site workflows (#413), Linux guest fix-up and changed-block tracking (#416), and local replication agent installation (#425) ship with the migration, recovery point, alert and cutover changes in the batch. The published upgrade starts from the signed v3.4.6 executable, SHA-256 e61fdfd15ff98761097becb238e2eff7f80e00ef3b2d2a9e0238058d8fe24876. Physical cluster failover, SAN access and production Linux workloads still require field validation.

### Publication and Windows upgrade

Stable version 3.4.7 was published on November 30, 2026 (Eastern time) from commit ede900d95eba5009c4b3196cba71effbf6a2a562. [Release v3.4.7](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.4.7) and [publication PR #429](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/pull/429)

- The Windows executable has SHA-256 0a2ddf9c8e38f022152829fd158a493dbed120a4be20a99fe3ceb86d12272871.
- The release batch passed source validation. The full Windows suite passed on the same source tree, including native, browser and report checks. [Batch CI](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46553651453) and [full Windows source checks](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46492469592)
- The release workflow signed and timestamped the executable, tested the signed build and verified the public update feed and downloads. The published 3.4.6 executable downloaded 3.4.7 through the app and restarted. The Windows test also verified saved settings, the existing desktop shortcut, cleanup and rollback. [Release workflow](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46555146486) and [Windows upgrade results](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46555146486/job/142333332761)

The README follows the seven pages of Build Hyper-V hosts. The demo matches the production interface. A browser walkthrough with fictional data covered a standalone host, a two-node cluster, optional ESXi import, an iSCSI portal, a quorum witness, the review summary, VM availability guidance and reading an existing cluster. The two README screenshots and the tour screenshot were captured from 3.4.7. The tour screenshot check passed. Physical cluster failover and SAN access still require field validation.

## Local agent setup only - 2026-11-30

Source validation for AGENTS.md rule 123: the former remote agent installation API refuses before reading credentials; Linux installation refuses before opening a connection; local agent service creation and existing pairing/jobs remain supported. Passed with Go 1.20.14: focused SSH trust/refusal, agent binary validation, no-PowerShell/no-shadow-deletion, all-server and replication-runbook checks. The Windows test binary compiles with the new refusal-before-payload regression tests; runtime execution belongs to Windows CI.

Five focused browser workspace checks passed against the actual interface and production CSP with synthetic data: local Windows/Linux setup and pairing (including the control-layout sweep), the existing replication job/cutover flow, All jobs and servers, New migration server replication, and low-resolution windows at 800x600 and 1024x768 screen sizes. The faster New migration setup path exposed an old fixture timing dependency on the next state poll; the test now selects its confirmation preference through Help > Settings before the flow. Assertions and product behavior were retained. Baseline provenance, repository layout, demo freshness and tour checks passed. README and the two affected tour screenshots were captured from the actual interface/demo and visually reviewed. No field validation, service installation, remote host operation or shadow-copy deletion was performed.

## 3.4.6 release preparation — 2026-11-30

Patch release (the coordinator assigned it on 2026-11-30 and the owner's standing approval covers publishing). 3.4.6 carries sortable tables (#407, AGENTS.md rule 105): every table whose header row is plain text sorts by any column (ascending, descending, original order) with natural orders for dates, ages, sizes, durations, percentages, IPv4 addresses and lifecycle states, keyboard-accessible header buttons and a fixed-width CSS indicator so nothing moves; sorts are re-applied by a MutationObserver after every redraw and saved per table in `Settings\ui-place.json` (`place.sort`). Roll back's cards gained a Sort by select. Validation: `scripts/test_workspace.cjs` check "Every table sorts by its columns" plus the full three-shard workspace suite passed locally in Chromium; CI on #407 passed. The published-upgrade job upgrades from v3.4.5. Not field-validated: sorting very large live lists on a real installation.

## 3.4.5 published — 2026-11-30

- [Release v3.4.5](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.4.5), published 12:21 UTC (7:21 AM ET) from `main` at `4d21368957398359f7b7cf6922cadc496dc10c20` (version PR #408). Batch #406 (#397 remembered places, #405 prep) reached `main` as merge commit `b1313cf`, and `release/next` was fast-forwarded to it.
- Executable SHA-256 `afa6cc8033f407795bd57b627bb5ffb1a7a5b5c312350df72768fa8f1d441c11`, signed with Azure Artifact Signing.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46416289997) passed every job: build and signing, native tests, the four Go shards, the browser workspace and report checks, publication, and the published-upgrade job from v3.4.4.
- Limitations: remembered places are not yet field-validated across an update of a real installation with many open Discovery connections.

## 3.4.5 release preparation — 2026-11-30

Patch release (owner approved the merge on 2026-11-30 and the standing approval covers publishing). 3.4.5 carries remembered places (#397, AGENTS.md rule 104): each Discovery connection keeps its tree view, open branches, open page and tab, filters and scroll by server and server type, every tab and tool keeps its scroll, and the top tab, tools and places are saved in `Settings\ui-place.json` through `/api/ui-place` so they come back after a restart or update. The published-upgrade check starts from v3.4.4 (SHA-256 `4525344342d48fd1eb7c7e4cfb52ea2358d69f1cd396259ce96836b5bf693226`). Not field-validated: remembered places across an update of a real installation with many open connections.

## 3.4.4 release preparation — 2026-11-30

Patch release (owner's standing approval to publish once merged; urgent: End test blocked the owner's MCHCDentalSQL-Replacement test). 3.4.4 carries the test cutover fixes (#395, AGENTS.md rule 41: End test script parses again, Test VM console for every VM in test on the plan's node, FindTest/Start for a test VM whose creation stopped part way, the error kept on the row, `TestPlanTestScriptsParseInWindowsPowerShell`) and live vCenter/ESXi Capacity and usage with Read the cluster again for one-node Hyper-V inventories (#393), and vCenter, datacenter and cluster Summary cards like a host's with ESXi opening at its host (#396, rule 103). The published-upgrade check starts from v3.4.3 (SHA-256 `18497d0f572d7fb45b3f0c93f64c476f4f787789e6757c97fe9bcfd3d2ac01eb`). Not field-validated: FindTest and Start on a remote cluster node, live capacity against a real vCenter.

## 3.4.3 release preparation — 2026-11-30

Patch release (owner's standing approval to publish once merged). 3.4.3 carries the management tools on built Hyper-V hosts and check 18 with its per-computer Fix (#392, AGENTS.md rule 43). The published-upgrade check starts from v3.4.2 (SHA-256 `085cb902f4843f58479e618dd844080038e8fcf1123fdf532f4b0a5d6133454e`). Not field-validated: the Fix over remoting on a real node.

## 3.4.4 published and verified — 2026-11-30

Release v3.4.4, tag target `0f1a7ac` (#403, after batch #400; preparation #401). [Release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46405923795): build, signing, the release's Windows tests, publish and the published upgrade from v3.4.3 all passed. Published 11:15 UTC, upgrade check finished 11:29 UTC. EXE 33,811,752 bytes, SHA-256 `4525344342d48fd1eb7c7e4cfb52ea2358d69f1cd396259ce96836b5bf693226` (the next release's upgrade baseline). Carries #393 (live vCenter/ESXi Capacity and usage, read a one-node Hyper-V cluster again), #395 (End test parses and removes the test VM, Test VM console on the plan's node from any computer, find and start a partly made test VM, rule 41) and #396 (vCenter, datacenter and cluster Summary cards, rule 103). #397 is not in it. README updated afterwards (rule 81); the tour shows no screen this release changed, and the demo was rebuilt for 3.4.4 in #401.

## 3.4.3 published and verified — 2026-11-30

Release v3.4.3, tag target `5bbe33e` (#399, after batch #398; preparation #394). [Release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46399524001): build, signing (Valid, timestamped), the release's Windows tests, publish and the published upgrade from v3.4.2 all passed. Published 10:34 UTC, upgrade check finished 10:47 UTC. EXE 33,771,816 bytes, SHA-256 `18497d0f572d7fb45b3f0c93f64c476f4f787789e6757c97fe9bcfd3d2ac01eb` (the next release's upgrade baseline). Carries #392 (management tools on built Hyper-V hosts and check 18 with its Fix, rule 43). README updated afterwards (rule 81); the tour shows no screen this release changed, and the demo already carries the Host settings tick from #392.

## 3.4.2 published and verified — 2026-11-30

Release v3.4.2, tag target `6bbf069` (#390, after batch #387, merge commit `b3ca2e6`; preparation #388). [Release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46388145823): build, signing (Valid, timestamped), the release's Windows tests, publish and the published upgrade from v3.4.1 all passed. Published 09:23 UTC, upgrade check finished 09:35 UTC. EXE 33,745,192 bytes, SHA-256 `085cb902f4843f58479e618dd844080038e8fcf1123fdf532f4b0a5d6133454e` (the next release's upgrade baseline). Carries #383 (any number of Discovery connections in tabs, rule 102). The batch and publication CI reused the Windows pass of #388's tree (rule 85 fingerprint). README, tour and demo already described and showed the tabs from #383; the demo and tour were checked against 3.4.2 (`build_demo.py --check`, `check_tour.py`).

## 3.4.1 published and verified — 2026-11-30

Release v3.4.1, tag target `5a0811e` (#386, after batch #379, merge commit `c2a4ad4`; preparation #385). [Release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46382930352): build, signing (Valid, timestamped), the release's Windows tests, publish and the published upgrade from v3.4.0 all passed. Published 08:45 UTC. EXE 33,718,056 bytes, SHA-256 `4790ac4f768e97a737396a05ef52f69c325d06832e4e133370c51cdc0d21b957` (the next release's upgrade baseline). Carries #380, #381, #382 and #384; #383 (connection tabs) moved to the next release. The batch PR's CI ran once on PR #385 with a single Windows Go shard failure in `TestHyperVConsoleSendsInputBesidePicturesAndKeepsOnlyTheNewestMove` (console code unchanged, passed on the re-run). README and tour say that every cluster node is read, the first utilization reading shows progress, and plan VMs keep syncing while another seeds.

## 3.4.2 release preparation — 2026-11-30

Patch release (owner's standing approval to publish once merged). 3.4.2 carries any number of Discovery connections in tabs (#383, AGENTS.md rule 102). The published-upgrade check starts from v3.4.1 (SHA-256 `4790ac4f768e97a737396a05ef52f69c325d06832e4e133370c51cdc0d21b957`). Not field-validated: several real vCenters at once and the remembered sign-in of each tab after an update.

## 3.4.1 release preparation — 2026-11-30

Patch release (owner's standing approval to publish once merged). 3.4.1 carries plan syncs that run while another VM of the plan is still seeding (#384, AGENTS.md rule 41; urgent for the owner's running plan), every node of a Hyper-V cluster in Discovery (#380, rule 101), faster Utilization with live progress (#381, rules 92 and 93) and the Consoles button docked in the status bar (#382, rule 69). The published-upgrade check starts from v3.4.0 (SHA-256 `5182028a8d9d5df20f3b2a44374d666270a23181e134bd7df1f25d1df08ec757`). Not field-validated: a real cluster read by name and address, runspace-pool CIM reads and vCenter counter timings.

## 3.4.0 published and verified — 2026-11-30

Release v3.4.0, tag target `9a29774` (#377, after batch #373, merge commit `c0153de`; preparation #376). [Release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46334270942): build, signing (Valid, timestamped), the four Go shards, the three workspace parts, reports, native and publish all passed. Published 01:29 UTC 2026-11-30; the published upgrade from v3.3.17 passed at 01:42 UTC. EXE SHA-256 `5182028a8d9d5df20f3b2a44374d666270a23181e134bd7df1f25d1df08ec757` (the next release's upgrade baseline). README and tour text for the built-in checks, connectors and hands-off install added afterwards (rule 81). Not field-validated: as listed in the preparation entry below.

## 3.4.0 release preparation — 2026-11-30

Minor release (owner's standing approval to publish once merged). 3.4.0 carries built-in verification for Build Hyper-V hosts (#362, #372, AGENTS.md rule 99: the check engine, checks 1-4, 6-10 and 12-17 with gates on preview and apply, Verify and Verify everything, Compare the nodes, the HTML and Word verification report and ticket note, the live migration test, Install updates from an operator-chosen package, the post-build watch and the runbook section), the switch and storage array connectors (#367, rule 97, checks 5 and 11), hands-off first boot (#366, rule 98) and Acronis backup coverage with the VM identity map (#365, rule 100, checks 61-63), plus the host settings layout check timing fix (#375). AGENTS.md rules renumbered so each is unique (the verification rule was 96 beside the published plans-reconnect rule 96; backups and first boot both used 98). The published-upgrade check starts from v3.3.17 (SHA-256 `1d93de08f0e889963e0dcd80ac27090bd68398f12bee7d1e67c90f9b953706a7`). Not field-validated: the Check mode, live migration test and Install updates on real nodes and clusters, real switches and arrays, a real Acronis tenant, and Windows Setup through real iDRAC or iLO virtual media.

## 3.3.17 published and verified — 2026-11-30

Release v3.3.17, tag target `7f72d0d` (#371, after batch #370, merge commit `e1b6059`; source #368). [Release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46325445308): build, signing (Valid, timestamped), the four Go shards, the three workspace parts, reports, native and publish all passed. Published 23:59 UTC 2026-11-29; the published upgrade from v3.3.16 passed at 00:14 UTC. EXE SHA-256 `1d93de08f0e889963e0dcd80ac27090bd68398f12bee7d1e67c90f9b953706a7` (the next release's upgrade baseline). Not field-validated: the automatic Hyper-V reconnect against a real cluster after a restart and task waits on a starved vCenter.

## 3.3.17 release preparation — 2026-11-29

Urgent fix, published as soon as ready (owner's standing approval), owner migrating live. 3.3.17 carries #368 (rule 96): migration plans run from an admin computer reconnect to their Hyper-V host by themselves after a restart (current sign-in or remembered account) or ask for the account on the plan and in All jobs and servers; failed plan VMs have Retry; vSphere task waits (WaitForUpdatesEx long polls) get 30 minutes instead of the 2-minute call limit that failed snapshots on a busy vCenter. The release preparation rides in the same pull request to save a CI cycle. The published-upgrade check starts from v3.3.16 (SHA-256 `3b7c7b1167a6c9903d2bb69cf915fe458598ffc39163ecb31c59554dd624a0d4`). Not field-validated: reconnecting to a real cluster after a restart and task waits on a starved vCenter.

## 3.3.16 published and verified — 2026-11-29

Release v3.3.16, tag target `02a9df8` (#364, after batch #363, merge commit `3c4c256`). [Release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46319851016): the build, signing (Valid, timestamped), the four Go shards, the three workspace parts, reports, native and publish all passed. The published upgrade from v3.3.15 passed at 23:11 UTC. Published 22:57 UTC. The EXE is 32,395,560 bytes, SHA-256 `3b7c7b1167a6c9903d2bb69cf915fe458598ffc39163ecb31c59554dd624a0d4`. It carries #355, #356, #357 and #360. Not field-validated: listed in its preparation entry. After the release, the README covers Discovery tabs, live vSphere task progress and the Shielded VM certificate copy, and `hyperv-utilization.png` and `vmware-utilization.png` were recaptured from the demo with the connection tabs.

## 3.3.16 release preparation — 2026-11-29

- Content: Hyper-V Summary live bars for a host read by its address (#355, rule 94), squashed as `129f770`.
- Content: a Discovery tab per open connection (#357, rule 91), squashed as `08df827`.
- Content: the field-alignment check at 2300 and 2560 px (#356, rule 51), squashed as `2a854a8`.
- Content: live vSphere task progress for Prepare and replication snapshots (#360, rule 95), squashed as `170bc6f`.
- The published-upgrade check now starts from the published v3.3.15 EXE (SHA-256 59dc009a0c6829082438387fd0f2ee7a77e743fdb2d4e3518567ee3c65641899).
- Not field-validated: the live bars for a real Hyper-V host read by address.

## 3.3.15 published and verified — 2026-11-29

Release v3.3.15, tag target `3cf4a60` (#359, after batch #358, merge commit `856e72c`). [Release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46315353124): build, signing (Valid, timestamped), the four Go shards, the three workspace parts, reports, native, publish and the published upgrade from v3.3.14 all passed. Published 22:11 UTC. EXE 32,368,936 bytes, SHA-256 `59dc009a0c6829082438387fd0f2ee7a77e743fdb2d4e3518567ee3c65641899`. Carries #349, #351 and #354 (Shielded VM local certificates, rule 43). Not field-validated: as listed in its preparation entry, plus the certificate copy between real nodes.

## 3.3.15 release preparation — 2026-11-29

- Content: Build Hyper-V hosts for rebuilt ESXi hosts and joining nodes (#349, rule 43). Its full CI (24 checks) passed on `ae15c2c` before it was squashed into `release/next` (`b3b4f74`).
- Content: a step already in place shows Done, never Blocked (#351, rule 43).
- The published-upgrade check now starts from the published v3.3.14 EXE (SHA-256 1a112b2e36adec40a05af656ff2482a768dec2318660c432df02a04f914c7f34).
- Not field-validated: MAC matching after a real rebuild, a real cluster join, duplicate login removal on Windows Server 2025, adapter matching on real NIC drivers, the compare step against nodes in another domain and the validation report markup on Windows Server 2016 to 2025.

## 3.3.14 published and verified — 2026-11-29

- [Release v3.3.14](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.14) ("Server Inventory and Migration Manager 3.3.14"), tag target commit `accc293`. Batch #346 (#339, #341, #344, #347; merge commit `4d4ebd4`) reached `main` after its checks, and #350 published. Published as soon as ready (owner standing approval).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46309182549) passed: embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (build and sign finished 20:58 UTC), the whole Windows suite run on the signed build, public feed and downloads verified. Release published 21:03 UTC with 14 assets: EXE 32,134,440 bytes, SHA-256 `1a112b2e36adec40a05af656ff2482a768dec2318660c432df02a04f914c7f34`; Linux agent 13,758,464 bytes.
- The actual 3.3.13-to-3.3.14 upgrade (published signed 3.3.13 EXE through Download and Install, restart into 3.3.14, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, which finished 21:17 UTC.
- CI note: #346 and #350 reused #347's Windows pass through the rule 85 fingerprint; the release run tested the signed bytes in full.
- Not field-validated: the Hyper-V Summary details and live bars on a real host, and #344's VLAN, iSCSI login count and WinRM restart fixes on real nodes.

## 3.3.14 release preparation — 2026-11-29

- Content: the Hyper-V Summary (#339, rule 94), aligned field rows (#341, rule 51) and the Build Hyper-V hosts node fixes (#344, rule 43). Each pull request's full CI passed before it was squashed into `release/next` (#339 on `8929938`, #344 on its head before `236425c`).
- The published-upgrade check now starts from the published v3.3.13 EXE (SHA-256 `5e92be1eb04a25d64c8c3e028264f20431d0df59fe160ab635d4171b31e17966`).
- Not field-validated: the Hyper-V Summary's BIOS, management address and Hyper-V settings on a real host, the live bars against Hyper-V Manager, and the VLAN, iSCSI and restart fixes on real nodes.

## 3.3.13 published and verified — 2026-11-29

- [Release v3.3.13](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.13) ("Server Inventory and Migration Manager 3.3.13"), tag target commit `f06fa99`. Batch #343 (#340, #342; merge commit `266b6d0`) reached `main` after its checks, and #345 published. Published as soon as ready (owner standing approval).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46305346153) passed: embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (build and sign finished 20:19 UTC), the whole Windows suite run on the signed build, public feed and downloads verified. Release published 20:23 UTC with 14 assets: EXE 32,104,232 bytes, SHA-256 `5e92be1eb04a25d64c8c3e028264f20431d0df59fe160ab635d4171b31e17966`; Linux agent 13,758,464 bytes.
- The actual 3.3.12-to-3.3.13 upgrade (published signed 3.3.12 EXE through Download and Install, restart into 3.3.13, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, which finished 20:37 UTC.
- CI note: #343 and #345 reused #342's Windows pass through the rule 85 fingerprint (identical tree); the release run tested the signed bytes in full. #340's full CI passed after two Windows file-name fixes in `hvbuild_windows_test.go` (step IDs with ':' used as file names).
- Not field-validated: the iSCSI service start step and the expected initiator name on a real fresh Windows Server node.

## 3.3.12 published and verified — 2026-11-29

- [Release v3.3.12](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.12) ("Server Inventory and Migration Manager 3.3.12"), tag target commit `5abb83d`. Batch #336 (#333, #334, #335; merge commit `9212486`) reached `main` after its checks, and #337 published. Published as soon as ready (owner standing approval).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46290775385) passed: embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (build and sign finished 17:43 UTC), the whole Windows suite run on the signed build, public feed and downloads verified. Release published 17:48 UTC with 14 assets: EXE 32,083,752 bytes, SHA-256 `4ecb495615b81353219b86be2813ab86b3aeed4398002b729c04b059af6ce791`; Linux agent 13,758,464 bytes.
- The actual 3.3.11-to-3.3.12 upgrade (published signed 3.3.11 EXE through Download and Install, restart into 3.3.12, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, which finished 17:59 UTC.
- CI note: #336 and #337 reused #335's Windows pass through the rule 85 fingerprint (identical tree); the release run tested the signed bytes in full.
- Not field-validated: real vCenter and ESXi counters, read-only accounts, large estates, vSAN and vVols datastores.

## 3.3.12 release preparation — 2026-11-29

- Content: the live VMware Utilization tab (#334, rule 93). PR #334's full CI passed on `a3fd870` (Linux quick, ui 1 to 3, tour, disks, linuxagent; Windows build, source, four Go shards, three workspace parts, reports, native, restore, migration, sqlmig, vmguest). `TestVSphereUtilization*` runs against vcsim; the workspace check "VMware utilization" covers the page.
- CI note: the first run of #334 failed Linux `ui (1/3)` on the Hyper-V check "a new reading moves nothing" (null box, the table not drawn yet); both utilization checks now wait for the table (`hvuBox`).
- The published-upgrade check now starts from the published v3.3.11 EXE (SHA-256 `5cee54fb96c9c08467e40daa96fe57cef674aaceb3c302d92a5f8b4e75391a0e`).
- Not field-validated: real vCenter and ESXi counters, statistics levels and read-only accounts, large estates, vSAN and vVols datastores.

## 3.3.11 published and verified — 2026-11-29

- [Release v3.3.11](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.11) ("Server Inventory and Migration Manager 3.3.11"), tag target commit `5a362fc`. Batch #330 (#326, #327, #328, #329, #331; merge commit `81af71f`) reached `main` after its checks, and #332 published. Published as soon as ready (owner standing approval; the owner asked for the dashboard to be included).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46257736895) passed: started 11:32 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (build and sign finished 11:36 UTC), the whole Windows suite run on the signed build, public feed and downloads verified. Release published 11:41 UTC.
- The actual 3.3.10-to-3.3.11 upgrade (published signed 3.3.10 EXE through Download and Install, restart into 3.3.11, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, which finished 11:55 UTC.
- Stable EXE: 32,017,192 bytes; SHA-256 `5cee54fb96c9c08467e40daa96fe57cef674aaceb3c302d92a5f8b4e75391a0e` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,758,464 bytes; SHA-256 `721b36491c208cbc324a3e9d751137667cb3fec646197aeb777120ca1cdf55fb`. All 14 assets are published. No test build (rule 90).
- Content: Discovery opens where it was left and uses the remembered sign-in and trusted certificate (#326, rule 89), the test builds option hidden (rule 90), the Build Hyper-V hosts Saved plans list with Delete (#326), a vCenter or ESXi connection and a Hyper-V connection open at once (#327, rule 91) and the live Hyper-V Utilization tab (#328, rule 92).
- CI notes: on the batch, Linux `ui (1/3)` failed twice on "a new reading moves nothing" because the Hyper-V utilization check measured the hosts table before it was drawn (the box was null); #331 makes the check wait for the table (test only). On #328, `windows-source` failed once in `scripts/Test-AclExports.ps1` ("Normal native child returns explicit success") and passed on its one re-run with no change; that script was not touched by the release and the cause is not yet found.
- README, feature tour (29 screenshots at 3.3.11, `check_tour.py` passes) and browser demo (`build_demo.py --check` passes; handlers for `/api/hvperf`, `/api/vmware/switch`, saved plans and the last Discovery server) were updated in #326 to #328 (rule 81).
- Not field-validated: the automatic sign-in against a real vCenter after an update, a real cluster's utilization counters, CSV free space across nodes and the DCOM fallback.

## 3.3.10 published and verified — 2026-11-29

- [Release v3.3.10](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.10) ("Server Inventory and Migration Manager 3.3.10"), tag target commit `c804517`. Batch #324 (#321, #322, #323; merge commit `02a3d3a`) reached `main` after its checks, and #325 published. Published as soon as ready (owner standing approval).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46242326517) passed: started 08:22 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (build and sign finished 08:27 UTC), the whole Windows suite run on the signed build, public feed and downloads verified. Release published 08:32 UTC.
- The actual 3.3.9-to-3.3.10 upgrade (published signed 3.3.9 EXE through Download and Install, restart into 3.3.10, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, which finished 08:46 UTC.
- Stable EXE: 31,831,336 bytes; SHA-256 `1f649ca43db6be5a475cb37d804263add0a0cf7ef62ddcef8a8ab3d063d6d422` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,758,464 bytes; SHA-256 `53082742c9cb80c47f5b399b526328ec0dbeb59d50f0ee9b891810a62b7d1198`. All 14 assets are published. No test build (test channel paused by the owner).
- Content: static IP settings of VMs moved from Hyper-V carried into the automatic fix-up (#321, rule 88) and the bug-hunt fixes of rule 87 (#323).
- README and tour text for the Hyper-V-source fix-up were updated with the 3.3.11 changes (rule 81); the demo already answered those calls.
- Not field-validated: the guest network data on a real Hyper-V host and a real Hyper-V-to-Hyper-V cutover with the fix-up.

## 3.3.9 published and verified — 2026-11-29

- [Release v3.3.9](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.9) ("Server Inventory and Migration Manager 3.3.9"), tag target commit `eb146f9`. Batch #318 (#310, #313, #316, #317, #319; merge commit `15ffe20`) reached `main` after its checks, with the Windows suite reused from #319's pass on the same tree (rule 85), and #320 published. Published as soon as ready (owner standing approval).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46239083497) passed: started 07:40 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum, the whole Windows suite run in parallel on the signed build (first release through rule 85's split workflow), public feed and downloads verified. Release published 07:49 UTC, nine minutes after the publication commit.
- The actual 3.3.8-to-3.3.9 upgrade (published signed 3.3.8 EXE through Download and Install, restart into 3.3.9, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 07:50 to 08:02 UTC.
- Stable EXE: 31,821,608 bytes; SHA-256 `76a0fc780909ea1dcfc9738afc3e0a04a650c85003e62be514760abae33b7e3a` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,758,464 bytes; SHA-256 `46f0735e420584337ebb2d7251b4456b3b231cd1e8db74c915fc3f5f1e7ddee6`. All 14 assets are published. No test build (test channel paused by the owner).
- Content: Build Hyper-V hosts field-review fixes (explicit iSCSI initiator and portal pairs, MPIO policy left alone unless chosen and adopted from the cluster, initiator names shown and settable, adapter names by MAC, storage validation on one spare disk, host settings and Check every step, and a cluster's live migration network on a physical adapter recognised and drafted for the joining node; #313, rule 43), Hyper-V time synchronization turned off for domain controllers at cutover (#313, rule 86), hardware identity kept at cutover (#310, rule 84), faster CI and releases (#316, rule 85) and the adapter, switch and address fixes of the bug hunt (#319, rule 87).
- README screenshots `hyperv-build.png` and `hyperv-build-join.png` recaptured from the demo for 3.3.9 (rule 81); the README text, demo page and tour were updated in #313 and #319 and their checks passed in the batch.
- Not field-validated: joining a real cluster with the new storage, adapter-name and physical live migration adapter drafting (the owner's second host is the first run), the persistent login CIM property names, `mpclaim` output on other languages, `Set-InitiatorPort` over remoting, `Test-Cluster -Disk` with a RAW disk, and the time synchronization step on a real Hyper-V host.

## 3.3.8 published and verified — 2026-11-29

- [Release v3.3.8](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.8) ("Server Inventory and Migration Manager 3.3.8"), tag target commit `4183204`. Batch #311 (#307, #309, #312; merge commit `64d0cc2`) reached `main` after full CI, and #314 published. Published as soon as ready (owner standing approval).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46232000491) passed: publish job 06:06–06:34 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified. Release published 06:33 UTC.
- The actual 3.3.7-to-3.3.8 upgrade (published signed 3.3.7 EXE through Download and Install, restart into 3.3.8, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 06:34–06:46 UTC.
- Stable EXE: 31,588,656 bytes; SHA-256 `271f7f160dea08ee0b8339319b1f0bdbcf64a3b1b6b6779226d35947f2efb616` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,754,368 bytes; SHA-256 `7f750e28f893820a48265354de375cf32b4213c52afb271d882e80ac9885df0a`. All 14 assets are published. No test build (test channel paused by the owner).
- Content: Migration plan rows read each cut-over VMware VM's old VM again from vCenter and show its power state, name and adapters as they are now, dropping the cutover's stale notes; **Disconnect and rename the old VM now** finishes what the plan chose, records saved first and put on the rollback record (#307, rule 83). ESXi host management addresses come from the host's management VMkernel port instead of vCenter's address (#312).
- README (Migration plans paragraph) and the demo (PRINT01's old VM, `checkOldVM` and `oldvm` actions) updated for 3.3.8 (rule 81); the tour was recaptured in #309.
- Not field-validated: the old-VM reread against a real vCenter beyond the owner's EPICHyperspaceLocal report, and Disconnect and rename now on a real VM.

## 3.3.7 published and verified — 2026-11-29

- [Release v3.3.7](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.7) ("Server Inventory and Migration Manager 3.3.7"), tag target commit `4fd7dd0`. Batch #306 (#304, #305; merge commit `5a0cf16`) reached `main` after full CI, and #308 published. Published as soon as ready (owner standing approval).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46225074937) passed: publish job 04:31–04:58 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified. Release published 04:56 UTC.
- The actual 3.3.6-to-3.3.7 upgrade (published signed 3.3.6 EXE through Download and Install, restart into 3.3.7, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 04:58–05:10 UTC.
- Stable EXE: 31,546,160 bytes; SHA-256 `2f789a0d313471b6209aecd14f634dee78bc7611d68933564bc5d5649bc73419` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,754,368 bytes; SHA-256 `91cc8ae39dd6609654f19e984f86cf181fc5e6fb54e4e5573f5ca59aa3211488`. All 14 assets are published. No test build (test channel paused by the owner).
- Content (#304): the Hyper-V console signs in through Windows' own TLS (Schannel) first, because HV-HOST01 ended Go's TLS handshake with "internal error"; it sends the X.224 Connection Request and Confirm inside TLS after CredSSP; and when it falls back to pictures the status line and What works here give the reason (`consoleCaps.Fallback`), with firewall advice only when port 2179 did not answer. The owner confirmed on HV-HOST01 (05:02 UTC) that the console now streams live.
- README and tour (console line) updated for 3.3.7 (rule 81) after 3.3.8 published; the demo needed no change.
- Not field-validated beyond HV-HOST01: Kerberos SPN with NTLM fallback on other hosts, generation 1 VMs and resolution changes.

## 3.3.6 published and verified — 2026-11-29

- [Release v3.3.6](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.6) ("Server Inventory and Migration Manager 3.3.6"), tag and target commit `44fc5597b8cac2c108fc864429584e76f52e2ba3`. Batch #300 (#294, #295, #298, #299, #301; merge commit `42b4f2c`) reached `main` after full CI, and #302 published. Published as soon as ready (owner, "publis ASAP always"). The batch's first Windows run ended with `panic: test timed out after 10m0s` and no failing test: the Windows package now runs past go test's default 10 minutes, so #301 gives the full Windows `go test` 30 minutes in `ci.yml` and `release.yml`.
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46205745553) passed: publish job 00:18–00:40 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.3.5-to-3.3.6 upgrade (published signed 3.3.5 EXE through Download and Install, restart into 3.3.6, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 00:40–00:53 UTC.
- Stable EXE: 31,521,584 bytes; SHA-256 `eae4e3d42d6ec62f1374346ae7fa5826ba2dc7f222d752a5f28b461b550dd8c6` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,754,368 bytes; SHA-256 `4643e812ccd6f1eb96e561707edb5c1de7d72e65147162c51e9d22cb5971c3bf`. All 14 assets are published. No test build (test channel paused by the owner).
- The site (GitHub Pages from `docs/` on `main`) deployed with the release; the fixed feature tour went live earlier through #296. README, tour (recaptured, a Hyper-V streaming line) and demo updated for 3.3.6 (rule 81).
- Not field-validated: the Hyper-V console's port 2179 connection on a real host (Kerberos SPN with NTLM fallback, pixel depth, generation 1 and 2 VMs, resolution changes).

## 3.3.5 published and verified — 2026-11-28

- [Release v3.3.5](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.5) ("Server Inventory and Migration Manager 3.3.5"), tag and target commit `23c866f2cae08069b75d90f77c0cc551edac9875`. Batch #290 (#285, #288, #289, #291; merge commit `8fa2762`) reached `main` after full CI, and #292 published. Published as soon as ready (owner, "publis ASAP always"). The batch's first Windows run failed in `TestGuestRemoteRunsTheEngineThroughPowerShellRemoting` (the test still expected the rule #285 changed, with a minimal recording Status could not read); #291 fixed it.
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46188811767) passed: publish job 20:54–21:18 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.3.4-to-3.3.5 upgrade (published signed 3.3.4 EXE through Download and Install, restart into 3.3.5, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 21:18–21:31 UTC.
- Stable EXE: 31,357,232 bytes; SHA-256 `b2a3c74d25b4de56831c4b867e8cf137876d144937623870db93cfeb1672cd96` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,754,368 bytes; SHA-256 `0e7ecbb79a0fb7ca7b8641ff05b7c2c03a64f6d00eaf729c4c08b1da3f5cff28`. All 14 assets are published. No test build (test channel paused by the owner).
- README and feature tour updated for 3.3.5 (rule 81); the demo was rebuilt with the release.
- Not field-tested: the kept vCenter recording on a real cutover, and turning on the Guest Service Interface on a real Hyper-V host.

## 3.3.4 published and verified — 2026-11-28

- [Release v3.3.4](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.4) ("Server Inventory and Migration Manager 3.3.4"), tag and target commit `33a9a0edb4fb5a05fcce13ed503d6a18c2396163`. Batch #284 (#278, #280, #283, #282; merge commit `8306c9b`) reached `main` after full CI, and #287 published. The owner asked to publish it as soon as its fixes merged and to publish every release as soon as it is ready ("publis ASAP always").
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46180399164) passed: publish job 19:17–19:43 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.3.3-to-3.3.4 upgrade (published signed 3.3.3 EXE through Download and Install, restart into 3.3.4, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 19:43–19:56 UTC.
- Stable EXE: 31,345,968 bytes; SHA-256 `531d26a3647ecde624bffe7d790d9d65afba3db485c886a678a84016c4b5108e` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,754,368 bytes; SHA-256 `508c240e1680a07ae8c199c7b205a65f0ce27cdb1ff2ce76ecf96b86d47354ed`. All 14 assets are published. No test build: the owner paused the test channel until further notice.
- README and feature tour updated for 3.3.4 (rule 81); the demo was rebuilt with the release.
- Not field-tested: listing Hyper-V VMs on a real host or cluster, the post-fix-up rename against a real vCenter, the activation re-check after a real restart, and the Hyper-V console frame rate on a real host.

## 3.3.3 published and verified — 2026-11-28

- [Release v3.3.3](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.3) ("Server Inventory and Migration Manager 3.3.3"), tag and target commit `872bbd39e19d612468e72dd836a2903d22b81d71`. Batches #263 (#251, #255, #258, #260, #262, #257; merge commit `bb47f09`) and #275 (#265, #267, #268, #270, #272, #273; merge commit `d8e106a`) reached `main` after full CI, and #264 published. The owner approved it on 2026-11-28 ("publish when ready", "no test, just stable") and held it for the field fixes in #275.
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46135533327) passed: publish job 10:30–10:54 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.3.2-to-3.3.3 upgrade (published signed 3.3.2 EXE through Download and Install, restart into 3.3.3, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 10:54–11:07 UTC.
- Stable EXE: 31,242,536 bytes; SHA-256 `9888925744e32f62987e35779ed4cb3ed24de1b865e7a647cd36d9c763cb1d26` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,750,272 bytes; SHA-256 `cdd93281f9ca3c5e3f32190fd3e3c87d02eedb1325e88f7d04611033bbe68687`. All 14 assets are published. No test build for this release (owner).
- README, feature tour and demo updated for 3.3.3 (#276, rule 81).
- Not field-tested: a live server move between two real servers; promotion, role transfer, demotion and the address swap on a real domain; the PowerCLI-shadowed Get-VM fix on the owner's Hyper-V host; Hyper-V console key presses and mouse buttons on a real host.

## 3.3.2 published and verified — 2026-11-28

- [Release v3.3.2](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.2) ("Server Inventory and Migration Manager 3.3.2"), tag and target commit `04adee6c66f1aa325b5e8bfea32405eaf8df921b`. Batch #247 (#235, #234, #238, #237, #241, #244, #245, #246, #249, #252) reached `main` with a merge commit (`13fa718`) after full CI, and #253 published. The owner approved it on 2026-11-28 ("yes", to publishing 3.3.2 and a test build once role restores were in).
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46111547638) passed: publish job 05:19–05:43 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.3.1-to-3.3.2 upgrade (published signed 3.3.1 EXE through Download and Install, restart into 3.3.2, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 05:43–05:55 UTC.
- Stable EXE: 30,599,976 bytes; SHA-256 `5dff22ffd5a4dfba9c98e77f90a46de8b162e7eec401e171e186260b47683d53` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,733,888 bytes; SHA-256 `875d04a84637d1807372123a69b3f6b1469dbf11adca37fddbbd3bff876d1b2f`. All 14 assets are published.
- Test channel the same day: 3.3.3-test.1 ([run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46115000402), publish job 06:05–06:29 UTC, test `01696f4`, #248), signed prerelease (Valid, timestamped) with the same features plus the test-only live server move (#254, rule 75); EXE 30,752,560 bytes, SHA-256 `72e96524ddaec86913648e5772dd4354d4cecde2b293e7b99c508a1a145ae597`, 14 assets; the stable feed stayed on 3.3.2.
- Not field-tested: real SQL Server instances, availability groups and DNS alias moves; a full restore between two real servers; VDDK compression on real ESXi; Robocopy compression between real servers.

## 3.3.1 published and verified — 2026-11-28

- [Release v3.3.1](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.1) ("Server Inventory and Migration Manager 3.3.1"), tag and target commit `885cb586d6a033f04211940d2c9997a3ec0c765b`. Batch #233 (#224, #227, #230, #231, #226, #229, #232) reached `main` with a merge commit (`67dfdad`) after full CI, and #236 published. The owner asked for it on 2026-11-28 ("please build the next one with my requests", "and release when done", "no need for test build this time"); no test build was made.
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46097533968) passed: publish job 02:20–02:43 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.3.0-to-3.3.1 upgrade (published signed 3.3.0 EXE through Download and Install, restart into 3.3.1, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 02:43–02:56 UTC.
- Stable EXE: 29,729,584 bytes; SHA-256 `a5cd1c2df2d9b7f6ffa2198d985a294af5411d6587286f47cc78bb10cdf19b8f` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,725,696 bytes; SHA-256 `7c09d6f9ff7d54791fba86a9ed8c62e6ee8ec1588bce1c666b84aeaf7a394662`. All 14 assets are published.
- Not field-tested: reading and joining a real Hyper-V cluster, port matching on real hardware, and the console typing, Hyper-V mouse and Enhanced session fixes on a real Hyper-V host or ESXi.

## 3.3.0 published and verified — 2026-11-27

- [Release v3.3.0](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.0) ("Server Inventory and Migration Manager 3.3.0"), tag and target commit `70454b04fe7302bf9b1e7bad9a728bd189b2a323`. It promotes the test line (3.3.0-test.5) to stable: #221 merged `test` into `release/next` with a merge commit and prepared 3.3.0, #220 recorded 3.2.41, the batch #222 reached `main` with a merge commit (`613ac94`) and #223 published. The owner asked for it on 2026-11-27 ("The next round I want the test moved to the stable release").
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46079644283) passed: publish job 22:56–23:20 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.2.41-to-3.3.0 upgrade (published signed 3.2.41 EXE through Download and Install, restart into 3.3.0, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 23:20–23:32 UTC.
- Stable EXE: 29,575,984 bytes; SHA-256 `b57abc646245da9cb79f85e2b3d42f94d90d9994ff28a4dd2498fdd93289816d` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,725,696 bytes; SHA-256 `0e5bbac44859197354c6c351622c72a4ed859a1cfa8b85dc9b66a36665c2a773`. All 14 assets are published.
- Not field-tested: the VM consoles, console paste and Copy out against real vCenter, Hyper-V, Proxmox VE, Prism and HyperCore hosts, plus the 3.2.41 limits.

## 3.2.41 published and verified — 2026-11-27

- [Release v3.2.41](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.41) ("Server Inventory and Migration Manager 3.2.41"), tag and target commit `4edd878b3114aa856603d6ad374d1d1a6e601c29`. Source: #196, #198, #202, #206, #208, #213 and #215 through the batch #200 (merged into `main` with a merge commit, `391fa5f`), prepared by #211 and #217, published by #219. The owner approved publishing on 2026-11-27 ("make all the current requested changes go out in the next releases").
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46069313015) passed: publish job 21:17–21:41 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.2.40-to-3.2.41 upgrade (published signed 3.2.40 EXE through Download and Install, restart into 3.2.41, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 21:41–21:53 UTC.
- Stable EXE: 29,063,984 bytes; SHA-256 `9ed8202bbe48732430e424b110c1649281c5d31bd9d1c07ad3a4bf6394322bdb` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,717,504 bytes; SHA-256 `709e36c674a14acac8e503649c0056d4bf7f550965eb8f4bb04fc43437f7192b`. All 14 assets are published.
- Test channel the same day: 3.3.0-test.4 (run 46059649488, test `1c967f3`, EXE SHA-256 `6f0e7f99b2d13dc3841c604836f253ebe0d93e2006e47e67d0f510167f206af7`) and 3.3.0-test.5 (run 46066269602, test `5f7b6ee`, EXE SHA-256 `d76ef8839a5cfd7565182f6329789a15b7dddbc1c3dbc265df03aba0c5ad60fa`), both signed prereleases; the stable feed stayed on its stable version.
- Not field-tested: VDDK plugin loading and vddk.log against a real VDDK, changed-block rounds after a stopped round on a real vCenter, 5-minute rounds on a busy host, remembered sign-ins after a restart.

## 3.2.40 published and verified — 2026-11-27

- [Release v3.2.40](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.40) ("Server Inventory and Migration Manager 3.2.40"), tag and target commit `b55347bc7c8b869fe8b49bf8b23f9d790f74df3d`. Source: #190 and #192 through the batch #193 (merged into `main` with a merge commit), prepared by #194, published by #195. The owner approved publishing on 2026-11-27 ("publish now").
- The [release run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46032647588) passed: publish job 16:19–16:41 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.2.39-to-3.2.40 upgrade (published signed 3.2.39 EXE through Download and Install, restart into 3.2.40, native health, settings, shortcut, timers, cleanup and rollback) passed in the same run, 16:41–16:55 UTC.
- Stable EXE: 28,961,584 bytes; SHA-256 `45026e533f53e61cd2f4521d84d5410105dde8a1aee5612bb381c6fe1b80d7d6` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,717,504 bytes; SHA-256 `b15b8bb646cb842aa61eb1072b3bc9b7658bd59a695df6ca00e4a38b329e9fb0`. All 14 assets are published.

Limits: loading VDDK on the owner's Hyper-V host after the new signature check, and why Windows' own APIs refused those DLLs there, have not been field-tested. The limits under 3.2.39 still apply. CI artifacts were not downloaded, and no client data was used.

## 3.3.0-test.1 published as a test prerelease — 2026-11-27

- [Prerelease v3.3.0-test.1](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.3.0-test.1) from the `test` branch (3.2.39 merged in, with #175, #179 and the test-build check fix #191), tag and target commit `75f4e1c7fe50268f78de7d7c70a3a0c39f083c2b`, published 16:00 UTC with `--prerelease --latest=false`.
- [Release run 46026990217](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46026990217) (workflow_dispatch from `test`): publish job 15:40–16:01 UTC, signed exactly like stable (Valid, timestamped); the stable feed was checked unchanged (it named 3.2.39 then, 3.2.40 now). The published-upgrade job is skipped for test builds by design. An earlier run (46015438386) stopped in the updater tests before publishing, because those tests assumed a plain X.Y.Z version; #191 fixed them and the CI version check.
- EXE: 29,383,472 bytes; SHA-256 `fb9bb00ba90d03ab3235420c6c7fc1c9040e37336569544e91494b2341a27048`. Linux agent: 13,725,696 bytes; SHA-256 `d063eafb7e75bb27ce020c5a4ff11590c97e2daca7f64119fadc965d0dc96c01`.

Limits: a real install of the test build through the Test channel, and the return to stable from it, have not been field-tested. 3.3.0-test.1 does not include the 3.2.40 VDDK fix; #197 merges `main` into `test` so the next test build carries it.

## 3.2.39 published and verified — 2026-11-27

- [Release v3.2.39](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.39) ("Server Inventory and Migration Manager 3.2.39"), tag and target commit `a4f8f04e09ed0ac496b72a7c49454ca09a13d31d`. Source: #173, #174, #176, #177, #180, #181 and #182 through the batch #183 (merged into `main` with a merge commit), prepared by #184, published by #185, and the release fix #187 through the batch #189. The owner approved publishing on 2026-11-27.
- The first two release runs ([46007364948](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46007364948)) stopped before publishing at the workspace low-resolution check: Build Hyper-V hosts drew a stale editor only at the next state poll (`#hbBlank` missing at 784x522). No tag or release was created. Fixed by #187, which draws the editor when the tool opens.
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/46015346544) (workflow_dispatch from `main`) passed: publish job 14:22–14:47 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.2.38-to-3.2.39 upgrade (published signed 3.2.38 EXE through Download and Install, restart into 3.2.39, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 14:47–15:00 UTC.
- Stable EXE: 28,938,032 bytes; SHA-256 `4aae60ffb28771f6f391025f37302db710d0b9e186700203605df3214eeb52b8` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,717,504 bytes; SHA-256 `8a6699df145a0cc0781b413fc1e4f51735579e7af1a4184a3a61e0767705fc5f`. All 14 assets are published.

Limits: Roll back on a real vCenter and Hyper-V cluster node, Hyper-V RCT reference points on a real host, VDDK reads of a real vTPM VM, production-guard free space on real datastores and CSVs, and a real return from a test build to stable have not been field-tested. The limits under 3.2.38 still apply. CI artifacts were not downloaded, and no client data was used.

## 3.2.38 published and verified — 2026-11-27

- [Release v3.2.38](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.38) ("Server Inventory and Migration Manager 3.2.38"), tag and target commit `f26e245f8f951018343a5fcced439a214446e373`. Source: #164, #165, #167, #168 and #169 through the batch #166 (merged into `main` with a merge commit, `34377a3`), prepared by #171 and published by #172. The owner asked to publish on 2026-11-27.
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45985767353) passed first time: publish job 10:52–11:14 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum (Valid, timestamped); public feed and downloads verified.
- The actual 3.2.37-to-3.2.38 upgrade (published signed 3.2.37 EXE through Download and Install, restart into 3.2.38, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 11:15–11:27 UTC.
- Stable EXE: 28,542,256 bytes; SHA-256 `287349f46a752fb5d33971668e917ddf02b3b0dc696e9444dd21d5f12265b5cc` (matches the public feed). Linux agent `simm-agent-linux-amd64`: 13,672,448 bytes; SHA-256 `c4309a058d37f2cd3e955be7a17f8191186f4e76f9e2f732df295334046269f1`. All 14 assets are published.

Limits: VDDK reads against a real ESXi host and vCenter, ejecting images on a real vCenter, and file share moves between two real servers over remoting have not been field-tested. The limits under 3.2.37 still apply. CI artifacts were not downloaded, and no client data was used.

## 3.2.37 published and verified — 2026-11-26

- [Release v3.2.37](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.37) ("Server Inventory and Migration Manager 3.2.37"), tag and target commit `b0708c3d90053133584a107862bf6f85ad7028a5`. Source: #149, #152, #153, #154, #155, #156, #158, #159 and #160, prepared by #157 and published by #161. The owner asked to release everything together on 2026-11-26.
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45889099318) passed first time: publish job 20:10–20:32 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum; public feed and downloads verified.
- The actual 3.2.36-to-3.2.37 upgrade (published signed 3.2.36 EXE through Download and Install, restart into 3.2.37, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 20:32–20:44 UTC.
- Stable EXE: 28,341,040 bytes; SHA-256 `323f7f7b86dc5863f88bf7e300e66d54ec1cf617ddb92661891cf53dbb478545`. Linux agent `simm-agent-linux-amd64`: 13,672,448 bytes; SHA-256 `98ab81faa4ac41380e8e1f9b8b3246b2f14f75126f792c8732cb0b1fdf497d1a`. All 14 assets are published.

Limits: reading a running VM through the snapshot export on a real ESXi host and through vCenter, the receiver service across a real reboot, cluster switch checks across real nodes, and SQL and DC checks on a real domain controller and SQL Server have not been field-tested. The limits under 3.2.36 still apply. CI artifacts were not downloaded, and no client data was used.

## 3.2.36 published and verified — 2026-11-26

- [Release v3.2.36](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.36) ("Server Inventory and Migration Manager 3.2.36"), tag and target commit `353e424d5cf4145cd5dd171bda8f839781f1f157`. Source: the combined release of #131 to #147 listed under the 3.2.36 preparation below, prepared and published by #150, with the release blocker fixed in #151. The owner asked for it on 2026-11-26 ("publish and release as soon as complete").
- The first [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45816776568) (push of #150) failed the low-resolution workspace check before anything was published: the 4-second background refresh of Start VMs from copies rebuilt the panel every time, so a scrolled panel jumped and Refresh ended up off screen. #151 leaves the panel alone when the refresh brings nothing new, keeps typed End test names and focus when it does, adds a regression check, and makes a workspace fixture that fails to load close its own server so the job fails instead of hanging. The VMware Tools removal (`Remove-VmwareToolsLeftovers`) was held back for the next release.
- The [second publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45824295930) (workflow_dispatch on `353e424`) passed: publish job 12:56–13:16 UTC, embedded scripts and EXE signed through Azure Artifact Signing over OIDC before the tests and checksum; public feed and downloads verified.
- The actual 3.2.35-to-3.2.36 upgrade (published signed 3.2.35 EXE through Download and Install, restart into 3.2.36, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 13:16–13:29 UTC. Source CI on #151 passed.
- Stable EXE: 28,032,816 bytes; SHA-256 `9b2511f04fd8cbd371314d64af474960f2c838839275a50b9ee7d10c51780801` (release asset digest). Linux agent `simm-agent-linux-amd64`: 13,664,256 bytes; SHA-256 `5d6e017761c98ba53134b071c3eebf7abec391ddda4158bc9a2346d29a8ae159`. All 14 assets are published.

Limits: PowerShell Direct fix-ups into real new VMs, MAC matching after a real cutover, VMware Tools being turned off on Hyper-V, rolling ESXi-to-Hyper-V conversions, bulk actions across many real agents and plans, and the receiver and cutover recovery paths have not been field-tested. The limits under 3.2.35 still apply. CI artifacts were not downloaded, and no client data was used.

## 3.2.35 published and verified — 2026-11-26

- [Release v3.2.35](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.35) ("Server Inventory and Migration Manager 3.2.35"), tag and target commit `5b4bb640657e3ccade78e6262bf8de68295a3760`. Source: Move VMs from one console to a remote Hyper-V host or cluster, nothing installed in the machine being moved, change tracking no longer missing shadow copy storage, Build Hyper-V hosts, the vSphere-style inventory and Migration plans (#119, #123, #124, #125, #126, #127), prepared in #128, published by #129. The owner approved publication on 2026-11-26 ("publish when ready").
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45764735367) (push of #129) passed first time: publish job 05:55–06:13 UTC, the embedded scripts (including `Build-HyperVHost.ps1`, `Connect-HyperVTarget.ps1` and `Invoke-GuestRemote.ps1`) and the EXE signed through Azure Artifact Signing over OIDC before the tests and checksum.
- The actual 3.2.34-to-3.2.35 upgrade (published signed 3.2.34 EXE through Download and Install, restart into 3.2.35, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 06:13–06:22 UTC. Source CI on #128 and #129 passed.
- Stable EXE: 26,041,640 bytes; SHA-256 `479978a955ebbbb188a3d576763e50712c4346865f535a4c538b8e7535c64ff7` (release asset digest). Linux agent `simm-agent-linux-amd64`: 13,205,504 bytes; SHA-256 `96a2ea4c4cfdbac80def8391d5766f69591a7c1dec8d0f97705d37fd1e1bbd6d`. All 14 assets are published.
- `TestReplicationChangeTrackingMissesNothing`: the miss recorded under 3.2.34 was the shadow copy storage file, fixed in #124 (27 of 30 hosted Windows runs passed before, 102 of 102 with the fix). The advice to tick Read every used block in the last round before cutover no longer applies; the option stays as an extra check.

Limits: remote Hyper-V hosts and clusters over PowerShell remoting, PowerShell Direct, building real Hyper-V nodes, SANs and clusters, long-running migration plans and test cutovers on real differencing disks, and change tracking on a server that already holds shadow copies have not been field-tested; the earlier limits under 3.2.34 still apply. CI artifacts were not downloaded. No client data was used.

## 3.2.34 published and verified — 2026-11-25

- [Release v3.2.34](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.34) ("Server Inventory and Migration Manager 3.2.34"), tag and target commit `c981d8d915904814eba42ed2045a1088b30aa959`. Source: the replication agent made safe with endpoint protection, one Migration and replication area with guided migration and live transfers, receiver discovery and pairing, one-click replication job changes and the tracking test diagnostic (#115, #116, #117, #118), prepared in #120, published by #121. The owner chose to publish on 2026-11-25. #119 (remote Hyper-V moves) merged after #121 and is not in this release.
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45713337211) (push of #121) passed first time: publish job 22:27–22:41 UTC, the embedded scripts and the EXE signed through Azure Artifact Signing over OIDC (`Get-AuthenticodeSignature` Valid, timestamped) before the tests and checksum.
- The actual 3.2.33-to-3.2.34 upgrade (published signed 3.2.33 EXE through Download and Install, restart into 3.2.34, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 22:41–22:50 UTC. Source CI on #120 and #121 passed.
- Stable EXE: 25,217,832 bytes; SHA-256 `dfbba653d26cc37e969eb5f0666eb94f50bfc9d989cfa858cf483c21a578cbfa` (release asset digest). Linux agent `simm-agent-linux-amd64`: 13,205,504 bytes; SHA-256 `e268c4d833a57e49703e0a9d3039362c75e2f9c442ad6097df63d650d63f1059`. All 14 assets are published.

Limits: the agent under SentinelOne on a real server, receiver discovery across real switches and VLANs, adding a VM to a real failover cluster and Activate Windows with AVMA on a real Datacenter host have not been field-tested; the earlier limits under 3.2.33 still apply. `TestReplicationChangeTrackingMissesNothing` failed once on a hosted runner and passed on re-run; its diagnostic now names the files behind any miss, and the cause is still open. CI artifacts were not downloaded. No client data was used.

## 3.2.33 published and verified — 2026-11-25

- [Release v3.2.33](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.33) ("Server Inventory and Migration Manager 3.2.33"), tag and target commit `f2d1823157b69a27336511e8a231f9981edfe5eb`. Source: replication jobs, agents and the central console, Linux agent, test failover on Hyper-V, HyperCore, Nutanix AHV and Proxmox VE, failback, change tracking for moved data, the disk converter's fix-ups, send to a host and P2V, and copying running Hyper-V VMs (#103, #104, #105, #106, #107, #108, #109, #110, #111), prepared in #112, published by #113. The owner chose to publish on 2026-11-25.
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45678609541) (push of #113) passed first time: publish job 18:46–19:03 UTC, signed through Azure Artifact Signing over OIDC (`Get-AuthenticodeSignature` Valid, timestamped) before the tests and checksum.
- The actual 3.2.32-to-3.2.33 upgrade (published signed 3.2.32 EXE through Download and Install, restart into 3.2.33, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 19:03–19:12 UTC. Source CI on #112 and #113 passed windows, restore, migration, vmguest, disks and linuxagent.
- Stable EXE: 24,791,856 bytes; SHA-256 `4ffe389e3c8ad41ad6b5686c1b434f81c7f5d5ae3d765896fbef61b1dc12ea94` (release asset digest). Linux agent `simm-agent-linux-amd64`: 13,176,832 bytes; SHA-256 `952d5bed46ad47716e16e730ff7cab1019da9ff4472508ed50423a8f38565cca`. All 14 assets are published.

Limits: replication agents across a real domain, push install over SSH to a real Linux server, test failover on real HyperCore, Prism Central and Proxmox VE clusters, Hyper-V checkpoints and guest shutdown on a real Hyper-V host, striped and mirrored dynamic volumes on Windows Server 2016 to 2022, DISM against a real offline Windows image and sending to real ESXi, vCenter, Proxmox VE, Prism Central or HyperCore were exercised only against fakes built from public API documentation, simulators, synthetic data and runner disks. CI artifacts were not downloaded. No client data was used.

## 3.2.32 published and verified — 2026-11-25

- [Release v3.2.32](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.32) ("Server Inventory and Migration Manager 3.2.32"), tag and target commit `5fa27e1c895f42cee0d7309d9dfaeb2572b73ab8`. Source: phases 2, 3 and 4 of the migration plan (#89, #90, #92, #93, #94, #96, #95, #98, #97, #99), prepared in #100, published by #101. The owner chose to publish on 2026-11-25.
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45624632611) (push of #101) passed first time: publish job 13:32–13:44 UTC, signed through Azure Artifact Signing over OIDC (`Get-AuthenticodeSignature` Valid, timestamped) before the tests and checksum.
- The actual 3.2.31-to-3.2.32 upgrade (published signed 3.2.31 EXE through Download and Install, restart into 3.2.32, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 13:44–13:53 UTC. Source CI on #100 and #101 passed windows, restore, migration, vmguest and disks.
- Stable EXE: 21,883,176 bytes; SHA-256 `7b1684bb0d506360ac99e06acbe2b500bcbc55a98d9cda7a985c447ca1a3a22d` (release asset digest). All 12 assets are published.

Limits: Hyper-V VM creation, real vSphere changed block tracking, a two-computer send over a real network, HyperCore/Nutanix/Proxmox APIs, booting receiver media and reading a real Hyper-V host were exercised only against simulators, fakes built from public API documentation, synthetic data and runner disks. CI artifacts were not downloaded. No client data was used.

## 3.2.31 published and verified — 2026-11-25

- [Release v3.2.31](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.31) ("Server Inventory and Migration Manager 3.2.31"), tag and target commit `4584761611b1f3436ad271fd233983a9c8e3af96`. Source: VMware relationships in the discovery report and Environment view (#85), prepared in #86, published by #87. The owner chose to publish on 2026-11-25.
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45571349169) (push of #87) passed first time: publish job 07:51–07:59 UTC, signed through Azure Artifact Signing over OIDC (`Get-AuthenticodeSignature` Valid, timestamped) before the tests and checksum.
- The actual 3.2.30-to-3.2.31 upgrade (published signed 3.2.30 EXE through Download and Install, restart into 3.2.31, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 07:59–08:08 UTC. Source CI on #85, #86 and #87 passed windows, restore, migration and vmguest.
- Stable EXE: 20,845,360 bytes; SHA-256 `6917b087439a8ee49e2229755707653a1439039d245ddac3e28bbc3b23999cb9` (release asset digest). All 12 assets are published.

Limits: datastore mounts were exercised against vcsim and synthetic data, not the owner's vCenter. Decrypting and the VIB list still need field validation. CI artifacts were not downloaded. No client data was used.

## 3.2.30 published and verified — 2026-11-25

- [Release v3.2.30](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.30) ("Server Inventory and Migration Manager 3.2.30"), tag and target commit `2a0d741f92584e7104ec6410ccc554cbf273dc8e`. Source: VMware move engine phase 1 and full discovery (#81), prepared in #82, published by #83. The owner chose to publish on 2026-11-25.
- The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45563480464) (push of #83) passed first time: publish job 06:49–06:58 UTC, signed through Azure Artifact Signing over OIDC (`Get-AuthenticodeSignature` Valid, timestamped) before the tests and checksum.
- The actual 3.2.29-to-3.2.30 upgrade, the first from a signed release to a signed release (published 3.2.29 EXE through Download and Install, restart into 3.2.30, native health, settings, shortcut, timers, cleanup and rollback), passed in one run, 06:58–07:07 UTC. Source CI on #81, #82 and #83 passed windows, restore, migration and vmguest.
- Stable EXE: 20,794,152 bytes; SHA-256 `58d104352bb01324f28fe708ba486e48110a69bfec9d5b5b0f2b1d9e7847b328` (release asset digest). All 12 assets are published.

Limits: decrypting is tested only against vcsim, which has no encryption, and the VIB list has not been read from a real host; both need field validation on the owner's vCenter. CI artifacts were not downloaded. No client data was used.

## 3.2.29 published and verified — 2026-11-25

- [Release v3.2.29](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.29) ("Server Inventory and Migration Manager 3.2.29"), tag and target commit `1b3ec359022b025383ede67c2ad2e65a6088dddd`. Source: Nutanix AHV, Proxmox VE, Azure, EC2 and physical (V2P) targets and the File shares label (#76), prepared in #77, published by #78, with the install-test fix #79.
- First signed release. The [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45554281786) (workflow_dispatch, 05:32–05:42 UTC) signed the EXE through Azure Artifact Signing over OIDC; `Get-AuthenticodeSignature` reported Valid with a Microsoft timestamp before the tests and checksum.
- The first [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45552408242) (push of #78) signed successfully but failed in "Test native replacement and visible health confirmation" after the script's final success line, before creating a tag or release: `taskkill /T` found a child of the updated app already gone and its exit code stayed in `$LASTEXITCODE`. #79 resets it and checks the app process itself closed.
- The actual 3.2.28-to-3.2.29 upgrade (published unsigned 3.2.28 EXE installing the signed 3.2.29 through Download and Install, native health, settings, shortcut, timers, cleanup and rollback) passed in one run, 05:42–05:51 UTC, so published versions accept signed updates. Source CI on #76, #77, #78 and #79 passed windows, restore, migration and vmguest.
- Stable EXE: 20,359,472 bytes (the signature adds about 69 KB); SHA-256 `d2359fd3f7025a3a32ece98627d3bb69b9dd0f88234587a9d7dc9449e7f046eb` (release asset digest). All 12 assets are published.

Limits: the new targets' readiness rules come from vendor documentation, not migrations run here. CI artifacts were not downloaded. No client data was used.

## 3.2.28 published and verified — 2026-11-25

- [Release v3.2.28](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.28) ("Server Inventory and Migration Manager 3.2.28"), tag and target commit `1ff4e961c6ae31c8e4cbddd08a58e7954e6a1a6b`. Source: VMware migration features #70; release preparation #71; publication PR #72 (only `release/VERSION`); release workflow fix #73. The owner chose to merge and publish on 2026-11-25.
- The first [publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45542307535) (push of #72) failed in "Test updater" before creating a tag or release: `go test` printed `go: downloading github.com/google/uuid` on stderr and the step's `2>&1` made Windows PowerShell stop. #70 had fixed this in `ci.yml` only; #73 added `go mod download` first in `release.yml`. The [re-run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45544558464) (`workflow_dispatch`, version 3.2.28, from `1ff4e96`) passed: publish job 04:07–04:16 UTC, published-upgrade job 04:16–04:26 UTC.
- The actual 3.2.27-to-3.2.28 upgrade (published 3.2.27 EXE through Download and Install, restart into 3.2.28, native health, settings, shortcut, timers, cleanup and rollback) passed in one run. Source CI on #70, #71, #72 and #73 passed windows, restore, migration and the new vmguest job (37 real guest engine checks on a loopback adapter).
- Stable EXE: 20,290,560 bytes (was 7,728,640; govmomi adds about 12.5 MB, within the 64 MB updater limit); SHA-256 `19b36a7828db836270243b226636beaeb0bb589338f4a875453ba813c05f95cc` (release asset digest). All 12 assets are published. `Report-Preview.png` is unchanged (same digest as 3.2.27).

Limits: the VMware reader has run only against govmomi's vcsim simulator, not a live vCenter or ESXi; ghost-adapter removal and VMware Tools removal have only refusal coverage on hosted runners. CI artifacts were not downloaded. No client data was uploaded.

## 3.2.27 published and verified — 2026-11-25

- [Release v3.2.27](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.27) ("Server Inventory and Migration Manager 3.2.27"), tag and target commit `df571687c8d7b2c65a4390121c5020871b1029cb` (publication PR #68, changing only `release/VERSION`). Source: AD health and event history collector fixes #66; release preparation #67. The owner chose to merge and publish on 2026-11-25.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/45526517533) passed in one attempt: publish job 01:32–01:38 UTC, published-upgrade job 01:38–01:47 UTC.
- The actual 3.2.26-to-3.2.27 upgrade checks all passed in one run with zero unexpected dialogs (update, settings, shortcut, timers, cleanup and rollback). Source CI on #66, #67 and #68 passed windows, restore and migration. `Test-Report.ps1` reproduced the field "Cannot run a document in the middle of a pipeline" failure with a `Get-WinEvent` file on PATH and passed the module-qualified call.
- Stable EXE: 7,728,640 bytes; SHA-256 `390bc1bf4cc0e403adae35e88706ffdfa30c966ebf89be2d48d72f6cebc2946f` (release asset digest, matches the public feed). All 12 assets are published; the v3.2.26 release still has its 12 assets and the same EXE digest. `Report-Preview.png` is unchanged.

Limits: the Active Directory fix has not run on a domain controller (hosted runners are not domain controllers); confirm with a collection on the affected server. CI artifacts were not downloaded. No client data was uploaded.

## 3.2.26 release preparation - 2026-11-21

Owner authorized full publication after validation. PR #64 introduces opt-in per-share overwrites for occupied destinations and existing SMB names, with mirror-based delta syncs, typed confirmations, saved prior share definitions and warnings for Windows role-managed shares. Source versions in main.go and Export-ServerInventory.ps1 now match 3.2.26; the published-upgrade test uses the immutable 3.2.25 EXE, SHA-256 336b25b4f74b4d017f69ae1fd21795607a37fa79cde76fa7a810772c97989c38. Release notes are at docs/release-notes/3.2.26.md. The public release/VERSION remains 3.2.25 until a separate publication-only commit after source CI passes.

Source CI on the initial feature branch passed windows, restore and migration; the disposable Windows migration round trip passed 61 checks including an occupied folder overwrite and share-mapping replacement. Final 3.2.26 source CI, the synthetic migration screenshot update, and the published 3.2.25-to-3.2.26 in-app upgrade have not yet been verified. Do not represent the release as published until the exact release and full published-upgrade jobs succeed.

## 3.2.25 published and verified — 2026-11-20

- [Release v3.2.25](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.25) ("Server Inventory and Migration Manager 3.2.25"), tag and target commit `b661cc33e9e26800bd53dc9af5f37cd10f209502` (publication PR #62, changing only `release/VERSION`). Source: built-in window start limit #60; release preparation #61.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/44760335248) passed in one attempt: publish job 15:09–15:18 UTC, published-upgrade job 15:18–15:27 UTC.
- All 45 actual 3.2.24-to-3.2.25 upgrade checks passed in one run with zero unexpected dialogs. Source CI on #60 and #61 passed windows, restore and migration, including `TestExecutableUsesBuiltInWindowWhenGuestBrowsingIsBlocked` on WebView2 Runtime 157.
- Stable EXE: 7,717,888 bytes; SHA-256 `336b25b4f74b4d017f69ae1fd21795607a37fa79cde76fa7a810772c97989c38` (release asset digest). All 12 assets are published; the v3.2.24 release still has its 12 assets and the same EXE digest. `Report-Preview.png` is unchanged.

Limits: the slow WebView2 first start that exposed the bug is intermittent (it reproduced twice on #59 and not on #60), so the passing runs show the normal path; the 3-minute limit leaves a wide margin rather than proving every slow start. CI artifacts were not downloaded. No client data was uploaded.

## 3.2.24 published and verified — 2026-11-20

- [Release v3.2.24](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.24) ("Server Inventory and Migration Manager 3.2.24"), tag and target commit `92028f027ffe7a79f66c6265582ed4f52e7599b9` (publication PR #58, changing only `release/VERSION`). Source: DHCP report columns fix and mandatory-argument guard #56; release preparation #57.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/44749311516) passed in one attempt: publish job 14:00–14:06 UTC, published-upgrade job 14:06–14:15 UTC.
- All 45 actual 3.2.23-to-3.2.24 upgrade checks passed in one run with zero unexpected dialogs. Source CI on #56 and #57 passed windows, restore and migration. `Test-Report.ps1` passed the new static check that every collector call binds its mandatory parameters; its negative control found exactly the three DHCP calls in the published 3.2.10 collector.
- Stable EXE: 7,717,376 bytes; SHA-256 `b18f980e946896c9e146d8821786214a8942d3f94e11b33ac5c10a32592a0e41` (release asset digest). All 12 assets are published; the v3.2.23 release still has its 12 assets and the same EXE digest. `Report-Preview.png` is unchanged.

Limits: the fix was not re-run against a live DHCP server; the evidence is the static check plus the user's failing log, which named the missing `Columns` parameter. Other warnings in that log (RRAS `REG EXPORT` invalid key name; AD health "format of the specified domain name is invalid") are unchanged. CI artifacts were not downloaded. No client data was uploaded.

## 3.2.23 published and verified — 2026-11-20

- [Release v3.2.23](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.23) ("Server Inventory and Migration Manager 3.2.23"), tag and target commit `860ee648c0cb51f4feec6247ec5b9a46f7857afd` (publication PR #54, changing only `release/VERSION`). Source: Migrate folder picker and functional shares #52; release preparation #53.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/44664558757) passed in one attempt: publish job 02:59–03:05 UTC, published-upgrade job 03:05–03:14 UTC.
- All 45 actual 3.2.22-to-3.2.23 upgrade checks passed in one run with zero unexpected dialogs. Source CI on #52 and #53 passed windows, restore and migration. The migration round trip (51 checks) gave the new top folder the old top folder's own and inherited permissions as a protected list, and subfolders inherited them. The second copy still copied only the 2 changed files, and the new share opened through `\\<runner>\SICMFinanceNew`.
- Stable EXE: 7,717,376 bytes; SHA-256 `25c22650edb5f45725dafed2e2a3dd569006983531bf08926b4d16b21d7720c3` (release asset digest). All 12 assets are published; the v3.2.22 release still has its 12 assets and the same EXE digest. `Report-Preview.png` is unchanged, so `docs/images/report-executive-summary.png` is unchanged.
- Finding during #52: Robocopy `/COPYALL` rewrites the top folder's list on any pass where that folder changed. The .NET `SetAccessControl` re-applies inheritance through the whole tree, which made the next Robocopy pass recopy every file. The engine therefore writes the top folder with `SetFileSecurity` after each successful copy.

Limits: synthetic hosted Windows Server 2025 testing with the runner as both servers. The native folder picker itself was not driven in CI: the workspace test covers its API and UI, and the Go test covers its refusal while a step runs. A separate old server, Windows Server 2012/2012 R2 and a company-managed PC were not exercised. CI artifacts were not downloaded; the job logs above are the evidence. No client data was uploaded.

## 3.2.22 published and verified — 2026-11-18

- [Release v3.2.22](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.22) ("Server Inventory and Migration Manager 3.2.22"), tag and target commit `4335ac5736a2bd0f659994d9d116a47f748f4dba` (publication PR #50, changing only `release/VERSION`). Source: Migrate Connect as another account #48; release preparation #49.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/44362051361) passed in one attempt: publish job 17:44–17:51 UTC, published-upgrade job 17:51–18:00 UTC.
- All 45 actual 3.2.21-to-3.2.22 upgrade checks passed in one run with zero unexpected dialogs. Source CI on #48 and #49 passed windows, restore and migration; the migration round trip (46 checks) connected with a synthetic local administrator over WinRM and SMB, removed the file connection afterwards, reported wrong passwords for CIM and files, and found no password in any output file.
- Stable EXE: 7,700,992 bytes; SHA-256 `096a72f879d8173560a5b03b74e6d9568f6ff832f5a4d9237c65c0319cf2112b` (release asset digest). All 12 assets are published; the v3.2.21 release still has its 12 assets and the same EXE digest. `Report-Preview.png` is unchanged from 3.2.21, so `docs/images/report-executive-summary.png` is unchanged.

Limits: synthetic hosted Windows Server 2025 testing with the runner as both servers; a domain account against a separate old server (the reported case), Windows Server 2012/2012 R2 and a company-managed PC were not exercised. CI artifacts were not downloaded; the job logs above are the evidence. No client data was uploaded.

## 3.2.21 published and verified — 2026-11-18

- [Release v3.2.21](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.21) ("Server Inventory and Migration Manager 3.2.21"), tag and target commit `0d2c18c43e7f39d6c46b838b42171bf84a27d80c` (publication PR #46, changing only `release/VERSION`). Source: executive summary TCP/IP and activation #43; Migrate connection (WinRM then DCOM with packet privacy, plain access-denied guidance) and first-start idle grace #45; release preparation #44.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/44349538962) passed in one attempt: publish job 16:38–16:44 UTC, published-upgrade job 16:44–16:53 UTC.
- All 45 actual 3.2.20-to-3.2.21 upgrade checks passed in one run with zero unexpected dialogs. Source CI on #45 and #44 passed windows, restore and migration; the migration round trip (38 checks) now includes discovery through the runner's network address, which connected over DCOM, and the WebView2 built-in window test passed on runtime 157 with the startup grace.
- Stable EXE: 7,686,656 bytes; SHA-256 `ffbfe9e4e5cd688724dd359a307a525ea0b4e91284fc883839eee3c3cc29b03c` (release asset digest). All 12 assets are published; the v3.2.20 release still has its 12 assets and the same EXE digest. `Report-Preview.png` (SHA-256 `19b5d809a70c6fe68c10219a2c10fd3a9462c119dcf7653364164fd886724085`) changed, and `docs/images/report-executive-summary.png` is refreshed from it.

Limits: synthetic hosted Windows Server 2025 testing; a live collection on Windows Server 2012/2012 R2, migration between two separate domain servers (the reported access-denied case) and a company-managed PC were not exercised. CI artifacts were not downloaded; the job logs above are the evidence. No client data was uploaded.

## 3.2.20 published and verified — 2026-11-12

- [Release v3.2.20](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.20) ("Server Inventory and Migration Manager 3.2.20"), tag and target commit `99ba2fa723876bd24e0e9055095385f33a2cd109` (publication PR #41, changing only `release/VERSION`). Source: rename #37; file server migration #38; release preparation #40.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/43171886169) passed in one attempt: publish job 06:58–07:05 UTC, published-upgrade job 07:05–07:14 UTC.
- All 45 actual 3.2.19-to-3.2.20 upgrade checks passed in one run with zero unexpected dialogs, across the rename: the published 3.2.19 updater accepted the renamed build (unchanged ProductName) and the window was found under its new title. Source CI on #38 and #40 included the 36-check migration round trip and the 51-check restore round trip.
- Stable EXE: 7,680,000 bytes; SHA-256 `ebb1030eb09325bb9210c7a569c865909dae58414ed53f922cbd51d0a10bcb7d` (release asset digest). All 12 assets are published; the v3.2.19 release still has its 12 assets and the same EXE digest. `Report-Preview.png` is unchanged, so `docs/images/report-executive-summary.png` is unchanged.

Limits: synthetic hosted Windows Server 2025 testing; migration between two separate servers, domain DFS/alias paths, Windows Server 2012/2012 R2 and a company-managed PC were not exercised. CI artifacts were not downloaded; the job logs above are the evidence. No client data was uploaded.

## 3.2.19 published and verified — 2026-11-12

- [Release v3.2.19](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.19), tag and target commit `9582047dea3ed09f1754822f51cc02db2c6828a9` (publication PR #36, changing only `release/VERSION`). Source: printer migration export fix #34; release preparation #35.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/43166694792) passed in one attempt: publish job 06:14–06:20 UTC, published-upgrade job 06:20–06:29 UTC.
- All 45 actual 3.2.18-to-3.2.19 upgrade checks passed in one run with zero unexpected dialogs. Source CI on #34 included 51 restore checks, among them the real collector writing a PrintBRM export on an unshared print server and the old `-s` form reproducing the missing export.
- Stable EXE: 7,339,520 bytes; SHA-256 `3cf2be895eeb8bba3b690353975f40750d357e9dd66141d15dac68ab583c0268` (release asset digest). All 12 assets are published; the v3.2.18 release still has its 12 assets and the same EXE digest.

Limits: synthetic hosted Windows Server 2025 testing, not a real print server, non-English Windows, Windows Server 2012/2012 R2 or a company-managed PC. CI artifacts were not downloaded; the job logs above are the evidence. No client data was uploaded.

## 3.2.18 published and verified — 2026-11-12

- [Release v3.2.18](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.18), tag and target commit `4c7ad410edb3f2c9f35a430eaf1b6e469989c02a` (publication PR #32, changing only `release/VERSION`). Source: Restore tab #30; release preparation #31.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/43159658380) passed in one attempt: build, native tests, browser gates, publication, `Verify-PublicRelease.ps1` (05:11–05:16 UTC), and the published-upgrade job (05:16–05:25 UTC).
- All 45 actual 3.2.17-to-3.2.18 upgrade checks passed in one run with zero unexpected dialogs.
- Source CI on #30 and #31 included the `restore` job: 49 real restore round-trip checks on hosted Windows Server 2025 with DHCP, DNS, IIS, NPS and Print Server installed, plus stop-before-start and tampered-file negative controls.
- Stable EXE: 7,338,496 bytes; SHA-256 `7ab1d64fb574083f110ecfe233203b2ee70088116aeefac71c710e5ceb37eac4` (release asset digest). All 12 assets are published; the v3.2.17 release still has its 12 assets and the same EXE digest. `Report-Preview.png` is unchanged (SHA-256 `557ed377…fee3a`), so `docs/images/report-executive-summary.png` is unchanged.

Limits: synthetic hosted Windows testing, not live customer inventory or a real server. Group Policy restore, restoring onto a different server, Windows Server 2012/2012 R2, a company-managed PC and human UAC consent were not exercised. CI artifacts were not downloaded, so no `release/3.2.18-verification.json` exists; the job logs above are the evidence. No client data was uploaded.

## 3.2.17 published and verified — 2026-11-12

- [Release v3.2.17](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.17), tag and target commit `a861039ffd9c74d872ad2788e17cc613a21095f4` (publication PR #28, changing only `release/VERSION`). Source: built-in WebView2 window when guest browsing is blocked #26; release preparation #27.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/43128816889) passed in one attempt: build, native tests (including `TestExecutableUsesBuiltInWindowWhenGuestBrowsingIsBlocked` with WebView2 Runtime 156.0.4314.58), browser gates, publication, `Verify-PublicRelease.ps1`, and the published-upgrade job.
- All 45 actual 3.2.16-to-3.2.17 upgrade checks passed in one run (00:43–00:53 UTC) with real two-minute focus and five-minute scheduler waits, no reused timer evidence and zero unexpected dialogs. The hosted runner allows guest browsing, so the upgrade exercised the guest-browser path; the built-in window path is covered by the native test above.
- Stable EXE: 7,186,944 bytes (+467,456 from 3.2.16, the WebView2 dependency); SHA-256 `9dc5f53e22c95c9ce87982f2e9f673f1c0cab4f38a15a231c9594928ff70794f` (release asset digest). All 12 assets are published; the v3.2.16 release still has its 12 assets and the same EXE digest. `Report-Preview.png` is unchanged from 3.2.16, so `docs/images/report-executive-summary.png` is unchanged.

Limits: synthetic hosted Windows/Edge/WebView2 testing, not live customer inventory, a real company-managed PC, physical desktop/mixed-DPI interaction, human UAC consent or a legacy Windows field pass. Bringing folder windows to the front has only the automated hosted check. CI artifacts were not downloaded, so no `release/3.2.17-verification.json` exists; the job logs above are the evidence. No client data was uploaded.

## 3.2.16 published and verified — 2026-11-10

- [Release v3.2.16](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.16), tag and target commit `ed8a03822f2ff7593842667e9471b8ba59d6cef0` (publication PR #24, changing only `release/VERSION`). Source: dataset-header error/warning jump buttons #22; release preparation #23.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/42766460695) passed in one attempt: build, native tests, report/workspace browser gates, publication, `Verify-PublicRelease.ps1`, and the published-upgrade job.
- All 45 actual 3.2.15-to-3.2.16 upgrade checks passed in one run (06:13–06:22 UTC) with real two-minute focus and five-minute scheduler waits, no reused timer evidence and zero unexpected dialogs.
- Stable EXE: 6,719,488 bytes; SHA-256 `89eb16091d028caf16b5efadd8f66e9c2612b95d3e9bfe36eaaa705b80b706a5` (release asset digest). All 12 assets are published; the v3.2.15 release still has its 12 assets and the same EXE digest.
- `docs/images/report-executive-summary.png` is the published 3.2.16 `Report-Preview.png` (SHA-256 `557ed3772566202f43dbdb7ada73352afacd1c8381c8be8a8f472891b1fdee3a`, downloaded from the release asset).

Limits: synthetic hosted Windows/Edge testing, not live customer inventory, physical desktop/mixed-DPI interaction, human UAC consent or a legacy Windows field pass. Bringing folder windows to the front has only the automated hosted check. CI artifacts were not downloaded, so no `release/3.2.16-verification.json` exists; the job logs above are the evidence. No client data was uploaded.

## 3.2.15 published and verified — 2026-11-10

- [Release v3.2.15](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.15), tag and target commit `32395da1ca5819ca80b4c36538b997b267692d39` (publication PR #20, changing only `release/VERSION`). Source: full-width report, single-value copy and Copy path #18; release preparation #19.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/42761931769) passed in one attempt: build, native tests, report/workspace browser gates, publication, `Verify-PublicRelease.ps1`, and the published-upgrade job.
- All 45 actual 3.2.14-to-3.2.15 upgrade checks passed in one run (05:29–05:38 UTC) with real two-minute focus and five-minute scheduler waits, no reused timer evidence and zero unexpected dialogs: automatic detection, explicit Download/Install/restart, old-profile closure, guest/extension/sync flags, shortcut/icon repair, settings and window restoration, manual check through the Help menu, staging cleanup and failed-health rollback/relaunch.
- Stable EXE: 6,717,440 bytes; SHA-256 `762d067ac1d03db4bb27b6f62438020b805e8081561dd8325f526b4d09d19dc1` (release asset digest). All 12 assets are published; the v3.2.14 release still has its 12 assets and the same EXE digest.
- `docs/images/report-executive-summary.png` is the published 3.2.15 `Report-Preview.png` (SHA-256 `7f7fed747baae132709c473680bb953226042c8dc858a8ad695fd06c2a0d2295`, downloaded from the release asset; byte-identical to the 3.2.14 preview because the preview viewport is narrower than the old width cap).
- #19 also widened `TestRateLimitBackoffIncludesManualChecks` by one second: the cache stores whole RFC 3339 seconds, so the 600 s backoff could read as just under 599 s and fail intermittently.

Limits: synthetic hosted Windows/Edge testing, not live customer inventory, physical desktop/mixed-DPI interaction, human UAC consent or a legacy Windows field pass. Bringing folder windows to the front has only the automated hosted check. The single-value Copy control is pointer-only. CI artifacts were not downloaded, so no `release/3.2.15-verification.json` exists; the job logs above are the evidence. No client data was uploaded.

## 3.2.14 published and verified — 2026-11-10

- [Release v3.2.14](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.14), tag and target commit `c84ccbaa78de8feabcdaa7ad6172efa756060a2a` (publication PR #16, changing only `release/VERSION`). Source: interface changes #13, report redesign #14, release preparation #15.
- [Publish run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/42757003387): build, native tests, browser gates, publication and `Verify-PublicRelease.ps1` passed. Its published-upgrade job failed after 32 passed checks because the test script left the new modal About and updates dialog open (harness defect from #13, fixed in #17; no application defect).
- [Full validation run](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/42759040416) against the unchanged published files (04:58–05:07 UTC): all 45 actual 3.2.13-to-3.2.14 checks passed in one run with real two-minute focus and five-minute scheduler waits and no reused timer evidence, including saved choices, native window move/relaunch and failed-health rollback/relaunch.
- Stable EXE: 6,714,880 bytes; SHA-256 `e67fa8ad85431eec68f33f852769670b40731ae8fd7dae1025d6b784d87d4b9a` (release asset digest). All 12 assets are published; the v3.2.13 release still has its 12 assets and the same EXE digest.

Limits: synthetic hosted Windows/Edge testing, not live customer inventory, physical desktop/mixed-DPI interaction, human UAC consent or a legacy Windows field pass. Bringing folder windows to the front has only the automated hosted check. CI artifacts were not downloaded, so no `release/3.2.14-verification.json` exists; the job logs above are the evidence. No client data was uploaded.

## 3.2.13 published and verified — 2026-11-03

- [Release v3.2.13](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.13), tag and target commit `6e2f2f8aafe61a6f5a73b58f40cc829faf3bb45d` (publication PR #11, changing only `release/VERSION`). Source: workspace polish #7, report viewer polish #8, release preparation #10.
- Grouped scope with per-group toggles, `+ export` tags, Revert to saved, log issue counts / Next issue / Copy, Open output folder / Show ZIP archive, progress window title, keyboard shortcuts, report navigation review badges, numeric alignment, dimmed empty datasets, search stepping, Print section and Back to top are published. The update-banner bullet clipping is fixed.
- [#10 source CI](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41583164624), [main CI at 7376501](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41583703606), [#11 CI](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41583735359) and [publication/full upgrade](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41584377187) passed. The release run's hosted Windows/Edge gates include the six new workspace checks and four new report checks against real `Test-Report.ps1` output, plus the existing report, copy, value, performance, native updater and provenance gates. `Verify-PublicRelease.ps1` passed.
- All 43 actual 3.2.12-to-3.2.13 upgrade checks passed in one run (05:36–05:45 UTC) with real two-minute focus and five-minute scheduler waits, no reused timer evidence and zero unexpected dialogs: automatic detection, explicit Download/Install/restart, staging verification, old-profile closure, guest/extension/sync flags, shortcut/icon repair, settings and window restoration, staging cleanup and failed-health rollback/relaunch.
- Stable EXE: 6,664,192 bytes; SHA-256 `467e79c39174e246ef1a583dbf199405d23b96933db1673b1e80c0237933e411`, matching the latest `update-manifest.json` (served through `releases/latest/download`) and the checksum sidecar. All 12 assets are published; the previous v3.2.12 release and its 12 assets are unchanged.
- `docs/images/report-executive-summary.png` is the published 3.2.13 `Report-Preview.png` (SHA-256 `adf2c3fe482b555ac9712fa79c0439aac76388d4dee075fd55d74bc78a621389`).

Known cosmetic issue: the feed's first note contains literal `**+ export**` because `Build-ReleaseManifest.ps1` copies the first three markdown bullets verbatim and the update banner shows plain text. Published assets are never replaced; future release notes avoid markdown in their first three bullets.

Limits: synthetic hosted Windows/Edge testing, not live customer inventory, physical desktop/mixed-DPI interaction, human UAC consent or a legacy Windows field pass. CI artifacts could not be downloaded from this session's network, so no `release/3.2.13-verification.json` was generated; the job logs above are the evidence. No client data was uploaded.

## 3.2.12 published and verified — 2026-10-30

- [Release v3.2.12](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.12), exact commit `794cb129424f216c4feca2bc97284dcfffe27b63`; PR #4 merged after final source Windows CI passed.
- Compact selectable tables, optional wrapping, filtering/sorting/reset, complete table/text/section/report copy and keyboard/manual offline fallback are published. Array/list values now survive CSV-backed HTML/Word reporting; existing lossy exports need a fresh collection.
- [Final source CI](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41130828407), [exact release CI](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41131912460), and [publication/full upgrade](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41131912474) passed. Hosted Windows report/value/parity, 18 report browser checks, 13 copy/filter/sort/offline/small-window checks, native updater and original provenance checks passed. Final source screenshots were inspected: compact rows are approximately 28.6px, long values selectable/scrollable, and manual-copy Close remains reachable in a 390×300 viewport. Printed PDF retains FINALROW-1500 and LAST-RAW-LINE; strengthened filtered-print and keyboard-copy sentinel assertions passed.
- All 43 actual 3.2.11-to-3.2.12 upgrade checks passed in one run with no reused timer evidence and zero unexpected dialogs: explicit Download/Install/restart, cross-volume replacement, old-profile closure, visible native health, settings, shortcut/icon, actual two-minute focus/five-minute scheduler waits, saved profile/window restoration, staging cleanup and failed-health rollback/relaunch.
- Stable EXE: 6,641,152 bytes; SHA-256 `fa8b74fec574a8968b74e91aca790aa40e04a8121e5b884eec5604dd0118f049`. Embedded build revision matches the release commit and `vcs.modified=false`. All 12 public assets independently downloaded and verified against sizes/digests, all five checksum sidecars match, latest feed byte-identical and conditional HTTP 304 verified. Previous 3.2.11 release identity/commit and all 12 asset identities/sizes/digests remain unchanged.
- Structured evidence: `release/3.2.12-verification.json`. Upgrade artifact SHA-256 `ad36a8dbc33e1750a7000ceaf3ec6aceb86872125401df5c208ed3ed0bd5141d`.
- Synthetic 80,000-cell snapshot + HTML + Word generation benchmark: 66.104s → 21.135s, with all 80,032 cells/headers and Word document XML equivalent. Linux PowerShell 7.4.13 only; excludes live collection, ZIP and network/filesystem latency and is not a user-host timing guarantee.

Limits: synthetic hosted Windows/Edge testing, not live customer inventory, AD/DHCP diagnosis, Office visual validation, physical desktop/mixed-DPI interaction, human UAC consent, or a new legacy Windows field pass. Focus uses a DOM event after a real elapsed wait. No client reports/data were uploaded. SHA-256 verifies bytes, not publisher signing; published assets must never be replaced.

## Historical 3.2.12 report candidate — local validation, 2026-10-30

- `Test-Source.ps1`, renderer embedding check, baseline verifier, seven collector-provenance negative controls, layout and icon-source tests: passed.
- Actual synthetic PowerShell report generation: four checks passed (collector parse, self-contained HTML, unchanged shared blocks, identical baseline fixture dataset).
- `Test-ReportValues.ps1`: actual legacy CSV negative control reproduces `System.String[]`; new array values survive CSV → HTML/Word; scalar formatting/schema, source inputs and full raw CLIXML preserved; bounded collection omissions explicit.
- `Test-ReportPerformance.ps1`: 52 conversion comparisons and 17 HTML fallback cells byte-identical; Word document XML byte-identical, including raw, null, missing, hashtable, long, Unicode, cyclic and error cases.
- `test_report_copy_logic.cjs`: ten production-JavaScript logic tests passed for filtering, stable natural sorting/reset, complete TSV, Clipboard API/legacy/manual paths and stale async callbacks. These VM tests are not browser, layout or actual clipboard proof.
- 80,000-cell synthetic benchmark (four tables × 2,500 rows × eight columns): mean snapshot + HTML + Word time **66.104s → 21.135s**; HTML **23.854s → 1.292s**, Word **29.275s → 8.573s**. All 80,032 cells/headers matched; Word document XML was byte-identical. One discarded warmup and two measured iterations per implementation; Linux PowerShell 7.4.13 only. Full reproducible evidence, hashes and limitations: `docs/verification/report-performance.json`.
- Not measured: live server collection, output ZIP compression, remote/filesystem latency, Windows PowerShell 5.1, Windows-native UI or the user's actual machine. Timing improvement is not a user-host guarantee.
- Actual browser/visual/clipboard/print suites are **not run locally**: Chromium launch was blocked by sandbox socket restrictions; the single escalation failed environment setup. Cloud browser also rejected the local-file protocol. No denied path/access was bypassed and no visual pass is claimed. JavaScript syntax and workflow YAML parsing passed; new copy/filter/sort browser tests and value/performance parity gates are wired into both Windows workflows for authorized hosted execution.
- Source versions advance consistently to 3.2.12; release/VERSION remains 3.2.11 until source CI passes. The user authorized branch validation followed by merge/publication only after passing checks. Published assets remain unchanged. No live customer inventory or private screenshot is in the changes.

## 3.2.11 published and verified — 2026-10-30

- Release/tag: [v3.2.11](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.11), commit `56969491c44b97df730e55d502d5fa57e4542538`; PR #2 merged with publication authorization.
- Stable EXE: 6,627,328 bytes; SHA-256 `f981f2c557452c6d72469b4b16b88e8522a4e56ed6d11390c47c1fd8ede5a519`. Downloaded bytes identify a clean Go 1.20.14 Windows x64 GUI build at that exact commit.
- [Exact-release Windows CI](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41118047135) and [publication/full upgrade](https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41118047397) passed.
- All 43 actual 3.2.10-to-3.2.11 upgrade checks passed in one run, with no reused timer evidence and zero unexpected dialogs: automatic detection, explicit Download/Install, cross-volume replacement, old-profile closure, guest/extension/sync flags, visible native health, settings, shortcut/icon, actual two-minute focus/five-minute scheduler waits, saved profile/window restoration, staging cleanup and failed-health rollback/relaunch.
- All 12 public assets were independently downloaded and verified against sizes/digests; all five checksum sidecars match. The latest feed returns 3.2.11 and a genuine conditional HTTP 304. All 12 previous 3.2.10 asset identities/sizes/digests and its release identity/commit remain unchanged.
- Structured evidence and exact upgrade checks: `release/3.2.11-verification.json`. The upgrade artifact digest is `b7767634362fd318cc3392b9c145cd8beac12d5cdebe9f85e610abad1bdffab1`.

Limits: synthetic data and hosted Windows/Edge testing; the separately confirmed affected Server 2019 startup probe establishes only the targeted startup fix, not completed live inventory. No live server-role collection, customer ACL export, human UAC/desktop interaction, Office visual validation, physical monitor/mixed-DPI, native folder-dialog automation or Chrome guest field testing is claimed. Focus uses a DOM event after a real elapsed wait. The ICACLS bound is not a timeout for all filesystem/SMB operations. SHA-256 provides byte validation, not publisher signing; repository immutable locking remains disabled and published assets must never be replaced.

## Historical 3.2.11 prepublication verification

Full hosted Windows source CI passed at f480504618b0f26f292e5452a28b84f9293391de (run 41115762285) and release-preparation commit 4f45056ea7a752c9df09a265df2dfdea9330531a (run 41116306822). This includes 14 synthetic startup checks, 18 bounded ACL worker checks, standalone probe validation, original provenance and negative controls, report/Word fixtures, clean source archive rebuild, native Go tests/vet, production browser regressions, and real native helper installation/visible health. Neither run collects server inventory.

On 2026-10-30 the user also ran the candidate synthetic probe on the actual affected Server 2019 / Windows PowerShell 5.1.17763.9121 / CLR 4.8.4811.0 host: finished within timeout, child exit 0, all candidate startup checkpoints passed, stderr empty. Payload SHA256 BFA795D71C8D661C004ADD91E3C6D9E37DACE9A40A2E6433047A2F3CB48079DC; getter SHA256 D83AE3F322BD07B722576C6CA0F5F6E4BE702B51E4700D5954E575FD53AFE28F. The finite published getter negative control reproduced identity loss; the candidate retained identity and passed the previously fatal cyclic table snapshot. This confirms the targeted startup fix on that runtime, not full live inventory completion.

The user explicitly authorized publication after validation. This prepublication note is historical; publication and the full previous-to-new upgrade subsequently passed as recorded above.

# Historical 3.2.11 candidate validation plan

This candidate covers the user-approved startup cyclic table snapshot fix and bounded, observable recursive ACL export. At this historical candidate stage validation was not complete. Required gates included original-source provenance and negative controls; Windows PowerShell 5.1 synthetic startup and ACL worker tests (including simultaneous stdout/stderr, timeout, skip, nonzero exits and unrelated-process preservation); production UI/persistence/authenticated skip lifecycle checks; Go build/tests/vet; real native application and archive rebuild checks. The affected Server 2019 / PowerShell 5.1.17763 / CLR 4.8.4811 runtime requires explicit field confirmation; hosted newer-runtime results are not a substitute.

Original 3.2.10 diagnostic evidence: hosted exact-startup/wrapper and standalone probe/harness validation passed at https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41100393834. Both hosted runtimes were CLR 4.8.9363.0. The user's separate synthetic-only Server 2019 result terminated at the original cyclic Add-ReportTable startup checkpoint (line 3525) with StackOverflowException. These are diagnosis results, not candidate validation or a successful live inventory run.

No customer inventory, ACL contents, credentials, host paths or memory dumps belong in validation artifacts. The configured bound covers the owned ICACLS process and bounded child/output cleanup, not every filesystem operation or collector. Synchronous output-folder setup, mapping writes, file promotion, earlier SMB queries and remote filesystem I/O can still wait; the independent application host and whole-collection Cancel remain the escape path. Use synthetic fixtures only. release/VERSION remains 3.2.10 and candidate publication is not authorized by the build request.

---

# Collection workspace 3.2.10: published and verified

Local Go 1.20.14 Windows cross-build/test compilation/vet, original provenance, report embedding, deterministic icon generation, layout, four shutdown and three image-policy browser checks pass. Fourteen real-browser workspace checks exercise the actual HTML/CSP using synthetic state and retain the exact v3.2.9 negative controls. Hosted source CI passed at commit 37bc4ae75c3cd725dd9a16000ab3660bf3e279e9: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41013556970. All 32 native tests, 14 workspace checks, 18 report checks, five PowerShell HTML/Word checks, four shutdown and three icon-policy regressions, source archive rebuild and native helper visible health passed. The real executable saved/restored collection choices through native close/reopen. Windows report printing retains the last row and raw-output sentinels. The first source run failed only the historical hard-coded wrong-version fixture; corrected candidates are derived from the built version. The full published v3.2.9-to-v3.2.10 update passed all 43 checks; no timer evidence was reused and no unexpected dialogs occurred. No live server collection, human UAC, physical monitor or Office visual validation is claimed.

## Published release 3.2.10 verification

- Release/tag commit: v3.2.10 / 24e79e92e50d4eba3f8b6afb492e7b9e3991c322.
- Stable EXE: 6,598,144 bytes; SHA-256 8c1de02da5fa4ae4d0d6b94131d9930af7a0b2782e5ecb2f664c873ef6ef2c2e.
- Release: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.10.
- Exact-release Windows CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41014112454.
- Publication and full published upgrade passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/41014112612.
- All 43 actual v3.2.9-to-v3.2.10 upgrade checks passed in one full run, with no reused timer evidence and zero unexpected dialogs. Automatic detection, explicit download/validation/staging, cross-volume replacement, old-profile closure, restart, visible native health, settings, shortcut/icon, real two-minute focus and five-minute scheduler waits, window geometry, cleanup, one rollback generation and actual failed-health rollback/relaunch passed. The updated application's Save choices action and visible profile restoration after a real stable-shortcut relaunch also passed.
- All 12 public assets and checksum files were independently downloaded and verified. PE x64/GUI identity/version metadata and clean embedded Git revision match the tag. Public feed returns the expected manifest and a genuine conditional HTTP 304. The application/report previews match validated publisher screenshots; the Illustrator master is byte-preserved. Earlier v3.2.9 tag, release and all eight asset identities/sizes/digests are unchanged.
- Structured evidence, complete test names and limits: release/3.2.10-verification.json. SHA-256 is byte validation, not publisher signing. Repository-level immutable locking remains disabled; release workflows reject overwrites.

Limits remain: hosted Windows Server/Edge/PowerShell 5.1 and synthetic UI/report fixtures. No live server-role collection, Office visual validation, human UAC/desktop interaction, native folder-dialog automation, physical mixed-DPI/monitor removal, legacy Windows/PowerShell or Chrome guest field testing. Focus uses a DOM event after a real elapsed wait; network/security error cases use deterministic native responses.

# Historical icon source update validation — 2026-10-27

- At this historical stage, v3.2.9 stayed current because the supplied artwork was visually identical. The source work is included in the later 3.2.10 release; v3.2.9 assets remain unchanged.
- The exact published EXE SHA-256 is `5483a308e0da37e5e9a518f12b3d344ecf12fb267c4419c50860149394fb53c3`. All ten native icon resource frames match the supplied-master-derived ICO byte for byte; see [structured evidence](verification/2026-10-27-icon-source.json).
- Original Illustrator master: 49,437 bytes, SHA-256 `4eb6eb78435ebaf64dbc5b71c836af8f1b6544235bba3adbfcd0a7e2a7c3a775`. Master bytes and original historical baseline hashes are preserved.
- Local passes: converter identity and hostile-input controls; all ten original CSS/runtime render comparisons; deterministic icon regeneration; original collector/report/icon provenance; report-embedding check; layout tests; compile-time resource generation; Go 1.20.14 Windows x64 cross-build and vet. Rendered 16/32/512px images reviewed.
- Historical icon-source hosted Windows/browser/visible-health CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40561712690. The earlier local sandbox limitation did not establish a Windows failure.
- Earlier release evidence below is historical and unchanged.

# Executable updater validation

## Historical release: v3.2.9

- Exact tag/commit: v3.2.9 / 96d30c340565e6ea6e2ea68b70ff87b4f4d1894f.
- EXE: 6568448 bytes; SHA-256 5483a308e0da37e5e9a518f12b3d344ecf12fb267c4419c50860149394fb53c3.
- Report-Preview.png: 1440x1000, synthetic data; SHA-256 8eab9e066dca7be579f7aab6bd86fa6cc9d6a2452cf885c432f406af8ab9d46d.
- Editable SVG unchanged: SHA-256 fc9211e88bb1f3d0bc34380c82bdd010456b57e59433650b85ae03cdaaf382cd.
- Source CI passed before publication at commit 071c28e94883235ca6174a87ce7f50e0bf856985: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40224067507.
- Exact-release CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40224435714.
- Publication/public assets passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40224435804.
- All 29 native Go, 18 report-browser, five HTML/Word generation, four UI-shutdown and three production image-policy checks passed. Native helper install/restart and visible healthy start passed.
- Report parity against the exact original renderer covers 21 datasets, 1545 retained rows, original column identities/cells and raw multiline text. The negative control has seven visible summary tables and 27 visible subsection links; the new presentation has two and eight respectively. All retained data remains available. Failure/gap priority, readable field labels, collapsed search, raw-output search, deep links, keyboard controls, mobile, empty data, no-script/offline behavior, escaping and print-state restoration pass. Both actual app HTML/CSP viewer variants work; the Go endpoint retains authentication and content isolation.
- The actual release Windows PDF independently contains the final row of the 1500-row table and the raw-output sentinel. Word package content retains both. No live server data is used.
- The public preview matches the validated renderer output. Public EXE/SVG/preview checksums, PE/version metadata, exact clean embedded Git revision and public feed HTTP 200/conditional 304 pass.
- Actual published v3.2.8-to-v3.2.9 upgrade: passed all 41 checks in one full run with real two-minute focus and five-minute timer waits and no reused timer evidence. Automatic detection, explicit download/validation/staging/cross-volume install/restart, visible native health, byte-identical settings, stable shortcut/icon, native window placement/relaunch, one rollback generation, cleanup and missing-health rollback/relaunch passed. Zero unexpected or legacy shutdown dialogs occurred. Structured evidence: release/3.2.9-verification.json.

Original collector/Word/text/wrapper/icon provenance is preserved outside the approved HTML renderer and version. New source/embedded hashes are in report-verification.json. New styling applies to newly generated reports; the legacy viewer continues to read existing HTML. No human desktop/UAC, native report-folder dialog automation, physical mixed-DPI/monitor removal, legacy Windows/PowerShell 3/4/Chrome guest, Office visual rendering or live inventory/role validation is claimed. Report browser integration uses real app HTML/production CSP with local fixture responses; the real endpoint is separately tested. Full structured evidence: release/3.2.9-verification.json.

## Previously published release: v3.2.8

- Exact tag/commit: v3.2.8 / 2294a921d4a85fbbb1ea5f6e551ad6861973acea.
- EXE: 6549504 bytes; SHA-256 376332d8aae05110c111aa97b9437f039b28c628eeb0a26e255fa25688fff187.
- Editable SVG unchanged: 1831 bytes; SHA-256 fc9211e88bb1f3d0bc34380c82bdd010456b57e59433650b85ae03cdaaf382cd.
- Source CI passed before publication at commit 4fd4f30c76d8829c85fb41e38f1706549d4adf4c: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40217768305.
- Exact-release CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40218088783.
- Publication/public assets passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40218088811.
- All 28 native Go tests passed, including shell-rendered EXE and desktop shortcut icons, exact old-icon negative control, native shortcut-arrow composition, file-identity alias matching, preserved target/arguments/directory/description/hotkey/window style, portable/shared icon targets, unrelated/malformed links, idempotence and persistent ICO lifetime/corruption recovery. Native evidence PNGs are retained in CI. The exact published shell-pixel probe is gated before publication.
- Four UI shutdown and three production image-policy regressions pass. Actual native helper install/visible health, updater/security tests, native window persistence, source vet, reproducible icon generation and original provenance pass.
- Independent public downloads/checksums, PE identity/version metadata, exact clean embedded revision and public feed HTTP 200/conditional 304 passed.
- Actual published v3.2.7-to-v3.2.8 upgrade: passed all 41 checks in the full run, with no reused timer evidence and zero unexpected or legacy shutdown dialogs. The actual desktop shortcut icon and installed EXE render the exact approved pixels, including the native shortcut arrow. Persistent artwork survives application/browser shutdown; target and launch properties are preserved, and unrelated links remain byte-identical. Real download/staging/cross-volume install/restart, visible native health, byte-identical settings, one rollback generation, stable shortcut/window placement, real two-minute focus and five-minute scheduler waits, cleanup and missing-health rollback/relaunch passed. Full evidence: release/3.2.8-verification.json.

The actual current-user desktop folder is used by the published-upgrade fixture; its owned test shortcuts are removed afterward. Hosted native shell/pixel validation does not establish human desktop-paint/UAC, physical mixed-DPI/monitor removal, legacy Windows/Chrome guest, user account/policy or live inventory/report behavior. Network/security errors use deterministic native responses. SHA-256 validates bytes, not publisher signing. Full structured evidence: release/3.2.8-verification.json.

## Previously published release: v3.2.7

- Exact tag/commit: v3.2.7 / aabec80e9e8fa95aba8297ca0e6a2941479db8df.
- EXE: 6531072 bytes; SHA-256 0bb0f753a3a8dd58087c5e41cd39cf857c5d31f104aef55ab13a61e236c0ca8d.
- Editable SVG: 1831 bytes; SHA-256 fc9211e88bb1f3d0bc34380c82bdd010456b57e59433650b85ae03cdaaf382cd.
- Source CI passed before publication: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40180422255, commit 9f1f2daf11e8c392e3dae23a782bc32326ffb97c.
- Exact-release CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40180646660.
- Publication/public EXE/SVG verification passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40180646656.
- Actual published v3.2.6-to-v3.2.7 upgrade: passed all 35 checks in the full run with real two-minute focus and five-minute scheduler waits. The loaded SVG header, exact SVG/PNG/favicon bytes, old-profile shutdown, guest isolation, cross-volume install/restart, visible native health, byte-identical settings, stable shortcut, window placement, cleanup, one rollback generation and missing-health rollback/relaunch passed. No timer evidence was reused; zero unexpected or legacy shutdown dialogs occurred. Full evidence: release/3.2.7-verification.json.
- All 27 native Go tests passed. Compiled icon frames match the SVG-derived ICO, and Windows extracts valid large/small shell icons. The actual application window close/reopen/maximize/minimized-close/settings tests and updater/security cases pass.
- Four UI shutdown regressions and three icon policy regressions pass. The old 3.2.6 policy blocks the header image in the negative control; the corrected production policy displays the actual SVG and keeps remote images blocked. The separate report policy remains unchanged.
- Original collector/wrapper and archived icons match unchanged baseline hashes. Current SVG/PNG/ICO hashes are checked separately. Re-rendering from the editable SVG is byte-reproducible on Linux and Windows.
- Independent EXE/SVG/checksum downloads, PE/version metadata, clean embedded Git revision and actual HTTP 304 passed.

No human desktop icon-cache/UAC test, physical mixed-DPI/monitor-removal test, legacy Windows/Chrome guest validation, user account/policy reproduction or live inventory/report collection was performed. Full structured evidence: release/3.2.7-verification.json.

## Historical 3.2.6 source validation

The new editable SVG is the master for the header, PNG/favicon and compile-time Windows ICO. CI compares regenerated assets, archived original provenance, every compiled icon frame and native shell extraction. The published v3.2.5-to-new upgrade also checks icon endpoint bytes and the loaded header image. Source CI passed at commit b50541f76bb10d89aefc39628ea4c3a8b1a23493: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40179122995. All icon/resource/extraction, window, updater/security, renderer and native helper tests passed. Version 3.2.6 was published, but the live upgrade test correctly failed its blocked-header assertion. It is superseded by 3.2.7; its original tag/assets remain unchanged. Physical desktop icon caching, UAC, mixed-DPI and live inventory/report workflows are not claimed as tested.

## Historical release: v3.2.5

- Exact tag/commit: v3.2.5 / b02163944ff8189cd627a2f7af8963238d797f71.
- EXE: 6536192 bytes; SHA-256 bbd06ab0f9dadad77c0e3ed4bacf30f1482dc8ae4766426a5f68f40ab84d34b5.
- Prepublication source CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40175008751, commit de7f4d73ff84f93d4cb72b164704bedb0f8ab18b.
- Exact-release Windows CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40175227948.
- Publication/public feed passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40175227858.
- All 24 native tests and four renderer checks passed, plus the actual native helper installation/health and locked-target/tampered-byte controls.
- The native test launches the actual built application and visible guest window. It moves/resizes the window, closes it through the native title bar, reopens it and compares exact normal bounds. It verifies maximized state, closing while minimized, maximized reopening, normal restore bounds, off-screen saved-position recovery, unchanged inventory settings and temporary-file cleanup.
- Invalid schema, malformed/unsafe bounds, negative monitor coordinates and work-area recovery cases passed.
- Real published v3.2.4-to-v3.2.5 upgrade: corrected published validation passed, with 30 directly exercised checks and the two successful real timer waits retained from the earlier run against identical SHA-256 bytes. Actual native move/resize, saved state, shortcut relaunch at exact bounds, settings, old-window closure, native health, C: staging to D: target, cleanup and rollback passed with zero unexpected dialogs. Corrected run: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40176269574. Evidence: release/3.2.5-verification.json.
- Independent public download/checksum/manifest, PE identity/version, clean embedded Git revision and actual HTTP 304 passed.

Physical monitor removal, mixed-DPI hardware and human desktop/UAC interaction were not tested. Hosted automation uses Windows Server 2025 and Edge. The user's Microsoft account, browser policies, Chrome guest fallback, legacy Windows and live inventory/report workflows are not reproduced. Full evidence is recorded in release/3.2.5-verification.json.

## Historical release: v3.2.4

- Exact tag/commit: v3.2.4 / 437a809a00b8112132b9e4e54566e3cb2be33ab5.
- EXE size: 6520320 bytes.
- SHA-256: 6319f6ad5c2b15882110b4a34ba63f99812be879166de3a754b70e794c1c4ab2.
- Prepublication Windows source CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40173525342, commit 36385ac478e1252844fd307e8663c304edc797c7.
- Exact-release Windows CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40173688357.
- Publication/public-feed checks passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40173688380.
- Real published v3.2.3-to-v3.2.4 upgrade final report: all 29 checks passed, zero unexpected or legacy shutdown dialogs; native old-profile exit, actual guest flags, settings, shortcuts, real two/five-minute waits, C: staging to D: target, cleanup, healthy start and forced rollback/relaunch verified. Structured evidence: release/3.2.4-verification.json.
- All 22 top-level native Go tests passed, including actual modal browser closure with no launcher PID, preservation of a different browser profile, live legacy TCP-owner matching, updater scheduling/security, staging and rollback validation.
- Four renderer checks passed: the real v3.2.3 HTML reproduces four status-0 modal alerts; the fixed page has zero unexpected dialogs and no post-install requests; manual action failures appear inline; installation rejection restores controls and polling.
- The native helper install test confirms a rendered interface and visible owned window. Locked-target cleanup and tampered-byte controls also pass.
- Public asset/checksum/manifest, PE identity/version, clean embedded Git revision, browser isolation flags and real HTTP 304 checks passed independently.

The prior published test automatically accepted page dialogs and did not assert old native process disappearance. Its v3.2.3 results below remain historical evidence, but do not establish popup-free account-isolated startup or complete old-window closure. The new gates record unexpected dialogs and assert real browser ownership and exit. Hosted CI cannot reproduce the user's Microsoft account, synced extensions, organization policies or physical UAC desktop. No live inventory/report workflow or Chrome guest fallback was tested.

## Historical release: v3.2.3

- Source commit: 6ee8048539ae429d05f7938e06c2baabdd34fb92.
- Small visible change: Portable EXE header badge. Inventory/report/updater logic and icon bytes are unchanged.
- EXE size: 6491648 bytes.
- SHA-256: 8cd753daefddc1072ee2cc69a48c0269c4a9ea5b646f7d21215c29a5575e29b5.
- Exact-release source CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40171462464.
- Publication/public-feed/real v3.2.2-to-v3.2.3 upgrade passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40171462463.
- All 24 actual published-upgrade checks passed, including settings, shortcut relaunch, healthy start, two/five-minute waits, cross-volume staging, cleanup, and rollback.
- Independent public download/hash, embedded badge, Windows metadata, Git revision, and HTTP 304 checks passed.
- Structured evidence: release/3.2.3-verification.json. The explicit testing limits below continue to apply. No live inventory or report workflow was exercised.

## Historical v3.2.2 validation

Published executable: v3.2.2.

- Exact release commit: ab7fbb783ce4032f951bb717d745f4471ae4d889.
- EXE: Server-Inventory-Configuration-Manager.exe, 6491648 bytes.
- SHA-256: 68a816ae191fab47526893bca06deb0466a9193a543f2b2410955bd7f6e8d9cc.
- Exact-release Windows CI passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40169800117.
- Publication, public feed verification, and real v3.2.1-to-v3.2.2 upgrade passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40169800158.
- The real v3.2.0-to-v3.2.1 upgrade also passed: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40169175169.

Both published upgrade runs passed all 24 checks. Structured final evidence is in release/3.2.2-verification.json. JSON reports, logs, and screenshots are available as workflow artifacts. Only test data was used; customer inventory was not uploaded.

## Original executable source

The uploaded v3.0.10 EXE and the original source ZIP's bundled EXE are byte-identical. No decompilation was used. Original collector, wrapper, and icon hashes pass validation, normalizing only the collector version. The UI and report viewer were preserved apart from updater integration and the requested application name.

## Windows validation coverage

The tests build and execute the actual Windows GUI EXE on Windows Server 2025 with Edge. Playwright drives the application's real HTML page while its native Edge app window is visible. It does not simulate a substitute updater.

| Requirement | Validation | Result |
| --- | --- | --- |
| Window placement persistence | Real EXE native close/reopen, exact bounds/maximized state, minimized close and off-screen saved position | Passed in native Windows tests |
| Guest browser isolation | Actual new native process has guest, disabled extensions and disabled sync flags; no account/policy simulation | Passed on hosted Edge |
| Old application browser closure | Real published upgrade verifies old profile processes exit; native modal test preserves another profile without launcher PID | Passed |
| Update shutdown UI | Real previous HTML reproduces status-0 alerts; fixed renderer cancels requests and records zero unexpected dialogs | Passed |
| Normal startup and automatic update detection | Published previous EXE launched through a shortcut and detected the public release | Passed |
| Startup after first paint | Authenticated UI-ready event starts the native scheduler; pre-render focus requests are blocked | Passed |
| Five-minute checks | Real elapsed wait and changed check timestamp from the native scheduler | Passed |
| Focus-return checks | Real two-minute wait followed by the bound DOM focus event | Passed, physical focus untested |
| Manual check and cooldown | Clicked the actual button and verified repeated requests were suppressed | Passed |
| Offline and HTTP errors | Native HTTP transport returned connection and server failures; status never became up to date | Passed, simulated network conditions |
| Rate limits and backoff | Retry-After, GitHub reset headers, exponential backoff, manual/focus suppression | Passed, deterministic responses |
| ETag and cached state | Native 304/cached-manifest/error-ETag cases plus an independent real public HTTP 304 | Passed |
| Download and progress | Actual Download action, staged file, visible progress, exact public bytes | Passed |
| SHA-256 and malformed-file rejection | Actual EXE fixtures, tampered executable, wrong hash/version/application, truncated PE, DLL and overlay checks | Passed |
| Staging and replacement | Same-volume native helper test and actual C: staging to D: executable installation | Passed |
| Install and restart | Explicit application action invoked the new EXE's native helper and relaunched the new version | Passed |
| Settings preservation | Settings file remained byte-identical through upgrade and rollback | Passed |
| Stable shortcuts | Target remained unchanged; the existing shortcut launched the updated EXE | Passed |
| Rollback | Withheld expected health confirmation; native helper restored previous bytes and relaunched the previous app | Passed |
| Cleanup | Download/ready cleanup and a real locked-target failure regression control | Passed |
| Healthy start | Matching token, version, PID and path; rendered UI and visible owned window; child remained alive | Passed |
| Critical-operation interlocks | Collection/report operations block install, and installation blocks new operations | Passed in native tests |

The updater never automatically downloaded, installed, or restarted during these tests. The forced failed-health rollback is distinct from the successful new-version healthy-start test.

## Negative controls

- The old JSON parser rejects the v3.2.0 BOM manifest; the corrected decoder accepts it. New manifests omit the BOM for older executable compatibility.
- The prior substring validation accepts a version prefix and an appended identity overlay; the corrected PE/metadata validator rejects them.
- A tampered executable that can start in helper mode is rejected against its previous trusted SHA-256.
- The actual published v3.2.1 helper, checksum-pinned in the Windows test, leaves one temporary update EXE with an exclusive lock on the installed target. The v3.2.2 helper refuses the same operation, leaves zero temporary files, and preserves the installed target bytes. This comparison runs the actual application helpers.
- Tampered rollback bytes are rejected without changing the installed target.

## Explicit testing limits

- The local Linux environment cannot interactively exercise Windows GUI/UAC behavior. Hosted Windows automation supplies the results above.
- No human-operated desktop test or UAC consent transition was performed.
- Focus testing uses a synthetic DOM event after a real two-minute threshold. Physical mouse/keyboard focus return remains untested.
- Offline, HTTP failures, rate limits, malicious downloads, and cached-response cases use deterministic native test transport. The host was not intentionally disconnected and the public GitHub quota was not exhausted. Public download/checksum and HTTP 304 checks were also performed independently.
- No live inventory collection, report-generation run, or report-viewer workflow was exercised during this updater task. Those source paths were preserved from the confirmed baseline. The personal-browser fallback was removed in v3.2.4. Chrome guest fallback, Windows Server 2012, other legacy versions, and full server-role coverage were not validated.
- The original v3.0.10 executable has no updater and requires one manual download into the executable release line.
- SHA-256 checks validate bytes against the HTTPS manifest; they do not establish publisher signing.
- Published tags/assets were preserved, and the workflow refuses overwrites. GitHub's separate repository-level immutable-release lock is not enabled; its API immutable flag is false.

## Published-window validation harness correction

The original publication job successfully built/published/verified 3.2.5. Its upgrade job passed the real v3.2.4 update and both actual two/five-minute waits, then failed the new resize test setup. PowerShell field writes to a nested RECT value did not update the parent placement structure. The old operation is retained as a negative control: LegacyNestedWriteValue is 0 after an attempted Left=87 write. The corrected test assigns a complete RECT, finds the exact visible owned native window through EnumWindows, and independently verifies the applied bounds before checking persistence. Request, actual native placement and saved JSON all match Left=87, Top=63, Right=987, Bottom=663.

Corrected validation: https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/actions/runs/40176269574, harness commit d36360c94211fb4ad65a0c88c624c6c603e307b7. It reruns the actual published download/install/restart, window save/relaunch, settings, shortcuts, health, cleanup and forced rollback. Only the two already passed real timer waits are reused, guarded by the exact unchanged published SHA-256. The failed first report is preserved in release/3.2.5-first-upgrade-evidence.json; do not describe its entire workflow as successful. No release tag, EXE or asset was changed for the test repair. The standard release workflow still runs all real waits by default. The separate validation workflow can be dispatched with no evidence input to run all waits again.
