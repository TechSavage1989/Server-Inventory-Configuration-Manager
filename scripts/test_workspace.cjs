/* Actual application HTML and production CSP, synthetic state only. */
const fs=require('fs'),http=require('http'),assert=require('assert'),crypto=require('crypto');
assert.equal(crypto.createHash('sha256').update(fs.readFileSync('tests/fixtures/index-v3.2.9.html')).digest('hex'),'b7145c6b9d0a83949606d10d3671815ba7e43e5f894bca24df6430c8c1ced609','Published negative-control fixture changed');
const {chromium}=require('playwright');
const out=process.env.SIMM_WORKSPACE_OUT||'build/workspace-validation';fs.mkdirSync(out,{recursive:true});
const report={status:'running',checks:[]};
const policy=fs.readFileSync('src/app/main.go','utf8').match(/applicationPageCSP\s*=\s*"([^"]+)"/)[1];
const args=process.argv.slice(2),executable=args.includes('--executable')?args[args.indexOf('--executable')+1]:null;
// A tiny solid-colour PNG for the fake console stream.
function solidPNG(w,h,rgb){const zlib=require('zlib'),crcTable=[];for(let n=0;n<256;n++){let c=n;for(let k=0;k<8;k++)c=c&1?0xedb88320^(c>>>1):c>>>1;crcTable[n]=c>>>0;}
 const crc=b=>{let c=0xffffffff;for(const x of b)c=crcTable[(c^x)&255]^(c>>>8);return (c^0xffffffff)>>>0;};
 const chunk=(type,data)=>{const len=Buffer.alloc(4);len.writeUInt32BE(data.length);const td=Buffer.concat([Buffer.from(type),data]);const c=Buffer.alloc(4);c.writeUInt32BE(crc(td));return Buffer.concat([len,td,c]);};
 const ihdr=Buffer.alloc(13);ihdr.writeUInt32BE(w,0);ihdr.writeUInt32BE(h,4);ihdr[8]=8;ihdr[9]=2;
 const rows=[];for(let y=0;y<h;y++){rows.push(0);for(let x=0;x<w;x++)rows.push(...rgb);}
 return Buffer.concat([Buffer.from([137,80,78,71,13,10,26,10]),chunk('IHDR',ihdr),chunk('IDAT',zlib.deflateSync(Buffer.from(rows))),chunk('IEND',Buffer.alloc(0))]).toString('base64');}
// Synthetic restore scan: a different source server, one unavailable role, high-impact and domain-wide components and a multi-item registry export.
function serverMoveDiscovery(){return {computer:'WEB01',osCaption:'Microsoft Windows Server 2016 Standard',features:[{name:'Web-Server',displayName:'Web Server (IIS)'},{name:'Web-Asp-Net45',displayName:'ASP.NET 4.6'},{name:'FileAndStorage-Services',displayName:'File and Storage Services'}],
 users:[{name:'svc-shop',fullName:'Shop service',disabled:false}],groups:[{name:'Shop Editors',builtIn:false,members:1},{name:'Administrators',builtIn:true,members:2}],shares:[{name:'Data',path:'D:\\Data'}],
 iis:{installed:true,sites:[{name:'Default Web Site',bindings:['http *:80:']},{name:'Shop',bindings:['https *:443:shop.example.com']}],appPools:2,roots:[{path:'C:\\inetpub\\wwwroot',sizeBytes:52428800,reason:''},{path:'D:\\Sites\\Shop',sizeBytes:1073741824,reason:''}]},
 certificates:[{thumbprint:'AB12CD34',subject:'CN=shop.example.com',friendlyName:'',notAfter:'2027-06-30',exportable:true,usedBy:['IIS site Shop']},{thumbprint:'EF56AA78',subject:'CN=old.example.com',friendlyName:'',notAfter:'2027-01-31',exportable:false,usedBy:[]}],
 dns:{installed:false,forwarders:[],zones:[]},dhcp:{installed:false,authorized:false},warnings:[]};}
function restoreScanFixture(){return {sourceComputer:'FS-OLD-07',currentComputer:'SRV-DEMO-01',collectedAt:'2026-11-01 09:14',sameComputer:false,isAdministrator:true,manifestVerified:true,manifestMessage:'All 14 export files match the package manifest.',components:[
 {id:'DHCP',title:'DHCP Server',description:'Scopes, reservations, options and failover settings.',impact:'high',available:true,blockedReason:'',warnings:['Existing scopes with the same ID are replaced.'],items:[{id:'DHCP-config',title:'DHCP configuration',detail:'',available:true,blockedReason:'',defaultSelected:true}]},
 {id:'NPS',title:'Network Policy Server',description:'RADIUS clients and network policies.',impact:'high',available:false,blockedReason:'The Network Policy Server role is not installed on this server.',warnings:[],items:[{id:'NPS-config',title:'NPS configuration',detail:'',available:false,blockedReason:'The Network Policy Server role is not installed on this server.',defaultSelected:true}]},
 {id:'GPO',title:'Group Policy objects',description:'Backed-up Group Policy objects.',impact:'domain',available:true,blockedReason:'',warnings:['Changes replicate to every domain controller. <b>not markup</b>'],items:[{id:'GPO-all',title:'All backed-up GPOs',detail:'',available:true,blockedReason:'',defaultSelected:true}]},
 {id:'Registry',title:'Registry keys',description:'Exported registry hives for selected services.',impact:'normal',available:true,blockedReason:'',warnings:[],items:[
  {id:'reg-lanman',title:'LanmanServer parameters',detail:'HKLM\\SYSTEM\\CurrentControlSet\\Services\\LanmanServer',available:true,blockedReason:'',defaultSelected:true},
  {id:'reg-spooler',title:'Spooler settings',detail:'HKLM\\SYSTEM\\CurrentControlSet\\Services\\Spooler',available:true,blockedReason:'',defaultSelected:false},
  {id:'reg-wsus',title:'Windows Update policy',detail:'HKLM\\SOFTWARE\\Policies\\Microsoft\\Windows\\WindowsUpdate',available:false,blockedReason:'The export file is missing from the package.',defaultSelected:true}]},
 {id:'Printers',title:'Printers and drivers',description:'Print queues, ports and printer settings.',impact:'normal',available:true,blockedReason:'',warnings:[],items:[{id:'Printers-all',title:'Print queues and ports',detail:'',available:true,blockedReason:'',defaultSelected:true}]}]};}
// Synthetic file migration discovery: fictional old server, one system share, one share on a non-local path.
function migrateDiscoveryFixture(){return {source:'FS-OLD-07',sourceFqdn:'fs-old-07.example.com',currentComputer:'SRV-DEMO-01',sameServer:false,isAdministrator:true,
 shares:[
  {name:'Finance',path:'E:\\Data\\Finance',description:'Finance team',system:false,remotePath:'\\\\FS-OLD-07\\E$\\Data\\Finance',access:[{account:'EXAMPLE\\Finance',type:'Allow',right:'Change'}],warnings:['Permissions name local accounts of the old server, which do not exist here: FS-OLD-07\\Scanner. <b>not markup</b>']},
  {name:'Projects',path:'E:\\Data\\Projects',description:'',system:false,remotePath:'\\\\FS-OLD-07\\E$\\Data\\Projects',access:[],warnings:[]},
  {name:'NETLOGON',path:'C:\\Windows\\SYSVOL\\sysvol\\example.com\\SCRIPTS',description:'Logon server share',system:true,remotePath:'\\\\FS-OLD-07\\C$\\Windows\\SYSVOL\\sysvol\\example.com\\SCRIPTS',access:[],warnings:['System share. It is normally re-created by its role.']}],
 localShares:['ADMIN$','C$'],volumes:[{drive:'C:',freeBytes:900e9,sizeBytes:1000e9},{drive:'D:',freeBytes:400e9,sizeBytes:500e9},{drive:'F:',freeBytes:100e9,sizeBytes:200e9}],warnings:[]};}
function migrateIdle(){return {running:false,action:'',status:'idle',message:'',source:'',discovery:null,plan:[],space:[],prechecked:false,canCopy:false,canCutover:false,dfs:null,alias:null,sourceReadOnly:false,aliasAdded:'',logs:[],workPath:'',cancelRequested:false,startedAtUnixMs:0,endedAtUnixMs:0,account:'',accessDenied:false};}
// Synthetic VMware environment: fictional vCenter, hosts and VMs only.
function vmwareIdle(){return {running:false,action:'',status:'idle',message:'',server:'',account:'',certificate:null,summary:null,inventorySerial:0,outputFolder:'',reportPath:'',runbookPath:'',planCsvPath:'',guestSerial:0,guestMessage:'',guestError:false,guestWorkPath:'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\Guest-Migration',compareSerial:0,compareError:'',sendSerial:0,send:null,sendError:'',hvBuild:{plan:null,revision:'',steps:[],results:{},saved:[],serial:0,here:'ADMIN01'},receiver:{running:false,port:44380,sessions:0,firewall:false,defaultFolder:'D:\\Migration\\VMware-Copies\\Received'},cancelRequested:false,logs:[],startedAtUnixMs:0,endedAtUnixMs:0};}
// Synthetic disk converter state; formats mirror vmDiskFormatNames in vmdisk_image.go.
function convertIdle(){return {running:false,status:'idle',message:'',source:'',target:'',format:'',info:null,progress:{pass:0,chunks:0,done:0,bytesRead:0,bytesWritten:0,changed:0,zero:0},result:null,cancelRequested:false,serial:0,startedAtUnixMs:0,endedAtUnixMs:0,
 formats:[{id:'vhdx',name:'VHDX (dynamic)',extension:'.vhdx',use:'Hyper-V, Scale HyperCore, Nutanix AHV',limit:70368744177664},{id:'vhdx-fixed',name:'VHDX (fixed)',extension:'.vhdx',use:'Hyper-V disks that should never grow, such as busy databases',limit:70368744177664},{id:'qcow2',name:'qcow2',extension:'.qcow2',use:'Proxmox VE, Nutanix AHV, Scale HyperCore, KVM',limit:4611686018427387904},{id:'vmdk',name:'VMDK (monolithic sparse)',extension:'.vmdk',use:'VMware Workstation, vmkfstools -i on ESXi, Nutanix AHV',limit:2190433320960},{id:'vmdk-flat',name:'VMDK (ESXi flat)',extension:'.vmdk',use:'ESXi datastores (descriptor plus -flat.vmdk)',limit:4611686018427387904},{id:'vhd',name:'VHD (dynamic)',extension:'.vhd',use:'Older Hyper-V, Scale HyperCore, Virtual PC',limit:2190433320960},{id:'vhd-fixed',name:'VHD (fixed)',extension:'.vhd',use:'Azure uploads and tools that need a fixed VHD',limit:2190433320960},{id:'vdi',name:'VDI (dynamic)',extension:'.vdi',use:'Oracle VirtualBox',limit:1125899905794048},{id:'vdi-fixed',name:'VDI (fixed)',extension:'.vdi',use:'Oracle VirtualBox, pre-allocated',limit:1125899905794048},{id:'raw',name:'Raw image',extension:'.img',use:'dd, physical disks (V2P), Proxmox, any hypervisor',limit:4611686018427387904}],
 repairTargets:[{id:'hyperv',label:'Hyper-V',driver:'hyperv',virtio:false},{id:'scale',label:'Scale Computing HyperCore',driver:'kvm',virtio:true},{id:'nutanix',label:'Nutanix AHV',driver:'kvm',virtio:true},{id:'proxmox',label:'Proxmox VE (KVM)',driver:'kvm',virtio:true},{id:'vsphere',label:'VMware ESXi',driver:'vmware',virtio:false},{id:'physical',label:'Physical server',driver:'physical',virtio:false}],task:'convert',repairTarget:'',repair:null,log:[],
 send:{platforms:[{id:'vsphere',name:'VMware ESXi or vCenter',detail:'Imported as a new VM through vSphere (stream-optimized VMDK).'},{id:'hyperv',name:'Hyper-V on this computer',detail:'A VHDX in the folder you choose, attached to a new VM.'},{id:'proxmox',name:'Proxmox VE',detail:'Uploaded to a storage with the Import content type, then imported into a new VM.'},{id:'nutanix',name:'Nutanix AHV',detail:'Uploaded as a disk image in Prism Central, then cloned into a new VM.'},{id:'scale',name:'Scale HyperCore',detail:'Uploaded as a virtual disk (HyperCore 9.2 or later), then attached to a new VM.'}],platform:'',server:'',user:'',node:'',connected:false,version:'',hyperVHere:false,stage:'',done:0,total:0}};}
function convertInfoFixture(path,size){return {path,format:'vmdk',formatName:'VMDK',variant:'monolithicSparse',virtualSize:size||107374182400,fileSize:21474836480,dataBytes:21474836480,chain:[path,'D:\\VMs\\APP01\\APP01-base.vmdk'],notes:['Differencing disk: 2 disks in the chain are merged into one','<b>not markup</b>']};}
function vmFixtureVM(name,o){const r=(target,status,findings,generation)=>({target,status,generation,findings});return Object.assign({name,id:'vm-'+name.toLowerCase(),datacenter:'DC-East',cluster:'Prod-Cluster',host:'esx01.example.com',folder:'Servers',template:false,powerState:'poweredOn',guestId:'windows2019srv_64Guest',guestOs:'Microsoft Windows Server 2019 (64-bit)',guestOsRunning:'Microsoft Windows Server 2019 Standard',ipAddress:'192.0.2.10',cpus:4,coresPerSocket:2,memoryMb:16384,hardwareVersion:'vmx-15',firmware:'efi',secureBoot:true,toolsStatus:'toolsOk',toolsRunning:true,provisionedBytes:128849018880,usedBytes:64424509440,
 disks:[{label:'Hard disk 1',controller:'SCSI 0',bus:0,unit:0,capacityBytes:107374182400,datastore:'DS-SSD-01',provisioning:'thin',mode:'persistent',rdm:''}],nics:[{label:'Network adapter 1',adapterType:'VMXNET3',network:'VM-Servers',mac:'00:50:56:00:00:01',connected:true,ipAddresses:['192.0.2.10'],static:true,guestKnown:true}],snapshots:[],
 readiness:[r('hyperv',o.hv||'ready',o.hvFindings||[{severity:'info',code:'tools-remove',message:'Remove VMware Tools after cutover.',action:''}],2),r('scale',o.sc||'review',o.scFindings||[{severity:'warning',code:'virtio-drivers',message:'Install the VirtIO drivers before cutover.',action:'Install the Scale Computing guest tools.'}]),r('nutanix',o.nx||'review',o.nxFindings||[{severity:'warning',code:'virtio-drivers',message:'Install the Nutanix VirtIO drivers before cutover.',action:'Let Nutanix Move install them.'}])]},o.vm||{});}
function vmwareInventoryFixture(){return {schema:1,server:'vc01.example.com',serverType:'vCenter Server',product:'VMware vCenter Server 8.0.2',collectedAt:'2026-11-20T09:30:00Z',datacenters:['DC-East'],clusters:[{name:'Prod-Cluster',datacenter:'DC-East',hosts:3,ha:true,drs:true,cpuCores:96,memoryBytes:1649267441664}],hosts:['esx01','esx02','esx03'].map((n,i)=>({name:n+'.example.com',datacenter:'DC-East',cluster:'Prod-Cluster',vendor:'Example',model:'R760',cpuModel:'Xeon Gold',sockets:2,memoryBytes:549755813888,version:'8.0.2',build:'22380479',connectionState:'connected',license:{name:'vSphere 8 Enterprise Plus',key:'AB12C-*****-*****-*****-MN90P'},details:{serialNumber:'SVC100'+i,biosVersion:'2.19.1',managementIp:'192.0.2.2'+i,overallStatus:'green'}})),licenses:[{name:'vSphere 8 Enterprise Plus',key:'AB12C-*****-*****-*****-MN90P',product:'VMware ESX Server',version:'8.*',used:6,total:8,unit:'cpuPackage',expires:'',assignedTo:['esx01.example.com','esx02.example.com','esx03.example.com']}],datastores:[{name:'DS-SSD-01',datacenter:'DC-East',type:'VMFS',capacityBytes:4398046511104,freeBytes:1649267441664,provisionedBytes:3298534883328,accessible:true,shared:true,vmCount:4,hosts:['esx01.example.com','esx02.example.com','esx03.example.com']},{name:'DS-NL-02',datacenter:'DC-East',type:'NFS',capacityBytes:8796093022208,freeBytes:659706976665,provisionedBytes:8246337208320,accessible:true,shared:true,vmCount:1,hosts:['esx02.example.com','esx03.example.com']}],networks:[{name:'VM-Servers',datacenter:'DC-East',kind:'Distributed',switch:'dvs-prod',vlan:'20',vmCount:3},{name:'VM-DMZ',datacenter:'DC-East',kind:'Distributed',switch:'dvs-prod',vlan:'30',vmCount:1}],warnings:[],vms:[
 vmFixtureVM('APP01',{}),
 vmFixtureVM('SQL01',{hv:'review',hvFindings:[{severity:'warning',code:'snapshots',message:'1 snapshot, the oldest 45 days old.',action:'Delete or consolidate snapshots before cutover.'}],vm:{host:'esx02.example.com',disks:[{label:'Hard disk 1',controller:'SCSI 0',bus:0,unit:0,capacityBytes:107374182400,datastore:'DS-SSD-01',provisioning:'thick',mode:'persistent',rdm:'',file:'[DS-SSD-01] SQL01/SQL01.vmdk'},{label:'Hard disk 2',controller:'SCSI 1',bus:1,unit:0,capacityBytes:1099511627776,datastore:'DS-NL-02',provisioning:'thick',mode:'persistent',rdm:'',file:'[DS-NL-02] SQL01/SQL01_1.vmdk'}],memoryMb:65536,cpus:8,snapshots:[{name:'Before patching <b>not markup</b>',created:'2026-10-06T10:00:00Z',quiesced:false,depth:1}]}}),
 vmFixtureVM('LEGACY03',{hv:'blocked',sc:'blocked',hvFindings:[{severity:'blocker',code:'os-obsolete',message:'Windows Server 2003 is not supported on Hyper-V.',action:'Upgrade or rebuild the server first.'}],scFindings:[{severity:'blocker',code:'os-obsolete',message:'Windows Server 2003 is not supported on HyperCore.',action:'Upgrade or rebuild the server first.'}],vm:{guestOsRunning:'Microsoft Windows Server 2003 Standard (32-bit)',firmware:'bios',secureBoot:false,cpus:2,memoryMb:4096}}),
 vmFixtureVM('WEB02',{sc:'ready',scFindings:[],vm:{host:'esx03.example.com',guestOsRunning:'Ubuntu Linux (64-bit)',ipAddress:'192.0.2.22',powerState:'poweredOff',nics:[{label:'Network adapter 1',adapterType:'VMXNET3',network:'VM-DMZ',mac:'00:50:56:00:00:22',connected:true,ipAddresses:['192.0.2.22'],static:false,guestKnown:true}]}})]};}
function vmwareSummaryFixture(){return {server:'vc01.example.com',serverType:'vCenter Server',product:'VMware vCenter Server 8.0.2',collectedAt:'2026-11-20 09:30',hosts:3,clusters:1,datastores:2,networks:3,vms:4,templates:0,poweredOn:3,vcpus:18,memoryBytes:103079215104,provisionedBytes:515396075520,usedBytes:257698037760,snapshots:1,staticIpVms:4,
 readiness:[{target:'hyperv',ready:2,review:1,blocked:1},{target:'scale',ready:1,review:2,blocked:1},{target:'nutanix',ready:0,review:4,blocked:0}]};}
function vmwarePlanFixture(){return {schema:1,server:'vc01.example.com',target:'hyperv',networks:[{source:'VM-Servers',sourceVlan:'20',targetName:'',targetVlan:''},{source:'VM-DMZ',sourceVlan:'30',targetName:'',targetVlan:''}],storage:[{source:'DS-SSD-01',target:''}],
 capacity:{nodes:3,coresPerNode:0,memoryGbPerNode:0,usableStorageTb:0,reserveNodes:1,maxVcpuPerCore:4,reservedMemoryGbPerNode:8},vms:vmwareInventoryFixture().vms.map(v=>({id:v.id,name:v.name,wave:0,hold:false,exclude:false,notes:''})),updatedAt:'2026-11-20T09:31:00Z'};}
// Synthetic rolling-conversion report, shaped like analyzeRolling in vmscenario.go.
function vmRollingFixture(plan){const st=(plan.rolling&&plan.rolling.stages)||[],hosts=['esx01.example.com','esx02.example.com','esx03.example.com'],side=(h,status,notes)=>({status,hosts:h,vms:2,memoryBytes:34359738368,capacityBytes:500e9,vcpus:8,cores:64,notes});
 const ds=(plan.storage||[]).find(x=>x.source==='DS-SSD-01')||{};
 return {source:'VMware',status:st.length?'tight':'over',hosts:hosts.map((n,i)=>({name:n,cluster:'Prod-Cluster',cores:32,memoryBytes:549755813888,vms:2,vmMemoryBytes:34359738368,nics:4,managementIp:'192.0.2.2'+(i+1)})),
  storage:[{datastore:'DS-SSD-01',type:'VMFS',capacityBytes:4398046511104,usedBytes:2748779069440,kind:'san',localTo:'',reusable:true,reuse:ds.reuse!==false,advice:'Shared LUN: it can become target storage once it is empty.'}],
  stages:st.map((s,i)=>({number:i+1,host:s.host,wave:s.wave,moveFirst:!!s.moveFirst||!s.host,waveVms:s.wave===1?['APP01']:[],source:side(hosts.filter(h=>h!==s.host),'ok',['Fits: 32 GB of 1 TB memory in use with a host kept free (N+1).']),target:side(s.host?[s.host]:[],i===0?'tight':'ok',[i===0?'Only 1 target host: no host is free for a failure (N+1) at this point.':'Fits.']),localVms:[],steps:['Put the host in maintenance mode so DRS moves its running VMs.','Install Windows Server on '+(s.host||'')+'.'],status:i===0?'tight':'ok',notes:s.notes?[s.notes]:[]})),
  notes:st.length?['Reused LUNs are formatted for the target, so the first target node needs storage that is already empty.']:['No stages yet. Suggest stages drafts one per host; change it as you like.'],unstaged:[]};}
function vmwareSizingFixture(configured){return configured?{vms:3,vcpus:14,memoryBytes:90194313216,provisionedBytes:386547056640,usedBytes:193273528320,usableNodes:2,cores:64,vcpuPerCore:0.2,memoryPercent:18,storagePercent:9,provisionedPercent:18,status:'ok',notes:['The VMs fit with one node kept free.'],configured:true}:
 {vms:3,vcpus:14,memoryBytes:90194313216,provisionedBytes:386547056640,usedBytes:193273528320,usableNodes:0,cores:0,vcpuPerCore:0,memoryPercent:0,storagePercent:0,provisionedPercent:0,status:'unknown',notes:['Describe the new cluster to check that the VMs fit.'],configured:false};}
function vmwareGuestFixture(platform){const adapter=(name,mac,index,addresses,isStatic)=>({Name:name,Description:'Microsoft Hyper-V Network Adapter',MacAddress:mac,InterfaceIndex:index,Status:'Up',Dhcp:!isStatic,Static:isStatic,Addresses:addresses.map(a=>({Address:a,PrefixLength:24,Family:'IPv4',Origin:isStatic?'Manual':'Dhcp'})),Gateways:isStatic?[{NextHop:'192.0.2.1',Metric:0,Family:'IPv4'}]:[],DnsServers:['192.0.2.53']});
 const capture={Schema:1,CapturedAt:'2026-11-20T08:00:00.000Z',Findings:[{Severity:'info',Message:'Recorded static IP settings for 1 adapter(s). <b>not markup</b>'},{Severity:'good',Message:'Hyper-V storage and network drivers are built into this Windows version.'}],
  State:{ComputerName:'SRV-DEMO-01',Adapters:[Object.assign(adapter('Ethernet0','00-50-56-00-00-01',4,['192.0.2.10'],true),{Description:'vmxnet3 Ethernet Adapter'})],RunningAutoServices:['Spooler','VMTools','W3SVC']}};
 return {Schema:1,Capture:capture,RollbackAvailable:false,MissingAutoServices:['W3SVC'],MissingAddresses:['192.0.2.10'],
  TargetChecks:[{Target:'hyperv',Severity:'good',Message:'Hyper-V drivers are built in.'},{Target:'nutanix',Severity:'warning',Message:'VirtIO drivers are not installed.'}],
  Activation:{Known:true,Channel:'MAK',Before:'MAK',Licensed:false,Status:'Notification',Severity:'warning',Message:'Windows uses a MAK key. Activate now activates it again over the internet, which uses one activation from the MAK\'s count. Do not activate a test VM. On a Hyper-V host running Windows Server Datacenter, this VM can use AVMA instead: no count is used and no internet is needed.',CanActivate:true,AvmaKey:'WWVGQ-PNHV9-B89P4-8GGM9-9HPQ4',AvmaEdition:'2025 Standard'},
  Ghosts:[{InstanceId:'PCI\\VEN_15AD&DEV_07B0&SUBSYS_07B015AD\\FF565000B8E7AA0000',Description:'vmxnet3 Ethernet Adapter',Vmware:true},{InstanceId:'USB\\VID_0BDA&PID_8153\\000001',Description:'USB Ethernet',Vmware:false}],
  State:{ComputerName:'SRV-DEMO-01',Domain:'example.com',OperatingSystem:'Microsoft Windows Server 2019 Standard',Firmware:'UEFI',SecureBoot:true,Platform:{Name:platform||'Hyper-V'},VmwareTools:{Installed:true,Version:'12.3.0',ProductCode:'{00000000-0000-0000-0000-000000000000}'},
   Adapters:[adapter('Ethernet','00-15-5D-00-00-01',7,['169.254.0.0'].slice(1),false)],Disks:[{Number:0,FriendlyName:'Virtual Disk',SizeBytes:107374182400,IsOffline:false,IsReadOnly:false,IsBoot:true,IsSystem:true},{Number:1,FriendlyName:'Virtual Disk',SizeBytes:214748364800,IsOffline:true,IsReadOnly:false,OfflineReason:'Policy',IsBoot:false,IsSystem:false}]}};}
function vmwareCompareFixture(){const change=(dataset,label,kind,item,expected,fields)=>({dataset,label,kind,item,fields:fields||[],expected,important:!expected&&dataset==='services'});
 const result={before:{path:'D:\\Packages\\Before',computer:'APP01',collectedAt:'2026-11-19 22:00'},after:{path:'D:\\Packages\\After',computer:'APP01',collectedAt:'2026-11-21 07:30'},sameComputer:true,expectedCount:2,changeCount:4,attentionCount:2,reportPath:'C:\\Reports\\Comparison_APP01\\Before-After-Comparison.html',
  attention:[change('services','Services','changed','W3SVC (World Wide Web Publishing Service)',false,[{name:'State',before:'Running',after:'Stopped'}]),change('addresses','IP addresses','removed','192.0.2.11 <b>not markup</b>',false)]};
 const datasets=[{key:'services',label:'Services',available:true,note:'',beforeCount:180,afterCount:176,added:0,removed:3,changed:1,expected:3,changes:[result.attention[0],change('services','Services','removed','VMTools (VMware Tools)',true)],more:0},
  {key:'addresses',label:'IP addresses',available:true,note:'',beforeCount:2,afterCount:1,added:0,removed:1,changed:0,expected:0,changes:[result.attention[1]],more:0},
  {key:'printers',label:'Printers',available:false,note:'Not collected in both packages.',beforeCount:0,afterCount:0,added:0,removed:0,changed:0,expected:0,changes:[],more:0}];
 return {result,datasets};}
const hvBuildFixture={"plan":{"schema":1,"name":"Prod","source":"vcenter.example.com","sourceCluster":"Prod","nodes":[{"name":"HV1.example.com","esxi":"esx01.example.com","switches":{"SET-vSwitch0":["SLOT 1 Port 1","SLOT 1 Port 2"],"SET-vSwitch1":["SLOT 2 Port 1","SLOT 2 Port 2"]},"hostIps":{"Cluster":"10.0.31.21/24","LiveMigration":"10.0.30.21/24"},"storage":[{"adapter":"SLOT 3 Port 1","ip":"10.0.40.21/24"},{"adapter":"SLOT 3 Port 2","ip":"10.0.41.21/24"}]},{"name":"HV2.example.com","esxi":"esx02.example.com","switches":{"SET-vSwitch0":["SLOT 1 Port 1","SLOT 1 Port 2"],"SET-vSwitch1":["SLOT 2 Port 1","SLOT 2 Port 2"]},"hostIps":{"Cluster":"10.0.31.22/24","LiveMigration":"10.0.30.22/24"},"storage":[{"adapter":"SLOT 3 Port 1","ip":"10.0.40.22/24"},{"adapter":"SLOT 3 Port 2","ip":"10.0.41.22/24"}]}],"switches":[{"name":"SET-vSwitch0","from":["vSwitch0"],"managementOs":true,"managementVlan":"","loadBalancing":"HyperVPort","mtu":1500,"uplinks":2},{"name":"SET-vSwitch1","from":["vSwitch1"],"managementOs":false,"managementVlan":"","loadBalancing":"HyperVPort","mtu":9000,"uplinks":2}],"hostNics":[{"name":"LiveMigration","switch":"SET-vSwitch1","vlan":"30","role":"livemigration","from":"vMotion"},{"name":"Cluster","switch":"SET-vSwitch0","vlan":"","role":"cluster","from":""}],"networks":[{"portgroup":"VM Network","sourceVlan":"0","switch":"SET-vSwitch0","vlan":"","vms":4},{"portgroup":"Servers-20","sourceVlan":"20","switch":"SET-vSwitch0","vlan":"20","vms":9}],"storage":{"kind":"iscsi","mpio":true,"portals":["10.0.40.5:3260","10.0.41.5:3260"],"targetFilter":"","jumbo":true,"arrays":null,"disks":[{"uniqueId":"60002AC0000000000000000000012345","label":"CSV-SAN-01","fileSystem":"ReFS","use":"csv","sizeBytes":0,"datastore":"SAN-01"},{"uniqueId":"60002AC0000000000000000000012346","label":"Witness","fileSystem":"NTFS","use":"witness","sizeBytes":0,"datastore":""}]},"cluster":{"enabled":true,"name":"HVCLU01","addresses":["192.0.2.30"],"witness":"disk","witnessShare":"","cloudAccount":"","storageTests":true},"settings":{"migrationAuth":"Kerberos","maxMigrations":2,"maxStorageMigrations":2,"performance":"Compression","vmPath":"","vhdPath":"C:\\ClusterStorage\\Volume1\\Hyper-V"},"sizing":[{"datastore":"NFS-ISO","type":"NFS","capacityBytes":1099511627776,"usedBytes":0,"suggestedBytes":274877906944,"label":"CSV-NFS-ISO","vms":0,"note":"NFS: Hyper-V keeps VMs on a Cluster Shared Volume or an SMB 3 share instead."},{"datastore":"SAN-01","type":"VMFS","capacityBytes":4398046511104,"usedBytes":3298534883328,"suggestedBytes":4123168604160,"label":"CSV-SAN-01","vms":12,"note":""}],"notes":["Give each node's iSCSI initiator name (shown after Read nodes) access to the LUNs on the array, the same way the ESXi hosts have it.","The VMware cluster uses EVC mode intel-broadwell. Use nodes with the same processor generation, or turn on processor compatibility on VMs that must live migrate between different ones.","DRS balances the VMware cluster; Hyper-V clusters balance VMs with VM load balancing, which Windows Server 2016 and later turn on by default.","ESXi uses DNS servers 192.0.2.10. The Windows nodes must be joined to the domain and use its DNS servers before the cluster is created.","ESXi keeps time from time.example.com. Domain-joined nodes take time from the domain.","The 2 ESXi hosts have 64 cores and 1.0 TB of memory in all. Plan and runbook sizes the new cluster against the VMs."],"updatedAt":"2026-11-26T03:36:09.82061879Z"},"revision":"5ca425eef755be1e0433659c77b14c888c300e62912a2d7c5ec7e3df0bbf7651","steps":[{"id":"localtools","title":"Cluster tools on this computer","detail":"The Failover Cluster Module for Windows PowerShell, which the cluster steps use from here.","where":"here","missing":""},{"id":"roles","title":"Install roles","detail":"Hyper-V and its PowerShell module, Failover Clustering, Multipath I/O.","where":"each","missing":""},{"id":"restart","title":"Restart nodes that need it","detail":"Only nodes that wait for a restart after installing roles; one at a time.","where":"restart","missing":""},{"id":"network","title":"Virtual switches and host adapters","detail":"Switches SET-vSwitch0, SET-vSwitch1; host adapters LiveMigration, Cluster.","where":"each","missing":""},{"id":"storage","title":"Connect storage","detail":"iSCSI: the initiator service, the portals 10.0.40.5:3260, 10.0.41.5:3260 and persistent sessions with multipath.","where":"each","missing":""},{"id":"disks","title":"Prepare disks","detail":"Initialize and format 2 empty disk(s) on the first node. Disks that hold partitions are never changed.","where":"first","missing":""},{"id":"validate","title":"Validate the cluster","detail":"Runs Microsoft's cluster validation and saves its report. Changes nothing.","where":"here","missing":""},{"id":"cluster","title":"Create the cluster","detail":"Creates HVCLU01 without storage, or adds missing nodes to it.","where":"here","missing":""},{"id":"csv","title":"Cluster Shared Volumes","detail":"Adds the prepared disks to the cluster and makes them Cluster Shared Volumes.","where":"here","missing":""},{"id":"quorum","title":"Quorum witness","detail":"A disk witness on the shared storage.","where":"here","missing":""},{"id":"clusternetworks","title":"Cluster networks","detail":"Names the cluster networks after the host adapters, sets their roles and keeps live migration on its own network.","where":"here","missing":""},{"id":"hostsettings","title":"Live migration and default folders","detail":"Kerberos authentication, 2 at a time, Compression.","where":"each","missing":""}]};
const hvBuildStepCount=hvBuildFixture.steps.length;
// An existing one-node cluster read through HV-HOST01 and the plan drafted
// to join it: esx02 is rebuilt with Windows, esx03 still waits on ESXi.
const hvBuildExistingRead={kind:'join',names:['HVCLU01'],readFrom:'HV-HOST01.example.com',at:'2026-11-27T10:00:00Z',template:{computer:'HV-HOST01',caption:'Windows Server 2022 Datacenter',build:20348,domain:'example.com',partOfDomain:true,hyperV:true,switches:[{name:'SETswitch',type:'External',embedded:true,adapters:['NIC1','NIC2'],speedsMb:[25000,25000]}],hostNics:[{name:'LM',switch:'SETswitch',vlan:30,ips:['10.0.30.11/24']}],storage:{portals:['10.0.40.5:3260'],mpio:true},warnings:[]},cluster:{name:'HVCLU01',nodes:[{name:'HV-HOST01',state:'Up'}],addresses:['192.0.2.30'],witnessType:'Disk',csvs:[{name:'Cluster Disk 1',freeBytes:1099511627776}],vms:5}};
const hvBuildJoinPlan={schema:1,name:'Join HVCLU01',source:'vcenter.example.com',sourceCluster:'Prod',nodes:[{name:'HV2.example.com',esxi:'esx02.example.com',switches:{},hostIps:{},storage:[]},{name:'',esxi:'esx03.example.com',later:true,switches:{},hostIps:{},storage:[]}],switches:[{name:'SETswitch',from:['vSwitch0'],existing:true,managementOs:true,managementVlan:'',loadBalancing:'HyperVPort',mtu:1500,uplinkSpeedsMb:[25000,25000]}],hostNics:[{name:'LM',switch:'SETswitch',vlan:'30',role:'livemigration'}],networks:[],storage:{kind:'iscsi',mpio:true,portals:['10.0.40.5:3260'],targetFilter:'',jumbo:false,arrays:null,disks:[]},cluster:{enabled:true,join:true,name:'HVCLU01',addresses:[],witness:'disk',witnessShare:'',cloudAccount:'',storageTests:false},settings:{migrationAuth:'Kerberos',maxMigrations:2,maxStorageMigrations:2,performance:'Compression',vmPath:'',vhdPath:''},sizing:[],notes:['HV-HOST01 is already in HVCLU01 and is not changed.'],existing:{kind:'join',name:'HVCLU01',readFrom:'HV-HOST01.example.com',members:[{name:'HV-HOST01',state:'Up'}],witness:'Disk witness',hostIps:{LM:'10.0.30.11/24'},readAt:'2026-11-27T10:00:00Z'}};
const hvBuildNodeFacts={ok:true,facts:{computer:'HV2',caption:'Windows Server 2022 Datacenter',build:20348,productType:3,partOfDomain:true,domain:'example.com',cores:32,memoryBytes:274877906944,virtualization:true,features:{'Hyper-V':'Installed','Failover-Clustering':'Available'},adapters:[{name:'Embedded 1',status:'Up',mac:'00-15-5D-00-00-01',speedBits:1000000000,ips:['192.0.2.52/24'],gateway:true,vlanId:0},{name:'SLOT 1 Port 1',status:'Up',mac:'00-15-5D-00-01-01',speedBits:25000000000,ips:[]},{name:'SLOT 1 Port 2',status:'Up',mac:'00-15-5D-00-01-02',speedBits:25000000000,ips:[]},{name:'SLOT 3 Port 1',status:'Up',mac:'00-15-5D-00-03-01',speedBits:10000000000,ips:['10.0.40.22/24']}],switches:[],hostNics:[],disks:[],initiator:'iqn.1991-05.com.microsoft:hv2.example.com',warnings:[]}};
// The field build of 2026-11-29 with example addresses: two iSCSI subnets,
// two array controllers with a portal in each, and an existing node whose
// MPIO policy and adapter names the joining node copies.
let hvBuildJoinOverride=null;
const hvBuildFieldPortals=['198.51.100.5:3260','198.51.100.6:3260','203.0.113.5:3260','203.0.113.6:3260'];
const hvBuildFieldJoinPlan=Object.assign(JSON.parse(JSON.stringify(hvBuildJoinPlan)),{storage:{kind:'iscsi',mpio:true,loadBalance:'LQD',portals:hvBuildFieldPortals,targetFilter:'',jumbo:false,arrays:null,disks:[]}});
hvBuildFieldJoinPlan.layouts=[{host:'esx02.example.com',managementIp:'192.0.2.52/24',nics:[{device:'vmnic0',mac:'00:15:5d:00:00:01',speedMb:1000,link:true,roles:['none']},{device:'vmnic2',mac:'00:15:5d:00:01:01',speedMb:25000,link:true,switch:'vSwitch0',portgroups:['Management Network','VM Network'],roles:['management','vm']},{device:'vmnic3',mac:'00:15:5d:00:01:02',speedMb:25000,link:true,switch:'vSwitch0',portgroups:['Management Network','VM Network'],roles:['management','vm']}],vmkernel:[{device:'vmk0',portgroup:'Management Network',switch:'vSwitch0',ip:'192.0.2.52/24',role:'management'}],savedAt:'2026-11-27T10:00:00Z',from:'inventory'}];
Object.assign(hvBuildFieldJoinPlan.existing,{loadBalance:'LQD',initiator:'iqn.1991-05.com.microsoft:hv-host01.example.com',adapters:[{name:'NIC1',role:'switch:SETswitch',speedMb:25000},{name:'NIC2',role:'switch:SETswitch',speedMb:25000},{name:'iSCSI-A',role:'iscsi',ip:'198.51.100.11/24'},{name:'iSCSI-B',role:'iscsi',ip:'203.0.113.11/24'}]});
const hvBuildFieldFacts=JSON.parse(JSON.stringify(hvBuildNodeFacts));
hvBuildFieldFacts.facts.adapters=hvBuildFieldFacts.facts.adapters.filter(a=>a.name!=='SLOT 3 Port 1').concat([{name:'SLOT 3 Port 1',status:'Up',mac:'00-15-5D-00-03-01',speedBits:10000000000,ips:['198.51.100.22/24']},{name:'SLOT 3 Port 2',status:'Up',mac:'00-15-5D-00-03-02',speedBits:10000000000,ips:['203.0.113.22/24']}]);
hvBuildFieldFacts.facts.disks=[{number:0,name:'Boot',sizeBytes:480e9,style:'GPT',boot:true,system:true,partitions:4,uniqueId:'BOOT0'},{number:5,name:'EXAMPLE Array',sizeBytes:5368709120,style:'RAW',partitions:0,uniqueId:'600A0B80EXAMPLE05',bus:'iSCSI'}];
async function fixture(browser,old=false){
 let saved=null,started=[],saveCalls=0,rejectStart=false,skipRequests=[],opens=[],vmLogSaves=[],restoreReject=null,restoreScanExtra=null,migrateReject={},vmwareReject={};const receiverPair={allowed:false};
 const serverMoveCalls=[],cxCalls=[];const logs=[],dialogs=[],errors=[],restoreCalls={browse:0,scan:[],start:[],cancel:0,tokens:[]},migrateCalls=[],vmwareCalls=[],convertCalls=[],replCalls=[],planCalls=[],serverCalls=[];const servers={rows:[],summary:{total:0,states:{},scheduled:0,methods:{}},bulk:{running:false,action:'',total:0,results:[]},hyperVHere:true,isAdministrator:true,local:{hyperV:true,computer:'HV01',running:false,folder:'',defaultFolder:'C:\\ClusterStorage\\Volume1\\Hyper-V\\Received',port:44380,addresses:['192.0.2.40']}};const plans={plans:[],inventory:{open:true,server:'vc01.example.com',serverType:'vCenter Server',live:true}};let convertReject={},convertSize=0;const tidy={folders:[],calls:[]};const pickCalls=[],outputRootCalls=[],profileCalls=[],profiles=[];let pickReject='';
 const consoleCalls=[],consoleStreams=[],consoleOpt={needSignIn:'',caps:null};const uiPlace={saved:null,posts:0};const uiCalls=[],vddkCalls=[],channelCalls=[],productionCalls=[],pointCalls=[];let vddk={folder:'',ready:false,loaded:false,message:'Off. Copies of running VMware VMs read whole disks through vSphere\'s export when the datastore refuses them.'};const state={ui:{schema:1,confirmStyle:'typed',timeFormat:'24'},status:'idle',phase:'Ready',running:false,computerName:'SRV-DEMO-01',signedInAccount:'EXAMPLE\\operator',isAdministrator:true,powerShellVersion:'5.1',defaultOutputRoot:'C:\\Reports',update:{status:'current',title:'Up to date',message:'Installed v3.2.10. Latest v3.2.10.',canCheck:true},
  restore:{status:'idle',packages:{lastCollection:'',loadedReport:''},items:[],logs:[]},migrate:migrateIdle(),vmware:vmwareIdle(),convert:convertIdle()};
 const vm={inventory:null,plan:null,sizing:null,guest:null,compare:null};
 const hvperf={view:null,calls:[],account:''};
 const backups={view:null,calls:[],reject:{}};
 const hostArchive={records:[],full:{},calls:[]};
 const alerts={calls:[],plans:[{id:'p1',name:'Contoso wave 1'},{id:'p2',name:'Fabrikam'}],testFail:{},settings:{enabled:false,channels:[],rules:[],repeatMinutes:60,offlineMinutes:5},history:[],oauth:null,secrets:{}};
 const vcperf={view:null,calls:[]};
 const roleCalls=[];
 const rollbackCalls=[];
 const customers={names:[],tags:{plans:{},agents:{},servers:{}}},customerCalls=[];
 const support={polls:0,posts:0,running:false};
 const ncCalls=[];const nc={switchVendors:[{id:'procurve',label:'HPE Aruba ProCurve / ArubaOS-Switch'},{id:'ios',label:'Cisco IOS / IOS-XE'}],arrayVendors:[{id:'me',label:'Dell PowerVault ME4 / ME5',ready:true},{id:'pure',label:'Pure Storage FlashArray',ready:false}],switches:[],arrays:[],log:[]};
 const sqlCalls=[];
 const dcCalls=[];
 const dcFix=dcFixture();
 const sqlFix=sqlFixture();
 const failover={failovers:[],copies:[{name:'APP01-disk0.vhdx',size:107374182400,complete:true,verified:false,round:'a1@2026-11-25T14:19:23Z',job:'a1',recoveryPoint:'2026-11-25T14:19:23Z',updated:'2026-11-25T14:20:00Z',busy:false,generation:2,machine:{name:'APP01',cpus:6,memoryMB:12288,firmware:'uefi',adapters:2}},{name:'APP01-disk1.vhdx',size:536870912000,complete:true,verified:false,round:'a1@2026-11-25T14:19:23Z',job:'a1',recoveryPoint:'2026-11-25T14:19:23Z',updated:'2026-11-25T14:20:00Z',busy:false,generation:1},{name:'SQL01-disk0.vhdx',size:107374182400,complete:false,verified:false,updated:'2026-11-25T14:20:00Z',busy:true,generation:1}]};
 const targetTest={running:false,log:[],error:'',tests:[]};
 const repl={ok:true,pushing:false,pushLog:[],pushResults:null,serial:0,isAdministrator:true,defaultPort:44390,agents:[],summary:{agents:0,unreachable:0,jobs:0,healthy:0,behind:0,failing:0,paused:0,cutOver:0,alerts:0}};
 const html=fs.readFileSync(old?'tests/fixtures/index-v3.2.9.html':'src/app/index.html','utf8').replaceAll('__TOKEN__','workspace-test').replaceAll('__APP_VERSION__','3.2.10').replaceAll('__COLLECTOR_VERSION__','3.2.10');
 const server=http.createServer(async(req,res)=>{
  const url=new URL(req.url,'http://localhost');
  if(url.pathname==='/'){res.writeHead(200,{'Content-Type':'text/html','Content-Security-Policy':policy});res.end(html);return;}
  const send=(code,data)=>{res.writeHead(code,{'Content-Type':'application/json'});res.end(JSON.stringify(data));};
  if(url.pathname==='/api/state'){const since=Number(url.searchParams.get('since')||0);send(200,{...state,collectionPreferences:saved,logs:logs.slice(since).map((text,i)=>({index:since+i,text})),nextLogIndex:logs.length});return;}
  if(url.pathname.startsWith('/api/netconn/')||url.pathname.startsWith('/api/san/')){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};ncCalls.push({path:url.pathname,body:data});
   const p=url.pathname;
   if(p.endsWith('/state')){send(200,{ok:true,state:nc});return;}
   if(p==='/api/netconn/connect'){if(!data.hostKey){send(400,{error:'not trusted yet',trust:'SHA256:q2Fz0kE7cW1example',state:nc});return;}
    nc.switches=[{host:data.host,vendor:data.vendor,user:data.user,label:'HPE Aruba ProCurve / ArubaOS-Switch',saved:true,readAt:new Date().toISOString(),ports:52,macs:118,lldp:6}];nc.log.push('Switch '+data.host+': 52 ports');send(200,{ok:true,state:nc});return;}
   if(p==='/api/san/connect'){if(!data.thumbprint){send(400,{error:'The array\'s certificate is not trusted by this computer.',trust:'46:81:74:FD:18:AE',state:nc});return;}
    nc.arrays=[{host:data.host,vendor:'me',user:data.user,label:'Dell PowerVault ME4 / ME5',saved:true,readAt:new Date().toISOString(),system:'ME5-01',model:'ME5024',hosts:1,groups:1,volumes:2}];send(200,{ok:true,state:nc});return;}
   if(p==='/api/san/apply'){const node=String(data.target||'').split(' on ')[0];
    if(!data.hash){send(200,{ok:true,state:nc,preview:{array:'me5-a.example.com',node,hash:'h1',req:{node},steps:[{kind:'host',text:'Create host '+node,command:'create host initiators iqn.x '+node},{kind:'map',text:'Map volume CSV01 to host '+node+' as LUN 1',command:'map volume access read-write lun 1 ports A0,B0 initiator '+node+'.* CSV01'},{kind:'group',text:'Add host '+node+' to host group HVCL01',command:'add host-group-members hosts '+node+' HVCL01'}]}});return;}
    if(data.confirm!==node){send(400,{error:'Confirm with the node\'s name.',state:nc});return;}
    send(200,{ok:true,state:nc,done:[{},{},{}]});return;}
   if(p.endsWith('/forget')){nc.switches=nc.switches.filter(x=>x.host!==data.host);nc.arrays=nc.arrays.filter(x=>x.host!==data.host);send(200,{ok:true,state:nc});return;}
   send(200,{ok:true,state:nc});return;
  }
  if(url.pathname==='/api/update/channel'){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   let body='';for await(const chunk of req)body+=chunk;const data=JSON.parse(body);channelCalls.push(data);
   const test=data.channel==='test';
   state.update={...state.update,channel:data.channel,stableVersion:'3.2.10',testVersion:test?'3.3.0-test.2':'',available:test,canDownload:test,latestVersion:test?'3.3.0-test.2':'3.2.10',status:test?'available':'current',title:test?'Test build available':'Up to date',message:test?'Installed 3.2.10. Test build 3.3.0-test.2 is available (you chose the Test channel).':'Installed 3.2.10.'};
   send(200,{ok:true,update:state.update});return;
  }
  if(url.pathname==='/api/vddk'){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(req.method==='GET'){send(200,{ok:true,vddk});return;}
   let body='';for await(const chunk of req)body+=chunk;const data=JSON.parse(body);vddkCalls.push(data);
   if(data.folder==='C:\\Bad'){send(400,{ok:false,error:'Not saved: zlib1.dll: its signature is not valid.'});return;}
   vddk=data.folder?{folder:data.folder,ready:true,version:'8.0.3 build 23950268',signer:'Broadcom Inc',loaded:false,message:'VDDK 8.0.3 build 23950268 (signed by Broadcom Inc) is ready. Copies of running VMware VMs read only changed blocks through it.'}:{folder:'',ready:false,loaded:false,message:'Off.'};
   send(200,{ok:true,vddk});return;
  }
  if(url.pathname==='/api/recovery-points'||url.pathname==='/api/target-checkpoints'){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};pointCalls.push({path:url.pathname,method:req.method,body:data});
   if(url.pathname==='/api/recovery-points'){if(data.keep>96){send(400,{ok:false,error:'Keep 0 to 96 earlier recovery points.'});return;}state.recoveryPoints=data;send(200,{ok:true,recoveryPoints:data});return;}
   const c=(state.targetCheckpoints||[]).find(x=>x.id===data.id);if(!c){send(400,{ok:false,error:'That checkpoint is not recorded here.'});return;}
   if(data.action==='restore'&&data.confirm!==c.vm){send(400,{ok:false,error:'Confirm with the VM\'s name, '+c.vm+'.'});return;}
   c.busy=data.action==='restore'?'going back':'removing';send(200,{ok:true,checkpoints:state.targetCheckpoints});return;
  }
  if(url.pathname==='/api/production'){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   let body='';for await(const chunk of req)body+=chunk;const data=JSON.parse(body);productionCalls.push(data);
   if(data.stopPercent>data.reservePercent){send(400,{ok:false,error:'The stop level must not be above the free space kept for production.'});return;}
   state.production=Object.assign({},state.production||{},{settings:data,limit:'set'});send(200,{ok:true,production:state.production});return;
  }
  if(url.pathname==='/api/ui-place'){
   // Remembered places (ui_place.go): off (404, as an older backend) until a check turns it on.
   let body='';for await(const chunk of req)body+=chunk;
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(uiPlace.saved===null){send(404,{});return;}
   if(req.method==='GET'){send(200,{ok:true,place:uiPlace.saved});return;}
   uiPlace.saved=JSON.parse(body);uiPlace.posts++;send(200,{ok:true});return;
  }
  if(url.pathname==='/api/ui-settings'){
   let body='';for await(const chunk of req)body+=chunk;
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   const data=JSON.parse(body);uiCalls.push(data);
   const next=Object.assign({},state.ui,data);
   if(!['none','tick','prompt','typed'].includes(next.confirmStyle)){send(400,{ok:false,error:'Choose how changes are confirmed: none, tick, prompt or typed.'});return;}
   if(!['12','24'].includes(next.timeFormat||'12')){send(400,{ok:false,error:'Choose how times are shown: 12-hour or 24-hour.'});return;}
   if(!['','light','dark'].includes(next.theme||'')){send(400,{ok:false,error:'Choose the appearance: Follow Windows, Light or Dark.'});return;}
   state.ui={schema:1,confirmStyle:next.confirmStyle,timeFormat:next.timeFormat||'12',theme:next.theme||''};send(200,{ok:true,ui:state.ui});return;
  }
  if(url.pathname==='/api/preferences'||url.pathname==='/api/start'){
   let body='';for await(const chunk of req)body+=chunk;
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   const options=JSON.parse(body);
   if(url.pathname==='/api/start'){started.push(options);if(rejectStart){send(400,{error:'The output folder is not writable.'});return;}state.running=true;state.status='running';state.phase='Collecting';}
   else saveCalls++;
   // Like preferences.go: the passphrase is not a saved option and the bundle is never remembered.
   const {bundlePassphrase,bundlePassphraseConfirm,...kept}=options;saved={schema:1,options:{...kept,includeSensitive:false,migrationBundle:false,exportCategories:options.exportCategories.filter(n=>n!=='NPS')}};
   send(200,{ok:true,preferencesSaved:true});return;
  }
  if(url.pathname==='/api/checknow'){let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};vmwareCalls.push({action:'checknow',method:req.method,body:data,token:req.headers['x-app-token']});send(200,{ok:true,asked:true,message:'Asking '+data.name+' now. Its answer shows here in a few seconds.'});return;}
  if(url.pathname.startsWith('/api/servermove/')){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{},action=url.pathname.slice(16);serverMoveCalls.push({action,data});
   if(action==='discover'){state.serverMove={...(state.serverMove||{}),status:'picking',step:'pick',message:'Pick what to move from '+data.old+'.',old:data.old,oldUser:data.oldUser,discoveredAt:'2026-11-28 10:10:00',discovery:serverMoveDiscovery(),logs:[]};send(202,{ok:true});return;}
   if(action==='read'){const target=data.newIsHere?'SRV-DEMO-01':data.new,pkg=(data.newIsHere?'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\Server-Move\\WEB01_TO_SRV-DEMO-01':'C:\\ProgramData\\Server Inventory and Migration Manager\\Server-Move\\WEB01_TO_WEB02')+'\\Package\\WEB01_ServerInventory_20261128_101500';
    state.serverMove={status:'ready',step:'check',message:'Copied. Checking the package on '+target+'.',old:data.old,new:target,newIsHere:!!data.newIsHere,oldUser:data.oldUser,newUser:data.newUser,includeFiles:!!(data.selection&&data.selection.webRoots.length),selection:data.selection,discovery:serverMoveDiscovery(),discoveredAt:'2026-11-28 10:10:00',limitGB:data.limitGB,packagePath:pkg,readAt:'2026-11-28 10:15:00',read:{features:12,localUsers:2,localGroups:1,shares:1,iisSites:2,siteNames:['Default Web Site','Shop'],certificatesInBundle:1,certificatesLeftOut:0,iisPasswords:2,webContentFolders:2,warnings:['Certificate CN=old.example.com is not in the bundle.'],sizeBytes:157286400},sites:['Default Web Site','Shop'],stoppedSites:[],logs:[{index:1,text:'2026-11-28 10:15:00 [INFO] Connected to WEB01.'}]};
    state.restore={...state.restore,status:'ready',live:true,target,packagePath:pkg,scan:{...restoreScanFixture(),packagePath:pkg,sourceComputer:'WEB01',currentComputer:target,sameComputer:false}};send(202,{ok:true});return;}
   if(action==='sites'){if(data.action==='stop'){state.serverMove.stoppedSites=state.serverMove.sites.slice();}else{state.serverMove.stoppedSites=[];}send(202,{ok:true});return;}
   if(action==='forget'){state.serverMove={status:'idle',logs:[]};state.restore={...state.restore,status:'idle',live:false,scan:null,packagePath:''};send(200,{ok:true});return;}
   send(404,{error:'unknown'});return;
  }
  if(url.pathname.startsWith('/api/restore/')){
   let body='';for await(const chunk of req)body+=chunk;restoreCalls.tokens.push(req.headers['x-app-token']);const data=body?JSON.parse(body):{},action=url.pathname.slice(13);
   if(action==='browse'){restoreCalls.browse++;send(200,{selected:true,path:'D:\\Restore\\FS-OLD-07'});return;}
   if(action==='scan'){restoreCalls.scan.push(data);state.restore={...state.restore,status:'ready',packagePath:data.packagePath,scan:{...restoreScanFixture(),...(restoreScanExtra?restoreScanExtra(data):{}),packagePath:data.packagePath}};send(200,{ok:true});return;}
   if(action==='start'){restoreCalls.start.push(data);if(restoreReject){send(400,{error:restoreReject});return;}state.restore={...state.restore,status:'running',message:'Restoring.',startedAtUnixMs:Date.now(),rollbackPath:'',items:[],logs:[]};send(202,{ok:true});return;}
   if(action==='cancel'){restoreCalls.cancel++;state.restore.cancelRequested=true;send(202,{ok:true});return;}
  }
  if(url.pathname.startsWith('/api/migrate/')){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{},action=url.pathname.slice(13);migrateCalls.push({action,body:data,token:req.headers['x-app-token']});
   if(migrateReject[action]){send(400,{error:migrateReject[action]});return;}
   const m=state.migrate;
   if(action==='discover'){Object.assign(m,{running:true,action:'discover',status:'discovering',message:'Connecting to '+data.source+'.',source:data.source,account:data.user||'',target:data.target||'',targetName:data.target?String(data.target).split('.')[0].toUpperCase():'',targetAccount:data.targetUser||''});send(202,{ok:true});return;}
   if(action==='autosync'){m.autoSyncMinutes=data.minutes;m.nextAutoSyncUnixMs=data.minutes?Date.now()+data.minutes*60000:0;send(200,{ok:true});return;}
   if(action==='plan'){m.plan=data.shares.map(s=>({...s,status:'planned',message:'',percent:0,processed:0,expected:0,precheck:null,previouslySynced:false,lastSyncUnixMs:0,createdShare:false,verified:false}));m.prechecked=false;m.canCopy=false;m.canCutover=false;send(200,{ok:true});return;}
   if(action==='precheck'){Object.assign(m,{running:true,action:'precheck',status:'checking'});send(202,{ok:true});return;}
   if(action==='sync'){Object.assign(m,{running:true,action:'sync',status:'copying'});send(202,{ok:true});return;}
   if(action==='cutover'){Object.assign(m,{running:true,action:'cutover',status:'cuttingover'});send(202,{ok:true});return;}
   if(action==='cancel'){m.cancelRequested=true;send(202,{ok:true});return;}
   if(action==='reset'){state.migrate=migrateIdle();send(200,{ok:true});return;}
   if(action==='browse'){send(200,data.parent?{ok:true,selected:true,path:'E:\\'}:{ok:true,selected:true,path:'F:\\Data\\'+data.share+'-New'});return;}
   send(202,{ok:true});return;
  }
  if(url.pathname.startsWith('/api/hvbuild/')){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{},action='hvbuild/'+url.pathname.slice(13);vmwareCalls.push({action,method:req.method,body:data,token:req.headers['x-app-token']});
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(vmwareReject[action]){send(400,{error:vmwareReject[action]});return;}
   const v=state.vmware,hb=v.hvBuild=v.hvBuild||{plan:null,revision:'',steps:[],results:{},saved:[],serial:0,here:'ADMIN01'};
   if(action==='hvbuild/suggest'){send(200,{ok:true,plan:JSON.parse(JSON.stringify(data.existing?(hvBuildJoinOverride||hvBuildJoinPlan):hvBuildFixture.plan))});return;}
   if(action==='hvbuild/readexisting'){Object.assign(v,{running:true,action:'hvbuild',status:'hvbuilding'});send(202,{ok:true});return;}
   if(action==='hvbuild/delete'){const known=(hb.savedPlans||[]).map(x=>x.file);if(!known.includes(data.name)||data.confirm!==data.name){send(400,{error:'Choose the saved plan to delete.'});return;}hb.savedPlans=hb.savedPlans.filter(x=>x.file!==data.name);hb.saved=hb.savedPlans.map(x=>x.file);hb.serial++;send(200,{ok:true});return;}
   if(action==='hvbuild/save'){Object.assign(hb,{plan:data.plan,revision:hvBuildFixture.revision,steps:JSON.parse(JSON.stringify(hvBuildFixture.steps)),saved:[data.plan.name],serial:hb.serial+1});send(200,{ok:true,plan:data.plan});return;}
   if(action==='hvbuild/read'){Object.assign(v,{running:true,action:'hvbuild',status:'hvbuilding'});send(202,{ok:true});return;}
   if(action==='hvbuild/preview'){Object.assign(v,{running:true,action:'hvbuild',status:'hvbuilding'});send(202,{ok:true});return;}
   if(action==='hvbuild/checkall'){Object.assign(v,{running:true,action:'hvbuild',status:'hvbuilding'});send(202,{ok:true});return;}
   if(action==='hvbuild/apply'){if(data.confirm!==hb.plan.name){send(400,{error:'Type the plan\'s name to approve.'});return;}Object.assign(v,{running:true,action:'hvbuild',status:'hvbuilding'});send(202,{ok:true});return;}
   if(action==='hvbuild/layout'){if(!hb.plan||!data.host){send(400,{error:'Choose the ESXi host.'});return;}const plan=JSON.parse(JSON.stringify(hb.plan));plan.layouts=(plan.layouts||[]).filter(l=>l.host!==data.host).concat([{host:data.host,managementIp:'192.0.2.53/24',nics:[{device:'vmnic2',mac:'00:15:5d:00:02:01',speedMb:25000,link:true,switch:'vSwitch0',roles:['management','vm']}],vmkernel:[{device:'vmk0',portgroup:'Management Network',switch:'vSwitch0',ip:'192.0.2.53/24',role:'management'}],savedAt:'2026-11-29T10:00:00Z',from:'inventory'}]);Object.assign(hb,{plan,serial:hb.serial+1});send(200,{ok:true,plan});return;}
   if(action==='hvbuild/networkmap'){send(200,{ok:true,changed:2});return;}
   if(action==='hvbuild/verify'){if(!hb.plan){send(400,{error:'Save the plan first.'});return;}Object.assign(hb,{verifying:true,verifyStep:data.step,serial:hb.serial+1});send(202,{ok:true});return;}
   if(action==='hvbuild/verifyreport'){if(!hb.plan){send(400,{error:'Save the plan first.'});return;}Object.assign(hb,{verifyReport:'C:\\Out\\Verification-'+(data.scope||'Cluster')+'.html',serial:hb.serial+1});send(200,{ok:true,path:hb.verifyReport,note:'Verification of '+(data.scope||'cluster')+'\n- Result: 3 passed, 1 failed\n- Failed on HV2: ARRAY LUN 4 TB, found Seen 2 times'});return;}
   if(action==='hvbuild/watch'){if(!hb.plan){send(400,{error:'Save the plan first.'});return;}hb.checks=hb.checks||{plan:hb.plan.name,runs:{}};if(data.days){const now=Date.now();hb.checks.watch={started:new Date(now).toISOString(),until:new Date(now+data.days*864e5).toISOString(),minutes:data.minutes};hb.watchText='Checking every '+data.minutes+' minutes until later, while this plan is open in the application.';}else{delete hb.checks.watch;hb.watchText='';}hb.serial++;send(200,{ok:true});return;}
   if(action==='hvbuild/testfix'){if(!data.hash){send(200,{preview:{steps:['Map LUN 4 to HV2 on ARRAY'],hash:'h1',req:{node:'HV2'}}});return;}send(200,{ok:true,message:'Applied.'});return;}
   if(action==='hvbuild/verifystop'){Object.assign(hb,{verifying:false,verifyStep:'',serial:hb.serial+1});send(200,{ok:true});return;}
   if(action==='hvbuild/firstboot/preview'){const fb={node:data.node,computerName:'HV1',mac:'00-15-5D-00-01-01',ip:'192.0.2.51/24',gateway:'192.0.2.1',dns:['192.0.2.5'],vlan:'120',timeZone:'Eastern Standard Time',locale:'en-US',imageIndex:4,firmware:'uefi',installDisk:0,eraseDisk:false,joinDomain:true,domain:'corp.example.com',folder:'D:\\SIMM\\HyperV-Build-FirstBoot',suggested:['computerName','mac','ip','gateway','dns','vlan','timeZone','domain','joinDomain','folder'],...(hb.firstBootSaved||{})};send(200,{ok:true,preview:{firstBoot:fb,why:{mac:'Was vmnic0 (vSwitch0), the port that carried management under ESXi (esx01.example.com).',ip:'The management address the host had under ESXi.'},ports:[{device:'vmnic0',mac:'00:15:5d:00:01:01',speedMb:25000,link:true,switch:'vSwitch0',roles:['management','vm']},{device:'vmnic1',mac:'00:15:5d:00:01:02',speedMb:25000,link:true,switch:'vSwitch0',roles:['vm']}],layout:'esx01.example.com',files:[{path:'Autounattend.xml',text:'<unattend>********</unattend>'},{path:'SIMM-FirstBoot/FirstBoot.ps1',text:"$mac = '00-15-5D-00-01-01'"}],changes:['Create the computer account HV1 in corp.example.com with your sign-in (djoin.exe /provision on this computer).','Write the answer ISO SIMM-FirstBoot-HV1.iso in D:\\SIMM\\HyperV-Build-FirstBoot (a new file; an existing file is never replaced).'],blocks:[],notes:['Setup stops at the disk page so you choose where Windows goes.'],hash:'f'.repeat(64)}});return;}
   if(action==='hvbuild/firstboot/build'){if(data.confirm!=='HV1'||!data.adminPassword||data.hash!=='f'.repeat(64)){send(400,{error:'Confirm with the computer name HV1.'});return;}hb.firstBoot=hb.firstBoot||{hashes:{},built:{},bmc:{}};hb.firstBoot.built[data.node.toUpperCase()]='D:\\SIMM\\HyperV-Build-FirstBoot\\SIMM-FirstBoot-HV1.iso';send(200,{ok:true,path:'D:\\SIMM\\HyperV-Build-FirstBoot\\SIMM-FirstBoot-HV1.iso'});return;}
   if(action==='hvbuild/firstboot/isohash'){hb.firstBoot=hb.firstBoot||{hashes:{},built:{},bmc:{}};if(!data.stop){hb.firstBoot.hashes[data.node.toUpperCase()]={node:data.node,path:'\\\\files.example.com\\iso\\WS2025.iso',expected:'a'.repeat(64),actual:'a'.repeat(64),done:5e9,total:5e9,running:false,match:true};}send(200,{ok:true});return;}
   if(action==='hvbuild/bmc/read'){if(!data.thumbprint){send(200,{ok:false,error:'The certificate of 192.0.2.80 is not trusted.',certificate:{thumbprint:'AB:CD'}});return;}send(200,{ok:true,view:{address:'192.0.2.80',model:'Example R760',serial:'SN123',power:'Off',slots:[{id:'CD1'},{id:'CD2'}]},plan:{changes:['Insert the Windows Server ISO into Virtual CD1 (read only).','Insert the answer ISO into Virtual CD2 (read only).','Start once from the virtual CD/DVD at the next start (later starts boot as before).','Power on the server, so it starts Windows Setup.'],met:[],blocks:[],notes:[],hash:'c'.repeat(64)}});return;}
   if(action==='hvbuild/bmc/apply'){if(data.confirm!=='HV1'||data.hash!=='c'.repeat(64)){send(400,{error:'Confirm with the computer name HV1.'});return;}send(200,{ok:true,done:['Insert the Windows Server ISO into Virtual CD1 (read only).']});return;}
   if(action==='hvbuild/bmc/forget'){send(200,{ok:true});return;}
   if(action==='hvbuild/account'){hb.user=data.forget?'':data.user;hb.serial++;send(200,{ok:true});return;}
   send(404,{});return;
  }
  if(url.pathname.startsWith('/api/hvremote/')){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{},action='hvremote/'+url.pathname.slice(14);vmwareCalls.push({action,method:req.method,body:data,token:req.headers['x-app-token']});
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(vmwareReject[action]){send(400,{error:vmwareReject[action]});return;}
   const v=state.vmware;
   if(action==='hvremote/connect'){Object.assign(v,{running:true,action:'hvconnect',status:'hvconnecting'});send(202,{ok:true});return;}
   if(action==='hvremote/forget'){v.hvRemote={connected:false,serial:((v.hvRemote&&v.hvRemote.serial)||0)+1};send(200,{ok:true});return;}
   if(action==='hvremote/move'){Object.assign(v,{running:true,action:'hvmove',status:'moving'});send(202,{ok:true,node:data.node});return;}
  }
  if(url.pathname.startsWith('/api/receivers/')){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{},action='receivers/'+url.pathname.slice(15);vmwareCalls.push({action,method:req.method,body:data,token:req.headers['x-app-token']});
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(action==='receivers/find'){send(200,{ok:true,receivers:data.host==='hv09.example.com'?[]:[{name:'HV01',port:44380,thumbprint:'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e',folder:true,disks:0,freeBytes:4398046511104,version:'3.2.34',pairing:true,fingerprint:'3F9A 6C0E 1B7D 4A25',seen:['192.0.2.40:44380']},{name:'MINWINPC',port:44380,thumbprint:'ab'.repeat(32),folder:false,disks:2,diskBytes:322122547200,pairing:false,fingerprint:'ABAB ABAB ABAB ABAB',seen:['192.0.2.51:44380']}]});return;}
   if(action==='receivers/reach'){send(200,{ok:true,reachable:(data.addresses||[]).filter(a=>a.startsWith('192.0.2.'))});return;}
   if(action==='receivers/pair'){if(!data.id){send(200,{ok:true,id:'0f'.repeat(16),check:'123 456',state:'pending'});return;}send(200,receiverPair.allowed?{ok:true,state:'allowed',code:'K7QMZ-2RT4X-9WBNP-H3VDA'}:{ok:true,state:'pending'});return;}
   send(404,{});return;
  }
  if(url.pathname==='/api/rolecheck'){let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};roleCalls.push({method:req.method,body:data});send(200,{ok:true,message:'SQL Server MSSQLSERVER maximum memory changed.'});return;}
  if(url.pathname==='/api/vcperf'){vcperf.calls.push({method:req.method,server:url.searchParams.get('server')});send(200,Object.assign({ok:true,host:url.searchParams.get('server'),account:'readonly@vsphere.local'},vcperf.view||{status:'starting'}));return;}
  if(url.pathname.startsWith('/api/alerts')){let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};alerts.calls.push({method:req.method,path:url.pathname,body:data});
   const view=()=>({settings:{enabled:alerts.settings.enabled,repeatMinutes:alerts.settings.repeatMinutes,offlineMinutes:alerts.settings.offlineMinutes,rules:alerts.settings.rules,channels:alerts.settings.channels.map(c=>{const sec=alerts.secrets[c.id]||{};const has={};for(const k of ['password','clientSecret','refreshToken','url','headerValue','signingKey']){has[k]=!!sec[k];}let problem='';if(c.kind==='smtp'&&c.auth==='password'&&!sec.password){problem='Type the password or app password.';}if(c.kind==='smtp'&&(c.auth==='microsoft'||c.auth==='google')&&!sec.refreshToken){problem='Sign in with '+(c.auth==='microsoft'?'Microsoft':'Google')+' first.';}if(c.kind!=='smtp'&&!sec.url){problem='Paste the webhook address.';}return Object.assign({},c,{has,problem,held:0,quietNow:false,urlHint:sec.url?sec.url.replace(/^(https?:\/\/[^/]+).*$/,'$1/…'):''});})},events:[{id:'jobfailed',title:'Job or copy failed',desc:'',severity:'error'},{id:'rpo',title:'Copy older than its RPO',desc:'',severity:'warning'},{id:'cutoverdone',title:'Cutover done',desc:'',severity:'success'},{id:'cutoverfailed',title:'Cutover failed',desc:'',severity:'error'},{id:'testready',title:'Test ready',desc:'',severity:'info'},{id:'verifyfailed',title:'Verification failed',desc:'',severity:'error'},{id:'agentoffline',title:'Agent offline',desc:'',severity:'error'},{id:'cleared',title:'Problem cleared',desc:'',severity:'success'}],history:alerts.history,queued:0,oauth:alerts.oauth||undefined});
   const reply=()=>send(200,{ok:true,alerts:view(),plans:alerts.plans,computer:'HV01',redirect:{microsoft:'http://localhost',google:'http://127.0.0.1'}});
   if(req.method==='GET'){reply();return;}
   if(url.pathname==='/api/alerts/save'){if(alerts.saveDelay){await new Promise(r=>setTimeout(r,alerts.saveDelay));}for(const c of data.channels){if(c.kind==='smtp'&&!/^[^@\s]+@[^@\s]+$/.test(c.from||'')){send(400,{ok:false,error:(c.name||'E-mail')+': type the sender\'s e-mail address, for example alerts@example.com.'});return;}}
    for(const c of data.channels){const sec=alerts.secrets[c.id]||{};for(const k of c.clear||[]){delete sec[k];}for(const k in (c.secrets||{})){if(c.secrets[k]){sec[k]=c.secrets[k];}}alerts.secrets[c.id]=sec;}
    alerts.settings={enabled:data.enabled,repeatMinutes:data.repeatMinutes||60,offlineMinutes:data.offlineMinutes||5,rules:data.rules,channels:data.channels.map(c=>{const x=Object.assign({},c);delete x.secrets;delete x.clear;return x;})};reply();return;}
   if(url.pathname==='/api/alerts/test'){const c=alerts.settings.channels.find(x=>x.id===data.channel);if(!c){send(400,{ok:false,error:'Save the channel first.'});return;}const fail=alerts.testFail[c.name];alerts.history.unshift({time:'2026-11-30T12:00:00Z',channel:c.id,name:c.name,subject:'[SIMM] Test message: Alert channel '+c.name,kinds:['test'],count:1,result:fail?'failed':'sent',error:fail||'',test:true});if(fail){send(502,{ok:false,error:'The test was not sent: '+fail});return;}reply();return;}
   if(url.pathname==='/api/alerts/oauth'){alerts.oauth={channel:data.channel,state:'waiting',url:'https://login.example.com/authorize?x=1',started:'2026-11-30T12:00:00Z'};send(200,{ok:true,oauth:alerts.oauth});return;}
   if(url.pathname==='/api/alerts/oauth/cancel'){if(alerts.oauth){alerts.oauth.state='failed';alerts.oauth.message='The sign-in was stopped.';}send(200,{ok:true});return;}
   if(url.pathname==='/api/alerts/history/clear'){alerts.history=[];reply();return;}
   send(404,{});return;
  }
  if(url.pathname==='/api/hostarchive'){if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(req.method==='GET'){const key=url.searchParams.get('key');if(key){const r=hostArchive.full[key];if(!r){send(404,{ok:false,error:'a recorded host was not found; it may have been deleted'});return;}send(200,{ok:true,record:r});return;}send(200,{ok:true,records:hostArchive.records,serial:1});return;}
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};hostArchive.calls.push(data);
   if(data.action==='delete'){const r=hostArchive.records.find(x=>x.key===data.key);if(!r||String(data.confirm).toLowerCase()!==r.name.toLowerCase()){send(400,{ok:false,error:'Confirm deleting the record first.'});return;}hostArchive.records=hostArchive.records.filter(x=>x.key!==data.key);}
   send(200,{ok:true,records:hostArchive.records,serial:2});return;
  }
  if(url.pathname.startsWith('/api/backups')){let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};backups.calls.push({method:req.method,path:url.pathname,body:data});
   if(req.method==='POST'&&backups.reject[url.pathname]){send(400,{ok:false,error:backups.reject[url.pathname]});return;}
   if(url.pathname==='/api/backups/fix'&&!data.hash){const v=backups.view;const row=v&&v.coverage.find(r=>r.vm.key===data.key);const x=row&&row.fixes.find(z=>z.planId===data.planId);if(!x){send(409,{ok:false,error:'That fix is no longer offered.'});return;}send(200,{ok:true,preview:{title:'Add '+x.resourceName+' to '+x.planName,steps:['Apply the Acronis plan '+x.planName+' to the resource '+x.resourceName+'.'],hash:'h-'+data.key,expected:x.resourceName,key:data.key,planId:x.planId,resourceId:x.resourceId}});return;}
   if(url.pathname==='/api/backups/fix'){const v=backups.view;const row=v&&v.coverage.find(r=>r.vm.key===data.key);if(row){row.fixes=[];row.check.status='warn';v.fixNote='Added '+data.confirm+' to Gold servers.';}send(200,{ok:true});return;}
   if(req.method==='POST'){send(200,{ok:true});return;}
   send(200,backups.view||{ok:true,settings:{},signedIn:false,reading:false,counts:{vms:0},coverage:[],identity:[],firstRuns:[],fixing:false});return;}
  if(url.pathname==='/api/hvperf'){let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};hvperf.calls.push({method:req.method,host:url.searchParams.get('host')||data.host,body:data});
   if(req.method==='POST'){hvperf.account=data.user||'';send(200,{ok:true});return;}
   send(200,Object.assign({ok:true,host:url.searchParams.get('host'),account:hvperf.account},hvperf.view||{status:'starting'}));return;}
  if(url.pathname==='/api/linuxfix'){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(req.method==='GET'){send(200,{ok:true,linuxFix:state.vmware.linuxFix||{}});return;}
   vmwareCalls.push({action:'linuxfix',method:'POST',body:data});
   const lx=state.vmware.linuxFix=state.vmware.linuxFix||{accounts:[],runs:[]};
   const key=data.vm?'vm:'+data.vm.toLowerCase():'host:'+String(data.address||'').toLowerCase();
   if(data.action==='forget'){lx.accounts=lx.accounts.filter(x=>x.key!==key);send(200,{ok:true});return;}
   if(!data.hostKey&&!lx.accounts.some(x=>x.key===key)){send(200,{ok:false,error:'The SSH host key is not trusted yet.',hostKey:'SHA256:Zm9vYmFyZXhhbXBsZWtleWZvcnRlc3Rz',changed:false});return;}
   lx.accounts=lx.accounts.filter(x=>x.key!==key).concat([{key,vm:data.vm||'',user:data.user,address:data.address,port:data.port||22}]);
   lx.runs=[{key,vm:data.vm||'',address:data.address,mode:data.mode,modeTitle:data.mode==='check'?'Check':'Fix up',state:'done',message:data.vm+' was checked; nothing was changed.',steps:[{step:'Detect',status:'done',message:'Rocky Linux 9.4 (rhel family) on vmware.'},{step:'Hyper-V drivers',status:'warning',message:'Not in the initramfs of 5.14.0-427: hv_storvsc hv_netvsc.'}],started:'2026-11-30T10:00:00Z',finished:'2026-11-30T10:00:20Z'}].concat(lx.runs.filter(r=>r.key!==key));
   send(202,{ok:true});return;}
  if(url.pathname.startsWith('/api/vmware/')){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{},action=url.pathname.slice(12);vmwareCalls.push({action,method:req.method,body:data,token:req.headers['x-app-token']});
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(vmwareReject[action]){send(400,{error:vmwareReject[action]});return;}
   const v=state.vmware;
   if(action==='inventory'){send(200,vm.inventory?{ok:true,serial:v.inventorySerial,inventory:vm.inventory,plan:vm.plan,sizing:vm.sizing,attention:vm.attention||[]}:{ok:true,inventory:null});return;}
   if(action==='hyperv'){Object.assign(v,{running:true,action:'hyperv',status:'connecting'});send(202,{ok:true});return;}
   if(action==='sources'){send(200,{ok:true,sources:vm.sources||[]});return;}
   if(action==='open-inventory'){const saved=(vm.saved||{})[data.folder];if(!saved){send(400,{ok:false,error:'That saved inventory is no longer in the discovery folders. Choose the source again.'});return;}const cur=(v.connections||[]).find(c=>c.active);vm.others=vm.others||{};if(cur){vm.others[cur.server]={inventory:vm.inventory,plan:vm.plan,conn:cur};}vm.inventory=saved;vm.plan=null;v.inventorySerial++;v.server=saved.server;v.canPrepare=false;v.account='';v.connections=(v.connections||[]).map(c=>Object.assign({},c,{active:false})).concat([{server:saved.server,kind:'vsphere',serverType:saved.serverType,active:true,signedIn:false,vms:saved.vms.length,hosts:saved.hosts.length,collectedAt:saved.collectedAt}]);(vm.sources||[]).forEach(e=>{if(e.server===saved.server){e.open=true;}});send(200,{ok:true,selected:true});return;}
   if(action==='switch'){vm.others=vm.others||{};if(vm.other){vm.others[vm.other.inventory.server]=vm.other;vm.other=null;}const o=vm.others[data.server];if(!o){send(400,{ok:false,error:data.server+' is not open in Discovery.'});return;}const cur=(v.connections||[]).find(c=>c.active);delete vm.others[data.server];if(cur){vm.others[cur.server]={inventory:vm.inventory,plan:vm.plan,conn:cur};}vm.inventory=o.inventory;vm.plan=o.plan;v.inventorySerial++;v.server=o.inventory.server;v.connections=(v.connections||[]).map(c=>Object.assign({},c,{active:c.server===data.server}));send(200,{ok:true,serial:v.inventorySerial});return;}
   if(action==='guest-auto'){const rem=!!(data.remember||(v.guestAuto&&v.guestAuto.rememberOn));v.guestAuto={user:data.user,hasPassword:true,remembered:rem,rememberOn:rem};send(200,{ok:true,user:data.user});return;}
   if(action==='guest-target/vms'){send(200,{ok:true,vms:url.searchParams.get('mode')==='direct'?[{name:'DC02',id:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',state:'Running',cutOver:'2026-11-28T08:45:00Z',via:'Migration plan Wave 1',fix:'failed'},{name:'APP09',state:'Off'}]:[],error:''});return;}
   // Like the server: a successful sign-in becomes the target the next state reports.
   if(action==='guest-target'&&data&&data.mode){v.guestTarget={...(v.guestTarget||{}),mode:data.mode,label:data.vm||data.computer||'',vm:data.vm||'',computer:data.computer||'',host:data.host||'',user:data.user||'',hasPassword:!!(data.password||data.keepPassword)};send(200,{ok:true});return;}
   if(action==='guest-auto/identity'){send(200,{ok:true,notes:["The new VM kept the old VM's BIOS UUID {421C5E6F-0A1B-2C3D-4E5F-607182930010}."]});return;}
   if(action==='guest-auto/forget'){v.guestAuto={user:'',hasPassword:false,rememberOn:!!(v.guestAuto&&v.guestAuto.rememberOn)};send(200,{ok:true});return;}
   if(action==='preflight/run'){const p=v.preflight||{};v.preflight=Object.assign(p,{running:true,user:data.user||p.user||'',hasPassword:!!data.user||!!p.hasPassword,items:(data.items||[]).map(i=>({id:i.id,state:'waiting',summary:''})),message:'Checking.'});send(202,{ok:true});return;}
   if(action==='preflight/forget'){v.preflight=Object.assign(v.preflight||{},{user:'',hasPassword:false});send(200,{ok:true});return;}
   if(action==='guest-auto/run'){(v.fixups||[]).forEach(x=>{if(x.vm===data.vm){x.state='waiting';x.message='Waiting for Windows in '+x.vm+' to start.';x.steps=[];}});send(202,{ok:true});return;}
   if(action==='remember'){const r=vm.remember||(vm.remember={enabled:false,entries:[]});if(req.method==='POST'){if(typeof data.enabled==='boolean'){r.enabled=data.enabled;if(!data.enabled){r.entries=[];}}if(data.forget){r.entries=r.entries.filter(e=>e.server!==data.forget);}}send(200,{ok:true,remember:r});return;}
   if(action==='connect'){Object.assign(v,{running:true,action:'connect',status:'connecting',server:data.server,account:data.user,certificate:null});send(202,{ok:true});return;}
   if(action==='plan'){vm.plan=JSON.parse(JSON.stringify(data.plan));if(data.suggest){vm.plan.vms.forEach((p,i)=>{if(p.manual&&!data.resetManual){return;}p.manual=false;p.hold=i===2;p.wave=i===2?0:(i===3?1:2);p.why=i===2?'Blocked for Hyper-V.':(i===3?'Powered off, so nobody is using it.':'A running server with no special role in its name.');});vm.plan.waves=[{wave:1,title:'Pilot',reason:'Powered-off, test and development VMs go first.'},{wave:2,title:'General servers',reason:'Running servers with no special role in their names.'}];vm.plan.waveSize=data.waveSize||2;}if(vm.plan.scenario==='rolling'){vm.plan.rolling=vm.plan.rolling||{autoCapacity:true,stages:[],sourceCluster:''};if(!vm.plan.rolling.sourceCluster){vm.plan.rolling.sourceCluster='Prod-Cluster';}if(data.suggestStages){vm.plan.rolling.stages=['esx03.example.com','esx01.example.com','esx02.example.com'].map((h,i)=>({host:h,wave:i+1,moveFirst:i===2,notes:''}));}if(vm.plan.rolling.autoCapacity){Object.assign(vm.plan.capacity,{nodes:3,coresPerNode:32,memoryGbPerNode:512,usableStorageTb:4,reserveNodes:1});}}vm.sizing=['azure','aws'].includes(vm.plan.target)?Object.assign(vmwareSizingFixture(false),{status:'quota',notes:['Check the subscription quota covers 14 vCPUs.']}):vmwareSizingFixture(!!vm.plan.capacity.coresPerNode);send(200,{ok:true,plan:vm.plan,sizing:vm.sizing,rolling:vm.plan.scenario==='rolling'?vmRollingFixture(vm.plan):null,saved:true});return;}
   if(action==='export-plan'){v.runbookPath='C:\\Reports\\VMware_vc01\\Migration-Runbook.html';v.planCsvPath='C:\\Reports\\VMware_vc01\\Migration-Plan.csv';v.runbookDocxPath='C:\\Reports\\VMware_vc01\\Migration-Runbook.docx';send(200,{ok:true});return;}
   if(action==='reset'){const cur=(v.connections||[]).find(c=>c.active);if(data&&data.server&&cur&&data.server!==cur.server){vm.others=vm.others||{};if(vm.other){vm.others[vm.other.inventory.server]=vm.other;vm.other=null;}delete vm.others[data.server];v.connections=v.connections.filter(c=>c.server!==data.server);v.inventorySerial++;send(200,{ok:true,serial:v.inventorySerial});return;}
    const rest=(v.connections||[]).filter(c=>!c.active);vm.others=vm.others||{};if(vm.other){vm.others[vm.other.inventory.server]=vm.other;vm.other=null;}const next=rest.length?vm.others[rest[rest.length-1].server]:null;
    state.vmware=Object.assign(vmwareIdle(),{inventorySerial:v.inventorySerial+1,logs:v.logs});vm.inventory=null;vm.plan=null;
    if(next){delete vm.others[next.inventory.server];vm.inventory=next.inventory;vm.plan=next.plan;Object.assign(state.vmware,{status:'connected',server:next.inventory.server,summary:v.summary,connections:rest.map(c=>Object.assign({},c,{active:c.server===next.inventory.server}))});}
    send(200,{ok:true,serial:state.vmware.inventorySerial});return;}
   if(action==='prepare'){Object.assign(v,{running:true,action:'prepare',status:'preparing'});send(202,{ok:true});return;}
   if(action==='move'){Object.assign(v,{running:true,action:'move',status:'moving'});send(202,{ok:true});return;}
   if(action==='target/connect'){v.target=Object.assign(v.target||{},{platform:data.platform,server:data.server,user:data.user,node:data.node||'pve1',connected:true,inventory:{platform:data.platform,version:'Proxmox VE 8.3.0',nodes:[{id:'pve1',name:'pve1',detail:'online'}],storages:[{id:'local-lvm',name:'local-lvm',detail:'lvmthin, images, 1.0 TB free'},{id:'ceph-vm',name:'ceph-vm',detail:'rbd, images, 9.0 TB free'}],networks:[{id:'vmbr0',name:'vmbr0',detail:'bridge'},{id:'vmbr1',name:'vmbr1',detail:'bridge'}]},serial:(v.target&&v.target.serial||0)+1});send(200,{ok:true,inventory:v.target.inventory});return;}
   if(action==='target/media'){Object.assign(v,{running:true,action:'media',status:'media'});send(202,{ok:true});return;}
   if(action==='target/upload'){Object.assign(v,{running:true,action:'upload',status:'uploading'});send(202,{ok:true});return;}
   if(action==='target/create'){Object.assign(v,{running:true,action:'target-create',status:'creating'});send(202,{ok:true});return;}
   if(action==='target/receiver'){v.target.receivers={[data.vmId]:{link:{address:data.address,thumbprint:data.thumbprint},disks:[{name:'disk-0',label:'Disk 0, QEMU HARDDISK',size:107374182400}],mapping:['disk-0']}};v.target.serial++;send(200,{ok:true});return;}
   if(action==='target/move'){Object.assign(v,{running:true,action:'move',status:'moving'});send(202,{ok:true});return;}
   if(action==='receiver/pair'){(v.receiver.pairRequests||[]).splice(0);send(200,{ok:true});return;}
   if(action==='receiver'&&data.action==='close-other'){if(data.pid!==4321){send(409,{ok:false,error:'wrong process'});return;}v.receiverHeld=false;send(200,{ok:true});return;}
   if(action==='receiver'&&data.action==='start'&&v.receiverHeld){send(400,{ok:false,error:'Port 44390 is held by another copy of this application (process 4321, started 03:12) that is still running, perhaps without a window. Close it, then start the receiver.',otherInstance:{pid:4321,port:44390,started:'2026-11-26T08:12:00Z'}});return;}
   if(action==='receiver'&&/^service-/.test(data.action)){if(v.receiver){v.receiver.serviceInstalled=data.action==='service-on';}send(200,{ok:true});return;}
   if(action==='receiver'){if(data.action==='start'){v.receiver={running:true,port:data.port||44380,code:'K7QMZ-2RT4X-9WBNP-H3VDA',thumbprint:'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e',folder:data.folder||'D:\\Migration\\VMware-Copies\\Received',addresses:['192.0.2.40'],sessions:0,firewall:!!data.firewall,fingerprint:'3F9A 6C0E 1B7D 4A25',discoverable:data.discoverable!==false,pairRequests:[],defaultFolder:'D:\\Migration\\VMware-Copies\\Received'};}else{v.receiver={running:false,port:44380,sessions:0,firewall:false,defaultFolder:'D:\\Migration\\VMware-Copies\\Received',message:'Stopped.'};}send(200,{ok:true});return;}
   if(action==='agent/disks'){send(200,{ok:true,computer:'APP01',disks:[{number:0,size:107374182400,system:true,volumes:[{name:'v1',mounts:[],fileSystem:'FAT32',length:104857600},{name:'v2',mounts:['C:\\'],fileSystem:'NTFS',length:106300000000}]},{number:1,size:536870912000,system:false,volumes:[{name:'v3',mounts:['D:\\'],fileSystem:'NTFS',length:536700000000}]}]});return;}
   if(action==='agent/receiverdisks'){send(200,{ok:true,folder:false,disks:[{name:'disk-0',label:'Disk 0, QEMU HARDDISK',size:107374182400,sectorSize:512},{name:'disk-1',label:'Disk 1, QEMU HARDDISK',size:214748364800,sectorSize:512}]});return;}
   if(action==='agent/send'){Object.assign(v,{running:true,action:'send',status:'sending'});send(202,{ok:true});return;}
   if(action==='guest'){send(200,{ok:true,serial:v.guestSerial,result:vm.guest});return;}
   if(action.startsWith('guest/')){Object.assign(v,{running:true,action:'guest-'+action.slice(6)});send(202,{ok:true});return;}
   if(action==='compare/browse'){send(200,{ok:true,selected:true,path:'D:\\Packages\\'+(data.side==='before'?'Before':'After'),computer:'APP01',collectedAt:data.side==='before'?'2026-11-19 22:00':'2026-11-21 07:30'});return;}
   if(action==='compare'&&req.method==='GET'){send(200,Object.assign({ok:true,serial:v.compareSerial},vm.compare||{result:null}));return;}
   if(action==='compare'){Object.assign(v,{running:true,action:'compare'});send(202,{ok:true});return;}
   if(action==='cancel'){v.cancelRequested=true;send(202,{ok:true});return;}
   send(200,{ok:true,selected:false});return;
  }
  if(url.pathname.startsWith('/api/repl/')){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{},action=url.pathname.slice(10);replCalls.push({action,method:req.method,body:data,token:req.headers['x-app-token']});
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(action==='state'){send(200,repl);return;}
   if(action==='local'){send(200,{ok:true,selected:true,path:'C:\\ClusterStorage\\Volume2\\Replicas'});return;}
   if(action==='failover'&&req.method==='GET'){send(200,Object.assign({ok:true,hyperV:true,folder:'D:\\Migration\\VMware-Copies\\Received',receiving:true},failover,url.searchParams.get('switches')==='1'?{switches:[{name:'Isolated test',type:'Private'},{name:'LAN',type:'External'}]}:{}));return;}
   if(action==='failover'&&data.action==='start'){failover.failovers=[{id:'f1',mode:data.request.mode,name:data.request.name,vmId:'6f1d4c3a-0000-4000-8000-000000000001',copies:data.request.copies,recoveryPoint:'2026-11-25T14:19:23Z',started:'2026-11-25T14:30:00Z'}];failover.copies.forEach(c=>{if(data.request.copies.includes(c.name))c.held='test failover '+data.request.name;});send(200,{ok:true});return;}
   if(action==='targettest'&&req.method==='GET'){const t=(state.vmware&&state.vmware.target)||{};send(200,Object.assign({ok:true,connected:!!t.connected,platform:t.platform||'',server:t.server||'',user:t.user||'',node:t.node||''},targetTest));return;}
   if(action==='targettest'&&data.action==='start'){Object.assign(targetTest,{running:true,log:['14:30:00  Pausing APP01 when its current round finishes, so the copy is one whole recovery point.']});send(200,{ok:true});return;}
   if(action==='targettest'&&data.action==='end'){targetTest.tests=[];targetTest.log=['14:40:00  The test APP01-TEST ended: its VM and disks were deleted. The replica was not touched.'];send(200,{ok:true});return;}
   if(action==='failover'&&data.action==='end'){failover.failovers=[];failover.copies.forEach(c=>{delete c.held;});send(200,{ok:true});return;}
   if(action==='push'){send(403,{ok:false,error:'Remote agent installation is disabled. Set up the agent locally on each source server, then pair it with this console.'});return;}
   if(action==='agent'&&data.action==='disks'){send(200,{ok:true,disks:[{id:'0',size:107374182400,system:true,volumes:[{name:'v1',mounts:[],fileSystem:'FAT32',length:104857600},{name:'v2',mounts:['C:\\'],fileSystem:'NTFS',length:106300000000}]},{id:'1',size:536870912000,system:false,volumes:[{name:'v3',mounts:['D:\\','E:\\'],fileSystem:'NTFS',length:536700000000,kind:'spanned'}]}]});return;}
   if(action==='agent'&&data.action==='receiverdisks'){const alt=(data.alternates||[]).find(a=>a.startsWith('198.51.100.'));send(200,{ok:true,from:data.id?'agent':'console',address:alt||data.address,folder:false,disks:[{name:'disk-0',label:'Disk 0, QEMU HARDDISK',size:107374182400},{name:'disk-1',label:'Disk 1, QEMU HARDDISK',size:536870912000}]});return;}
   if(action==='job'&&data.action==='save'){const now=new Date();const job={spec:Object.assign({},data.spec,{id:'a1b2c3d4e5f60718',receiver:{address:data.spec.receiver.address+':44380',thumbprint:data.spec.receiver.thumbprint}}),status:{state:'idle',message:'Up to date as of 14:20:05 UTC. Next round at 14:21 UTC.',rounds:2,recoveryPoint:new Date(now-95000).toISOString(),lastStart:now.toISOString(),nextRun:new Date(+now+60000).toISOString(),lastDurationSeconds:42,lastSent:268435456,totalSent:161061273600,disks:data.spec.disks.map((d,i)=>({source:d.source,target:d.target,size:i?536870912000:107374182400,passes:2,chunks:100,done:100,sent:134217728,verified:false}))},rpoSeconds:95,hasCode:true};repl.agents[0].live.jobs.push(job);repl.summary.jobs++;repl.summary.healthy++;send(200,{ok:true,job});return;}
   if(action==='job'&&data.action==='log'){send(200,{ok:true,lines:['2026-11-25 14:18:00  Round 1 finished in 41 minutes; recovery point 2026-11-25 13:37:00.','2026-11-25 14:20:05  Round 2 finished in 42 seconds; recovery point 2026-11-25 14:19:23.']});return;}
   send(200,{ok:true});return;
  }
  if(url.pathname.startsWith('/api/convert/')){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{},action=url.pathname.slice(13);convertCalls.push({action,body:data,token:req.headers['x-app-token']});
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(convertReject[action]){send(400,{error:convertReject[action]});return;}
   const c=state.convert;
   if(action==='browse'&&data.kind==='drivers'){send(200,{ok:true,selected:true,path:'F:\\'});return;}
   if(action==='browse'&&data.kind==='fixup'){send(200,{ok:true,selected:true,path:'E:\\Hyper-V\\Disks\\APP01.vhdx'});return;}
   if(action==='browse'){send(200,data.kind==='folder'?{ok:true,selected:true,path:'E:\\Hyper-V\\Disks'}:{ok:true,selected:true,path:'D:\\VMs\\APP01\\APP01-000001.vmdk'});return;}
   if(action==='localdisks'){send(200,{ok:true,computer:'SRV-DEMO-01',disks:[{number:0,size:137438953472,system:true,volumes:[{name:'\\\\?\\Volume{1}\\',mounts:['C:\\'],fileSystem:'NTFS',length:136365211648}]},{number:1,size:536870912000,system:false,volumes:[{name:'\\\\?\\Volume{2}\\',mounts:['D:\\'],fileSystem:'NTFS',length:536870912000}]}]});return;}
   if(action==='inspect'&&/^\\\\\.\\PhysicalDrive\d+$/.test(data.path)){send(200,{ok:true,info:{path:data.path,format:'raw',formatName:'Disk 0 of this computer',variant:'SRV-DEMO-01',virtualSize:137438953472,fileSize:137438953472,dataBytes:137438953472,notes:['C: (NTFS, 127 GB): read from a new shadow copy.']},boot:{partitionStyle:'GPT',firmware:'uefi',systemPartition:true,partitions:4,note:''},suggested:'SRV-DEMO-01-PhysicalDrive0.vhdx'});return;}
   if(action==='inspect'){const info=convertInfoFixture(data.path,convertSize);send(200,{ok:true,info,boot:{partitionStyle:'GPT',firmware:'uefi',systemPartition:true,partitions:3,note:''},suggested:'D:\\VMs\\APP01\\APP01-000001'+({vhdx:'.vhdx',qcow2:'.qcow2',raw:'.img',vhd:'.vhd','vhd-fixed':'.vhd','vhdx-fixed':'.vhdx',vdi:'.vdi','vdi-fixed':'.vdi',vmdk:'.vmdk','vmdk-flat':'.vmdk'}[data.format]||'.vhdx')});return;}
   if(action==='start'){Object.assign(c,{running:true,status:'running',source:data.source,target:data.target,format:data.format,message:'Converting APP01-000001.vmdk.',startedAtUnixMs:Date.now(),endedAtUnixMs:0,progress:{pass:1,chunks:200,done:50,bytesRead:209715200,bytesWritten:104857600,changed:0,zero:10}});send(200,{ok:true});return;}
   if(action==='cancel'){c.cancelRequested=true;send(200,{ok:true});return;}
   if(action==='connect'&&data.server==='untrusted.example.com'&&!data.thumbprint){c.send=Object.assign({},c.send,{platform:data.platform,certificate:{thumbprint:'AA:BB:CC',subject:'CN=untrusted'}});send(409,{error:'The certificate of untrusted.example.com is not trusted.',certificate:{thumbprint:'AA:BB:CC'}});return;}
   if(action==='connect'){c.send=Object.assign({},c.send,{platform:data.platform,server:data.server,user:data.user,node:data.node||'pve1',connected:true,certificate:null,version:'Proxmox VE 8.4',inventory:{platform:data.platform,version:'8.4',nodes:[{id:'pve1',name:'pve1'}],networks:[{id:'vmbr0',name:'vmbr0'},{id:'vmbr1',name:'vmbr1',detail:'<b>lab</b>'}],storages:[{id:'local',name:'local',detail:'dir'},{id:'local-lvm',name:'local-lvm',detail:'lvmthin'}]}});send(200,{ok:true,send:c.send});return;}
   if(action==='forget'){c.send=Object.assign({},c.send,{platform:'',server:'',user:'',connected:false,inventory:null});send(200,{ok:true});return;}
   if(action==='send'){Object.assign(c,{running:true,status:'running',task:'send',message:'Sending APP01.vhdx to Proxmox VE as APP01.',serial:c.serial+1});c.send=Object.assign({},c.send,{stage:'Uploading',done:25,total:100});send(200,{ok:true});return;}
   if(action==='repair'){Object.assign(c,{running:true,status:'running',task:'repair',repairTarget:data.target,message:'Fixing up '+data.path.split('\\').pop()+'.',serial:c.serial+1,log:['Opening '+data.path+' for changes.']});send(200,{ok:true});return;}
   send(200,{ok:true});return;
  }
  if(url.pathname.startsWith('/api/console/')){
   const action=url.pathname.slice(13);
   if(action==='stream'){
    if(url.searchParams.get('token')!=='workspace-test'){send(403,{});return;}
    res.writeHead(200,{'Content-Type':'text/event-stream','Cache-Control':'no-store'});
    const ev=(name,data)=>res.write('event: '+name+'\ndata: '+JSON.stringify(data)+'\n\n');
    ev('size',{w:640,h:480});ev('tiles',[{x:0,y:0,png:solidPNG(64,64,[30,200,90])}]);ev('state',consoleStreams.view);
    const entry={id:url.searchParams.get('id'),ev};consoleStreams.push(entry);req.on('close',()=>{const i=consoleStreams.indexOf(entry);if(i>=0)consoleStreams.splice(i,1);});return;
   }
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};consoleCalls.push({action,body:data,token:req.headers['x-app-token']});
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(action==='open'){
    if(consoleOpt.needSignIn){send(400,{ok:false,needSignIn:consoleOpt.needSignIn,error:'Sign in to vCenter or ESXi in Discovery first; the console uses that session.'});return;}
    const caps=consoleOpt.caps||{display:'live',keyboard:true,mouse:true,typeText:true,clipToGuest:true,clipFrom:true,clipFromWhy:'Text the VM copies arrives here when VMware Tools passes it on.',filesTo:true,filesFrom:true,filesHow:'Through VMware Tools, with an account in the VM.',native:['vmrc'],notes:['Nothing is installed in the VM.']};
    consoleStreams.view={id:'cn1',target:data,platform:'VMware',where:'esx01.example.com (WebMKS)',caps,status:'connected',message:'',typing:false};
    send(200,{ok:true,session:consoleStreams.view});return;
   }
   if(action==='file'){send(202,{ok:true});const view=Object.assign({},consoleStreams.view,{file:{direction:data.direction,status:'done',bytes:2048,message:'Copied 2 KB.'}});consoleStreams.view=view;consoleStreams.forEach(e=>e.ev('state',view));return;}
   if(action==='ocr'){const png=Buffer.from(data.png||'','base64');const ok=png.length>24&&png.readUInt32BE(0)===0x89504e47;send(200,ok?{ok:true,text:'Setup log: '+png.readUInt32BE(16)+'x'+png.readUInt32BE(20),language:'en-US'}:{ok:false,error:'The picture of the screen is not a PNG.'});return;}
   if(action==='text'){send(200,data.guest?{ok:true,text:'C:\\> ipconfig\nIPv4 Address. . . : 192.0.2.25'}:{ok:false,error:'Type the path of the text file in the VM.'});return;}
   if(action==='close'){const view=Object.assign({},consoleStreams.view,{status:'closed',message:'The console was closed.'});consoleStreams.forEach(e=>e.ev('state',view));send(200,{ok:true});return;}
   send(200,{ok:true});return;
  }
  if(url.pathname==='/api/servers'){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};serverCalls.push({method:req.method,body:data,token:req.headers['x-app-token']});
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(req.method==='GET'){send(200,Object.assign({ok:true},servers));return;}
   if(data.action==='cutover'&&data.confirm!==String(data.keys.length)){send(400,{ok:false,error:'Type '+data.keys.length+' to confirm.'});return;}
   servers.bulk={running:false,action:data.action,total:data.keys.length,results:data.keys.map(k=>({key:k,name:(servers.rows.find(r=>r.key===k)||{}).name,ok:true,text:'Done.'}))};send(202,{ok:true,count:data.keys.length});return;
  }
  if(url.pathname==='/api/support/bundle'){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   let body='';for await(const chunk of req)body+=chunk;
   if(req.method==='POST'){support.posts++;support.running=true;support.polls=0;send(200,{ok:true,running:true,step:'Starting',done:0,total:0});return;}
   if(!support.running){send(200,{ok:true,running:false,path:support.path||'',files:support.files||0});return;}
   support.polls++;if(support.polls<4){send(200,{ok:true,running:true,step:'Adding Logs/VMs/APP0'+support.polls+'.log',done:support.polls*10,total:40});return;}
   support.running=false;support.path='C:\\Reports\\Support\\SIMM-Support-ADMIN01-20261130-101500.zip';support.files=40;send(200,{ok:true,running:false,path:support.path,files:40});return;
  }
  if(url.pathname==='/api/servers/report'){let body='';for await(const chunk of req)body+=chunk;customerCalls.push({method:'REPORT',body:JSON.parse(body||'{}')});send(200,{ok:true,path:'C:\\Reports\\Status-Reports\\Status-Contoso.html',rows:2});return;}
  if(url.pathname==='/api/customers'){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};customerCalls.push({method:req.method,body:data});
   if(req.method==='POST'){let name=String(data.customer||'').trim();const same=customers.names.find(n=>n.toLowerCase()===name.toLowerCase());if(same){name=same;}
    (data.tags||[]).forEach(t=>{const i=t.indexOf(':'),k=t.slice(0,i),id=t.slice(i+1),m=customers.tags[k==='plan'?'plans':k==='agent'?'agents':'servers'],key=k==='server'?id.toLowerCase():id;if(name){m[key]=name;}else{delete m[key];}});
    const all=new Set();['plans','agents','servers'].forEach(k=>Object.values(customers.tags[k]).forEach(v=>all.add(v)));customers.names=[...all].sort();
    send(200,Object.assign({ok:true,customer:name},customers));return;}
   send(200,Object.assign({ok:true},customers));return;
  }
  if(url.pathname==='/api/profiles'){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};profileCalls.push({method:req.method,body:data});
   if(req.method==='GET'){send(200,{ok:true,profiles});return;}
   if(data.action==='save'){if(!data.profile.name){send(400,{ok:false,error:'Name the defaults.'});return;}const i=profiles.findIndex(p=>p.name.toLowerCase()===data.profile.name.toLowerCase());if(i>=0){profiles.splice(i,1);}profiles.push(data.profile);profiles.sort((x,y)=>x.name.localeCompare(y.name));send(200,{ok:true,profiles});return;}
   if(data.action==='export'){send(200,{ok:true,path:'C:\\Users\\admin\\Documents\\'+data.name+'.simm-template.json',profiles});return;}
   if(data.action==='import'){profiles.push({name:'Branch office',syncMinutes:15,concurrency:1,copyRoot:'E:\\Copies',throttle:{},options:{},networkMap:[]});profiles.sort((x,y)=>x.name.localeCompare(y.name));send(200,{ok:true,imported:'Branch office',path:'branch.simm-template.json',profiles});return;}
   if(data.action==='delete'){const i=profiles.findIndex(p=>p.name===data.name);if(i<0){send(404,{ok:false,error:'Those defaults no longer exist.'});return;}profiles.splice(i,1);send(200,{ok:true,profiles});return;}
   send(400,{ok:false,error:'Unknown action.'});return;
  }
  if(url.pathname==='/api/plans/dryrun'){let body='';for await(const chunk of req)body+=chunk;const data=JSON.parse(body);cxCalls.push({path:'dryrun',body:data});const G=1073741824;
   send(200,{ok:true,dryRun:{vms:data.vmIds.map((id,i)=>({id,name:id.replace('vm-','').toUpperCase(),usedBytes:(i+1)*100*G,changePerDay:3*G,changeMeasured:false,seedSeconds:(i+1)*1100,syncBytes:G/16,syncSeconds:12,cutoverSeconds:900,copyNeed:(i+1)*106*G})),rate:104857600,rateMeasured:false,rateFrom:0,limitMbps:0,concurrency:data.concurrency,seedBytes:300*G,seedSeconds:2200,syncBytesPerDay:6*G,syncMbps:0.6,longestCutover:900,copyFolder:data.copyRoot,copyNeed:320*G,copyFree:1024*G,copyOk:true,datastores:[{name:'DS-SSD-01',free:900*G,growth:30*G,reserve:100*G,ok:true}],assumptions:['No earlier copies to measure: 100 MB/s per copy assumed.'],warnings:[]}});return;}
  if(url.pathname==='/api/cutover'){let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};cxCalls.push({path:'cutover',body:data});
   if(data.action==='preview'){send(200,{ok:true,previews:data.vms.map(v=>({key:v.vmId,vm:v.name,fqdn:v.name.toLowerCase()+'.example.com',old:'10.0.20.15',new:v.address.split('/')[0],hash:'h-'+v.vmId,changes:[{op:'add',type:'A',zone:'example.com',name:v.name.toLowerCase(),data:v.address.split('/')[0]},{op:'remove',type:'A',zone:'example.com',name:v.name.toLowerCase(),data:'10.0.20.15'}],notes:[]}))});return;}
   if(data.action==='previewVM'){send(200,{ok:true,preview:{key:'vm-app01',vm:data.vm,hash:'h-now',changes:[{op:'add',type:'A',zone:'example.com',name:'app01',data:'10.0.30.15'}]}});return;}
   if(data.action==='applyDNS'){if(data.confirm!==data.vm||data.hash!=='h-now'){send(400,{ok:false,error:'Confirm the DNS changes.'});return;}send(200,{ok:true});return;}
   send(200,{ok:true});return;}
  if(url.pathname==='/api/plans'){
   let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};planCalls.push({method:req.method,body:data,token:req.headers['x-app-token']});
   if(req.method==='GET'){send(200,Object.assign({ok:true,sweeping:false,blocked:'',hyperVHere:true,testing:false,waves:{},switches:[{name:'Isolated',type:'Private'}]},plans));return;}
   if(data.action==='placement'&&plans.placement){send(200,{ok:true,placement:plans.placement});return;}
   if(data.action==='sync'){send(200,{ok:true,sync:plans.syncAnswer||{queued:(data.vmIds&&data.vmIds.length)||1}});return;}
   if(data.action==='create'){plans.plans.push({id:'p1',name:data.name,server:'vc01.example.com',paused:false,settings:data.settings,throttle:'no limit',summary:{total:data.vmIds.length,waiting:data.vmIds.length,copying:0,ready:0,testing:0,scheduled:0,done:0,failed:0},vms:data.vmIds.map(id=>({id,name:id.replace('vm-','').toUpperCase(),wave:0,state:'waiting',seeded:false,failures:0}))});send(200,{ok:true,id:'p1'});return;}
   if(plans.answers&&plans.answers[data.action]){send(200,plans.answers[data.action]);return;}
   send(200,{ok:true});return;
  }
  if(url.pathname==='/api/output-root/tidy'){if(req.method==='GET'){send(200,{ok:true,outputRoot:state.defaultOutputRoot,folders:tidy.folders});return;}let body='';for await(const chunk of req)body+=chunk;const data=JSON.parse(body);tidy.calls.push(data);const moved=[];tidy.folders=tidy.folders.map(f=>f.folder!==data.from?f:Object.assign({},f,{items:f.items.filter(it=>{if(data.names.includes(it.name)&&!it.exists){moved.push(it.name);return false;}return true;})})).filter(f=>f.items.length);const left=data.names.filter(n=>!moved.includes(n)).map(n=>data.from+'\\'+n+'\\VMware-Inventory.json');send(200,{ok:true,outputRoot:state.defaultOutputRoot,folders:tidy.folders,result:{moved,left,failed:[]}});return;}
  if(url.pathname==='/api/output-root'){let body='';for await(const chunk of req)body+=chunk;const data=JSON.parse(body);outputRootCalls.push(data);if(data.outputRoot==='Q:\\NoSuchDrive'){send(400,{ok:false,error:'Reports cannot be saved there: synthetic failure.'});return;}state.defaultOutputRoot=data.outputRoot;send(200,{ok:true,outputRoot:data.outputRoot,saved:true});return;}
  if(url.pathname==='/api/pick'){let body='';for await(const chunk of req)body+=chunk;const data=JSON.parse(body);pickCalls.push(data);if(pickReject){send(400,{ok:false,error:pickReject});return;}send(200,{ok:true,selected:true,path:data.kind==='remote'?'C:\\ClusterStorage\\Volume1\\Picked':data.kind==='file'?(data.filter==='csv'?'E:\\Lists\\wave-1.csv':'E:\\Media\\receiver.iso'):'E:\\Picked'});return;}
  if(url.pathname.startsWith('/api/sql/')){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   const action=url.pathname.slice(9);let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};sqlCalls.push({action,body:data});
   if(action==='state'){send(200,{ok:true,sql:sqlFix});return;}
   if(action==='read'){sqlFix.read=sqlReadView();sqlFix.message='Read OLDSQL and NEWSQL.';send(202,{ok:true});return;}
   if(action==='check'){send(200,{ok:true,findings:[{db:'Sales',severity:'warning',code:'compat',message:'Compatibility level 110 stays as it is on the new server.'}]});return;}
   if(action==='checkfolder'){send(200,{ok:true,message:'Both SQL Server services can use '+data.backupPath+'.'});return;}
   if(action==='create'){if(data.confirm!==data.name){send(400,{ok:false,error:'Confirm the plan\'s name to start it.'});return;}sqlFix.plans.push(sqlPlanFixture('q2',data.name,data.databases.map(d=>Object.assign(sqlDbFixture(d.name,d.method,'waiting'),{wave:d.wave}))));send(200,{ok:true,plan:'q2',findings:[]});return;}
   if(action==='action'){const p=sqlFix.plans.find(x=>x.id===data.plan);if(!p){send(404,{ok:false,error:'That SQL plan no longer exists.'});return;}
    if(['cutover','schedule','rollback'].includes(data.action)&&data.confirm!==String(data.names.length)){send(400,{ok:false,error:'Confirm '+data.names.length+'.'});return;}
    if(data.action==='cutover'){p.databases.filter(d=>data.names.includes(d.name)).forEach(d=>{d.state='cutting';d.step='Backing up the tail of the log';});}
    if(data.action==='test'){p.databases.filter(d=>data.names.includes(d.name)).forEach(d=>{d.test={name:d.name+'_TEST',id:7,created:'2026-11-28T10:00:00Z'};});}
    if(data.action==='delete'){if(data.confirm!==p.name){send(400,{ok:false,error:'Confirm the plan name.'});return;}sqlFix.plans=sqlFix.plans.filter(x=>x!==p);}
    send(200,{ok:true});return;}
   send(200,{ok:true});return;
  }
  if(url.pathname.startsWith('/api/dc/')){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   const action=url.pathname.slice(8);let body='';for await(const chunk of req)body+=chunk;const data=body?JSON.parse(body):{};dcCalls.push({action,body:data});
   if(action==='state'){send(200,{ok:true,dc:dcFix});return;}
   if(action==='account'){if(data.dsrm){dcFix.hasDsrm=true;}if(data.password){dcFix.user=data.user;}send(200,{ok:true});return;}
   if(action==='read'){Object.assign(dcFix,dcReadFixture());dcFix.message='Read DC01 and DC03.';send(202,{ok:true});return;}
   if(action==='save'){const p=dcPlanFixture('d2',data.name,data.source,data.target);p.settings=data.settings;p.wave=data.wave;dcFix.plans.push(p);send(200,{ok:true,plan:p,checks:[]});return;}
   const p=dcFix.plans.find(x=>x.id===data.id);
   if(['run','rollback','delete'].includes(action)&&(!p||data.confirm!==p.name)){send(400,{ok:false,error:'Confirm the plan\'s name.'});return;}
   if(action==='run'){dcFix.running[p.id]=data.phase;p.steps.health={state:'running'};send(202,{ok:true});return;}
   if(action==='delete'){dcFix.plans=dcFix.plans.filter(x=>x!==p);send(200,{ok:true});return;}
   send(200,{ok:true});return;
  }
  if(url.pathname.startsWith('/api/rollback/')){
   if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   const action=url.pathname.slice('/api/rollback/'.length);
   if(action==='guides'){send(200,{ok:true,guides:[{id:'movevms',title:'Move VMs, Migration plans and New migration (VMware or Hyper-V to Hyper-V)',automatic:'yes',covers:'VMware and Hyper-V VMs moved to Hyper-V.',steps:['Use Roll back beside the VM below.'],warnings:['Anything written on the new machine since the cutover is not on the old one.']},{id:'shares',title:'Move file shares',automatic:'partly',covers:'Shares moved to a new file server.',steps:['In Move file shares, use Undo read-only on the old server.','Point users back to the old server.'],warnings:[]}]});return;}
   let body='';for await(const chunk of req)body+=chunk;const data=JSON.parse(body||'{}');rollbackCalls.push({action,body:data});
   if(action==='run'){const rb=state.vmware.rollback,r=rb&&rb.records.find(x=>x.id===data.id);if(r&&r.dc&&!data.dcConfirmed){send(400,{ok:false,error:'Tick the box to confirm you understand the domain controller warning.'});return;}if(r){r.state='running';rb.running=r.id;rb.serial++;}send(202,{ok:true});return;}
   send(200,{ok:true});return;
  }
  if(url.pathname==='/api/vmlog'){if(req.headers['x-app-token']!=='workspace-test'){send(403,{});return;}
   if(req.method==='POST'){let body='';for await(const chunk of req)body+=chunk;vmLogSaves.push(JSON.parse(body||'{}'));send(200,{ok:true,path:'C:\\Saved\\log.log'});return;}
   const vm=url.searchParams.get('vm')||'';if(vm==='EMPTY01'){send(200,{ok:true,vm,text:'',path:'C:\\Logs\\VMs\\EMPTY01.log',exists:false});return;}send(200,{ok:true,vm,text:vm?'2026-11-28 03:40:00 Plan: '+vm+': Taking the replication snapshot.\n2026-11-28 03:44:33 Plan: '+vm+': Creating the Hyper-V VM '+vm+'.\n':'2026-11-28 03:40:00 shared line\n',path:vm?'C:\\Logs\\VMs\\'+vm+'.log':'C:\\Logs\\VMware.log',exists:true,actions:vm==='APP01'?[{at:'2026-11-30T14:05:00Z',vm,action:'Cutover',by:'Migration plan',result:'failed',text:'Cutover failed: the guest did not shut down.',where:'Wave 1'},{at:'2026-11-30T14:00:00Z',vm,action:'Cut over now',by:'CONTOSO\\admin',result:'started',where:'Wave 1'}]:[]});return;}
  if(url.pathname==='/api/open'){let body='';for await(const chunk of req)body+=chunk;opens.push(JSON.parse(body).kind);send(200,{ok:true});return;}
  if(url.pathname==='/report/current'){res.writeHead(200,{'Content-Type':'text/html'});res.end('<!DOCTYPE html><html><head><title>Synthetic</title></head><body><div class="report-content"><section class="report-section active" id="s1"><p>alpha one</p><p>beta</p><p>alpha two</p><p>alpha three</p></section></div></body></html>');return;}
  if(url.pathname==='/api/skip-acl-export'){let body='';for await(const chunk of req)body+=chunk;skipRequests.push(JSON.parse(body));state.aclExport.skipRequested=true;send(202,{ok:true});return;}
  const icon={'/app-icon.svg':'assets/icons/server-inventory.svg','/favicon.ico':'favicon.ico','/app-icon.png':'app-icon.png'}[url.pathname];
  if(icon){res.setHeader('Content-Type',icon.endsWith('.svg')?'image/svg+xml':'image/png');res.end(fs.readFileSync('src/app/'+icon));return;}
  send(200,{ok:true});
 });
 await new Promise(r=>server.listen(0,'127.0.0.1',r));const context=await browser.newContext({viewport:{width:1440,height:1000}}),page=await context.newPage();
 page.on('dialog',async d=>{dialogs.push(d.message());await d.dismiss();});page.on('pageerror',e=>{if(process.env.SIMM_STACKS){console.log('STACK',e.stack);}errors.push(e.message);});
 const url='http://127.0.0.1:'+server.address().port+'/';
 // A fixture that fails to load closes its own server and context; otherwise Node never exits and the job hangs until its timeout.
 try{await page.goto(url);await page.waitForFunction(()=>document.querySelector('#serverName').textContent==='SRV-DEMO-01');}catch(e){await context.close().catch(()=>{});server.close();throw new Error('Fixture page did not load ('+errors.concat(dialogs).join('; ')+'): '+e.message);}
 return {tidy,roleCalls,hostArchive,cxCalls,pointCalls,support,customers,customerCalls,uiPlace,ncCalls,nc,hvperf,vcperf,backups,alerts,serverMoveCalls,sqlCalls,sqlFix,dcCalls,dcFix,consoleCalls,consoleStreams,consoleOpt,page,context,state,profiles,profileCalls,rollbackCalls,uiCalls,vddkCalls,channelCalls,productionCalls,pickCalls,outputRootCalls,rejectPick(message){pickReject=message},vm,repl,plans,planCalls,servers,serverCalls,failover,receiverPair,targetTest,replCalls,vmwareCalls,convertCalls,rejectConvert(action,message){convertReject[action]=message},setConvertSize(size){convertSize=size},rejectVmware(action,message){vmwareReject[action]=message},logs,dialogs,errors,started,skipRequests,opens,vmLogSaves,restoreCalls,migrateCalls,rejectMigrate(action,message){migrateReject[action]=message},rejectRestore(message){restoreReject=message},setRestoreScan(fn){restoreScanExtra=fn},get saved(){return saved},get saveCalls(){return saveCalls},reject(){rejectStart=true},async close(){assert.deepEqual(errors,[]);if(process.env.SIMM_SWEEP_ROWS){for(const width of [1008,1350,1904]){try{await page.setViewportSize({width,height:width>1900?1000:690});await page.waitForTimeout(120);const r=(await apartControls(page)).filter(x=>/one row/.test(x));if(r.length){console.log('ROWS',width,r.join('; '));}}catch(e){}}}await context.close();await new Promise(r=>server.close(r));}};
}
// Move SQL databases: a synthetic read of two servers and one plan.
function sqlDbFixture(name,method,state){return {name,method,wave:0,state,facts:{name},nextTry:'0001-01-01T00:00:00Z',seeded:state==='ready'||state==='done'?'2026-11-28T08:00:00Z':'0001-01-01T00:00:00Z',lastRound:state==='ready'?'2026-11-28T09:45:00Z':'0001-01-01T00:00:00Z',cutoverAt:'0001-01-01T00:00:00Z',cutAt:state==='done'?'2026-11-28T09:00:00Z':'0001-01-01T00:00:00Z',testedAt:'0001-01-01T00:00:00Z',rolledBackAt:'0001-01-01T00:00:00Z'};}
function sqlPlanFixture(id,name,dbs){return {id,name,created:'2026-11-28T07:00:00Z',source:{server:'OLDSQL',auth:'current'},target:{server:'NEWSQL',auth:'current'},backupPath:'\\\\OLDSQL\\E$\\Backup\\SIMM',dataPath:'D:\\Data',logPath:'L:\\Logs',syncMinutes:15,concurrency:2,startAt:'0001-01-01T00:00:00Z',paused:false,objects:{logins:true,jobs:true},alias:{name:'sql-app',zone:'corp.example.com',dnsServer:'DC1',spn:true,atCutover:true},databases:dbs,objectsAt:'2026-11-28T07:01:00Z',objectsNote:'Created 12 logins and 3 jobs (turned off until cutover).',objectItems:[{kind:'login',name:'CORP\\app-svc',action:'created'}]};}
function sqlInstanceFixture(server,dbs){return {server,machine:server,instanceName:'',serverName:server,version:'15.0.4385.2',major:15,edition:'Standard Edition (64-bit)',hadr:false,dataPath:'D:\\Data',logPath:'L:\\Logs',backupPath:'E:\\Backup',serviceAccount:'CORP\\sql-svc',dnsDomain:'corp.example.com',sysadmin:true,databases:dbs,readAt:'2026-11-28T09:30:00Z'};}
function sqlReadView(){
 const dbs=[{name:'Sales',state:'ONLINE',recovery:'FULL',dataMB:20480,logMB:2048},{name:'Archive',state:'ONLINE',recovery:'SIMPLE',dataMB:512,logMB:64},{name:'Orders',state:'ONLINE',recovery:'FULL',dataMB:4096,logMB:512,ag:'AG1'},{name:'master',state:'ONLINE',recovery:'SIMPLE',dataMB:6,logMB:2}];
 return {source:sqlInstanceFixture('OLDSQL',dbs),target:sqlInstanceFixture('NEWSQL',[]),
  choices:{Sales:{method:'logship',why:'Full recovery model: log shipping keeps the copy minutes behind, so the cutover is short.',available:['backup','logship'],unavailable:{dag:'It is not in an availability group.'}},Archive:{method:'backup',why:'Simple recovery model: backed up and restored at cutover.',available:['backup'],unavailable:{logship:'The simple recovery model keeps no log backups.',dag:'It is not in an availability group.'}},Orders:{method:'dag',why:'It is in the availability group AG1.',available:['backup','logship','dag'],unavailable:{}}},
  reasons:{master:{off:'System database: its logins, jobs and linked servers move as instance objects.'}},
  objects:[{kind:'login',name:'CORP\\app-svc',action:'create'},{kind:'login',name:'sa',action:'skip',detail:'Built in'},{kind:'linked',name:'ERP',action:'manual',detail:'Its password cannot be read.'}],
  config:[{name:'max degree of parallelism',old:'4',new:'0',default:true}],counts:{logins:12,jobs:3,linked:1,operators:1},findings:[],
  suggest:{backupPath:'\\\\OLDSQL\\E$\\Backup\\SIMM',backupWhy:'The old server\'s own backup folder through its administrative share.',dataPath:'D:\\Data',logPath:'L:\\Logs',pathWhy:'The new server\'s default data and log folders.',syncMinutes:15,syncWhy:'Every 15 minutes.',concurrency:2,aliasZone:'corp.example.com',objectsWhy:'Logins keep their SIDs and passwords.',disableJobs:true,disableJobWhy:'The old jobs are turned off at cutover.'},errors:{}};
}
function sqlFixture(){return {plans:[sqlPlanFixture('q1','Finance SQL',[sqlDbFixture('Payroll','logship','ready'),Object.assign(sqlDbFixture('Ledger','backup','failed'),{error:'The backup of Ledger failed: Operating system error 5 (Access is denied.) on \\\\OLDSQL\\E$\\Backup\\SIMM. Give the SQL Server service account write access to the folder and try again; nothing else was changed on either server.'})])],running:{},read:sqlReadView(),reading:false,message:'',failed:false,held:[],dnsUser:'',logs:['10:00:00  Finance SQL: shipped the log of Payroll (2 MB).'],ready:{},methods:{backup:'Backup and restore',logship:'Log shipping',dag:'Distributed availability group'},signedInAccount:'CORP\\admin',limits:{minSync:5,maxSync:1440}};}
// Move a domain controller: a synthetic read of DC01 and DC03 and one plan half way.
const dcNames={roles:{schema:'Schema master',naming:'Domain naming master',pdc:'PDC emulator',rid:'RID master',infrastructure:'Infrastructure master'},steps:{health:'Check the domain',join:'Join the domain',install:'Add AD DS',promote:'Promote',verify:'Check replication and SYSVOL',roles:'Move the FSMO roles',repoint:'Point DNS clients at the new DC',demote:'Demote the old DC',ipswap:'Move the old address'},phases:{build:'Build the new DC',cutover:'Move the roles',retire:'Retire the old DC',check:'Check the domain'},phaseSteps:{build:['health','join','install','promote','verify'],cutover:['health','roles','repoint'],retire:['health','demote','ipswap'],check:['health']},ipModes:{takeover:'Pick this when devices, printers or firewall rules have the old DC\'s IP address typed in.',repoint:'Pick this when the new DC is in another subnet, or you want both addresses to stay as they are.'}};
function dcOldFixture(){return {name:'DC01',hostName:'dc01.corp.example.com',domain:'corp.example.com',netbios:'CORP',forest:'corp.example.com',domainMode:'Windows2016Domain',forestMode:'Windows2016Forest',site:'HQ',sites:['HQ','Branch'],os:'Windows Server 2016 Standard',osVersion:'10.0 (14393)',globalCatalog:true,readOnly:false,dnsServer:true,dhcpServer:false,roles:['pdc','rid','infrastructure'],roleOwners:{schema:'dc02.corp.example.com',naming:'dc02.corp.example.com',pdc:'dc01.corp.example.com',rid:'dc01.corp.example.com',infrastructure:'dc01.corp.example.com'},forwarders:['198.51.100.53'],zones:['corp.example.com'],addresses:[{interface:'Ethernet',index:4,address:'10.0.0.10',prefix:24,gateway:'10.0.0.1',dns:['10.0.0.11','127.0.0.1']}],ntpServer:'time.example.com,0x9',timeType:'NTP',sysvol:'DFSR',databasePath:'C:\\Windows\\NTDS',logPath:'C:\\Windows\\NTDS',sysvolPath:'C:\\Windows\\SYSVOL',dcs:[{name:'DC01',hostName:'dc01.corp.example.com',site:'HQ',address:'10.0.0.10',globalCatalog:true},{name:'DC02',hostName:'dc02.corp.example.com',site:'HQ',address:'10.0.0.11',globalCatalog:true}],dhcpServers:['dhcp01.corp.example.com'],otherRoles:[]};}
function dcNewFixture(){return {name:'DC03',hostName:'dc03.corp.example.com',os:'Windows Server 2022 Standard',osVersion:'10.0 (20348)',domainJoined:true,domain:'corp.example.com',isDC:false,addsInstalled:false,dnsInstalled:false,pendingReboot:false,freeGB:88.4,addresses:[{interface:'Ethernet',index:6,address:'10.0.0.20',prefix:24,gateway:'10.0.0.1',dns:['10.0.0.10','10.0.0.11']}]};}
function dcSettingsFixture(){return {site:'HQ',installDns:true,globalCatalog:true,replicateFrom:'dc01.corp.example.com',databasePath:'C:\\Windows\\NTDS',logPath:'C:\\Windows\\NTDS',sysvolPath:'C:\\Windows\\SYSVOL',moveRoles:['pdc','rid','infrastructure'],ntpServer:'time.example.com',forwarders:['198.51.100.53'],ipMode:'takeover',oldNewAddress:'',oldNewPrefix:24,oldNewGateway:'10.0.0.1',repoint:true,oldDead:false,suggested:{site:true,installDns:true,globalCatalog:true,replicateFrom:true,paths:true,moveRoles:true,ntpServer:true,forwarders:true,ipMode:true,oldNewAddress:true,repoint:true},why:{site:'The old DC is in site HQ, so the new one serves the same clients.',installDns:'The old DC is a DNS server.',globalCatalog:'The old DC is a global catalog.',replicateFrom:'The first copy of the directory comes from the old DC, which has passed the checks.',paths:'The same folders as on the old DC.',moveRoles:'Every FSMO role the old DC holds moves to the new one before it is demoted.',ntpServer:'The old PDC emulator takes its time from time.example.com; the new PDC uses the same source.',forwarders:'The same DNS forwarders as the old DC.',ipMode:'Devices with the old DC\'s address typed in keep working.',oldNewAddress:'Type a free address in the old DC\'s subnet for the old server; the new DC takes 10.0.0.10.',repoint:'DHCP scopes and the other DCs are pointed at the new DC\'s address.'}};}
function dcPlanFixture(id,name,source,target){const st=s=>({state:s,started:'0001-01-01T00:00:00Z',ended:'0001-01-01T00:00:00Z'});return {id,name,created:'2026-11-28T08:00:00Z',source:source||'DC01',target:target||'DC03',user:'CORP\\admin',old:dcOldFixture(),new:dcNewFixture(),settings:dcSettingsFixture(),steps:{health:st('done'),join:st('skipped'),install:st('done'),promote:st('done'),verify:st('done'),roles:st('pending'),repoint:st('pending'),demote:st('pending'),ipswap:st('pending')},health:[{dc:'dc01.corp.example.com',checkedAt:'2026-11-28T09:00:00Z',findings:[]},{dc:'dc02.corp.example.com',checkedAt:'2026-11-28T09:00:00Z',findings:[]}],wave:1,rolledBackAt:'0001-01-01T00:00:00Z'};}
function dcReadFixture(){return {readOld:dcOldFixture(),readNew:dcNewFixture(),readFor:['DC01','DC03'],suggest:dcSettingsFixture(),preview:[{severity:'info',code:'dc-new-older',message:'Nothing blocks this plan.',action:''}]};}
function dcFixture(){return Object.assign({plans:[dcPlanFixture('d1','HQ DC refresh')],running:{},ready:{},checks:{d1:[]},rollback:{d1:''},guide:{d1:[]},readOld:null,readNew:null,readFor:['',''],reading:false,message:'',failed:false,user:'CORP\\admin',joinUser:'',hasDsrm:true,hasLocal:false,hasNewLocal:false,signedInAccount:'CORP\\admin',logs:['09:00:00  HQ DC refresh: DC03 is a domain controller and replicates.'],suggest:null,preview:[]},dcNames);}
// Tools live in two tabs: Discovery (Alt+1) and Migration and replication (Alt+5).
const discoveryTools=['server','environment','hosts'];
// apartControls finds controls pulled apart on wide windows: a tick box or
// radio stretched wider than itself, or one standing far from its own text.
// A fixed element (one that floats over the page, such as a button pinned
// to a corner) must never sit over a control: every visible control is
// probed at its centre and four inset corners, and a point that reaches an
// element inside a fixed box the control is not part of is a failure.
// Open dialogs are their own layer and are left out.
function coveredControls(page){return page.evaluate(()=>{
 const bad=[],W=innerWidth,H=innerHeight;
 const name=e=>e.tagName.toLowerCase()+(e.id?'#'+e.id:(typeof e.className==='string'&&e.className.trim()?'.'+e.className.trim().split(/\s+/)[0]:''))+(e.textContent&&e.textContent.trim()?' "'+e.textContent.trim().slice(0,30)+'"':'');
 const floating=e=>{for(let p=e;p&&p!==document.documentElement;p=p.parentElement){if(p.tagName==='DIALOG'){return null;}if(getComputedStyle(p).position==='fixed'){return p;}}return null;};
 for(const c of document.querySelectorAll('button,input,select,textarea,a[href],[role=tab],summary')){
  if(c.closest('dialog')||!c.getClientRects().length){continue;}const cs=getComputedStyle(c);if(cs.visibility==='hidden'||cs.opacity==='0'){continue;}
  const r=c.getBoundingClientRect();if(r.width<4||r.height<4){continue;}
  const pts=[[r.left+r.width/2,r.top+r.height/2],[r.left+2,r.top+2],[r.right-2,r.top+2],[r.left+2,r.bottom-2],[r.right-2,r.bottom-2]];
  for(const [x,y] of pts){if(x<0||y<0||x>=W||y>=H){continue;}const hit=document.elementFromPoint(x,y);if(!hit||c.contains(hit)||hit.contains(c)){continue;}const f=floating(hit);if(f&&!f.contains(c)){bad.push(name(f)+' covers '+name(c));break;}}
 }
 return [...new Set(bad)];
});}
function apartControls(page){return page.evaluate(()=>{
 const bad=[],tabRoot=document.querySelector('.tab-panel.active');if(!tabRoot){return ['no active tab'];}
 // Open dialogs are checked too (2026-12-02, owner: Help > Settings'
 // boxes sat at three heights because their labels wrapped differently,
 // and no check looked inside dialogs).
 for(const root of [tabRoot,...document.querySelectorAll('dialog[open]')]){
 const name=e=>e.tagName.toLowerCase()+(e.id?'#'+e.id:(typeof e.className==='string'&&e.className.trim()?'.'+e.className.trim().split(/\s+/)[0]:''))+(e.getAttribute('data-cfm-tick')!==null?'[tick '+e.getAttribute('data-cfm-tick')+']':'')+(e.parentElement&&typeof e.parentElement.className==='string'&&e.parentElement.className?' in .'+e.parentElement.className.trim().split(/\s+/)[0]:'');
 for(const i of root.querySelectorAll('input[type=checkbox],input[type=radio]')){
  if(!i.getClientRects().length||getComputedStyle(i).visibility==='hidden'||getComputedStyle(i).opacity==='0'||i.closest('.toggle')){continue;}
  const r=i.getBoundingClientRect();if(r.width>24){bad.push(name(i)+' is '+Math.round(r.width)+' px wide');}
  const lab=i.closest('label');if(!lab){continue;}
  const w=document.createTreeWalker(lab,NodeFilter.SHOW_TEXT);let t,gap=null;
  while((t=w.nextNode())){if(!t.textContent.trim()){continue;}if(!(i.compareDocumentPosition(t)&Node.DOCUMENT_POSITION_FOLLOWING)){continue;}const rg=document.createRange();rg.selectNodeContents(t);const rr=rg.getClientRects()[0];if(!rr){continue;}if(Math.abs((rr.top+rr.bottom)/2-(r.top+r.bottom)/2)<rr.height){gap=rr.left-r.right;}break;}
  if(gap!==null&&gap>32){bad.push(name(i)+' stands '+Math.round(gap)+' px from its label');}
 }
 // Controls that touch: side by side on one line with less than 4 px
 // between them (an input joined to its Browse button is one control).
 const vis=e=>{if(!e.getClientRects().length){return false;}const d=e.closest('details:not([open])');if(d&&!e.closest('summary')){return false;}const cs=getComputedStyle(e);return cs.visibility!=='hidden'&&cs.display!=='none'&&cs.opacity!=='0';};
 const ctl='button,select,input:not([type=checkbox]):not([type=radio]):not([type=hidden]),textarea,label.cfm-tick,label.vm-check,label.vm-field';
 const docked=e=>{const r=e.getBoundingClientRect();return [...root.querySelectorAll('.dock-top,.dock-bar')].some(d=>{if(d.contains(e)||!d.getClientRects().length){return false;}const q=d.getBoundingClientRect();return r.bottom>q.top+1&&r.top<q.bottom-1&&r.right>q.left&&r.left<q.right;});};
 const items=[...root.querySelectorAll(ctl)].filter(e=>vis(e)&&!docked(e)&&!e.closest('.toggle,.path-pick,.path-row,.tool-nav,.wz-stepper,[role=tablist],.vm-inv-views,.seg,.btn-group,.mp-summary,.nw-tiles,.vm-tiles,.status-track,.gd-choices,.nw-choices')&&!(e.matches('label.vm-field')&&e.querySelector(ctl))&&!e.matches('[data-tsort-button]')).filter(e=>!(e.matches('input,select,textarea')&&e.closest('label.vm-field,label.vm-check,label.cfm-tick')));
 const shown=e=>{let r=e.getBoundingClientRect(),L=r.left,T=r.top,R=r.right,B=r.bottom;for(let p=e.parentElement;p&&p!==document.documentElement;p=p.parentElement){const cs=getComputedStyle(p);if(cs.overflowX!=='visible'||cs.overflowY!=='visible'){const q=p.getBoundingClientRect();L=Math.max(L,q.left);T=Math.max(T,q.top);R=Math.min(R,q.right);B=Math.min(B,q.bottom);}}return {left:L,top:T,right:R,bottom:B,width:R-L,height:B-T};};
 const boxes=items.map(e=>({e,r:shown(e)})).filter(b=>b.r.width>4&&b.r.height>4);
 for(let a=0;a<boxes.length;a++){for(let b=0;b<boxes.length;b++){if(a===b){continue;}const A=boxes[a].r,B=boxes[b].r;
  const overlapY=Math.min(A.bottom,B.bottom)-Math.max(A.top,B.top);if(overlapY<Math.min(A.height,B.height)*0.5){continue;}
  const gap=B.left-A.right;if(gap>=-1&&gap<4&&!boxes[a].e.contains(boxes[b].e)&&!boxes[b].e.contains(boxes[a].e)){bad.push(name(boxes[a].e)+' touches '+name(boxes[b].e)+' ('+Math.round(gap)+' px)');}
  const overlapX=Math.min(A.right,B.right)-Math.max(A.left,B.left);if(overlapX>2&&overlapY>2&&a<b&&!boxes[a].e.contains(boxes[b].e)&&!boxes[b].e.contains(boxes[a].e)){bad.push(name(boxes[a].e)+' overlaps '+name(boxes[b].e));}
 }}
 // Fields side by side in one row line up (2026-11-29, owner: Build
 // Hyper-V hosts' Management VLAN box sat higher than the boxes beside it
 // because its label wrapped and its reason sat under it): two inputs or
 // selects whose own cells sit next to each other in one row start at the
 // same height, whatever their labels, tags and help text say.
 const fieldSel='select,textarea,input:not([type=checkbox]):not([type=radio]):not([type=hidden]):not([type=button]):not([type=submit]):not([type=file]):not([type=range]):not([type=color])';
 const fields=[...root.querySelectorAll(fieldSel)].filter(e=>vis(e)&&!e.closest('.vm-inv-tree,.wz-stepper,.tool-nav,table'));
 const cellOf=(e,top)=>{let c=e;while(c.parentElement&&c.parentElement!==top){c=c.parentElement;}return c;};
 // A cell holds one field, or several side by side on one line (a pair
 // of boxes under one label); its first box is the one measured.
 const cellFields=c=>c.matches(fieldSel)?[c]:[...c.querySelectorAll(fieldSel)].filter(vis);
 const oneLine=c=>{const fs=cellFields(c);if(!fs.length){return false;}const t=fs[0].getBoundingClientRect().top;return fs.every(x=>Math.abs(x.getBoundingClientRect().top-t)<=2);};
 const firstOf=c=>cellFields(c)[0];
 for(let a=0;a<fields.length;a++){for(let b=a+1;b<fields.length;b++){
  const A=fields[a],B=fields[b];let top=A.parentElement;while(top&&!top.contains(B)){top=top.parentElement;}if(!top){continue;}
  const ca=cellOf(A,top),cb=cellOf(B,top);if(ca===cb||!oneLine(ca)||!oneLine(cb)||firstOf(ca)!==A||firstOf(cb)!==B){continue;}
  const cs=getComputedStyle(top);if(!/flex|grid/.test(cs.display)||/column/.test(cs.flexDirection)&&/flex/.test(cs.display)){continue;}
  const ra=ca.getBoundingClientRect(),rb=cb.getBoundingClientRect();if(Math.min(ra.bottom,rb.bottom)-Math.max(ra.top,rb.top)<4){continue;}
  if(Math.min(ra.right,rb.right)-Math.max(ra.left,rb.left)>2){continue;}
  const fa=A.getBoundingClientRect(),fb=B.getBoundingClientRect();if(Math.abs(fa.top-fb.top)>2){const lab=e=>{const w=e.closest('label');return w?' ("'+w.textContent.trim().slice(0,40)+'")':'';};bad.push(name(A)+lab(A)+' and '+name(B)+lab(B)+' in '+name(top)+' start '+Math.round(Math.abs(fa.top-fb.top))+' px apart in one row');}
 }}
 // Fields of one grid row are the same width (2026-12-02, owner: a pair
 // of narrow boxes sat beside full-width ones in Help > Settings): cells of
 // the same width in one line of a grid whose single box fills its cell
 // differ by no more than 4 px.
 for(const g of new Set(fields.map(x=>x.closest('.vm-field')).filter(Boolean).map(c=>c.parentElement))){
  if(!g||!/grid/.test(getComputedStyle(g).display)){continue;}
  const cells=[...g.children].filter(c=>c.matches('.vm-field')&&vis(c)&&!c.querySelector('button')&&cellFields(c).length===1);
  for(let i=0;i<cells.length;i++){for(let j=i+1;j<cells.length;j++){const ci=cells[i].getBoundingClientRect(),cj=cells[j].getBoundingClientRect();if(Math.abs(ci.top-cj.top)>2&&Math.min(ci.bottom,cj.bottom)-Math.max(ci.top,cj.top)<4){continue;}if(Math.abs(ci.width-cj.width)>2){continue;}
   const wi=cellFields(cells[i])[0].getBoundingClientRect().width,wj=cellFields(cells[j])[0].getBoundingClientRect().width;if(Math.abs(wi-wj)>4){bad.push(name(cellFields(cells[i])[0])+' and '+name(cellFields(cells[j])[0])+' in '+name(g)+' are '+Math.round(wi)+' and '+Math.round(wj)+' px wide in one row');}}}
 }
 // Bordered boxes stacked with no space between them.
 const boxed=e=>{const cs=getComputedStyle(e);return parseFloat(cs.borderTopWidth)>0&&cs.borderTopStyle!=='none'&&parseFloat(cs.borderBottomWidth)>0&&cs.borderBottomStyle!=='none'&&parseFloat(cs.borderLeftWidth)>0;};
 for(const e of root.querySelectorAll('section,div,details,fieldset')){
  if(!vis(e)||!boxed(e)){continue;}let n=e.nextElementSibling;while(n&&!vis(n)){n=n.nextElementSibling;}
  if(!n||!boxed(n)){continue;}const A=shown(e),B=shown(n);if(A.height<4||B.height<4){continue;}
  const gap=B.top-A.bottom,ox=Math.min(A.right,B.right)-Math.max(A.left,B.left);
  if(ox>20&&gap>=-1&&gap<4&&getComputedStyle(e.parentElement).display!=='grid'||ox>20&&gap>=-1&&gap<4&&getComputedStyle(e.parentElement).rowGap==='normal'&&getComputedStyle(e.parentElement).display==='grid'){bad.push(name(e)+' touches '+name(n)+' below it ('+Math.round(gap)+' px)');}
 }
 // Buttons side by side in one row are the same height.
 for(const row of new Set(boxes.filter(b=>b.e.tagName==='BUTTON').map(b=>b.e.parentElement))){
  const bs=[...row.children].filter(c=>c.tagName==='BUTTON'&&vis(c)&&!c.classList.contains('link-button')).map(c=>c.getBoundingClientRect());
  for(let k=1;k<bs.length;k++){if(Math.abs(bs[k].top-bs[k-1].top)<bs[k].height/2&&Math.abs(bs[k].height-bs[k-1].height)>4){bad.push(name(row)+' has buttons of '+Math.round(bs[k-1].height)+' and '+Math.round(bs[k].height)+' px');break;}}
 }
 // Text cut off at the side.
 for(const e of root.querySelectorAll('p,div,span,label,h3,h4,li')){
  if(!vis(e)){continue;}const cs=getComputedStyle(e);if(cs.whiteSpace==='nowrap'||cs.textOverflow==='ellipsis'){continue;}
  if(/hidden|clip/.test(cs.overflowX)&&e.scrollWidth-e.clientWidth>2){bad.push(name(e)+' hides '+(e.scrollWidth-e.clientWidth)+' px at the side');}
 }
 }
 return [...new Set(bad)];
});}
// crampedControls finds controls with too little room (2026-11-30, owner:
// the Connect and sync button sat against the Connect as choice above it,
// and the panel's title ran into its text): controls stacked with less
// than 6 px between them (4 px inside one table cell), a control less than 4 px from the inside edge of
// the bordered box that holds it, and a title or bold lead-in that runs
// into the text after it on the same line with no space.
// Same kind, same size (2026-12-01, owner: "Similar UI elements must be
// consistent. these wizard section pills are different vertical heights").
// Every visible element of one kind on a screen reports its height, padding
// and font; kindsSeen adds them up over every screen at one window size, and
// mismatchedKinds names each kind that has more than one look. Add a kind
// here when the app gains a new shared control.
const sameKinds=[
 ['wizard step pill','.wz-stepper-button',['height','paddingTop','paddingBottom','paddingLeft','paddingRight','fontSize','fontWeight']],
 ['wizard choice card','.gd-choice.nw-choice',['paddingTop','paddingLeft','fontSize']],
 ['Discovery connection tab','.vm-conn-tab:not(.vm-conn-add)',['height','paddingTop','paddingLeft','fontSize']],
 ['top tab','.tab-row .tab-button',['height','paddingTop','paddingLeft','fontSize','fontWeight']],
 ['tool list item','.tool-nav .tool-item',['paddingTop','paddingLeft']],
 ['source picker','.src-picker',['paddingTop','paddingLeft']],
];
function kindSignatures(page){return page.evaluate(kinds=>{
 const out={},root=document.querySelector('.tab-panel.active')||document.body;
 const name=e=>e.tagName.toLowerCase()+(e.id?'#'+e.id:'')+(e.textContent?' "'+e.textContent.trim().replace(/\s+/g,' ').slice(0,30)+'"':'');
 for(const [kind,sel,props] of kinds){
  for(const e of document.querySelectorAll(sel)){
   if(!e.getClientRects().length||!(root.contains(e)||e.closest('.tab-row,.tool-nav'))){continue;}
   const cs=getComputedStyle(e);if(cs.visibility==='hidden'){continue;}
   const sig=props.map(p=>p+' '+(p==='height'?Math.round(e.getBoundingClientRect().height):cs[p])).join(', ');
   (out[kind]=out[kind]||{})[sig]=(out[kind]||{})[sig]||name(e);
  }
 }
 return out;
},sameKinds);}
function kindsSeen(acc,sigs){for(const k in sigs){acc[k]=acc[k]||{};for(const s in sigs[k]){if(!acc[k][s]){acc[k][s]=sigs[k][s];}}}return acc;}
function mismatchedKinds(acc){const bad=[];for(const k in acc){const looks=Object.keys(acc[k]);if(looks.length>1){bad.push(k+' has '+looks.length+' looks: '+looks.map(s=>acc[k][s]+' ('+s+')').join(' | '));}}return bad;}
function crampedControls(page){return page.evaluate(()=>{
 const bad=[],root=document.querySelector('.tab-panel.active');if(!root){return ['no active tab'];}
 const name=e=>e.tagName.toLowerCase()+(e.id?'#'+e.id:(typeof e.className==='string'&&e.className.trim()?'.'+e.className.trim().split(/\s+/)[0]:''))+(e.textContent&&e.textContent.trim()?' "'+e.textContent.trim().replace(/\s+/g,' ').slice(0,30)+'"':'');
 const vis=e=>{if(!e.getClientRects().length){return false;}const d=e.closest('details:not([open])');if(d&&!e.closest('summary')){return false;}for(let p=e;p&&p!==root;p=p.parentElement){const cs=getComputedStyle(p);if(cs.visibility==='hidden'||cs.opacity==='0'){return false;}}return true;};
 const clip=e=>{const r=e.getBoundingClientRect();let L=r.left,T=r.top,R=r.right,B=r.bottom;for(let p=e.parentElement;p&&p!==document.documentElement;p=p.parentElement){const cs=getComputedStyle(p);if(cs.overflowX!=='visible'||cs.overflowY!=='visible'){const q=p.getBoundingClientRect();L=Math.max(L,q.left);T=Math.max(T,q.top);R=Math.min(R,q.right);B=Math.min(B,q.bottom);}}return {left:L,top:T,right:R,bottom:B,width:R-L,height:B-T,full:r};};
 const skip='.toggle,.path-pick,.path-row,.tool-nav,.wz-stepper,[role=tablist],.vm-inv-views,.vm-inv-tree,.seg,.btn-group,.status-track,.gd-choices,.nw-choices,.mp-summary,.nw-tiles,.vm-tiles,.tab-row,.status-bar,dialog';
 // A control scrolled under a pinned list dock (rule 135) is hidden by it, not beside it.
 const docked=e=>{const r=e.getBoundingClientRect();return [...root.querySelectorAll('.dock-top,.dock-bar')].some(d=>{if(d.contains(e)||!d.getClientRects().length){return false;}const q=d.getBoundingClientRect();return r.bottom>q.top+1&&r.top<q.bottom-1&&r.right>q.left&&r.left<q.right;});};
 const ctl='button,select,textarea,input:not([type=checkbox]):not([type=radio]):not([type=hidden])';
 const option=e=>e.matches('label')&&!!e.querySelector('input[type=checkbox],input[type=radio]');
 // A control, or the label of a tick box or radio (the whole label is the control).
 const items=[...root.querySelectorAll(ctl+',label')].filter(e=>(e.matches(ctl)?!e.closest('label')||!option(e.closest('label')):option(e)&&!e.querySelector(ctl))&&vis(e)&&!docked(e)&&!e.closest(skip)&&!e.matches('[data-tsort-button],.link-button')).map(e=>({e,r:clip(e)})).filter(b=>b.r.width>4&&b.r.height>4);
 // 1. Stacked with less than 6 px between them (a list of tick boxes or radios may sit closer).
 for(const a of items){for(const b of items){if(a===b||a.e.contains(b.e)||b.e.contains(a.e)){continue;}
  const ox=Math.min(a.r.right,b.r.right)-Math.max(a.r.left,b.r.left);if(ox<4){continue;}
  const gap=b.r.top-a.r.bottom,cell=a.e.closest('td,th');if(gap<-1||gap>=(cell&&cell===b.e.closest('td,th')?4:6)){continue;}
  if(option(a.e)&&option(b.e)){continue;}
  if(a.e.closest('td,th')&&a.e.closest('td,th')!==b.e.closest('td,th')){continue;}
  // A control partly scrolled out of its box is cut by the box's edge, not stacked under what sits above the box.
  if(b.r.top>b.r.full.top+1){continue;}
  bad.push(name(b.e)+' is '+Math.max(0,Math.round(gap))+' px below '+name(a.e));
 }}
 // 2. Less than 4 px from the inside edge of the bordered box that holds it.
 const boxed=e=>{const cs=getComputedStyle(e);return ['Top','Right','Bottom','Left'].every(s=>parseFloat(cs['border'+s+'Width'])>0&&cs['border'+s+'Style']!=='none')&&cs.borderTopColor!==cs.backgroundColor;};
 for(const it of items){if(it.e.matches(ctl)&&it.e.closest('label')||it.e.closest('table')){continue;}
  let box=it.e.parentElement;while(box&&box!==root&&!boxed(box)){box=box.parentElement;}if(!box||box===root||box.matches('td,th,table,fieldset.seg')||box.closest(skip)){continue;}
  // A control inside a scroll box within the bordered box (a details pane's body, rule 137) sits wherever it is scrolled to.
  let scrolled=false;for(let p=it.e.parentElement;p&&p!==box;p=p.parentElement){if(p.scrollHeight>p.clientHeight+2&&/auto|scroll/.test(getComputedStyle(p).overflowY)){scrolled=true;break;}}if(scrolled){continue;}
  const cs=getComputedStyle(box),q=box.getBoundingClientRect(),r=it.r.full;
  const inner={left:q.left+parseFloat(cs.borderLeftWidth),right:q.right-parseFloat(cs.borderRightWidth),top:q.top+parseFloat(cs.borderTopWidth),bottom:q.bottom-parseFloat(cs.borderBottomWidth)};
  const d={left:r.left-inner.left,right:inner.right-r.right,top:r.top-inner.top,bottom:inner.bottom-r.bottom};
  // Only sides the box draws itself (a box scrolled past or wider than its content does not count).
  if(box.scrollHeight>box.clientHeight+2){d.top=d.bottom=99;}if(box.scrollWidth>box.clientWidth+2){d.left=d.right=99;}
  const near=Object.keys(d).filter(k=>d[k]>-1&&d[k]<4);
  if(near.length){bad.push(name(it.e)+' is '+near.map(k=>Math.max(0,Math.round(d[k]))+' px from the '+k).join(', ')+' edge of '+name(box).replace(/ ".*$/,''));}
 }
 // 3. A title or bold lead-in that runs into the text after it.
 for(const t of root.querySelectorAll('strong,b,h3,h4,h5,[class*="title"]')){
  if(!vis(t)||t.closest(skip+',button,label,summary,a,th')){continue;}const n=t.nextSibling;if(!n||n.nodeType!==1){continue;}
  if(!vis(n)||getComputedStyle(n).display.indexOf('inline')<0&&getComputedStyle(t).display.indexOf('inline')<0){continue;}
  if(/^\s/.test(n.textContent)||/\s$/.test(t.textContent)){continue;}const a=t.getClientRects(),b=n.getClientRects();if(!a.length||!b.length){continue;}const A=a[a.length-1],B=b[0];
  if(Math.abs((A.top+A.bottom)/2-(B.top+B.bottom)/2)<A.height/2&&B.left-A.right<2&&B.left>=A.right-1){bad.push(name(t)+' runs into '+name(n));}
 }
 // A percentage is never cut off (owner, 2026-12-01: "the % of progress
 // should never get cut off"; 11% showed as 1): no visible element that
 // shows one may be narrower than its text, nor sit in a box that hides it.
 for(const e of document.querySelectorAll('body *')){if(e.children.length||!vis(e)){continue;}const t=e.textContent;if(!/\d\s?%/.test(t)){continue;}
  if(e.scrollWidth>e.clientWidth+1&&getComputedStyle(e).overflowX!=='visible'){if(/^\s*\d[\d.]*\s?%/.test(t)||e.hasAttribute('data-dp-pct')){bad.push('percentage cut off in '+name(e)+' ('+t.trim().slice(0,30)+')');}continue;}
  const r=e.getBoundingClientRect();for(let p=e.parentElement;p&&p!==document.body;p=p.parentElement){const cs=getComputedStyle(p);if(cs.overflowX==='visible'||cs.overflowX==='auto'||cs.overflowX==='scroll'){continue;}const pr=p.getBoundingClientRect();if(r.right>pr.right+1&&r.left<pr.right){bad.push('percentage cut off by '+name(p)+' ('+t.trim().slice(0,30)+')');}break;}}
 // Status text in a one-line list row is never cut off (owner,
 // 2026-12-01: "the progress text is cut off ... there must be a way to
 // visually show this status without allowing text to be cut off"): rows
 // carry a short label, and the whole text is in its tooltip and the pane.
 for(const e of document.querySelectorAll('.dp-table tbody .dp-cell *')){if(!vis(e)||e.closest('.vm-track,button')){continue;}const t=(e.textContent||'').trim();if(!t||[...e.children].some(c=>(c.textContent||'').trim())){continue;}
  const cs=getComputedStyle(e);if(e.scrollWidth>e.clientWidth+1&&cs.overflowX!=='visible'&&cs.display!=='inline'){bad.push('status text cut off in '+name(e)+' ('+t.slice(0,40)+')');continue;}
  const r=e.getBoundingClientRect(),td=e.closest('td');if(td){const q=td.getBoundingClientRect();if(r.right>q.right+1){bad.push('status text runs past its column in '+name(e)+' ('+t.slice(0,40)+')');}}}
 return [...new Set(bad)];
});}
// layoutAt runs apartControls at the window sizes the owner uses (1024x768,
// 1366x768, 1920x1080, and the wide 2300 and 2560 px windows where a row of
// seven host settings fits on one line) and fails on anything apart, touching
// or out of line; SIMM_SWEEP only lists it. Field rows line up a frame or two
// after a resize (alignFieldRow runs from a ResizeObserver), so it looks again
// for up to 1.5 seconds before failing.
async function layoutAt(f,label){const v=f.page.viewportSize();for(const size of [{width:1008,height:690},{width:1350,height:690},{width:1904,height:1000},{width:2300,height:1200},{width:2560,height:1369}]){await f.page.setViewportSize(size);await f.page.waitForTimeout(150);const both=async()=>[...await apartControls(f.page),...await crampedControls(f.page)];let apart=await both();for(let i=0;apart.length&&i<10;i++){await f.page.waitForTimeout(150);apart=await both();}
 if(process.env.SIMM_SWEEP){if(apart.length){console.log('APART',label,size.width,apart.join('; '));}if(size.width>1900){await f.page.screenshot({path:process.env.SIMM_SWEEP+'/'+label.replace(/\W+/g,'-')+'.png',fullPage:true});}}else{assert.deepEqual(apart,[],label+' at '+size.width+'x'+size.height+': '+apart.join('; '));}}await f.page.setViewportSize(v);}
async function openReads(f){const t=f.page.locator('#vmReadBarToggle');if(await t.isVisible()&&await f.page.locator('#vmReadPanels').isHidden()){await t.click();}}
// Lists are one line per row; the picked row's details are in the pane
// pinned under the list (rule 135). mpPick and asPick pick a row and wait
// for the pane to show it.
async function mpPick(f,name){await f.page.locator('#mpRows tr[data-dp-id]').filter({hasText:name}).first().locator('td').nth(1).click();await f.page.waitForFunction(n=>{const t=document.querySelector('#mpPane .dp-title');return t&&t.textContent===n;},name,{timeout:15000});return f.page.locator('#mpPane');}
async function asPick(f,key){await f.page.locator('#asRows tr[data-as-key="'+key+'"] td').nth(1).click();await f.page.waitForFunction(k=>{const r=document.querySelector('#asRows tr.dp-selected');return r&&r.getAttribute('data-as-key')===k;},key,{timeout:15000});return f.page.locator('#asPane');}
// Opens the shown tool's About (rule 142), where its description and explaining notes live.
// Migration plans' cutover options open in their own window (rule 164).
async function mpCutForm(f,open=true){const isOpen=await f.page.evaluate(()=>!!document.querySelector('#mpCutForm').open);if(open&&!isOpen){await f.page.locator('#mpCutOpen').click();await f.page.waitForFunction(()=>document.querySelector('#mpCutForm').open);}if(!open&&isOpen){await f.page.locator('#mpCutDismiss').click();await f.page.waitForFunction(()=>!document.querySelector('#mpCutForm').open);}}
// Opens the cutover window until fn is true in it (a new confirmation style takes a poll to arrive).
async function mpCutStyle(f,fn){for(let i=0;i<60;i++){await mpCutForm(f);if(await f.page.evaluate(fn)){return;}await mpCutForm(f,false);await f.page.waitForTimeout(250);}throw new Error('the cutover window never showed the new confirmation style');}
// inlineActionForms (rule 164) lists the options of an action shown inside a list instead of its own
// window: a confirmation (typed field or tick box) or a date and time field that is visible inside a
// list area (.dock-list, its bars, a details pane, a status area of a wizard) and not in a dialog.
// Tool setup forms that live there on purpose carry data-setup-form.
function inlineActionForms(page){return page.evaluate(()=>{
  const out=[],areas='.dock-list,.dock-bar,.dock-top,.dp-pane,.nw-status-actions,.rp-details,.sq-cut';
  const shown=e=>!!(e.offsetParent||e.getClientRects().length)&&getComputedStyle(e).visibility!=='hidden';
  for(const e of document.querySelectorAll('input[data-cfm-tick],input[type=datetime-local],input[type=text],input:not([type])')){
    if(!shown(e)||e.closest('dialog')||e.closest('[data-setup-form]')||!e.closest(areas)){continue;}
    const typed=e.type!=='checkbox'&&e.type!=='datetime-local';if(typed&&!e._cfm&&!(e.parentNode&&e.parentNode.querySelector&&e.closest('label')&&/to confirm/i.test(e.closest('label').textContent))){continue;}
    out.push((e.id||e.name||e.type)+' in '+(e.closest(areas).id||e.closest(areas).className));
  }
  return out;});}
async function aboutOpen(f){const b=f.page.locator('.tool-pane.active .card-header .info-toggle:visible').first();if(await b.getAttribute('aria-expanded')!=='true'){await b.click();}}
async function goTool(f,id){await f.page.keyboard.press(discoveryTools.includes(id)?'Alt+1':'Alt+5');await f.page.locator('[data-tool="'+id+'"]').click();}
// Prepare and fix up is a wizard: pick a machine card, or open a step from its step bar.
async function pfPick(f,mode){await f.page.locator('#pfStepper [data-pf-go="0"]').click();await f.page.locator('[data-pf-mode="'+mode+'"]').click();await f.page.locator('#pfNext').click();}
async function pfStep(f,i){await f.page.locator('#pfStepper [data-pf-go="'+i+'"]').click();}
// The VMware and Hyper-V inventory: open an item from the tree, and read the tree as 'level label' lines.
// HTML5 drag and drop with real mouse steps (locator.dragTo misses the drop on scrolled pages).
async function dragTo(f,from,to){const a=await f.page.locator(from).boundingBox(),b=await f.page.locator(to).boundingBox();await f.page.mouse.move(a.x+5,a.y+5);await f.page.mouse.down();await f.page.mouse.move(a.x+30,a.y+30,{steps:5});await f.page.mouse.move(b.x+5,b.y+5,{steps:10});await f.page.mouse.up();}
async function openVm(f,id){await f.page.locator('#vmInvTree li[data-inv-id="vm:'+id+'"] > .vm-inv-row').click();}
async function openTree(f,label){await f.page.locator('#vmInvTree li.vm-inv-item > .vm-inv-row').filter({has:f.page.locator('.vm-inv-label',{hasText:new RegExp('^'+label.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')+'$')})}).first().click();}
async function treeLines(f){return f.page.locator('#vmInvTree li.vm-inv-item').evaluateAll(list=>list.map(li=>li.getAttribute('aria-level')+' '+li.querySelector('.vm-inv-label').textContent));}
// A details pane's action rows (.dp-actions) live in its Tasks column; viaTask
// clicks the Tasks entry of the hidden button sel names.
const viaTask=async(f,sel)=>{const b=f.page.locator(sel).first();await b.waitFor({state:'attached'});const [l,pane]=await b.evaluate(x=>[x.textContent.trim(),x.closest('.dp-pane').id]);await f.page.locator('#'+pane+' .dp-tasks .dp-task[data-label="'+l.replace(/"/g,'\\"')+'"]').click();};
// Migration plans' plans are in a dropdown (#mpPlanPick opens #mpPlanMenu).
const planMenu=async f=>{if(await f.page.locator('#mpPlanMenu').isHidden()){await f.page.locator('#mpPlanPick').click();}await f.page.locator('#mpPlanMenu').waitFor({state:'visible'});};
const planPick=async(f,id)=>{await planMenu(f);await f.page.locator(id==='*'?'#mpAllPlans':'#mpPlanMenu [data-mp-plan="'+id+'"]').click();await f.page.locator('#mpPlanMenu').waitFor({state:'hidden'});};
const readmeShot=async(f,name)=>{if(!process.env.SIMM_README_SHOTS){return;}const v=f.page.viewportSize();await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement&&document.activeElement.blur());await f.page.waitForTimeout(200);await f.page.screenshot({path:process.env.SIMM_README_SHOTS+'/'+name});await f.page.setViewportSize(v);};
// SIMM_SHARD=i/n runs every n-th top-level check (CI splits the run across
// machines); a check inside a check or a group always runs with its parent.
const shardOf=/^(\d+)\/(\d+)$/.exec(process.env.SIMM_SHARD||'');let shardTop=0,shardDepth=0;
function shardPicked(){if(!shardOf||shardDepth>0){return true;}return shardTop++%Number(shardOf[2])===Number(shardOf[1])-1;}
async function inShard(fn){shardDepth++;try{await fn();}finally{shardDepth--;}}
async function group(fn){if(shardPicked()){await inShard(fn);}}
async function check(name,fn){if(process.env.SIMM_CHECK&&!name.includes(process.env.SIMM_CHECK)){return;}if(!shardPicked()){return;}await inShard(fn);report.checks.push({name,result:'passed'});console.log('PASS: '+name);}
(async()=>{const browser=await chromium.launch(executable?{executablePath:executable,headless:true,args:['--no-sandbox']}:{channel:'msedge',headless:true});try{
 await check('Published 3.2.9 reproduces unstyled cards and an inventory checkbox that cannot be deselected',async()=>{const f=await fixture(browser,true);try{
  assert.equal(await f.page.locator('.category-check').first().evaluate(e=>getComputedStyle(e).borderTopStyle),'none');
  const dhcp=f.page.locator('input[data-inventory][value=DHCP]');await dhcp.uncheck().catch(()=>{});assert(await dhcp.isChecked());
 }finally{await f.close();}});
 await check('Published 3.2.9 reproduces log scroll jumps and an unlocked event-history field during collection',async()=>{const f=await fixture(browser,true);try{
  await f.page.locator('#tabButtonCollection').click();for(let i=0;i<100;i++)f.logs.push('[INFO] Old message '+i);await f.page.waitForTimeout(1100);
  await f.page.locator('#logView').evaluate(e=>e.scrollTop=0);f.logs.push('[INFO] New message');await f.page.waitForTimeout(1100);assert(await f.page.locator('#logView').evaluate(e=>e.scrollTop>0));
  f.state.running=true;f.state.status='running';await f.page.waitForTimeout(1100);assert(await f.page.locator('#eventDays').isEnabled());
 }finally{await f.close();}});
 await group(async()=>{const f=await fixture(browser);try{
  await check('Selected cards have real borders, profile state and scope summary',async()=>{
   assert.equal(await f.page.locator('.category-check').first().evaluate(e=>getComputedStyle(e).borderTopStyle),'solid');
   assert.equal(await f.page.locator('#presetMaximum').getAttribute('aria-pressed'),'true');assert((await f.page.locator('#selectionSummary').textContent()).includes('34 inventory categories / 12'));
   await f.page.screenshot({path:out+'/setup-desktop.png'});
  });
  await check('Deselecting inventory clears its dependent export, selecting export restores inventory',async()=>{
   await f.page.locator('input[data-inventory][value=DHCP]').uncheck();assert(!await f.page.locator('input[data-export][value=DHCP]').isChecked());
   await f.page.locator('#exportPanel').evaluate(e=>e.open=true);await f.page.locator('input[data-export][value=DHCP]').check();assert(await f.page.locator('input[data-inventory][value=DHCP]').isChecked());
  });
  await check('Category search uses descriptions, opens exports and preserves every selection',async()=>{
   const before=await f.page.locator('input[data-inventory]:checked').count();await f.page.locator('#scopeSearch').fill('RADIUS');
   assert.equal(await f.page.locator('.category-check:visible').count(),2);assert(await f.page.locator('#exportPanel').evaluate(e=>e.open));
   assert.equal(await f.page.locator('input[data-inventory]:checked').count(),before);await f.page.locator('#scopeSearch').fill('nothing-matches-this');assert(await f.page.locator('#scopeEmpty').isVisible());await f.page.locator('#scopeSearchClear').click();
  });
  await check('Presets and saved choices survive page reopen without persisting sensitive consent',async()=>{
   await f.page.locator('#presetCore').click();await f.page.locator('#saveChoicesButton').click();await f.page.waitForFunction(()=>document.querySelector('#preferencesStatus').textContent.includes('saved for'));
   assert.equal(f.saved.options.inventoryCategories.length,12);assert.equal(f.saved.options.exportCategories.length,0);
   await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#preferencesStatus').textContent==='Saved choices restored');assert.equal(await f.page.locator('#profileName').textContent(),'Core server');
   await f.page.locator('#exportPanel').evaluate(e=>e.open=true);await f.page.locator('input[data-export][value=NPS]').check();await f.page.locator('#includeSensitive').check();await f.page.locator('#saveChoicesButton').click();await f.page.waitForFunction(()=>document.querySelector('#preferencesStatus').textContent.includes('saved for'));
   await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#preferencesStatus').textContent==='Saved choices restored');assert(!await f.page.locator('#includeSensitive').isChecked());assert(!await f.page.locator('input[data-export][value=NPS]').isChecked());
  });
  await check('Inline path, empty-scope, fractional-days and NPS validation sends no start request or modal',async()=>{
   await f.page.locator('#outputPath').fill('relative');await f.page.locator('#startButton').click();assert((await f.page.locator('#appNotice').textContent()).includes('absolute'));
   await f.page.locator('#outputPath').fill('C:\\Reports');await f.page.locator('#presetClear').click();await f.page.locator('#startButton').click();assert((await f.page.locator('#appNotice').textContent()).includes('at least one'));
   await f.page.locator('#presetInventory').click();await f.page.locator('#eventDays').fill('1.5');await f.page.locator('#startButton').click();assert((await f.page.locator('#appNotice').textContent()).includes('whole number'));
   await f.page.locator('#eventDays').fill('30');await f.page.locator('#exportPanel').evaluate(e=>e.open=true);await f.page.locator('input[data-export][value=NPS]').check();await f.page.locator('#startButton').click();assert((await f.page.locator('#appNotice').textContent()).includes('NPS'));assert.equal(f.started.length,0);assert.deepEqual(f.dialogs,[]);
  });
  await check('Rejected collection keeps log and choices and reports the error inline',async()=>{
   await f.page.locator('#presetCore').click();f.logs.push('[INFO] Existing diagnostic detail');await f.page.waitForTimeout(1100);f.reject();await f.page.locator('#startButton').click();await f.page.waitForFunction(()=>document.querySelector('#appNotice').textContent.includes('not writable'));assert((await f.page.locator('#logView').textContent()).includes('Existing diagnostic'));assert.equal(await f.page.locator('#profileName').textContent(),'Core server');assert.deepEqual(f.dialogs,[]);
  });
  await check('Application tabs support arrow keys, Home and End with correct selection semantics',async()=>{
   await f.page.locator('#tabButtonDiscovery').focus();await f.page.keyboard.press('ArrowRight');assert.equal(await f.page.locator('#tabButtonCollection').getAttribute('aria-selected'),'true');await f.page.keyboard.press('End');assert.equal(await f.page.locator('#tabButtonMigration').getAttribute('aria-selected'),'true');await f.page.keyboard.press('ArrowLeft');assert.equal(await f.page.locator('#tabButtonRestore').getAttribute('aria-selected'),'true');await f.page.keyboard.press('ArrowLeft');assert.equal(await f.page.locator('#tabButtonReport').getAttribute('aria-selected'),'true');await f.page.keyboard.press('Home');assert.equal(await f.page.locator('#tabButtonDiscovery').getAttribute('aria-selected'),'true');assert.equal(await f.page.locator('.tab-button').count(),5,'five top tabs');
  });
  await check('Log search and severity filters retain all received text and safely render markup',async()=>{
   await f.page.locator('#tabButtonCollection').click();f.logs.push('[WARN] DNS slow','[ERROR] Access denied','[INFO] <img src=x onerror=alert(1)>');for(let i=0;i<100;i++)f.logs.push('[INFO] Row '+i);await f.page.waitForTimeout(1100);
   await f.page.locator('#logLevel').selectOption('issues');assert.equal(await f.page.locator('[data-log-line]:visible').count(),2);await f.page.locator('#logSearch').fill('denied');assert.equal(await f.page.locator('[data-log-line]:visible').count(),1);assert.equal(await f.page.locator('#logView img').count(),0);await f.page.locator('#logSearch').fill('');await f.page.locator('#logLevel').selectOption('all');assert.equal(await f.page.locator('[data-log-line]').count(),f.logs.length);
  });
  await check('Inspecting older log messages pauses live follow; resuming follows new output',async()=>{
   await f.page.locator('#followLog').check();await f.page.locator('#logView').evaluate(e=>e.scrollTop=0);await f.page.waitForTimeout(120);assert(!await f.page.locator('#followLog').isChecked());f.logs.push('[ERROR] Latest diagnostic');await f.page.waitForTimeout(1100);assert.equal(await f.page.locator('#logView').evaluate(e=>e.scrollTop),0);await f.page.locator('#followLog').check();assert(await f.page.locator('#logView').evaluate(e=>e.scrollHeight-e.scrollTop-e.clientHeight<5));
   await f.page.screenshot({path:out+'/collection-desktop.png'});
   await f.page.locator('#clearLogButton').click();assert.equal(await f.page.locator('[data-log-line]').count(),0);assert.equal(f.logs.length,105);
  });
  await check('Small windows retain visible Start and Save actions without horizontal page overflow',async()=>{
   await goTool(f,'server');await f.page.locator('#dismissNotice').click();
   for(const size of [{width:800,height:600},{width:390,height:844}]){await f.page.setViewportSize(size);await f.page.waitForTimeout(100);const box=await f.page.locator('#startButton').boundingBox();assert(box&&box.y>=0&&box.y+box.height<=size.height);assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));await f.page.screenshot({path:out+'/setup-'+size.width+'.png'});}
  });
  await check('ACL timeout validates and persists without allowing unbounded exports',async()=>{
   await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#exportPanel').evaluate(e=>e.open=true);await f.page.locator('#aclExportTimeout').fill('0');await f.page.locator('#saveChoicesButton').click();assert((await f.page.locator('#appNotice').textContent()).includes('30 to 3600'));
   await f.page.locator('#aclExportTimeout').fill('240');await f.page.locator('#saveChoicesButton').click();await f.page.waitForFunction(()=>document.querySelector('#preferencesStatus').textContent.includes('saved for'));assert.equal(f.saved.options.aclExportTimeoutSeconds,240);
   await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#preferencesStatus').textContent==='Saved choices restored');assert.equal(await f.page.locator('#aclExportTimeout').inputValue(),'240');
  });
  await check('Running state locks all collection settings, including event history',async()=>{
   await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#presetInventory').click();f.state.running=true;f.state.status='running';await f.page.waitForTimeout(1100);assert(await f.page.locator('#eventDays').isDisabled());assert(await f.page.locator('#aclExportTimeout').isDisabled());assert(await f.page.locator('#saveChoicesButton').isDisabled());assert(await f.page.locator('#startButton').isDisabled());assert.deepEqual(f.dialogs,[]);
  });
  await check('ACL heartbeat shows escaped share, elapsed limit and run-scoped skip without blocking Cancel',async()=>{
   f.state.runId='synthetic-run';f.state.aclExport={runId:'synthetic-run',state:'Running',shareIndex:1,shareCount:3,shareName:'<img src=x onerror=alert(1)>',elapsedSeconds:15,timeoutSeconds:120};await f.page.waitForTimeout(1100);
   assert(await f.page.locator('#aclExportPanel').isVisible());assert((await f.page.locator('#aclExportDetails').textContent()).includes('15s / 120s'));assert.equal(await f.page.locator('#aclExportPanel img').count(),0);assert(await f.page.locator('#cancelButton').isEnabled());await f.page.screenshot({path:out+'/acl-progress.png'});
   await f.page.locator('#skipACLButton').click();await f.page.waitForTimeout(100);assert.deepEqual(f.skipRequests,[{expectedRunId:'synthetic-run'}]);assert(await f.page.locator('#skipACLButton').isDisabled());assert(await f.page.locator('#cancelButton').isEnabled());
   f.state.aclExport.state='Skipped';f.state.aclExport.incomplete=true;await f.page.waitForTimeout(1100);assert((await f.page.locator('#aclExportTitle').textContent()).includes('incomplete'));assert(!await f.page.locator('#skipACLButton').isVisible());
   f.state.aclExport.state='Idle';await f.page.waitForTimeout(1100);assert((await f.page.locator('#aclExportTitle').textContent()).includes('incomplete'));
   f.state.running=false;f.state.status='success';await f.page.waitForTimeout(1100);await f.page.locator('#tabButtonCollection').click();assert((await f.page.locator('#aclExportTitle').textContent()).includes('incomplete'));
   f.state.runId='new-run';f.state.running=true;f.state.status='running';await f.page.waitForTimeout(1100);assert(!await f.page.locator('#aclExportPanel').isVisible());assert.deepEqual(f.dialogs,[]);
  });
 }finally{await f.close();}});
 await check('Grouped categories show per-group counts, toggle whole groups and hide empty groups while searching',async()=>{const f=await fixture(browser);try{
  assert.equal(await f.page.locator('.category-group').count(),5);assert.equal(await f.page.locator('input[data-inventory]').count(),34);
  const platform=f.page.locator('.category-group[data-group=platform]');assert.equal(await platform.locator('[data-group-count]').textContent(),'8 of 8 selected');
  await platform.locator('[data-group-toggle]').click();assert.equal(await platform.locator('input:checked').count(),0);assert.equal(await platform.locator('[data-group-toggle]').textContent(),'Select all');assert.equal(await f.page.locator('input[data-inventory]:checked').count(),26);
  const identity=f.page.locator('.category-group[data-group=identity]');await identity.locator('[data-group-toggle]').click();assert(!await f.page.locator('input[data-export][value=DHCP]').isChecked(),'clearing a group clears dependent exports');
  await identity.locator('[data-group-toggle]').click();assert.equal(await identity.locator('input:checked').count(),7);assert.equal(await f.page.locator('#profileName').textContent(),'Custom scope');
  assert(await f.page.locator('input[data-inventory][value=IIS]').evaluate(e=>e.closest('.category-check').classList.contains('has-export')),'untouched IIS export still marked');
  assert(!await f.page.locator('input[data-inventory][value=DHCP]').evaluate(e=>e.closest('.category-check').classList.contains('has-export')),'cleared DHCP export is unmarked');
  await f.page.locator('#scopeSearch').fill('RADIUS');assert.equal(await f.page.locator('#inventoryCategories .category-group:visible').count(),1);
  await f.page.locator('#scopeSearch').press('Escape');assert.equal(await f.page.locator('#scopeSearch').inputValue(),'');assert.equal(await f.page.locator('#inventoryCategories .category-group:visible').count(),5);
  f.state.running=true;f.state.status='running';await f.page.waitForTimeout(1100);assert(await platform.locator('[data-group-toggle]').isDisabled());
 }finally{await f.close();}});
 await check('Revert restores the last saved choices and only appears with unsaved changes',async()=>{const f=await fixture(browser);try{
  assert(!await f.page.locator('#revertChoicesButton').isVisible());
  await f.page.locator('#presetCore').click();assert(!await f.page.locator('#revertChoicesButton').isVisible(),'nothing saved yet');
  await f.page.keyboard.press('Control+s');await f.page.waitForFunction(()=>document.querySelector('#preferencesStatus').textContent.includes('saved for'));assert.equal(f.saveCalls,1);await f.page.waitForTimeout(1100);
  await f.page.locator('#presetMaximum').click();await f.page.locator('#outputPath').fill('D:\\Elsewhere');assert(await f.page.locator('#revertChoicesButton').isVisible());
  await f.page.locator('#revertChoicesButton').click();assert.equal(await f.page.locator('#profileName').textContent(),'Core server');assert.equal(await f.page.locator('#outputPath').inputValue(),'C:\\Reports');
  assert.equal(await f.page.locator('#preferencesStatus').textContent(),'Saved choices restored');assert(!await f.page.locator('#revertChoicesButton').isVisible());assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Log issue counts, next issue, clickable metrics and copy work on the received log',async()=>{const f=await fixture(browser);try{
  await f.context.grantPermissions(['clipboard-read','clipboard-write']);await f.page.locator('#tabButtonCollection').click();
  assert(await f.page.locator('#nextIssueButton').isDisabled());assert(await f.page.locator('#copyLogButton').isDisabled());
  f.logs.push('[INFO] Start','[WARN] DNS slow','[INFO] Middle','[ERROR] Access denied','[INFO] End');await f.page.waitForTimeout(1100);
  assert.equal(await f.page.locator('#logLevel option[value=issues]').textContent(),'Warnings and errors (2)');assert.equal(await f.page.locator('#logLevel option[value=error]').textContent(),'Errors only (1)');
  await f.page.locator('#nextIssueButton').click();assert.equal(await f.page.locator('#logView .log-focus').textContent(),'[WARN] DNS slow');assert(!await f.page.locator('#followLog').isChecked());
  await f.page.locator('#logView').focus();await f.page.keyboard.press('n');assert.equal(await f.page.locator('#logView .log-focus').textContent(),'[ERROR] Access denied');
  await f.page.locator('#nextIssueButton').click();assert.equal(await f.page.locator('#logView .log-focus').textContent(),'[WARN] DNS slow','wraps around');
  await f.page.locator('.metric-action[data-log-filter=error]').click();assert.equal(await f.page.locator('#logLevel').inputValue(),'error');assert.equal(await f.page.locator('[data-log-line]:visible').count(),1);
  await f.page.locator('#copyLogButton').click();await f.page.waitForFunction(()=>document.querySelector('#copyLogButton').textContent.startsWith('Copied'));assert.equal(await f.page.evaluate(()=>navigator.clipboard.readText()),'[ERROR] Access denied');
  await f.page.locator('#logLevel').selectOption('all');await f.page.locator('#copyLogButton').click();await f.page.waitForTimeout(100);assert.equal((await f.page.evaluate(()=>navigator.clipboard.readText())).split('\r\n').length,5);
 }finally{await f.close();}});
 await check('Window title reports progress and completion while keeping the native window-match name',async()=>{const f=await fixture(browser);try{
  assert.equal(await f.page.title(),'Server Inventory and Migration Manager');
  f.state.running=true;f.state.status='running';f.state.progress=42;await f.page.waitForTimeout(1100);assert.equal(await f.page.title(),'42% Collecting \u2014 Server Inventory and Migration Manager');
  f.state.running=false;f.state.status='success';f.state.packagePath='C:\\Reports\\SRV';f.state.zipPath='C:\\Reports\\SRV.zip';await f.page.waitForTimeout(1100);
  const title=(await f.page.title()).toLowerCase();assert(title.includes('server inventory and migration manager')&&title.startsWith('collection complete'));
  await f.page.locator('#tabButtonCollection').click();await f.page.locator('#openPackageButton').click();await f.page.locator('#showZipButton').click();await f.page.waitForTimeout(100);assert.deepEqual(f.opens,['folder','zip']);
 }finally{await f.close();}});
 await check('Keyboard shortcuts switch tabs, focus search, show help and start collection',async()=>{const f=await fixture(browser);try{
  await f.page.keyboard.press('Alt+2');assert.equal(await f.page.locator('#tabButtonCollection').getAttribute('aria-selected'),'true');
  await f.page.keyboard.press('/');assert.equal(await f.page.evaluate(()=>document.activeElement.id),'logSearch');
  await f.page.keyboard.press('Alt+1');await f.page.keyboard.press('Control+k');assert.equal(await f.page.evaluate(()=>document.activeElement.id),'scopeSearch');
  await f.page.locator('#serverName').click();await f.page.keyboard.press('Shift+?');assert(await f.page.locator('#shortcutsDialog').isVisible());await f.page.keyboard.press('Escape');assert(!await f.page.locator('#shortcutsDialog').isVisible());
  await f.page.locator('#shortcutsButton').click();assert(await f.page.locator('#shortcutsDialog').isVisible());await f.page.locator('#shortcutsClose').click();assert(!await f.page.locator('#shortcutsDialog').isVisible());
  await f.page.locator('#presetCore').click();await f.page.keyboard.press('Control+Enter');await f.page.waitForTimeout(1100);assert.equal(f.started.length,1);assert.equal(f.started[0].inventoryCategories.length,12);
  await f.page.keyboard.press('Alt+1');await f.page.keyboard.press('Control+Enter');await f.page.keyboard.press('Control+s');await f.page.waitForTimeout(300);assert.equal(f.started.length,1,'locked while running');assert.equal(f.saveCalls,0);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Report search: Enter steps to next match, Shift+Enter and F3 navigate, Escape clears',async()=>{const f=await fixture(browser);try{
  Object.assign(f.state,{loadedReportAvailable:true,loadedReportSerial:1,loadedReportName:'SRV-DEMO-01',loadedReportPath:'Synthetic'});await f.page.waitForTimeout(1100);
  await f.page.locator('#tabButtonReport').click();await f.page.frameLocator('#reportFrame').locator('section').waitFor();
  const input=f.page.locator('#viewerSearchInput');await input.fill('alpha');await input.press('Enter');await f.page.waitForFunction(()=>document.querySelector('#viewerSearchStatus').textContent==='Match 1 of 3.');
  await input.press('Enter');assert.equal(await f.page.locator('#viewerSearchStatus').textContent(),'Match 2 of 3.');
  await input.press('Shift+Enter');assert.equal(await f.page.locator('#viewerSearchStatus').textContent(),'Match 1 of 3.');
  await f.page.keyboard.press('F3');assert.equal(await f.page.locator('#viewerSearchStatus').textContent(),'Match 2 of 3.');
  await input.fill('beta');await input.press('Enter');assert.equal(await f.page.locator('#viewerSearchStatus').textContent(),'Match 1 of 1.');
  await input.press('Escape');assert.equal(await input.inputValue(),'');assert.equal(await f.page.frameLocator('#reportFrame').locator('mark').count(),0);
 }finally{await f.close();}});
 await check('Accepted collection submits the selected scope once and keeps start/save locked',async()=>{const f=await fixture(browser);try{
  await f.page.locator('#presetCore').click();await f.page.locator('#startButton').click();await f.page.waitForTimeout(1100);assert.equal(f.started.length,1);assert.equal(f.started[0].inventoryCategories.length,12);assert.equal(f.started[0].exportCategories.length,0);assert(await f.page.locator('#tabCollection').isVisible());assert(await f.page.locator('#startButton').isDisabled());assert(await f.page.locator('#saveChoicesButton').isDisabled());assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Update bar stays hidden unless an update exists; routine status lives in Help > About and updates',async()=>{const f=await fixture(browser);try{
  assert(!await f.page.locator('#updateBanner').isVisible());assert(!await f.page.locator('#updateCheckButton').isVisible());
  for(const update of [{status:'idle',title:'Update status not yet verified',message:'Waiting.',canCheck:true},{status:'checking',title:'Checking for updates',message:'Installed',checking:true},{status:'offline',title:'Offline or connection unavailable',message:'No network.',canCheck:true},{status:'cooldown',title:'Update checks paused',message:'Retry later.',canCheck:true}]){f.state.update=update;await f.page.waitForTimeout(1100);assert(!await f.page.locator('#updateBanner').isVisible(),update.status);}
  await f.page.locator('#helpMenuButton').click();assert(await f.page.locator('#helpMenuList').isVisible());await f.page.keyboard.press('Escape');assert(!await f.page.locator('#helpMenuList').isVisible());
  await f.page.locator('#helpMenuButton').focus();await f.page.keyboard.press('ArrowDown');assert.equal(await f.page.evaluate(()=>document.activeElement.id),'helpCheckUpdates');await f.page.keyboard.press('ArrowDown');await f.page.keyboard.press('Enter');assert(await f.page.locator('#shortcutsDialog').isVisible());await f.page.locator('#shortcutsClose').click();
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpAbout').click();assert((await f.page.locator('#aboutUpdateTitle').textContent()).includes('Update checks paused'));assert(await f.page.locator('#updateCheckButton').isVisible());assert(!await f.page.locator('#aboutShowUpdate').isVisible());
  f.state.update={status:'available',title:'Update available',message:'Installed 3.2.10. Latest 99.0.0.',latestVersion:'99.0.0',available:true,canCheck:true,canDownload:true,notes:['First note']};await f.page.waitForTimeout(1100);
  assert(await f.page.locator('#aboutShowUpdate').isVisible());await f.page.locator('#aboutShowUpdate').click();assert(!await f.page.locator('#aboutDialog').isVisible());assert(await f.page.locator('#updateBanner').isVisible());assert.equal(await f.page.evaluate(()=>document.activeElement.id),'updateDownloadButton');
  f.state.update={...f.state.update,status:'error',title:'Update download failed',message:'Hash mismatch.'};await f.page.waitForTimeout(1100);assert(await f.page.locator('#updateBanner').isVisible());assert((await f.page.locator('#updateBanner').getAttribute('class')).includes('error'));
  // A failed install names itself, gives the reason and the manual fallback, and offers Try again instead of looping silently.
  f.state.update={status:'ready',title:'Update ready',message:'Installed 3.2.35. Version 3.2.36 is downloaded and verified.',available:true,canInstall:true,canDownload:true,installFailed:true,notice:'Version 3.2.36 was not installed. The installed executable could not be replaced because another program held it open or access was denied. To install it by hand, close this application and copy C:\\Ready\\x.exe over C:\\Tools\\x.exe.'};await f.page.waitForTimeout(1100);
  assert(await f.page.locator('#updateBanner').isVisible());assert((await f.page.locator('#updateBanner').getAttribute('class')).includes('warning'));assert.equal(await f.page.locator('#updateTitle').textContent(),'Update not installed');assert(/could not be replaced.*To install it by hand/.test(await f.page.locator('#updateStatus').textContent()));assert.equal(await f.page.locator('#updateInstallButton').textContent(),'Try again');
  f.state.update={...f.state.update,installFailed:false,notice:''};await f.page.waitForTimeout(1100);assert.equal(await f.page.locator('#updateInstallButton').textContent(),'Install and restart');assert.equal(await f.page.locator('#updateTitle').textContent(),'Update ready');
  f.state.update={status:'current',title:'Up to date',message:'Installed.',canCheck:true};await f.page.waitForTimeout(1100);assert(!await f.page.locator('#updateBanner').isVisible());assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Fluid density: text and spacing are full size on a 1440p screen, smaller at 1080p and smaller windows, and never below 10.5 px',async()=>{const f=await fixture(browser);try{
  const read=()=>f.page.evaluate(()=>{const cs=s=>getComputedStyle(document.querySelector(s));return {body:parseFloat(cs('body').fontSize),pad:parseFloat(cs('.card-body').paddingTop),tab:document.querySelector('.tab-button').getBoundingClientRect().height,small:Array.from(document.querySelectorAll('body *')).filter(e=>e.offsetParent&&Array.from(e.childNodes).some(x=>x.nodeType===3&&x.nodeValue.trim())&&parseFloat(getComputedStyle(e).fontSize)<10.5).length};});
  await f.page.setViewportSize({width:2560,height:1369});await f.page.waitForTimeout(100);const big=await read();
  assert(Math.abs(big.body-14)<0.05,'body text is 14 px on a 1440p screen, got '+big.body);
  await f.page.setViewportSize({width:1904,height:1000});await f.page.waitForTimeout(100);const hd=await read();
  assert(hd.body<12&&hd.body>=11,'body text shrinks at 1080p, got '+hd.body);assert(hd.pad<big.pad*0.8,'padding shrinks at 1080p: '+hd.pad+' vs '+big.pad);assert(hd.tab<big.tab,'tabs get shorter at 1080p');
  await f.page.setViewportSize({width:2384,height:1000});await f.page.waitForTimeout(100);const wideShort=await read();assert(wideShort.body<=hd.body+0.01,'a short window scales by its height');
  await f.page.setViewportSize({width:2240,height:1300});await f.page.waitForTimeout(100);const mid=await read();assert(mid.body>hd.body&&mid.body<big.body,'the scale is fluid between 1080p and 1440p, got '+mid.body);
  for(const size of [{width:1904,height:1000},{width:1350,height:690},{width:1008,height:690},{width:784,height:522}]){await f.page.setViewportSize(size);await f.page.waitForTimeout(100);assert.equal((await read()).small,0,'text below 10.5 px at '+size.width+'x'+size.height);}
 }finally{await f.close();}});
 await check('Nothing is cut off: every tool and every New migration screen at 1024x768, 1366x768 and 1920x1080 scrolls instead of clipping, and Back and Next stay in view',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:true,volumes:[{path:'C:\\ClusterStorage\\Volume1',freeBytes:1099511627776,totalBytes:2199023255552,csv:true}]}});
  // Tools whose lists can be long get enough rows to be taller than the window.
  f.hostArchive.records=[...Array(30).keys()].map(i=>({key:'vsphere|vc01.example.com|host|esx'+i,kind:'host',platform:'vsphere',server:'vc01.example.com',serverType:'vCenter Server',name:'esx'+i+'.example.com',status:'present',firstSeen:'2026-11-20T10:00:00Z',lastSeen:'2026-11-30T10:00:00Z',managementIp:'192.0.2.'+(10+i)+'/24',model:'Example Systems R750',nics:4,nicsRead:true,datastores:1,vms:2,buildable:true}));
  f.hostArchive.full['vsphere|vc01.example.com|host|esx0']={key:'vsphere|vc01.example.com|host|esx0',kind:'host',platform:'vsphere',server:'vc01.example.com',serverType:'vCenter Server',name:'esx0.example.com',firstSeen:'2026-11-20T10:00:00Z',lastSeen:'2026-11-30T10:00:00Z',host:{name:'esx0.example.com',details:{physicalNics:[0,1,2,3,4,5].map(i=>({device:'vmnic'+i,mac:'00:50:56:a1:00:0'+i,speedMb:10000,switch:'vSwitch0',driver:'ixgben'})),defaultGateway:'192.0.2.1',dnsServers:['192.0.2.10']}},datastores:[0,1,2,3].map(i=>({name:'LUN0'+i,type:'VMFS',capacityBytes:2199023255552}))};
  // A box that hides overflow while its content is taller than it is cuts
  // content off; so does a panel that runs past the bottom of the window
  // when the page itself cannot scroll. One-line ellipsis and line clamps
  // are deliberate and left alone.
  const clipped=()=>f.page.evaluate(()=>{
   const bad=[],H=innerHeight,doc=document.scrollingElement||document.documentElement,pageScrolls=doc.scrollHeight>H+1&&getComputedStyle(doc).overflowY!=='hidden'&&getComputedStyle(document.body).overflowY!=='hidden';
   const name=e=>e.tagName.toLowerCase()+(e.id?'#'+e.id:'')+(typeof e.className==='string'&&e.className?'.'+e.className.trim().split(/\s+/).slice(0,2).join('.'):'');
   const root=document.querySelector('.tab-panel.active');if(!root){return ['no active tab'];}
   for(const e of [root,...root.querySelectorAll('*')]){
    const cs=getComputedStyle(e);if(cs.display==='none'||cs.visibility==='hidden'||!e.getClientRects().length){continue;}
    const r=e.getBoundingClientRect();if(r.width<2||r.height<24){continue;}
    if(cs.whiteSpace==='nowrap'||cs.textOverflow==='ellipsis'||(cs.webkitLineClamp&&cs.webkitLineClamp!=='none')){continue;}
    if(/hidden|clip/.test(cs.overflowY)&&e.scrollHeight-e.clientHeight>2){bad.push(name(e)+' hides '+(e.scrollHeight-e.clientHeight)+' px');}
    // Content below the window that no scroll box can bring into view (a
    // panel that grew past the window instead of scrolling: Recorded hosts
    // on 3.4.9).
    if(!pageScrolls&&r.top<H-1&&r.bottom>H+1&&!/auto|scroll/.test(cs.overflowY)&&e.children.length===0){let scroller=false;for(let p=e.parentElement;p&&p!==document.body;p=p.parentElement){if(/auto|scroll/.test(getComputedStyle(p).overflowY)&&p.getBoundingClientRect().bottom<=H+1){scroller=true;break;}}if(!scroller){bad.push(name(e)+' runs '+Math.round(r.bottom-H)+' px past the window and cannot be scrolled to');}}
    if(!pageScrolls&&/auto|scroll/.test(cs.overflowY)&&r.bottom>H+1){let inner=false;for(let p=e.parentElement;p&&p!==document.body;p=p.parentElement){if(/auto|scroll/.test(getComputedStyle(p).overflowY)&&p.getBoundingClientRect().bottom<=H+1){inner=true;break;}}if(!inner){bad.push(name(e)+' runs '+Math.round(r.bottom-H)+' px past the window');}}
   }
   return [...new Set(bad)];
  });
  const inView=sel=>f.page.locator(sel).evaluate(e=>{const r=e.getBoundingClientRect();return r.width>0&&r.top>=0&&r.bottom<=innerHeight&&r.left>=0&&r.right<=innerWidth;});
  const sizes=[{width:1008,height:690},{width:1350,height:690},{width:1904,height:1000}];
  const migration=await f.page.locator('#migrationNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool')));
  const discovery=await f.page.locator('#discoveryNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool')));
  assert(discovery.includes('hosts'),'Discovery\'s tools are checked too');
  const all=[...discovery,...migration];
  // A hidden console window leaves its Consoles button showing; it must cover nothing.
  await f.page.evaluate(()=>{const b=document.getElementById('cnReopen');b.textContent='Consoles (3)';b.classList.remove('hidden');});
  const noCover=async label=>{const c=await coveredControls(f.page);assert.deepEqual(c,[],'a floating element covers a control in '+label+': '+c.join('; '));};
  const looks={};const seen=async size=>{const k=size.width+'x'+size.height;looks[k]=kindsSeen(looks[k]||{},await kindSignatures(f.page));};
  for(const size of sizes){await f.page.setViewportSize(size);
   for(const id of all){await goTool(f,id);await f.page.waitForTimeout(150);if(id==='hosts'){await f.page.waitForSelector('#haBody [data-ha-row]');if(!await f.page.locator('#haDetail .ha-detail').count()){await f.page.locator('#haBody [data-ha-open]').first().click();await f.page.waitForSelector('#haDetail .ha-detail');}}const inl=await inlineActionForms(f.page);assert.deepEqual(inl,[],'action options shown inside a list in '+id+' at '+size.width+': '+inl.join('; '));const bad=await clipped();assert.deepEqual(bad,[],id+' at '+size.width+'x'+size.height+': '+bad.join('; '));await noCover(id+' at '+size.width+'x'+size.height);await seen(size);const apart=await apartControls(f.page);const cramped=await crampedControls(f.page);if(process.env.SIMM_SWEEP){if(cramped.length){console.log('CRAMPED',id,size.width,cramped.join('; '));}}else{assert.deepEqual(cramped,[],'controls too close in '+id+' at '+size.width+'x'+size.height+': '+cramped.join('; '));}if(process.env.SIMM_SWEEP){if(size.width>1900){await f.page.screenshot({path:process.env.SIMM_SWEEP+'/'+id+'.png'});}if(apart.length){console.log('APART',id,size.width,apart.join('; '));}}else{assert.deepEqual(apart,[],'controls apart in '+id+' at '+size.width+'x'+size.height+': '+apart.join('; '));}}
   for(const tab of ['Collection','Report','Restore']){const b=f.page.locator('#tabButton'+tab);if(await b.count()){await b.click();await f.page.waitForTimeout(100);const bad=await clipped();assert.deepEqual(bad,[],tab+' at '+size.width+'x'+size.height+': '+bad.join('; '));await noCover(tab+' at '+size.width+'x'+size.height);}}
  }
  // Every New migration screen, including the tallest: Where with a cluster
  // and the steps of a way that continues in its own tool.
  const screens=async label=>{for(const size of sizes){await f.page.setViewportSize(size);await f.page.waitForTimeout(150);const bad=await clipped();assert.deepEqual(bad,[],'New migration '+label+' at '+size.width+'x'+size.height+': '+bad.join('; '));await seen(size);await noCover('New migration '+label+' at '+size.width+'x'+size.height);const apart=await apartControls(f.page);const cramped=await crampedControls(f.page);if(process.env.SIMM_SWEEP){if(cramped.length){console.log('CRAMPED nw',label,size.width,cramped.join('; '));}}else{assert.deepEqual(cramped,[],'controls too close on New migration '+label+' at '+size.width+'x'+size.height+': '+cramped.join('; '));}if(process.env.SIMM_SWEEP){if(size.width>1900){await f.page.screenshot({path:process.env.SIMM_SWEEP+'/nw-'+label.replace(/\W+/g,'-')+'.png'});}if(apart.length){console.log('APART nw',label,size.width,apart.join('; '));}}else{assert.deepEqual(apart,[],'controls apart on New migration '+label+' at '+size.width+'x'+size.height+': '+apart.join('; '));}assert(await inView('#nwNext'),'Next is in view on '+label+' at '+size.width+'x'+size.height);if(await f.page.locator('#nwBack').isVisible()){assert(await inView('#nwBack'),'Back is in view on '+label);}}};
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('[data-nw-pick="vm-sql01"]').check();await screens('What');
  await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');await screens('Where');
  const step=f.page.locator('#nwStep');await f.page.setViewportSize(sizes[0]);
  assert(await step.evaluate(e=>e.scrollHeight>e.clientHeight),'at 1024x768 the Where screen is taller than its space');
  await step.evaluate(e=>e.scrollTop=e.scrollHeight);assert(await f.page.locator('#nwCluster').evaluate(e=>{const r=e.getBoundingClientRect(),s=document.querySelector('#nwStep').getBoundingClientRect();return r.top>=s.top&&r.bottom<=s.bottom;}),'scrolling the step reaches the last option');
  await f.page.locator('#nwNext').click();await screens('How (migration plan)');
  await f.page.locator('[data-nw-method="movevms"]').click();await f.page.waitForSelector('#gdSteps li.gd-step');await screens('How (steps for Move VMs)');
  await f.page.locator('[data-nw-method="plans"]').click();await f.page.locator('#nwNext').click();await screens('When');
  await f.page.locator('#nwNext').click();await screens('Review');
  // Elements of one kind look the same on every screen at each size.
  for(const k in looks){const bad=mismatchedKinds(looks[k]);if(process.env.SIMM_SWEEP){if(bad.length){console.log('KINDS',k,bad.join('; '));}}else{assert.deepEqual(bad,[],'elements of one kind differ at '+k+': '+bad.join('; '));}}
  assert(Object.keys(looks['1008x690']||{}).includes('wizard step pill'),'the step pills were measured');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Native feel: no browser right-click menu or selection on interface text; fields and values stay selectable',async()=>{const f=await fixture(browser);try{
  await f.page.evaluate(()=>{window.menuLog=[];window.addEventListener('contextmenu',e=>{window.menuLog.push((e.target.id||e.target.className||e.target.nodeName)+':'+(e.defaultPrevented?'blocked':'shown'));});});
  await f.page.locator('#tabButtonReport').click({button:'right'});await f.page.locator('.brand-title').click({button:'right'});
  await f.page.keyboard.press('Alt+5');await goTool(f,'shares');await f.page.locator('#migrateSource').click({button:'right'});
  assert.deepEqual(await f.page.evaluate(()=>window.menuLog),['tabButtonReport:blocked','brand-title:blocked','migrateSource:shown']);
  await f.page.locator('.brand-title').click({clickCount:3});assert.equal(await f.page.evaluate(()=>String(window.getSelection()).trim()),'');
  const looks=await f.page.evaluate(()=>['#tabButtonReport','.brand-title','.tool-name','#migrateSource','#logView','#vmReceiveThumbprint'].map(q=>{const el=document.querySelector(q);return q+'='+getComputedStyle(el).userSelect;}));
  assert.deepEqual(looks,['#tabButtonReport=none','.brand-title=none','.tool-name=none','#migrateSource=text','#logView=text','#vmReceiveThumbprint=text']);
  await f.page.evaluate(()=>{window.menuLog=[];const dd=document.createElement('dd');dd.id='menuValue';dd.textContent='192.0.2.10';document.body.appendChild(dd);const r=document.createRange();r.selectNodeContents(dd);const sel=window.getSelection();sel.removeAllRanges();sel.addRange(r);});
  await f.page.locator('#menuValue').click({button:'right'});assert.deepEqual(await f.page.evaluate(()=>window.menuLog),['menuValue:shown']);
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A loaded report offers Copy path for its file location',async()=>{const f=await fixture(browser);try{
  assert(!await f.page.locator('#copyReportPathButton').isVisible());await f.context.grantPermissions(['clipboard-read','clipboard-write']);
  f.state.loadedReportAvailable=true;f.state.loadedReportSerial=1;f.state.loadedReportName='SRV-DEMO-01_20261103';f.state.loadedReportPath='C:\\Reports\\SRV-DEMO-01_20261103\\OPEN-FIRST - Server Inventory Report.html';
  await f.page.locator('#tabButtonReport').click();await f.page.locator('#copyReportPathButton').waitFor({state:'visible'});await f.page.locator('#copyReportPathButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#copyReportPathButton').textContent==='Copied');assert.equal(await f.page.evaluate(()=>navigator.clipboard.readText()),f.state.loadedReportPath);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 const latest='C:\\Reports\\SRV-DEMO-01_20261101_0914';
 const loadRestore=async f=>{f.state.restore.packages={lastCollection:latest,loadedReport:''};await f.page.keyboard.press('Alt+4');await f.page.waitForFunction(()=>!document.querySelector('#restoreUseLatest').disabled);await f.page.locator('#restoreUseLatest').click();await f.page.waitForFunction(()=>document.querySelectorAll('.restore-component').length===5);await f.page.locator('#restoreCatsNone').click();assert.equal(await f.page.locator('#restoreSelectionSummary').textContent(),'No items selected.');};
 const pick=async(f,id)=>{await f.page.locator('input[data-restore-component="'+id+'"]').check();};
 await check('Restore tab: Alt+4, arrow keys and the shortcuts list reach it; package buttons follow available packages',async()=>{const f=await fixture(browser);try{
  assert.equal(await f.page.locator('#restoreTabBadge').textContent(),'Ready');
  await f.page.keyboard.press('Alt+4');assert.equal(await f.page.locator('#tabButtonRestore').getAttribute('aria-selected'),'true');assert(await f.page.locator('#tabRestore').isVisible());
  assert.equal(await f.page.evaluate(()=>document.activeElement.id),'tabButtonRestore');await f.page.keyboard.press('ArrowRight');assert.equal(await f.page.locator('#tabButtonMigration').getAttribute('aria-selected'),'true');await f.page.keyboard.press('ArrowLeft');assert.equal(await f.page.locator('#tabButtonRestore').getAttribute('aria-selected'),'true');
  assert(/Restore/.test(await f.page.locator('#shortcutsDialog').textContent()));
  assert(await f.page.locator('#restoreUseLatest').isDisabled());assert(await f.page.locator('#restoreUseLoaded').isDisabled());assert(await f.page.locator('#restoreReviewButton').isDisabled());assert(await f.page.locator('#restoreBrowse').isEnabled());
  f.state.restore.packages={lastCollection:'',loadedReport:'C:\\Reports\\Loaded'};await f.page.waitForTimeout(1100);assert(await f.page.locator('#restoreUseLatest').isDisabled());assert(await f.page.locator('#restoreUseLoaded').isEnabled());
  await f.page.locator('#restoreUseLoaded').click();await f.page.waitForTimeout(1100);assert.deepEqual(f.restoreCalls.scan,[{packagePath:'C:\\Reports\\Loaded',changes:{ip:{},path:{}}}]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Restore package choice posts a scan and shows source, target, integrity, blocked roles and escaped warnings',async()=>{const f=await fixture(browser);try{
  await loadRestore(f);assert.deepEqual(f.restoreCalls.scan,[{packagePath:latest,changes:{ip:{},path:{}}}]);
  assert.equal(await f.page.locator('#restorePackagePath').textContent(),latest);assert.equal(await f.page.locator('#restoreSource').textContent(),'FS-OLD-07');assert.equal(await f.page.locator('#restoreTarget').textContent(),'SRV-DEMO-01');assert.equal(await f.page.locator('#restoreIntegrity').textContent(),'Verified');
  assert(/This package came from FS-OLD-07; you are restoring onto SRV-DEMO-01/.test(await f.page.locator('#restoreMismatch').textContent()));assert(await f.page.locator('#restoreMismatch').isVisible());assert(!await f.page.locator('#restoreAdminNotice').isVisible());
  const nps=f.page.locator('.restore-component[data-component="NPS"]');assert(await nps.locator('input[data-restore-component]').isDisabled());assert(/role is not installed/.test(await nps.locator('.restore-blocked').textContent()));
  assert.equal(await f.page.locator('.restore-component[data-component="DHCP"] .impact-chip').textContent(),'High impact');assert.equal(await f.page.locator('.restore-component[data-component="GPO"] .impact-chip').textContent(),'Affects the whole domain');assert.equal(await f.page.locator('.restore-component[data-component="Printers"] .impact-chip').count(),0);
  assert(/<b>not markup<\/b>/.test(await f.page.locator('.restore-component[data-component="GPO"] .restore-warnings').textContent()));assert.equal(await f.page.locator('.restore-warnings b').count(),0);
  assert.equal(await f.page.locator('.restore-component[data-component="DHCP"] details').count(),0,'single-item components have no item list');
  await f.page.setViewportSize({width:1440,height:900});await f.page.locator('input[data-restore-component="DHCP"]').check();await f.page.locator('input[data-restore-component="Registry"]').check();await f.page.locator('.restore-component[data-component="Registry"] summary').click();await f.page.screenshot({path:out+'/restore-components-1440x900.png'});await f.page.locator('input[data-restore-component="DHCP"]').uncheck();await f.page.locator('input[data-restore-component="Registry"]').uncheck();
  await f.page.locator('#restoreBrowse').click();await f.page.waitForTimeout(1100);assert.equal(f.restoreCalls.browse,1);assert.deepEqual(f.restoreCalls.scan[1],{packagePath:'D:\\Restore\\FS-OLD-07',changes:{ip:{},path:{}}});assert.equal(await f.page.locator('#restorePackagePath').textContent(),'D:\\Restore\\FS-OLD-07');
  assert(f.restoreCalls.tokens.every(t=>t==='workspace-test'));assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Restore item and component checkboxes stay in sync and survive state polls',async()=>{const f=await fixture(browser);try{
  await loadRestore(f);const card=f.page.locator('.restore-component[data-component="Registry"]'),parent=card.locator('input[data-restore-component]'),item=id=>card.locator('input[data-restore-item="'+id+'"]');
  await parent.check();await card.locator('summary').click();assert(await item('reg-lanman').isChecked());assert(!await item('reg-spooler').isChecked());assert(await item('reg-wsus').isDisabled());assert(/export file is missing/.test(await card.textContent()));
  assert.equal(await card.locator('summary').textContent(),'1 of 3 items selected');assert(await parent.evaluate(e=>e.indeterminate));
  await item('reg-spooler').check();assert.equal(await card.locator('summary').textContent(),'2 of 3 items selected');assert(!await parent.evaluate(e=>e.indeterminate));
  await f.page.waitForTimeout(1100);assert(await item('reg-spooler').isChecked(),'selection survives polls');assert(await card.locator('details').evaluate(e=>e.open),'item list stays open across polls');
  await item('reg-lanman').uncheck();await item('reg-spooler').uncheck();assert(!await parent.isChecked(),'unchecking every item unchecks the component');assert.equal(await f.page.locator('#restoreSelectionSummary').textContent(),'No items selected.');
  await item('reg-spooler').check();assert(await parent.isChecked());await parent.uncheck();assert(!await item('reg-spooler').isChecked());assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('What to restore: nothing is ticked for you; package categories pick their items once checked, and a live move looks at the old server first and copies only what was picked',async()=>{const f=await fixture(browser);try{
  f.state.restore.packages={lastCollection:latest,loadedReport:''};await f.page.keyboard.press('Alt+4');
  const cat=k=>f.page.locator('input[data-restore-cat="'+k+'"]'),count=k=>f.page.locator('[data-restore-cat-count="'+k+'"]');
  assert(await f.page.locator('#restoreWhat').isVisible());assert.equal(await f.page.locator('#restoreWhatLabel').textContent(),'What to restore');
  for(const k of ['features','iis','webfiles','certificates','accounts','shares','dns','dhcp','other'])assert(!await cat(k).isChecked(),k+' starts unticked');
  await cat('dhcp').check();
  const before=await f.page.locator('#restoreUseLatest').boundingBox();
  await f.page.waitForFunction(()=>!document.querySelector('#restoreUseLatest').disabled);await f.page.locator('#restoreUseLatest').click();await f.page.waitForFunction(()=>document.querySelectorAll('.restore-component').length===5);
  assert.deepEqual(await f.page.locator('#restoreUseLatest').boundingBox(),before,'checking the package moves nothing above it');
  assert(await f.page.locator('input[data-restore-component="DHCP"]').isChecked(),'DHCP is ticked because its category was chosen');
  assert(!await f.page.locator('input[data-restore-component="Printers"]').isChecked());assert(!await f.page.locator('input[data-restore-component="GPO"]').isChecked());
  assert.equal(await count('dhcp').textContent(),'1 of 1 chosen');assert.equal(await count('dns').textContent(),'None in this package');assert(await cat('dns').isDisabled());
  assert.equal(await f.page.locator('#restoreSelectionSummary').textContent(),'1 item in 1 component selected.');
  await cat('other').check();assert(await f.page.locator('input[data-restore-component="Printers"]').isChecked());
  assert.equal(await f.page.locator('.restore-component[data-component="Registry"] summary').textContent(),'1 of 3 items selected','a ticked category only picks default items');assert(await cat('other').evaluate(e=>e.indeterminate));
  await f.page.locator('input[data-restore-component="DHCP"]').uncheck();assert(!await cat('dhcp').isChecked(),'the category follows its items');assert.equal(await count('dhcp').textContent(),'0 of 1 chosen');
  assert.equal(await f.page.locator('#restoreCatsAll').textContent(),'Select all');
  await f.page.locator('#restoreCatsAll').click();assert(await cat('dhcp').isChecked());await f.page.locator('#restoreCatsNone').click();assert.equal(await f.page.locator('#restoreSelectionSummary').textContent(),'No items selected.');
  assert.equal(await f.page.evaluate(()=>localStorage.getItem('simm.restore.want')),null,'choices are not remembered as defaults');
  // Live: look first, then pick, then copy only the picks.
  await f.page.locator('#restoreFromLive').check();assert.equal(await f.page.locator('#restoreWhatLabel').textContent(),'What to move');
  assert(await f.page.locator('#restoreSummary').isHidden(),'the package folder\'s check is not shown under a live move');assert(await f.page.locator('#restoreReviewButton').isDisabled());
  assert.equal(await count('features').textContent(),'Look at the old server first');assert(await cat('features').isDisabled());assert(await f.page.locator('#restoreCatsAll').isDisabled());
  const look=f.page.locator('#rlLook'),copy=f.page.locator('#rlRead');
  assert(await look.isDisabled());await f.page.locator('#rlOld').fill('web01.example.com');assert(await look.isEnabled());
  assert(await copy.isDisabled());assert.equal(await f.page.locator('#rlWhy').textContent(),'Look at web01.example.com first, then pick what to move.');
  const y=async sel=>(await f.page.locator(sel).boundingBox()).y;assert(await y('#rlLook')<await y('#restoreWhat')&&await y('#restoreWhat')<await y('#rlRead'),'Look, then the picks, then Copy');
  await look.click();await f.page.waitForTimeout(1100);
  assert.deepEqual(f.serverMoveCalls[0],{action:'discover',data:{old:'web01.example.com',oldUser:'',oldPassword:'',keepAccounts:true}});
  for(const k of ['features','iis','webfiles','certificates','accounts','shares'])assert(!await cat(k).isChecked(),k+' is listed but not ticked');
  assert.equal(await count('features').textContent(),'0 of 3 picked');assert.equal(await count('certificates').textContent(),'0 of 1 picked');assert.equal(await count('dns').textContent(),'None on the old server');assert.equal(await count('other').textContent(),'Not moved live');
  assert(await copy.isDisabled());assert.equal(await f.page.locator('#rlWhy').textContent(),'Pick at least one thing to move.');
  const item=k=>f.page.locator('input[data-rl-item="'+k.replace(/\\/g,'\\\\')+'"]');
  await f.page.locator('[data-rl-items="webfiles"] summary').click();await item('w:D:\\Sites\\Shop').check();
  assert(await item('iis').isChecked(),'a website folder picks IIS with it');assert.equal(await count('webfiles').textContent(),'1 of 2 picked, 1.0 GB');
  await f.page.waitForTimeout(1100);assert(await f.page.locator('[data-rl-items="webfiles"]').evaluate(e=>e.open),'an open list stays open across polls');assert(await item('w:D:\\Sites\\Shop').isChecked(),'picks survive polls');
  await cat('iis').uncheck();assert(!await item('w:D:\\Sites\\Shop').isChecked(),'unpicking IIS unpicks its website files');
  await f.page.locator('[data-rl-items="certificates"] summary').click();assert(await item('c:EF56AA78').isDisabled(),'a certificate whose key cannot be exported cannot be picked');assert(/not exportable/.test(await f.page.locator('[data-rl-list="certificates"]').textContent()));
  await f.page.locator('#rlLimit').fill('1');await item('w:D:\\Sites\\Shop').check();await item('w:C:\\inetpub\\wwwroot').check();assert(await copy.isDisabled());assert(/more than the 1 GB limit/.test(await f.page.locator('#rlWhy').textContent()));
  await f.page.locator('#rlLimit').fill('10');await cat('features').check();await f.page.locator('[data-rl-items="accounts"] summary').click();await item('u:svc-shop').check();
  assert.equal(await copy.textContent(),'Copy what I picked: 7 items');assert(await copy.isEnabled());
  await copy.click();await f.page.waitForTimeout(1100);
  const sent=f.serverMoveCalls[1];assert.equal(sent.action,'read');
  assert.deepEqual(sent.data.selection,{features:['Web-Server','Web-Asp-Net45','FileAndStorage-Services'],iis:true,webRoots:['D:\\Sites\\Shop','C:\\inetpub\\wwwroot'],certificates:[],users:['svc-shop'],groups:[],shares:[],dnsForwarders:false,dnsZones:[],dhcp:false});
  assert.equal(sent.data.includeFiles,undefined);
  await f.page.locator('#restoreFromPackage').check();assert(await f.page.locator('#rlLimit').isHidden(),'the size limit is only for a live move');assert(await f.page.locator('[data-rl-items="features"]').isHidden());
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Move a server live: read the old server, copy, check and restore on the new server, then stop and start its sites',async()=>{const f=await fixture(browser);try{
  await f.page.locator('#tabButtonRestore').click();
  assert(await f.page.locator('#restoreLive').isHidden());await f.page.locator('#restoreFromLive').check();
  assert(await f.page.locator('#restorePackageSource').isHidden());assert(await f.page.locator('#restoreLive').isVisible());
  const read=f.page.locator('#rlRead');assert(await read.isDisabled());assert.equal(await f.page.locator('#rlWhy').textContent(),'Type the old server\u2019s name.');
  await f.page.locator('#rlOld').fill('web01.example.com');assert(await read.isDisabled());await f.page.locator('#rlLook').click();await f.page.waitForTimeout(1100);
  await f.page.locator('#restoreCatsAll').click();assert(!await read.isDisabled());
  assert(await f.page.locator('#rlNewField').isHidden());await f.page.locator('#rlNewOther').check();assert(await f.page.locator('#rlNewField').isVisible());assert(await read.isDisabled());
  await f.page.locator('#rlNew').fill('WEB02');await f.page.locator('#rlNewSignInOther').check();assert(await read.isDisabled());
  await f.page.locator('#rlNewUser').fill('EXAMPLE\\admin');await f.page.locator('#rlNewPassword').fill('Pass-for-test');await read.click();await f.page.waitForTimeout(1100);
  const call=f.serverMoveCalls[1];assert.equal(call.action,'read');const {selection,...rest}=call.data;assert.deepEqual(rest,{old:'web01.example.com',oldUser:'',oldPassword:'',newIsHere:false,'new':'WEB02',newUser:'EXAMPLE\\admin',newPassword:'Pass-for-test',keepAccounts:true,limitGB:10});
  assert.equal(selection.webRoots.length,2);assert.deepEqual(selection.certificates,['AB12CD34']);assert.deepEqual(selection.groups,['Shop Editors','Administrators']);
  assert.equal(await f.page.locator('#rlNewPassword').inputValue(),'');
  const summary=await f.page.locator('#rlSummary').textContent();assert(/Read from web01\.example\.com at 2026-11-28 10:15:00\. 2 IIS sites, 2 website folders, 1 certificate with private keys, 2 IIS passwords/.test(summary),summary);assert(/150 MB copied to WEB02/.test(summary),summary);
  assert.equal(await f.page.locator('#restoreTarget').textContent(),'WEB02');assert(await f.page.locator('#restoreSummary').isVisible());
  assert.equal(await read.textContent(),'Copy again: 11 items');
  await f.page.locator('#restoreComponents input[type=checkbox]').first().check();await f.page.locator('#restoreReviewButton').click();
  assert(/WEB02/.test(await f.page.locator('#restoreConfirmLabel').textContent()));await f.page.locator('#restoreConfirmInput').fill('web02');await f.page.locator('#restoreConfirmButton').click();await f.page.waitForTimeout(600);
  assert.equal(f.restoreCalls.start[0].confirmComputerName,'web02');assert(/WEB01_ServerInventory_20261128_101500$/.test(f.restoreCalls.start[0].packagePath));
  f.state.restore={...f.state.restore,status:'succeeded',endedAtUnixMs:Date.now()};await f.page.waitForTimeout(1100);
  await f.page.locator('#restoreAgainButton').click().catch(()=>{});
  const stop=f.page.locator('#rlStopSites');assert.equal(await stop.textContent(),'Stop the 2 sites on web01.example.com\u2026');assert(await f.page.locator('#rlStartSites').isDisabled());
  await stop.click();assert(/Default Web Site/.test(await f.page.locator('#migrateDialogText').textContent()));await f.page.locator('#migrateConfirmInput').fill('web01.example.com');await f.page.locator('#migrateConfirmButton').click();await f.page.waitForTimeout(1100);
  assert.deepEqual(f.serverMoveCalls[2],{action:'sites',data:{action:'stop',sites:[],confirm:'web01.example.com'}});
  assert(/Stopped on web01\.example\.com by this move: Default Web Site, Shop\./.test(await f.page.locator('#rlStopped').textContent()));assert(await f.page.locator('#rlForget').isDisabled());
  await f.page.locator('#rlStartSites').click();await f.page.waitForTimeout(1100);assert.deepEqual(f.serverMoveCalls[3],{action:'sites',data:{action:'start',confirm:'web01.example.com'}});
  assert(!await f.page.locator('#rlForget').isDisabled());await f.page.locator('#rlForget').click();await f.page.waitForTimeout(1100);assert.equal(f.serverMoveCalls[4].action,'forget');assert(await f.page.locator('#rlSummary').isHidden());
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Restore onto a new server: bundle passphrase, changes for this server and account passwords',async()=>{const f=await fixture(browser);try{
  // Fictional bundle: the old server used 10.0.0.5 and drive E:, which this server lacks.
  f.setRestoreScan(data=>{const ok=data.passphrase==='correct horse battery'||(data.passphrase===''&&f.restoreCalls.scan.some(x=>x.passphrase==='correct horse battery'));const ip=(data.changes&&data.changes.ip&&data.changes.ip['10.0.0.5'])||'192.0.2.9';
   return {bundle:{present:true,usable:ok,passphrase:ok?'ok':(data.passphrase?'wrong':'none'),message:ok?'Unlocked: certificates and passwords can be restored.':(data.passphrase?'The passphrase is not right.':'Type the bundle passphrase to restore certificates and IIS passwords.'),createdAt:'2026-11-27 18:02',warnings:['Certificate CN=old.example.com is not in the bundle. Its private key is marked not exportable.']},
    mappings:[{kind:'ip',from:'10.0.0.5',to:ip,suggested:'192.0.2.9',why:'The address on this server in the same network.',options:['*','192.0.2.9','192.0.2.10'],usedBy:['IIS site bindings']},{kind:'path',from:'E:',to:'D:',suggested:'D:',why:'E: does not exist here; D: is the largest data drive.',options:['C:','D:'],usedBy:['IIS site Shop','Share Finance']}],
    notMovable:[{role:'SQL Server',guidance:'Move databases with backup and restore or a SQL migration tool.'}],
    components:[...restoreScanFixture().components,{id:'accounts',title:'Local users and groups',description:'Local accounts of the old server.',impact:'normal',available:true,blockedReason:'',warnings:[],items:[{id:'accounts:user:svcweb',title:'svcweb',detail:'Local user',available:true,blockedReason:'',defaultSelected:true,needsSecret:'account:svcweb',secretLabel:'Password for FS-OLD-07\\svcweb',secretOptional:true}]},
     {id:'tasks',title:'Scheduled tasks',description:'Task definitions.',impact:'normal',available:true,blockedReason:'',warnings:[],items:[{id:'tasks:nightly',title:'Nightly export',detail:'Runs as FS-OLD-07\\svcweb',available:true,blockedReason:'',defaultSelected:true,needsSecret:'account:svcweb',secretLabel:'Password for FS-OLD-07\\svcweb',secretOptional:false}]}]};});
  f.state.restore.packages={lastCollection:latest,loadedReport:''};await f.page.keyboard.press('Alt+4');await f.page.waitForFunction(()=>!document.querySelector('#restoreUseLatest').disabled);await f.page.locator('#restoreUseLatest').click();await f.page.waitForFunction(()=>document.querySelectorAll('.restore-component').length===7);
  assert(await f.page.locator('#restoreBundle').isVisible());assert(await f.page.locator('#restoreUnlockRow').isVisible());assert(/SQL Server: Move databases/.test(await f.page.locator('#restoreBundleNotes').textContent()));
  assert.equal(await f.page.locator('[data-restore-map="ip|10.0.0.5"]').inputValue(),'192.0.2.9');assert.equal(await f.page.locator('[data-restore-map="path|E:"]').inputValue(),'D:');
  await f.page.locator('#restorePassphrase').fill('wrong passphrase!!');await f.page.locator('#restoreUnlock').click();await f.page.waitForFunction(()=>/not right/.test(document.querySelector('#restoreBundleState').textContent));assert.equal(await f.page.locator('#restorePassphrase').inputValue(),'','the passphrase is cleared from the page');
  await f.page.locator('#restorePassphrase').fill('correct horse battery');await f.page.keyboard.press('Enter');await f.page.waitForFunction(()=>/Unlocked/.test(document.querySelector('#restoreBundleState').textContent));assert(!await f.page.locator('#restoreUnlockRow').isVisible());
  await pick(f,'Printers');await pick(f,'tasks');assert.equal(await f.page.locator('[data-restore-secret]').count(),1,'one field per account');
  await f.page.locator('[data-restore-map="ip|10.0.0.5"]').selectOption('192.0.2.10');await f.page.waitForFunction(()=>/Set by you/.test(document.querySelector('#restoreChanges').textContent));assert.equal(await f.page.locator('[data-restore-map="ip|10.0.0.5"]').inputValue(),'192.0.2.10');
  assert.deepEqual(f.restoreCalls.scan[f.restoreCalls.scan.length-1],{packagePath:latest,passphrase:'',changes:{ip:{'10.0.0.5':'192.0.2.10'},path:{}}});assert(/Set by you/.test(await f.page.locator('#restoreChanges').textContent()));
  assert(await f.page.locator('input[data-restore-component="tasks"]').isChecked(),'ticks survive a new check of the same package');
  await f.page.locator('[data-restore-secret="account:svcweb"]').fill('S3cret-for-test');await f.page.waitForTimeout(1100);assert.equal(await f.page.locator('[data-restore-secret="account:svcweb"]').inputValue(),'S3cret-for-test','typing survives polls');
  await f.page.locator('#restoreReviewButton').click();assert(/Changes for this server: 10\.0\.0\.5 \u2192 192\.0\.2\.10, E: \u2192 D:/.test(await f.page.locator('#restoreDialogList').textContent()));
  await f.page.locator('#restoreConfirmInput').fill('SRV-DEMO-01');await f.page.locator('#restoreConfirmButton').click();await f.page.waitForFunction(()=>!document.querySelector('#restoreDialog').open);
  const body=f.restoreCalls.start[0];assert.deepEqual(body.changes,{ip:{'10.0.0.5':'192.0.2.10'},path:{}});assert.deepEqual(body.passwords,{'account:svcweb':'S3cret-for-test'});
  f.state.restore.restartNeeded=true;await f.page.waitForTimeout(1100);assert(await f.page.locator('#restoreRestart').isVisible());assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Collection: Prepare this package for a new server sends the passphrase once and never saves it',async()=>{const f=await fixture(browser);try{
  await f.page.locator('#exportPanel').evaluate(e=>e.open=true);
  assert(await f.page.locator('#bundlePassphrase').isDisabled(),'fields stay in place, turned off');const before=await f.page.locator('#startButton').boundingBox();
  await f.page.locator('#migrationBundle').check({force:true});const after=await f.page.locator('#startButton').boundingBox();assert.equal(before.y,after.y,'turning the bundle on moves nothing');
  assert(/at least 12/.test(await f.page.locator('#bundleWhy').textContent()));await f.page.locator('#startButton').click();assert.equal(f.started.length,0);
  await f.page.locator('#bundlePassphrase').fill('correct horse battery');await f.page.locator('#bundlePassphraseConfirm').fill('correct horse batterz');assert(/do not match/.test(await f.page.locator('#bundleWhy').textContent()));
  await f.page.locator('#bundlePassphraseConfirm').fill('correct horse battery');assert(/ready/.test(await f.page.locator('#bundleWhy').textContent()));
  await f.page.locator('#startButton').click();await f.page.waitForFunction(()=>document.querySelector('#bundlePassphrase').value==='');
  const sent=f.started[0];assert.equal(sent.migrationBundle,true);assert.equal(sent.bundlePassphrase,'correct horse battery');assert.equal(sent.bundleWebContent,true);assert.equal(sent.bundleContentLimitGB,10);
  assert(!JSON.stringify(f.saved||{}).includes('horse'),'the passphrase is never saved');assert.equal(await f.page.locator('#migrationBundle').isChecked(),true,'the option stays for this session');
  f.state.running=false;f.state.status='success';f.state.bundle='Migration bundle: 12 role(s) and feature(s), 2 certificate(s) with private keys.';await f.page.keyboard.press('Alt+2');await f.page.waitForTimeout(1100);assert(/Migration bundle: 12/.test(await f.page.locator('#bundleNotice').textContent()));assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Review restore requires administrator rights, a selection and no running collection',async()=>{const f=await fixture(browser);try{
  await loadRestore(f);const review=f.page.locator('#restoreReviewButton');assert(await review.isDisabled());await pick(f,'Printers');assert(await review.isEnabled());
  assert.equal(await f.page.locator('#restoreSelectionSummary').textContent(),'1 item in 1 component selected.');
  f.state.restore.scan.isAdministrator=false;await f.page.waitForTimeout(1100);assert(await f.page.locator('#restoreAdminNotice').isVisible());assert(/Run the application as administrator to restore/.test(await f.page.locator('#restoreAdminNotice').textContent()));
  await pick(f,'Printers');assert(await review.isDisabled(),'not elevated');
  f.state.restore.scan.isAdministrator=true;await f.page.waitForTimeout(1100);await pick(f,'Printers');assert(await review.isEnabled());
  f.state.running=true;await f.page.waitForTimeout(1100);assert(await review.isDisabled(),'collection running');assert(await f.page.locator('#restoreBrowse').isDisabled());assert(await f.page.locator('input[data-restore-component="DHCP"]').isDisabled(),'inputs locked during collection');
  f.state.running=false;await f.page.waitForTimeout(1100);assert(await review.isEnabled());assert(await f.page.locator('input[data-restore-component="DHCP"]').isEnabled());assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Typed server name gates the restore, errors stay in the dialog and the exact start body is sent',async()=>{const f=await fixture(browser);try{
  await loadRestore(f);await pick(f,'DHCP');await pick(f,'GPO');await pick(f,'Registry');const card=f.page.locator('.restore-component[data-component="Registry"]');await card.locator('summary').click();await card.locator('input[data-restore-item="reg-spooler"]').check();
  await f.page.locator('#restoreReviewButton').click();const dialog=f.page.locator('#restoreDialog');assert(await dialog.isVisible());assert.equal(await f.page.evaluate(()=>document.activeElement.id),'restoreConfirmInput');
  const text=await dialog.textContent();assert(text.includes('Before each item, the current configuration is saved to a rollback folder so you can undo it.'));assert(text.includes('This package came from FS-OLD-07; you are restoring onto SRV-DEMO-01.'));assert(text.includes('Registry keys: LanmanServer parameters, Spooler settings'));
  assert.equal(await f.page.locator('#restoreDialogWarnings li').count(),2);assert.equal(await f.page.locator('#restoreConfirmLabel').textContent(),"Type this server's name to confirm: SRV-DEMO-01");
  await f.page.setViewportSize({width:1440,height:900});await f.page.screenshot({path:out+'/restore-review-1440x900.png'});
  const confirm=f.page.locator('#restoreConfirmButton');assert(await confirm.isDisabled());await f.page.locator('#restoreConfirmInput').fill('srv-demo');assert(await confirm.isDisabled());await f.page.keyboard.press('Enter');assert.equal(f.restoreCalls.start.length,0);
  await f.page.locator('#restoreConfirmInput').fill('FS-OLD-07');assert(await confirm.isDisabled(),'the source name is not accepted');
  await f.page.locator('#restoreConfirmInput').fill('srv-demo-01');assert(await confirm.isEnabled(),'case-insensitive match');
  f.rejectRestore('A collection is running. Wait for it to finish.');await confirm.click();await f.page.waitForFunction(()=>!document.querySelector('#restoreDialogError').classList.contains('hidden'));assert(await dialog.isVisible());assert.equal(await f.page.locator('#restoreDialogError').textContent(),'A collection is running. Wait for it to finish.');
  f.rejectRestore(null);await confirm.click();await f.page.waitForFunction(()=>!document.querySelector('#restoreDialog').open);
  assert.deepEqual(f.restoreCalls.start[1],{packagePath:latest,components:[{id:'DHCP',items:['DHCP-config']},{id:'GPO',items:['GPO-all']},{id:'Registry',items:['reg-lanman','reg-spooler']}],confirmComputerName:'srv-demo-01',changes:{ip:{},path:{}},passwords:{}});
  assert(await f.page.locator('#restoreProgress').isVisible());assert(await f.page.locator('#restoreCancelButton').isVisible());await f.page.waitForTimeout(1100);assert.equal(await f.page.locator('#restoreTabBadge').textContent(),'Running');
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isDisabled(),'Start collection is locked during a restore');assert(await f.page.locator('#presetCore').isDisabled());
  await f.page.keyboard.press('Control+Enter');await f.page.waitForTimeout(300);assert.equal(f.started.length,0);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Restore progress shows per-item status and log, stops after the current item, and opens the rollback folder',async()=>{const f=await fixture(browser);try{
  await loadRestore(f);await pick(f,'DHCP');await f.page.locator('#restoreReviewButton').click();await f.page.locator('#restoreConfirmInput').fill('SRV-DEMO-01');await f.page.locator('#restoreConfirmButton').click();await f.page.waitForFunction(()=>!document.querySelector('#restoreDialog').open);
  const r=f.state.restore;r.items=[{component:'DHCP',id:'DHCP-config',title:'DHCP configuration',status:'succeeded',message:'12 scopes restored.'},{component:'GPO',id:'GPO-all',title:'All backed-up GPOs',status:'restoring',message:'Importing <script>alert(1)</script>'},{component:'Registry',id:'reg-lanman',title:'LanmanServer parameters',status:'pending',message:''}];
  r.logs=Array.from({length:80},(_,i)=>({index:i,text:(i===79?'[ERROR] ':'[INFO] ')+'Restore message '+i}));await f.page.waitForTimeout(1100);
  assert.deepEqual(await f.page.locator('.run-chip').allTextContents(),['Restored','Restoring','Waiting']);assert(/<script>alert\(1\)<\/script>/.test(await f.page.locator('#restoreRunItems').textContent()));
  assert(await f.page.locator('#restoreLog').evaluate(e=>e.scrollHeight-e.scrollTop-e.clientHeight<5),'log follows newest output');assert.equal(await f.page.locator('#restoreLog .log-line-error').count(),1);
  await f.page.setViewportSize({width:1440,height:900});await f.page.screenshot({path:out+'/restore-progress-1440x900.png'});
  await f.page.locator('#restoreCancelButton').click();await f.page.waitForTimeout(300);assert.equal(f.restoreCalls.cancel,1);assert(await f.page.locator('#restoreCancelButton').isDisabled());assert.equal(await f.page.locator('#restoreCancelButton').textContent(),'Stopping after current item\u2026');
  r.status='failed';r.message='1 item failed. The rollback folder holds the configuration saved before each item.';r.rollbackPath='C:\\Reports\\Rollback\\20261112';r.endedAtUnixMs=Date.now();r.items[1].status='failed';r.items[1].message='Access denied.';r.items[2].status='canceled';await f.page.waitForTimeout(1100);
  assert.equal(await f.page.locator('#restoreTabBadge').textContent(),'Failed');assert.deepEqual(await f.page.locator('.run-chip').allTextContents(),['Restored','Failed','Stopped']);assert(!await f.page.locator('#restoreCancelButton').isVisible());
  await f.page.locator('#restoreOpenRollback').click();await f.page.waitForTimeout(300);assert.deepEqual(f.opens,['restorerollback']);
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isEnabled(),'collection unlocks after the restore');await f.page.keyboard.press('Alt+4');
  await f.page.locator('#restoreAgainButton').click();assert(await f.page.locator('#restoreChooser').isVisible());assert(!await f.page.locator('#restoreProgress').isVisible());await f.page.waitForTimeout(1100);assert(await f.page.locator('#restoreChooser').isVisible(),'stays on the component list across polls');
  assert.equal(await f.page.locator('.restore-component').count(),5);assert(await f.page.locator('#restoreReviewButton').isVisible());assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 const shots=out;try{fs.mkdirSync(shots,{recursive:true});}catch(e){}
 const migrateConnect=async f=>{
  await goTool(f,'shares');await f.page.locator('#migrateSource').fill('FS-OLD-07');await f.page.locator('#migrateConnect').click();
  await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Connecting');
  Object.assign(f.state.migrate,{running:false,action:'',status:'discovered',message:'Found 3 share(s) on FS-OLD-07.',source:'FS-OLD-07',discovery:migrateDiscoveryFixture(),workPath:'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\Migrations\\FS-OLD-07'});
  await f.page.waitForFunction(()=>document.querySelectorAll('.migrate-share').length===3);
 };
 const migrateChecked=f=>{const m=f.state.migrate;Object.assign(m,{running:false,action:'',status:'checked',message:'Everything is ready to copy.',prechecked:true,canCopy:true,space:[{drive:'D:',neededBytes:268435456000,freeBytes:400e9,ok:true}]});
  m.plan.forEach((p,i)=>{p.status='ready';p.precheck={ok:true,problems:[],warnings:i===0?['Permissions name local accounts of the old server, which do not exist here: FS-OLD-07\\Scanner.']:[],files:i===0?120345:5400,bytes:i===0?214748364800:53687091200};});};
 const migrateCalls=(f,action)=>f.migrateCalls.filter(c=>c.action===action);
 await check('Migrate tab: Alt+5 reaches it; Connect posts the server name; shares get editable defaults and system shares start unticked',async()=>{const f=await fixture(browser);try{
  assert.equal(await f.page.locator('#migrateTabBadge').textContent(),'Ready');
  await goTool(f,'shares');assert.equal(await f.page.locator('#tabButtonMigration').getAttribute('aria-selected'),'true');assert(await f.page.locator('#tabMigrate').isVisible());assert.equal(await f.page.locator('[data-tool="shares"]').getAttribute('aria-pressed'),'true');
  assert((await f.page.locator('[data-tool="shares"] .tool-name').textContent()).startsWith('Move file shares'));assert((await f.page.locator('[data-tool="shares"] .tool-runs').textContent()).includes('the new file server'));assert(/Discovery, Collection, Report Viewer, Restore or Migration and replication/.test(await f.page.locator('#shortcutsDialog').textContent()));
  assert(await f.page.locator('#migrateConnect').isDisabled(),'Connect needs a server name');assert(await f.page.locator('#migrateCheck').isDisabled());assert(await f.page.locator('#migrateCopy').isDisabled());assert(await f.page.locator('#migrateCutover').isDisabled());
  assert.equal(await f.page.locator('#migrateSteps li.current').getAttribute('data-step'),'1');
  await migrateConnect(f);assert.deepEqual(migrateCalls(f,'discover').map(c=>c.body),[{source:'FS-OLD-07'}]);
  assert.equal(await f.page.locator('#migrateTabBadge').textContent(),'Connected');assert.equal(await f.page.locator('#migrateFactSource').textContent(),'FS-OLD-07 (fs-old-07.example.com)');assert.equal(await f.page.locator('#migrateFactShares').textContent(),'3');
  assert(await f.page.locator('input[data-migrate-share="Finance"]').isChecked());assert(await f.page.locator('input[data-migrate-share="Projects"]').isChecked());assert(!await f.page.locator('input[data-migrate-share="NETLOGON"]').isChecked(),'system share unticked by default');
  assert.equal(await f.page.locator('[data-migrate-row="NETLOGON"] .impact-chip').textContent(),'System share');assert(!await f.page.locator('[data-migrate-row="NETLOGON"] [data-migrate-dest-block]').isVisible(),'unticked rows hide destination fields');
  assert.equal(await f.page.locator('input[data-migrate-dest="Finance"]').inputValue(),'D:\\Shares\\Finance','largest non-system volume');assert.equal(await f.page.locator('input[data-migrate-destname="Finance"]').inputValue(),'Finance');
  assert(/<b>not markup<\/b>/.test(await f.page.locator('[data-migrate-row="Finance"] .migrate-notes').textContent()));assert.equal(await f.page.locator('.migrate-notes b').count(),0);
  await f.page.locator('input[data-migrate-dest="Projects"]').fill('F:\\Team\\Projects');await f.page.locator('input[data-migrate-destname="Projects"]').fill('TeamProjects');await f.page.locator('input[data-migrate-share="NETLOGON"]').check();
  await f.page.waitForTimeout(1100);assert.equal(await f.page.locator('input[data-migrate-dest="Projects"]').inputValue(),'F:\\Team\\Projects','edits survive polls');assert(await f.page.locator('input[data-migrate-share="NETLOGON"]').isChecked());
  assert.equal(await f.page.locator('#migrateSelectionSummary').textContent(),'3 shares selected.');assert.equal(await f.page.locator('#migrateSteps li.current').getAttribute('data-step'),'2');
  f.state.isAdministrator=false;await f.page.waitForTimeout(1100);assert(await f.page.locator('#migrateAdminNotice').isVisible());assert(await f.page.locator('#migrateCheck').isDisabled(),'not elevated');
  f.state.isAdministrator=true;await f.page.waitForTimeout(1100);assert(await f.page.locator('#migrateCheck').isEnabled());assert(f.migrateCalls.every(c=>c.token==='workspace-test'));assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Check plan posts the exact plan then the check; Copy waits for a passing check and an unchanged plan',async()=>{const f=await fixture(browser);try{
  await migrateConnect(f);await f.page.locator('input[data-migrate-dest="Projects"]').fill('D:\\Shares\\Projects2');
  f.rejectMigrate('plan','The new folder for Projects overlaps another share\'s new folder.');await f.page.locator('#migrateCheck').click();
  await f.page.waitForFunction(()=>document.querySelector('#migrateCheckStatus').classList.contains('error'));assert.equal(await f.page.locator('#migrateCheckStatus').textContent(),'The new folder for Projects overlaps another share\'s new folder.');assert.equal(migrateCalls(f,'precheck').length,0,'no check after a rejected plan');
  f.rejectMigrate('plan',null);await f.page.locator('#migrateCheck').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Checking');
  assert.deepEqual(migrateCalls(f,'plan')[1].body,{shares:[{name:'Finance',destName:'Finance',destPath:'D:\\Shares\\Finance',allowOverwrite:false},{name:'Projects',destName:'Projects',destPath:'D:\\Shares\\Projects2',allowOverwrite:false}]});assert.deepEqual(migrateCalls(f,'precheck').map(c=>c.body),[{}]);
  assert(await f.page.locator('#migrateCheck').isDisabled(),'inputs lock while checking');assert(await f.page.locator('input[data-migrate-dest="Finance"]').isDisabled());assert(await f.page.locator('input[data-migrate-overwrite="Finance"]').isDisabled());assert(await f.page.locator('#migrateStop').isVisible());
  assert(await f.page.locator('#migrateCopy').isDisabled());migrateChecked(f);await f.page.waitForTimeout(1100);
  assert(await f.page.locator('#migrateCopy').isEnabled());assert.equal(await f.page.locator('#migrateCopy').textContent(),'Copy now');assert(await f.page.locator('#migrateCutover').isDisabled(),'cut over waits for a copy');
  assert.deepEqual(await f.page.locator('[data-migrate-check] .run-chip').allTextContents(),['Ready','Ready']);assert((await f.page.locator('[data-migrate-check="Finance"]').textContent()).includes('120,345 files, 200 GB'));
  {const t=await f.page.locator('#migrateSpace').textContent();assert(t.includes('Drive D: needs about 250 GB, 373 GB free.'),t);}assert.equal(await f.page.locator('#migrateSteps li.current').getAttribute('data-step'),'3');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#migrateStepChoose').scrollIntoViewIfNeeded();await f.page.screenshot({path:shots+'/migrate-step2-1440x1000.png'});
  await f.page.locator('input[data-migrate-destname="Finance"]').fill('Finance2');assert(await f.page.locator('#migrateCopy').isDisabled(),'changing the plan needs a new check');assert.equal(await f.page.locator('#migrateCheck').textContent(),'Check plan');
  await f.page.locator('input[data-migrate-destname="Finance"]').fill('Finance');assert(await f.page.locator('#migrateCopy').isEnabled());assert.equal(await f.page.locator('#migrateCheck').textContent(),'Check plan again');
  f.state.migrate.plan[1].precheck={ok:false,problems:['The new folder D:\\Shares\\Projects2 already contains files.'],warnings:[],files:0,bytes:0};f.state.migrate.canCopy=false;await f.page.waitForTimeout(1100);
  assert(await f.page.locator('#migrateCopy').isDisabled());assert.equal(await f.page.locator('[data-migrate-check="Projects"] .run-chip').textContent(),'Needs attention');assert(/already contains files/.test(await f.page.locator('[data-migrate-row="Projects"] .problem').textContent()));assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migrate explicitly opts into existing-folder and share overwrite, and the mirror requires typed confirmation',async()=>{const f=await fixture(browser);try{
  await migrateConnect(f);
  assert(!await f.page.locator('input[data-migrate-overwrite="Finance"]').isChecked(),'overwrite must be off by default');
  await f.page.locator('input[data-migrate-overwrite="Finance"]').check();
  assert(await f.page.locator('[data-migrate-overwrite-note="Finance"]').isVisible());
  assert(/permanently deleted|deleted to match/.test(await f.page.locator('[data-migrate-overwrite-note="Finance"]').textContent()));
  await f.page.locator('input[data-migrate-share="NETLOGON"]').check();
  await f.page.locator('input[data-migrate-overwrite="NETLOGON"]').check();
  assert(/Active Directory/.test(await f.page.locator('[data-migrate-overwrite-note="NETLOGON"]').textContent()),'system shares show a distinct warning');
  await f.page.locator('input[data-migrate-share="NETLOGON"]').uncheck();
  await f.page.locator('#migrateCheck').click();
  await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Checking');
  assert.deepEqual(migrateCalls(f,'plan')[0].body.shares.map(p=>[p.name,p.allowOverwrite]),[['Finance',true],['Projects',false]]);
  migrateChecked(f);await f.page.waitForTimeout(1100);
  assert(await f.page.locator('#migrateCopy').isEnabled());assert.equal(await f.page.locator('#migrateCheck').textContent(),'Check plan again');
  await f.page.locator('#migrateCopy').click();
  assert(await f.page.locator('#migrateDialog').isVisible(),'overwrite copy opens explicit confirmation');
  assert.equal(migrateCalls(f,'sync').length,0,'copy did not start before confirmation');
  assert(/permanently deleted/.test(await f.page.locator('#migrateDialogAlert').textContent()));
  assert((await f.page.locator('#migrateDialogText').textContent()).includes('Finance - D:\\Shares\\Finance'));
  await f.page.locator('#migrateConfirmInput').fill('FS-OLD-07');assert(await f.page.locator('#migrateConfirmButton').isDisabled());
  await f.page.locator('#migrateConfirmInput').fill('srv-demo-01');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Copying');
  assert.deepEqual(migrateCalls(f,'sync')[0].body,{confirmComputerName:'srv-demo-01'});
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Copy shows per-share progress, Stop sends cancel, other work locks, and cut over needs this server\'s typed name',async()=>{const f=await fixture(browser);try{
  await migrateConnect(f);await f.page.locator('#migrateCheck').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Checking');migrateChecked(f);await f.page.waitForTimeout(1100);
  await f.page.locator('#migrateCopy').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Copying');assert.equal(migrateCalls(f,'sync').length,1);assert.deepEqual(migrateCalls(f,'sync')[0].body,{});
  const m=f.state.migrate;m.plan[0].status='copying';m.plan[0].percent=42;m.plan[0].processed=50544;m.plan[0].expected=120345;m.plan[0].message='Copying changes.';m.plan[1].status='planned';
  m.logs=Array.from({length:60},(_,i)=>({index:i,text:(i===59?'2026-11-12 10:00:00 [ERROR] ':'2026-11-12 10:00:00 [INFO] ')+'Migration message '+i}));await f.page.waitForTimeout(1100);
  assert.equal(await f.page.locator('[data-migrate-run="Finance"] .migrate-bar').getAttribute('aria-valuenow'),'42');assert((await f.page.locator('[data-migrate-run="Finance"]').textContent()).includes('50,544 of about 120,345 files processed'));
  assert.deepEqual(await f.page.locator('#migrateRun .run-chip').allTextContents(),['Copying','Not copied']);
  await f.page.locator('#migrateLogBlock summary').click();assert.equal(await f.page.locator('#migrateLog .log-line-error').count(),1);assert(await f.page.locator('#migrateLog').evaluate(e=>e.scrollHeight-e.scrollTop-e.clientHeight<5),'log follows newest output');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#migrateStepCopy').scrollIntoViewIfNeeded();await f.page.screenshot({path:shots+'/migrate-step3-1440x1000.png'});
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isDisabled(),'Start collection is locked during a migration step');await f.page.keyboard.press('Control+Enter');await f.page.waitForTimeout(300);assert.equal(f.started.length,0);
  await goTool(f,'shares');await f.page.locator('#migrateStop').click();await f.page.waitForTimeout(300);assert.equal(migrateCalls(f,'cancel').length,1);assert(await f.page.locator('#migrateStop').isDisabled());assert.equal(await f.page.locator('#migrateStop').textContent(),'Stopping\u2026');
  Object.assign(m,{running:false,action:'',status:'copied',message:'Copy finished.',cancelRequested:false,canCutover:true});m.plan.forEach(p=>{p.status='succeeded';p.previouslySynced=true;p.lastSyncUnixMs=Date.now();p.message='1,204 file(s) copied, 3 removed that no longer exist on the old server.';});await f.page.waitForTimeout(1100);
  assert(!await f.page.locator('#migrateStop').isVisible());assert.equal(await f.page.locator('#migrateCopy').textContent(),'Copy again');assert(await f.page.locator('#migrateCutover').isEnabled());assert.equal(await f.page.locator('#migrateSteps li.current').getAttribute('data-step'),'4');
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isEnabled(),'collection unlocks after the step');await goTool(f,'shares');
  await f.page.locator('#migrateCutover').click();const dialog=f.page.locator('#migrateDialog');assert(await dialog.isVisible());assert.equal(await f.page.evaluate(()=>document.activeElement.id),'migrateConfirmInput');
  const text=await dialog.textContent();assert(text.includes('Ask users to stop using the old shares now.'));assert(text.includes('Finance \u2192 \\\\SRV-DEMO-01\\Finance (D:\\Shares\\Finance)'));assert.equal(await f.page.locator('#migrateConfirmLabel').textContent(),"Type this server's name to confirm: SRV-DEMO-01");
  const confirm=f.page.locator('#migrateConfirmButton');assert(await confirm.isDisabled());await f.page.locator('#migrateConfirmInput').fill('FS-OLD-07');assert(await confirm.isDisabled(),'the old server name is not accepted');
  await f.page.locator('#migrateConfirmInput').fill('srv-demo-01');assert(await confirm.isEnabled(),'case-insensitive match');
  f.rejectMigrate('cutover','A collection is running. Wait for it to finish first.');await confirm.click();await f.page.waitForFunction(()=>!document.querySelector('#migrateDialogError').classList.contains('hidden'));assert(await dialog.isVisible());assert.equal(await f.page.locator('#migrateDialogError').textContent(),'A collection is running. Wait for it to finish first.');
  f.rejectMigrate('cutover',null);await confirm.click();await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);assert.deepEqual(migrateCalls(f,'cutover').map(c=>c.body),[{confirmComputerName:'srv-demo-01'},{confirmComputerName:'srv-demo-01'}]);
  await f.page.waitForTimeout(1100);assert.equal(await f.page.locator('#migrateTabBadge').textContent(),'Cutting over');assert(await f.page.locator('#migrateCutover').isDisabled());assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('After cutover: new share paths, read-only with typed old name and Undo, DFS links, the name check and the add-name dialog',async()=>{const f=await fixture(browser);try{
  await migrateConnect(f);await f.page.locator('#migrateCheck').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Checking');migrateChecked(f);
  const m=f.state.migrate;assert(!await f.page.locator('#migrateAfter').isVisible(),'hidden before cutover');
  Object.assign(m,{status:'cutover',message:'Cutover complete.',canCutover:true});m.plan[0]=Object.assign(m.plan[0],{status:'done',previouslySynced:true,createdShare:true,verified:true,message:'120,345 file(s) match.'});m.plan[1]=Object.assign(m.plan[1],{status:'attention',previouslySynced:true,createdShare:true,verified:false,message:'2 file(s) differ.'});
  await f.page.waitForTimeout(1100);assert(await f.page.locator('#migrateAfter').isVisible());assert.equal(await f.page.locator('#migrateTabBadge').textContent(),'Done');
  assert.deepEqual(await f.page.locator('#migrateCutoverRun .run-chip').allTextContents(),['Live and verified','Check again']);assert.equal(await f.page.locator('[data-migrate-cut="Finance"] .migrate-run-name').textContent(),'\\\\SRV-DEMO-01\\Finance');
  await f.page.locator('#migrateReadOnly').click();assert(await f.page.locator('#migrateDialog').isVisible());assert.equal(await f.page.locator('#migrateConfirmLabel').textContent(),"Type the old server's name to confirm: FS-OLD-07");
  await f.page.locator('#migrateConfirmInput').fill('SRV-DEMO-01');assert(await f.page.locator('#migrateConfirmButton').isDisabled());await f.page.locator('#migrateConfirmInput').fill('fs-old-07');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);assert.deepEqual(migrateCalls(f,'source-readonly').map(c=>c.body),[{confirmSourceName:'fs-old-07'}]);
  Object.assign(m,{running:false,action:'',status:'readonly',sourceReadOnly:true});await f.page.waitForTimeout(1100);assert(!await f.page.locator('#migrateReadOnly').isVisible());assert(await f.page.locator('#migrateReadOnlyUndo').isVisible());
  await f.page.locator('#migrateReadOnlyUndo').click();await f.page.waitForTimeout(300);assert.deepEqual(migrateCalls(f,'source-restore').map(c=>c.body),[{}]);
  Object.assign(m,{running:false,action:'',status:'restoredsource',sourceReadOnly:false});await f.page.waitForTimeout(1100);
  await f.page.locator('#migrateDfs').click();await f.page.waitForTimeout(300);assert.equal(migrateCalls(f,'dfs').length,1);
  Object.assign(m,{running:false,action:'',status:'dfschecked',dfs:{available:true,message:'1 DFS link(s) point at the old server.',targets:[{namespacePath:'\\\\example.com\\Files\\Finance',target:'\\\\FS-OLD-07\\Finance',suggested:'\\\\SRV-DEMO-01\\Finance'}]}});await f.page.waitForTimeout(1100);
  assert.deepEqual(await f.page.locator('#migrateDfsResult td').allTextContents(),['\\\\example.com\\Files\\Finance','\\\\FS-OLD-07\\Finance','\\\\SRV-DEMO-01\\Finance']);
  await f.page.locator('#migrateAliasCheck').click();await f.page.waitForTimeout(300);assert.equal(migrateCalls(f,'alias-check').length,1);
  Object.assign(m,{running:false,action:'',status:'aliaschecked',alias:{possible:false,reasons:['The old server FS-OLD-07 still answers on the network.'],oldName:'FS-OLD-07',oldFqdn:'fs-old-07.example.com',thisFqdn:'srv-demo-01.example.com'}});
  // Wait for the poll that carries the check, not a fixed 1.1 s: a loaded runner can miss one 1 s poll.
  await f.page.waitForFunction(()=>/still answers/.test(document.querySelector('#migrateAliasResult').textContent),null,{timeout:10000});assert(!await f.page.locator('#migrateAlias').isVisible(),'Add name waits for a passing check');
  m.alias.possible=true;m.alias.reasons=[];await f.page.waitForTimeout(1100);assert(await f.page.locator('#migrateAlias').isVisible());
  await f.page.locator('#migrateAlias').click();const text=await f.page.locator('#migrateDialog').textContent();assert(text.includes('This changes DNS and Active Directory. It needs Domain Admin rights'));assert(text.includes('restarted'));
  await f.page.locator('#migrateConfirmInput').fill('FS-OLD-07');await f.page.locator('#migrateConfirmButton').click();await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);assert.deepEqual(migrateCalls(f,'alias').map(c=>c.body),[{confirmOldName:'FS-OLD-07'}]);
  Object.assign(m,{running:false,action:'',status:'aliasadded',aliasAdded:'fs-old-07.example.com'});await f.page.waitForTimeout(1100);assert(/Restart this server/.test(await f.page.locator('#migrateAliasResult').textContent()));assert(!await f.page.locator('#migrateAlias').isVisible());
  await f.page.locator('#migrateOpenLogs').click();await f.page.waitForTimeout(300);assert.deepEqual(f.opens,['migrationlogs']);
  await f.page.locator('#migrateReset').click();await f.page.waitForTimeout(1100);assert.equal(migrateCalls(f,'reset').length,1);assert.equal(await f.page.locator('.migrate-share').count(),0);assert.equal(await f.page.locator('#migrateSource').inputValue(),'');
  assert(f.migrateCalls.every(c=>c.token==='workspace-test'));assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migrate Browse and Choose a folder for all pick the new folders on this server',async()=>{const f=await fixture(browser);try{
  await migrateConnect(f);
  assert(await f.page.locator('#migrateParent').isVisible()&&!await f.page.locator('#migrateParent').isDisabled());
  await f.page.locator('button[data-migrate-browse="Finance"]').click();await f.page.waitForFunction(()=>document.querySelector('input[data-migrate-dest="Finance"]').value==='F:\\Data\\Finance-New');
  assert.deepEqual(migrateCalls(f,'browse').map(c=>c.body),[{share:'Finance'}]);
  await f.page.locator('input[data-migrate-destname="Projects"]').fill('Team Projects.');const netlogon=await f.page.locator('input[data-migrate-dest="NETLOGON"]').inputValue();
  await f.page.locator('#migrateParent').click();await f.page.waitForFunction(()=>document.querySelector('input[data-migrate-dest="Finance"]').value==='E:\\Finance');
  assert.equal(await f.page.locator('input[data-migrate-dest="Projects"]').inputValue(),'E:\\Team Projects','folder named after the new share name, trailing dot removed');
  assert.equal(await f.page.locator('input[data-migrate-dest="NETLOGON"]').inputValue(),netlogon,'unticked shares keep their folder');
  assert.equal(await f.page.locator('#migrateCheckStatus').textContent(),'2 shares will go in E:\\. Check the plan again.');
  await f.page.locator('#migrateCheck').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Checking');
  assert.deepEqual(migrateCalls(f,'plan')[0].body.shares.map(s=>s.destPath),['E:\\Finance','E:\\Team Projects']);
  assert(await f.page.locator('button[data-migrate-browse="Finance"]').isDisabled()&&await f.page.locator('#migrateParent').isDisabled(),'folder pickers lock while a step runs');
  f.rejectMigrate('browse','That folder is inside the Windows folder. Choose a folder for shared data, such as D:\\Shares.');
  Object.assign(f.state.migrate,{running:false,action:'',status:'checked'});await f.page.waitForTimeout(1100);
  await f.page.locator('button[data-migrate-browse="Finance"]').click();await f.page.waitForFunction(()=>/inside the Windows folder/.test(document.querySelector('#migrateCheckStatus').textContent));
  assert.equal(await f.page.locator('input[data-migrate-dest="Finance"]').inputValue(),'E:\\Finance','a refused folder changes nothing');assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migrate from an admin computer: Another server needs no administrator rights here, sends both accounts only to Connect, browses the new server and keeps copying until cutover',async()=>{const f=await fixture(browser);try{
  f.state.isAdministrator=false;await goTool(f,'shares');await f.page.waitForTimeout(1100);
  assert(await f.page.locator('#migrateAdminNotice').isVisible(),'moving to this computer needs administrator rights');assert(/choose Another server/.test(await f.page.locator('#migrateAdminNotice').textContent()));
  assert(!await f.page.locator('#migrateTargetFields').isVisible(),'the new server fields start hidden');
  await f.page.locator('#migrateTargetOther').check();await f.page.waitForTimeout(100);
  assert(!await f.page.locator('#migrateAdminNotice').isVisible(),'another server needs no administrator rights here');
  assert(await f.page.locator('#migrateTargetFields').isVisible());assert(/never pass through this computer/.test(await f.page.locator('#migrateTargetHow').textContent()));
  assert(await f.page.locator('#migrateAccountOther').isChecked()&&await f.page.locator('#migrateAccountCurrent').isDisabled(),'the old server account must be typed from an admin computer');
  assert(/cannot pass your sign-in on/.test(await f.page.locator('#migrateAccountDetail').textContent()));
  await f.page.locator('#migrateSource').fill('FS-OLD-07');assert(await f.page.locator('#migrateConnect').isDisabled(),'Connect needs the new server too');
  await f.page.locator('#migrateTarget').fill('fs-new-02.example.com');await f.page.locator('#migrateUser').fill('EXAMPLE\\admin');await f.page.locator('#migratePassword').fill('Synthetic-Pa55');
  await f.page.locator('#migrateConnect').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Connecting');
  assert.deepEqual(migrateCalls(f,'discover')[0].body,{source:'FS-OLD-07',target:'fs-new-02.example.com',user:'EXAMPLE\\admin',password:'Synthetic-Pa55',targetUser:'EXAMPLE\\admin',targetPassword:'Synthetic-Pa55'},'the same account reaches both servers by default');
  assert.equal(await f.page.locator('#migratePassword').inputValue(),'','the password leaves the page after Connect');
  assert(await f.page.locator('#migrateTarget').isDisabled()&&await f.page.locator('#migrateTargetHere').isDisabled(),'the new server is fixed once connected');
  Object.assign(f.state.migrate,{running:false,action:'',status:'discovered',message:'Found 3 share(s) on FS-OLD-07.',discovery:migrateDiscoveryFixture()});
  await f.page.waitForFunction(()=>document.querySelectorAll('.migrate-share').length===3);
  assert(await f.page.locator('#migrateCheck').isEnabled(),'Check plan works without administrator rights here');
  f.pickCalls.length=0;await f.page.locator('[data-migrate-row="Finance"] [data-migrate-browse]').click();await f.page.waitForTimeout(200);
  assert.equal(f.pickCalls.length,1);assert.equal(f.pickCalls[0].kind,'remote');assert.equal(f.pickCalls[0].host,'fs-new-02.example.com');assert(/on FS-NEW-02/.test(f.pickCalls[0].title));
  assert.equal(migrateCalls(f,'browse').length,0,'never this computer\'s own folder picker');
  await f.page.locator('#migrateCheck').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Checking');
  migrateChecked(f);await f.page.waitForTimeout(1100);
  assert(await f.page.locator('#migrateAutoRow').isVisible());assert(!await f.page.locator('#migrateAuto').isChecked());
  await f.page.locator('#migrateAutoMinutes').selectOption('30');await f.page.locator('#migrateAuto').check();await f.page.waitForTimeout(200);
  assert.deepEqual(migrateCalls(f,'autosync').map(c=>c.body),[{minutes:30}]);await f.page.waitForTimeout(1100);
  assert(/Runs while this application stays open/.test(await f.page.locator('#migrateAutoNote').textContent()));
  await f.page.locator('#migrateAuto').uncheck();await f.page.waitForTimeout(200);assert.deepEqual(migrateCalls(f,'autosync')[1].body,{minutes:0});
  await f.page.locator('#migrateCopy').click();await f.page.waitForTimeout(200);
  if(await f.page.locator('#migrateDialog').isVisible()){assert(/FS-NEW-02/.test(await f.page.locator('#migrateDialog').textContent()),'the confirmation names the new server');}
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migrate Connect as offers another account, sends it only to Connect and asks for it after access is denied',async()=>{const f=await fixture(browser);try{
  await goTool(f,'shares');await f.page.locator('#migrateSource').fill('FS-OLD-07');
  assert(await f.page.locator('#migrateAccountCurrent').isChecked());assert(!await f.page.locator('#migrateAccountFields').isVisible(),'account fields start hidden');
  await f.page.locator('#migrateConnect').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Connecting');
  assert.deepEqual(migrateCalls(f,'discover').map(c=>c.body),[{source:'FS-OLD-07'}],'this Windows account sends no account');
  Object.assign(f.state.migrate,{running:false,action:'',status:'discoverfailed',message:'Windows refused access on FS-OLD-07 for this Windows account.',accessDenied:true,endedAtUnixMs:Date.now()});
  await f.page.waitForFunction(()=>document.querySelector('#migrateAccountOther').checked&&!document.querySelector('#migrateAccountFields').classList.contains('hidden'));
  assert.equal(await f.page.evaluate(()=>document.activeElement.id),'migrateUser','access denied focuses the user name');
  assert.equal(await f.page.locator('#migratePassword').getAttribute('type'),'password');assert.equal(await f.page.locator('#migratePassword').getAttribute('autocomplete'),'new-password');
  await f.page.locator('#migrateConnect').click();assert(/Type the user name of an administrator on FS-OLD-07/.test(await f.page.locator('#migrateConnectStatus').textContent()));
  await f.page.locator('#migrateUser').fill('EXAMPLE\\admin');await f.page.locator('#migrateConnect').click();assert.equal(await f.page.locator('#migrateConnectStatus').textContent(),'Type the password for EXAMPLE\\admin.');
  assert.equal(await f.page.evaluate(()=>document.activeElement.id),'migratePassword');assert.equal(migrateCalls(f,'discover').length,1,'nothing sent without a password');
  await f.page.locator('#migratePassword').fill('Synthetic-Pa55');await f.page.locator('#migratePassword').press('Enter');await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Connecting');
  assert.deepEqual(migrateCalls(f,'discover')[1].body,{source:'FS-OLD-07',user:'EXAMPLE\\admin',password:'Synthetic-Pa55'});assert.equal(await f.page.locator('#migratePassword').inputValue(),'','the password leaves the page after Connect');
  Object.assign(f.state.migrate,{running:false,action:'',status:'discovered',message:'Found 3 share(s) on FS-OLD-07.',accessDenied:false,discovery:migrateDiscoveryFixture()});
  await f.page.waitForFunction(()=>document.querySelectorAll('.migrate-share').length===3);
  assert.equal(await f.page.locator('#migratePassword').getAttribute('placeholder'),'Password (kept for this session)');
  await f.page.locator('#migrateConnect').click();await f.page.waitForFunction(()=>document.querySelector('#migrateTabBadge').textContent==='Connecting');
  assert.deepEqual(migrateCalls(f,'discover')[2].body,{source:'FS-OLD-07',user:'EXAMPLE\\admin',password:''},'reconnecting reuses the held password');
  assert(await f.page.locator('#migrateUser').isDisabled()&&await f.page.locator('#migrateAccountCurrent').isDisabled(),'account inputs lock while busy');
  Object.assign(f.state.migrate,{running:false,action:'',status:'discovered'});await f.page.waitForTimeout(1100);
  await f.page.locator('#migrateReset').click();await f.page.waitForTimeout(1100);
  assert(await f.page.locator('#migrateAccountCurrent').isChecked());assert.equal(await f.page.locator('#migrateUser').inputValue(),'');assert(!await f.page.locator('#migrateAccountFields').isVisible());
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 const vmwareConnected=async f=>{
  await goTool(f,'environment');await f.page.locator('#vmServer').fill('vc01.example.com');await f.page.locator('#vmUser').fill('readonly@vsphere.local');await f.page.locator('#vmPassword').fill('Synthetic-Pa55');await f.page.locator('#vmConnect').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Reading');
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.vm.sizing=vmwareSizingFixture(false);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',message:'Read 4 VM(s) on 3 host(s) from vc01.example.com.',summary:vmwareSummaryFixture(),inventorySerial:1,outputFolder:'C:\\Reports\\VMware_vc01',reportPath:'C:\\Reports\\VMware_vc01\\VMware-Readiness-Report.html'});
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody tr.vm-row').length===4);
 };
 const vmwareCalls=(f,action)=>f.vmwareCalls.filter(c=>c.action===action&&c.method==='POST');
 // Each reading redraws the tables, so measure a table that is drawn, not one
 // caught between two draws.
 const hvuBox=async f=>{for(let i=0;i<20;i++){const b=await f.page.locator('#hvuHosts').boundingBox().catch(()=>null);if(b){return b;}await f.page.waitForTimeout(100);}return null;};
 await check('Hyper-V utilization: live tiles, sparklines, hosts, Cluster Shared Volumes and top VMs, every item clickable, polled only while shown',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  const inv=vmwareInventoryFixture();Object.assign(inv,{server:'hvcl01.example.com',serverType:'Hyper-V host',product:'Microsoft Windows Server 2025 Datacenter'});
  inv.hosts=inv.hosts.slice(0,2);inv.hosts[0].name='HV-A.example.com';inv.hosts[1].name='HV-B.example.com';inv.hosts.forEach(h=>{h.cluster=inv.clusters[0]&&inv.clusters[0].name;});
  inv.vms.forEach((x,i)=>{x.host=inv.hosts[i%2].name;x.source='hyperv';});
  f.vm.inventory=inv;f.vm.plan=vmwarePlanFixture();
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',server:'hvcl01.example.com',account:'',summary:Object.assign(vmwareSummaryFixture(),{server:'hvcl01.example.com',serverType:'Hyper-V host'}),inventorySerial:3});
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='hvcl01.example.com');
  const pts=n=>Array.from({length:n},(_,i)=>20+i%7*5);
  const vmA=inv.vms[0],vmB=inv.vms[1];
  f.hvperf.view={status:'live',interval:10,at:'2026-11-29T09:30:00Z',cluster:'HVCL01',warming:false,
   totals:{cpuPercent:37,memoryUsed:200*2**30,memoryTotal:512*2**30,netBps:25e6,netLinkBps:5e9,processors:96,hostsUp:2,hosts:2,vmsRunning:1,vms:2,vcpusRunning:8},
   hosts:[{name:'HV-A',state:'up',error:'',logicalProcessors:48,cpuPercent:52,memoryTotal:256*2**30,memoryFree:100*2**30,netRxBps:20e6,netTxBps:2e6,netLinkBps:2.5e9,diskReadBps:5e6,diskWriteBps:1e6,vmsRunning:1,vmsTotal:1},
    {name:'HV-B',state:'up',error:'',logicalProcessors:48,cpuPercent:22,memoryTotal:256*2**30,memoryFree:212*2**30,netRxBps:2e6,netTxBps:1e6,netLinkBps:2.5e9,diskReadBps:1e6,diskWriteBps:1e6,vmsRunning:0,vmsTotal:1}],
   vms:[{id:String(vmA.id).toUpperCase(),name:vmA.name,host:'HV-A',state:'running',vcpus:8,cpuPercent:61,memoryMB:16384,memoryAvailablePercent:40,uptimeSeconds:90000,heartbeat:'ok'},{id:String(vmB.id).toUpperCase(),name:vmB.name,host:'HV-B',state:'off',vcpus:4}],
   volumes:[{path:'C:\\ClusterStorage\\HV-CSV01',label:'HV-CSV01',fileSystem:'CSVFS',capacity:4*2**40,free:1.5*2**40,csv:true,host:'HV-A'}],
   times:pts(12),history:{'total:cpu':pts(12),'total:mem':pts(12),'total:net':pts(12).map(x=>x*1e5),'host:HV-A:cpu':pts(12),['vm:'+String(vmA.id).toUpperCase()+':cpu']:pts(12)},warnings:[]};
  await f.page.locator('#vmObjTab-utilization').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('#hvuData .hvu-tile').length>=6);
  assert(f.hvperf.calls.some(c=>c.method==='GET'&&c.host==='hvcl01.example.com'),'it asks for the connected host');
  for(const [w,h] of [[1440,1000],[1008,690]]){await f.page.setViewportSize({width:w,height:h});await f.page.locator('#vmInv').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/hyperv-utilization-'+w+'x'+h+'.png'});}
  assert(/Live · every 10 s/.test(await f.page.locator('#hvuStatus').textContent()));assert(/read only/.test(await f.page.locator('#hvuStatus').textContent()));
  assert.equal(await f.page.locator('[data-hvu-tile="cpu"] .hvu-tile-value').textContent(),'37%');
  assert.equal(await f.page.locator('[data-hvu-tile="storage"] .hvu-tile-label').textContent(),'Cluster Shared Volumes');
  assert(await f.page.locator('[data-hvu-tile="cpu"] .hvu-spark-line').count()===1,'the CPU tile draws its history');
  assert.deepEqual(await f.page.locator('#hvuHosts tbody td:first-child').allTextContents(),['HV-A.example.com','HV-B.example.com'],'hosts link to their pages under their inventory names');
  assert((await f.page.locator('#hvuVolumes').textContent()).includes('HV-CSV01'));
  assert.equal(await f.page.locator('#hvuVMs tbody tr').first().locator('td').first().textContent(),vmA.name,'the busiest VM comes first');
  // Clicking the memory tile sorts the VMs by memory; a VM name opens its page with its own history.
  await f.page.locator('[data-hvu-tile="memory"]').click();assert(await f.page.locator('[data-hvu-sort="mem"].on').count()===1);
  await f.page.locator('#hvuVMs tbody .vm-link',{hasText:vmA.name}).click();
  await f.page.waitForFunction(n=>document.querySelector('#vmDrawerTitle').textContent===n,vmA.name);
  await f.page.locator('#vmObjTab-utilization').click();await f.page.waitForFunction(()=>document.querySelector('[data-hvu-tile="cpu"] .hvu-tile-value'));
  assert.equal(await f.page.locator('[data-hvu-tile="cpu"] .hvu-tile-value').textContent(),'61%');
  // A host link opens the host, whose Utilization lists only its own VMs.
  await f.page.locator('[data-hvu-tile="host"]').click();await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='HV-A.example.com');
  await f.page.waitForFunction(()=>document.querySelector('#hvuVMs'));assert.equal(await f.page.locator('#hvuVMs tbody tr').count(),1);
  // The layout stays still between readings.
  await f.page.locator('#hvuHosts').waitFor({state:'visible'});
  const before=await hvuBox(f);f.hvperf.view.at='2026-11-29T09:30:10Z';f.hvperf.view.hosts[0].cpuPercent=88;
  await f.page.waitForFunction(()=>/88%/.test(document.querySelector('#hvuHosts').textContent),null,{timeout:8000});assert.deepEqual(await hvuBox(f),before,'a new reading moves nothing');
  // Read as another account: posted once, the password leaves the page.
  await f.page.locator('#hvuAccount summary').click();await f.page.locator('#hvuSignInOther').check();await f.page.locator('#hvuUser').fill('EXAMPLE\\monitor');await f.page.locator('#hvuPassword').fill('Synthetic-Pa55');await f.page.locator('#hvuUseAccount').click();
  await f.page.waitForFunction(()=>/Reading as EXAMPLE/.test(document.querySelector('#hvuAccountWhy').textContent));
  assert.deepEqual(f.hvperf.calls.filter(c=>c.method==='POST').map(c=>c.body),[{host:'hvcl01.example.com',user:'EXAMPLE\\monitor',password:'Synthetic-Pa55'}]);assert.equal(await f.page.locator('#hvuPassword').inputValue(),'');
  // Leaving the tab stops asking.
  await f.page.locator('#vmObjTab-vms').click();await f.page.waitForTimeout(300);const n=f.hvperf.calls.length;await f.page.waitForTimeout(6000);assert.equal(f.hvperf.calls.length,n,'nothing is polled while no live figures are shown');
 }finally{await f.close();}});
 await check('Utilization: the first reading shows its steps and progress, the nodes read so far, and is asked for every second',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  const inv=vmwareInventoryFixture();Object.assign(inv,{server:'hvcl01.example.com',serverType:'Hyper-V host',product:'Microsoft Windows Server 2025 Datacenter'});
  inv.hosts=inv.hosts.slice(0,2);inv.hosts[0].name='HV-A.example.com';inv.hosts[1].name='HV-B.example.com';
  inv.vms.forEach((x,i)=>{x.host=inv.hosts[i%2].name;x.source='hyperv';});
  f.vm.inventory=inv;f.vm.plan=vmwarePlanFixture();
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',server:'hvcl01.example.com',account:'',summary:Object.assign(vmwareSummaryFixture(),{server:'hvcl01.example.com',serverType:'Hyper-V host'}),inventorySerial:3});
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='hvcl01.example.com');
  const hostA={name:'HV-A',state:'up',error:'',logicalProcessors:48,cpuPercent:52,memoryTotal:256*2**30,memoryFree:100*2**30,vmsRunning:0,vmsTotal:0};
  const base={host:'hvcl01.example.com',interval:10,cluster:'HVCL01',totals:{},hosts:[],vms:[],volumes:[],times:[],history:{},warnings:[]};
  f.hvperf.view=Object.assign({},base,{status:'starting',startedAt:new Date(Date.now()-4000).toISOString(),progress:{step:'nodes',done:1,total:2}});
  await f.page.locator('#vmObjTab-utilization').click();
  await f.page.locator('#hvuStatus [data-hvu-progress="nodes"]').waitFor();
  assert(/Reading hosts: 1 of 2 done/.test(await f.page.locator('#hvuStatus').textContent()));
  assert.equal(await f.page.locator('#hvuStatus [role="progressbar"]').getAttribute('aria-valuenow'),'58');
  assert(await f.page.locator('#hvuData .hvu-wait').count()===1,'the tiles wait with Reading…');
  const statusH=await f.page.locator('#hvuStatus').evaluate(e=>e.getBoundingClientRect().height);
  const n0=f.hvperf.calls.filter(c=>c.method==='GET').length;await f.page.waitForTimeout(2600);
  assert(f.hvperf.calls.filter(c=>c.method==='GET').length-n0>=2,'the first reading is asked for every second');
  // The nodes read so far show at once, with the progress still in the status line.
  f.hvperf.view=Object.assign({},base,{status:'live',partial:true,at:'2026-11-30T07:00:02Z',startedAt:new Date(Date.now()-5000).toISOString(),progress:{step:'nodes',done:1,total:2},hosts:[hostA],totals:{cpuPercent:52,memoryUsed:156*2**30,memoryTotal:256*2**30,processors:48,hostsUp:1,hosts:1}});
  await f.page.waitForFunction(()=>!document.querySelector('#hvuData .hvu-wait')&&document.querySelector('#hvuHosts'),null,{timeout:4000});
  assert(/First reading in progress/.test(await f.page.locator('#hvuStatus').textContent()));assert(await f.page.locator('#hvuStatus [data-hvu-progress]').count()===1);
  // The whole reading ends the progress; the status line keeps its height.
  f.hvperf.view=Object.assign({},base,{status:'live',warming:false,at:'2026-11-30T07:00:04Z',hosts:[hostA,Object.assign({},hostA,{name:'HV-B',cpuPercent:20})],totals:{cpuPercent:36,memoryUsed:300*2**30,memoryTotal:512*2**30,processors:96,hostsUp:2,hosts:2},times:[1],history:{'total:cpu':[36]}});
  await f.page.waitForFunction(()=>!document.querySelector('#hvuStatus [data-hvu-progress]')&&/^Live/.test(document.querySelector('#hvuStatus').textContent),null,{timeout:4000});
  assert.equal(await f.page.locator('#hvuStatus').evaluate(e=>e.getBoundingClientRect().height),statusH,'the status line does not change height');
  const n1=f.hvperf.calls.filter(c=>c.method==='GET').length;await f.page.waitForTimeout(2600);
  assert(f.hvperf.calls.filter(c=>c.method==='GET').length-n1<=1,'once live it goes back to every 5 seconds');
 }finally{await f.close();}});
 await check('Hyper-V Summary: hardware, configuration, live usage bars, related objects and issues for the host, cluster and VMs, still between readings',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  const inv=vmwareInventoryFixture();Object.assign(inv,{server:'HV-A.example.com',serverType:'Hyper-V host',product:'Microsoft Windows Server 2025 Datacenter',warnings:['This host is a member of failover cluster HVCL01. Only its own VMs were read; read each cluster node to see every VM.']});
  inv.hosts=[Object.assign(inv.hosts[0],{name:'HV-A.example.com',datacenter:'HV-A.example.com',cluster:'HVCL01',vendor:'Example',model:'R760',cpuModel:'Xeon Gold',sockets:2,cores:24,threads:48,memoryBytes:256*2**30,version:'Microsoft Windows Server 2025 Datacenter',build:'26100',
   details:{serialNumber:'SVC1234',biosVendor:'Example Inc.',biosVersion:'2.19.1',bootTime:'2026-11-20T06:00:00Z',managementIp:'192.0.2.21/23',domain:'example.com',hyperV:{vmPath:'C:\\ClusterStorage\\HV-CSV01',vhdPath:'C:\\ClusterStorage\\HV-CSV01\\Disks',enhancedSession:'Off',numaSpanning:'On',liveMigration:'On',liveMigrationMax:2}}})];
  inv.clusters=[{name:'HVCL01',datacenter:'HV-A.example.com',hosts:1,cpuCores:24,memoryBytes:256*2**30}];
  inv.vms.forEach(x=>{x.host='HV-A.example.com';x.datacenter='HV-A.example.com';x.cluster='HVCL01';x.source='hyperv';});
  f.vm.inventory=inv;f.vm.plan=vmwarePlanFixture();
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',server:'HV-A.example.com',account:'',summary:Object.assign(vmwareSummaryFixture(),{server:'HV-A.example.com',serverType:'Hyper-V host'}),inventorySerial:4});
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='HV-A.example.com');
  // Before the first reading every bar is drawn, waiting.
  const cards=async()=>f.page.locator('#vmDrawerBody .vm-card h4 > span:first-child').allTextContents();
  assert.deepEqual(await cards(),['Hardware','Configuration','Capacity and usage','Related objects','Alarms and issues'],'the host read is shown as a host, like an ESXi host');
  const rows=()=>f.page.locator('#vmDrawerBody .hvs-row .vm-usage-label span:first-child').allTextContents();
  assert.deepEqual(await rows(),['CPU in use','Memory in use','Memory given to VMs','Storage used','Network']);
  const body=await f.page.locator('#vmDrawerBody').textContent();
  for(const t of ['SVC1234','Example Inc. 2.19.1','192.0.2.21 / 255.255.254.0 (/23)','example.com','Enhanced sessionOff','NUMA spanningOn','On, 2 at once','C:\\ClusterStorage\\HV-CSV01\\Disks']){assert(body.includes(t),t+' in '+body);}
  assert.equal(await f.page.locator('#vmHostsWatch li').count(),1,'the read\'s warnings are its issues');
  const boxes=async()=>f.page.locator('#vmDrawerBody .vm-card').evaluateAll(l=>l.map(e=>{const r=e.getBoundingClientRect();return [Math.round(r.x),Math.round(r.y),Math.round(r.width),Math.round(r.height)];}));
  await f.page.setViewportSize({width:1008,height:690});await f.page.waitForTimeout(200);const waiting=await boxes();
  const vmA=inv.vms[0];
  f.hvperf.view={status:'live',interval:10,at:'2026-11-29T09:30:00Z',cluster:'HVCL01',warming:false,
   hosts:[{name:'HV-A',state:'up',error:'',logicalProcessors:48,cpuPercent:52,memoryTotal:256*2**30,memoryFree:100*2**30,netRxBps:20e6,netTxBps:2e6,netLinkBps:2.5e9,vmsRunning:1,vmsTotal:1},
    {name:'HV-B',state:'up',error:'',logicalProcessors:48,cpuPercent:22,memoryTotal:256*2**30,memoryFree:212*2**30,netRxBps:2e6,netTxBps:1e6,netLinkBps:2.5e9,vmsRunning:0,vmsTotal:0}],
   vms:[{id:String(vmA.id).toUpperCase(),name:vmA.name,host:'HV-A',state:'running',vcpus:8,cpuPercent:61,memoryMB:16384,memoryAvailablePercent:40,uptimeSeconds:90000,heartbeat:'ok'}],
   volumes:[{path:'C:\\ClusterStorage\\HV-CSV01',label:'HV-CSV01',fileSystem:'CSVFS',capacity:4*2**40,free:1.5*2**40,csv:true,host:'HV-A'}],history:{}};
  await f.page.waitForFunction(()=>/^52% of 48/.test(document.querySelector('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').textContent),null,{timeout:8000});
  {const now=await boxes();if(JSON.stringify(now)!==JSON.stringify(waiting)){console.log(JSON.stringify(waiting),JSON.stringify(now));await f.page.screenshot({path:shots+'/hvs-moved.png'});}assert.deepEqual(now,waiting,'the figures arrive without moving anything');}
  assert(/^Live, updated/.test(await f.page.locator('#vmDrawerBody .hvs-status').textContent()));
  assert.equal(await f.page.locator('#vmDrawerBody .hvs-row').nth(0).locator('.vm-bar-meter>span').evaluate(e=>e.style.width),'52%');
  assert(/, CSV$/.test(await f.page.locator('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').nth(3).textContent()),'Cluster Shared Volumes are named');
  f.hvperf.view.at='2026-11-29T09:30:10Z';f.hvperf.view.hosts[0].cpuPercent=91;
  await f.page.waitForFunction(()=>/^91%/.test(document.querySelector('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').textContent),null,{timeout:8000});
  assert(await f.page.locator('#vmDrawerBody .hvs-row').nth(0).locator('.vm-bar-meter.full').count()===1,'a busy host turns its bar red');
  assert.deepEqual(await boxes(),waiting,'a new reading moves nothing');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.waitForTimeout(200);await f.page.locator('#vmDrawer').screenshot({path:shots+'/hyperv-summary-host-1440.png'});await f.page.setViewportSize({width:1008,height:690});
  // Cards are clickable: the VMs tile opens the VMs, Utilization opens the live tab.
  await f.page.locator('#vmDrawerBody .vm-stat',{hasText:'VMs'}).first().click();assert.equal(await f.page.locator('#vmObjTab-vms').getAttribute('aria-selected'),'true');
  await f.page.locator('#vmObjTab-summary').click();await f.page.locator('#vmDrawerBody .vm-card-more',{hasText:'Utilization'}).click();assert.equal(await f.page.locator('#vmObjTab-utilization').getAttribute('aria-selected'),'true');
  // The cluster: totals of every node in the live read.
  await openTree(f,'HVCL01');await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='HVCL01');
  assert((await cards()).includes('Capacity and usage')&&(await cards()).includes('Alarms and issues'));
  await f.page.waitForFunction(()=>/2 of 2 hosts up/.test(document.querySelector('#vmDrawerBody .hvs-facts').textContent),null,{timeout:8000});
  assert(/^57% of 96/.test(await f.page.locator('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').first().textContent()),'CPU across both nodes');
  // A VM: its own CPU and memory, then its storage.
  await openVm(f,vmA.id);await f.page.waitForFunction(()=>document.querySelector('#vmDrawerBody .hvs-row'));
  await f.page.waitForFunction(()=>/^61% of 8 vCPU/.test(document.querySelector('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').textContent),null,{timeout:8000});
  assert.equal(await f.page.locator('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').nth(1).textContent(),'60% of 16.0 GB assigned');
  assert(/Up for 1 d 1 h, heartbeat ok/.test(await f.page.locator('#vmDrawerBody .hvs-facts').textContent()));
  await f.page.setViewportSize({width:1440,height:1000});await f.page.waitForTimeout(200);await f.page.locator('#vmDrawer').screenshot({path:shots+'/hyperv-summary-vm-1440.png'});
 }finally{await f.close();}});
 await check('Hyper-V Summary: a host read by its address matches the live read, which names it by its computer name',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  const inv=vmwareInventoryFixture(),ip='192.0.2.45';Object.assign(inv,{server:ip,serverType:'Hyper-V host',product:'Microsoft Windows Server 2025 Datacenter',warnings:[]});
  inv.hosts=[Object.assign(inv.hosts[0],{name:ip,datacenter:ip,cluster:'HVCL01',threads:48,memoryBytes:256*2**30})];
  inv.clusters=[{name:'HVCL01',datacenter:ip,hosts:1,cpuCores:24,memoryBytes:256*2**30}];
  inv.vms.forEach(x=>{x.host=ip;x.datacenter=ip;x.cluster='HVCL01';x.source='hyperv';});
  f.vm.inventory=inv;f.vm.plan=vmwarePlanFixture();
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',server:ip,account:'',summary:Object.assign(vmwareSummaryFixture(),{server:ip,serverType:'Hyper-V host'}),inventorySerial:4});
  await f.page.waitForFunction(ip=>document.querySelector('#vmDrawerTitle').textContent===ip,ip);
  f.hvperf.view={status:'live',host:ip,entryHost:'HV-HOST02',interval:10,at:'2026-11-29T09:30:00Z',cluster:'HVCL01',warming:false,
   hosts:[{name:'HV-HOST01',state:'up',error:'',logicalProcessors:48,cpuPercent:12,memoryTotal:256*2**30,memoryFree:200*2**30,netRxBps:1e6,netTxBps:1e6,netLinkBps:2.5e9},
    {name:'HV-HOST02',state:'up',error:'',logicalProcessors:64,cpuPercent:37,memoryTotal:96*2**30,memoryFree:48*2**30,netRxBps:3e6,netTxBps:1e6,netLinkBps:2.5e9}],
   vms:[],volumes:[{path:'C:\\',label:'',fileSystem:'NTFS',capacity:500*2**30,free:250*2**30,csv:false,host:'HV-HOST02'}],history:{}};
  await f.page.waitForFunction(()=>/^37% of 64/.test(document.querySelector('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').textContent),null,{timeout:8000});
  const labels=await f.page.locator('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').allTextContents();
  assert(!labels.some(t=>/Not in the live read/.test(t)),labels.join(' | '));
  assert(/^50% of 96/.test(labels[1]),labels[1]);assert(/^250 GB of 500 GB|^250/.test(labels[3]),labels[3]);
 }finally{await f.close();}});
 await check('Hyper-V cluster: every node is listed with its own VMs, and a node not read offers Read the cluster again right there',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  const inv=vmwareInventoryFixture(),ip='192.0.2.45';Object.assign(inv,{server:ip,serverType:'Hyper-V host',product:'Microsoft Windows Server 2025 Datacenter',warnings:['NODE03 owns DB01, which are not listed until it is read.']});
  const base=inv.hosts[0];
  inv.hosts=[Object.assign({},base,{name:'NODE01',datacenter:ip,cluster:'HVCL01',reach:'NODE01'}),Object.assign({},base,{name:'NODE02',datacenter:ip,cluster:'HVCL01',reach:'192.0.2.33'}),
   {name:'NODE03',datacenter:ip,cluster:'HVCL01',version:'Windows',connectionState:'notResponding',powerState:'unknown',readError:'Could not connect to NODE03: WinRM cannot complete the operation.',addresses:['192.0.2.34'],vmCount:0}];
  inv.clusters=[{name:'HVCL01',datacenter:ip,hosts:3,cpuCores:48,memoryBytes:512*2**30}];
  inv.vms.forEach((x,i)=>{x.host=i%2?'NODE02':'NODE01';x.datacenter=ip;x.cluster='HVCL01';x.source='hyperv';});
  f.vm.inventory=inv;f.vm.plan=vmwarePlanFixture();
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',server:ip,account:'',summary:Object.assign(vmwareSummaryFixture(),{server:ip,serverType:'Hyper-V host'}),inventorySerial:7});
  await f.page.waitForFunction(()=>Array.from(document.querySelectorAll('#vmInvTree .vm-inv-label')).some(e=>e.textContent==='NODE03'));
  const lines=await treeLines(f);assert(lines.includes('3 NODE01')&&lines.includes('3 NODE02')&&lines.includes('3 NODE03'),lines.join(' | '));
  assert(await f.page.locator('#vmHvAllNodes').isChecked(),'every node is read by default');
  await f.page.locator('#vmInvTree li.vm-inv-item',{hasText:'NODE03'}).last().locator('> .vm-inv-row .vm-inv-label').click();
  const box=f.page.locator('[data-hv-node-retry="NODE03"]');await box.waitFor();assert(/WinRM/.test(await box.textContent()));assert(/192\.0\.2\.34/.test(await box.textContent()));
  await box.locator('button',{hasText:'Read the cluster again'}).click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Reading');
  assert.deepEqual(vmwareCalls(f,'hyperv').at(-1).body,{host:ip,user:'',password:'',onlyThisHost:false},'the cluster is read again with the same sign-in');
 }finally{await f.close();}});
 await check('Hyper-V: an inventory of one cluster node, saved by an older version, offers Read the cluster again on its Summary and cluster page',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  const inv=vmwareInventoryFixture(),ip='192.0.2.33';Object.assign(inv,{server:ip,serverType:'Hyper-V host',product:'Microsoft Windows Server 2025 Datacenter',collectedAt:'2026-11-30T07:11:00Z',warnings:['This host is a member of failover cluster HVCL01. Only its own VMs were read; read each cluster node to see every VM.']});
  inv.hosts=[Object.assign(inv.hosts[0],{name:ip,datacenter:ip,cluster:'HVCL01'})];inv.clusters=[{name:'HVCL01',datacenter:ip,hosts:1,cpuCores:16,memoryBytes:96*2**30}];
  inv.vms.forEach(x=>{x.host=ip;x.datacenter=ip;x.cluster='HVCL01';x.source='hyperv';});
  f.vm.inventory=inv;f.vm.plan=vmwarePlanFixture();
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',server:ip,account:'',summary:Object.assign(vmwareSummaryFixture(),{server:ip,serverType:'Hyper-V host',collectedAt:'2026-11-30 09:43'}),inventorySerial:9});
  await f.page.waitForFunction(ip=>document.querySelector('#vmDrawerTitle').textContent===ip,ip);
  const one=f.page.locator('#vmDrawerBody [data-hv-one-node]');await one.waitFor();
  const local=await f.page.evaluate(()=>{const d=new Date('2026-11-30T07:11:00Z'),p=n=>(n<10?'0':'')+n;return d.getFullYear()+'-'+p(d.getMonth()+1)+'-'+p(d.getDate())+' '+p(d.getHours())+':'+p(d.getMinutes());});
  assert((await f.page.locator('#vmDrawerBody').textContent()).includes('Read at'+local),'Read at is the inventory\'s own time, not another connection\'s');
  await f.page.locator('#vmInvTree .vm-inv-label',{hasText:'HVCL01'}).first().click();
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='HVCL01');
  const cl=f.page.locator('#vmDrawerBody [data-hv-one-node]');assert(/Only the node that was read is shown/.test(await cl.textContent()));
  await cl.locator('[data-hv-read-cluster]').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Reading');
  assert.deepEqual(vmwareCalls(f,'hyperv').at(-1).body,{host:ip,user:'',password:'',onlyThisHost:false});
 }finally{await f.close();}});
 await check('vCenter and ESXi: the top page, cluster, host and VM Summary show live Capacity and usage while the sign-in is held',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  const inv=f.vm.inventory,vmA=inv.vms[0];
  Object.assign(f.state.vmware,{connections:[{server:'vc01.example.com',kind:'vsphere',serverType:'vCenter Server',account:'readonly@vsphere.local',signedIn:true,active:true,vms:4,hosts:3}],inventorySerial:2});
  const host=(n,cpu)=>({name:n,state:'up',error:'',cluster:'Prod-Cluster',datacenter:'DC-East',cpuSource:'vSphere',logicalProcessors:64,cpuPercent:cpu,memoryTotal:512*2**30,memoryFree:256*2**30,netRxBps:12e6,netTxBps:3e6,netLinkBps:4e10});
  f.vcperf.view={status:'live',interval:20,at:'2026-11-29T09:30:00Z',warming:false,hosts:[host('esx01.example.com',40),host('esx02.example.com',20),host('esx03.example.com',0)],
   vms:[{id:vmA.id,name:vmA.name,host:'esx01.example.com',state:'running',vcpus:4,cpuPercent:50,memoryMB:16384,activeMB:4096,uptimeSeconds:3600,heartbeat:'ok'}],
   volumes:[{path:'DS-SSD-01',label:'DS-SSD-01',fileSystem:'VMFS',capacity:4*2**40,free:1*2**40,datacenter:'DC-East',hostNames:['esx01.example.com','esx02.example.com']}],history:{},warnings:[]};
  const rows=()=>f.page.locator('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').allTextContents();
  await f.page.locator('#vmInvTree .vm-inv-row').first().locator('.vm-inv-label').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmDrawerBody .hvs-row').length===5&&!/Reading/.test(document.querySelector('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').textContent));
  assert(f.vcperf.calls.some(c=>c.method==='GET'&&c.server==='vc01.example.com'),'the live read is the Discovery sign-in\'s');
  let r=await rows();assert.equal(r[0],'20% of 192 threads',r.join(' | '));assert(/^3(\.0)? TB of 4(\.0)? TB/.test(r[3]),r[3]);
  // The same cards as a host's Summary, the hosts added up (rule 103).
  const cards=()=>f.page.locator('#vmDrawerBody .vm-card h4 > span:first-child').allTextContents();
  assert.deepEqual(await cards(),['Hardware','Configuration','Capacity and usage','Related objects','Resources given to VMs','Alarms and issues']);
  const hw=await f.page.locator('#vmDrawerBody .vm-card').first().textContent();assert(/3 of 3 hosts connected/.test(hw)&&/3 x Example R760/.test(hw)&&/1\.5 TB/.test(hw),hw);
  const conf=await f.page.locator('#vmDrawerBody .vm-card').nth(1).textContent();assert(/3 x 8\.0\.2 build 22380479/.test(conf)&&/vSphere 8 Enterprise Plus/.test(conf),conf);
  assert.equal(await f.page.locator('#vmHostsWatch').count(),1);
  await f.page.locator('#vmInvTree .vm-inv-label',{hasText:'Prod-Cluster'}).first().click();
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='Prod-Cluster'&&document.querySelectorAll('#vmDrawerBody .hvs-row').length===5);
  await f.page.waitForFunction(()=>!/Reading/.test(document.querySelector('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').textContent));
  assert.deepEqual(await cards(),['Hardware','Configuration','Capacity and usage','Related objects','Resources given to VMs','Alarms and issues'],'a cluster too');
  assert(/HA|High availability/.test(await f.page.locator('#vmDrawerBody .vm-card').nth(1).textContent()));
  await f.page.locator('#vmInvTree .vm-inv-label',{hasText:'esx01.example.com'}).first().click();
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='esx01.example.com'&&document.querySelectorAll('#vmDrawerBody .hvs-row').length===5);
  await f.page.waitForFunction(()=>/^40%/.test(document.querySelector('#vmDrawerBody .hvs-row .vm-usage-label span:last-child').textContent));
  await openVm(f,vmA.id);
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmDrawerBody .hvs-row').length===2);
  await f.page.waitForFunction(()=>/active of/.test(document.querySelectorAll('#vmDrawerBody .hvs-row .vm-usage-label span:last-child')[1].textContent));
  // Without the sign-in (a saved inventory) the figures of the read stay.
  Object.assign(f.state.vmware,{connections:[{server:'vc01.example.com',kind:'vsphere',signedIn:false,active:true}],inventorySerial:3});
  await f.page.waitForTimeout(2500);
  await f.page.locator('#vmInvTree .vm-inv-label',{hasText:'esx02.example.com'}).first().click();
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='esx02.example.com');
  await f.page.waitForTimeout(400);assert.equal(await f.page.locator('#vmDrawerBody .hvs-row').count(),0);
 }finally{await f.close();}});
 await check('ESXi: a read of one host opens at that host\'s Summary, like a Hyper-V host',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  // A vCenter without its sign-in keeps the read's figures in the same cards.
  await f.page.locator('#vmInvTree .vm-inv-row').first().locator('.vm-inv-label').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmDrawerBody .vm-card').length>=5);
  assert.deepEqual(await f.page.locator('#vmDrawerBody .vm-card h4 > span:first-child').allTextContents(),['Hardware','Configuration','Capacity and usage','Related objects','Resources given to VMs','Alarms and issues']);
  assert(/Figures from the read/.test(await f.page.locator('#vmDrawerBody .vm-card').nth(2).textContent()));
  const inv=vmwareInventoryFixture();Object.assign(inv,{server:'esx01.example.com',serverType:'ESXi host',product:'VMware ESXi 8.0.2',clusters:[],hosts:[inv.hosts[0]]});inv.hosts[0].cluster='';inv.hosts[0].details.alarms=['Host memory usage'];
  inv.vms.forEach(v=>{v.host='esx01.example.com';v.cluster='';});
  f.vm.inventory=inv;f.vm.attention=['Host esx01.example.com alarm: Host memory usage.'];Object.assign(f.state.vmware,{server:'esx01.example.com',summary:Object.assign(vmwareSummaryFixture(),{server:'esx01.example.com',serverType:'ESXi host'}),inventorySerial:5});
  await f.page.waitForFunction(()=>/esx01\.example\.com/.test(document.querySelector('#vmInvTree .vm-inv-row .vm-inv-label').textContent));
  await f.page.locator('#vmInvTree .vm-inv-row').first().locator('.vm-inv-label').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerBody .vm-card'));
  assert.deepEqual(await f.page.locator('#vmDrawerBody .vm-card h4 > span:first-child').allTextContents(),['Hardware','Configuration','Capacity and usage','Related objects','Alarms and issues']);
  assert(/Read at/.test(await f.page.locator('#vmDrawerBody .vm-card').nth(1).textContent()),'the root says when it was read');
  assert.deepEqual(await f.page.locator('#vmHostsWatch li').allTextContents(),['Host esx01.example.com alarm: Host memory usage.'],'the root lists discovery\'s attention items once');
 }finally{await f.close();}});
 await check('VMware utilization: live tiles for vCenter, clusters, hosts, VMs and datastores, every item clickable, read with the Discovery sign-in',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  const inv=f.vm.inventory,vmA=inv.vms[0],vmB=inv.vms[1],pts=n=>Array.from({length:n},(_,i)=>15+i%6*6);
  const host=(n,cpu,run)=>({name:n,state:'up',error:'',cluster:'Prod-Cluster',datacenter:'DC-East',cpuSource:'vSphere',logicalProcessors:64,cpuPercent:cpu,cpuUsedMhz:cpu*1024,cpuTotalMhz:102400,memoryTotal:512*2**30,memoryFree:300*2**30,netRxBps:12e6,netTxBps:3e6,netLinkBps:4e10,diskReadBps:8e6,diskWriteBps:4e6,ratesRead:true,vmsRunning:run,vmsTotal:run});
  f.vcperf.view={status:'live',interval:20,at:'2026-11-29T09:30:00Z',warming:false,
   totals:{cpuPercent:30,memoryUsed:636*2**30,memoryTotal:1536*2**30,netBps:45e6,processors:192,hostsUp:3,hosts:3,vmsRunning:2,vms:3,vcpusRunning:12},
   hosts:[host('esx01.example.com',45,1),host('esx02.example.com',30,1),host('esx03.example.com',15,0)],
   vms:[{id:vmA.id,name:vmA.name,host:'esx01.example.com',state:'running',vcpus:4,cpuPercent:72,memoryMB:16384,activeMB:4096,readyPercent:7.5,netBps:2e6,diskBps:9e6,uptimeSeconds:86400*3,heartbeat:'ok',ratesRead:true},
    {id:vmB.id,name:vmB.name,host:'esx02.example.com',state:'running',vcpus:8,cpuPercent:20,memoryMB:32768,activeMB:8192,readyPercent:0.4,netBps:1e5,diskBps:1e6,uptimeSeconds:7200,heartbeat:'degraded',ratesRead:true},
    {id:'vm-off',name:'OLD-OFF',host:'esx03.example.com',state:'off',vcpus:2}],
   volumes:[{path:'DS-SSD-01',label:'DS-SSD-01',fileSystem:'VMFS',capacity:4*2**40,free:1.5*2**40,datacenter:'DC-East',hostNames:['esx01.example.com','esx02.example.com','esx03.example.com'],provisioned:3*2**40},
    {path:'DS-NL-02',label:'DS-NL-02',fileSystem:'NFS',capacity:8*2**40,free:0.6*2**40,datacenter:'DC-East',hostNames:['esx02.example.com','esx03.example.com'],provisioned:9*2**40}],
   times:pts(12),history:{'total:cpu':pts(12),'cluster:DC-EAST/PROD-CLUSTER:cpu':pts(12),'host:ESX01.EXAMPLE.COM:cpu':pts(12),['vm:'+vmA.id.toUpperCase()+':cpu']:pts(12),'ds:DC-EAST/DS-SSD-01:used':pts(12)},warnings:[]};
  await f.page.locator('#vmObjTab-utilization').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('#hvuData .hvu-tile').length>=7);
  assert(f.vcperf.calls.some(c=>c.method==='GET'&&c.server==='vc01.example.com'),'it asks for the vCenter open in Discovery');
  assert.equal(f.hvperf.calls.length,0,'no Hyper-V read for a vCenter');
  for(const [w,h] of [[1440,1000],[1008,690]]){await f.page.setViewportSize({width:w,height:h});await f.page.locator('#vmInv').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-utilization-'+w+'x'+h+'.png'});}
  const status=await f.page.locator('#hvuStatus').textContent();assert(/Live · every 20 s/.test(status),status);assert(/readonly@vsphere\.local through vSphere/.test(status),status);
  assert(await f.page.locator('#hvuAccount').isHidden(),'vSphere reads with the Discovery sign-in, so no account fields');
  assert.equal(await f.page.locator('[data-hvu-tile="storage"] .hvu-tile-label').textContent(),'Datastores');
  assert(/GHz of/.test(await f.page.locator('[data-hvu-tile="cpu"] .hvu-tile-sub').textContent()));
  assert(await f.page.locator('[data-hvu-tile="cpu"] .hvu-spark-line').count()===1,'the CPU tile draws its history');
  assert.deepEqual(await f.page.locator('#hvuHosts tbody td:first-child').allTextContents(),['esx01.example.com','esx02.example.com','esx03.example.com']);
  assert((await f.page.locator('#hvuHosts thead').textContent()).includes('Cluster'));
  assert(/CPU ready/.test(await f.page.locator('#hvuVMs thead').textContent())&&/VMware Tools/.test(await f.page.locator('#hvuVMs thead').textContent()));
  assert(await f.page.locator('#hvuVMs td.hvu-hot').count()===1,'high CPU ready stands out');
  assert.equal(await f.page.locator('#hvuVolumes tbody tr').first().locator('td').first().textContent(),'DS-NL-02','the fullest datastore comes first');
  // The disk tile sorts the VMs by disk use.
  await f.page.locator('[data-hvu-tile="disk"]').click();assert(await f.page.locator('[data-hvu-sort="disk"].on').count()===1);
  // The cluster page adds up its hosts and has its own history.
  await f.page.locator('#hvuHosts tbody .vm-link',{hasText:'Prod-Cluster'}).first().click();
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='Prod-Cluster');
  await f.page.locator('#vmObjTab-utilization').click();await f.page.waitForFunction(()=>document.querySelector('[data-hvu-tile="hosts"]'));
  assert.equal(await f.page.locator('[data-hvu-tile="hosts"] .hvu-tile-label').textContent(),'Cluster Prod-Cluster');
  assert.equal(await f.page.locator('[data-hvu-tile="cpu"] .hvu-tile-value').textContent(),'30%');
  assert(await f.page.locator('[data-hvu-tile="cpu"] .hvu-spark-line').count()===1,'the cluster draws its own history');
  // A datastore's page: its space, mounts and the VMs with disks there.
  await f.page.locator('#hvuVolumes tbody .vm-link',{hasText:'DS-SSD-01'}).click();
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='DS-SSD-01');
  await f.page.locator('#vmObjTab-utilization').click();await f.page.waitForFunction(()=>document.querySelector('[data-hvu-tile="hosts"]'));
  assert.equal(await f.page.locator('[data-hvu-tile="storage"] .hvu-tile-value').textContent(),'63%');
  assert.equal(await f.page.locator('[data-hvu-tile="hosts"] .hvu-tile-value').textContent(),'3 hosts');
  assert(await f.page.locator('[data-hvu-tile="storage"] .hvu-spark-line').count()===1,'the datastore draws its space history');
  // A VM page shows ready time, network and disk; its host opens the host's Utilization.
  await f.page.locator('#hvuVMs tbody .vm-link',{hasText:vmA.name}).click();
  await f.page.waitForFunction(n=>document.querySelector('#vmDrawerTitle').textContent===n,vmA.name);
  await f.page.locator('#vmObjTab-utilization').click();await f.page.waitForFunction(()=>document.querySelector('[data-hvu-tile="disk"]'));
  assert.equal(await f.page.locator('[data-hvu-tile="cpu"] .hvu-tile-value').textContent(),'72%');assert(/7\.5% ready/.test(await f.page.locator('[data-hvu-tile="cpu"] .hvu-tile-sub').textContent()));
  await f.page.locator('[data-hvu-tile="host"]').click();await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='esx01.example.com');
  await f.page.waitForFunction(()=>document.querySelector('#hvuVMs'));assert.equal(await f.page.locator('#hvuVMs tbody tr').count(),1);
  const before=await hvuBox(f);f.vcperf.view.at='2026-11-29T09:30:20Z';f.vcperf.view.hosts[0].cpuPercent=91;
  await f.page.waitForFunction(()=>/91%/.test(document.querySelector('#hvuHosts').textContent),null,{timeout:8000});assert.deepEqual(await hvuBox(f),before,'a new reading moves nothing');
  await f.page.locator('#vmObjTab-summary').click();const n=f.vcperf.calls.length;await f.page.waitForTimeout(6000);assert.equal(f.vcperf.calls.length,n,'nothing is polled while the tab is not shown');
 }finally{await f.close();}});
 await check('Discovery keeps any number of vCenter, ESXi and Hyper-V connections open in tabs grouped by platform, switches without reading again and closes tabs',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  // Two vCenters and two Hyper-V hosts: the second Hyper-V host is shown.
  const hv=vmwareInventoryFixture();Object.assign(hv,{server:'hv01.example.com',serverType:'Hyper-V host',product:'Microsoft Windows Server 2022 Datacenter'});
  const hv2=vmwareInventoryFixture();Object.assign(hv2,{server:'hv02.example.com',serverType:'Hyper-V host',product:'Microsoft Windows Server 2025 Datacenter'});
  const vc2=vmwareInventoryFixture();Object.assign(vc2,{server:'esx02.example.com',serverType:'ESXi host'});
  const vcConn={server:'vc01.example.com',kind:'vsphere',serverType:'vCenter Server',account:'readonly@vsphere.local',signedIn:true,active:false,vms:4,hosts:3};
  const esxConn={server:'esx02.example.com',kind:'vsphere',serverType:'ESXi host',account:'root',signedIn:false,active:false,vms:4,hosts:3};
  const hvConn={server:'hv01.example.com',kind:'hyperv',serverType:'Hyper-V host',active:false,vms:4,hosts:3};
  const hv2Conn={server:'hv02.example.com',kind:'hyperv',serverType:'Hyper-V host',active:true,vms:4,hosts:3};
  f.vm.others={'vc01.example.com':{inventory:f.vm.inventory,plan:f.vm.plan,conn:vcConn},'esx02.example.com':{inventory:vc2,plan:f.vm.plan,conn:esxConn},'hv01.example.com':{inventory:hv,plan:f.vm.plan,conn:hvConn}};
  f.vm.inventory=hv2;
  Object.assign(f.state.vmware,{server:'hv02.example.com',account:'',summary:Object.assign(vmwareSummaryFixture(),{server:'hv02.example.com',serverType:'Hyper-V host'}),inventorySerial:2,
   connections:[vcConn,hvConn,esxConn,hv2Conn]});
  // Each connection has its own tab with its own counts, in a row per
  // platform; the tree holds only the connection shown.
  const tabs=f.page.locator('#vmConnTabs [data-conn-server]');
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmConnTabs [data-conn-server]').length===4);
  const rows=await f.page.locator('#vmConnTabs .vm-conn-group').evaluateAll(l=>l.map(r=>[r.querySelector('.vm-conn-group-label span').textContent,[...r.querySelectorAll('[data-conn-server]')].map(t=>t.getAttribute('data-conn-server')),!!r.querySelector('[data-conn-add]')]));
  assert.deepEqual(rows,[['VMware',['vc01.example.com','esx02.example.com'],true],['Hyper-V',['hv01.example.com','hv02.example.com'],true]],'VMware and Hyper-V tabs are separate, in the order they were opened, each row with an Add tab');
  assert.deepEqual(await tabs.evaluateAll(l=>l.map(t=>[t.getAttribute('aria-selected'),t.querySelector('.vm-conn-kind').textContent])),[['false','vCenter'],['false','ESXi'],['false','Hyper-V'],['true','Hyper-V']]);
  assert(/3 hosts · 4 VMs/.test(await tabs.nth(0).locator('.vm-conn-sub').textContent()),'a waiting tab shows its own counts');
  assert(/not signed in/.test(await tabs.nth(1).locator('.vm-conn-sub').textContent()),'a waiting tab without a sign-in says so');
  assert.equal(await f.page.locator('#vmInvTree li.vm-inv-conn').count(),0,'the other connections are not items in the tree');
  assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'hv02.example.com');
  // Change or read again opens only the shown connection's read section.
  await f.page.locator('#vmReadBarToggle').click();
  assert.equal(await f.page.locator('#vmReadPanels').getAttribute('data-kind'),'hyperv');
  assert(await f.page.locator('#vmHvRead').isVisible()&&!(await f.page.locator('#vmConnect').isVisible()),'only the Hyper-V read is shown');
  await f.page.locator('#vmReadBarToggle').click();
  const reads=f.vmwareCalls.filter(c=>c.action==='connect'||c.action==='hyperv').length;
  await tabs.nth(0).click();
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='vc01.example.com');
  assert.deepEqual(vmwareCalls(f,'switch').map(c=>c.body),[{server:'vc01.example.com'}]);
  assert.equal(f.vmwareCalls.filter(c=>c.action==='connect'||c.action==='hyperv').length,reads,'switching reads nothing');
  await f.page.waitForFunction(()=>{const t=document.querySelector('#vmConnTabs [data-conn-server="vc01.example.com"]');return t&&t.getAttribute('aria-selected')==='true';});
  assert.deepEqual(await tabs.evaluateAll(l=>l.map(t=>t.getAttribute('data-conn-server'))),['vc01.example.com','esx02.example.com','hv01.example.com','hv02.example.com'],'tabs keep their places when another is shown');
  // Keyboard: arrows move along every tab and Enter switches.
  await f.page.locator('#vmConnTabs [aria-selected="true"]').focus();await f.page.keyboard.press('ArrowRight');
  assert.equal(await f.page.evaluate(()=>document.activeElement.getAttribute('data-conn-server')),'esx02.example.com');
  await f.page.keyboard.press('Enter');
  await f.page.waitForFunction(()=>document.querySelector('#vmDrawerTitle').textContent==='esx02.example.com');
  assert.equal(vmwareCalls(f,'switch').length,2);
  await layoutAt(f,'connection tabs');
  // Closing a waiting tab leaves the one shown alone.
  await f.page.locator('#vmConnTabs [data-conn-close="hv01.example.com"]').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmConnTabs [data-conn-server]').length===3);
  assert.deepEqual(vmwareCalls(f,'reset').map(c=>c.body),[{server:'hv01.example.com',tab:true}]);
  assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'esx02.example.com');
  // A plan copying with vc01's session keeps its tab from closing, and blocks no read.
  f.state.vmware.planCopy={plans:['Wave 1'],servers:['vc01.example.com'],vms:1};
  await f.page.waitForFunction(()=>{const x=document.querySelector('#vmConnTabs [data-conn-close="vc01.example.com"]');return x&&x.disabled;});
  assert(/plan copying/.test(await tabs.nth(0).locator('.vm-conn-sub').textContent()));
  assert(!(await f.page.locator('#vmConnTabs [data-conn-close="esx02.example.com"]').isDisabled()),'other tabs still close');
  assert(await f.page.locator('#vmReadNotice').isHidden(),'no banner says reading another vCenter waits');
  await f.page.locator('#vmConnTabs [data-conn-add="vsphere"]').click();
  assert(!(await f.page.locator('#vmConnect').isDisabled())||!(await f.page.locator('#vmServer').inputValue()),'a new vCenter can be read while the plan copies');
  assert.equal(await f.page.locator('#vmServer').inputValue(),'','the server field starts empty for a new tab');
 }finally{await f.close();}});
 await check('Each Discovery connection, tab and tool returns to its last place, also after a restart',async()=>{const f=await fixture(browser);try{
  f.uiPlace.saved={};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await vmwareConnected(f);
  const hv=vmwareInventoryFixture();Object.assign(hv,{server:'hv01.example.com',serverType:'Hyper-V host',product:'Microsoft Windows Server 2022 Datacenter'});
  const vcConn={server:'vc01.example.com',kind:'vsphere',serverType:'vCenter Server',account:'readonly@vsphere.local',signedIn:true,active:true,vms:4,hosts:3};
  const hvConn={server:'hv01.example.com',kind:'hyperv',serverType:'Hyper-V host',active:false,vms:4,hosts:3};
  f.vm.others={'hv01.example.com':{inventory:hv,plan:f.vm.plan,conn:hvConn}};Object.assign(f.state.vmware,{connections:[vcConn,hvConn]});
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmConnTabs [data-conn-server]').length===2);
  const title=()=>f.page.locator('#vmDrawerTitle').textContent(),view=()=>f.page.locator('[data-inv-view][aria-selected="true"]').getAttribute('data-inv-view'),objTab=()=>f.page.locator('#vmObjTabs [aria-selected="true"]').getAttribute('data-obj-tab');
  const waitTitle=t=>f.page.waitForFunction(t=>document.querySelector('#vmDrawerTitle').textContent===t,t);
  // A place in vc01: the VMs view, SQL01 open on its Readiness tab.
  await f.page.setViewportSize({width:1904,height:1000});
  await f.page.locator('[data-inv-view="vms"]').click();await openVm(f,'vm-sql01');await waitTitle('SQL01');
  await f.page.locator('#vmObjTabs [data-obj-tab="readiness"]').click();const tab=await objTab();

  const tree=await treeLines(f);
  // Another connection opens at its own top and comes back to vc01's place.
  await f.page.locator('#vmConnTabs [data-conn-server="hv01.example.com"]').click();await waitTitle('hv01.example.com');
  assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Hyper-V host','a connection never opened before starts at its top');
  await f.page.locator('[data-inv-view="storage"]').click();
  await f.page.locator('#vmConnTabs [data-conn-server="vc01.example.com"]').click();await waitTitle('SQL01');
  assert.equal(await view(),'vms');assert.equal(await objTab(),tab,'the page tab is kept');assert.deepEqual(await treeLines(f),tree,'the same branches are open');
  await f.page.locator('#vmConnTabs [data-conn-server="hv01.example.com"]').click();await waitTitle('hv01.example.com');
  assert.equal(await view(),'storage','each connection keeps its own place');
  await f.page.locator('#vmConnTabs [data-conn-server="vc01.example.com"]').click();await waitTitle('SQL01');
  // Other top tabs and tools leave the place as it was.
  await f.page.keyboard.press('Alt+2');await f.page.keyboard.press('Alt+1');
  assert.equal(await title(),'SQL01');assert.equal(await view(),'vms');
  await goTool(f,'plans');await goTool(f,'environment');
  assert.equal(await title(),'SQL01');assert.equal(await objTab(),tab);
  // A tool's own scroll comes back too, also once its pane has moved between tabs.
  await goTool(f,'server');
  const cfg=await f.page.evaluate(()=>{const b=document.querySelector('#configBody');b.scrollTop=400;return b.scrollTop;});assert(cfg>0,'This server scrolls at this size');
  await goTool(f,'environment');await goTool(f,'movevms');await f.page.keyboard.press('Alt+3');await f.page.keyboard.press('Alt+1');await goTool(f,'server');
  await f.page.waitForFunction(y=>document.querySelector('#configBody').scrollTop===y,cfg);
  await goTool(f,'environment');await waitTitle('SQL01');
  // The VM page's own scroll comes back after Move VMs borrowed the pane.
  await f.page.setViewportSize({width:1008,height:690});
  const page=await f.page.evaluate(()=>{const b=document.querySelector('#vmwareBody');b.scrollTop=220;return b.scrollTop;});assert(page>0,'the VM page scrolls at this size');
  await goTool(f,'movevms');await goTool(f,'environment');
  await f.page.waitForFunction(y=>document.querySelector('#vmwareBody').scrollTop===y,page);
  await goTool(f,'plans');
  // Saved on this computer, so a restart opens the same tool and place.
  await f.page.waitForFunction(()=>true);await f.page.waitForTimeout(1600);
  const saved=f.uiPlace.saved;assert.equal(saved.top,'migration');assert.equal(saved.tools.migration,'plans');
  assert.equal(saved.inv['vc01.example.com|vCenter Server'].view,'vms');assert.equal(saved.inv['hv01.example.com|Hyper-V host'].view,'storage');
  assert(!JSON.stringify(saved).includes('Synthetic-Pa55'),'no password is remembered');
  await f.page.reload();
  await f.page.waitForFunction(()=>document.querySelector('[data-tool="plans"]').getAttribute('aria-pressed')==='true'&&document.querySelector('#tabButtonMigration').getAttribute('aria-selected')==='true');
  await f.page.keyboard.press('Alt+1');await f.page.waitForFunction(()=>document.querySelector('[data-tool="environment"]').getAttribute('aria-pressed')==='true');
  await waitTitle('SQL01');assert.equal(await view(),'vms');assert.equal(await objTab(),tab);
 }finally{await f.close();}});
 await check('Tabs move by dragging, Ctrl+Shift+arrows or the right-click menu, Add tabs stay last and the order comes back after a restart',async()=>{const f=await fixture(browser);try{
  f.uiPlace.saved={};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await vmwareConnected(f);
  const vc2=vmwareInventoryFixture();Object.assign(vc2,{server:'esx02.example.com',serverType:'ESXi host'});const vc3=vmwareInventoryFixture();Object.assign(vc3,{server:'esx03.example.com',serverType:'ESXi host'});
  const vcConn={server:'vc01.example.com',kind:'vsphere',serverType:'vCenter Server',account:'readonly@vsphere.local',signedIn:true,active:true,vms:4,hosts:3};
  const e2={server:'esx02.example.com',kind:'vsphere',serverType:'ESXi host',account:'root',signedIn:true,active:false,vms:4,hosts:3},e3=Object.assign({},e2,{server:'esx03.example.com'});
  f.vm.others={'esx02.example.com':{inventory:vc2,plan:f.vm.plan,conn:e2},'esx03.example.com':{inventory:vc3,plan:f.vm.plan,conn:e3}};Object.assign(f.state.vmware,{connections:[vcConn,e2,e3]});
  const row='#vmConnTabs .vm-conn-group[data-kind="vsphere"]';
  const order=()=>f.page.locator(row+' .vm-conn-strip > *').evaluateAll(l=>l.map(n=>{const t=n.querySelector('[data-conn-server]');return t?t.getAttribute('data-conn-server'):(n.getAttribute('data-conn-add')?'add':'?');}));
  await f.page.waitForFunction(r=>document.querySelectorAll(r+' [data-conn-server]').length===3,row);
  assert.deepEqual(await order(),['vc01.example.com','esx02.example.com','esx03.example.com','add']);
  const box=await f.page.locator('#vmConnTabs').boundingBox();
  // Drag: esx03 before vc01. Nothing is read or switched, and nothing else moves.
  const reads=f.vmwareCalls.length;
  await dragTo(f,row+' [data-conn-server="esx03.example.com"]',row+' [data-conn-server="vc01.example.com"]');
  await f.page.waitForFunction(r=>document.querySelector(r+' .vm-conn-strip').firstElementChild.querySelector('[data-conn-server="esx03.example.com"]'),row);
  assert.deepEqual(await order(),['esx03.example.com','vc01.example.com','esx02.example.com','add'],'dragging moves the tab and the Add tab stays last');
  assert.equal(f.vmwareCalls.length,reads,'moving a tab reads and switches nothing');
  assert.deepEqual(await f.page.locator('#vmConnTabs').boundingBox(),box,'moving a tab moves nothing else');
  assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'vc01.example.com');
  // Keyboard: Ctrl+Shift+Right moves the focused tab and keeps focus on it.
  await f.page.locator(row+' [data-conn-server="vc01.example.com"]').focus();await f.page.keyboard.press('Control+Shift+ArrowRight');
  assert.deepEqual(await order(),['esx03.example.com','esx02.example.com','vc01.example.com','add']);
  assert.equal(await f.page.evaluate(()=>document.activeElement.getAttribute('data-conn-server')),'vc01.example.com','focus stays on the moved tab');
  await f.page.keyboard.press('Control+Shift+ArrowRight');assert.equal((await order())[2],'vc01.example.com','the last tab never passes the Add tab');
  // The right-click menu: Move to the start; at the start Move left is off.
  await f.page.locator(row+' [data-conn-server="esx02.example.com"]').click({button:'right'});
  const menu=f.page.locator('.tm-menu');await menu.waitFor();
  assert.deepEqual(await menu.locator('button').evaluateAll(l=>l.map(b=>[b.textContent,b.disabled])),[['Move left',false],['Move right',false],['Move to the start',false],['Move to the end',false],['Put back the original order',false]]);
  await menu.locator('[data-tm-action="Move to the start"]').click();assert.equal(await menu.count(),0,'the menu closes');
  assert.deepEqual(await order(),['esx02.example.com','esx03.example.com','vc01.example.com','add']);
  await f.page.locator(row+' [data-conn-server="esx02.example.com"]').focus();await f.page.keyboard.press('Shift+F10');await menu.waitFor();
  assert.equal(await menu.locator('[data-tm-action="Move left"]').isDisabled(),true,'Move left is off for the first tab');
  await f.page.keyboard.press('Escape');assert.equal(await menu.count(),0);
  assert.equal(await f.page.evaluate(()=>document.activeElement.getAttribute('data-conn-server')),'esx02.example.com','Escape gives focus back to the tab');
  // A redraw keeps the order; a tab opened later goes last before Add.
  f.state.vmware.connections=[vcConn,e2,e3,Object.assign({},e2,{server:'esx04.example.com'})];
  await f.page.waitForFunction(r=>document.querySelectorAll(r+' [data-conn-server]').length===4,row);
  assert.deepEqual(await order(),['esx02.example.com','esx03.example.com','vc01.example.com','esx04.example.com','add']);
  // Top tabs move too; Alt+1 to 5 keep naming the same sections.
  await dragTo(f,'#tabButtonMigration','#tabButtonDiscovery');
  await f.page.waitForFunction(()=>document.querySelector('.app-tabs').firstElementChild.id==='tabButtonMigration');
  await f.page.keyboard.press('Alt+5');await f.page.waitForFunction(()=>document.querySelector('#tabButtonMigration').getAttribute('aria-selected')==='true');
  await f.page.keyboard.press('Alt+1');await f.page.waitForFunction(()=>document.querySelector('#tabButtonDiscovery').getAttribute('aria-selected')==='true');
  // Plans move the same way; New plan sits outside the strip.
  f.plans.plans=['Wave 1','Wave 2'].map((name,i)=>({id:'p'+(i+1),name,server:'vc01.example.com',paused:false,settings:{},throttle:'no limit',summary:{total:0,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:0,failed:0},vms:[]}));
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelectorAll('#mpPlanList [data-mp-plan]').length===2);
  await planMenu(f);await f.page.locator('#mpPlanList [data-mp-plan="p2"]').focus();await f.page.keyboard.press('Control+Shift+ArrowLeft');
  assert.deepEqual(await f.page.locator('#mpPlanList > button').evaluateAll(l=>l.map(b=>b.getAttribute('data-mp-plan')||b.id)),['p2','p1']);
  await f.page.waitForTimeout(1600);
  const saved=f.uiPlace.saved.order;
  assert.deepEqual(saved['conn:vsphere'],['esx02.example.com','esx03.example.com','vc01.example.com'],'the order saved is the last one moved; a tab opened later goes last');
  assert.deepEqual(saved.top.slice(0,2),['migration','discovery']);assert.deepEqual(saved.plans,['p2','p1']);
  // After a restart every strip comes back in the saved order.
  await f.page.reload();
  await f.page.waitForFunction(()=>document.querySelector('.app-tabs').firstElementChild.id==='tabButtonMigration');
  await f.page.waitForFunction(()=>{const l=[...document.querySelectorAll('#mpPlanList [data-mp-plan]')].map(b=>b.getAttribute('data-mp-plan'));return l.join()==='p2,p1';});
  await goTool(f,'environment');
  await f.page.waitForFunction(r=>[...document.querySelectorAll(r+' [data-conn-server]')].map(b=>b.getAttribute('data-conn-server')).join()==='esx02.example.com,esx03.example.com,vc01.example.com,esx04.example.com',row);
  // Put back the original order.
  await f.page.locator(row+' [data-conn-server="vc01.example.com"]').click({button:'right'});await menu.waitFor();
  await menu.locator('[data-tm-action="Put back the original order"]').click();
  assert.deepEqual(await order(),['vc01.example.com','esx02.example.com','esx03.example.com','esx04.example.com','add']);
  await f.page.locator('#tabButtonMigration').click({button:'right'});await menu.waitFor();await menu.locator('[data-tm-action="Put back the original order"]').click();
  assert.deepEqual(await f.page.locator('.app-tabs .tab-button').evaluateAll(l=>l.map(b=>b.getAttribute('data-tab'))),['discovery','collection','report','restore','migration']);
 }finally{await f.close();}});
 await check('Light and dark mode: Help > Settings chooses Light, Dark or Follow Windows, and every tool stays legible in dark mode',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await f.page.setViewportSize({width:1350,height:760});
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();
  assert.equal(await f.page.locator('#themeSelect').inputValue(),'','Follow Windows is the default');
  assert.equal(await f.page.evaluate(()=>document.documentElement.getAttribute('data-theme')),'light','Windows in light mode gives the light look');
  await f.page.locator('#themeSelect').selectOption('dark');await f.page.waitForFunction(()=>/Saved\. Appearance: Dark/.test(document.querySelector('#settingsStatus').textContent));
  assert.deepEqual(f.uiCalls,[{theme:'dark'}]);assert.equal(f.state.ui.theme,'dark');
  assert.equal(await f.page.evaluate(()=>document.documentElement.getAttribute('data-theme')),'dark');
  await f.page.locator('#settingsClose').click();
  // Contrast of visible text against what is behind it, on every tool.
  const lowContrast=()=>f.page.evaluate(()=>{
   const rgb=c=>{const m=/rgba?\(([^)]+)\)/.exec(c||'');if(!m){return null;}const p=m[1].split(/[ ,\/]+/).filter(Boolean).map(Number);return {r:p[0],g:p[1],b:p[2],a:p.length>3?p[3]:1};};
   const lum=c=>{const f=v=>{v/=255;return v<=0.03928?v/12.92:Math.pow((v+0.055)/1.055,2.4);};return 0.2126*f(c.r)+0.7152*f(c.g)+0.0722*f(c.b);};
   const bgOf=e=>{let layers=[];for(let n=e;n;n=n.parentElement){const c=rgb(getComputedStyle(n).backgroundColor);if(c&&c.a>0){layers.push(c);if(c.a>=0.95){break;}}}let base={r:255,g:255,b:255};if(layers.length&&layers[layers.length-1].a<0.95){base=rgb(getComputedStyle(document.body).backgroundColor)||base;}for(let i=layers.length-1;i>=0;i--){const l=layers[i];base={r:l.r*l.a+base.r*(1-l.a),g:l.g*l.a+base.g*(1-l.a),b:l.b*l.a+base.b*(1-l.a)};}return base;};
   const bad=[];const w=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);let t;
   while((t=w.nextNode())&&bad.length<12){const s=t.textContent.trim();if(s.length<2){continue;}const e=t.parentElement;if(!e||e.closest('svg,canvas,.cn-screen,[aria-hidden="true"]')){continue;}
    const r=e.getBoundingClientRect();if(!r.width||!r.height||r.bottom<0||r.top>innerHeight||r.right<0||r.left>innerWidth){continue;}const cs=getComputedStyle(e);if(cs.visibility==='hidden'||+cs.opacity===0){continue;}
    let hidden=false;for(let n=e;n;n=n.parentElement){const c=getComputedStyle(n);if(c.display==='none'||+c.opacity<0.5){hidden=true;break;}}if(hidden){continue;}
    const fg=rgb(cs.color);if(!fg){continue;}const bg=bgOf(e),a=lum(fg),b=lum(bg),ratio=(Math.max(a,b)+0.05)/(Math.min(a,b)+0.05);
    const disabled=!!e.closest(':disabled,[aria-disabled="true"]');if(ratio<(disabled?2:3.2)){bad.push(JSON.stringify(s.slice(0,40))+' '+ratio.toFixed(2)+' '+cs.color+' on '+JSON.stringify(bg));}}
   return bad;});
  const dark=await f.page.evaluate(()=>{const c=getComputedStyle(document.body).backgroundColor;const m=/(\d+)[ ,]+(\d+)[ ,]+(\d+)/.exec(c);return m&&(+m[1]+ +m[2]+ +m[3])<180;});
  assert(dark,'the page background is dark');
  const all=[...await f.page.locator('#discoveryNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool'))),...await f.page.locator('#migrationNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool')))];
  const found=[];for(const id of all){await goTool(f,id);await f.page.waitForTimeout(150);const b=await lowContrast();if(b.length){found.push(id+': '+b.join('; '));}}
  for(const tab of ['collection','restore']){await f.page.evaluate(t=>{const b=document.querySelector('#tabButton'+t.charAt(0).toUpperCase()+t.slice(1));if(b){b.click();}},tab);await f.page.waitForTimeout(150);const b=await lowContrast();if(b.length){found.push(tab+': '+b.join('; '));}}
  if(process.env.SIMM_SWEEP){console.log('DARK',found.join('\n'));}else{assert.deepEqual(found,[],'text too faint in dark mode');}
  await f.page.screenshot({path:out+'/dark-mode-1350x760.png'});
  // Light, set by hand, wins over Windows' dark mode.
  await f.page.emulateMedia({colorScheme:'dark'});
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();await f.page.locator('#themeSelect').selectOption('light');
  await f.page.waitForFunction(()=>document.documentElement.getAttribute('data-theme')==='light');
  await f.page.locator('#themeSelect').selectOption('');await f.page.waitForFunction(()=>document.documentElement.getAttribute('data-theme')==='dark',null,{timeout:3000});
  await f.page.locator('#settingsClose').click();
 }finally{await f.close();}});
 await check('Every feature has its own icon on the toolbar and in the menus, and the status bar switches between light and dark',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await f.page.setViewportSize({width:1440,height:1000});
  const sig=sel=>f.page.locator(sel).evaluateAll(n=>n.filter(b=>b.getClientRects().length).map(b=>({name:b.getAttribute('aria-label')||b.textContent.trim(),d:Array.prototype.map.call(b.querySelectorAll('svg path'),p=>p.getAttribute('d')).join('|')})));
  const dupes=list=>{const by={},bad=[];list.forEach(x=>{if(!x.d){return;}if(by[x.d]&&by[x.d]!==x.name){bad.push(by[x.d]+' = '+x.name);}by[x.d]=by[x.d]||x.name;});return bad;};
  // Every tool on the toolbar, then each screen's own actions beside them.
  await f.page.locator('#mbViewButton').click();await f.page.locator('#mbCustomize').click();await f.page.waitForSelector('#tbDialog[open]');
  for(const c of await f.page.locator('#tbList [data-tb-choice]').all()){if(!await c.isChecked()){await c.check();}}
  await f.page.keyboard.press('Escape');await f.page.waitForSelector('#tbDialog[open]',{state:'detached'});
  const tools=await sig('#tbTools .mb-tool');assert(tools.length>=21,'every tool is on the toolbar: '+tools.length);assert.deepEqual(dupes(tools),[],'two tools share an icon');
  const all=[...await f.page.locator('#discoveryNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool'))),...await f.page.locator('#migrationNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool')))];
  const bad=[];for(const id of all){await goTool(f,id);await f.page.waitForTimeout(500);const d=dupes(await sig('#mbToolbar .mb-tool'));if(d.length){bad.push(id+': '+d.join(', '));}}
  assert.deepEqual(bad,[],'toolbar buttons of different features share an icon: '+JSON.stringify(bad));
  for(const m of ['#mbFileButton','#mbViewButton','#mbGoButton','#mbToolsButton','#helpMenuButton']){await f.page.locator(m).click();const list=await sig(m.replace('Button','List').replace('helpMenuList','helpMenuList')+' > button');
   assert.deepEqual(dupes(list),[],'menu '+m+' has two items with one icon');await f.page.keyboard.press('Escape');}
  // Light and dark from the status bar.
  assert.equal(await f.page.locator('#statusLight').getAttribute('aria-pressed'),'true','light is shown');
  assert.equal(await f.page.locator('#statusLight svg path').count()>0&&await f.page.locator('#statusDark svg path').count()>0,true,'sun and moon are drawn');
  await f.page.locator('#statusDark').click();await f.page.waitForFunction(()=>document.documentElement.getAttribute('data-theme')==='dark');
  await f.page.waitForFunction(()=>document.querySelector('#statusDark').getAttribute('aria-pressed')==='true');
  assert.deepEqual(f.uiCalls,[{theme:'dark'}]);assert.equal(f.state.ui.theme,'dark');
  await f.page.locator('#statusLight').click();await f.page.waitForFunction(()=>document.documentElement.getAttribute('data-theme')==='light');
  assert.deepEqual(f.uiCalls,[{theme:'dark'},{theme:'light'}]);assert.equal(await f.page.locator('#statusDark').getAttribute('aria-pressed'),'false');
 }finally{await f.close();}});
 await check('A VMware VM a plan cut over opens its new VM\'s console and its plan row from Discovery',async()=>{const f=await fixture(browser);try{
  const id='0f0e0d0c-1111-2222-3333-444455556666';
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{node:'hv-host01'},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},
   vms:[{id:'vm-app01',name:'APP01',wave:1,state:'done',seeded:true,failures:0,hyperVId:id,startedOn:'hv-host02',lastSync:new Date().toISOString()}]}];
  await vmwareConnected(f);await f.page.setViewportSize({width:1440,height:1000});
  await goTool(f,'environment');await openVm(f,'vm-app01');
  const nb=f.page.locator('#vmObjActions #vmNewConsoleButton');await nb.waitFor({timeout:15000});
  assert.equal(await nb.textContent(),'Open new VM console');
  await f.page.locator('#tbContext [data-tb-for="vmNewConsoleButton"]').waitFor({timeout:5000});
  await f.page.locator('#vmInvTree li[data-inv-id="vm:vm-app01"] > .vm-inv-row').click({button:'right'});
  const menu=f.page.locator('.ctx-menu');await menu.waitFor();
  const labels=await menu.locator('button').evaluateAll(l=>l.map(b=>b.getAttribute('data-ctx')));
  assert(labels.some(x=>/Open new VM console/.test(x||'')),'the right-click menu offers it: '+JSON.stringify(labels));
  assert(labels.includes('Show in Migration plans'),'and the plan row');
  await menu.locator('button[data-ctx="Show in Migration plans"]').click();
  await f.page.waitForFunction(()=>document.querySelector('#mpPane .dp-title')&&document.querySelector('#mpPane .dp-title').textContent==='APP01',null,{timeout:15000});
 }finally{await f.close();}});
 await check('Every disabled button and menu item says why on hover',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await f.page.setViewportSize({width:1440,height:1000});
  const offs=()=>f.page.evaluate(()=>Array.prototype.filter.call(document.querySelectorAll('button,[role=menuitem]'),b=>(b.disabled||b.getAttribute('aria-disabled')==='true')&&b.getClientRects().length&&!b.closest('.hidden,[hidden]'))
   .map(b=>({name:(b.getAttribute('aria-label')||b.textContent||'').replace(/\s+/g,' ').trim().slice(0,40),why:b.title||'',desc:b.getAttribute('aria-description')||''})));
  const all=[...await f.page.locator('#discoveryNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool'))),...await f.page.locator('#migrationNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool')))];
  const bad=[];let seen=0;
  for(const id of all){await goTool(f,id);await f.page.waitForTimeout(300);for(const o of await offs()){seen++;if(o.why.length<12||o.desc!==o.why){bad.push(id+': '+o.name+' -> '+JSON.stringify(o.why));}}}
  for(const t of ['Alt+2','Alt+3','Alt+4']){await f.page.keyboard.press(t);await f.page.waitForTimeout(300);for(const o of await offs()){seen++;if(o.why.length<12){bad.push(t+': '+o.name);}}}
  assert(seen>10,'disabled controls were found: '+seen);
  assert.deepEqual(bad,[],'a disabled control does not say why');
  // A screen's own reason wins, and the title goes back when the button turns on.
  const r=await f.page.evaluate(async()=>{const b=document.createElement('button');b.textContent='Try';b.title='Runs the try.';document.querySelector('.status-bar').appendChild(b);
   b.setAttribute('data-why','Sign in first.');b.disabled=true;await new Promise(x=>setTimeout(x,120));const off=b.title;b.disabled=false;await new Promise(x=>setTimeout(x,120));const on=b.title;b.remove();return [off,on];});
  assert.deepEqual(r,['Sign in first.','Runs the try.']);
  // Menu bar items that are off say why too.
  await f.page.locator('#mbToolsButton').click();const cons=f.page.locator('#mbConsoles');
  await f.page.waitForFunction(()=>/No console is open/.test(document.querySelector('#mbConsoles').title));assert(await cons.isDisabled(),'Consoles is off');await f.page.keyboard.press('Escape');
 }finally{await f.close();}});
 await check('Right-click menus on list rows run the row\'s own actions, grey out what does not apply, and the menu bar and icon toolbar reach every tool',async()=>{const f=await fixture(browser);try{
  const now=new Date().toISOString();
  const vm=(i,o)=>Object.assign({id:'vm-'+i,name:'SRV'+String(i).padStart(2,'0'),wave:1,state:'ready',seeded:true,failures:0,lastSync:now},o);
  const vms=[vm(0,{name:'WEB01',state:'failed',failures:2,error:'Datastore DS-NL-02 could not be reached. The next round retries in 10 minutes.'}),vm(1,{id:'vm-app01',name:'APP01'}),vm(2,{name:'APP02'})];
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{},throttle:'no limit',summary:{total:3,waiting:0,copying:0,ready:2,testing:0,scheduled:0,done:0,failed:1},vms}];
  await vmwareConnected(f);await f.page.setViewportSize({width:1440,height:1000});
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr[data-dp-id]').length===3,null,{timeout:15000});
  const row=f.page.locator('#mpRows tr[data-dp-id="vm-app01"]');
  await row.locator('td').nth(1).click({button:'right'});
  const menu=f.page.locator('.ctx-menu');await menu.waitFor();
  const items=await menu.locator('button').evaluateAll(l=>l.map(b=>[b.getAttribute('data-ctx'),b.disabled]));
  const item=n=>items.find(x=>x[0]===n);
  assert(item('Log')&&!item('Log')[1],'the row\'s Log is offered: '+JSON.stringify(items));
  assert(item('End test')&&item('End test')[1],'an action that does not apply now is listed greyed: '+JSON.stringify(items));
  assert(item('Sync selected now')&&!item('Sync selected now')[1],'the actions for the ticked rows act on the row right-clicked');
  assert(item('Copy name')&&item('Show details'),'copy and details are always offered');
  // A VM's menu starts with its consoles: the console in this app and the platform's own window.
  const cons=items.map(x=>x[0]).filter(n=>/console|Virtual Machine Connection/i.test(n||''));
  assert(cons.some(n=>/ in this app$/.test(n))&&cons.some(n=>/^VMware Remote Console/.test(n)),'the VM\'s consoles are offered: '+JSON.stringify(items));
  assert(items.findIndex(x=>/ in this app$/.test(x[0]||''))<items.findIndex(x=>x[0]==='Log'),'consoles come first');
  assert(await row.locator('td input[type=checkbox]').isChecked(),'with nothing ticked, the row is ticked while its menu is open');
  assert.equal(await f.page.locator('#mpPane .dp-title').textContent(),'APP01','right-clicking a row picks it, so its details show');
  await f.page.keyboard.press('Escape');await menu.waitFor({state:'detached'});
  assert(!await row.locator('td input[type=checkbox]').isChecked(),'closing the menu without an action for ticked rows unticks it again');
  // Keyboard: Shift+F10 on a focused row opens the same menu; Escape puts focus back.
  await row.focus();await f.page.keyboard.press('Shift+F10');await menu.waitFor();
  assert.equal(await f.page.evaluate(()=>document.activeElement.closest('.ctx-menu')!==null),true,'the menu takes the focus');
  await f.page.keyboard.press('Escape');await menu.waitFor({state:'detached'});
  assert.equal(await f.page.evaluate(()=>document.activeElement.getAttribute('data-dp-id')),'vm-app01','focus goes back to the row');
  // Choosing an item clicks the row's own button.
  await row.locator('td').nth(1).click({button:'right'});await menu.locator('button[data-ctx="Log"]').click();
  await f.page.waitForSelector('#vmLogDialog[open]');await f.page.keyboard.press('Escape');
  // Tasks column: every action of the picked VM is listed beside its details, in view without scrolling, and runs that VM's own button.
  const tasks=f.page.locator('#mpPane .dp-tasks');await tasks.waitFor();
  const labels=await tasks.locator('.dp-task').evaluateAll(l=>l.map(b=>b.getAttribute('data-label')));
  assert(labels.includes('Log'),'the Tasks column lists Log: '+JSON.stringify(labels));
  assert.equal(await tasks.locator('.dp-task').first().evaluate(b=>b.textContent),'','task words are drawn by CSS, so the page text holds each action once');
  const tb=await tasks.boundingBox(),pb=await f.page.locator('#mpPane .dp-body').boundingBox();assert(tb.x>=pb.x+pb.width-2&&Math.abs(tb.height-pb.height)<=2,'Tasks sit beside the details at the same height');
  await tasks.locator('.dp-task[data-label="Log"]').click();await f.page.waitForSelector('#vmLogDialog[open]');await f.page.keyboard.press('Escape');
  // Menu bar: Go lists every tool with the one shown marked, arrows move between menus, and items open what they say.
  await f.page.locator('#mbGoButton').click();assert(await f.page.locator('#mbGoList').isVisible());
  assert.equal(await f.page.locator('#mbGoList [data-go="plans"]').getAttribute('aria-checked'),'true','Go marks the tool shown');
  await f.page.locator('#mbGoButton').focus();await f.page.keyboard.press('ArrowRight');
  assert.equal(await f.page.evaluate(()=>!!document.activeElement.closest('#mbToolsList')),true,'Right moves to the next menu, open, with its first item in focus');
  assert(await f.page.locator('#mbToolsList').isVisible()&&!await f.page.locator('#mbGoList').isVisible());
  await f.page.locator('#mbToolsList button',{hasText:'Alerts'}).click();
  assert.equal(await f.page.locator('.tool-item[data-tool="alerts"]').getAttribute('aria-pressed'),'true','Tools > Alerts opens Alerts');
  await f.page.locator('#mbViewButton').click();await f.page.locator('#mbViewDiscovery').click();
  assert.equal(await f.page.locator('#tabButtonDiscovery').getAttribute('aria-selected'),'true','View > Discovery opens the tab');
  // The icon toolbar: All jobs and servers comes before Migration plans, each button names itself in its tooltip and shows which tool is open.
  const tbIds=()=>f.page.locator('#tbTools [data-tb-tool]').evaluateAll(l=>l.map(b=>b.getAttribute('data-tb-tool')));
  assert.deepEqual(await tbIds(),['servers','plans','wizard','replicate','environment','rollback'],'the usual toolbar starts with All jobs and servers');
  for(const sel of ['#tbTools [data-tb-tool]','#tbRefresh','#tbConsoles','#tbCustomize','#tbSettings']){for(const b of await f.page.locator(sel).all()){assert((await b.getAttribute('title'))&&(await b.getAttribute('aria-label')),sel+' has a tooltip and a name');assert.equal(await b.locator('svg').count(),1,sel+' shows its icon');}}
  assert.equal(await f.page.locator('#tbSettings svg path').count(),2,'Settings is a gear: its outline and its hub');
  await f.page.locator('[data-tb-tool="plans"]').click();
  assert(await f.page.locator('#tbContext [data-tb-for="mpNewButton"]').count(),'Migration plans puts its own actions on the toolbar');
  await f.page.locator('[data-tb-tool="servers"]').click();assert.equal(await f.page.locator('[data-tb-tool="servers"]').getAttribute('aria-pressed'),'true');
  await f.page.waitForFunction(()=>!document.querySelector('#tbContext [data-tb-for="mpNewButton"]')&&!!document.querySelector('#tbContext [data-tb-for="asColumns"]'),null,{timeout:4000});
  await f.page.locator('#tbContext [data-tb-for="asColumns"]').click();await f.page.waitForSelector('#colsDialog[open]');await f.page.locator('#colsClose').click();
  // Customize: hide a tool, add another, move one, and the choice is remembered.
  await f.page.locator('#tbCustomize').click();await f.page.waitForSelector('#tbDialog[open]');
  await f.page.locator('[data-tb-choice="rollback"]').uncheck();await f.page.locator('[data-tb-choice="alerts"]').check();
  await f.page.locator('[data-tb-move="plans"][data-by="-1"]').click();
  assert.deepEqual(await tbIds(),['plans','servers','wizard','replicate','environment','alerts'],'the toolbar follows the choices');
  await f.page.locator('#tbShowContext').uncheck();await f.page.waitForFunction(()=>!document.querySelector('#tbContext button'),null,{timeout:3000});
  await f.page.locator('#tbClose').click();
  await f.page.locator('#tbCustomize').click();await f.page.locator('#tbReset').click();await f.page.locator('#tbClose').click();
  assert.deepEqual(await tbIds(),['servers','plans','wizard','replicate','environment','rollback'],'Put back the usual toolbar');
  await f.page.locator('[data-tb-tool="servers"]').click();
  assert.equal(await f.page.locator('.tool-item[data-tool="servers"]').getAttribute('aria-pressed'),'true','the toolbar opens All jobs and servers');
  assert.equal(await f.page.locator('#tbRefresh').isDisabled(),false,'Refresh works on a list that can load again');
  await layoutAt(f,'menu bar and toolbar');
 }finally{await f.close();}});
 await check('Lists keep one line per VM or server, with the step strip, live bar and what it needs, and the picked row shows its details in a pane pinned under the list that is resized, hidden and remembered',async()=>{const f=await fixture(browser);try{
  const now=new Date().toISOString();
  const vm=(i,o)=>Object.assign({id:'vm-'+i,name:'SRV'+String(i).padStart(2,'0'),wave:1,state:'ready',seeded:true,failures:0,lastSync:now},o);
  // The owner's case: a cut-over VM with notes, HA, a fix-up that failed, a checkpoint and a rollback record, and a failed copy.
  const vms=[vm(0,{name:'DC01',state:'done',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',cutOver:'2026-11-28T08:45:00Z',notes:['Created on HV02.','CLUSTER-ROLE-ADDED','The old VM was renamed MIGRATED - DO NOT POWER ON - DC01.'],ha:{state:'added',group:'DC01',owner:'HV02',cluster:'CL01',status:'Online',at:now}}),
   vm(1,{name:'WEB01',state:'failed',failures:2,error:'Datastore DS-NL-02 could not be reached. The next round retries in 10 minutes.'}),
   vm(2,{name:'SQL01',state:'copying',seeded:false,live:{percent:40,bytesRead:42949672960,bytesPerSecond:104857600,secondsLeft:600,elapsed:400}})].concat(Array.from({length:12},(_,i)=>vm(i+3)));
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{fixUp:true,cluster:true,node:'HV02'},throttle:'no limit',summary:{total:vms.length,waiting:0,copying:1,ready:12,testing:0,scheduled:0,done:1,failed:1},vms}];
  await vmwareConnected(f);f.state.vmware.fixups=[{vm:'DC01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'HV02',via:'PowerShell Direct',state:'failed',message:'DC01 was not fixed up: the guest account was refused.',started:now}];
  f.state.targetCheckpoints=[{id:'tc9',vm:'DC01',name:'Before first start',state:'kept',created:now,removeAfter:now,host:'HV02'}];
  f.uiPlace.saved={};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await f.page.setViewportSize({width:1440,height:1000});
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr[data-dp-id]').length===15,null,{timeout:15000});
  const heights=await f.page.locator('#mpRows tr').evaluateAll(l=>l.map(t=>[t.textContent.slice(0,8),Math.round(t.getBoundingClientRect().height)]));
  assert(heights.every(h=>h[1]<=40),'every plan row is one line: '+JSON.stringify(heights));
  const dc=f.page.locator('#mpRows tr[data-dp-id="vm-0"]');
  assert.equal(await dc.locator('.vm-track').count(),1,'the row keeps the step strip');
  assert.equal(await dc.locator('[data-ac-step]').count(),0,'the checklist is in the pane, not the row');
  assert.equal(await dc.locator('.dp-fix').count(),1,'a row that needs a hand keeps its one fix button');
  assert.equal(await f.page.locator('#mpRows tr[data-dp-id="vm-2"] [role=progressbar]').getAttribute('aria-valuenow'),'40','a running copy keeps its live bar');
  assert.equal(await f.page.locator('#mpRows tr[data-dp-id="vm-1"] .dp-hint').textContent(),'Failed','a failure is a short word in the row');
  assert(!(await f.page.locator('#mpRows tr[data-dp-id="vm-1"]').textContent()).includes('DS-NL-02'),'the full failure is only in the details pane');
  // The percentage and time left of a running copy are never cut off,
  // however narrow the column (owner, 2026-12-01: 11% showed as 1).
  for(const w of [1440,1008]){await f.page.setViewportSize({width:w,height:1000});
    const pct=await f.page.locator('#mpRows tr[data-dp-id="vm-2"] [data-dp-pct]').evaluate(n=>({t:n.textContent,cut:n.scrollWidth>n.clientWidth+1,inside:n.getBoundingClientRect().right<=n.closest('td').getBoundingClientRect().right+1}));
    assert(/^40%/.test(pct.t)&&!pct.cut&&pct.inside,'the percentage shows whole at '+w+': '+JSON.stringify(pct));}
  await f.page.setViewportSize({width:1440,height:1000});
  // Picking a row shows everything else in the pane.
  await mpPick(f,'DC01');
  assert.equal(await dc.getAttribute('aria-selected'),'true');
  assert.deepEqual(await f.page.locator('#mpPane [data-ac-step]').evaluateAll(l=>l.map(x=>x.getAttribute('data-ac-step'))).then(a=>a.includes('fixup')),true,'the checklist after the cutover is in the pane');
  await f.page.screenshot({path:out+'/details-pane-plans-1440x1000.png'});
  // The keyboard moves the pick; ticking a box changes nothing in the pane.
  const nextName=await dc.evaluate(t=>{const n=t.nextElementSibling;return n.querySelector('.dp-name').textContent.trim();}),nextId=await dc.evaluate(t=>t.nextElementSibling.getAttribute('data-dp-id'));
  await dc.focus();await f.page.keyboard.press('ArrowDown');
  await f.page.waitForFunction(n=>document.querySelector('#mpPane .dp-title').textContent===n,nextName);
  await f.page.locator('#mpRows [data-mp-row="vm-5"]').check();assert.equal(await f.page.locator('#mpPane .dp-title').textContent(),nextName,'ticking a row does not pick it');
  // Resize with the grip, hide, and both are remembered with the pick.
  const body=f.page.locator('#mpPane .dp-body'),h0=(await body.boundingBox()).height,g=await f.page.locator('#mpPane .dp-grip').boundingBox();
  await f.page.mouse.move(g.x+g.width/2,g.y+g.height/2);await f.page.mouse.down();await f.page.mouse.move(g.x+g.width/2,g.y-60,{steps:5});await f.page.mouse.up();
  const h1=(await body.boundingBox()).height;assert(Math.abs(h1-h0-60)<=8,'the grip resizes the pane: '+h0+' to '+h1);const barAtBottom=async w=>{const vp=f.page.viewportSize();await f.page.setViewportSize({width:1904,height:3200});await f.page.waitForTimeout(250);const g=await f.page.evaluate(()=>{const b=document.getElementById('mpBar').getBoundingClientRect(),sc=document.getElementById('mpBar').closest('.mp-body').getBoundingClientRect();const r=document.getElementById('mpRows').getBoundingClientRect();return {b:b.bottom,s:sc.bottom,short:r.bottom<b.top-200};});assert(g.short,'the plan list is short enough at 3200 px to show the empty space: '+JSON.stringify(g));await f.page.setViewportSize(vp);await f.page.waitForTimeout(150);assert(Math.abs(g.b-g.s)<=3,'the plan action bar stays at the bottom of the window '+w+': '+JSON.stringify(g));};await barAtBottom('after the pane grows');
  await f.page.locator('#mpPane [data-dp-hide]').click();assert(await body.isHidden(),'Hide details hides the pane body');await barAtBottom('with the details hidden');
  await f.page.waitForTimeout(1600);assert.equal(f.uiPlace.saved.pane.mp.hide,true);assert(Math.abs(f.uiPlace.saved.pane.mp.h-h1)<=2);assert.equal(f.uiPlace.saved.pick.mpvm,nextId);
  await f.page.reload();await goTool(f,'plans');await f.page.waitForFunction(n=>{const t=document.querySelector('#mpPane .dp-title');return t&&t.textContent===n;},nextName,{timeout:15000});
  assert(await f.page.locator('#mpPane .dp-body').isHidden(),'the pane stays hidden after a restart');
  await f.page.locator('#mpPane [data-dp-hide]').click();assert(Math.abs((await f.page.locator('#mpPane .dp-body').boundingBox()).height-h1)<=2,'the height is remembered');
  await layoutAt(f,'Migration plans with the details pane');
  // All jobs and servers: the same one-line rows and pane.
  const row=o=>Object.assign({percent:-1,lagSeconds:-1,wave:1,actions:['sync','pause','wave'],detail:'Plan Wave 1',reason:'',kind:'plan',method:'Migration plan',plan:'p1'},o);
  f.servers.rows=[row({key:'plan:p1|vm-0',vm:'vm-0',name:'DC01',state:'cutover',stateText:'Cut over'}),row({key:'plan:p1|vm-1',vm:'vm-1',name:'WEB01',state:'failed',stateText:'Failed',reason:'Datastore DS-NL-02 could not be reached. The next round retries in 10 minutes.'}),row({key:'plan:p1|vm-2',vm:'vm-2',name:'SQL01',state:'seeding',stateText:'Initial copy',percent:40,bytesPerSecond:104857600,secondsLeft:600})];
  f.servers.summary={total:3,states:{cutover:1,failed:1,seeding:1},scheduled:0,methods:{}};
  await goTool(f,'servers');await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr[data-dp-id]').length===3,null,{timeout:15000});
  const ah=await f.page.locator('#asRows tr').evaluateAll(l=>l.map(t=>Math.round(t.getBoundingClientRect().height)));assert(ah.every(h=>h<=40),'every server row is one line: '+ah);
  const pane=await asPick(f,'plan:p1|vm-0');assert.equal(await pane.locator('[data-ac-step="fixup"]').getAttribute('data-ac-state'),'fail');
  assert.equal(await f.page.locator('#asRows [data-ac-step]').count(),0,'the checklist is not in the row');
  await f.page.screenshot({path:out+'/details-pane-servers-1440x1000.png'});
  await layoutAt(f,'All jobs and servers with the details pane');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migration plans: All plans lists every VM of every plan with its plan, and actions go to each VM\'s own plan',async()=>{const f=await fixture(browser);try{
  const now=new Date().toISOString();
  const vm=(i,o)=>Object.assign({id:'vm-'+i,name:'SRV'+String(i).padStart(2,'0'),wave:1,state:'ready',seeded:true,failures:0,lastSync:now},o);
  const sum=vs=>({total:vs.length,waiting:0,copying:0,ready:vs.filter(v=>v.state==='ready').length,testing:0,scheduled:0,done:vs.filter(v=>v.state==='done').length,failed:vs.filter(v=>v.state==='failed').length});
  // vm-1 is in both plans (cut over in the first, moved again in the second): rows are keyed by plan and VM.
  const a=[vm(1,{name:'APP01',state:'done',cutOver:now}),vm(2,{name:'WEB02',state:'failed',failures:1,error:'Datastore DS-NL-02 could not be reached.'})],b=[vm(1,{name:'APP01'}),vm(3,{name:'SQL03',state:'copying',seeded:false,live:{percent:30,bytesRead:1073741824}})];
  f.plans.plans=[{id:'p1',name:'Wave A',server:'vc01.example.com',paused:false,settings:{fixUp:true},throttle:'no limit',summary:sum(a),vms:a},{id:'p2',name:'Wave B',server:'vc01.example.com',paused:false,settings:{fixUp:true},throttle:'no limit',summary:sum(b),vms:b}];
  await vmwareConnected(f);f.uiPlace.saved={};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await f.page.setViewportSize({width:1440,height:1000});
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr[data-dp-id]').length===2,null,{timeout:15000});
  await planMenu(f);assert(await f.page.locator('#mpAllPlans').isVisible(),'All plans shows when there is more than one plan');await f.page.keyboard.press('Escape');
  assert(await f.page.locator('#mpRows .mp-plan-col').first().isHidden(),'one plan has no Plan column');
  await planPick(f,'*');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr[data-dp-id]').length===4,null,{timeout:15000});
  assert.equal(await f.page.locator('#mpAllPlans').getAttribute('aria-pressed'),'true');
  assert.equal(await f.page.locator('#mpDetailTitle').textContent(),'All plans');
  assert.equal(await f.page.locator('#mpAllPlans .mp-plan-badge').textContent(),'1/4');
  assert.deepEqual(await f.page.locator('#mpRows tr[data-dp-id]').evaluateAll(l=>l.map(t=>t.getAttribute('data-dp-id'))),['p1|vm-1','p1|vm-2','p2|vm-1','p2|vm-3'],'rows keep each plan, keyed plan|VM');
  assert.deepEqual(await f.page.locator('#mpRows .mp-plan-col button').evaluateAll(l=>l.map(x=>x.textContent)),['Wave A','Wave A','Wave B','Wave B']);
  for(const id of ['mpPause','mpEdit','mpDelete','mpCutoverButton','mpRemoveSel']){assert(await f.page.locator('#'+id).isHidden(),id+' is per plan');}
  // The tiles add up every plan.
  assert.equal(await f.page.locator('#mpSummary [data-mp-filter="failed"] strong').textContent(),'1');
  // A pane action goes to the VM's own plan.
  await f.page.locator('#mpRows tr[data-dp-id="p1|vm-2"] td').nth(1).click();await f.page.waitForFunction(()=>document.querySelector('#mpPane .dp-title').textContent==='WEB02');
  f.planCalls.length=0;await f.page.locator('#mpPane [data-err-fix="retry"],#mpPane [data-mp-retry]').first().click();
  await f.page.waitForFunction(()=>true);await new Promise(r=>setTimeout(r,500));
  const sync=f.planCalls.filter(c=>c.method==='POST'&&c.body.action==='sync');assert.deepEqual(sync.map(c=>[c.body.id,c.body.vmIds]),[['p1',['vm-2']]],'Retry syncs in WEB02\'s plan');
  // Ticking rows of two plans and syncing sends one request to each plan.
  f.planCalls.length=0;await f.page.locator('#mpRows [data-mp-row="p2|vm-1"]').check();await f.page.locator('#mpRows [data-mp-row="p1|vm-2"]').check();
  assert.equal(await f.page.locator('#mpSelCount').textContent(),'2 VM(s) selected.');
  await f.page.locator('#mpSyncSel').click();await f.page.waitForFunction(()=>!document.querySelector('#mpSyncSel').disabled||true);await new Promise(r=>setTimeout(r,800));
  assert.deepEqual(f.planCalls.filter(c=>c.method==='POST'&&c.body.action==='sync').map(c=>[c.body.id,c.body.vmIds]),[['p1',['vm-2']],['p2',['vm-1']]]);
  // Cutting over asks for the number of VMs and sends each plan its own name.
  await f.page.locator('#mpRows [data-mp-row="p1|vm-2"]').uncheck();await f.page.locator('#mpRows [data-mp-row="p2|vm-3"]').uncheck().catch(()=>{});
  await mpCutForm(f);assert((await f.page.locator('#mpConfirm').evaluate(e=>e.closest('label').textContent)).includes('number of selected VMs'));
  await f.page.locator('#mpConfirm').fill('1');await f.page.waitForFunction(()=>!document.querySelector('#mpCutNow').disabled);
  f.planCalls.length=0;await f.page.locator('#mpCutNow').click();await new Promise(r=>setTimeout(r,800));
  assert.deepEqual(f.planCalls.filter(c=>c.method==='POST'&&c.body.action==='cutover').map(c=>[c.body.id,c.body.vmIds,c.body.confirm]),[['p2',['vm-1'],'Wave B']]);
  // The Plan link opens that plan; All plans is remembered.
  await f.page.waitForTimeout(1600);assert.equal(f.uiPlace.saved.pick.plan,'*');
  await f.page.locator('#mpRows tr[data-dp-id="p2|vm-3"] [data-mp-goplan]').click();await f.page.waitForFunction(()=>document.querySelector('#mpDetailTitle').textContent==='Wave B');
  assert.equal(await f.page.locator('#mpRows tr[data-dp-id]').count(),2);
  await layoutAt(f,'Migration plans, one plan');
  await planPick(f,'*');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr[data-dp-id]').length===4);
  await layoutAt(f,'Migration plans, All plans');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migration plans: All plans shows the VMs of a paused plan, and its In sync tile lists them',async()=>{const f=await fixture(browser);try{
  const now=new Date().toISOString(),old=new Date(Date.now()-86400000).toISOString();
  const vm=(i,o)=>Object.assign({id:'vm-'+i,name:'SRV'+String(i).padStart(2,'0'),wave:1,state:'ready',seeded:true,failures:0,lastSync:now},o);
  const sum=vs=>({total:vs.length,waiting:0,copying:0,ready:vs.filter(v=>v.state==='ready').length,testing:0,scheduled:0,done:vs.filter(v=>v.state==='done').length,failed:0});
  const done=i=>vm(i,{name:'DONE'+i,state:'done',cutOver:old,testedAt:old});
  const a=[done(1),done(2)],b=[done(3)],c=[vm(4,{name:'APP04',paused:true,roles:['sql'],cutoverAt:old,cutoverBlocked:'The plan is paused.',rolledBack:{at:old,message:'Rolled back.',newVmId:'x'},lastVia:'vddk',lastMode:'changed',volumes:[{kind:'ntfs'}]}),vm(5,{name:'SQL05',testedAt:old,role:'sql',roles:['sql']})];
  f.plans.plans=[{id:'p1',name:'Wave A',server:'vc01.example.com',paused:false,settings:{fixUp:true},throttle:'no limit',summary:sum(a),vms:a},{id:'p2',name:'Wave B',server:'vc01.example.com',paused:false,settings:{fixUp:true},throttle:'no limit',summary:sum(b),vms:b},{id:'p3',name:'Wave C',server:'vc01.example.com',paused:true,settings:{fixUp:true},throttle:'no limit',summary:sum(c),vms:c,cutovers:1}];
  await vmwareConnected(f);f.uiPlace.saved={pick:{plan:'p3'}};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await f.page.setViewportSize({width:1440,height:1000});
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr[data-dp-id]').length>=2,null,{timeout:15000});
  await planPick(f,'*');await f.page.waitForTimeout(400);
  const ids=await f.page.locator('#mpRows tr[data-dp-id]').evaluateAll(l=>l.map(t=>t.getAttribute('data-dp-id')));
  assert.deepEqual(f.errors,[],'no page errors');
  assert.equal(ids.length,5,'every VM of every plan: '+ids);
  await f.page.locator('#mpSummary [data-mp-filter="ready"]').click();await f.page.waitForTimeout(300);
  assert.deepEqual(await f.page.locator('#mpRows tr[data-dp-id]').evaluateAll(l=>l.map(t=>t.getAttribute('data-dp-id'))),['p3|vm-4','p3|vm-5'],'In sync lists the paused plan\'s VMs');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Columns of every list resize by dragging, keep their width after a restart, and cut-off text shows in full on hover',async()=>{const f=await fixture(browser);try{
  const row=o=>Object.assign({percent:-1,lagSeconds:-1,wave:1,actions:['sync','pause','wave'],detail:'Plan Wave 1',reason:'',kind:'plan',method:'Migration plan',plan:'p1'},o);
  f.servers.rows=[row({key:'plan:p1|vm-1',vm:'vm-1',name:'WEB01-WITH-A-LONG-NAME-FOR-TESTING',state:'failed',stateText:'Failed',reason:'Datastore DS-NL-02 could not be reached.'}),row({key:'plan:p1|vm-2',vm:'vm-2',name:'SQL01',state:'seeding',stateText:'Initial copy',percent:11,bytesPerSecond:104857600,secondsLeft:600})];
  f.servers.summary={total:2,states:{failed:1,seeding:1},scheduled:0,methods:{}};
  f.uiPlace.saved={};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await f.page.setViewportSize({width:1440,height:900});
  const open=async()=>{await goTool(f,'servers');await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr[data-dp-id]').length===2,null,{timeout:15000});};await open();
  const table=f.page.locator('table:has(#asRows)'),head=table.locator('thead th');
  const labels=await head.evaluateAll(l=>l.map(t=>t.textContent.trim()));const si=labels.findIndex(t=>/^Server/.test(t));assert(si>=0,'a Server column: '+labels);
  const server=head.nth(si);assert.equal(await server.locator('.tc-grip').count(),1,'the Server header has a resize edge');
  assert.equal(await head.last().locator('.tc-grip').count(),0,'the last column takes the rest and has none');
  const tw0=await table.evaluate(t=>t.getBoundingClientRect().width),w0=Math.round((await server.boundingBox()).width),g=await server.locator('.tc-grip').boundingBox(),sortBefore=await server.getAttribute('aria-sort');
  await f.page.mouse.move(g.x+g.width/2,g.y+g.height/2);await f.page.mouse.down();await f.page.mouse.move(g.x+g.width/2+60,g.y+g.height/2,{steps:6});await f.page.mouse.move(g.x+g.width/2+120,g.y+g.height/2,{steps:6});await f.page.mouse.up();
  const w1=Math.round((await server.boundingBox()).width);assert(w1>=w0+90&&w1<=w0+126,'dragging widens the column: '+w0+' to '+w1);
  assert.equal(await server.getAttribute('aria-sort'),sortBefore,'dragging the edge never sorts');
  const tw=await table.evaluate(t=>[t.getBoundingClientRect().width,t.parentElement.clientWidth]);assert(tw[0]<=Math.max(tw[1],tw0)+1,'the table never grows wider than before: '+tw+' '+tw0);
  await server.locator('.tc-grip').focus();await f.page.keyboard.press('ArrowLeft');const w2=Math.round((await server.boundingBox()).width);assert(w2<w1,'ArrowLeft narrows it');
  await f.page.waitForFunction(()=>true);await f.page.waitForTimeout(1600);assert(JSON.stringify(f.uiPlace.saved.colw||{}).includes('Server'),'the width is kept in the remembered places: '+JSON.stringify(f.uiPlace.saved.colw));
  await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));await open();
  await f.page.waitForFunction(w=>{const t=document.getElementById('asRows').closest('table'),h=[...t.tHead.rows[t.tHead.rows.length-1].cells].find(c=>/^Server/.test(c.textContent.trim()));return h&&Math.abs(h.getBoundingClientRect().width-w)<=3;},w2,{timeout:15000});
  // Narrowed until the name is cut, resting on it shows it in full.
  await server.locator('.tc-grip').focus();for(let i=0;i<40;i++){await f.page.keyboard.press('Shift+ArrowLeft');}
  const name=f.page.locator('#asRows tr[data-dp-id="plan:p1|vm-1"]').locator('td').nth(si);
  assert(await name.evaluate(n=>[n,...n.querySelectorAll('*')].some(e=>e.scrollWidth>e.clientWidth+1)),'the long name is cut in a narrow column');
  await name.hover();await f.page.waitForTimeout(100);
  const tip=await name.evaluate(n=>[n,...n.querySelectorAll('*')].map(e=>e.title).filter(Boolean).join('|'));assert(tip.includes('WEB01-WITH-A-LONG-NAME-FOR-TESTING'),'the full name shows on hover: '+tip);
  const pct=await f.page.locator('#asRows tr[data-dp-id="plan:p1|vm-2"] [data-dp-pct]').evaluate(n=>({t:n.textContent,cut:n.scrollWidth>n.clientWidth+1}));assert(/^11%/.test(pct.t)&&!pct.cut,'11% shows whole: '+JSON.stringify(pct));
  // A double click gives the column its own width back and forgets it.
  await server.locator('.tc-grip').dblclick();await f.page.waitForTimeout(300);const w3=Math.round((await server.boundingBox()).width);assert(Math.abs(w3-w0)<=30,'a double click gives the column its own width: '+w0+' and '+w3);
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('List pages pin their summary and bulk actions while the list scrolls, and New plan never moves',async()=>{const f=await fixture(browser);try{
  const vms=n=>Array.from({length:n},(_,i)=>({id:'vm-'+i,name:'SRV'+String(i).padStart(2,'0'),wave:1+(i%3),state:'ready',seeded:true,failures:0}));
  const plan=(id,name,n)=>({id,name,server:'vc01.example.com',paused:false,settings:{},throttle:'no limit',summary:{total:n,waiting:0,copying:0,ready:n,testing:0,scheduled:0,done:0,failed:0},vms:vms(n)});
  f.plans.plans=[plan('p1','Customer A wave one with a long name',40),plan('p2','Wave 2',3),plan('p3','Wave 3',1)];
  await f.page.setViewportSize({width:1008,height:690});
  f.uiPlace.saved={};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr').length>=40);
  const box=async s=>f.page.locator(s).boundingBox();
  const at=await box('#mpNewButton');
  assert(await f.page.locator('#mpPlanPickBadge').isVisible(),'the chosen plan shows its progress badge');await planMenu(f);assert(await f.page.locator('#mpPlanList [data-mp-plan] .mp-plan-badge').first().isVisible(),'each plan shows its progress badge');await f.page.keyboard.press('Escape');
  const pinned=async(scroller,top,bar)=>f.page.evaluate(([sc,t,b])=>{const s=document.querySelector(sc),r=s.getBoundingClientRect(),T=document.querySelector(t).getBoundingClientRect(),B=document.querySelector(b).getBoundingClientRect();return {top:Math.abs(T.top-r.top),bottom:Math.abs(r.bottom-B.bottom),inside:B.bottom<=innerHeight+1&&B.top>=0};},[scroller,top,bar]);
  for(const pos of [0.5,1]){await f.page.evaluate(p=>{const s=document.querySelector('#tabPlans .mp-body');s.scrollTop=(s.scrollHeight-s.clientHeight)*p;},pos);await f.page.waitForTimeout(80);
   const p=await pinned('#tabPlans .mp-body','#mpDock','#mpBar');assert(p.top<=2&&p.bottom<=2&&p.inside,'Migration plans keeps its summary and actions pinned at '+pos+': '+JSON.stringify(p));}
  await f.page.locator('#mpRows [data-mp-row]').nth(2).check();
  assert.match(await f.page.locator('#mpSelCount').textContent(),/1/,'the pinned bar counts the selection');
  for(const id of ['p2','p3','p1']){await planPick(f,id);const now=await box('#mpNewButton');assert(Math.abs(now.x-at.x)<1&&Math.abs(now.y-at.y)<1,'New plan stays put when '+id+' is chosen');}
  f.plans.plans=f.plans.plans.concat([4,5,6,7,8,9,10,11].map(i=>plan('p'+i,'Wave '+i+' for a customer',2)));
  await f.page.waitForFunction(()=>document.querySelectorAll('#mpPlanList [data-mp-plan]').length===11,null,{timeout:15000});
  const later=await box('#mpNewButton');assert(Math.abs(later.x-at.x)<1&&Math.abs(later.y-at.y)<1,'New plan stays put with eleven plans');
  const strip=await box('#mpPlanBar');assert(strip.height<50,'the plan picker takes one line: '+strip.height);
  await planMenu(f);await f.page.locator('#mpPlanSearch').fill('wave 7');assert.deepEqual(await f.page.locator('#mpPlanList [data-mp-plan]:visible').evaluateAll(l=>l.map(b=>b.getAttribute('data-mp-plan'))),['p7'],'the search finds a plan by name');await f.page.keyboard.press('Escape');
  await planPick(f,'p2');await f.page.waitForTimeout(1600);
  assert.equal(f.uiPlace.saved.pick.plan,'p2','the chosen plan is remembered');
  await f.page.reload();await goTool(f,'plans');
  await f.page.waitForFunction(()=>{const b=document.querySelector('#mpPlanList [aria-pressed="true"]');return b&&b.getAttribute('data-mp-plan')==='p2';},null,{timeout:15000});
  const row=o=>Object.assign({percent:-1,lagSeconds:-1,wave:0,actions:['sync','pause','wave'],detail:'',reason:'',kind:'plan',method:'Migration plan',plan:'p1',state:'insync',stateText:'In sync'},o);
  f.servers.rows=Array.from({length:40},(_,i)=>row({key:'plan:p1|vm-'+i,name:'SRV'+i,vm:'vm-'+i}));
  f.servers.summary={total:40,states:{insync:40},scheduled:0,methods:{}};
  await goTool(f,'servers');await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length>=40,null,{timeout:15000});
  for(const pos of [0.5,1]){await f.page.evaluate(p=>{const s=document.querySelector('#tabServers .as-body');s.scrollTop=(s.scrollHeight-s.clientHeight)*p;},pos);await f.page.waitForTimeout(80);
   const p=await pinned('#tabServers .as-body','#asDock','#asBar');assert(p.top<=2&&p.bottom<=2&&p.inside,'All jobs and servers keeps its filters and actions pinned at '+pos+': '+JSON.stringify(p));}
  // Every list with a select-all box uses the shared pinned layout.
  for(const id of ['plans','servers']){await goTool(f,id);await f.page.waitForTimeout(150);
   const loose=await f.page.evaluate(()=>[...document.querySelectorAll('table')].filter(t=>t.offsetParent&&t.querySelector('thead input[type=checkbox]')).filter(t=>{const d=t.closest('.dock-list');return !d||!d.querySelector('.dock-bar');}).map(t=>t.id||t.className));
   assert.deepEqual(loose,[],id+': a list with a select-all box keeps its actions in the pinned bar');}
  if(process.env.SIMM_SWEEP){await goTool(f,'plans');await f.page.setViewportSize({width:1350,height:690});await f.page.waitForTimeout(200);await f.page.screenshot({path:process.env.SIMM_SWEEP+'/dock-plans.png'});await goTool(f,'servers');await f.page.waitForTimeout(200);await f.page.screenshot({path:process.env.SIMM_SWEEP+'/dock-servers.png'});}
 }finally{await f.close();}});
 await check('Every table sorts by its columns in natural order, keeps the layout still and remembers the sort after a restart',async()=>{const f=await fixture(browser);try{
  f.uiPlace.saved={};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  // Natural order by what a column holds: dates, sizes, addresses, states.
  await f.page.evaluate(()=>{const t=document.createElement('table');t.id='tsProbe';t.innerHTML='<thead><tr><th>Name</th><th>When</th><th>Size</th><th>Address</th><th>State</th><th>Last copy</th></tr></thead><tbody>'+
   [['srv10','2026-11-30 06:15','1.5 TB','192.0.2.100','Cut over','5 min ago'],['srv9','2026-01-02 10:00','90 GB','192.0.2.9','Initial copy','2 h ago'],['SRV2','','512 MB','10.0.0.2','Failed','None yet'],['srv1','2025-12-31 23:59','2.0 GB','192.0.2.10','In sync, ready to cut over','under a minute']].map(r=>'<tr>'+r.map(c=>'<td>'+c+'</td>').join('')+'</tr>').join('')+'</tbody>';
   document.querySelector('.tab-panel.active').appendChild(t);});
  const probe=col=>f.page.evaluate(col=>[...document.querySelectorAll('#tsProbe tbody tr')].map(r=>r.cells[col].textContent),col);
  const head=label=>f.page.locator('#tsProbe th[data-tsort="'+label+'"] [data-tsort-button]');
  await f.page.waitForFunction(()=>document.querySelectorAll('#tsProbe [data-tsort-button]').length===6);
  await head('Name').click();assert.deepEqual(await probe(0),['srv1','SRV2','srv9','srv10'],'names sort with numbers in order, any case');
  await head('When').click();assert.deepEqual(await probe(1),['2025-12-31 23:59','2026-01-02 10:00','2026-11-30 06:15',''],'dates by time, empty last');
  await head('When').click();assert.deepEqual(await probe(1),['2026-11-30 06:15','2026-01-02 10:00','2025-12-31 23:59',''],'empty stays last going down');
  await head('Size').click();assert.deepEqual(await probe(2),['512 MB','2.0 GB','90 GB','1.5 TB'],'sizes by bytes');
  await head('Address').click();assert.deepEqual(await probe(3),['10.0.0.2','192.0.2.9','192.0.2.10','192.0.2.100'],'addresses by number');
  await head('State').click();assert.deepEqual(await probe(4),['Failed','Initial copy','In sync, ready to cut over','Cut over'],'states in lifecycle order, problems first');
  await head('Last copy').click();assert.deepEqual(await probe(5),['2 h ago','5 min ago','under a minute','None yet'],'relative times by when');
  assert.equal(await f.page.locator('#tsProbe th[data-tsort="Last copy"]').getAttribute('aria-sort'),'ascending');
  await head('Last copy').click();await head('Last copy').click();
  assert.equal(await f.page.locator('#tsProbe th[data-tsort="Last copy"]').getAttribute('aria-sort'),'none','the third click returns to the usual order');
  assert.deepEqual(await probe(0),['srv10','srv9','SRV2','srv1']);
  await f.page.evaluate(()=>document.querySelector('#tsProbe').remove());
  // The Discovery VM list: by keyboard, nothing moves, every match is sorted.
  await vmwareConnected(f);
  await f.page.locator('#vmObjTabs [data-obj-tab="vms"]').click();
  const names=()=>f.page.locator('#vmTableBody tr.vm-row strong').allTextContents();
  assert.deepEqual(await names(),['APP01','SQL01','LEGACY03','WEB02']);
  const heads=()=>f.page.locator('#vmTableBody').evaluate(b=>[...b.closest('table').tHead.rows[0].cells].map(c=>{const r=c.getBoundingClientRect();return [Math.round(r.left),Math.round(r.width)];}));
  const before=await heads();
  await f.page.locator('table:has(#vmTableBody) th[data-tsort="Readiness"] [data-tsort-button]').focus();await f.page.keyboard.press('Enter');
  assert.deepEqual(await names(),['LEGACY03','SQL01','APP01','WEB02'],'readiness sorts Blocked, Review first, then Ready');
  assert.deepEqual(await heads(),before,'sorting moves no header');
  await f.page.keyboard.press('Enter');const desc=await names();assert.deepEqual(desc,['APP01','WEB02','SQL01','LEGACY03'],'Enter again sorts the other way: '+desc);
  assert.equal(await f.page.locator('table:has(#vmTableBody) th[data-tsort="Readiness"]').getAttribute('aria-sort'),'descending');
  await f.page.locator('table:has(#vmTableBody) th[data-tsort="VM"] [data-tsort-button]').click();assert.deepEqual(await names(),['APP01','LEGACY03','SQL01','WEB02']);
  // A redraw (a search, a new poll) keeps the order.
  await f.page.locator('#vmSearch').fill('0');await f.page.locator('#vmSearch').fill('');
  assert.deepEqual(await names(),['APP01','LEGACY03','SQL01','WEB02'],'a redraw keeps the sort');
  // Every table on every tool has sortable headers.
  const unsorted=()=>f.page.evaluate(()=>{const bad=[];for(const t of document.querySelectorAll('.tab-panel.active table')){if(!t.getClientRects().length||t.hasAttribute('data-nosort')){continue;}const h=t.tHead&&t.tHead.rows.length?t.tHead.rows[t.tHead.rows.length-1]:t.rows[0];if(!h||![...h.cells].every(c=>c.tagName==='TH')){continue;}if([...h.cells].some(c=>c.hasAttribute('aria-sort')&&!c.hasAttribute('data-tsort'))){continue;}
   for(const c of h.cells){if(c.querySelector('input,select,button:not([data-tsort-button]),textarea,a')){continue;}let x=c.textContent;for(const s of c.querySelectorAll('.sr-only')){x=x.replace(s.textContent,'');}if(x.trim()&&!c.querySelector('[data-tsort-button]')){bad.push((t.id||t.className)+': '+x.trim());}}}return bad;});
  const migration=await f.page.locator('#migrationNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool')));
  for(const id of ['server','environment',...migration]){await goTool(f,id);await f.page.waitForTimeout(60);assert.deepEqual(await unsorted(),[],id+' has a header that does not sort');}
  for(const key of ['Alt+2','Alt+3','Alt+4']){await f.page.keyboard.press(key);await f.page.waitForTimeout(60);assert.deepEqual(await unsorted(),[],key+' has a header that does not sort');}
  // Roll back lists cards; Sort by orders them.
  const rbBase={method:'move',state:'ready',planned:[{key:'stop',title:'Shut the new VM down'}],window:'Roll back works while the old VM is kept.',dataWarning:'',source:{kind:'vmware',server:'vc01.example.com',vmId:'vm-1',name:'X'},new:{kind:'hyperv',id:'6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e5f',name:'X'}};
  f.state.vmware.rollback={running:'',serial:1,records:[Object.assign({},rbBase,{id:'a',name:'WEB10',cutoverAt:'2026-11-27T08:00:00Z'}),Object.assign({},rbBase,{id:'b',name:'APP02',cutoverAt:'2026-11-29T08:00:00Z',state:'failed'}),Object.assign({},rbBase,{id:'c',name:'WEB9',cutoverAt:'2026-11-28T08:00:00Z',state:'done'})]};
  await goTool(f,'rollback');await f.page.waitForFunction(()=>document.querySelectorAll('#rbList .rb-item').length===3);
  const rbOrder=()=>f.page.locator('#rbList .rb-item').evaluateAll(n=>n.map(x=>x.getAttribute('data-rb-item')).join(''));
  assert.equal(await rbOrder(),'bca','newest cutover first by default');
  await f.page.locator('#rbSort').selectOption('old');assert.equal(await rbOrder(),'acb','oldest first');
  await f.page.locator('#rbSort').selectOption('name');assert.equal(await rbOrder(),'bca','APP02, WEB9, WEB10 by name with numbers in order');
  // Remembered across a restart.
  await f.page.waitForTimeout(1600);
  const sort=f.uiPlace.saved.sort||{};assert.deepEqual(sort.vmTableBody,['VM',1],'the VM list sort is saved');assert.deepEqual(sort['own:rb'],['name',1],'the Roll back order is saved');
  await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await goTool(f,'environment');
  await f.page.waitForFunction(()=>{const h=document.querySelector('#vmTableBody')&&document.querySelector('#vmTableBody').closest('table').querySelector('th[data-tsort="VM"]');return h&&h.getAttribute('aria-sort')==='ascending';});
  await goTool(f,'rollback');await f.page.waitForFunction(()=>document.querySelector('#rbSort').value==='name'&&document.querySelectorAll('#rbList .rb-item').length===3);assert.equal(await rbOrder(),'bca');
 }finally{await f.close();}});
 await check('Discovery offers an Add tab for the other kind of connection, with only its own read section',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  Object.assign(f.state.vmware,{connections:[{server:'vc01.example.com',kind:'vsphere',serverType:'vCenter Server',account:'readonly@vsphere.local',signedIn:true,active:true,vms:4,hosts:3,ready:2,review:1,blocked:1}]});
  await f.page.waitForFunction(()=>{const t=document.querySelector('#vmConnTabs [data-conn-server]');return t&&/blocked/.test(t.textContent);});
  const vc=f.page.locator('#vmConnTabs [data-conn-server="vc01.example.com"]'),add=f.page.locator('#vmConnTabs [data-conn-add="hyperv"]');
  assert.equal(await vc.getAttribute('aria-selected'),'true');
  assert.equal(await vc.locator('.vm-conn-sub').textContent(),'3 hosts · 4 VMs · 2 ready · 1 review · 1 blocked');
  assert.equal(await add.locator('.vm-conn-name').textContent(),'Add a Hyper-V host');
  await add.click();
  assert.equal(await add.getAttribute('aria-selected'),'true');
  assert.equal(await f.page.locator('#vmReadPanels').getAttribute('data-kind'),'hyperv');
  assert(await f.page.locator('#vmHvRead').isVisible(),'the Hyper-V read is shown');
  assert(!(await f.page.locator('#vmConnect').isVisible()),'the vCenter read is not');
  assert.equal(await f.page.locator('#vmHvTitle').textContent(),'Read a Hyper-V host');
  assert(await f.page.locator('#vmReadBar').isHidden(),'the read bar of vc01 is out of the way while adding');
  assert.equal(await f.page.evaluate(()=>document.activeElement.id),'vmHvHost');
  // Back to the vCenter tab closes the Hyper-V section again without a switch.
  await vc.click();
  assert(await f.page.locator('#vmReadPanels').isHidden());assert.equal(vmwareCalls(f,'switch').length,0);
  await layoutAt(f,'connection tabs with an Add tab');
 }finally{await f.close();}});
 await check('VM console: opens from a VM page in the app\'s own window, sends keys, special keys, sticky modifiers, paste as typing and files, shows the VM clipboard, and asks to sign in when the session is missing',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await openVm(f,'vm-app01');
  f.consoleOpt.needSignIn='vmware';await f.page.locator('#vmConsoleButton').click();
  await f.page.waitForFunction(()=>/could not open/.test(document.querySelector('#cnOverlayBox').textContent));
  assert((await f.page.locator('#cnOverlayBox').textContent()).includes('Sign in to vCenter or ESXi'));
  f.consoleOpt.needSignIn='';await f.page.locator('#cnOverlayBox button',{hasText:'Try again'}).click();
  await f.page.waitForFunction(()=>document.querySelector('#cnOverlay').classList.contains('hidden'));
  const open=f.consoleCalls.filter(c=>c.action==='open').at(-1);assert.deepEqual({p:open.body.platform,id:open.body.id,name:open.body.name},{p:'vmware',id:'vm-app01',name:'APP01'});
  await f.page.waitForFunction(()=>{const c=document.querySelector('#cnScreen canvas');if(!c||c.width!==640)return false;const d=c.getContext('2d').getImageData(10,10,1,1).data;return d[1]===200&&d[0]===30;});
  assert((await f.page.locator('#cnStatus').textContent()).includes('APP01 on VMware'));
  await f.page.locator('#cnScreen canvas').click({position:{x:20,y:20}});await f.page.keyboard.type('ab');await f.page.keyboard.press('Alt+2');
  await f.page.waitForFunction(()=>true);await new Promise(r=>setTimeout(r,300));
  const events=f.consoleCalls.filter(c=>c.action==='input').flatMap(c=>c.body.events);
  assert(events.some(e=>e.t==='k'&&e.s===0x61&&e.d),'a is sent as a keysym');assert(events.some(e=>e.t==='k'&&e.s===0xffe9&&e.d),'Alt goes to the VM');assert(events.some(e=>e.t==='p'),'the click goes to the VM');
  assert(await f.page.locator('#consoleDialog').evaluate(d=>d.open),'Alt+2 does not switch tabs while the console is open');
  await f.page.locator('#cnCad').click();await f.page.locator('#cnKeysMenu summary').click();await f.page.locator('#cnKeysList button',{hasText:'Task Manager'}).click();
  await f.page.waitForFunction(()=>true);await new Promise(r=>setTimeout(r,200));
  assert.deepEqual(f.consoleCalls.filter(c=>c.action==='keys').map(c=>c.body.combo),['ctrlaltdel','ctrlshiftesc']);
  await f.page.locator('#cnStickyCtrl').click();assert.equal(await f.page.locator('#cnStickyCtrl').getAttribute('aria-pressed'),'true');
  await f.page.locator('#cnScreen canvas').focus();await f.page.keyboard.press('c');await new Promise(r=>setTimeout(r,300));
  const after=f.consoleCalls.filter(c=>c.action==='input').flatMap(c=>c.body.events);const ci=after.findIndex(e=>e.s===0x63&&e.d);
  assert(ci>0&&after.slice(0,ci).some(e=>e.s===0xffe3&&e.d),'sticky Ctrl is held for the next key');assert.equal(await f.page.locator('#cnStickyCtrl').getAttribute('aria-pressed'),'false','sticky Ctrl lets go after one key');
  await f.page.locator('#cnPasteButton').click();await f.page.locator('#cnPasteText').fill('P@ssw0rd!');await f.page.locator('#cnPasteSpeed').selectOption('60');await f.page.locator('#cnPasteEnter').check();await f.page.locator('#cnPasteGo').click();
  await f.page.waitForFunction(()=>document.querySelector('#cnPasteText')&&document.querySelector('#cnPasteText').value==='');
  assert.deepEqual(f.consoleCalls.filter(c=>c.action==='type').at(-1).body,{id:'cn1',text:'P@ssw0rd!\n',delayMs:60});
  // Ctrl+V on the screen types this computer's clipboard into the VM (no
  // panel), with Ctrl released in the VM first and no V sent; Ctrl+Shift+V
  // sends a plain Ctrl+V to the VM instead.
  await f.context.grantPermissions(['clipboard-read','clipboard-write']);await f.page.evaluate(()=>navigator.clipboard.writeText('admin\r\nS3cret!'));
  const typedBefore=f.consoleCalls.filter(c=>c.action==='type').length,inputBefore=f.consoleCalls.filter(c=>c.action==='input').flatMap(c=>c.body.events).length;
  await f.page.locator('#cnScreen canvas').focus();await f.page.keyboard.press('Control+V');
  for(let i=0;i<40&&f.consoleCalls.filter(c=>c.action==='type').length===typedBefore;i++){await new Promise(r=>setTimeout(r,50));}
  assert.deepEqual(f.consoleCalls.filter(c=>c.action==='type').at(-1).body,{id:'cn1',text:'admin\r\nS3cret!',delayMs:60},'Ctrl+V types the clipboard into the VM');
  await new Promise(r=>setTimeout(r,200));
  const pasteEvents=f.consoleCalls.filter(c=>c.action==='input').flatMap(c=>c.body.events).slice(inputBefore);
  assert(!pasteEvents.some(e=>e.t==='k'&&e.s===0x76),'Ctrl+V sends no V key to the VM');
  const ctrlDown=pasteEvents.findIndex(e=>e.s===0xffe3&&e.d);assert(ctrlDown>=0&&pasteEvents.slice(ctrlDown+1).some(e=>e.s===0xffe3&&!e.d),'Ctrl is let go in the VM before the text is typed');
  {const ti=f.consoleCalls.map(c=>c.action).lastIndexOf('type');const before=f.consoleCalls.slice(0,ti).filter(c=>c.action==='input').flatMap(c=>c.body.events).slice(inputBefore);
    assert(before.some(e=>e.s===0xffe3&&!e.d),'the Ctrl release reaches the server before the typing request (the VM lost the first letter to Ctrl+H)');}
  assert((await f.page.locator('#cnHint').textContent()).includes('Ctrl+V types your clipboard'));
  const typedAfter=f.consoleCalls.filter(c=>c.action==='type').length;await f.page.keyboard.press('Control+Shift+V');await new Promise(r=>setTimeout(r,500));
  assert.equal(f.consoleCalls.filter(c=>c.action==='type').length,typedAfter,'Ctrl+Shift+V does not type the clipboard');
  const rawEvents=f.consoleCalls.filter(c=>c.action==='input').flatMap(c=>c.body.events);const vi=rawEvents.findIndex(e=>e.s===0x76&&e.d);
  assert(vi>0&&rawEvents.slice(0,vi).some(e=>e.s===0xffe3&&e.d),'Ctrl+Shift+V sends Ctrl+V to the VM');
  f.consoleStreams.forEach(e=>e.ev('clip',{text:'copied in the VM'}));await f.page.waitForFunction(()=>/new/.test(document.querySelector('#cnClipButton').textContent));
  await f.page.locator('#cnClipButton').click();assert.equal(await f.page.locator('#cnSide .cn-clip').textContent(),'copied in the VM');
  // Copy out: text from the screen (a dragged area and the whole screen,
  // sent as PNG crops and read by Windows on this computer) and from a file
  // in the VM, with the save command typed into the VM.
  const inputsBeforeSel=f.consoleCalls.filter(c=>c.action==='input').length;
  await f.page.locator('#cnOcrArea').click();const cbox=await f.page.locator('#cnScreen canvas').boundingBox();
  await f.page.mouse.move(cbox.x+cbox.width*0.1,cbox.y+cbox.height*0.1);await f.page.mouse.down();await f.page.mouse.move(cbox.x+cbox.width*0.35,cbox.y+cbox.height*0.3,{steps:4});
  assert(await f.page.locator('#cnSelBox').isVisible(),'the chosen area is outlined');await f.page.mouse.up();
  await f.page.waitForFunction(()=>/Setup log/.test(document.querySelector('#cnOutText').value));
  const ocr=f.consoleCalls.filter(c=>c.action==='ocr').at(-1).body,png=Buffer.from(ocr.png,'base64'),ow=png.readUInt32BE(16),oh=png.readUInt32BE(20);
  assert.equal(ocr.id,'cn1');assert(ow>=0.25*640*0.9&&oh>=0.2*480*0.9&&ow<640*3,'the crop covers the dragged area: '+ow+'x'+oh);
  assert.equal(f.consoleCalls.filter(c=>c.action==='input').length,inputsBeforeSel,'dragging an area sends no mouse events to the VM');
  assert(await f.page.locator('#cnSelBox').isHidden());assert((await f.page.locator('#cnOutMsg').textContent()).includes('Check it'));
  await f.page.locator('#cnOcrWhole').click();await f.page.waitForFunction(()=>/Setup log: (1280|1920|640)x/.test(document.querySelector('#cnOutText').value));
  await f.page.locator('#cnTextGuest').fill("C:\\Users\\Public\\it's.txt");await f.page.locator('#cnTextSave').click();
  await f.page.waitForFunction(()=>/Press Enter/.test(document.querySelector('#cnOutMsg').textContent));
  assert.equal(f.consoleCalls.filter(c=>c.action==='type').at(-1).body.text,"Get-Clipboard | Set-Content -Encoding UTF8 -LiteralPath 'C:\\Users\\Public\\it''s.txt'",'the save command quotes the path');
  await f.page.locator('#cnTextUser').fill('Administrator');await f.page.locator('#cnTextPass').fill('Synthetic-Pa55');await f.page.locator('#cnTextRead').click();
  await f.page.waitForFunction(()=>/192\.0\.2\.25/.test(document.querySelector('#cnOutText').value));
  assert.deepEqual(f.consoleCalls.filter(c=>c.action==='text').at(-1).body,{id:'cn1',guest:"C:\\Users\\Public\\it's.txt",user:'Administrator',password:'Synthetic-Pa55'});
  assert.equal(await f.page.locator('#cnTextPass').inputValue(),'','the guest password leaves the page');
  await f.page.locator('#cnOutCopy').click();await f.page.waitForFunction(()=>/Copied/.test(document.querySelector('#cnOutMsg').textContent));
  assert.equal((await f.page.evaluate(()=>navigator.clipboard.readText())).replace(/\r\n/g,'\n'),'C:\\> ipconfig\nIPv4 Address. . . : 192.0.2.25','Copy puts the text on this computer\'s clipboard');
  await f.page.locator('#cnFilesButton').click();await f.page.locator('#cnFileLocal').fill('C:\\Transfer\\setup.log');await f.page.locator('#cnFileGuest').fill('C:\\Temp\\setup.log');await f.page.locator('#cnFileUser').fill('Administrator');await f.page.locator('#cnFilePass').fill('Synthetic-Pa55');await f.page.locator('#cnFileGo').click();
  await f.page.waitForFunction(()=>/Copied 2 KB/.test(document.querySelector('#cnFileStatus').textContent));assert.equal(await f.page.locator('#cnFilePass').inputValue(),'','the guest password leaves the page');
  assert.deepEqual(f.consoleCalls.filter(c=>c.action==='file').at(-1).body,{id:'cn1',direction:'to',local:'C:\\Transfer\\setup.log',guest:'C:\\Temp\\setup.log',user:'Administrator',password:'Synthetic-Pa55'});
  await f.page.locator('#cnInfoButton').click();assert((await f.page.locator('#cnSide').textContent()).includes('Nothing is installed in the VM'));
  await f.page.locator('#cnNative button',{hasText:'VMware Remote Console'}).click();await f.page.waitForFunction(()=>/Opened in its own window/.test(document.querySelector('#cnStatus').textContent));
  await f.page.setViewportSize({width:1008,height:690});assert(await f.page.locator('#cnCad').isVisible());assert(await f.page.locator('#cnInfoButton').isVisible(),'the toolbar fits at 1024x768');
  const barHeight=()=>f.page.locator('.status-bar').evaluate(e=>e.getBoundingClientRect().height);const barBefore=await barHeight();
  await f.page.locator('#cnHide').click();assert(await f.page.locator('#cnReopen').isVisible());assert.equal(await f.page.locator('#cnReopen').textContent(),'Consoles (1)');
  assert(await f.page.locator('.status-bar #cnReopen').isVisible(),'the Consoles button sits in the status bar');assert(Math.abs(await barHeight()-barBefore)<0.5,'showing the Consoles button does not change the status bar height');assert(await f.page.locator('#shortcutsButton').isVisible(),'Keyboard shortcuts stays visible beside it');assert.deepEqual(await coveredControls(f.page),[],'the Consoles button covers nothing');
  await f.page.locator('#cnReopen').click();
  // Console tabs move like every tab strip; the menu opens inside the console window, in reach.
  assert.equal(await f.page.locator('#cnTabs').getAttribute('data-tm-key'),'consoles');
  await f.page.locator('#cnTabs .cn-tab').first().click({button:'right'});await f.page.locator('#consoleDialog .tm-menu').waitFor();
  assert.equal(await f.page.locator('#consoleDialog .tm-menu [data-tm-action="Move right"]').isDisabled(),true,'one console has nowhere to move');
  await f.page.keyboard.press('Escape');assert.equal(await f.page.locator('.tm-menu').count(),0);assert(await f.page.locator('#consoleDialog').evaluate(d=>d.open),'Escape closes only the menu');
  await f.page.locator('#cnTabs .cn-tab button[aria-label^="Close"]').click();
  await f.page.waitForFunction(()=>!document.querySelector('#consoleDialog').open);assert.equal(f.consoleCalls.filter(c=>c.action==='close').length,1);
  assert(f.consoleCalls.every(c=>c.token==='workspace-test'));assert.deepEqual(f.dialogs,[]);assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
 await check('SQL and DC checks: optional, read only, run on chosen VMs with this or another account and shown in readiness',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await f.page.locator('[data-vmfilter="all"]').click();
  await f.page.locator('#vmListBulk [data-bulk="preflight"]').click();
  await f.page.waitForSelector('#pfBulkPanel');assert.deepEqual(await f.page.locator('#pfBulkPanel [data-pf-vm]').evaluateAll(l=>l.map(e=>e.getAttribute('data-pf-vm'))),['vm-sql01'],'the VMs named like SQL Servers are selected');
  const panel=await f.page.locator('#pfBulkPanel').textContent();assert(panel.includes('nothing is installed, copied or changed')&&panel.includes('Named like a SQL Server'),panel);
  assert.equal(await f.page.locator('[data-pf-computer="vm-sql01"]').inputValue(),'192.0.2.10','the guest address is filled in');
  assert(await f.page.locator('#pfBulkRun').isEnabled());assert.equal(await f.page.locator('#pfBulkRun').textContent(),'Run the checks on 1 server');
  assert(await f.page.locator('#pfBulkSignInCurrent').isChecked(),'checks start on the current sign-in');assert(!await f.page.locator('#pfBulkUser').isVisible(),'the account fields are hidden while the current sign-in is chosen');
  await f.page.locator('#pfBulkSignInOther').check();await f.page.locator('#pfBulkUser').fill('EXAMPLE\\admin');assert(await f.page.locator('#pfBulkRun').isDisabled());assert.equal(await f.page.locator('#pfBulkStatus').textContent(),'Type the password, or choose your current sign-in.');
  await f.page.locator('#pfBulkPassword').fill('Synthetic-Pa55');await f.page.locator('[data-pf-computer="vm-sql01"]').fill('sql01.example.com');
  await f.page.locator('#pfBulkDc').uncheck();await f.page.locator('#pfBulkSql').uncheck();assert(await f.page.locator('#pfBulkRun').isDisabled());await f.page.locator('#pfBulkSql').check();
  await f.page.locator('#pfBulkRun').click();await f.page.waitForFunction(()=>document.querySelector('#pfBulkRun').textContent==='Checking…');
  assert.deepEqual(vmwareCalls(f,'preflight/run').map(c=>c.body),[{items:[{id:'vm-sql01',computer:'sql01.example.com',via:'winrm'}],checks:['sql'],user:'EXAMPLE\\admin',password:'Synthetic-Pa55'}]);
  assert(!(await f.page.locator('#pfBulkPanel').textContent()).includes('Synthetic-Pa55'));
  f.state.vmware.preflight={running:true,user:'EXAMPLE\\admin',hasPassword:true,checks:['sql'],items:[{id:'vm-sql01',name:'SQL01',computer:'sql01.example.com',via:'winrm',state:'running',summary:''}],message:'Checking SQL01 (sql01.example.com), read only.',summary:{}};
  await f.page.waitForFunction(()=>document.querySelector('[data-pf-last="vm-sql01"]').textContent==='Checking now…');assert(await f.page.locator('#pfBulkStop').isVisible());assert(await f.page.locator('[data-pf-computer="vm-sql01"]').isDisabled(),'fields lock while checking');
  assert((await f.page.locator('#pfBulkPanel').textContent()).includes('Checks sign in as EXAMPLE\\admin'));
  const sql=f.vm.inventory.vms.find(v=>v.id==='vm-sql01');sql.preflight={checkedAt:'2026-11-26T10:00:00Z',computer:'sql01.example.com',via:'winrm',checks:['sql'],facts:{sql:{checked:true,instances:[{name:'MSSQLSERVER'}]}},summary:[['Checked','2026-11-26 10:00 through PowerShell remoting to sql01.example.com'],['SQL Server MSSQLSERVER','Standard Edition (64-bit) 16.0.4135.4 RTM; running']]};
  sql.readiness.forEach(r=>r.findings.push({severity:'warning',code:'sql-backup',message:'SQL Server instance MSSQLSERVER: no full backup in the last 7 days for Sales.',action:'Take a full backup of each database before the cutover.'}));
  f.state.vmware.preflight=Object.assign(f.state.vmware.preflight,{running:false,items:[{id:'vm-sql01',name:'SQL01',state:'done',summary:'1 SQL Server instance: 1 item to review.'}],message:'Checked 1 server. The results are in each VM\'s readiness and the reports.'});f.state.vmware.inventorySerial++;
  await f.page.waitForFunction(()=>/^Checked 2026-11-26 10:00/.test(document.querySelector('[data-pf-last="vm-sql01"]').textContent));
  assert.equal(await f.page.locator('[data-pf-last="vm-sql01"]').textContent(),'Checked 2026-11-26 10:00: 1 SQL Server instance; 1 item in readiness.');
  sql.readiness.forEach(r=>r.findings.push({severity:'warning',code:'preflight-failed',message:'SQL and DC checks: couldn\'t reach sql01.example.com over WinRM (TCP 5985). (2026-11-25 10:00)',action:'Check the computer name.',detail:'Connecting to remote server sql01.example.com failed with the following error message : The client cannot connect to the destination specified in the request.'}));f.state.vmware.inventorySerial++;
  await f.page.waitForFunction(()=>/2 items in readiness/.test(document.querySelector('[data-pf-last="vm-sql01"]').textContent));
  await openVm(f,'vm-sql01');await f.page.locator('#vmObjTab-readiness').click();
  const section=await f.page.locator('#pfVmSection').textContent();assert(section.includes('SQL Server MSSQLSERVER')&&section.includes('Standard Edition (64-bit)'),section);
  assert((await f.page.locator('#vmDetail').textContent()).includes('no full backup in the last 7 days for Sales'),'the finding is in readiness');
  const unreached=f.page.locator('#vmDetail li').filter({hasText:'couldn\'t reach sql01.example.com over WinRM'}).first();assert(!await unreached.locator('pre').isVisible(),'a remote error is folded under Details');
  await unreached.locator('summary').click();assert((await unreached.locator('pre').textContent()).includes('The client cannot connect to the destination'),'Details shows the full error');
  assert(await f.page.locator('#pfVmSignInOther').isChecked(),'a held account shows as a different account');await f.page.locator('#pfVmSignInCurrent').check();await f.page.waitForFunction(()=>!!document.querySelector('#pfVmUser'));assert.equal(vmwareCalls(f,'preflight/forget').length,1);
  await f.page.setViewportSize({width:1008,height:690});assert(await f.page.locator('#pfVmRun').isVisible());assert.equal(await f.page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true,'no horizontal scroll at 1024x768');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A different account starts with the account used last, else the current sign-in, and stays editable',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  const me=f.state.signedInAccount;assert(me,'the fixture has a signed-in account');
  await f.page.locator('#vmHvSignInOther').check();assert.equal(await f.page.locator('#vmHvUser').inputValue(),me,'the current sign-in is the default');
  await f.page.locator('#vmHvUser').fill('EXAMPLE\\other');await f.page.locator('#vmHvUser').blur();
  await f.page.locator('#vmHvSignInCurrent').check();assert.equal(await f.page.locator('#vmHvUser').inputValue(),'');
  await f.page.locator('#vmHvSignInOther').check();assert.equal(await f.page.locator('#vmHvUser').inputValue(),'EXAMPLE\\other','the account typed last comes back');
  assert.equal(await f.page.evaluate(()=>Object.keys(localStorage).filter(k=>/password/i.test(k)||/Pass/.test(localStorage.getItem(k)||'')).length),0,'no password is kept');
 }finally{await f.close();}});
 await check('VMware tab: Read Hyper-V host reads this computer or a remote host, sends the optional account once, opens a VM disk in the Disk converter, and copies a running Hyper-V VM through checkpoints without a vSphere session',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  assert(await f.page.locator('#vmHvSignInCurrent').isChecked());assert(!await f.page.locator('#vmHvUser').isVisible());await f.page.locator('#vmHvSignInOther').check();
  await f.page.locator('#vmHvUser').fill('EXAMPLE\\admin');await f.page.locator('#vmHvRead').click();
  assert.equal(await f.page.locator('#vmHvStatus').textContent(),'Type the password for EXAMPLE\\admin, or choose your current sign-in.');assert.equal(vmwareCalls(f,'hyperv').length,0);
  await f.page.locator('#vmHvUser').fill('');await f.page.locator('#vmHvRead').click();await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Reading');
  assert.deepEqual(vmwareCalls(f,'hyperv').map(c=>c.body),[{host:'',user:'',password:'',onlyThisHost:false}],'an empty host reads this computer as the current user');
  assert(await f.page.locator('#vmStop').isVisible());assert(await f.page.locator('#vmHvHost').isDisabled());
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});await f.page.waitForFunction(()=>!document.querySelector('#vmHvHost').disabled);
  await f.page.locator('#vmHvHost').fill('hv01.example.com');await f.page.locator('#vmHvUser').fill('EXAMPLE\\admin');await f.page.locator('#vmHvPassword').fill('Synthetic-Pa55');await f.page.locator('#vmHvPassword').press('Enter');
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Reading');
  assert.deepEqual(vmwareCalls(f,'hyperv').at(-1).body,{host:'hv01.example.com',user:'EXAMPLE\\admin',password:'Synthetic-Pa55',onlyThisHost:false});assert.equal(await f.page.locator('#vmHvPassword').inputValue(),'','the password leaves the page');
  const inventory=vmwareInventoryFixture();Object.assign(inventory,{server:'hv01.example.com',serverType:'Hyper-V host',product:'Microsoft Windows Server 2022 Datacenter'});
  const app=inventory.vms.find(v=>v.id==='vm-app01');Object.assign(app,{source:'hyperv',generation:2,integrationServices:'ok',integrationVersion:'10.0.20348',dynamicMemory:true,toolsStatus:'',toolsVersion:'',toolsRunning:false});
  app.disks=[{label:'Hard drive on SCSI controller 0 location 0',controller:'SCSI',capacityBytes:136365211648,datastore:'D:',file:'D:\\VMs\\APP01\\APP01.vhdx',localPath:'\\\\hv01.example.com\\D$\\VMs\\APP01\\APP01.vhdx',provisioning:'dynamic',mode:'persistent',sharing:'sharingNone'}];
  f.vm.inventory=inventory;f.vm.plan=Object.assign(vmwarePlanFixture(),{server:'hv01.example.com'});f.vm.sizing=vmwareSizingFixture(false);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',server:'hv01.example.com',account:'EXAMPLE\\admin',message:'Read 4 VM(s) from Hyper-V host hv01.example.com.',summary:Object.assign(vmwareSummaryFixture(),{server:'hv01.example.com',serverType:'Hyper-V host'}),inventorySerial:1});
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody tr.vm-row').length===4);
  assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'hv01.example.com');assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Hyper-V host');
  assert.deepEqual(await treeLines(f),['1 hv01.example.com','2 Prod-Cluster','3 esx01.example.com','4 APP01','4 LEGACY03','3 esx02.example.com','4 SQL01','3 esx03.example.com','4 WEB02'],'a Hyper-V read has no datacenter level');
  await f.page.locator('[data-inv-view="storage"]').click();assert.equal(await f.page.locator('#vmInvViewName').textContent(),'Storage: volumes, CSVs and shares');await f.page.locator('[data-inv-view="hosts"]').click();
  assert.equal(await f.page.locator('#vmServer').inputValue(),'','a Hyper-V host is not offered as a vCenter server');assert.equal(await f.page.locator('#vmUser').inputValue(),'');
  await openVm(f,'vm-app01');const detail=await f.page.locator('#vmDetail').textContent();
  assert(detail.includes('Generation 2')&&detail.includes('responding, version 10.0.20348')&&detail.includes('Integration services'),detail);assert(!(await f.page.locator('#vmDetail dt').allTextContents()).includes('VMware Tools'),'no VMware wording for a Hyper-V VM');
  assert.deepEqual(await f.page.locator('#vmObjTabs .vm-obj-tab').evaluateAll(t=>t.map(x=>x.firstChild.textContent)),['Summary','Utilization','Readiness','Configure','Storage','Networks','Checkpoints']);
  await f.page.locator('#vmObjTab-datastores').click();await f.page.locator('#vmDetail button.vm-link',{hasText:'Convert'}).click();
  assert.equal(await f.page.locator('[data-tool="convert"]').getAttribute('aria-pressed'),'true');assert(await f.page.locator('#tabConvert').isVisible());assert.equal(await f.page.locator('#cvSource').inputValue(),'\\\\hv01.example.com\\D$\\VMs\\APP01\\APP01.vhdx');
  await f.page.waitForFunction(()=>!document.querySelector('#cvInfo').classList.contains('hidden'));assert.equal(f.convertCalls.filter(c=>c.action==='inspect').at(-1).body.path,'\\\\hv01.example.com\\D$\\VMs\\APP01\\APP01.vhdx');
  // A Hyper-V VM is copied through checkpoints with this computer's account: no vSphere session, no Prepare, no quiesce.
  f.state.vmware.hyperVHere=true;f.state.vmware.inventorySerial=2;await goTool(f,'environment');
  await goTool(f,'movevms');await openVm(f,'vm-app01');await f.page.locator('#vmMoveCopy').waitFor();
  assert(!await f.page.locator('#vmMoveCopy').isDisabled()&&!await f.page.locator('#vmMoveCutover').isDisabled(),'a Hyper-V source needs no vSphere session');
  assert.equal(await f.page.locator('#vmDetail button',{hasText:'Prepare on VMware'}).count(),0);assert(!(await f.page.locator('#vmDetail').textContent()).includes('Prepare this VM on VMware'));
  assert.equal(await f.page.locator('input[data-vm-move="quiesce"]').count(),0);assert((await f.page.locator('#vmMove').textContent()).includes('takes a checkpoint on the source host'));
  await f.page.locator('#vmMoveCopy').click();const hvCopy=await f.page.locator('#migrateDialogText').textContent();
  assert(hvCopy.includes('checkpoint named "Server Inventory and Migration Manager copy"')&&!hvCopy.includes('changed block tracking'),hvCopy);
  await f.page.locator('#migrateConfirmInput').fill('APP01');await f.page.locator('#migrateConfirmButton').click();await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.equal(await f.page.locator('input[data-vm-after="fixUp"]').count(),1,'a Hyper-V source gets new adapters too: the fix-up is offered');assert((await f.page.locator('#vmMove').textContent()).includes('the Hyper-V host recorded from the running VM'));assert.deepEqual(vmwareCalls(f,'move').at(-1).body,{vmId:'vm-app01',action:'copy',copyFolder:'',vmFolder:'',quiesce:false,keepMac:true,start:true,cluster:false,disconnectSource:false,keepSourceName:true,newIdentity:false,fixUp:true,confirm:'APP01'});
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',move:{vm:'APP01',cutover:false,round:{disks:[{label:'Disk 1 (APP01.vhdx)',mode:'delta',bytesWritten:8388608,verified:false}]}},moveSerial:1});
  await f.page.waitForFunction(()=>document.querySelector('#vmMove').textContent.includes('changed chunks only, 8.0 MB written'));
  await f.page.locator('#vmMoveCutover').click();assert((await f.page.locator('#migrateDialogAlert').textContent()).includes('Hyper-V shutdown integration service'));await f.page.locator('#migrateDialogCancel').click();
  assert(f.vmwareCalls.every(c=>c.token==='workspace-test'));assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware tab: Alt+6 reaches it; Read inventory sends the password once; an untrusted certificate needs an explicit trust; readiness filters and details',async()=>{const f=await fixture(browser);try{
  assert.equal(await f.page.locator('#vmwareTabBadge').textContent(),'Ready');
  await goTool(f,'environment');assert.equal(await f.page.locator('#tabButtonDiscovery').getAttribute('aria-selected'),'true');assert.equal(await f.page.locator('[data-tool="environment"]').getAttribute('aria-pressed'),'true');assert(await f.page.locator('#tabVmware').isVisible());
  assert(await f.page.locator('#vmConnect').isDisabled(),'needs a server and user');assert(!await f.page.locator('#vmEnvResult').isVisible());
  await f.page.locator('#vmServer').fill('vc01.example.com');await f.page.locator('#vmUser').fill('readonly@vsphere.local');await f.page.locator('#vmConnect').click();
  assert.equal(await f.page.locator('#vmConnectStatus').textContent(),'Type the password for readonly@vsphere.local.');assert.equal(vmwareCalls(f,'connect').length,0);
  await f.page.locator('#vmPassword').fill('Synthetic-Pa55');await f.page.locator('#vmPassword').press('Enter');await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Reading');
  assert.deepEqual(vmwareCalls(f,'connect').map(c=>c.body),[{server:'vc01.example.com',user:'readonly@vsphere.local',password:'Synthetic-Pa55'}]);assert.equal(await f.page.locator('#vmPassword').inputValue(),'','the password leaves the page');
  assert(await f.page.locator('#vmStop').isVisible());assert(await f.page.locator('#vmServer').isDisabled());
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isEnabled(),'a Discovery read only reads, so collection stays available (rule 65)');await goTool(f,'environment');
  Object.assign(f.state.vmware,{running:false,action:'',status:'connectfailed',message:'vc01.example.com presented a certificate Windows does not trust.',certificate:{thumbprint:'AA:BB:CC:<b>',subject:'CN=vc01.example.com',issuer:'CN=CA <b>not markup</b>',notAfter:'2027-01-01',reason:'x509: certificate signed by unknown authority',mismatch:false}});
  await f.page.waitForFunction(()=>!document.querySelector('#vmCert').classList.contains('hidden'));assert.equal(await f.page.locator('#vmwareTabBadge').textContent(),'Failed');
  assert.equal(await f.page.locator('#vmCertIssuer').textContent(),'CN=CA <b>not markup</b>');assert.equal(await f.page.locator('#vmCert b').count(),0);
  await f.page.locator('#vmCertTrust').click();await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Reading');
  assert.deepEqual(vmwareCalls(f,'connect')[1].body,{server:'vc01.example.com',user:'readonly@vsphere.local',password:'',thumbprint:'AA:BB:CC:<b>'},'trust resends only the thumbprint; the held password is reused');
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.vm.sizing=vmwareSizingFixture(false);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',message:'Read 4 VM(s) on 3 host(s) from vc01.example.com.',certificate:null,summary:vmwareSummaryFixture(),inventorySerial:1,outputFolder:'C:\\Reports\\VMware_vc01',reportPath:'C:\\Reports\\VMware_vc01\\VMware-Readiness-Report.html'});
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody tr.vm-row').length===4);
  assert.equal(await f.page.locator('#vmwareTabBadge').textContent(),'Read');assert(!await f.page.locator('#vmCert').isVisible());
  assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'vc01.example.com');assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'vCenter Server');assert((await f.page.locator('#vmDrawerBody').textContent()).includes('1 snapshot, 4 VMs with static IPs'));assert.equal(await f.page.locator('#vmCountBlocked').textContent(),'1');assert.equal(await f.page.locator('#vmCountsTitle').textContent(),'Readiness for Hyper-V');
  await f.page.locator('[data-vmfilter="blocked"]').click();assert.deepEqual(await f.page.locator('#vmTableBody tr.vm-row strong').allTextContents(),['LEGACY03']);
  await f.page.locator('[data-vmfilter="all"]').click();await f.page.locator('#vmSearch').fill('ubuntu');assert.deepEqual(await f.page.locator('#vmTableBody tr.vm-row strong').allTextContents(),['WEB02']);await f.page.locator('#vmSearch').fill('');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmEnvResult').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-readiness-1440x1000.png'});
  await openVm(f,'vm-sql01');assert(await f.page.locator('#vmDetail').isVisible());const detail=await f.page.locator('#vmDetail').textContent();
  assert(detail.includes('Delete or consolidate snapshots before cutover.')&&detail.includes('1 snapshot'),detail);
  await f.page.locator('#vmObjTab-snapshots').click();assert((await f.page.locator('#vmDetail').textContent()).includes('Before patching <b>not markup</b>'));assert.equal(await f.page.locator('#vmDetail b').count(),0);
  await f.page.locator('#vmObjTab-readiness').click();assert((await f.page.locator('#vmDetail').textContent()).includes('Scale HyperCore: Review first'),'other platforms are listed');
  assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Virtual machine');assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'SQL01');assert(await f.page.locator('tr[data-vm-id="vm-sql01"]').evaluate(e=>e.classList.contains('selected')));assert.equal(await f.page.locator('#vmInvTree li[aria-selected="true"] > .vm-inv-row .vm-inv-label').textContent(),'SQL01');
  await f.page.locator('#vmObjTab-datastores').click();assert.deepEqual(await f.page.locator('#vmDetail tbody').first().locator('td:nth-child(3) .vm-link').allTextContents(),['DS-SSD-01','DS-NL-02'],'each disk links to its datastore');
  await f.page.locator('#vmObjTab-networks').click();assert.deepEqual(await f.page.locator('#vmDetail tbody').first().locator('.vm-link').allTextContents(),['VM-Servers']);
  await f.page.locator('#vmObjTab-summary').click();await f.page.locator('#vmObjTab-summary').press('ArrowRight');assert.equal(await f.page.evaluate(()=>document.activeElement.id),'vmObjTab-utilization','arrow keys move between tabs');await f.page.locator('#vmObjTab-summary').click();
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmInv').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-vm-details-1440x1000.png'});
  await f.page.locator('#vmDetail .vm-kv .vm-link',{hasText:'esx02.example.com'}).click();assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Host');assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'esx02.example.com');
  assert.equal(await f.page.locator('#vmDrawerBack').textContent(),'\u2039 SQL01');assert.equal(await f.page.locator('#vmInvTree li[aria-selected="true"] > .vm-inv-row .vm-inv-label').textContent(),'esx02.example.com','the tree follows the link');
  await f.page.locator('#vmObjTab-vms').click();assert.deepEqual(await f.page.locator('#vmDrawerBody tbody td:first-child .vm-link').allTextContents(),['SQL01'],'the host lists its VMs');
  await f.page.locator('#vmObjTab-summary').click();await f.page.locator('#vmDrawerBody .vm-kv .vm-link',{hasText:'Prod-Cluster'}).click();assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Cluster');assert((await f.page.locator('#vmDrawerBody').textContent()).includes('vSphere 8 Enterprise Plus'),'the cluster shows its licensing');
  await f.page.locator('#vmDrawerBack').click();assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'esx02.example.com');await f.page.locator('#vmDrawerBack').click();assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'SQL01');
  await f.page.keyboard.press('Escape');assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'vc01.example.com','Escape goes back');assert.equal(await f.page.locator('#vmTableBody tr.selected').count(),0);
  await f.page.locator('#vmInvTree li[data-inv-id="vm:vm-app01"]').focus();await f.page.keyboard.press('Space');assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'APP01');await f.page.keyboard.press('ArrowDown');assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'LEGACY03','arrow keys move through the tree');
  assert.equal(await f.page.evaluate(()=>document.activeElement.getAttribute('data-inv-id')),'vm:vm-legacy03');await f.page.keyboard.press('ArrowLeft');assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'esx01.example.com','left goes to the parent');
  await f.page.keyboard.press('ArrowLeft');assert.equal(await f.page.locator('#vmInvTree li[aria-selected="true"]').getAttribute('aria-expanded'),'false','left again collapses it');await f.page.keyboard.press('ArrowRight');assert.equal(await f.page.locator('#vmInvTree li[aria-selected="true"]').getAttribute('aria-expanded'),'true');
  await aboutOpen(f);const about=await f.page.evaluate(()=>({runs:document.querySelector('#vmToolRuns').getBoundingClientRect().height,inTitle:!!document.querySelector('#vmCardTitle').parentNode.querySelector('#vmTargetSelect')}));assert(about.runs<60,'About fits its content, no empty box ('+about.runs+' px)');assert(about.inTitle,'Moving to sits on the title line');await f.page.locator('#tabVmware .info-toggle').click();
  assert.equal(await f.page.locator('#vmTargetSelect option').count(),7,'every target is offered');
  await f.page.locator('#vmTargetSelect').selectOption('scale');await f.page.waitForFunction(()=>document.querySelector('#vmCountsTitle').textContent==='Readiness for Scale HyperCore');
  assert.equal(await f.page.locator('tr[data-vm-id="vm-app01"] .run-chip').textContent(),'Review first');assert.equal(vmwareCalls(f,'plan').at(-1).body.plan.target,'scale','the target is saved with the plan');
  await f.page.locator('#vmTargetSelect').selectOption('nutanix');await f.page.waitForFunction(()=>document.querySelector('#vmCountsTitle').textContent==='Readiness for Nutanix AHV');assert.equal(await f.page.locator('#vmCountReview').textContent(),'4');assert.equal(await f.page.locator('#vmCountBlocked').textContent(),'0','the cards follow the VM list');assert.equal(vmwareCalls(f,'plan').at(-1).body.plan.target,'nutanix');
  // Acknowledge: a reviewed VM counts as ready, saved with the plan, per target; Open again undoes it.
  await f.page.locator('[data-vmfilter="all"]').click();
  await f.page.locator('tr[data-vm-id="vm-app01"] [data-vm-ack]').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmCountReview').textContent==='3');
  const acked=vmwareCalls(f,'plan').at(-1).body.plan.vms.find(p=>p.id==='vm-app01').acknowledged;assert(acked.length>0&&acked.every(a=>a.startsWith('nutanix:')),JSON.stringify(acked));
  assert.equal(await f.page.locator('tr[data-vm-id="vm-app01"] .run-chip').textContent(),'Ready');assert((await f.page.locator('tr[data-vm-id="vm-app01"]').textContent()).includes('Acknowledged'));
  assert.equal(await f.page.locator('#vmAckAll').textContent(),'Acknowledge all 3 to review');await f.page.locator('#vmAckAll').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmCountReview').textContent==='0');assert(await f.page.locator('#vmAckAll').isHidden(),'nothing left to acknowledge');assert.equal(await f.page.locator('#vmCountBlocked').textContent(),'0');
  await f.page.locator('tr[data-vm-id="vm-app01"] [data-vm-ack]').click();await f.page.waitForFunction(()=>document.querySelector('#vmCountReview').textContent==='1');
  await f.page.locator('#vmTargetSelect').selectOption('scale');await f.page.waitForFunction(()=>document.querySelector('#vmCountsTitle').textContent==='Readiness for Scale HyperCore');assert.equal(await f.page.locator('tr[data-vm-id="vm-app01"] .run-chip').textContent(),'Review first','acknowledgements are per target');
  await f.page.locator('[data-vmfilter="all"]').click();await f.page.locator('#vmOpenReport').click();await f.page.waitForTimeout(200);assert.deepEqual(f.opens,['vmwarereport']);
  // Once read, the read sections fold into one line above the inventory.
  assert(await f.page.locator('#vmReadPanels').isHidden(),'the read sections fold once an inventory is open');
  assert((await f.page.locator('#vmReadBarText').textContent()).includes('vc01.example.com'));
  await f.page.locator('#vmReadBarToggle').click();assert(await f.page.locator('#vmServer').isVisible());assert.equal(await f.page.locator('#vmReadBarToggle').textContent(),'Hide');
  await f.page.locator('#vmReset').click();await f.page.waitForFunction(()=>document.querySelector('#vmEnvResult').classList.contains('hidden'));assert.equal(await f.page.locator('#vmServer').inputValue(),'');assert(await f.page.locator('#vmReadBar').isHidden(),'no line without an inventory');
  assert(f.vmwareCalls.every(c=>c.token==='workspace-test'));assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware prepare source: needs a live session, preselects the needed steps, and posts them only after the VM name is typed',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  await openVm(f,'vm-legacy03');await f.page.locator('#vmMoveLinkButton').waitFor();assert.equal(await f.page.locator('#vmPrepareButton').count(),0,'Discovery only reads: no Prepare there');await f.page.locator('#vmMoveLinkButton').click();assert.equal(await f.page.locator('#tabButtonMigration').getAttribute('aria-selected'),'true');assert.equal(await f.page.locator('[data-tool="movevms"]').getAttribute('aria-pressed'),'true');assert(await f.page.locator('#vmDetail').isVisible(),'the VM stays open in Move VMs');assert(await f.page.locator('#vmServer').isHidden(),'Move VMs does not ask for the connection again');await openVm(f,'vm-legacy03');assert((await f.page.locator('#vmDetail').textContent()).includes('sign in to vCenter or ESXi in Discovery'));assert.equal(await f.page.locator('#vmPrepareButton').count(),0);
  Object.assign(f.vm.inventory.vms[2],{vtpm:true,encrypted:true});f.state.vmware.canPrepare=true;f.state.vmware.inventorySerial=2;
  await f.page.waitForFunction(()=>!!document.querySelector('#vmPrepareButton'));
  assert(!await f.page.locator('input[data-vm-prepare="snapshots"]').isChecked());for(const key of ['shutdown','removeTpm','decrypt']){assert(await f.page.locator('input[data-vm-prepare="'+key+'"]').isChecked(),key);}
  await f.page.locator('#vmPrepareButton').click();assert(await f.page.locator('#migrateDialog').isVisible());assert.equal(await f.page.locator('#migrateConfirmLabel').textContent(),"Type the VM's name to confirm: LEGACY03");
  assert((await f.page.locator('#migrateDialogAlert').textContent()).includes('BitLocker'));assert(await f.page.locator('#migrateConfirmButton').isDisabled());
  await f.page.locator('#migrateConfirmInput').fill('LEGACY03');await f.page.locator('#migrateConfirmInput').press('Enter');
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'prepare').map(c=>c.body),[{vmId:'vm-legacy03',steps:{snapshots:false,shutdown:true,removeTpm:true,decrypt:true},confirm:'LEGACY03'}]);
  Object.assign(f.vm.inventory.vms[2],{vtpm:false,encrypted:false,powerState:'poweredOff'});Object.assign(f.state.vmware,{running:false,action:'',status:'connected',prepare:{vm:'LEGACY03',done:['Shut down the guest.','Removed the virtual TPM.','Decrypted the VM and its disks.'],skipped:[]},prepareSerial:1,inventorySerial:3});
  await f.page.waitForFunction(()=>document.querySelector('#vmDetail').textContent.includes('Decrypted the VM and its disks.'));
  assert(!await f.page.locator('input[data-vm-prepare="decrypt"]').isChecked(),'nothing left to decrypt');assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware move to Hyper-V: copy and cut over need a live session and the typed VM name, post the folders and options, and show each disk\'s result',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  await goTool(f,'movevms');await openVm(f,'vm-app01');assert((await f.page.locator('#vmMove').textContent()).includes('run this on the Hyper-V host'));assert.equal(await f.page.locator('#vmMoveCopy').count(),0);
  f.state.vmware.canPrepare=true;f.state.vmware.hyperVHere=false;f.state.vmware.moveCopyRoot='D:\\Migration\\VMware-Copies';f.state.vmware.inventorySerial=2;
  // Off a Hyper-V host the move offers the remote host first; this check covers the local move.
  await f.page.waitForFunction(()=>!!document.querySelector('#vmHvrConnect'));await f.page.locator('[data-vm-hvwhere="here"]').click();
  await f.page.waitForFunction(()=>!!document.querySelector('#vmMoveCopy'));
  assert((await f.page.locator('#vmMove .vm-runs-on').textContent()).includes('This computer is not a Hyper-V host'));assert(await f.page.locator('#vmMoveCopy').isDisabled()&&await f.page.locator('#vmMoveCutover').isDisabled(),'a move runs only on the Hyper-V host');
  const rolesOff=await f.page.locator('#vmRolesSummary').textContent();assert(rolesOff.includes('Run this application on the Hyper-V host')&&rolesOff.includes('SRV-DEMO-01) is not a Hyper-V host'),rolesOff);
  f.state.vmware.hyperVHere=true;f.state.vmware.inventorySerial=3;
  await f.page.waitForFunction(()=>document.querySelector('#vmMove .vm-runs-on').textContent.includes('Runs on the Hyper-V host (this computer)')&&!document.querySelector('#vmMoveCopy').disabled);
  await aboutOpen(f);await f.page.locator('#vmRoles > summary').click();assert.equal(await f.page.locator('#vmRolesGrid .vm-role').count(),3);
  assert.equal(await f.page.locator('#vmRolesGrid .vm-role.here h4').textContent(),'The Hyper-V host that will run the VM');assert((await f.page.locator('#vmRolesFlow').textContent()).includes('this application on the Hyper-V host'));
  await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#vmwareBody').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:shots+'/vmware-roles-1440x1000.png'});
  await goTool(f,'movevms');await aboutOpen(f);await f.page.locator('#vmRoles > summary').click();await openVm(f,'vm-app01');await f.page.locator('#vmMoveCopy').waitFor();
  assert.equal(await f.page.locator('#vmMoveFolder').getAttribute('placeholder'),'D:\\Migration\\VMware-Copies\\APP01');
  assert((await f.page.locator('#vmMove').textContent()).includes('No Hyper-V switch is named for VM-Servers'));
  assert(await f.page.locator('input[data-vm-move="quiesce"]').isChecked());
  // No-touch cutover: start, disconnect the old VM and fix up are on by default.
  for(const k of ['start','disconnect','fixUp']){assert(await f.page.locator('input[data-vm-after="'+k+'"]').isChecked(),k+' is ticked by default');}
  assert((await f.page.locator('#vmAfterNote').textContent()).includes('Enter the guest account'),'the fix-up asks for the guest account');
  // The signed-in account fills the name by itself; the password is still asked for, inline, without a request.
  assert.equal(await f.page.locator('#vmGaUser').inputValue(),'EXAMPLE\\operator');
  assert((await f.page.locator('#vmGaPanel').textContent()).includes('Windows cannot pass your sign-in into a VM'));
  {const pw=await f.page.locator('#vmGaPassword').boundingBox(),use=await f.page.locator('#vmGaUse').boundingBox();assert(use.y>=pw.y+pw.height+4,'Use this account sits below the password box');}
  await f.page.locator('#vmGaUse').click();assert.equal(await f.page.locator('#vmGaStatus').textContent(),'Type the password of EXAMPLE\\operator.');assert.equal(vmwareCalls(f,'guest-auto').length,0);
  // Values the browser fills in without an input event are still read.
  await f.page.locator('#vmGaUser').evaluate(e=>{e.value='EXAMPLE\\admin';});await f.page.locator('#vmGaPassword').evaluate(e=>{e.value='Synthetic-Guest-1';});await f.page.locator('#vmGaUse').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmGaPanel')&&document.querySelector('#vmGaPanel').textContent.includes('sign in to Windows in the new VMs as EXAMPLE\\admin'));
  assert.deepEqual(vmwareCalls(f,'guest-auto').map(c=>c.body),[{user:'EXAMPLE\\admin',password:'Synthetic-Guest-1'}]);
  assert.equal(await f.page.locator('#vmGaPassword').count(),0,'the password field is gone once the account is held');
  // Forget, then type it once with Remember ticked: one Enter keeps it, remembered, with no second try.
  await f.page.locator('#vmGaForget').click();await f.page.locator('#vmGaPassword').waitFor();
  await f.page.locator('#vmGaRemember').check();await f.page.locator('#vmGaPassword').fill('Synthetic-Guest-2');await f.page.locator('#vmGaPassword').press('Enter');
  await f.page.waitForFunction(()=>document.querySelector('#vmGaPanel').textContent.includes('kept encrypted for your Windows account'));
  assert.deepEqual(vmwareCalls(f,'guest-auto').at(-1).body,{user:'EXAMPLE\\admin',password:'Synthetic-Guest-2',remember:true});
  await f.page.locator('#vmMoveFolder').fill('E:\\Copies\\APP01');
  await f.page.locator('#vmMoveCopy').click();assert(await f.page.locator('#migrateDialog').isVisible());
  const copyText=await f.page.locator('#migrateDialogText').textContent();assert(copyText.includes('changed block tracking')&&copyText.includes('E:\\Copies\\APP01'),copyText);
  assert(await f.page.locator('#migrateConfirmButton').isDisabled());await f.page.locator('#migrateConfirmInput').fill('APP01');await f.page.locator('#migrateConfirmInput').press('Enter');
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  // The live progress panel: steps in order, the copy's percent, speed and time left.
  {const now=new Date().toISOString();
   f.state.vmware.moveStatus={vmId:'vm-app01',vm:'APP01',action:'copy',stages:['connect','snapshot','copy','cleanup'],stage:'copy',detail:'Hard disk 1 (1 of 2)',state:'running',started:now,updated:now};
   f.state.vmware.transfers=[{id:'move-vm-app01|Hard disk 1',kind:'move',label:'APP01: Hard disk 1',source:'APP01 (Hard disk 1)',target:'E:\\Copies\\APP01',size:107374182400,pass:1,chunks:25600,done:12800,bytesRead:53687091200,started:now,updated:now,state:'running',percent:50,bytesPerSecond:115343360,etaSeconds:465}];
   await f.page.waitForFunction(()=>{const p=document.querySelector('#vmMoveProgress');return p&&!p.classList.contains('hidden')&&p.textContent.includes('25% of the copy');});
   const progress=await f.page.locator('#vmMoveProgress').textContent();
   for(const want of ['Copying APP01','Running','Take the replication snapshot','Copy the disks: Hard disk 1 (1 of 2)','50.0 GB read','110 MB/s','about 8 min left on this disk'])assert(progress.includes(want),want+' in '+progress);
   assert.deepEqual(await f.page.locator('#vmMoveProgress .vm-move-steps li').evaluateAll(l=>l.map(x=>x.className)),['done','done','current','']);
   assert.equal(await f.page.locator('#vmMoveConsolidate').count(),0);}
  assert(await f.page.locator('#vmStop').isVisible(),'a copy can be stopped');
  assert.deepEqual(vmwareCalls(f,'move').map(c=>c.body),[{vmId:'vm-app01',action:'copy',copyFolder:'E:\\Copies\\APP01',vmFolder:'',quiesce:true,keepMac:true,start:true,cluster:false,disconnectSource:true,keepSourceName:false,newIdentity:false,fixUp:true,confirm:'APP01'}]);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',move:{vm:'APP01',cutover:false,round:{disks:[{label:'Hard disk 1',mode:'seed',bytesWritten:21474836480,verified:false}]},disks:['E:\\Copies\\APP01\\APP01-disk0.vhdx']},moveSerial:1});
  await f.page.waitForFunction(()=>document.querySelector('#vmMove')&&document.querySelector('#vmMove').textContent.includes('first copy of the used areas'));
  assert.equal(await f.page.locator('#vmMoveCopy').textContent(),'Copy changes\u2026');
  // A disk that runs on a delta vSphere lists no snapshot for: the result says so and offers Consolidate disks.
  {const now=new Date().toISOString();f.state.vmware.canPrepare=true;f.state.vmware.transfers=[];
   f.state.vmware.moveStatus={vmId:'vm-app01',vm:'APP01',action:'copy',stages:['connect','snapshot','copy','cleanup'],stage:'connect',state:'failed',result:'Hard disk 1 still has a snapshot chain: the VM runs on [ds1] APP01/APP01-000001.vmdk on top of [ds1] APP01/APP01.vmdk. Consolidate the disks with Prepare source (Delete snapshots and consolidate), or Snapshots > Consolidate in vSphere, then copy again.',started:now,updated:now,finished:now};
   await f.page.locator('#vmMoveConsolidate').waitFor();assert((await f.page.locator('#vmMoveProgress').textContent()).includes('Failed'));
   assert.equal(await f.page.locator('#vmMoveProgress .vm-move-steps li.failed').textContent(),'Connect to the source');
   await f.page.locator('#vmMoveConsolidate').click();const text=await f.page.locator('#migrateDialogText').textContent();
   assert(text.includes('consolidate disks vSphere flags as needing it')&&text.includes('Server Inventory and Migration Manager consolidation'),text);await f.page.locator('#migrateDialogCancel').click();
   f.state.vmware.moveStatus=null;await f.page.waitForFunction(()=>document.querySelector('#vmMoveProgress').classList.contains('hidden'));}
  await f.page.locator('#vmMoveCutover').click();assert((await f.page.locator('#migrateDialogAlert').textContent()).includes('shut down through VMware Tools'));
  const cutList=await f.page.locator('#migrateDialogText').textContent();
  assert(cutList.includes('and start it')&&cutList.includes('set the old VM\'s network adapters to not connect')&&cutList.includes('put the IP settings back'),cutList);
  await f.page.locator('#migrateConfirmInput').fill('app01');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.equal(vmwareCalls(f,'move').at(-1).body.action,'cutover');assert.equal(vmwareCalls(f,'move').at(-1).body.start,true);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',message:'APP01 was created on Hyper-V and started.',move:{vm:'APP01',cutover:true,shutDown:true,round:{disks:[{label:'Hard disk 1',mode:'changed',bytesWritten:83886080,verified:true}]},hyperV:{generation:2},hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a'},moveSerial:2});
  await f.page.waitForFunction(()=>document.querySelector('#vmMove').textContent.includes('Created on Hyper-V as APP01 (generation 2)'));
  assert((await f.page.locator('#vmMove').textContent()).includes('changed blocks only, 80.0 MB written, verified'));
  assert.equal(vmwareCalls(f,'move').at(-1).body.fixUp,true);
  // The fix-up's live status and result, with the manual fallback.
  f.state.vmware.fixups=[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'',via:'PowerShell Direct on this host',state:'waiting',message:'Waiting for Windows in APP01 to start.',started:'2026-11-26T06:00:00Z'}];
  await f.page.waitForFunction(()=>{const x=document.querySelector('[data-vm-fixup="APP01"]');return x&&x.textContent.includes('Waiting for Windows to start');});
  // While it waits it says for how long, when it gives up and what the VM last answered, with what that means.
  f.state.vmware.fixups=[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'',via:'PowerShell Direct on this host',state:'waiting',message:'Waiting for Windows in APP01 to start.',started:new Date(Date.now()-360000).toISOString(),waitUntil:new Date(Date.now()+540000).toISOString(),lastTry:'The credential is invalid.',lastTryAt:new Date().toISOString()}];
  await f.page.waitForFunction(()=>{const x=document.querySelector('[data-vm-fixup="APP01"]');return x&&x.textContent.includes('gives up at');});
  {const t=await f.page.locator('[data-vm-fixup="APP01"]').textContent();assert(/Waiting 6 min so far/.test(t),t);assert(t.includes('Last answer from the VM')&&t.includes('The credential is invalid.')&&t.includes('domain administrator'),t);}
  // Check now asks again at once (waitkick.go); once Windows is up the offline fix-up says it waits for the report, not for Windows.
  await f.page.locator('[data-check-now="fixup:APP01"]').first().click();
  await f.page.waitForFunction(()=>document.body.textContent.includes('Asking APP01 now.'));assert.deepEqual(vmwareCalls(f,'checknow').at(-1).body,{kind:'fixup',name:'APP01'});
  f.state.vmware.fixups=[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'',via:'Offline from the Hyper-V host',state:'waiting',message:'APP01 is starting; the fix-up runs before anyone signs in and reports back here.',started:new Date(Date.now()-300000).toISOString(),waitUntil:new Date(Date.now()+1500000).toISOString(),lastTry:'Windows has been running for 165 s; no report yet',lastTryAt:new Date().toISOString()}];
  await f.page.waitForFunction(()=>{const x=document.querySelector('[data-vm-fixup="APP01"]');return x&&x.textContent.includes('Windows is up; waiting for the fix-up to report')&&x.textContent.includes('Guest-Migration.log');});
  f.state.vmware.fixups=[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'',via:'PowerShell Direct on this host',state:'failed',message:'APP01 was not fully fixed up: No new adapter could be matched to Network adapter 1 (00-50-56-AA-BB-01). Choose it in Prepare and fix up. Use Prepare and fix up for this VM.',started:'2026-11-26T06:00:00Z',finished:'2026-11-26T06:04:00Z',
    steps:[{step:'Hidden adapters',status:'done',message:'Removed 1 hidden VMware adapter(s): vmxnet3 Ethernet Adapter.'},{step:'IP settings',status:'failed',message:'No new adapter could be matched to Network adapter 1 (00-50-56-AA-BB-01). Choose it in Prepare and fix up.'},{step:'VMware Tools',status:'done',message:'Removed VMware Tools.'}]}];
  await f.page.waitForFunction(()=>{const x=document.querySelector('[data-vm-fixup="APP01"]');return x&&x.textContent.includes('Not fixed up');});
  const fix=await f.page.locator('[data-vm-fixup="APP01"]').textContent();assert(fix.includes('IP settings: No new adapter could be matched'),fix);
  // After the cutover: one headline, one checklist, the rest under Details.
  assert.equal(await f.page.locator('#vmMove [data-ac-step="fixup"]').getAttribute('data-ac-state'),'fail');
  assert((await f.page.locator('#vmMove [data-ac-head]').textContent()).includes('One step needs you'));
  assert((await f.page.locator('#vmMove [data-ac="APP01"]').textContent()).includes('Open Prepare and fix up'));
  if(!await f.page.locator('#vmMove details.ac-details').evaluate(d=>d.open)){await f.page.locator('#vmMove details.ac-details > summary').click();}
  // The steps fold away, closed by default, and say how many need a look.
  {const fold=f.page.locator('[data-vm-fixup="APP01"] details.vm-fixup-steps');assert.equal(await fold.evaluate(d=>d.open),false,'the steps start folded');
   assert.equal(await fold.locator('summary').textContent(),'3 steps · 1 to check');await fold.locator('summary').click();assert(await f.page.locator('[data-vm-fixup="APP01"] li.danger').isVisible());}
  await f.page.locator('[data-vm-fixup-run="APP01"]').click();
  assert.deepEqual(vmwareCalls(f,'guest-auto/run').map(c=>c.body),[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:''}]);
  f.state.vmware.fixups=[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'',via:'PowerShell Direct on this host',state:'done',message:'APP01 is fixed up: IP settings, adapters, disks, VMware Tools and activation are done.',started:'2026-11-26T06:00:00Z',finished:'2026-11-26T06:09:00Z',
    steps:[{step:'IP settings',status:'done',message:'Put back 192.0.2.10/24 with the recorded gateway and DNS servers. The gateway 192.0.2.1 answers.'},{step:'Activation',status:'skipped',message:'Windows is activated (KMS).'}]}];
  await f.page.waitForFunction(()=>{const x=document.querySelector('[data-vm-fixup="APP01"]');return x&&x.textContent.includes('Fixed up')&&x.textContent.includes('192.0.2.10/24');});
  // Activation that has not happened yet is a note: the VM is fixed up and
  // nothing asks for a hand.
  f.state.vmware.fixups[0].message='APP01 is fixed up: IP settings, adapters, disks and VMware Tools are done. Windows is not activated yet; see Activation.';
  f.state.vmware.fixups[0].steps[1]={step:'Activation',status:'note',message:'Windows could not activate. Windows keeps trying to activate by itself, and this application checks again after the VM restarts. The VM works meanwhile.'};
  await f.page.waitForFunction(()=>{const x=document.querySelector('[data-vm-fixup="APP01"] summary');return x&&x.textContent==='2 steps · 1 note';});
  assert.equal(await f.page.locator('[data-vm-fixup="APP01"] [data-vm-fixup-run]').count(),0,'a note asks for nothing');
  assert((await f.page.locator('[data-vm-fixup="APP01"] .vm-fixup-head').textContent()).startsWith('Fixed up '));
  // The VM's own log opens from its Log button, with Copy all, Save as and Open log folder.
  await f.page.locator('#vmMove [data-vm-log="APP01"]').first().click();
  await f.page.waitForFunction(()=>document.querySelector('#vmLogDialog').open&&document.querySelector('#vmLogText').textContent.includes('Creating the Hyper-V VM APP01'));
  assert.equal(await f.page.locator('#vmLogTitle').textContent(),'Log: APP01');
  assert((await f.page.locator('#vmLogPath').textContent()).includes('APP01.log'));
  {const acts=f.page.locator('#vmLogActions');assert.equal(await acts.evaluate(d=>d.open),false,'recent actions are folded');
   await f.page.waitForFunction(()=>document.querySelector('#vmLogActionsSummary').textContent==='Recent actions (2, 1 failed)');
   await acts.locator('summary').click();const rows=await f.page.locator('#vmLogActionsRows tr').allTextContents();
   assert(rows[0].includes('Cutover (Wave 1)')&&rows[0].includes('Migration plan')&&rows[0].includes('Failed')&&rows[0].includes('did not shut down'),rows[0]);
   assert(rows[1].includes('Cut over now')&&rows[1].includes('CONTOSO\\admin')&&rows[1].includes('Started'),rows[1]);}
  await f.page.locator('#vmLogSave').click();await f.page.waitForFunction(()=>document.querySelector('#vmLogStatus').textContent.includes('Saved to'));
  assert.deepEqual(f.vmLogSaves.at(-1),{vm:'APP01'});
  {const before=f.opens.length;await f.page.locator('#vmLogFolder').click();await f.page.waitForFunction(n=>true,before);await f.page.waitForTimeout(150);assert.equal(f.opens.at(-1),'vmlogfolder');}
  await f.page.locator('#vmLogClose').click();assert.equal(await f.page.locator('#vmLogDialog').evaluate(d=>d.open),false);
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmMove').evaluate(e=>e.scrollIntoView({block:'center'}));await f.page.screenshot({path:shots+'/vmware-move-1440x1000.png'});
  await f.page.locator('#vmTargetSelect').selectOption('scale');await f.page.waitForFunction(()=>!document.querySelector('#vmMove'));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Move VMs from one console: connect to a remote Hyper-V cluster, pick a node and Cluster Shared Volume, copy over its admin share or a receiver, cut over with high availability, and label the supported systems',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  Object.assign(f.state.vmware,{canPrepare:true,hyperVHere:false,inventorySerial:2});
  await goTool(f,'movevms');await openVm(f,'vm-app01');await f.page.locator('#vmHvrConnect').waitFor();
  assert.equal(await f.page.locator('[data-vm-hvwhere="remote"]').getAttribute('aria-pressed'),'true','off a Hyper-V host the remote host is the default');
  const works=await f.page.locator('#vmHvrWorks').textContent();
  assert(works.includes('ESXi 6.5, 6.7, 7.0 or 8.0')&&works.includes('Windows Server 2012 R2, 2016, 2019, 2022 or 2025')&&works.includes('failover cluster with Cluster Shared Volumes')&&works.includes('free ESXi'),works);
  assert((await f.page.locator('#vmMove .vm-runs-on').textContent()).includes('Runs on this computer, your admin computer'));
  await f.page.locator('[data-hvr="host"]').fill('hvclu01.example.com');await f.page.locator('#vmHvrSignInOther').check();await f.page.locator('[data-hvr="user"]').fill('EXAMPLE\\admin');await f.page.locator('[data-hvr="password"]').fill('Synthetic-Pass-1');
  await f.page.locator('#vmHvrConnect').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'hvremote/connect').map(c=>c.body),[{host:'hvclu01.example.com',user:'EXAMPLE\\admin',password:'Synthetic-Pass-1'}]);
  const info={host:'hvclu01.example.com',computer:'HV01',caption:'Microsoft Windows Server 2022 Datacenter',build:20348,systemDrive:'C:',hyperV:true,hyperVModule:true,clusterModule:true,cluster:'HVCLU01',vhdPath:'C:\\ClusterStorage\\Volume1\\Hyper-V',vmPath:'C:\\ClusterStorage\\Volume1\\Hyper-V',
   nodes:[{name:'HV01',state:'Up'},{name:'HV02',state:'Up'},{name:'HV03',state:'Paused'}],volumes:[{path:'C:\\',label:'',freeBytes:42949672960,totalBytes:137438953472,csv:false},{path:'C:\\ClusterStorage\\Volume1',label:'CSV1',freeBytes:536870912000,totalBytes:2199023255552,csv:true},{path:'C:\\ClusterStorage\\Volume2',label:'CSV2',freeBytes:1073741824,totalBytes:107374182400,csv:true}],
   switches:[{name:'LAN',type:'External'}],vms:['OTHER01'],warnings:[],supported:true,support:'Windows Server 2022 Datacenter is supported; failover cluster HVCLU01 can make the VM highly available.'};
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',hvRemote:{connected:true,host:'hvclu01.example.com',user:'EXAMPLE\\admin',info,receiver:'',message:'Connected to HV01.',failed:false,serial:1}});
  await f.page.waitForFunction(()=>!!document.querySelector('#vmHvrCopy'));
  assert.equal(await f.page.locator('[data-hvr="password"]').count(),0,'the password field is gone once connected');
  assert((await f.page.locator('#vmHvrFacts').textContent()).includes('Connected to HV01 in failover cluster HVCLU01 as EXAMPLE\\admin'));
  assert(await f.page.locator('#vmHvrNode option[value="HV03"]').evaluate(o=>o.disabled),'a paused node cannot be chosen');
  await f.page.locator('#vmHvrNode').selectOption('HV02');
  await f.page.locator('[data-hvr-storage]').nth(2).click();
  assert((await f.page.locator('#vmHvrSpace').textContent()).includes('Not enough'));assert(await f.page.locator('#vmHvrCopy').isDisabled(),'a volume that is too small refuses the copy');
  await f.page.locator('[data-hvr-storage]').nth(1).click();
  assert.equal(await f.page.locator('[data-hvr="folder"]').inputValue(),'C:\\ClusterStorage\\Volume1\\VMs\\APP01');assert.equal(await f.page.locator('[data-hvr="vmFolder"]').inputValue(),'C:\\ClusterStorage\\Volume1\\VMs');
  assert(await f.page.locator('input[data-hvr-opt="cluster"]').isChecked(),'a CSV ticks high availability');assert(!await f.page.locator('#vmHvrCopy').isDisabled());
  assert((await f.page.locator('#vmHvrBrowseNote').textContent()).includes('cannot browse the node'));
  await f.page.locator('[data-hvr="folder"] + .path-pick-button').click();await f.page.waitForFunction(()=>document.querySelector('[data-hvr="folder"]').value==='C:\\ClusterStorage\\Volume1\\Picked');
  const hvrPick=f.pickCalls[f.pickCalls.length-1];assert.deepEqual({kind:hvrPick.kind,host:hvrPick.host,current:hvrPick.current},{kind:'remote',host:'HV02',current:'C:\\ClusterStorage\\Volume1\\VMs\\APP01'},'Browse host opens the chosen node');
  await f.page.locator('[data-hvr-storage]').nth(1).click();
  await f.page.locator('#vmHvrCopy').click();const copyText=await f.page.locator('#migrateDialogText').textContent();assert(copyText.includes('C:\\ClusterStorage\\Volume1\\VMs\\APP01 on HV02'),copyText);
  await f.page.locator('#migrateConfirmInput').fill('APP01');await f.page.locator('#migrateConfirmInput').press('Enter');
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');assert(await f.page.locator('#vmStop').isVisible(),'a remote copy can be stopped');
  const sent=vmwareCalls(f,'hvremote/move').at(-1).body;
  assert.deepEqual(sent,{vmId:'vm-app01',action:'copy',node:'HV02',copyFolder:'C:\\ClusterStorage\\Volume1\\VMs\\APP01',vmFolder:'C:\\ClusterStorage\\Volume1\\VMs',path:'share',address:'',thumbprint:'',code:'',quiesce:true,keepMac:true,start:true,cluster:true,disconnectSource:true,keepSourceName:false,newIdentity:false,fixUp:true,confirm:'APP01'});
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',move:{vm:'APP01',cutover:false,round:{disks:[{label:'Hard disk 1',mode:'seed',bytesWritten:21474836480,verified:false}]},disks:['C:\\ClusterStorage\\Volume1\\VMs\\APP01\\APP01-disk0.vhdx']},moveSerial:1});
  await f.page.waitForFunction(()=>document.querySelector('#vmHvrCopy')&&document.querySelector('#vmHvrCopy').textContent==='Copy changes\u2026');
  // A receiver on the node: its pairing code is sent once and cleared.
  await f.page.locator('input[data-hvr-path="receiver"]').check();await f.page.locator('[data-hvr="address"]').waitFor();
  await f.page.locator('[data-hvr="address"]').fill('hv02.example.com:44380');await f.page.locator('[data-hvr="code"]').fill('K7QMZ-2RT4X-9WBNP-H3VDA');await f.page.locator('[data-hvr="thumbprint"]').fill('3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e');
  await f.page.locator('#vmHvrCutover').click();const cutText=await f.page.locator('#migrateDialogText').textContent();
  assert(cutText.includes('read the Hyper-V host again')&&cutText.includes('make it highly available in HVCLU01'),cutText);
  await f.page.locator('#migrateConfirmInput').fill('app01');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  const cut=vmwareCalls(f,'hvremote/move').at(-1).body;assert.equal(cut.action,'cutover');assert.equal(cut.path,'receiver');assert.equal(cut.code,'K7QMZ-2RT4X-9WBNP-H3VDA');assert.equal(cut.cluster,true);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',move:{vm:'APP01',cutover:true,shutDown:true,round:{disks:[{label:'Hard disk 1',mode:'changed',bytesWritten:83886080,verified:true}]},hyperV:{generation:2,clusterResult:'CLUSTER-ROLE-ADDED'},hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a'},moveSerial:2});
  await f.page.waitForFunction(()=>document.querySelector('#vmMove').textContent.includes('Made highly available in the failover cluster.'));
  assert.equal(await f.page.locator('[data-hvr="code"]').inputValue(),'','the pairing code is cleared after use');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmMove').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-move-remote-1440x1000.png'});
  await goTool(f,'movevms');await openVm(f,'vm-app01');await f.page.locator('#vmHvrForget').click();
  await f.page.waitForFunction(()=>!!document.querySelector('#vmHvrConnect'));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migration UX: compact tool list with About this tool, empty screens that start New migration, a sortable VM table with step summaries, and Migrate from Discovery',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  await f.page.keyboard.press('Alt+1');await readmeShot(f,'hero.png');
  await goTool(f,'plans');
  // The list shows each tool's name and one line; Works with and its tags are folded into the tool's About this tool.
  assert(!await f.page.locator('[data-tool="plans"] .tool-works').isVisible(),'Works with is not on the card');assert(!await f.page.locator('[data-tool="replicate"] .tool-runs').isVisible(),'only the selected card says where it runs');assert(await f.page.locator('[data-tool="plans"] .tool-runs').isVisible());
  assert(!await f.page.locator('#toolWorks-tabPlans').isVisible(),'About this tool starts folded');await aboutOpen(f);assert(await f.page.locator('#toolWorks-tabPlans').isVisible());
  const about=await f.page.locator('#toolWorks-tabPlans').textContent();assert(about.includes('Works with')&&about.includes('Pick this when')&&about.includes('Runs on the Hyper-V host'),about);
  assert.equal(await f.page.locator('.hero').count(),0,'no banner above the tabs on any screen');
  for(const size of [{width:1440,height:1000},{width:1008,height:690},{width:784,height:522}]){await f.page.setViewportSize(size);await f.page.keyboard.press('Alt+3');
   const bar=f.page.locator('.status-bar');assert(await bar.isVisible(),'the status bar shows at '+size.width);assert((await bar.textContent()).includes('Interface v'),'with the version');
   const box=await bar.boundingBox();assert(box.y+box.height<=size.height&&box.height<=30,'a slim bar at the bottom: '+JSON.stringify(box));}
  assert.equal(await f.page.locator('.topbar').count(),0,'no header bar');assert(!(await f.page.locator('body').textContent()).includes('Portable EXE'));
  assert((await f.page.locator('#statusConnection').getAttribute('title')).includes('connected to the application'));assert(await f.page.locator('#helpMenuButton').isVisible(),'Help sits beside the tabs');
  await f.page.setViewportSize({width:1440,height:1000});
  // Empty screens offer New migration.
  await goTool(f,'plans');await f.page.locator('#mpEmptyWizard').click();assert.equal(await f.page.locator('[data-tool="wizard"]').getAttribute('aria-pressed'),'true');assert.equal(await f.page.locator('[data-nw-source="vms"]').getAttribute('aria-pressed'),'true','it opens with VMs chosen');
  await goTool(f,'replicate');await f.page.waitForSelector('#rpEmptyWizard');assert(await f.page.locator('#rpSummary').isHidden(),'no row of zero tiles');
  await f.page.locator('#rpEmptyWizard').click();assert.equal(await f.page.locator('[data-nw-source="servers"]').getAttribute('aria-pressed'),'true','Replicate servers starts New migration with servers chosen');
  // The VM table sorts, ticks every VM shown and folds the VMs that cannot move.
  await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  const order=()=>f.page.locator('#nwVmList table').first().locator('tbody strong').allTextContents();
  assert.deepEqual(await order(),['APP01','SQL01','WEB02']);await f.page.locator('[data-nw-sort="ready"]').first().click();{const o=await order();assert.deepEqual(o,['APP01','WEB02','SQL01'],'Readiness sorts ready first: '+o);}
  await f.page.locator('[data-nw-sort="ready"]').first().click();assert.equal(await f.page.locator('#nwVmList table').first().locator('th[aria-sort="descending"]').count(),1);
  assert(!await f.page.locator('[data-nw-pick="vm-legacy03"]').isVisible(),'a VM that cannot move is folded away');await f.page.locator('.nw-vm-off summary').click();assert(await f.page.locator('[data-nw-pick="vm-legacy03"]').isVisible());
  // A redraw from the live refresh keeps it open (owner, 2026-11-27: it folded by itself after a few seconds).
  await f.page.evaluate(()=>{window.__nwBefore=document.querySelector('#nwVmOff');});f.state.vmware.canPrepare=!f.state.vmware.canPrepare;
  await f.page.waitForFunction(()=>document.querySelector('#nwVmOff')!==window.__nwBefore,null,{timeout:10000});assert(await f.page.locator('#nwVmOff').evaluate(d=>d.open),'Show why stays open through a redraw');
  assert((await f.page.locator('[data-nw-pick="vm-sql01"]').locator('xpath=ancestor::tr').textContent()).includes('1 snapshot'),'a Review first VM says why');
  await f.page.locator('#nwPickShown').check();assert((await f.page.locator('[data-nw="count"]').textContent()).startsWith('3 VMs ticked'));await readmeShot(f,'new-migration.png');
  await f.page.locator('#nwNext').click();const done=await f.page.locator('#nwStepper .wz-stepper-item.done').first().textContent();assert(done.includes('3 VMs'),'the step bar sums up a finished step: '+done);
  await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('[data-nw-step="0"]').click();assert.equal(await f.page.locator('#nwStepper .wz-stepper-item.current').textContent(),'1What','a finished step can be opened again');
  // Discovery starts a migration with the VMs it shows.
  await goTool(f,'environment');await f.page.locator('#vmNwScopeButton').waitFor();assert.equal(await f.page.locator('#vmNwScopeButton').textContent(),'Migrate 3 VMs…','the blocked VM is not counted');
  await f.page.locator('#vmNwScopeButton').click();assert.equal(await f.page.locator('[data-tool="wizard"]').getAttribute('aria-pressed'),'true');assert((await f.page.locator('[data-nw="count"]').textContent()).startsWith('3 VMs ticked'));
  // Move VMs points a Hyper-V move to New migration first.
  await goTool(f,'movevms');await openVm(f,'vm-app01');await f.page.locator('#vmMovePlanButton').click();assert.equal(await f.page.locator('[data-tool="wizard"]').getAttribute('aria-pressed'),'true');assert((await f.page.locator('[data-nw="count"]').textContent()).startsWith('1 VM ticked'));
  await goTool(f,'environment');await openVm(f,'vm-web02');await f.page.locator('#vmNwVmButton').click();assert((await f.page.locator('[data-nw="count"]').textContent()).startsWith('1 VM ticked'));assert(await f.page.locator('[data-nw-pick="vm-web02"]').isChecked());
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migration UX: a status track with the next step, plain-language errors with a fix button, and an activity strip on every screen',async()=>{const f=await fixture(browser);try{
  const row=(o)=>Object.assign({percent:-1,lagSeconds:-1,wave:0,actions:[],detail:'',reason:''},o);
  f.servers.rows=[
   row({key:'plan:p1|vm-a',kind:'plan',method:'Migration plan',name:'APP01',plan:'p1',vm:'vm-a',state:'insync',stateText:'In sync',lagSeconds:300,actions:['sync','test','cutover']}),
   row({key:'plan:p1|vm-b',kind:'plan',method:'Migration plan',name:'WEB01',plan:'p1',vm:'vm-b',state:'seeding',stateText:'Initial copy',percent:30,actions:['sync']}),
   row({key:'job:a1|j1',kind:'job',method:'Agent replication',name:'SQL01',agent:'a1',job:'j1',state:'failed',stateText:'Failed',reason:'The last round failed: The receiver did not answer (timeout).',actions:['sync']})];
  f.servers.summary={total:3,states:{insync:1,seeding:1,failed:1},scheduled:0,methods:{}};
  await f.page.waitForSelector('#activityStrip:not(.hidden)',{timeout:15000});
  const strip=await f.page.locator('#activityStrip').textContent();assert(strip.includes('1 server needs attention')&&strip.includes('1 copying')&&strip.includes('1 in sync'),strip);
  await f.page.locator('#activityStrip [data-act-filter="failed"]').click();
  assert.equal(await f.page.locator('[data-tool="servers"]').getAttribute('aria-pressed'),'true','the strip opens All jobs and servers');
  await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===1);
  assert(await f.page.locator('#activityStrip').isHidden(),'the strip is not shown over the list it summarises');
  assert((await f.page.locator('#asPane .err-help').textContent()).length>10,'a failure is explained in plain words');
  // A plan VM shows where it is on the way and what comes next; a known error gets its fix.
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:0,failed:1},vms:[
   {id:'vm-a',name:'APP01',wave:1,state:'ready',seeded:true,failures:0,testedAt:'0001-01-01T00:00:00Z'},
   {id:'vm-b',name:'WEB01',wave:1,state:'failed',seeded:false,failures:2,error:'[DS1] WEB01/WEB01-flat.vmdk: the server answered 500 Internal Server Error'},
   {id:'vm-c',name:'FILE01',wave:2,state:'ready',seeded:true,failures:0,lastSync:new Date().toISOString(),testedAt:new Date(Date.now()-3600000).toISOString()}]}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane .vm-track');
  const track=await (await mpPick(f,'APP01')).locator('.vm-track').textContent();assert(track.includes('Copy')&&track.includes('Cut over'),track);
  assert((await f.page.locator('#mpRows tr').filter({hasText:'APP01'}).textContent()).includes('Next: test it'),'the next step is named');
  await readmeShot(f,'migration-plans.png');
  // Go/no-go per wave: wave 1 is not ready (a failed first copy), wave 2 is.
  const w1=f.page.locator('[data-mp-go="1"]'),w2=f.page.locator('[data-mp-go="2"]');
  assert.equal(await w1.locator('.mp-chip').textContent(),'Not yet');assert((await w1.textContent()).includes('WEB01 failed')||(await w1.textContent()).includes('1 VM failed'),await w1.textContent());
  assert((await w1.textContent()).includes('not tested yet: APP01'),'an untested VM is named');
  // Go's zero time is not a test: the track agrees with the wave check (3.3.0-test.3 showed Tested done beside "not tested yet").
  assert(!(await f.page.locator('#mpPane .vm-track .done').allTextContents()).some(t=>t.includes('Tested')),'an untested VM is not shown as tested');
  assert(!await w1.isVisible(),'the wave checks open from the pinned bar, not in the list');assert.equal(await f.page.locator('#mpGoPills [data-mp-gopill="1"] .mp-chip').textContent(),'Not yet');
  await f.page.locator('#mpGoPills [data-mp-gopill="1"]').click();assert(await w1.locator('[data-mp-marktested]').isVisible());
  await w1.locator('[data-mp-marktested]').click();for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='markTested');i++){await f.page.waitForTimeout(100);}
  assert.deepEqual(f.planCalls.find(c=>c.body.action==='markTested').body.vmIds,['vm-a','vm-b'],'a test run another way can be recorded for the wave');assert(await w1.locator('[data-mp-gowave]').isDisabled());
  assert.equal(await w2.locator('.mp-chip').textContent(),'Go',await w2.textContent());
  await w2.locator('[data-mp-gowave]').click();assert(!await f.page.locator('#mpGoDialog').isVisible(),'Cut over wave closes the checks');assert.equal(await f.page.locator('#mpSelCount').textContent(),'1 VM(s) selected.');assert(await f.page.locator('[data-mp-row="vm-c"]').isChecked(),'the wave is selected for the cutover');
  assert(await f.page.locator('#mpCutForm').isVisible(),'Cut over wave opens the cutover window');await mpCutForm(f,false);
  const help=(await mpPick(f,'WEB01')).locator('.err-help');assert((await help.textContent()).includes('ESXi'),await help.textContent());
  await help.locator('[data-err-fix]').click();for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='sync');i++){await f.page.waitForTimeout(100);}
  const sync=f.planCalls.filter(c=>c.body.action==='sync').at(-1);assert(sync&&sync.body.vmIds[0]==='vm-b','the fix copies that VM again');
  // Help from an error opens its feature tour chapter beside the window.
  const tour=help.locator('[data-err-tour]');assert.equal(await tour.textContent(),'Help: Migration plans');await tour.click();for(let i=0;i<50&&!f.opens.includes('tour:plans');i++){await f.page.waitForTimeout(100);}assert(f.opens.includes('tour:plans'),f.opens.join(','));
  // A SQL and DC check that could not reach its server is one line per server, with the remote error under Details.
  const raw='Connecting to remote server sql01.example.com failed with the following error message : The client cannot connect to the destination specified in the request. Verify that the service on the destination is running and is accepting requests.\nFor more information, see the about_Remote_Troubleshooting Help topic.';
  await vmwareConnected(f);const sqlVm=f.vm.inventory.vms.find(v=>v.id==='vm-sql01');
  sqlVm.readiness.forEach(r=>r.findings.push({severity:'warning',code:'preflight-failed',message:'SQL and DC checks: couldn\'t reach sql01.example.com over WinRM (TCP 5985). (2026-11-27 06:33)',action:'Check the computer name.',detail:raw}));
  f.state.vmware.inventorySerial++;await f.page.waitForTimeout(1500);
  f.plans.plans[0].vms.push({id:'vm-sql01',name:'SQL01',wave:3,state:'ready',seeded:true,failures:0,lastSync:new Date().toISOString(),testedAt:new Date().toISOString()});
  await goTool(f,'plans');const w3=f.page.locator('[data-mp-go="3"]');await f.page.locator('#mpGoPills [data-mp-gopill="3"]').click();await w3.waitFor();
  const item=w3.locator('.mp-go-items li');assert.equal(await item.count(),1);
  assert.equal(await item.evaluate(li=>li.firstChild.textContent),'SQL01: SQL and DC checks: couldn\'t reach sql01.example.com over WinRM (TCP 5985). (2026-11-27 06:33)');
  assert(!await item.locator('pre').isVisible(),'the raw error is folded');await item.locator('summary').click();assert.equal(await item.locator('pre').textContent(),raw,'Details shows the full error');
  // Details stays open through the plan's refreshes (3.3.1: it opened and closed again a second later).
  await f.page.waitForTimeout(4500);assert(await item.locator('details').evaluate(d=>d.open),'Details stays open after the plan refreshes');assert(await item.locator('pre').isVisible());
  assert.equal(await w3.locator('.mp-chip').textContent(),'Check first');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migration UX: saved defaults per customer fill New migration and Migration plans, without any password, and a rolling conversion runs stage by stage',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  f.profiles.push({name:'Contoso',copyRoot:'E:\\Contoso\\Copies',vmFolder:'E:\\Contoso\\VMs',testSwitch:'',syncMinutes:30,concurrency:3,throttle:{businessMbps:200,limitMbps:0,businessStart:8,businessEnd:18},options:{keepMac:true,startVms:true,cluster:false,quiesce:false,ejectMedia:true,disconnectSource:true,fixUp:false},networkMap:[]});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  await f.page.locator('#nwPickShown').check();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();
  await f.page.waitForSelector('#nwProfilePick option[value="Contoso"]',{state:'attached'});
  assert(await f.page.locator('#nwProfileUse').isDisabled(),'nothing to use until a customer is chosen');
  await f.page.locator('#nwProfilePick').selectOption('Contoso');assert((await f.page.locator('#nwProfileNote').textContent()).includes('sync every 30'),await f.page.locator('#nwProfileNote').textContent());
  await f.page.locator('#nwProfileUse').click();assert.equal(await f.page.locator('#nwCopyRoot').inputValue(),'E:\\Contoso\\Copies');assert.equal(await f.page.locator('#nwVMFolder').inputValue(),'E:\\Contoso\\VMs');
  assert((await f.page.locator('#nwProfileStatus').textContent()).startsWith('Filled in from Contoso'));
  await f.page.locator('#nwProfileName').fill('Fabrikam');await f.page.locator('#nwProfileSave').click();await f.page.waitForFunction(()=>document.querySelector('#nwProfileStatus').textContent.startsWith('Saved as Fabrikam'));
  const saved=f.profileCalls.filter(c=>c.body.action==='save').at(-1).body.profile;assert.equal(saved.copyRoot,'E:\\Contoso\\Copies');assert.equal(saved.syncMinutes,30);assert(!JSON.stringify(saved).toLowerCase().includes('password'),'no password is saved');
  // Rolling conversion inside New migration: the stages come from the plan, one ESXi host at a time.
  for(const sel of await f.page.locator('[data-nw-switch]').all()){await sel.selectOption('Isolated');}
  await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();
  await f.page.locator('input[data-nw-wavemode="rolling"]').check();await f.page.waitForFunction(()=>document.querySelectorAll('[data-nw-stage]').length===3);
  const plan=vmwareCalls(f,'plan').at(-1).body;assert.equal(plan.plan.scenario,'rolling');assert.equal(plan.suggestStages,true);
  const st=await f.page.locator('[data-nw-stage="1"]').textContent();assert(st.includes('esx03.example.com')&&st.includes('Build Hyper-V hosts'),st);
  assert((await f.page.locator('[data-nw-stage="3"]').textContent()).includes('onto the Hyper-V nodes built so far'),'the last host moves its wave first');
  await f.page.locator('[data-nw-tool="hvbuild"]').click();assert.equal(await f.page.locator('[data-tool="hvbuild"]').getAttribute('aria-pressed'),'true');
  // Migration plans' new plan form fills from the same defaults.
  await goTool(f,'plans');await f.page.locator('#mpNewButton').click();await f.page.waitForSelector('#mpProfilePick option[value="Fabrikam"]',{state:'attached'});
  await f.page.locator('#mpProfilePick').selectOption('Contoso');await f.page.locator('#mpProfileUse').click();
  assert.equal(await f.page.locator('#mpSync').inputValue(),'30');assert.equal(await f.page.locator('#mpConcurrency').inputValue(),'3');assert.equal(await f.page.locator('#mpCopyRoot').inputValue(),'E:\\Contoso\\Copies');assert.equal(await f.page.locator('#mpBizMbps').inputValue(),'200');assert(!await f.page.locator('#mpFixUp').isChecked());
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: start without Discovery and open an older saved VMware plan',async()=>{const f=await fixture(browser);try{
  const hb=f.state.vmware.hvBuild;
  hb.savedPlans=[{file:'Prod',name:'Prod',nodes:2}];hb.serial++;
  await goTool(f,'hvbuild');const p=f.page;
  assert(await p.locator('#hbBlank').isVisible());assert(!await p.locator('#hbUseVmware').isChecked());
  await p.locator('#hbUseVmware').check();assert(await p.locator('#hbSourceArchive').isChecked(),'with nothing open, recorded hosts are the source');assert(!await p.locator('#hbSourceOpen').isDisabled(),'a vCenter or ESXi can be picked or signed in to right here');assert(await p.locator('#hbSuggest').isDisabled());
  await p.locator('#hbSourceOpen').check();await p.waitForSelector('#hbSource [data-src-connect]');assert(await p.locator('#hbSrcServer').isVisible(),'the sign-in is right there, not in Discovery');assert.equal(await p.locator('[data-src-kind]').count(),0,'Build Hyper-V hosts copies from VMware only');
  await p.locator('#hbSourceArchive').check();
  await p.locator('#hbUseVmware').uncheck();await p.locator('#hbBlank').click();
  assert.equal(await p.locator('[data-hb-node]').count(),1);assert(await p.locator('#hbName').isVisible());
  await p.locator('#hbGuideBack').click();
  await p.route('**/api/hvbuild/open',async route=>{
    assert.equal(route.request().postDataJSON().name,'Prod');
    hb.plan=JSON.parse(JSON.stringify(hvBuildFixture.plan));hb.serial++;
    await route.fulfill({json:{ok:true,plan:hb.plan}});
  });
  await p.locator('#hbOpen').click();await p.waitForFunction(()=>document.querySelector('#hbName').value==='Prod');
  assert(await p.locator('#hbName').isVisible());await p.locator('#hbGuideBack').click();
  assert(await p.locator('#hbUseVmware').isChecked(),'a saved import keeps its origin');assert(await p.locator('#hbModeCluster').getAttribute('aria-pressed')==='true');
  assert.equal(vmwareCalls(f,'hvbuild/apply').length,0);assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
 await check('Wizards share one step bar, choice cards and footer',async()=>{const f=await fixture(browser);try{
  // 2026-12-01, owner: "design language must be consistent throughout the app". A pane with a
  // Back button is a wizard: it must use the shared .wz-stepper, .wz-nav and .gd-choice parts
  // drawn by wzStepper, wzWhy and wzChoice, never a step bar or footer styled on its own.
  // New migration's step list (.gd-nav) is a checklist inside one of its steps, not a wizard.
  const audit=await f.page.evaluate(()=>[...document.querySelectorAll('.tool-pane,.tab-panel')].filter(p=>!p.querySelector('.tool-pane')).map(p=>{
    const backs=[...p.querySelectorAll('button')].filter(b=>b.textContent.trim()==='Back'&&!b.closest('.gd-nav'));
    return {id:p.id,backs:backs.length,inNav:backs.filter(b=>b.closest('.wz-nav')).length,steppers:p.querySelectorAll('ol.wz-stepper').length,navs:p.querySelectorAll('.wz-nav').length,
      own:[...p.querySelectorAll('[class]')].filter(e=>/(^|\s)[a-z]+-(stepper|guide-nav|guide-footer|guide-bar)(\s|$)/.test(e.className)&&!/(^|\s)wz-/.test(e.className)).map(e=>e.id||e.className)};
  }).filter(x=>x.backs||x.steppers||x.navs));
  assert.deepEqual(audit.map(x=>x.id).sort(),['tabHvBuild','tabVmware','tabWizard'],'the wizards found: '+JSON.stringify(audit));
  for(const w of audit){assert.equal(w.steppers,1,w.id+' has one shared step bar');assert.equal(w.navs,1,w.id+' has one shared footer');assert.equal(w.inNav,w.backs,w.id+' keeps Back in its footer');assert.deepEqual(w.own,[],w.id+' styles no step bar or footer of its own');}
  const look=async(tool,pane)=>{await goTool(f,tool);return f.page.evaluate(pane=>{const p=document.getElementById(pane),cs=(e,k)=>k.map(n=>getComputedStyle(e)[n]).join(' '),r=e=>e.getBoundingClientRect();
    const cur=p.querySelector('.wz-stepper-item.current .wz-stepper-button'),num=p.querySelector('.wz-stepper-item.current .wz-stepper-num'),nav=p.querySelector('.wz-nav'),
      prim=[...nav.querySelectorAll('.primary-button')].filter(b=>b.offsetParent)[0],card=p.querySelector('.gd-choices .gd-choice:not([aria-pressed=true])');
    return {step:cs(cur,['borderTopLeftRadius','fontSize','fontWeight','borderTopColor','backgroundColor','paddingLeft']),num:cs(num,['borderTopLeftRadius','width','height','backgroundColor','color']),
      nav:cs(nav,['borderTopWidth','borderTopColor','paddingTop']),primary:prim?cs(prim,['height','fontSize','borderTopLeftRadius']):'',primaryRight:prim?Math.round(r(nav).right-r(prim).right):-1,
      card:card?cs(card,['borderTopLeftRadius','paddingLeft','fontSize','borderTopColor']):'',cardTag:card?card.tagName:''};},pane);};
  const nw=await look('wizard','tabWizard'),hb=await look('hvbuild','tabHvBuild'),pf=await look('guest','tabVmware');
  for(const k of ['step','num','nav','primary','card','cardTag']){assert.equal(hb[k],nw[k],'Build Hyper-V hosts matches New migration: '+k);assert.equal(pf[k],nw[k],'Prepare and fix up matches New migration: '+k);}
  assert(nw.primaryRight<=2&&hb.primaryRight<=2&&pf.primaryRight<=2,'the primary button sits at the right of the footer: '+nw.primaryRight+', '+hb.primaryRight);
  await goTool(f,'hvbuild');
  assert(await f.page.locator('#hbGuideFooter #hbBlank').isVisible(),'Start host plan is the footer\'s primary button before a plan exists');
  assert(!await f.page.locator('#hbGuideNext').isVisible(),'no second primary button beside it');
  await layoutAt(f,'Build Hyper-V hosts guided start');
  assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: guided setup builds a Windows host and a new cluster without importing open VMware data',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'hvbuild');
  const p=f.page,next=p.locator('#hbGuideNext'),step=i=>p.locator('#hbGuideNav button').nth(i);
  assert(await p.locator('#hbModeNew').getAttribute('aria-pressed')==='true');assert(!await p.locator('#hbUseVmware').isChecked());
  assert(!await p.locator('#hbSourceCluster').count());assert(!await p.locator('#hbBuild').isVisible());
  await p.locator('#hbBlank').click();await next.click();assert((await p.locator('#hbSaveStatus').textContent()).includes('node 1'));
  await p.locator('[data-hb-node] input').first().fill('HV01.example.com');await next.click();
  assert(await p.locator('#hbAddSwitch').isVisible());assert(!await p.locator('#hbStorageKind').isVisible());
  await next.click();assert((await p.locator('#hbStorageKind option:checked').textContent()).includes('Local disk'));
  await next.click();assert(!await p.locator('#hbClusterName').count());await next.click();
  assert((await p.locator('#hbReview').textContent()).includes('Standalone Hyper-V host'));
  await p.locator('#hbSave').click();await p.waitForFunction(()=>document.querySelector('#hbSave').textContent==='Save plan');
  let plan=vmwareCalls(f,'hvbuild/save').at(-1).body.plan;
  assert(plan.noVmware);assert.equal(plan.nodes.length,1);assert(!plan.cluster.enabled);assert(!plan.nodes[0].esxi);
  await next.click();assert(!await p.locator('#hbLmTest').isVisible());assert(!await p.locator('#hbWorkloadHA').isVisible());
  await step(0).click();await p.locator('#hbModeCluster').click();await p.locator('#hbBlank').click();
  assert.equal(await p.locator('[data-hb-node]').count(),2);
  await p.locator('[data-hb-node] input').nth(0).fill('HV01.example.com');await p.locator('[data-hb-node] input').nth(1).fill('HV02.example.com');
  await next.click();await next.click();await p.locator('#hbStorageKind').selectOption('iscsi');assert(await p.locator('#hbPortals').isVisible());
  await p.locator('#hbPortals').fill('192.0.2.10:3260');await next.click();
  await p.locator('#hbClusterName').fill('HVCLU01');await p.locator('#hbClusterAddress').fill('192.0.2.90');await next.click();
  await p.waitForFunction(()=>(document.querySelector('#hbReview')?.textContent||'').includes('Create HVCLU01'),null,{timeout:10000});
  assert((await p.locator('#hbReview').textContent()).includes('Create HVCLU01'));assert((await p.locator('#hbReview').textContent()).includes('iSCSI SAN'));
  await p.locator('#hbGuideBack').click();assert.equal(await p.locator('#hbClusterName').inputValue(),'HVCLU01');
  await next.click();await p.locator('#hbSave').click();await p.waitForFunction(()=>document.querySelector('#hbSave').textContent==='Save plan');
  plan=vmwareCalls(f,'hvbuild/save').at(-1).body.plan;assert(plan.noVmware&&plan.cluster.enabled);assert.equal(plan.nodes.length,2);
  await next.click();assert(await p.locator('#hbWorkloadHA').isVisible());assert(await p.locator('#hbLmTest').isVisible());
  assert.equal(vmwareCalls(f,'hvbuild/suggest').length,0);assert.equal(vmwareCalls(f,'hvbuild/apply').length,0);
  await step(0).click();await p.locator('#hbModeNew').click();await p.locator('#hbUseVmware').check();
  assert(await p.locator('#hbSuggest').isDisabled());await p.locator('#hbSourceHost').selectOption({index:1});
  const host=await p.locator('#hbSourceHost').inputValue();await p.locator('#hbSuggest').click();
  await p.waitForFunction(()=>!document.querySelector('[data-hb-page="1"]').classList.contains('hb-guide-hidden'));
  assert.equal(vmwareCalls(f,'hvbuild/suggest').at(-1).body.host,host);assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: draft a plan from the VMware inventory, preview a step, and apply only after typing the plan name',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  const card=await f.page.locator('[data-tool="hvbuild"]').textContent();assert(card.includes('Runs on'),'the tool says where it runs');
  assert((await f.page.locator('#tabHvBuild').textContent()).includes('Pick this when'),'the tool says when to pick it');
  await f.page.locator('#hbSourceCluster').waitFor();assert(await f.page.locator('#hbSourceCluster option').count()>1,'the VMware clusters are offered');
  await f.page.locator('#hbSuggest').click();
  await f.page.waitForFunction(n=>document.querySelectorAll('#hbSteps li[data-hb-step]').length===n,hvBuildStepCount);
  assert.equal(vmwareCalls(f,'hvbuild/suggest').length,1);assert.equal(vmwareCalls(f,'hvbuild/save').length,1,'a drafted plan is saved');
  assert.equal(await f.page.locator('#hbName').inputValue(),'Prod');
  assert(await f.page.locator('[data-hb-apply="roles"]').isDisabled(),'nothing can be applied before a preview');
  await layoutAt(f,'Build Hyper-V hosts new plan');
  await f.page.locator('[data-hb-preview="roles"]').click();assert.equal(vmwareCalls(f,'hvbuild/preview').at(-1).body.step,'roles');
  const hb=f.state.vmware.hvBuild;
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});
  hb.results={roles:{step:'roles',revision:hb.revision,mode:'preview',at:new Date().toISOString(),changes:2,approvable:true,runs:[
   {computer:'HV1.example.com',ok:true,output:{computer:'HV1',changes:['Install Hyper-V, Failover-Clustering, Multipath-IO (a restart follows)'],notes:['Windows Server 2022 Datacenter'],blocks:[],hash:'a'.repeat(64)}},
   {computer:'HV2.example.com',ok:true,output:{computer:'HV2',changes:['Install Hyper-V, Failover-Clustering, Multipath-IO (a restart follows)'],notes:[],blocks:[],hash:'b'.repeat(64)}}]}};
  hb.serial++;
  await f.page.waitForFunction(()=>!document.querySelector('[data-hb-apply="roles"]').disabled);
  assert((await f.page.locator('[data-hb-step="roles"]').textContent()).includes('2 changes to review'));
  await f.page.locator('[data-hb-apply="roles"]').click();
  const text=await f.page.locator('#migrateDialog').textContent();assert(/HV1\.example\.com( \(was [^)]+\))?: Install Hyper-V/.test(text)&&/HV2\.example\.com( \(was [^)]+\))?: Install Hyper-V/.test(text),'the dialog lists every change: '+text);
  await f.page.locator('#migrateConfirmInput').fill('Pro');assert(await f.page.locator('#migrateConfirmButton').isDisabled(),'a wrong name does not approve');
  await f.page.locator('#migrateConfirmInput').fill('Prod');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#hvbuildBadge').textContent==='Working');
  const body=vmwareCalls(f,'hvbuild/apply').at(-1).body;assert.equal(body.step,'roles');assert.equal(body.confirm,'Prod');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: a node\'s answer ISO is filled in from its ESXi layout, previewed, built only after approval, and attached through the controller after the Windows ISO\'s hash matches',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbSuggest').click();
  await f.page.waitForFunction(n=>document.querySelectorAll('#hbSteps li[data-hb-step]').length===n,hvBuildStepCount);
  await f.page.locator('#hbFbNode').waitFor();const first=await f.page.locator('#hbFbNode option').nth(1).getAttribute('value');
  await f.page.locator('#hbFbNode').selectOption(first);
  await f.page.locator('#hbFbPreview').click();
  await f.page.waitForFunction(()=>document.querySelector('#hbFbMac'));
  assert.equal(vmwareCalls(f,'hvbuild/firstboot/preview').at(-1).body.node,first);
  assert.equal(await f.page.locator('#hbFbMac').inputValue(),'00-15-5D-00-01-01','the management port comes from the ESXi layout');
  assert((await f.page.locator('#hbFirstBoot').textContent()).includes('vmnic0'),'the port says what it was under ESXi');
  assert((await f.page.locator('#hbFbIp').inputValue()).includes('255.255.255.0'),'the address shows its full subnet mask');
  assert((await f.page.locator('#hbFirstBoot').textContent()).includes('Suggested'),'filled values are tagged');
  assert(await f.page.locator('#hbFbBuild').isDisabled(),'nothing is built without a password and confirmation');
  await f.page.locator('#hbFbPassword').fill('Good-Pass-2026');await f.page.locator('#hbFbPassword2').fill('Good-Pass-2027');
  assert((await f.page.locator('#hbFbBuildWhy').textContent()).includes('differ'),'mismatched passwords are named');
  await f.page.locator('#hbFbPassword2').fill('Good-Pass-2026');await f.page.locator('#hbFbConfirm').fill('HV1');
  await f.page.waitForFunction(()=>!document.querySelector('#hbFbBuild').disabled);
  await layoutAt(f,'Build Hyper-V hosts answer ISO');
  await f.page.locator('#hbFbBuild').click();
  await f.page.waitForFunction(()=>!document.querySelector('#hbFbBuilt').classList.contains('hidden'));
  const built=vmwareCalls(f,'hvbuild/firstboot/build').at(-1).body;assert.equal(built.confirm,'HV1');assert.equal(built.adminPassword,'Good-Pass-2026');assert.equal(built.hash,'f'.repeat(64));
  assert.equal(await f.page.locator('#hbFbPassword').inputValue(),'','the password is cleared after the build');
  await f.page.locator('#hbFbIso').fill('\\\\files.example.com\\iso\\WS2025.iso');await f.page.locator('#hbFbSha').fill('a'.repeat(64));
  await f.page.locator('#hbFbHashGo').click();await f.page.waitForFunction(()=>document.querySelector('#hbFbHash').getAttribute('data-hb-fb-hash')==='match');
  await f.page.locator('#hbFbBmc').fill('192.0.2.80');await f.page.locator('#hbFbBmcUser').fill('root');await f.page.locator('#hbFbBmcPassword').fill('controller-secret');await f.page.locator('#hbFbPower').selectOption('on');
  await f.page.locator('#hbFbBmcRead').click();await f.page.locator('#hbFbTrust').waitFor();
  assert.equal(await f.page.locator('#hbFbBmcPassword').inputValue(),'','the controller password is cleared from the page');
  await f.page.locator('#hbFbTrust').click();await f.page.locator('#hbFbApply').waitFor();
  assert.equal(vmwareCalls(f,'hvbuild/bmc/read').at(-1).body.thumbprint,'AB:CD','the trusted thumbprint is sent');
  assert((await f.page.locator('#hbFirstBoot').textContent()).includes('Start once from the virtual CD/DVD'),'the controller changes are listed before approval');
  assert(await f.page.locator('#hbFbApply').isDisabled(),'attaching needs a confirmation');
  await f.page.locator('#hbFbBmcConfirm').fill('HV1');await f.page.waitForFunction(()=>!document.querySelector('#hbFbApply').disabled);
  await f.page.locator('#hbFbApply').click();await f.page.waitForFunction(()=>document.querySelector('#hbFbStatus').textContent.includes('Done'));
  const applied=vmwareCalls(f,'hvbuild/bmc/apply').at(-1).body;assert.equal(applied.confirm,'HV1');assert.equal(applied.power,'on');assert.equal(applied.hash,'c'.repeat(64));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: saved plans are labelled, say what each is and when it was saved, and one can be deleted after a confirmation',async()=>{const f=await fixture(browser);try{
  f.state.ui={schema:1,confirmStyle:'tick'};await vmwareConnected(f);
  f.state.vmware.hvBuild={plan:null,revision:'',steps:[],results:{},serial:1,here:'ADMIN01',saved:['Prod','Old-lab'],savedPlans:[
   {file:'Prod',name:'Prod',kind:'Joins cluster HVCLUSTER01',nodes:2,savedAt:'2026-11-29T02:14:00Z'},
   {file:'Old-lab',name:'Old lab',kind:'New cluster LAB',nodes:1,savedAt:'2026-11-20T15:30:00Z'}]};
  await goTool(f,'hvbuild');await f.page.locator('#hbSaved').waitFor();
  assert.equal((await f.page.locator('label[for="hbSaved"]').textContent()).trim(),'Saved plans','the list says what it is');
  const options=await f.page.locator('#hbSaved option').allTextContents();assert.equal(options.length,2);
  assert(options[0].includes('Prod')&&options[0].includes('Joins cluster HVCLUSTER01')&&options[0].includes('2 nodes')&&/saved 20\d\d-/.test(options[0]),'a saved plan says what it does and when it was saved: '+options[0]);
  assert(options[1].includes('Old lab')&&options[1].includes('New cluster LAB')&&options[1].includes('1 node'),options[1]);
  const before=await f.page.locator('#hbBlank').boundingBox();
  await f.page.locator('#hbSaved').selectOption('Old-lab');await f.page.locator('#hbDeleteSaved').click();
  await f.page.locator('#migrateDialog[open]').waitFor();assert((await f.page.locator('#migrateDialogText').textContent()).includes('Nothing changes on any Hyper-V host'),'the dialog says only the saved plan goes');
  assert(await f.page.locator('#migrateConfirmButton').isDisabled(),'nothing is deleted before the tick');assert.equal(vmwareCalls(f,'hvbuild/delete').length,0);
  await f.page.locator('#migrateConfirmTick').check();await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('#hbSaved option').length===1);
  assert.deepEqual(vmwareCalls(f,'hvbuild/delete').at(-1).body,{name:'Old-lab',confirm:'Old-lab'});
  assert((await f.page.locator('#hbSaved option').allTextContents())[0].includes('Prod'),'the other plan stays');
  const after=await f.page.locator('#hbBlank').boundingBox();assert.equal(after.x,before.x);assert.equal(after.y,before.y,'the row stays where it was');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: built-in checks show expected, found and evidence, block a step, offer a Fix and compare the nodes',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbSuggest').click();await f.page.waitForFunction(n=>document.querySelectorAll('#hbSteps li[data-hb-step]').length===n,hvBuildStepCount);
  const hb=f.state.vmware.hvBuild,at=new Date().toISOString();
  assert(await f.page.locator('[data-hb-verify="storage"]').isDisabled(),'Verify is off where no check applies');
  hb.checkCatalog=[{id:'identity',number:1,title:'Computer identity',gates:[{step:'read',phase:'pre'},{step:'hostsettings',phase:'post'}]},{id:'iscsi-name',number:3,title:'iSCSI initiator',gates:[{step:'storage',phase:'pre'}]},{id:'disks',number:9,title:'Each SAN disk seen once',gates:[{step:'storage',phase:'post'}]}];
  hb.checkFixes={iscsiservice:{id:'iscsiservice',title:'Start the iSCSI service on this node',kind:'step',step:'iscsiservice:%s'},timezone:{id:'timezone',title:'Use this time zone and preview Host settings',kind:'step',step:'hostsettings'},guidance:{id:'guidance',title:'What to do',kind:'guidance'}};
  const r=(o)=>Object.assign({at,evidence:[]},o);
  hb.checks={plan:'Prod',runs:{
   storage:{key:'storage',step:'storage',phase:'pre',revision:hb.revision,at,worst:'fail',counts:{fail:1,pass:1},results:[r({id:'iscsi-name',number:3,title:'iSCSI initiator',target:'HV2',item:'iSCSI service',node:'HV2.example.com',status:'fail',expected:'Running, starts automatically',actual:'Stopped, Manual',fixId:'iscsiservice',evidence:['Windows Server installs MSiSCSI stopped and set to Manual.']}),r({id:'iscsi-name',number:3,title:'iSCSI initiator',target:'HV1',item:'iSCSI service',status:'pass',expected:'Running',actual:'Running, Auto'})]},
   all:{key:'all',step:'all',phase:'verify',revision:hb.revision,at,worst:'fail',counts:{fail:1,warn:1,pass:3},results:[
    r({id:'identity',number:1,title:'Computer identity',target:'HV1',item:'Time zone',status:'pass',expected:'Eastern Standard Time',actual:'Eastern Standard Time'}),
    r({id:'identity',number:1,title:'Computer identity',target:'HV2',item:'Time zone',status:'warn',expected:'Eastern Standard Time',actual:'Pacific Standard Time',fixId:'timezone',evidence:['Cluster validation warns about different time zones.']}),
    r({id:'identity',number:1,title:'Computer identity',target:'HV1',item:'Firmware',status:'pass',expected:'2.19.1',actual:'2.19.1'}),
    r({id:'identity',number:1,title:'Computer identity',target:'HV2',item:'Firmware',status:'pass',expected:'2.19.1',actual:'2.19.1'}),
    r({id:'disks',number:9,title:'Each SAN disk seen once',target:'HV2',item:'ARRAY LUN 4 TB',status:'fail',expected:'Seen once',actual:'Seen 2 times (disks 1, 2)',fixId:'guidance',evidence:['Windows shows one disk per path, so MPIO is not claiming it.']})]}}};
  hb.serial++;
  await f.page.waitForFunction(()=>/Blocked by a check/.test(document.querySelector('[data-hb-step="storage"]').textContent));
  assert(await f.page.locator('[data-hb-verify="storage"]').isEnabled(),'a step with checks can be verified');assert(await f.page.locator('[data-hb-verify="roles"]').isDisabled());
  const reason=await f.page.locator('[data-hb-reason="storage"]').textContent();assert(reason.includes('Stopped, Manual')&&reason.includes('Running, starts automatically'),'the row says what failed: '+reason);
  const table=f.page.locator('[data-hb-checks="storage"]');await table.waitFor();
  assert((await table.textContent()).includes('Windows Server installs MSiSCSI stopped'),'evidence of a failure is shown');
  await table.locator('[data-hb-fix="iscsiservice"]').click();
  assert.equal(vmwareCalls(f,'hvbuild/preview').at(-1).body.step,'iscsiservice:HV2.example.com','the fix previews the per-node step; nothing is applied');
  assert.equal(vmwareCalls(f,'hvbuild/apply').length,0);
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.serial++;
  // Verify everything and the comparison view.
  const all=f.page.locator('[data-hb-checks="all"]');await all.waitFor();
  assert.equal(await all.locator('tr[data-hb-status]').first().getAttribute('data-hb-status'),'fail','failures come first');
  await f.page.locator('#hbCompareBox summary').click();
  const cmp=await f.page.locator('#hbCompare').textContent();assert(cmp.includes('HV1')&&cmp.includes('HV2')&&cmp.includes('Pacific Standard Time')&&cmp.includes('Firmware'),'the nodes are compared side by side: '+cmp);
  assert.equal(await f.page.locator('#hbCompare td.warn').count(),1,'the differing value is marked');
  await layoutAt(f,'Build Hyper-V hosts verification');
  await all.locator('[data-hb-fix="timezone"]').click();
  for(let i=0;i<50&&vmwareCalls(f,'hvbuild/preview').at(-1).body.step!=='hostsettings';i++){await f.page.waitForTimeout(100);}
  const saved=vmwareCalls(f,'hvbuild/save').at(-1).body.plan;assert.equal(saved.settings.timeZone,'Eastern Standard Time','the time zone fix fills the plan from the existing node');
  assert.equal(vmwareCalls(f,'hvbuild/preview').at(-1).body.step,'hostsettings');
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.serial++;
  // The report for one node, the ticket note, and an endpoint fix that previews first.
  hb.reportScopes=['HV1','HV2'];hb.serial++;
  await f.page.waitForFunction(()=>document.querySelectorAll('#hbReportScope option').length===3);
  assert(await f.page.locator('#hbReportOpen').isDisabled(),'nothing to open before a report is written');
  await f.page.locator('#hbReportScope').selectOption('HV2');await f.page.locator('#hbReportWrite').click();
  assert.deepEqual(vmwareCalls(f,'hvbuild/verifyreport').at(-1).body,{scope:'HV2'});
  await f.page.waitForFunction(()=>!document.querySelector('#hbReportOpen').disabled&&!document.querySelector('#hbReportNoteText').classList.contains('hidden'));
  const note=await f.page.locator('#hbReportNoteText').textContent();assert(note.startsWith('Verification of HV2')&&note.includes('- Failed on HV2'),'the ticket note is shown: '+note);
  assert.equal(await f.page.locator('#hbReportScope').inputValue(),'HV2','the chosen computer stays chosen');
  await layoutAt(f,'Build Hyper-V hosts verification report');
  hb.checkFixes.testfix={id:'testfix',title:'Map the LUN on the array',kind:'endpoint',endpoint:'/api/hvbuild/testfix'};hb.checks.runs.all.results[4].fixId='testfix';hb.serial++;
  await f.page.waitForFunction(()=>!!document.querySelector('[data-hb-checks="all"] [data-hb-fix="testfix"]'));
  await f.page.locator('[data-hb-checks="all"] [data-hb-fix="testfix"]').click();
  await f.page.locator('#migrateDialog').waitFor({state:'visible'});
  assert((await f.page.locator('#migrateDialogText').textContent()).includes('Map LUN 4 to HV2'),'the endpoint fix shows its preview');
  assert.equal(vmwareCalls(f,'hvbuild/testfix').length,1,'nothing is applied before approval');
  await f.page.locator('#migrateConfirmInput').fill('HV2');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<30&&vmwareCalls(f,'hvbuild/testfix').length<2;i++){await f.page.waitForTimeout(100);}
  const applied=vmwareCalls(f,'hvbuild/testfix').at(-1).body;assert.equal(applied.hash,'h1');assert.equal(applied.confirm,'HV2');
  // Install updates: the Fix asks for the package first, then previews the per-node step.
  hb.checkFixes.updates={id:'updates',title:'Install updates on this node',kind:'step',step:'updates:%s'};hb.checks.runs.all.results.push(r({id:'updates',number:2,title:'Windows updates',target:'HV2',item:'Update level',node:'HV2',status:'warn',expected:'26100.2894',actual:'26100.2605',fixId:'updates'}));hb.serial++;
  await f.page.waitForFunction(()=>!!document.querySelector('[data-hb-checks="all"] [data-hb-fix="updates"]'));
  const previews=vmwareCalls(f,'hvbuild/preview').length;
  await f.page.locator('[data-hb-checks="all"] [data-hb-fix="updates"]').click();
  assert.equal(vmwareCalls(f,'hvbuild/preview').length,previews,'nothing is previewed before the package is chosen');
  assert.equal(await f.page.evaluate(()=>document.activeElement&&document.activeElement.id),'hbUpdatePackage','the package field is shown');
  await f.page.locator('#hbUpdatePackage').fill('D:\\Updates\\windows-kb.msu');
  await f.page.locator('[data-hb-checks="all"] [data-hb-fix="updates"]').click();
  for(let i=0;i<50&&vmwareCalls(f,'hvbuild/preview').at(-1).body.step!=='updates:HV2';i++){await f.page.waitForTimeout(100);}
  assert.equal(vmwareCalls(f,'hvbuild/preview').at(-1).body.step,'updates:HV2');assert.equal(vmwareCalls(f,'hvbuild/save').at(-1).body.plan.settings.updatePackage,'D:\\Updates\\windows-kb.msu');
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.serial++;
  // The watch after the build: off, then every hour for 7 days, then the newly failing item.
  assert(await f.page.locator('#hbWatchSave').isDisabled(),'nothing to stop while the watch is off');
  await f.page.locator('#hbWatchDays').selectOption('7');await f.page.locator('#hbWatchMinutes').selectOption('60');
  await f.page.locator('#hbWatchSave').click();assert.deepEqual(vmwareCalls(f,'hvbuild/watch').at(-1).body,{days:7,minutes:60});
  await f.page.waitForFunction(()=>/Checking every 60 minutes/.test(document.querySelector('#hbWatchStatus').textContent)&&document.querySelector('#hbWatchSave').textContent==='Change the watch');
  hb.checks.watch.new=['Fail: HV2 Network adapters: ISCSI-A.'];hb.watchText+=' New since the run before: Fail: HV2 Network adapters: ISCSI-A.';hb.checks.runs.watch={key:'watch',step:'watch',phase:'post',revision:hb.revision,at,worst:'fail',counts:{fail:1},results:[r({id:'adapters',number:4,title:'Network adapters',target:'HV2',item:'ISCSI-A',status:'fail',expected:'Up',actual:'Disconnected'})]};hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbWatchStatus').classList.contains('hb-warn')&&!!document.querySelector('#hbWatchRun [data-hb-checks="watch"]'));
  await layoutAt(f,'Build Hyper-V hosts watch');
  await f.page.locator('#hbWatchDays').selectOption('0');assert.equal(await f.page.locator('#hbWatchSave').textContent(),'Stop watching');
  await f.page.locator('#hbWatchSave').click();assert.deepEqual(vmwareCalls(f,'hvbuild/watch').at(-1).body,{days:0,minutes:60});
  // The live migration test: a running VM role, a plan node, preview, approve, and check 16's result.
  assert(await f.page.locator('#hbLmPreview').isDisabled()||!(hb.plan.cluster&&hb.plan.cluster.enabled),'no test before the cluster\'s VMs are known');
  hb.plan.cluster=Object.assign({},hb.plan.cluster,{enabled:true,name:'HVCL01'});hb.checks.clusterVMs=[{name:'APP01',type:'VirtualMachine',state:'Online',owner:'HV1'},{name:'OLD01',type:'VirtualMachine',state:'Offline',owner:'HV1'}];hb.serial++;
  await f.page.waitForFunction(()=>document.querySelectorAll('#hbLmVm option').length===1&&!document.querySelector('#hbLmPreview').disabled);
  assert(await f.page.locator('#hbLmApply').isDisabled(),'nothing runs before a preview');
  const lmNode=await f.page.locator('#hbLmNode').inputValue();const lmId='lmtest:'+lmNode+'|APP01';
  await f.page.locator('#hbLmPreview').click();assert.equal(vmwareCalls(f,'hvbuild/preview').at(-1).body.step,lmId);
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});
  hb.results[lmId]={step:lmId,revision:hb.revision,mode:'preview',approvable:true,changes:1,runs:[{computer:'.',ok:true,output:{changes:['Live migrate APP01 from HV1 to '+lmNode+', then back to HV1, pinging 10.0.10.50'],notes:[],blocks:[]}}]};hb.serial++;
  await f.page.waitForFunction(()=>!document.querySelector('#hbLmApply').disabled);
  assert((await f.page.locator('#hbLmStatus').textContent()).includes('Live migrate APP01'),'the preview lists the move');
  await f.page.locator('#hbLmApply').click();await f.page.locator('#migrateDialog').waitFor({state:'visible'});
  assert((await f.page.locator('#migrateDialogAlert').textContent()).includes('keeps running'));
  await f.page.locator('#migrateConfirmInput').fill(hb.plan.name);await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<30&&!vmwareCalls(f,'hvbuild/apply').length;i++){await f.page.waitForTimeout(100);}
  assert.equal(vmwareCalls(f,'hvbuild/apply').at(-1).body.step,lmId);
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});
  hb.checks.runs[lmId]={key:lmId,step:lmId,phase:'post',revision:hb.revision,at,worst:'warn',counts:{pass:1,warn:1},results:[r({id:'live-migration',number:16,title:'Live migration test',target:'cluster',item:'APP01: HV1 to '+lmNode,status:'pass',expected:'Moves while running',actual:'Moved'}),r({id:'live-migration',number:16,title:'Live migration test',target:'cluster',item:'APP01: '+lmNode+' to HV1',status:'warn',expected:'Moves while running',actual:'Moved; replies stopped for 4.5 s',evidence:['Pinged 10.0.10.50 80 times, 9 without a reply, longest gap 4.5 s.']})]};hb.serial++;
  await f.page.waitForFunction(id=>!!document.querySelector('#hbLmTest [data-hb-checks="'+id+'"]'),lmId);
  assert((await f.page.locator('#hbLmTest').textContent()).includes('replies stopped for 4.5 s'));
  await layoutAt(f,'Build Hyper-V hosts live migration test');
  await f.page.locator('#hbVerifyAll').click();
  assert.deepEqual(vmwareCalls(f,'hvbuild/verify').at(-1).body,{step:'all'});
  await f.page.waitForFunction(()=>document.querySelector('#hbVerifyAll').disabled&&!document.querySelector('#hbVerifyStop').disabled);
  await f.page.locator('#hbVerifyStop').click();assert.equal(vmwareCalls(f,'hvbuild/verifystop').length,1);
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: join an existing cluster, read a node, fill in its choices and keep what the operator changed',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbModeJoin').click();await f.page.locator('#hbUseVmware').check();await f.page.locator('#hbReuseYes').check();await f.page.locator('#hbExistingName').fill('HVCLU01');
  assert(await f.page.locator('#hbSuggest').isDisabled(),'nothing is drafted before the cluster is read');
  await f.page.locator('#hbReadExisting').click();assert.deepEqual(vmwareCalls(f,'hvbuild/readexisting').at(-1).body,{name:'HVCLU01',kind:'join'});
  const hb=f.state.vmware.hvBuild;Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.existing=JSON.parse(JSON.stringify(hvBuildExistingRead));hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbExisting')&&document.querySelector('#hbExisting').textContent.includes('Cluster HVCLU01'));
  assert((await f.page.locator('#hbExisting').textContent()).includes('Switch SETswitch'),'the cluster\'s switches are listed');
  await f.page.locator('#hbExistingName').fill('OTHER-CLUSTER');assert(await f.page.locator('#hbSuggest').isDisabled(),'a different cluster must be read before drafting');
  await f.page.locator('#hbExistingName').fill('HVCLU01');
  assert.equal(await f.page.locator('#hbSuggest').textContent(),'Draft plan to join HVCLU01');
  await f.page.locator('#hbSuggest').click();await f.page.waitForFunction(()=>!!document.querySelector('#hbNext'));
  const draft=vmwareCalls(f,'hvbuild/suggest').at(-1).body;assert.equal(draft.existing,true);assert.equal(draft.reuse,true);
  assert((await f.page.locator('#hbNext').textContent()).includes('Next host to convert: esx03.example.com'),'the host still on ESXi is the next one');
  assert(await f.page.locator('#hbNextReady').isDisabled(),'it cannot be read before it has a Windows name');
  assert.equal(await f.page.locator('#hbClusterName').inputValue(),'HVCLU01');assert.equal(await f.page.locator('#hbClusterAddress').count(),0,'joining never asks for a new cluster address or quorum');
  const ports='[data-hb-ports="HV2.example.com|SETswitch"]';assert.equal(await f.page.locator(ports+' [data-hb-readnodes]').count(),1,'an unread node offers Read nodes, not a text field');
  await f.page.locator('#hbRead').click();assert(vmwareCalls(f,'hvbuild/read').length>=1);
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.facts={nodes:{'HV2.example.com':JSON.parse(JSON.stringify(hvBuildNodeFacts))}};hb.serial++;
  await f.page.waitForSelector(ports+' [data-hb-port]');
  const ticked=async name=>f.page.locator(ports+' [data-hb-port="'+name+'"]').isChecked();
  assert(await ticked('Embedded 1'),'with no ESXi layout saved, the port holding the management address is ticked');assert(!await ticked('SLOT 1 Port 1')&&!await ticked('SLOT 1 Port 2'),'ports whose role is not known are never guessed');
  assert.equal(await f.page.locator(ports+' .hb-tag').textContent(),'Suggested');assert((await f.page.locator(ports+' .hb-why').first().textContent()).includes('No ESXi layout saved'),'the reason is shown');
  const lm=f.page.locator('label.hb-field',{hasText:'Address on HV2.example.com'});assert.equal(await lm.locator('input').inputValue(),'10.0.30.12 / 255.255.255.0','the next live migration address after the existing node\'s');
  assert.equal(await lm.locator('.hb-tag').textContent(),'Suggested: check it is free');
  assert((await f.page.locator('.hb-card',{hasText:'Add iSCSI adapter'}).locator('select').first().inputValue())==='SLOT 3 Port 1','the port already in the iSCSI subnet is the iSCSI adapter');
  assert((await f.page.locator('#hbSaveStatus').textContent()).includes('Filled in'),'the page says it filled values in');
  await layoutAt(f,'Build Hyper-V hosts join');
  await f.page.locator(ports+' [data-hb-port="SLOT 1 Port 1"]').check();assert.equal(await f.page.locator(ports+' .hb-tag').textContent(),'Set by you');
  await lm.locator('input').fill('10.0.30.40 255.255.255.0');assert.equal(await lm.locator('.hb-tag').textContent(),'Set by you');
  await f.page.locator('#hbSave').click();await f.page.waitForFunction(()=>document.querySelector('#hbSave').textContent==='Save plan');
  const saved=vmwareCalls(f,'hvbuild/save').at(-1).body.plan.nodes[0];assert(saved.suggested.includes('!switch:SETswitch')&&saved.suggested.includes('!ip:LM'),'the operator\'s values are recorded as theirs');assert.equal(saved.hostIps.LM,'10.0.30.40/24','a dotted subnet mask is saved as address/prefix');
  hb.facts={nodes:{'HV2.example.com':JSON.parse(JSON.stringify(hvBuildNodeFacts))}};hb.serial++;await f.page.waitForTimeout(400);
  assert(await ticked('SLOT 1 Port 1'),'a new read keeps the port the operator ticked');assert.equal(await lm.locator('input').inputValue(),'10.0.30.40 / 255.255.255.0','and the address they typed, with its full subnet mask');
  await f.page.locator('#hbNextName').fill('HV3.example.com');await f.page.locator('#hbNextReady').waitFor();assert(!await f.page.locator('#hbNextReady').isDisabled());
  const reads=vmwareCalls(f,'hvbuild/read').length;await f.page.locator('#hbNextReady').click();
  // Saving and then reading are two requests in a row: wait for the read, not a fixed time.
  for(let i=0;i<50&&vmwareCalls(f,'hvbuild/read').length<=reads;i++){await f.page.waitForTimeout(100);}
  const after=vmwareCalls(f,'hvbuild/save').at(-1).body.plan.nodes[1];assert.equal(after.name,'HV3.example.com');assert(!after.later,'the converted host is ready');assert(after.suggested.includes('!later'));
  assert.equal(vmwareCalls(f,'hvbuild/read').length,reads+1,'and it is read');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: a joining node copies the MPIO policy, plans a session for every path, shows its initiator name and names its adapters by MAC',async()=>{const f=await fixture(browser);hvBuildJoinOverride=hvBuildFieldJoinPlan;try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbModeJoin').click();await f.page.locator('#hbUseVmware').check();await f.page.locator('#hbReuseYes').check();await f.page.locator('#hbExistingName').fill('HVCLU01');await f.page.locator('#hbReadExisting').click();
  const hb=f.state.vmware.hvBuild;Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.existing=JSON.parse(JSON.stringify(hvBuildExistingRead));hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbExisting')&&!document.querySelector('#hbSuggest').disabled);
  await f.page.locator('#hbSuggest').click();await f.page.waitForFunction(()=>!!document.querySelector('#hbLoadBalance'));
  assert.equal(await f.page.locator('#hbLoadBalance').inputValue(),'LQD','the cluster\'s MPIO policy is copied');
  assert((await f.page.locator('#hbLoadBalanceWhy').textContent()).includes('Copied from HV-HOST01.example.com'),'and the page says where it came from');
  assert.equal(await f.page.locator('#hbOnePath').count(),0,'the one-path choice only shows while MPIO is off');
  await f.page.locator('#hbRead').click();Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.facts={nodes:{'HV2.example.com':JSON.parse(JSON.stringify(hvBuildFieldFacts))}};hb.serial++;
  const sessions=f.page.locator('[data-hb-sessions="HV2.example.com"]');await f.page.waitForFunction(()=>{const e=document.querySelector('[data-hb-sessions="HV2.example.com"]');return e&&e.textContent.includes('4 sessions per target');});
  const st=await sessions.textContent();for(const pair of ['198.51.100.22 to 198.51.100.5','198.51.100.22 to 198.51.100.6','203.0.113.22 to 203.0.113.5','203.0.113.22 to 203.0.113.6']){assert(st.includes(pair),'the planned session '+pair+' is listed: '+st);}
  assert(!st.includes('198.51.100.22 to 203.0.113.5'),'an adapter is not paired with the other subnet\'s portals');
  const iqn=await f.page.locator('[data-hb-iqn="HV2.example.com"]').textContent();assert(iqn.includes('iqn.1991-05.com.microsoft:hv2.example.com')&&iqn.includes('give exactly this name access to the LUNs'),iqn);
  assert.equal(await f.page.locator('[data-hb-nodomain]').count(),0,'a domain-joined node has no warning');
  const named=async mac=>f.page.locator('#hbAdapterNames [data-hb-adname="'+mac+'"]').inputValue();
  assert.equal(await named('00-15-5D-00-01-01'),'NIC1');assert.equal(await named('00-15-5D-00-01-02'),'NIC2','the switch ports take the existing node\'s names');
  assert.equal(await named('00-15-5D-00-03-01'),'iSCSI-A');assert.equal(await named('00-15-5D-00-03-02'),'iSCSI-B','each iSCSI port takes the name of the existing port in its subnet');
  assert.equal(await f.page.locator('#hbAdapterNames [data-hb-adname]').count(),4,'only chosen ports are named (not the 1 Gbps port)');
  assert.equal(await f.page.locator('#hbAdapterNames .hb-names-node .hb-tag').textContent(),'Suggested');
  assert((await f.page.locator('#hbAdapterNames').textContent()).includes('00-15-5D-00-03-02'),'each MAC address is shown for checking');
  await f.page.locator('#hbAdapterNames [data-hb-adname="00-15-5D-00-03-02"]').fill('Storage B');
  await f.page.locator('#hbTestDisk').selectOption('600A0B80EXAMPLE05');
  await f.page.locator('#hbSave').click();await f.page.waitForFunction(()=>document.querySelector('#hbSave').textContent==='Save plan');
  const plan=vmwareCalls(f,'hvbuild/save').at(-1).body.plan,node=plan.nodes[0];
  assert.deepEqual(node.adapterNames.find(n=>n.mac==='00-15-5D-00-03-02'),{mac:'00-15-5D-00-03-02',name:'Storage B',from:'SLOT 3 Port 2'});assert(node.suggested.includes('!names'),'a changed name is the operator\'s');
  assert.equal(plan.storage.loadBalance,'LQD');assert.equal(plan.cluster.testDisk,'600A0B80EXAMPLE05');assert.deepEqual(node.switches.SETswitch,['SLOT 1 Port 1','SLOT 1 Port 2']);
  // The rename was applied: a new read shows the new names, and the plan follows them.
  const renamed=JSON.parse(JSON.stringify(hvBuildFieldFacts));renamed.facts.partOfDomain=false;renamed.facts.adapters.forEach(a=>{const n=node.adapterNames.find(x=>x.mac===a.mac);if(n){a.name=n.name;}});
  hb.facts={nodes:{'HV2.example.com':renamed}};hb.serial++;
  await f.page.waitForSelector('[data-hb-nodomain="HV2.example.com"]');assert((await f.page.locator('[data-hb-nodomain]').textContent()).includes('Joining changes this name'),'a node outside the domain is told to join first');
  assert(await f.page.locator('[data-hb-ports="HV2.example.com|SETswitch"] [data-hb-port="NIC1"]').isChecked(),'the renamed port stays ticked for its switch');
  assert.equal(await f.page.locator('#hbAdapterNames [data-hb-adname="00-15-5D-00-03-02"]').inputValue(),'','a port that has its name needs no rename');
  assert((await sessions.textContent()).includes('4 sessions per target'),'the sessions are still planned');
  await f.page.locator('#hbLoadBalance').selectOption('');assert((await f.page.locator('#hbLoadBalanceWhy').textContent()).includes('Left alone, Windows picks a policy for each disk'));
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{hvBuildJoinOverride=null;await f.close();}});
 await check('Build Hyper-V hosts: switches and the storage array are read only, keys are trusted first, passwords are cleared, and array changes run only after a preview and approval',async()=>{const f=await fixture(browser);hvBuildJoinOverride=hvBuildFieldJoinPlan;try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbModeJoin').click();await f.page.locator('#hbUseVmware').check();await f.page.locator('#hbReuseYes').check();await f.page.locator('#hbExistingName').fill('HVCLU01');await f.page.locator('#hbReadExisting').click();
  const hb=f.state.vmware.hvBuild;Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.existing=JSON.parse(JSON.stringify(hvBuildExistingRead));hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbExisting')&&!document.querySelector('#hbSuggest').disabled);
  await f.page.locator('#hbSuggest').click();await f.page.waitForFunction(()=>!!document.querySelector('#hbLoadBalance'));
  assert(f.ncCalls.some(c=>c.path==='/api/netconn/state'),'the connectors are read when the tool opens');
  assert(await f.page.locator('#ncSwVendor option').count()>=2,'the switch systems are offered');
  assert(await f.page.locator('#ncSanVendor option[value="pure"]').evaluate(o=>o.disabled),'an array not supported yet cannot be chosen');
  await f.page.locator('#ncSwHost').fill('core-sw1.example.com');await f.page.locator('#ncSwUser').fill('manager');await f.page.locator('#ncSwPass').fill('sw-secret');
  await f.page.locator('#ncSwConnect').click();await f.page.locator('#ncSwTrust').waitFor({state:'visible'});
  assert((await f.page.locator('#ncSwTrustText').textContent()).includes('SHA256:q2Fz0kE7cW1example'),'the host key is shown before anything is trusted');
  await f.page.locator('#ncSwTrustButton').click();await f.page.locator('[data-nc-switch="core-sw1.example.com"]').waitFor();
  assert.equal(f.ncCalls.at(-1).body.hostKey,'SHA256:q2Fz0kE7cW1example');assert.equal(await f.page.locator('#ncSwPass').inputValue(),'','the password field is cleared once read');
  assert(await f.page.locator('#ncSwTrust').isHidden());assert((await f.page.locator('[data-nc-switch="core-sw1.example.com"]').textContent()).includes('52 ports'));
  await f.page.locator('#ncSanHost').fill('me5-a.example.com');await f.page.locator('#ncSanUser').fill('manage');await f.page.locator('#ncSanPass').fill('array-secret');
  await f.page.locator('#ncSanConnect').click();await f.page.locator('#ncSanTrust').waitFor({state:'visible'});await f.page.locator('#ncSanTrustButton').click();
  await f.page.locator('[data-nc-array="me5-a.example.com"]').waitFor();assert.equal(f.ncCalls.at(-1).body.thumbprint,'46:81:74:FD:18:AE');
  await f.page.locator('#ncJoin').waitFor({state:'visible'});
  await layoutAt(f,'Build Hyper-V hosts connectors');
  const before=f.ncCalls.filter(c=>c.path==='/api/san/apply').length;
  await f.page.locator('#ncJoinRows button').first().click();await f.page.locator('#migrateDialog').waitFor({state:'visible'});
  const text=await f.page.locator('#migrateDialog').textContent();assert(/1\. Create host[\s\S]*2\. Map volume CSV01[\s\S]*3\. Add host/.test(text),'the dialog lists the steps in the array\'s order: '+text);
  const preview=f.ncCalls.filter(c=>c.path==='/api/san/apply');assert.equal(preview.length,before+1);assert(!preview.at(-1).body.hash,'the first call only previews');
  const node=preview.at(-1).body.target.split(' on ')[0];
  await f.page.locator('#migrateConfirmInput').fill('wrong');assert(await f.page.locator('#migrateConfirmButton').isDisabled());
  await f.page.locator('#migrateConfirmInput').fill(node);await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#ncJoinStatus').textContent.includes('3 step'));
  const apply=f.ncCalls.at(-1);assert.equal(apply.body.hash,'h1');assert.equal(apply.body.confirm,node);
  assert(!JSON.stringify(f.ncCalls.filter(c=>c.path.endsWith('/state')||c.path.endsWith('/apply'))).includes('secret'),'no password is sent outside the connect request');
  assert.deepEqual(f.dialogs,[]);
 }finally{hvBuildJoinOverride=null;await f.close();}});
 await check('Build Hyper-V hosts: a rebuilt host keeps its ESXi ports by MAC, ports show their address, a VLAN or APIPA mismatch is named and the layout of the next host can be saved first',async()=>{const f=await fixture(browser);hvBuildJoinOverride=JSON.parse(JSON.stringify(hvBuildFieldJoinPlan));hvBuildJoinOverride.switches[0].managementVlan='';hvBuildJoinOverride.existing.managementVlans={SETswitch:'120'};try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbModeJoin').click();await f.page.locator('#hbUseVmware').check();await f.page.locator('#hbReuseYes').check();await f.page.locator('#hbExistingName').fill('HVCLU01');await f.page.locator('#hbReadExisting').click();
  const hb=f.state.vmware.hvBuild;Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.existing=Object.assign(JSON.parse(JSON.stringify(hvBuildExistingRead)),{managementVlans:{SETswitch:'120'}});hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbExisting')&&!document.querySelector('#hbSuggest').disabled);
  await f.page.locator('#hbSuggest').click();await f.page.waitForFunction(()=>!!document.querySelector('#hbNext'));
  // The host still in vCenter: its layout is checked before it is removed.
  const lc=f.page.locator('[data-hb-layoutcheck="esx03.example.com"]');assert((await lc.textContent()).includes('not saved'),'the next host says its layout is not saved');
  await lc.locator('#hbSaveLayout').click();await f.page.waitForFunction(()=>{const e=document.querySelector('[data-hb-layoutcheck="esx03.example.com"]');return e&&e.textContent.includes('is saved in this plan');});
  assert.deepEqual(vmwareCalls(f,'hvbuild/layout').at(-1).body,{host:'esx03.example.com'});
  // The joining node: the management VLAN follows the existing nodes.
  await f.page.locator('#hbRead').click();Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});
  const facts=JSON.parse(JSON.stringify(hvBuildFieldFacts));facts.facts.adapters.find(a=>a.name==='SLOT 1 Port 2').apipa=['169.254.10.20'];hb.facts={nodes:{'HV2.example.com':facts}};hb.serial++;
  const ports='[data-hb-ports="HV2.example.com|SETswitch"]';await f.page.waitForSelector(ports+' [data-hb-port]');
  assert((await f.page.locator('body').textContent()).includes('Matches HV-HOST01.example.com: VLAN 120'),'the VLAN is suggested from the existing node');
  const vw=await f.page.locator('[data-hb-vlanwarn="SETswitch"]').textContent();assert(vw.includes('HV2.example.com')&&vw.includes('Embedded 1')&&vw.includes('VLAN 120'),'an untagged node joining a tagged cluster is named: '+vw);
  // Ports ESXi used are ticked by MAC address, with the reason.
  const ticked=async name=>f.page.locator(ports+' [data-hb-port="'+name+'"]').isChecked();
  assert(await ticked('SLOT 1 Port 1')&&await ticked('SLOT 1 Port 2'),'the ports that were vSwitch0\'s uplinks are ticked');assert(!await ticked('Embedded 1'),'a port in no ESXi switch is not');
  assert((await f.page.locator(ports+' .hb-why').first().textContent()).includes('matched by MAC address'));
  const bits=async name=>f.page.locator(ports+' label.hb-port',{has:f.page.locator('[data-hb-port="'+name+'"]')}).locator('.hb-port-bits').textContent();
  assert((await bits('SLOT 1 Port 1')).includes('was vmnic2 on vSwitch0 under ESXi'),'each port says what it was');
  assert((await bits('Embedded 1')).includes('static 192.0.2.52 / 255.255.255.0'),'each port shows its address with the full mask');
  assert((await bits('SLOT 1 Port 2')).includes('APIPA 169.254.10.20'),'an APIPA address is named');
  assert.equal(await f.page.locator('[data-hb-team="HV2.example.com|SETswitch"]').isVisible(),false,'two ports without a real address raise no team warning');
  await f.page.locator(ports+' [data-hb-port="Embedded 1"]').check();
  const team=f.page.locator('[data-hb-team="HV2.example.com|SETswitch"]');await team.waitFor();assert((await team.textContent()).includes('don\'t appear to be on the same network'),'a team of an addressed and an APIPA port is warned about');
  assert(await f.page.locator('#hbUnsaved').isVisible(),'the change is marked unsaved');
  assert((await f.page.locator('#hbSteps').textContent()).includes('(as last saved)'),'step descriptions say they are from the last save');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{hvBuildJoinOverride=null;await f.close();}});
 await check('Build Hyper-V hosts: a step waits for the one before it, an apply shows each change live, and duplicate logins are removed only after a preview',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();await f.page.locator('#hbSuggest').click();
  await f.page.waitForFunction(n=>document.querySelectorAll('#hbSteps li[data-hb-step]').length===n,hvBuildStepCount);
  const hb=f.state.vmware.hvBuild,ids=hb.steps.map(x=>x.id),ri=ids.indexOf('roles'),later=hb.steps.find(x=>x.id==='validate')||hb.steps[ri+1];later.depends=['roles'];hb.serial++;
  await f.page.waitForFunction(id=>{const e=document.querySelector('[data-hb-reason="'+id+'"]');return e&&e.textContent.length>0;},later.id);
  assert.equal(await f.page.locator('[data-hb-reason="'+later.id+'"]').textContent(),'Waits for step '+(ri+1)+' (Install roles): not checked yet','the waiting step says which step and why on one line');
  const at=new Date(Date.now()-5000).toISOString();
  hb.live={step:'roles',runs:[{computer:'HV1.example.com',state:'running',items:[{text:'Install Hyper-V',state:'done',started:at,ended:new Date().toISOString(),restart:true},{text:'Set the iSCSI service to start automatically',state:'running',started:at,output:'Working'},{text:'Add MPIO support for iSCSI',state:'pending'}]},{computer:'HV2.example.com',state:'failed',items:[{text:'Install Hyper-V',state:'failed',error:'Access is denied.'},{text:'Add MPIO support for iSCSI',state:'skipped'}]}],log:['HV1: Install Hyper-V done']};hb.liveSerial=(hb.liveSerial||0)+1;hb.serial++;
  const live=f.page.locator('[data-hb-live="roles"]');await live.waitFor();
  assert.deepEqual(await live.locator('[data-hb-live-state]').evaluateAll(n=>n.map(x=>x.getAttribute('data-hb-live-state'))),['done','running','pending','failed','skipped']);
  const lt=await live.textContent();assert(lt.includes('HV1.example.com (was esx01.example.com)'),'nodes are named with the host they replace: '+lt);assert(lt.includes('(needs a restart)')&&lt.includes('Access is denied.')&&lt.includes('(not run: an earlier change failed)'));
  assert(lt.includes('Step log (1 lines)'),'the step log is kept');
  hb.live=null;hb.serial++;const storage=hb.steps.find(x=>x.id==='storage');assert(storage,'the fixture has a storage step');
  hb.results={storage:{step:'storage',revision:hb.revision,mode:'preview',at:new Date().toISOString(),changes:0,approvable:false,runs:[{computer:'HV1.example.com',ok:true,output:{computer:'HV1',changes:[],notes:['Duplicate persistent logins: 2 to iqn.2001-05.com.example:lun1 at 10.0.40.5 from 10.0.40.21 (one is planned).'],blocks:[],hash:'c'.repeat(64)}}]}};hb.serial++;
  const box=f.page.locator('[data-hb-dedupe="HV1.example.com"]');await box.waitFor({state:'attached'});
  await f.page.locator('[data-hb-step="storage"] details.hb-result > summary').click();
  assert(await f.page.locator('[data-hb-dedupe-apply="HV1.example.com"]').isDisabled(),'nothing is removed before a check');
  await f.page.locator('[data-hb-dedupe-preview="HV1.example.com"]').click();assert.equal(vmwareCalls(f,'hvbuild/preview').at(-1).body.step,'iscsidedupe:HV1.example.com');
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});
  hb.results['iscsidedupe:HV1.example.com']={step:'iscsidedupe:HV1.example.com',revision:hb.revision,mode:'preview',at:new Date().toISOString(),changes:1,approvable:true,runs:[{computer:'HV1.example.com',ok:true,output:{computer:'HV1',changes:['Remove one of the 2 persistent logins to iqn.2001-05.com.example:lun1 at 10.0.40.5 from 10.0.40.21 (one is kept)'],notes:[],blocks:[],hash:'d'.repeat(64)}}]};hb.serial++;
  await f.page.waitForFunction(()=>{const b=document.querySelector('[data-hb-dedupe-apply="HV1.example.com"]');return b&&!b.disabled;});
  assert((await box.textContent()).includes('Will be removed after you approve'));
  await f.page.locator('[data-hb-dedupe-apply="HV1.example.com"]').click();
  assert((await f.page.locator('#migrateDialog').textContent()).includes('Remove one of the 2 persistent logins'),'the approval lists the login that is removed');
  await f.page.locator('#migrateConfirmInput').fill('Prod');await f.page.locator('#migrateConfirmButton').click();
  assert.equal(vmwareCalls(f,'hvbuild/apply').at(-1).body.step,'iscsidedupe:HV1.example.com');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Build Hyper-V hosts: a joining node matches the existing node\'s adapter settings and names its spare port the same way',async()=>{const f=await fixture(browser);hvBuildJoinOverride=JSON.parse(JSON.stringify(hvBuildFieldJoinPlan));const ex=hvBuildJoinOverride.existing;ex.adapters.push({name:'LM-2',role:'unused',speedMb:1000});ex.adapterSettings=[{name:'NIC1',jumbo:9014,mtu:9000,dhcp:false,hasIp:false,switch:true},{name:'LM-2',jumbo:9014,mtu:9000,dhcp:false,hasIp:false},{name:'Mgmt',jumbo:-1,dhcp:true,hasIp:true,gateway:true}];try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbModeJoin').click();await f.page.locator('#hbUseVmware').check();await f.page.locator('#hbReuseYes').check();await f.page.locator('#hbExistingName').fill('HVCLU01');await f.page.locator('#hbReadExisting').click();
  const hb=f.state.vmware.hvBuild;Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.existing=JSON.parse(JSON.stringify(hvBuildExistingRead));hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbExisting')&&!document.querySelector('#hbSuggest').disabled);
  await f.page.locator('#hbSuggest').click();await f.page.waitForFunction(()=>!!document.querySelector('#hbNext'));
  await f.page.locator('#hbRead').click();Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});
  const facts=JSON.parse(JSON.stringify(hvBuildFieldFacts));facts.facts.adapters.push({name:'NIC3',status:'Up',mac:'00-15-5D-00-04-01',speedBits:1000000000,ips:[]});hb.facts={nodes:{'HV2.example.com':facts}};hb.serial++;
  await f.page.waitForSelector('#hbAdapterNames [data-hb-adname="00-15-5D-00-04-01"]');
  assert.equal(await f.page.locator('#hbAdapterNames [data-hb-adname="00-15-5D-00-04-01"]').inputValue(),'LM-2','a spare port takes the name of the existing node\'s spare port of the same speed');
  assert(await f.page.locator('#hbMatchAdapters').isChecked(),'matching the existing node\'s adapter settings is on by default');
  const list=await f.page.locator('#hbMatchList').textContent();assert(list.includes('LM-2: jumbo frames 9014, MTU 9000, DHCP off, no address'),list);
  await f.page.locator('#hbMatchAdapters').uncheck();assert(await f.page.locator('#hbUnsaved').isVisible());
  await f.page.locator('#hbSave').click();await f.page.waitForFunction(()=>document.querySelector('#hbSave').textContent==='Save plan');
  const plan=vmwareCalls(f,'hvbuild/save').at(-1).body.plan;assert.equal(plan.skipAdapterMatch,true,'the operator\'s choice is saved');
  assert.deepEqual(plan.nodes[0].adapterNames.find(n=>n.mac==='00-15-5D-00-04-01'),{mac:'00-15-5D-00-04-01',name:'LM-2',from:'NIC3'});
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{hvBuildJoinOverride=null;await f.close();}});
 await check('Build Hyper-V hosts: a fresh node with the iSCSI service stopped shows the name it will get and starts the service only after a preview and approval',async()=>{const f=await fixture(browser);hvBuildJoinOverride=hvBuildFieldJoinPlan;try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbModeJoin').click();await f.page.locator('#hbUseVmware').check();await f.page.locator('#hbReuseYes').check();await f.page.locator('#hbExistingName').fill('HVCLU01');await f.page.locator('#hbReadExisting').click();
  const hb=f.state.vmware.hvBuild;Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.existing=JSON.parse(JSON.stringify(hvBuildExistingRead));hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbExisting')&&!document.querySelector('#hbSuggest').disabled);
  await f.page.locator('#hbSuggest').click();await f.page.waitForFunction(()=>!!document.querySelector('#hbLoadBalance'));
  await f.page.locator('#hbRead').click();Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});
  const fresh=JSON.parse(JSON.stringify(hvBuildFieldFacts));Object.assign(fresh.facts,{initiator:'',iscsiPort:false,iscsiError:'',iscsiService:{present:true,status:'Stopped',startType:'Manual'},iscsiState:'stopped',expectedInitiator:'iqn.1991-05.com.microsoft:hv2.example.com'});
  hb.facts={nodes:{'HV2.example.com':fresh}};hb.serial++;
  const box='[data-hb-iqn-missing="HV2.example.com"]';await f.page.waitForSelector(box);
  const text=await f.page.locator(box).textContent();
  assert(text.includes('not available yet')&&text.includes('service on this node is stopped (start type Manual)'),'the card says why the name is missing: '+text);
  assert.equal(await f.page.locator('[data-hb-iqn-expected="HV2.example.com"]').textContent(),'iqn.1991-05.com.microsoft:hv2.example.com');
  assert(text.includes('expected, not confirmed')&&text.includes('follows the new name'),'the name is labelled as expected');
  assert(!text.includes('give exactly this name access'),'the expected name is never offered for registering on the array');
  assert.equal(await f.page.locator('[data-hb-iqn="HV2.example.com"]').count(),0,'no Copy line for a name that does not exist yet');
  const apply='[data-hb-iscsi-apply="HV2.example.com"]';assert(await f.page.locator(apply).isDisabled(),'nothing can be approved before a preview');
  await f.page.locator('[data-hb-iscsi-start="HV2.example.com"]').click();
  for(let i=0;i<50&&!vmwareCalls(f,'hvbuild/preview').length;i++){await f.page.waitForTimeout(100);}
  assert.deepEqual(vmwareCalls(f,'hvbuild/preview').at(-1).body,{step:'iscsiservice:HV2.example.com'},'the button previews the per-node step');
  assert.equal(vmwareCalls(f,'hvbuild/apply').length,0,'the button alone changes nothing');
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});
  hb.results={'iscsiservice:HV2.example.com':{step:'iscsiservice:HV2.example.com',revision:hb.revision,mode:'preview',at:new Date().toISOString(),changes:1,approvable:true,runs:[{computer:'HV2.example.com',ok:true,output:{computer:'HV2',changes:['Start the Microsoft iSCSI Initiator service and set it to start automatically'],notes:[],blocks:[],hash:'c'.repeat(64)}}]}};hb.serial++;
  await f.page.waitForFunction(s=>!document.querySelector(s).disabled,apply);
  assert.equal(await f.page.locator('[data-hb-iscsi-preview="HV2.example.com"]').textContent(),'Preview: HV2.example.com: Start the Microsoft iSCSI Initiator service and set it to start automatically. Approve to make this change.');
  await f.page.locator(apply).click();await f.page.locator('#migrateDialog[open]').waitFor();
  const items=await f.page.locator('#migrateDialog li').allTextContents();assert.deepEqual(items,['HV2.example.com (was esx02.example.com): Start the Microsoft iSCSI Initiator service and set it to start automatically'],'the approval lists exactly one change on one node, named with the ESXi host it replaces');
  await f.page.locator('#migrateConfirmInput').fill(hb.plan.name);await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#hvbuildBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'hvbuild/apply').at(-1).body,{step:'iscsiservice:HV2.example.com',confirm:hb.plan.name});
  // The node is read again after the start: the real name and Copy appear.
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.facts={nodes:{'HV2.example.com':JSON.parse(JSON.stringify(hvBuildFieldFacts))}};hb.serial++;
  await f.page.waitForSelector('[data-hb-iqn="HV2.example.com"]');
  const real=await f.page.locator('[data-hb-iqn="HV2.example.com"]').textContent();assert(real.includes('iqn.1991-05.com.microsoft:hv2.example.com')&&real.includes('give exactly this name access to the LUNs'),real);
  assert.equal(await f.page.locator('[data-hb-iqn="HV2.example.com"] button',{hasText:'Copy'}).count(),1,'the real name has its Copy button');
  assert.equal(await f.page.locator(box).count(),0);
  // Get-InitiatorPort failing, and a running service with no port, are explained too.
  const failed=JSON.parse(JSON.stringify(hvBuildFieldFacts));Object.assign(failed.facts,{initiator:'',iscsiPort:false,iscsiError:'Access is denied.',iscsiService:{present:true,status:'Running',startType:'Automatic'},iscsiState:'error',expectedInitiator:''});
  hb.facts={nodes:{'HV2.example.com':failed}};hb.serial++;
  await f.page.waitForFunction(s=>{const e=document.querySelector(s);return e&&e.getAttribute('data-hb-iscsi-state')==='error';},box);
  const err=await f.page.locator(box).textContent();assert(err.includes('could not be read')&&err.includes('Access is denied.'),err);
  assert.equal(await f.page.locator('[data-hb-iscsi-start]').count(),0,'a running service gets no start button');
  Object.assign(failed.facts,{iscsiError:'',iscsiState:'noport'});hb.facts={nodes:{'HV2.example.com':failed}};hb.serial++;
  await f.page.waitForFunction(s=>{const e=document.querySelector(s);return e&&e.getAttribute('data-hb-iscsi-state')==='noport';},box);
  assert((await f.page.locator(box).textContent()).includes('service is running, but Windows reports no iSCSI initiator port'));
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{hvBuildJoinOverride=null;await f.close();}});
 await check('Build Hyper-V hosts: a cluster with live migration on a physical adapter drafts that adapter and its address for the joining node',async()=>{const f=await fixture(browser);
  const plan=JSON.parse(JSON.stringify(hvBuildFieldJoinPlan));plan.hostNics=[{name:'LiveMigration',switch:'',vlan:'',role:'livemigration'}];plan.existing.hostIps={LiveMigration:'10.0.111.11/23'};plan.existing.adapters.push({name:'LM-1',role:'host:LiveMigration',speedMb:25000,ip:'10.0.111.11/23'});
  const facts=JSON.parse(JSON.stringify(hvBuildFieldFacts));facts.facts.adapters.push({name:'SLOT 4 Port 1',status:'Up',mac:'00-15-5D-00-04-01',speedBits:25000000000,ips:['10.0.110.200/23']});hvBuildJoinOverride=plan;try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();await f.page.locator('#hbModeCluster').click();await f.page.locator('#hbUseVmware').check();
  await f.page.locator('#hbModeJoin').click();await f.page.locator('#hbUseVmware').check();await f.page.locator('#hbReuseYes').check();await f.page.locator('#hbExistingName').fill('HVCLU01');await f.page.locator('#hbReadExisting').click();
  const hb=f.state.vmware.hvBuild;Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.existing=JSON.parse(JSON.stringify(hvBuildExistingRead));hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbExisting')&&!document.querySelector('#hbSuggest').disabled);
  await f.page.locator('#hbSuggest').click();await f.page.waitForFunction(()=>!!document.querySelector('[data-hb-hostad="LiveMigration"] select'));
  const pick=f.page.locator('[data-hb-hostad="LiveMigration"] select');
  assert.equal(await pick.isDisabled(),true,'an unread node offers no adapters yet');assert((await pick.locator('option').first().textContent()).includes('Read nodes first'));
  await f.page.locator('#hbRead').click();Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.facts={nodes:{'HV2.example.com':facts}};hb.serial++;
  await f.page.waitForFunction(()=>{const s=document.querySelector('[data-hb-hostad="LiveMigration"] select');return s&&s.value==='SLOT 4 Port 1';});
  const options=await f.page.locator('[data-hb-hostad="LiveMigration"] select option').allTextContents();
  assert(!options.some(o=>o.startsWith('SLOT 1 Port 1'))&&!options.some(o=>o.startsWith('SLOT 3 Port 1')),'ports of the switch and of iSCSI are not offered: '+options.join(' | '));
  assert.equal(await f.page.locator('#hbAdapterNames [data-hb-adname="00-15-5D-00-04-01"]').inputValue(),'LM-1','the port takes the existing node\'s adapter name');
  await f.page.locator('#hbSave').click();await f.page.waitForFunction(()=>document.querySelector('#hbSave').textContent==='Save plan');
  const saved=vmwareCalls(f,'hvbuild/save').at(-1).body.plan,node=saved.nodes[0];
  assert.equal(saved.hostNics[0].switch,'');assert.equal(node.hostAdapters.LiveMigration,'SLOT 4 Port 1');
  assert(/^10\.0\.11[01]\.\d+\/23$/.test(node.hostIps.LiveMigration)&&node.hostIps.LiveMigration!=='10.0.111.11/23',node.hostIps.LiveMigration+' is a free address in the existing live migration subnet');
 }finally{hvBuildJoinOverride=null;await f.close();}});
 await check('Build Hyper-V hosts: host settings start at recommended values with reasons, reach hosts already running Hyper-V, and Check every step changes nothing',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'hvbuild');await f.page.locator('#hbGuideView').click();
  await f.page.locator('#hbBlank').click();await f.page.locator('#hbEnhancedSession').waitFor();
  const field=id=>f.page.locator('label.hb-field',{has:f.page.locator(id)});
  assert.equal(await f.page.locator('#hbEnhancedSession').inputValue(),'on','enhanced session mode is recommended on');
  assert.equal(await field('#hbEnhancedSession').locator('.hb-tag').textContent(),'Suggested');
  assert((await field('#hbEnhancedSession').locator('.hb-why').textContent()).includes('clipboard'),'the reason is shown under the value');
  assert.equal(await f.page.locator('#hbPowerPlan').inputValue(),'high');assert.equal(await f.page.locator('#hbNumaSpanning').inputValue(),'on');
  // Measure once the row's labels have been aligned (alignFieldRow runs after layout).
  const frames=()=>f.page.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
  let box=null;for(let i=0;i<20;i++){await frames();const b=await f.page.locator('#hbNumaSpanning').boundingBox();if(box&&Math.round(b.y)===Math.round(box.y)){break;}box=b;}
  await f.page.locator('#hbNumaSpanning').selectOption('off');assert.equal(await field('#hbNumaSpanning').locator('.hb-tag').textContent(),'Set by you');
  await frames();const after=await f.page.locator('#hbNumaSpanning').boundingBox();assert.equal(Math.round(after.y),Math.round(box.y),'changing a value moves nothing');
  await f.page.locator('#hbMacBase').fill('00-15-5D-0A');
  await f.page.locator('#hbName').fill('Settings');await f.page.locator('#hbSave').click();await f.page.waitForFunction(()=>document.querySelector('#hbSave').textContent==='Save plan');
  let saved=vmwareCalls(f,'hvbuild/save').at(-1).body.plan;
  assert.equal(saved.settings.numaSpanning,'off');assert.equal(saved.settings.enhancedSession,'on');assert.equal(saved.settings.macBase,'00-15-5D-0A');
  assert(saved.suggested.includes('!set:numaSpanning')&&saved.suggested.includes('set:enhancedSession'),'the operator\'s value is recorded as theirs, the rest stay suggestions');
  // Join: the cluster's current node can take the settings, unticked until chosen.
  await f.page.locator('#hbModeJoin').click();await f.page.locator('#hbExistingName').fill('HVCLU01');await f.page.locator('#hbReadExisting').click();
  const hb=f.state.vmware.hvBuild;Object.assign(f.state.vmware,{running:false,action:'',status:'idle'});hb.existing=JSON.parse(JSON.stringify(hvBuildExistingRead));hb.serial++;
  await f.page.waitForFunction(()=>document.querySelector('#hbExisting'));
  assert.equal(await f.page.locator('#hbUseVmware').isChecked(),false,'a join starts from the existing cluster alone');
  assert.equal(await f.page.locator('#hbSuggest').textContent(),'Draft plan to join HVCLU01');
  await f.page.locator('#hbSuggest').click();await f.page.waitForSelector('[data-hb-sethost="HV-HOST01"]');
  const draft=vmwareCalls(f,'hvbuild/suggest').at(-1).body;assert.equal(draft.noVmware,true,'other servers are drafted from the cluster alone');assert.equal(draft.reuse,false);
  assert(!await f.page.locator('[data-hb-sethost="HV-HOST01"]').isChecked(),'no existing host is ticked for the operator');
  await f.page.locator('[data-hb-sethost="HV-HOST01"]').check();await f.page.locator('#hbSettingsOther').fill('HV9.example.com');
  await f.page.locator('#hbSave').click();await f.page.waitForFunction(()=>document.querySelector('#hbSave').textContent==='Save plan');
  saved=vmwareCalls(f,'hvbuild/save').at(-1).body.plan;assert.deepEqual(saved.settingsHosts,['HV-HOST01','HV9.example.com']);
  await f.page.waitForFunction(()=>document.querySelectorAll('#hbSteps li[data-hb-step]').length>0);
  assert.equal(await f.page.locator('#hbSteps li.current').count(),1);assert.equal(await f.page.locator('#hbSteps li[data-hb-step]').first().getAttribute('class'),'hb-step current','the first step not done is Next');
  await f.page.locator('#hbCheckAll').click();await f.page.waitForTimeout(300);assert.equal(vmwareCalls(f,'hvbuild/checkall').length,1,'Check every step previews them all');
  assert.equal(vmwareCalls(f,'hvbuild/apply').length,0);
  await layoutAt(f,'Build Hyper-V hosts storage');
  await layoutAt(f,'Build Hyper-V hosts physical adapter');
  await layoutAt(f,'Build Hyper-V hosts settings');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Hyper-V host storage: the move offers Cluster Shared Volumes with free space, refuses one too small, and can make the VM highly available at the cutover',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  Object.assign(f.state.vmware,{canPrepare:true,hyperVHere:true,moveCopyRoot:'C:\\ProgramData\\Microsoft\\Windows\\Hyper-V\\Virtual Hard Disks',inventorySerial:2,hostStorage:{known:true,vhdPath:'C:\\ProgramData\\Microsoft\\Windows\\Hyper-V\\Virtual Hard Disks',vmPath:'C:\\ProgramData\\Microsoft\\Windows\\Hyper-V',clustered:true,volumes:[
   {path:'C:\\ClusterStorage\\Volume1',label:'Volume1',freeBytes:536870912000,totalBytes:2199023255552,csv:true},{path:'C:\\ClusterStorage\\Volume2',label:'Volume2',freeBytes:21474836480,totalBytes:107374182400,csv:true},{path:'C:\\',label:'',freeBytes:85899345920,totalBytes:274877906944,csv:false}]}});
  await goTool(f,'movevms');await openVm(f,'vm-app01');await f.page.locator('#vmMoveCopy').waitFor();
  assert.equal(await f.page.locator('[data-vm-storage]').count(),3);
  assert(await f.page.locator('[data-vm-storage]').nth(1).evaluate(e=>e.classList.contains('short')),'a volume smaller than the VM is marked');
  assert.equal(await f.page.locator('#vmMoveFolder').getAttribute('placeholder'),'C:\\ProgramData\\Microsoft\\Windows\\Hyper-V\\Virtual Hard Disks\\APP01');
  assert(!await f.page.locator('input[data-vm-move="cluster"]').isChecked(),'highly available is opt-in');
  await f.page.locator('[data-vm-storage]').nth(1).click();
  assert((await f.page.locator('#vmMoveSpace').textContent()).includes('Not enough'));assert(await f.page.locator('#vmMoveCopy').isDisabled(),'a copy that does not fit is refused');
  await f.page.locator('[data-vm-storage]').nth(0).click();
  assert.equal(await f.page.locator('#vmMoveFolder').inputValue(),'C:\\ClusterStorage\\Volume1\\APP01');assert.equal(await f.page.locator('#vmMoveVmFolder').inputValue(),'C:\\ClusterStorage\\Volume1');
  assert(await f.page.locator('input[data-vm-move="cluster"]').isChecked(),'choosing a CSV ticks highly available');assert(!await f.page.locator('#vmMoveCopy').isDisabled());
  assert((await f.page.locator('#vmMoveSpace').textContent()).includes('500 GB is free on C:\\ClusterStorage\\Volume1'));
  f.state.vmware.inventorySerial=3;await f.page.waitForTimeout(700);assert.equal(await f.page.locator('#vmMoveFolder').inputValue(),'C:\\ClusterStorage\\Volume1\\APP01','the choice survives a refresh');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmMove').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-move-cluster-1440x1000.png'});
  await f.page.locator('#vmMoveCutover').click();assert((await f.page.locator('#migrateDialogText').textContent()).includes('make it highly available in the cluster'));
  await f.page.locator('#migrateConfirmInput').fill('APP01');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  const body=vmwareCalls(f,'move').at(-1).body;assert.equal(body.cluster,true);assert.equal(body.copyFolder,'C:\\ClusterStorage\\Volume1\\APP01');assert.equal(body.vmFolder,'C:\\ClusterStorage\\Volume1');
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',move:{vm:'APP01',cutover:true,shutDown:true,round:{disks:[]},hyperV:{generation:2,clusterRole:true,clusterResult:'CLUSTER-ROLE-FAILED The cluster service is not running.'},hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a'},moveSerial:2});
  await f.page.waitForFunction(()=>document.querySelector('#vmMove').textContent.includes('not made highly available: The cluster service is not running.'));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('New migration holds the former Guided migration: every way that continues in its own tool lists its steps in order with the computer each runs on, live checks that block the wrong computer or too little space, an inline vCenter sign-in, and Prepare and fix up reaching the new VM',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  await f.page.keyboard.press('Alt+5');assert.equal(await f.page.locator('[data-tool="guide"]').count(),0,'there is no separate Guided migration tool');assert.equal(await f.page.locator('#tabGuide').count(),0);
  {const card=async id=>(await f.page.locator(`[data-tool="${id}"]`).textContent());
   const t=await card('movevms');assert(t.includes('Works with VMware (vCenter or ESXi) or Hyper-V VMs to Hyper-V, Scale HyperCore, Nutanix AHV, Proxmox VE or a physical server')&&t.includes('Agentless')&&t.includes('Live, source keeps running'),t);
   assert((await card('replicate')).includes('Agent on the source'));assert((await card('convert')).includes('Offline, source shut down'));assert((await card('shares')).includes('to a new Windows file server'));
   assert((await card('wizard')).includes('every other source and target gets its steps in order'));}
  await goTool(f,'wizard');assert.equal(await f.page.locator('#nwHere [data-gd-fact]').count(),5,'the first screen says what this computer is');
  await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('#nwNext').click();
  await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');await f.page.locator('#nwNext').click();
  const methods=()=>f.page.locator('[data-nw-method]').evaluateAll(n=>n.map(x=>x.getAttribute('data-nw-method')));
  assert.deepEqual(await methods(),['plans','movevms','replicate']);assert.equal(await f.page.locator('#gdSteps').count(),0,'a way that runs here from start to finish needs no step list');
  {const other=f.page.locator('#nwOtherWays');assert.equal(await other.evaluate(d=>d.open),false,'other ways are folded by default');
   assert.equal(await other.locator('summary').textContent(),'Other ways (3)');
   assert.deepEqual(await other.locator('[data-nw-other]').evaluateAll(n=>n.map(x=>x.getAttribute('data-nw-other'))),['onevmhv','sendbyhand','convert']);
   await other.locator('summary').click();assert((await other.locator('[data-nw-other="onevmhv"]').textContent()).includes('the target here is this Hyper-V host'));
   assert((await other.locator('[data-nw-other="convert"]').textContent()).includes('choose Disk image files as what to move'));
   await other.locator('summary').click();}
  await f.page.locator('[data-nw-method="movevms"]').click();await f.page.waitForSelector('#gdSteps li.gd-step');
  assert.equal(await f.page.locator('#gdPlanTitle').textContent(),'Moving a VMware VM to Hyper-V: the steps, in order');assert.equal(await f.page.locator('#nwNext').textContent(),'Continue in Move VMs');
  const titles=await f.page.locator('#gdSteps .gd-head strong').allTextContents();
  for(const want of ['Read vCenter or ESXi','Check readiness','Choose where the VM\'s files go','Copy the disks while the VM runs','Cut over: this builds the Hyper-V VM','Make it highly available (failover cluster only)','Fix up the new machine'])assert(titles.includes(want),titles.join(' | '));
  assert.equal(await f.page.locator('#gdSteps li.gd-step.current').count(),1,'exactly one step is open');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#nwStep').evaluate(e=>{const g=document.querySelector('#gdPlan');e.scrollTop=g.offsetTop-e.offsetTop-150;});await f.page.screenshot({path:out+'/new-migration-steps-1440x1000.png'});
  const optional=await f.page.locator('#gdSteps li.gd-step.optional .gd-head strong').allTextContents();
  for(const want of ['Plan waves and write a runbook','Save BitLocker keys (only with BitLocker or a virtual TPM)','Compare before and after'])assert(optional.includes(want),optional.join(' | '));
  assert(!/Copy this application into the VM/.test(await f.page.locator('#nwStep').textContent()),'no step asks to copy the application into the VM');
  const stepNo=async()=>Number((await f.page.locator('#gdProgress').textContent()).match(/^Step (\d+) of /)[1]);
  const first=await stepNo();await f.page.locator('#gdSteps li.gd-step.current [data-gd-next]').click();assert.equal(await stepNo(),first+1,'Next step opens the next one');
  const storage=f.page.locator('#gdSteps li.gd-step').filter({hasText:'Choose where the VM\'s files go'});
  f.state.vmware.hostStorage={known:true,vhdPath:'D:\\Hyper-V\\Disks',clustered:false,volumes:[{path:'D:\\',freeBytes:21474836480,totalBytes:107374182400,csv:false}]};
  await f.page.waitForFunction(()=>[...document.querySelectorAll('#gdSteps li.gd-step')].some(li=>li.textContent.includes('Not enough space')&&li.classList.contains('blocked')));
  assert(await storage.locator('[data-gd-open]').isDisabled(),'a blocked step cannot be opened');
  f.state.vmware.hostStorage={known:true,vhdPath:'D:\\Hyper-V\\Disks',clustered:true,volumes:[{path:'C:\\ClusterStorage\\Volume1',freeBytes:1099511627776,totalBytes:2199023255552,csv:true}]};
  await f.page.waitForFunction(()=>[...document.querySelectorAll('#gdSteps li.gd-step')].some(li=>li.textContent.includes('choose a Cluster Shared Volume')&&!li.classList.contains('blocked')));
  Object.assign(f.state.vmware,{canPrepare:false,inventorySerial:2});
  await f.page.waitForFunction(()=>!!document.querySelector('#gdSteps li.gd-step'));
  await f.page.locator('#gdSteps li.gd-step').filter({hasText:'Copy the disks while the VM runs'}).locator('.gd-head').click();
  const copy=f.page.locator('#gdSteps li.gd-step.current');await f.page.waitForFunction(()=>!!document.querySelector('#gdSteps li.gd-step.current [data-gd-vcpass]'));
  assert((await copy.locator('[data-gd-check]').textContent()).includes('does not hold the vCenter password'));
  assert((await copy.locator('[data-gd-fix]').textContent()).includes('administrator@vsphere.local on vc01.example.com'));
  await copy.locator('[data-gd-vcpass]').fill('Synthetic-Pa55');await copy.locator('[data-gd-vcconnect]').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Reading');
  assert.deepEqual(vmwareCalls(f,'connect').at(-1).body,{server:'vc01.example.com',user:'administrator@vsphere.local',password:'Synthetic-Pa55'},'the inline fix reconnects with the held server and account');
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',canPrepare:true,move:{vm:'APP01',cutover:true,hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a'},moveSerial:3});
  await f.page.waitForFunction(()=>!!document.querySelector('#gdSteps li.gd-step')&&!document.querySelector('[data-gd-vcpass]'));
  await f.page.locator('#gdSteps li.gd-step').filter({hasText:'Fix up the new machine'}).locator('.gd-head').click();
  assert((await f.page.locator('#gdSteps li.gd-step.current .gd-text').textContent()).includes('PowerShell Direct'));
  await f.page.waitForFunction(()=>document.querySelector('#gdSteps li.gd-step.current [data-gd-check]').textContent.includes('The new VM APP01 exists'));
  await f.page.locator('#gdSteps li.gd-step.current [data-gd-open]').click();
  assert(await f.page.locator('#vmViewGuest').isVisible());
  assert(await f.page.locator('input[name="vmGuestMode"][value="direct"]').isChecked(),'after a cutover on the host the steps pick PowerShell Direct');
  assert.equal(await f.page.locator('#vmGuestVmName').inputValue(),'APP01','the new VM is filled in');
  assert(await f.page.locator('input[name="vmGuestMode"][value="hostdirect"]').isDisabled(),'the connected-host option needs a connection');
  assert(await f.page.locator('#vmGuestSignInCurrent').isDisabled()&&(await f.page.locator('#vmGuestSignInWhy').textContent()).includes('PowerShell Direct'),'PowerShell Direct says why the current sign-in cannot be used');
  await f.page.locator('#vmGuestUser').fill('.\\Administrator');await f.page.locator('#vmGuestPassword').fill('Synthetic-Guest-1');await f.page.locator('#vmGuestUse').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmGuestPassword').value==='');
  assert.deepEqual(vmwareCalls(f,'guest-target').at(-1).body,{mode:'direct',vm:'APP01',computer:'',host:'',user:'.\\Administrator',password:'Synthetic-Guest-1',keepPassword:true});
  f.state.vmware.guestTarget={mode:'direct',modeName:'A VM on this Hyper-V host (PowerShell Direct)',label:'APP01',vm:'APP01',computer:'',host:'',user:'.\\Administrator',hasPassword:true,kept:'C:\\x',keptSource:'vCenter',keptAt:'2026-11-26T03:00:00Z'};
  await f.page.waitForFunction(()=>document.querySelector('#vmGuestTargetNote').textContent.includes('Checks run on APP01'));
  assert((await f.page.locator('#vmGuestTargetNote').textContent()).includes('Recording kept here: from vCenter'));
  await f.page.waitForTimeout(400);assert(vmwareCalls(f,'guest/status').length>=1,'Use this machine reads the VM straight away');
  await pfPick(f,'winrm');assert(await f.page.locator('#vmGuestComputerName').isVisible()&&!await f.page.locator('#vmGuestVmName').isVisible());
  await pfStep(f,0);await f.page.locator('#vmGuestWhere').scrollIntoViewIfNeeded();await f.page.screenshot({path:out+'/guest-which-machine-1440x1000.png'});
  // Replicate servers follows the running-server steps.
  await goTool(f,'wizard');await f.page.locator('[data-nw-method="replicate"]').click();await f.page.waitForSelector('#gdSteps li.gd-step');
  const serverTitles=await f.page.locator('#gdSteps .gd-head strong').allTextContents();
  assert(serverTitles.includes('Choose where the copies go')&&serverTitles.includes('Install the agent on the server being moved')&&serverTitles.includes('Add the agent to your endpoint protection exclusions')&&serverTitles.includes('Wait for the initial copy to complete'),serverTitles.join(' | '));
  assert((await f.page.locator('#gdComputers').textContent()).includes('The new Hyper-V host'));
  // Only ways that can write to the chosen target are offered.
  await f.page.locator('[data-nw-step="0"]').click();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="physical"]').click();await f.page.locator('#nwNext').click();
  assert.deepEqual(await methods(),['movevms','replicate'],'disk images are not written to a physical server');
  // File shares and disk images get their own steps.
  await f.page.locator('[data-nw-step="0"]').click();await f.page.locator('[data-nw-source="shares"]').click();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="fileserver"]').click();await f.page.locator('#nwNext').click();
  assert.deepEqual(await methods(),['shares']);assert.equal(await f.page.locator('#gdPlanTitle').textContent(),'Moving file shares to a new file server: the steps, in order');
  assert((await f.page.locator('#gdSteps').textContent()).includes('Connect to the old server and choose shares'));
  // Between two other servers, from an admin computer: its own steps, and the hand-off presets Another server.
  await f.page.locator('[data-nw-step="1"]').click();await f.page.locator('[data-nw-target="fileremote"]').click();await f.page.locator('#nwNext').click();
  assert.deepEqual(await methods(),['shares']);assert.equal(await f.page.locator('#gdPlanTitle').textContent(),'Moving file shares between two other servers: the steps, in order');
  {const t=await f.page.locator('#gdSteps').textContent();assert(t.includes('Choose the old and new servers')&&t.includes('Check, copy and keep copying'),t);}
  await f.page.locator('#nwNext').click();await f.page.waitForTimeout(200);
  assert(await f.page.locator('#tabMigrate').isVisible(),'Continue in opens Move file shares');assert(await f.page.locator('#migrateTargetOther').isChecked(),'Another server is preset');
  assert(await f.page.locator('#migrateTargetFields').isVisible(),'the new server fields show');
  // SQL Server databases: one way, its steps, and the hand-off opens Move SQL databases.
  await goTool(f,'wizard');await f.page.locator('[data-nw-step="0"]').click();await f.page.locator('[data-nw-source="sqldbs"]').click();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="sqlserver"]').click();await f.page.locator('#nwNext').click();
  assert.deepEqual(await methods(),['sqlmove']);assert.equal(await f.page.locator('#gdPlanTitle').textContent(),'Moving SQL Server databases to a new SQL Server: the steps, in order');
  assert((await f.page.locator('#gdSteps').textContent()).includes('Choose databases and how each moves'));
  await f.page.locator('#nwNext').click();await f.page.waitForTimeout(200);assert(await f.page.locator('#tabSql').isVisible(),'Continue in opens Move SQL databases');
  // A domain controller: one way, its steps, and the hand-off opens Move a domain controller.
  await goTool(f,'wizard');await f.page.locator('[data-nw-step="0"]').click();await f.page.locator('[data-nw-source="dcs"]').click();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="dcnew"]').click();await f.page.locator('#nwNext').click();
  assert.deepEqual(await methods(),['dcmove']);assert.equal(await f.page.locator('#gdPlanTitle').textContent(),'Replacing a domain controller with a new one: the steps, in order');
  {const t=await f.page.locator('#gdSteps').textContent();assert(t.includes('Check the domain')&&t.includes('Retire the old DC'),t);}
  await f.page.locator('#nwNext').click();await f.page.waitForTimeout(200);assert(await f.page.locator('#tabDc').isVisible(),'Continue in opens Move a domain controller');
  // A Windows server's roles: live or from a package, each with its steps; Continue in opens Restore on that source.
  await goTool(f,'wizard');await f.page.locator('[data-nw-step="0"]').click();await f.page.locator('[data-nw-source="roles"]').click();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="winserver"]').click();await f.page.locator('#nwNext').click();
  assert.deepEqual(await methods(),['servermove','restorepkg']);assert.equal(await f.page.locator('#gdPlanTitle').textContent(),'Moving a Windows server\'s roles to a new server, live: the steps, in order');
  {const t=await f.page.locator('#gdSteps').textContent();assert(t.includes('Look at the old server and pick what to move')&&t.includes('Stop the sites on the old server'),t);}
  assert.equal(await f.page.locator('#nwNext').textContent(),'Continue in Restore');
  await f.page.locator('[data-nw-method="restorepkg"]').click();
  {const t=await f.page.locator('#gdSteps').textContent();assert(t.includes('Prepare this package for a new server')&&t.includes('Check the package on the new server'),t);}
  await f.page.locator('#nwNext').click();await f.page.waitForTimeout(200);
  assert(await f.page.locator('#tabRestore').isVisible(),'Continue in opens Restore');assert(await f.page.locator('#restoreFromPackage').isChecked(),'a package is the source');
  await goTool(f,'wizard');await f.page.locator('[data-nw-step="2"]').click();await f.page.locator('[data-nw-method="servermove"]').click();
  {const step=f.page.locator('#gdSteps li.gd-step').filter({hasText:'Look at the old server and pick what to move'}).first();await step.locator('.gd-head').click();await step.locator('[data-gd-open]').click();}await f.page.waitForTimeout(200);
  assert(await f.page.locator('#tabRestore').isVisible(),'the step opens Restore');assert(await f.page.locator('#restoreFromLive').isChecked(),'Another server, live is chosen');assert(await f.page.locator('#rlOld').isVisible());
  await goTool(f,'wizard');
  f.state.vmware.hyperVHere=false;
  await f.page.locator('[data-nw-step="0"]').click();await f.page.locator('[data-nw-source="images"]').click();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('#nwNext').click();
  assert.deepEqual(await methods(),['convert']);assert((await f.page.locator('#gdSteps').textContent()).includes('Check the disk'));
  await f.page.waitForFunction(()=>[...document.querySelectorAll('#gdSteps li.gd-step')].some(li=>li.textContent.includes('Send it to Hyper-V and create the VM')&&li.classList.contains('blocked')&&li.textContent.includes('is not a Hyper-V host')),null,{timeout:5000}).catch(async()=>{throw new Error('a Hyper-V step is not blocked on a computer that is not a Hyper-V host: '+await f.page.locator('#gdSteps li.gd-step').filter({hasText:'Send it to Hyper-V'}).evaluate(e=>e.className+' | '+e.querySelector('[data-gd-check]').textContent));});
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Receiver connection details: Copy buttons copy each detail and all of them, and pasting the block into any sending field fills all three',async()=>{const f=await fixture(browser);try{
  await f.context.grantPermissions(['clipboard-read','clipboard-write']);
  await goTool(f,'environment');await goTool(f,'diskcopy');
  f.state.vmware.receiver={running:true,port:44380,code:'K7QMZ-2RT4X-9WBNP-H3VDA',thumbprint:'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e',folder:'D:\\Hyper-V\\Disks',freeBytes:1099511627776,addresses:['192.0.2.40'],sessions:0,firewall:true,defaultFolder:'D:\\Hyper-V\\Disks'};
  await f.page.waitForFunction(()=>document.querySelector('#vmReceiveCode').textContent==='K7QMZ-2RT4X-9WBNP-H3VDA');
  assert((await f.page.locator('#vmReceiveSaving').textContent()).includes('1.0 TB free'));
  await f.page.locator('#vmCopyCode').click();await f.page.waitForFunction(()=>document.querySelector('#vmCopyCode').textContent==='Copied');assert.equal(await f.page.evaluate(()=>navigator.clipboard.readText()),'K7QMZ-2RT4X-9WBNP-H3VDA');
  await f.page.locator('#vmCopyAll').click();await f.page.waitForFunction(()=>document.querySelector('#vmCopyAll').textContent==='Copied');
  const all=await f.page.evaluate(()=>navigator.clipboard.readText());assert(all.includes('192.0.2.40')&&all.includes('3f9a6c0e1b7d4a25')&&all.includes('Pairing code: K7QMZ-2RT4X-9WBNP-H3VDA'),all);
  f.state.vmware.receiver={running:false,port:44380,sessions:0,firewall:false,defaultFolder:'D:\\Hyper-V\\Disks'};
  await f.page.locator('[data-diskrole="send"]').click();
  await f.page.locator('#vmSendAddress').evaluate((e,text)=>{const d=new DataTransfer();d.setData('text/plain',text);e.dispatchEvent(new ClipboardEvent('paste',{clipboardData:d,bubbles:true,cancelable:true}));},all);
  assert.equal(await f.page.locator('#vmSendAddress').inputValue(),'192.0.2.40:44380');assert.equal(await f.page.locator('#vmSendThumbprint').inputValue(),'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e');assert.equal(await f.page.locator('#vmSendCode').inputValue(),'K7QMZ-2RT4X-9WBNP-H3VDA');
  // A receiver with storage and cluster networks lists every address: the
  // default-route one first, the rest under Other addresses. A paste keeps
  // the one that answers, or the one already found.
  f.state.vmware.receiver={running:true,port:44380,code:'K7QMZ-2RT4X-9WBNP-H3VDA',thumbprint:'3F:9A:6C:0E:1B:7D:4A:25:C8:E0:F1:3B:6A:9D:2C:4E:7F:0A:1B:3C:5D:7E:9F:2A:4C:6E:8B:0D:1F:3A:5C:7E',folder:'D:\\Hyper-V\\Disks',addresses:['10.10.100.11','192.0.2.40','10.10.200.11'],sessions:0,firewall:true,defaultFolder:'D:\\Hyper-V\\Disks'};
  await f.page.locator('[data-diskrole="receive"]').click();
  await f.page.waitForFunction(()=>/^10\.10\.100\.11 \(default route; also 192\.0\.2\.40, 10\.10\.200\.11\)/.test(document.querySelector('#vmReceiveAddress').textContent));
  await f.page.locator('#vmCopyAll').click();await f.page.waitForFunction(()=>document.querySelector('#vmCopyAll').textContent==='Copied');
  const many=await f.page.evaluate(()=>navigator.clipboard.readText());assert(many.includes('Receiver: 10.10.100.11:44380')&&many.includes('Other addresses: 192.0.2.40:44380, 10.10.200.11:44380'),many);
  f.state.vmware.receiver={running:false,port:44380,sessions:0,firewall:false,defaultFolder:'D:\\Hyper-V\\Disks'};
  await f.page.locator('[data-diskrole="send"]').click();
  const paste=async text=>f.page.locator('#vmSendThumbprint').evaluate((e,t)=>{const d=new DataTransfer();d.setData('text/plain',t);e.dispatchEvent(new ClipboardEvent('paste',{clipboardData:d,bubbles:true,cancelable:true}));},text);
  await f.page.locator('#vmSendAddress').fill('');await paste(many);
  await f.page.waitForFunction(()=>document.querySelector('#vmSendAddress').value==='192.0.2.40:44380');
  assert.deepEqual(vmwareCalls(f,'receivers/reach').at(-1).body,{addresses:['10.10.100.11:44380','192.0.2.40:44380','10.10.200.11:44380']});
  const reaches=vmwareCalls(f,'receivers/reach').length;
  await f.page.locator('#vmSendAddress').fill('10.10.200.11:44380');await paste(many);
  assert.equal(await f.page.locator('#vmSendAddress').inputValue(),'10.10.200.11:44380','an address already filled that the receiver lists is kept');
  assert.equal(vmwareCalls(f,'receivers/reach').length,reaches);
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware move to Proxmox VE and physical servers: connect, receiver media, create, receiver and copy each post what was chosen, with the typed VM name where vSphere or the platform changes',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);f.state.vmware.canPrepare=true;f.state.vmware.inventorySerial=2;
  await f.page.locator('#vmTargetSelect').selectOption('proxmox');await f.page.waitForFunction(()=>document.querySelector('#vmCountsTitle').textContent==='Readiness for Proxmox VE');
  await goTool(f,'movevms');await openVm(f,'vm-app01');await f.page.locator('#vmMoveTarget').waitFor();assert.equal(await f.page.locator('#vmMove').count(),0,'the Hyper-V panel is only for Hyper-V');
  assert((await f.page.locator('#vmMoveTarget .vm-runs-on').textContent()).includes('Runs on this computer, your admin computer or jump box'));
  assert.deepEqual(await f.page.locator('#vmMoveTarget .vm-step-where').allTextContents(),['From this computer','On this computer','On Proxmox VE',"On the new VM's console",'From this computer: vCenter to the receiver']);
  assert((await f.page.locator('#vmRolesSummary').textContent()).includes('the new VM on Proxmox VE boots the receiver media'));
  assert.deepEqual(await f.page.locator('#vmRolesGrid .vm-role').evaluateAll(n=>n.map(x=>x.getAttribute('data-role'))),['console','source','receiver','after']);
  assert(await f.page.locator('#vmTargetUpload').isDisabled()&&await f.page.locator('#vmTargetCreate').isDisabled()&&await f.page.locator('#vmTargetCopy').isDisabled(),'later steps wait for the earlier ones');
  await f.page.locator('[data-vm-target="server"]').fill('pve1.example.com');await f.page.locator('[data-vm-target="user"]').fill('migrate@pve!move');await f.page.locator('[data-vm-target="password"]').fill('Synthetic-Token-Secret');
  await f.page.locator('#vmTargetConnect').click();await f.page.waitForFunction(()=>document.querySelector('#vmMoveTarget').textContent.includes('Connected to pve1.example.com: Proxmox VE 8.3.0.'));
  assert.deepEqual(vmwareCalls(f,'target/connect').map(c=>c.body),[{platform:'proxmox',server:'pve1.example.com',user:'migrate@pve!move',password:'Synthetic-Token-Secret',node:''}]);
  assert.equal(await f.page.locator('[data-vm-target="password"]').inputValue(),'','the secret is not kept in the page');
  await f.page.locator('[data-vm-target="drivers"]').fill('D:\\virtio-win\\amd64\\2k22; D:\\virtio-win\\NetKVM');await f.page.locator('#vmTargetMedia').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');assert(await f.page.locator('#vmStop').isVisible(),'building media can be stopped');
  assert.deepEqual(vmwareCalls(f,'target/media').map(c=>c.body),[{target:'proxmox',drivers:['D:\\virtio-win\\amd64\\2k22','D:\\virtio-win\\NetKVM']}]);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected'});Object.assign(f.state.vmware.target,{mediaPath:'C:\\Reports\\Receiver-Media_20261125\\receiver-proxmox.iso',message:'Receiver media written.',serial:5});
  await f.page.waitForFunction(()=>document.querySelector('#vmMoveTarget').textContent.includes('Built: C:\\Reports'));
  assert.equal(await f.page.locator('[data-vm-target="isoName"]').inputValue(),'local/receiver-app01.iso');
  await f.page.locator('#vmTargetUpload').click();await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'target/upload').map(c=>c.body),[{path:'C:\\Reports\\Receiver-Media_20261125\\receiver-proxmox.iso',name:'local/receiver-app01.iso'}]);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected'});Object.assign(f.state.vmware.target,{iso:'local:iso/receiver-app01.iso',serial:6});
  await f.page.waitForFunction(()=>!document.querySelector('#vmTargetCreate').disabled);
  await f.page.locator('[data-vm-target="storage"]').selectOption('ceph-vm');await f.page.locator('[data-vm-target="net0"]').selectOption('vmbr1');await f.page.locator('[data-vm-target="vlan0"]').fill('20');await f.page.locator('[data-vm-target="bus"]').selectOption('scsi');
  await f.page.locator('#vmTargetCreate').click();assert(await f.page.locator('#migrateDialog').isVisible());assert((await f.page.locator('#migrateDialogText').textContent()).includes('local:iso/receiver-app01.iso'));
  await f.page.locator('#migrateConfirmInput').fill('APP01');await f.page.locator('#migrateConfirmInput').press('Enter');await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'target/create').map(c=>c.body),[{vmId:'vm-app01',name:'APP01',storage:'ceph-vm',bus:'scsi',nicModel:'virtio',keepMac:false,networks:[{network:'vmbr1',vlan:20}],confirm:'APP01'}]);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected'});Object.assign(f.state.vmware.target,{created:{'vm-app01':{platform:'proxmox',vm:{id:'101',name:'APP01',state:'running'}}},message:'APP01 was created on Proxmox VE and started from the receiver media.',serial:7});
  await f.page.waitForFunction(()=>document.querySelector('#vmMoveTarget').textContent.includes('Created on Proxmox VE as APP01 (101).'));
  await f.page.locator('[data-vm-target="address"]').fill('192.0.2.50:8443');await f.page.locator('[data-vm-target="code"]').fill('ABCDE-FGHIJ-KLMNO-PQRST');await f.page.locator('[data-vm-target="thumbprint"]').fill('AA:BB');
  await f.page.locator('#vmTargetReceiver').click();await f.page.waitForFunction(()=>document.querySelector('#vmMoveTarget').textContent.includes('goes to disk-0, Disk 0, QEMU HARDDISK'));
  assert.deepEqual(vmwareCalls(f,'target/receiver').map(c=>c.body),[{vmId:'vm-app01',address:'192.0.2.50:8443',code:'ABCDE-FGHIJ-KLMNO-PQRST',thumbprint:'AABB'}]);
  assert.equal(await f.page.locator('[data-vm-target="code"]').inputValue(),'','the pairing code is not kept in the page');
  await f.page.locator('#vmTargetCopy').click();const copyText=await f.page.locator('#migrateDialogText').textContent();assert(copyText.includes('192.0.2.50:8443')&&copyText.includes('changed block tracking'),copyText);
  await f.page.locator('#migrateConfirmInput').fill('APP01');await f.page.locator('#migrateConfirmInput').press('Enter');await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'target/move').map(c=>c.body),[{vmId:'vm-app01',action:'copy',quiesce:true,confirm:'APP01'}]);
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',move:{vm:'APP01',cutover:false,round:{disks:[{label:'Hard disk 1',mode:'seed',target:'disk-0 on 192.0.2.50:8443',bytesWritten:21474836480,verified:false}]}},moveSerial:1});
  await f.page.waitForFunction(()=>document.querySelector('#vmMoveTarget').textContent.includes('first copy of the used areas to disk-0 on 192.0.2.50:8443'));
  await f.page.locator('#vmTargetCutover').click();assert((await f.page.locator('#migrateDialogText').textContent()).includes('switch it to boot from its first disk'));await f.page.locator('#migrateDialogCancel').click();
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmMoveTarget').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-move-target-1440x1000.png'});
  await f.page.locator('#vmTargetSelect').selectOption('physical');await f.page.waitForFunction(()=>document.querySelector('#vmMoveTarget')&&document.querySelector('#vmMoveTarget').textContent.includes('Move this VM to a physical server'));
  assert.equal(await f.page.locator('#vmTargetConnect').count(),0,'a physical server has no platform to connect to');assert.equal(await f.page.locator('#vmTargetCreate').count(),0);
  await f.page.locator('#vmTargetSelect').selectOption('azure');await f.page.waitForFunction(()=>!document.querySelector('#vmMoveTarget'));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware Hosts card and pages: the inventory, cluster, host and license pages with hardware, licensing, monitoring and configuration, all linked',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  assert.equal(await f.page.locator('#vmCountHosts').textContent(),'3');assert.equal(await f.page.locator('#vmCountHostsSub').textContent(),'1 cluster, 1 license');
  f.vm.inventory.hosts=[{name:'esx01.example.com',datacenter:'DC-East',cluster:'Prod-Cluster',vendor:'Example',model:'R760',cpuModel:'Xeon Gold',sockets:2,cores:32,threads:64,memoryBytes:549755813888,version:'8.0.2',build:'22380479',connectionState:'connected',license:{name:'vSphere 8 Enterprise Plus',key:'AB12C-*****-*****-*****-MN90P'},details:{serialNumber:'SVC1234',biosVendor:'Example Inc.',biosVersion:'2.19.1',managementIp:'192.0.2.21',overallStatus:'yellow',ntpServers:['192.0.2.123'],ntpRunning:true,physicalNics:[{device:'vmnic0',driver:'ixgben',speedMb:10000,duplex:true,mac:'00:00:5e:00:53:01',switch:'vSwitch0'}],switches:[{name:'vSwitch0',kind:'Standard',mtu:1500,uplinks:['vmnic0'],portgroups:['VM-Servers']}],services:[{key:'ntpd',label:'NTP Daemon',running:true,policy:'on'},{key:'TSM-SSH',label:'SSH',running:false,policy:'off'}],packages:[{name:'esx-base',version:'8.0.2-0.0.22380479',vendor:'VMware',acceptance:'VMwareCertified'}],alarms:['Host hardware sensor <b>warning</b>']}},{name:'esx02 <b>x</b>',datacenter:'DC-East',cluster:'Prod-Cluster',connectionState:'connected',maintenance:true}];
  f.vm.inventory.licenses=[{name:'vSphere 8 Enterprise Plus',key:'AB12C-*****-*****-*****-MN90P',product:'VMware ESX Server',version:'8.*',used:4,total:8,unit:'cpuPackage',expires:'2026-12-15',assignedTo:['esx01.example.com']},{name:'vCenter Server 8 Standard',key:'CD34E-*****-*****-*****-QR12S',product:'VMware VirtualCenter Server',version:'8.*',used:1,total:1,unit:'server',expires:'',assignedTo:['vc01.example.com']}];
  f.vm.attention=['License vSphere 8 Enterprise Plus (AB12C-*****-*****-*****-MN90P) expires on 2026-12-15.','Host esx02 <b>x</b> is in maintenance mode.'];
  Object.assign(f.state.vmware,{inventorySerial:2,discoveryPath:'C:\\Reports\\VMware_vc01\\VMware-Discovery-Report.html'});
  await f.page.waitForFunction(()=>document.querySelector('#vmCountHostsSub').textContent==='1 cluster, 2 licenses');assert.equal(await f.page.locator('#vmCountHosts').textContent(),'2');
  await f.page.locator('#vmHostsCard').click();assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'vc01.example.com');assert.equal(await f.page.locator('#vmObjTab-hosts').getAttribute('aria-selected'),'true','the Hosts card opens the inventory\'s hosts');
  assert.equal(await f.page.evaluate(()=>document.activeElement.id),'vmObjTab-hosts');assert.equal(await f.page.locator('#vmDrawerBody tbody tr').count(),2);assert.equal(await f.page.locator('#vmDrawerBody b').count(),0,'names are text');
  assert((await f.page.locator('#vmDrawerBody tbody tr').nth(1).textContent()).includes('maintenance mode'));
  await f.page.locator('#vmObjTab-summary').click();assert.equal(await f.page.locator('#vmHostsWatch li').count(),2);assert.equal(await f.page.locator('#vmHostsWatch b').count(),0,'notes are text');
  await f.page.locator('#vmObjTab-licenses').click();assert.equal(await f.page.locator('#vmDrawerBody tbody tr').count(),2,'every license');
  await f.page.locator('#vmOpenDiscovery').click();await f.page.waitForTimeout(200);assert.deepEqual(f.opens,['vmwarediscovery']);
  assert.equal(await f.page.locator('#vmInvTree li.vm-inv-item.off .vm-inv-label',{hasText:'esx02'}).textContent(),'esx02 <b>x</b>','a host in maintenance mode is dimmed');assert.equal(await f.page.locator('#vmInvTree b').count(),0);
  await openTree(f,'Prod-Cluster');assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Cluster');
  const facts=await f.page.locator('#vmDrawerBody').textContent();assert(facts.includes('High availabilityOn')&&facts.includes('DRSOn')&&facts.includes('vSphere 8 Enterprise Plus'),facts);
  await f.page.locator('#vmObjTab-configure').click();const licRow=await f.page.locator('#vmDrawerBody .vm-drawer-section',{hasText:'Licensing'}).locator('tbody tr').textContent();assert(licRow.includes('AB12C-*****-*****-*****-MN90P')&&licRow.includes('4 / 8 cpuPackage')&&licRow.includes('2026-12-15'),licRow);
  await openTree(f,'esx01.example.com');const kv=await f.page.locator('#vmDrawerBody').textContent();
  assert(kv.includes('SVC1234')&&kv.includes('8.0.2 build 22380479')&&kv.includes('192.0.2.21')&&kv.includes('vSphere 8 Enterprise Plus')&&kv.includes('health yellow')&&kv.includes('Host hardware sensor <b>warning</b>'),kv);
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmInv').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-hosts-1440x1000.png'});
  await f.page.locator('#vmObjTab-monitor').click();const mon=await f.page.locator('#vmDrawerBody').textContent();assert(mon.includes('Host hardware sensor <b>warning</b>')&&mon.includes('1 of 2 running'),mon);
  await f.page.locator('#vmObjTab-configure').click();const fold=re=>f.page.locator('#vmDrawerBody details > summary').filter({hasText:re}).first().locator('..');
  const hw=fold(/^Hardware and firmware/);await hw.locator('> summary').click();await hw.locator('dl').waitFor();assert((await hw.textContent()).includes('Example Inc. 2.19.1'));
  const net=fold(/^Network/);await net.locator('> summary').click();await net.locator('tbody').first().waitFor();assert((await net.textContent()).includes('10 Gb full'));assert.deepEqual(await net.locator('.vm-link').allTextContents(),['VM-Servers'],'port groups link to their network');
  await f.page.locator('#vmObjTab-summary').click();await f.page.locator('#vmDrawerBody .vm-link',{hasText:'vSphere 8 Enterprise Plus'}).click();assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'License');
  await f.page.locator('#vmObjTab-hosts').click();await f.page.locator('#vmDrawerBody tbody .vm-link',{hasText:'esx01.example.com'}).click();assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Host');assert((await f.page.locator('#vmDrawerBody').textContent()).includes('SVC1234'));
  await f.page.locator('#vmDrawerBody .vm-stat',{hasText:'VMs'}).click();assert.equal(await f.page.locator('#vmObjTab-vms').getAttribute('aria-selected'),'true','a count opens its tab');assert.deepEqual(await f.page.locator('#vmDrawerBody tbody td:first-child .vm-link').allTextContents(),['APP01','LEGACY03']);
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware counts: All VMs matches the list, VMware system VMs are counted as Not moved and can be listed',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);assert(!await f.page.locator('#vmCountSkipCard').isVisible(),'no system VMs, no card');assert.equal(await f.page.locator('#vmCountsNote').textContent(),'');
  const skip=vmFixtureVM('vCLS-0001',{hv:'skip',sc:'skip',nx:'skip',hvFindings:[{severity:'info',code:'vmware-system',message:'vSphere Cluster Services VM. It is not moved.',action:''}],scFindings:[],nxFindings:[],vm:{guestOsRunning:'Other 3.x Linux (64-bit)',cpus:1,memoryMb:128}});
  f.vm.inventory.vms.push(skip);f.state.vmware.inventorySerial=2;await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody tr.vm-row').length===5);
  assert.equal(await f.page.locator('#vmCountAll').textContent(),'5');assert.equal(await f.page.locator('#vmTableNote').textContent(),'5 VMs');assert.equal(await f.page.locator('#vmCountSkip').textContent(),'1');
  const sum=['#vmCountBlocked','#vmCountReview','#vmCountReady','#vmCountSkip'];let total=0;for(const id of sum){total+=Number(await f.page.locator(id).textContent());}assert.equal(total,5,'the cards add up to All VMs');
  assert.equal(await f.page.locator('#vmCountsNote').textContent(),'4 VMs to move; 1 VMware system VM stays behind.');
  await f.page.locator('[data-vmfilter="skip"]').click();assert.deepEqual(await f.page.locator('#vmTableBody tr.vm-row strong').allTextContents(),['vCLS-0001']);assert.equal(await f.page.locator('#vmTableBody tr.vm-row td').nth(7).textContent(),'VMware system VM, not moved.');
  await goTool(f,'movevms');await openVm(f,'vm-vcls-0001');assert.equal(await f.page.locator('#vmPrepareButton').count(),0,'system VMs cannot be prepared');assert.equal(await f.page.locator('#vmObjActions button',{hasText:'Prepare on VMware'}).count(),0);
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware inventory tree: hosts and clusters, VMs and templates, storage and networking views, readiness dots, keyboard, filter, and links that follow the tree',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  assert.deepEqual(await treeLines(f),['1 vc01.example.com','2 DC-East','3 Prod-Cluster','4 esx01.example.com','5 APP01','5 LEGACY03','4 esx02.example.com','5 SQL01','4 esx03.example.com','5 WEB02'],'hosts and clusters open to the VMs');
  assert.deepEqual(await f.page.locator('#vmInvTree li[data-inv-id^="vm:"] .vm-inv-dot').evaluateAll(d=>d.map(x=>x.className)),['vm-inv-dot ready','vm-inv-dot blocked','vm-inv-dot review','vm-inv-dot ready'],'each VM shows its readiness');
  assert(await f.page.locator('#vmInvTree li[data-inv-id="vm:vm-web02"]').evaluate(e=>e.classList.contains('off')),'a powered-off VM is dimmed');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmInv').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-browse-1440x1000.png'});
  await f.page.locator('#vmInvTree li.vm-inv-item',{hasText:'esx01.example.com'}).last().locator('> .vm-inv-row .vm-inv-twisty').click();assert(!(await treeLines(f)).includes('5 APP01'),'the arrow collapses a branch');
  await f.page.locator('[data-inv-view="storage"]').click();assert.deepEqual(await treeLines(f),['1 vc01.example.com','2 DC-East','3 DS-SSD-01','3 DS-NL-02']);
  await openTree(f,'DS-NL-02');assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Datastore');const ds=await f.page.locator('#vmDrawerBody').textContent();assert(ds.includes('esx02.example.com, esx03.example.com')&&ds.includes('8.0 TB'),ds);
  await f.page.locator('#vmObjTab-vms').click();const nl=await f.page.locator('#vmDrawerBody').textContent();assert(nl.includes('SQL01')&&nl.includes('[DS-NL-02] SQL01/SQL01_1.vmdk'),nl);
  await f.page.locator('[data-inv-view="network"]').click();assert.deepEqual(await treeLines(f),['1 vc01.example.com','2 DC-East','3 dvs-prod','4 VM-Servers','4 VM-DMZ']);
  await openTree(f,'VM-DMZ');assert((await f.page.locator('#vmDrawerBody').textContent()).includes('VLAN30'));await f.page.locator('#vmObjTab-vms').click();assert.deepEqual(await f.page.locator('#vmDrawerBody tbody td:first-child .vm-link').allTextContents(),['WEB02']);
  await openTree(f,'dvs-prod');assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Switch');assert.equal(await f.page.locator('#vmObjTab-networks').textContent(),'Port groups2');
  await f.page.locator('[data-inv-view="vms"]').click();assert.deepEqual(await treeLines(f),['1 vc01.example.com','2 DC-East','3 Servers','4 APP01','4 LEGACY03','4 SQL01','4 WEB02']);
  await openTree(f,'Servers');assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Folder');
  await f.page.locator('[data-inv-view="hosts"]').click();await f.page.locator('#vmInvSearch').fill('sql');assert.deepEqual(await treeLines(f),['1 vc01.example.com','2 DC-East','3 Prod-Cluster','4 esx02.example.com','5 SQL01'],'the filter keeps only matches and their parents');
  await openVm(f,'vm-sql01');assert.equal(await f.page.locator('#vmSearch').inputValue(),'','opening a VM keeps the list as it was');assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'SQL01');
  await f.page.locator('#vmDrawerBody .vm-kv .vm-link',{hasText:'DS-NL-02'}).click();assert.equal(await f.page.locator('#vmDrawerKind').textContent(),'Datastore');
  assert.equal(await f.page.locator('[data-inv-view="storage"]').getAttribute('aria-selected'),'true','a datastore link switches to the storage view');assert.equal(await f.page.locator('#vmInvTree li[aria-selected="true"] > .vm-inv-row .vm-inv-label').textContent(),'DS-NL-02');
  await f.page.keyboard.press('Escape');assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'SQL01');
  await f.page.locator('#vmInvSearch').fill('nothing-like-this');assert.equal(await f.page.locator('#vmInvTree').textContent(),'Nothing matches.');
  f.vm.inventory.vms[0].name='APP <b>01</b>';f.vm.inventory.vms[0].id='vm-x';f.state.vmware.inventorySerial=2;await f.page.locator('#vmInvSearch').fill('app');
  await f.page.waitForFunction(()=>document.querySelector('#vmInvTree').textContent.includes('APP <b>01</b>'));assert.equal(await f.page.locator('#vmInvTree b').count(),0,'names are text');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware plan: capacity, network and wave edits survive polls; Suggest waves and Save post the plan; the runbook is written after saving',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'plan');assert(await f.page.locator('#vmPlanContent').isVisible());
  assert((await f.page.locator('#vmSizing').textContent()).includes('Not described'));
  await f.page.locator('#vmCapCores').fill('32');await f.page.locator('#vmCapMemory').fill('512');await f.page.locator('#vmCapStorage').fill('20');await f.page.locator('[aria-label="New network for VM-Servers"]').fill('Servers');await f.page.locator('[aria-label="New VLAN for VM-Servers"]').fill('20');
  await f.page.locator('.vm-wave-table > summary').click();  await f.page.locator('input[data-vm-wave="vm-app01"]').fill('3');await f.page.locator('[aria-label="Notes for APP01"]').fill('Weekend window');
  assert.equal(await f.page.locator('#vmPlanDirtyNote').textContent(),'Unsaved changes.');await f.page.waitForTimeout(1100);
  assert.equal(await f.page.locator('input[data-vm-wave="vm-app01"]').inputValue(),'3','edits survive polls');assert.equal(await f.page.locator('#vmCapCores').inputValue(),'32');
  await f.page.locator('#vmSavePlan').click();await f.page.waitForFunction(()=>document.querySelector('#vmPlanStatus').textContent==='Plan saved.');
  const saved=vmwareCalls(f,'plan')[0].body.plan;assert.equal(saved.capacity.coresPerNode,32);assert.equal(saved.capacity.memoryGbPerNode,512);assert.deepEqual(saved.networks[0],{source:'VM-Servers',sourceVlan:'20',targetName:'Servers',targetVlan:'20'});
  assert.deepEqual(saved.vms[0],{id:'vm-app01',name:'APP01',wave:3,hold:false,exclude:false,notes:'Weekend window',manual:true,why:''});assert((await f.page.locator('#vmSizing').textContent()).includes('Fits'));assert.equal(await f.page.locator('#vmPlanDirtyNote').textContent(),'');
  await f.page.locator('#vmWaveSize').fill('5');await f.page.locator('#vmSuggest').click();await f.page.waitForFunction(()=>/Suggested/.test(document.querySelector('#vmPlanStatus').textContent));
  assert.equal(vmwareCalls(f,'plan')[1].body.suggest,true);assert.equal(vmwareCalls(f,'plan')[1].body.waveSize,5);
  assert.equal(await f.page.locator('#vmWaveSummary').textContent(),'wave 1: 1, wave 2: 1, wave 3: 1, 1 on hold','APP01, placed in wave 3 by hand, keeps its wave');assert(await f.page.locator('[aria-label="Hold LEGACY03"]').isChecked());
  await f.page.locator('#vmWriteRunbook').click();await f.page.waitForFunction(()=>document.querySelector('#vmPlanStatus').textContent==='Wrote the runbook and plan CSV.');
  assert.equal(vmwareCalls(f,'plan').length,3,'the runbook saves the plan first');assert.equal(vmwareCalls(f,'export-plan').length,1);
  await f.page.waitForFunction(()=>!document.querySelector('#vmOpenRunbook').classList.contains('hidden'));await f.page.locator('#vmOpenRunbook').click();await f.page.locator('#vmOpenRunbookDocx').click();await f.page.locator('#vmOpenPlanCsv').click();await f.page.waitForTimeout(200);assert.deepEqual(f.opens,['vmwarerunbook','vmwarerunbookdocx','vmwareplancsv']);
  await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#vmPlanContent').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-plan-1440x1000.png'});
  await f.page.locator('#vmTargetSelect').selectOption('azure');await f.page.waitForFunction(()=>document.querySelector('#vmCapacityTitle').textContent==='Cloud quota');await f.page.waitForFunction(()=>/Check quota/.test(document.querySelector('#vmSizing').textContent));assert(!await f.page.locator('#vmCapCores').isVisible(),'no cluster fields for a cloud target');
  await f.page.locator('#vmTargetSelect').selectOption('physical');await f.page.waitForFunction(()=>document.querySelector('#vmCapacityTitle').textContent==='Servers needed');
  await f.page.locator('#vmTargetSelect').selectOption('hyperv');await f.page.waitForFunction(()=>document.querySelector('#vmCapacityTitle').textContent==='New cluster size');assert(await f.page.locator('#vmCapCores').isVisible());
  f.rejectVmware('plan','Wave numbers go from 0 to 99.');await f.page.locator('#vmSavePlan').click();await f.page.waitForFunction(()=>document.querySelector('#vmPlanStatus').classList.contains('error'));assert.equal(await f.page.locator('#vmPlanStatus').textContent(),'Wave numbers go from 0 to 99.');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Rolling conversion: choosing Reuse the existing hosts fills the cluster, suggests stages and every stage, wave and value stays editable',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'plan');assert.equal(await f.page.locator('#vmScenarios input[type=radio]').count(),2);
  assert(await f.page.locator('#vmScenarios input[data-scenario="new"]').isChecked(),'new hardware is the default');assert(!await f.page.locator('#vmStagesSection').isVisible());
  await f.page.locator('#vmScenarios input[data-scenario="rolling"]').check();await f.page.waitForFunction(()=>document.querySelectorAll('#vmStages .vm-stage').length===3);
  let call=vmwareCalls(f,'plan').at(-1).body;assert.equal(call.plan.scenario,'rolling');assert.equal(call.suggestStages,true);assert.equal(call.keepWaves,true);
  assert.equal(await f.page.locator('#vmCapNodes').inputValue(),'3','the cluster size comes from the hosts');assert.equal(await f.page.locator('#vmCapMemory').inputValue(),'512');assert(await f.page.locator('#vmCapAuto').isChecked());
  assert.equal(await f.page.locator('#vmRollingHosts tr').count(),3);assert((await f.page.locator('#vmRollingStorage').textContent()).includes('Shared LUN'));
  assert((await f.page.locator('#vmStages .vm-stage').first().textContent()).includes('no host is free for a failure (N+1)'));assert.equal(await f.page.locator('select[data-stage-host="0"]').inputValue(),'esx03.example.com');
  // Reorder, change a wave and a host, add a move-only stage, remove one, untick a LUN and type a size.
  await f.page.locator('[aria-label="Move stage 2 up"]').click();assert.equal(await f.page.locator('select[data-stage-host="0"]').inputValue(),'esx01.example.com');
  await f.page.locator('input[data-stage-wave="2"]').fill('7');await f.page.locator('#vmAddStage').click();assert.equal(await f.page.locator('#vmStages .vm-stage').count(),4);
  assert.equal(await f.page.locator('select[data-stage-host="3"]').inputValue(),'');assert(await f.page.locator('input[data-stage-first="3"]').isDisabled(),'a move-only stage always moves first');
  await f.page.locator('[aria-label="Remove stage 4"]').click();await f.page.locator('[aria-label="Reuse DS-SSD-01"]').uncheck();
  await f.page.locator('#vmCapMemory').fill('384');assert(!await f.page.locator('#vmCapAuto').isChecked(),'typing a size stops the automatic fill');
  assert.equal(await f.page.locator('#vmStagesSummary').textContent(),'Save the plan to check the stages again.');
  await f.page.locator('#vmSavePlan').click();await f.page.waitForFunction(()=>document.querySelector('#vmPlanStatus').textContent==='Plan saved.');
  call=vmwareCalls(f,'plan').at(-1).body.plan;assert.deepEqual(call.rolling.stages.map(x=>[x.host,x.wave]),[['esx01.example.com',2],['esx03.example.com',1],['esx02.example.com',7]]);
  assert.equal(call.rolling.autoCapacity,false);assert.equal(call.capacity.memoryGbPerNode,384);assert.equal(call.storage.find(x=>x.source==='DS-SSD-01').reuse,false);
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmStages .vm-stage-head .run-chip').length===3);
  await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#vmStagesSection').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-rolling-1440x1000.png'});
  // Build Hyper-V hosts is drafted from the same stages.
  await f.page.locator('#vmRollingBuild').click();await f.page.waitForFunction(()=>document.querySelector('[data-tool="hvbuild"]').getAttribute('aria-pressed')==='true');
  await f.page.waitForTimeout(300);const draft=vmwareCalls(f,'hvbuild/suggest').at(-1).body;assert.equal(draft.reuse,true);assert.equal(draft.cluster,'Prod-Cluster');
  // Back to new hardware: the stages hide and the plan says so.
  await goTool(f,'plan');await f.page.locator('#vmScenarios input[data-scenario="new"]').check();await f.page.waitForTimeout(300);
  assert.equal(vmwareCalls(f,'plan').at(-1).body.plan.scenario,'new');assert(!await f.page.locator('#vmStagesSection').isVisible());
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A cut-over VM with no fix-up result says so, offers Fix up now, and its Log never sits on Loading',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p9',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{fixUp:true},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-app01',name:'APP01',wave:1,state:'done',seeded:true,failures:0,hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',cutOver:'2026-11-28T08:45:00Z',
    notes:["The old VM's 1 network adapter(s) were set to not connect.",'Fixing up APP01 once Windows has started (IP settings, hidden adapters, disks, VMware Tools, activation).']}]}];
  await vmwareConnected(f);f.state.vmware.fixups=[];
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane .vm-track');
  const row=f.page.locator('#mpPane');
  const text=await row.textContent();
  assert(!text.includes('once Windows has started'),'the stale started note is gone');assert(text.includes('network adapter(s) were set to not connect'),'other notes stay');
  assert(text.includes('No fix-up result')&&!/Done\./.test(text),text);
  assert.equal(await row.locator('.vm-track-step').last().getAttribute('class'),'vm-track-step todo','Fixed up is not lit without a result');
  // One headline and one checklist: each step names its own action, Details holds the rest.
  assert.equal(await row.locator('[data-ac-step="fixup"]').getAttribute('data-ac-state'),'todo');
  assert.equal(await row.locator('[data-ac-step="fixup"] button').count(),1,'one action per step');
  assert(!await row.locator('details.ac-details').evaluate(d=>d.open),'Details starts closed');
  assert.equal(await row.locator('.ac-steps button.primary-button').count(),1,'one primary next action');
  await row.locator('details.ac-details > summary').click();
  await row.locator('[data-vm-fixup-run="APP01"]').click();
  await f.page.waitForFunction(()=>true);await f.page.waitForTimeout(200);
  const run=vmwareCalls(f,'guest-auto/run').at(-1);assert(run&&run.body.vm==='APP01'&&run.body.hyperVId==='4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',JSON.stringify(run));
  // A failed fix-up lights the step as failed in the plan, the same as All jobs and servers.
  f.state.vmware.fixups=[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'',via:'PowerShell Direct on this host',state:'failed',message:'APP01 was not fixed up.',started:'2026-11-28T08:45:00Z'}];
  await f.page.waitForFunction(()=>{const r=document.querySelector('#mpPane');const s=r&&r.querySelectorAll('.vm-track-step');return s&&s.length&&s[s.length-1].classList.contains('failed');});
  // Mark as fixed up sits on the failed step itself, not only under Details, and records work done by hand.
  await row.locator('[data-ac-step="fixup"][data-ac-state="fail"] [data-vm-fixup-mark="APP01"]').waitFor();assert.equal(await row.locator('[data-vm-fixup-mark="APP01"]').count(),1,'one Mark as fixed up');
  await row.locator('[data-ac-step="fixup"] [data-vm-fixup-mark="APP01"]').click();await f.page.waitForTimeout(200);
  const mark=vmwareCalls(f,'guest-auto/mark').at(-1);assert(mark&&mark.body.vm==='APP01'&&mark.body.hyperVId==='4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',JSON.stringify(mark));
  f.state.vmware.fixups=[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'',via:'by hand',state:'done',message:'Marked as fixed up by hand on 2026-11-28 12:00.',started:'2026-11-28T08:45:00Z'}];
  await f.page.waitForFunction(()=>{const r=document.querySelector('#mpPane');const s=r&&r.querySelectorAll('.vm-track-step');return s&&s.length&&s[s.length-1].classList.contains('done')&&!r.querySelector('[data-vm-fixup-mark]')&&r.textContent.includes('Marked as fixed up by hand');});
  // Once fixed up, an old VM that could not be renamed yet offers Rename the old VM.
  f.state.vmware.fixups[0].steps=[{step:'Old VM',status:'warning',message:'The old VM was not renamed MIGRATED - DO NOT POWER ON yet: sign in to vc01.example.com in Discovery, then use Rename the old VM.'}];
  await row.locator('[data-vm-fixup-rename="APP01"]').click();await f.page.waitForTimeout(200);
  const ren=vmwareCalls(f,'guest-auto/rename-source').at(-1);assert(ren&&ren.body.vm==='APP01',JSON.stringify(ren));
  // A VM with no log file shows the reason, not Loading.
  await f.page.evaluate(()=>{const b=document.createElement('button');b.setAttribute('data-vm-log','EMPTY01');document.body.appendChild(b);b.click();b.remove();});
  await f.page.waitForFunction(()=>document.querySelector('#vmLogText').textContent.includes('Nothing has been logged for EMPTY01'));
  await f.page.locator('#vmLogClose').click();
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A SQL Server whose maximum memory is above its smaller new VM is offered Set it to a safe value in its checklist and role checks',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p7',name:'Wave 1',server:'vc01.example.com',settings:{fixUp:true},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-sql01',name:'SQL01',wave:1,state:'done',seeded:true,failures:0,roles:['sql'],hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',cutOver:'2026-12-02T08:45:00Z'}]}];
  await vmwareConnected(f);
  f.state.vmware.fixups=[{vm:'SQL01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'HV02',via:'PowerShell Direct',state:'done',message:'Fixed up.',started:'2026-12-02T08:50:00Z',finished:'2026-12-02T08:55:00Z'}];
  f.state.vmware.roleChecks=[{vm:'SQL01',roles:['sql'],state:'warning',message:'SQL Server came up on SQL01, with 1 item to look at.',started:'2026-12-02T09:00:00Z',finished:'2026-12-02T09:05:00Z',checks:[
   {role:'sql',name:'MSSQLSERVER: service',state:'pass',expected:'Running',found:'Running'},
   {role:'sql',name:'MSSQLSERVER: maximum memory',state:'warn',expected:"at most 47.5 GB of the VM's 53 GB",found:'60 GB',why:'The limit is above what this VM can give SQL Server and still leave Windows enough, so Windows may run short of memory under load. Set it to 47.5 GB.',fix:{kind:'sqlmemory',instance:'MSSQLSERVER',fromMB:61440,toMB:48640,label:'Set it to 47.5 GB'}}]}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane [data-ac="SQL01"]');
  const btn=f.page.locator('#mpPane [data-rc-fix="SQL01"]');await btn.waitFor();assert.equal(await btn.textContent(),'Set it to 47.5 GB');
  await btn.click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  assert((await dialog.innerText()).includes('60 GB'),'the dialog says the value now');
  await f.page.locator('#migrateConfirmInput').fill('SQL01');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.roleCalls.some(c=>c.body.action==='sqlmemory');i++){await f.page.waitForTimeout(100);}
  const c=f.roleCalls.find(c=>c.body.action==='sqlmemory');assert(c&&c.body.vm==='SQL01'&&c.body.instance==='MSSQLSERVER'&&c.body.toMB===48640&&c.body.confirm==='SQL01',JSON.stringify(c&&c.body));
  // Without a sysadmin login the fix restarts SQL Server, and the dialog says so.
  await f.page.waitForSelector('#migrateDialog',{state:'hidden'});
  const k=f.state.vmware.roleChecks[0].checks[1];k.found='not read (no SQL Server login)';k.fix=Object.assign({},k.fix,{fromMB:0,label:'Set it to 47.5 GB (restarts SQL Server)',restart:true,mode:'lower'});
  const rbtn=f.page.locator('#mpPane [data-rc-fix="SQL01"]');await f.page.waitForFunction(()=>{const b=document.querySelector('#mpPane [data-rc-fix="SQL01"]');return b&&/restarts SQL Server/.test(b.textContent);});
  await rbtn.click();await dialog.waitFor({state:'visible'});const dt=await dialog.innerText();
  assert(dt.includes('single-user mode')&&dt.includes('other computer is connected')&&dt.includes('started normally again'),dt);
  await f.page.locator('#migrateDialogCancel').click();
 }finally{await f.close();}});
 await check('A running SQL Server check shows its step, the try count, how long it has run and when it gives up, in the row and the details',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p7',name:'Wave 1',server:'vc01.example.com',settings:{fixUp:true},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-sql01',name:'SQL01',wave:1,state:'done',seeded:true,failures:0,roles:['sql'],hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',cutOver:'2026-12-02T08:45:00Z'}]}];
  await vmwareConnected(f);
  f.state.vmware.fixups=[{vm:'SQL01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'HV02',via:'PowerShell Direct',state:'done',message:'Fixed up.',started:'2026-12-02T08:50:00Z',finished:'2026-12-02T08:55:00Z'}];
  const started=new Date(Date.now()-150000).toISOString(),next=new Date(Date.now()+40000).toISOString(),dead=new Date(Date.now()+1050000).toISOString();
  f.state.vmware.roleChecks=[{vm:'SQL01',roles:['sql'],state:'waiting',step:'wait',tries:2,maxTries:21,started:started,stepAt:started,nextAt:next,deadline:dead,waiting:['MSSQLSERVER: databases: Still recovering: Dental (RECOVERING)'],
   message:'Still starting on SQL01 (MSSQLSERVER: databases: Still recovering: Dental (RECOVERING)). Try 2 of up to 21; the next try is at 9:01 AM. If it is still not up at 9:18 AM, the checks stop and report it as failed, with Roll back ready.'}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane [data-ac="SQL01"]');
  // The row: a moving bar, the try count and a few words.
  await f.page.waitForSelector('#mpRows [data-rc-row="SQL01"]');
  assert.equal(await f.page.locator('#mpRows [data-rc-row="SQL01"]').textContent(),'Waiting for SQL Server');
  assert.equal(await f.page.locator('#mpRows [data-rc-row-tries="SQL01"]').textContent(),'Try 2 of 21');
  assert(await f.page.locator('#mpRows tr[data-dp-id] .dp-bar.busy').count()===1,'the row has a moving bar');
  // The headline and the checklist say what runs, and the details give the times and what is still starting.
  assert.equal(await f.page.locator('#mpPane [data-ac-step="roles"]').getAttribute('data-ac-state'),'run');
  assert((await f.page.locator('#mpPane [data-ac-step="roles"] .ac-text').textContent()).startsWith('Still starting on SQL01'));
  const pr=f.page.locator('#mpPane [data-rc-progress="SQL01"]');await pr.waitFor();const pt=await pr.innerText();
  assert(/Try 2 of 21/.test(pt)&&/next try/.test(pt)&&/gives up/.test(pt)&&/running 2 min/.test(pt),pt);
  assert((await f.page.locator('#mpPane [data-rc-waiting="SQL01"]').textContent()).includes('Dental (RECOVERING)'));
  assert(await f.page.locator('#mpPane [data-check-now="rolecheck:SQL01"]').isVisible(),'Check now stays on the row');
  await layoutAt(f,'running role check');
  // All jobs and servers shows the same progress in its row.
  f.servers.rows=[{key:'plan:p7|vm-sql01',kind:'plan',plan:'p7',vm:'vm-sql01',name:'SQL01',method:'Migration plan',state:'cutover',stateText:'Cut over',percent:-1,lagSeconds:-1,actions:[]}];
  await goTool(f,'servers');await f.page.waitForSelector('#asRows [data-rc-row="SQL01"]');
  assert.equal(await f.page.locator('#asRows [data-rc-row-tries="SQL01"]').textContent(),'Try 2 of 21');
  // Windows refuses the account: the step asks for another one right there and offers Mark as checked by hand.
  f.state.vmware.roleChecks=[{vm:'SQL01',roles:['sql'],state:'account',refusedUser:'.\\Administrator',started:started,finished:new Date().toISOString(),message:'Windows in SQL01 refused the guest administrator account .\\Administrator, so its roles were not checked. Enter an account that is an administrator in SQL01 here, then use Run the role checks.'}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane [data-rc-account="SQL01"] input[type=password]');
  assert(!(await f.page.locator('#mpRows [data-rc-row="SQL01"]').count()),'no progress once it stopped');
  await f.page.locator('#mpPane [data-ac-step="roles"] [data-rc-mark="SQL01"]').click();
  const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  await f.page.locator('#migrateConfirmInput').fill('SQL01');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.roleCalls.some(c=>c.body.action==='markByHand');i++){await f.page.waitForTimeout(100);}
  const m=f.roleCalls.find(c=>c.body.action==='markByHand');assert(m&&m.body.vm==='SQL01'&&m.body.confirm==='SQL01',JSON.stringify(m&&m.body));
  // Windows never answered: Couldn't check in amber, with Check again and Mark as checked by hand, and Roll back is not put forward.
  f.state.vmware.roleChecks=[{vm:'SQL01',roles:['sql'],state:'unreached',started:started,finished:new Date().toISOString(),message:"Couldn't check SQL Server on SQL01: Windows in the VM did not answer (the virtual machine could not be found). This is not a failed check; nothing is known to be wrong. Use Check again once the VM is running, or Mark as checked by hand.",checks:[{name:'Reach Windows',state:'fail',expected:'Windows answers',found:'The virtual machine could not be found'}]}];
  await f.page.waitForFunction(()=>{const h=document.querySelector('#mpPane [data-ac-head]');return h&&h.getAttribute('data-ac-short')==="Couldn't check";});
  assert.equal(await f.page.locator('#mpPane [data-ac-step="roles"]').getAttribute('data-ac-state'),'warn');
  assert.equal(await f.page.locator('#mpPane [data-ac-head]').getAttribute('data-ac-head'),'warning');
  assert.equal(await f.page.locator('#mpPane [data-ac-head]').getAttribute('data-ac-short'),"Couldn't check");
  assert.equal((await f.page.locator('#mpPane [data-ac-step="roles"] [data-ac-rolecheck="SQL01"]').textContent()).trim(),'Check again');
  assert(await f.page.locator('#mpPane [data-ac-step="roles"] [data-rc-mark="SQL01"]').isVisible(),'Mark as checked by hand on the step');
  assert(!(await f.page.locator('#mpPane [data-ac-rolerollback]').count()),'no Roll back for a VM that did not answer');
  assert(!(await f.page.locator('#mpPane .ac-steps .primary-button',{hasText:'Roll back'}).count()),'Roll back is not the primary button');
  assert((await f.page.locator('#mpRows').innerText()).includes("Couldn't check"),'the row says Couldn\'t check');
  await layoutAt(f,'role check could not reach Windows');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A SQL Server VM is checked on its test VM before its cutover: the row and details show the check, and an untested cutover waits with nothing changed',async()=>{const f=await fixture(browser);try{
  const started=new Date(Date.now()-90000).toISOString(),next=new Date(Date.now()+30000).toISOString(),dead=new Date(Date.now()+1100000).toISOString();
  f.plans.plans=[{id:'p8',name:'Wave 2',server:'vc01.example.com',settings:{fixUp:true},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:1,testing:1,scheduled:0,done:0,failed:0},vms:[
   {id:'vm-sql02',name:'SQL02',wave:1,state:'testing',seeded:true,failures:0,roles:['sql'],test:{name:'SQL02-TEST',vmId:'7a1c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a'},testCheck:{testVM:'SQL02-TEST',state:'waiting',started:started}},
   {id:'vm-sql03',name:'SQL03',wave:1,state:'ready',seeded:true,failures:0,roles:['sql'],gate:{checkedAt:'2026-12-02T09:00:00Z',test:true,blocks:['SQL03 is a SQL Server and has not been checked on a test VM. Use Test, let its SQL Server checks pass, then End test, or cut over without the checks.']}}]}];
  await vmwareConnected(f);
  f.state.vmware.roleChecks=[{vm:'SQL02-TEST',roles:['sql'],state:'waiting',step:'wait',tries:2,maxTries:21,started:started,stepAt:started,nextAt:next,deadline:dead,waiting:['MSSQLSERVER: service: Starting'],message:'Still starting on SQL02-TEST (MSSQLSERVER: service: Starting).'}];
  await goTool(f,'plans');
  await f.page.waitForSelector('#mpRows [data-rc-row="SQL02-TEST"]');
  assert.equal(await f.page.locator('#mpRows [data-rc-row-tries="SQL02-TEST"]').textContent(),'Try 2 of 21');
  await f.page.locator('#mpRows tr[data-dp-id] td:nth-child(2)',{hasText:'SQL02'}).first().click();
  const box=f.page.locator('#mpPane [data-mp-testcheck="vm-sql02"]');await box.waitFor();
  assert(/SQL Server on the test VM/.test(await box.innerText()),await box.innerText());
  // The checks finish with SQL Server not up: the row says so and offers to run them again.
  f.state.vmware.roleChecks=[{vm:'SQL02-TEST',roles:['sql'],state:'failed',started:started,finished:new Date().toISOString(),message:'Needs attention: role checks failed on SQL02-TEST (MSSQLSERVER: databases).',checks:[{name:'MSSQLSERVER: databases',state:'fail',expected:'Every database online',found:'Dental: RECOVERY_PENDING'}]}];
  f.plans.plans[0].vms[0].testCheck={testVM:'SQL02-TEST',state:'failed',message:'Needs attention: role checks failed on SQL02-TEST (MSSQLSERVER: databases).'};
  await f.page.waitForFunction(()=>{const r=[...document.querySelectorAll('#mpRows .dp-hint')].map(x=>x.textContent);return r.includes('Test checks failed');});
  await f.page.locator('#mpPane [data-mp-testchecks="vm-sql02"]').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='testChecks');i++){await f.page.waitForTimeout(100);}
  const tc=f.planCalls.find(c=>c.body.action==='testChecks');assert(tc&&tc.body.id==='p8'&&tc.body.vmIds[0]==='vm-sql02',JSON.stringify(tc&&tc.body));
  // A cutover without a tested copy waited: it says so, with Cut over without the checks and no old-server check.
  await f.page.locator('#mpRows tr[data-dp-id] td:nth-child(2)',{hasText:'SQL03'}).first().click();
  const g=f.page.locator('#mpPane [data-mp-gate-test="vm-sql03"]');await g.waitFor();
  assert(/waiting for a tested copy/.test(await g.innerText()));
  assert(await g.locator('[data-mp-nochecks="vm-sql03"]').isVisible());
  assert.equal(await f.page.locator('#mpPane [data-mp-gatecheck="vm-sql03"]').count(),0);
  assert(await f.page.locator('#mpRows .dp-hint',{hasText:'Cutover waiting for a tested copy'}).count()===1);
  await layoutAt(f,'test VM checks');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A cut-over VM is one headline, one checklist with one named action per step, and one Details fold, in Migration plans and All jobs and servers',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p7',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{fixUp:true,cluster:true,node:'HV02'},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-app01',name:'APP01',wave:1,state:'done',seeded:true,failures:0,hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',cutOver:'2026-11-28T08:45:00Z',
    notes:['Created on HV02.','No guest administrator account was entered, so the new VM was not fixed up. Enter one in Move VMs and use Fix up now, or use Prepare and fix up.','CLUSTER-ROLE-ADDED'],
    verify:{passed:true,summary:'Passed: every chunk of 200 GB on 1 disk matches its record.',report:'C:\\Reports\\APP01.html'},
    oldVM:{checked:'2026-11-29T04:00:00Z',name:'MIGRATED - DO NOT POWER ON - APP01',powerState:'poweredOff',lines:[{text:'The old VM is powered off and called MIGRATED - DO NOT POWER ON - APP01.'},{text:'Its network adapters are set to not connect.'}]},
    ha:{state:'added',group:'APP01',owner:'HV02',cluster:'CL01',status:'Online',at:'2026-11-29T04:00:00Z'}}]}];
  await vmwareConnected(f);
  f.state.vmware.fixups=[{vm:'APP01',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',host:'HV02',via:'Offline from the Hyper-V host',state:'waiting',message:'APP01 is starting; the fix-up runs before anyone signs in.',started:new Date(Date.now()-180000).toISOString()}];
  f.state.targetCheckpoints=[{id:'tc9',vm:'APP01',name:'Before first start (Server Inventory and Migration Manager)',state:'kept',created:'2026-11-28T08:46:00Z',removeAfter:'2026-12-01T08:46:00Z',host:'HV02'}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane [data-ac="APP01"]');
  const row=f.page.locator('#mpPane');
  await f.page.waitForFunction(()=>{const x=document.querySelector('#mpPane [data-ac-step="fixup"]');return x&&x.getAttribute('data-ac-state')==='run';});
  assert.equal(await row.locator('[data-ac-head]').textContent(),'Moved to Hyper-V (HV02). Finishing setup…');
  assert.deepEqual(await row.locator('[data-ac-step]').evaluateAll(l=>l.map(x=>x.getAttribute('data-ac-step')+':'+x.getAttribute('data-ac-state'))),['copy:ok','oldvm:ok','ha:ok','fixup:run']);
  const vis=await row.evaluate(r=>{const out=[];r.querySelectorAll('button').forEach(b=>{if(b.offsetParent&&!b.closest('details:not([open]) > :not(summary)')){out.push(b.textContent);}});return out;});
  assert(!vis.includes('Check again'),'no unlabelled Check again: '+vis.join(', '));
  assert.equal(vis.filter(t=>/Check/.test(t)&&t!=='Check now').length,0,'rechecks wait under Details: '+vis.join(', '));
  // A step that waits keeps its one Check now on its row (rule 136).
  assert.equal(vis.filter(t=>t==='Check now').length,1,'the waiting fix-up has Check now: '+vis.join(', '));
  const text=await row.evaluate(r=>r.innerText);
  assert(!text.includes('No guest administrator account was entered'),'the stale note is gone once a fix-up runs');
  assert(!text.includes('CLUSTER-ROLE-ADDED')&&!text.includes('Created on HV02.'),text);
  await layoutAt(f,'cut-over plan row');
  await row.locator('details.ac-details > summary').click();
  for(const b of ['Check the old VM again','Check the cluster again','Go back to it…','Open the verification report','Open Prepare and fix up']){assert(await row.getByRole('button',{name:b}).isVisible(),b);}
  await layoutAt(f,'cut-over plan row with Details');
  await f.page.setViewportSize({width:1440,height:1000});await row.evaluate(r=>r.scrollIntoView({block:'start'}));await f.page.screenshot({path:out+'/cutover-row-1440x1000.png'});
  // The fix-up fails: one step needs you, and its action is the primary button.
  f.state.vmware.fixups[0]=Object.assign({},f.state.vmware.fixups[0],{state:'failed',message:'APP01 was not fixed up: the guest account was refused.'});
  await f.page.waitForFunction(()=>{const x=document.querySelector('#mpPane [data-ac-step="fixup"]');return x&&x.getAttribute('data-ac-state')==='fail';});
  assert.equal(await row.locator('[data-ac-head]').textContent(),'Moved to Hyper-V (HV02). One step needs you.');
  assert.equal(await row.locator('.ac-steps .primary-button').textContent(),'Fix up without an account…');
  // All jobs and servers shows the same checklist.
  f.servers.rows=[{key:'plan:p7|vm-app01',kind:'plan',plan:'p7',vm:'vm-app01',name:'APP01',method:'Migration plan',state:'cutover',stateText:'Cut over',percent:-1,lagSeconds:-1,actions:[],
   consoles:[{label:'New VM',target:{platform:'hyperv',id:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',name:'APP01',host:'HV02'}}]}];
  await goTool(f,'servers');await f.page.waitForSelector('#asPane [data-ac="APP01"]');
  assert.deepEqual(await f.page.locator('#asPane [data-ac-step]').evaluateAll(l=>l.map(x=>x.getAttribute('data-ac-step')+':'+x.getAttribute('data-ac-state'))),['copy:ok','oldvm:ok','ha:ok','fixup:fail']);
  // The checklist replaces the messages, never the row's consoles (3.5.1
  // dropped them, so a cut-over VM had no New VM console here).
  await f.page.waitForFunction(()=>Array.prototype.some.call(document.querySelectorAll('#asPane .dp-tasks .dp-task'),b=>b.getAttribute('data-label')==='New VM console'));
  assert.equal(await f.page.locator('#asPane [data-console^="hyperv|4f6c1d6e"]').count(),1,'the New VM console button is in the pane once');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A VM has the same actions in Migration plans, All jobs and servers, Roll back and Discovery (rule 165)',async()=>{const f=await fixture(browser);try{
  const nid='4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a';
  f.plans.plans=[{id:'p7',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{fixUp:true,node:'HV02'},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-app01',name:'APP01',wave:1,state:'done',seeded:true,failures:0,hyperVId:nid,cutOver:'2026-11-28T08:45:00Z',notes:[]}]}];
  await vmwareConnected(f);
  f.state.vmware.rollback={running:'',serial:1,records:[{id:'r1',name:'APP01',method:'plan',plan:'Wave 1',state:'ready',cutoverAt:'2026-11-28T08:45:00Z',planned:[{key:'stop',title:'Shut the new VM down'}],window:'Roll back works while the old VM is kept.',dataWarning:'',source:{kind:'vmware',server:'vc01.example.com',vmId:'vm-app01',name:'APP01'},new:{kind:'hyperv',id:nid,name:'APP01',host:'HV02'}}]};
  f.servers.rows=[{key:'plan:p7|vm-app01',kind:'plan',plan:'p7',vm:'vm-app01',name:'APP01',method:'Migration plan',state:'cutover',stateText:'Cut over',percent:-1,lagSeconds:-1,actions:[],
   consoles:[{label:'New VM',target:{platform:'hyperv',id:nid,name:'APP01',host:'HV02'}}]}];
  const ids=async sel=>{await f.page.waitForTimeout(150);return (await f.page.locator(sel+' [data-va]').evaluateAll(l=>l.map(x=>x.getAttribute('data-va')))).filter((x,i,a)=>a.indexOf(x)===i).sort();};
  const views={};
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane [data-va="open-rollback"],#mpPane[id=rbPane] [data-va="open-plans"]',{state:'attached'});await f.page.waitForSelector('#mpPane [data-va="rollback"]',{state:'attached'});views.plans=await ids('#mpPane');
  await goTool(f,'servers');await f.page.waitForSelector('#asPane [data-va="open-rollback"],#asPane[id=rbPane] [data-va="open-plans"]',{state:'attached'});await f.page.waitForSelector('#asPane [data-va="rollback"]',{state:'attached'});views.servers=await ids('#asPane');
  assert.equal(await f.page.locator('#asPane [data-console^="hyperv|'+nid+'"]').count(),1,'the New VM console is drawn once');
  await goTool(f,'rollback');await f.page.waitForSelector('#rbPane [data-va="open-rollback"],#rbPane[id=rbPane] [data-va="open-plans"]',{state:'attached'});await f.page.waitForSelector('#rbPane [data-va="rollback"]',{state:'attached'});views.rollback=await ids('#rbPane');
  await goTool(f,'environment');await openVm(f,'vm-app01');await f.page.waitForSelector('#vmObjActions [data-va="open-rollback"],#vmObjActions[id=rbPane] [data-va="open-plans"]',{state:'attached'});await f.page.waitForSelector('#vmObjActions [data-va="rollback"]',{state:'attached'});views.discovery=await ids('#vmObjActions');
  const shared=['console-new','console-source','log','rollback'];
  for(const [view,got] of Object.entries(views)){
   assert.deepEqual(got.filter(x=>!x.startsWith('open-')),shared,view+' lists the shared actions: '+got.join(', '));
   assert.deepEqual(got.filter(x=>x.startsWith('open-')),['open-discovery','open-plans','open-rollback','open-servers'].filter(x=>x!=='open-'+view),view+' opens the VM in every other view');
  }
  // The Tasks column of each pane lists them.
  await goTool(f,'servers');await f.page.waitForFunction(()=>['New VM console','Source console','Log','Open plan','Open in Roll back','Open in Discovery'].every(l=>Array.prototype.some.call(document.querySelectorAll('#asPane .dp-tasks .dp-task'),b=>b.getAttribute('data-label')===l)));
  // Open in Migration plans shows the VM picked in its plan.
  assert.equal(await f.page.locator('#asPane .dp-tasks .dp-task[data-label="Open in Migration plans"]').count(),0,'Open plan is the one way to the plan here');
  await f.page.locator('#asPane .dp-tasks .dp-task[data-label="Open plan"]').click();
  await f.page.waitForFunction(()=>{const p=document.getElementById('mpPane');return p&&p.offsetParent&&/APP01/.test(p.textContent);});
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A cut-over VM shows its old VM as vCenter has it now, not the stale cutover notes, and offers Disconnect and rename now',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p8',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{disconnectSource:true},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-app01',name:'APP01',wave:1,state:'done',seeded:true,failures:0,hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',cutOver:'2026-11-28T08:45:00Z',
    notes:['CLUSTER-ROLE-ADDED',"The old VM's network adapters were not disconnected: the VM is not powered off; its adapters were not changed.",'The old VM was not renamed: the VM is not powered off; it was not renamed.'],
    oldVM:{checked:'2026-11-29T04:00:00Z',name:'MIGRATED - DO NOT POWER ON - APP01',powerState:'poweredOff',pending:true,fix:"Disconnect the old VM's network now",lines:[{text:'The old VM is powered off and called MIGRATED - DO NOT POWER ON - APP01.'},{text:'Its 1 network adapter(s) still connect when it starts.',warn:true}]}}]}];
  await vmwareConnected(f);f.state.vmware.fixups=[];
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane [data-ac-step="oldvm"]');
  const row=f.page.locator('#mpPane');const text=await row.textContent();
  assert(!text.includes('was not renamed')&&!text.includes('were not disconnected'),'the stale cutover notes are gone: '+text);
  assert(!text.includes('CLUSTER-ROLE-ADDED')&&text.includes('called MIGRATED - DO NOT POWER ON - APP01'),'raw cluster markers stay hidden (the HA box shows the state): '+text);
  assert.equal(await row.locator('[data-ac-step="oldvm"]').getAttribute('data-ac-state'),'warn');
  assert.equal(await row.locator('text=Check again').count(),0,'no unlabelled Check again');
  await row.locator('[data-ac-oldvm="APP01"]').click();
  const tick=f.page.locator('#migrateDialog [type=checkbox]');if(await tick.count()&&await tick.first().isVisible()){await tick.first().check();}
  const go=f.page.locator('#migrateDialog button.primary-button');if(await go.count()&&await go.first().isVisible()){await go.first().click();}
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='oldvm');i++){await f.page.waitForTimeout(100);}
  const call=f.planCalls.find(c=>c.body.action==='oldvm');assert(call&&call.body.id==='p8'&&call.body.vmIds[0]==='vm-app01',JSON.stringify(f.planCalls.map(c=>c.body)));
  await row.locator('details.ac-details > summary').click();await row.locator('[data-mp-oldcheck="vm-app01"]').click();for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='checkOldVM');i++){await f.page.waitForTimeout(100);}
  assert(f.planCalls.some(c=>c.body.action==='checkOldVM'),'Check again reads it again');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Move VMs selection: select-all takes only the VMs shown, hidden selected VMs are counted and named, and VMs already moved are flagged and left out',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p0',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[{id:'vm-web02',name:'WEB02',wave:1,state:'done',seeded:true,failures:0}]}];
  await vmwareConnected(f);
  f.vm.inventory.vms[0].name='APP01 - MIGRATED! Do not power on';f.vm.inventory.vms[0].readiness[0]=Object.assign({},f.vm.inventory.vms[0].readiness[0],{status:'review',findings:[{severity:'warning',code:'already-moved',message:"The VM's name says it was already migrated or retired.",action:'Exclude it.'}]});f.state.vmware.inventorySerial=2;
  await goTool(f,'movevms');await f.page.locator('#vmObjTab-vms').click();await f.page.waitForFunction(()=>/MIGRATED/.test(document.querySelector('#vmTableBody').textContent));
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody input[data-vm-pick]').length===4);
  await f.page.waitForFunction(()=>/Already cut over by the migration plan Wave 1/.test(document.querySelector('#vmTableBody').textContent));
  assert((await f.page.locator('#vmTableBody tr[data-vm-id="vm-app01"] .vm-moved').textContent()).includes('already migrated'),'a name that says migrated is flagged');
  await f.page.locator('#vmPickShown').check();
  assert.equal(await f.page.locator('#vmListBulk .vm-bulk-count').textContent(),'2 VMs selected','select-all leaves out VMs already moved');
  assert(!(await f.page.locator('#vmTableBody input[data-vm-pick="vm-web02"]').isChecked())&&!(await f.page.locator('#vmTableBody input[data-vm-pick="vm-app01"]').isChecked()));
  await f.page.locator('#vmTableBody input[data-vm-pick="vm-web02"]').check();
  assert((await f.page.locator('#vmBulkMoved').textContent()).includes('WEB02 (Already cut over by the migration plan Wave 1)'),'a VM ticked by hand that was moved is named');
  await f.page.locator('#vmSearch').fill('sql');await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody input[data-vm-pick]').length===1);
  assert.equal(await f.page.locator('#vmListBulk .vm-bulk-count').textContent(),'3 VMs selected (2 hidden by the filter)','hidden selected VMs are counted');
  assert((await f.page.locator('#vmBulkHidden').textContent()).includes('LEGACY03, WEB02'),'and named');
  await f.page.locator('#vmPickShown').uncheck();assert.equal(await f.page.locator('#vmListBulk .vm-bulk-count').textContent(),'2 VMs selected (2 hidden by the filter)','unticking the header changes only the VMs shown');
  await f.page.locator('#vmListBulk [data-bulk="showhidden"]').click();await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody input[data-vm-pick]').length===4);
  assert.equal(await f.page.locator('#vmSearch').inputValue(),'');assert.equal(await f.page.locator('#vmListBulk .vm-bulk-count').textContent(),'2 VMs selected');
  await f.page.locator('#vmSearch').fill('legacy');await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody input[data-vm-pick]').length===1);
  await f.page.locator('#vmListBulk [data-bulk="drophidden"]').click();assert.equal(await f.page.locator('#vmListBulk .vm-bulk-count').textContent(),'1 VM selected');
  assert(await f.page.locator('#vmTableBody input[data-vm-pick="vm-legacy03"]').isChecked());
  await f.page.setViewportSize({width:1008,height:690});await f.page.locator('#vmSearch').fill('');await f.page.locator('#vmTableBody input[data-vm-pick="vm-sql01"]').check();await f.page.locator('#vmSearch').fill('legacy');
  await f.page.locator('#vmBulkHidden').scrollIntoViewIfNeeded();assert(await f.page.locator('#vmListBulk [data-bulk="drophidden"]').isVisible(),'reachable at 1024x768');
  await f.page.screenshot({path:shots+'/vmware-selection-hidden-1008x690.png'});
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware waves: explained, editable by name, planned window, drag, move, split and merge; bulk wave, prepare and plan actions on ticked VMs',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'plan');
  assert((await f.page.locator('#vmWaveWhat').textContent()).includes('A group of VMs you move together'),'waves are explained');
  assert.equal(await f.page.locator('#vmWaveSize').inputValue(),'','the size starts on Auto');
  await f.page.locator('#vmSuggest').click();await f.page.waitForFunction(()=>/Suggested 2 waves of up to 2 VMs \(Auto\)/.test(document.querySelector('#vmPlanStatus').textContent));
  assert.equal(vmwareCalls(f,'plan')[0].body.waveSize,0);assert.equal(vmwareCalls(f,'plan')[0].body.resetManual,false);
  assert.deepEqual(await f.page.locator('#vmWaveBoard .vm-wave-card').evaluateAll(c=>c.map(x=>x.getAttribute('data-wave-lane'))),['1','2','hold'],'one card per wave, then held VMs');
  assert((await f.page.locator('[data-wave-lane="1"] .vm-wave-reason').textContent()).includes('Powered-off'),'each wave says why');
  assert((await f.page.locator('[data-wave-lane="1"] .vm-wave-vm').textContent()).includes('Powered off, so nobody is using it.'),'each VM says why');
  await f.page.locator('[aria-label="Name of wave 1"]').fill('Friday pilot');await f.page.locator('[aria-label="Planned window for wave 1"]').fill('2026-12-04T22:00');await f.page.locator('[aria-label="Notes for wave 1"]').fill('CHG-1001');
  await dragTo(f,'[data-wave-lane="2"] .vm-wave-vm[data-vm-id="vm-app01"] strong','[data-wave-lane="1"] .vm-wave-stats');
  await f.page.waitForFunction(()=>!!document.querySelector('[data-wave-lane="1"] .vm-wave-vm[data-vm-id="vm-app01"]'));
  assert((await f.page.locator('[data-wave-lane="1"] .vm-wave-vm[data-vm-id="vm-app01"]').textContent()).includes('Placed by you.'));
  assert.equal(await f.page.locator('[aria-label="Name of wave 1"]').inputValue(),'Friday pilot','a drag keeps the typed name');
  await f.page.locator('[data-wave-lane="1"] input[data-vm-pick="vm-app01"]').check();assert.equal(await f.page.locator('#vmWaveBulk .vm-bulk-count').textContent(),'1 VM selected');
  await f.page.locator('[data-wave-act="split"][data-wave="1"]').click();await f.page.waitForFunction(()=>!!document.querySelector('[data-wave-lane="2"] .vm-wave-vm[data-vm-id="vm-app01"]'));
  assert.equal(await f.page.locator('[aria-label="Name of wave 2"]').inputValue(),'Friday pilot (part 2)','split makes a new wave right after');assert.equal(await f.page.locator('[aria-label="Name of wave 3"]').inputValue(),'General servers','later waves move down one');
  await f.page.locator('[data-wave-act="up"][data-wave="3"]').click();assert.equal(await f.page.locator('[aria-label="Name of wave 2"]').inputValue(),'General servers','Move earlier swaps two waves');
  await f.page.locator('[data-wave-act="merge"][data-wave="3"]').click();assert.equal(await f.page.locator('#vmWaveBoard [data-wave-lane]').count(),3,'merge removes the wave');
  assert.equal(await f.page.locator('[data-wave-lane="2"] .vm-wave-vm[data-vm-id="vm-app01"]').count(),1,'merged VMs join the wave before');
  await f.page.locator('#vmWaveAdd').click();assert.equal(await f.page.locator('[data-wave-lane="3"]').count(),1,'New wave adds an empty wave');
  await f.page.locator('#vmWaveBulk [data-bulk="wave"]').selectOption('3');await f.page.locator('#vmWaveBulk [data-bulk="put"]').click();
  assert.equal(await f.page.locator('[data-wave-lane="3"] .vm-wave-vm[data-vm-id="vm-app01"]').count(),1,'Put in wave moves the ticked VMs');
  await f.page.locator('#vmWaveBulk [data-vm-pickby]').selectOption({label:'On hold'});assert.equal(await f.page.locator('#vmWaveBulk .vm-bulk-count').textContent(),'2 VMs selected','select by wave or lane');
  await f.page.locator('#vmWaveBulk [data-bulk="clear"]').click();assert.equal(await f.page.locator('#vmWaveBulk .vm-bulk-count').textContent(),'No VMs selected');
  assert.equal(await f.page.locator('#vmPlanDirtyNote').textContent(),'Unsaved changes.');
  await f.page.locator('#vmSavePlan').click();await f.page.waitForFunction(()=>document.querySelector('#vmPlanStatus').textContent==='Plan saved.');
  const saved=vmwareCalls(f,'plan')[1].body.plan;
  assert.deepEqual(saved.waves.map(w=>[w.wave,w.title,w.window||'',w.notes||'',!!w.edited]),[[1,'Friday pilot','2026-12-04T22:00','CHG-1001',true],[2,'General servers','','',true],[3,'Wave 3','','',true]]);
  const app=saved.vms.find(v=>v.id==='vm-app01');assert.deepEqual([app.wave,app.manual,app.why],[3,true,'']);
  await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('#vmWaveTitle').evaluate(e=>e.scrollIntoView({block:'start'}));await f.page.screenshot({path:shots+'/vmware-waves-1440x1000.png'});
  await f.page.locator('#vmWaveReset').check();await f.page.locator('#vmSuggest').click();await f.page.waitForFunction(()=>/Suggested/.test(document.querySelector('#vmPlanStatus').textContent));
  assert.equal(vmwareCalls(f,'plan')[2].body.resetManual,true,'Suggest can replace hand-placed VMs too');
  // Bulk in the VM list (Move VMs): select by readiness, put in a wave, prepare one after another, add to a migration plan.
  f.state.vmware.canPrepare=true;f.vm.inventory.vms[1].snapshots=[{name:'before patch',created:'2026-10-06T00:00:00Z'}];f.state.vmware.inventorySerial=2;
  await goTool(f,'movevms');await f.page.locator('[data-vmfilter="all"]').first().click().catch(()=>{});
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody input[data-vm-pick]').length===4);
  await f.page.locator('#vmListBulk [data-vm-pickby]').selectOption({label:'Running'});assert.equal(await f.page.locator('#vmListBulk .vm-bulk-count').textContent(),'3 VMs selected');
  assert(await f.page.locator('#vmTableBody input[data-vm-pick="vm-sql01"]').isChecked(),'the list shows the selection');
  await f.page.locator('#vmTableBody input[data-vm-pick="vm-legacy03"]').uncheck();assert.equal(await f.page.locator('#vmListBulk .vm-bulk-count').textContent(),'2 VMs selected');
  assert.equal(await f.page.locator('#vmDrawerTitle').textContent(),'vc01.example.com','ticking a VM does not open it');
  await f.page.waitForTimeout(1200);await f.page.locator('#vmListBulk [data-bulk="prepare"]').click();assert(await f.page.locator('#vmBulkPrepare').isVisible());
  const preview=await f.page.locator('#vmBulkPrepare tbody tr').allTextContents();assert.deepEqual(preview,['APP01Nothing to do with the steps ticked.','SQL01delete all snapshots'],'only VMs that need a step get it');
  await f.page.locator('#vmBulkPrepare input[data-bulk-step="shutdown"]').check();
  await f.page.locator('#vmBulkPrepareButton').click();assert.equal(await f.page.locator('#migrateConfirmLabel').textContent(),'Type the number of VMs to confirm: 2 VMs');
  assert((await f.page.locator('#migrateDialogAlert').textContent()).includes('2 running VMs will be shut down'));
  await f.page.locator('#migrateConfirmInput').fill('2 vms');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'prepare').map(c=>c.body),[{items:[{vmId:'vm-app01',steps:{snapshots:false,shutdown:true,removeTpm:false,decrypt:false}},{vmId:'vm-sql01',steps:{snapshots:true,shutdown:true,removeTpm:false,decrypt:false}}],confirm:'2 vms'}]);
  Object.assign(f.state.vmware,{prepareBatch:[{id:'vm-app01',vm:'APP01',state:'done',done:['Shut down the guest.'],skipped:[]},{id:'vm-sql01',vm:'SQL01',state:'failed',done:['Deleted 1 snapshot.'],skipped:[],error:'The guest did not shut down within 10 minutes.'}]});
  await f.page.waitForFunction(()=>/1 of 2 done, 1 failed/.test(document.querySelector('#vmListBatch').textContent));
  assert((await f.page.locator('#vmListBatch [data-batch-vm="vm-sql01"]').textContent()).includes('did not shut down'),'each VM shows its own result');
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected'});await f.page.waitForFunction(()=>!document.querySelector('#vmListBulk [data-bulk="put"]').disabled);
  await f.page.locator('#vmListBulk [data-bulk="networks"]').click();assert.deepEqual(await f.page.locator('#vmBulkNetworks tbody td:first-child').allTextContents(),['VM-Servers (VLAN 20)']);
  await f.page.locator('#vmListBulk [data-bulk="wave"]').selectOption('2');await f.page.locator('#vmListBulk [data-bulk="put"]').click();
  await f.page.waitForFunction(()=>/2 VMs put in wave 2/.test(document.querySelector('#vmListBulk').textContent));const listSave=vmwareCalls(f,'plan').pop().body.plan;
  assert.deepEqual(listSave.vms.filter(v=>v.wave===2).map(v=>v.id).sort(),['vm-app01','vm-sql01'],'list actions save the plan at once');
  await f.page.locator('#vmListBulk [data-bulk="plans"]').click();assert.equal(await f.page.locator('[data-tool="plans"]').getAttribute('aria-pressed'),'true');
  await f.page.waitForFunction(()=>document.querySelectorAll('#mpPicker input[data-mp-pick]:checked').length>0);
  assert.deepEqual(await f.page.locator('#mpPicker input[data-mp-pick]:checked').evaluateAll(n=>n.map(x=>x.getAttribute('data-mp-pick'))),['vm-app01','vm-sql01'],'the selection comes into a new migration plan');
  assert.equal(await f.page.locator('#mpName').inputValue(),'Wave 2: General servers');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Discovery fills the last server and user after a restart, reads with the remembered sign-in without the password, and offers Remember this sign-in',async()=>{const f=await fixture(browser);try{
  // Nothing remembered: the last server and user come back, the password is asked for, and ticking Remember sends it.
  Object.assign(f.state.vmware,{server:'',account:'',lastServer:'vc01.example.com',lastUser:'reader@vsphere.local',remember:{enabled:false,entries:[]}});
  await goTool(f,'environment');
  await f.page.waitForFunction(()=>document.querySelector('#vmServer').value==='vc01.example.com'&&document.querySelector('#vmUser').value==='reader@vsphere.local');
  assert.equal(await f.page.locator('#vmPassword').getAttribute('placeholder'),'Password');
  const box=f.page.locator('#vmRemember');assert(await box.isVisible()&&!(await box.isChecked())&&!(await box.isDisabled()),'Remember this sign-in is offered, unticked');
  assert(/encrypted by Windows for your account/.test(await f.page.locator('.vm-remember:has(#vmRemember)').textContent()));
  assert(!/never saved/.test(await f.page.locator('#vmConnectTitle').locator('xpath=..').textContent()),'the screen no longer says the password is never saved');
  await f.page.locator('#vmConnect').click();
  await f.page.waitForFunction(()=>/Type the password for reader@vsphere.local/.test(document.querySelector('#vmConnectStatus').textContent));
  assert(!f.vmwareCalls.some(c=>c.action==='connect'),'nothing is sent without a password or a remembered sign-in');
  const before=await f.page.locator('#vmConnect').boundingBox();
  await box.check();const after=await f.page.locator('#vmConnect').boundingBox();assert.deepEqual(after,before,'ticking moves nothing');
  await f.page.locator('#vmPassword').fill('synthetic-Pass-1');await f.page.locator('#vmConnect').click();
  await f.page.waitForFunction(()=>true);await f.page.waitForTimeout(150);
  let call=f.vmwareCalls.filter(c=>c.action==='connect').pop();
  assert.deepEqual(call.body,{server:'vc01.example.com',user:'reader@vsphere.local',password:'synthetic-Pass-1',remember:true});
  assert.equal(await f.page.locator('#vmPassword').inputValue(),'','the password leaves the page');
 }finally{await f.close();}
 const g=await fixture(browser);try{
  // Remembered: the box shows it is on, the password field says so, and Read works with it empty.
  Object.assign(g.state.vmware,{server:'',account:'',lastServer:'vc01.example.com',lastUser:'Reader@vsphere.local',remember:{enabled:true,entries:[{kind:'guest',server:'guest-administrator',user:'.\\Administrator'},{server:'VC01.example.com',user:'reader@vsphere.local',saved:'2026-11-29T07:57:00Z'}]}});
  await goTool(g,'environment');
  await g.page.waitForFunction(()=>document.querySelector('#vmPassword').placeholder==='Password (remembered)');
  assert(await g.page.locator('#vmRemember').isChecked()&&await g.page.locator('#vmRemember').isDisabled(),'on in Settings shows ticked here');
  await g.page.locator('#vmConnect').click();await g.page.waitForTimeout(150);
  const call=g.vmwareCalls.filter(c=>c.action==='connect').pop();
  assert.deepEqual(call.body,{server:'vc01.example.com',user:'Reader@vsphere.local',password:''},'the remembered sign-in reads without typing the password');
  // Another user is not the remembered one.
  g.state.vmware.running=false;g.state.vmware.action='';g.state.vmware.status='idle';g.state.vmware.server='';g.state.vmware.account='';
  await g.page.waitForFunction(()=>!document.querySelector('#vmUser').disabled);
  await g.page.locator('#vmUser').fill('other@vsphere.local');
  await g.page.waitForFunction(()=>document.querySelector('#vmPassword').placeholder==='Password');
  const n=g.vmwareCalls.filter(c=>c.action==='connect').length;await g.page.locator('#vmConnect').click();
  await g.page.waitForFunction(()=>/Type the password for other@vsphere.local/.test(document.querySelector('#vmConnectStatus').textContent));
  assert.equal(g.vmwareCalls.filter(c=>c.action==='connect').length,n);
  assert(/trusted for this server on this computer/.test(await g.page.locator('#vmCert').textContent()),'a trusted certificate is said to be kept');
  assert.deepEqual(g.dialogs,[]);
 }finally{await g.close();}});
 await check('VMware and Hyper-V discovery saves its reports in a chosen folder, shared with This server, with Browse',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');
  const field=f.page.locator('#vmOutputRoot');
  assert(await field.isVisible(),'the save folder shows beside the reads');
  await f.page.waitForFunction(()=>document.querySelector('#vmOutputRoot').value==='C:\\Reports');
  await f.page.locator('#vmOutputRoot + .path-pick-button').click();await f.page.waitForFunction(()=>document.querySelector('#vmOutputStatus').textContent.includes('E:\\Picked'));
  assert.deepEqual({kind:f.pickCalls[0].kind,current:f.pickCalls[0].current},{kind:'folder',current:'C:\\Reports'},'Browse opens at the current folder');
  assert.deepEqual(f.outputRootCalls,[{outputRoot:'E:\\Picked'}],'a browsed folder is saved at once');
  await field.fill('Q:\\NoSuchDrive');await field.press('Enter');await f.page.waitForFunction(()=>document.querySelector('#vmOutputStatus').textContent.includes('synthetic failure'));
  assert.equal(await field.getAttribute('aria-invalid'),'true');assert.equal(f.dialogs.length,0,'a refused folder stays inline');
  await field.press('Escape');assert.equal(await field.inputValue(),'E:\\Picked','Escape puts the saved folder back');
  await field.fill('D:\\Migration\\Reports');await field.press('Tab');await f.page.waitForFunction(()=>document.querySelector('#vmOutputStatus').textContent==='Saved. New output goes to D:\\Migration\\Reports.');
  assert.equal(f.state.defaultOutputRoot,'D:\\Migration\\Reports');
  await goTool(f,'server');
  assert.equal(await f.page.locator('#outputPath').inputValue(),'D:\\Migration\\Reports','This server shows the same folder');
  await goTool(f,'movevms');assert(await field.isHidden(),'Move VMs does not show the discovery save folder');
  for(const size of [{width:1008,height:690},{width:784,height:522}]){await f.page.setViewportSize(size);await goTool(f,'environment');await field.scrollIntoViewIfNeeded();
   const box=await f.page.locator('#vmOutputRoot + .path-pick-button').boundingBox();assert(box&&box.x+box.width<=size.width,'Browse stays inside '+size.width+' px');
   assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),'no horizontal scroll at '+size.width+' px');}
 }finally{await f.close();}});
 await check('Everything goes to one output folder, and earlier output on the Desktop moves in with one click',async()=>{const f=await fixture(browser);try{
  f.tidy.folders=[{folder:'C:\\Users\\admin\\Desktop',items:[{name:'VMware_vc01.example.com',what:'VMware discovery read',folder:true,bytes:48234496,exists:true},{name:'Verification',what:'Reports',folder:true,bytes:912384,exists:false},{name:'SRV01_ServerInventory_20261201_101010.zip',what:'Server collection package',folder:false,bytes:2048,exists:false}]}];
  // Opening Help > Settings looks again; Discovery shows the same line.
  await f.page.locator('#tbSettings').click();await f.page.waitForFunction(()=>/3 earlier items .* on the Desktop/.test(document.querySelector('#setTidy').textContent));await f.page.locator('#settingsClose').click();
  await goTool(f,'environment');
  await f.page.waitForFunction(()=>/3 earlier items .* on the Desktop/.test(document.querySelector('#vmTidy').textContent));
  const before=await f.page.locator('#vmOutputRoot').boundingBox();
  await f.page.locator('#vmTidy [data-out-tidy]').click();await f.page.locator('#otDialog').waitFor();
  assert.equal(await f.page.locator('#otList input[data-ot-name]:checked').count(),3,'every item is ticked to move');
  assert((await f.page.locator('#otList').textContent()).includes('merges with the one already there'),'a folder already there says it merges');
assert.equal(await f.page.locator('#otMove').textContent(),'Move 3 items');
  await f.page.locator('#otList input[data-ot-name="SRV01_ServerInventory_20261201_101010.zip"]').uncheck();assert.equal(await f.page.locator('#otMove').textContent(),'Move 2 items');
  await f.page.locator('#otMove').click();await f.page.waitForFunction(()=>/Moved 1 item into C:\\Reports\. 1 file stayed/.test(document.querySelector('#otWhy').textContent));
  assert.deepEqual(f.tidy.calls,[{from:'C:\\Users\\admin\\Desktop',names:['VMware_vc01.example.com','Verification']}],'only the ticked items are sent, by folder');
  assert.equal(await f.page.locator('#otList input[data-ot-name]').count(),2,'the list shows what is still outside');
  await f.page.locator('#otClose').click();
  await f.page.waitForFunction(()=>/2 earlier items/.test(document.querySelector('#vmTidy').textContent));
  const after=await f.page.locator('#vmOutputRoot').boundingBox();assert.equal(Math.round(after.y),Math.round(before.y),'the folder field does not move');
  // Help > Settings shows the same folder, with Browse and the same move.
  await f.page.locator('#tbSettings').click();await f.page.locator('#settingsDialog').waitFor();
  assert.equal(await f.page.locator('#setOutputRoot').inputValue(),'C:\\Reports');assert(await f.page.locator('#setOutputRoot + .path-pick-button').isVisible(),'Settings has Browse');
  await f.page.waitForFunction(()=>/2 earlier items/.test(document.querySelector('#setTidy').textContent));
  await f.page.locator('#setOutputRoot').fill('D:\\Everything');await f.page.locator('#setOutputRoot').press('Enter');await f.page.waitForFunction(()=>document.querySelector('#setOutputStatus').textContent==='Saved. New output goes to D:\\Everything.');
  assert.deepEqual(f.outputRootCalls,[{outputRoot:'D:\\Everything'}]);assert.equal(await f.page.locator('#vmOutputRoot').inputValue(),'D:\\Everything','Discovery shows the same folder');
  f.tidy.folders=[];await f.page.locator('#setOutputRoot').fill('D:\\Elsewhere');await f.page.locator('#setOutputRoot').press('Enter');
  await f.page.waitForFunction(()=>/No earlier output/.test(document.querySelector('#setTidy').textContent));assert(await f.page.locator('#setTidy [data-out-tidy]').isDisabled(),'nothing to move turns the button off');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A migration plan copying keeps Discovery and This server usable, and says why anything waits',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,
   planCopy:{plans:['Wave 1'],servers:['vc01.example.com'],vms:4,cutover:false}});
  await goTool(f,'environment');await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Plan copying');
  // Every server reads into its own tab (rule 102): nothing waits for the copy.
  assert(await f.page.locator('#vmReadNotice').isHidden(),'no notice says reading waits for the plan');
  await openReads(f);await f.page.locator('#vmServer').fill('vc01.example.com');await f.page.locator('#vmUser').fill('readonly@vsphere.local');
  assert(await f.page.locator('#vmConnect').isEnabled(),'reading the same vCenter again stays available');
  await f.page.locator('#vmServer').fill('vc02.example.com');assert(await f.page.locator('#vmConnect').isEnabled(),'reading another vCenter opens a new tab while the copy runs');
  assert(await f.page.locator('#vmOpenInventory').isEnabled(),'a saved inventory opens in a tab of its own');
  assert(await f.page.locator('#vmReset').isDisabled(),'the session the plan copies with cannot be forgotten');
  assert(/copying/.test(await f.page.locator('#vmReset').getAttribute('title')),'Forget says why it waits');
  assert(await f.page.locator('#vmHvRead').isEnabled(),'a Hyper-V host can be read beside the vCenter the plan copies with');
  assert(await f.page.locator('#vmOutputRoot').isEnabled(),'the save folder can still be changed');
  await goTool(f,'server');assert(await f.page.locator('#startButton').isEnabled(),'This server can collect while a plan copies');assert(await f.page.locator('#configLockNotice').isHidden());
  await goTool(f,'movevms');await f.page.waitForFunction(()=>!document.querySelector('#vmBusyNotice').classList.contains('hidden'));
  assert((await f.page.locator('#vmBusyNotice').textContent()).includes('Wave 1'),'Move VMs says why its steps wait');assert(await f.page.locator('#vmReadNotice').isHidden());
  // Saving the plan (network map, waves) only writes the plan file, so it runs beside the copy.
  await goTool(f,'plan');await f.page.waitForFunction(()=>!document.querySelector('#vmSavePlan').disabled);assert(await f.page.locator('#vmBusyNotice').isHidden(),'Plan and runbook needs no notice for a plan copy');
  assert(await f.page.locator('#vmWriteRunbook').isEnabled(),'the runbook can be written while a plan copies');
  const plansBefore=vmwareCalls(f,'plan').length;await f.page.locator('#vmSavePlan').click();await f.page.waitForFunction(()=>document.querySelector('#vmPlanStatus').textContent==='Plan saved.');
  assert.equal(vmwareCalls(f,'plan').length,plansBefore+1,'the plan is saved while another plan copies');
  // Another VMware step blocks collection, and This server says what and links to it.
  Object.assign(f.state.vmware,{planCopy:null,running:true,action:'prepare',status:'preparing'});
  await goTool(f,'server');await f.page.waitForFunction(()=>!document.querySelector('#configLockNotice').classList.contains('hidden'));
  assert((await f.page.locator('#configLockText').textContent()).includes('Prepare on VMware'));assert(await f.page.locator('#startButton').isDisabled());
  // A Discovery read never blocks collection.
  Object.assign(f.state.vmware,{action:'connect',status:'connecting'});await f.page.waitForFunction(()=>!document.querySelector('#startButton').disabled);
  // A collection never blocks a Discovery read.
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected'});f.state.running=true;f.state.status='running';
  await f.page.waitForFunction(()=>/Collection/.test((document.querySelector('.tab-button.active')||{}).textContent||''));await goTool(f,'environment');await f.page.waitForFunction(()=>!document.querySelector('#vmServer').disabled);await f.page.locator('#vmServer').fill('vc02.example.com');await f.page.locator('#vmUser').fill('readonly@vsphere.local');
  await f.page.waitForFunction(()=>!document.querySelector('#vmConnect').disabled&&!document.querySelector('#vmHvRead').disabled);
  assert(await f.page.locator('#vmOutputRoot').isDisabled(),'the shared folder waits for the collection that writes there');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware disk copy: the receiver shows its address, code and thumbprint; sending checks them and sends only the chosen disks',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');await goTool(f,'diskcopy');
  assert(await f.page.locator('#vmReceiveTitle').isVisible()&&await f.page.locator('#vmSendTitle').isVisible(),'both sides show until a role is chosen');
  await f.page.locator('[data-diskrole="send"]').click();assert(await f.page.locator('#vmReceiveTitle').isHidden());assert(await f.page.locator('#vmSendTitle').isVisible());assert.equal(await f.page.locator('#vmFlowSend.here').count(),1);
  await f.page.locator('[data-diskrole="receive"]').click();assert(await f.page.locator('#vmSendTitle').isHidden());assert(await f.page.locator('#vmReceiveTitle').isVisible());assert.equal(await f.page.locator('[data-diskrole="receive"]').getAttribute('aria-pressed'),'true');
  await f.page.locator('[data-diskrole="receive"]').click();assert(await f.page.locator('#vmSendTitle').isVisible(),'choosing the role again shows both sides');
  assert.equal(await f.page.locator('#vmReceiveFolder').getAttribute('placeholder'),'D:\\Migration\\VMware-Copies\\Received');
  await f.page.locator('#vmReceiveFolder + .path-pick-button').click();await f.page.waitForFunction(()=>document.querySelector('#vmReceiveFolder').value==='E:\\Picked');
  assert.deepEqual({kind:f.pickCalls[0].kind,current:f.pickCalls[0].current},{kind:'folder',current:'D:\\Migration\\VMware-Copies\\Received'},'Browse opens the picker at the default folder');
  await f.page.locator('#vmMediaDrivers + .path-pick-button').click();await f.page.waitForFunction(()=>document.querySelector('#vmMediaDrivers').value==='E:\\Picked');
  await f.page.locator('#vmMediaDrivers').fill('D:\\virtio-win\\amd64\\2k22');await f.page.locator('#vmMediaDrivers + .path-pick-button').click();await f.page.waitForFunction(()=>document.querySelector('#vmMediaDrivers').value==='D:\\virtio-win\\amd64\\2k22;E:\\Picked');
  f.rejectPick('Synthetic picker failure.');await f.page.locator('#vmReceiveFolder + .path-pick-button').click();await f.page.waitForFunction(()=>(document.querySelector('#vmReceiveFolder').parentNode.nextSibling||{}).textContent==='Synthetic picker failure.');assert.equal(f.dialogs.length,0,'a picker failure stays inline');f.rejectPick('');
  await f.page.locator('#vmReceiveFolder').fill('');
  await f.page.locator('#vmReceivePort').fill('44a');await f.page.locator('#vmReceiveStart').click();assert((await f.page.locator('#vmReceiveStatus').textContent()).includes('as a number'));assert.equal(vmwareCalls(f,'receiver').length,0);
  await f.page.locator('#vmReceivePort').fill('44390');await f.page.locator('#vmReceiveStart').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmReceiveCode').textContent==='K7QMZ-2RT4X-9WBNP-H3VDA');
  assert.deepEqual(vmwareCalls(f,'receiver').map(c=>c.body),[{action:'start',folder:'',port:44390,firewall:true,discoverable:true,newIdentity:false}]);
  const where=await f.page.locator('#vmReceiveAddress').textContent();assert(where.includes('192.0.2.40:44390')&&where.includes('allowed in Windows Firewall'),where);
  // Keep receiving after a reboot installs the receiver service on this computer; unticking removes it.
  assert(await f.page.locator('#vmReceiveService').isEnabled()&&!await f.page.locator('#vmReceiveService').isChecked());
  await f.page.locator('#vmReceiveService').check();await f.page.waitForFunction(()=>/receiver service is set up/.test(document.querySelector('#vmReceiveStatus').textContent));
  assert.deepEqual(vmwareCalls(f,'receiver').at(-1).body,{action:'service-on'});
  await f.page.waitForFunction(()=>document.querySelector('#vmReceiveService').checked);
  await f.page.locator('#vmReceiveService').uncheck();await f.page.waitForFunction(()=>/receiver service was removed/.test(document.querySelector('#vmReceiveStatus').textContent));
  assert.deepEqual(vmwareCalls(f,'receiver').at(-1).body,{action:'service-off'});
  assert(await f.page.locator('#vmReceiveStart').isHidden());
  await f.page.locator('#vmSendFind').click();await f.page.waitForFunction(()=>document.querySelectorAll('[data-send-disk]').length===2);
  assert((await f.page.locator('#vmSendDisks').textContent()).includes('Disk 0, 100 GB (Windows): no drive letter FAT32'));
  await f.page.locator('#vmSendAddress').fill('hv01.example.com');await f.page.locator('#vmSendThumbprint').fill('3F:9A:6C:0E 1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e');await f.page.locator('#vmSendCode').fill('K7QMZ-2RT4X');
  assert(await f.page.locator('#vmSendStart').isDisabled(),'this computer is receiving');
  await f.page.locator('#vmReceiveStop').click();await f.page.waitForFunction(()=>!document.querySelector('#vmReceiveIdle').classList.contains('hidden'));assert.deepEqual(vmwareCalls(f,'receiver').at(-1).body,{action:'stop'});
  // A copy of the application left running holds the port: the start error names it and one button closes exactly that process and starts again.
  f.state.vmware.receiverHeld=true;await f.page.locator('#vmReceiveStart').click();await f.page.waitForFunction(()=>!document.querySelector('#vmReceiveOtherRow').classList.contains('hidden'));
  assert((await f.page.locator('#vmReceiveStatus').textContent()).includes('another copy of this application (process 4321'));
  await f.page.locator('#vmReceiveCloseOther').click();await f.page.waitForFunction(()=>document.querySelector('#vmReceiveIdle').classList.contains('hidden'),null,{timeout:15000});
  assert.deepEqual(vmwareCalls(f,'receiver').slice(-3).map(c=>c.body.action+(c.body.pid?':'+c.body.pid:'')),['start','close-other:4321','start']);assert(await f.page.locator('#vmReceiveOtherRow').isHidden());
  await f.page.locator('#vmReceiveStop').click();await f.page.waitForFunction(()=>!document.querySelector('#vmReceiveIdle').classList.contains('hidden'));
  await f.page.locator('[data-send-disk="1"]').uncheck();
  await f.page.locator('#vmSendStart').click();assert((await f.page.locator('#vmSendStatus').textContent()).includes('20-character pairing code'));assert.equal(vmwareCalls(f,'agent/send').length,0);
  await f.page.locator('#vmSendCode').fill('K7QMZ-2RT4X-9WBNP-H3VDA');
  await f.page.locator('#vmSendCheck').click();await f.page.waitForFunction(()=>document.querySelectorAll('[data-send-target]').length===1);
  assert.equal(await f.page.locator('[data-send-target="0"]').inputValue(),'disk-0','a raw receiver maps disks in order');
  assert((await f.page.locator('#vmSendReceiverNote').textContent()).includes('Writes 2 disks of the new VM or server'));
  const checks=vmwareCalls(f,'agent/receiverdisks').length;
  await f.page.locator('#vmSendThumbprint').fill('3f:9a:6c:0e:1b:7d:4a:25:c8:e0:f1:3b:6a:9d:2c:4e:7f:0a:1b:3c:5d:7e:9f:2a:4c:6e:8b:0d:1f:3a:5c:7e');
  await f.page.waitForFunction(()=>document.querySelector('#vmSendReceiverNote').textContent.includes('Writes 2 disks of the new VM or server')&&document.querySelectorAll('[data-send-target]').length===1);
  assert(vmwareCalls(f,'agent/receiverdisks').length>checks,'a changed thumbprint is checked again by itself');
  assert.equal(vmwareCalls(f,'agent/receiverdisks').at(-1).body.thumbprint,'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e','colons are dropped');
  await f.page.locator('[data-send-target="0"]').selectOption('disk-1');await f.page.locator('#vmSendLimit').fill('200');
  await f.page.locator('#vmSendStart').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'agent/send').map(c=>c.body),[{disks:[0],address:'hv01.example.com',thumbprint:'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e',code:'K7QMZ-2RT4X-9WBNP-H3VDA',verify:true,allowLive:false,targets:{'0':'disk-1'},compress:true,compressLevel:'',limitMbps:200}]);
  assert(await f.page.locator('[data-send-target="0"]').isDisabled(),'targets are locked while sending');
  assert(await f.page.locator('#vmStop').isVisible(),'a send can be stopped');assert(await f.page.locator('#vmSendCode').isDisabled());
  Object.assign(f.state.vmware,{running:false,action:'',status:'idle',message:'Sent 1 disk to hv01.example.com.',send:[{disk:0,name:'APP01-disk0.vhdx',bytesRead:42949672960,bytesWritten:1073741824,resumed:true,verified:true,passes:2,shadowed:1,bytesSent:536870912}],sendSerial:1});
  await f.page.waitForFunction(()=>document.querySelector('#vmSendResults').textContent.includes('APP01-disk0.vhdx'));
  const sent=await f.page.locator('#vmSendResults').textContent();assert(sent.includes('1.0 GB written (512 MB on the network) (pass 2, only what changed), 1 volume from a shadow copy, verified'),sent);
  f.state.vmware.receiver={running:true,port:44380,code:'K7QMZ-2RT4X-9WBNP-H3VDA',thumbprint:'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e',folder:'D:\\Migration\\VMware-Copies\\Received',addresses:['192.0.2.40'],sessions:1,firewall:true,defaultFolder:'D:\\Migration\\VMware-Copies\\Received'};
  await f.page.waitForFunction(()=>document.querySelector('#vmReceiveSessions').textContent==='1 disk open');
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmwareBody').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:shots+'/vmware-disk-copy-1440x1000.png'});
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});

 await check('Receiver discovery: Find receivers lists what answers, fills the address and thumbprint, pairs by approval with a check number, and the receiver shows Allow and Deny',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');await goTool(f,'diskcopy');
  await f.page.locator('#vmReceiveDiscover').uncheck();await f.page.locator('#vmReceiveStart').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmReceiveCode').textContent!=='');
  assert.equal(vmwareCalls(f,'receiver').at(-1).body.discoverable,false);
  assert.equal(await f.page.locator('#vmReceiveFingerprint').textContent(),'3F9A 6C0E 1B7D 4A25');assert((await f.page.locator('#vmReceiveDiscoverNote').textContent()).includes('Not announced'));
  f.state.vmware.receiver.pairRequests=[{id:'0f'.repeat(16),computer:'APP01',address:'192.0.2.60',check:'123 456',state:'pending'}];
  await f.page.waitForSelector('[data-pair-allow]');
  const ask=await f.page.locator('#vmReceivePairs').textContent();assert(ask.includes('APP01 (192.0.2.60) asks to send disks here')&&ask.includes('123 456'),ask);
  await f.page.locator('[data-pair-allow]').click();await f.page.waitForFunction(()=>!document.querySelector('[data-pair-allow]'));
  assert.deepEqual(vmwareCalls(f,'receiver/pair').map(c=>c.body),[{id:'0f'.repeat(16),allow:true}]);
  await f.page.locator('#vmReceiveStop').click();await f.page.waitForFunction(()=>!document.querySelector('#vmReceiveIdle').classList.contains('hidden'));
  // The sender searches, picks one and asks to pair.
  await f.page.locator('#vmSendFinder [data-finder-host]').fill('hv09.example.com');await f.page.locator('#vmSendFinder [data-finder-find]').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmSendFinder').textContent.includes('No receiver answered on hv09.example.com'));
  await f.page.locator('#vmSendFinder [data-finder-host]').fill('');await f.page.locator('#vmSendFinder [data-finder-find]').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmSendFinder [data-finder-use]').length===2);
  assert.deepEqual(vmwareCalls(f,'receivers/find').map(c=>c.body),[{host:'hv09.example.com'},{host:''}]);
  const found=await f.page.locator('#vmSendFinder .vm-found').textContent();assert(found.includes('HV01')&&found.includes('VHDX folder, 4.0 TB free, version 3.2.34')&&found.includes('Fingerprint 3F9A 6C0E 1B7D 4A25')&&found.includes('2 disks (300 GB)'),found);
  await f.page.locator('#vmSendFinder [data-finder-use="192.0.2.51:44380"]').click();
  assert.equal(await f.page.locator('#vmSendAddress').inputValue(),'192.0.2.51:44380');assert.equal(await f.page.locator('#vmSendThumbprint').inputValue(),'ab'.repeat(32));
  assert((await f.page.locator('#vmSendFinder .vm-pair-box').textContent()).includes('Type the pairing code shown on its console'));assert.equal(await f.page.locator('#vmSendFinder [data-finder-pair]').count(),0);
  await f.page.locator('#vmSendFinder [data-finder-use="192.0.2.40:44380"]').click();
  assert.equal(await f.page.locator('#vmSendAddress').inputValue(),'192.0.2.40:44380');assert.equal(await f.page.locator('#vmSendCode').inputValue(),'');
  await f.page.locator('#vmSendFinder [data-finder-pair]').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmSendFinder .vm-pair-check')&&document.querySelector('#vmSendFinder .vm-pair-check').textContent==='123 456');
  assert.deepEqual(vmwareCalls(f,'receivers/pair')[0].body,{address:'192.0.2.40:44380',thumbprint:'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e'});
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('#vmSendFinder').scrollIntoViewIfNeeded();await f.page.screenshot({path:shots+'/receiver-discovery-1440x1000.png'});
  f.receiverPair.allowed=true;
  await f.page.waitForFunction(()=>document.querySelector('#vmSendCode').value==='K7QMZ-2RT4X-9WBNP-H3VDA',null,{timeout:8000});
  assert((await f.page.locator('#vmSendFinder').textContent()).includes('Paired with HV01'));
  assert.equal(vmwareCalls(f,'receivers/pair').at(-1).body.id,'0f'.repeat(16));
  assert(!(await f.page.locator('#vmSendFinder').textContent()).includes('K7QMZ'),'the code is never shown in the finder');
  // The replication job editor has the same finder.
  assert.equal(await f.page.locator('#rpRecvFinder [data-finder-find]').count(),1);
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Prepare and fix up lists the Hyper-V VMs with cut-over VMs first, fills the account held for fix-ups, and works beside a plan copy',async()=>{const f=await fixture(browser);try{
  Object.assign(f.state.vmware,{hyperVHere:true,guestAuto:{user:'EXAMPLE\\admin',hasPassword:true},planCopy:{plans:['Wave 1'],vms:2,servers:['vc01.example.com']}});
  await goTool(f,'environment');await goTool(f,'guest');
  await pfPick(f,'direct');
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmGuestVmPick option').length===3);
  const groups=await f.page.locator('#vmGuestVmPick optgroup').evaluateAll(g=>g.map(x=>x.label));assert.deepEqual(groups,['Cut over by this application','On this Hyper-V host']);
  assert((await f.page.locator('#vmGuestVmPick optgroup').first().textContent()).includes('DC02 (cut over 2026-11-28 08:45 by Migration plan Wave 1, fix-up failed, running)'));
  await f.page.waitForFunction(()=>document.querySelector('#vmGuestUser').value==='EXAMPLE\\admin');
  assert(await f.page.locator('#vmGuestOffline [data-pf-offline]').isDisabled(),'no account fix-up waits for a VM picked from the list');
  await f.page.locator('#vmGuestVmPick').selectOption('DC02');assert.equal(await f.page.locator('#vmGuestVmName').inputValue(),'DC02');
  // No account for the VM: the fix-up runs from the host with one confirmation.
  const off=f.page.locator('#vmGuestOffline [data-vm-fixup-offline="DC02"]');assert(!await off.isDisabled(),'Fix up without an account is offered for the picked VM');
  await off.click();await f.page.locator('#migrateDialog').waitFor({state:'visible'});await f.page.locator('#migrateConfirmInput').fill('DC02');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!vmwareCalls(f,'guest-auto/offline').length;i++){await f.page.waitForTimeout(100);}
  const offBody=vmwareCalls(f,'guest-auto/offline').at(-1).body;assert.equal(offBody.vm,'DC02');assert.equal(offBody.hyperVId,'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a');assert.equal(offBody.confirm,'DC02');
  await f.page.locator('#migrateDialog').waitFor({state:'hidden'}).catch(()=>{});
  assert.equal(await f.page.locator('#vmGuestUser').inputValue(),'EXAMPLE\\admin','the fix-up account is filled in');
  assert(!await f.page.locator('#vmGuestUse').isDisabled(),'a plan copy does not hold back PowerShell Direct');
  // The server then reports the machine it holds, as the real one does.
  f.state.vmware.guestTarget={mode:'direct',vm:'DC02',computer:'',host:'',user:'EXAMPLE\\admin',label:'DC02',modeName:'PowerShell Direct'};
  await f.page.locator('#vmGuestUse').click();await f.page.waitForTimeout(300);
  const use=vmwareCalls(f,'guest-target').at(-1).body;assert.equal(use.mode,'direct');assert.equal(use.vm,'DC02');assert.equal(use.user,'EXAMPLE\\admin');assert.equal(use.password,'');assert.equal(use.keepPassword,true);
  // Signing in opens Record settings, never skips it; a VM already cut over
  // says which recording its fix-up uses instead of offering Record settings.
  await f.page.waitForFunction(()=>{const r=document.getElementById('pfRecordNote'),c=document.getElementById('vmGuestCapture');return !!r.offsetParent&&!c.offsetParent;},null,{timeout:5000});assert((await f.page.locator('#pfRecordNote').textContent()).startsWith('DC02 was already cut over to Hyper-V'));
  await pfPick(f,'local');assert(await f.page.locator('#vmGuestUse').isDisabled(),'This computer still waits for the plan copy');
  assert((await f.page.locator('#pfWhy').textContent()).includes('Wait for the running step'),'the footer says why');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A Linux machine over SSH: the fix-up trusts the host key first, follows the confirmation style, keeps the password out of the page and shows each step',async()=>{const f=await fixture(browser);try{
  const inv=vmwareInventoryFixture();inv.vms.push(vmFixtureVM('WEB-LNX01',{vm:{guestId:'rhel9_64Guest',guestOs:'Red Hat Enterprise Linux 9 (64-bit)',guestOsRunning:'Rocky Linux 9.4 (Blue Onyx)',ipAddress:'192.0.2.60',nics:[{label:'Network adapter 1',mac:'00:50:56:aa:bb:01',network:'VM-Servers',connected:true,staticAddresses:['192.0.2.60/24'],ipAddresses:['192.0.2.60']}]}}));
  f.vm.inventory=inv;f.vm.plan=vmwarePlanFixture();
  Object.assign(f.state.vmware,{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,hyperVHere:true});
  await goTool(f,'environment');await goTool(f,'guest');
  // Linux is a choice on the first step, not a section of its own; it is reached over SSH.
  await f.page.locator('[data-pf-os-pick="linux"]').click();
  assert.equal(await f.page.locator('[data-pf-mode="local"]').isDisabled(),true,'this computer runs Windows');
  assert.deepEqual(await f.page.locator('#pfStepper .wz-stepper-words > span:first-child').allTextContents(),['Which machine','Sign in','What to do']);
  await f.page.locator('[data-pf-mode="winrm"]').click();await f.page.locator('#pfNext').click();
  await f.page.waitForFunction(()=>[...document.querySelectorAll('#lxVm option')].some(o=>o.value==='WEB-LNX01'));
  const names=await f.page.locator('#lxVm option').evaluateAll(o=>o.map(x=>x.value));assert(!names.includes('APP01'),'Windows VMs are not offered');
  await f.page.locator('#lxVm').selectOption('WEB-LNX01');assert.equal(await f.page.locator('#lxAddress').inputValue(),'192.0.2.60');
  assert(await f.page.locator('#pfNext').isDisabled());assert((await f.page.locator('#pfWhy').textContent()).includes('Linux account'));
  await f.page.locator('#lxUser').fill('simm');await f.page.locator('#lxPassword').fill('Secr3t-Example');
  assert(!await f.page.locator('#pfNext').isDisabled());await f.page.locator('#pfNext').click();
  assert(await f.page.locator('#lxRunButton').isVisible(),'Run is the footer\'s primary button');
  assert(await f.page.locator('#lxDisk').isDisabled(),'the disk is only for an attached disk');assert(await f.page.locator('#lxRemoveTools').isDisabled(),'Check changes nothing');
  assert(!await f.page.locator('#lxRunButton').isDisabled());await f.page.locator('#lxRunButton').click();
  await f.page.waitForFunction(()=>!document.querySelector('#lxTrust').classList.contains('hidden'));
  assert((await f.page.locator('#lxTrustText').textContent()).includes('SHA256:Zm9vYmFyZXhhbXBsZWtleWZvcnRlc3Rz'));
  await f.page.locator('#lxTrustButton').click();await f.page.waitForTimeout(300);
  const sent=vmwareCalls(f,'linuxfix').at(-1).body;assert.equal(sent.hostKey,'SHA256:Zm9vYmFyZXhhbXBsZWtleWZvcnRlc3Rz');assert.equal(sent.mode,'check');assert.equal(sent.confirm,'');assert.equal(sent.vm,'WEB-LNX01');
  assert.equal(await f.page.locator('#lxPassword').inputValue(),'','the password is cleared once sent');
  await f.page.waitForFunction(()=>document.querySelector('#lxRunBox').textContent.includes('Hyper-V drivers'),null,{timeout:5000}).catch(()=>{});
  await f.page.locator('#lxRunBox .vm-fixup-steps summary').click();
  assert((await f.page.locator('#lxRunBox').textContent()).includes('Not in the initramfs'));
  assert(await f.page.locator('#lxLogSlot [data-vm-log="WEB-LNX01"]').count()===1,'the VM\'s log is one click away');
  // A changing mode needs the confirmation (this fixture uses the typed style).
  await f.page.locator('#lxMode').selectOption('prepare');
  assert(await f.page.locator('#lxRunButton').isDisabled(),'Prepare needs the confirmation');
  assert.equal(await f.page.locator('#lxPassword').getAttribute('placeholder'),'Held for simm (leave empty)');
  await f.page.locator('#lxConfirm').fill('WEB-LNX01');assert(!await f.page.locator('#lxRunButton').isDisabled());
  await f.page.locator('#lxRunButton').click();await f.page.waitForTimeout(300);
  const prep=vmwareCalls(f,'linuxfix').at(-1).body;assert.equal(prep.mode,'prepare');assert.equal(prep.confirm,'WEB-LNX01');assert.equal(prep.password,'');
  await f.page.locator('#lxMode').selectOption('offline');assert(!await f.page.locator('#lxDisk').isDisabled());assert((await f.page.locator('#pfWhy').textContent()).includes('/dev/sdb'));
  await layoutAt(f,'Prepare and fix up, Linux');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Hardware identity: cutover keeps the old BIOS UUID, serial number and MAC addresses by default, and Prepare and fix up gives a moved VM the old identity',async()=>{const f=await fixture(browser);try{
  const inv=vmwareInventoryFixture();inv.vms.forEach((v,i)=>{v.biosUuid='421c5e6f-0a1b-2c3d-4e5f-6071829300'+String(10+i);v.biosSerial='VMware-42 1c 5e 6f 0a 1b 2c 3d-4e 5f 60 71 82 93 00 '+String(10+i);});
  f.vm.inventory=inv;f.vm.plan=vmwarePlanFixture();
  Object.assign(f.state.vmware,{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,guestAuto:{user:'EXAMPLE\\admin',hasPassword:true}});
  assert(await f.page.locator('#mpKeepIdentity').isChecked(),'new plans keep the old identity by default');
  // Prepare and fix up: the identity box appears for PowerShell Direct and posts the chosen VMs.
  await goTool(f,'environment');await goTool(f,'guest');
  await pfPick(f,'direct');
  await f.page.waitForFunction(()=>!document.querySelector('#vmGuestIdentityBox').classList.contains('hidden'));
  await f.page.locator('#vmGuestIdentityBox summary').click();
  assert((await f.page.locator('#vmGuestIdentityBox').textContent()).includes('two machines with one identity must never run at once'));
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmGuestVmPick option').length===3);
  await f.page.locator('#vmGuestVmPick').selectOption('DC02');
  await f.page.locator('#vmGuestIdVm').selectOption({label:'APP01'});
  assert(!await f.page.locator('#vmGuestIdentity').isDisabled());
  await f.page.locator('#vmGuestIdentity').click();
  assert((await f.page.locator('#migrateDialog').textContent()).includes('vSphere is asked now that APP01 is powered off'));
  await f.page.locator('#migrateConfirmInput').fill('DC02');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#vmGuestIdentityMsg').textContent.includes('kept the old VM'));
  const call=vmwareCalls(f,'guest-auto/identity').at(-1).body;
  assert.equal(call.vm,'DC02');assert.equal(call.mode,'direct');assert.equal(call.confirm,'DC02');assert.equal(call.id,'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a');assert.equal(call.sourceId,inv.vms.find(v=>v.name==='APP01').id);
  // This computer: no PowerShell Direct, so no identity box.
  await pfPick(f,'local');assert(await f.page.locator('#vmGuestIdentityBox').isHidden());
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware Inside the VM: recording and checks need no confirmation; fix-ups need the typed computer name and send only the chosen items',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');await goTool(f,'guest');
  assert.equal(await f.page.locator('[data-pf-mode="local"]').getAttribute('aria-pressed'),'true');assert.equal(await f.page.locator('[data-pf-os-pick="windows"]').getAttribute('aria-pressed'),'true');
  assert.deepEqual(await f.page.locator('#pfStepper .wz-stepper-words > span:first-child').allTextContents(),['Which machine','Sign in','Record settings','Check and fix']);
  await layoutAt(f,'Prepare and fix up, which machine');
  await f.page.locator('#pfNext').click();assert.equal(await f.page.locator('#vmGuestUse').textContent(),'Use this computer');
  await pfStep(f,3);assert(await f.page.locator('#vmGuestEmpty').isVisible());assert(await f.page.locator('#vmGuestStatus').isVisible(),'Check what needs fixing is the footer\'s primary button');
  await pfStep(f,2);
  assert((await f.page.locator('#vmViewGuest .vm-runs-on').textContent()).includes('Nothing has to be installed in the machine being moved'));assert.equal(await f.page.locator('[data-tool="guest"] .tool-name').textContent(),'Prepare and fix up');assert((await f.page.locator('#vmToolRuns').textContent()).includes('nothing installed in it'));
  assert(await f.page.locator('input[name="vmGuestMode"][value="local"]').isChecked(),'with nothing chosen, checks run on this computer as before');
  await f.page.locator('#vmGuestCapture').click();await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');assert.deepEqual(vmwareCalls(f,'guest/capture').map(c=>c.body),[{}]);
  assert(await f.page.locator('#vmGuestStatus').isDisabled(),'one step at a time');assert.equal(await f.page.locator('#vmGuestMessage').textContent(),'Recording this VM\'s settings.');
  f.vm.guest=vmwareGuestFixture('Hyper-V');Object.assign(f.state.vmware,{running:false,action:'',guestSerial:1,guestMessage:'Recorded this VM\'s settings.'});
  await f.page.waitForFunction(()=>!document.querySelector('#vmGuestCards').classList.contains('hidden'));
  await pfStep(f,3);
  assert.equal(await f.page.locator('#vmGuestPlatform').textContent(),'Hyper-V');assert((await f.page.locator('#vmGuestFindings').textContent()).includes('<b>not markup</b>'));assert.equal(await f.page.locator('#vmGuestFindings b').count(),0);
  assert((await f.page.locator('#vmGuestAfterNotes').textContent()).includes('W3SVC'));
  {const text=await f.page.locator('#vmGuestFindings').textContent();assert(text.includes('For Hyper-V: Hyper-V drivers are built in.')&&!text.includes('VirtIO'),text);}
  await f.page.locator('#vmTargetSelect').selectOption('nutanix');await f.page.waitForFunction(()=>document.querySelector('#vmGuestFindings').textContent.includes('For Nutanix AHV: VirtIO drivers are not installed.'));await f.page.locator('#vmTargetSelect').selectOption('hyperv');
  assert(await f.page.locator('input[data-vm-ghost^="PCI"]').isChecked(),'VMware adapters start ticked');assert(!await f.page.locator('input[data-vm-ghost^="USB"]').isChecked());assert(await f.page.locator('input[data-vm-disk="1"]').isChecked());assert.equal(await f.page.locator('input[data-vm-disk="0"]').count(),0,'never the boot disk');
  assert.equal(await f.page.locator('select[data-vm-ip="00-50-56-00-00-01"]').inputValue(),'7');
  await f.page.locator('#vmGuestApply').click();assert(await f.page.locator('#migrateDialog').isVisible());assert.equal(await f.page.locator('#migrateConfirmLabel').textContent(),"Type this computer's name to confirm: SRV-DEMO-01");
  assert(await f.page.locator('#migrateConfirmButton').isDisabled());await f.page.locator('#migrateConfirmInput').fill('srv-demo-01');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);
  assert.deepEqual(vmwareCalls(f,'guest/apply').map(c=>c.body),[{items:[{capture:'00-50-56-00-00-01',interfaceIndex:7,rename:true}],confirm:'srv-demo-01'}]);
  Object.assign(f.state.vmware,{running:false,action:''});await f.page.waitForTimeout(1100);
  await f.page.locator('input[data-vm-ghost^="USB"]').check();await f.page.locator('#vmGuestGhosts').click();await f.page.locator('#migrateConfirmInput').fill('SRV-DEMO-01');await f.page.locator('#migrateConfirmInput').press('Enter');
  await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);assert.equal(vmwareCalls(f,'guest/remove-ghosts')[0].body.items.length,2);
  Object.assign(f.state.vmware,{running:false,action:''});await f.page.waitForTimeout(1100);
  await f.page.locator('#vmGuestBitLocker').click();assert((await f.page.locator('#migrateDialog').textContent()).includes('recovery'));await f.page.locator('#migrateConfirmInput').fill('SRV-DEMO-01');await f.page.locator('#migrateConfirmInput').press('Enter');
  await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);assert.deepEqual(vmwareCalls(f,'guest/bitlocker').map(c=>c.body),[{items:[],confirm:'SRV-DEMO-01'}]);
  Object.assign(f.state.vmware,{running:false,action:''});await f.page.waitForTimeout(1100);
  // Windows activation: the channel's fix, a MAK warning, and the AVMA key on a Hyper-V host.
  assert((await f.page.locator('#vmGuestActivationText').textContent()).includes('Windows uses a MAK key'));assert(await f.page.locator('#vmGuestAvma').isVisible());
  await f.page.locator('#vmGuestKey').fill('ABCDE-12345');assert(await f.page.locator('#vmGuestActivate').isDisabled(),'a malformed key is refused');
  await f.page.locator('#vmGuestAvma').click();assert.equal(await f.page.locator('#vmGuestKey').inputValue(),'WWVGQ-PNHV9-B89P4-8GGM9-9HPQ4');
  await f.page.locator('#vmGuestActivate').click();assert((await f.page.locator('#migrateDialog').textContent()).includes('AVMA works only on a Hyper-V host running an activated Windows Server Datacenter'));
  await f.page.locator('#migrateConfirmInput').fill('SRV-DEMO-01');await f.page.locator('#migrateConfirmInput').press('Enter');await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);
  assert.deepEqual(vmwareCalls(f,'guest/activate').map(c=>c.body),[{items:[{productKey:'WWVGQ-PNHV9-B89P4-8GGM9-9HPQ4'}],confirm:'SRV-DEMO-01'}]);assert.equal(await f.page.locator('#vmGuestKey').inputValue(),'','the key is cleared from the page after use');
  Object.assign(f.state.vmware,{running:false,action:''});await f.page.waitForTimeout(1100);
  f.vm.guest=vmwareGuestFixture('VMware');f.state.vmware.guestSerial=2;await f.page.waitForTimeout(1100);assert(await f.page.locator('#vmGuestTools').isDisabled(),'VMware Tools stays while the VM is on VMware');
  assert(await f.page.locator('#vmGuestDisks').isEnabled());await f.page.locator('input[data-vm-disk="1"]').uncheck();assert(await f.page.locator('#vmGuestDisks').isDisabled());
  await layoutAt(f,'Prepare and fix up, check and fix');
  f.state.isAdministrator=false;await f.page.waitForTimeout(1100);await pfStep(f,1);assert(await f.page.locator('#vmGuestAdmin').isVisible());assert(await f.page.locator('#vmGuestCapture').isDisabled());
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('VMware Before and after: both packages are chosen, compared, and changes to check are separated from expected ones',async()=>{const f=await fixture(browser);try{
  f.state.restore.packages.lastCollection='C:\\Reports\\APP01_20261121';
  await goTool(f,'environment');await goTool(f,'compare');assert(await f.page.locator('#vmCompareRun').isDisabled());
  await f.page.locator('#vmCompareBefore').click();await f.page.waitForFunction(()=>/Before/.test(document.querySelector('#vmCompareBeforeText').textContent));
  await f.page.locator('#vmCompareUseLast').click();assert.equal(await f.page.locator('#vmCompareAfterText').textContent(),'The last collection - C:\\Reports\\APP01_20261121');
  await f.page.locator('#vmCompareRun').click();await f.page.waitForFunction(()=>document.querySelector('#vmwareTabBadge').textContent==='Working');
  assert.deepEqual(vmwareCalls(f,'compare').map(c=>c.body),[{before:'D:\\Packages\\Before',after:'C:\\Reports\\APP01_20261121'}]);assert(await f.page.locator('#vmStop').isVisible());
  f.vm.compare=vmwareCompareFixture();Object.assign(f.state.vmware,{running:false,action:'',compareSerial:1});
  await f.page.waitForFunction(()=>!document.querySelector('#vmCompareResult').classList.contains('hidden'));
  assert.equal(await f.page.locator('#vmCompareFactAttention').textContent(),'2 changes');assert.equal(await f.page.locator('#vmCompareAttention li').count(),2);assert.equal(await f.page.locator('#vmCompareAttention b').count(),0);
  assert((await f.page.locator('#vmCompareAttention').textContent()).includes('State: Running → Stopped'));
  await f.page.locator('tr[data-compare="services"]').click();assert((await f.page.locator('.vm-changes').textContent()).includes('Gone: VMTools (VMware Tools) (expected)'));
  await f.page.setViewportSize({width:1440,height:1000});await f.page.screenshot({path:shots+'/vmware-compare-1440x1000.png'});
  await f.page.locator('#vmCompareReport').click();await f.page.waitForTimeout(200);assert.deepEqual(f.opens,['comparereport']);
  f.state.vmware.compareError='The package from before the move has no 00-Summary folder.';await f.page.waitForTimeout(1100);assert(await f.page.locator('#vmCompareStatus').evaluate(e=>e.classList.contains('error')));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Disk converter tab: Alt+7 reaches it; Browse checks the disk; the format sets the file name; Convert posts the choice; Stop; everything locks while it runs',async()=>{const f=await fixture(browser);try{
  await goTool(f,'convert');assert.equal(await f.page.locator('[data-tool="convert"]').getAttribute('aria-pressed'),'true');assert(await f.page.locator('#tabConvert').isVisible());
  assert(await f.page.locator('#cvStart').isDisabled(),'nothing to convert yet');assert.equal(await f.page.locator('input[name=cvFormat]').count(),10);assert(await f.page.locator('input[name=cvFormat][value=vhdx]').isChecked());
  await f.page.locator('#cvBrowse').click();await f.page.waitForFunction(()=>document.querySelector('#cvInfoFormat').textContent.includes('VMDK'));
  assert.equal(await f.page.locator('#cvSource').inputValue(),'D:\\VMs\\APP01\\APP01-000001.vmdk');assert.equal(await f.page.locator('#cvTarget').inputValue(),'D:\\VMs\\APP01\\APP01-000001.vhdx');
  assert.equal(await f.page.locator('#cvInfoFiles').textContent(),'2 disks in the chain');assert.equal(await f.page.locator('#cvInfoNotes b').count(),0,'notes are text, not markup');
  await f.page.locator('.cv-format[data-format=qcow2]').click();assert.equal(await f.page.locator('#cvTarget').inputValue(),'D:\\VMs\\APP01\\APP01-000001.qcow2');
  await f.page.locator('#cvFolder').click();await f.page.waitForFunction(()=>document.querySelector('#cvTarget').value.startsWith('E:'));assert.equal(await f.page.locator('#cvTarget').inputValue(),'E:\\Hyper-V\\Disks\\APP01-000001.qcow2');
  await f.page.locator('.cv-format[data-format=raw]').click();assert.equal(await f.page.locator('#cvTarget').inputValue(),'E:\\Hyper-V\\Disks\\APP01-000001.img');
  await f.page.locator('#cvVerify').uncheck();
  f.rejectConvert('start','E:\\Hyper-V\\Disks\\APP01-000001.img already exists and was not created by this conversion');await f.page.locator('#cvStart').click();await f.page.waitForFunction(()=>document.querySelector('#appNotice').textContent.includes('already exists'));assert.deepEqual(f.dialogs,[]);f.rejectConvert('start','');
  await f.page.locator('#cvStart').click();await f.page.waitForTimeout(1300);
  const start=f.convertCalls.filter(c=>c.action==='start').pop();assert.deepEqual(start.body,{source:'D:\\VMs\\APP01\\APP01-000001.vmdk',target:'E:\\Hyper-V\\Disks\\APP01-000001.img',format:'raw',verify:false});
  assert.equal(await f.page.locator('#convertTabBadge').textContent(),'Running');assert(await f.page.locator('#cvProgress').isVisible());assert.equal(await f.page.locator('#cvRunTitle').textContent(),'Converting 25%');
  for(const id of ['#cvSource','#cvTarget','#cvBrowse','#cvFolder','#cvStart','input[name=cvFormat] >> nth=0']){assert(await f.page.locator(id).isDisabled(),id+' locked while converting');}
  await f.page.screenshot({path:out+'/convert-running.png'});
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isDisabled(),'collection locks while converting');
  await goTool(f,'convert');await f.page.locator('#cvStop').click();await f.page.waitForTimeout(1300);assert.equal(f.convertCalls.filter(c=>c.action==='cancel').length,1);assert.equal(await f.page.locator('#cvStop').textContent(),'Stopping\u2026');
  Object.assign(f.state.convert,{running:false,cancelRequested:false,status:'canceled',message:'Stopped. Convert again with the same output file to continue where it stopped.',endedAtUnixMs:Date.now()});await f.page.waitForTimeout(1300);
  assert.equal(await f.page.locator('#cvStart').textContent(),'Continue');assert.equal(await f.page.locator('#convertTabBadge').textContent(),'Stopped');
  Object.assign(f.state.convert,{status:'success',message:'Converted. Every chunk was read back and matches the source.',progress:{pass:1,chunks:200,done:200,bytesRead:21474836480,bytesWritten:21474836480,changed:0,zero:120}});await f.page.waitForTimeout(1300);
  assert.equal(await f.page.locator('#cvRunTitle').textContent(),'Conversion complete');await f.page.locator('#cvOpenFolder').click();await f.page.waitForTimeout(200);assert.deepEqual(f.opens,['convertfolder']);
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isEnabled(),'collection unlocks after converting');
  // A disk too large for the chosen format cannot be started.
  await goTool(f,'convert');f.setConvertSize(3*1099511627776);await f.page.locator('#cvInspect').click();await f.page.waitForFunction(()=>document.querySelector('#cvInfoSize').textContent.includes('TB'));
  await f.page.locator('.cv-format[data-format=vhd]').click();assert(await f.page.locator('#cvStart').isDisabled());assert((await f.page.locator('#cvSummary').textContent()).includes('holds at most'));
  await f.page.locator('.cv-format[data-format=vhdx]').click();assert(await f.page.locator('#cvStart').isEnabled());
  assert.deepEqual(f.dialogs,[]);assert(f.convertCalls.every(c=>c.token==='workspace-test'));
 }finally{await f.close();}});
 await check('Disk converter tab: fix-ups take the converted VHDX, pick VirtIO drivers for KVM platforms, post the choice, lock while running and show what Windows has',async()=>{const f=await fixture(browser);try{
  await goTool(f,'convert');await f.page.locator('#cvBrowse').click();await f.page.waitForFunction(()=>document.querySelector('#cvInfoBoot').textContent==='UEFI (GPT)');
  await f.page.locator('#cvFix > summary').click();assert(await f.page.locator('#cvFixApply').isDisabled(),'nothing to fix up yet');
  assert.deepEqual(await f.page.locator('#cvFixTarget option').evaluateAll(o=>o.map(x=>x.value)),['hyperv','scale','nutanix','proxmox','vsphere','physical']);
  Object.assign(f.state.convert,{status:'success',result:{target:'E:\\Hyper-V\\Disks\\APP01.vhdx',format:'vhdx',passes:1}});await f.page.waitForTimeout(1300);
  assert.equal(await f.page.locator('#cvFixPath').inputValue(),'E:\\Hyper-V\\Disks\\APP01.vhdx','the converted VHDX is offered');
  await f.page.locator('#cvFixTarget').selectOption('proxmox');assert.equal(await f.page.locator('#cvFixDriversLabel').textContent(),'VirtIO drivers folder');
  await f.page.locator('#cvFixDriversBrowse').click();await f.page.waitForFunction(()=>document.querySelector('#cvFixDrivers').value==='F:\\');
  await f.page.locator('#cvFixTools').check();await f.page.locator('#cvFixApply').click();await f.page.waitForTimeout(1300);
  const call=f.convertCalls.filter(c=>c.action==='repair').pop();assert.deepEqual(call.body,{mode:'apply',path:'E:\\Hyper-V\\Disks\\APP01.vhdx',target:'proxmox',drivers:['F:\\'],disableVMwareTools:true});
  for(const id of ['#cvFixPath','#cvFixTarget','#cvFixApply','#cvFixUndo','#cvStart','#cvSource']){assert(await f.page.locator(id).isDisabled(),id+' locked while fixing up');}
  assert(!(await f.page.locator('#cvProgress').isVisible()),'the conversion progress is not reused for a fix-up');
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isDisabled(),'collection locks while fixing up');await goTool(f,'convert');
  Object.assign(f.state.convert,{running:false,status:'success',message:'Fixed up: 3 driver packages added and 4 settings changed. Undo puts them back.',repair:{ok:true,mode:'Apply',boot:{partitionStyle:'GPT',firmware:'uefi',systemPartition:true},
   windows:[{partition:3,productName:'Windows Server 2019 Datacenter',build:17763,architecture:'amd64',drivers:[{name:'viostor',present:true,start:0,file:true},{name:'storahci',present:true,start:0,file:true}],vmwareTools:true,vmwareServices:['VMTools']}],
   findings:[{severity:'good',message:'A VirtIO storage driver is in this Windows installation.'},{severity:'info',message:'<b>not markup</b>'}],applied:{record:'C:\\r.json',drivers:['oem3.inf'],changes:[{key:'ControlSet001\\Services\\storahci',name:'Start',old:3,existed:true,new:0}],overrides:[]}},log:['Opening E:\\Hyper-V\\Disks\\APP01.vhdx for changes.','Set ControlSet001\\Services\\storahci Start to 0 (was 3).']});
  await f.page.waitForTimeout(1300);
  assert.equal(await f.page.locator('#cvFixStatus').textContent(),'Fixed up: 3 driver packages added and 4 settings changed. Undo puts them back.');
  assert.equal(await f.page.locator('#cvFixWindows').textContent(),'Windows Server 2019 Datacenter (build 17763)');assert.equal(await f.page.locator('#cvFixStorage').textContent(),'VirtIO block (starts at boot), SATA (AHCI) (starts at boot)');
  assert.equal(await f.page.locator('#cvFixFindings b').count(),0,'findings are text');assert((await f.page.locator('#cvFixFindings').textContent()).includes('Changed storahci Start to 0.'));
  assert((await f.page.locator('#cvLog').textContent()).includes('storahci Start to 0'));assert(await f.page.locator('#cvFixUndo').isEnabled());
  await f.page.screenshot({path:out+'/convert-fixups.png'});
  f.rejectConvert('repair','No fix-up of this disk was recorded on this computer, so there is nothing to undo.');await f.page.locator('#cvFixUndo').click();await f.page.waitForFunction(()=>document.querySelector('#cvFixStatus').textContent.includes('nothing to undo'));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Disk converter tab: Send to a host connects (trusting a certificate only on request), sends the password once, needs the typed VM name, posts the VM settings and locks while sending',async()=>{const f=await fixture(browser);try{
  await goTool(f,'convert');await f.page.locator('#cvBrowse').click();await f.page.waitForFunction(()=>document.querySelector('#cvInfoBoot').textContent==='UEFI (GPT)');
  await f.page.locator('#cvSend > summary').click();
  assert.deepEqual(await f.page.locator('#cvSendPlatform option').evaluateAll(o=>o.map(x=>x.value)),['vsphere','hyperv','proxmox','nutanix','scale']);
  assert.equal(await f.page.locator('#cvSendPath').inputValue(),'D:\\VMs\\APP01\\APP01-000001.vmdk','the checked disk is offered');
  assert(!(await f.page.locator('#cvSendVM').isVisible()),'VM settings wait for a connection');
  await f.page.locator('#cvSendPlatform').selectOption('hyperv');assert(!(await f.page.locator('#cvSendServer').isVisible()),'Hyper-V needs no server');
  assert((await f.page.locator('#cvSendStatus').textContent()).includes('not a Hyper-V host'));
  await f.page.locator('#cvSendPlatform').selectOption('proxmox');assert.equal(await f.page.locator('#cvSendUserLabel').textContent(),'API token ID (user@realm!token)');
  await f.page.locator('#cvSendServer').fill('untrusted.example.com');await f.page.locator('#cvSendUser').fill('migrate@pve!move');await f.page.locator('#cvSendPassword').fill('token-secret');
  await f.page.locator('#cvSendConnect').click();await f.page.waitForFunction(()=>!document.querySelector('#cvSendCert').classList.contains('hidden'));
  assert((await f.page.locator('#cvSendCertText').textContent()).includes('AA:BB:CC'));assert.equal(await f.page.locator('#cvSendPassword').inputValue(),'','the password is cleared after it is sent');
  await f.page.locator('#cvSendServer').fill('pve.example.com');await f.page.locator('#cvSendConnect').click();await f.page.waitForFunction(()=>!document.querySelector('#cvSendVM').classList.contains('hidden'));
  const connects=f.convertCalls.filter(c=>c.action==='connect');assert.equal(connects[0].body.password,'token-secret');assert.equal(connects[1].body.password,'','the password is sent once');assert.equal(connects[0].body.thumbprint,'');
  assert.deepEqual(await f.page.locator('#cvSendImport option').evaluateAll(o=>o.map(x=>x.value)),['local','local-lvm']);
  assert.equal(await f.page.locator('#cvSendNetwork option b').count(),0,'choices are text');assert.equal(await f.page.locator('#cvSendFirmware').inputValue(),'uefi','firmware follows the disk');
  await f.page.locator('#cvSendName').fill('APP01');await f.page.locator('#cvSendStorage').selectOption('local-lvm');await f.page.locator('#cvSendImport').selectOption('local');await f.page.locator('#cvSendNetwork').selectOption('vmbr0');
  await f.page.locator('#cvSendCPUs').fill('4');await f.page.locator('#cvSendMemory').fill('8');await f.page.locator('#cvSendVLAN').fill('20');await f.page.locator('#cvSendSecureBoot').check();await f.page.locator('#cvSendFolderBrowse').click();await f.page.waitForFunction(()=>document.querySelector('#cvSendFolder').value==='E:\\Hyper-V\\Disks');
  assert(await f.page.locator('#cvSendGo').isDisabled(),'sending needs the typed VM name');await f.page.locator('#cvSendConfirm').fill('APP02');assert(await f.page.locator('#cvSendGo').isDisabled());
  await f.page.locator('#cvSendConfirm').fill('APP01');assert(await f.page.locator('#cvSendGo').isEnabled());await f.page.locator('#cvSendGo').click();await f.page.waitForTimeout(1300);
  const sent=f.convertCalls.filter(c=>c.action==='send').pop();
  assert.deepEqual(sent.body,{source:'D:\\VMs\\APP01\\APP01-000001.vmdk',confirm:'APP01',spec:{platform:'proxmox',name:'APP01',cpus:4,memoryMiB:8192,firmware:'uefi',secureBoot:true,tpm:false,windows:true,guestOs:'Microsoft Windows Server 2022',storage:'local-lvm',importStorage:'local',network:'vmbr0',vlan:20,bus:'virtio',nic:'virtio',controller:'',datacenter:'',compute:'',folder:'E:\\Hyper-V\\Disks',thick:false,start:false}});
  assert(!JSON.stringify(sent.body).includes('token-secret'),'the send never carries the secret');
  assert.equal(await f.page.locator('#cvSendTitle').textContent(),'Uploading 25%');
  for(const id of ['#cvSendGo','#cvSendPlatform','#cvSendName','#cvStart','#cvFixApply']){assert(await f.page.locator(id).isDisabled(),id+' locked while sending');}
  await f.page.keyboard.press('Alt+1');assert(await f.page.locator('#startButton').isDisabled(),'collection locks while sending');await goTool(f,'convert');
  await f.page.screenshot({path:out+'/convert-send.png'});
  Object.assign(f.state.convert,{running:false,status:'success',message:'Created APP01 on Proxmox VE. It is off; check its settings, then start it.'});f.state.convert.send=Object.assign({},f.state.convert.send,{result:{platform:'proxmox',vmId:'105',vmName:'APP01'}});await f.page.waitForTimeout(1300);
  assert.equal(await f.page.locator('#cvSendTitle').textContent(),'VM created');assert(await f.page.locator('#cvSendGo').isDisabled(),'the confirmation is cleared after a send');
  await f.page.locator('#cvSendForget').click();await f.page.waitForFunction(()=>document.querySelector('#cvSendVM').classList.contains('hidden'));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Disk converter tab: This computer lists the local disks for P2V, checks the chosen disk and converts it to a file on another disk',async()=>{const f=await fixture(browser);try{
  await goTool(f,'convert');await f.page.locator('#cvLocal').click();await f.page.waitForFunction(()=>document.querySelectorAll('.cv-local-disk').length===2);
  assert.equal(await f.page.locator('.cv-local-disk').first().textContent(),'Disk 0 · 128 GB · C: · Windows');
  await f.page.locator('.cv-local-disk').first().click();await f.page.waitForFunction(()=>document.querySelector('#cvInfoFormat').textContent.startsWith('Disk 0'));
  assert.equal(await f.page.locator('#cvSource').inputValue(),'\\\\.\\PhysicalDrive0');assert.equal(await f.page.locator('#cvInfoBoot').textContent(),'UEFI (GPT)');assert(!(await f.page.locator('#cvLocalBox').isVisible()));
  await f.page.locator('#cvFolder').click();await f.page.waitForFunction(()=>document.querySelector('#cvTarget').value.startsWith('E:'));assert.equal(await f.page.locator('#cvTarget').inputValue(),'E:\\Hyper-V\\Disks\\SRV-DEMO-01-PhysicalDrive0.vhdx');
  await f.page.locator('#cvStart').click();await f.page.waitForTimeout(1300);
  const start=f.convertCalls.filter(c=>c.action==='start').pop();assert.equal(start.body.source,'\\\\.\\PhysicalDrive0');assert.equal(start.body.format,'vhdx');
  assert(await f.page.locator('#cvLocal').isDisabled(),'the disk list locks while converting');assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});

 await check('Test failover: copies from one round start a disconnected test VM after the typed name; the copies show as held and End test asks for the name again in its own window',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);await goTool(f,'diskcopy');
  assert(await f.page.locator('#vmFailover').isHidden(),'Start VMs from copies is its own tool');assert(await f.page.locator('#vmMediaCard').isVisible(),'receiver media is built in Receive and send disks');await goTool(f,'failover');
  await f.page.locator('#fvRefresh').click();await f.page.waitForFunction(()=>document.querySelectorAll('[data-fv-copy]').length===3);
  assert(await f.page.locator('[data-fv-copy="SQL01-disk0.vhdx"]').isDisabled(),'a copy being received cannot be chosen');
  assert((await f.page.locator('#fvCopies').textContent()).includes('being received now. It unlocks by itself when this round finishes'));
  // Finished copies of the newest round are ticked without a click, and the button says why it is still disabled.
  assert(await f.page.locator('[data-fv-copy="APP01-disk0.vhdx"]').isChecked());assert(await f.page.locator('[data-fv-copy="APP01-disk1.vhdx"]').isChecked());
  // A test VM is named NAME-TEST and confirmed for you; the button says why when something is missing.
  assert.equal(await f.page.locator('#fvConfirm').inputValue(),'APP01-TEST');assert.equal(await f.page.locator('#fvWhy').textContent(),'');
  // Production fills the source's network: the VMware port group's VLAN and the host's only external switch.
  assert((await f.page.locator('#fvNetSource').textContent()).includes('test VM starts with its network not connected'));
  await f.page.locator('#fvModeProd').check();
  assert.equal(await f.page.locator('#fvSwitch').inputValue(),'LAN');assert.equal(await f.page.locator('#fvVlan').inputValue(),'20');
  assert((await f.page.locator('#fvNetSource').textContent()).includes('VMware port group VM-Servers of APP01'));
  await f.page.locator('#fvModeTest').check();
  assert.equal(await f.page.locator('#fvSwitch').inputValue(),'','back to a test: not connected again');assert.equal(await f.page.locator('#fvVlan').inputValue(),'');
  // A test VM on an external switch would meet the running source: warned, and it needs a tick.
  await f.page.locator('#fvSwitch').selectOption('LAN');await f.page.locator('#fvVlan').fill('120');
  assert(await f.page.locator('#fvNetWarn').isVisible());assert((await f.page.locator('#fvNetWarnText').textContent()).includes('LAN is an external switch (VLAN 120)'));
  assert(await f.page.locator('#fvStartButton').isDisabled());assert((await f.page.locator('#fvWhy').textContent()).includes('would join external switch LAN'));
  await f.page.locator('#fvJoinNetwork').check();assert(await f.page.locator('#fvStartButton').isEnabled());
  await f.page.locator('#fvSwitch').selectOption('Isolated test');assert(await f.page.locator('#fvNetWarn').isHidden(),'a private switch is fine');assert(!(await f.page.locator('#fvJoinNetwork').isChecked()));
  // Each adapter has its own network: the source has 2 adapters, so adapter 2 gets its own choice, and the test guard checks it too.
  assert.equal(await f.page.locator('#fvNetLabel').textContent(),'Network adapter 1');assert.equal(await f.page.locator('[data-fv-sw]').count(),1);
  await f.page.locator('[data-fv-sw="2"]').selectOption('LAN');assert(await f.page.locator('#fvNetWarn').isVisible());assert((await f.page.locator('#fvNetWarnText').textContent()).includes('LAN is an external switch on network adapter 2'));
  await f.page.locator('[data-fv-sw="2"]').selectOption('');assert(await f.page.locator('#fvNetWarn').isHidden());
  await f.page.locator('#fvSwitch').selectOption('');await f.page.locator('#fvVlan').fill('');
  await f.page.locator('#fvConfirm').fill('APP01');assert((await f.page.locator('#fvWhy').textContent()).includes('does not match the VM name: type APP01-TEST exactly'));assert(await f.page.locator('#fvStartButton').isDisabled());await f.page.locator('#fvConfirm').fill('');
  assert.equal(await f.page.locator('#fvWhy').textContent(),'Type APP01-TEST in "Type the VM name to confirm".');
  // Sized from the source the agent recorded, with a warning when lowered.
  assert((await f.page.locator('#fvSource').textContent()).includes('From the source (the replication agent on APP01): 6 processors, 12.0 GB memory, UEFI, 2 network adapters'));
  assert.equal(await f.page.locator('#fvCpus').inputValue(),'6');assert.equal(await f.page.locator('#fvMemory').inputValue(),'12');assert.equal(await f.page.locator('#fvAdapters').inputValue(),'2');
  await f.page.locator('#fvCpus').fill('4');assert((await f.page.locator('#fvSizeWarn').textContent()).includes('Lower than the source: 4 processors (the source has 6)'));await f.page.locator('#fvCpus').fill('6');assert(await f.page.locator('#fvSizeWarn').isHidden());
  // The firmware follows the boot disk: a mismatch is explained and Secure boot is hidden for generation 1.
  await f.page.locator('#fvGen').selectOption('1');assert((await f.page.locator('#fvGenWarn').textContent()).includes('uses UEFI (GPT partitions), so Generation 1 will not start it'));assert(await f.page.locator('#fvUefiRow').isHidden());
  await f.page.locator('#fvGen').selectOption('2');assert(await f.page.locator('#fvGenWarn').isHidden());assert(await f.page.locator('#fvUefiRow').isVisible());
  // The list follows the receiver by itself: a copy that finishes unlocks with no click.
  f.failover.copies[2]=Object.assign({},f.failover.copies[2],{busy:true,generation:0});
  await f.page.waitForFunction(()=>document.querySelector('#fvCopies').textContent.includes('SQL01-disk0.vhdx (100 GB, firmware known once finished'),null,{timeout:15000});
  f.failover.copies[2]=Object.assign({},f.failover.copies[2],{busy:false,complete:true,generation:1,round:'s1@2026-11-25T14:10:00Z',job:'s1',recoveryPoint:'2026-11-25T14:10:00Z'});
  await f.page.waitForFunction(()=>!document.querySelector('[data-fv-copy="SQL01-disk0.vhdx"]').disabled,null,{timeout:15000});
  assert(!(await f.page.locator('[data-fv-copy="SQL01-disk0.vhdx"]').isChecked()),'a copy that finishes later is not added to the disks already chosen');
  f.failover.copies[2]=Object.assign({},f.failover.copies[2],{busy:true,complete:false,generation:0});
  await f.page.waitForFunction(()=>document.querySelector('[data-fv-copy="SQL01-disk0.vhdx"]').disabled,null,{timeout:15000});
  await f.page.locator('[data-fv-copy="APP01-disk0.vhdx"]').check();await f.page.locator('[data-fv-copy="APP01-disk1.vhdx"]').check();
  assert.equal(await f.page.locator('#fvName').inputValue(),'APP01-TEST');assert.equal(await f.page.locator('#fvGen').inputValue(),'2','a GPT boot disk starts as generation 2');
  assert.equal(await f.page.locator('#fvSwitch').inputValue(),'','a test VM starts disconnected');assert.equal(await f.page.locator('#fvSwitch option').count(),3);
  assert(await f.page.locator('#fvStartButton').isDisabled());await f.page.locator('#fvConfirm').fill('app01-test');assert(await f.page.locator('#fvStartButton').isEnabled());
  await f.page.locator('#fvStartButton').click();await f.page.waitForFunction(()=>document.querySelector('#fvList').textContent.includes('APP01-TEST'));
  const start=f.replCalls.filter(c=>c.action==='failover'&&c.method==='POST')[0].body;
  assert.deepEqual(start,{action:'start',confirm:'app01-test',request:{mode:'test',name:'APP01-TEST',copies:['APP01-disk0.vhdx','APP01-disk1.vhdx'],generation:2,cpus:6,memoryMB:12288,secureBoot:'windows',tpm:false,switch:'',vlan:0,start:true,adapters:2,networks:[{switch:'',vlan:0},{switch:'',vlan:0}]}});
  assert((await f.page.locator('#fvList').textContent()).includes('Do not activate the test VM'));assert((await f.page.locator('#fvNext').textContent()).includes('Test running: APP01-TEST'));
  assert((await f.page.locator('#fvCopies').textContent()).includes('in use: test failover APP01-TEST'));
  // Rule 153: the list holds no confirmation field; End test opens its own window.
  const end=f.page.locator('[data-fv-end="f1"]');assert(await end.isEnabled());assert.equal(await f.page.locator('#fvList input').count(),0);
  // The list refreshes every 4 seconds: an unchanged answer leaves the page alone (no jump while scrolled).
  await f.page.evaluate(()=>{document.querySelector('#fvList li').simmMark=1;});await f.page.waitForTimeout(5500);
  assert(await f.page.evaluate(()=>document.querySelector('#fvList li').simmMark===1),'an unchanged refresh rebuilt the list');
  await end.click();await f.page.waitForFunction(()=>document.querySelector('#migrateDialog').open);
  assert(await f.page.locator('#migrateConfirmButton').isDisabled());await f.page.locator('#migrateConfirmInput').fill('APP01-TEST');
  await f.page.locator('#migrateConfirmButton').click();await f.page.waitForFunction(()=>document.querySelector('#fvRunning').classList.contains('hidden')&&!document.querySelector('#migrateDialog').open);
  assert((await f.page.locator('#fvStatus').textContent()).includes('catches up'));
  assert((await f.page.locator('#fvNext').textContent()).includes('Next: cut over'));await f.page.locator('[data-fv-next="replicate"]').click();await f.page.waitForFunction(()=>!document.querySelector('#tabReplication').classList.contains('hidden'));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});

 await check('Replication tab: local Windows and Linux setup is guided, existing agents can be paired, and no remote installation is offered',async()=>{const f=await fixture(browser);try{
  await goTool(f,'replicate');
  assert.equal(await f.page.locator('#rpPush,#rpHosts,#rpPlatform,#rpSignIn').count(),0,'remote installation controls must be absent');
  if(await f.page.locator('#rpSetupFold').getAttribute('open')===null){await f.page.locator('#rpSetupFold > summary').click();}
  await f.page.locator('#rpSetup > summary').click();
  await f.page.locator('#rpWindowsSetup > summary').click();
  assert((await f.page.locator('#rpWindowsCommand').textContent()).includes('Server-Inventory-Configuration-Manager.exe --agent-install'));
  await f.page.locator('#rpLinuxSetup > summary').click();
  assert((await f.page.locator('#rpLinuxCommand').textContent()).includes('sudo ./simm-agent-linux-amd64 --agent-install'));
  assert.equal(await f.page.locator('#rpSetup [data-rp-copy-setup]').count(),2,'both platforms have a Copy command button');
  await layoutAt(f,'Local agent setup');
  assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),'setup commands must wrap inside their cards');
  assert(await f.page.locator('#rpManual').getAttribute('open')!==null,'pairing is ready without an extra setup step');
  await f.page.locator('#rpAddAddress').fill('web01.example.com:44390');
  await f.page.locator('#rpAddThumbprint').fill('3F9A');await f.page.locator('#rpAddKey').fill('abcdefghijklmnopqrstuvwxyz234567');
  await f.page.locator('#rpAdd').click();await f.page.waitForFunction(()=>document.querySelector('#rpAddStatus').textContent.includes('Added'));
  assert.equal(f.replCalls.filter(c=>c.action==='push').length,0,'local setup must never post a remote install');
  assert.deepEqual(f.replCalls.filter(c=>c.action==='agent'&&c.body.action==='add').map(c=>c.body),[{action:'add',address:'web01.example.com:44390',thumbprint:'3F9A',key:'abcdefghijklmnopqrstuvwxyz234567'}]);
  assert.equal(await f.page.locator('#rpAddKey').inputValue(),'','the pairing key is cleared once sent');
  assert.equal(await f.page.locator('#rpSetup').getAttribute('open'),null,'setup collapses after pairing');
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});

 await check('Replication tab: Alt+8 reaches it; existing locally configured agents stay usable; a job is built from the agent disks and the receiver disks; cutover needs the typed job name',async()=>{const f=await fixture(browser);try{
  await goTool(f,'replicate');assert.equal(await f.page.locator('[data-tool="replicate"]').getAttribute('aria-pressed'),'true');assert((await f.page.locator('#rpPushTitle').textContent()).includes('servers you are copying'));
  await f.page.waitForFunction(()=>document.querySelector('#rpAgents').textContent.includes('No servers yet'));
  Object.assign(f.repl,{pushing:false,serial:1,pushResults:[{host:'app01.example.com',ok:true},{host:'sql01.example.com',ok:false,error:'the account or password was refused by sql01.example.com'}],
   agents:[{id:'ag1',name:'APP01',address:'app01.example.com:44390',thumbprint:'3F:9A',os:'Windows',pushed:true,live:{reachable:true,version:'3.3.0',computer:'APP01',platform:'Windows',jobs:[],alerts:[{id:1,time:'2026-11-25T13:10:00Z',job:'x',jobName:'FILE01',level:'warning',kind:'rpo',text:'FILE01 is behind: its recovery point is 32 minutes old, more than the 15 minutes allowed.',cleared:false}]}}],
   summary:{agents:1,unreachable:0,jobs:0,healthy:0,behind:0,failing:0,paused:0,cutOver:0,alerts:1}});
  await f.page.waitForFunction(()=>document.querySelector('#rpAgents').textContent.includes('APP01'));
  assert.equal(f.replCalls.filter(c=>c.action==='push').length,0);
  assert((await f.page.locator('#rpAlerts').textContent()).includes('FILE01 is behind'));assert.equal(await f.page.locator('#replicationTabBadge').textContent(),'1 alert');
  await f.page.locator('[data-rp-new="ag1"]').click();await f.page.waitForFunction(()=>document.querySelectorAll('[data-rp-disk]').length===2);
  assert.equal(await f.page.locator('[data-rp-target="0"]').inputValue(),'APP01-disk0.vhdx');assert((await f.page.locator('#rpJobDisks').textContent()).includes('(spanned)'));
  await f.page.locator('#rpRecvAddress').fill('192.0.2.50');await f.page.locator('#rpRecvThumbprint').fill('3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e');await f.page.locator('#rpRecvCode').fill('K7QMZ-2RT4X-9WBNP-H3VDA');
  await f.page.locator('#rpRecvCheck').click();await f.page.waitForFunction(()=>document.querySelector('[data-rp-target="1"]').tagName==='SELECT');
  assert.equal(await f.page.locator('[data-rp-target="1"]').inputValue(),'disk-1');
  assert.deepEqual(f.replCalls.filter(c=>c.action==='agent'&&c.body.action==='receiverdisks').at(-1).body,{action:'receiverdisks',id:'ag1',address:'192.0.2.50',alternates:[],thumbprint:'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e',code:'K7QMZ-2RT4X-9WBNP-H3VDA'},'the server checks the receiver');
  assert((await f.page.locator('#rpRecvNote').textContent()).includes('Checked from the server'));
  // Copy all from a receiver with several networks: the console cannot
  // reach any of them (it is not the sender), so the server checks each and
  // the job keeps the one the server reached, with the rest as alternates.
  await f.page.locator('#rpRecvAddress').evaluate((e,text)=>{const d=new DataTransfer();d.setData('text/plain',text);e.dispatchEvent(new ClipboardEvent('paste',{clipboardData:d,bubbles:true,cancelable:true}));},'Receiver: 10.10.100.11:44380\r\nOther addresses: 198.51.100.9:44380\r\nThumbprint: 3F:9A:6C:0E:1B:7D:4A:25:C8:E0:F1:3B:6A:9D:2C:4E:7F:0A:1B:3C:5D:7E:9F:2A:4C:6E:8B:0D:1F:3A:5C:7E\r\nPairing code: K7QMZ-2RT4X-9WBNP-H3VDA');
  await f.page.waitForFunction(()=>document.querySelector('#rpRecvAddress').value==='198.51.100.9:44380',null,{timeout:8000});
  await f.page.waitForFunction(()=>document.querySelector('#rpRecvNote').textContent.includes('could not reach 10.10.100.11:44380'));
  await f.page.waitForFunction(()=>document.querySelector('[data-rp-target="1"]').tagName==='SELECT');
  await f.page.locator('#rpInterval').selectOption('5');await f.page.locator('#rpLimit').fill('100');await f.page.locator('#rpBusinessLimit').fill('20');await f.page.locator('#rpBusinessStart').fill('8');await f.page.locator('#rpBusinessEnd').fill('18');
  await f.page.locator('#rpServices').fill('MSSQLSERVER, W3SVC');await f.page.locator('#rpJobSave').click();
  await f.page.waitForFunction(()=>!document.querySelector('#rpDetails').classList.contains('hidden'));
  assert.deepEqual(f.replCalls.filter(c=>c.action==='job'&&c.body.action==='save').map(c=>c.body),[{agent:'ag1',action:'save',spec:{id:'',name:'APP01',disks:[{source:'0',target:'disk-0'},{source:'1',target:'disk-1'}],receiver:{address:'198.51.100.9:44380',alternates:['10.10.100.11:44380'],thumbprint:'3F9A6C0E1B7D4A25C8E0F13B6A9D2C4E7F0A1B3C5D7E9F2A4C6E8B0D1F3A5C7E',code:'K7QMZ-2RT4X-9WBNP-H3VDA'},intervalMinutes:5,rpoMinutes:15,compress:true,compressLevel:'',throttle:{limitMbps:100,businessMbps:20,businessStart:8,businessEnd:18},stopServices:['MSSQLSERVER','W3SVC'],shutdownAfterCutover:true,fullReadAtCutover:false,rescanFirst:false,allowLive:false,space:{reservePercent:10,reserveGB:20}}}]);
  assert(await f.page.locator('#rpEditor').isHidden());assert.equal(await f.page.locator('#rpRecvCode').inputValue(),'','the pairing code is cleared');
  await f.page.waitForFunction(()=>document.querySelector('#rpDetailsFacts').textContent.includes('Every 5 minutes'));
  assert((await f.page.locator('#rpAgents').textContent()).includes('Up to date'));
  await f.page.locator('#rpCutOpen').click();await f.page.waitForFunction(()=>document.querySelector('#rpCutForm').open);assert.deepEqual(await inlineActionForms(f.page),[],'the cutover options open in their own window');
  assert(await f.page.locator('#rpCutover').isDisabled(),'cutover needs the typed name');
  assert(await f.page.locator('#rpFinishByHand').isDisabled(),'finishing by hand needs the typed name');
  await f.page.locator('#rpCutoverTyped').fill('app01');assert(await f.page.locator('#rpCutover').isEnabled());assert(await f.page.locator('#rpFinishByHand').isEnabled());
  await f.page.locator('#rpCutCancel').click();await f.page.waitForFunction(()=>!document.querySelector('#rpCutForm').open);
  await f.page.locator('#rpLogButton').click();await f.page.waitForFunction(()=>document.querySelector('#rpLog').textContent.includes('Round 2 finished'));
  // Receiver-media jobs offer the platform test failover.
  await f.page.waitForFunction(()=>!document.querySelector('#ttSection').classList.contains('hidden'));
  await f.page.locator('#ttOpen').click();await f.page.waitForFunction(()=>document.querySelector('#ttForm').open);
  assert.equal(await f.page.locator('#ttSource').inputValue(),'APP01');assert.equal(await f.page.locator('#ttName').inputValue(),'APP01-TEST');
  assert(await f.page.locator('#ttStart').isDisabled(),'start needs a connection and the typed name');
  await f.page.locator('#ttPlatform').selectOption('proxmox');assert((await f.page.locator('#ttUserLabel').textContent()).includes('API token ID'));assert(await f.page.locator('#ttNodeField').isVisible());
  await f.page.locator('#ttServer').fill('pve1.example.com');await f.page.locator('#ttUser').fill('migrate@pve!move');await f.page.locator('#ttPassword').fill('Synthetic-Token-Secret');
  await f.page.locator('#ttConnectButton').click();await f.page.waitForFunction(()=>document.querySelector('#ttConnected').textContent.includes('Connected to Proxmox VE at pve1.example.com'));
  assert.equal(await f.page.locator('#ttPassword').inputValue(),'','the token secret is cleared once sent');assert(await f.page.locator('#ttConnect').isHidden());
  await f.page.locator('#ttTyped').fill('app01-test');await f.page.locator('#ttStart').click();
  await f.page.waitForFunction(()=>document.querySelector('#ttLog').textContent.includes('Pausing APP01')&&!document.querySelector('#ttForm').open);
  assert.deepEqual(f.replCalls.filter(c=>c.action==='targettest'&&c.method==='POST').map(c=>c.body),[{action:'start',agent:'ag1',job:'a1b2c3d4e5f60718',sourceVM:'APP01',name:'APP01-TEST',confirm:'app01-test'}]);
  assert(await f.page.locator('#ttCancel').isVisible());
  Object.assign(f.targetTest,{running:false,log:f.targetTest.log.concat(['14:31:10  APP01-TEST is running from the recovery point of 2026-11-25 14:19:23 UTC with its network disconnected.']),tests:[{id:'t1',platform:'proxmox',server:'pve1.example.com',agent:'ag1',job:'a1b2c3d4e5f60718',jobName:'APP01',sourceVM:'APP01',sourceID:'150',name:'APP01-TEST',vmID:'205',recoveryPoint:'2026-11-25T14:19:23Z',started:'2026-11-25T14:31:10Z'}]});
  await f.page.waitForFunction(()=>document.querySelector('#ttTests').textContent.includes('APP01-TEST runs on pve1.example.com'),null,{timeout:15000});
  assert.equal(await f.page.locator('#ttTests input').count(),0,'End test asks in its own window');
  await f.page.locator('[data-tt-end="t1"]').click();await f.page.waitForFunction(()=>document.querySelector('#migrateDialog').open);
  await f.page.locator('#migrateConfirmInput').fill('APP01-TEST');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>document.querySelector('#ttLog').textContent.includes('replica was not touched'));
  assert.deepEqual(f.replCalls.filter(c=>c.action==='targettest'&&c.body.action==='end').map(c=>c.body),[{action:'end',id:'t1',confirm:'APP01-TEST'}]);
  await f.page.waitForFunction(()=>!document.querySelector('#rpRunbook').disabled);await f.page.locator('#rpRunbook').click();await f.page.waitForFunction(()=>!document.querySelector('#rpRunbookDocx').classList.contains('hidden'));
  assert.equal(f.replCalls.filter(c=>c.action==='runbook').length,1);assert(f.opens.includes('replrunbook'));await f.page.locator('#rpRunbookDocx').click();await f.page.waitForFunction(()=>true);
  await f.page.setViewportSize({width:1440,height:1000});await f.page.evaluate(()=>document.activeElement.blur());await f.page.locator('.rp-body').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:out+'/replication-1440x1000.png'});await f.page.locator('.rp-body').evaluate(e=>{const h=document.querySelector('.rp-heading');e.scrollTop=h.offsetTop-e.offsetTop-8;});await f.page.screenshot({path:out+'/replication-jobs-1440x1000.png'});
  await f.page.locator('#rpCutOpen').click();await f.page.locator('#rpCutoverTyped').fill('app01');await f.page.locator('#rpCutover').click();await f.page.waitForFunction(()=>document.querySelector('#rpDetailsStatus').textContent.includes('Cutting over')&&!document.querySelector('#rpCutForm').open);
  assert.deepEqual(f.replCalls.filter(c=>c.action==='job'&&c.body.action==='cutover').map(c=>c.body),[{agent:'ag1',id:'a1b2c3d4e5f60718',action:'cutover',typed:'app01'}]);
  assert(f.replCalls.every(c=>c.token==='workspace-test'));assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('New migration: one sequence of screens picks VMs, fills the target, maps networks, recommends the way, sets waves and timed cutovers, checks, and starts a migration plan with one tick box (the default confirmation)',async()=>{const f=await fixture(browser);try{f.state.ui={schema:1,confirmStyle:'tick'};
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.vm.inventory.vms[1].snapshots=[{name:'before patch',created:'2026-10-06T00:00:00Z'}];
  f.vm.inventory.vms.find(v=>v.id==='vm-app01').mediaImages=['[DS-SSD-01] ISO Files/en_windows_server_2022.iso'];
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  await f.page.keyboard.press('Alt+5');assert.equal(await f.page.locator('[data-tool="wizard"]').getAttribute('aria-pressed'),'true','New migration is the first thing in Migration and replication');
  assert(await f.page.locator('#toolsAdvancedTitle').isVisible(),'the separate tools are listed under More tools');
  assert.equal(await f.page.locator('#nwWhy').textContent(),'Choose what you are moving.');assert(await f.page.locator('#nwNext').isDisabled());
  await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  assert(await f.page.locator('[data-nw-pick="vm-legacy03"]').isDisabled(),'a blocked VM cannot be ticked');assert((await f.page.locator('#nwVmList').textContent()).includes('Windows Server 2003 is not supported'),'and the list says why');
  assert.equal(await f.page.locator('#nwWhy').textContent(),'Tick the VMs to move.');
  await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('[data-nw-pick="vm-sql01"]').check();
  assert((await f.page.locator('[data-nw="count"]').textContent()).startsWith('2 VMs ticked'));await f.page.screenshot({path:out+'/new-migration-what-1440x1000.png'});
  await f.page.locator('#nwFilter').fill('sql');assert.equal(await f.page.locator('#nwVmList [data-nw-pick]').count(),1,'search narrows the list');assert.equal(await f.page.evaluate(()=>document.activeElement.id),'nwFilter','typing keeps focus');await f.page.locator('#nwFilter').fill('');
  await f.page.locator('#nwNext').click();
  assert.equal(await f.page.locator('#nwStepper .wz-stepper-item.current').textContent(),'2Where');
  await f.page.locator('[data-nw-target="here"]').click();
  assert.equal(await f.page.locator('#nwCopyRoot').inputValue(),'D:\\Hyper-V\\Disks','the copy folder comes from the host');
  assert.equal(await f.page.locator('[data-nw-switch]').count(),1,'only the networks the chosen VMs use');
  assert.equal(await f.page.locator('[data-nw-vlan="VM-Servers"]').inputValue(),'20','the VLAN comes from the source');
  assert.equal(await f.page.locator('#nwWhy').textContent(),'Choose a switch for VM-Servers.');
  await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');assert.equal(await f.page.locator('#nwWhy').textContent(),'');await f.page.screenshot({path:out+'/new-migration-where-1440x1000.png'});
  await f.page.locator('#nwNext').click();
  assert.equal(await f.page.locator('[data-nw-method="plans"]').getAttribute('aria-pressed'),'true','a migration plan is recommended for this host');
  assert((await f.page.locator('[data-nw-method="plans"]').textContent()).includes('Recommended'));assert((await f.page.locator('[data-nw-method="plans"]').textContent()).includes('Pick this when'));
  assert(await f.page.locator('#nwAdvanced').isVisible());assert(await f.page.locator('#nwSync').isHidden(),'advanced options stay folded');
  await f.page.locator('[data-nw-method="movevms"]').click();assert.equal((await f.page.locator('#nwNext').textContent()),'Continue in Move VMs','another way hands off, and says so');assert(!(await f.page.locator('#nwStep').textContent()).includes('Options for a migration plan'),'only the chosen way\'s options are shown');
  await f.page.locator('[data-nw-method="plans"]').click();await f.page.screenshot({path:out+'/new-migration-how-1440x1000.png'});
  {assert(await f.page.locator('#nwEject').isChecked(),'ejecting CD/DVD images is offered, ticked, for a VM whose drive names an ISO');const t=await f.page.locator('label:has(#nwEject)').textContent();assert(t.includes('APP01: en_windows_server_2022.iso')&&t.includes('no longer exists'),t);}await f.page.locator('#nwAdvanced summary').click();await f.page.locator('#nwSync').selectOption('30');
  {await f.page.locator('#nwSizes summary').click();await f.page.locator('[data-nw-size="vm-sql01"]').click();await f.page.locator('#szDialog').waitFor({state:'visible'});
   assert((await f.page.locator('#szSource').innerText()).includes('On VMware'),'the size dialog says what the VM has on VMware');
   await f.page.locator('#szMemory').fill('8');await f.page.locator('#szCpus').fill('2');await f.page.locator('#szSave').click();await f.page.locator('#szDialog').waitFor({state:'hidden'});
   assert((await f.page.locator('[data-nw-size-row="vm-sql01"]').innerText()).includes('8.0 GB of memory, 2 processors'),'the chosen size shows in the list');
   assert((await f.page.locator('#nwSizes summary').innerText()).includes('1 changed'));}
  await f.page.locator('#nwNext').click();
  const at=new Date(Date.now()+48*3600000),pad=n=>String(n).padStart(2,'0'),local=at.getFullYear()+'-'+pad(at.getMonth()+1)+'-'+pad(at.getDate())+'T22:00';
  const waves=await f.page.locator('[data-nw-cutmode]').evaluateAll(n=>n.map(x=>x.getAttribute('data-nw-cutmode')));assert(waves.length>=1);
  await f.page.locator('[data-nw-cutmode="'+waves[0]+'"]').selectOption('at');assert((await f.page.locator('#nwWhy').textContent()).startsWith('Choose the cutover time'));
  await f.page.locator('[data-nw-cutat="'+waves[0]+'"]').fill(local);
  await f.page.locator('[data-nw-wave="vm-sql01"]').selectOption(String(Math.max(...waves.map(Number))+1));await f.page.screenshot({path:out+'/new-migration-when-1440x1000.png'});
  await f.page.locator('#nwNext').click();
  assert((await f.page.locator('.nw-checks').textContent()).includes('VMware snapshots'),'snapshots are caught before Start');assert(await f.page.locator('#nwNext').isDisabled());
  {const kinds=await f.page.locator('#nwChecks > li').evaluateAll(n=>n.map(x=>x.classList.contains('block')?0:x.classList.contains('warn')?1:2));assert.deepEqual(kinds,kinds.slice().sort(),'blockers first, then notes, then passes');
   assert(/^\d+ checks? to fix, \d+ notes?, \d+ passed$/.test(await f.page.locator('#nwChecksHead .nw-checks-count').textContent()));
   assert.equal(await f.page.locator('#nwFixAll').textContent(),'Fix all (1)');assert((await f.page.locator('#nwChecksHead .nw-fixall-why').textContent()).includes('remove VMware snapshots (the VMs keep running)'));
   const y=await f.page.locator('#nwChecks').evaluate(e=>e.getBoundingClientRect().top);
   await f.page.locator('#nwRecheck').click();await f.page.waitForFunction(()=>/checked again at/.test(document.querySelector('#nwChecksHead').textContent));
   assert(Math.abs(y-await f.page.locator('#nwChecks').evaluate(e=>e.getBoundingClientRect().top))<1,'Recheck moves nothing');
   await f.page.locator('#nwFixAll').click();assert((await f.page.locator('#migrateConfirmTickLabel').textContent()).includes('every snapshot of 1 VM'),'Fix all removes snapshots through the usual confirmation');await f.page.locator('#migrateDialogCancel').click();}
  await f.page.locator('#nwSnapshots').click();assert(await f.page.locator('#migrateDialog').isVisible());assert(!await f.page.locator('#migrateConfirmInput').isVisible());assert((await f.page.locator('#migrateConfirmTickLabel').textContent()).includes('every snapshot of 1 VM'));assert(await f.page.locator('#migrateConfirmButton').isDisabled());await f.page.locator('#migrateDialogCancel').click();
  f.vm.inventory.vms[1].snapshots=[];f.state.vmware.inventorySerial=2;
  await f.page.waitForFunction(()=>!document.querySelector('#nwSnapshots'),null,{timeout:15000});
  {const t=await f.page.locator('.nw-summary').textContent();assert(t.includes('VM-Servers to Isolated VLAN 20'),t);}
  assert(await f.page.locator('#nwPreflight').evaluate(d=>d.open),'the optional SQL and DC checks open for a VM named like a SQL Server');assert.equal(await f.page.locator('#nwPreflight [data-pf-vm]').first().getAttribute('data-pf-vm'),'vm-sql01','likely ones first');assert(await f.page.locator('#pfNwRun').isVisible());
  const name=await f.page.locator('#nwName').inputValue();assert(name.startsWith('Migration '));
  assert.equal(await f.page.locator('#nwWhy').textContent(),'Tick "I understand" to start '+name+'.');
  assert(!await f.page.locator('#nwConfirm').isVisible(),'no name to type');assert((await f.page.locator('label:has(#nwConfirmTick)').textContent()).includes('I understand Start creates the migration '+name));
  await f.page.locator('#nwConfirmTick').check();assert(!await f.page.locator('#nwNext').isDisabled());await f.page.screenshot({path:out+'/new-migration-review-1440x1000.png'});await f.page.locator('#nwNext').click();
  await f.page.waitForFunction(()=>document.querySelector('#nwStepper .wz-stepper-item.current')&&document.querySelector('#nwStepper .wz-stepper-item.current').textContent==='6Status',null,{timeout:15000});
  const saved=f.vmwareCalls.filter(c=>c.action==='plan'&&c.method==='POST').pop();const net=saved.body.plan.networks.find(n=>n.source==='VM-Servers');assert.equal(net.targetName,'Isolated');assert.equal(net.targetVlan,'20');
  assert(saved.body.plan.vms.find(v=>v.id==='vm-sql01').manual,'a wave changed here is kept by later suggestions');
  const created=f.planCalls.find(c=>c.body.action==='create');assert.deepEqual(created.body.vmIds.sort(),['vm-app01','vm-sql01']);assert.equal(created.body.settings.copyRoot,'D:\\Hyper-V\\Disks');assert.equal(created.body.settings.syncMinutes,30);assert.equal(created.body.settings.disconnectSource,true);assert.equal(created.body.settings.ejectMedia,true,'the Eject tick reaches the plan');
  assert.deepEqual(created.body.sizes,{'vm-sql01':{memoryMB:8192,cpus:2,dynamic:false}},'the Hyper-V size reaches the plan');
  const cut=f.planCalls.find(c=>c.body.action==='cutover');assert(cut,'the timed cutover is scheduled at Start');assert.equal(cut.body.confirm,name);assert.equal(cut.body.vmIds.length,1);assert.equal(new Date(cut.body.at).getHours(),22);
  await f.page.waitForSelector('[data-nw-filter="total"]');assert((await f.page.locator('#nwStatusHead').textContent()).includes(name));
  assert(await f.page.locator('#nwCutOpen').isDisabled());
  f.plans.plans[0].vms[0]=Object.assign(f.plans.plans[0].vms[0],{state:'ready',seeded:true,wave:1});f.plans.plans[0].vms[1]=Object.assign(f.plans.plans[0].vms[1],{state:'copying',wave:2,live:{percent:40,bytesRead:42949672960,bytesPerSecond:104857600,secondsLeft:600,elapsed:400}});f.plans.plans[0].summary=Object.assign(f.plans.plans[0].summary,{waiting:0,copying:1,ready:1});
  await f.page.waitForFunction(()=>document.querySelector('#nwStatusBody').textContent.includes('40%'),null,{timeout:15000});
  await f.page.locator('[data-nw-filter="copying"]').click();assert.equal(await f.page.locator('#nwStatusBody [data-nw-row]').count(),1,'tiles filter the list');await f.page.locator('[data-nw-filter="copying"]').click();
  await f.page.screenshot({path:out+'/new-migration-status-1440x1000.png'});
  await f.page.locator('[data-nw-row="'+f.plans.plans[0].vms[0].id+'"]').check();assert(!await f.page.locator('#nwCutOpen').isDisabled());assert.equal(await f.page.locator('#nwStatusMsg').textContent(),'');
  for(const width of [1904,2560]){await f.page.setViewportSize({width,height:1000});await f.page.waitForTimeout(100);await f.page.locator('#nwCutOpen').scrollIntoViewIfNeeded();await f.page.screenshot({path:out+'/new-migration-status-'+width+'.png'});const apart=await apartControls(f.page);assert.deepEqual(apart,[],'Status at '+width+': '+apart.join('; '));assert.deepEqual(await inlineActionForms(f.page),[],'the cutover options are not in the status list');}
  await f.page.setViewportSize({width:1440,height:1000});
  await f.page.locator('#nwCutOpen').click();await f.page.waitForFunction(()=>document.querySelector('#nwActForm').open);
  assert(await f.page.locator('#nwCutNow').isDisabled());assert((await f.page.locator('#nwActWhy').textContent()).startsWith('Tick "I understand"'));assert(!await f.page.locator('#nwSrvActConfirmTick').isVisible(),'only the cutover\'s own confirmation shows');
  await f.page.locator('#nwCutConfirmTick').check();await f.page.locator('#nwCutNow').click();
  for(let i=0;i<100&&f.planCalls.filter(c=>c.body.action==='cutover').length<2;i++){await new Promise(r=>setTimeout(r,50));}const now=f.planCalls.filter(c=>c.body.action==='cutover').pop();assert.equal(now.body.at,'now');assert.equal(now.body.confirm,name);
  await f.page.waitForFunction(()=>!document.querySelector('#nwActForm').open,null,{timeout:15000});
  await f.page.setViewportSize({width:1008,height:690});await f.page.locator('[data-nw-step]').first().waitFor();
  assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1),'no horizontal scroll at 1024x768');
  await f.page.setViewportSize({width:1440,height:1000});
  {const before={sync:await f.page.evaluate(()=>1)};await f.page.locator('#nwAnother').click();
   await f.page.waitForSelector('[data-nw-source="vms"][aria-pressed="true"], [data-nw-source="vms"].selected, #nwVmList',{timeout:5000});
   assert.equal(await f.page.locator('#nwVmList [data-nw-pick]:checked').count(),0,'another migration starts with nothing ticked');
   await f.page.locator('[data-nw-pick="vm-web02"]').check();await f.page.locator('#nwNext').click();
   assert.equal(await f.page.locator('[data-nw-target="here"]').getAttribute('aria-pressed'),'true','the target is kept');
   assert.equal(await f.page.locator('[data-nw-switch="VM-Servers"]').count(),0);await f.page.locator('[data-nw-switch="VM-DMZ"]').selectOption('Isolated');assert.equal(await f.page.locator('#nwWhy').textContent(),'');
   await f.page.locator('#nwNext').click();assert.equal(await f.page.locator('[data-nw-method="plans"]').getAttribute('aria-pressed'),'true','the way is kept');
   await f.page.locator('#nwAdvanced summary').click();assert.equal(await f.page.locator('#nwSync').inputValue(),'30','the options are kept');}
 }finally{await f.close();}});
 await check('Cutover actions and dry run: New migration takes a new address, DNS records previewed and approved, services, a command and scripts, estimates time and space in Review, and Migration plans shows each VM\'s actions with DNS waiting for approval',async()=>{const f=await fixture(browser);try{f.state.ui={schema:1,confirmStyle:'tick'};
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.vm.inventory.vms.forEach(v=>{v.snapshots=[];});
  const app=f.vm.inventory.vms.find(v=>v.id==='vm-app01');app.guestHostName='app01.example.com';app.nics=app.nics||[];if(app.nics[0]){app.nics[0].dnsServers=['10.0.20.5'];}
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  await f.page.keyboard.press('Alt+5');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();
  await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');await f.page.locator('#nwNext').click();
  assert(await f.page.locator('#nwCutover').isVisible()&&!(await f.page.locator('#nwCutover').evaluate(d=>d.open)),'cutover actions are offered, folded');
  await f.page.locator('#nwCutover summary').click();
  await f.page.locator('#nwCxAddr0').fill('10.0.30.15 255.255.255.0');await f.page.locator('#nwCxGw0').fill('10.0.30.1');await f.page.locator('#nwCxSvc0').fill('W3SVC, AppService');await f.page.locator('#nwCxCmd0').fill('ipconfig /registerdns');
  await f.page.locator('#nwCxDnsOn').check();
  if(app.nics[0]){assert.equal(await f.page.locator('#nwCxDnsServer').inputValue(),'10.0.20.5','the DNS server comes from the VM');assert((await f.page.locator('label:has(#nwCxDnsServer)').textContent()).includes('Suggested'));}
  await f.page.locator('#nwCxDnsServer').fill('dc01.example.com');assert((await f.page.locator('label:has(#nwCxDnsServer)').textContent()).includes('Set by you'),'a changed value says so');
  await f.page.locator('#nwCxDnsAuto').selectOption('auto');
  await f.page.locator('#nwCxDnsPreview').click();await f.page.waitForSelector('[data-cx-approve]');
  assert((await f.page.locator('#nwCxDnsPreviews').textContent()).includes('Add A app01.example.com'),'the preview lists each change');
  await f.page.locator('[data-cx-approve]').check();await f.page.screenshot({path:out+'/new-migration-cutover-actions-1440x1000.png',fullPage:true});await layoutAt(f,'New migration cutover actions');
  const pre=f.page.locator('#nwCxPre');assert(await f.page.locator('#nwCutover .path-pick-button').first().isVisible(),'script paths have Browse');
  await f.page.locator('#nwCutover .path-pick-button').first().click();for(let i=0;i<50&&!f.pickCalls.length;i++){await f.page.waitForTimeout(50);}assert.equal(f.pickCalls.at(-1).filter,'script');
  await f.page.waitForFunction(()=>document.querySelector('#nwCxPre').value!=='');await pre.fill('C:\\Scripts\\before.ps1');
  await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();
  {const t=await f.page.locator('.nw-checks').textContent();assert(t.includes('Cutover actions:')&&t.includes('DNS records on dc01.example.com'),t);}
  await f.page.locator('#nwDryRunRun').click();await f.page.waitForSelector('.dr-tile');
  {const t=await f.page.locator('#nwDryRun').textContent();assert(t.includes('Nothing was copied or changed')&&t.includes('assumed'),t);}
  assert.equal(f.cxCalls.find(c=>c.path==='dryrun').body.vmIds[0],'vm-app01');
  await f.page.screenshot({path:out+'/new-migration-dryrun-1440x1000.png'});
  await f.page.locator('#nwConfirmTick').check();await f.page.locator('#nwNext').click();
  for(let i=0;i<100&&!f.planCalls.some(c=>c.body.action==='create');i++){await f.page.waitForTimeout(50);}
  const cx=f.planCalls.find(c=>c.body.action==='create').body.settings.cutoverActions;
  assert.equal(cx.vms[0].address,'10.0.30.15/24');assert.deepEqual(cx.vms[0].services,['W3SVC','AppService']);assert.equal(cx.vms[0].command,'ipconfig /registerdns');
  assert.equal(cx.dns.server,'dc01.example.com');assert.equal(cx.dns.auto,true);assert.equal(cx.dns.approved['vm-app01'],'h-vm-app01');assert.equal(cx.preScript,'C:\\Scripts\\before.ps1');
  // Migration plans: the row shows each step and DNS waiting for approval.
  const p=f.plans.plans[0];p.vms[0]=Object.assign(p.vms[0],{state:'done',seeded:true,cutOver:'2026-11-30T10:00:00Z'});
  f.plans.cutovers=[{vm:'APP01',vmId:'vm-app01',started:'2026-11-30T10:00:00Z',steps:[{key:'pre',title:'Before cutover: before.ps1',state:'done'},{key:'dns',title:'DNS records on dc01.example.com',state:'waiting',message:'The DNS server changed since you approved it.'}]}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane [data-cx-status="APP01"]',{state:'attached'});
  assert.equal(await f.page.locator('#mpPane [data-ac-step="cx"]').getAttribute('data-ac-state'),'warn');
  assert((await f.page.locator('#mpPane [data-cx-status="APP01"]').textContent()).includes('Waiting for you'));
  await f.page.locator('#mpPane [data-cx-dns="APP01"]').click();await f.page.waitForSelector('#migrateDialog[open]');
  assert((await f.page.locator('#migrateDialogText').textContent()).includes('Add A app01.example.com'));await f.page.locator('#migrateConfirmTick').check();await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.cxCalls.some(c=>c.body.action==='applyDNS');i++){await f.page.waitForTimeout(50);}
  const ap=f.cxCalls.find(c=>c.body.action==='applyDNS').body;assert.equal(ap.vm,'APP01');assert.equal(ap.hash,'h-now');assert.equal(ap.confirm,'APP01');
  await layoutAt(f,'cutover actions');
 }finally{await f.close();}});
 await check('Cutover actions for a Linux VM: a new address, services and a command say they are for Windows VMs only, and the scripts still apply',async()=>{const f=await fixture(browser);try{f.state.ui={schema:1,confirmStyle:'tick'};
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.vm.inventory.vms.forEach(v=>{v.snapshots=[];});
  f.vm.inventory.vms.push(vmFixtureVM('LIN01',{hvFindings:[],vm:{guestId:'ubuntu64Guest',guestOs:'Ubuntu Linux (64-bit)',guestOsRunning:'Ubuntu 22.04.4 LTS',firmware:'bios',secureBoot:false}}));
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('[data-nw-pick="vm-lin01"]').check();await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();
  await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');await f.page.locator('#nwNext').click();
  await f.page.locator('#nwCutover summary').click();await f.page.waitForSelector('[data-cx-vm="vm-lin01"]');
  const lin=f.page.locator('[data-cx-vm="vm-lin01"]');
  assert.equal(await lin.getAttribute('data-cx-linux'),'1','the Linux VM is marked');
  assert((await lin.textContent()).includes('Not available for Linux'),'the Linux VM says why its fields are off');
  for(const id of ['Addr','Gw','Dns','Svc','Cmd','CmdMin']){const i=lin.locator('#nwCx'+id+'1');assert(await i.isDisabled(),id+' is off for Linux');assert.equal(await i.getAttribute('placeholder'),'Windows VMs only');}
  assert(!(await f.page.locator('#nwCxAddr0').isDisabled()),'the Windows VM keeps its fields');
  await f.page.locator('#nwCxSvc0').fill('W3SVC');await f.page.locator('#nwCxPost').fill('C:\\Scripts\\after.cmd');
  await layoutAt(f,'cutover actions with a Linux VM');
  await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();
  await f.page.locator('#nwConfirmTick').check();await f.page.locator('#nwNext').click();
  for(let i=0;i<100&&!f.planCalls.some(c=>c.body.action==='create');i++){await f.page.waitForTimeout(50);}
  const cx=f.planCalls.find(c=>c.body.action==='create').body.settings.cutoverActions;
  assert.equal(cx.postScript,'C:\\Scripts\\after.cmd','the script after cutover applies to every VM');
  assert(!cx.vms.some(v=>v.vmId==='vm-lin01'),'no Windows-only action is sent for the Linux VM');
  assert.deepEqual(cx.vms.find(v=>v.vmId==='vm-app01').services,['W3SVC']);
 }finally{await f.close();}});
 await check('New migration: a VM with a physical-mode RDM can be ticked, and Review leaves the RDM out with a pass-through disk or sends the VM to the agent',async()=>{const f=await fixture(browser);try{
  f.state.ui={schema:1,confirmStyle:'tick'};f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  const base={label:'Hard disk 1',controller:'SCSI 0',bus:0,unit:0,capacityBytes:107374182400,datastore:'DS-SSD-01',provisioning:'thin',mode:'persistent',rdm:''};
  const lun={label:'Hard disk 2',controller:'SCSI 1',bus:1,unit:0,capacityBytes:536870912000,datastore:'DS-SSD-01',provisioning:'raw device mapping',mode:'persistent',rdm:'physical'};
  const rdmBlock={severity:'blocker',code:'rdm-physical',message:'Physical-mode raw device mappings: Hard disk 2. Their data is on a SAN LUN, not in a virtual disk.',action:'In New migration, leave it out of the copy and pass the LUN through to the Hyper-V VM.'};
  f.vm.inventory.vms.push(vmFixtureVM('FS20',{hv:'blocked',hvFindings:[rdmBlock],vm:{disks:[base,Object.assign({},lun)]}}));
  f.vm.inventory.vms.push(vmFixtureVM('FS21',{hv:'blocked',hvFindings:[rdmBlock],vm:{disks:[base,Object.assign({},lun)]}}));
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:4398046511104,totalBytes:8796093022208,csv:false}]}});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  assert(!(await f.page.locator('[data-nw-pick="vm-fs20"]').isDisabled()),'a VM blocked only by a physical RDM can be ticked');
  assert((await f.page.locator('#nwVmList').textContent()).includes('Physical-mode RDM: choose in Review how its LUN moves'));
  await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('[data-nw-pick="vm-fs20"]').check();await f.page.locator('[data-nw-pick="vm-fs21"]').check();
  await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');
  await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();
  await f.page.waitForSelector('[data-nw-rdm-leave="vm-fs20"]');
  // Review keeps a VM's short summary on its row and the disk evidence
  // under Details. Check what the operator sees, within FS20's own row.
  const fs20Block=f.page.locator('.nw-checks > .nw-check').filter({has:f.page.locator('[data-nw-rdm-leave="vm-fs20"]')});
  assert.equal(await fs20Block.count(),1,'FS20 has its own RDM blocker');
  assert.equal(await fs20Block.locator('.nw-check-text').innerText(),'FS20 has physical-mode raw device mappings:');
  const fs20Evidence=fs20Block.locator('details.nw-check-more > pre');
  assert(await fs20Evidence.isHidden(),'long RDM evidence starts behind Details');
  await fs20Block.locator('details.nw-check-more > summary').click();assert(await fs20Evidence.isVisible());
  assert.equal(await fs20Evidence.innerText(),'Hard disk 2 (500 GB). vSphere cannot snapshot or export their LUNs, so choose how they move. Its other disks are copied either way.');
  const fs21Block=f.page.locator('.nw-checks > .nw-check').filter({has:f.page.locator('[data-nw-rdm-leave="vm-fs21"]')});
  assert.equal(await fs21Block.locator('.nw-check-text').innerText(),'FS21 has physical-mode raw device mappings:');
  assert(await fs21Block.locator('details.nw-check-more > pre').isHidden(),'opening FS20 evidence leaves FS21 collapsed');
  await f.page.locator('#nwConfirmTick').check();assert(await f.page.locator('#nwNext').isDisabled(),'Start waits for a choice');
  // FS21 goes to the agent instead: it leaves this migration.
  await f.page.locator('[data-nw-rdm-agent="vm-fs21"]').click();
  await f.page.waitForFunction(()=>document.querySelector('.nw-checks').textContent.includes('FS21 was taken out of this migration to be replicated with the agent'),null,{timeout:15000});
  const fs21Agent=f.page.locator('.nw-checks > .nw-check').filter({has:f.page.locator('[data-nw-rdm-open]')});
  assert.equal(await fs21Agent.locator('.nw-check-text').innerText(),"FS21 was taken out of this migration to be replicated with the agent, which copies the LUN's data into a virtual disk from inside Windows.");
  assert(await fs21Agent.locator('[data-nw-rdm-open]').isVisible());
  assert(await f.page.locator('#nwNext').isDisabled(),'FS20 still needs its own explicit RDM choice');
  // FS20 leaves its RDM out with host disk 5 passed through.
  await f.page.locator('[data-nw-rdm-leave="vm-fs20"]').click();await f.page.waitForSelector('[data-nw-rdm-pt="vm-fs20|Hard disk 2"]');
  const fs20PassThrough=f.page.locator('.nw-checks > .nw-check').filter({has:f.page.locator('[data-nw-rdm-pt="vm-fs20|Hard disk 2"]')});
  assert.equal(await fs20PassThrough.locator('.nw-check-text').innerText(),'FS20: Hard disk 2 (500 GB) is left out of the copy.');
  const fs20MissingDisk=fs20PassThrough.locator('details.nw-check-more > pre');
  assert(await fs20MissingDisk.isHidden(),'the pass-through warning also starts collapsed');
  await fs20PassThrough.locator('details.nw-check-more > summary').click();assert(await fs20MissingDisk.isVisible());
  assert.equal(await fs20MissingDisk.innerText(),'Without a host disk number the data is not on the new VM: present the LUN to the host and attach it after the cutover, or to Windows inside the VM over iSCSI.');
  await f.page.locator('[data-nw-rdm-pt="vm-fs20|Hard disk 2"]').fill('5x');assert.equal(await f.page.locator('[data-nw-rdm-pt="vm-fs20|Hard disk 2"]').inputValue(),'5');
  const apart=await apartControls(f.page);assert.deepEqual(apart,[],apart.join('; '));
  await f.page.screenshot({path:out+'/new-migration-rdm-review-1440x1000.png'});
  await f.page.locator('#nwConfirmTick').check();await f.page.locator('#nwNext').click();
  for(let i=0;i<100&&!f.planCalls.find(c=>c.body.action==='create');i++){await new Promise(r=>setTimeout(r,50));}
  const created=f.planCalls.find(c=>c.body.action==='create');assert(created,'the plan was created');
  assert.deepEqual(created.body.vmIds.sort(),['vm-app01','vm-fs20']);assert.deepEqual(created.body.rdms,{'vm-fs20':{mode:'leave',passThrough:{'Hard disk 2':5}}});
 }finally{await f.close();}});
 await check('New migration: a VM with encrypted disks is flagged in What, blocks Start in Review and is decrypted there with a tick box and live progress',async()=>{const f=await fixture(browser);try{
  f.state.ui={schema:1,confirmStyle:'tick'};f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  const encDisk={label:'Hard disk 1',controller:'SCSI 0',bus:0,unit:0,capacityBytes:107374182400,datastore:'DS-SSD-01',provisioning:'thin',mode:'persistent',rdm:'',encrypted:true};
  f.vm.inventory.vms.push(vmFixtureVM('DESK21',{hv:'blocked',hvFindings:[{severity:'blocker',code:'encrypted',message:'1 of the VM\'s 1 disks are encrypted with vSphere VM Encryption, so no other platform can read them.',action:'Decrypt it.'}],vm:{encrypted:true,encryptionRead:true,vtpm:true,disks:[encDisk]}}));
  f.vm.inventory.vms.push(vmFixtureVM('DESK22',{vm:{encrypted:true,encryptionRead:true,vtpm:true,powerState:'poweredOff'}}));
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  assert(!(await f.page.locator('[data-nw-pick="vm-desk21"]').isDisabled()),'a VM blocked only by encrypted disks can be ticked, because it is decrypted here');
  assert(await f.page.locator('[data-nw-pick="vm-legacy03"]').isDisabled(),'other blockers still stop a VM');
  const list=await f.page.locator('#nwVmList').textContent();assert(list.includes('Encrypted disks: tick it and decrypt it in Review'),list);assert(list.includes('the disks copy as they are'),'a VM encrypted only for its virtual TPM needs nothing');
  for(const w of [1440,1008]){await f.page.setViewportSize({width:w,height:w===1440?1000:690});
   const tiles=await f.page.evaluate(()=>['vm-desk21','vm-desk22'].map(id=>{const row=document.querySelector('[data-nw-pick="'+id+'"]').closest('.nw-vm'),cb=row.querySelector('input').getBoundingClientRect(),name=row.querySelector('strong').getBoundingClientRect(),chip=row.querySelector('.run-chip').getBoundingClientRect(),note=row.querySelector('.nw-enc').getBoundingClientRect(),list=document.querySelector('#nwVmList').getBoundingClientRect();return{id,tag:row.tagName,nameW:name.width,cbMid:cb.top+cb.height/2,nameMid:name.top+name.height/2,chipMid:chip.top+chip.height/2,noteLeft:note.left,chipRight:chip.right,noteRight:note.right,listRight:list.right};}));
   for(const t of tiles){assert.equal(t.tag,'TR',w+': '+t.id+' is a table row');assert(t.nameW>20,w+': '+t.id+' shows its name');assert(Math.abs(t.cbMid-t.nameMid)<12&&Math.abs(t.chipMid-t.nameMid)<12,w+': '+t.id+' tick box, name and readiness share the row ('+JSON.stringify(t)+')');assert(t.noteLeft>=t.chipRight-1,w+': '+t.id+' encryption note is in the Notes column');}}
  await f.page.setViewportSize({width:1440,height:1000});
  await f.page.locator('[data-nw-pick="vm-desk21"]').check();await f.page.locator('[data-nw-pick="vm-desk22"]').check();
  assert((await f.page.locator('[data-nw="count"]').textContent()).includes('1 VM has encrypted disks: Review decrypts it'),'encryption is flagged on the first screen');
  await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');
  await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();
  const checks=await f.page.locator('.nw-checks').textContent();assert(checks.includes('disks encrypted with vSphere VM Encryption'),checks);assert(checks.includes('DESK22: only the VM\'s own files are encrypted'),checks);
  await f.page.locator('#nwConfirmTick').check();
  assert(await f.page.locator('#nwNext').isDisabled(),'Start stays disabled while a VM is still encrypted');assert((await f.page.locator('#nwWhy').textContent()).includes('encrypted'));
  assert.equal(await f.page.locator('#nwDecrypt').textContent(),'Decrypt 1 VM…');
  await f.page.locator('#nwDecrypt').click();assert(await f.page.locator('#migrateDialog').isVisible());
  const text=await f.page.locator('#migrateDialogText').textContent();assert(text.includes('shut down through VMware Tools')&&text.includes('about as long as copying them'),text);assert(text.includes('DESK21: shut down, remove the virtual TPM, decrypt'),text);
  assert((await f.page.locator('#migrateDialogAlert').textContent()).includes('BitLocker'),'removing the virtual TPM warns about BitLocker');
  assert(await f.page.locator('#migrateConfirmInput').isHidden(),'nothing to type');assert(await f.page.locator('#migrateConfirmButton').isDisabled());
  await f.page.locator('#migrateConfirmTick').check();assert(!(await f.page.locator('#migrateConfirmButton').isDisabled()));await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);
  assert.deepEqual(vmwareCalls(f,'prepare').map(c=>c.body),[{items:[{vmId:'vm-desk21',steps:{snapshots:false,shutdown:true,removeTpm:true,decrypt:true}}],confirm:'1 VM'}]);
  const started=new Date(Date.now()-125000).toISOString();
  // Live progress (owner 2026-11-29: removing snapshots showed only
  // "Running 1 s"): a moving bar until vSphere reports, then its percentage
  // of the running task, with the elapsed time counting up by itself.
  f.state.vmware.prepareBatch=[{id:'vm-desk21',vm:'DESK21',steps:{decrypt:true},state:'running',step:'Deleting 1 snapshot(s) of DESK21 and consolidating the disks. This can take a while.',percent:-1,startedAt:started,done:[],skipped:[]}];
  await f.page.waitForFunction(()=>document.querySelector('#nwBatch')&&document.querySelector('#nwBatch').textContent.includes('Waiting for vSphere to report how far it is.'),null,{timeout:15000});
  assert(await f.page.locator('#nwBatch [data-prepare-live] .vm-bulk-bar.waiting').count()===1,'a moving bar until vSphere reports');
  const liveBox=await f.page.locator('#nwBatch [data-prepare-live]').boundingBox();
  f.state.vmware.prepareBatch=[Object.assign({},f.state.vmware.prepareBatch[0],{percent:37,task:'Deleting snapshots and consolidating'})];
  await f.page.waitForFunction(()=>document.querySelector('#nwBatch').textContent.includes('Deleting snapshots and consolidating: 37%'),null,{timeout:15000});
  assert.equal(await f.page.locator('#nwBatch [data-prepare-live] .vm-bulk-bar').getAttribute('aria-valuenow'),'37');
  const liveBox2=await f.page.locator('#nwBatch [data-prepare-live]').boundingBox();assert.equal(Math.round(liveBox2.height),Math.round(liveBox.height),'the figures arriving move nothing');
  const tick1=await f.page.locator('#nwBatch [data-elapsed-since]').textContent();await f.page.waitForFunction(t=>document.querySelector('#nwBatch [data-elapsed-since]').textContent!==t,tick1,{timeout:5000});
  f.state.vmware.prepareBatch=[{id:'vm-desk21',vm:'DESK21',steps:{decrypt:true},state:'running',step:'Decrypting DESK21. vSphere rewrites every encrypted disk, so this takes about as long as copying them.',percent:42,task:'Decrypting',startedAt:started,done:[],skipped:[]}];
  await f.page.waitForFunction(()=>document.querySelector('#nwBatch')&&document.querySelector('#nwBatch').textContent.includes('Decrypting: 42%'),null,{timeout:15000});
  assert((await f.page.locator('#nwBatch').textContent()).includes('Preparing on VMware: 0 of 1 done'));assert(await f.page.locator('#nwBatchStop').isVisible());assert(await f.page.locator('#nwDecrypt').isDisabled(),'no second batch while one runs');
  await f.page.screenshot({path:out+'/new-migration-decrypt-1440x1000.png'});
  const desk=f.vm.inventory.vms.find(v=>v.id==='vm-desk21');Object.assign(desk,{encrypted:false,vtpm:false,powerState:'poweredOff',disks:[Object.assign({},encDisk,{encrypted:false})]});desk.readiness[0]={target:'hyperv',status:'ready',generation:2,findings:[]};
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',inventorySerial:2,prepareBatch:[{id:'vm-desk21',vm:'DESK21',steps:{decrypt:true},state:'done',percent:-1,startedAt:started,endedAt:new Date().toISOString(),done:['Shut down the guest.','Removed the virtual TPM.','Decrypted the VM and its disks.'],skipped:[]}]});
  await f.page.waitForFunction(()=>!document.querySelector('#nwDecrypt'),null,{timeout:15000});
  assert((await f.page.locator('#nwBatch').textContent()).includes('Decrypted the VM and its disks.'));assert.equal(await f.page.locator('#nwWhy').textContent(),'','Start is ready once the VM is decrypted');
  await f.page.setViewportSize({width:1008,height:690});assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1),'no horizontal scroll at 1024x768');
  assert.deepEqual(f.errors,[]);f.state.ui={schema:1,confirmStyle:'typed',timeFormat:'24'};
 }finally{await f.close();}});
 await check('New migration: a running VM with a virtual TPM is copied through VDDK or at its cutover while shut down, in the same migration as the others',async()=>{const f=await fixture(browser);try{
  f.state.ui={schema:1,confirmStyle:'tick'};f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.vm.inventory.vms.push(vmFixtureVM('DESK23',{vm:{encrypted:true,encryptionRead:true,vtpm:true,firmware:'efi'}}));
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  assert((await f.page.locator('#nwVmList').textContent()).includes('Virtual TPM: copied while it runs only with VDDK'),'What says how a running vTPM VM can be copied');
  await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('[data-nw-pick="vm-desk23"]').check();
  await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');
  await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();
  await f.page.waitForSelector('#nwVddkFolder');
  let checks=await f.page.locator('.nw-checks').textContent();assert(checks.includes('DESK23 runs with a virtual TPM')&&checks.includes('without VDDK')&&checks.includes('The other VMs are not affected'),checks);
  await f.page.locator('#nwConfirmTick').check();assert(await f.page.locator('#nwNext').isDisabled(),'Start waits for a way to copy DESK23');
  await f.page.screenshot({path:out+'/new-migration-vtpm-review-1440x1000.png'});
  // Copy it at its cutover, while shut down: the rest of the migration is unchanged.
  await f.page.locator('#nwVtpmOffline').click();
  await f.page.waitForFunction(()=>document.querySelector('.nw-checks').textContent.includes('DESK23: copied at its cutover, while shut down'),null,{timeout:15000});
  assert(!(await f.page.locator('.nw-checks').textContent()).includes('without VDDK'));assert((await f.page.locator('.nw-summary').textContent()).includes('1 VM copied at cutover while shut down (DESK23)'));
  await f.page.screenshot({path:out+'/new-migration-vtpm-offline-1440x1000.png'});
  // Back to live, then set up VDDK right here.
  await f.page.locator('#nwVtpmLive').click();await f.page.waitForSelector('#nwVddkFolder');
  await f.page.locator('#nwVddkFolder').fill('C:\\Bad');await f.page.locator('#nwVddkSave').click();
  await f.page.waitForFunction(()=>document.querySelector('.nw-checks').textContent.includes('signature is not valid'),null,{timeout:15000});
  await f.page.locator('#nwVddkFolder').fill('C:\\VDDK\\VMware-vix-disklib-8.0.3');await f.page.locator('#nwVddkSave').click();
  await f.page.waitForFunction(()=>document.querySelector('.nw-checks').textContent.includes('VDDK 8.0.3 build 23950268 reads it instead'),null,{timeout:15000});
  assert.deepEqual(f.vddkCalls.map(c=>c.folder),['C:\\Bad','C:\\VDDK\\VMware-vix-disklib-8.0.3']);
  checks=await f.page.locator('.nw-checks').textContent();assert(checks.includes('Cryptographic operations > Direct Access'),checks);
  await f.page.locator('#nwVtpmOffline').waitFor({state:'detached'});
  // Start with DESK23 copied at its cutover: the plan carries each VM's method.
  await f.page.locator('#nwConfirmTick').check();await f.page.locator('#nwNext').click();
  await f.page.waitForFunction(()=>document.querySelector('#nwStepper .wz-stepper-item.current')&&document.querySelector('#nwStepper .wz-stepper-item.current').textContent==='6Status',null,{timeout:15000});
  let created=f.planCalls.find(c=>c.body.action==='create');assert.deepEqual(created.body.methods,{},'with VDDK every VM is copied while it runs');
  // A copy that fails for this reason offers both fixes on its row.
  const desk=f.plans.plans[0].vms.find(v=>v.id==='vm-desk23');Object.assign(desk,{name:'DESK23',state:'failed',failures:1,error:'Hard disk 1: vSphere will not let this VM be read while it runs. Its own files are encrypted (every VM with a virtual TPM has them encrypted; the disks themselves are plain), vSphere refuses to export an encrypted VM, and the ESXi host locks the running disk. Choose the VDDK folder in Help > Settings to copy it while it runs, or copy it at its cutover while it is shut down.'});
  await f.page.waitForSelector('#nwStatusBody [data-mp-offline="vm-desk23"]',{timeout:15000});assert(await f.page.locator('#nwStatusBody [data-mp-vddk="vm-desk23"]').isVisible());
  // A long error is one line in the state column, with the whole text behind Details, kept open across refreshes.
  const errBox=f.page.locator('#nwStatusBody details.mp-err');assert.equal(await errBox.count(),1,'a long error is folded');
  assert(!(await errBox.locator('.err-more').isVisible()),'the full error starts hidden');
  const head=await errBox.locator('summary').textContent();assert(head.length<140&&head.endsWith('Details'),head);
  await errBox.locator('summary').click();await new Promise(r=>setTimeout(r,4500));
  assert(await f.page.locator('#nwStatusBody details.mp-err .err-more').isVisible(),'Details stays open after a refresh');
  assert((await f.page.locator('#nwStatusBody details.mp-err .err-more').textContent()).startsWith('Hard disk 1: vSphere will not let'));
  // With VDDK set up, the same failure offers a retry and VDDK's log, never setup again.
  desk.error='Hard disk 1: vSphere will not let this VM be read while it runs. VDDK could not read it either (could not open [ds] desk23.vmdk: no permission). If the vCenter account is not an administrator, give its role Cryptographic operations > Direct Access. Fix that and sync again to copy it through VDDK while it runs (VDDK\'s own log says more), or copy it at its cutover while it is shut down.';
  await f.page.waitForSelector('#nwStatusBody [data-mp-retry="vm-desk23"]',{timeout:15000});
  assert.equal(await f.page.locator('#nwStatusBody [data-mp-vddk="vm-desk23"]').count(),0,'no Set up VDDK once VDDK is set up');
  assert(await f.page.locator('#nwStatusBody [data-mp-vddklog="vm-desk23"]').isVisible());
  await f.page.locator('#nwStatusBody [data-mp-retry="vm-desk23"]').click();
  for(let i=0;i<100&&!f.planCalls.some(c=>c.body.action==='sync');i++){await new Promise(r=>setTimeout(r,50));}
  assert.deepEqual(f.planCalls.find(c=>c.body.action==='sync').body.vmIds,['vm-desk23'],'Retry with VDDK syncs that VM');
  await f.page.locator('#nwStatusBody [data-mp-offline="vm-desk23"]').click();
  for(let i=0;i<100&&!f.planCalls.some(c=>c.body.action==='method');i++){await new Promise(r=>setTimeout(r,50));}
  const m=f.planCalls.find(c=>c.body.action==='method');assert.deepEqual({vmIds:m.body.vmIds,method:m.body.method},{vmIds:['vm-desk23'],method:'offline'});
  Object.assign(desk,{state:'waiting',failures:0,error:'',method:'offline'});
  await f.page.waitForFunction(()=>document.querySelector('#nwStatusBody').textContent.includes('Copied at its cutover, while shut down'),null,{timeout:15000});
  assert((await f.page.locator('#nwStatusBody').textContent()).includes('Copied at cutover'),'the cutover column says when it is copied');
  await f.page.locator('[data-nw-row="vm-desk23"]').check();await f.page.locator('#nwCutOpen').click();await f.page.locator('#nwCutConfirmTick').check();
  assert(!(await f.page.locator('#nwCutNow').isDisabled()),'a VM copied at cutover can be cut over without an earlier copy');
  await f.page.screenshot({path:out+'/new-migration-vtpm-status-1440x1000.png'});await f.page.locator('#nwActCancel').click();
  await f.page.locator('#nwStatusBody [data-mp-vddk="vm-desk23"]').waitFor({state:'detached'});
  await f.page.locator('#nwStatusBody [data-mp-live="vm-desk23"]').click();
  for(let i=0;i<100&&f.planCalls.filter(c=>c.body.action==='method').length<2;i++){await new Promise(r=>setTimeout(r,50));}
  assert.equal(f.planCalls.filter(c=>c.body.action==='method').pop().body.method,'','switching back to live');
  assert.deepEqual(f.errors,[]);f.state.ui={schema:1,confirmStyle:'typed',timeFormat:'24'};
 }finally{await f.close();}});
 await check('New migration: without VDDK, running vTPM VMs can be set to copy at cutover and the plan carries the method',async()=>{const f=await fixture(browser);try{
  f.state.ui={schema:1,confirmStyle:'tick'};f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.vm.inventory.vms.push(vmFixtureVM('DESK23',{vm:{encrypted:true,encryptionRead:true,vtpm:true}}));
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,hostStorage:{known:true,vhdPath:'D:\\Hyper-V\\Disks',vmPath:'D:\\Hyper-V',clustered:false,volumes:[{path:'D:\\',freeBytes:1099511627776,totalBytes:2199023255552,csv:false}]}});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');
  await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('[data-nw-pick="vm-desk23"]').check();
  await f.page.locator('#nwNext').click();await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('[data-nw-switch="VM-Servers"]').selectOption('Isolated');
  await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();
  await f.page.locator('#nwVtpmOffline').click();await f.page.locator('#nwVtpmLive').waitFor();
  await f.page.locator('#nwConfirmTick').check();await f.page.locator('#nwNext').click();
  await f.page.waitForFunction(()=>document.querySelector('#nwStepper .wz-stepper-item.current')&&document.querySelector('#nwStepper .wz-stepper-item.current').textContent==='6Status',null,{timeout:15000});
  const created=f.planCalls.find(c=>c.body.action==='create');assert.deepEqual(created.body.methods,{'vm-desk23':'offline'});assert.deepEqual(created.body.vmIds.sort(),['vm-app01','vm-desk23'],'both VMs are in one migration');
  assert.deepEqual(f.errors,[]);f.state.ui={schema:1,confirmStyle:'typed',timeFormat:'24'};
 }finally{await f.close();}});
 await check('New migration: a Proxmox target connects inside Where, lists each VM with where it stands, and hands off to Move VMs with the VMs selected',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:false});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('#nwNext').click();
  assert(await f.page.locator('[data-nw-target="here"]').isDisabled(),'this host is not a Hyper-V host');assert((await f.page.locator('[data-nw-target="here"]').textContent()).includes('is not a Hyper-V host'));
  await f.page.locator('[data-nw-target="proxmox"]').click();await f.page.locator('#nwPfConnect').waitFor();
  assert((await f.page.locator('#nwPfPanel .vm-runs-on').textContent()).includes('Runs on this computer, your admin computer'));
  assert.equal(await f.page.locator('#nwWhy').textContent(),'Connect to Proxmox VE (above).','the platform connection is part of Where');
  await f.page.locator('#nwPfServer').fill('pve1.example.com');await f.page.locator('#nwPfUser').fill('migrate@pve!move');await f.page.locator('#nwPfConnect').click();
  assert.equal(await f.page.locator('#nwPfStatus').textContent(),'Type the token secret.');
  await f.page.locator('#nwPfSecret').fill('Synthetic-Token-Secret');await f.page.locator('#nwPfSecret').press('Enter');
  await f.page.waitForFunction(()=>document.querySelector('#nwPfForget'),null,{timeout:15000});
  assert.deepEqual(f.vmwareCalls.filter(c=>c.action==='target/connect').map(c=>c.body),[{platform:'proxmox',server:'pve1.example.com',user:'migrate@pve!move',password:'Synthetic-Token-Secret',node:''}]);
  assert(!(await f.page.content()).includes('Synthetic-Token-Secret'),'the token secret is not kept in the page');
  assert.equal(await f.page.locator('#nwWhy').textContent(),'');
  await f.page.locator('#nwNext').click();
  assert.equal(await f.page.locator('#nwStepper .wz-stepper-item').count(),3,'a hand-off ends at How');
  assert.equal(await f.page.locator('.nw-queue tbody tr').count(),1,'each chosen VM is listed with where it stands');assert((await f.page.locator('.nw-queue').textContent()).includes('Not created yet'));
  assert.equal(await f.page.locator('.nw-steps li').count(),5,'the steps of this way are listed');
  assert.equal(await f.page.locator('#nwNext').textContent(),'Continue in Move VMs');await f.page.locator('#nwNext').click();
  assert.equal(await f.page.locator('[data-tool="movevms"]').getAttribute('aria-pressed'),'true');assert.equal(await f.page.locator('#vmTargetSelect').inputValue(),'proxmox','the target comes along');
  assert(await f.page.locator('#vmDetail').isVisible(),'the VM opens in Move VMs');
 }finally{await f.close();}});
 await check('New migration: from an admin computer, connect to a remote Hyper-V cluster inside Where, pick a node and Cluster Shared Volume, and start a migration plan that runs against it',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.vm.plan.networks[0].targetName='VM-Servers';f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:false});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]');await f.page.locator('[data-nw-pick="vm-app01"]').check();await f.page.locator('#nwNext').click();
  assert((await f.page.locator('[data-nw-target="here"]').textContent()).includes('Another Hyper-V host or cluster'),'the disabled local target points to the remote one');
  await f.page.locator('[data-nw-target="hvremote"]').click();await f.page.locator('#nwHvConnect').waitFor();
  assert((await f.page.locator('#nwHvPanel .vm-runs-on').textContent()).includes('Runs on this computer, your admin computer'));
  assert.equal(await f.page.locator('#nwWhy').textContent(),'Connect to the Hyper-V host or cluster (above).');assert(await f.page.locator('#nwNext').isDisabled());
  await f.page.locator('#nwHvHost').fill('hvclu01.example.com');await f.page.locator('#nwHvSignInOther').check();await f.page.locator('#nwHvUser').fill('EXAMPLE\\admin');await f.page.locator('#nwHvConnect').click();
  assert.equal(await f.page.locator('#nwHvStatus').textContent(),'Type the password for EXAMPLE\\admin, or choose your current sign-in.');
  await f.page.locator('#nwHvPassword').fill('Synthetic-Pass-1');await f.page.locator('#nwHvPassword').press('Enter');
  for(let i=0;i<100&&!f.vmwareCalls.some(c=>c.action==='hvremote/connect');i++){await new Promise(r=>setTimeout(r,50));}
  assert.deepEqual(f.vmwareCalls.filter(c=>c.action==='hvremote/connect').map(c=>c.body),[{host:'hvclu01.example.com',user:'EXAMPLE\\admin',password:'Synthetic-Pass-1'}]);
  assert.equal(await f.page.evaluate(()=>{const p=document.querySelector('#nwHvPassword');return p?p.value:'';}),'','the password is cleared from the page');
  const info={host:'hvclu01.example.com',computer:'HV01',caption:'Microsoft Windows Server 2022 Datacenter',build:20348,systemDrive:'C:',hyperV:true,hyperVModule:true,clusterModule:true,cluster:'HVCLU01',vhdPath:'C:\\ClusterStorage\\Volume1\\Hyper-V',vmPath:'C:\\ClusterStorage\\Volume1\\Hyper-V',
   nodes:[{name:'HV01',state:'Up'},{name:'HV02',state:'Up'},{name:'HV03',state:'Paused'}],volumes:[{path:'C:\\',label:'',freeBytes:42949672960,totalBytes:137438953472,csv:false},{path:'C:\\ClusterStorage\\Volume1',label:'CSV1',freeBytes:536870912000,totalBytes:2199023255552,csv:true},{path:'C:\\ClusterStorage\\Volume2',label:'CSV2',freeBytes:1073741824,totalBytes:107374182400,csv:true}],
   switches:[{name:'LAN',type:'External'}],vms:['OTHER01'],warnings:[],supported:true,support:'Windows Server 2022 Datacenter is supported; failover cluster HVCLU01 can make the VM highly available.'};
  Object.assign(f.state.vmware,{running:false,action:'',status:'connected',hvRemote:{connected:true,host:'hvclu01.example.com',user:'EXAMPLE\\admin',info,receiver:'',message:'Connected to HV01.',failed:false,serial:1}});
  await f.page.waitForSelector('#nwNode',{timeout:15000});
  assert.equal(await f.page.locator('#nwNode').inputValue(),'HV01','the node that answered is chosen');assert(await f.page.evaluate(()=>document.querySelector('#nwNode option[value="HV03"]').disabled),'a paused node cannot be chosen');
  assert.equal(await f.page.locator('#nwCopyRoot').inputValue(),'C:\\ClusterStorage\\Volume1\\Migrations','the Cluster Shared Volume with the most room is filled in');
  assert.equal(await f.page.locator('#nwVMFolder').inputValue(),'C:\\ClusterStorage\\Volume1\\VMs');assert(await f.page.locator('#nwCluster').isChecked(),'high availability is on for a cluster');
  assert.equal(await f.page.locator('[data-nw-switch="VM-Servers"]').inputValue(),'LAN','the host\'s only external switch is filled in, not the plan\'s port group name the cluster lacks');
  assert.equal(await f.page.locator('[data-nw-vlan="VM-Servers"]').inputValue(),'20','the VLAN comes from the port group');
  // A switch the cluster does not have blocks Where and Review, and Review never also says every network is fine.
  f.state.vmware.hvRemote=Object.assign({},f.state.vmware.hvRemote,{serial:2,info:Object.assign({},info,{switches:[{name:'Other',type:'External'},{name:'Second',type:'External'}]})});
  await f.page.waitForFunction(()=>document.querySelector('#nwWhy').textContent==='Switch LAN is not on cluster HVCLU01. Choose a switch for VM-Servers.',null,{timeout:15000});
  assert((await f.page.locator('[data-nw-switch="VM-Servers"] option:checked').textContent()).includes('not on every node'));
  f.state.vmware.hvRemote=Object.assign({},f.state.vmware.hvRemote,{serial:3,info});
  await f.page.waitForFunction(()=>document.querySelector('#nwWhy').textContent!=='Switch LAN is not on cluster HVCLU01. Choose a switch for VM-Servers.',null,{timeout:15000});
  await f.page.locator('#nwNode').selectOption('HV02');await f.page.locator('[data-nw-volume$="Volume2"]').click();assert.equal(await f.page.locator('#nwCopyRoot').inputValue(),'C:\\ClusterStorage\\Volume2\\Migrations');
  await f.page.locator('[data-nw-volume$="Volume1"]').click();
  assert.equal(await f.page.locator('#nwWhy').textContent(),'');await f.page.locator('#nwNext').click();
  assert.equal(await f.page.locator('[data-nw-method="plans"]').getAttribute('aria-pressed'),'true','a migration plan is recommended for a remote host too');assert((await f.page.locator('[data-nw-method="plans"]').textContent()).includes('Runs from here, start to finish'));
  await f.page.locator('#nwNext').click();await f.page.locator('#nwNext').click();
  {const t=await f.page.locator('.nw-checks').textContent();assert(t.includes('runs the migration and is connected to cluster HVCLU01'),t);assert(t.includes('created on HV02'),t);}
  {const t=await f.page.locator('.nw-checks').textContent();assert(t.includes('Every network has a switch cluster HVCLU01 has'),t);}
  assert((await f.page.locator('.nw-summary').textContent()).includes('Hyper-V host HV02 in cluster HVCLU01, run from this computer'));
  const name=await f.page.locator('#nwName').inputValue();await f.page.locator('#nwConfirm').fill(name);await f.page.locator('#nwNext').click();
  for(let i=0;i<100&&!f.planCalls.some(c=>c.body.action==='create');i++){await new Promise(r=>setTimeout(r,50));}
  const created=f.planCalls.find(c=>c.body.action==='create');assert(created,'the plan is created');
  assert.equal(created.body.settings.remoteHost,'hvclu01.example.com');assert.equal(created.body.settings.node,'HV02');assert.equal(created.body.settings.copyRoot,'C:\\ClusterStorage\\Volume1\\Migrations');assert.equal(created.body.settings.cluster,true);
  assert(!JSON.stringify(f.planCalls).includes('Synthetic-Pass-1'),'the Hyper-V password never reaches the plan');
 }finally{await f.close();}});
 await check('New migration: Windows and Linux servers replicate to this Hyper-V host from the flow: pick agents, open local setup without losing choices, only the folder in Where, start jobs after a tick box, and cut over from Status',async()=>{const f=await fixture(browser);try{
  // Set the preference through the UI so this faster local-setup path does
  // not depend on the next background state poll seeing a fixture mutation.
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();await f.page.locator('#cfmStyleSelect').selectOption('tick');
  await f.page.waitForFunction(()=>document.querySelector('#settingsStatus').textContent.includes('Saved. Confirmations now: Tick a box'));await f.page.locator('#settingsClose').click();
  f.servers.rows=[
   {key:'agent:a1',kind:'agent',method:'Agent replication',name:'APP01',state:'agent',stateText:'Agent installed',reason:'The agent answers. Create a replication job to start copying.',percent:-1,lagSeconds:-1,wave:0,host:'app01.example.com',os:'Windows Server 2019',agent:'a1',actions:['createjob']},
   {key:'agent:a2',kind:'agent',method:'Agent replication',name:'DB01',state:'unreachable',stateText:'Not answering',reason:'The agent does not answer: check the server is on.',percent:-1,lagSeconds:-1,wave:0,host:'db01.example.com',agent:'a2',actions:[]},
   {key:'job:a3|j3',kind:'job',method:'Agent replication',name:'WEB01',state:'insync',stateText:'In sync',reason:'A whole copy exists.',percent:-1,lagSeconds:120,wave:0,agent:'a3',job:'j3',actions:['sync','pause','test','cutover','wave']},
   {key:'vm:vm-9',kind:'vm',method:'Not configured',name:'FILE01',state:'notconfigured',stateText:'Not configured',percent:-1,lagSeconds:-1,wave:0,actions:['install']}];
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="servers"]').click();await f.page.waitForSelector('#nwSrvList [data-nw-srv]');
  assert.deepEqual(await f.page.locator('#nwSrvList [data-nw-srv]').evaluateAll(l=>l.map(x=>x.getAttribute('data-nw-srv')+(x.disabled?' off':''))),['agent:a1','agent:a2 off','job:a3|j3 off'],'agents and jobs are listed; only an answering agent without a job can be ticked');
  assert((await f.page.locator('#nwSrvList').textContent()).includes('Already replicating (In sync)'));
  assert.equal(await f.page.locator('#nwWhy').textContent(),'Tick the servers to replicate, or add servers below.');assert(await f.page.locator('#nwNext').isDisabled());
  await f.page.locator('#nwSrvSetup').click();await f.page.waitForFunction(()=>document.querySelector('[data-tool="replicate"]').getAttribute('aria-pressed')==='true');
  assert(await f.page.locator('#rpSetup').getAttribute('open')!==null);assert(await f.page.locator('#rpManual').getAttribute('open')!==null);
  assert.equal(f.replCalls.filter(c=>c.action==='push').length,0);
  await goTool(f,'wizard');await f.page.waitForSelector('#nwSrvList [data-nw-srv]');
  assert.equal(await f.page.locator('[data-nw-source="servers"]').getAttribute('aria-pressed'),'true','the source choice survives local setup');
  await f.page.locator('[data-nw-srv="agent:a1"]').check();assert.equal(await f.page.locator('#nwWhy').textContent(),'');await f.page.locator('#nwNext').click();
  assert.deepEqual(await f.page.locator('[data-nw-target]').evaluateAll(l=>l.map(x=>x.getAttribute('data-nw-target'))),['here','scale','nutanix','proxmox','physical']);
  await f.page.locator('[data-nw-target="here"]').click();await f.page.locator('#nwSrvFolder').waitFor();
  assert.equal(await f.page.locator('#nwSrvFolder').getAttribute('placeholder'),'C:\\ClusterStorage\\Volume1\\Hyper-V\\Received');
  {const t=await f.page.locator('#nwStep').textContent();assert(t.includes('no pairing code, thumbprint or Receive panel'),t);assert(!(await f.page.locator('#nwStep [data-nw-switch]').count()),'no network map for agent jobs');}
  await f.page.locator('#nwSrvFolder').fill('relative');assert.equal(await f.page.locator('#nwWhy').textContent(),'Type a full path for the copies, or leave it empty for the default.');
  await f.page.locator('#nwSrvFolder').fill('C:\\ClusterStorage\\Volume1\\Replicas');await f.page.locator('#nwNext').click();
  assert.equal(await f.page.locator('[data-nw-method="replicate"]').getAttribute('aria-pressed'),'true');assert((await f.page.locator('[data-nw-method="replicate"]').textContent()).includes('Runs from here, start to finish'));
  assert.equal(await f.page.locator('#nwNext').textContent(),'Next','replication jobs run from the flow instead of handing off');
  await f.page.locator('#nwSrvInterval').selectOption('5');await f.page.locator('#nwSrvRpo').fill('x');assert.equal(await f.page.locator('#nwWhy').textContent(),'Type the RPO alert as a number of minutes from 1 to 10080.');
  await f.page.locator('#nwSrvRpo').fill('20');await f.page.locator('#nwSrvServices').fill('MSSQLSERVER, W3SVC');await f.page.locator('#nwNext').click();
  assert((await f.page.locator('#nwStep').textContent()).includes('every 5 minutes'));await f.page.locator('#nwNext').click();
  {const t=await f.page.locator('.nw-checks').textContent();assert(t.includes('is a Hyper-V host'),t);assert(t.includes('C:\\ClusterStorage\\Volume1\\Replicas'),t);}
  assert.equal(await f.page.locator('#nwNext').textContent(),'Start');assert.equal(await f.page.locator('#nwWhy').textContent(),'Tick "I understand" to start replicating 1 server.');
  await f.page.locator('#nwSrvConfirmTick').check();await f.page.locator('#nwNext').click();
  for(let i=0;i<100&&!f.serverCalls.some(c=>c.body.action==='createjob');i++){await new Promise(r=>setTimeout(r,50));}
  const created=f.serverCalls.find(c=>c.body.action==='createjob');assert.deepEqual(created.body.keys,['agent:a1']);
  assert.deepEqual(created.body.template,{local:true,folder:'C:\\ClusterStorage\\Volume1\\Replicas',receiver:{address:'',thumbprint:'',code:''},intervalMinutes:5,rpoMinutes:20,compress:true,compressLevel:'',throttle:{limitMbps:0,businessMbps:0,businessStart:0,businessEnd:0},stopServices:['MSSQLSERVER','W3SVC'],shutdownAfterCutover:true,fullReadAtCutover:false,allowLive:false});
  assert.equal(f.replCalls.filter(c=>c.action==='push').length,0);
  f.servers.rows[0]={key:'job:a1|j1',kind:'job',method:'Agent replication',name:'APP01',detail:'To 192.0.2.40:44380',state:'insync',stateText:'In sync',reason:'A whole copy exists and stays current. Test it, then cut over.',percent:-1,lagSeconds:300,wave:0,agent:'a1',job:'j1',actions:['sync','pause','test','cutover','wave']};
  await f.page.waitForSelector('[data-nw-srvrow="job:a1|j1"]',{timeout:15000});
  assert.equal(await f.page.locator('.nw-status-table tbody tr').count(),1,'only the servers this flow started are listed');
  assert((await f.page.locator('#nwStatusHead').textContent()).includes('Replicating 1 server'));
  assert.equal(await f.page.evaluate(()=>window.localStorage.getItem('simm.wizard.servers')),'["a1"]');
  await f.page.locator('[data-nw-srvrow="job:a1|j1"]').check();await f.page.locator('#nwSrvAction').selectOption('cutover');
  assert.equal(await f.page.locator('#nwSrvGo').textContent(),'Run…');await f.page.locator('#nwSrvGo').click();await f.page.waitForFunction(()=>document.querySelector('#nwActForm').open);
  assert(await f.page.locator('#nwSrvRun').isDisabled());assert.equal(await f.page.locator('#nwActWhy').textContent(),'Tick "I understand" to confirm.');
  await f.page.locator('#nwSrvActConfirmTick').check();await f.page.locator('#nwSrvRun').click();
  for(let i=0;i<100&&!f.serverCalls.some(c=>c.body.action==='cutover');i++){await new Promise(r=>setTimeout(r,50));}
  assert.deepEqual(f.serverCalls.filter(c=>c.body.action==='cutover').map(c=>c.body),[{action:'cutover',keys:['job:a1|j1'],confirm:'1'}]);
 }finally{await f.close();}});
 await check('New migration: with no inventory the sign-in is on the first screen',async()=>{const f=await fixture(browser);try{
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();
  await f.page.waitForSelector('#nwSource [data-src-connect]');
  await f.page.locator('#nwSrcServer').fill('vc01.example.com');await f.page.locator('#nwSrcUser').fill('administrator@vsphere.local');await f.page.locator('#nwSrcRead').click();assert.equal(await f.page.locator('#nwSourceStatus').textContent(),'Type the password for administrator@vsphere.local.');
  await f.page.locator('#nwSrcPassword').fill('secret');await f.page.locator('#nwSrcPassword').press('Enter');
  for(let i=0;i<100&&!f.vmwareCalls.some(c=>c.action==='connect');i++){await new Promise(r=>setTimeout(r,50));}const call=f.vmwareCalls.find(c=>c.action==='connect');assert(call&&call.body.server==='vc01.example.com'&&call.body.password==='secret');
  await f.page.waitForFunction(()=>{const p=document.querySelector('#nwSrcPassword');return !p||!p.value;},null,{timeout:5000});
  assert.equal(await f.page.evaluate(()=>{const p=document.querySelector('#nwSrcPassword');return p?p.value:'';}),'','the password is cleared from the page');
 }finally{await f.close();}});
 await check('New migration: Read again and F5 read the source shown again with the sign-in held',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,connections:[{server:'vc01.example.com',kind:'vsphere',serverType:'vCenter Server',active:true,signedIn:true,account:'administrator@vsphere.local',vms:f.vm.inventory.vms.length,hosts:3,collectedAt:'2026-11-20T09:30:00Z'}]});
  await goTool(f,'wizard');const p=f.page;await p.locator('[data-nw-source="vms"]').click();await p.waitForSelector('#nwVmList [data-nw-pick="vm-app01"]');
  // Read again (and F5) reads the source shown again with the sign-in held, so a list read hours ago shows the VMs as they are now.
  await p.waitForFunction(()=>{const b=document.querySelector('#nwSourceReread');return b&&!b.disabled;},null,{timeout:15000});
  assert((await p.locator('#nwSourceReread').getAttribute('title')).includes('last read'),'Read again says when the source was last read');
  await p.keyboard.press('F5');
  for(let i=0;i<100&&!f.vmwareCalls.some(c=>c.action==='connect');i++){await new Promise(r=>setTimeout(r,50));}
  const rr=f.vmwareCalls.find(c=>c.action==='connect');assert(rr&&rr.body.server==='vc01.example.com'&&rr.body.user==='administrator@vsphere.local'&&rr.body.password==='','F5 reads the shown vCenter again with its held sign-in: '+JSON.stringify(rr&&rr.body));
  await layoutAt(f,'the source picker with Read again');
  assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
 await check('New migration picks where the VMs are in place: an open tab, a saved read or a recorded host, keeping each source\'s ticks, without leaving the wizard',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();
  f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',account:'administrator@vsphere.local',summary:vmwareSummaryFixture(),inventorySerial:1,canPrepare:true,hyperVHere:true,connections:[{server:'vc01.example.com',kind:'vsphere',serverType:'vCenter Server',active:true,signedIn:true,account:'administrator@vsphere.local',vms:f.vm.inventory.vms.length,hosts:3,collectedAt:'2026-11-20T09:30:00Z'}]});
  const saved=vmwareInventoryFixture();saved.server='esx9.example.com';saved.serverType='ESXi host';saved.vms=[Object.assign({},saved.vms.find(v=>v.id==='vm-app01'),{id:'vm-app99',name:'APP99'})];
  const folder='C:\\Reports\\VMware_esx9.example.com';f.vm.saved={[folder]:saved};
  f.vm.sources=[{key:'vsphere:vc01.example.com',server:'vc01.example.com',kind:'vsphere',open:true,active:true,signedIn:true,saved:true,folder:'C:\\Reports\\VMware_vc01.example.com',recorded:3},{key:'vsphere:esx9.example.com',server:'esx9.example.com',kind:'vsphere',serverType:'ESXi host',saved:true,folder,savedAt:'2026-11-29T10:00:00Z',vms:1,hosts:1},{key:'hyperv:hv-old.example.com',server:'hv-old.example.com',kind:'hyperv',recorded:2,removed:1,readAt:'2026-11-25T10:00:00Z'}];
  await goTool(f,'wizard');const p=f.page;await p.locator('[data-nw-source="vms"]').click();
  await p.waitForSelector('#nwVmList [data-nw-pick="vm-app01"]');await p.waitForFunction(()=>document.querySelectorAll('#nwSourceSelect option[value]').length>=3);
  assert.equal(await p.locator('#nwSourceSelect').inputValue(),'vsphere:vc01.example.com','the source is the tab shown');
  const groups=await p.locator('#nwSourceSelect optgroup').evaluateAll(g=>g.map(x=>x.label));assert.deepEqual(groups,['Open now','Saved reads on this computer','Recorded hosts (sign in to read)']);
  await p.locator('[data-nw-pick="vm-app01"]').check();
  await p.locator('#nwSourceSelect').selectOption('vsphere:esx9.example.com');
  await p.waitForSelector('#nwVmList [data-nw-pick="vm-app99"]',{timeout:15000});
  assert.deepEqual(f.vmwareCalls.filter(c=>c.action==='open-inventory').map(c=>c.body),[{folder}],'the saved read opens without a folder dialog');
  assert.equal(await p.locator('[data-nw-pick="vm-app01"]').count(),0,'only the chosen source\'s VMs are listed');
  assert(await p.locator('#nwConnect').isVisible(),'a saved vCenter or ESXi read asks for its sign-in right here');
  await p.waitForFunction(()=>document.querySelector('#nwSourceSelect').value==='vsphere:esx9.example.com');
  await p.locator('#nwSourceSelect').selectOption('vsphere:vc01.example.com');
  await p.waitForSelector('#nwVmList [data-nw-pick="vm-app01"]',{timeout:15000});
  assert(await p.locator('[data-nw-pick="vm-app01"]').isChecked(),'the first source\'s ticks come back');
  assert(f.vmwareCalls.some(c=>c.action==='switch'&&c.body.server==='vc01.example.com'),'an open tab is shown, nothing is read again');
  await p.locator('#nwSourceSelect').selectOption('hyperv:hv-old.example.com');
  await p.waitForSelector('#nwSource [data-src-connect]');
  assert.equal(await p.locator('[data-src-kind="hyperv"]').getAttribute('aria-pressed'),'true');assert.equal(await p.locator('#nwSrcHvHost').inputValue(),'hv-old.example.com','a recorded host fills the sign-in');
  await p.locator('#nwSrcRead').click();
  for(let i=0;i<100&&!f.vmwareCalls.some(c=>c.action==='hyperv');i++){await new Promise(r=>setTimeout(r,50));}
  const hv=f.vmwareCalls.find(c=>c.action==='hyperv');assert(hv&&hv.body.host==='hv-old.example.com'&&hv.body.user===''&&hv.body.onlyThisHost===false,'read with the current sign-in and every node');
  assert.equal(await p.locator('[data-tool="wizard"]').getAttribute('aria-pressed'),'true','the wizard never sends the user to Discovery');
  await layoutAt(f,'the source picker');
  assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
 await check('Migration plans: Sync now always says what it did, and a plan waiting for its vCenter password signs in right there',async()=>{const f=await fixture(browser);try{
  const now=new Date().toISOString(),blocked='Sign in to vc01.example.com in Discovery again: the password is kept only while the application runs.';
  f.state.vmware=Object.assign(vmwareIdle(),{server:'vc01.example.com',account:'admin@vsphere.local'});
  f.plans.plans.push({id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,blocked,settings:{syncMinutes:60,concurrency:2,copyRoot:'D:\\Copies',vmFolder:'D:\\VMs',startAt:now},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:2,testing:0,scheduled:0,done:0,failed:0},vms:[{id:'vm-app01',name:'APP01',wave:1,state:'ready',seeded:true,lastSync:now,failures:0},{id:'vm-sql01',name:'SQL01',wave:1,state:'ready',seeded:true,lastSync:now,failures:0}]});
  f.plans.syncAnswer={queued:2,waiting:blocked};
  await goTool(f,'plans');await f.page.waitForSelector('#mpSignIn:not(.hidden)');
  await f.page.waitForFunction(()=>document.querySelector('#mpSignInUser').value==='admin@vsphere.local',null,{timeout:15000});
  assert((await f.page.locator('#mpSignIn').textContent()).includes('Sign in to vc01.example.com so this plan can copy'));
  // Sync all now answers at once, even though the plan cannot copy yet.
  await f.page.locator('#mpSyncAll').click();
  await f.page.waitForFunction(()=>/2 VMs asked to sync, but the plan cannot copy yet/.test(document.querySelector('#mpStatus').textContent),null,{timeout:15000});
  assert((await f.page.locator('#mpStatus').textContent()).includes('Sign in above and it syncs.'));
  assert.equal(await f.page.evaluate(()=>document.activeElement&&document.activeElement.id),'mpSignInPassword','the password box takes the focus');
  // Signing in reads vCenter again and asks the plan to sync; the password never stays in the page.
  await f.page.locator('#mpSignInButton').click();assert.equal(await f.page.locator('#mpSignInStatus').textContent(),'Type the password.');
  await f.page.locator('#mpSignInPassword').fill('S3cret!');await f.page.locator('#mpSignInButton').click();
  await f.page.waitForFunction(()=>/Signed in\. Reading vc01\.example\.com again/.test(document.querySelector('#mpSignInStatus').textContent),null,{timeout:15000});
  const connect=f.vmwareCalls.filter(c=>c.action==='connect'&&c.method==='POST');assert.equal(connect.length,1);assert.deepEqual(connect[0].body,{server:'vc01.example.com',user:'admin@vsphere.local',password:'S3cret!'});
  assert.equal(await f.page.locator('#mpSignInPassword').inputValue(),'','the password is cleared at once');
  await f.page.waitForTimeout(300);
  assert.equal(f.planCalls.filter(c=>c.body.action==='sync').length,2,'signing in asks the plan to sync');
  // Once the plan can copy, the prompt goes and Sync says when copying starts.
  f.plans.plans[0].blocked='';f.plans.syncAnswer={queued:1,skipped:['SQL01 is copying now']};
  await f.page.waitForSelector('#mpSignIn.hidden',{state:'attached',timeout:15000});
  await f.page.locator('#mpSyncAll').click();
  await f.page.waitForFunction(()=>/1 VM asked to sync\. Copying starts within 20 seconds/.test(document.querySelector('#mpStatus').textContent),null,{timeout:15000});
  assert((await f.page.locator('#mpStatus').textContent()).includes('Left alone: SQL01 is copying now.'));
  f.plans.syncAnswer={queued:0,skipped:['APP01 is already cut over']};await f.page.locator('#mpSyncAll').click();
  await f.page.waitForFunction(()=>document.querySelector('#mpStatus').textContent==='Nothing to sync. Left alone: APP01 is already cut over.',null,{timeout:15000});
  assert(!(await f.page.content()).includes('S3cret!'));
 }finally{await f.close();}});
 await check('A plan waiting for its Hyper-V host connects right there, and failed copies have Retry',async()=>{const f=await fixture(browser);try{
  const now=new Date().toISOString(),host='192.0.2.45',blocked='Connect to the Hyper-V host '+host+' below: connecting with your current sign-in failed (Access is denied). Use an account that is an administrator on '+host+'.';
  f.state.vmware=Object.assign(vmwareIdle(),{server:'vc01.example.com',account:'admin@vsphere.local',hvRemote:{connected:false,serial:1,waiting:[{host,text:blocked}]}});
  f.plans.plans.push({id:'p1',name:'Remote wave',server:'vc01.example.com',paused:false,blocked,settings:{syncMinutes:60,concurrency:2,copyRoot:'C:\\ClusterStorage\\Volume1\\Copies',vmFolder:'C:\\ClusterStorage\\Volume1\\VMs',startAt:now,remoteHost:host},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:0,failed:1},vms:[{id:'vm-app01',name:'APP01',wave:1,state:'failed',seeded:false,failures:1,error:'Post "https://vc01.example.com/sdk": read tcp 192.0.2.32:57663->192.0.2.35:443: wsarecv: A connection attempt failed because the connected party did not properly respond after a period of time.'}]});
  await goTool(f,'plans');await f.page.waitForSelector('#mpHvConnect:not(.hidden)');
  const text=await f.page.locator('#mpHvConnect').textContent();assert(text.includes('Connect to the Hyper-V host '+host+' so the plans that use it can copy'),text);assert(!/Move VMs|New migration/.test(text),'no trip to another tool');
  assert(await f.page.locator('#mpBlocked').isHidden(),'the reason is said once, in the box');
  // The failed copy offers one-click retry (the error catalog's fix).
  const retry=f.page.locator('[data-err-fix="retry"]').first();await retry.waitFor();await retry.click();
  await f.page.waitForTimeout(300);assert.deepEqual(f.planCalls.filter(c=>c.body.action==='sync').map(c=>c.body.vmIds),[['vm-app01']]);
  // A different account is typed in place, never kept in the page.
  await f.page.locator('#mpHv0SignInOther').check();await f.page.locator('#mpHv0User').fill('EXAMPLE\\admin');await f.page.locator('#mpHv0Connect').click();
  assert.equal(await f.page.locator('#mpHv0Status').textContent(),'Type the password for EXAMPLE\\admin.');
  await f.page.locator('#mpHv0Password').fill('Hv-Pa55!');await f.page.locator('#mpHv0Password').press('Enter');
  for(let i=0;i<100&&!f.vmwareCalls.some(c=>c.action==='hvremote/connect');i++){await new Promise(r=>setTimeout(r,50));}
  const connect=f.vmwareCalls.filter(c=>c.action==='hvremote/connect');assert.equal(connect.length,1);assert.deepEqual(connect[0].body,{host,user:'EXAMPLE\\admin',password:'Hv-Pa55!'});
  assert(!(await f.page.content()).includes('Hv-Pa55!'),'the password is cleared from the page');
  // The current sign-in sends no account.
  f.state.vmware.running=false;f.state.vmware.action='';f.state.vmware.hvRemote={connected:false,serial:2,waiting:[{host,text:blocked.replace('failed','failed again')}]};
  await f.page.waitForFunction(()=>/failed again/.test(document.querySelector('#mpHvConnect').textContent),null,{timeout:15000});
  await f.page.locator('#mpHv0SignInCurrent').check();await f.page.locator('#mpHv0Connect').click();
  for(let i=0;i<100&&f.vmwareCalls.filter(c=>c.action==='hvremote/connect').length<2;i++){await new Promise(r=>setTimeout(r,50));}
  assert.deepEqual(f.vmwareCalls.filter(c=>c.action==='hvremote/connect')[1].body,{host,user:'',password:''});
  // While the application connects by itself the box says so without fields.
  f.state.vmware.running=false;f.state.vmware.action='';f.state.vmware.hvRemote={connected:false,serial:3,waiting:[{host,connecting:true,text:'Connecting to the Hyper-V host '+host+' with your current sign-in again, so this plan can copy.'}]};
  await f.page.waitForFunction(()=>/^Connecting to the Hyper-V host/.test(document.querySelector('#mpHvConnect strong').textContent),null,{timeout:15000});
  assert.equal(await f.page.locator('#mpHvConnect input').count(),0);
  // All jobs and servers shows the same box and a Retry on the failed row.
  f.servers.rows=[{key:'plan:p1|vm-app01',kind:'plan',method:'Migration plan',name:'APP01',detail:'Plan Remote wave',plan:'p1',vm:'vm-app01',state:'failed',stateText:'Failed',reason:'The last round failed: something odd happened.',percent:-1,lagSeconds:-1,wave:1,actions:['sync','pause','wave']}];
  f.state.vmware.hvRemote={connected:false,serial:4,waiting:[{host,text:blocked}]};
  await goTool(f,'servers');await f.page.waitForSelector('#asHvConnect:not(.hidden)');
  // Room around the box's controls (2026-11-30, owner: Connect and sync sat against the choice above it and the title ran into its text).
  await layoutAt(f,'All jobs and servers waiting for a Hyper-V host');
  assert(await f.page.locator('#asHvConnect').evaluate(b=>{const t=b.querySelector('strong').getBoundingClientRect(),n=b.querySelector('[data-hv-wait-text]').getBoundingClientRect(),go=b.querySelector('button.primary-button').getBoundingClientRect(),ch=b.querySelector('.sign-in-choice').getBoundingClientRect();return n.top>=t.bottom-1&&go.top-ch.bottom>=8;}),'the title sits above its text and Connect and sync has room below the Connect as choice');
  await viaTask(f,'#asPane [data-as-retry="plan:p1|vm-app01"]');await f.page.waitForTimeout(300);
  assert.deepEqual(f.serverCalls.filter(c=>c.method==='POST'&&c.body.action==='sync').map(c=>c.body.keys),[['plan:p1|vm-app01']]);
 }finally{await f.close();}});
 await check('Remembered vCenter sign-ins are opt-in, listed without passwords and forgettable, and the plan sign-in can turn them on',async()=>{const f=await fixture(browser);try{
  const now=new Date().toISOString(),blocked='Sign in to vc01.example.com in Discovery again: the password is kept only while the application runs.';
  f.state.vmware=Object.assign(vmwareIdle(),{server:'vc01.example.com',account:'svc-migrate@vsphere.local'});
  f.plans.plans.push({id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,blocked,settings:{syncMinutes:60,concurrency:2,copyRoot:'D:\\Copies',vmFolder:'D:\\VMs',startAt:now},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:0,failed:0},vms:[{id:'vm-app01',name:'APP01',wave:1,state:'ready',seeded:true,lastSync:now,failures:0}]});
  await goTool(f,'plans');await f.page.waitForSelector('#mpSignIn:not(.hidden)');
  assert.equal(await f.page.locator('#mpSignInRemember').isChecked(),false,'remembering is off by default');
  assert((await f.page.locator('#mpSignIn').textContent()).includes('use a dedicated vCenter account'));
  await f.page.waitForFunction(()=>document.querySelector('#mpSignInUser').value==='svc-migrate@vsphere.local',null,{timeout:15000});
  await f.page.locator('#mpSignInRemember').check();await f.page.locator('#mpSignInPassword').fill('Pa55-word!');await f.page.locator('#mpSignInButton').click();
  await f.page.waitForFunction(()=>/Signed in\./.test(document.querySelector('#mpSignInStatus').textContent),null,{timeout:15000});
  const connect=f.vmwareCalls.filter(c=>c.action==='connect'&&c.method==='POST');assert.equal(connect.length,1);assert.equal(connect[0].body.remember,true,'the tick asks to remember it');
  // Help > Settings lists it by server and user only, and Forget and the tick remove it.
  f.vm.remember={enabled:true,entries:[{server:'vc01.example.com',user:'svc-migrate@vsphere.local',saved:now}]};
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();await f.page.waitForSelector('#vcRememberList [data-vc-forget="vc01.example.com"]');
  assert(await f.page.locator('#vcRememberOn').isChecked());
  assert((await f.page.locator('#vcRememberList').textContent()).includes('svc-migrate@vsphere.local on vc01.example.com'));
  await f.page.locator('#vcRememberList [data-vc-forget="vc01.example.com"]').click();
  await f.page.waitForFunction(()=>!document.querySelector('#vcRememberList [data-vc-forget]'),null,{timeout:15000});
  assert.deepEqual(f.vmwareCalls.filter(c=>c.action==='remember'&&c.method==='POST').map(c=>c.body),[{forget:'vc01.example.com'}]);
  await f.page.locator('#vcRememberOn').uncheck();
  await f.page.waitForFunction(()=>/kept in memory only/.test(document.querySelector('#vcRememberStatus').textContent),null,{timeout:15000});
  assert.deepEqual(f.vmwareCalls.filter(c=>c.action==='remember'&&c.method==='POST').map(c=>c.body).pop(),{enabled:false});
  assert(!(await f.page.content()).includes('Pa55-word!'),'the password never stays in the page');
 }finally{await f.close();}});
 await check('All jobs and servers: a VM whose sync is running shows Syncing with its progress, overdue or not',async()=>{const f=await fixture(browser);try{
  const now=Date.now(),iso=t=>new Date(t).toISOString();
  const base={kind:'plan',method:'Migration plan',detail:'Plan Wave 1',plan:'p1',percent:-1,lagSeconds:600,wave:1,limitMinutes:60,actions:['sync','pause','cutover','wave']};
  f.servers.rows=[Object.assign({},base,{key:'plan:p1|a',vm:'a',name:'EPIC01',state:'syncing',stateText:'Syncing',reason:'A sync is copying the changes since the last one. A whole copy exists, so it can be cut over.',percent:1,bytesPerSecond:9800000,secondsLeft:4260,lastSync:iso(now-110*60000)}),
   Object.assign({},base,{key:'plan:p1|b',vm:'b',name:'DC02',state:'syncing',stateText:'Syncing',overdue:true,reason:'A sync is copying the changes since the last one. A whole copy exists, so it can be cut over. The last sync is older than twice the plan\'s interval; this one brings it up to date.',percent:3,bytesPerSecond:20200000,secondsLeft:2460,lastSync:iso(now-132*60000),lagSeconds:7920}),
   Object.assign({},base,{key:'plan:p1|c',vm:'c',name:'APP03',state:'insync',stateText:'In sync, ready to cut over',reason:'Seeded and kept in sync. Test it, then cut over.',lastSync:iso(now-600000)})];
  f.servers.summary={total:3,states:{syncing:2,insync:1},scheduled:0,methods:{plan:3}};
  await goTool(f,'servers');await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length>=3,null,{timeout:15000});
  assert.equal(await f.page.locator('#asRows .vm-track').count(),3,'each row shows its step strip');
  assert.equal(await (await asPick(f,'plan:p1|a')).locator('.as-chip').textContent(),'Syncing');
  assert(!(await f.page.locator('#tabServers').textContent()).includes('Tick servers in the list'),'the obvious hint is gone');
  const tile=f.page.locator('#tabServers button[data-as-filter="syncing"]');assert((await tile.textContent()).includes('2'));
  await tile.click();await f.page.waitForTimeout(200);
  const shown=await f.page.locator('#asRows tr .as-name').allTextContents();assert.deepEqual(shown.sort(),['DC02','EPIC01']);
  assert((await (await asPick(f,'plan:p1|b')).textContent()).includes('this one brings it up to date'),'overdue is a detail of the Syncing row');
 }finally{await f.close();}});
 await check('Help > Export support bundle writes one ZIP with live progress, then opens its folder',async()=>{const f=await fixture(browser);try{
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSupport').click();await f.page.waitForSelector('#spDialog[open]');
  assert.equal(await f.page.locator('#spFolder').isDisabled(),true,'nothing to open before a bundle is written');
  const before=await f.page.locator('#spDialog .restore-dialog-actions').boundingBox();
  await f.page.locator('#spStart').click();
  await f.page.waitForFunction(()=>/Adding Logs\/VMs\/APP0\d\.log \(\d+ of 40 files\)/.test(document.querySelector('#spStatus').textContent),null,{timeout:5000});
  assert.equal(await f.page.locator('#spStart').isDisabled(),true,'Write is off while it writes');
  const mid=await f.page.locator('#spDialog .restore-dialog-actions').boundingBox();
  await f.page.waitForFunction(()=>/Written with 40 files/.test(document.querySelector('#spStatus').textContent),null,{timeout:8000});
  const after=await f.page.locator('#spDialog .restore-dialog-actions').boundingBox();
  assert(Math.abs(before.y-mid.y)<1&&Math.abs(mid.y-after.y)<1,'the buttons stay put while it writes');
  assert.equal(await f.page.locator('#spFill').evaluate(e=>e.style.width),'100%');
  assert((await f.page.locator('#spPath').textContent()).includes('SIMM-Support-ADMIN01'));
  assert.equal(f.support.posts,1);
  await f.page.locator('#spFolder').click();await f.page.waitForFunction(()=>true);
  await new Promise(r=>setTimeout(r,300));assert(f.opens.includes('supportbundle'),'Open folder opens the Support folder');
  await f.page.locator('#spClose').click();assert.equal(await f.page.locator('#spDialog').evaluate(d=>d.open),false);
 }finally{await f.close();}});
 await check('Customers and sites: rows are labelled in place, the filter and the activity strip follow the chosen customer, each customer shows its worst state, and nothing moves while ticking',async()=>{const f=await fixture(browser);try{
  const now=Date.now(),iso=t=>new Date(t).toISOString();
  const base={kind:'plan',method:'Migration plan',plan:'p1',percent:-1,lagSeconds:600,wave:1,limitMinutes:60,actions:['sync','pause','cutover','wave']};
  f.servers.rows=[Object.assign({},base,{key:'plan:p1|a',vm:'a',name:'APP01',detail:'Plan Contoso wave',state:'failed',stateText:'Failed',reason:'The last round failed.',customer:'Contoso',customerTag:'plan:p1'}),
   Object.assign({},base,{key:'plan:p1|b',vm:'b',name:'APP02',detail:'Plan Contoso wave',state:'insync',stateText:'In sync, ready to cut over',customer:'Contoso',customerTag:'plan:p1',lastSync:iso(now-600000)}),
   {key:'agent:a2',kind:'agent',method:'Agent replication',name:'FS01',detail:'fs01.example.com:44390',state:'seeding',stateText:'Initial copy',percent:20,lagSeconds:-1,wave:0,actions:[],customer:'Fabrikam',customerTag:'agent:a2'},
   {key:'vm:v9',kind:'vm',method:'Not configured',name:'WEB09',detail:'vc01.example.com',state:'notconfigured',stateText:'Not configured',percent:-1,lagSeconds:-1,wave:0,actions:[],customerTag:'server:vc01.example.com'}];
  f.servers.summary={total:4,states:{failed:1,insync:1,seeding:1,notconfigured:1},scheduled:0,methods:{plan:2,agent:1,vm:1},customers:[{name:'Contoso',total:2,worst:'failed',worstText:'Failed',worstCount:1,states:{failed:1,insync:1}},{name:'Fabrikam',total:1,worst:'seeding',worstText:'Initial copy',worstCount:1,states:{seeding:1}},{name:'',total:1,worst:'notconfigured',worstText:'Not configured',worstCount:1,states:{notconfigured:1}}]};
  f.customers.names=['Contoso','Fabrikam'];f.customers.tags.plans.p1='Contoso';f.customers.tags.agents.a2='Fabrikam';
  await goTool(f,'servers');await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===4,null,{timeout:15000});
  const cards=await f.page.locator('#asCustomers .as-cust').allTextContents();
  assert.equal(cards.length,3);assert(cards[0].includes('Contoso')&&cards[0].includes('Failed (1)'),'Contoso shows its worst state: '+cards[0]);assert(cards[2].includes('No customer'));
  assert((await f.page.locator('#asRows').textContent()).includes('Fabrikam'),'each row names its customer');
  await f.page.locator('#asCustomers [data-as-cust="Contoso"]').click();await f.page.waitForTimeout(150);
  assert.deepEqual((await f.page.locator('#asRows .as-name').allTextContents()).sort(),['APP01','APP02']);
  assert.equal(await f.page.locator('#asCustomer').inputValue(),'Contoso','the Customer filter follows the card');
  assert((await f.page.locator('#asFilterBar').textContent()).includes('Contoso'));
  await f.page.locator('#asReport').click();await f.page.waitForFunction(()=>/Wrote the status report of Contoso/.test(document.querySelector('#asStatus').textContent));
  assert(f.opens.includes('asreport'),'the report opens');
  // The activity strip, on another screen, counts only Contoso.
  await goTool(f,'plans');await f.page.waitForTimeout(200);
  const strip=await f.page.locator('#activityStrip').textContent();assert(strip.includes('for Contoso')&&strip.includes('1 server needs attention')&&!strip.includes('copying'),strip);
  await goTool(f,'servers');await f.page.waitForTimeout(150);
  await f.page.locator('#asCustomer').selectOption('');await f.page.waitForTimeout(150);
  assert.equal(await f.page.locator('#asRows tr').count(),4);
  // Label the unlabelled VM's Discovery server: ticking keeps the layout still.
  const actY=()=>f.page.evaluate(()=>{const r=document.querySelector('#asActions').getBoundingClientRect();return {y:r.y,s:document.querySelector('#asRows').getBoundingClientRect().y};});
  const before=await actY();
  await f.page.locator('#asRows input[data-as-row="vm:v9"]').check();
  const after=await actY();assert.equal(Math.round(before.y),Math.round(after.y),'ticking moves nothing');
  await f.page.locator('#asLabel').click();await f.page.waitForSelector('#custDialog[open]');
  assert((await f.page.locator('#custDialogText').textContent()).includes('the Discovery server vc01.example.com'),'the dialog says what is labelled');
  await f.page.locator('#custDialogName').fill('fabrikam');await f.page.locator('#custDialogSave').click();
  await f.page.waitForFunction(()=>!document.querySelector('#custDialog[open]'));
  const post=f.customerCalls.find(c=>c.method==='POST');assert.deepEqual(post.body.tags,['server:vc01.example.com']);assert.equal(f.customers.tags.servers['vc01.example.com'],'Fabrikam','an existing spelling is kept');
  assert(f.serverCalls.filter(c=>c.method==='POST').length===0,'labelling runs no bulk action');
  // Columns: Customer shown, Moved by hidden, kept across a restart.
  f.uiPlace.saved={};await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));
  await goTool(f,'servers');await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===4,null,{timeout:15000});
  assert(!(await f.page.locator('#asTable th[data-col="customer"]').isVisible())&&await f.page.locator('#asTable th[data-col="method"]').isVisible(),'the usual columns show at first');
  await f.page.locator('#asColumns').click();await f.page.waitForSelector('#colsDialog[open]');
  await f.page.locator('[data-col-choice="customer"]').check();await f.page.locator('[data-col-choice="method"]').uncheck();await f.page.locator('#colsClose').click();
  assert(await f.page.locator('#asTable th[data-col="customer"]').isVisible()&&!(await f.page.locator('#asTable th[data-col="method"]').isVisible()));
  assert(await f.page.locator('#asRows tr').filter({hasText:'FS01'}).locator('td[data-col="customer"]').isVisible());
  assert(!(await f.page.locator('#asRows .as-cust-tag').first().isVisible()),'the customer is not shown twice');
  for(let i=0;i<60&&!(f.uiPlace.saved&&f.uiPlace.saved.cols&&f.uiPlace.saved.cols.as);i++){await f.page.waitForTimeout(100);}
  assert.deepEqual(f.uiPlace.saved.cols.as,{customer:true,method:false},'the choice is remembered');
  await f.page.reload();await f.page.waitForFunction(()=>document.querySelector('#statusConnection'));await goTool(f,'servers');
  await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===4,null,{timeout:15000});await f.page.waitForTimeout(300);
  assert(await f.page.locator('#asTable th[data-col="customer"]').isVisible()&&!(await f.page.locator('#asTable th[data-col="method"]').isVisible()),'kept across a restart');
  await f.page.locator('#asColumns').click();await f.page.locator('#colsReset').click();await f.page.locator('#colsClose').click();
  assert(await f.page.locator('#asTable th[data-col="method"]').isVisible());
 }finally{await f.close();}});
 await check('Customers and sites: a Discovery connection and a migration plan are labelled from their own screens, and a plan takes its server\'s customer until it has its own',async()=>{const f=await fixture(browser);try{
  await vmwareConnected(f);
  Object.assign(f.state.vmware,{connections:[{server:'vc01.example.com',kind:'vsphere',serverType:'vCenter Server',account:'readonly@vsphere.local',signedIn:true,active:true,vms:4,hosts:3}],inventorySerial:2});
  f.plans.plans.push({id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:15,concurrency:2},throttle:'no limit',summary:{total:0,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:0,failed:0},vms:[]});
  await f.page.waitForFunction(()=>!document.querySelector('#vmCustomerButton').closest('.hidden'),null,{timeout:15000});
  await f.page.locator('#vmCustomerButton').click();await f.page.waitForSelector('#custDialog[open]');
  await f.page.locator('#custDialogName').fill('Contoso');await f.page.keyboard.press('Enter');
  await f.page.waitForFunction(()=>/Customer: Contoso/.test(document.querySelector('#vmCustomerButton').textContent));
  await f.page.waitForFunction(()=>/Contoso/.test(document.querySelector('#vmConnTabs').textContent),null,{timeout:5000});
  assert.deepEqual(f.customerCalls.find(c=>c.method==='POST').body,{tags:['server:vc01.example.com'],customer:'Contoso'});
  await goTool(f,'plans');await f.page.waitForFunction(()=>/Contoso/.test(document.querySelector('#mpPlanList').textContent),null,{timeout:15000});
  await planPick(f,'p1');
  await f.page.waitForFunction(()=>/Customer: Contoso/.test(document.querySelector('#mpCustomer').textContent));
  await f.page.locator('#mpCustomer').click();await f.page.waitForSelector('#custDialog[open]');
  assert((await f.page.locator('#custDialogText').textContent()).includes('from the Discovery server vc01.example.com'),'the plan says where its customer comes from');
  await f.page.locator('#custDialogName').fill('Northwind');await f.page.locator('#custDialogSave').click();
  await f.page.waitForFunction(()=>/Customer: Northwind/.test(document.querySelector('#mpCustomer').textContent));
  assert.equal(f.customers.tags.plans.p1,'Northwind');
 }finally{await f.close();}});
 await check('Migration plans and All jobs and servers: a VM in test has Test VM console on the plan\'s node, found and started when its creation stopped part way',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',summary:vmwareSummaryFixture(),inventorySerial:1});
  const testVMID='66666666-2222-3333-4444-555555555555';
  f.plans.plans.push({id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{remoteHost:'hvc.example.com',node:'HV-NODE02',syncMinutes:5,concurrency:2},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:1,scheduled:0,done:0,failed:0},
   vms:[{id:'vm-app01',name:'APP01',wave:1,state:'testing',seeded:true,failures:0,test:{name:'APP01-TEST',vmId:'',folder:'C:\\ClusterStorage\\Volume1\\Migrations\\APP01',error:'the test VM was not made: Start-VM failed on HV-NODE02'}}]});
  f.plans.answers={findTest:{ok:true,vmId:testVMID,state:'Off'},startTestVM:{ok:true,state:'Running'}};
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr').length===1,null,{timeout:15000});
  assert((await f.page.locator('#tabPlans .mp-body').textContent()).includes('Start-VM failed on HV-NODE02'),'the row keeps why the test VM was not made');
  const btn=f.page.locator('#mpPane .console-button',{hasText:'Test VM console'});assert.equal(await btn.count(),1,'a test without a recorded ID still has its console button');
  await f.page.locator('#mpPane .dp-tasks .dp-task[data-label="Test VM console"]').click();
  await f.page.waitForSelector('#cfmDialog[open]',{timeout:15000});
  assert((await f.page.locator('#cfmDialogText').textContent()).includes('is Off'),'an off test VM is offered Start first');
  await f.page.locator('#cfmDialogGo').click();
  for(let i=0;i<50&&!f.consoleCalls.some(c=>c.action==='open');i++){await new Promise(r=>setTimeout(r,100));}
  const find=f.planCalls.find(c=>c.body.action==='findTest');assert.deepEqual(find.body.vmIds,['vm-app01']);assert.equal(find.body.id,'p1');
  assert(f.planCalls.some(c=>c.body.action==='startTestVM'),'Start was asked for');
  const opened=f.consoleCalls.find(c=>c.action==='open');assert(opened,'the console opened');
  assert.equal(opened.body.platform,'hyperv');assert.equal(opened.body.id,testVMID);assert.equal(opened.body.host,'HV-NODE02','the console goes to the plan\'s node, not the cluster address');
  // All jobs and servers: the row's Test VM console reads the test VM through the plan too.
  f.plans.answers={findTest:{ok:true,vmId:testVMID,state:'Running'}};const finds=f.planCalls.filter(c=>c.body.action==='findTest').length;
  f.servers.rows=[{key:'plan:p1|vm-app01',kind:'plan',method:'Migration plan',name:'APP01',detail:'Plan Wave 1',state:'testing',stateText:'Testing',reason:'A test VM runs on differencing disks; syncs wait until the test ends.',percent:-1,lagSeconds:-1,wave:1,plan:'p1',vm:'vm-app01',actions:['endtest'],
   consoles:[{label:'Test VM',target:{platform:'hyperv',id:'',name:'APP01-TEST',host:'HV-NODE02'},findPlan:'p1',findVm:'vm-app01',error:'the test VM was not made'}]}];
  await f.page.locator('#cnHide').click();await goTool(f,'servers');await f.page.locator('#tabServers .console-button',{hasText:'Test VM console'}).waitFor({state:'attached',timeout:15000});await f.page.locator('#asPane .dp-tasks .dp-task[data-label="Test VM console"]').click();
  for(let i=0;i<50&&f.planCalls.filter(c=>c.body.action==='findTest').length===finds;i++){await new Promise(r=>setTimeout(r,100));}
  assert.equal(f.planCalls.filter(c=>c.body.action==='findTest').pop().body.id,'p1','All jobs and servers reads the test VM through its plan');
 }finally{await f.close();}});
 await check('Migration plans: Verify copy reads a VM\'s copies back, shows its progress and opens its pass or fail report',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:3,waiting:1,copying:0,ready:1,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-a',name:'APP01',wave:1,state:'ready',seeded:true,failures:0},
   {id:'vm-b',name:'WEB01',wave:1,state:'waiting',seeded:false,failures:0},
   {id:'vm-c',name:'FILE01',wave:1,state:'done',seeded:true,failures:0,hyperVId:'11111111-2222-3333-4444-555555555555'}]}];
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr').length===3,null,{timeout:15000});
  assert.deepEqual(await f.page.locator('[data-mp-verify]').evaluateAll(n=>n.map(b=>b.getAttribute('data-mp-verify'))),['vm-a'],'only an in-sync VM that is not cut over offers Verify copy');
  await viaTask(f,'[data-mp-verify="vm-a"]');for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='verify');i++){await f.page.waitForTimeout(100);}
  const call=f.planCalls.find(c=>c.body.action==='verify');assert(call&&call.body.id==='p1'&&call.body.vmIds[0]==='vm-a',JSON.stringify(call&&call.body));
  f.plans.plans[0].vms[0].verify={running:true,started:new Date().toISOString(),percent:42,bytes:42*1073741824,totalBytes:100*1073741824,bytesPerSecond:300*1048576,secondsLeft:198};
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('Verifying the copy: 42%'),null,{timeout:15000});
  assert.equal(await f.page.locator('[data-mp-verify-box="vm-a"] .mp-progress-text').textContent(),'42.0 GB of 100 GB checked · 300 MB/s · about 3 min left','Verify copy shows bytes checked, speed and time left like a copy');
  assert.equal(await f.page.locator('[data-mp-verify-box="vm-a"] .mp-bar.verify[role=progressbar]').getAttribute('aria-valuenow'),'42','Verify copy has a live bar');
  assert.equal(await f.page.locator('[data-mp-verify="vm-a"]').count(),0,'a running verification is not started twice');
  // The row says it too (owner, 2026-12-02: running work must show in the list, not only in the details).
  const ra='#mpRows tr[data-dp-id="vm-a"]';await f.page.waitForSelector(ra+' [data-dp-work]',{timeout:15000});
  assert.equal(await f.page.locator(ra+' [data-dp-work]').textContent(),'Verifying','a short label in the row');
  assert.equal(await f.page.locator(ra+' .dp-bar.verify').getAttribute('aria-valuenow'),'42','a bar in the row');
  assert((await f.page.locator(ra+' [data-dp-pct]').textContent()).startsWith('42%'),'its percentage in the row');
  f.plans.plans[0].vms[1].rolledBack={at:new Date(Date.now()-300000).toISOString(),newId:'id-b',newName:'WEB01',deleted:new Date(Date.now()-60000).toISOString(),step:'again',percent:0,message:'WEB01 is rolled back.'};
  const rbr='#mpRows tr[data-dp-id="vm-b"]';await f.page.waitForFunction(s=>{const n=document.querySelector(s+' [data-dp-work]');return n&&n.textContent==='Checking copies';},rbr,{timeout:15000});
  assert.equal(await f.page.locator(rbr+' .dp-bar.busy').count(),1,'Migrate again checking the copies shows a moving bar in the row');
  assert((await f.page.locator(rbr+' [data-dp-work]').getAttribute('title')).startsWith('Checking the copies'),'the whole step is in its tooltip');
  delete f.plans.plans[0].vms[1].rolledBack;
  await f.page.locator('[data-mp-verifystop="vm-a"]').click();for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='stopVerify');i++){await f.page.waitForTimeout(100);}
  assert(f.planCalls.some(c=>c.body.action==='stopVerify'),'Stop asks the plan to stop reading');
  f.plans.plans[0].vms[0].verify={started:new Date().toISOString(),ended:new Date().toISOString(),passed:false,percent:100,summary:'Failed: 2 chunks differ from the record. Run a sync, which rewrites the chunks that differ, then verify again.',report:'C:\\Out\\Verification\\Wave_1\\APP01-verify.html'};
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('2 chunks differ from the record'),null,{timeout:15000});
  await f.page.locator('[data-mp-verifyreport="vm-a"]').click();for(let i=0;i<50&&!f.opens.includes('planverify:p1|vm-a');i++){await f.page.waitForTimeout(100);}
  assert(f.opens.includes('planverify:p1|vm-a'),'the report opens by plan and VM: '+f.opens.join(','));
  assert.equal(await f.page.locator('[data-mp-verify="vm-a"]').count(),1,'a finished verification can be run again');
 }finally{await f.close();}});
 await check('Migration plans: a VM an earlier cutover left is recognised, explained in one line and cleaned up with one confirmation before the cutover runs again',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:0,failed:0},vms:[
   {id:'vm-a',name:'SQL01',wave:1,state:'ready',seeded:true,failures:0,leftover:{found:new Date().toISOString(),id:'aaaaaaaa-1111-2222-3333-444444444444',name:'SQL01',host:'HV02',state:'Off',ours:true,canClean:true,why:'An earlier cutover left the Hyper-V VM SQL01 (off, made 2026-11-30 22:17) on HV02, so this cutover did not start and nothing was changed.',detail:'It is this application\'s own VM: its notes say this application moved it, and its disks are this plan\'s copies.'}}]}];
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('An earlier cutover left the Hyper-V VM SQL01'),null,{timeout:15000});
  const box=f.page.locator('#mpPane .mp-lo');assert.equal(await box.count(),1,'the leftover shows once on the row');
  assert(!(await box.innerText()).includes('its disks are this plan'),'the detail stays folded under Details');
  await f.page.locator('[data-lo-clean]').click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  assert((await f.page.locator('#migrateConfirmLabel').textContent()).includes('SQL01'),'the confirmation names the VM');
  await f.page.locator('#migrateConfirmInput').fill('SQL01');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='cleanupCutover');i++){await f.page.waitForTimeout(100);}
  const call=f.planCalls.find(c=>c.body.action==='cleanupCutover');assert(call&&call.body.id==='p1'&&call.body.vmIds[0]==='vm-a'&&call.body.confirm==='SQL01',JSON.stringify(call&&call.body));
  f.plans.plans[0].vms[0].leftover.step='copies';f.plans.plans[0].vms[0].leftover.percent=40;
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('only what differs is copied… 40%'),null,{timeout:15000});
  assert.equal(await f.page.locator('#mpPane .mp-lo [role=progressbar]').getAttribute('aria-valuenow'),'40','the clean-up has a live bar');
  assert.equal(await f.page.locator('[data-lo-clean]').count(),0,'a running clean-up is not started twice');
  f.plans.plans[0].vms[0].leftover={found:new Date().toISOString(),name:'SQL01',host:'HV02',state:'Off',ours:false,canClean:false,why:'A VM named SQL01 that this application did not make is on HV02, so the cutover did not start and nothing was changed.',detail:'It is left alone.'};
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('did not make'),null,{timeout:15000});
  assert.equal(await f.page.locator('[data-lo-clean]').count(),0,'a VM this application did not make is never offered for removal');
  await f.page.locator('[data-lo-check]').click();for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='checkLeftover');i++){await f.page.waitForTimeout(100);}
  assert(f.planCalls.some(c=>c.body.action==='checkLeftover'),'Check again reads the host again');
 }finally{await f.close();}});
 await check('Migration plans: Diagnose start problem checks a new VM that does not start, shows the step in the row and offers the fix each finding names',async()=>{const f=await fixture(browser);try{
  const base={id:'vm-a',name:'APP01',wave:1,state:'done',seeded:true,failures:0,hyperVId:'aaaaaaaa-1111-2222-3333-444444444444',cutOver:new Date(Date.now()-3600e3).toISOString()};
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[Object.assign({},base)]}];
  await goTool(f,'plans');await f.page.waitForFunction(()=>!!document.querySelector('#mpPane [data-mp-diag]'),null,{timeout:15000});
  await f.page.locator('#mpPane [data-mp-diagnose]').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='diagnose');i++){await f.page.waitForTimeout(100);}
  const call=f.planCalls.find(c=>c.body.action==='diagnose');assert(call&&call.body.id==='p1'&&call.body.vmIds[0]==='vm-a',JSON.stringify(call&&call.body));
  f.plans.plans[0].vms[0]=Object.assign({},base,{diag:{step:'watch',started:new Date().toISOString()}});
  await f.page.waitForFunction(()=>{const r=document.querySelector('#mpRows tr[data-dp-id]');return r&&r.textContent.includes('Boot test')&&r.querySelector('[role=progressbar]');},null,{timeout:15000});
  assert((await f.page.locator('#mpPane [data-mp-diag]').innerText()).includes('waiting for Windows'),'the pane names the running step');
  f.plans.plans[0].vms[0]=Object.assign({},base,{diag:{at:new Date().toISOString(),level:'fail',headline:'The copy starts as a plain VM, so one of the new VM\'s own settings stops it: the old VM\'s BIOS UUID and serial number.',
   findings:[{code:'boottest-booted',level:'fail',say:'The copy starts as a plain VM, so one of the new VM\'s own settings stops it: the old VM\'s BIOS UUID and serial number.',evidence:'The boot test VM APP01-BOOTTEST had no network, its own BIOS ID, no TPM and no checkpoint.',fix:'newIdentity',fixLabel:'Give it its own hardware ID'},
    {code:'filter-third',level:'info',say:'A third-party disk filter is installed: fltsrv (Acronis). It loads at boot.',evidence:'It is not a cause by itself.'}],bootTest:{name:'APP01-BOOTTEST',result:'booted',removed:true}}});
  await f.page.waitForFunction(()=>(document.querySelector('#mpPane [data-mp-diag]')||{textContent:''}).textContent.includes('own settings stops it'),null,{timeout:15000});
  const box=f.page.locator('#mpPane [data-mp-diag]');
  assert(!(await box.innerText()).includes('had no network'),'the evidence stays folded under Details');
  await f.page.locator('#mpPane [data-mp-diagid]').click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  await f.page.locator('#migrateConfirmInput').fill('APP01');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='diagNewIdentity');i++){await f.page.waitForTimeout(100);}
  const id=f.planCalls.find(c=>c.body.action==='diagNewIdentity');assert(id&&id.body.confirm==='APP01',JSON.stringify(id&&id.body));
  await layoutAt(f,'Diagnose start problem');
 }finally{await f.close();}});
 await check('Migration plans: a cutover with no room on its node says what the VM needs and each host has free, and starts it on a node with room with one confirmation',async()=>{const f=await fixture(browser);try{
  const nodes=[{name:'HV-NODE01',state:'Up',availableMB:40960,totalMB:262144,cpus:32,runningVMs:6,runningVCPUs:20,fits:true},{name:'HV-NODE02',state:'Up',availableMB:5325,totalMB:131072,cpus:32,runningVMs:9,runningVCPUs:30,fits:false,why:'HV-NODE02 has 5.2 GB of memory free and DC01 needs 16.0 GB.'}];
  const placement={checked:new Date().toISOString(),needMB:16384,needCPUs:4,planned:'HV-NODE02',chosen:'',canMove:true,storage:'CSV-Volume1',storageFree:2e12,nodes,others:['HV-NODE01'],why:'You chose HV-NODE02 for DC01, which does not have room: HV-NODE02 has 5.2 GB of memory free and DC01 needs 16.0 GB. The cutover did not start and nothing was changed. HV-NODE01 has room.',detail:'DC01 needs 16.0 GB of memory and 4 processors.\nHV-NODE01: 40.0 GB of 256.0 GB memory free'};
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2,remoteHost:'hvcl01.example.com',node:'HV-NODE02'},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:0,failed:1},vms:[
   {id:'vm-a',name:'DC01',wave:1,state:'failed',seeded:true,failures:1,node:'HV-NODE02',error:'no Hyper-V host has room to start the new VM: '+placement.why,placement:Object.assign({pinned:true},placement)},
   {id:'vm-b',name:'APP01',wave:1,state:'ready',seeded:true,failures:0}]}];
  f.plans.placement=Object.assign({},placement,{chosen:'HV-NODE01',pinned:false,why:'APP01 starts on HV-NODE01, which has room.'});
  await goTool(f,'plans');await f.page.waitForFunction(()=>(document.querySelector('#mpPane')||{textContent:''}).textContent.includes('does not have room for DC01'),null,{timeout:15000});
  const box=f.page.locator('#mpPane [data-place-box]');assert.equal(await box.count(),1,'the room problem shows once');
  assert(!(await f.page.locator('#mpPane').innerText()).includes('no Hyper-V host has room to start'),'the raw error is not repeated beside the explanation');
  assert(!(await box.innerText()).includes('256.0 GB'),'each host\'s figures stay folded under Details');
  await f.page.locator('#mpPane [data-place-start="HV-NODE01"]').click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  assert((await dialog.innerText()).includes('HV-NODE01'),'the confirmation names the node');
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='startOn');i++){await f.page.waitForTimeout(100);}
  const so=f.planCalls.find(c=>c.body.action==='startOn');assert(so&&so.body.node==='HV-NODE01'&&so.body.vmIds[0]==='vm-a'&&so.body.confirm==='Wave 1',JSON.stringify(so&&so.body));
  await mpPick(f,'APP01');assert.equal(await f.page.locator('[data-mp-place-line="vm-b"]').count(),1,'a VM not cut over says where it starts');
  await f.page.locator('[data-mp-place="vm-b"]').click();await f.page.locator('#plDialog').waitFor({state:'visible'});
  await f.page.waitForFunction(()=>document.querySelector('#plList').textContent.includes('HV-NODE02'),null,{timeout:15000});
  assert((await f.page.locator('#plIntro').innerText()).includes('16.0 GB'),'the dialog says what the VM needs');
  assert((await f.page.locator('#plList').innerText()).includes('No room'),'a node without room says so');
  await f.page.locator('[data-pl-node="HV-NODE01"]').check();await f.page.locator('#plSave').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='setNode');i++){await f.page.waitForTimeout(100);}
  const sn=f.planCalls.find(c=>c.body.action==='setNode');assert(sn&&sn.body.node==='HV-NODE01'&&sn.body.vmIds[0]==='vm-b',JSON.stringify(sn&&sn.body));
 }finally{await f.close();}});
 await check('Migration plans: a VM can be given less memory or fewer processors on Hyper-V, with plain warnings, and starts with the memory that fits when no node has room',async()=>{const f=await fixture(browser);try{
  const nodes=[{name:'HV-NODE01',state:'Up',availableMB:8800,totalMB:131072,cpus:32,runningVMs:6,runningVCPUs:20,fits:false,why:'has 8.6 GB of memory free'},{name:'HV-NODE02',state:'Up',availableMB:5325,totalMB:131072,cpus:32,runningVMs:9,runningVCPUs:30,fits:false,why:'has 5.2 GB of memory free'}];
  const placement={checked:new Date().toISOString(),needMB:16384,needCPUs:4,planned:'HV-NODE02',chosen:'',canMove:true,storage:'CSV-Volume1',storageFree:2e12,nodes,others:[],fitMB:8192,fitNode:'HV-NODE01',fitWarn:'',fitDynamic:true,fitMinMB:4096,fitMaxMB:16384,why:'No node has room to start DC01 now (it needs 16.0 GB of memory), so the cutover did not start and nothing was changed. It would start on HV-NODE01 with 8.0 GB of memory.'};
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2,remoteHost:'hvcl01.example.com',node:'HV-NODE02'},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:0,failed:1},vms:[
   {id:'vm-a',name:'DC01',wave:1,state:'failed',seeded:true,failures:1,error:'no Hyper-V host has room to start the new VM: '+placement.why,placement},
   {id:'vm-b',name:'APP01',wave:1,state:'ready',seeded:true,failures:0}]}];
  f.plans.answers={sizeInfo:{ok:true,source:{memoryMB:16384,cpus:4},minMB:2048,minWhat:'Windows Server with the desktop',warnings:['It had 16.0 GB on VMware; programs that used that memory will page to disk.'],text:'8.0 GB of memory and 2 processors',dynamic:{minMB:4096,maxMB:16384,fixed:false}}};
  await goTool(f,'plans');await f.page.waitForFunction(()=>(document.querySelector('#mpPane')||{textContent:''}).textContent.includes('No Hyper-V host has room for DC01'),null,{timeout:15000});
  const smaller=f.page.locator('#mpPane [data-place-smaller]');assert.equal(await smaller.textContent(),'Start with less memory (8.0 GB fits)');assert((await smaller.getAttribute('class')).includes('primary-button'),'with no node to move to, starting smaller is the main fix');
  await smaller.click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});assert((await dialog.innerText()).includes('The VMware VM keeps its own size'));
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='startSmaller');i++){await f.page.waitForTimeout(100);}
  const ss=f.planCalls.find(c=>c.body.action==='startSmaller');assert(ss&&ss.body.size.memoryMB===8192&&ss.body.node==='HV-NODE01'&&ss.body.confirm==='Wave 1',JSON.stringify(ss&&ss.body));
  await f.page.waitForSelector('#migrateDialog',{state:'hidden'});
  const dynb=f.page.locator('#mpPane [data-place-dynamic]');assert.equal(await dynb.textContent(),'Turn on Dynamic Memory (starts with 8.0 GB)');
  await dynb.click();await dialog.waitFor({state:'visible'});assert((await dialog.innerText()).includes('up to 16.0 GB'),'the dialog says how far it may grow');
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&f.planCalls.filter(c=>c.body.action==='startSmaller').length<2;i++){await f.page.waitForTimeout(100);}
  const sd=f.planCalls.filter(c=>c.body.action==='startSmaller')[1];assert.deepEqual(sd&&sd.body.size,{memoryMB:8192,dynamic:true,minMB:4096,maxMB:16384},JSON.stringify(sd&&sd.body));
  await mpPick(f,'APP01');await f.page.locator('[data-mp-size="vm-b"]').click();await f.page.locator('#szDialog').waitFor({state:'visible'});
  await f.page.waitForFunction(()=>document.querySelector('#szSource').textContent.includes('On VMware: 16.0 GB'),null,{timeout:15000});
  assert.equal(await f.page.locator('#szMemory').inputValue(),'16','the form starts at the VMware size');
  assert(await f.page.locator('#szMin').isDisabled()&&await f.page.locator('#szMax').isDisabled(),'the range waits for Dynamic memory');
  await f.page.locator('#szMemory').fill('8');await f.page.locator('#szCpus').fill('2');await f.page.locator('#szDynamic').check();
  assert(!(await f.page.locator('#szMin').isDisabled()),'Dynamic memory opens its range');
  await f.page.waitForFunction(()=>document.querySelector('#szMax').placeholder.includes('16 (suggested)'),null,{timeout:15000});
  await f.page.locator('#szMin').fill('two');assert(await f.page.locator('#szSave').isDisabled(),'a minimum that is not a number cannot be saved');
  await f.page.locator('#szMin').fill('4');await f.page.locator('#szMax').fill('12');
  await f.page.waitForFunction(()=>document.querySelector('#szWarn').textContent.includes('will page to disk'),null,{timeout:15000});
  await f.page.locator('#szMemory').fill('eight');assert(await f.page.locator('#szSave').isDisabled(),'a size that is not a number cannot be saved');assert((await f.page.locator('#szWhy').innerText()).includes('Type the memory in GB'));
  await f.page.locator('#szMemory').fill('8');await f.page.locator('#szSave').click();await f.page.locator('#szDialog').waitFor({state:'hidden'});
  const set=f.planCalls.find(c=>c.body.action==='setSize');assert.deepEqual(set&&set.body.size,{memoryMB:8192,cpus:2,dynamic:true,minMB:4096,maxMB:12288},JSON.stringify(set&&set.body));
 }finally{await f.close();}});
 await check('Migration plans: Make room live migrates other VMs so a VM fits, or says plainly why it cannot',async()=>{const f=await fixture(browser);try{
  const nodes=[{name:'HV-NODE01',state:'Up',availableMB:30720,totalMB:131072,cpus:32,runningVMs:3,runningVCPUs:10,fits:false,why:'has 30.0 GB of memory free'},{name:'HV-NODE02',state:'Up',availableMB:61440,totalMB:131072,cpus:32,runningVMs:1,runningVCPUs:2,fits:false,why:'has 60.0 GB of memory free'}];
  const rebalance={node:'HV-NODE01',needMB:40960,hash:'abc123',moves:[{vm:'APP02',id:'a2',from:'HV-NODE01',to:'HV-NODE02',memoryMB:16384}],nodes:[{name:'HV-NODE01',beforeMB:30720,afterMB:47104},{name:'HV-NODE02',beforeMB:61440,afterMB:45056}],why:'Live migrating APP02 (16.0 GB) to HV-NODE02 frees enough memory on HV-NODE01 to start SQL01.'};
  const placement={checked:new Date().toISOString(),needMB:40960,planned:'HV-NODE01',chosen:'',canMove:false,nodes,others:[],rebalance,why:'No node has room to start SQL01 now (it needs 40.0 GB of memory), so the cutover did not start and nothing was changed.'};
  const short={checked:new Date().toISOString(),needMB:65536,planned:'HV-NODE01',chosen:'',canMove:true,nodes,others:[],rebalanceWhy:'Moving other VMs cannot make room: all the nodes together have 66.2 GB free and DB02 needs about 69.0 GB on one node.',why:'No node has room to start DB02 now.'};
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2,node:'HV-NODE01'},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:0,failed:2},vms:[
   {id:'vm-a',name:'SQL01',wave:1,state:'failed',seeded:true,failures:1,error:placement.why,placement},
   {id:'vm-b',name:'DB02',wave:1,state:'failed',seeded:true,failures:1,error:short.why,placement:short}]}];
  await goTool(f,'plans');await mpPick(f,'SQL01');await f.page.waitForFunction(()=>!!document.querySelector('#mpPane [data-place-rebalance]'),null,{timeout:15000});
  const mr=f.page.locator('#mpPane [data-place-rebalance]');assert.equal(await mr.textContent(),'Make room: move 1 VM, then cut over');assert((await mr.getAttribute('class')).includes('primary-button'),'Make room is the main fix');
  await mr.click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});const text=await dialog.innerText();
  assert(text.includes('APP02 (16.0 GB) from HV-NODE01 to HV-NODE02')&&text.includes('46.0 GB after'),'the dialog lists each move and the memory after it');
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='rebalance');i++){await f.page.waitForTimeout(100);}
  const rb=f.planCalls.find(c=>c.body.action==='rebalance');assert(rb&&rb.body.rebalanceHash==='abc123'&&rb.body.vmIds[0]==='vm-a'&&rb.body.confirm==='Wave 1',JSON.stringify(rb&&rb.body));
  await f.page.waitForSelector('#migrateDialog',{state:'hidden'});
  await mpPick(f,'DB02');await f.page.waitForFunction(()=>!!document.querySelector('#mpPane [data-place-rebal-why]'),null,{timeout:15000});
  assert((await f.page.locator('#mpPane [data-place-rebal-why]').textContent()).includes('all the nodes together have 66.2 GB free'),'it says plainly why moving VMs cannot help');
  assert.equal(await f.page.locator('#mpPane [data-place-rebalance]').count(),0,'no Make room button when it cannot work');
 }finally{await f.close();}});
 await check('Migration plans: Make room switches other Windows VMs to Dynamic Memory after a dialog that shows every change',async()=>{const f=await fixture(browser);try{
  const nodes=[{name:'HV-NODE01',state:'Up',availableMB:8192,totalMB:131072,cpus:32,runningVMs:4,runningVCPUs:12,fits:false,why:'has 8.0 GB of memory free'}];
  const dynamic={node:'HV-NODE01',needMB:57344,availableMB:8192,afterMB:57344,hash:'dyn123',why:'Switching APP02 (32.0 GB, starting with 16.0 GB) to Dynamic Memory frees about 16.0 GB on HV-NODE01.',
   changes:[{vm:'APP02',id:'a2',node:'HV-NODE01',os:'Windows Server 2022 Standard',memoryMB:32768,startupMB:16384,minMB:8192,maxMB:32768,gainMB:16384,guestMinMB:2048,chosen:true},{vm:'APP01',id:'a1',node:'HV-NODE01',os:'Windows Server 2019 Standard',memoryMB:65536,startupMB:32768,minMB:16384,maxMB:65536,gainMB:32768,guestMinMB:2048,chosen:true},{vm:'WEB01',id:'w1',node:'HV-NODE01',os:'Windows Server 2022 Standard',memoryMB:8192,startupMB:4096,minMB:2048,maxMB:8192,gainMB:4096,guestMinMB:2048}],
   left:[{vm:'SQL02',why:'SQL Server and Exchange manage their own memory, so they stay on fixed memory.'},{vm:'DC01',why:'Domain controllers stay on fixed memory.'}]};
  const placement={checked:new Date().toISOString(),needMB:53248,planned:'HV-NODE01',chosen:'',canMove:false,nodes,others:[],dynamic,rebalanceWhy:'Moving other VMs cannot make room: only one Hyper-V host could be read.',why:'No node has room to start SQL01 now.'};
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:0,failed:1},vms:[
   {id:'vm-a',name:'SQL01',wave:1,state:'failed',seeded:true,failures:1,error:placement.why,placement}]}];
  await goTool(f,'plans');await mpPick(f,'SQL01');await f.page.waitForFunction(()=>!!document.querySelector('#mpPane [data-place-dynamicmem]'),null,{timeout:15000});
  const b=f.page.locator('#mpPane [data-place-dynamicmem]');assert.equal(await b.textContent(),'Make room: switch 2 VMs to Dynamic Memory…');assert((await b.getAttribute('class')).includes('primary-button'),'it is the main fix when no moves can help');
  await b.click();const d=f.page.locator('#dmDialog');await d.waitFor({state:'visible'});
  const dt=await d.innerText();assert(dt.includes('SQL02: SQL Server and Exchange')||(await f.page.locator('#dmLeft').textContent()).includes('SQL02'),'it lists the VMs left as they are, with why');
  assert(dt.includes('shut down from inside Windows'),'it says each VM is restarted');
  assert.equal(await f.page.locator('[data-dm-pick="w1"]').isChecked(),false,'only the suggested VMs are ticked');
  assert((await f.page.locator('#dmTotal').textContent()).includes('These free 48.0 GB'),await f.page.locator('#dmTotal').textContent());
  await f.page.locator('[data-dm-pick="a1"]').uncheck();assert((await f.page.locator('#dmTotal').textContent()).includes('more is needed'),'too little says so');assert(await f.page.locator('#dmApply').isDisabled(),'and cannot be applied');
  await f.page.locator('[data-dm-pick="a1"]').check();await f.page.locator('[data-dm-start="a2"]').fill('12');assert(await f.page.locator('#dmApply').isEnabled());
  await f.page.locator('#dmApply').click();await f.page.locator('#migrateDialog').waitFor({state:'visible'});const mt=await f.page.locator('#migrateDialog').innerText();
  assert(mt.includes('APP02: now 32.0 GB fixed; starts with 12.0 GB'),mt);
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='dynamicMemory');i++){await f.page.waitForTimeout(100);}
  const call=f.planCalls.find(c=>c.body.action==='dynamicMemory');assert(call&&call.body.dynamicHash==='dyn123'&&call.body.confirm==='Wave 1'&&call.body.vmIds[0]==='vm-a',JSON.stringify(call&&call.body));
  assert.deepEqual(call.body.dynamic,[{id:'a2',startupMB:12288,minMB:8192},{id:'a1',startupMB:32768,minMB:16384}],JSON.stringify(call.body.dynamic));
 }finally{await f.close();}});
 await check('Migration plans: a VM can have its own plan settings, shown in its details with a way back to the plan',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p1',name:'Dental',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2,keepMac:true,startVms:true,fixUp:true,newIdentity:false},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:2,testing:0,scheduled:0,done:0,failed:0},vms:[
   {id:'vm-a',name:'DESK01',wave:1,state:'ready',seeded:true,failures:0,overrides:{newIdentity:true,syncMinutes:15}},
   {id:'vm-b',name:'SQL01',wave:1,state:'ready',seeded:true,failures:0}]}];
  await goTool(f,'plans');await mpPick(f,'DESK01');
  await f.page.waitForFunction(()=>(document.querySelector('#mpPane')||{textContent:''}).textContent.includes('Its own: Sync: every 15 min; Keep the old VM\'s BIOS UUID and serial number: off'),null,{timeout:15000});
  await f.page.locator('[data-mp-own="vm-a"]').click();await f.page.locator('#ovDialog').waitFor({state:'visible'});
  assert.equal(await f.page.locator('#ov_newIdentity').inputValue(),'off','the own value is shown');
  assert.equal(await f.page.locator('[data-ov-row="newIdentity"] .ov-tag').textContent(),'This VM');
  assert.equal(await f.page.locator('[data-ov-row="keepMac"] .ov-tag').textContent(),'Plan');
  assert((await f.page.locator('#ov_keepMac option[value=""]').textContent()).includes('As the plan (on)'),'the plan value is named');
  await f.page.locator('#ov_syncMinutes').selectOption('');await f.page.locator('#ov_keepMac').selectOption('off');await f.page.locator('#ovSave').click();
  await f.page.locator('#ovDialog').waitFor({state:'hidden'});
  const set=f.planCalls.find(c=>c.body.action==='overrides');assert(set,'saved');assert.deepEqual(set.body.vmIds,['vm-a']);assert.deepEqual(set.body.overrides,{keepMac:false,newIdentity:true},JSON.stringify(set.body));
  await mpPick(f,'SQL01');await f.page.waitForFunction(()=>(document.querySelector('#mpPane')||{textContent:''}).textContent.includes('As the plan'),null,{timeout:15000});
  await f.page.locator('[data-mp-own="vm-b"]').click();await f.page.locator('#ovDialog').waitFor({state:'visible'});await f.page.locator('#ovReset').click();await f.page.locator('#ovDialog').waitFor({state:'hidden'});
  const reset=f.planCalls.filter(c=>c.body.action==='overrides')[1];assert(reset&&reset.body.overrides===null&&reset.body.vmIds[0]==='vm-b',JSON.stringify(reset&&reset.body));
 }finally{await f.close();}});
 await check('Migration plans: a VM the cutover made but could not start says why and is used with one confirmation once it runs',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:0,failed:1},vms:[
   {id:'vm-a',name:'DESK01',wave:1,state:'failed',seeded:true,failures:1,error:'the disks are copied and the source VM is shut down, but the new VM was not created: Not enough memory in the system to start the virtual machine DESK01.',leftover:{found:new Date().toISOString(),id:'aaaaaaaa-1111-2222-3333-444444444444',name:'DESK01',host:'HV01',state:'Off',ours:true,canClean:true,fromCutover:true,adoptable:true,createError:"Hyper-V\\Start-VM : 'DESK01' failed to start. Not enough memory in the system to start the virtual machine DESK01 with ram size 16384 megabytes.",why:'The cutover made the new VM DESK01 on HV01, but HV01 did not have enough free memory to start it.',detail:'Everything else is done.'}}]}];
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('did not have enough free memory'),null,{timeout:15000});
  const text=await f.page.locator('#mpPane .mp-lo').innerText();
  assert(text.includes('The new VM was made but not finished')&&!text.includes('earlier cutover'),text);
  assert.equal(await f.page.locator('#mpPane .mp-err').count(),1,'the creation error shows once, not again under the row');
  assert.equal(await f.page.locator('#mpPane [data-lo-adopt]').getAttribute('class'),'primary-button','Use this VM is the main action');
  await f.page.locator('#mpPane [data-lo-adopt]').click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  await f.page.locator('#migrateConfirmInput').fill('DESK01');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='adoptLeftover');i++){await f.page.waitForTimeout(100);}
  const call=f.planCalls.find(c=>c.body.action==='adoptLeftover');assert(call&&call.body.vmIds[0]==='vm-a'&&call.body.confirm==='DESK01',JSON.stringify(call&&call.body));
 }finally{await f.close();}});
 await check('Migration plans: a VM whose copy round left a snapshot chain on vSphere needs attention, says why in its details and offers the fix',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:2,testing:0,scheduled:0,done:0,failed:0},vms:[
   {id:'vm-a',name:'SQL01',wave:1,state:'ready',seeded:true,failures:0,attention:'vSphere says the VM\'s disks need consolidation after the replication snapshot was removed, so the VM still has a snapshot chain. Consolidate the disks with Prepare source (Delete snapshots and consolidate), or Snapshots > Consolidate in vSphere, then copy again.',cbtUntrusted:'the last copy round left the VM with a snapshot chain'},
   {id:'vm-b',name:'APP02',wave:1,state:'ready',seeded:true,failures:0,attention:'The replication snapshot is still on the VM after the copy round (the operation timed out). The next copy round removes it first; if it stays, remove "Server Inventory and Migration Manager replication" in vSphere.'}]}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpRows tr[data-dp-id]');
  assert((await f.page.locator('#mpRows tr[data-dp-id]').filter({hasText:'SQL01'}).innerText()).includes('Needs attention'),'the row says it needs attention');
  assert(!(await f.page.locator('#mpRows').innerText()).includes('need consolidation'),'the full text stays in the details pane');
  const pane=await mpPick(f,'SQL01');await f.page.waitForSelector('#mpPane [data-mp-attention="vm-a"]');
  assert((await pane.innerText()).includes('need consolidation'),'the pane shows what is left');
  assert(await f.page.locator('#mpPane [data-err-fix="consolidate"]').count(),'the pane offers Consolidate the disks');
  await mpPick(f,'APP02');await f.page.waitForSelector('#mpPane [data-mp-attention="vm-b"]');
  await f.page.locator('#mpPane [data-err-fix="retry"]').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='sync');i++){await f.page.waitForTimeout(100);}
  const sc=f.planCalls.find(c=>c.body.action==='sync');assert(sc&&sc.body.vmIds&&sc.body.vmIds[0]==='vm-b','Copy again now syncs that VM: '+JSON.stringify(sc&&sc.body));
 }finally{await f.close();}});
 await check('Migration plans: a SQL Server whose old server fails its checks before the cutover says why, checks again and can cut over without the checks',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:0,failed:0},vms:[
   {id:'vm-a',name:'SQL01',wave:1,state:'ready',seeded:true,failures:0,roles:['sql'],gate:{checkedAt:new Date().toISOString(),computer:'SQL01',blocks:['MSSQLSERVER has databases that are not online: Dental (suspect). Check whether they are still needed before the move.'],notes:['MSSQLSERVER: full recovery model with no log backup in the last 24 hours for Dental.']}}]}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpRows tr[data-dp-id]');
  assert((await f.page.locator('#mpRows tr[data-dp-id]').filter({hasText:'SQL01'}).innerText()).includes('Checks failed'),'the row says the checks failed');
  assert(!(await f.page.locator('#mpRows').innerText()).includes('not online'),'the reason stays in the details pane');
  const pane=await mpPick(f,'SQL01');await f.page.waitForSelector('#mpPane [data-mp-gate="vm-a"]');
  assert((await pane.innerText()).includes('nothing was changed'),'the pane says nothing was changed');
  await f.page.locator('#mpPane [data-mp-gatecheck="vm-a"]').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='checkGate');i++){await f.page.waitForTimeout(100);}
  const gc=f.planCalls.find(c=>c.body.action==='checkGate');assert(gc&&gc.body.vmIds[0]==='vm-a',JSON.stringify(gc&&gc.body));
  await f.page.locator('#mpPane [data-mp-nochecks="vm-a"]').click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='cutoverNoChecks');i++){await f.page.waitForTimeout(100);}
  const nc=f.planCalls.find(c=>c.body.action==='cutoverNoChecks');assert(nc&&nc.body.vmIds[0]==='vm-a'&&nc.body.confirm==='Wave 1',JSON.stringify(nc&&nc.body));
 }finally{await f.close();}});
 await check('Migration plans: Reset change tracking and copy every block is offered in the details pane, confirmed, and says it is pending',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:0,failed:0},vms:[
   {id:'vm-a',name:'APP01',wave:1,state:'ready',seeded:true,failures:0}]}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpRows tr[data-dp-id]');
  await mpPick(f,'APP01');const btn=f.page.locator('#mpPane [data-mp-resetcbt="vm-a"]');await btn.waitFor();
  await btn.click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  assert((await dialog.innerText()).includes('reads every block'),'the dialog says what the reset does');
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='resetCBT');i++){await f.page.waitForTimeout(100);}
  const rc=f.planCalls.find(c=>c.body.action==='resetCBT');assert(rc&&rc.body.vmIds[0]==='vm-a'&&rc.body.confirm==='Wave 1',JSON.stringify(rc&&rc.body));
  f.plans.plans[0].vms[0].resetCbt=true;
  await f.page.waitForFunction(()=>{const b=document.querySelector('#mpPane [data-mp-resetbox="vm-a"]');return b&&b.textContent.includes('reset in the next round');},null,{timeout:15000});
 }finally{await f.close();}});
 await check('Migration plans: a rolled-back SQL Server shows its old server\'s checks after the rollback and can check again',async()=>{const f=await fixture(browser);try{
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-a',name:'SQL01',wave:1,state:'ready',seeded:true,failures:0,roles:['sql'],rolledBack:{at:new Date().toISOString(),message:'Rolled back.',newId:'4f6c',newName:'SQL01',host:'HV02',
    sourceCheck:{checkedAt:new Date().toISOString(),computer:'SQL01',blocks:['MSSQLSERVER has databases that are not online: Dental (suspect).']}}}]}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpRows tr[data-dp-id]');
  assert((await f.page.locator('#mpRows tr[data-dp-id]').filter({hasText:'SQL01'}).innerText()).includes('old server checks failed'),'the row says the old server failed its checks');
  await mpPick(f,'SQL01');await f.page.waitForSelector('#mpPane [data-mp-rb-source="vm-a"]');
  assert((await f.page.locator('#mpPane [data-mp-rb-source="vm-a"]').innerText()).includes('Dental'),'the pane lists what failed');
  await f.page.locator('#mpPane [data-mp-rbcheck="vm-a"]').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='checkSource');i++){await f.page.waitForTimeout(100);}
  const cs=f.planCalls.find(c=>c.body.action==='checkSource');assert(cs&&cs.body.vmIds[0]==='vm-a',JSON.stringify(cs&&cs.body));
 }finally{await f.close();}});
 await check('Migration plans: one VM pauses by itself, the whole plan says what it holds, and an overdue cutover says why with Resume and cut over now',async()=>{const f=await fixture(browser);try{
  const due=new Date(Date.now()-3600000).toISOString();
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:true,cutovers:1,pausedVMs:0,settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:2,testing:0,scheduled:1,done:0,failed:0},vms:[
   {id:'vm-a',name:'APP01',wave:1,state:'ready',seeded:true,failures:0,cutoverAt:due,cutoverBlocked:'Its cutover was due at 2026-12-01 01:00 and has not started: the whole plan Wave 1 is paused.'},
   {id:'vm-b',name:'APP02',wave:1,state:'ready',seeded:true,failures:0}]}];
  await goTool(f,'plans');await f.page.waitForFunction(()=>document.querySelector('#mpPane')&&document.querySelector('#mpPane').textContent.includes('has not started: the whole plan Wave 1 is paused'),null,{timeout:15000});
  assert((await f.page.locator('#mpRows tr[data-dp-id]').filter({hasText:'APP01'}).innerText()).includes('Cutover overdue'),'the overdue row says so in a few words');
  assert(!(await f.page.locator('#mpRows').innerText()).includes('has not started'),'the full reason stays in the details pane');
  assert((await f.page.locator('#mpRows tr[data-dp-id]').filter({hasText:'APP02'}).innerText()).includes('Paused with the plan'),'each row says the whole plan is paused');
  assert((await (await mpPick(f,'APP02')).innerText()).includes('Paused with the whole plan Wave 1'),'the pane says the whole plan is paused');await mpPick(f,'APP01');
  assert.equal(await f.page.locator('#mpPause').textContent(),'Resume the whole plan');
  await f.page.locator('#mpRows [data-mp-resumecut="vm-a"]').click();const dialog=f.page.locator('#migrateDialog');await dialog.waitFor({state:'visible'});
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='resumeCutover');i++){await f.page.waitForTimeout(100);}
  const rc=f.planCalls.find(c=>c.body.action==='resumeCutover');assert(rc&&rc.body.vmIds[0]==='vm-a'&&rc.body.confirm==='Wave 1',JSON.stringify(rc&&rc.body));
  f.plans.plans[0].paused=false;f.plans.plans[0].vms[1].paused=true;f.plans.plans[0].pausedVMs=1;delete f.plans.plans[0].vms[0].cutoverBlocked;
  await mpPick(f,'APP02');await f.page.waitForFunction(()=>document.querySelector('#mpPane').textContent.includes('Paused by itself'),null,{timeout:15000});
  assert((await f.page.locator('#mpPause').textContent()).includes('Pause the whole plan (2 VMs, 1 scheduled cutover)'),await f.page.locator('#mpPause').textContent());
  await mpPick(f,'APP01');await viaTask(f,'#mpPane [data-mp-pausevm="vm-a"]');for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='pauseVMs');i++){await f.page.waitForTimeout(100);}
  const pv=f.planCalls.find(c=>c.body.action==='pauseVMs');assert(pv&&pv.body.vmIds.length===1&&pv.body.vmIds[0]==='vm-a','Pause on a row pauses that VM only');
  await mpPick(f,'APP02');await viaTask(f,'#mpPane [data-mp-resumevm="vm-b"]');for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='resumeVMs');i++){await f.page.waitForTimeout(100);}
  await f.page.locator('#mpPause').click();await dialog.waitFor({state:'visible'});
  assert((await dialog.innerText()).includes('1 scheduled cutover'),'pausing the whole plan says it holds the scheduled cutover');
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='pause');i++){await f.page.waitForTimeout(100);}
  const pz=f.planCalls.find(c=>c.body.action==='pause');assert(pz&&pz.body.confirm==='Wave 1',JSON.stringify(pz&&pz.body));
 }finally{await f.close();}});
 await check('Migration plans: a CSV list ticks its VMs with their waves and copy methods, lists skipped rows with the reason, and saved defaults travel as a template file',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',summary:vmwareSummaryFixture(),inventorySerial:1});
  f.plans.answers={importList:{ok:true,list:{columns:['name','wave','method'],taken:2,skipped:2,rows:[{line:2,name:'APP01',id:'vm-app01',wave:1,ok:true},{line:3,name:'SQL01',id:'vm-sql01',wave:2,method:'offline',ok:true},{line:4,name:'LEGACY03',id:'vm-legacy03',ok:false,reason:'Blocked: Windows Server 2003 is not supported on Hyper-V.'},{line:5,name:'NOPE01',ok:false,reason:'Not found on vc01.example.com when it was last read. Check the name, or read vc01.example.com again in Discovery.'}]}}};
  await goTool(f,'plans');await f.page.waitForSelector('#mpNewButton');await f.page.locator('#mpNewButton').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('#mpPicker [data-mp-pick]').length>0,null,{timeout:15000});
  await f.page.locator('#mpListCheck').click();assert.equal(await f.page.locator('#mpListStatus').textContent(),'Choose the list with Browse first.');
  await f.page.locator('#mpListBox .path-pick-button').click();await f.page.waitForFunction(()=>document.querySelector('#mpListPath').value==='E:\\Lists\\wave-1.csv',null,{timeout:15000});
  assert(f.pickCalls.some(c=>c.kind==='file'&&c.filter==='csv'),'Browse asks for a CSV file');
  await f.page.locator('#mpListCheck').click();await f.page.waitForFunction(()=>/2 VMs from the list ticked/.test(document.querySelector('#mpListStatus').textContent),null,{timeout:15000});
  assert((await f.page.locator('#mpListStatus').textContent()).includes('in 2 waves, 1 copied at cutover. 2 rows skipped'));
  assert.equal(f.planCalls.find(c=>c.body.action==='importList').body.path,'E:\\Lists\\wave-1.csv');
  assert(await f.page.locator('#mpPicker [data-mp-pick="vm-app01"]').isChecked()&&await f.page.locator('#mpPicker [data-mp-pick="vm-sql01"]').isChecked(),'good rows tick their VMs');
  assert(await f.page.locator('#mpListSkipped').evaluate(d=>d.open&&!d.classList.contains('hidden')));
  const skipped=await f.page.locator('#mpListRows tr').evaluateAll(n=>n.map(r=>r.textContent));assert.equal(skipped.length,2);assert(skipped[0].includes('LEGACY03')&&skipped[0].includes('Windows Server 2003'),skipped[0]);
  assert.equal(await f.page.locator('#mpName').inputValue(),'wave-1','the plan is named after the list');
  await f.page.locator('#mpCreate').click();for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='create');i++){await f.page.waitForTimeout(100);}
  const create=f.planCalls.find(c=>c.body.action==='create').body;assert.deepEqual(create.vmIds.slice().sort(),['vm-app01','vm-sql01']);assert.deepEqual(create.waves,{'vm-app01':1,'vm-sql01':2});assert.deepEqual(create.methods,{'vm-sql01':'offline'});
  // Saved defaults: save to a file and open a template.
  await f.page.locator('#mpNewButton').click();await f.page.waitForSelector('#mpProfileImport');
  assert(await f.page.locator('#mpProfileExport').isDisabled(),'nothing to save until defaults are chosen');
  assert.equal(await f.page.locator('#mpListStatus').textContent(),'','a new plan starts without the last list');
  await f.page.locator('#mpProfileImport').click();await f.page.waitForFunction(()=>document.querySelector('#mpProfilePick')&&document.querySelector('#mpProfilePick').value==='Branch office',null,{timeout:15000});
  assert((await f.page.locator('#mpProfileStatus').textContent()).includes('Added Branch office'));
  await f.page.locator('#mpProfileExport').click();await f.page.waitForFunction(()=>/Saved Branch office as/.test(document.querySelector('#mpProfileStatus').textContent),null,{timeout:15000});
  const exp=f.profileCalls.find(c=>c.body.action==='export');assert.equal(exp.body.name,'Branch office');assert(!JSON.stringify(f.profileCalls).toLowerCase().includes('password'));
 }finally{await f.close();}});
 await check('Compression levels: Replicate servers, Send and New migration offer Fast, Normal and Best, off when compression is off',async()=>{const f=await fixture(browser);try{
  await goTool(f,'replicate');
  const levels=await f.page.locator('#rpCompressLevel option').evaluateAll(n=>n.map(o=>o.value));assert.deepEqual(levels,['','normal','best']);
  for(const [box,level] of [['#vmSendCompress','#vmSendCompressLevel'],['#rpCompress','#rpCompressLevel'],['#asJobCompress','#asJobCompressLevel']]){
   await f.page.evaluate(([b,l])=>{const c=document.querySelector(b);c.checked=false;c.dispatchEvent(new Event('change',{bubbles:true}));},[box,level]);
   assert(await f.page.locator(level).isDisabled(),level+' turns off with compression');
   await f.page.evaluate(([b])=>{const c=document.querySelector(b);c.checked=true;c.dispatchEvent(new Event('change',{bubbles:true}));},[box]);
   assert(!(await f.page.locator(level).isDisabled()),level+' turns on with compression');
  }
 }finally{await f.close();}});
 await check('Recovery points: the usable copy badge opens the points, tests and cutovers pick one, and a new VM can go back to its first start checkpoint',async()=>{const f=await fixture(browser);try{
  const at=m=>new Date(Date.now()-m*60000).toISOString();
  const pts=[{at:at(6),latest:true,seqs:[0]},{at:at(66),bytes:314572800,seqs:[1]},{at:at(126),bytes:209715200,seqs:[2]}];
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{syncMinutes:60,concurrency:2},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:1,failed:0},vms:[
   {id:'vm-app01',name:'APP01',wave:1,state:'ready',seeded:true,lastSync:at(5),lastMode:'changed',lastVia:'vddk',lastRead:1048576,lastWritten:1048576,lastSeconds:30,failures:0,points:pts,usableAt:pts[0].at},
   {id:'vm-web02',name:'WEB02',wave:1,state:'done',seeded:true,failures:0,hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',cutOver:at(30)}]}];
  f.state.targetCheckpoints=[{id:'tc1',vm:'WEB02',hyperVId:'4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a',checkpointId:'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee',name:'SIMM before first start',why:'first start',created:at(30),removeAfter:new Date(Date.now()+71*3600000).toISOString(),state:'kept'}];
  await vmwareConnected(f);
  await goTool(f,'plans');await f.page.waitForSelector('#mpPane [data-usable]');
  const badge=f.page.locator('#mpPane [data-usable]');const hhmm=new Date(pts[0].at);const p2=n=>(n<10?'0':'')+n;
  assert.equal(await badge.textContent(),'Usable copy from '+p2(hhmm.getHours())+':'+p2(hhmm.getMinutes())+'+2 earlier');
  await badge.click();await f.page.waitForSelector('#ptDialog[open]');
  assert.equal(await f.page.locator('#ptList [data-pt-point]').count(),3);
  await f.page.locator('#ptList [data-pt-point]').nth(1).check();
  await f.page.locator('#ptTest').click();await f.page.waitForFunction(()=>!document.querySelector('#ptDialog').open);
  const test=f.planCalls.find(c=>c.body.action==='test');assert(test&&test.body.point===pts[1].at&&test.body.vmIds[0]==='vm-app01',JSON.stringify(test&&test.body));
  await badge.click();await f.page.waitForSelector('#ptDialog[open]');await f.page.locator('#ptList [data-pt-point]').nth(2).check();
  await f.page.locator('#ptCut').click();await f.page.waitForSelector('#migrateDialog[open]');
  assert((await f.page.locator('#migrateDialogAlert').textContent()).includes('will not be on the new VM'),'a cutover to an earlier point says what is lost');
  await f.page.locator('#migrateConfirmInput').fill('Wave 1');await f.page.locator('#migrateConfirmButton').click();await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);
  const cut=f.planCalls.find(c=>c.body.action==='cutover');assert(cut&&cut.body.point===pts[2].at&&cut.body.confirm==='Wave 1'&&cut.body.at==='now',JSON.stringify(cut&&cut.body));
  // The cut-over VM keeps its first start checkpoint: Go back asks first, then sends the VM's name.
  const web=await mpPick(f,'WEB02');await web.locator('details.ac-details > summary').click();await web.locator('[data-tc-restore="tc1"]').waitFor();
  assert((await web.textContent()).includes('Checkpoint "Before first start (Server Inventory and Migration Manager)" kept until'));
  await web.locator('[data-tc-restore="tc1"]').click();await f.page.waitForSelector('#migrateDialog[open]');
  await f.page.locator('#migrateConfirmInput').fill('WEB02');await f.page.locator('#migrateConfirmButton').click();await f.page.waitForFunction(()=>!document.querySelector('#migrateDialog').open);
  const back=f.pointCalls.find(c=>c.path==='/api/target-checkpoints');assert(back&&back.body.action==='restore'&&back.body.confirm==='WEB02'&&back.body.id==='tc1',JSON.stringify(back));
  // All jobs and servers shows the same badge on the plan row.
  f.servers.rows=[{key:'plan:p1|vm-app01',kind:'plan',method:'Migration plan',name:'APP01',detail:'Plan Wave 1',plan:'p1',vm:'vm-app01',state:'insync',stateText:'In sync',percent:-1,lagSeconds:300,wave:1,actions:[],usableAt:pts[0].at,earlierPoints:2}];f.servers.summary={total:1,states:{insync:1},scheduled:0,methods:{}};
  await goTool(f,'servers');await f.page.waitForSelector('#tabServers [data-usable]');
  assert((await f.page.locator('#tabServers [data-usable]').textContent()).startsWith('Usable copy from '));
  // Help > Settings keeps the number of points and the checkpoint setting.
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();await f.page.waitForSelector('#settingsDialog[open]');
  assert.equal(await f.page.locator('#ptKeep').inputValue(),'8');assert(await f.page.locator('#ptCheckpoint').isChecked());
  await f.page.locator('#ptKeep').fill('12');await f.page.locator('#ptCpHours').fill('24');await f.page.locator('#ptSave').click();
  await f.page.waitForFunction(()=>document.querySelector('#ptStatus').textContent.startsWith('Saved'));
  const saved=f.pointCalls.find(c=>c.path==='/api/recovery-points'&&c.method==='POST');assert(saved&&saved.body.keep===12&&saved.body.checkpointHours===24&&saved.body.noCheckpoint===false,JSON.stringify(saved&&saved.body));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Migration plans: VMs are picked from the inventory, tiles filter the list, live progress shows speed and time left, and cutover needs selected in-sync VMs and the typed plan name',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',summary:vmwareSummaryFixture(),inventorySerial:1});
  await goTool(f,'plans');await f.page.waitForSelector('#mpNewButton');
  assert((await f.page.locator('[data-tool="plans"] .tool-works').textContent()).includes('this Hyper-V host or its failover cluster'));
  assert((await f.page.locator('#toolWorks-tabPlans').textContent()).includes('Pick this when'),'the pane says when to use it');
  await f.page.locator('#mpNewButton').click();await f.page.waitForFunction(()=>document.querySelectorAll('#mpPicker [data-mp-pick]').length>0,null,{timeout:15000});
  await f.page.locator('#mpCreate').click();assert.equal(await f.page.locator('#mpNewStatus').textContent(),'Name the plan.');
  await f.page.locator('#mpName').fill('Wave 1');await f.page.locator('#mpCreate').click();assert.equal(await f.page.locator('#mpNewStatus').textContent(),'Choose the VMs for the plan.');
  const enabled=await f.page.locator('#mpPicker [data-mp-pick]:not([disabled])').evaluateAll(n=>n.map(i=>i.getAttribute('data-mp-pick')));assert(enabled.length>0);
  await f.page.locator('#mpPicker [data-mp-pick="'+enabled[0]+'"]').check();
  await f.page.locator('#mpStartMode').selectOption('at');await f.page.locator('#mpStartAt').fill('2026-12-01T22:00');await f.page.locator('#mpBizMbps').fill('200');await f.page.locator('#mpTestSwitch').selectOption('Isolated');
  assert.equal(await f.page.locator('#mpRenameAfter').inputValue(),'0','the old VM is renamed once it checks out by default');await f.page.locator('#mpRenameAfter').selectOption('48');
  await f.page.locator('#mpCreate').click();await f.page.waitForFunction(()=>!document.querySelector('#mpDetail').classList.contains('hidden'),null,{timeout:15000});
  const created=f.planCalls.find(c=>c.body.action==='create');assert.deepEqual(created.body.vmIds,[enabled[0]]);assert.equal(created.body.settings.throttle.businessMbps,200);assert.equal(created.body.settings.throttle.businessStart,8);assert.equal(created.body.settings.testSwitch,'Isolated');assert.equal(created.body.settings.disconnectSource,true,'disconnecting the old VM is ticked by default');assert.equal(created.body.settings.keepSourceName,false,'renaming the old VM MIGRATED is ticked by default');assert.equal(created.body.settings.renameAfterHours,48,'the rollback window is sent');assert(created.body.settings.startAt.startsWith('2026-12-0'));assert.equal(created.token,'workspace-test');
  const now=new Date().toISOString();
  f.plans.plans[0]=Object.assign(f.plans.plans[0],{summary:{total:3,waiting:0,copying:1,ready:1,testing:0,scheduled:0,done:0,failed:1},vms:[
   {id:'vm-app01',name:'APP01',wave:1,state:'ready',seeded:true,lastSync:now,lastMode:'changed',lastVia:'vddk',lastTracked:1073741824,lastRead:1073741824,lastWritten:268435456,lastSeconds:95,nextSync:now,failures:0},
   {id:'vm-sql01',name:'SQL01',wave:1,state:'copying',seeded:false,live:{percent:40,bytesRead:42949672960,bytesPerSecond:104857600,secondsLeft:600,elapsed:400},failures:0},
   {id:'vm-web01',name:'WEB01',wave:2,state:'failed',seeded:true,error:'<b>datastore unreachable</b>',failures:2,lastMode:'full',lastVia:'export',lastRead:96636764160,lastWritten:4294967296,lastSeconds:2040,lastWhy:'Hard disk 1: changed block tracking could not answer (FileFault); this usually means vSphere reset tracking (a storage move, a restore, or tracking turned off and on), so the disk is read in full once'}]});
  await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr').length===3,null,{timeout:15000});
  await mpPick(f,'SQL01');
  assert((await f.page.locator('#tabPlans .mp-body').textContent()).includes('Seeding 40%'));assert((await f.page.locator('#mpPane .mp-progress-text').textContent()).includes('100 MB/s · 10 min left'));
  await mpPick(f,'WEB01');assert.equal(await f.page.locator('#mpPane .mp-err').textContent(),'<b>datastore unreachable</b>','errors are text, not markup');
  await mpPick(f,'SQL01');
  // After a cutover's copy reaches 100% the row says it verifies, then creates the VM: never a frozen 100%.
  f.plans.plans[0].vms[1]=Object.assign({},f.plans.plans[0].vms[1],{state:'cutting',live:{cutover:true,percent:100,phase:'verify',verifyPercent:37,bytesRead:2899102924,bytesPerSecond:1000,elapsed:600}});
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('Cutting over: verifying the copy 37%'),null,{timeout:15000});
  assert(!(await f.page.locator('#mpPane .mp-progress-text').textContent()).includes('/s'),'no falling average speed while verifying');
  f.plans.plans[0].vms[1].live=Object.assign({},f.plans.plans[0].vms[1].live,{verifyPercent:38,verifyBytes:38*1073741824,verifyTotalBytes:100*1073741824,verifyBytesPerSecond:250*1048576,verifySecondsLeft:254});
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('Cutting over: verifying the copy 38%'),null,{timeout:15000});
  assert.equal(await f.page.locator('#mpPane .mp-progress-text').textContent(),'38.0 GB of 100 GB checked · 250 MB/s · about 4 min left · 10 min so far','the cutover\'s verify shows bytes checked, its own speed and time left');
  assert.equal(await f.page.locator('#mpPane .mp-bar.verify').count(),1,'the verify bar is marked as a read-back');
  f.plans.plans[0].vms[1].live=Object.assign({},f.plans.plans[0].vms[1].live,{phase:'create'});
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('Cutting over: creating the new VM'),null,{timeout:15000});
  assert.equal(await f.page.locator('#mpPane .mp-bar.busy').count(),1,'creating shows a moving bar');
  // Removing a round's snapshot shows vSphere's percentage, not a copy frozen at 100%.
  f.plans.plans[0].vms[1]=Object.assign({},f.plans.plans[0].vms[1],{state:'copying',live:{percent:100,phase:'cleanup',stagePercent:-1,bytesRead:1000,elapsed:300}});
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('removing the replication snapshot'),null,{timeout:15000});
  assert.equal(await f.page.locator('#mpPane .mp-bar.busy').count(),1,'a moving bar until vSphere reports');
  f.plans.plans[0].vms[1].live=Object.assign({},f.plans.plans[0].vms[1].live,{stagePercent:64});
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('removing the replication snapshot 64%'),null,{timeout:15000});
  assert.equal(await f.page.locator('#mpPane .mp-bar.busy').count(),0);
  f.plans.plans[0].vms[1]=Object.assign({},f.plans.plans[0].vms[1],{state:'copying',live:{percent:40,bytesRead:42949672960,bytesPerSecond:104857600,secondsLeft:600,elapsed:400}});
  await f.page.waitForFunction(()=>document.querySelector('#tabPlans .mp-body').textContent.includes('Seeding 40%'),null,{timeout:15000});
  // Each row says how its last round read the disks, and why a full read happened.
  assert.equal(await f.page.locator('#mpRows .dp-read.good').count(),1);assert.equal(await f.page.locator('#mpRows .dp-read.warning').count(),1);
  await mpPick(f,'APP01');const reads=await f.page.locator('#mpPane .mp-read').allTextContents();await mpPick(f,'WEB01');reads.push(...await f.page.locator('#mpPane .mp-read').allTextContents());
  assert(reads[0].startsWith('Changed blocks through VDDK')&&reads[0].includes('1.0 GB changed, 1.0 GB read, 256 MB written in 2 min'),reads[0]);
  assert(reads[1].startsWith('Full read')&&!reads[1].includes('changed,'),reads[1]);
  assert((await f.page.locator('#mpPane .mp-why').textContent()).includes('reset tracking'),'a full read says why');
  assert((await f.page.locator('#mpAdvice').textContent()).startsWith('1 VM(s) failed'));
  await f.page.locator('#mpSummary [data-mp-filter="failed"]').click();await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr').length===1);assert.equal(await f.page.locator('#mpSummary [data-mp-filter="failed"]').getAttribute('aria-pressed'),'true');
  await f.page.locator('#mpFilterBar [data-mp-filter]').click();await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr').length===3);
  assert(await f.page.locator('#mpCutOpen').isDisabled(),'nothing selected, nothing to cut over');
  await f.page.locator('[data-mp-row="vm-sql01"]').check();await mpCutForm(f);assert.equal(await f.page.locator('#mpCutWhy').textContent(),'SQL01 has not finished its first copy yet.');assert(await f.page.locator('#mpCutNow').isDisabled());
  assert.deepEqual(await inlineActionForms(f.page),[],'cutover options open in their own window');await mpCutForm(f,false);
  await f.page.locator('[data-mp-row="vm-sql01"]').uncheck();await f.page.locator('[data-mp-row="vm-app01"]').check();await mpCutForm(f);assert((await f.page.locator('#mpCutWhy').textContent()).startsWith('Type the plan name'));
  await f.page.locator('#mpConfirm').fill('wave 1');assert(!await f.page.locator('#mpCutNow').isDisabled());assert(await f.page.locator('#mpCutSchedule').isDisabled(),'schedule needs a time');
  await f.page.locator('#mpCutAt').fill('2026-12-05T23:30');await f.page.locator('#mpCutSchedule').click();
  await f.page.waitForFunction(()=>document.querySelector('#mpConfirm').value===''&&!document.querySelector('#mpCutForm').open,null,{timeout:15000});
  const cut=f.planCalls.find(c=>c.body.action==='cutover');assert.deepEqual(cut.body.vmIds,['vm-app01']);assert.equal(cut.body.confirm,'wave 1');assert(cut.body.at.startsWith('2026-12-0'));
  await mpPick(f,'APP01');await viaTask(f,'#mpPane [data-mp-test="vm-app01"]');
  for(let i=0;i<50&&!f.planCalls.some(c=>c.body.action==='test');i++){await new Promise(r=>setTimeout(r,100));}
  assert.deepEqual(f.planCalls.find(c=>c.body.action==='test').body.vmIds,['vm-app01']);
  for(const size of [{width:784,height:522},{width:1008,height:690}]){await f.page.setViewportSize(size);
   const small=await f.page.evaluate(()=>Array.from(document.querySelectorAll('#tabPlans *')).filter(e=>e.offsetParent&&e.childNodes.length&&Array.from(e.childNodes).some(n=>n.nodeType===3&&n.nodeValue.trim())&&parseFloat(getComputedStyle(e).fontSize)<10.5).map(e=>e.className+':'+e.textContent.slice(0,30)));assert.deepEqual(small,[],'plans text below 10.5px at '+size.width);
   assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),'plans overflow at '+size.width);
   await f.page.locator('#mpCutOpen').scrollIntoViewIfNeeded();assert(await f.page.locator('#mpCutOpen').isVisible());}
  await mpPick(f,'WEB01');f.plans.plans[0].vms[2].error='Datastore DS-NL-02 could not be reached; the next round retries in 10 minutes.';await f.page.waitForFunction(()=>document.querySelector('#mpPane .mp-err').textContent.startsWith('Datastore'),null,{timeout:15000});
  assert.equal(await f.page.locator('[data-mp-eject]').count(),0,'no eject button for an unrelated failure');
  // A missing ISO stopped vSphere's export: one button turns Eject on for the plan and copies the VM again.
  f.plans.plans[0].settings=Object.assign({},f.plans.plans[0].settings,{ejectMedia:false});
  f.plans.plans[0].vms[2].error='Hard disk 1: the server answered 500 Internal Server Error; reading the snapshot through vSphere\'s export also failed: File [DS-NL-02] ISO Files/old.iso was not found. The VM\'s CD/DVD drive 1 ([DS-NL-02] ISO Files/old.iso) names an image file, and vSphere\'s export fails when that file no longer exists. Tick Eject CD/DVD and floppy images (New migration\'s Review, the migration plan\'s settings or Move VMs), then copy again.';
  await f.page.waitForSelector('[data-mp-eject="vm-web01"]',{timeout:15000});const before=f.planCalls.length;await f.page.locator('[data-mp-eject="vm-web01"]').click();
  for(let i=0;i<100&&f.planCalls.slice(before).filter(c=>c.body.action==='update'||c.body.action==='sync').length<2;i++){await new Promise(r=>setTimeout(r,50));}
  {const calls=f.planCalls.slice(before);const up=calls.find(c=>c.body.action==='update'),sy=calls.find(c=>c.body.action==='sync');assert(up&&up.body.settings.ejectMedia===true,'the plan turns Eject on');assert(sy&&sy.body.vmIds.join()==='vm-web01','and copies the VM again');}
  f.plans.plans[0].vms[2].error='Datastore DS-NL-02 could not be reached; the next round retries in 10 minutes.';
  if(!f.errors.length&&!f.dialogs.length){await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('.mp-body').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:out+'/migration-plans.png'});}
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Help > Settings chooses the VDDK folder: Browse, a refused folder stays unsaved with the reason, a signed one is saved, and Turn off clears it',async()=>{const f=await fixture(browser);try{
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();
  await f.page.waitForFunction(()=>/^Off\./.test(document.querySelector('#vddkStatus').textContent));
  assert(await f.page.locator('#vddkSettings button.path-pick-button').isVisible(),'the folder has a Browse button');
  assert(/license does not let this application include VDDK/.test(await f.page.locator('#vddkSettings').textContent()));
  await f.page.locator('#vddkFolder').fill('C:\\Bad');await f.page.locator('#vddkSave').click();
  await f.page.waitForFunction(()=>/signature is not valid/.test(document.querySelector('#vddkStatus').textContent));
  assert(await f.page.locator('#vddkStatus.error').isVisible());
  await f.page.locator('#vddkFolder').fill('C:\\VDDK\\vix-disklib-8.0.3');await f.page.locator('#vddkSave').click();
  await f.page.waitForFunction(()=>/^Saved\. VDDK 8\.0\.3/.test(document.querySelector('#vddkStatus').textContent));
  await f.page.locator('#vddkOff').click();await f.page.waitForFunction(()=>document.querySelector('#vddkFolder').value==='');
  assert.deepEqual(f.vddkCalls,[{folder:'C:\\Bad'},{folder:'C:\\VDDK\\vix-disklib-8.0.3'},{folder:''}]);
  await f.page.setViewportSize({width:1008,height:690});
  assert(await f.page.evaluate(()=>{const d=document.querySelector('#settingsDialog');const r=d.getBoundingClientRect();return r.bottom<=innerHeight&&d.scrollHeight<=d.clientHeight+2||getComputedStyle(d).overflowY!=='visible';}),'Settings scrolls instead of clipping at 1024x768');
  await f.page.locator('#settingsClose').click();assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Help > Settings lines up its boxes: every box of a row starts at the same height and is the same width, whatever its label says',async()=>{const f=await fixture(browser);try{
  const defaults={schema:1,reservePercent:10,reserveGB:50,stopPercent:5,stopGB:20,growthPercent:10,growthMinGB:4,maxCopies:4,maxPerDatastore:2,maxPerSourceHost:2,maxPerTarget:2,maxRunningPerSourceHost:1,maxRunningPerDatastore:1,bandwidth:{limitMbps:0,businessMbps:0,businessStart:0,businessEnd:0}};
  f.state.production={settings:defaults,defaults:defaults,holds:[],active:[],running:0,limit:'no limit'};
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();await f.page.waitForSelector('#settingsDialog[open]');
  for(const size of [{width:1008,height:690},{width:1350,height:690},{width:1904,height:1000}]){await f.page.setViewportSize(size);await f.page.waitForTimeout(200);
   // Each line of each grid: the boxes' tops and widths.
   const rows=await f.page.evaluate(()=>{const out=[];for(const g of document.querySelectorAll('#settingsDialog .set-grid')){const lines={};for(const c of g.children){const b=c.querySelector('input,select');if(!b){continue;}const r=b.getBoundingClientRect(),k=Math.round(c.getBoundingClientRect().top);(lines[k]=lines[k]||[]).push({id:b.id,top:r.top,width:r.width});}for(const k of Object.keys(lines)){if(lines[k].length>1){out.push(lines[k]);}}}return out;});
   assert(rows.length>=4,'Settings has rows of boxes at '+size.width+': '+rows.length);
   for(const line of rows){const tops=line.map(x=>x.top),widths=line.map(x=>x.width);assert(Math.max(...tops)-Math.min(...tops)<=1,'boxes '+line.map(x=>x.id).join(', ')+' start at '+tops.map(Math.round).join(', ')+' at '+size.width);assert(Math.max(...widths)-Math.min(...widths)<=2,'boxes '+line.map(x=>x.id).join(', ')+' are '+widths.map(Math.round).join(', ')+' px wide at '+size.width);}
   for(const id of ['pgReservePct','pgReserveGB','pgGrowthPct','pgGrowthGB','pgBizStart','pgBizEnd','ptKeep']){assert(await f.page.locator('#'+id).isVisible(),id+' shows');}
   await f.page.locator('#pgSettings').scrollIntoViewIfNeeded();if(size.width===1904){await f.page.screenshot({path:out+'/settings-aligned-'+size.width+'.png'});}
   const apart=await apartControls(f.page);assert.deepEqual(apart,[],'Settings at '+size.width+': '+apart.join('; '));}
  await f.page.locator('#settingsClose').click();assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Help > Settings protects production: free space kept, the stop level, copy caps and this computer\'s bandwidth; a copy that waits says why in a banner and in its plan row',async()=>{const f=await fixture(browser);try{
  const defaults={schema:1,reservePercent:10,reserveGB:50,stopPercent:5,stopGB:20,growthPercent:10,growthMinGB:4,maxCopies:4,maxPerDatastore:2,maxPerSourceHost:2,maxPerTarget:2,maxRunningPerSourceHost:1,maxRunningPerDatastore:1,bandwidth:{limitMbps:0,businessMbps:0,businessStart:0,businessEnd:0}};
  f.state.production={settings:defaults,defaults:defaults,holds:[],active:[],running:0,limit:'no limit'};
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();
  await f.page.waitForFunction(()=>document.querySelector('#pgReserveGB').value==='50');
  assert.equal(await f.page.locator('#pgMaxCopies').inputValue(),'4');assert.equal(await f.page.locator('#pgPerDs').inputValue(),'2');assert.equal(await f.page.locator('#pgRunHost').inputValue(),'1');assert.equal(await f.page.locator('#pgRunDs').inputValue(),'1');
  assert(/Nothing is waiting/.test(await f.page.locator('#pgHolds').textContent()));
  // A stop level above the reserve is refused inline and nothing changes.
  await f.page.locator('#pgStopPct').fill('20');await f.page.locator('#pgSave').click();
  await f.page.waitForFunction(()=>/must not be above/.test(document.querySelector('#pgStatus').textContent));assert(await f.page.locator('#pgStatus.error').isVisible());
  await f.page.locator('#pgDefaultsButton').click();assert.equal(await f.page.locator('#pgStopPct').inputValue(),'5');
  await f.page.locator('#pgReserveGB').fill('100');await f.page.locator('#pgPerHost').selectOption('1');await f.page.locator('#pgRunDs').selectOption('0');await f.page.locator('#pgBizMbps').fill('200');await f.page.locator('#pgOffMbps').fill('800');await f.page.locator('#pgBizStart').selectOption('8');await f.page.locator('#pgBizEnd').selectOption('18');
  await f.page.locator('#pgSave').click();await f.page.waitForFunction(()=>/^Saved\./.test(document.querySelector('#pgStatus').textContent));
  const saved=f.productionCalls[f.productionCalls.length-1];
  assert.equal(saved.reserveGB,100);assert.equal(saved.maxPerSourceHost,1);assert.equal(saved.maxRunningPerSourceHost,1);assert.equal(saved.maxRunningPerDatastore,0);assert.deepEqual(saved.bandwidth,{businessMbps:200,limitMbps:800,businessStart:8,businessEnd:18});
  await f.page.locator('#pgOffMbps').fill('fast');await f.page.locator('#pgSave').click();assert(/whole numbers/.test(await f.page.locator('#pgStatus').textContent()));
  await f.page.locator('#settingsClose').click();
  // A copy waits for space: the banner over the tools says why and opens the settings.
  f.state.production=Object.assign({},f.state.production,{holds:[{owner:'SQL01',kind:'space',reason:'Waiting for space on datastore DS-SQL: 80 GB of 1 TB is free, and 102 GB is kept free for production (Help > Settings). It tries again when space allows.',since:new Date().toISOString()}]});
  await goTool(f,'plans');await f.page.waitForFunction(()=>!document.querySelector('#pgBanner').classList.contains('hidden'),null,{timeout:15000});
  const banner=await f.page.locator('#pgBannerText').textContent();assert(/1 copy waits for free space/.test(banner)&&/DS-SQL/.test(banner),banner);
  await f.page.locator('#pgBannerOpen').click();assert(await f.page.locator('#settingsDialog').isVisible());
  await f.page.waitForFunction(()=>/Waiting for space: SQL01/.test(document.querySelector('#pgHolds').textContent));
  await f.page.locator('#settingsClose').click();
  // A plan VM held for space shows the reason, not an error.
  f.plans.plans=[{id:'p1',name:'Wave 1',server:'vc01.example.com',created:new Date().toISOString(),paused:false,settings:{syncMinutes:60,concurrency:2,throttle:{},waves:[{wave:1,concurrency:1,throttle:{limitMbps:100,businessMbps:0,businessStart:8,businessEnd:18}}]},throttle:'no limit',summary:{total:1,waiting:0,copying:0,ready:1,testing:0,scheduled:0,done:0,failed:0},vms:[{id:'vm-sql01',name:'SQL01',wave:1,state:'ready',seeded:true,failures:0,held:'Waiting for space on datastore DS-SQL.'}]}];
  await f.page.waitForFunction(()=>/Waiting for space on datastore DS-SQL/.test((document.querySelector('#tabPlans .mp-body')||{}).textContent||''),null,{timeout:15000});
  assert(!/mp-err/.test(await f.page.locator('#mpRows').innerHTML()),'a held VM is not shown as an error');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Help > Settings opts in to the Test update channel: Stable by default, ticking offers the test build, unticking goes back to Stable',async()=>{const f=await fixture(browser);try{
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();
  // While no test builds are offered the option is not shown at all.
  assert(await f.page.locator('#updateChannelSettings').isHidden(),'the Test channel option is hidden while test builds are not offered');
  f.state.update={...f.state.update,testChannelOffered:true};await f.page.waitForFunction(()=>!document.querySelector('#updateChannelSettings').classList.contains('hidden'));
  assert(!(await f.page.locator('#updateTestChannel').isChecked()),'Stable is the default');
  assert(/stable release is offered in its place/.test(await f.page.locator('#updateChannelSettings').textContent()),'the setting explains returning to stable');
  await f.page.locator('#updateTestChannel').check();
  await f.page.waitForFunction(()=>/^Saved\. Test channel/.test(document.querySelector('#updateChannelStatus').textContent));
  assert(/3\.3\.0-test\.2/.test(await f.page.locator('#updateChannelStatus').textContent()));
  assert(await f.page.locator('#updateBanner').isVisible(),'the update bar offers the test build');
  assert(/Test build available/.test(await f.page.locator('#updateTitle').textContent()));
  await f.page.locator('#updateTestChannel').uncheck();
  await f.page.waitForFunction(()=>/^Saved\. Stable channel/.test(document.querySelector('#updateChannelStatus').textContent));
  assert(!(await f.page.locator('#updateBanner').isVisible()),'Stable again hides the test build');
  assert.deepEqual(f.channelCalls,[{channel:'test'},{channel:'stable'}]);
  await f.page.locator('#settingsClose').click();
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpAbout').click();
  assert(/Update channel: Stable/.test(await f.page.locator('#aboutChannel').textContent()));
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Times use one format: local 12-hour by default on every tool, 24-hour after Help > Settings, and an agent\'s UTC times are shown in local time',async()=>{const f=await fixture(browser);try{
  f.state.ui={schema:1,confirmStyle:'typed'};
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',summary:vmwareSummaryFixture(),inventorySerial:1});
  const iso=(h,m)=>{const d=new Date();d.setHours(h,m,0,0);return d.toISOString();};
  const row=o=>Object.assign({percent:-1,lagSeconds:-1,wave:1,actions:['sync','pause','wave'],detail:'Plan Wave 1',reason:'',kind:'plan',method:'Migration plan',plan:'p1'},o);
  const utc=new Date(iso(23,5)),hh=String(utc.getUTCHours()).padStart(2,'0'),mm=String(utc.getUTCMinutes()).padStart(2,'0');
  f.servers.rows=[row({key:'plan:p1|vm-0',vm:'vm-0',name:'DC01',state:'cutover',stateText:'Cut over',lastSync:iso(23,3)}),row({key:'plan:p1|vm-1',vm:'vm-1',name:'WEB01',state:'failed',stateText:'Failed',lastSync:iso(9,7),nextSync:iso(9,22),reason:'The round failed; it tries again at '+hh+':'+mm+' UTC.'})];
  f.servers.summary={total:2,states:{cutover:1,failed:1},scheduled:0,methods:{}};
  // What a time of day looks like when it is not the chosen format.
  const raw=()=>f.page.evaluate(()=>{const bad=[],w=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);let n;
   while((n=w.nextNode())){const p=n.parentElement;if(!p||p.closest('pre,textarea,.log-view,script,style,[hidden]')||!p.getClientRects().length){continue;}const t=n.textContent;
    let m=/\b\d{4}-\d\d-\d\d[ T]\d\d:\d\d(?::\d\d)?(?!\s*[AP]M)(?![\d:])/.exec(t)||/\b\d{1,2}:\d\d(?::\d\d)? UTC\b/.exec(t)||/\b\d{1,2}\/\d{1,2}\/\d{4},/.exec(t);
    if(m){bad.push(t.trim().slice(0,120));}}return bad;});
  // The fixture opened in 24-hour; wait for the state without a choice (12-hour) to arrive before looking.
  await goTool(f,'servers');await f.page.waitForFunction(()=>{const r=document.querySelector('#asRows tr[data-as-key="plan:p1|vm-0"]');return r&&/11:03 PM/.test(r.textContent);},null,{timeout:15000});
  const migration=await f.page.locator('#migrationNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool')));
  const discovery=await f.page.locator('#discoveryNav [data-tool]').evaluateAll(n=>n.map(x=>x.getAttribute('data-tool')));
  for(const id of [...discovery,...migration]){await goTool(f,id);await f.page.waitForTimeout(150);const bad=await raw();assert.deepEqual(bad,[],id+' shows a time outside the chosen format: '+bad.join(' | '));}
  await goTool(f,'servers');await f.page.waitForSelector('#asRows tr[data-as-key="plan:p1|vm-0"]');
  const lastCopy=async()=>(await f.page.locator('#asRows tr[data-as-key="plan:p1|vm-0"]').textContent());
  assert(/11:03 PM/.test(await lastCopy()),'12-hour by default: '+await lastCopy());
  await asPick(f,'plan:p1|vm-1');
  assert(/9:07 AM/.test(await f.page.locator('#asRows tr[data-as-key="plan:p1|vm-1"]').textContent()));
  assert(/11:05 PM/.test(await f.page.locator('#asPane').textContent()),'the agent\'s UTC time is shown in local time: '+await f.page.locator('#asPane').textContent());
  // Help > Settings: 24-hour.
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();
  assert.equal(await f.page.locator('#timeFormatSelect').inputValue(),'12','12-hour is the default');
  await f.page.locator('#timeFormatSelect').selectOption('24');await f.page.waitForFunction(()=>/Saved\. Times now show as \d\d:\d\d\./.test(document.querySelector('#settingsStatus').textContent));
  assert.deepEqual(f.uiCalls,[{timeFormat:'24'}]);assert.equal(f.state.ui.timeFormat,'24');assert.equal(f.state.ui.confirmStyle,'typed','the confirmation style is kept');
  await f.page.locator('#settingsClose').click();
  await f.page.waitForFunction(()=>/23:03/.test(document.querySelector('#asRows tr[data-as-key="plan:p1|vm-0"]').textContent),null,{timeout:15000});
  assert(!/PM/.test(await lastCopy()));
  assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
 await check('Confirmations follow Help > Settings: a tick box by default, a dialog, the typed name, or none, and every request still carries the name it confirms',async()=>{const f=await fixture(browser);try{
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',summary:vmwareSummaryFixture(),inventorySerial:1});
  // Settings: saved through /api/ui-settings, the radio buttons follow the state.
  await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();assert(await f.page.locator('#settingsDialog').isVisible());
  assert.equal(await f.page.locator('#cfmStyleSelect').inputValue(),'typed','the saved style is shown');
  await f.page.locator('#cfmStyleSelect').selectOption('tick');await f.page.waitForFunction(()=>/Saved\. Confirmations now: Tick a box/.test(document.querySelector('#settingsStatus').textContent));
  assert.deepEqual(f.uiCalls,[{confirmStyle:'tick'}]);assert.equal(f.state.ui.confirmStyle,'tick');
  await f.page.screenshot({path:out+'/confirm-settings-1440x1000.png'});await f.page.locator('#settingsClose').click();
  // A plan with one VM ready to cut over.
  await goTool(f,'plans');await f.page.waitForSelector('#mpNewButton');await f.page.locator('#mpNewButton').click();await f.page.waitForFunction(()=>document.querySelectorAll('#mpPicker [data-mp-pick]:not([disabled])').length>0,null,{timeout:15000});
  const id=await f.page.locator('#mpPicker [data-mp-pick]:not([disabled])').first().getAttribute('data-mp-pick');await f.page.locator('#mpPicker [data-mp-pick="'+id+'"]').check();
  await f.page.locator('#mpName').fill('Wave 1');await f.page.locator('#mpCreate').click();await f.page.waitForFunction(()=>!document.querySelector('#mpDetail').classList.contains('hidden'),null,{timeout:15000});
  f.plans.plans[0]=Object.assign(f.plans.plans[0],{summary:{total:2,waiting:0,copying:0,ready:2,testing:0,scheduled:0,done:0,failed:0},vms:[{id:'vm-app01',name:'APP01',wave:1,state:'ready',seeded:true,failures:0},{id:'vm-web01',name:'WEB01',wave:1,state:'ready',seeded:true,failures:0}]});
  await f.page.waitForFunction(()=>document.querySelectorAll('#mpRows tr').length===2,null,{timeout:15000});
  // Tick box: no name to type, the box says what happens and is cleared when the selection changes.
  await f.page.locator('[data-mp-row="vm-app01"]').check();await mpCutForm(f);
  assert(!await f.page.locator('#mpConfirm').isVisible(),'no plan name to type');assert(await f.page.locator('#mpConfirmTick').isVisible());
  assert((await f.page.locator('label:has(#mpConfirmTick)').textContent()).includes('shut down and cut over'));
  for(const size of [{width:1008,height:690},{width:1350,height:690},{width:1904,height:1000}]){await f.page.setViewportSize(size);await f.page.waitForTimeout(100);await f.page.locator('#mpCutNow').scrollIntoViewIfNeeded();await f.page.screenshot({path:out+'/plans-cutover-'+size.width+'.png'});const apart=await apartControls(f.page);assert.deepEqual(apart,[],'Migration plans cutover at '+size.width+': '+apart.join('; '));}
  await f.page.setViewportSize({width:1440,height:1000});
  assert.equal(await f.page.locator('#mpCutWhy').textContent(),'Tick "I understand" to cut over the selected VMs.');assert(await f.page.locator('#mpCutNow').isDisabled());
  await f.page.locator('#mpConfirmTick').check();assert(!await f.page.locator('#mpCutNow').isDisabled());
  await f.page.locator('#mpCutNow').scrollIntoViewIfNeeded();await f.page.screenshot({path:out+'/confirm-tick-1440x1000.png'});
  await mpCutForm(f,false);await f.page.locator('[data-mp-row="vm-web01"]').check();await mpCutForm(f);assert(!await f.page.locator('#mpConfirmTick').isChecked(),'a tick given for other VMs is cleared');assert(await f.page.locator('#mpCutNow').isDisabled());
  await mpCutForm(f,false);await f.page.locator('[data-mp-row="vm-web01"]').uncheck();await mpCutForm(f);await f.page.locator('#mpConfirmTick').check();await f.page.locator('#mpCutNow').click();
  for(let i=0;i<100&&!f.planCalls.some(c=>c.body.action==='cutover');i++){await new Promise(r=>setTimeout(r,50));}
  {const cut=f.planCalls.find(c=>c.body.action==='cutover');assert.deepEqual(cut.body.vmIds,['vm-app01']);assert.equal(cut.body.confirm,'Wave 1','the request still names the plan');}
  await f.page.waitForFunction(()=>!document.querySelector('#mpConfirmTick').checked&&!document.querySelector('#mpCutForm').open,null,{timeout:15000});
  // Delete opens its dialog with a tick box instead of a name.
  await f.page.locator('#mpDelete').click();assert(await f.page.locator('#migrateDialog').isVisible());assert(!await f.page.locator('#migrateConfirmInput').isVisible());
  assert.equal(await f.page.locator('#migrateConfirmTickLabel').textContent(),'I understand the plan Wave 1 is deleted and its schedules stop');assert(await f.page.locator('#migrateConfirmButton').isDisabled());
  await f.page.locator('#migrateConfirmTick').check();assert(!await f.page.locator('#migrateConfirmButton').isDisabled());await f.page.locator('#migrateDialogCancel').click();
  assert(!f.planCalls.some(c=>c.body.action==='delete'),'Cancel changes nothing');
  // Dialog: the button is on at once and asks in a dialog first; Cancel sends nothing.
  f.state.ui={schema:1,confirmStyle:'prompt'};await f.page.waitForFunction(()=>!document.querySelector('#mpConfirmTick').offsetParent,null,{timeout:15000});
  await f.page.locator('[data-mp-row="vm-app01"]').check();await mpCutForm(f);await f.page.waitForFunction(()=>!document.querySelector('#mpCutNow').disabled,null,{timeout:15000});
  await f.page.locator('#mpCutNow').click();assert(await f.page.locator('#cfmDialog').isVisible());assert.equal(await f.page.locator('#cfmDialogTitle').textContent(),'Cut over 1 VM');assert(/shut down now/.test(await f.page.locator('#cfmDialogText').textContent()));
  await f.page.locator('#cfmDialogCancel').click();await new Promise(r=>setTimeout(r,300));assert.equal(f.planCalls.filter(c=>c.body.action==='cutover').length,1,'Cancel sends nothing');
  await f.page.locator('#mpCutNow').click();await f.page.locator('#cfmDialogGo').click();
  for(let i=0;i<100&&f.planCalls.filter(c=>c.body.action==='cutover').length<2;i++){await new Promise(r=>setTimeout(r,50));}
  assert.equal(f.planCalls.filter(c=>c.body.action==='cutover').pop().body.confirm,'Wave 1');
  await f.page.waitForFunction(()=>!document.querySelector('#mpCutForm').open,null,{timeout:15000});
  await f.page.locator('#mpDelete').click();assert(!await f.page.locator('#migrateConfirmTickRow').isVisible());assert(!await f.page.locator('#migrateConfirmButton').isDisabled(),'the dialog itself is the confirmation');await f.page.locator('#migrateDialogCancel').click();
  // Typed: the old behaviour.
  f.state.ui={schema:1,confirmStyle:'typed',timeFormat:'24'};
  await f.page.locator('[data-mp-row="vm-app01"]').check();await mpCutStyle(f,()=>!!document.querySelector('#mpConfirm').offsetParent);assert((await f.page.locator('#mpCutWhy').textContent()).startsWith('Type the plan name'));
  // Don't ask: Delete runs at once with the plan name.
  await mpCutForm(f,false);f.state.ui={schema:1,confirmStyle:'none'};await mpCutStyle(f,()=>!document.querySelector('#mpConfirm').offsetParent&&!document.querySelector('#mpConfirmTick').offsetParent);await mpCutForm(f,false);
  await f.page.locator('#mpDelete').click();
  for(let i=0;i<100&&!f.planCalls.some(c=>c.body.action==='delete');i++){await new Promise(r=>setTimeout(r,50));}
  assert(!await f.page.locator('#migrateDialog').isVisible());assert.equal(f.planCalls.find(c=>c.body.action==='delete').body.confirm,'Wave 1');
  for(const size of [{width:1008,height:690}]){await f.page.setViewportSize(size);await f.page.locator('#helpMenuButton').click();await f.page.locator('#helpSettings').click();
   assert(await f.page.evaluate(()=>{const d=document.querySelector('#settingsDialog').getBoundingClientRect();return d.bottom<=innerHeight&&d.right<=innerWidth;}),'Settings fits at 1024x768');await f.page.locator('#settingsClose').click();}
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Move SQL databases: both servers are read, each database shows its suggested way with the reason, a changed way is marked Set by you, Start sends the plan confirmed, and a plan lists every database with its track and actions',async()=>{const f=await fixture(browser);try{
  await goTool(f,'sqlmove');await f.page.waitForSelector('#sqDbRows [data-sq-db="Sales"]');
  assert.equal(await f.page.locator('[data-sq-method="Sales"]').inputValue(),'logship');
  assert.equal(await f.page.locator('[data-sq-method="Archive"]').inputValue(),'backup');
  assert.equal(await f.page.locator('[data-sq-method="Orders"]').inputValue(),'dag');
  assert(await f.page.locator('[data-sq-method="Archive"] option[value="logship"]').isDisabled(),'log shipping is off for a simple recovery database');
  assert.equal(await f.page.locator('#sqDbRows [data-sq-db="master"]').count(),0,'system databases cannot be ticked');
  assert.match(await f.page.locator('#sqOffTitle').textContent(),/1 database cannot move/);
  assert.equal(await f.page.locator('#sqBackup').inputValue(),'\\\\OLDSQL\\E$\\Backup\\SIMM');
  assert(await f.page.locator('#sqStart').isDisabled(),'Start waits for databases');
  await f.page.locator('[data-sq-pick="Sales"]').check();await f.page.locator('[data-sq-pick="Orders"]').check();
  await f.page.locator('[data-sq-method="Orders"]').selectOption('logship');
  assert.match(await f.page.locator('#sqDbRows [data-sq-db="Orders"] .sq-tag').textContent(),/Set by you/);
  assert.match(await f.page.locator('#sqDbRows [data-sq-db="Sales"] .sq-tag').textContent(),/Suggested/);
  assert.match(await f.page.locator('#sqPickCount').textContent(),/2 databases chosen/);
  await f.page.locator('#sqCheck').click();await f.page.waitForSelector('.sq-finding');
  assert.match(await f.page.locator('#sqFindings').textContent(),/Compatibility level 110/);
  await f.page.locator('#sqName').fill('Sales to NEWSQL');
  await f.page.locator('#sqConfirm').fill('Sales to NEWSQL');
  await f.page.locator('#sqStart').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('[data-sq-plan]').length===2);
  const create=f.sqlCalls.find(c=>c.action==='create');
  assert.equal(create.body.confirm,'Sales to NEWSQL');
  assert.deepEqual(create.body.databases.map(d=>d.name+':'+d.method),['Sales:logship','Orders:logship']);
  assert.equal(create.body.objects.logins,true);assert.equal(create.body.objects.disableSourceJobs,true);
  assert.equal(create.body.backupPath,'\\\\OLDSQL\\E$\\Backup\\SIMM');
  for(const c of f.sqlCalls){assert(!JSON.stringify(c.body).includes('"password"'),'no password field is sent');}
  // The first plan: tracks, a long error folded, and cutover confirmed by the tick.
  const plan=f.page.locator('[data-sq-plan="q1"]');
  assert.equal(await plan.locator('.vm-track').count(),2);
  assert.match(await plan.textContent(),/In sync/);
  // A database is one line; clicking it shows its step, error and facts in the pane.
  const dbRow=plan.locator('tr[data-dp-id="q1|Payroll"]');
  assert((await dbRow.boundingBox()).height<=48,'a database is one line');
  await dbRow.locator('td').nth(1).click();
  await f.page.waitForFunction(()=>/Payroll/.test(document.querySelector('#sqPane .dp-title').textContent));
  assert.match(await f.page.locator('#sqPane').textContent(),/How it moves/);
  assert(await plan.locator('[data-sq-act="cutover"]').isDisabled(),'Cut over waits for ticked databases');
  await plan.locator('[data-sq-row="q1"][data-sq-dbname="Payroll"]').check();
  await plan.locator('[data-sq-act="cutover"]').click();await f.page.waitForFunction(()=>document.querySelector('#sqCutForm').open);
  assert.deepEqual(await inlineActionForms(f.page),[],'the cutover options open in their own window');
  assert(await f.page.locator('#sqCutRun').isDisabled(),'the window waits for the confirmation');assert.match(await f.page.locator('#sqCutWho').textContent(),/Payroll/);
  await f.page.locator('#sqCutConfirm').fill('1');await f.page.locator('#sqCutRun').click();await f.page.waitForFunction(()=>!document.querySelector('#sqCutForm').open);
  await f.page.waitForFunction(()=>/Cutting over/.test(document.querySelector('[data-sq-plan="q1"]').textContent));
  const cut=f.sqlCalls.find(c=>c.action==='action'&&c.body.action==='cutover');
  assert.deepEqual(cut.body.names,['Payroll']);assert.equal(cut.body.confirm,'1');
  assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
 await check('Move a domain controller: both servers are read, every setting of the new DC is suggested with its reason, a changed one is marked Set by you, Save sends the settings, and a plan shows its phases with the next one confirmed by the plan name',async()=>{const f=await fixture(browser);try{
  await goTool(f,'dcmove');await f.page.waitForSelector('[data-dc-plan="d1"]');
  const plan=f.page.locator('[data-dc-plan="d1"]');
  assert.match(await plan.textContent(),/DC01 to DC03/);
  assert(await plan.locator('[data-dc-act="run"][data-dc-phase="build"]').isDisabled(),'build is done');
  assert(!(await plan.locator('[data-dc-act="run"][data-dc-phase="cutover"]').isDisabled()),'moving the roles is next');
  assert(await plan.locator('[data-dc-act="run"][data-dc-phase="retire"]').isDisabled(),'retire waits');
  assert.equal(await plan.locator('[data-dc-pass]').count(),0,'no password is asked for: the account and DSRM are held');
  await plan.locator('[data-dc-act="run"][data-dc-phase="cutover"]').click();
  await f.page.locator('#migrateConfirmInput').fill('HQ DC refresh');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>/Running/.test(document.querySelector('[data-dc-plan="d1"]').textContent));
  const run=f.dcCalls.find(c=>c.action==='run');assert.equal(run.body.confirm,'HQ DC refresh');assert.equal(run.body.phase,'cutover');
  assert(await plan.locator('[data-dc-act="stop"]').isEnabled(),'Stop is offered while a step runs');
  // A new plan.
  await f.page.locator('#dcSrc').fill('DC01');await f.page.locator('#dcDst').fill('DC03');
  await f.page.locator('#dcRead').click();await f.page.waitForSelector('#dcRest:not(.hidden)');
  assert.equal(await f.page.locator('#dcSite').inputValue(),'HQ');
  assert.equal(await f.page.locator('#dcReplFrom').inputValue(),'dc01.corp.example.com');
  assert(await f.page.locator('#dcInstallDns').isChecked()&&await f.page.locator('#dcGc').isChecked());
  assert(await f.page.locator('[data-dc-role="pdc"]').isChecked()&&!(await f.page.locator('[data-dc-role="schema"]').isChecked()));
  assert(await f.page.locator('#dcIpTakeover').isChecked());
  assert.match(await f.page.locator('#dcIpNote').textContent(),/typed in/);
  assert.match(await f.page.locator('[data-dc-tag="site"]').textContent(),/Suggested/);
  assert.match(await f.page.locator('[data-dc-why="site"]').textContent(),/site HQ/);
  assert.match(await f.page.locator('#dcFacts').textContent(),/FSMO roles on it: PDC emulator, RID master, Infrastructure master/);
  assert(await f.page.locator('#dcJoin').isHidden(),'no join account for a domain-joined server');
  await f.page.locator('#dcSite').selectOption('Branch');
  assert.match(await f.page.locator('[data-dc-tag="site"]').textContent(),/Set by you/);
  await f.page.locator('#dcSpareAddr').fill('10.0.0.250');
  await f.page.locator('#dcSave').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('[data-dc-plan]').length===2);
  const save=f.dcCalls.find(c=>c.action==='save');
  assert.equal(save.body.settings.site,'Branch');assert.equal(save.body.settings.suggested.site,false);assert.equal(save.body.settings.suggested.installDns,true);
  assert.equal(save.body.settings.oldNewAddress,'10.0.0.250');assert.deepEqual(save.body.settings.moveRoles,['pdc','rid','infrastructure']);
  assert.equal(save.body.name,'DC01 to DC03');
  for(const c of f.dcCalls){assert(!JSON.stringify(c.body).match(/"password":"[^"]/),'no password is sent with the current sign-in');}
  assert.deepEqual(f.errors,[]);
 }finally{await f.close();}});
  await check('Alerts: add an e-mail and a Teams channel, a rule per event and plan, quiet hours that hold without moving anything, secrets never come back, Send test saves first and says what happened, and the OAuth sign-in waits for the browser',async()=>{const f=await fixture(browser);try{
  await goTool(f,'alerts');
  await f.page.waitForSelector('#alChannels .empty-state, #alChannels .nw-empty, #alChannels');
  assert.equal(await f.page.locator('#alEnabled').isChecked(),false,'alerts start off');
  await f.page.locator('[data-al-add="smtp"]').click();
  // Channels and rules are one line each; the picked one is edited in the pane under the lists.
  const alRow=async(tb,i)=>{await f.page.locator('#'+tb+' tr[data-dp-id]').nth(i).locator('td').first().click();await f.page.waitForFunction(([t,n])=>{const r=document.querySelectorAll('#'+t+' tr[data-dp-id]')[n];return r&&r.classList.contains('dp-selected');},[tb,i]);};
  const mail=f.page.locator('#alPane [data-al-ch]');assert.equal(await f.page.locator('#alChannels tr[data-dp-id]').count(),1);
  assert.equal(await mail.locator('input[type=text]').nth(1).inputValue(),'smtp.office365.com','Microsoft 365 is filled in');
  assert(/Sign in with Microsoft/.test(await mail.textContent()),'Microsoft 365 suggests its own sign-in');
  assert(/http:\/\/localhost/.test(await mail.textContent()),'the redirect to register is shown');
  // Gmail with an app password.
  await mail.locator('select').first().selectOption('gmail');
  const mail2=f.page.locator('#alPane [data-al-ch]');
  assert.equal(await mail2.locator('select').nth(2).inputValue(),'password');
  await mail2.locator('label:has-text("Account") input').fill('alerts@example.com');
  await mail2.locator('[data-al-secret="password"]').fill('app pass 1234');
  await mail2.locator('label:has-text("From") input').first().fill('alerts@example.com');
  await mail2.locator('label:has-text("To (separate") input').fill('ops@example.com, noc@example.com');
  assert.equal(await f.page.locator('#alEnabled').isChecked(),true,'adding the first channel turns alerts on with a rule');
  assert.equal(await f.page.locator('#alRules tr[data-dp-id]').count(),1);await alRow('alRules',0);
  const rule=f.page.locator('#alPane [data-al-rule]');assert.equal(await rule.count(),1);
  assert.equal(await rule.locator('label:has-text("Cutover failed") input').isChecked(),true);
  assert.equal(await rule.locator('label:has-text("Problem cleared") input').isChecked(),false);
  for(const tr of await f.page.locator('#tabAlerts .al-rows tbody tr').all()){assert((await tr.boundingBox()).height<=40,'one line: '+await tr.textContent());}
  await alRow('alChannels',0);
  // Quiet hours: the fields stay in place and turn on.
  const before=await mail2.boundingBox();
  assert.equal(await mail2.locator('input[type=time]').first().isDisabled(),true);
  await mail2.locator('label:has-text("Hold alerts during quiet hours") input').check();
  const after=await mail2.boundingBox();assert.equal(Math.round(before.height),Math.round(after.height),'ticking quiet hours adds no row');
  assert.equal(await mail2.locator('input[type=time]').first().isDisabled(),false);
  await mail2.locator('label:has-text("Sat") input').check();
  // A Teams channel goes into the one rule; the rule is narrowed to a plan.
  await f.page.locator('[data-al-add="teams"]').click();
  const teams=f.page.locator('#alPane [data-al-ch]');
  await teams.locator('[data-al-secret="url"]').fill('https://contoso.webhook.office.com/webhookb2/token-123');await alRow('alRules',0);
  assert.equal(await rule.locator('label:has-text("Teams") input').isChecked(),true,'the new channel joins the only rule');
  await rule.locator('label:has-text("Fabrikam") input').check();
  await rule.locator('label:has-text("name contains") input').fill('FAB-');
  assert(/not saved/.test(await f.page.locator('#alStatus').textContent()));
  await f.page.locator('#alSave').click();
  await f.page.waitForFunction(()=>/^On/.test(document.querySelector('#alStatus').textContent));
  const save=f.alerts.calls.filter(c=>c.path==='/api/alerts/save').pop().body;
  assert.equal(save.enabled,true);assert.equal(save.channels[0].secrets.password,'app pass 1234');assert.deepEqual(save.channels[0].to,['ops@example.com','noc@example.com']);
  assert.deepEqual(save.channels[0].quiet,{enabled:true,start:'22:00',end:'07:00',days:[6],urgent:true});
  assert.equal(save.channels[1].secrets.url,'https://contoso.webhook.office.com/webhookb2/token-123');
  assert.deepEqual(save.rules[0].plans,['p2']);assert.equal(save.rules[0].match,'FAB-');assert.equal(save.rules[0].channels.length,2);
  // Secrets are never shown again.
  await alRow('alChannels',0);assert.equal(await f.page.locator('[data-al-secret="password"]').inputValue(),'');
  assert(/Saved/.test(await f.page.locator('[data-al-secret="password"]').getAttribute('placeholder')));
  await alRow('alChannels',1);assert(/contoso\.webhook\.office\.com\/…/.test(await f.page.locator('#alPane').textContent()),'only the webhook host is shown');
  assert(!/token-123/.test(await f.page.content()),'the webhook token is not in the page');
  // Send test: sent, then a failure explained inline and in the list.
  await alRow('alChannels',0);await f.page.locator('#alPane [data-al-test]').click();
  await f.page.waitForFunction(()=>/Test sent/.test(document.querySelector('#alPane [data-al-ch-status]').textContent));
  f.alerts.testFail['Teams 2']='the webhook answered 404 Not Found. The webhook may have been removed; make a new one and paste its address.';
  await alRow('alChannels',1);await f.page.locator('#alPane [data-al-test]').click();
  await f.page.waitForFunction(()=>/404/.test(document.querySelector('#alPane [data-al-ch-status]').textContent));
  assert.equal(await f.page.locator('#alChannels tr[data-dp-id]').nth(1).locator('td').nth(3).textContent(),'Test failed','the row says it in two words');assert.equal(await f.page.locator('#alChannels tr[data-dp-id]').nth(0).locator('td').nth(3).textContent(),'Test sent');
  assert(/Failed/.test(await f.page.locator('#alHistory').textContent())&&/Sent/.test(await f.page.locator('#alHistory').textContent()));
  if(process.env.SIMM_README_SHOTS){await f.page.evaluate(()=>{document.querySelector('#tabAlerts .al-body').scrollTop=0;});}await readmeShot(f,'alerts.png');
  // A change and Send test: the test saves first.
  await f.page.locator('#alRepeat').fill('30');
  const saves=f.alerts.calls.filter(c=>c.path==='/api/alerts/save').length;
  await alRow('alChannels',0);await f.page.locator('#alPane [data-al-test]').click();
  await f.page.waitForFunction(()=>/Test sent/.test(document.querySelector('#alPane [data-al-ch-status]').textContent));
  assert.equal(f.alerts.calls.filter(c=>c.path==='/api/alerts/save').length,saves+1,'Send test saved the change first');
  assert.equal(f.alerts.calls.filter(c=>c.path==='/api/alerts/save').pop().body.repeatMinutes,30);
  // Microsoft 365 OAuth: start, wait, stop.
  // A change made while a save is on its way stays in the form, unsaved.
  f.alerts.saveDelay=700;await f.page.locator('#alRepeat').fill('45');await f.page.locator('#alSave').click();
  await f.page.locator('[data-al-ch]').first().locator('select').first().selectOption('m365');
  await f.page.waitForFunction(()=>/not saved/.test(document.querySelector('#alStatus').textContent)&&!document.querySelector('#alSave').disabled);
  f.alerts.saveDelay=0;
  assert.equal(await f.page.locator('[data-al-ch]').first().locator('select').first().inputValue(),'m365','the change made during the save is kept');
  await f.page.locator('[data-al-ch]').first().locator('label:has-text("client) ID") input').fill('11111111-2222-3333-4444-555555555555');
  await f.page.locator('[data-al-oauth]').click();
  await f.page.waitForFunction(()=>/Waiting for the sign-in/.test(document.querySelector('[data-al-oauth-status]').textContent));
  assert.equal(await f.page.locator('[data-al-oauth]').textContent(),'Stop the sign-in');
  await f.page.locator('[data-al-oauth]').click();
  await f.page.waitForFunction(()=>/stopped/.test(document.querySelector('[data-al-oauth-status]').textContent));
  // A refused save is explained beside Save.
  await f.page.locator('[data-al-ch]').first().locator('label:has-text("From") input').first().fill('nope');
  await f.page.locator('#alSave').click();
  await f.page.waitForFunction(()=>/sender's e-mail address/.test(document.querySelector('#alStatus').textContent));
  assert.equal(await f.page.locator('#alertsBadge').textContent(),'Check','a channel that cannot send shows on the tool');
  await layoutAt(f,'Alerts');
 }finally{await f.close();}});
 await check('Backups and identity: Acronis sign-in, coverage with expected and actual, the add-to-plan fix confirmed first, first-backup check and an identity map that explains duplicate records',async()=>{const f=await fixture(browser);try{
  const vm={key:'rb-1',name:'APP01',newName:'APP01',cutoverAt:'2026-11-28T22:00:00Z',hostname:'app01.corp.example.com',ips:['10.0.0.11/24'],macs:['00:50:56:AA:BB:11'],biosSerial:'VMware-42 10 aa bb'};
  const check=(id,status,expected,actual)=>({id,title:id==='backup.coverage'?'Backup coverage':'One record per machine',target:'APP01',status,expected,actual,evidence:['Acronis: APP01 (VMware VM) in Gold servers, last success 2026-11-28 23:00']});
  f.backups.view={ok:true,settings:{server:'https://eu2-cloud.example.com',clientId:'client-1',kept:true},signedIn:true,reading:false,readAt:'2026-11-29T09:00:00Z',counts:{vms:1,resources:12,plans:3,rmmDevices:2},
   coverage:[{vm,matches:[],sourceCover:[{resourceId:'r-vmw',resourceName:'APP01',via:'VMware VM',planId:'p-gold',planName:'Gold servers',enabled:true,lastSuccess:'2026-11-28T23:00:00Z'}],newCover:[],problems:['The new Hyper-V VM is in no enabled plan.'],fixes:[{id:'backup.addtoplan',planId:'p-gold',planName:'Gold servers',resourceId:'r-hv',resourceName:'APP01',text:'Add the Hyper-V VM APP01 to Gold servers, the plan its old VMware VM was in.'}],check:check('backup.coverage','fail','In an enabled plan with a backup after the cutover','In no enabled plan')}],
   identity:[{vm,entries:[{source:'Acronis',name:'APP01',kind:'VMware VM',by:'name',role:'old',seen:'2026-11-28T23:00:00Z'},{source:'Acronis',name:'APP01',kind:'Hyper-V VM',by:'name',role:'new'},{source:'RMM',name:'APP01',kind:'device',by:'BIOS serial',role:'old',seen:'2026-11-28T21:00:00Z'},{source:'RMM',name:'APP01',kind:'device',by:'MAC',role:'new',seen:'2026-11-29T08:00:00Z'}],notes:['Acronis lists the VM twice: APP01 is the old VMware VM record, whose backups stopped at the cutover.'],check:check('identity.duplicates','warn','One record per machine','2 in Acronis, 2 in the RMM')}],
   firstRuns:[{key:'rb-1',name:'APP01',cutoverAt:'2026-11-28T22:00:00Z',due:'2026-11-29T08:00:00Z'}],rmm:{file:'C:\\Exports\\devices.csv',importedAt:'2026-11-29T08:30:00Z',columns:['Device Name']},fixing:false};
  await goTool(f,'backups');
  await f.page.waitForSelector('[data-bk-item="rb-1"]');
  assert.equal(await f.page.locator('#bkServer').inputValue(),'https://eu2-cloud.example.com');
  assert.equal(await f.page.locator('#bkSecret').inputValue(),'','the secret is never sent to the page');
  const item=f.page.locator('[data-bk-item="rb-1"]');
  // One line per VM: state, a few words and the fix; the rest is in the details pane.
  assert(/Fail/.test(await item.locator('.mp-chip').first().textContent()));
  assert(/Not in a plan/.test(await item.textContent()),'the row says what is wrong in a few words');
  assert(!/In no enabled plan/.test(await item.textContent()),'the full text stays out of the row');
  assert((await item.boundingBox()).height<=44,'a VM is one line');
  const pane=f.page.locator('#bkPane');
  assert(/In an enabled plan/.test(await pane.textContent())&&/In no enabled plan/.test(await pane.textContent()),'expected and actual are shown in the details');
  assert(/Gold servers/.test(await pane.locator('.bk-cover table').textContent()));
  assert(/Checks 2026-11-29/.test(await pane.locator('.bk-first').textContent()),'the first-backup check is scheduled');
  assert.equal(await f.page.locator('#backupsBadge').textContent(),'1 unprotected');
  // The fix asks first, then sends the plan, the resource and the confirmation.
  await item.locator('[data-bk-fix]').click();
  await f.page.waitForSelector('#migrateDialog[open]');
  assert(/Apply the Acronis plan Gold servers/.test(await f.page.locator('#migrateDialogText').textContent()),'the preview steps are shown before approval');
  await f.page.locator('#migrateConfirmInput').fill('APP01');await f.page.locator('#migrateConfirmButton').click();
  await f.page.waitForFunction(()=>!document.querySelector('[data-bk-fix]'));
  const fixes=f.backups.calls.filter(c=>c.path==='/api/backups/fix');assert.deepEqual(fixes[0].body,{key:'rb-1',planId:'p-gold',resourceId:'r-hv'},'the fix is previewed first and changes nothing');assert.deepEqual(fixes[1].body,{key:'rb-1',planId:'p-gold',resourceId:'r-hv',hash:'h-rb-1',confirm:'APP01'},'the approved fix is re-posted with the preview hash');
  await f.page.waitForFunction(()=>/Added APP01/.test(document.querySelector('#bkNotes').textContent));
  assert(/4 records/.test(await f.page.locator('[data-bk-id="rb-1"]').textContent()),'the row counts the records');
  const id=f.page.locator('#bkPane');
  assert(/00:50:56:AA:BB:11/.test(await id.textContent())&&/255\.255\.255\.0/.test(await id.textContent()),'MACs and full masks are shown');
  assert(/Old \(before the cutover\)/.test(await id.textContent())&&/New \(after the cutover\)/.test(await id.textContent()));
  assert(/lists the VM twice/.test(await id.textContent()));
  // Reading sends the typed secret once and clears it from the page.
  await f.page.locator('#bkSecret').fill('s3cret');await f.page.locator('#bkRead').click();
  await f.page.waitForFunction(()=>document.querySelector('#bkSecret').value==='');
  const conn=f.backups.calls.find(c=>c.path==='/api/backups/connect');assert.equal(conn.body.secret,'s3cret');assert.equal(conn.body.keep,true);
  // An RMM export is read from the chosen path.
  await f.page.locator('#bkRmmPath').fill('C:\\Exports\\devices.csv');await f.page.locator('#bkRmmImport').click();
  for(let i=0;i<50&&!f.backups.calls.find(c=>c.path==='/api/backups/rmm');i++){await f.page.waitForTimeout(50);}assert.equal(f.backups.calls.find(c=>c.path==='/api/backups/rmm').body.path,'C:\\Exports\\devices.csv');
  await layoutAt(f,'Backups and identity');
 }finally{await f.close();}});
 await check('Recorded hosts: a host removed from vCenter keeps its record, filters, details and delete, and Build Hyper-V hosts drafts from it',async()=>{const f=await fixture(browser);try{
  const nics=[0,1,2,3].map(i=>({device:'vmnic'+i,mac:'00:50:56:a1:04:0'+i,speedMb:10000,switch:i<2?'vSwitch0':'vSwitch1',driver:'ixgben'}));
  const gone={key:'vsphere|vc.example.com|host|esx04.example.com',kind:'host',platform:'vsphere',server:'vc.example.com',serverType:'vCenter Server',cluster:'Prod',name:'esx04.example.com',status:'removed',why:'Not listed by the read of vc.example.com on 2026-11-30 09:00; last seen 2026-11-24 10:00.',firstSeen:'2026-11-20T10:00:00Z',lastSeen:'2026-11-24T10:00:00Z',managementIp:'192.0.2.24/23',model:'Example Systems R750',serial:'DEMO-SN-4',nics:4,macs:nics.map(n=>n.mac),vlans:['120'],datastores:1,vms:0,buildable:true};
  const here={...gone,key:'vsphere|vc.example.com|host|esx03.example.com',name:'esx03.example.com',status:'present',why:'',lastSeen:'2026-11-30T09:00:00Z',managementIp:'192.0.2.23/23',also:[{key:'vsphere|192.0.2.23|host|esx03',name:'esx03',server:'192.0.2.23',serverType:'ESXi host',status:'present',lastSeen:'2026-11-30T09:00:00Z'}]};
  const hv={key:'hyperv|hv01.example.com|host|hv-host01',kind:'host',platform:'hyperv',server:'hv01.example.com',serverType:'Hyper-V host',name:'HV-HOST01',status:'offline',why:'The last read could not reach it.',firstSeen:'2026-11-28T10:00:00Z',lastSeen:'2026-11-29T10:00:00Z',nics:0,nicsRead:false,datastores:1,vms:3,buildable:true,managementIp:'192.0.2.32/24'};
  // Enough records that the list and an open record are taller than a 1024x768 window.
  const more=[...Array(12).keys()].map(i=>({...here,also:[],macs:[],key:'vsphere|vc.example.com|host|esx1'+i,name:'esx1'+i+'.example.com',managementIp:'192.0.2.'+(40+i)+'/23'}));
  f.hostArchive.records=[here,gone,hv,...more];
  f.hostArchive.full[gone.key]={key:gone.key,kind:'host',platform:'vsphere',server:'vc.example.com',serverType:'vCenter Server',name:gone.name,cluster:'Prod',firstSeen:gone.firstSeen,lastSeen:gone.lastSeen,readBy:'EXAMPLE\\admin',host:{name:gone.name,details:{physicalNics:nics,vmkernel:[{device:'vmk0',ip:'192.0.2.24',mask:'255.255.254.0',portgroup:'Management Network',vlan:'120',services:['management']}],defaultGateway:'192.0.2.1',dnsServers:['192.0.2.10']}},datastores:[{name:'LUN01',type:'VMFS',capacityBytes:2199023255552}]};
  f.hostArchive.full[hv.key]={key:hv.key,kind:'host',platform:'hyperv',server:hv.server,name:hv.name,firstSeen:hv.firstSeen,lastSeen:hv.lastSeen,host:{name:hv.name},datastores:[]};
  await goTool(f,'hosts');const p=f.page;
  await p.waitForSelector('[data-ha-row]');
  assert.equal(await p.locator('[data-ha-row]').count(),15);
  // One machine read two ways is one row that names its other record; a
  // Hyper-V record without adapters says so instead of 0, and shows its
  // management address.
  await p.locator('[data-ha-open="'+here.key+'"]').click();await p.waitForFunction(()=>/Also read as/.test(document.querySelector('#haPane').textContent));
  assert(/Also read as esx03 through 192\.0\.2\.23/.test(await p.locator('#haPane').textContent()),'the other record of the same host is named in its details');
  assert((await p.locator('[data-ha-row="'+here.key+'"]').boundingBox()).height<=40,'each record is one line');
  const hvRow=await p.locator('[data-ha-row="'+hv.key+'"]').textContent();
  assert(/Not recorded/.test(hvRow)&&/192\.0\.2\.32 \/ 255\.255\.255\.0/.test(hvRow),'Hyper-V row: '+hvRow);
  await p.locator('#haSearch').fill('192.0.2.23');assert.equal(await p.locator('[data-ha-row]').count(),1,'searching finds a host by the name of its other record');await p.locator('#haSearch').fill('');
  await p.locator('[data-ha-filter="removed"]').click();
  assert.equal(await p.locator('[data-ha-row]').count(),1,'the Removed tile filters the list');
  assert.equal(await p.locator('[data-ha-filter="removed"]').getAttribute('aria-pressed'),'true');
  assert(/255\.255\.254\.0/.test(await p.locator('#haBody').textContent()),'management addresses show the full mask');
  await p.locator('[data-ha-filter="all"]').click();
  await p.locator('#haSearch').fill('00:50:56:a1:04:02');assert.equal(await p.locator('[data-ha-row]').count(),2,'a MAC address finds the hosts that had it');
  await p.locator('#haSearch').fill('');
  await p.locator('[data-ha-open="'+gone.key+'"]').click();
  await p.waitForSelector('#haBuild',{state:'attached'});
  const detail=await p.locator('#haDetail').textContent();
  assert(/Not listed by the read/.test(detail)&&/vmnic3/.test(detail)&&/00:50:56:a1:04:03/.test(detail)&&/LUN01/.test(detail)&&/192\.0\.2\.24 \/ 255\.255\.254\.0/.test(detail),'the removed host keeps its adapters, addresses and storage');
  await layoutAt(f,'Recorded hosts');
  // At 1024x768 the open record scrolls into view: nothing is cut off.
  await p.setViewportSize({width:1008,height:690});await p.waitForTimeout(150);
  const reach=await p.evaluate(()=>{const box=document.querySelector('#haPane .dp-body'),last=document.querySelector('#haDetail .ha-detail').lastElementChild;box.scrollTop=box.scrollHeight;const b=box.getBoundingClientRect(),r=last.getBoundingClientRect();return {scrolls:box.scrollHeight>box.clientHeight&&getComputedStyle(box).overflowY==='auto',seen:r.bottom<=b.bottom+1&&r.top>=b.top-1};});
  assert(reach.scrolls&&reach.seen,'the details pane scrolls to the end of the open record: '+JSON.stringify(reach));
  await p.setViewportSize({width:1904,height:1000});
  // A Hyper-V record can be drafted from too; this one is deleted instead.
  await p.locator('[data-ha-open="'+hv.key+'"]').click();
  await p.waitForFunction(()=>/HV-HOST01/.test(document.querySelector('#haDetail').textContent)&&document.querySelector('#haBuild'));
  await viaTask(f,'#haDelete');await p.waitForSelector('#migrateDialog[open]');
  await p.locator('#migrateConfirmInput').fill('HV-HOST01');await p.locator('#migrateConfirmButton').click();
  await p.waitForFunction(()=>document.querySelectorAll('[data-ha-row]').length===14);
  assert.deepEqual(f.hostArchive.calls.find(c=>c.action==='delete'),{action:'delete',key:hv.key,confirm:'HV-HOST01'});
  // Build a Hyper-V host from the removed host: the picker has it ticked.
  await p.locator('[data-ha-open="'+gone.key+'"]').click();await p.waitForSelector('#haBuild',{state:'attached'});await viaTask(f,'#haBuild');
  await p.waitForSelector('#hbSourceArchive');
  assert(await p.locator('#hbUseVmware').isChecked()&&await p.locator('#hbSourceArchive').isChecked(),'the recorded hosts are the source');
  assert(!await p.locator('#hbSourceOpen').isDisabled(),'a VMware source can still be chosen in place');
  assert(await p.locator('[data-hb-archive="'+gone.key+'"]').isChecked());
  assert(/Removed/.test(await p.locator('#hbArchive').textContent()));
  assert(!await p.locator('#hbSuggest').isDisabled());
  let sent=null;await p.route('**/api/hvbuild/suggest',async route=>{sent=route.request().postDataJSON();const plan=JSON.parse(JSON.stringify(hvBuildFixture.plan));plan.nodes=plan.nodes.slice(0,1);plan.cluster.enabled=false;await route.fulfill({status:200,contentType:'application/json',body:JSON.stringify({ok:true,plan})});});
  await p.locator('#hbSuggest').click();
  for(let i=0;i<50&&!sent;i++){await p.waitForTimeout(50);}
  assert.deepEqual(sent.archive,[gone.key]);assert.equal(sent.host,gone.name);
  await layoutAt(f,'Build Hyper-V hosts from a recorded host');
 }finally{await f.close();}});
 await check('Roll back: every cutover is listed with its window, the dialog turns the new VM off first, warns about lost data, asks for a vCenter sign-in when needed, a domain controller needs its own tick, and every other way of moving has its steps',async()=>{const f=await fixture(browser);try{
  const planned=[{key:'stop',title:'Shut the new VM down'},{key:'check',title:'Check the new VM is off'},{key:'network',title:'Put the adapters back'},{key:'start',title:'Start the old VM'}];
  const base={method:'move',cutoverAt:'2026-11-27T08:00:00Z',state:'ready',planned,window:'Roll back works as long as the old VM stays in vcenter.example.com with its disks.',dataWarning:'Anything written on the new VM since the cutover 2026-11-27 08:00 UTC (3 hours ago) is not on the old one.'};
  f.state.vmware.rollback={running:'',serial:1,records:[
   Object.assign({},base,{id:'r1',name:'APP01',source:{kind:'vmware',server:'vcenter.example.com',vmId:'vm-42',name:'APP01',adapterRecord:'C:\\rec\\APP01-adapters.json',nameRecord:'C:\\rec\\APP01-name.json'},new:{kind:'hyperv',id:'6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e5f',name:'APP01'}}),
   Object.assign({},base,{id:'r2',name:'DC01',dc:true,dcWarning:'This is a domain controller. Starting the old copy can cause USN rollback.',source:{kind:'vmware',server:'vcenter.example.com',vmId:'vm-7',name:'DC01'},new:{kind:'hyperv',id:'7f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e5f',name:'DC01',host:'HV02'}}),
   Object.assign({},base,{id:'r3',name:'FILE01',method:'copies',state:'done',finished:'2026-11-27T09:00:00Z',message:'FILE01 is rolled back.',steps:[{key:'stop',title:'Shut the new VM down',state:'ok'},{key:'agent',title:'Ask the agent',state:'ok'}],logPath:'C:\\x\\r3.log',source:{kind:'agent',name:'FILE01',job:'j1'},new:{kind:'hyperv',id:'8f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e5f',name:'FILE01'}})]};
  await goTool(f,'rollback');
  await f.page.waitForFunction(()=>document.querySelectorAll('#rbList .rb-item').length===3);
  assert.equal(await f.page.locator('#rollbackBadge').textContent(),'2');
  await f.page.locator('[data-rb-item="r1"] td').first().click();await f.page.waitForFunction(()=>(document.querySelector('#rbPane .dp-title')||{}).textContent==='APP01');assert((await f.page.locator('#rbPane').textContent()).includes('stays in vcenter.example.com'),'the picked cutover shows how long it can be rolled back in the details pane');
  assert.equal(await f.page.locator('[data-rb-item="r1"]').evaluate(tr=>tr.getBoundingClientRect().height<60),true,'a cutover takes one line');
  assert.equal(await f.page.locator('[data-rb-item="r3"] [data-rb-open]').count(),0,'a rolled back VM has no Roll back button');
  await f.page.locator('[data-rb-item="r3"] td').first().click();await viaTask(f,'#rbPane [data-rb-log]');await f.page.waitForFunction(()=>true);
  await f.page.waitForTimeout(300);assert.deepEqual(f.opens.slice(-1),['rollbacklog:r3']);
  // Every other way of moving has its steps.
  await f.page.waitForFunction(()=>document.querySelectorAll('#rbMethod option').length===2);
  await f.page.selectOption('#rbMethod','shares');assert((await f.page.locator('#rbGuide').textContent()).includes('Undo read-only'));
  // The dialog: not signed in to vCenter, so the sign-in shows and Roll back waits.
  await f.page.locator('[data-rb-item="r1"] [data-rb-open]').click();
  await f.page.waitForFunction(()=>document.querySelector('#rbDialog').open);
  assert((await f.page.locator('#rbDialogData').textContent()).includes('is not on the old one'));
  const steps=await f.page.locator('#rbDialogSteps li').allTextContents();assert(steps[0].startsWith('Shut the new VM APP01 down')&&steps[1].startsWith('Read the new VM again'),steps.join('|'));
  // The cutover renamed APP01 MIGRATED - DO NOT POWER ON: the dialog says it is renamed back before the old VM starts.
  assert(steps[2].startsWith('Rename the old VM back to APP01')&&steps[3].startsWith('Put APP01'),steps.join('|'));
  assert(await f.page.locator('#rbDialogDC').isHidden());
  assert(await f.page.locator('#rbSignIn').isVisible());assert(await f.page.locator('#rbDialogGo').isDisabled());
  Object.assign(f.state.vmware,{server:'vcenter.example.com',account:'EXAMPLE\\operator',canPrepare:true});
  await f.page.waitForFunction(()=>document.querySelector('#rbSignIn').classList.contains('hidden'),null,{timeout:10000});
  await f.page.locator('#rbConfirmInput').fill('APP0');assert(await f.page.locator('#rbDialogGo').isDisabled());
  await f.page.locator('#rbConfirmInput').fill('APP01');await f.page.locator('#rbTurnOff').uncheck();
  assert(!(await f.page.locator('#rbDialogSteps li').first().textContent()).includes('turning it off'));
  await f.page.locator('#rbDialogGo').click();
  await f.page.waitForFunction(()=>!document.querySelector('#rbDialog').open);
  assert.deepEqual(f.rollbackCalls.filter(c=>c.action==='run').map(c=>c.body),[{turnOff:false,reconnect:true,start:true,dcConfirmed:false,id:'r1',confirm:'APP01'}]);
  await f.page.waitForFunction(()=>(document.querySelector('[data-rb-item="r1"]')||{classList:{contains:()=>false}}).classList.contains('running'),null,{timeout:10000});
  // A domain controller needs its own tick, whatever the confirmation style.
  await f.page.locator('[data-rb-item="r2"] [data-rb-open]').click();await f.page.waitForFunction(()=>document.querySelector('#rbDialog').open);
  assert(await f.page.locator('#rbDialogDC').isVisible());assert((await f.page.locator('#rbDialogDCText').textContent()).includes('USN rollback'));
  await f.page.locator('#rbConfirmInput').fill('DC01');assert(await f.page.locator('#rbDialogGo').isDisabled(),'the domain controller tick is required');
  await f.page.locator('#rbDCTick').check();assert(await f.page.locator('#rbDialogGo').isEnabled());
  assert((await f.page.locator('#rbDialogSteps li').first().textContent()).includes('on HV02'));
  await f.page.locator('#rbDialogCancel').click();assert(!(await f.page.evaluate(()=>document.querySelector('#rbDialog').open)));
  assert.equal(f.rollbackCalls.filter(c=>c.action==='run').length,1);
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('All jobs and servers shows the same live step as the plan row (a rolled-back VM checking its copies, a round taking its snapshot), keeps a filtered row in view when its state moves on, and says when the filter hides work that runs now',async()=>{const f=await fixture(browser);try{
  const now=new Date(),ago=m=>new Date(now.getTime()-m*60000).toISOString();
  const row=(o)=>Object.assign({percent:-1,lagSeconds:-1,wave:0,actions:[],detail:'',reason:''},o);
  f.servers.rows=[
   row({key:'plan:p1|vm-7',kind:'plan',method:'Migration plan',name:'DESK07',detail:'Plan Wave 1',plan:'p1',vm:'vm-7',state:'rolledback',stateText:'Rolled back',reason:'Rolled back: the old VM runs again. Preparing to migrate again.',percent:0,wave:1,rolledBack:{at:ago(300),newId:'id-7',newName:'DESK07',deleted:ago(60),step:'again',percent:0,message:'DESK07 is rolled back.'}}),
   row({key:'plan:p1|vm-8',kind:'plan',method:'Migration plan',name:'APP08',detail:'Plan Wave 1',plan:'p1',vm:'vm-8',state:'syncing',stateText:'Syncing',reason:'A sync is copying the changes since the last one.',percent:0,seeded:true,live:{phase:'snapshot',stagePercent:-1,percent:0,elapsed:12},wave:1,actions:['sync','pause','wave']}),
   row({key:'plan:p1|vm-9',kind:'plan',method:'Migration plan',name:'DC09',detail:'Plan Wave 1',plan:'p1',vm:'vm-9',state:'insync',stateText:'In sync, ready to cut over',reason:'Seeded and kept in sync.',wave:1,actions:['sync','pause','test','cutover','wave']})];
  f.servers.summary={total:3,states:{rolledback:1,syncing:1,insync:1},scheduled:0,methods:{}};
  await goTool(f,'servers');await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===3,null,{timeout:15000});
  const r7='#asRows tr[data-as-key="plan:p1|vm-7"]',r8='#asRows tr[data-as-key="plan:p1|vm-8"]';
  assert.equal(await f.page.locator(r7+' .as-phase').textContent(),'Checking copies','a short label in the row');assert((await f.page.locator(r7+' .as-phase').getAttribute('title')).startsWith('Checking the copies'),'the whole step is in its tooltip');
  assert.equal(await f.page.locator(r7+' .as-bar.busy').count(),1,'a moving bar until the step reports how far');
  assert.equal(await f.page.locator(r7+' .mp-rb .mp-bar').count(),0,'one bar, in the Progress column');
  await asPick(f,'plan:p1|vm-7');assert(await f.page.locator('#asPane [data-as-again]').isDisabled(),'Migrate again waits for the running step');
  assert((await f.page.locator('#asPane .mp-rb-title').textContent()).startsWith('Rolled back'));
  assert.equal(await f.page.locator('#asPane .mp-rb .mp-bar').count(),0,'one bar, in the Progress column');
  assert.equal(await f.page.locator(r8+' .as-phase').textContent(),'Snapshot');assert((await f.page.locator(r8+' .as-phase').getAttribute('title')).includes('taking the replication snapshot'));
  assert.equal(await f.page.locator(r8+' .as-bar.busy').count(),1);
  // The Rolled back tile: the snapshot round runs outside the filter, so the bar says so.
  await f.page.locator('#asSummary [data-as-filter="rolledback"]').click();await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===1);
  assert.equal(await f.page.locator('#asFilterBar [data-as-hidden-working]').getAttribute('data-as-hidden-working'),'1');
  // The copies are checked and the VM syncs again: it stays in view under the filter.
  f.servers.rows[0]=row({key:'plan:p1|vm-7',kind:'plan',method:'Migration plan',name:'DESK07',detail:'Plan Wave 1',plan:'p1',vm:'vm-7',state:'syncing',stateText:'Syncing',percent:20,bytesRead:1073741824,seeded:true,live:{phase:'copy',percent:20,bytesRead:1073741824},wave:1,actions:['sync','pause','wave']});
  f.servers.summary={total:3,states:{syncing:2,insync:1},scheduled:0,methods:{}};
  await f.page.waitForFunction(k=>{const p=document.querySelector(k+' .as-phase');const q=document.querySelector(k+' [data-dp-pct]');return p&&p.textContent==='Syncing'&&q&&q.textContent==='20%';},r7,{timeout:15000});
  assert.equal(await f.page.locator('#asRows tr').count(),1,'the row did not vanish');
  assert((await f.page.locator('#asFilterBar').textContent()).includes('1 server changed state since'));
  assert.equal(await f.page.locator(r7+' [role="progressbar"]').getAttribute('aria-valuenow'),'20');
  await f.page.locator('#asFilterBar [data-as-showall]').click();await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===3);
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('All jobs and servers: one list of every method with clickable tiles, live progress, Select by, bulk cutover in waves with the typed count, jobs to this Hyper-V host without a receiver to set up, local agent setup and pairing, and task rows that open their tool',async()=>{const f=await fixture(browser);try{
  const now=new Date(),iso=d=>new Date(d).toISOString(),ago=m=>iso(now.getTime()-m*60000);
  const row=(o)=>Object.assign({percent:-1,lagSeconds:-1,wave:0,actions:[],detail:'',reason:''},o);
  f.servers.rows=[
   row({key:'plan:p1|vm-10',kind:'plan',method:'Migration plan',name:'DC01',detail:'Plan Wave 1',plan:'p1',vm:'vm-10',state:'insync',stateText:'In sync, ready to cut over',reason:'Seeded and kept in sync. Test it, then cut over.',lastSync:ago(20),lagSeconds:1200,limitMinutes:60,wave:1,actions:['sync','pause','test','cutover','wave']}),
   row({key:'plan:p1|vm-11',kind:'plan',method:'Migration plan',name:'PRINT01',detail:'Plan Wave 1',plan:'p1',vm:'vm-11',state:'seeding',stateText:'Initial copy',reason:'The first full copy has not finished yet.',percent:40,bytesPerSecond:104857600,secondsLeft:600,wave:2,actions:['sync','pause','wave']}),
   row({key:'job:a1|j1',kind:'job',method:'Agent replication',name:'APP01',detail:'Job APP01 on app01.example.com:44390',agent:'a1',job:'j1',host:'app01.example.com',state:'insync',stateText:'In sync, ready to cut over',reason:'A whole copy exists and stays current.',lastSync:ago(2),lagSeconds:120,limitMinutes:15,wave:2,actions:['sync','pause','test','cutover','wave']}),
   row({key:'job:a2|j2',kind:'job',method:'Agent replication',name:'SQL01',detail:'Job SQL01 on 192.0.2.20:44390',agent:'a2',job:'j2',state:'failed',stateText:'Failed',reason:'The last round failed: the receiver went away & stopped answering.',actions:['sync','pause','wave']}),
   row({key:'agent:a4',kind:'agent',method:'Agent replication',name:'WEB01',detail:'web01:44390',agent:'a4',host:'web01',state:'agent',stateText:'Agent installed, no job',reason:'The agent answers. Create a replication job to start copying.',actions:['createjob']}),
   row({key:'vm:vm-31',kind:'vm',method:'Not configured',name:'NEW01',detail:'vc01.example.com',vm:'vm-31',host:'new01.example.com',state:'notconfigured',stateText:'Not configured',reason:'Nothing moves this VM yet.',actions:['install']}),
   row({key:'task:convert',kind:'task',method:'Disk conversion',name:'APP02.vmdk',detail:'To D:\\VMs\\APP02.vhdx',state:'running',stateText:'Running',percent:25,bytesRead:2147483648,actions:[]})];
  f.servers.summary={total:7,states:{insync:2,seeding:1,failed:1,agent:1,notconfigured:1,running:1},scheduled:0,methods:{}};
  await goTool(f,'servers');await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===7,null,{timeout:15000});
  assert((await f.page.locator('[data-tool="servers"] .tool-works').textContent()).includes('Migration plans'));
  assert.equal(await f.page.locator('#asSummary [data-as-filter="failed"]').evaluate(e=>e.tagName),'BUTTON');
  assert.equal(await f.page.locator('#asSummary [data-as-filter="behind"]').count(),0,'empty tiles are left out');
  await f.page.locator('#asSummary [data-as-filter="failed"]').click();await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===1);
  assert.equal(await f.page.locator('#asPane .as-reason').textContent(),'The last round failed: the receiver went away & stopped answering.','reasons are text');
  await f.page.locator('#asFilterBar [data-as-showall]').click();await f.page.waitForFunction(()=>document.querySelectorAll('#asRows tr').length===7);
  assert((await f.page.locator('#asRows tr[data-as-key="plan:p1|vm-11"] [data-dp-pct]').textContent()).includes('100 MB/s'),'speed is stacked under the bar in the row');
  assert.equal(await f.page.locator('#asRows tr[data-as-key="plan:p1|vm-11"] [role="progressbar"]').getAttribute('aria-valuenow'),'40');
  // A cutover reading its new disks back fills Progress with the read-back, like the copy before it.
  f.servers.rows[1]=Object.assign({},f.servers.rows[1],{state:'cuttingover',stateText:'Cutting over',reason:'The final copy is done; the new disks are being read back and checked (63%).',phase:'verify',percent:63,bytesRead:63*1073741824,bytesTotal:100*1073741824,bytesPerSecond:200*1048576,secondsLeft:190});
  await f.page.waitForFunction(()=>{const b=document.querySelector('#asRows tr[data-as-key="plan:p1|vm-11"] [role="progressbar"]');return b&&b.getAttribute('aria-valuenow')==='63';},null,{timeout:15000});
  assert((await f.page.locator('#asRows tr[data-as-key="plan:p1|vm-11"] .as-bar').getAttribute('title')||'').includes('63.0 GB of 100 GB checked'),'the bytes checked are in the bar tooltip');
  {const t=await f.page.locator('#asRows tr[data-as-key="plan:p1|vm-11"] [data-dp-pct]').textContent();assert(t.startsWith('63%')&&t.includes('200 MB/s')&&t.includes('about 3 min left'),t);}
  assert.equal(await f.page.locator('#asRows tr[data-as-key="plan:p1|vm-11"] .as-bar.verify').count(),1,'the read-back bar is marked as verification');
  assert(await f.page.locator('[data-as-act="cutover"]').isDisabled(),'nothing selected');
  assert.equal(await f.page.locator('#asWhy').textContent(),'','no hint to tick servers');assert(await f.page.locator('#asWhy').isVisible(),'the reason line keeps its space');
  await f.page.locator('#asSelectBy').selectOption('insync');await f.page.waitForFunction(()=>document.querySelector('#asSelCount').textContent==='2 servers selected');
  assert.equal(await f.page.locator('[data-as-act="cutover"]').textContent(),'Cut over (2)');
  await f.page.evaluate(()=>document.activeElement.blur());if(!f.errors.length){await f.page.screenshot({path:out+'/all-jobs-and-servers.png'});}assert.equal(await f.page.locator('[data-as-act="createjob"]').textContent(),'Create replication jobs (0)');
  await f.page.locator('[data-as-act="cutover"]').click();await f.page.waitForSelector('#asFormCutover:not(.hidden)');
  assert(await f.page.evaluate(()=>document.querySelector('#asFormCutover').open),'the cutover options open in their own window');assert.deepEqual(await inlineActionForms(f.page),[]);
  assert.deepEqual(await f.page.locator('#asCutPreview li').allTextContents(),['Wave 1: 1 server now',(await f.page.locator('#asCutPreview li').nth(1).textContent())]);
  assert((await f.page.locator('#asCutPreview li').nth(1).textContent()).startsWith('Wave 2: 1 server at '));
  assert(await f.page.locator('#asCutRun').isDisabled(),'the count must be typed');await f.page.locator('#asCutConfirm').fill('2');assert(!await f.page.locator('#asCutRun').isDisabled());
  await f.page.locator('#asCutRun').click();await f.page.waitForFunction(()=>document.querySelector('#asBulkText').textContent.includes('2 of 2 done'),null,{timeout:15000});
  assert(!await f.page.evaluate(()=>document.querySelector('#asFormCutover').open||document.querySelector('#asResults').open),'the window closes and the result is one line in the bottom bar');
  await f.page.locator('#asBulkDetails').click();assert(await f.page.evaluate(()=>document.querySelector('#asResults').open));assert.equal(await f.page.locator('#asBulkList li').count(),2);await f.page.locator('#asResultsClose').click();
  const cut=f.serverCalls.find(c=>c.body.action==='cutover');assert.deepEqual(cut.body.keys.sort(),['job:a1|j1','plan:p1|vm-10']);assert.equal(cut.body.staggerMinutes,60);assert.equal(cut.body.confirm,'2');assert(!cut.body.at,'now has no time');
  // Create jobs: this Hyper-V host is the default target; no receiver details to type.
  await f.page.locator('#asSelectBy').selectOption('none');await f.page.locator('[data-as-row="agent:a4"]').check();
  await f.page.locator('[data-as-act="createjob"]').click();await f.page.waitForSelector('#asFormJobs:not(.hidden)');
  assert(await f.page.locator('#asJobTargetLocal').isChecked());assert(await f.page.locator('#asJobRemoteBox').isHidden());
  assert((await f.page.locator('#asJobLocalText').textContent()).startsWith('This Hyper-V host (HV01)'));
  assert.equal(await f.page.locator('#asJobFolder').inputValue(),'C:\\ClusterStorage\\Volume1\\Hyper-V\\Received');
  await f.page.locator('#asJobBrowse').click();await f.page.waitForFunction(()=>document.querySelector('#asJobFolder').value.includes('Volume2'));
  await f.page.locator('#asJobRun').click();await f.page.waitForFunction(()=>document.querySelector('#asFormJobs').classList.contains('hidden'),null,{timeout:15000});
  const made=f.serverCalls.find(c=>c.body.action==='createjob');assert.deepEqual(made.body.keys,['agent:a4']);assert.equal(made.body.template.local,true);assert.equal(made.body.template.folder,'C:\\ClusterStorage\\Volume2\\Replicas');assert.equal(made.body.template.receiver.code,'');
  // Local setup keeps the selected server address editable for pairing.
  await f.page.locator('[data-as-row="agent:a4"]').uncheck();await f.page.locator('[data-as-row="vm:vm-31"]').check();
  await f.page.locator('[data-as-act="install"]').click();await f.page.waitForSelector('#asFormInstall:not(.hidden)');
  assert.equal(await f.page.locator('#asInstHosts').inputValue(),'new01.example.com');
  assert.equal(await f.page.locator('#asInstUser,#asInstPassword,#asInstSignIn').count(),0,'local setup must not collect a remote administrator account');
  await f.page.locator('#asInstRun').click();await f.page.waitForFunction(()=>document.querySelector('[data-tool="replicate"]').getAttribute('aria-pressed')==='true');
  assert.equal(await f.page.locator('#rpAddAddress').inputValue(),'new01.example.com');assert(await f.page.locator('#rpSetup').getAttribute('open')!==null);
  assert.equal(f.replCalls.filter(c=>c.action==='push').length,0);
  await goTool(f,'servers');
  for(const size of [{width:784,height:522},{width:1008,height:690}]){await f.page.setViewportSize(size);
   const small=await f.page.evaluate(()=>Array.from(document.querySelectorAll('#tabServers *')).filter(e=>e.offsetParent&&e.childNodes.length&&Array.from(e.childNodes).some(n=>n.nodeType===3&&n.nodeValue.trim())&&parseFloat(getComputedStyle(e).fontSize)<10.5).map(e=>e.className+':'+e.textContent.slice(0,30)));assert.deepEqual(small,[],'text below 10.5px at '+size.width);
   assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),'overflow at '+size.width);
   // The bottom bar redraws on each poll, so scroll the button that is there now.
   await f.page.waitForFunction(()=>{const b=document.querySelector('[data-as-act="cutover"]');if(!b){return false;}b.scrollIntoView({block:'nearest'});const r=b.getBoundingClientRect();return r.width>0&&r.bottom<=innerHeight&&r.top>=0;});}
  await f.page.setViewportSize({width:1440,height:1000});
  // A task row opens its own tool.
  await asPick(f,'task:convert');await viaTask(f,'#asPane [data-as-open="task:convert"]');await f.page.waitForFunction(()=>document.querySelector('[data-tool="convert"]').getAttribute('aria-pressed')==='true');
  assert(f.serverCalls.every(c=>c.token==='workspace-test'));assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Replication jobs can go to this Hyper-V host: the receiver here is set up for you and only the destination folder is asked',async()=>{const f=await fixture(browser);try{
  f.repl.local={hyperV:true,computer:'HV01',running:true,folder:'C:\\ClusterStorage\\Volume1\\Replicas',defaultFolder:'C:\\Hyper-V\\Received',port:44380,addresses:['192.0.2.40']};
  f.repl.agents=[{id:'ag1',name:'APP01',address:'app01.example.com:44390',live:{reachable:true,platform:'Windows',jobs:[],alerts:[]}}];f.repl.summary={agents:1,unreachable:0,jobs:0,healthy:0,behind:0,failing:0,paused:0,cutOver:0,alerts:0};
  await goTool(f,'replicate');await f.page.waitForSelector('[data-rp-new="ag1"]',{timeout:15000});await f.page.locator('[data-rp-new="ag1"]').click();
  await f.page.waitForFunction(()=>document.querySelectorAll('[data-rp-disk]').length===2);
  assert(await f.page.locator('#rpTargetLocal').isChecked(),'this Hyper-V host is the default');assert(await f.page.locator('#rpRemoteBox').isHidden());
  assert.equal(await f.page.locator('#rpLocalFolder').inputValue(),'C:\\ClusterStorage\\Volume1\\Replicas');assert(await f.page.locator('#rpLocalBrowse').isDisabled(),'a running receiver keeps its folder');
  assert.equal(await f.page.locator('[data-rp-target="0"]').inputValue(),'APP01-disk0.vhdx');
  await f.page.locator('#rpJobSave').click();await f.page.waitForFunction(()=>document.querySelector('#rpEditor').classList.contains('hidden'),null,{timeout:15000});
  const saved=f.replCalls.find(c=>c.action==='job'&&c.body.action==='save');assert.equal(saved.body.local,true);assert.equal(saved.body.folder,'C:\\ClusterStorage\\Volume1\\Replicas');assert.equal(saved.body.spec.receiver.code,'');assert.equal(saved.body.spec.disks[0].target,'APP01-disk0.vhdx');
  await f.page.locator('[data-rp-new="ag1"]').click();await f.page.locator('#rpTargetRemote').check();assert(await f.page.locator('#rpRecvAddress').isVisible());assert(await f.page.locator('#rpLocalBox').isHidden());
  assert.deepEqual(f.errors,[]);assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Replication summary tiles are buttons: each filters the servers and jobs it counts, shows the reason and next step, and the same tile or Show all clears it',async()=>{const f=await fixture(browser);try{
  const job=(id,name,state,rp,rpo,extra)=>({spec:{id,name,rpoMinutes:15,disks:[{source:'0',target:name+'-disk0.vhdx'}]},rpoSeconds:rpo,status:Object.assign({state,recoveryPoint:rp,rounds:3,disks:[]},extra||{})});
  Object.assign(f.repl,{agents:[
   {id:'ag1',name:'APP01',address:'app01.example.com:44390',live:{reachable:true,platform:'Windows',jobs:[job('j1','APP01','syncing','2026-11-25T14:00:00Z',120,{disks:[{source:'0',target:'APP01-disk0.vhdx',size:107374182400,chunks:25600,done:6400,read:26843545600,sent:4294967296}]}),job('j4','PRINT01','syncing','',0,{rounds:0,disks:[{source:'0',target:'PRINT01-disk0.vhdx',size:53687091200,chunks:12800,done:3200,read:13421772800,sent:6442450944}]}),job('j2','FILE01','idle','2026-11-25T13:00:00Z',1920),job('j3','SQL01','error','2026-11-25T13:30:00Z',600,{lastError:'the receiver at 192.0.2.50 did not answer'})],alerts:[]}},
   {id:'ag2',name:'WEB01',address:'web01.example.com:44390',live:{reachable:false,error:'no answer from web01.example.com:44390',jobs:[],alerts:[]}}],
   summary:{agents:2,unreachable:1,jobs:3,healthy:1,behind:1,failing:1,paused:0,cutOver:0,alerts:0}});
  await goTool(f,'replicate');await f.page.waitForFunction(()=>document.querySelectorAll('#rpAgents .rp-agent').length===2,null,{timeout:15000});
  const bars=await f.page.locator('#rpAgents .rp-bar').evaluateAll(n=>n.map(b=>b.getAttribute('aria-valuenow')+' '+b.className));assert.deepEqual(bars.slice(0,2),['25 rp-bar active rp-bar-thin','25 rp-bar active rp-bar-thin'],bars.join());
  // One line per job: a few words and the percentage, the full line on hover and in the job's details.
  const rowText=await f.page.locator('#rpAgents .rp-progress').evaluateAll(n=>n.map(t=>[t.querySelector('.rp-progress-text').textContent,t.querySelector('[data-dp-pct]').textContent,t.title]));assert.deepEqual(rowText[0].slice(0,2),['Round 4','25%']);assert(rowText[0][2].startsWith('Round 4: 25% compared, 25.0 GB of 100 GB checked for changes, 4.0 GB of changes sent'),rowText[0][2]);assert.equal(rowText[1][0],'Initial copy');assert(rowText[1][2].startsWith('Initial copy: 25%, 12.5 GB of 50.0 GB copied'),rowText[1][2]);
  for(const tr of await f.page.locator('#rpAgents .rp-jobs tbody tr').all()){assert((await tr.boundingBox()).height<=44,'each job is one line: '+await tr.textContent());}
  // The initial copy milestone: a whole copy says so, with Test failover and Cut over; one still copying does not.
  assert.equal(await f.page.locator('#rpAgents tr[data-rp-row="ag1|j2"] .rp-progress-text').textContent(),'Ready to cut over');
  assert.deepEqual(await f.page.locator('#rpAgents [data-rp-goto-cutover]').evaluateAll(n=>n.map(b=>b.getAttribute('data-rp-goto-cutover'))),['ag1|j1','ag1|j2','ag1|j3']);assert.equal(await f.page.locator('[data-rp-test="ag1|j4"]').count(),0);
  assert((await f.page.locator('#rpSummary [data-rp-filter="healthy"]').getAttribute('title')).includes('initial copy is complete'));
  f.repl.agents[0].live.jobs[1].status=Object.assign({},f.repl.agents[0].live.jobs[1].status,{state:'idle',rounds:1,recoveryPoint:'2026-11-25T14:05:00Z',initialCopyAt:'2026-11-25T14:06:00Z',disks:[]});
  await f.page.waitForFunction(()=>document.querySelector('#appNoticeText').textContent.includes('Initial copy complete: PRINT01 on APP01'),null,{timeout:15000});assert((await f.page.locator('#appNoticeText').textContent()).includes('ready for a test failover or cutover'));
  await f.page.locator('[data-rp-goto-cutover="ag1|j4"]').click();await f.page.waitForFunction(()=>document.activeElement&&document.activeElement.id==='rpCutoverTyped'&&document.querySelector('#rpCutForm').open);await f.page.locator('#rpCutCancel').click();
  assert((await f.page.locator('#rpDetailsFacts').textContent()).includes('Initial copy complete'));
  f.repl.agents[0].live.jobs[1].status=Object.assign({},f.repl.agents[0].live.jobs[1].status,{state:'syncing',rounds:0,recoveryPoint:'',initialCopyAt:'',disks:[{source:'0',target:'PRINT01-disk0.vhdx',size:53687091200,chunks:12800,done:3200,read:13421772800,sent:6442450944}]});
  await f.page.waitForFunction(()=>!document.querySelector('[data-rp-test="ag1|j4"]'),null,{timeout:15000});await f.page.locator('#rpDetailsClose').click();
  assert.equal(await f.page.locator('#rpAgents tr[data-rp-row="ag1|j3"] .rp-progress-text').textContent(),'Failed, retries on its own');assert(!(await f.page.locator('#rpAgents').textContent()).includes('did not answer'),'the error itself is in the job details');
  const advice=async id=>{await f.page.locator('#rpAgents tr[data-rp-row="ag1|'+id+'"] td:first-child').click();await f.page.waitForFunction(()=>!document.querySelector('#rpDetails').classList.contains('hidden'));const t=await f.page.locator('#rpDetailsAdvice').textContent();await f.page.locator('#rpDetailsClose').click();return t;};
  assert((await advice('j3')).includes('Error: the receiver at 192.0.2.50 did not answer'));
  // A long error (URL and certificate thumbprint) wraps: the row's Open button stays in view and a click anywhere on the row opens the job.
  const longError='disk 0: Post "https://192.0.2.50:44380/v1/hello": the receiver\'s certificate thumbprint is 9E:AB:8E:25:DF:2F:79:7C:BD:6A:7A:19:AD:34:DA:CC:7E:4D:19:48:6D:F6:F1:22:DE:ED:56:45:09:81:58:C0, not the one entered for this job';
  f.repl.agents[0].live.jobs[3].status=Object.assign({},f.repl.agents[0].live.jobs[3].status,{lastError:longError});
  for(const size of [{width:1008,height:690},{width:1440,height:1000}]){
   await f.page.setViewportSize(size);await f.page.waitForFunction(()=>/9E:AB:8E:25/.test(document.querySelector('#rpAgents tr[data-rp-row="ag1|j3"] .rp-progress').title),null,{timeout:15000});
   const fit=await f.page.evaluate(()=>{const t=document.querySelector('#rpAgents .rp-jobs'),box=t.parentElement.getBoundingClientRect(),open=document.querySelector('[data-rp-open="ag1|j3"]').getBoundingClientRect();return {table:Math.round(t.getBoundingClientRect().right),box:Math.round(box.right),open:Math.round(open.right),body:document.querySelector('#rpAgents').scrollWidth-document.querySelector('#rpAgents').clientWidth};});
   assert(fit.table<=fit.box+1&&fit.open<=fit.box+1&&fit.body<=1,JSON.stringify(size)+' '+JSON.stringify(fit));
  }
  await f.page.locator('#rpAgents tr[data-rp-row="ag1|j3"] td:nth-child(4)').click();await f.page.waitForFunction(()=>!document.querySelector('#rpDetails').classList.contains('hidden'));
  assert((await f.page.locator('#rpDetails').textContent()).includes('SQL01'));await f.page.locator('#rpDetailsClose').click();
  f.repl.agents[0].live.jobs[3].status=Object.assign({},f.repl.agents[0].live.jobs[3].status,{lastError:'the receiver at 192.0.2.50 did not answer'});await f.page.waitForFunction(()=>!/9E:AB:8E:25/.test(document.querySelector('#rpAgents tr[data-rp-row="ag1|j3"] .rp-progress').title),null,{timeout:15000});
  assert.equal(await f.page.locator('#rpSummary [data-rp-filter="behind"]').evaluate(e=>e.tagName),'BUTTON');assert.equal(await f.page.locator('#rpSummary [data-rp-filter="behind"]').evaluate(e=>getComputedStyle(e).cursor),'pointer');
  await f.page.locator('#rpSummary [data-rp-filter="behind"]').click();
  assert.equal(await f.page.locator('#rpSummary [data-rp-filter="behind"]').getAttribute('aria-pressed'),'true');
  assert.deepEqual(await f.page.locator('#rpAgents .rp-jobs tbody tr td:first-child').allTextContents(),['PRINT01','FILE01']);assert((await advice('j4')).includes('initial copy is still running'));
  assert((await advice('j2')).includes('over the 15-minute RPO'));assert((await f.page.locator('.rp-filter-bar').textContent()).includes('Jobs behind their RPO: 2 jobs'));
  await f.page.locator('#rpSummary [data-rp-filter="failing"]').click();
  assert.deepEqual(await f.page.locator('#rpAgents .rp-jobs tbody tr td:first-child').allTextContents(),['SQL01']);assert((await advice('j3')).includes('the receiver at 192.0.2.50 did not answer'));
  await f.page.locator('#rpSummary [data-rp-filter="unreachable"]').click();
  assert.deepEqual(await f.page.locator('#rpAgents .rp-agent-title strong').allTextContents(),['WEB01']);
  await f.page.locator('.rp-filter-bar [data-rp-filter]').click();assert.equal(await f.page.locator('.rp-filter-bar').count(),0);assert.equal(await f.page.locator('#rpAgents .rp-agent').count(),2);
  await f.page.locator('#rpSummary [data-rp-filter="healthy"]').click();await f.page.locator('#rpSummary [data-rp-filter="healthy"]').click();assert.equal(await f.page.locator('.rp-filter-bar').count(),0,'the same tile clears the filter');
  await goTool(f,'wizard');assert.equal(await f.page.locator('#nwHere [data-gd-fact]').count(),5);await f.page.locator('#nwHere [data-gd-fact="diskcopy"]').click();assert.equal(await f.page.locator('[data-tool="diskcopy"]').getAttribute('aria-pressed'),'true');
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('A cutover that stops moving says so and can be cancelled: no progress, verifying on the receiver, Cancel cutover and both logs',async()=>{const f=await fixture(browser);try{
  const status={state:'cutting-over',message:'Cutting over: sending the last changes and verifying every disk.',recoveryPoint:'2026-11-26T08:18:09Z',rounds:2,phase:'copying',lastProgress:'2026-11-26T08:30:00Z',stallAfterSeconds:300,cutoverAttempt:1,logFolder:'C:\\ProgramData\\Server Inventory and Migration Manager Agent\\Logs',disks:[{source:'0',target:'PRINT01-disk0.vhdx',size:96636764160,chunks:23040,done:11750,read:16535624704,sent:595591168}]};
  Object.assign(f.repl,{agents:[{id:'ag1',name:'PRINT01',address:'print01.example.com:44390',live:{reachable:true,platform:'Windows',jobs:[{spec:{id:'j1',name:'PRINT01',rpoMinutes:15,receiver:{address:'hv01.example.com:44380'},stopServices:['Spooler'],disks:[{source:'0',target:'PRINT01-disk0.vhdx'}]},rpoSeconds:660,idleSeconds:400,status}],alerts:[]}}],summary:{agents:1,unreachable:0,jobs:1,healthy:0,behind:1,failing:0,paused:0,cutOver:0,alerts:0}});
  await goTool(f,'replicate');await f.page.waitForFunction(()=>/not moving/.test((document.querySelector('#rpAgents .rp-progress-text')||{}).textContent||''));
  assert.equal(await f.page.locator('#rpAgents .rp-progress-text').textContent(),'Final round, not moving');const stall=await f.page.locator('#rpAgents .rp-progress').getAttribute('title');assert(/No progress for 7 minutes\. /.test(stall)&&stall.includes('stopping this round to try again'),stall);
  await f.page.locator('[data-rp-open="ag1|j1"]').click();await f.page.waitForFunction(()=>!document.querySelector('#rpDetails').classList.contains('hidden'));
  const facts=await f.page.locator('#rpDetailsFacts').textContent();assert(facts.includes('No progress for 7 minutes'),facts);assert(facts.includes('C:\\ProgramData\\Server Inventory and Migration Manager Agent\\Logs on PRINT01'),facts);
  assert.equal(await f.page.locator('#rpUnschedule').textContent(),'Cancel cutover');assert(await f.page.locator('#rpUnschedule').isEnabled());assert(await f.page.locator('#rpDelete').isDisabled());
  assert((await f.page.locator('#rpButtonsReason').textContent()).includes('Cancel cutover stops the final round'));
  // The receiver verifying the copy is not a stall.
  f.repl.agents[0].live.jobs[0].status=Object.assign({},status,{phase:'finishing',cutoverAttempt:2});
  await f.page.waitForFunction(()=>document.querySelector('#rpAgents .rp-progress-text').textContent==='Final round, verifying'&&document.querySelector('#rpDetailsFacts').textContent.includes('The receiver is verifying the copy (attempt 2)'),null,{timeout:15000});
  await f.page.locator('#rpUnschedule').click();await f.page.waitForFunction(()=>document.querySelector('#rpDetailsStatus').textContent.includes('Cancelling'));
  assert.deepEqual(f.replCalls.filter(c=>c.action==='job'&&c.body.action==='cancel-cutover').map(c=>c.body),[{agent:'ag1',id:'j1',action:'cancel-cutover'}]);
  await f.page.locator('#rpReceiverLog').click();await f.page.waitForFunction(()=>document.querySelector('#rpDetailsStatus').textContent.includes('receiver log opened'));assert.deepEqual(f.opens.slice(-1),['receiverlog']);
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Live transfers: the receiver lists connected senders with each copy\'s progress, speed and time left; the sender and a VM move show theirs',async()=>{const f=await fixture(browser);try{
  await goTool(f,'environment');await goTool(f,'diskcopy');
  const now=new Date().toISOString();
  f.state.vmware.receiver={running:true,port:44380,code:'K7QMZ-2RT4X-9WBNP-H3VDA',thumbprint:'3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e',folder:'D:\\Hyper-V\\Disks',addresses:['192.0.2.40'],sessions:1,firewall:true,defaultFolder:'D:\\Hyper-V\\Disks',transfers:[
   {id:'r1',kind:'receive',label:'APP01-disk0.vhdx',source:'APP01, disk 0',target:'APP01-disk0.vhdx',peer:'192.0.2.21',size:107374182400,pass:1,chunks:25600,done:6400,bytesRead:26843545600,bytesWritten:21474836480,bytesSent:12884901888,started:now,updated:now,state:'running',percent:25,bytesPerSecond:115343360,etaSeconds:1395},
   {id:'r0',kind:'receive',label:'APP01-disk1.vhdx',source:'APP01, disk 1',target:'APP01-disk1.vhdx',peer:'192.0.2.21',size:53687091200,pass:2,chunks:12800,done:12800,bytesRead:1073741824,bytesWritten:536870912,started:now,updated:now,finished:now,state:'done',verified:true,percent:100}]};
  f.state.vmware.transfers=[{id:'send-0',kind:'send',label:'Disk 0',source:'SRV-DEMO-01, disk 0',target:'SRV-DEMO-01-disk0.vhdx',peer:'192.0.2.40:44380',size:68719476736,pass:1,chunks:16384,done:16384,bytesRead:34359738368,bytesWritten:34359738368,started:now,updated:now,finished:now,state:'failed',error:'the receiver at 192.0.2.40:44380 stopped answering',percent:62}];
  await f.page.waitForFunction(()=>document.querySelectorAll('#vmReceiveTransfers [data-xfer]').length===2);
  const recv=await f.page.locator('#vmReceiveTransfers').textContent();
  for(const want of ['1 disk copying, 25% overall, 110 MB/s','192.0.2.21','25.0 GB of 100 GB read','about 23 min','Verified','(pass 2, only changes)'])assert(recv.includes(want),want+' in '+recv);
  assert((await f.page.locator('#vmReceiveSessions').textContent()).startsWith('192.0.2.21: 1 disk open'));
  assert(!recv.includes('K7QMZ'),'the pairing code is not in the transfer list');
  await f.page.locator('[data-diskrole="send"]').click();
  const sent=await f.page.locator('#vmSendTransfers').textContent();assert(sent.includes('Failed')&&sent.includes('stopped answering')&&sent.includes('192.0.2.40:44380'),sent);
  await f.page.setViewportSize({width:1440,height:1000});await f.page.locator('[data-diskrole="receive"]').click();await f.page.locator('#vmReceiveTransfers').evaluate(e=>e.scrollIntoView({block:'center'}));await f.page.screenshot({path:shots+'/vmware-receive-transfers-1440x1000.png'});
  assert.deepEqual(f.dialogs,[]);
 }finally{await f.close();}});
 await check('Selecting rows keeps the layout still: nothing below the list moves when a row is ticked or unticked, and no hint says to tick rows',async()=>{const f=await fixture(browser);try{
  await f.page.setViewportSize({width:1350,height:690});
  // Tops of every visible element with an id in the shown pane; ids survive a rebuild, so a moved control is found even when it was redrawn.
  const tops=()=>f.page.evaluate(()=>{const out={},pane=Array.prototype.find.call(document.querySelectorAll('.tool-pane'),p=>p.offsetParent!==null)||document.body;
    Array.prototype.forEach.call(pane.querySelectorAll('[id]'),e=>{if(e.closest('tbody'))return;const r=e.getBoundingClientRect();if(!r.width||!r.height)return;let y=r.top;for(let q=e;q;q=q.parentElement){if(/sticky|fixed/.test(getComputedStyle(q).position))return;if(q!==e)y+=q.scrollTop;}out[e.id]=Math.round(y+window.scrollY);});return out;});
  const still=async(label,act)=>{const a=await tops();await act();await f.page.waitForTimeout(250);const b=await tops();
    const moved=Object.keys(a).filter(k=>k in b&&Math.abs(a[k]-b[k])>1).map(k=>k+' '+a[k]+'->'+b[k]);assert.deepEqual(moved,[],label+': moved '+moved.join(', '));};
  await vmwareConnected(f);f.vm.plan=vmwarePlanFixture();f.state.vmware.inventorySerial=2;
  await goTool(f,'movevms');await f.page.locator('#vmObjTab-vms').click();await f.page.waitForFunction(()=>document.querySelectorAll('#vmTableBody input[data-vm-pick]').length>1);
  assert(!/tick VMs to change many/i.test(await f.page.locator('#vmListPanel').textContent()),'no hint to tick VMs');
  const pick=f.page.locator('#vmTableBody input[data-vm-pick]').first();
  await still('Move VMs tick',()=>pick.check());assert(await f.page.locator('#vmListBulk [data-bulk="put"]').isEnabled());
  await still('Move VMs untick',()=>pick.uncheck());assert(await f.page.locator('#vmListBulk [data-bulk="put"]').isDisabled(),'the wave actions stay in place, turned off');
  const row=(o)=>Object.assign({percent:-1,lagSeconds:-1,wave:0,actions:[],detail:'',reason:''},o);
  f.servers.rows=[row({key:'job:a1|j1',kind:'job',method:'Agent replication',name:'APP01',agent:'a1',job:'j1',state:'insync',stateText:'In sync',actions:['sync','pause','test','cutover','wave']}),
    row({key:'agent:a4',kind:'agent',method:'Agent installed',name:'FS01',agent:'a4',state:'agent',stateText:'Agent installed, no job',actions:[]})];
  await goTool(f,'servers');await f.page.waitForSelector('[data-as-row="job:a1|j1"]');
  assert(!/Tick servers in the list/.test(await f.page.locator('#tabServers').textContent()),'no hint to tick servers');
  await still('All servers tick',()=>f.page.locator('[data-as-row="job:a1|j1"]').check());
  await still('All servers tick one that cannot act',()=>f.page.locator('[data-as-row="agent:a4"]').check());
  await still('All servers untick',async()=>{await f.page.locator('[data-as-row="agent:a4"]').uncheck();await f.page.locator('[data-as-row="job:a1|j1"]').uncheck();});
  f.plans.plans=[{id:'p0',name:'Wave 1',server:'vc01.example.com',paused:false,settings:{},throttle:'no limit',summary:{total:2,waiting:0,copying:0,ready:2,testing:0,scheduled:0,done:0,failed:0},vms:[{id:'vm-web02',name:'WEB02',wave:1,state:'ready',seeded:true,failures:0},{id:'vm-app01',name:'APP01',wave:1,state:'ready',seeded:true,failures:0}]}];
  await goTool(f,'plans');await f.page.waitForSelector('#mpRows input[data-mp-row]');
  await still('Migration plans tick',()=>f.page.locator('#mpRows input[data-mp-row]').first().check());
  await still('Migration plans untick',()=>f.page.locator('#mpRows input[data-mp-row]').first().uncheck());
  f.vm.inventory=vmwareInventoryFixture();f.state.vmware=Object.assign(vmwareIdle(),{status:'connected',server:'vc01.example.com',summary:vmwareSummaryFixture(),inventorySerial:3,canPrepare:true,hyperVHere:true});
  await goTool(f,'wizard');await f.page.locator('[data-nw-source="vms"]').click();await f.page.waitForSelector('#nwVmList [data-nw-pick]:not([disabled])');
  const nwPick=f.page.locator('#nwVmList [data-nw-pick]:not([disabled])').first();
  await f.page.waitForTimeout(2500);
  await still('New migration tick',()=>nwPick.check());await still('New migration untick',()=>nwPick.uncheck());
 }finally{await f.close();}});
 await check('Low-resolution windows (800x600 and 1024x768 screens) keep every workspace reachable and legible',async()=>{const f=await fixture(browser);try{
  for(let i=0;i<40;i++)f.logs.push('[INFO] Message '+i);
  f.state.restore={status:'ready',packages:{lastCollection:'C:\\Reports\\SRV-DEMO-01',loadedReport:''},packagePath:'C:\\Reports\\SRV-DEMO-01',scan:restoreScanFixture(),items:[],logs:[]};
  f.state.migrate=Object.assign(migrateIdle(),{status:'cutover',message:'Cutover complete. The shares are live on this server and match the old ones.',source:'FS-OLD-07',discovery:migrateDiscoveryFixture(),prechecked:true,canCopy:true,canCutover:true,workPath:'C:\\Migrations\\FS-OLD-07',
   space:[{drive:'D:',neededBytes:268435456000,freeBytes:400e9,ok:true}],logs:[{index:0,text:'2026-11-12 10:00:00 [INFO] Final copy before creating the shares.'}],
   plan:[{name:'Finance',destName:'Finance',destPath:'D:\\Shares\\Finance',status:'done',message:'120,345 file(s) match.',percent:0,processed:0,expected:0,precheck:{ok:true,problems:[],warnings:['Permissions name local accounts of the old server.'],files:120345,bytes:214748364800},previouslySynced:true,lastSyncUnixMs:Date.now(),createdShare:true,verified:true},
         {name:'Projects',destName:'Projects',destPath:'D:\\Shares\\Projects',status:'copying',message:'Copying changes.',percent:40,processed:2000,expected:5000,precheck:{ok:true,problems:[],warnings:[],files:5000,bytes:53687091200},previouslySynced:true,lastSyncUnixMs:Date.now(),createdShare:false,verified:false}]});
  f.vm.inventory=vmwareInventoryFixture();f.vm.plan=vmwarePlanFixture();f.vm.sizing=vmwareSizingFixture(false);f.vm.guest=vmwareGuestFixture('Hyper-V');f.vm.compare=vmwareCompareFixture();
  Object.assign(f.state.vmware,{status:'connected',server:'vc01.example.com',account:'readonly@vsphere.local',message:'Read 4 VM(s) on 3 host(s) from vc01.example.com.',summary:vmwareSummaryFixture(),inventorySerial:1,guestSerial:1,compareSerial:1,outputFolder:'C:\\Reports\\VMware_vc01',reportPath:'C:\\Reports\\VMware_vc01\\VMware-Readiness-Report.html'});
  // Viewports left by 800x600, 1024x768 and 1366x768 screens after the taskbar and window frame.
  for(const size of [{width:784,height:522},{width:1008,height:690},{width:1350,height:690}]){for(const withUpdate of [false,true]){
   f.state.update=withUpdate?{status:'available',title:'Update available',message:'Installed 3.2.10. Latest 99.0.0.',available:true,canCheck:true,canDownload:true,notes:['One','Two','Three']}:{status:'current',title:'Up to date',message:'Installed.',canCheck:true};
   await f.page.setViewportSize(size);await f.page.waitForTimeout(1100);const label=JSON.stringify(size)+' update='+withUpdate;
   const inView=async(selector,minHeight)=>{const box=await f.page.locator(selector).boundingBox();assert(box&&box.x>=0&&box.y>=0&&box.x+box.width<=size.width+1&&box.y+box.height<=size.height+1&&box.height>=minHeight,label+' '+selector+' '+JSON.stringify(box));};
   assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),label);await inView('#helpMenuButton',20);
   await goTool(f,'server');await inView('#startButton',30);await inView('#saveChoicesButton',30);await inView('#configBody',withUpdate?150:200);
   await f.page.locator('#tabButtonCollection').click();await inView('#logView',90);await inView('#logSearch',24);await inView('#progressValue',10);
   await f.page.locator('#tabButtonReport').click();await inView('#emptyLoadPreviousButton',24);await inView('#collapseReportHeaderButton',24);
   const smallText=()=>f.page.evaluate(()=>Array.from(document.querySelectorAll('body *')).filter(e=>e.offsetParent&&e.childNodes.length&&Array.from(e.childNodes).some(n=>n.nodeType===3&&n.nodeValue.trim())&&parseFloat(getComputedStyle(e).fontSize)<10.5).map(e=>e.className||e.id||e.tagName));
   assert.deepEqual(await smallText(),[],label+' report text below 10.5px');
   await f.page.locator('#tabButtonRestore').click();await f.page.locator('#restoreBody').evaluate(e=>e.scrollTop=0);await inView('#restoreReviewButton',28);await inView('#restoreBody',withUpdate?110:150);await inView('#restoreBrowse',24);
   const registry=f.page.locator('.restore-component[data-component="Registry"]');await registry.scrollIntoViewIfNeeded();await registry.locator('input[data-restore-component]').check();if(!await registry.locator('details').evaluate(e=>e.open))await registry.locator('summary').click();
   assert.deepEqual(await smallText(),[],label+' restore text below 10.5px');assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),label+' restore overflow');
   if(size.width===784&&!withUpdate){await f.page.locator('#restoreBody').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:out+'/restore-800x600.png'});}
   await f.page.locator('#restoreReviewButton').click();await inView('#restoreConfirmInput',24);await inView('#restoreConfirmButton',28);assert.deepEqual(await smallText(),[],label+' restore dialog text below 10.5px');
   if(size.width===784&&!withUpdate){await f.page.screenshot({path:out+'/restore-review-800x600.png'});}
   await f.page.locator('#restoreDialogCancel').click();assert(!await f.page.locator('#restoreDialog').isVisible());await registry.locator('input[data-restore-component]').uncheck();
   await goTool(f,'shares');await f.page.locator('#migrateBody').evaluate(e=>e.scrollTop=0);await inView('#migrateBody',withUpdate?110:150);await inView('#migrateOpenLogs',24);await inView('#migrateSource',24);
   await f.page.locator('#migrateLogBlock summary').evaluate(e=>{if(!e.parentNode.open)e.click();});
   for(const target of ['#migrateCheck','#migrateCopy','#migrateCutover','#migrateAliasCheck','#migrateLog']){await f.page.locator(target).scrollIntoViewIfNeeded();await inView(target,target==='#migrateLog'?60:24);}
   assert.deepEqual(await smallText(),[],label+' migrate text below 10.5px');assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),label+' migrate overflow');
   assert(await f.page.locator('#migrateBody').evaluate(e=>e.scrollWidth<=e.clientWidth+1),label+' migrate panel overflow');
   if(size.width===784&&!withUpdate){await f.page.locator('#migrateBody').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:out+'/migrate-800x600.png'});}
   await f.page.locator('#migrateCutover').scrollIntoViewIfNeeded();await f.page.locator('#migrateCutover').click();await inView('#migrateConfirmInput',24);await inView('#migrateConfirmButton',28);assert.deepEqual(await smallText(),[],label+' migrate dialog text below 10.5px');
   await f.page.locator('#migrateDialogCancel').click();assert(!await f.page.locator('#migrateDialog').isVisible());
   await goTool(f,'environment');await f.page.locator('#vmwareBody').evaluate(e=>e.scrollTop=0);await inView('#vmwareBody',withUpdate?110:150);await inView('#vmReadBarToggle',24);
   for(const view of ['env','plan','guest','disks','failover','compare']){await goTool(f,{env:'movevms',disks:'diskcopy'}[view]||view);await inView('[data-tool="'+({env:'movevms',disks:'diskcopy'}[view]||view)+'"]',24);
    for(const target of {env:['#vmInvTree .vm-inv-row','#vmDrawerTitle','.vm-obj-tab'],plan:['#vmSuggest','#vmWriteRunbook'],guest:['[data-pf-mode]','#pfNext'],disks:['#vmReceiveStart','#vmSendFind','#vmSendStart','#vmMediaBuild'],failover:['#fvRefresh'],compare:['#vmCompareRun','#vmCompareBody tr']}[view]){for(let attempt=0;;attempt++){await f.page.locator(target).first().scrollIntoViewIfNeeded();try{await inView(target+':visible >> nth=0',20);break;}catch(e){if(attempt>=2){throw e;}await f.page.waitForTimeout(300);}}}
    assert.deepEqual(await smallText(),[],label+' vmware '+view+' text below 10.5px');assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),label+' vmware overflow');assert(await f.page.locator('#vmwareBody').evaluate(e=>e.scrollWidth<=e.clientWidth+1),label+' vmware panel overflow '+view);}
   if(size.width===784&&!withUpdate){await goTool(f,'environment');await f.page.locator('#vmwareBody').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:out+'/vmware-800x600.png'});}
   await goTool(f,'convert');await inView('#cvStart',28);await inView('#cvSource',24);await inView('#cvBrowse',24);
   for(const target of ['.cv-format[data-format=raw]','#cvTarget','#cvVerify']){await f.page.locator(target).scrollIntoViewIfNeeded();await inView(target,12);}
   assert.deepEqual(await smallText(),[],label+' converter text below 10.5px');assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),label+' converter overflow');
   if(size.width===784&&!withUpdate){await f.page.locator('.cv-body').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:out+'/convert-800x600.png'});}
   await goTool(f,'replicate');await inView('.rp-body',withUpdate?110:150);
   if(await f.page.locator('#rpSetupFold').getAttribute('open')===null){await f.page.locator('#rpSetupFold > summary').click();}if(await f.page.locator('#rpManual').getAttribute('open')===null){await f.page.locator('#rpManual > summary').click();}
   for(const target of ['#rpSetup > summary','#rpAddAddress','#rpAdd','#rpReceiverLink','#rpAgents']){await f.page.locator(target).scrollIntoViewIfNeeded();await inView(target,target==='#rpAdd'?28:12);}
   assert.deepEqual(await smallText(),[],label+' replication text below 10.5px');assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),label+' replication overflow');
   assert(await f.page.locator('.rp-body').evaluate(e=>e.scrollWidth<=e.clientWidth+1),label+' replication panel overflow');
   await goTool(f,'hvbuild');if(await f.page.locator('#hbGuideView').getAttribute('aria-pressed')==='false'){await f.page.locator('#hbGuideView').click();}await f.page.waitForSelector('#hbBlank');await f.page.locator('#hbBlank').scrollIntoViewIfNeeded();await inView('#hbBlank',24);
   if(!await f.page.locator('#hbName').count()){await f.page.locator('#hbBlank').click();}
   await f.page.locator('#hbStorageKind').selectOption('iscsi');if(!await f.page.locator('#hbTestDisk').count()){await f.page.locator('#hbAddNode').click();}
   for(const target of ['#hbName','#hbAddNode','#hbAddSwitch','#hbStorageKind','#hbLoadBalance','#hbPortals','#hbTestDisk','#hbSave','#hbSteps']){await f.page.locator(target).scrollIntoViewIfNeeded();await inView(target,12);}
   assert.deepEqual(await smallText(),[],label+' build Hyper-V hosts text below 10.5px');assert(await f.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),label+' build Hyper-V hosts overflow');
   assert(await f.page.locator('.hb-body').evaluate(e=>e.scrollWidth<=e.clientWidth+1),label+' build Hyper-V hosts panel overflow');
   if(size.width===784&&!withUpdate){await f.page.locator('.hb-body').evaluate(e=>e.scrollTop=0);await f.page.screenshot({path:out+'/hvbuild-800x600.png'});}
   const small=await f.page.evaluate(()=>Array.from(document.querySelectorAll('body *')).filter(e=>e.offsetParent&&e.childNodes.length&&Array.from(e.childNodes).some(n=>n.nodeType===3&&n.nodeValue.trim())&&parseFloat(getComputedStyle(e).fontSize)<10.5).map(e=>e.className||e.id||e.tagName));assert.deepEqual(small,[],label+' text below 10.5px');
   if(size.width===784&&!withUpdate){await f.page.locator('#tabButtonCollection').click();await f.page.screenshot({path:out+'/collection-800x600.png'});await goTool(f,'server');await f.page.screenshot({path:out+'/setup-800x600.png'});}
  }}
 }finally{await f.close();}});
 report.status='passed';
 }finally{await browser.close();}})().catch(e=>{report.status='failed';report.error=e.stack;console.error(e);process.exitCode=1;}).finally(()=>fs.writeFileSync(out+'/results.json',JSON.stringify(report,null,2)));
