/* Discovery (vCenter, ESXi, Hyper-V), plan and runbook, Move VMs, Prepare,
   receivers, guest fix-up, compare, SQL/DC checks and target platforms. */
(function(){
'use strict';
var X=window.__DEMO_INTERNAL__,D=X.D,S=X.S,on=X.on,ok=X.ok,bad=X.bad,J=X.J,clone=X.clone,now=X.now,iso=X.iso,stamp=X.stamp,hhmmss=X.hhmmss,rnd=X.rnd,GB=X.GB,uuid=X.uuid;
var tickers=X.tickers;
var VM={inventory:clone(D.inventory),plan:clone(D.plan),sizing:clone(D.sizing),rolling:null,guest:null,compare:null,attention:clone(D.attention)||[],remember:{enabled:false,entries:[]},others:[],order:1,lastOrder:1};
X.VM=VM;
var suggested={};(D.plan.vms||[]).forEach(function(p){suggested[p.id]={wave:p.wave,hold:p.hold,exclude:p.exclude,why:p.why};});
// The plan starts unsuggested: everything in no wave until Suggest is pressed.
VM.plan.vms.forEach(function(p){if(!p.exclude){p.wave=0;p.hold=false;p.why='';}});VM.plan.waves=[];
var COPYROOT='C:\\ClusterStorage\\Volume1\\Hyper-V\\Copies',VMROOT='C:\\ClusterStorage\\Volume1\\Hyper-V';
var outFolder='D:\\Reports\\VMware_vcenter.example.com';
S.vmware={running:false,action:'',status:'connected',message:'Read 16 VM(s) on 4 host(s) from vcenter.example.com.',server:'vcenter.example.com',account:'EXAMPLE\\svc-migrate',certificate:null,summary:clone(D.summary),inventorySerial:1,
 outputFolder:outFolder,reportPath:outFolder+'\\VMware-Readiness-Report.html',runbookPath:'',runbookDocxPath:'',discoveryPath:outFolder+'\\VMware-Discovery-Report.html',reportDocxPath:outFolder+'\\Discovery-and-Readiness-Report.docx',reportPdfPath:outFolder+'\\Discovery-and-Readiness-Report.pdf',planCsvPath:'',
 guestSerial:0,guestMessage:'',guestError:false,guestWorkPath:'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\Guest-Migration',guestTarget:null,guestAuto:{user:'',hasPassword:false,rememberOn:false},fixups:[],roleChecks:[],
 preflight:{running:false,user:'',hasPassword:false,items:[],message:''},rollback:{running:'',serial:0,records:[]},compareSerial:0,compareError:'',prepare:null,prepareSerial:0,prepareError:'',prepareBatch:null,canPrepare:true,hyperVHere:true,
 move:null,moveSerial:0,moveError:'',moveStatus:null,moveCopyRoot:COPYROOT,hostStorage:{known:true,vhdPath:COPYROOT,vmPath:VMROOT,clustered:true,volumes:[{path:'C:\\ClusterStorage\\Volume1',freeBytes:GB(5017),totalBytes:GB(8192),csv:true},{path:'C:\\ClusterStorage\\Volume2',freeBytes:GB(6246),totalBytes:GB(8192),csv:true}]},
 hvRemote:{connected:false,serial:0},hvBuild:{plan:null,revision:'',steps:[],results:{},saved:[],serial:0,here:X.COMPUTER,checkCatalog:[{id:'identity',number:1,title:'Computer identity',gates:[{step:'read',phase:'pre'},{step:'cluster',phase:'pre'}]},{id:'updates',number:2,title:'Windows updates',gates:[{step:'read',phase:'pre'},{step:'restart',phase:'pre'}]},{id:'iscsi-name',number:3,title:'iSCSI initiator',gates:[{step:'storage',phase:'pre'}]},{id:'adapters',number:4,title:'Network adapters',gates:[{step:'network',phase:'post'},{step:'storage',phase:'post'}]},{id:'management',number:6,title:'Management network',gates:[{step:'network',phase:'post'}]},{id:'jumbo',number:7,title:'Jumbo frames end to end',gates:[{step:'storage',phase:'post'}]},{id:'iscsi-paths',number:8,title:'iSCSI sessions and persistent logins',gates:[{step:'storage',phase:'post'}]},{id:'disks',number:9,title:'Each SAN disk seen once',gates:[{step:'storage',phase:'post'},{step:'csv',phase:'pre'}]},{id:'mpio',number:10,title:'Multipath I/O',gates:[{step:'storage',phase:'post'}]},{id:'host-settings',number:12,title:'Hyper-V host settings',gates:[{step:'hostsettings',phase:'post'}]},{id:'svm-certs',number:13,title:'Shielded VM local certificates',gates:[{step:'cluster',phase:'pre'}]},{id:'validation',number:14,title:'Cluster validation',gates:[{step:'validate',phase:'post'}]},{id:'cluster-health',number:15,title:'Cluster health',gates:[{step:'cluster',phase:'post'},{step:'csv',phase:'post'}]},{id:'restart',number:17,title:'Restart happened',gates:[{step:'restart',phase:'post'}]}],checkFixes:{updates:{id:'updates',title:'What to do',kind:'guidance'},guidance:{id:'guidance',title:'What to do',kind:'guidance'}}},transfers:[],target:{platform:'',server:'',user:'',node:'',connected:false,inventory:null,certificate:null,mediaPath:'',iso:'',isoName:'',receivers:{},created:{},message:'',failed:false,serial:0},
 send:null,sendSerial:0,sendError:'',receiver:{running:false,port:44380,sessions:0,firewall:false,defaultFolder:'D:\\Migration\\Received'},cancelRequested:false,planCopy:null,logs:[],startedAtUnixMs:0,endedAtUnixMs:0,lastServer:'vcenter.example.com',lastUser:'EXAMPLE\\svc-migrate',remember:VM.remember};
var V=S.vmware;
conns();
function vlog(t){V.logs.push({text:stamp()+' '+t});if(V.logs.length>400){V.logs.splice(0,V.logs.length-400);}}
X.vlog=vlog;
vlog('[INFO] Read 16 VMs, 4 hosts, 4 datastores and 4 networks from vcenter.example.com (vCenter Server 8.0.2).');

/* generic running step */
var act=null;
function begin(action,status,message,steps,finish){V.running=true;V.action=action;V.status=status;V.message=message;V.startedAtUnixMs=now();V.endedAtUnixMs=0;V.cancelRequested=false;act={steps:steps||[],i:0,finish:finish,t:0};vlog('[INFO] '+message);}
function end(status,message){V.running=false;V.action='';V.status=status;V.message=message;V.endedAtUnixMs=now();act=null;vlog((/failed/.test(status)?'[ERROR] ':'[OK] ')+message);}
X.vmBusy=function(){return V.running;};
tickers.push(function(){
 if(!act){return;}
 if(V.cancelRequested&&act.cancel!==false){var f=act.onCancel;act=null;V.running=false;V.action='';V.status='connected';V.message='Stopped.';V.cancelRequested=false;if(f){f();}vlog('[WARN] Stopped by the operator.');return;}
 act.t++;var s=act.steps[act.i];
 if(s&&act.t>=(s.at||0)){act.i++;if(s.log){vlog('[INFO] '+s.log);}if(s.msg){V.message=s.msg;}if(s.fn){s.fn();}return;}
 if(!s&&act.t>=1){var fin=act.finish;act=null;if(fin){fin();}}
});

function findVM(id){return VM.inventory.vms.filter(function(v){return v.id===id;})[0];}
function findVMByName(n){return VM.inventory.vms.filter(function(v){return v.name.toLowerCase()===String(n).toLowerCase();})[0];}
X.findVM=findVM;X.findVMByName=findVMByName;
function summarize(inv){var s={server:inv.server,serverType:inv.serverType,product:inv.product,collectedAt:inv.collectedAt.replace('T',' ').slice(0,16),hosts:inv.hosts.length,clusters:inv.clusters.length,datastores:inv.datastores.length,networks:inv.networks.length,vms:0,templates:0,poweredOn:0,vcpus:0,memoryBytes:0,provisionedBytes:0,usedBytes:0,snapshots:0,staticIpVms:0,readiness:[]};
 var by={};inv.vms.forEach(function(v){if(v.template){s.templates++;return;}s.vms++;if(v.powerState==='poweredOn'){s.poweredOn++;}s.vcpus+=v.cpus||0;s.memoryBytes+=(v.memoryMb||0)*1048576;s.provisionedBytes+=v.provisionedBytes||0;s.usedBytes+=v.usedBytes||0;s.snapshots+=(v.snapshots||[]).length;if((v.nics||[]).some(function(n){return n.static;})){s.staticIpVms++;}
  (v.readiness||[]).forEach(function(r){var b=by[r.target]=by[r.target]||{target:r.target,ready:0,review:0,blocked:0,skip:0};b[r.status]=(b[r.status]||0)+1;});});
 s.readiness=Object.keys(by).map(function(k){return by[k];});return s;}
X.summarize=summarize;
function invResponse(){var rolling=VM.plan.scenario==='rolling';return {ok:true,serial:V.inventorySerial,inventory:VM.inventory,plan:VM.plan,sizing:rolling?clone(D.rollingSizing):VM.sizing,rolling:rolling?clone(D.rollingReport):null,scenarios:clone(D.scenarios),attention:VM.inventory&&VM.inventory.serverType==='Hyper-V host'?[]:VM.attention};}

/* ---------- Discovery ---------- */
on('/api/vmware/inventory',function(){return J(200,VM.inventory?invResponse():{ok:true,inventory:null});});
on('/api/vmware/connect',function(q){
 if(V.running&&V.action!=='connect'){return bad('Wait for '+V.action+' to finish.');}
 var server=String(q.data.server||'vcenter.example.com').trim()||'vcenter.example.com',user=q.data.user||'EXAMPLE\\svc-migrate';
 var known=VM.remember.enabled&&VM.remember.entries.some(function(e){return !e.kind&&String(e.server).toLowerCase()===server.toLowerCase()&&String(e.user).toLowerCase()===String(user).toLowerCase();});
 if(!q.data.password&&!q.data.remembered&&!known){return bad('Type the password for '+user+'.');}
 V.server=server;V.account=user;V.certificate=null;V.lastServer=server;V.lastUser=user;
 if(VM.remember.enabled||q.data.remember){VM.remember.enabled=true;VM.remember.entries=VM.remember.entries.filter(function(e){return e.server!==server;}).concat([{server:server,user:user}]);}
 begin('connect','connecting','Connecting to '+server+' as '+user+'.',[
  {at:1,log:'Signed in to '+server+' (VMware vCenter Server 8.0.2). The certificate is trusted by Windows.',msg:'Reading hosts, clusters and licences.'},
  {at:2,log:'Read 4 hosts in 2 clusters, with their hardware, BIOS, network, storage and licences.',msg:'Reading datastores and networks.'},
  {at:1,log:'Read 4 datastores and 4 networks (2 distributed port groups).',msg:'Reading virtual machines.'},
  {at:2,log:'Read 16 virtual machines with their disks, adapters, snapshots and guest details from VMware Tools.',msg:'Checking readiness for every target.'},
  {at:1,log:'Wrote the readiness and discovery reports (HTML, Word, PDF) and the CSV files to '+outFolder+'.'}
 ],function(){forward(server,'vsphere');if(!VM.inventory){VM.inventory=clone(D.inventory);VM.inventory.vms.forEach(function(v){if(/win/i.test(v.guestOs||'')&&v.powerState==='poweredOn'){v.roleScan=X.demoRoleScan(v);}});VM.plan=clone(D.plan);VM.plan.vms.forEach(function(p){if(!p.exclude){p.wave=0;p.hold=false;p.why='';}});VM.plan.waves=[];}var inv=VM.inventory;inv.server=server;inv.collectedAt=iso().slice(0,19)+'Z';V.summary=summarize(inv);V.inventorySerial++;V.outputFolder=outFolder;V.reportPath=outFolder+'\\VMware-Readiness-Report.html';V.discoveryPath=outFolder+'\\VMware-Discovery-Report.html';
  VM.plan.server=server;conns();end('connected','Read '+V.summary.vms+' VM(s) on '+V.summary.hosts+' host(s) from '+server+'.');});
 return J(202,{ok:true});
});
function hypervInventory(host){
 var src=D.inventory,names=['WEB01','WEB02','MON01','PRINT01','BR-APP01'];
 var vms=src.vms.filter(function(v){return names.indexOf(v.name)>=0;}).map(function(v,i){var m=clone(v);m.id='hv-'+(100+i);m.source='hyperv';m.datacenter=host;m.cluster='HVCLU01';m.host=host;m.folder='';m.toolsStatus='';m.toolsVersion='';m.hardwareVersion='9.0';m.firmware='efi';m.vtpm=false;m.encrypted=false;m.changeTracking=true;
  m.disks=(m.disks||[]).map(function(d,j){return Object.assign(d,{controller:'SCSI',datastore:'CSV1',file:'C:\\ClusterStorage\\Volume1\\Hyper-V\\'+m.name+'\\'+m.name+(j?'_'+j:'')+'.vhdx',localPath:'\\\\'+host+'\\C$\\ClusterStorage\\Volume1\\Hyper-V\\'+m.name+'\\'+m.name+(j?'_'+j:'')+'.vhdx'});});
  m.nics=(m.nics||[]).map(function(n){return Object.assign(n,{adapterType:'Synthetic',network:'SET-vSwitch0',mac:'00:15:5d:0a:2'+i+':01'});});m.snapshots=[];
  var gen={severity:'info',code:'generation',message:'Generation 2 VM: created as Generation 2.',action:''};
  m.readiness=[{target:'hyperv',status:'ready',generation:2,findings:[gen,{severity:'info',code:'already-hyperv',message:'Already on Hyper-V: it moves to another host as it is, with its integration services.',action:''}]},
   {target:'scale',status:'review',findings:[{severity:'warning',code:'virtio-drivers',message:'Windows needs VirtIO drivers to boot from Scale HyperCore\'s disk controller.',action:'Install the Scale Computing guest tools before cutover.'}]},
   {target:'nutanix',status:'review',findings:[{severity:'warning',code:'virtio-drivers',message:'Windows needs VirtIO drivers to boot on Nutanix AHV.',action:'Install the Nutanix VirtIO drivers before cutover.'}]},
   {target:'proxmox',status:'review',findings:[{severity:'warning',code:'virtio-drivers',message:'Windows needs VirtIO drivers to boot on Proxmox VE.',action:'Install the virtio-win drivers before cutover.'}]}];
  if(/Linux|Red Hat|Ubuntu/.test(m.guestOs)){m.readiness.forEach(function(r){if(r.target!=='hyperv'){r.status='ready';r.findings=[{severity:'info',code:'linux-virtio',message:'Linux includes the VirtIO drivers.',action:''}];}});}
  return m;});
 return {schema:1,server:host,serverType:'Hyper-V host',product:'Microsoft Windows Server 2022 Datacenter (Hyper-V)',collectedAt:iso().slice(0,19)+'Z',datacenters:[host],
  clusters:[{name:'HVCLU01',datacenter:host,hosts:1,ha:true,drs:false,cpuCores:48,memoryBytes:GB(384)}],
  hosts:[{name:host,datacenter:host,cluster:'HVCLU01',vendor:'Example Systems',model:'R750',cpuModel:'Example Xeon Silver 4316',sockets:2,cores:32,threads:64,memoryBytes:GB(384),version:'Microsoft Windows Server 2022 Datacenter',build:'20348',connectionState:'connected',
   details:{serialNumber:'EXS-48213',biosVendor:'Example Systems',biosVersion:'1.14.2',bootTime:'2026-11-02T05:40:00Z',managementIp:'10.20.0.21/24',domain:'example.com',hostName:host.split('.')[0],hyperV:{vmPath:'C:\\ClusterStorage\\Volume1\\Hyper-V',vhdPath:'C:\\ClusterStorage\\Volume1\\Hyper-V\\Disks',enhancedSession:'On',numaSpanning:'On',liveMigration:'On',liveMigrationMax:2}}}],
  licenses:[],datastores:[{name:'CSV1',datacenter:host,type:'CSV',capacityBytes:GB(8192),freeBytes:GB(5017),provisionedBytes:GB(2600),accessible:true,shared:true,vmCount:5,hosts:[host]}],
  networks:[{name:'SET-vSwitch0',datacenter:host,kind:'External',switch:'SET-vSwitch0',vlan:'',vmCount:5}],warnings:[],vms:vms};
}
on('/api/vmware/hyperv',function(q){
 if(V.running){return bad('Wait for '+V.action+' to finish.');}
 var host=String(q.data.host||'hv02.example.com').trim()||'hv02.example.com';
 begin('hyperv','connecting','Reading Hyper-V host '+host+'.',[
  {at:1,log:'Connected to '+host+' through CIM over WinRM (root\\virtualization\\v2). Nothing is changed on the host.'},
  {at:2,log:'Read 5 virtual machines, their virtual hard disks, switches and VLANs.'}],
  function(){forward(host,'hyperv');
   VM.inventory=hypervInventory(host);V.server=host;V.account=q.data.user||X.ACCOUNT;V.summary=summarize(VM.inventory);V.inventorySerial++;
   VM.plan={schema:1,server:host,target:'hyperv',networks:[{source:'SET-vSwitch0',sourceVlan:'',targetName:'SET-vSwitch0',targetVlan:''}],storage:[{source:'CSV1',target:''}],capacity:clone(D.plan.capacity),vms:VM.inventory.vms.map(function(v){return {id:v.id,name:v.name,wave:0,hold:false,exclude:false,notes:''};}),waves:[]};
   conns();end('connected','Read '+VM.inventory.vms.length+' VM(s) from Hyper-V host '+host+'.');});
 return J(202,{ok:true});
});
/* Any number of connections at once (rule 102): vCenters, ESXi hosts and
   Hyper-V hosts, each in its own tab (grouped by platform on the page). The
   ones not shown wait in VM.others; switching reads nothing. */

function kindOf(inv){return inv&&inv.serverType==='Hyper-V host'?'hyperv':'vsphere';}
function same(a,b){a=String(a||'').toLowerCase();b=String(b||'').toLowerCase();return a===b||a.split('.')[0]===b.split('.')[0]&&!/^[\d.]+$/.test(a);}
function park(){if(VM.inventory){VM.others.push({inventory:VM.inventory,plan:VM.plan,summary:V.summary,server:VM.inventory.server,account:V.account,order:VM.order});}VM.inventory=null;VM.plan=null;V.summary=null;V.server='';V.account='';VM.order=++VM.lastOrder;}
function show(i){var o=VM.others.splice(i,1)[0];park();VM.inventory=o.inventory;VM.plan=o.plan;V.summary=o.summary;V.server=o.server;V.account=o.account;VM.order=o.order;}
function forward(server,kind){if(VM.inventory&&kindOf(VM.inventory)===kind&&same(VM.inventory.server,server)){return;}for(var i=0;i<VM.others.length;i++){if(kindOf(VM.others[i].inventory)===kind&&same(VM.others[i].inventory.server,server)){show(i);return;}}park();}
function connOf(inv,account,active,signed){var hv=inv.serverType==='Hyper-V host';return {server:inv.server,kind:hv?'hyperv':'vsphere',serverType:inv.serverType,product:inv.product,account:account||'',signedIn:!hv&&!!signed,active:active,vms:inv.vms.length,hosts:inv.hosts.length,collectedAt:inv.collectedAt,target:'hyperv',ready:0,review:0,blocked:0,skip:0};}
function connCount(c,inv){inv.vms.forEach(function(v){var r=(v.readiness||[]).filter(function(x){return x.target===c.target;})[0],st=r?r.status:'review';c[{ready:'ready',blocked:'blocked',skip:'skip'}[st]||'review']++;});return c;}
function conns(){var all=[];if(VM.inventory){all.push({c:connCount(connOf(VM.inventory,V.account,true,true),VM.inventory),o:VM.order});}VM.others.forEach(function(o){all.push({c:connCount(connOf(o.inventory,o.account,false,true),o.inventory),o:o.order});});all.sort(function(a,b){return a.o-b.o;});V.connections=all.map(function(x){return x.c;});}
X.vmConns=conns;
on('/api/vmware/switch',function(q){
 if(V.running){return bad('Wait for '+V.action+' to finish.');}
 var i=-1;VM.others.forEach(function(o,k){if(String(o.inventory.server).toLowerCase()===String(q.data.server||'').toLowerCase()){i=k;}});
 if(i<0){return bad((q.data.server||'That server')+' is not open in Discovery.');}
 var was=V.server;show(i);
 V.inventorySerial++;V.status='connected';V.message='Showing '+V.server+'. '+(was?was+' stays open.':'');conns();vlog('[INFO] Showing '+V.server+' (already read; nothing was read again).');
 return ok({serial:V.inventorySerial});
});
/* Where VMs are moved from (rule 138): the open tabs, a saved read of
   vcenter.example.com and a recorded Hyper-V host whose server is gone. */
on('/api/vmware/sources',function(){
 var list=(V.connections||[]).map(function(c){return {key:c.kind+':'+String(c.server).toLowerCase(),server:c.server,kind:c.kind,serverType:c.serverType,open:true,active:!!c.active,signedIn:!!c.signedIn,account:c.account,vms:c.vms,hosts:c.hosts,readAt:c.collectedAt,saved:true,folder:'C:\\Reports\\'+(c.kind==='hyperv'?'HyperV_':'VMware_')+c.server,recorded:c.hosts};});
 if(!list.some(function(e){return e.kind==='vsphere'&&same(e.server,'vcenter.example.com');})){list.push({key:'vsphere:vcenter.example.com',server:'vcenter.example.com',kind:'vsphere',serverType:'vCenter Server',vms:D.inventory.vms.length,hosts:D.inventory.hosts.length,readAt:'2026-11-20T12:00:00Z',saved:true,folder:'C:\\Reports\\VMware_vcenter.example.com',savedAt:'2026-11-20T12:00:00Z',recorded:D.inventory.hosts.length});}
 list.push({key:'hyperv:hv-old.example.com',server:'hv-old.example.com',kind:'hyperv',serverType:'Hyper-V host',recorded:2,removed:1,readAt:'2026-11-18T09:00:00Z'});
 return ok({sources:list});
});
on('/api/vmware/open-inventory',function(){forward('vcenter.example.com','vsphere');if(!VM.inventory){VM.inventory=clone(D.inventory);VM.plan=clone(D.plan);}conns();V.summary=summarize(VM.inventory);V.server=VM.inventory.server;V.inventorySerial++;V.status='connected';V.message='Opened the saved inventory of vcenter.example.com (read 2026-11-20 12:00).';return ok({selected:true});});
on('/api/vmware/reset',function(q){if(V.running){return bad('Wait for the running step.');}
 var server=String((q.data||{}).server||'');
 if(server&&!(VM.inventory&&same(server,VM.inventory.server))){VM.others=VM.others.filter(function(o){return String(o.inventory.server).toLowerCase()!==server.toLowerCase();});V.inventorySerial++;conns();return ok({serial:V.inventorySerial});}
 var order=VM.order,best=-1;VM.others.forEach(function(o,k){if(o.order<order&&(best<0||o.order>VM.others[best].order)){best=k;}});if(best<0){VM.others.forEach(function(o,k){if(best<0||o.order<VM.others[best].order){best=k;}});}
 VM.inventory=null;VM.plan=null;
 if(best>=0){var o=VM.others.splice(best,1)[0];VM.inventory=o.inventory;VM.plan=o.plan;V.summary=o.summary;V.server=o.server;V.account=o.account;VM.order=o.order;V.status='connected';V.message='Showing '+o.server+'.';}
 else{V.summary=null;V.server='';V.account='';V.status='idle';V.message='';}
 V.inventorySerial++;conns();return ok({serial:V.inventorySerial});});
on('/api/vmware/cancel',function(){V.cancelRequested=true;return J(202,{ok:true});});
on('/api/vmware/remember',function(q){var r=VM.remember;if(q.method==='POST'){if(typeof q.data.enabled==='boolean'){r.enabled=q.data.enabled;if(!r.enabled){r.entries=[];}}if(q.data.forget){r.entries=r.entries.filter(function(e){return e.server!==q.data.forget;});}}return ok({remember:r});});

/* ---------- Live Hyper-V utilization (rule 92): synthetic, moving ---------- */
var perf={host:'',hist:{},times:[],account:'',walk:{}};
function wander(k,lo,hi,step){var v=perf.walk[k];if(v===undefined){v=lo+(hi-lo)*Math.random();}v+=(Math.random()-0.5)*step;v=Math.max(lo,Math.min(hi,v));perf.walk[k]=v;return v;}
function perfView(){
 var inv=VM.inventory,at=Math.floor(now()/10000)*10000;
 if(perf.host!==inv.server||!perf.times.length){perf.host='';for(var i=30;i>0;i--){perfSample(at-i*10000);}}
 return perfSample(at);
}
function perfSample(atMs){
 var inv=VM.inventory,host=inv.server,short=function(n){return String(n).split('.')[0].toUpperCase();};
 if(perf.host!==host){perf={host:host,hist:{},times:[],account:perf.account,walk:{}};}
 var hosts=inv.hosts.map(function(h){var n=short(h.name),mem=h.memoryBytes||GB(384);return {name:n,state:'up',error:'',model:h.model||'',osName:'Microsoft Windows Server 2025 Datacenter',logicalProcessors:(h.sockets||2)*24,cpuSource:'hypervisor',
  cpuPercent:wander(n+'c',8,70,9),memoryTotal:mem,memoryFree:mem*(1-wander(n+'m',35,60,2)/100),netRxBps:wander(n+'r',2e6,60e6,8e6),netTxBps:wander(n+'t',1e6,30e6,4e6),netLinkBps:2*25e9,diskReadBps:wander(n+'dr',1e6,90e6,1e7),diskWriteBps:wander(n+'dw',1e6,40e6,6e6),vmsRunning:0,vmsTotal:0};});
 var vms=inv.vms.filter(function(v){return !v.template;}).map(function(v){var on=v.powerState==='poweredOn',h=short(v.host||hosts[0].name),hh=hosts.filter(function(x){return x.name===h;})[0]||hosts[0];hh.vmsTotal++;if(on){hh.vmsRunning++;}
  return {id:String(v.id).toUpperCase(),name:v.name,host:hh.name,state:on?'running':'off',vcpus:v.cpus||2,cpuPercent:on?wander(v.id+'c',1,85,12):0,memoryMB:on?(v.memoryMb||4096):0,memoryAvailablePercent:on?wander(v.id+'m',15,70,3):0,uptimeSeconds:on?86400*3+Math.round(now()/1000)%86400:0,heartbeat:on?'ok':''};});
 var t={processors:0,hostsUp:hosts.length,hosts:hosts.length,vmsRunning:0,vms:vms.length,vcpusRunning:0,memoryUsed:0,memoryTotal:0,netBps:0,netRxBps:0,netTxBps:0,netLinkBps:0,diskReadBps:0,diskWriteBps:0},cpuW=0;
 hosts.forEach(function(h){t.processors+=h.logicalProcessors;cpuW+=h.cpuPercent*h.logicalProcessors;t.memoryTotal+=h.memoryTotal;t.memoryUsed+=h.memoryTotal-h.memoryFree;t.netRxBps+=h.netRxBps;t.netTxBps+=h.netTxBps;t.netLinkBps+=h.netLinkBps;t.diskReadBps+=h.diskReadBps;t.diskWriteBps+=h.diskWriteBps;});
 t.cpuPercent=t.processors?cpuW/t.processors:0;t.netBps=t.netRxBps+t.netTxBps;vms.forEach(function(v){if(v.state==='running'){t.vmsRunning++;t.vcpusRunning+=v.vcpus;}});
 var vols=(inv.datastores||[]).map(function(d){return {path:'C:\\ClusterStorage\\'+d.name,label:d.name,fileSystem:'CSVFS',capacity:d.capacityBytes,free:d.freeBytes,csv:true,host:hosts[0].name};});
 t.storageCapacity=0;t.storageFree=0;vols.forEach(function(x){t.storageCapacity+=x.capacity;t.storageFree+=x.free;});t.storageKind='csv';
 var at=new Date(atMs);
 if(!perf.times.length||perf.times[perf.times.length-1]!==at.getTime()){perf.times.push(at.getTime());var add=function(k,v){(perf.hist[k]=perf.hist[k]||[]).push(v);};
  add('total:cpu',t.cpuPercent);add('total:mem',t.memoryUsed*100/t.memoryTotal);add('total:net',t.netBps);add('total:disk',t.diskReadBps+t.diskWriteBps);
  hosts.forEach(function(h){var k='host:'+h.name+':';add(k+'cpu',h.cpuPercent);add(k+'mem',(h.memoryTotal-h.memoryFree)*100/h.memoryTotal);add(k+'net',h.netRxBps+h.netTxBps);add(k+'disk',h.diskReadBps+h.diskWriteBps);});
  vms.forEach(function(v){if(v.state==='running'){add('vm:'+v.id+':cpu',v.cpuPercent);add('vm:'+v.id+':mem',v.memoryMB);}});
  if(perf.times.length>90){perf.times.shift();Object.keys(perf.hist).forEach(function(k){perf.hist[k]=perf.hist[k].slice(-90);});}}
 return {ok:true,host:host,status:'live',error:'',account:perf.account,cluster:(inv.clusters[0]||{}).name||'',interval:10,at:at.toISOString(),warming:perf.times.length<2,totals:t,hosts:hosts,vms:vms,volumes:vols,times:perf.times,history:perf.hist,warnings:[]};
}
on('/api/hvperf',function(q){
 if(q.method==='POST'){perf.account=q.data.user||'';return ok();}
 if(!VM.inventory||VM.inventory.serverType!=='Hyper-V host'){return ok({host:'',status:'starting'});}
 return ok(perfView());
});

/* ---------- Live vSphere utilization (rule 93): synthetic, moving ---------- */
var vperf={host:'',hist:{},times:[],walk:{}};
function vwander(k,lo,hi,step){var v=vperf.walk[k];if(v===undefined){v=lo+(hi-lo)*Math.random();}v+=(Math.random()-0.5)*step;v=Math.max(lo,Math.min(hi,v));vperf.walk[k]=v;return v;}
function vperfView(){var at=Math.floor(now()/20000)*20000;if(vperf.host!==VM.inventory.server||!vperf.times.length){vperf.host='';for(var i=30;i>0;i--){vperfSample(at-i*20000);}}return vperfSample(at);}
function vperfSample(atMs){
 var inv=VM.inventory,host=inv.server,U=function(x){return String(x).toUpperCase();};
 if(vperf.host!==host){vperf={host:host,hist:{},times:[],walk:{}};}
 var hosts=inv.hosts.map(function(h){var n=h.name,mem=h.memoryBytes||GB(512),mhz=(h.cpuMhz||2600)*((h.cores||(h.sockets||2)*16)),cpu=vwander(n+'c',10,72,8);
  return {name:n,state:h.maintenance?'maintenance':'up',error:'',cluster:h.cluster||'',datacenter:h.datacenter||'',cpuSource:'vSphere',model:((h.vendor||'')+' '+(h.model||'')).trim(),osName:'VMware ESXi '+(h.version||'8.0.2'),
   logicalProcessors:h.threads||(h.sockets||2)*32,cpuPercent:cpu,cpuTotalMhz:mhz,cpuUsedMhz:mhz*cpu/100,memoryTotal:mem,memoryFree:mem*(1-vwander(n+'m',30,65,2)/100),netRxBps:vwander(n+'r',2e6,80e6,8e6),netTxBps:vwander(n+'t',1e6,40e6,4e6),netLinkBps:4*10e9,
   diskReadBps:vwander(n+'dr',2e6,120e6,1e7),diskWriteBps:vwander(n+'dw',1e6,60e6,6e6),ratesRead:true,vmsRunning:0,vmsTotal:0};});
 var vms=inv.vms.filter(function(v){return !v.template;}).map(function(v){var on=v.powerState==='poweredOn',hh=hosts.filter(function(x){return x.name===v.host;})[0]||hosts[0];hh.vmsTotal++;if(on){hh.vmsRunning++;}
  var mem=v.memoryMb||4096;return {id:v.id,name:v.name,host:hh.name,state:on?'running':'off',vcpus:v.cpus||2,cpuPercent:on?vwander(v.id+'c',1,85,12):0,memoryMB:on?mem*vwander(v.id+'m',0.6,1,0.05):0,activeMB:on?mem*vwander(v.id+'a',0.05,0.4,0.05):0,
   readyPercent:on?vwander(v.id+'r',0.1,6,1):0,netBps:on?vwander(v.id+'n',1e4,8e6,1e6):0,diskBps:on?vwander(v.id+'d',1e5,30e6,3e6):0,ratesRead:on,uptimeSeconds:on?86400*5+Math.round(now()/1000)%86400:0,heartbeat:on?(v.toolsRunning===false?'noContact':'ok'):''};});
 var vols=(inv.datastores||[]).map(function(d){return {path:d.name,label:d.name,fileSystem:d.type||'VMFS',capacity:d.capacityBytes,free:d.freeBytes,datacenter:d.datacenter||'',hostNames:(d.hosts||[]).slice(),provisioned:d.provisionedBytes||0,host:''};});
 var t={processors:0,hostsUp:hosts.length,hosts:hosts.length,vmsRunning:0,vms:vms.length,vcpusRunning:0,memoryUsed:0,memoryTotal:0,netBps:0,netRxBps:0,netTxBps:0,netLinkBps:0,diskReadBps:0,diskWriteBps:0,storageCapacity:0,storageFree:0,storageKind:'volumes'},cpuW=0;
 hosts.forEach(function(h){t.processors+=h.logicalProcessors;cpuW+=h.cpuPercent*h.logicalProcessors;t.memoryTotal+=h.memoryTotal;t.memoryUsed+=h.memoryTotal-h.memoryFree;t.netRxBps+=h.netRxBps;t.netTxBps+=h.netTxBps;t.netLinkBps+=h.netLinkBps;t.diskReadBps+=h.diskReadBps;t.diskWriteBps+=h.diskWriteBps;});
 t.cpuPercent=t.processors?cpuW/t.processors:0;t.netBps=t.netRxBps+t.netTxBps;vms.forEach(function(v){if(v.state==='running'){t.vmsRunning++;t.vcpusRunning+=v.vcpus;}});vols.forEach(function(x){t.storageCapacity+=x.capacity;t.storageFree+=x.free;});
 var at=new Date(atMs);
 if(!vperf.times.length||vperf.times[vperf.times.length-1]!==at.getTime()){vperf.times.push(at.getTime());var add=function(k,v){(vperf.hist[k]=vperf.hist[k]||[]).push(v);};
  var group=function(key,list){if(!list.length){return;}var c=0,w=0,mt=0,mu=0,net=0,disk=0;list.forEach(function(h){c+=h.cpuPercent*h.logicalProcessors;w+=h.logicalProcessors;mt+=h.memoryTotal;mu+=h.memoryTotal-h.memoryFree;net+=h.netRxBps+h.netTxBps;disk+=h.diskReadBps+h.diskWriteBps;});add(key+'cpu',w?c/w:0);add(key+'mem',mt?mu*100/mt:0);add(key+'net',net);add(key+'disk',disk);};
  group('total:',hosts);hosts.forEach(function(h){group('host:'+U(h.name)+':',[h]);});
  var cl={},dc={};hosts.forEach(function(h){if(h.cluster){(cl[h.datacenter+'/'+h.cluster]=cl[h.datacenter+'/'+h.cluster]||[]).push(h);}if(h.datacenter){(dc[h.datacenter]=dc[h.datacenter]||[]).push(h);}});
  Object.keys(cl).forEach(function(k){group('cluster:'+U(k)+':',cl[k]);});Object.keys(dc).forEach(function(k){group('dc:'+U(k)+':',dc[k]);});
  vms.forEach(function(v){if(v.state==='running'){add('vm:'+U(v.id)+':cpu',v.cpuPercent);add('vm:'+U(v.id)+':mem',v.memoryMB);}});
  vols.forEach(function(x){if(x.capacity){add('ds:'+U(x.datacenter+'/'+x.path)+':used',(x.capacity-x.free)*100/x.capacity);}});
  Object.keys(vperf.hist).forEach(function(k){while(vperf.hist[k].length<vperf.times.length){vperf.hist[k].unshift(-1);}});
  if(vperf.times.length>90){vperf.times.shift();Object.keys(vperf.hist).forEach(function(k){vperf.hist[k]=vperf.hist[k].slice(-90);});}}
 return {ok:true,host:host,status:'live',error:'',account:V.account||'readonly@vsphere.local',cluster:'',interval:20,at:at.toISOString(),warming:vperf.times.length<2,totals:t,hosts:hosts,vms:vms,volumes:vols,times:vperf.times,history:vperf.hist,warnings:[]};
}
on('/api/vcperf',function(){
 if(!VM.inventory||VM.inventory.serverType==='Hyper-V host'){return bad('Open the vCenter or ESXi host in Discovery first.');}
 return ok(vperfView());
});

/* ---------- Plan and runbook ---------- */
on('/api/vmware/plan',function(q){
 var d=q.data;if(!d.plan){return bad('The plan is missing.');}
 VM.plan=clone(d.plan);
 if(d.suggest){
  var waveOf={};VM.plan.vms.forEach(function(p){var sg=suggested[p.id];if(!sg){return;}if(p.manual&&!d.resetManual){return;}p.manual=false;p.wave=sg.wave;p.hold=sg.hold;p.why=sg.why;});
  VM.plan.waves=(VM.plan.waves||[]).filter(function(w){return w.edited&&!d.resetManual;});
  (D.plan.waves||[]).forEach(function(w){if(!VM.plan.waves.some(function(x){return x.wave===w.wave;})){VM.plan.waves.push(clone(w));}});
  VM.plan.waves.sort(function(a,b){return a.wave-b.wave;});VM.plan.waveSize=d.waveSize||0;
 }
 if(VM.plan.scenario==='rolling'){var rp=D.rollingPlan;VM.plan.rolling=VM.plan.rolling||{autoCapacity:true,stages:[],sourceCluster:''};
  if(!VM.plan.rolling.sourceCluster){VM.plan.rolling.sourceCluster='Production';}
  if(d.suggestStages||!VM.plan.rolling.stages.length&&d.suggestStages!==false){VM.plan.rolling.stages=clone(rp.rolling.stages);if(!d.keepWaves){VM.plan.vms.forEach(function(p){var rv=(rp.vms||[]).filter(function(x){return x.id===p.id;})[0];if(rv){p.wave=rv.wave;p.hold=rv.hold;p.why=rv.why;}});VM.plan.waves=clone(rp.waves||VM.plan.waves);}}
  if(VM.plan.rolling.autoCapacity){VM.plan.capacity=clone(rp.capacity);}}
 VM.plan.updatedAt=iso();
 var rolling=VM.plan.scenario==='rolling';
 return ok({plan:VM.plan,sizing:rolling?clone(D.rollingSizing):VM.sizing,rolling:rolling?clone(D.rollingReport):null,saved:true});
});
on('/api/vmware/export-plan',function(){V.runbookPath=outFolder+'\\Migration-Runbook.html';V.planCsvPath=outFolder+'\\Migration-Plan.csv';V.runbookDocxPath=outFolder+'\\Migration-Runbook.docx';vlog('[OK] Wrote the runbook (HTML and Word) and the plan CSV to '+outFolder+'.');return ok();});

/* ---------- Prepare source (snapshots, shutdown, vTPM, decrypt) ---------- */
function prepareSteps(vm,steps){var out=[];
 if(steps.snapshots&&(vm.snapshots||[]).length){out.push(['Removing '+vm.snapshots.length+' snapshot(s)','Deleted '+vm.snapshots.length+' snapshot(s) and consolidated the disks.',function(){vm.snapshots=[];vm.consolidationNeeded=false;}]);}
 if(steps.shutdown&&vm.powerState==='poweredOn'){out.push(['Shutting the guest down through VMware Tools','Shut down the guest.',function(){vm.powerState='poweredOff';}]);}
 if(steps.vtpm&&vm.vtpm){out.push(['Removing the virtual TPM','Removed the virtual TPM.',function(){vm.vtpm=false;}]);}
 if(steps.decrypt&&vm.encrypted){out.push(['Decrypting the VM and its disks','Decrypted the VM and its disks.',function(){vm.encrypted=false;(vm.disks||[]).forEach(function(d){d.encrypted=false;});}]);}
 if(!out.length){out.push(['Checking','Nothing needed changing.',function(){}]);}
 return out;}
function clearFindings(vm){(vm.readiness||[]).forEach(function(r){r.findings=(r.findings||[]).filter(function(f){return !/snapshot|encrypt|consolid/.test(f.code);});if(r.status==='blocked'&&!r.findings.some(function(f){return f.severity==='blocker';})){r.status=r.findings.some(function(f){return f.severity==='warning';})?'review':'ready';}});}
on('/api/vmware/prepare',function(q){
 if(V.running){return bad('Wait for '+V.action+' to finish.');}
 var d=q.data,items=d.items||[{vmId:d.vmId,steps:d.steps||{}}];
 var list=items.map(function(it){var vm=findVM(it.vmId);return {vm:vm,steps:prepareSteps(vm,it.steps||{})};}).filter(function(x){return x.vm;});
 if(!list.length){return bad('Choose a VM.');}
 V.prepareBatch=d.items?list.map(function(x){return {id:x.vm.id,vm:x.vm.name,state:'waiting',done:[],skipped:[],step:'',percent:-1};}):null;
 var seq=[];list.forEach(function(x,i){x.steps.forEach(function(st,j){seq.push({at:j===0&&i===0?0:1,msg:x.vm.name+': '+st[0]+'.',log:x.vm.name+': '+st[0]+'.',fn:function(){var b=V.prepareBatch&&V.prepareBatch[i];if(b){b.state='running';b.step=st[0];b.percent=-1;b.task='';b.startedAt=b.startedAt||iso();}}});
   var task=/snapshot/i.test(st[0])?'Deleting snapshots and consolidating':(/TPM/.test(st[0])?'Removing the virtual TPM':(/Decrypt/.test(st[0])?'Decrypting':''));if(task){seq.push({at:1,fn:function(){var b=V.prepareBatch&&V.prepareBatch[i];if(b&&b.state==='running'){b.task=task;b.percent=45;}}});}
   seq.push({at:/Decrypt/.test(st[0])?4:2,fn:function(){st[2]();var b=V.prepareBatch&&V.prepareBatch[i];if(b){b.done.push(st[1]);b.percent=-1;b.task='';if(j===x.steps.length-1){b.state='done';b.step='';b.endedAt=iso();}}}});});
  seq.push({at:0,fn:function(){clearFindings(x.vm);}});});
 begin('prepare','preparing',list.length>1?'Preparing '+list.length+' VMs one after another.':'Preparing '+list[0].vm.name+'.',seq,function(){
  if(!d.items){V.prepare={vm:list[0].vm.name,done:list[0].steps.map(function(s){return s[1];}),skipped:[]};V.prepareSerial++;}
  V.summary=summarize(VM.inventory);V.inventorySerial++;end('connected',list.length>1?'Prepared '+list.length+' VMs.':'Prepared '+list[0].vm.name+'.');});
 return J(202,{ok:true});
});

/* ---------- Move VMs (one VM, this host, a remote host or a platform) ---------- */
X.transfer=function(id,label,source,target,size){var t={id:id,kind:'move',label:label,source:source,target:target,size:size,pass:1,chunks:Math.ceil(size/4194304),done:0,bytesRead:0,started:iso(),updated:iso(),state:'running',percent:0,bytesPerSecond:0,etaSeconds:0};V.transfers=V.transfers.filter(function(x){return x.id!==id;});V.transfers.push(t);return t;};
function moveRun(vm,action,where,doneFn){
 var cut=action==='cutover',disks=vm.disks||[],size=vm.usedBytes||GB(40),seeded=vm._seeded;
 var amount=seeded?GB(rnd(1,4)):size;var stages=cut?['connect','shutdown','copy','verify','create','cleanup']:['connect','snapshot','copy','cleanup'];
 V.moveStatus={vmId:vm.id,vm:vm.name,action:cut?'cutover':'copy',stages:stages,stage:'connect',detail:'',state:'running',started:iso(),updated:iso()};
 var tr=X.transfer('move-'+vm.id+'|'+(disks[0]?disks[0].label:'Hard disk 1'),vm.name+': '+(disks[0]?disks[0].label:'Hard disk 1'),vm.name+' ('+(disks[0]?disks[0].label:'Hard disk 1')+')',where,amount);
 var seq=[{at:0,log:'Connected to vcenter.example.com and '+(where.indexOf('\\\\')===0?where.split('\\')[2]:X.COMPUTER)+'.'}];
 if(cut){seq.push({at:1,msg:'Shutting '+vm.name+' down through VMware Tools.',log:'Asked '+vm.name+' to shut down through VMware Tools (never a hard power-off).',fn:function(){V.moveStatus.stage='shutdown';}});seq.push({at:2,log:vm.name+' is off.',fn:function(){vm.powerState='poweredOff';}});}
 else{seq.push({at:1,msg:'Taking this application\'s own snapshot of '+vm.name+'.',log:'Took snapshot SIMM-replica of '+vm.name+'.',fn:function(){V.moveStatus.stage='snapshot';}});}
 var n=6;for(var i=1;i<=n;i++){(function(i){seq.push({at:1,msg:'Copying '+vm.name+' ('+Math.round(100*i/n)+'%).',fn:function(){V.moveStatus.stage='copy';V.moveStatus.detail=(disks[0]?disks[0].label:'Hard disk 1')+' (1 of '+Math.max(1,disks.length)+')';tr.percent=Math.round(100*i/n);tr.done=Math.round(tr.chunks*i/n);tr.bytesRead=Math.round(amount*i/n);tr.bytesPerSecond=Math.round(amount/n);tr.etaSeconds=n-i;tr.updated=iso();}});})(i);}
 if(cut){seq.push({at:1,msg:'Verifying the copy.',log:'Verified every 4 MB chunk against its SHA-256.',fn:function(){V.moveStatus.stage='verify';}});seq.push({at:1,msg:'Creating the Hyper-V VM.',log:'Created '+vm.name+' (Generation 2) and started it.',fn:function(){V.moveStatus.stage='create';}});}
 seq.push({at:1,log:cut?'Disconnected the old VM\'s adapters in vSphere (they can be put back by Roll back).':'Removed snapshot SIMM-replica.',fn:function(){V.moveStatus.stage='cleanup';}});
 begin('move','moving',(cut?'Cutting over ':'Copying ')+vm.name+'.',seq,function(){
  tr.state='done';tr.percent=100;V.moveStatus.state='done';vm._seeded=true;
  var id=cut?uuid():'';V.move={vm:vm.name,vmId:vm.id,cutover:cut,shutDown:cut,round:{disks:disks.map(function(dk,i){return {label:dk.label,mode:seeded?'changed':'seed',via:vddkReady()?'vddk':'export',bytesWritten:i===0?amount:GB(0.2),verified:cut};})},disks:disks.map(function(dk,i){return where+'\\'+vm.name+'-disk'+i+'.vhdx';}),hyperV:cut?{generation:2}:null,hyperVId:id};V.moveSerial++;
  if(cut){X.afterCutover(vm,{hyperVId:id,host:where.indexOf('\\\\')===0?where.split('\\')[2]:X.COMPUTER,method:'move'});}
  if(doneFn){doneFn(id);}
  end('connected',cut?vm.name+' was created on Hyper-V and started.':'Copied '+vm.name+'. Copy again for the changes, then cut over.');});
}
function vddkReady(){var r=false;try{r=!!(window.__demoVddk&&window.__demoVddk());}catch(e){}return r;}
on('/api/vmware/move',function(q){if(V.running){return bad('Wait for '+V.action+' to finish.');}var vm=findVM(q.data.vmId);if(!vm){return bad('Choose a VM.');}moveRun(vm,q.data.action,(q.data.copyRoot||COPYROOT)+'\\'+vm.name);return J(202,{ok:true});});
on('/api/vmware/target/move',function(q){if(V.running){return bad('Wait for '+V.action+' to finish.');}var vm=findVM(q.data.vmId);if(!vm){return bad('Choose a VM.');}var t=V.target;moveRun(vm,q.data.action,'disk-0 on the receiver VM ('+(t.platform||'target')+')',function(){if(q.data.action==='cutover'){var c=t.created[vm.id];if(c){c.vm.state='running';c.cutOver=true;}t.message=vm.name+' boots from its own disks on '+(t.server||'the platform')+'.';t.serial++;}});return J(202,{ok:true});});

/* remote Hyper-V host or cluster */
on(/^\/api\/hvremote\/(connect|forget|move)$/,function(q){var a=q.match[1];
 if(a==='connect'){if(V.running){return bad('Wait for '+V.action+' to finish.');}var host=String(q.data.host||'hvclu01.example.com');
  begin('hvconnect','hvconnecting','Connecting to '+host+' with PowerShell remoting.',[{at:2,log:'Connected to '+host+' (failover cluster HVCLU01, 3 nodes, Windows Server 2025).'}],function(){
   V.hvRemote={connected:true,host:host,user:q.data.user||X.ACCOUNT,receiver:'',message:'Connected to '+host+'.',failed:false,serial:(V.hvRemote.serial||0)+1,info:{computer:'HV02',cluster:'HVCLU01',version:'10.0.26100',os:'Windows Server 2025 Datacenter',nodes:[{name:'HV01',state:'Up'},{name:'HV02',state:'Up'},{name:'HV03',state:'Up'}],switches:[{name:'SET-vSwitch0',type:'External'}],csvs:[{name:'Cluster Disk 1',path:'C:\\ClusterStorage\\Volume1',freeBytes:GB(5017),totalBytes:GB(8192)},{name:'Cluster Disk 2',path:'C:\\ClusterStorage\\Volume2',freeBytes:GB(6246),totalBytes:GB(8192)}],vhdPath:COPYROOT,vmPath:VMROOT,vms:['WEB01','WEB02','MON01']}};
   end('connected','Connected to '+host+'.');});return J(202,{ok:true});}
 if(a==='forget'){V.hvRemote={connected:false,serial:(V.hvRemote.serial||0)+1};return ok();}
 if(a==='move'){if(V.running){return bad('Wait for '+V.action+' to finish.');}var vm=findVM(q.data.vmId);if(!vm){return bad('Choose a VM.');}var node=q.data.node||'HV02';moveRun(vm,q.data.action,'\\\\'+node+'\\C$\\ClusterStorage\\Volume1\\Hyper-V\\Copies\\'+vm.name);return J(202,{ok:true,node:node});}
});

/* ---------- target platforms (HyperCore, Nutanix, Proxmox, physical) ---------- */
var platformNames={scale:'Scale Computing HyperCore',nutanix:'Nutanix AHV',proxmox:'Proxmox VE',physical:'Physical server'};
on(/^\/api\/vmware\/target\/(connect|forget|media|upload|create|receiver)$/,function(q){var a=q.match[1],t=V.target,d=q.data;
 if(a==='connect'){var p=d.platform||'proxmox';Object.assign(t,{platform:p,server:d.server,user:d.user,node:d.node||'',connected:true,certificate:null,failed:false,message:'Connected to '+d.server+'.',serial:t.serial+1,
   inventory:{platform:p,version:{proxmox:'Proxmox VE 8.3.0',nutanix:'Prism Central pc.2024.2',scale:'HyperCore 9.4.27'}[p]||'',nodes:p==='proxmox'?[{id:'pve1',name:'pve1',detail:'online'},{id:'pve2',name:'pve2',detail:'online'}]:p==='nutanix'?[{id:'c1',name:'NTNX-CLU01',detail:'AHV 10.0'}]:[{id:'n1',name:'hc-node1',detail:'online'},{id:'n2',name:'hc-node2',detail:'online'},{id:'n3',name:'hc-node3',detail:'online'}],
    storages:p==='proxmox'?[{id:'local-lvm',name:'local-lvm',detail:'lvmthin, images, 1.2 TB free'},{id:'ceph-vm',name:'ceph-vm',detail:'rbd, images, 9.0 TB free'}]:[{id:'default',name:'default',detail:'18 TB free'}],
    networks:p==='proxmox'?[{id:'vmbr0',name:'vmbr0',detail:'bridge'},{id:'vmbr1',name:'vmbr1',detail:'bridge, VLAN aware'}]:[{id:'servers',name:'Servers-120',detail:'VLAN 120'},{id:'dmz',name:'DMZ-200',detail:'VLAN 200'}]}});
  return ok({inventory:t.inventory});}
 if(a==='forget'){Object.assign(t,{platform:'',server:'',user:'',connected:false,inventory:null,serial:t.serial+1});return ok();}
 if(a==='media'){begin('media','media','Building receiver media with the Windows ADK on this computer.',[{at:2,log:'Mounted the Windows PE image and added the receiver.'},{at:2,log:'Added 2 driver folders.'}],function(){t.mediaPath='D:\\Reports\\Receiver-Media\\receiver-'+(t.platform||'media')+'.iso';t.message='Receiver media written.';t.serial++;end('connected','Receiver media written to '+t.mediaPath+'.');});return J(202,{ok:true});}
 if(a==='upload'){begin('upload','uploading','Uploading the receiver ISO to '+(t.server||'the platform')+'.',[{at:3,log:'Uploaded receiver-'+(t.platform||'media')+'.iso.'}],function(){t.iso=(t.platform==='proxmox'?'local:iso/':'')+'SIMM-Receiver.iso';t.isoName='SIMM-Receiver.iso';t.serial++;end('connected','Uploaded the receiver ISO.');});return J(202,{ok:true});}
 if(a==='create'){var vm=findVM(d.vmId)||{name:(d.spec&&d.spec.name)||'VM',id:d.vmId};begin('target-create','creating','Creating '+vm.name+' on '+(platformNames[t.platform]||'the platform')+'.',[{at:2,log:'Created '+vm.name+' with its disks blank, booting the receiver ISO.'},{at:1,log:'Started '+vm.name+'.'}],function(){t.created[vm.id]={platform:t.platform,vm:{id:String(100+Object.keys(t.created).length+1),name:vm.name,state:'running'}};t.message=vm.name+' was created on '+(platformNames[t.platform]||'the platform')+' and started from the receiver media. Its console shows the pairing code.';t.serial++;end('connected',t.message);});return J(202,{ok:true});}
 if(a==='receiver'){t.receivers[d.vmId]={link:{address:d.address,thumbprint:d.thumbprint},disks:[{name:'disk-0',label:'Disk 0, QEMU HARDDISK',size:GB(128)},{name:'disk-1',label:'Disk 1, QEMU HARDDISK',size:GB(500)}],mapping:['disk-0','disk-1']};t.serial++;return ok();}
});

/* ---------- receiver, send by hand, finder ---------- */
var THUMB='3f9a6c0e1b7d4a25c8e0f13b6a9d2c4e7f0a1b3c5d7e9f2a4c6e8b0d1f3a5c7e';
on('/api/vmware/receiver',function(q){var d=q.data;
 if(/^service-/.test(d.action||'')){V.receiver.serviceInstalled=d.action==='service-on';return ok();}
 if(d.action==='start'){V.receiver={running:true,port:d.port||44380,code:'K7QMZ-2RT4X-9WBNP-H3VDA',thumbprint:THUMB,folder:d.folder||'D:\\Migration\\Received',addresses:['192.0.2.40','10.0.30.21'],sessions:0,firewall:!!d.firewall,fingerprint:'3F9A 6C0E 1B7D 4A25',discoverable:d.discoverable!==false,pairRequests:[],defaultFolder:'D:\\Migration\\Received',transfers:[]};vlog('[INFO] Receiving on port '+V.receiver.port+' into '+V.receiver.folder+'.');
  X.later(9000,function(){if(V.receiver.running){V.receiver.pairRequests=[{id:'0f'.repeat(16),computer:'APP02',address:'192.0.2.51',check:'482 913',started:iso()}];}});return ok();}
 V.receiver={running:false,port:44380,sessions:0,firewall:false,defaultFolder:'D:\\Migration\\Received',message:'Stopped.'};return ok();});
on('/api/vmware/receiver/pair',function(){V.receiver.pairRequests=[];return ok();});
on('/api/receivers/find',function(q){return ok({receivers:[{name:'HV01',port:44380,thumbprint:THUMB,folder:true,disks:0,freeBytes:GB(5017),version:'3.3.0',pairing:true,fingerprint:'3F9A 6C0E 1B7D 4A25',seen:['192.0.2.40:44380'],addresses:['192.0.2.40','10.0.30.21']},{name:'MINWINPC',port:44380,thumbprint:'ab'.repeat(32),folder:false,disks:2,diskBytes:GB(628),pairing:false,fingerprint:'ABAB ABAB ABAB ABAB',seen:['192.0.2.77:44380']}]});});
on('/api/receivers/reach',function(q){return ok({reachable:(q.data.addresses||[]).filter(function(a){return /^(192\.0\.2\.|10\.)/.test(a);})});});
var pairPolls=0;on('/api/receivers/pair',function(q){if(!q.data.id){pairPolls=0;return ok({id:'0f'.repeat(16),check:'482 913',state:'pending'});}pairPolls++;return ok(pairPolls>2?{state:'allowed',code:'K7QMZ-2RT4X-9WBNP-H3VDA'}:{state:'pending'});});
on('/api/vmware/agent/disks',function(){return ok({computer:X.COMPUTER,disks:[{number:0,size:GB(480),system:true,volumes:[{name:'v1',mounts:[],fileSystem:'FAT32',length:104857600},{name:'v2',mounts:['C:\\'],fileSystem:'NTFS',length:GB(479)}]}]});});
on('/api/vmware/agent/receiverdisks',function(){return ok({folder:false,disks:[{name:'disk-0',label:'Disk 0, QEMU HARDDISK',size:GB(500),sectorSize:512}]});});
on('/api/vmware/agent/send',function(){if(V.running){return bad('Wait for '+V.action+' to finish.');}var tr=X.transfer('send-0','Disk 0',X.COMPUTER+', disk 0','HV01-disk0.vhdx',GB(77));tr.kind='send';
 var seq=[{at:0,log:'Took a Volume Shadow Copy of C: (non-persistent, auto-release).'}];for(var i=1;i<=5;i++){(function(i){seq.push({at:1,msg:'Sending disk 0 ('+i*20+'%).',fn:function(){tr.percent=i*20;tr.bytesRead=Math.round(GB(77)*i/5);tr.done=Math.round(tr.chunks*i/5);tr.bytesPerSecond=GB(15);tr.etaSeconds=5-i;}});})(i);}
 begin('send','sending','Sending disk 0 of '+X.COMPUTER+'.',seq,function(){tr.state='done';V.send=[{disk:0,name:'HV01-disk0.vhdx',bytesRead:GB(77),bytesWritten:GB(77),resumed:false,verified:true,passes:1,shadowed:1,bytesSent:GB(31)}];V.sendSerial++;V.status='idle';end('connected','Sent 1 disk.');});return J(202,{ok:true});});

/* ---------- Prepare and fix up (guest engine) ---------- */
function guestResult(name){var adapter=function(n,mac,idx,addrs,st){return {Name:n,Description:'Microsoft Hyper-V Network Adapter',MacAddress:mac,InterfaceIndex:idx,Status:'Up',Dhcp:!st,Static:st,Addresses:addrs.map(function(a){return {Address:a,PrefixLength:24,Family:'IPv4',Origin:st?'Manual':'Dhcp'};}),Gateways:st?[{NextHop:'192.0.2.1',Metric:0,Family:'IPv4'}]:[],DnsServers:['192.0.2.21','192.0.2.22']};};
 return {Schema:1,Capture:{Schema:1,CapturedAt:iso(),Source:'vCenter',Findings:[{Severity:'info',Message:'Recorded static IP settings for 1 adapter.'},{Severity:'good',Message:'Hyper-V storage and network drivers are built into this Windows version.'}],State:{ComputerName:name,Adapters:[Object.assign(adapter('Ethernet0','00-50-56-9A-00-05',4,['192.0.2.50'],true),{Description:'vmxnet3 Ethernet Adapter'})],RunningAutoServices:['Spooler','VMTools','W3SVC']}},
  RollbackAvailable:false,MissingAutoServices:[],MissingAddresses:[],TargetChecks:[{Target:'hyperv',Severity:'good',Message:'Hyper-V drivers are built in.'},{Target:'scale',Severity:'warning',Message:'VirtIO drivers are not installed.'},{Target:'nutanix',Severity:'warning',Message:'VirtIO drivers are not installed.'},{Target:'proxmox',Severity:'warning',Message:'VirtIO drivers are not installed.'}],
  Activation:{Known:true,Channel:'KMS',Before:'KMS',Licensed:true,Status:'Licensed',Severity:'good',Message:'Windows activates against the KMS host kms.example.com. Nothing to do after the move.',CanActivate:true},
  Ghosts:[],State:{ComputerName:name,Domain:'example.com',OperatingSystem:'Microsoft Windows Server 2022 Standard',Firmware:'UEFI',SecureBoot:true,Platform:{Name:'VMware'},VmwareTools:{Installed:true,Version:'12.4.0',ProductCode:'{A0B1C2D3-0000-4000-8000-000000000000}'},Adapters:[Object.assign(adapter('Ethernet0','00-50-56-9A-00-05',4,['192.0.2.50'],true),{Description:'vmxnet3 Ethernet Adapter'})],Disks:[{Number:0,FriendlyName:'VMware Virtual disk',SizeBytes:GB(120),IsOffline:false,IsReadOnly:false,IsBoot:true,IsSystem:true}]}};}
on('/api/vmware/guest',function(){return ok({serial:V.guestSerial,result:VM.guest});});
on('/api/vmware/guest-load',function(){VM.guest=guestResult('APP01');V.guestSerial++;V.guestMessage='Opened the recording of APP01.';return ok({selected:true});});
on('/api/vmware/guest-target',function(q){var d=q.data;V.guestTarget={mode:d.mode||'local',modeName:{direct:'A VM on this Hyper-V host (PowerShell Direct)',hostdirect:'A VM on the connected Hyper-V host',winrm:'Another Windows computer (PowerShell remoting)',local:'This computer'}[d.mode||'local'],label:d.vm||d.computer||X.COMPUTER,vm:d.vm||'',computer:d.computer||'',host:d.host||'',user:d.user||'',hasPassword:!!d.password,kept:'',keptSource:'',keptAt:''};return ok();});
on('/api/vmware/guest-target/forget',function(){V.guestTarget=null;return ok();});
on('/api/vmware/guest-target/vcenter',function(q){var vm=findVM(q.data.vmId)||findVMByName(q.data.vm||'APP01');VM.guest=guestResult(vm?vm.name:'APP01');V.guestSerial++;V.guestMessage='Recorded '+(vm?vm.name:'the VM')+'\'s IP settings from what VMware Tools reports in vCenter.';return ok();});
on(/^\/api\/vmware\/guest\/([a-z-]+)$/,function(q){var mode=q.match[1];var who=(V.guestTarget&&V.guestTarget.label)||X.COMPUTER;
 var texts={capture:'Recorded '+who+'\'s settings.',status:'Read '+who+'\'s status on the new platform.',apply:'Put the recorded IP settings back on '+who+'. Undo is available.',undo:'Put '+who+'\'s adapters back as they were.',ghosts:'Removed 1 hidden VMware adapter.',activate:'Windows on '+who+' is activated.',tools:'Removed VMware Tools from '+who+'. Windows restarts in 60 seconds.',bitlocker:'Saved the BitLocker recovery keys to the output folder and suspended protection.',disks:'Brought 1 offline data disk online.',autofixup:'Fixed up '+who+'.'};
 begin('guest-'+mode,'guest','Running '+mode+' on '+who+'.',[{at:2}],function(){VM.guest=guestResult(who);if(mode!=='capture'){VM.guest.State.Platform={Name:'Hyper-V'};VM.guest.State.Adapters=[{Name:'Ethernet',Description:'Microsoft Hyper-V Network Adapter',MacAddress:'00-15-5D-0A-31-05',InterfaceIndex:7,Status:'Up',Dhcp:false,Static:true,Addresses:[{Address:'192.0.2.50',PrefixLength:24,Family:'IPv4',Origin:'Manual'}],Gateways:[{NextHop:'192.0.2.1',Metric:0,Family:'IPv4'}],DnsServers:['192.0.2.21','192.0.2.22']}];}
  V.guestSerial++;V.guestMessage=texts[mode]||'Done.';V.guestError=false;end('connected',V.guestMessage);});return J(202,{ok:true});});
on('/api/vmware/guest-auto',function(q){var rem=!!(q.data.remember||V.guestAuto.rememberOn);V.guestAuto={user:q.data.user||'.\\Administrator',hasPassword:true,remembered:rem,rememberOn:rem};return ok({user:V.guestAuto.user});});
on('/api/vmware/guest-auto/forget',function(){V.guestAuto={user:'',hasPassword:false,rememberOn:V.guestAuto.rememberOn};return ok();});
on('/api/vmware/guest-auto/mark',function(q){var n=q.data.vm,f=V.fixups.filter(function(x){return x.vm.toLowerCase()===String(n).toLowerCase();})[0];if(f&&(f.state==='waiting'||f.state==='running')){return bad('The fix-up of '+n+' is still running.');}if(!f){f={vm:n,hyperVId:q.data.hyperVId||'',host:q.data.host||'',steps:[],started:iso(now())};V.fixups.push(f);}f.state='done';f.via='by hand';f._run=false;f.finished=iso(now());f.message='Marked as fixed up by hand on '+stamp(now()).slice(0,16)+'.';return ok();});
on('/api/checknow',function(q){var n=q.data.name||'';if(q.data.kind==='fixup'){var f=V.fixups.filter(function(x){return x.vm.toLowerCase()===String(n).toLowerCase();})[0];if(!f||f.state!=='waiting'){return ok({asked:false,message:'Nothing is waiting for '+n+' now.'});}return ok({asked:true,message:'Asking '+n+' now. Its answer shows here in a few seconds.'});}return ok({asked:false,message:'Signing in and connecting again now.'});});
on('/api/vmware/guest-auto/identity',function(q){var n=String(q.data.vm||'');if(!n||q.data.confirm!==n){return bad("Confirm with the VM's name.");}var src=VM.inventory.vms.filter(function(m){return q.data.sourceId?m.id===q.data.sourceId:m.name.toLowerCase()===n.toLowerCase();})[0];if(!src){return bad('The open inventory has no VMware VM named '+n+'; open the inventory it was moved from.');}if(src.powerState==='poweredOn'){return J(409,{ok:false,error:'The old VMware VM '+src.name+' is poweredOn; it must stay powered off before the new VM gets its identity (nothing was changed).'});}return ok({notes:["The new VM kept the old VM's MAC address of Network Adapter 1.","The new VM kept the old VM's BIOS UUID.","The new VM kept the old VM's BIOS serial number."]});});
on('/api/vmware/guest-auto/rename-source',function(q){var f=V.fixups.filter(function(x){return x.vm===q.data.vm;})[0];if(!f||(f.state!=='done'&&f.state!=='warning')){return bad('The old VM is renamed once the new VM is fixed up.');}f.steps=(f.steps||[]).filter(function(s){return s.step!=='Old VM';}).concat([{step:'Old VM',status:'done',message:'The old VM was renamed MIGRATED - DO NOT POWER ON - '+f.vm+' and given a note saying it was migrated. Roll back renames it back.'}]);return J(202,{ok:true});});
on('/api/vmware/guest-auto/run',function(q){var f=V.fixups.filter(function(x){return x.vm===q.data.vm;})[0];if(f){X.runFixup(f);}return J(202,{ok:true});});
on('/api/vmware/guest-auto/offline',function(q){var f=V.fixups.filter(function(x){return x.vm===q.data.vm;})[0];if(f){f.via='Offline from the Hyper-V host';X.runFixup(f);}return J(202,{ok:true});});

/* ---------- compare before and after ---------- */
on('/api/vmware/compare/browse',function(q){return ok({selected:true,path:'D:\\Reports\\APP01_'+(q.data.side==='before'?'2026-11-19_2200':'2026-11-21_0730'),computer:'APP01',collectedAt:q.data.side==='before'?'2026-11-19 22:00':'2026-11-21 07:30'});});
on('/api/vmware/compare',function(q){if(q.method==='GET'){return J(200,Object.assign({ok:true,serial:V.compareSerial},VM.compare||{result:null}));}
 begin('compare','comparing','Comparing the two inventories.',[{at:2}],function(){var ch=function(ds,label,kind,item,expected,fields){return {dataset:ds,label:label,kind:kind,item:item,fields:fields||[],expected:expected,important:!expected&&ds==='services'};};
  var att=[ch('services','Services','changed','W3SVC (World Wide Web Publishing Service)',false,[{name:'StartType',before:'Automatic',after:'Manual'}])];
  VM.compare={result:{before:{path:q.data.before,computer:'APP01',collectedAt:'2026-11-19 22:00'},after:{path:q.data.after,computer:'APP01',collectedAt:'2026-11-21 07:30'},sameComputer:true,expectedCount:5,changeCount:6,attentionCount:1,reportPath:'D:\\Reports\\Comparison_APP01\\Before-After-Comparison.html',attention:att},
   datasets:[{key:'services',label:'Services',available:true,note:'',beforeCount:182,afterCount:178,added:0,removed:4,changed:1,expected:4,changes:[att[0],ch('services','Services','removed','VMTools (VMware Tools)',true),ch('services','Services','removed','VGAuthService (VMware Alias Manager and Ticket Service)',true)],more:2},
    {key:'adapters',label:'Network adapters',available:true,note:'',beforeCount:1,afterCount:1,added:1,removed:1,changed:0,expected:2,changes:[ch('adapters','Network adapters','removed','vmxnet3 Ethernet Adapter',true),ch('adapters','Network adapters','added','Microsoft Hyper-V Network Adapter',true)],more:0},
    {key:'addresses',label:'IP addresses',available:true,note:'',beforeCount:1,afterCount:1,added:0,removed:0,changed:0,expected:0,changes:[],more:0},
    {key:'shares',label:'Shares',available:true,note:'',beforeCount:4,afterCount:4,added:0,removed:0,changed:0,expected:0,changes:[],more:0}]};
  V.compareSerial++;end('connected','Compared: 6 changes, 5 expected after a move, 1 to review.');});return J(202,{ok:true});});

/* ---------- Server roles found inside Windows (read only) ---------- */
X.demoRoleHits=function(name,roles){var n=String(name||'').toLowerCase(),h=[];roles=roles||[];
 if(roles.indexOf('sql')>=0||/sql/.test(n)){h.push({role:'sql',evidence:'service MSSQLSERVER (running)'});}
 if(roles.indexOf('dc')>=0||/(^|[^a-z])dc\d*([^a-z]|$)/.test(n)){h.push({role:'dc',evidence:'Windows says it is a domain controller'},{role:'dns',evidence:'service DNS (running)'});}
 if(/^fs|file/.test(n)){h.push({role:'file',evidence:'2 shared folders: Accounts, Projects'});}
 if(/web|iis/.test(n)){h.push({role:'iis',evidence:'service W3SVC (running)'});}
 if(/print/.test(n)){h.push({role:'print',evidence:'1 shared printer: Front desk'});}
 return h;};
X.demoRoleScan=function(v){return {checkedAt:iso(),computer:v.guestHostName||v.name.toLowerCase()+'.example.com',via:'winrm',found:X.demoRoleHits(v.name,[])};};
var roleAsk=[];
on('/api/vmware/roles',function(q){if(q.method==='GET'){return ok({roleDetect:S.roleDetect});}var ids=(q.data.ids||[]).filter(function(id){return findVM(id);});if(!ids.length){return bad('Those VMs have no computer name or address to reach.');}
 ids.forEach(function(id){if(S.roleDetect.running.indexOf(id)<0){S.roleDetect.running.push(id);roleAsk.push({id:id,t:0});}});return ok({asked:ids.length,roleDetect:S.roleDetect});});
tickers.push(function(){roleAsk=roleAsk.filter(function(r){r.t++;if(r.t<3){return true;}var v=findVM(r.id);if(v){v.roleScan=X.demoRoleScan(v);V.inventorySerial++;}S.roleDetect.running=S.roleDetect.running.filter(function(x){return x!==r.id;});return false;});});

/* ---------- SQL Server and domain controller checks ---------- */
var pf=null;
on('/api/vmware/preflight/run',function(q){var p=V.preflight;var items=(q.data.items||[]).map(function(i){return {id:i.id,name:(findVM(i.id)||{}).name||i.id,state:'waiting',summary:''};});
 Object.assign(p,{running:true,user:q.data.user||p.user||'',hasPassword:!!q.data.user||!!p.hasPassword,items:items,message:'Checking '+items.length+' server(s) one after another (read only).'});pf={i:0,t:0};return J(202,{ok:true});});
on('/api/vmware/preflight/stop',function(){if(pf){pf.stop=true;}return ok();});
on('/api/vmware/preflight/forget',function(){V.preflight.user='';V.preflight.hasPassword=false;return ok();});
tickers.push(function(){var p=V.preflight;if(!pf||!p.running){return;}pf.t++;var it=p.items[pf.i];
 if(!it||pf.stop){p.items.forEach(function(x){if(x.state==='waiting'){x.state='skipped';}});p.running=false;p.message=pf.stop?'Stopped.':'Checked '+p.items.length+' server(s).';pf=null;V.inventorySerial++;return;}
 if(it.state==='waiting'){it.state='running';it.summary='Reading over WinRM.';return;}
 var vm=findVM(it.id)||{name:it.name};var dc=/^DC/i.test(vm.name),sql=/SQL/i.test(vm.name);
 it.state='done';
 if(dc){it.summary='Domain controller: replication healthy, SYSVOL on DFS-R, time from the PDC emulator. 1 review item.';vm.preflight={checkedAt:iso(),dc:{isDC:true,fsmo:vm.name==='DC01'?['PDC','RID','Infrastructure','Schema','Domain naming']:[],sysvol:'DFSR',replication:'healthy',timeSource:vm.name==='DC01'?'time.example.com':'DC01.example.com'},sql:null,errorSummary:''};addFinding(vm,{severity:'warning',code:'dc-fsmo',message:vm.name==='DC01'?'Holds all five FSMO roles: move it in its own wave and check replication right after.':'Domain controller: move it on its own, after DC01 is proven.',action:''});}
 else if(sql){it.summary='SQL Server 2019 (MSSQLSERVER): 6 databases, last full backup 9 hours ago, SQL VSS Writer running.';vm.preflight={checkedAt:iso(),sql:{instances:[{name:'MSSQLSERVER',version:'15.0.4385.2',databases:6,lastFullBackup:'9 hours ago',tde:false,ag:''}],vssWriter:'Running'},dc:null,errorSummary:''};addFinding(vm,{severity:'info',code:'sql-backup',message:'SQL Server 2019: last full backup 9 hours ago. Take a fresh backup before cutover.',action:''});}
 else{it.summary='Not a domain controller or SQL Server.';}
 pf.i++;});
function addFinding(vm,f){var r=(vm.readiness||[]).filter(function(x){return x.target==='hyperv';})[0];if(!r){return;}r.findings=(r.findings||[]).filter(function(x){return x.code!==f.code;}).concat([f]);if(f.severity==='warning'&&r.status==='ready'){r.status='review';}}

/* ---------- Build Hyper-V hosts ---------- */
// Hands-off first boot: the answer files are made up from the plan's node
// and the saved ESXi layout, exactly as the application fills them in.
on(/^\/api\/hvbuild\/(firstboot|bmc)\/([a-z]+)$/,function(q){var a=q.match[1]+'/'+q.match[2],hb=V.hvBuild,d=q.data,key=String(d.node||'').toUpperCase();
 hb.firstBoot=hb.firstBoot||{hashes:{},built:{},bmc:{},busy:false};var plan=hb.plan;if(!plan){return bad('Save the plan first.');}
 var node=(plan.nodes||[]).filter(function(n){return String(n.name||'').toUpperCase()===key||String(n.esxi||'').toUpperCase()===key;})[0];if(!node){return bad(d.node+' is not a node of this plan.');}
 var saved=(plan.firstBoot||[]).filter(function(f){return String(f.node||'').toUpperCase()===key;})[0]||{},lay=(plan.layouts||[]).filter(function(l){return l.host===node.esxi;})[0],mgmt=lay&&(lay.nics||[]).filter(function(n){return (n.roles||[]).indexOf('management')>=0;})[0],vmk=lay&&(lay.vmkernel||[]).filter(function(v){return v.role==='management';})[0];
 var name=String(node.name||node.esxi||'HV-NODE').split('.')[0].toUpperCase().slice(0,15);
 var fb=Object.assign({node:d.node,computerName:name,mac:mgmt?mgmt.mac.toUpperCase().replace(/:/g,'-'):'',ip:vmk?vmk.ip:'',gateway:'192.0.2.1',dns:['192.0.2.10','192.0.2.11'],vlan:vmk&&vmk.vlan||'',timeZone:'Eastern Standard Time',locale:'en-US',imageIndex:4,firmware:'uefi',installDisk:0,eraseDisk:false,joinDomain:true,domain:'corp.example.com',folder:'D:\\SIMM\\HyperV-Build-FirstBoot',suggested:['computerName','mac','ip','gateway','dns','vlan','timeZone','domain','joinDomain','folder']},saved);
 if(a==='firstboot/preview'){var files=[{path:'Autounattend.xml',text:'<?xml version="1.0" encoding="utf-8"?>\n<unattend xmlns="urn:schemas-microsoft-com:unattend">\n  <settings pass="specialize">\n    <component name="Microsoft-Windows-Shell-Setup">\n      <ComputerName>'+fb.computerName+'</ComputerName>\n      <TimeZone>'+fb.timeZone+'</TimeZone>\n    </component>\n    <component name="Microsoft-Windows-UnattendedJoin">\n      <Identification><Provisioning><AccountData>(offline domain join data: made by djoin.exe on this computer when the ISO is built)</AccountData></Provisioning></Identification>\n    </component>\n  </settings>\n  <settings pass="oobeSystem">\n    <component name="Microsoft-Windows-Shell-Setup">\n      <UserAccounts><AdministratorPassword><Value>********</Value></AdministratorPassword></UserAccounts>\n    </component>\n  </settings>\n</unattend>'},{path:'SIMM-FirstBoot/SetupComplete.cmd',text:'@echo off\r\n"%WINDIR%\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -ExecutionPolicy RemoteSigned -File "%WINDIR%\\Setup\\Scripts\\FirstBoot.ps1"'},{path:'SIMM-FirstBoot/FirstBoot.ps1',text:"$mac = '"+fb.mac+"'\n$ip = '"+String(fb.ip).split('/')[0]+"'\n$vlan = "+(fb.vlan||0)+"\n# Finds the management port by MAC address, tags it, gives it its address, gateway and DNS servers, turns on Remote Desktop, WinRM and the iSCSI service."}];
  var blocks=[];if(!fb.mac){blocks.push('Choose the management port (its MAC address, such as 00-1A-2B-3C-4D-5E).');}if(!fb.ip){blocks.push('Type the management address with its subnet mask, such as 10.0.20.11 / 255.255.255.0.');}
  return ok({preview:{firstBoot:fb,why:{mac:mgmt?'Was '+mgmt.device+' ('+mgmt.switch+'), the port that carried management under ESXi ('+lay.host+').':'',ip:'The management address the host had under ESXi: a rebuilt server keeps it.',timeZone:'This computer\'s time zone. Cluster nodes should all use the same one.',domain:'The domain this computer is in.',joinDomain:'Cluster nodes must be in the domain. The join is prepared on this computer with your sign-in (offline domain join), so no account or password goes on the media.'},ports:((lay&&lay.nics)||[]).map(function(n){return {device:n.device,mac:n.mac,speedMb:n.speedMb,link:n.link,switch:n.switch,roles:n.roles};}),layout:lay?lay.host:'',files:blocks.length?[]:files,changes:blocks.length?[]:['Create the computer account '+fb.computerName+' in '+fb.domain+' with your sign-in (djoin.exe /provision on this computer).','Write the answer ISO SIMM-FirstBoot-'+fb.computerName+'.iso in '+fb.folder+' (a new file; an existing file is never replaced).'],blocks:blocks,notes:['Setup stops at the disk page so you choose where Windows goes; tick Erase the install disk to make it fully hands-off.','The answer ISO holds the local Administrator password and the computer\'s domain join data: keep it where only administrators can read it and delete it once the server is built.'],hash:blocks.length?'':'d'.repeat(64)}});}
 if(a==='firstboot/build'){if(!d.adminPassword){return bad('Type a local Administrator password.');}var path=fb.folder+'\\SIMM-FirstBoot-'+fb.computerName+'.iso';if(hb.firstBoot.built[key]){return bad(path+' already exists; it is never replaced. Delete or rename it first');}hb.firstBoot.built[key]=path;return ok({path:path});}
 if(a==='firstboot/isohash'){if(d.stop){return ok({});}var h={node:d.node,path:fb.windowsIso||'\\\\files.example.com\\iso\\WindowsServer2025.iso',expected:String(fb.windowsSha256||'').toLowerCase(),actual:'',done:0,total:5.7e9,running:true,match:false};hb.firstBoot.hashes[key]=h;var step=function(){h.done=Math.min(h.total,h.done+1.2e9);if(h.done>=h.total){h.running=false;h.actual=h.expected;h.match=!!h.expected;}else{setTimeout(step,700);}};setTimeout(step,700);return ok({});}
 if(a==='bmc/read'){var view={address:d.address||fb.bmc||'192.0.2.80',model:'Example PowerEdge R760',serial:'DEMO123',power:'Off',slots:[{id:'CD1',name:'Virtual CD 1'},{id:'CD2',name:'Virtual CD 2'}]};var p={changes:['Insert the Windows Server ISO into Virtual CD 1 (read only) from the share.','Insert the answer ISO into Virtual CD 2 (read only) from the share.','Start once from the virtual CD/DVD at the next start (later starts boot as before).'],met:[],blocks:[],notes:[],hash:'e'.repeat(64)};if(d.power==='on'){p.changes.push('Power on the server, so it starts Windows Setup.');}var hh=hb.firstBoot.hashes[key];if(!hh||!hh.match){p.blocks.push('Check the Windows Server ISO\'s hash first.');}hb.firstBoot.bmc[key]={address:view.address,user:d.user||'root',view:view,plan:p,done:[]};return ok({view:view,plan:p});}
 if(a==='bmc/apply'){var s=hb.firstBoot.bmc[key];if(!s){return bad('Read the controller first.');}s.done=s.plan.changes.slice();return ok({done:s.done});}
 if(a==='bmc/forget'){delete hb.firstBoot.bmc[key];return ok({});}
 return bad('Not found.');});
var hbAct=null,hbSavedDrafts=Object.create(null);
function demoBuildSteps(plan){
 var cluster=plan.cluster||{},storage=plan.storage||{};
 return clone(D.hvBuildSteps).filter(function(step){
  if(['localtools','validate','cluster','quorum','clusternetworks'].indexOf(step.id)>=0&&!cluster.enabled){return false;}
  if(cluster.join&&['quorum','clusternetworks'].indexOf(step.id)>=0){return false;}
  return step.id!=='storage'||storage.kind!=='none';
 });
}
on(/^\/api\/hvbuild\/([a-z]+)$/,function(q){var a=q.match[1],hb=V.hvBuild,d=q.data;if(a==='checkall'){a='preview';}
 if(a==='suggest'){
  if(d.existing&&!hb.existing){return bad('Read the existing Hyper-V cluster or host first.');}
  var draft=clone(d.existing?D.hvBuildAdopted[hb.existing.kind]:D.hvBuildPlan);
  if(d.noVmware){
   draft.noVmware=true;draft.source='';draft.sourceCluster='';draft.layouts=[];draft.networks=[];draft.sizing=[];draft.notes=[];
   draft.nodes=draft.nodes.filter(function(n){return n.existingHost;});
   if(!draft.nodes.length){draft.nodes.push({name:'',switches:{},hostIps:{},storage:[]});}
   draft.name=hb.existing.cluster?'Join '+hb.existing.cluster.name:'Hyper-V cluster';
  }else if(d.archive&&d.archive.length&&X.archiveDraft){var aerr=X.archiveDraft(draft,d);if(aerr){return bad(aerr);}
  }else if(d.host){
   draft.nodes=draft.nodes.filter(function(n){return n.esxi===d.host;});
   if(!draft.nodes.length){return bad('Choose a host read in Discovery.');}
   draft.cluster.enabled=false;draft.cluster.name='';draft.name=d.host;draft.sourceCluster='';
  }else if(d.cluster){
   var clusterHosts=(D.inventory.hosts||[]).filter(function(h){return h.cluster===d.cluster;});
   draft.nodes=draft.nodes.filter(function(n){return n.existingHost||clusterHosts.some(function(h){return h.name===n.esxi;});});
  }
  if(d.reuse){draft.reuse=true;draft.nodes.forEach(function(n){if(n.esxi){n.name=n.esxi;n.later=true;}});}
  return ok({plan:draft});
 }
 if(a==='readexisting'){if(V.running){return bad('Wait for '+V.action+' to finish.');}var kind=d.kind==='takein'?'takein':'join',names=String(d.name||'').split(/[\s,;]+/).filter(Boolean);if(!names.length){return bad('Type the name first.');}
  begin('hvbuild','hvbuilding','Reading '+names.join(', ')+'.',[{at:2,msg:'Reading '+names[0]+'.',log:'Read '+names[0]+(kind==='join'?' and its cluster.':'.'),fn:function(){var r=clone(D.hvBuildExisting[kind]);r.names=names;r.at=iso();hb.existing=r;hb.serial++;}}],function(){hb.serial++;end('connected',kind==='join'?'Read cluster HVCLUS01 through HV01: 2 nodes, 2 Cluster Shared Volumes, 12 VMs.':'Read HV05: 2 switches, 3 host adapters, iSCSI storage.');});return J(202,{ok:true});}
 if(a==='save'){hb.plan=d.plan;hbSavedDrafts[d.plan.name]=clone(d.plan);hb.revision=D.hvBuildRevision;hb.steps=demoBuildSteps(hb.plan);hb.savedPlans=(hb.savedPlans||[]).filter(function(x){return x.file!==d.plan.name;});var c=d.plan.cluster||{},n=(d.plan.nodes||[]).length;hb.savedPlans.push({file:d.plan.name,name:d.plan.name,kind:c.join?'Joins cluster '+(c.name||''):c.name?'New cluster '+c.name:'Hosts without a cluster',nodes:n,savedAt:iso()});hb.saved=hb.savedPlans.map(function(x){return x.file;});hb.serial++;return ok({plan:d.plan});}
 if(a==='delete'){var keep=(hb.savedPlans||[]).filter(function(x){return x.file!==d.name;});if(keep.length===(hb.savedPlans||[]).length||d.confirm!==d.name){return bad('Choose the saved plan to delete.');}if(hb.plan&&hb.plan.name===d.name){return bad('The plan '+d.name+' is open. Open or start another plan first, then delete it.');}hb.savedPlans=keep;hb.saved=keep.map(function(x){return x.file;});hb.serial++;return ok({});}
 if(a==='open'){hb.plan=clone(hbSavedDrafts[d.name]||D.hvBuildPlan);hb.revision=D.hvBuildRevision;hb.steps=demoBuildSteps(hb.plan);hb.serial++;return ok({plan:hb.plan});}
 if(a==='layout'){if(!hb.plan){return bad('Save the plan first.');}if(!d.host){return bad('Choose the ESXi host.');}var p=clone(hb.plan),k=String(d.host).toLowerCase(),h=String(d.host).split('.')[0];p.layouts=(p.layouts||[]).filter(function(l){return String(l.host).toLowerCase()!==k;});p.layouts.push({host:d.host,managementIp:'10.0.20.23/24',nics:[{device:'vmnic0',mac:'00:50:56:a1:'+h.length.toString(16)+'0:01',speedMb:25000,link:true,switch:'vSwitch0',portgroups:['Management Network','VM Network'],roles:['management','vm']},{device:'vmnic1',mac:'00:50:56:a1:'+h.length.toString(16)+'0:02',speedMb:25000,link:true,switch:'vSwitch0',portgroups:['Management Network','VM Network'],roles:['management','vm']}],vmkernel:[{device:'vmk0',portgroup:'Management Network',switch:'vSwitch0',ip:'10.0.20.23/24',role:'management'},{device:'vmk1',portgroup:'vMotion',switch:'vSwitch0',ip:'10.0.30.23/24',role:'vmotion'}],savedAt:iso(),from:'inventory'});hb.plan=p;hb.serial++;return ok({plan:clone(p)});}
 if(a==='account'){hb.user=d.forget?'':d.user;hb.serial++;return ok();}
 if(a==='networkmap'){return ok({changed:3});}
 if(a==='watch'){if(!hb.plan){return bad('Save the plan first.');}hb.checks=hb.checks||{plan:hb.plan.name,runs:{}};if(d.days){var now=Date.now(),until=new Date(now+d.days*864e5);hb.checks.watch={started:new Date(now).toISOString(),until:until.toISOString(),minutes:d.minutes};hb.watchText='Checking every '+d.minutes+' minutes until '+until.toISOString().slice(0,16).replace('T',' ')+', while this plan is open in the application.';}else{delete hb.checks.watch;hb.watchText='';}hb.serial++;return ok();}
 if(a==='verifyreport'){var all=hb.checks&&hb.checks.runs&&hb.checks.runs.all;if(!all){return bad('Verify first: there are no results to report yet.');}var who=d.scope||'',rs=all.results.filter(function(x){return !who||x.target===who;}),c={};rs.forEach(function(x){c[x.status]=(c[x.status]||0)+1;});
  var lines=['Verification of '+(who||'cluster '+((hb.plan&&hb.plan.cluster&&hb.plan.cluster.name)||hb.plan.name))+', '+iso().slice(0,16).replace('T',' '),'- Checked: '+(who||(hb.reportScopes||[]).join(', ')),'- Result: '+(c.pass||0)+' passed'+(c.warn?', '+c.warn+' to review':'')+(c.fail?', '+c.fail+' failed':'')];
  rs.filter(function(x){return x.status==='warn'||x.status==='fail';}).forEach(function(x){lines.push('- '+(x.status==='fail'?'Failed':'To review')+' on '+x.target+': '+(x.item||x.title)+', found '+x.actual+', expected '+x.expected);});
  hb.verifyReport='C:\\Users\\demo\\Documents\\HyperV-Build_'+hb.plan.name+'\\Verification-'+(who||'Cluster')+'.html';hb.serial++;return ok({path:hb.verifyReport,note:lines.join('\n')});}
 if(a==='verifystop'){hb.verifying=false;hb.verifyStep='';hb.serial++;return ok();}
 if(a==='verify'){if(!hb.plan){return bad('Save the plan first.');}if(hb.verifying){return bad('A verification is running. Wait for it to finish.');}hb.verifying=true;hb.verifyStep=d.step||'all';hb.serial++;
  setTimeout(function(){if(!hb.verifying){return;}var key=hb.verifyStep,at=iso(),res=[],nodes=(hb.plan.nodes||[]).filter(function(n){return n.name&&!n.later;}).map(function(n){return n.name.split('.')[0];});
   function r(id,n,t,target,item,st,exp,act,fix,ev){res.push({id:id,number:n,title:t,target:target,item:item,status:st,expected:exp,actual:act,fixId:fix||'',evidence:ev||[],at:at});}
   nodes.forEach(function(name,i){var behind=i===nodes.length-1&&nodes.length>1;
    r('identity',1,'Computer identity',name,'Domain','pass','example.com','example.com');r('identity',1,'Computer identity',name,'Windows','pass','Microsoft Windows Server 2025 Datacenter','Microsoft Windows Server 2025 Datacenter');r('identity',1,'Computer identity',name,'Time zone','pass','Eastern Standard Time','Eastern Standard Time');r('identity',1,'Computer identity',name,'Firmware','pass','2.19.1','2.19.1');
    r('updates',2,'Windows updates',name,'Update level',behind?'warn':'pass','26100.2894',behind?'26100.2605':'26100.2894',behind?'updates':'',behind?['Behind the most updated computer. Install the same cumulative update, restart, then verify again.']:[]);
    r('iscsi-name',3,'iSCSI initiator',name,'Initiator name','pass','iqn.1991-05.com.microsoft:'+name.toLowerCase()+'.example.com','iqn.1991-05.com.microsoft:'+name.toLowerCase()+'.example.com');
    r('management',6,'Management network',name,'Domain controllers','pass','LDAP answers','2 of 2 answer');r('jumbo',7,'Jumbo frames end to end',name,'Path 10.0.40.2'+(i+1)+' to 10.0.40.5','pass','8972 bytes, don\'t fragment','Answers');
    r('iscsi-paths',8,'iSCSI sessions and persistent logins',name,'Path 10.0.40.2'+(i+1)+' to 10.0.40.5','pass','Connected and persistent','1 target(s) connected');r('disks',9,'Each SAN disk seen once',name,'CSV-SAN-01 4 TB','pass','Seen once','Disk 1, online, cluster disk');
    r('mpio',10,'Multipath I/O',name,'MPIO Disk0','pass','Microsoft DSM, 2 paths','Microsoft DSM, 2 paths (Active/Optimized, Active/Unoptimized), Round Robin with Subset');
    r('host-settings',12,'Hyper-V host settings',name,'Live migration sign-in','pass','Kerberos','Kerberos');r('svm-certs',13,'Shielded VM local certificates',name,'Certificates','pass','2 certificate(s) with private key','2 of 2');});
   var run={key:key,step:key,phase:'verify',revision:hb.revision,at:at,results:res,counts:{},worst:'pass'};res.forEach(function(x){run.counts[x.status]=(run.counts[x.status]||0)+1;if(x.status==='warn'&&run.worst==='pass'){run.worst='warn';}});
   hb.checks=hb.checks||{plan:hb.plan.name,runs:{}};hb.checks.runs[key]=run;hb.reportScopes=nodes.slice().sort();hb.verifying=false;hb.verifyStep='';hb.message='Verify everything: '+(run.counts.pass||0)+' passed'+(run.counts.warn?', '+run.counts.warn+' to review':'')+'.';hb.serial++;vlog('[INFO] '+hb.message);},2500);
  return J(202,{ok:true});}
 if((a==='preview'||a==='apply')&&/^iscsiservice:/.test(d.step||'')){if(V.running){return bad('Wait for '+V.action+' to finish.');}var who=d.step.slice(13),fx=hb.facts&&hb.facts.nodes&&hb.facts.nodes[who];
  if(a==='apply'&&!(hb.results[d.step]&&hb.results[d.step].approvable)){return bad('Preview this step first and check what it will change.');}
  begin('hvbuild','hvbuilding',(a==='apply'?'Applying':'Previewing')+' Start the iSCSI service on '+who+'.',[{at:1,msg:(a==='apply'?'Starting':'Previewing')+' the iSCSI service on '+who+'.',log:(a==='apply'?'Started':'Previewed')+' the Microsoft iSCSI Initiator service on '+who+'.',fn:function(){var change='Start the Microsoft iSCSI Initiator service and set it to start automatically';
    hb.results[d.step]={step:d.step,revision:hb.revision,mode:a,at:iso(),changes:1,approvable:a==='preview',done:a==='apply',runs:[{computer:who,ok:true,output:{computer:who,changes:[change],applied:a==='apply'?[change]:[],notes:[],blocks:[],hash:'0'.repeat(64)}}]};
    if(a==='apply'&&fx&&fx.facts){var f=fx.facts;f.iscsiService={present:true,status:'Running',startType:'Automatic'};f.iscsiPort=true;f.initiator=f.expectedInitiator;f.expectedInitiator='';f.iscsiState='named';}hb.serial++;}}],
   function(){hb.serial++;end('connected',a==='apply'?'Start the iSCSI service on '+who+': made 1 change. '+who+'\'s iSCSI initiator name is '+(fx&&fx.facts?fx.facts.initiator:'')+'.':'Start the iSCSI service on '+who+': 1 change(s) to review. Approve to make them.');});return J(202,{ok:true});}
 if(a==='read'||a==='preview'||a==='apply'){if(V.running){return bad('Wait for '+V.action+' to finish.');}
  if(a==='apply'&&!hb.previewedAt){return bad('Preview the plan first.');}
  var steps=(hb.steps||[]).filter(function(s){return !d.steps||d.steps.indexOf(s.id)>=0;});var nodes=(hb.plan&&hb.plan.nodes||[]).map(function(n){return n.name;});
  var seq=[];steps.forEach(function(s){seq.push({at:1,msg:(a==='apply'?'Applying: ':a==='preview'?'Previewing: ':'Reading: ')+s.title+'.',log:s.title+(s.where==='each'?' on '+nodes.join(', '):s.where==='here'?' on this computer':'')+'.',fn:function(){
    var per={};(s.where==='each'||s.where==='restart'?nodes:[s.where==='here'?X.COMPUTER:'cluster']).forEach(function(n){per[n]=a==='read'?{state:'ok',notes:['Read.'],changes:[]}:a==='preview'?{state:'ok',changes:demoChanges(s,n),notes:[],blocks:[]}:{state:'ok',changes:demoChanges(s,n),applied:true,notes:['Done.']};});
    hb.results[s.id]={mode:a,at:iso(),computers:per};hb.serial++;}});});
  if(a==='read'){seq.push({at:1,msg:'Reading the nodes.',log:'Read '+nodes.join(', ')+'.',fn:function(){hb.facts={nodes:{},at:iso()};nodes.filter(Boolean).forEach(function(n){var short=n.split('.')[0].toLowerCase();hb.facts.nodes[n]={ok:true,error:'',facts:{computer:n.split('.')[0],caption:'Microsoft Windows Server 2025 Datacenter',build:26100,domain:'example.com',partOfDomain:true,features:{},adapters:[],switches:[],disks:[],initiator:'',wwpns:[],portals:[],warnings:[],iscsiService:{present:true,status:'Stopped',startType:'Manual'},iscsiPort:false,iscsiError:'',iscsiState:'stopped',expectedInitiator:'iqn.1991-05.com.microsoft:'+short+'.example.com'}};});hb.serial++;}});}
  begin('hvbuild','hvbuilding',(a==='apply'?'Applying':a==='preview'?'Previewing':'Reading')+' the build plan '+(hb.plan&&hb.plan.name||'')+'.',seq,function(){if(a==='preview'){hb.previewedAt=iso();}hb.serial++;end('connected',a==='apply'?'Applied every step. Nothing was removed or replaced.':a==='preview'?'Preview finished: '+steps.length+' steps, nothing changed.':'Read the nodes.');});return J(202,{ok:true});}
 return J(404,{});
});
function demoChanges(s,n){var m={roles:['Install Hyper-V, Failover Clustering and Multipath I/O on '+n],networking:['Create SET switch SET-vSwitch0 on '+n,'Add host adapter LiveMigration with its address'],storage:['Add iSCSI portals 10.0.40.10 and 10.0.41.10','Connect 3 iSCSI targets with MPIO'],cluster:['Create cluster HVCLU02 with 3 nodes'],csv:['Add 2 disks as Cluster Shared Volumes'],quorum:['Set a cloud witness'],restart:['Restart '+n+' (waits for it to come back)']};return m[s.id]||[s.title+' on '+n];}

X.platformNames=platformNames;
/* Prepare and fix up's VM picker: cut-over VMs first (from the fix-up board), then the other Hyper-V VMs on the host. */
on('/api/vmware/guest-target/vms',function(q){var mode=q.query.get('mode')||'direct',seen={},list=[];
 V.fixups.slice().reverse().forEach(function(f){if(!f.hyperVId||seen[f.vm.toLowerCase()]){return;}seen[f.vm.toLowerCase()]=1;list.push({name:f.vm,id:f.hyperVId,state:'Running',host:f.host||'',cutOver:f.started||'',via:'Migration plan',fix:f});});
 ['HV-TEST01','JUMP01'].forEach(function(n){if(!seen[n.toLowerCase()]){list.push({name:n,id:uuid(),state:'Running',host:mode==='hostdirect'?'HV01':''});}});
 return ok({vms:list});});
})();

