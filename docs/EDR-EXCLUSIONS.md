# Endpoint protection (EDR) and the replication agent

The replication agent reads whole disks, takes Volume Shadow Copies and sends
data over the network, which is close to what ransomware and data theft look
like. This page says what the application runs on each computer, how it is
signed, what endpoint protection may still notice, and which exclusions to add
in SentinelOne, Microsoft Defender for Endpoint and CrowdStrike Falcon.

Add the exclusions **before the first round**. A product that ends the agent
during a round leaves the job "not answering" until the service runs again.

## What changed in 3.2.34

On 2026-11-25 SentinelOne ended and quarantined the 3.2.33 agent on Windows
Server 2022 with "Lateral movement: Shadow Copy Deletion detected"
(classification Ransomware). The 3.2.33 agent took each shadow copy by starting
hidden PowerShell (`-ExecutionPolicy Bypass`) that called WMI
`Win32_ShadowCopy.Create`, and removed it with `Win32_ShadowCopy.Delete()`.
Because the service had been created remotely by push install, SentinelOne
attributed it to the console computer as lateral movement.

From 3.2.34 the agent:

- takes shadow copies through the VSS requester interface
  (`IVssBackupComponents`, `vss_windows.go`), the way backup software does: a
  non-persistent, auto-release backup set of type *copy* (it does not change
  application backup history). Windows removes the set when the round ends or
  the agent process ends for any reason, so the agent **never deletes a shadow
  copy** and none can be left behind;
- starts **no PowerShell** and no WMI command line. It starts only
  `netsh.exe advfirewall` (its own firewall rule, at service start) and
  `shutdown.exe` (only at cutover when "shut down after cutover" is ticked);
- records how its previous run ended. If it was ended from outside during a
  round, the job raises a *stopped* alert and the console shows the reason and
  this page.

A test (`TestAgentCodeStartsNoPowerShellAndDeletesNoShadowCopies`) fails the
build if agent code starts PowerShell or uses `Win32_ShadowCopy`, `vssadmin`,
`DeleteSnapshots`, `wmic` or `-EncodedCommand`.

## Local setup only

Remote agent service installation is disabled. The console no longer copies
an agent through an administrative share or creates a service through remote
SCM, and it refuses Linux agent installation over SSH. The former push API
returns a refusal before reading hosts or credentials. Set up the signed
Windows agent or the Linux release agent locally on its source server, then
use **Replicate servers > Add an existing agent** with the key and certificate
thumbprint printed by setup. Existing agents, jobs and their saved logs are
kept. This change removes the remote service creation pattern; it does not
claim that endpoint protection can never flag whole-disk reads or network
transfers.

## Signing

Every release is signed with Azure Artifact Signing and the release fails if
signing does not happen (see `CODE_SIGNING.md`).