// A Linux machine, over SSH (linux_fixup_windows.go): trust the host key
// first, then the steps arrive one a second, as the real engine reports them.
(function(){
'use strict';
 var X=window.__DEMO_INTERNAL__,V=X.S.vmware,on=X.on,ok=X.ok,J=X.J,iso=X.iso;
 V.linuxFix={accounts:[],runs:[]};var trusted={};
 var steps={
  check:[['Detect','done','Ubuntu 22.04.4 LTS (debian family) on vmware.'],['Adapter names','note','ens192 (00:50:56:aa:bb:21) is not named by its MAC address yet.'],['IP settings','done','192.0.2.21/24 is in /etc/netplan/50-cloud-init.yaml.'],['Disk names','done','Every disk in /etc/fstab is named by UUID or label.'],['Hyper-V drivers','warning','Not in the initramfs of 5.15.0-112-generic: hv_storvsc hv_netvsc hv_vmbus.']],
  prepare:[['Detect','done','Ubuntu 22.04.4 LTS (debian family) on vmware.'],['Backup','done','Files are saved to /var/lib/simm-fixup/20261130-101500 before any change.'],['Adapter names','done','ens192 (00:50:56:aa:bb:21) keeps its name by MAC address.'],['IP settings','done','192.0.2.21/24 is in /etc/netplan/50-cloud-init.yaml.'],['Disk names','done','Every disk in /etc/fstab is named by UUID or label.'],['VMware Tools','skipped','Kept: this computer still runs on VMware.'],['Hyper-V drivers','done','Added to the initramfs of 5.15.0-112-generic: hv_storvsc hv_netvsc hv_vmbus.']],
  fixup:[['Detect','done','Ubuntu 22.04.4 LTS (debian family) on microsoft.'],['Backup','done','Files are saved to /var/lib/simm-fixup/20261130-103000 before any change.'],['Adapter names','done','ens192 (00:50:56:aa:bb:21) keeps its name by MAC address.'],['IP settings','done','192.0.2.21/24 is in /etc/netplan/50-cloud-init.yaml.'],['Disk names','done','Every disk in /etc/fstab is named by UUID or label.'],['VMware Tools','done','Removed open-vm-tools.'],['Hyper-V daemons','done','Installed linux-cloud-tools-virtual.'],['Hyper-V drivers','done','Already in the initramfs of 5.15.0-112-generic.']]};
 steps.offline=steps.fixup;steps.undo=[['Undo','done','Put back 4 files from /var/lib/simm-fixup/20261130-103000 and rebuilt the initramfs.']];
 var titles={check:'Check',prepare:'Prepare before the cutover',fixup:'Fix up after the cutover',offline:'Fix up an attached disk',undo:'Undo the last fix-up'};
 on('/api/linuxfix',function(q){var d=q.data||{};if(q.method==='GET'){return ok({linuxFix:V.linuxFix});}
  var key=d.vm?'vm:'+d.vm.toLowerCase():'host:'+String(d.address||'').toLowerCase();
  if(d.action==='forget'){V.linuxFix.accounts=V.linuxFix.accounts.filter(function(a){return a.key!==key;});return ok();}
  if(!trusted[key]&&!d.hostKey){return ok({ok:false,error:'The SSH host key of '+d.address+' is not trusted yet.',hostKey:'SHA256:ex4mpleHostKeyForTheDemoOnlyZm9vYmFy',changed:false});}
  trusted[key]=true;V.linuxFix.accounts=V.linuxFix.accounts.filter(function(a){return a.key!==key;}).concat([{key:key,vm:d.vm||'',user:d.user||'root',address:d.address,port:d.port||22}]);
  var run={key:key,vm:d.vm||'',address:d.address,mode:d.mode,modeTitle:titles[d.mode]||d.mode,state:'running',message:'Connected to '+d.address+' over SSH.',steps:[],started:iso(),finished:''};
  V.linuxFix.runs=[run].concat(V.linuxFix.runs.filter(function(r){return r.key!==key;}));
  var list=(steps[d.mode]||steps.check).slice();
  var tick=function(){if(run.state!=='running'){return;}var s=list.shift();if(s){run.steps.push({step:s[0],status:s[1],message:s[2]});run.message=s[2];return;}run.state=run.steps.some(function(x){return x.status==='warning';})?'warning':'done';run.finished=iso();run.message=(d.vm||d.address)+': '+titles[d.mode]+(d.mode==='check'?' found what is listed; nothing was changed.':' finished.');};
  X.tickers=X.tickers||[];X.tickers.push(tick);return J(202,{ok:true});});
})();