| File | Where it runs | Signed |
| --- | --- | --- |
| `Server-Inventory-Configuration-Manager.exe` | Admin computer (console), Hyper-V hosts, migration targets | Authenticode, timestamped |
| `SIMM-Agent.exe` in `C:\Program Files\Server Inventory and Migration Manager Agent\` | Each Windows server being replicated | Same file as the console EXE, copied by local `--agent-install`; same signature and SHA-256 as the release |
| `X:\Receiver\` on receiver media | New VM or server booted from the ISO | Same EXE; Windows PE itself comes from your own Windows ADK |
| PowerShell scripts the console writes to disk and runs (restore, file share migration, guest preparation, receiver media, Hyper-V read and copy, disk fix-ups) | Admin computer or the server the console runs on | Authenticode-signed at release (3.2.34 and later) |
| `Export-ServerInventory.ps1`, `Run-Inventory.ps1` (inventory collection) | Computer being inventoried | Not signed: their exact bytes are the protected baseline |
| `simm-agent-linux-amd64` | Linux servers | Linux has no Authenticode; check it against `simm-agent-linux-amd64.sha256.txt` from the release |

Check a file on a server:

```powershell
Get-AuthenticodeSignature "C:\Program Files\Server Inventory and Migration Manager Agent\SIMM-Agent.exe" | Format-List Status, SignerCertificate, TimeStamperCertificate
Get-FileHash "C:\Program Files\Server Inventory and Migration Manager Agent\SIMM-Agent.exe"
```

The SHA-256 must equal the release's `Server-Inventory-Configuration-Manager.exe.sha256.txt`.

## What endpoint protection may still see

| Behaviour | Why | When |
| --- | --- | --- |
| Volume Shadow Copy backup sessions (VSS writers freeze and thaw) | Each round | Every round, on every NTFS and ReFS volume of the job's disks |
| Raw reads of `\\.\PhysicalDriveN` and shadow copy devices | Copying disks | Every round |
| `TerminateProcess` of one process of this same application (same executable path or name) that still listens on the receiver's port, after checking its path again | **Close the other copy and start receiving**, when a copy left running without a window holds port 44380 | Only when the operator chooses that button; no other process is ever ended |
| A listening HTTPS port (44390) and large outbound HTTPS transfers to the receiver (44380) | Console commands, and sending disk data | Always, and during rounds |
| `netsh advfirewall firewall add rule name="Server Inventory and Migration Manager replication agent"` | The agent's own inbound rule | Service start |
| `shutdown.exe /s` | "Shut down after cutover" | Cutover only |
| One TCP connection to each address of a pasted receiver block (at most 8, the receiver's own port, nothing sent) | Picking the receiver address that answers from this computer | When receiver connection details with several addresses are pasted |
| The service `SIMMReceiver` (`%ProgramFiles%\Server Inventory and Migration Manager Receiver\SIMM-Receiver.exe --receiver-service`), created on this computer only | **Keep receiving after a reboot and while this application is closed**, ticked by an administrator on the receiving computer | Installed once; it listens on 44380 while the application is closed and after a restart. It starts no PowerShell and adds only the receiver's own firewall rules. Unticking removes it and its folders. Exclude that path like the agent's |
| `msedge.exe` (or `chrome.exe`) started hidden with `--headless --print-to-pdf` and a new profile under `%LOCALAPPDATA%\Server Inventory Configuration Manager\Runtime\Browser-<random>`, closed and removed afterwards | **Open PDF** or a PDF copy of a server inventory report: the report's web page is printed to `<output folder>\Report-PDFs` | Only when the operator asks for that PDF |
| A receiver listening on 44380 when the application opens | A receiver left running starts again by itself after a restart or update | Only when it was running when the application closed; **Stop receiving** ends that |

The console itself starts Windows PowerShell with `-ExecutionPolicy Bypass`
(process scope only, never changing machine policy) for inventory collection,
restore, file share migration, guest preparation and Hyper-V steps. These run
only when an operator starts them, on the computer running the console.

### Move file shares between two other servers

On the **Restore** tab, **Restore from: Another server, live** moves a
server's roles (IIS sites and files, certificates, local accounts, shares
and the rest of the migration bundle) from an old server to a new one and
installs nothing on either server:

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Invoke-ServerMoveRemote.ps1 -InputFromStdin` (signed script, never Bypass, no hidden-window or encoded-command flags; the account, the generated bundle passphrase and the restore's passwords arrive as one JSON line on standard input) | Admin computer (or the new server) | Opens two PowerShell remoting sessions to one server: one runs the bundle engine (old server) or the restore engine (new server) as script block text, the other reads its log every 2 seconds and passes Stop |
| `Invoke-Command -ComputerName <old server>`, then `appcmd add backup` under the run's own name, a copy of it, and `appcmd delete backup` of that same name | Old server | The IIS configuration backup the restore uses, made the way the collector makes it |
| `robocopy.exe /B` of website folders into the package, `icacls /save` of their permissions, `Export-PfxCertificate` of exportable certificates to a work folder protected to SYSTEM and Administrators that is always deleted | Old server | The migration bundle engine, as for **Prepare this package for a new server** |
| `appcmd stop site` / `appcmd start site` for the named sites only, when the operator chooses Stop the sites or Start them again | Old server | Cutover and the way back |
| `robocopy.exe /MIR` from `\\<old>\C$\ProgramData\Server Inventory and Migration Manager\Server-Move\<move>\Package` to the same folder on the new server, with `WNetAddConnection2` to each server's `IPC$` only when a different account was typed | Admin computer | Copies the package (only changes on a second copy) |
| The restore engine's usual tools (`Install-WindowsFeature`, ADSI, `New-SmbShare`, `Import-PfxCertificate`, `appcmd restore backup`, `netsh http add sslcert`, `robocopy.exe`, `icacls /restore`) started from `wsmprovhost.exe` | New server | The restore, exactly as on the Restore tab of that server |
| Data files only in `%ProgramData%\Server Inventory and Migration Manager\Server-Move\<OLD>_TO_<NEW>` (protected to SYSTEM and Administrators): the package (secrets sealed with a passphrase that exists only in the application's memory), restore rollback folders and a per-run folder that is removed | Both servers | Finish removes both packages |

From an admin computer, **Move file shares** with **New server: Another server**
installs nothing on either server:

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Invoke-ShareMigrationRemote.ps1 -CredentialFromInput` (signed script, never Bypass, no hidden-window or encoded-command flags; accounts arrive as one JSON line on standard input) | Admin computer | Opens two PowerShell remoting sessions to the new server: one runs the file share engine's text as a script block, the other reads its log every 2 seconds and passes Stop |
| `Invoke-Command -ComputerName <new server>` over WinRM (TCP 5985, Kerberos), running in `wsmprovhost.exe` | New file server | The engine reads the old server with CIM and copies with `robocopy.exe` started from `wsmprovhost.exe`; at cutover it creates SMB shares |
| `WNetAddConnection2` to `\\<old server>\IPC$` with the typed account, removed when the run ends | New file server | Lets Robocopy read the old server's shares, because the admin computer's sign-in cannot be passed on (no CredSSP) |
| Data files only in `%ProgramData%\Server Inventory and Migration Manager\File-Share-Migration\<old server>` (protected to SYSTEM and Administrators) and a per-run `Runs\<id>` folder that is removed | New file server | Copy logs, the saved old share permissions for Undo, and the run's engine text and result |

### Prepare this package for a new server, and restoring it

Collecting with **Prepare this package for a new server** runs one more signed
script after the collector, and the Restore tab uses the same restore engine as
before. Nothing is installed, no service or task is created, and nothing is
sent anywhere:

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Export-MigrationBundle.ps1` (signed; the passphrase arrives as one JSON line on standard input) | Old server, as administrator | Writes the migration bundle into the package |
| `Export-PfxCertificate` (or `X509Certificate2.Export`) for certificates in LocalMachine\My and WebHosting whose keys are exportable, each with a random password, to a folder protected to SYSTEM and Administrators that is deleted at once | Old server | Carries certificates with their private keys; the PFX bytes are kept only inside the passphrase-encrypted `Secrets.simmsec` |
| Reads application pool, virtual directory and anonymous user passwords through `Microsoft.Web.Administration` (IIS's own API) | Old server | IIS keys never leave the server; the restore sets the passwords again through the same API, encrypted with the new server's keys |
| `robocopy.exe /B` (backup mode) and `icacls /save` of the IIS website folders | Old server | Copies website files with their permissions into the package |
| `Install-WindowsFeature`, ADSI `WinNT://` user and group creation, `New-SmbShare`, `Import-PfxCertificate`, `appcmd restore backup`, `netsh http add sslcert`, `robocopy.exe /B`, `icacls /restore` | New server, from the Restore tab as administrator | Re-creates what the operator ticked; each item's current state is saved to the rollback folder first |

### Prepare and fix up from outside the machine

**Prepare and fix up** needs nothing installed in the machine being moved.
It records a VMware VM's network settings from vCenter (what VMware Tools
reports, read-only, no sign-in to the VM), and reads or fixes the machine
from outside with PowerShell's own remoting:

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Invoke-GuestRemote.ps1` (signed script, never Bypass, no hidden-window or encoded-command flags) | The computer running the application (Hyper-V host or admin computer) | Sends the guest engine's text to the machine and brings its result back |
| `Invoke-Command -VMName` (PowerShell Direct over the VM bus) | Hyper-V host, into the new VM | After the cutover: reads the VM and puts back its IP settings, removes VMware Tools and hidden adapters, brings disks online, activates Windows. Needs no network |
| `Invoke-Command -ComputerName` over WinRM (TCP 5985, Kerberos), running in `wsmprovhost.exe` | Admin computer to the VMware VM, or to the remote Hyper-V host that then uses PowerShell Direct | Before the cutover: records settings and saves BitLocker recovery keys |
| `Invoke-Command -VMId` (PowerShell Direct), repeated every 15 seconds for up to 15 minutes with a harmless call until Windows answers | Hyper-V host (or the remote node over WinRM), into the VM the cutover just created | The automatic fix-up after a cutover (no-touch cutover): the same fix-up steps, chosen without prompts. `Get-VMNetworkAdapter` on the host reads the new adapters' MAC addresses |
| `msiexec.exe /x <VMware Tools product code> /qn` | Inside the new VM | Uninstalls VMware Tools. When it refuses outside VMware, Tools' own services and drivers are set not to start (registry `Start` 4, values saved first) and hidden VMware devices are removed through SetupAPI |
| `reg.exe export`, `pnputil.exe -f -d oemNN.inf`, `sc.exe delete <name>` | Inside the new VM | Only after the VMware Tools uninstaller refused: each key is exported to the work folder, then VMware's own driver packages (never storage, network or mouse), Tools' services and drivers by exact name, its Windows Installer and uninstall entries, `HKLM\SOFTWARE\VMware, Inc.` and `Program Files\VMware\VMware Tools` are removed. Files still in use are deleted at the next restart (`MoveFileEx`) |
| `dsregcmd.exe /status` | Inside the new VM | Every automatic fix-up, read only: reports whether Windows is joined to Entra ID (Azure AD) and whether its device keys still work after the new virtual TPM. It never leaves or joins Entra ID |
| `shutdown.exe /r /t 60` | Inside the new VM | Only when removing VMware Tools needs a restart, after the fix-up result has been returned |
| Data files only in `%ProgramData%\Server Inventory and Migration Manager\Guest-Migration` and a per-run folder in `%TEMP%` that is removed | Inside the machine | The recording and the undo data for IP changes. BitLocker keys come back to the application's output folder and are deleted from the machine |

No program is copied into the machine, and no service, scheduled task,
WMI process creation, credential delegation or encoded command is used.
VMware guest operations (running programs through VMware Tools) are
deliberately not used, because endpoint protection flags programs started
by `vmtoolsd.exe`. The accounts reach PowerShell only as one JSON line on
standard input and stay in memory until **Forget the account** or exit.

### Fix up without an account (optional)

When nobody has an administrator account of Windows in a new VM, the fix-up
runs from the Hyper-V host instead of over PowerShell Direct. It is started
with **Fix up without an account…**, or by a migration plan whose **If no
guest administrator account is held** option is ticked.

| Behaviour | Where | Why |
| --- | --- | --- |
| `Stop-VM` (no `-TurnOff`), then `Start-VM` | Hyper-V host | Windows in the new VM shuts down through its shutdown integration service and starts again once |
| `Mount-VHD`, `Add-PartitionAccessPath` to a temporary folder, then `Dismount-VHD` | Hyper-V host | Writes the guest engine, the fix-up plan and the recorded settings into `%ProgramData%\Server Inventory and Migration Manager\Guest-Migration\Offline` on the VM's own disk. A disk whose signature clashes with the host's, or a volume locked by BitLocker, is refused |
| One `[Startup]` line in `Windows\System32\GroupPolicy\Machine\Scripts\scripts.ini` and the scripts extension in `gpt.ini` (originals kept first) | The new VM's local Group Policy, written offline | Runs `powershell.exe -ExecutionPolicy RemoteSigned -File Run-OfflineFixup.ps1` once as SYSTEM at the next start, before anyone signs in |
| `HKLM\SOFTWARE\Microsoft\Virtual Machine\Auto\SIMM-OfflineFixup` | Inside the new VM | The result, read by the host through Hyper-V data exchange (`Msvm_KvpExchangeComponent`, read only) |

The startup script puts the local Group Policy files back as they were and
removes the engine and itself. No account or password is read, created or
changed, no hive is loaded, and no service, scheduled task or program is
installed.

### Prepare and fix up a Linux machine, over SSH

Linux VMs are fixed up through SSH from the computer running the
application. Nothing is installed in the machine except the Hyper-V
daemons, and only when the operator ticks them.

| Behaviour | Where | Why |
| --- | --- | --- |
| An SSH connection (TCP 22) from the application, host key pinned by its SHA256 fingerprint | The computer running the application to the Linux machine (the source before the cutover, the new VM after it, or a Linux helper computer with the moved disk attached) | Runs the fix-up |
| `mktemp -d /tmp/simm-fixup.XXXXXXXX`, a shell script written there, `sudo -S -p '' sh <script>`, then the folder removed | Inside the Linux machine | The fix-up itself; the password reaches sudo only on standard input |
| `dracut`, `update-initramfs`, `grub2-mkconfig`, `update-grub`, `grubby`, `blkid`, `udevadm` | Inside the Linux machine | Adds the Hyper-V drivers to every kernel's initramfs and names disks by UUID |
| `dnf`, `yum`, `zypper` or `apt-get` remove `open-vm-tools`; install `hyperv-daemons`, `hyper-v` or `linux-cloud-tools-virtual` | Inside the new VM only (never while it still runs on VMware) | Removes VMware Tools only when nothing else would go with it; installs the Hyper-V daemons when ticked |
| Files written under `/etc/udev/rules.d`, the network configuration (`NetworkManager`, `netplan`, `ifcfg`, `wicked`, `ifupdown`), `/etc/fstab`, `/etc/default/grub`; every original saved first under `/var/lib/simm-fixup` | Inside the Linux machine | Keeps adapter names by MAC address and puts back the recorded IP settings; Undo puts the files back |
| `vgchange -ay`, `mount`, `chroot`, then `umount -R` and `vgchange -an` | The Linux helper computer (offline mode only) | Fixes up a moved disk that does not start |
| `shutdown -r +1` | Inside the new VM | Only when an adapter name or IP setting changed |

No service, timer, cron entry or kernel module is installed, and no
program is left behind.

### Linux replication agent: change tracking

The Linux agent keeps the last round's LVM snapshot (`simmbase_<job>_<n>`)
until the next round has taken its own, and reads that snapshot's
change table (`/dev/mapper/<vg>-simmbase_...-cow`, read only, O_DIRECT)
to read only the chunks written since. It runs `lvcreate -s`, `lvrename`
and `lvremove -f` only on its own snapshots, and removes them when a job
is deleted or cut over and at `--agent-uninstall`.

### Move VMs from one console (remote Hyper-V host or cluster)

When **Move VMs** connects from an admin computer to a Hyper-V host or
failover cluster, nothing is copied to the host as a program, no service is
created and no remote process is started by hand. It uses only the standard
management channels Windows Admin Center and SCVMM use:

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Connect-HyperVTarget.ps1` (signed script, never Bypass, no hidden-window or encoded-command flags) | Admin computer | Reads the host, creates the VM and, for migration plans, makes and removes test VMs on differencing disks, all through PowerShell remoting (Invoke-Command) |
| `Invoke-Command` over WinRM (TCP 5985, Kerberos), running in `wsmprovhost.exe` | Hyper-V host or cluster node | Reads Windows version, Hyper-V default folders, switches, VM names and the cluster's nodes and Cluster Shared Volumes; at cutover runs `New-VM`, `Add-VMHardDiskDrive`, `Add-VMNetworkAdapter` and, when asked, `Add-ClusterVirtualMachineRole` |
| SMB writes of `.vhdx` files and their `.copy.json` records to `\\node\C$\...` (or the drive's `$` share) | Admin computer to node | The copy rounds. Writes only inside the folder chosen for the VM's disks |
| HTTPS to a receiver on the node (44380), only when **Through a receiver on the node** is chosen | Admin computer to node | The operator starts that receiver on the node themselves |

The account typed for the host reaches PowerShell only as one JSON line on
standard input and is kept in memory until **Forget** or exit. If your EDR
watches remote PowerShell, allow `wsmprovhost.exe` running the Hyper-V and
FailoverClusters cmdlets above for the admin computers you migrate from.

### VMware VDDK reads (optional)

Only when an operator chooses a VDDK folder in **Help → Settings…**. VDDK is
not shipped with the application (its license does not allow it); the
operator downloads it from Broadcom.

| Behaviour | Where | Why |
| --- | --- | --- |
| Loads `vixDiskLib.dll` and its dependencies from the chosen folder into the application's own process, after every DLL there passes Windows' Authenticode check with a Broadcom or VMware signer | Computer running the move (Hyper-V host or admin computer) | Reads only the changed blocks of a running VM's snapshot |
| TLS to vCenter or ESXi (443) and NBDSSL to each ESXi host (TCP 902), read only | Same computer to vSphere | The block reads |
| VixDiskLib's own log in `%LOCALAPPDATA%\Server Inventory Configuration Manager\VMware\VDDK\Temp` | Same computer | VDDK writes it; it holds no password |

No driver (vstor2) is installed, no VDDK program is started, and nothing runs
in the VM. If your EDR blocks unknown DLLs, allow the Broadcom-signed VDDK
folder for the application's executable.

### Build Hyper-V hosts

**Build Hyper-V hosts** sets up new Hyper-V nodes and failover clusters from
an admin computer. Like Move VMs from one console, it copies no program to
the nodes, creates no service or scheduled task and starts no remote process
by hand. Every change is previewed and approved first.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Build-HyperVHost.ps1` (signed script, never Bypass, no hidden-window or encoded-command flags) | Admin computer | Reads the nodes and runs each approved step |
| `Invoke-Command` over WinRM (TCP 5985, Kerberos), running in `wsmprovhost.exe` | Each new node | `Install-WindowsFeature` (Hyper-V, Failover Clustering, Multipath I/O), `New-VMSwitch`, `Set-VMSwitchTeam`, `New-NetLbfoTeam` (Windows Server 2012 R2), `Add-VMNetworkAdapter -ManagementOS`, `Set-VMNetworkAdapterVlan`, `New-NetIPAddress`, `Set-NetAdapterAdvancedProperty` (jumbo frames), the iSCSI initiator service, `New-IscsiTargetPortal`, `Connect-IscsiTarget` (one per initiator and portal pair), `Set-InitiatorPort` only when the plan names an initiator name, `Rename-NetAdapter` only for adapters the plan names by MAC address, MPIO claims, `Set-MSDSMGlobalDefaultLoadBalancePolicy` only when the plan chooses a policy, read-only `mpclaim.exe -s -d`, `iscsicli.exe ListPersistentTargets` and `Get-CimInstance -Namespace root\wmi` (saved iSCSI logins), `Initialize-Disk`, `New-Partition` and `Format-Volume` on empty disks only, `Set-VMHost` (live and storage migration, default folders, enhanced session mode policy, NUMA spanning, MAC address range), `Enable-VMMigration`, `powercfg.exe /getactivescheme`, `/list` and `/setactive` (High performance power plan only), and a 3-second TCP connect to each iSCSI portal (port 3260 or the one given) to check it answers |
| `Restart-Computer` from the admin computer | Each new node | Only the approved Restart nodes step, for nodes waiting on a restart after installing roles |
| The same `Invoke-Command` host settings | Hosts already running Hyper-V that the operator ticks | Only the host settings step, set only where a value differs |
| FailoverClusters cmdlets (`Test-Cluster`, `New-Cluster`, `Add-ClusterNode`, `Add-ClusterDisk`, `Add-ClusterSharedVolume`, `Set-ClusterQuorum`, cluster network settings) over RPC with the signed-in account | Admin computer to nodes | The cluster steps run on the admin computer, never in a remote session, so no credential is passed on between computers (no CredSSP) |

The nodes' account and a cloud witness key reach PowerShell only as one JSON
line on standard input and are kept in memory until **Use my Windows
account** or exit. If your EDR watches remote PowerShell, allow
`wsmprovhost.exe` running the cmdlets above on new Hyper-V nodes while they
are being built.

### Build Hyper-V hosts: hands-off first boot (optional)

| Behaviour | Where | Why |
| --- | --- | --- |
| `djoin.exe /provision` (from System32, no window) with the signed-in account, its data file in `%LOCALAPPDATA%\Server Inventory Configuration Manager\HyperV-Build\FirstBoot-Temp` deleted at once | Admin computer | Prepares the new node's computer account for an offline domain join, only when the answer ISO asks to join the domain |
| Writes `SIMM-FirstBoot-<NAME>.iso` (a new file only) | Admin computer, the folder chosen | The answer ISO attached beside the Windows Server ISO |
| HTTPS to the iDRAC or iLO (Redfish, Basic authentication): reads, `VirtualMedia.InsertMedia` (or a PATCH of the slot), one PATCH of the next boot to CD/DVD once, and only when chosen `ComputerSystem.Reset` with `On` or `GracefulRestart` | Admin computer to the server's controller | Attaches the ISOs and starts setup; never ejects media, never forces a reset |
| Windows Setup runs `SetupComplete.cmd`, which runs `powershell.exe -ExecutionPolicy RemoteSigned -File %WINDIR%\Setup\Scripts\FirstBoot.ps1` once as SYSTEM | The new server, at the end of its own setup | Sets the management port's VLAN, address, gateway and DNS, Remote Desktop, WinRM and the iSCSI service; no hidden or encoded flags |

### Switches and storage array (Build Hyper-V hosts, optional)

The connectors start no PowerShell and install nothing anywhere. They run
inside the application's own process on the admin computer.

| Behaviour | Where | Why |
| --- | --- | --- |
| Outbound SSH (TCP 22 or the port typed) from the application's EXE, host key pinned | Admin computer to each switch the operator adds | Read the MAC table, LLDP neighbours and port VLANs with `show` commands only; switch configuration is never changed |
| Outbound HTTPS (TCP 443) from the application's EXE, certificate checked or pinned | Admin computer to the storage array | Read hosts, initiators, host groups, volumes and mappings; after an approved preview, create the new node's host, name its initiator, map volumes and add it to the host group |
| `CredWriteW`, `CredReadW`, `CredDeleteW` (Windows Credential Manager, generic credentials named `Server Inventory and Migration Manager/...`) | Admin computer | The switch and array passwords, for the signed-in Windows user only |

### Domain controller and SQL Server checks (optional, read only)

The optional **SQL and DC checks** in readiness read a server from the
computer running the application. Nothing is installed, copied or changed
on the server, and no service, scheduled task or remote process is created.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Test-RolePreflight.ps1` (signed script, never Bypass, no hidden-window or encoded-command flags) | The computer running the application | Reaches each chosen server and writes the result beside it |
| `Invoke-Command -ComputerName` over WinRM (TCP 5985, Kerberos), running in `wsmprovhost.exe`, or `Invoke-Command -VMName` (PowerShell Direct) for a VM on this Hyper-V host | Each checked server | Reads the registry (Netlogon, NTDS, SQL Server instance names), WMI classes (`Win32_ComputerSystem`, `Win32_OperatingSystem`, `Win32_Service`, `DfsrReplicatedFolderInfo`) and the Directory Service event log; LDAP to itself for the FSMO role owners |
| `dcdiag.exe /s:<itself>` with local tests only, `repadmin.exe /showrepl localhost /csv` and `w32tm.exe /query /source`, started inside that remote session | Domain controllers | Read-only health checks of that domain controller |
| `SELECT` queries over a local SqlClient connection with the signed-in account (`SERVERPROPERTY`, `sys.databases`, `msdb.dbo.backupset`, `sys.availability_groups`) | SQL Servers | Version, edition, clustering, availability groups, recovery models, last backups and TDE |

It never runs `vssadmin`, `wmic` or a shadow copy command (the SQL Server VSS
Writer is read as a service state). The account reaches PowerShell only as
one JSON line on standard input and is kept in memory until **Use my Windows
account** or exit. If your EDR watches remote PowerShell, allow
`wsmprovhost.exe` running these read-only tools on the servers you check.

### Server role detection (automatic, read only)

To show which roles a VM really runs (SQL Server, domain controller, DNS,
DHCP, IIS, file and print sharing, Hyper-V, Exchange, Remote Desktop and
certificate authority), the application reads each running Windows VM of
the servers open in Discovery once a day, two at a time, with the same
signed `Test-RolePreflight.ps1` and `Invoke-Command -ComputerName` over WinRM.
Inside the server it only reads WMI: `Win32_ComputerSystem` (domain role),
`Win32_Service` (role service names and start modes), `Win32_Share`,
`Win32_Printer` and `Win32_TerminalServiceSetting`. Nothing is installed,
copied, started or changed. It uses the account held for the SQL and DC
checks, else the Windows account running the application. Your EDR may see
regular `wsmprovhost.exe` sessions from the computer running the application
to your Windows servers; allow them, or turn the reads off in **Help >
Settings > Find server roles** (then they run only for **Detect roles
again** and the SQL and DC checks).

### Move SQL databases

Nothing is installed or started on either SQL Server.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Invoke-SqlMigration.ps1 -Mode Batches` (signed script, never Bypass, no encoded command), input as one JSON line on standard input | The admin computer running the application | Runs T-SQL batches on the old and new SQL Servers (TCP 1433 or the instance's port) |
| `Invoke-Command -ComputerName <SQL Server's computer>` over WinRM, only when a different Windows account is typed | The SQL Server's own computer | Runs the same T-SQL there as that account, because Windows cannot pass a typed account on through SQL Server otherwise |
| `Invoke-SqlMigration.ps1 -Mode Dns`: `Invoke-Command -ComputerName <DNS server>` running the DnsServer cmdlets on one CNAME and `setspn` for the alias | The DNS server, only when an alias is moved | Points the alias at the new server and back on Roll back |
| `BACKUP DATABASE` / `BACKUP LOG` and `RESTORE` by the SQL Server services to the backup share | Both SQL Servers | The copy itself; files are written by the SQL Server service accounts, not by this application |

### Move a domain controller

Nothing is installed or started on either domain controller, and no DC is
ever copied or cloned.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Invoke-DcMigration.ps1 -Mode ReadOld\|ReadNew\|Step\|Rollback` (signed script, never Bypass, no encoded command), input as one JSON line on standard input | The admin computer running the application | Reads both servers and runs each step |
| `Invoke-Command -ComputerName` over WinRM (TCP 5985, Kerberos), running in `wsmprovhost.exe` | The old DC, the new server, the other DCs and DHCP servers | Runs the in-box AD DS cmdlets (`Install-WindowsFeature AD-Domain-Services`, `Test-`/`Install-ADDSDomainController`, `Move-ADDirectoryServerOperationMasterRole`, `Uninstall-ADDSDomainController`), `Add-Computer` for a workgroup server, DnsServer and DhcpServer cmdlets, `w32tm`, `dcdiag` and `repadmin` with the typed Domain Admin account passed to each cmdlet's own `-Credential` (no CredSSP) |
| `Restart-Computer -Wait -For WinRM` from the admin computer | The new server after joining and promotion, the old server after demotion | Windows needs a restart for each; the admin computer is never restarted |
| WMI `Win32_NetworkAdapterConfiguration.SetDNSServerSearchOrder` or `Set-DnsClientServerAddress`, and `New-NetIPAddress`/`Remove-NetIPAddress`, `ipconfig /registerdns` and a Netlogon restart, inside the WinRM session | The other DCs; both servers when the old address moves | Points DNS clients at the new DC and, if chosen, gives the new DC the old DC's address |
| `Remove-ADObject` on the old DC's NTDS settings and server objects, run on the new DC | Active Directory, only when the old DC is marked dead | Metadata cleanup of a DC that will never start again |


The console window shows a VM's screen inside the application. Nothing is
installed or started in the VM.

| Behaviour | Where | Why |
| --- | --- | --- |
| HTTPS and WebSocket connections to vCenter/ESXi (WebMKS ticket, port 443 of the host), Proxmox VE (`vncwebsocket`, port 8006) and Prism (VNC proxy); a TCP VNC connection to the HyperCore node's console port | The computer running the application | Shows the console of VMware, Proxmox VE, Nutanix AHV and HyperCore VMs |
| A TLS connection to TCP 2179 of the Hyper-V host (the VM console endpoint Virtual Machine Connection uses), signed in through Windows SSPI (Negotiate) as this Windows account or the connected host's account, with empty CredSSP credentials so no password reaches the host | The computer running the application | Shows a Hyper-V VM's screen live at full resolution and sends its keys and mouse |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Connect-HyperVConsole.ps1` (signed script, never Bypass, no encoded command), kept running while the console is open | The computer running the application | Reads the VM's details for the console; when port 2179 cannot be reached it also shows the screen as snapshots and sends keys and mouse through `root\virtualization\v2` (CIM over WinRM, or DCOM) |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Read-ScreenText.ps1 -ImagePath <png>` (signed script, never Bypass, no encoded command), one short run per **Copy out > Read text from the screen** | The computer running the application | Windows' own text recognition (`Windows.Media.Ocr`) reads a cropped picture of the console screen saved under LocalAppData `Console\Text`, deleted when the script ends. Starts nothing else and touches nothing in the VM. |
| VMware Tools' file transfer (`InitiateFileTransferToGuest` / `FromGuest`, HTTPS to the ESXi host), the QEMU guest agent's file-read/file-write through the Proxmox VE API, or PowerShell Direct `Copy-Item` on the Hyper-V host | The VM, through its platform | **Files** in the console window; no program is started in the VM and an existing file is never replaced |
| `mstsc.exe` with an `.rdp` file (Enhanced session, port 2179), `vmconnect.exe`, or a `vmrc://` link handled by VMware Remote Console | The computer running the application | Opens the platform's own console window when the operator chooses it |

### Live Hyper-V utilization (Discovery, Utilization tab)

The Utilization tab of a Hyper-V host, cluster or VM shows live CPU, memory,
network, disk and storage figures. It only reads.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Watch-HyperVPerformance.ps1` (signed script, never Bypass, no encoded command), kept running while the tab is shown and ended two minutes after it is closed, when the application exits, or after 30 minutes | The computer running the application | Reads performance counters, `Win32_OperatingSystem`, `Win32_Volume`, the failover cluster's nodes and the read-only `GetSummaryInformation` method of `root\virtualization\v2` from each node through CIM (WinRM, then DCOM), every 10 seconds. Starts nothing on any host and changes nothing. |

### Migration plans (on a Hyper-V host)

A **Migration plan** runs inside the console on the Hyper-V host and does
the same work as Move VMs, on a schedule, for many VMs. It adds no agent, no
service and no program on the source VMs or hosts.

| Behaviour | Where | Why |
| --- | --- | --- |
| HTTPS to vCenter or ESXi (443): one snapshot named "Server Inventory and Migration Manager replication" per VM per round, created and removed again, plus Range reads of the VMDK files | Hyper-V host to vCenter/ESXi | Copy rounds every interval the operator chose |
| VHDX writes under the plan's copy folder (or the host's virtual hard disk folder) | Hyper-V host | The copied disks |
| `powershell.exe` with `Import-Module Hyper-V`, `New-VHD -Differencing`, `New-VM`, `Remove-VM` of the test VM by its ID | Hyper-V host | Test cutover and End test, only when the operator chooses them |
| `New-VM`, `Add-VMHardDiskDrive`, `Add-VMNetworkAdapter`, optionally `Add-ClusterVirtualMachineRole` | Hyper-V host | Cutover, now or at the time the operator scheduled |
| A vSphere reconfigure of the old VM's network adapters (not connected), with a JSON record saved first | vCenter/ESXi | Only when **After cutover, set the old VMware VM's adapters to not connect** is ticked |

### Read other servers (Discovery, optional)

Discovery's **Other servers** reads other Windows servers with the same inventory collector This server uses. Nothing is installed on them and nothing is left behind.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Invoke-RemoteDiscovery.ps1 -Mode Check\|Read\|Directory` (signed script, never Bypass, no encoded command), the account as one JSON line on standard input | The admin computer running the application | Checks that a server can be read, reads it, or lists the domain's server computers |
| `New-PSSession`/`Invoke-Command` over WinRM (two sessions per read) running the inventory collector's text as a script block, read-only commands only | The server being read | Collects the inventory and makes its package |
| A folder `%ProgramData%\Server Inventory and Migration Manager\Remote-Discovery\<run>` protected to SYSTEM and Administrators, removed at the end of every read, stop or failure | The server being read | Holds the package until it is copied back over the same WinRM connection |
| LDAP query for enabled computer objects whose operating system names a server (read only) | The admin computer, against its own domain | Fills the picker's Active Directory list |

It never copies a program or script file to the server, creates a service or scheduled task, starts a process through WMI, uses an administrative share, CredSSP or encoded commands, or changes TrustedHosts or WinRM settings.

### Read Active Directory and Exchange (Discovery, optional)

Discovery's **Directory and Exchange** reads a domain, an Exchange Server organization or a Microsoft 365 tenant. It only reads; nothing is installed or changed anywhere.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Read-Directory.ps1 -Mode AD\|Exchange` (signed script, never Bypass, no encoded command), an optional account as one JSON line on standard input | The admin computer running the application | Reads the domain or Exchange organization |
| LDAP and global catalog queries (TCP 389 and 3268) through .NET `System.DirectoryServices`, read only | The domain's domain controllers | Domain, forest, domain controllers, replication state, sites, Group Policy objects, OUs, trusts, DNS zones, DHCP authorization, accounts |
| `New-PSSession -ConfigurationName Microsoft.Exchange -ConnectionUri http://<server>/PowerShell/ -Authentication Kerberos`, `Get-*` cmdlets only | The Exchange server named | Servers, databases, mailboxes, connectors, certificates, client addresses, hybrid configuration |
| HTTPS to `login.microsoftonline.com` (sign-in in the default browser, a loopback listener on 127.0.0.1 for its answer) and `graph.microsoft.com` (GET requests only, read scopes) | The admin computer | Exchange Online and Microsoft 365: tenant, domains, licenses, users, groups, mailbox usage |

The Microsoft 365 sign-in is kept in memory only until the application closes; Windows account passwords are kept in memory only, too. Reads never write to the domain, Exchange or the tenant.

Guided fixes (optional, AGENTS rule 176) change only what the operator previewed and approved, one fix at a time:

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Set-Directory.ps1 -Mode Plan\|Apply -Kind AD\|Exchange` (signed script, never Bypass, no encoded command), the account and the approved list as one JSON line on standard input | The admin computer running the application | Previews and makes the approved change |
| LDAP writes (`Put`/`SetInfo`): the forest's Recycle Bin feature, a domain controller's NTDS Settings `options` (global catalog), `userAccountControl` of the ticked stale accounts | The domain's domain controllers | Turn on the Recycle Bin, add a global catalog, turn off or back on stale accounts; nothing is deleted |
| `Mount-Database` in Exchange's own PowerShell session (Kerberos) | The Exchange server named | Mount a dismounted database |

Each change is recorded under the source's folder in `Changes`; Exchange Online is never changed.

### Cutover actions (Migration plans, optional)

Set per plan in New migration's How screen or in Migration plans. Nothing is
installed in the new VM or on the DNS server.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy RemoteSigned -File Update-CutoverDns.ps1 -Mode Read\|Apply` (signed script, never Bypass, no encoded command), input as one JSON line on standard input | The computer running the migration plan | Reads and, once approved, changes DNS records at a cutover |
| `Invoke-Command -ComputerName` over WinRM running the DnsServer module (`Get-`/`Add-DnsServerResourceRecordA`, `Add-DnsServerResourceRecordPtr`, `Remove-DnsServerResourceRecord` for the listed records only) | The Windows DNS server named in the plan | Moves the VM's A record and the PTR records of its old and new address; the old records are saved first so Roll back puts them back |
| `Restart-Service`/`Start-Service` and one `cmd.exe /d /c <command>` inside the PowerShell Direct session the fix-up already uses | The new VM | Restarts the listed services in order and runs the operator's one command after the fix-up |
| The operator's own script: `powershell.exe -ExecutionPolicy RemoteSigned -File <script.ps1>`, `cmd.exe /d /c call <script.cmd>` or `<program.exe>`, with `SIMM_*` environment variables | The computer running the migration plan | Runs before each cutover (a failure stops that cutover) and after each cutover and its fix-up. Sign or exclude these scripts according to your own policy |

### Roll back after a cutover

**Roll back** changes only the two VMs of one cutover, after checking each one's ID and name. It installs nothing, starts no service or task and deletes nothing.

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe` with `Import-Module Hyper-V`: `Get-VM -Id`, `Stop-VM` (guest shutdown; `-TurnOff` only when the operator allowed it), `Set-VM -AutomaticStartAction Nothing`, `Disconnect-VMNetworkAdapter` | Hyper-V host running the new VM (over `Invoke-Command` through `Connect-HyperVTarget.ps1` for a remote node) | Turn the new VM off and keep it off the network before the original starts |
| HTTPS to vCenter or ESXi (443): reconfigure the old VM's adapters back to how a JSON record saved them, then `PowerOnVM_Task` | Hyper-V host or admin computer to vCenter/ESXi | Bring the original back on its own network |
| `powershell.exe -File Move-HyperVVM.ps1 -Mode Start` (signed): `Msvm_ComputerSystem.RequestStateChange(2)` over WMI | Computer running the application, to the source Hyper-V host | Start an original Hyper-V VM |
| HTTPS to the replication agent (`/agent/v1/action` `rollback`); the agent starts the services its cutover stopped through the service manager | Console to the source server | Roll back an agent replication cutover |
| Platform API power off of the new VM (HyperCore, Nutanix AHV, Proxmox VE) | Computer running the application | Turn the new VM off on those platforms |

### Backups and identity (Acronis and RMM)

**Backups and identity** reads only, from the computer running the application. It starts no PowerShell, program, service or task.

| Behaviour | Where | Why |
| --- | --- | --- |
| HTTPS to the Acronis data center or management server (443, or the port typed): token, resources, plans and statuses | Computer running the application | Show which plans cover each migrated VM |
| One HTTPS `POST /api/policy_management/v4/applications` for one plan and one VM, after the operator confirms | Computer running the application | Add the new VM to its old plan |
| `CredWriteW`, `CredReadW`, `CredDeleteW` (advapi32) for one generic credential of the current user | Computer running the application | Keep the Acronis API secret when Keep is ticked |
| Reads one CSV file the operator picked | Computer running the application | RMM device list for the identity map |

### Alerts (e-mail and webhooks, optional)

**Alerts** runs inside the application while it is open. It starts no PowerShell, program, service or task, and installs nothing anywhere.

| Behaviour | Where | Why |
| --- | --- | --- |
| Outbound SMTP (587 STARTTLS, 465 TLS, or the port typed) to the mail server the operator chose | Computer running the application | E-mail alerts |
| Outbound HTTPS (443) to the Teams, Slack or other webhook address the operator pasted, and to `login.microsoftonline.com` or `oauth2.googleapis.com` for a mail sign-in | Computer running the application | Webhook alerts and the Microsoft 365 or Gmail token |
| A listening loopback port (`127.0.0.1`, and `[::1]` for Microsoft) on a random port for at most 5 minutes, plus the default browser opened at the sign-in page | Computer running the application | **Sign in with Microsoft** or **Sign in with Google**, only when the operator chooses it |
| `CryptProtectData` and `CryptUnprotectData` (DPAPI, current user) | Computer running the application | Seal the channel passwords, tokens and webhook addresses in `Settings\alerts.json` |

### Copying running Hyper-V VMs (Move VMs and Migration plans)

| Behaviour | Where | Why |
| --- | --- | --- |
| `powershell.exe -ExecutionPolicy Bypass -File Move-HyperVVM.ps1` (signed script, process scope), WMI `root\virtualization\v2` with this computer's account, locally or to the source host over DCOM | Computer running the move, against the source Hyper-V host | One checkpoint named "Server Inventory and Migration Manager copy" per round. On Windows Server 2016 and later it is a recovery checkpoint (the kind backup software takes) that is kept as a change tracking reference point after a successful copy (`ConvertToReferencePoint`), replacing the previous one this application kept; otherwise it is removed again |
| `Msvm_ImageManagementService.GetVirtualDiskChanges` (read only) | Source Hyper-V host | Lists the blocks written since the last copy (Hyper-V resilient change tracking), so only those are read |
| Reads of the source VM's virtual hard disks through the host's administrative shares | Computer running the move | The copy itself. The guest is shut down only at cutover, through its shutdown integration service, and the last reference point is removed after the cutover |

## Kerberos only, no shells in remote reads

The application reaches every other server by its DNS name, so Windows signs in with Kerberos. An IP address is turned into the server's DNS name (only when that name points back to the same address); automatic role detection and the check before a cutover never fall back to an address, and on a domain-joined computer Other servers and the SQL Server and DC check refuse an address. SentinelOne reports NTLM network sign-ins as "Lateral movement: Pass-The-Hash". The collector that Other servers runs inside a server no longer starts `winrm.cmd` (cmd.exe and cscript.exe) and no longer compiles a helper DLL in the user's temp folder.

Backup products that sign in to guests with a stored account (for example Acronis application-aware backup of Hyper-V or VMware VMs, which pushes a helper into the guest's temp folder and runs it through WMI with cmd.exe and cscript.exe) raise the same alerts from the Hyper-V host; they are not this application.

## Exclusions

Use the narrowest form your product allows. Prefer the signer (certificate)
where supported, because it survives upgrades. Otherwise use the path and
process, and add the hash of each new release.

Paths:

- Agent executable: `C:\Program Files\Server Inventory and Migration Manager Agent\SIMM-Agent.exe`
- Agent data (job records, logs, change tracking): `C:\ProgramData\Server Inventory and Migration Manager Agent\`
- Agent service name: `SIMMReplicationAgent`
- Console executable: wherever `Server-Inventory-Configuration-Manager.exe` is kept on the admin computer
- Console data: `%LOCALAPPDATA%\Server Inventory Configuration Manager\`
- Receiver folder on a Hyper-V host: the folder chosen in **Disk copy**

Signer: the subject shown by `Get-AuthenticodeSignature` for the release EXE
(the Azure Artifact Signing certificate).

### SentinelOne

1. Threats: open the detection, choose **Mark as threat: False positive**, then
   restore `SIMM-Agent.exe` from quarantine (or reinstall the agent).
2. Sentinels, Exclusions, New exclusion:
   - Type **Path**, `C:\Program Files\Server Inventory and Migration Manager Agent\SIMM-Agent.exe`,
     mode **Interoperability - Extended** (covers the process and its child
     processes). Apply to the server group being migrated.
   - Type **Path**, folder `C:\ProgramData\Server Inventory and Migration Manager Agent\`,
     **Suppress alerts** (or Interoperability).
   - If your policy uses certificate exclusions: type **Certificate**, the
     signer above.
3. On the console computer, add the console EXE the same way if push install
   itself is blocked.
4. Start the agent: `Start-Service SIMMReplicationAgent`. The job resumes where
   it stopped.

### Microsoft Defender for Endpoint / Microsoft Defender Antivirus

- Indicators, Certificates: **Allow** the signer's certificate (exported from
  the EXE's Digital Signatures tab), or Indicators, File hashes: **Allow** the
  release SHA-256.
- Antivirus exclusions (Intune, Group Policy or
  `Add-MpPreference -ExclusionProcess "C:\Program Files\Server Inventory and Migration Manager Agent\SIMM-Agent.exe"`
  and `-ExclusionPath "C:\ProgramData\Server Inventory and Migration Manager Agent"`).
- Attack surface reduction: if "Block process creations originating from
  PSExec and WMI commands" is in Block mode, push install's remote service
  creation may be blocked. Install locally, or add the console EXE as an ASR
  exclusion. "Use advanced protection against ransomware" may also need the
  agent EXE as an exclusion.

### CrowdStrike Falcon

- Endpoint security, Exclusions: a **Machine learning exclusion** for
  `C:\Program Files\Server Inventory and Migration Manager Agent\SIMM-Agent.exe`
  (and the console EXE on the admin computer).
- An **Indicator of attack (IOA) exclusion** for the agent's image file name
  `\Device\HarddiskVolume*\Program Files\Server Inventory and Migration Manager Agent\SIMM-Agent.exe`
  if a behaviour detection names it (for example volume shadow copy or raw
  disk access).
- Or a **Sensor visibility exclusion** for the agent data folder if your
  policy allows.

## Shadow copies left by 3.2.33

The 3.2.33 agent took persistent shadow copies. If it was ended during a round,
old snapshots may remain. They were not recorded, so this application does not
remove them and must not offer a deletion command. Preserve existing shadow
copies and have the backup administrator review their ownership and retention.
Current agents use non-persistent, auto-release VSS backup sets and never call
shadow-copy deletion APIs.

## When the agent stops answering

- The console's Replication tab says **Not answering** with the reason. *Actively
  refused* means nothing listens on port 44390: the service is not running.
- On the server: `Get-Service SIMMReplicationAgent`; Windows' System log
  (Service Control Manager events 7031 and 7034 name a crash); the Application
  log, source *SIMM Replication Agent* (1001 RPO, 1002 failing, 1003 cutover,
  1004 a round cut short because the agent was ended or crashed); and
  `C:\ProgramData\Server Inventory and Migration Manager Agent\Logs\` (one log per
  job, `agent-crash.log` for crashes, `agent-errors.log` for internal errors
  the agent caught).
- From 3.2.34 Windows restarts the service after every failure (1, 2, then
  every 5 minutes) and the agent reports how its previous run ended.
