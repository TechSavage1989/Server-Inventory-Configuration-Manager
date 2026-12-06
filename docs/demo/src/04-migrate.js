/* Migration plans, All jobs and servers, Replicate servers, Start VMs from
   copies, fix-ups after cutover, Roll back and the VM console. */
(function(){
'use strict';
var X=window.__DEMO_INTERNAL__,D=X.D,S=X.S,V=S.vmware,VM=X.VM,on=X.on,ok=X.ok,bad=X.bad,J=X.J,clone=X.clone,now=X.now,iso=X.iso,stamp=X.stamp,hhmmss=X.hhmmss,rnd=X.rnd,GB=X.GB,uuid=X.uuid,vlog=X.vlog;
var tickers=X.tickers;
var MIN=60000;
function T(t){return t?iso(t):undefined;}
function vddkOn(){return true;}
window.__demoVddk=function(){return vddkOn();};

/* ---------- migration plans ---------- */
var PLANS=[];X.PLANS=PLANS;var planSeq=1;
var defaultSettings={startAt:iso(now()-3*3600000),syncMinutes:15,concurrency:2,throttle:{limitMbps:0,businessMbps:400,businessStart:8,businessEnd:18},copyRoot:'C:\\ClusterStorage\\Volume1\\Hyper-V\\Copies',vmFolder:'C:\\ClusterStorage\\Volume1\\Hyper-V',keepMac:false,startVms:true,cluster:true,quiesce:true,testSwitch:'',disconnectSource:true,fixUp:true,ejectMedia:true};
function invVM(id){return X.findVM(id)||{};}
function newVM(id,o){var src=invVM(id);return Object.assign({id:id,name:src.name||id,wave:0,state:'waiting',seeded:false,rounds:0,failures:0,copyFolder:defaultSettings.copyRoot+'\\'+(src.name||id),disks:[]},o||{});}
function throttleText(t){if(!t||(!t.limitMbps&&!t.businessMbps)){return 'no limit';}return (t.limitMbps?t.limitMbps+' Mbps':'no limit')+(t.businessMbps?', '+t.businessMbps+' Mbps '+String(t.businessStart).padStart(2,'0')+':00 to '+String(t.businessEnd).padStart(2,'0')+':00 on weekdays':'');}
function oldVMDone(at,n){n=n||'PRINT01';return {checked:iso(at),name:'MIGRATED - DO NOT POWER ON - '+n,powerState:'poweredOff',lines:[{text:'The old VM is powered off and called MIGRATED - DO NOT POWER ON - '+n+'.'},{text:'Its network adapters are set to not connect.'}]};}
function seedPlans(){
 var t=now();
 var p={id:'p'+(planSeq++),name:'Head Office',server:'vcenter.example.com',created:iso(t-26*3600000),paused:false,settings:clone(defaultSettings),vms:[
  newVM('vm-1009',{wave:1,state:'done',seeded:true,rounds:9,lastSync:iso(t-20*3600000),lastEnded:iso(t-20*3600000),lastMode:'changed',lastVia:'vddk',lastRead:GB(1.2),lastWritten:GB(1.2),lastTracked:GB(1.2),lastSeconds:41,testedAt:iso(t-22*3600000),hyperVId:'6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e51',cutOver:iso(t-20*3600000),disks:['PRINT01-disk0.vhdx'],oldVM:oldVMDone(t-300000)}),
  newVM('vm-1001',{wave:2,state:'ready',seeded:true,rounds:31,lastSync:iso(t-6*MIN),lastEnded:iso(t-6*MIN),lastMode:'changed',lastVia:'vddk',lastRead:GB(0.6),lastWritten:GB(0.6),lastTracked:GB(0.6),lastSeconds:22,testedAt:iso(t-2*3600000)}),
  newVM('vm-1003',{wave:3,state:'ready',seeded:true,rounds:28,lastSync:iso(t-11*MIN),lastEnded:iso(t-11*MIN),lastMode:'changed',lastVia:'vddk',lastRead:GB(3.4),lastWritten:GB(3.4),lastTracked:GB(3.4),lastSeconds:57}),
  newVM('vm-1012',{wave:3,state:'waiting',seeded:false}),
  newVM('vm-1011',{wave:4,state:'waiting',seeded:false})]};
 p.vms.forEach(function(v){var s=invVM(v.id);v.name=s.name||v.name;});
 PLANS.push(p);
 // Earlier cutover: a rollback record and a finished fix-up for PRINT01.
 X.recordCutover({name:'PRINT01',vmId:'vm-1009',hyperVId:'6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e51',host:'HV01',at:t-20*3600000,plan:p.id,method:'plan'});
 X.keepCheckpoint('PRINT01','6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e51',t-20*3600000);
 V.fixups.push({vm:'PRINT01',hyperVId:'6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e51',host:'',via:'PowerShell Direct on this host',state:'done',message:'Fixed up: IP settings carried over, VMware Tools removed, Windows activated.',started:iso(t-20*3600000+120000),finished:iso(t-20*3600000+600000),steps:fixSteps('PRINT01',true)});
}
function fixSteps(name,done){return [{step:'Wait for Windows',status:'done',message:'Windows in '+name+' answered after 1 minute 50 seconds.'},{step:'Hidden VMware adapters',status:'done',message:'Removed 1 hidden vmxnet3 adapter.'},{step:'Network',status:'done',message:'Put 192.0.2.x/24, gateway 192.0.2.1 and DNS 192.0.2.21, 192.0.2.22 on "Ethernet" (matched by MAC). No duplicate address.'},{step:'Data disks',status:'done',message:'All disks online.'},{step:'VMware Tools',status:'done',message:'Removed VMware Tools and its leftovers; Windows restarts in 60 seconds.'},(done?{step:'Activation',status:'done',message:'Windows is activated (KMS).'}:{step:'Activation',status:'note',message:'Windows could not reach its KMS host yet. Windows keeps trying to activate by itself, and this application checks again after the VM restarts. The VM works meanwhile.'})];}
var live={};
// Roles of a plan VM (rule 145): set by hand, else named like a domain
// controller or SQL Server.
function demoRolesOf(v){if(v.role==='none'){return [];}if(v.role){return v.role.split(',');}var n=String(v.name||'').toLowerCase();return /(^|[^a-z])dc\d*([^a-z]|$)/.test(n)?['dc']:(/sql/.test(n)?['sql']:[]);}
V.roleChecks=V.roleChecks||[];
// Role checks after a fix-up: read-only, simulated as passing a few
// seconds after they start.
X.runRoleChecks=function(v,plan){var roles=demoRolesOf(v);if(!roles.length){return;}V.roleChecks=V.roleChecks.filter(function(x){return x.vm!==v.name;});
 var rc={vm:v.name,hyperVId:v.hyperVId||'',plan:plan,roles:roles,state:'running',message:'Checking that '+(roles.indexOf('dc')>=0?'the domain controller':'SQL Server')+' came up on '+v.name+'.',tries:1,maxTries:21,step:'reach',started:iso(),stepAt:iso(),deadline:new Date(Date.now()+1200000).toISOString(),_t:0};V.roleChecks.push(rc);};
tickers.push(function(){V.roleChecks.forEach(function(rc){if(rc.state!=='running'&&rc.state!=='waiting'){return;}rc._t=(rc._t||0)+1;if(rc._t===2){rc.state='waiting';rc.step='wait';rc.stepAt=iso();rc.nextAt=new Date(Date.now()+3000).toISOString();rc.waiting=[rc.roles.indexOf('dc')>=0?'Directory services: NTDS starting':'MSSQLSERVER: databases: Still recovering: Dental (RECOVERING)'];rc.message='Still starting on '+rc.vm+' ('+rc.waiting[0]+'). Try 1 of up to 21; the next try is in a minute.';}if(rc._t===4){rc.state='running';rc.step='reach';rc.tries=2;rc.waiting=[];rc.nextAt='';}if(rc._t<6){return;}rc.step='';
 var dc=rc.roles.indexOf('dc')>=0;rc.state='passed';rc.finished=iso();rc.message='Role checks passed on '+rc.vm+'.';
 rc.checks=dc?[{role:'dc',name:'Directory services',state:'pass',expected:'NTDS, DNS, Netlogon, KDC and DFSR running',found:'Running'},{role:'dc',name:'SYSVOL and NETLOGON shares',state:'pass',expected:'Shared',found:'Shared'},{role:'dc',name:'SYSVOL replication (DFSR)',state:'pass',expected:'4 (normal)',found:'4 (normal)'},{role:'dc',name:'USN rollback',state:'pass',expected:'No event 2095 or 1988 since start',found:'None'},{role:'dc',name:'dcdiag',state:'pass',expected:'Every test passes',found:'27 passed'},{role:'dc',name:'Replication',state:'pass',expected:'No failures',found:'4 links'},{role:'dc',name:'Time source',state:'pass',expected:'The domain hierarchy',found:'DC02.corp.example.com'}]
  :[{role:'sql',name:'MSSQLSERVER: SQL Server service',state:'pass',expected:'Running',found:'Running, starts Auto'},{role:'sql',name:'MSSQLSERVER: error log',state:'pass',expected:'No errors of severity 17 or more',found:'None'},{role:'sql',name:'MSSQLSERVER: databases',state:'pass',expected:'Every database ONLINE',found:'6 online'},{role:'sql',name:'MSSQLSERVER: DBCC CHECKDB (physical) of master, msdb and model',state:'pass',expected:'No errors',found:'No errors'}];
 rc.raw={computer:rc.vm,demo:true};});});
on('/api/rolecheck',function(q){var n=q.method==='GET'?q.query.get('vm'):q.data.vm,rc=V.roleChecks.filter(function(x){return x.vm.toLowerCase()===String(n).toLowerCase();})[0];
 if(q.method!=='GET'&&q.data.action==='markByHand'){if(!rc){rc={vm:n,roles:['sql'],started:iso()};V.roleChecks.push(rc);}rc.state='passed';rc.byHand=true;rc.finished=iso();rc.message='Marked as checked by hand. The application did not read the roles; the checks it ran are kept below.';return ok({check:clone(rc)});}
 if(q.method==='GET'){return ok({check:rc?clone(rc):null});}
 var v=null;PLANS.forEach(function(p){p.vms.forEach(function(x){if(x.name===n&&x.state==='done'){v=x;}});});if(!v){return bad(n+' is not a cut-over VM of a migration plan.');}
 if(!demoRolesOf(v).length){return bad(n+' is not set as a SQL Server or domain controller.');}X.runRoleChecks(v,'');return ok({check:clone(V.roleChecks[V.roleChecks.length-1])});});
function planView(p){
 var sum={total:p.vms.length,waiting:0,copying:0,ready:0,testing:0,scheduled:0,done:0,failed:0},t=now();
 var vms=p.vms.map(function(v){var o={};for(var k in v){if(k[0]!=='_'){o[k]=v[k];}}
  o.roles=demoRolesOf(v);o.roleWhy=v.role?'Set by you.':(o.roles.length?'Found inside Windows today.':'');o.found=X.demoRoleHits(v.name,o.roles);
  if(v.state==='waiting'){sum.waiting++;}else if(v.state==='copying'||v.state==='cutting'){sum.copying++;}else if(v.state==='ready'){sum.ready++;}else if(v.state==='testing'){sum.testing++;}else if(v.state==='done'){sum.done++;}else if(v.state==='failed'){sum.failed++;}
  if(v.cutoverAt&&v.state!=='done'){sum.scheduled++;}
  if(!p.paused&&v.state!=='done'&&v.state!=='cutting'&&v.method!=='offline'){var ns=v.lastEnded?Date.parse(v.lastEnded)+p.settings.syncMinutes*MIN:t;o.nextSync=iso(Math.max(ns,t));}
  var L=live[p.id+'|'+v.id];if(L){var el=(t-L.started)/1000;o.live={cutover:L.cutover,percent:Math.min(100,Math.floor(100*L.done/L.total)),bytesRead:Math.round(L.done),bytesPerSecond:el>0?Math.round(L.done/el):0,secondsLeft:L.rate?Math.round((L.total-L.done)/L.rate):0,elapsed:Math.round(el)};}
  if(!o.testedAt){o.testedAt=X.ZERO;}
  var pts=demoPoints(p,v);if(pts.length){o.points=pts;o.usableAt=pts[0].at;}
  return o;});
 var pc=p.vms.filter(function(v){return v.state!=='done'&&v.cutoverAt&&v.state!=='cutting';}).length,pv=p.vms.filter(function(v){return v.paused&&v.state!=='done';}).length;
 return {id:p.id,name:p.name,server:p.server,created:p.created,paused:p.paused,cutovers:pc,pausedVMs:pv,settings:p.settings,throttle:throttleText(p.settings.throttle),summary:sum,blocked:'',vms:vms};
}
// Cutover actions (rule 119): each cut-over VM of a plan with actions shows
// them done; the demo's DNS server answers with the A and PTR changes.
function cutoverList(){var out=[];PLANS.forEach(function(p){var a=p.settings.cutoverActions;if(!a){return;}p.vms.forEach(function(v){if(v.state!=='done'){return;}var mine=(a.vms||[]).filter(function(x){return x.vmId===v.id;})[0]||{},steps=[];
  if(a.preScript){steps.push({key:'pre',title:'Before cutover: '+a.preScript.split('\\').pop(),state:'done'});}
  if(a.dns&&a.dns.enabled&&mine.address){steps.push({key:'dns',title:'DNS records on '+a.dns.server,state:'done',message:'Moved the A and PTR records to '+mine.address.split('/')[0]+'. The old records were saved first.'});}
  if(a.postScript){steps.push({key:'post',title:'After cutover: '+a.postScript.split('\\').pop(),state:'done'});}
  if(steps.length){out.push({vm:v.name,vmId:v.id,planId:p.id,plan:p.name,started:v.cutOver||iso(),steps:steps});}});});return out;}
on('/api/cutover',function(q){var d=q.data||{};
 if(q.method==='GET'){return ok({cutovers:cutoverList()});}
 if(d.action==='preview'){return ok({previews:(d.vms||[]).map(function(v){var m=invVM(v.vmId)||{},name=String(v.name).toLowerCase(),zone=(d.dns&&d.dns.zone)||'corp.example.com',old=(m.ipAddress||'10.20.0.50'),nw=String(v.address).split('/')[0],rev=function(ip){var o=ip.split('.');return {zone:o[2]+'.'+o[1]+'.'+o[0]+'.in-addr.arpa',name:o[3]};},ro=rev(old),rn=rev(nw);
   return {key:v.vmId,vm:v.name,fqdn:name+'.'+zone,old:old,new:nw,hash:'demo-'+v.vmId+'-'+nw,changes:[{op:'add',type:'A',zone:zone,name:name,data:nw},{op:'remove',type:'A',zone:zone,name:name,data:old},{op:'add',type:'PTR',zone:rn.zone,name:rn.name,data:name+'.'+zone},{op:'remove',type:'PTR',zone:ro.zone,name:ro.name,data:name+'.'+zone}],notes:[]};})});}
 if(d.action==='applyDNS'||d.action==='runPost'){return ok();}
 if(d.action==='previewVM'){return ok({preview:{key:d.vm,vm:d.vm,changes:[],notes:['The DNS server already holds the new records.']}});}
 return bad('Unknown action.');});
// Dry run (rule 122): an estimate from the fictional inventory, assuming
// 100 MB/s per copy and 3% change a day. Nothing moves.
on('/api/plans/dryrun',function(q){var d=q.data||{},rate=104857600,conc=Math.max(1,d.concurrency||2),vms=[],lanes=[],seed=0,day=0,longest=0,need=0;for(var i=0;i<conc;i++){lanes.push(0);}
 (d.vmIds||[]).forEach(function(id){var m=invVM(id);if(!m.name){return;}var used=m.usedBytes||GB(40),off=(d.methods||{})[id]==='offline',secs=Math.round(used/rate),change=Math.round(used*0.03),cut=off?secs+480:Math.round(change*(d.syncMinutes||60)/1440/rate)+Math.round(used/(300*1048576))+480;
   if(!off){lanes.sort(function(a,b){return a-b;});lanes[0]+=secs;seed+=used;day+=change;}longest=Math.max(longest,cut);need+=Math.round(used*1.05)+GB(1);
   vms.push({id:id,name:m.name,method:off?'offline':'',usedBytes:used,changePerDay:change,changeMeasured:false,seedSeconds:off?0:secs,syncBytes:off?0:Math.round(change*(d.syncMinutes||60)/1440),syncSeconds:off?0:Math.max(1,Math.round(change*(d.syncMinutes||60)/1440/rate)),cutoverSeconds:cut,copyNeed:Math.round(used*1.05)+GB(1)});});
 var free=GB(2048);
 return ok({dryRun:{vms:vms,rate:rate,rateMeasured:false,rateFrom:0,limitMbps:0,concurrency:conc,seedBytes:seed,seedSeconds:Math.max.apply(null,lanes),syncBytesPerDay:day,syncMbps:day*8/86400/1e6,longestCutover:longest,copyFolder:d.copyRoot||'D:\\Hyper-V\\Disks',copyNeed:need,copyFree:free,copyOk:need<=free,datastores:[],assumptions:['No earlier copies to measure: 100 MB/s per copy assumed.','Each VM changes about 3% of its used data a day.','A cutover takes 2 minutes to shut down, a verify of the copy at 300 MB/s, 1 minute to create the VM and 5 minutes of fix-up.'],warnings:[]}});});
// Recovery points: one per finished round, as many as the setting keeps.
function demoPoints(p,v){
 if(!v.seeded||v.state==='done'||v.method==='offline'||!v.lastEnded){return [];}
 var keep=((p.settings.points||S.recoveryPoints||{}).keep),n=Math.min(Math.max(0,keep==null?8:keep),Math.max(0,(v.rounds||1)-1)),out=[];
 var first=Date.parse(v.lastEnded)-(v.lastSeconds||30)*1000;out.push({at:iso(first),latest:true,seqs:[0]});
 for(var i=1;i<=n;i++){out.push({at:iso(first-i*p.settings.syncMinutes*MIN),bytes:GB(0.2+((i*7)%5)/10),seqs:[i]});}
 return out;}
function planById(id){return PLANS.filter(function(p){return p.id===id;})[0];}
on('/api/plans',function(q){var d=q.data;
 if(q.method==='GET'){var waves={};(VM.plan&&VM.plan.vms||[]).forEach(function(p){waves[p.id]=p.wave;});
  var out={ok:true,plans:PLANS.map(planView),sweeping:Object.keys(live).length>0,blocked:'',hyperVHere:true,inventory:{open:!!VM.inventory,server:VM.inventory&&VM.inventory.server,serverType:VM.inventory&&VM.inventory.serverType,live:true},waves:waves,testing:false,cutovers:cutoverList()};
  if(q.query.get('switches')==='1'){out.switches=[{name:'SET-vSwitch0',type:'External'},{name:'Isolated test',type:'Private'}];}
  return J(200,out);}
 if(d.action==='importList'){var used={};PLANS.forEach(function(pl){pl.vms.forEach(function(v){used[v.id]=pl.name;});});var rows=[],line=2;
  (VM.inventory&&VM.inventory.vms||[]).filter(function(m){return !m.template;}).slice(0,9).forEach(function(m,i){var r={line:line++,name:m.name,id:m.id,wave:1+Math.floor(i/3),method:i===4?'offline':'',ok:true};
   if(used[m.id]){r.ok=false;r.reason='Already in the migration plan '+used[m.id]+'.';}else{var rd=(m.readiness||[]).filter(function(x){return x.target==='hyperv';})[0];if(rd&&rd.status==='blocked'){r.ok=false;r.reason='Blocked: '+((rd.findings||[])[0]||{message:'see the VM in Discovery'}).message;}else if(rd&&rd.status==='skip'){r.ok=false;r.reason='A VMware system VM. It is not moved.';}}rows.push(r);});
  rows.push({line:line++,name:'OLDAPP99',ok:false,reason:(function(sv){return 'Not found on '+sv+' when it was last read. Check the name, or read '+sv+' again in Discovery.';})(VM.inventory?VM.inventory.server:'vcenter.example.com')});
  var taken=rows.filter(function(r){return r.ok;}).length;return ok({list:{rows:rows,taken:taken,skipped:rows.length-taken,columns:['name','wave','method']}});}
 if(d.action==='create'){if(!d.vmIds||!d.vmIds.length){return bad('Choose at least one VM.');}var waves={};(VM.plan&&VM.plan.vms||[]).forEach(function(p){waves[p.id]=p.wave;});
  var bad1=d.vmIds.filter(function(id){var m=invVM(id);return m.encrypted&&(m.disks||[]).some(function(x){return x.encrypted;});});
  var p={id:'p'+(planSeq++),name:d.name||'Plan',server:VM.inventory?VM.inventory.server:'vcenter.example.com',created:iso(),paused:false,settings:Object.assign(clone(defaultSettings),d.settings||{}),vms:d.vmIds.map(function(id){return newVM(id,{wave:(d.waves&&id in d.waves)?d.waves[id]:(waves[id]||0),method:(d.methods||{})[id]||'',rdm:((d.rdms||{})[id]||{}).mode||'',passThrough:((d.rdms||{})[id]||{}).passThrough||null});})};
  if(!p.settings.startAt||p.settings.startAt===X.ZERO){p.settings.startAt=iso();}
  PLANS.push(p);vlog('[INFO] Created the migration plan '+p.name+' with '+p.vms.length+' VM(s).');return ok({id:p.id});}
 if(d.action==='sizeInfo'){var sp=d.id?planById(d.id):null,sv0=sp?sp.vms.filter(function(v){return (d.vmIds||[])[0]===v.id;})[0]:null,sm=invVM((d.vmIds||[])[0])||{};
  var src={memoryMB:sm.memoryMb||(sv0&&sv0.memoryMB)||8192,cpus:sm.cpus||(sv0&&sv0.cpus)||4},size=d.size||(sv0&&sv0.size)||null,mem=size&&size.memoryMB||src.memoryMB,cpus=size&&size.cpus||src.cpus,warn=[],gb=function(mb){return (mb/1024).toFixed(1)+' GB';};
  var minMB=/dc/i.test(sm.name||'')||/sql/i.test(sm.name||'')?4096:2048,minWhat=/dc/i.test(sm.name||'')?'a domain controller':(/sql/i.test(sm.name||'')?'SQL Server':'Windows Server with the desktop');
  if(size&&mem<minMB){warn.push(gb(mem)+' is below the '+gb(minMB)+' '+minWhat+' needs to run well; it may be slow, page heavily or fail to start.');}
  if(size&&mem<src.memoryMB){warn.push('It had '+gb(src.memoryMB)+' on VMware; programs that used that memory will page to disk.');}
  if(size&&cpus<src.cpus){warn.push('It had '+src.cpus+' processors on VMware; busy times will be slower with '+cpus+'.');}
  var fixed=/sql|exch/i.test(sm.name||''),dmin=Math.min(mem,Math.max(512,Math.floor(mem/2),minMB)),dmax=Math.max(src.memoryMB,mem);
  if(size&&size.dynamic&&fixed){warn.push('SQL Server and Exchange keep their own memory: give them a fixed amount rather than dynamic memory.');}
  return ok({source:src,size:size,minMB:minMB,minWhat:minWhat,warnings:warn,dynamic:{minMB:dmin,maxMB:dmax,fixed:fixed},text:gb(mem)+' of memory'+(size&&size.dynamic?' at startup (dynamic, '+gb(size.minMB||dmin)+' to '+gb(size.maxMB||dmax)+')':'')+' and '+cpus+' processors'});}
 var p=planById(d.id);if(!p){return bad('That plan no longer exists.');}
 var pick=function(){return p.vms.filter(function(v){return !d.vmIds||!d.vmIds.length||d.vmIds.indexOf(v.id)>=0;});};
 if(d.action==='overrides'){var zo=pick(),o=d.overrides&&Object.keys(d.overrides).length?d.overrides:null;if(o&&zo.some(function(v){return v.state==='done';})){return bad('A chosen VM is already cut over.');}zo.forEach(function(v){v.overrides=o;vlog('[INFO] '+v.name+': '+(o?'its own settings saved; the rest follow the plan.':'follows the plan again.'));});return ok({changed:zo.map(function(v){return v.name;})});}
 if(d.action==='setSize'){var zs=pick();if(zs.some(function(v){return v.state==='done';})){return bad('A chosen VM is already cut over.');}zs.forEach(function(v){v.size=d.size&&(d.size.memoryMB||d.size.cpus||d.size.dynamic)?d.size:null;v.placement=null;vlog('[INFO] '+v.name+': size on Hyper-V '+(v.size?'changed':'the same as on VMware')+'; the VMware VM is not changed.');});return ok({changed:zs.map(function(v){return v.name;})});}
 if(d.action==='startSmaller'){var ss=pick()[0];if(!ss||!d.size||!d.size.memoryMB){return bad('Choose one VM and the memory it starts with.');}if(String(d.confirm||'').toLowerCase()!==p.name.toLowerCase()){return bad('Confirm with the plan\'s name.');}ss.size=Object.assign({},ss.size||{},{memoryMB:d.size.memoryMB});if(d.node){ss.node=d.node;}ss.state='ready';ss.error='';ss.placement=null;ss.cutoverAt=iso();vlog('[INFO] '+ss.name+': starts with '+(d.size.memoryMB/1024).toFixed(1)+' GB; cutting over now.');return ok();}
 if(d.action==='role'){var rp=pick();if(rp.some(function(v){return v.state==='cutting';})){return bad('A chosen VM is being cut over.');}if(['','sql','dc','sql,dc','none'].indexOf(d.role||'')<0){return bad('Choose SQL Server, domain controller, both or neither.');}rp.forEach(function(v){v.role=d.role||'';});return ok();}
 if(d.action==='update'){Object.assign(p.settings,d.settings||{});return ok();}
 if(d.action==='pause'||d.action==='resume'){p.paused=d.action==='pause';if(p.paused){Object.keys(live).forEach(function(k){if(k.indexOf(p.id+'|')===0&&!live[k].cutover){var v=live[k].vm;v.state=v.seeded?'ready':'waiting';delete live[k];}});}return ok();}
 if(d.action==='pauseVMs'||d.action==='resumeVMs'||d.action==='resumeCutover'){var on=d.action==='pauseVMs',ids=d.vmIds||[];if(d.action==='resumeCutover'&&String(d.confirm||'').toLowerCase()!==p.name.toLowerCase()){return bad('Confirm with the plan\'s name to resume and cut over.');}
  if(!on&&p.paused&&ids.length){p.paused=false;p.vms.forEach(function(v){if(ids.indexOf(v.id)<0&&v.state!=='done'){v.paused=true;}});}
  var changed=[];pick().forEach(function(v){if(v.state==='done'||!!v.paused===on){return;}v.paused=on;changed.push(v.name);if(d.action==='resumeCutover'&&v.cutoverAt&&Date.parse(v.cutoverAt)>now()){v.cutoverAt=iso();}});if(!on&&!ids.length){p.paused=false;}return ok({changed:changed});}
 if(d.action==='sync'){var ans={queued:0,skipped:[]};pick().forEach(function(v){if(v.method==='offline'){ans.skipped.push(v.name+' copies at its cutover');return;}if(['waiting','ready','failed'].indexOf(v.state)<0){ans.skipped.push(v.name+' is '+(v.state==='copying'?'copying now':v.state==='testing'?'being tested':v.state==='done'?'cut over':'busy'));return;}v.syncNow=true;ans.queued++;});if(p.paused){ans.paused=true;}return ok({sync:ans});}
 if(d.action==='cutover'){if(String(d.confirm||'').toLowerCase()!==p.name.toLowerCase()){return bad('Confirm with the plan\'s name to cut over: each chosen VM\'s guest is shut down, its last changes are copied and the Hyper-V VM is created.');}
  var at=d.at&&d.at!=='now'?Date.parse(d.at):now();if(d.point&&pick().length!==1){return bad('Choose one VM to cut over to an earlier recovery point.');}pick().forEach(function(v){if(v.state!=='done'){v.cutoverAt=iso(at);if(d.point){v.cutoverPoint=d.point;}}});return ok();}
 if(d.action==='placement'){var pv=pick()[0];if(!pv){return bad('Choose one VM.');}var need=(pv.memoryMB||8192),planned=p.settings.node||'HV-NODE02';
  var nodes=[{name:'HV-NODE01',state:'Up',availableMB:98304,totalMB:262144,cpus:48,runningVMs:11,runningVCPUs:36},{name:'HV-NODE02',state:'Up',availableMB:6144,totalMB:262144,cpus:48,runningVMs:19,runningVCPUs:58}];
  nodes.forEach(function(n){n.fits=n.availableMB>=need;n.why=n.fits?'':n.name+' has '+(n.availableMB/1024).toFixed(1)+' GB of memory free and '+pv.name+' is given '+(need/1024).toFixed(1)+' GB.';});
  var chosen=pv.node&&nodes.filter(function(n){return n.name===pv.node&&n.fits;}).length?pv.node:nodes.filter(function(n){return n.name===planned&&n.fits;}).length?planned:'HV-NODE01';
  pv.placement={checked:iso(),needMB:need,needCPUs:pv.cpus||4,planned:planned,chosen:chosen,pinned:!!pv.node,canMove:true,storage:'CSV-Volume1',storageFree:2.4e12,nodes:nodes,others:nodes.filter(function(n){return n.fits&&n.name!==chosen;}).map(function(n){return n.name;}),
   why:chosen===planned?pv.name+' starts on '+planned+', which has room.':pv.name+' starts on '+chosen+', which has room: '+planned+' has 6.0 GB of memory free and '+pv.name+' needs '+(need/1024).toFixed(1)+' GB.'};return ok({placement:pv.placement});}
 if(d.action==='setNode'){var nv=pick()[0];if(!nv||nv.state==='done'){return bad('Choose a VM that is not cut over.');}nv.node=d.node||'';vlog('[INFO] '+nv.name+' starts on '+(nv.node||'the node with room at cutover')+'.');return ok({changed:[nv.name]});}
 if(d.action==='rebalance'){var rv=pick()[0];if(!rv){return bad('Choose one VM.');}var rp=rv.placement&&rv.placement.rebalance;if(!d.rebalanceHash||!d.confirm){return ok({placement:rv.placement});}if(String(d.confirm||'').toLowerCase()!==p.name.toLowerCase()){return bad('Confirm with the plan\'s name.');}if(!rp||rp.hash!==d.rebalanceHash){return bad('The Hyper-V hosts changed since you looked; check the new moves and confirm again.');}(rp.moves||[]).forEach(function(m){vlog('[INFO] '+rv.name+': '+m.vm+' now runs on '+m.to+'.');});rv.node=rp.node;rv.state='ready';rv.error='';rv.placement=null;rv.cutoverAt=iso();rv.rebalance={state:'done',done:(rp.moves||[]).length,total:(rp.moves||[]).length,message:'Made room on '+rp.node+'; '+rv.name+' is cutting over there now.'};return ok();}
 if(d.action==='dynamicMemory'){var dv=pick()[0];if(!dv){return bad('Choose one VM.');}var dpl=dv.placement&&dv.placement.dynamic;if(!d.dynamicHash||!d.confirm){return ok({placement:dv.placement});}if(String(d.confirm||'').toLowerCase()!==p.name.toLowerCase()){return bad('Confirm with the plan\'s name.');}if(!dpl||dpl.hash!==d.dynamicHash){return bad('The Hyper-V hosts changed since you looked; check the VMs again and confirm.');}var dpk=(d.dynamic||[]);if(!dpk.length){return bad('Choose at least one VM to switch.');}dpk.forEach(function(k){var c=(dpl.changes||[]).filter(function(x){return x.id===k.id;})[0];if(c){vlog('[INFO] '+dv.name+': '+c.vm+' now uses Dynamic Memory and is running again.');}});dv.node=dpl.node;dv.state='ready';dv.error='';dv.placement=null;dv.cutoverAt=iso();dv.rebalance={kind:'dynamic',state:'done',done:dpk.length,total:dpk.length,message:'Made room on '+dpl.node+' by switching '+dpk.length+' VMs to Dynamic Memory; '+dv.name+' is cutting over there now.'};return ok();}
 if(d.action==='startOn'){var sv=pick()[0];if(!sv||!d.node){return bad('Choose one VM and the node it starts on.');}if(String(d.confirm||'').toLowerCase()!==p.name.toLowerCase()){return bad('Confirm with the plan\'s name.');}sv.node=d.node;sv.state='ready';sv.error='';sv.placement=null;sv.cutoverAt=iso();vlog('[INFO] '+sv.name+': starts on '+d.node+'; cutting over now.');return ok();}
 if(d.action==='cancelCutover'){pick().forEach(function(v){delete v.cutoverAt;});return ok();}
 if(d.action==='method'){pick().forEach(function(v){v.method=d.method||'';if(v.method==='offline'&&v.state==='failed'){v.state='waiting';v.error='';}});return ok();}
 if(d.action==='checkOldVM'){p.vms.forEach(function(v){if(v.state==='done'&&v.oldVM){v.oldVM.checked=iso();}});return ok();}
 if(d.action==='oldvm'){var ov=pick()[0];if(!ov||ov.state!=='done'){return bad('Choose one cut-over VM.');}ov.oldVM=oldVMDone(now(),ov.name);vlog('[INFO] Set the network adapters of '+ov.name+'\'s old VM to not connect and renamed it MIGRATED - DO NOT POWER ON - '+ov.name+'. Records were saved first, so Roll back puts them back.');return ok();}
 if(d.action==='cutoverActions'){p.settings.cutoverActions=d.cutoverActions||null;vlog('[INFO] Saved the cutover actions of '+p.name+'.');return ok();}
 if(d.action==='verify'){var vv=pick()[0];if(!vv||!vv.seeded||vv.state==='done'){return bad('Only a VM with a finished copy that is not cut over can be verified.');}vv.verify={running:true,started:iso(),percent:0};vlog('[INFO] '+vv.name+': verifying the copy: every chunk is read back and compared with its record; nothing is changed.');return ok();}
 if(d.action==='stopVerify'){var vx=pick()[0];if(vx&&vx.verify&&vx.verify.running){vx.verify={started:vx.verify.started,ended:iso(),passed:false,summary:'Stopped before every disk was read; nothing was changed.'};}return ok();}
 if(d.action==='markTested'){pick().forEach(function(v){v.testedAt=iso();});return ok();}
 if(d.action==='deleteNewVM'||d.action==='migrateAgain'){pick().forEach(function(v){if(!v.rolledBack)return;v.rolledBack.deleted=v.rolledBack.deleted||iso();if(d.action==='migrateAgain'){v.rolledBack.again=iso();v.state='ready';v.hyperVId='';v.cutOver='';v.ha=null;v.syncNow=true;}});return ok();}
 if(/^diag/.test(d.action)||d.action==='diagnose'){var vd=pick()[0];if(!vd){return bad('Choose one VM.');}if(!vd.hyperVId){return bad(vd.name+' has no new Hyper-V VM yet; check it after its cutover');}
  if((d.action==='diagTurnOff'||d.action==='diagNewIdentity')&&String(d.confirm||'').toLowerCase()!==vd.name.toLowerCase()){return bad('Confirm with the VM\'s name.');}
  var dg=vd.diag=vd.diag||{};if(dg.step){return bad(vd.name+' is already being checked');}
  var steps={diagnose:'read',diagBootTest:'boottest',diagEndBootTest:'cleanup',diagTurnOff:'turnoff',diagNewIdentity:'identity'};dg.step=steps[d.action];dg.started=iso();dg.error='';
  var done=function(){dg.step='';dg.at=iso();
   if(d.action==='diagNewIdentity'){dg.identity='BIOS UUID {6F1D2C3A-41B7-4C1E-9A20-3D5E7F801234}, serial number 3767-2881-5744-4624-4433-4220-60.';}
   if(d.action==='diagBootTest'){dg.bootTest={name:vd.name+'-BOOTTEST',result:'booted',removed:true,heartbeat:'OkApplicationsHealthy'};}
   var f=[];if(dg.bootTest&&dg.bootTest.result==='booted'){f.push(dg.identity?{code:'boottest-booted',level:'fail',say:'The copy starts as a plain VM, so a setting of the new VM stops it starting.',evidence:'To try again, roll back, then Migrate again.',fix:'rollback'}:{code:'boottest-booted',level:'fail',say:'The copy starts as a plain VM, so one of the new VM\'s own settings stops it: the old VM\'s BIOS UUID and serial number.',evidence:'The boot test VM '+vd.name+'-BOOTTEST had no network, its own BIOS ID, no TPM and no checkpoint, and Windows answered.',fix:'newIdentity'});}
   else{f.push({code:'nostart',level:'fail',say:'Windows has not started: the VM has been on for 14 minutes and Windows does not answer.',evidence:'Hyper-V\'s heartbeat is not answering. Turning it off loses nothing and lets its disk be read.',fix:'turnOff'});f.push({code:'boottest-offer',level:'info',say:'A boot test tells whether the copy or the new VM\'s settings is the problem.',evidence:'It starts a plain VM on a child disk of the copy, then removes it.',fix:'bootTest'});}
   f.push({code:'filter-third',level:'info',say:'A third-party disk filter is installed: fltsrv (Acronis). It loads at boot.',evidence:'It is not a cause by itself; it is listed so the setting is known.'});
   if(dg.identity){f.push({code:'identity-new',level:'ok',say:'The new VM now has its own hardware ID.',evidence:dg.identity});}
   dg.findings=f;dg.headline=f[0].say;dg.level=f[0].level;vlog('[INFO] '+vd.name+': '+dg.headline);};
  setTimeout(done,d.action==='diagBootTest'?8000:3000);return ok();}
 if(d.action==='checkLeftover'){var vl=pick()[0];if(!vl){return bad('Choose one VM.');}if(vl.leftover&&vl.leftover.step){return ok({leftover:vl.leftover});}vl.leftover=null;if(vl.state==='failed'&&/now exists on the Hyper-V host/.test(vl.error||'')){vl.state='ready';vl.error='';}return ok({leftover:null});}
 if(d.action==='cleanupCutover'){var vc=pick()[0];if(!vc){return bad('Choose one VM.');}if(String(d.confirm||'').toLowerCase()!==vc.name.toLowerCase()){return bad('Confirm with the VM\'s name to clean up and cut over again.');}vc.leftover=Object.assign(vc.leftover||{name:vc.name,why:''},{step:'delete',percent:0,error:''});vlog('[INFO] '+vc.name+': removing the VM an earlier cutover left; its checkpoint files are discarded, the copies are kept.');setTimeout(function(){vc.leftover=null;vc.state='ready';vc.error='';vc.cutoverAt=iso();vlog('[INFO] '+vc.name+': cleaned up; cutting over now.');},3000);return ok();}
 if(d.action==='ha'||d.action==='checkHA'){pick().forEach(function(v){if(v.state==='done'){v.ha={state:'added',at:iso(),cluster:'HVCL01',group:v.name,owner:'HV02',status:'Online',addedNow:d.action==='ha'};}});return ok();}
 if(d.action==='test'){var v=pick()[0];if(!v||!(v.state==='ready'||(v.state==='failed'&&v.seeded&&d.point))){return bad('Only a VM that is in sync can be tested, or choose one of its recovery points.');}if(d.point&&!demoPoints(p,v).some(function(x){return x.at===d.point;})){return bad('The recovery point of '+d.point.slice(0,16).replace('T',' ')+' is no longer kept; choose another.');}v.state='testing';v.test={name:v.name+'-TEST',vmId:uuid(),folder:p.settings.copyRoot+'\\Test cutovers\\'+v.name,copies:[v.name+'-disk0.vhdx'],children:[v.name+'-disk0-test.avhdx'],started:iso()};if((v.roles||[]).indexOf('sql')>=0){v.testCheck={testVM:v.test.name,state:'passed',message:'SQL Server came up on '+v.test.name+': services, the error log and every database are fine.',started:iso(),finished:iso()};}vlog('[INFO] Started '+v.test.name+' on differencing disks, its adapters not connected.');return ok();}
 if(d.action==='findTest'){var vf=pick()[0];if(!vf||!vf.test){return bad('That VM has no test VM.');}if(!vf.test.vmId){vf.test.vmId=uuid();}return ok({vmId:vf.test.vmId,state:vf.test.off?'Off':'Running'});}
 if(d.action==='startTestVM'){var vs=pick()[0];if(!vs||!vs.test){return bad('That VM has no test VM.');}delete vs.test.off;delete vs.test.error;vlog('[INFO] Started the test VM '+vs.test.name+'.');return ok({state:'Running'});}
 if(d.action==='testChecks'){var tv=pick()[0];if(!tv||!tv.test){return bad(tv?tv.name+' has no test VM running. Use Test first, then run the checks on its test VM.':'Choose one VM.');}tv.testCheck={testVM:tv.test.name,state:'passed',message:'SQL Server came up on '+tv.test.name+': services, the error log and every database are fine.',started:iso(),finished:iso()};if(tv.gate&&tv.gate.test){delete tv.gate;}return ok();}
 if(d.action==='endTest'){var v2=pick()[0];if(!v2||!v2.test){return bad('That VM is not being tested.');}vlog('[INFO] Ended '+v2.test.name+': removed it and its differencing disks by ID. The copies were not touched.');delete v2.test;v2.state='ready';v2.testedAt=iso();return ok();}
 if(d.action==='remove'){p.vms=p.vms.filter(function(v){return d.vmIds.indexOf(v.id)<0;});return ok();}
 if(d.action==='delete'){if(String(d.confirm||'').toLowerCase()!==p.name.toLowerCase()){return bad('Confirm with the plan\'s name to delete it.');}PLANS.splice(PLANS.indexOf(p),1);return ok();}
 return bad('Unknown action.');
});
function startRound(p,v,cutover){var src=invVM(v.id),used=src.usedBytes||GB(40);
 var total=cutover?(v.method==='offline'&&!v.seeded?used:GB(rnd(0.3,1.2))):(v.seeded?GB(rnd(0.4,4)):used);
 var rate=v.seeded||cutover?GB(rnd(0.25,0.45)):GB(rnd(0.9,1.4));
 live[p.id+'|'+v.id]={vm:v,plan:p,started:now(),total:total,done:0,rate:rate,cutover:cutover,phase:cutover?'shutdown':'copy',t:0};
 v.state=cutover?'cutting':'copying';v.lastAttempt=iso();v.syncNow=false;
 if(!cutover){addTransfer(p,v,total);}
}
function addTransfer(p,v,total){var tr=X.transfer('plan-'+v.id,v.name+': Hard disk 1',v.name+' (Hard disk 1)',p.settings.copyRoot+'\\'+v.name,total);tr.kind='plan';return tr;}
tickers.push(function(){
 var t=now();
 Object.keys(live).forEach(function(k){var L=live[k],v=L.vm,p=L.plan;L.t++;
  if(L.cutover&&L.phase==='shutdown'){if(L.t===1){vlog('[INFO] '+v.name+': asked the guest to shut down through VMware Tools.');var s=invVM(v.id);}if(L.t>=3){var s2=invVM(v.id);s2.powerState='poweredOff';L.phase='copy';vlog('[INFO] '+v.name+' is off. Copying the last changes.');}return;}
  if(L.phase==='copy'){L.done=Math.min(L.total,L.done+L.rate);var tr=V.transfers.filter(function(x){return x.id==='plan-'+v.id;})[0];if(tr){tr.percent=Math.floor(100*L.done/L.total);tr.bytesRead=L.done;tr.done=Math.round(tr.chunks*L.done/L.total);tr.bytesPerSecond=L.rate;tr.etaSeconds=Math.round((L.total-L.done)/L.rate);tr.updated=iso();}
   if(L.done<L.total){return;}
   if(tr){tr.state='done';tr.percent=100;tr.finished=iso();}
   v.rounds=(v.rounds||0)+1;v.lastMode=v.seeded?'changed':'seed';v.lastVia='vddk';v.lastRead=L.total;v.lastWritten=L.total;v.lastTracked=v.seeded?L.total:0;v.lastSeconds=Math.max(1,Math.round((t-L.started)/1000));v.lastSync=iso();v.lastEnded=iso();
   if(!v.seeded){v.lastWhy='First copy: read only the areas vSphere reports allocated.';}else{delete v.lastWhy;}
   v.seeded=true;v.disks=[v.name+'-disk0.vhdx'];
   if(!L.cutover){v.state='ready';delete live[k];return;}
   L.phase='create';L.t=0;vlog('[INFO] '+v.name+': final copy verified. Creating the Hyper-V VM.');return;}
  if(L.phase==='create'&&L.t>=2){delete live[k];v.state='done';v.hyperVId=uuid();v.cutOver=iso();delete v.cutoverAt;var src=invVM(v.id);
   if(v.cutoverPoint){vlog('[INFO] '+v.name+': went back to the recovery point of '+v.cutoverPoint.slice(0,16).replace('T',' ')+' before creating the VM.');v.notes=(v.notes||[]).concat(['Started from the recovery point of '+v.cutoverPoint.slice(0,16).replace('T',' ')+'.']);delete v.cutoverPoint;}
   vlog('[OK] '+v.name+' was created on '+(p.settings.cluster?'HVCLU01 (highly available)':'HV01')+' and started.');
   X.afterCutover(src.name?src:{name:v.name,id:v.id},{hyperVId:v.hyperVId,host:'HV01',plan:p.id,method:'plan',fixUp:p.settings.fixUp});}
 });
 PLANS.forEach(function(p){if(p.paused){return;}var running=p.vms.filter(function(v){return live[p.id+'|'+v.id];}).length;
  p.vms.forEach(function(v){if(!v.paused&&v.cutoverAt&&Date.parse(v.cutoverAt)<=t&&(v.state==='ready'||(v.state==='waiting'&&v.method==='offline'))&&!live[p.id+'|'+v.id]){startRound(p,v,true);running++;}});
  if(Date.parse(p.settings.startAt||0)>t){return;}
  p.vms.forEach(function(v){if(v.paused||running>=(p.settings.concurrency||2)||live[p.id+'|'+v.id]||v.method==='offline'){return;}
   var due=v.syncNow||v.state==='waiting'||((v.state==='ready'||v.state==='failed')&&v.lastEnded&&Date.parse(v.lastEnded)+p.settings.syncMinutes*MIN<=t);
   if(due&&['waiting','ready','failed'].indexOf(v.state)>=0){startRound(p,v,false);running++;}});});
 V.planCopy=Object.keys(live).length?{plans:1,vms:Object.keys(live).length}:null;
});

/* ---------- after a cutover: adapters, fix-up, rollback record ---------- */
var RB=V.rollback;
X.recordCutover=function(o){var id='r'+(RB.records.length+1);var dc=/^DC/i.test(o.name);
 RB.records.unshift({id:id,method:o.method==='copies'?'copies':o.method==='platform'?'platform':'move',name:o.name,plan:o.plan?((planById(o.plan)||{}).name||o.plan):'',cutoverAt:iso(o.at||now()),state:'ready',dc:dc,dcWarning:dc?'This is a domain controller. Starting the old copy after the new one has run on the network can cause USN rollback: the other domain controllers ignore its changes and replication between them breaks for good. Only roll back if the new domain controller never replicated with the others, or if you will repair the domain right away.':'',
  source:{kind:o.method==='copies'?'agent':'vmware',server:'vcenter.example.com',vmId:o.vmId||'',name:o.name,adapterRecord:'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\VMware\\vcenter.example.com\\Move\\'+o.name+'-adapters.json',nameRecord:o.method==='copies'?'':'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\VMware\\vcenter.example.com\\Move\\'+o.name+'-name.json'},new:{kind:'hyperv',id:o.hyperVId,name:o.name,host:o.host||'HV01'},
  planned:[{key:'stop',title:'Shut the new VM down'},{key:'check',title:'Check the new VM is off before anything else happens, so its addresses are never used twice'},o.method==='copies'?null:{key:'name',title:'Rename the old VM back to '+o.name+' and take out the note saying it was migrated'},{key:'network',title:'Put the old VM\'s network adapters back'},{key:'start',title:'Start the old VM'}].filter(Boolean),
  window:'Roll back works as long as the old VM stays in vcenter.example.com with its disks. Nothing deletes it.',dataWarning:'Anything written on the new VM since the cutover '+stamp(o.at||now()).slice(0,16)+' is not on the old one.'});
 RB.serial++;return id;};
X.afterCutover=function(vm,o){
 vlog('[INFO] Set every adapter of the old VM '+vm.name+' to not connect (saved first, so Roll back can put them back).');
 (vm.nics||[]).forEach(function(n){n.connected=false;});
 X.recordCutover({name:vm.name,vmId:vm.id,hyperVId:o.hyperVId,host:o.host,plan:o.plan,method:o.method});
 X.keepCheckpoint(vm.name,o.hyperVId,now());
 if(o.fixUp===false){return;}
 var f={vm:vm.name,hyperVId:o.hyperVId,host:'',via:'PowerShell Direct on this host',state:'waiting',message:'Waiting for Windows in '+vm.name+' to start.',started:iso(),steps:[]};
 V.fixups=V.fixups.filter(function(x){return x.vm!==vm.name;});V.fixups.push(f);X.runFixup(f);
};
/* Checkpoints of new VMs, taken before their first start. */
X.keepCheckpoint=function(name,hyperVId,at){var h=(S.recoveryPoints&&S.recoveryPoints.checkpointHours)||72;if(S.recoveryPoints&&S.recoveryPoints.noCheckpoint){return;}
 S.targetCheckpoints.unshift({id:'tc'+(S.targetCheckpoints.length+1),vm:name,hyperVId:hyperVId,host:'',checkpointId:uuid(),name:'Before first start (Server Inventory and Migration Manager)',why:'first start',created:iso(at),removeAfter:iso(at+h*3600000),state:'kept'});
 vlog('[INFO] '+name+': checkpoint "Before first start (Server Inventory and Migration Manager)" taken before the first start (kept '+h+' hours).');};
on('/api/target-checkpoints',function(q){if(q.method==='GET'){return ok({checkpoints:S.targetCheckpoints});}var d=q.data,c=S.targetCheckpoints.filter(function(x){return x.id===d.id;})[0];
 if(d.action==='scan'){S.targetCheckpointScan={running:true,computers:['HV01','HV02'],findings:[]};X.later(2500,function(){S.targetCheckpointScan={at:iso(),computers:['HV01','HV02'],findings:S.targetCheckpoints.filter(function(x){return x.state==='kept';}).map(function(x){return {computer:x.host||'HV01',vm:x.vm,vmId:x.hyperVId,checkpointId:x.checkpointId,name:x.name,created:x.created,owned:true,recordId:x.id,status:'warn',note:'Made by this application; removed once the VM passed its checks.'};})};});return ok({});}
 if(!c||(c.state!=='kept'&&c.state!=='restored')){return bad('That checkpoint is not recorded here.');}
 if(d.action==='restore'){if(String(d.confirm||'').toLowerCase()!==c.vm.toLowerCase()){return bad('Confirm with the VM\'s name, '+c.vm+'.');}c.busy='going back';
  X.later(4000,function(){delete c.busy;c.state='restored';c.restored=iso();c.note='Went back to it '+stamp().slice(0,16)+' and started the VM again.';vlog('[INFO] '+c.vm+': shut down through Windows, went back to "'+c.name+'" and started again.');
   V.fixups=V.fixups.filter(function(x){return x.vm!==c.vm;});V.fixups.push({vm:c.vm,hyperVId:c.hyperVId,host:'',via:'checkpoint',state:'failed',message:'Went back to the checkpoint '+c.name+', so the fix-up has to run again. Use Fix up now.',started:iso(),finished:iso(),steps:[]});});return ok({checkpoints:S.targetCheckpoints});}
 if(d.action==='remove'){c.busy='merging';c.percent=40;X.later(3000,function(){delete c.busy;delete c.percent;c.state='removed';c.removedAt=iso();c.note='Removed (removed by hand); Hyper-V merged it into the VM\'s disks.';vlog('[INFO] '+c.vm+': removed the checkpoint "'+c.name+'".');});return ok({checkpoints:S.targetCheckpoints});}
 return bad('Unknown action.');});
X.runFixup=function(f){f.state='waiting';f.message='Waiting for Windows in '+f.vm+' to start.';f.steps=[];f._t=0;f._run=true;delete f.finished;};
tickers.push(function(){PLANS.forEach(function(p){p.vms.forEach(function(v){var f=v.verify;if(!f||!f.running){return;}f.percent=Math.min(100,(f.percent||0)+20);if(f.percent>=100){v.verify={started:f.started,ended:iso(),passed:true,percent:100,summary:'Passed: every chunk of '+(v.name.length%3+1)*40+' GB on 1 disk matches its record.',report:'D:\\Reports\\Verification\\'+p.name+'\\'+v.name+'-verify.html'};vlog('[INFO] '+v.name+': verify passed.');}});});});
tickers.push(function(){V.fixups.forEach(function(f){if(!f._run){return;}f._t++;var all=fixSteps(f.vm,true);
 if(f._t<4){return;}if(f._t===4){f.state='running';f.message='Fixing up '+f.vm+' through PowerShell Direct.';}
 var n=Math.min(all.length,Math.floor((f._t-4)/2)+1);f.steps=all.slice(0,n);
 if(n>=all.length&&(f._t-4)>=all.length*2){f.state='done';f.message='Fixed up: IP settings carried over, VMware Tools removed, Windows activated.';f.finished=iso();f._run=false;PLANS.forEach(function(p){p.vms.forEach(function(v){if(v.name===f.vm&&v.state==='done'){X.runRoleChecks(v,p.name);}});});}});});

/* rollback */
var rbRun=null;
on('/api/rollback/guides',function(){return ok({guides:clone(D.rbGuides)});});
on(/^\/api\/rollback\/(run|stop)$/,function(q){var a=q.match[1];
 if(a==='stop'){if(rbRun){rbRun.stop=true;}return ok();}
 var r=RB.records.filter(function(x){return x.id===q.data.id;})[0];if(!r){return bad('That record no longer exists.');}
 if(r.dc&&!q.data.dcConfirmed){return bad('Tick the box to confirm you understand the domain controller warning.');}
 if(RB.running){return bad('Another rollback is running.');}
 r.state='running';r.started=iso();r.steps=r.planned.map(function(s){return {key:s.key,title:s.title,state:''};});RB.running=r.id;RB.serial++;rbRun={r:r,i:0,t:0};return J(202,{ok:true});
});
tickers.push(function(){if(!rbRun){return;}var r=rbRun.r;rbRun.t++;if(rbRun.t%2){return;}var s=r.steps[rbRun.i];
 if(!s){r.state='done';r.finished=iso();r.message=r.name+' is rolled back: the old VM runs again and the new one is off (not deleted).';r.logPath='C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\Rollback\\'+r.id+'.log';RB.running='';RB.serial++;
  var vm=X.findVMByName(r.name);if(vm){vm.powerState='poweredOn';(vm.nics||[]).forEach(function(n){n.connected=true;});}
  PLANS.forEach(function(p){p.vms.forEach(function(v){if(v.name===r.name&&v.state==='done'){v.state='ready';delete v.hyperVId;delete v.cutOver;v.notes=['Rolled back '+stamp().slice(0,16)+': the old VM runs again.'];}});});rbRun=null;return;}
 s.state='ok';s.at=iso();s.message={name:'Renamed the old VM back to '+r.name+' and took out the migrated note.',stop:'Shut down through the integration services.',check:'The new VM is off.',network:'Put 1 adapter back as recorded.',start:'Started the old VM in vSphere.'}[s.key]||'Done.';RB.serial++;rbRun.i++;});

/* ---------- Replicate servers (agents and jobs) ---------- */
var REPL={ok:true,pushing:false,pushLog:[],pushResults:null,serial:1,isAdministrator:true,defaultPort:44390,agents:[]};X.REPL=REPL;
function job(id,name,disks,o){var t=now();var j={spec:{id:id,name:name,disks:disks.map(function(d,i){return {source:String(i),target:name+'-disk'+i+'.vhdx'};}),receiver:{address:'192.0.2.40:44380',thumbprint:'3F9A6C0E1B7D4A25C8E0F13B6A9D2C4E7F0A1B3C5D7E9F2A4C6E8B0D1F3A5C7E'},intervalMinutes:0,throttle:{limitMbps:0},compress:true,allowLive:false,rpoMinutes:15,stopServices:[],shutdownAfterCutover:true,fullReadAtCutover:false},
 status:{state:'idle',message:'',rounds:0,recoveryPoint:X.ZERO,initialCopyAt:X.ZERO,lastStart:X.ZERO,lastEnd:X.ZERO,nextRun:iso(t+60000),lastDurationSeconds:0,lastRead:0,lastSent:0,totalSent:0,failures:0,disks:disks.map(function(sz,i){return {source:String(i),target:name+'-disk'+i+'.vhdx',size:sz,passes:0,verified:false,chunks:Math.ceil(sz/4194304),done:0,read:0,sent:0,changed:0};}),rescanNext:false,consistent:false},rpoSeconds:0,hasCode:true,_used:disks.map(function(sz){return sz*0.45;})};
 return Object.assign(j,o||{});}
function seedRepl(){var t=now();
 var a1={id:'ag1',name:'SQL01',address:'sql01.example.com:44390',thumbprint:'51AC...E9',os:'windows',pushed:true,live:{reachable:true,checked:iso(),version:'3.3.0',computer:'SQL01',platform:'Windows Server 2016 Standard',jobs:[],alerts:[]}};
 var j1=job('j-sql01','SQL01 to HV01',[GB(80),GB(400)]);j1.spec.stopServices=['MSSQLSERVER','SQLSERVERAGENT'];j1.status.state='idle';j1.status.rounds=212;j1.status.recoveryPoint=iso(t-4*MIN);j1.status.initialCopyAt=iso(t-2*86400000);j1.status.lastStart=iso(t-5*MIN);j1.status.lastEnd=iso(t-4*MIN);j1.status.lastDurationSeconds=48;j1.status.lastSent=GB(0.7);j1.status.totalSent=GB(390);j1.status.nextRun=iso(t+40000);j1.status.consistent=true;j1.status.disks.forEach(function(d){d.passes=212;d.done=d.chunks;});j1.rpoSeconds=240;j1.status.message='Up to date as of '+hhmmss(t-4*MIN)+'.';
 a1.live.jobs.push(j1);
 var a2={id:'ag2',name:'LEGACY-ERP',address:'192.0.2.90:44390',thumbprint:'77B2...1C',os:'windows',pushed:true,live:{reachable:true,checked:iso(),version:'3.3.0',computer:'LEGACY-ERP',platform:'Windows Server 2003 R2 (Enterprise)',jobs:[],alerts:[]}};
 a2.live.platform='Windows Server 2008 R2 Enterprise';
 var j2=job('j-erp','LEGACY-ERP to HV01',[GB(60),GB(250)]);j2.status.state='syncing';j2.status.rounds=0;j2.status.lastStart=iso(t-3*MIN);j2.status.message='First full copy.';j2._seedLeft=true;a2.live.jobs.push(j2);
 var a3={id:'ag3',name:'web03.example.com',address:'web03.example.com:44390',thumbprint:'90DE...44',os:'linux',pushed:true,live:{reachable:true,checked:iso(),version:'3.3.0',computer:'web03',platform:'Ubuntu 22.04.4 LTS',jobs:[],alerts:[]}};
 REPL.agents.push(a1,a2,a3);
}
function replSummary(){var s={agents:REPL.agents.length,unreachable:0,jobs:0,healthy:0,behind:0,failing:0,paused:0,cutOver:0,alerts:0};REPL.agents.forEach(function(a){if(!a.live.reachable){s.unreachable++;}a.live.jobs.forEach(function(j){s.jobs++;var st=j.status.state;if(st==='paused'){s.paused++;}else if(st==='error'){s.failing++;}else if(st==='cut-over'){s.cutOver++;}else if(j.rpoSeconds>j.spec.rpoMinutes*60){s.behind++;}else{s.healthy++;}});s.alerts+=a.live.alerts.filter(function(x){return !x.cleared;}).length;});return s;}
function stripJob(j){var o={};for(var k in j){if(k[0]!=='_'){o[k]=j[k];}}return o;}
function replView(){var v={};for(var k in REPL){v[k]=REPL[k];}v.agents=REPL.agents.map(function(a){var o=clone({id:a.id,name:a.name,address:a.address,thumbprint:a.thumbprint,os:a.os,pushed:a.pushed});o.live=Object.assign({},a.live,{jobs:a.live.jobs.map(stripJob)});return o;});v.summary=replSummary();return v;}
function agentById(id){return REPL.agents.filter(function(a){return a.id===id;})[0];}
on('/api/repl/state',function(){return J(200,replView());});
on('/api/repl/local',function(){return ok({selected:true,path:'C:\\ClusterStorage\\Volume2\\Replicas'});});
on('/api/repl/runbook',function(){return ok({path:'D:\\Reports\\Replication-Runbook.html',docx:'D:\\Reports\\Replication-Runbook.docx'});});
on('/api/repl/push',function(){return bad('Remote agent installation is disabled. Set up the agent locally on each source server, then use Add an existing agent to pair it with this console.');});
on('/api/repl/agent',function(q){var d=q.data,a=agentById(d.id||d.agent);
 if(d.action==='disks'){return ok({disks:[{id:'0',size:GB(80),system:true,volumes:[{name:'v1',mounts:[],fileSystem:'FAT32',length:104857600},{name:'v2',mounts:['C:\\'],fileSystem:'NTFS',length:GB(79.9)}]},{id:'1',size:GB(400),system:false,volumes:[{name:'v3',mounts:['D:\\'],fileSystem:'NTFS',length:GB(399.9)}]}]});}
 if(d.action==='receiverdisks'){return ok({from:'agent',address:d.address,folder:true,disks:[]});}
 if(d.action==='forget'||d.action==='uninstall'){REPL.agents=REPL.agents.filter(function(x){return x!==a;});REPL.serial++;return ok();}
 if(d.action==='add'){REPL.agents.push({id:'ag'+(REPL.agents.length+1),name:d.name||d.address,address:d.address,thumbprint:d.thumbprint||'',os:'windows',pushed:false,live:{reachable:true,checked:iso(),version:'3.3.0',computer:d.name||'',platform:'Windows Server 2022',jobs:[],alerts:[]}});REPL.serial++;return ok();}
 return ok();});
on('/api/repl/job',function(q){var d=q.data,a=agentById(d.agent);if(!a){return bad('That agent is not in the console.');}
 var j=a.live.jobs.filter(function(x){return x.spec.id===d.id;})[0];
 if(d.action==='save'){var spec=d.spec||{};if(j){Object.assign(j.spec,spec);return ok({job:stripJob(j)});}
  var sizes=(spec.disks||[{source:'0'}]).map(function(x,i){return i?GB(400):GB(80);});var nj=job('j-'+Math.random().toString(16).slice(2,10),spec.name||(a.name+' to HV01'),sizes,{});Object.assign(nj.spec,spec,{id:nj.spec.id});
  if(d.local){nj.spec.receiver={address:'192.0.2.40:44380',thumbprint:'3F9A6C0E1B7D4A25C8E0F13B6A9D2C4E7F0A1B3C5D7E9F2A4C6E8B0D1F3A5C7E'};}
  nj.status.state='syncing';nj.status.lastStart=iso();nj._seedLeft=true;a.live.jobs.push(nj);REPL.serial++;return ok({job:stripJob(nj)});}
 if(!j){return bad('That job no longer exists.');}
 if(d.action==='log'){return ok({lines:[stamp(now()-2*86400000)+'  Round 1 (first full copy) finished in 41 minutes.',stamp(Date.parse(j.status.lastEnd)||now())+'  Round '+j.status.rounds+' finished in '+j.status.lastDurationSeconds+' seconds; recovery point '+stamp(Date.parse(j.status.recoveryPoint)||now())+'. Change tracking read 1.9 GB of NTFS changes.']});}
 if(['cutover','delete','finish-by-hand'].indexOf(d.action)>=0&&String(d.typed||'').toLowerCase()!==j.spec.name.toLowerCase()){return bad('Confirm with the job\'s name, '+j.spec.name+'.');}
 if(d.action==='schedule'){j.spec.cutoverAt=d.at||undefined;return ok();}
 if(d.action==='pause'){j.status.state='paused';j.status.message='Paused by an operator.';return ok();}
 if(d.action==='resume'){j.status.state='idle';j.status.nextRun=iso(now()+5000);return ok();}
 if(d.action==='sync'||d.action==='rescan'){if(j.status.state==='idle'||j.status.state==='error'){j.status.nextRun=iso(now()+1000);}return ok();}
 if(d.action==='clear'){a.live.alerts.forEach(function(x){x.cleared=true;});return ok();}
 if(d.action==='cutover'){j.status.state='cutting-over';j.status.phase='stopping services';j._cut={t:0};j.status.message='Stopping '+(j.spec.stopServices.length?j.spec.stopServices.join(', '):'nothing')+', then the final round.';return ok();}
 if(d.action==='cancel-cutover'){j.status.state='idle';delete j._cut;j.status.message='Cutover canceled; the services were started again.';return ok();}
 if(d.action==='finish-by-hand'){j.status.state='cut-over';j.status.cutoverDone=true;return ok();}
 if(d.action==='delete'){a.live.jobs.splice(a.live.jobs.indexOf(j),1);return ok();}
 return ok();});
tickers.push(function(){var t=now();REPL.agents.forEach(function(a){a.live.checked=iso();a.live.jobs.forEach(function(j){var st=j.status;
 if(st.recoveryPoint&&st.recoveryPoint!==X.ZERO){j.rpoSeconds=Math.round((t-Date.parse(st.recoveryPoint))/1000);}
 if(j._cut){j._cut.t++;if(j._cut.t===3){st.phase='final round';}if(j._cut.t>=9){st.state='cut-over';st.cutoverDone=true;st.phase='';st.recoveryPoint=iso();st.message='The final round finished. '+(j.spec.shutdownAfterCutover?'The server was shut down.':'');delete j._cut;X.recordCutover({name:a.name,hyperVId:'',host:'HV01',method:'copies'});}return;}
 if(st.state==='paused'||st.state==='cut-over'||st.state==='held'){return;}
 if(st.state==='idle'&&Date.parse(st.nextRun)<=t){st.state='syncing';st.lastStart=iso();st.disks.forEach(function(d){d.done=0;d.read=0;d.sent=0;});j._round={need:j._seedLeft?null:GB(rnd(0.3,2))};}
 if(st.state==='syncing'){var seed=!!j._seedLeft,allDone=true;st.disks.forEach(function(d,i){var used=j._used[i];var step=seed?Math.max(GB(3),used/30):d.size/6;d.done=Math.min(d.chunks,d.done+Math.ceil(step/4194304));d.read=Math.round(Math.min(seed?used:d.size,d.done*4194304));d.sent=seed?Math.round(d.read*0.55):Math.round((j._round&&j._round.need||GB(1))*d.done/d.chunks/st.disks.length);if(d.done<d.chunks){allDone=false;}});
  if(allDone){st.rounds++;st.lastEnd=iso();st.lastDurationSeconds=Math.round((t-Date.parse(st.lastStart))/1000);st.recoveryPoint=iso(Date.parse(st.lastStart));st.lastSent=st.disks.reduce(function(s,d){return s+d.sent;},0);st.totalSent+=st.lastSent;st.state='idle';st.nextRun=iso(t+45000);st.consistent=true;st.disks.forEach(function(d){d.passes++;});
   if(seed){st.initialCopyAt=iso();delete j._seedLeft;a.live.alerts.push({id:a.live.alerts.length+1,time:iso(),job:j.spec.id,jobName:j.spec.name,level:'info',kind:'initial',text:'The initial copy of '+j.spec.name+' is complete. It can be tested and cut over.',cleared:true});}
   st.message='Up to date as of '+hhmmss()+'. Next round at '+hhmmss(t+45000)+'.';}}
 });});});

/* ---------- Start VMs from copies (agent replicas on this host) ---------- */
var FAIL={failovers:[]};
function copies(){var list=[];REPL.agents.forEach(function(a){a.live.jobs.forEach(function(j){j.status.disks.forEach(function(d,i){var seeded=j.status.initialCopyAt&&j.status.initialCopyAt!==X.ZERO;list.push({name:d.target,size:d.size,complete:!!seeded&&j.status.state!=='syncing',verified:false,round:j.spec.id+'@'+j.status.recoveryPoint,job:j.spec.id,recoveryPoint:j.status.recoveryPoint,updated:iso(),busy:j.status.state==='syncing',generation:i===0?2:1,held:j._held||undefined,machine:i===0?{name:a.name,cpus:8,memoryMB:65536,firmware:'uefi',adapters:1,addresses:['192.0.2.40']}:undefined});});});});return list;}
on('/api/repl/failover',function(q){var d=q.data;
 if(q.method==='GET'){var o={ok:true,hyperV:true,folder:'D:\\Migration\\Received',receiving:true,failovers:FAIL.failovers,copies:copies()};if(q.query.get('switches')==='1'){o.switches=[{name:'SET-vSwitch0',type:'External'},{name:'Isolated test',type:'Private'}];}return J(200,o);}
 if(d.action==='start'){var r=d.request||{};var f={id:'f'+(FAIL.failovers.length+1),mode:r.mode||'test',name:r.name,vmId:uuid(),copies:r.copies||[],recoveryPoint:iso(),started:iso()};FAIL.failovers.push(f);REPL.agents.forEach(function(a){a.live.jobs.forEach(function(j){if(j.status.disks.some(function(x){return (r.copies||[]).indexOf(x.target)>=0;})){j._held='test failover '+r.name;if(f.mode==='test'){j.status.state='held';}}});});
  if(f.mode==='production'){X.recordCutover({name:String(r.name||'VM'),hyperVId:f.vmId,host:'HV01',method:'copies'});}return ok();}
 if(d.action==='end'){FAIL.failovers=FAIL.failovers.filter(function(x){return x.id!==d.id;});REPL.agents.forEach(function(a){a.live.jobs.forEach(function(j){if(j._held){delete j._held;if(j.status.state==='held'){j.status.state='idle';}}});});return ok();}
 return ok();});
var TT={running:false,log:[],error:'',tests:[]};
on('/api/repl/targettest',function(q){var t=V.target;if(q.method==='GET'){return J(200,Object.assign({ok:true,connected:!!t.connected,platform:t.platform||'',server:t.server||'',user:t.user||'',node:t.node||''},TT));}
 if(q.data.action==='start'){TT.running=true;TT.log=[hhmmss()+'  Pausing the job when its current round finishes, so the copy is one whole recovery point.'];setTimeout(function(){TT.log.push(hhmmss()+'  Cloned the receiver VM as '+(q.data.name||'TEST')+' and disconnected its adapters.');TT.log.push(hhmmss()+'  Started the clone from its disks. Replication resumed.');TT.running=false;TT.tests=[{id:'t1',name:q.data.name||'TEST',vmId:'201',started:iso()}];},4000);return ok();}
 if(q.data.action==='end'){TT.tests=[];TT.log.push(hhmmss()+'  The test ended: its clone was deleted. The replica was not touched.');return ok();}return ok();});

/* ---------- All jobs and servers ---------- */
var BULK={running:false,action:'',total:0,results:[]};
function lag(t){return t&&t!==X.ZERO?Math.round((now()-Date.parse(t))/1000):-1;}
function consolesFor(row,v){var c=[];var src=v&&X.findVM(v.id||row.vm);if(src&&row.state!=='cutover'){c.push({label:'Source VM on VMware',target:{platform:'vmware',id:src.id,name:src.name,host:src.host||''}});}
 if(v&&v.hyperVId){c.push({label:'New VM on Hyper-V',target:{platform:'hyperv',id:v.hyperVId,name:v.name,host:'HV01'}});}
 if(v&&v.test){c.push({label:'Test VM',target:{platform:'hyperv',id:v.test.vmId,name:v.test.name,host:'HV01'}});}return c;}
function planRow(p,pv,v){var row={key:'plan:'+p.id+'|'+v.id,kind:'plan',method:'Migration plan',name:v.name,detail:'Plan '+p.name,plan:p.id,vm:v.id,tested:!!(v.testedAt&&v.testedAt!==X.ZERO),percent:-1,lagSeconds:-1,wave:v.wave,cutoverAt:v.cutoverAt,cutOver:v.cutOver,nextSync:v.nextSync,lastSync:v.lastSync,limitMinutes:p.settings.syncMinutes,usableAt:v.usableAt,earlierPoints:v.points?v.points.length-1:0};
 if(v.lastMode){row.lastRound={lastMode:v.lastMode,lastVia:v.lastVia,lastTracked:v.lastTracked,lastRead:v.lastRead,lastWritten:v.lastWritten,lastSeconds:v.lastSeconds,lastWhy:v.lastWhy};}
 if(v.seeded&&v.lastSync&&v.state!=='done'){row.lagSeconds=lag(v.lastSync);}
 if(v.live){row.percent=v.live.percent;row.bytesRead=v.live.bytesRead;row.bytesPerSecond=v.live.bytesPerSecond;row.secondsLeft=v.live.secondsLeft;}
 var behind=p.settings.syncMinutes>0&&row.lagSeconds>p.settings.syncMinutes*120+600;
 if(v.state==='done'){row.state='cutover';row.reason='Cut over: the Hyper-V VM was created from the final copy.';}
 else if(v.state==='cutting'){row.state='cuttingover';row.reason='The guest is shut down and the final copy is running.';}
 else if(v.state==='testing'||v.test){row.state='testing';row.reason='A test VM runs on differencing disks; syncs wait until the test ends.';}
 else if(p.paused){row.state='paused';row.reason='Paused with the whole plan '+p.name+' (every VM in it). Resume carries on with this VM only.';}
 else if(v.paused){row.state='paused';row.reason='This VM is paused by itself; the rest of the plan '+p.name+' carries on. Resume to carry on.';}
 else if(v.state==='failed'){row.state='failed';row.reason='The last round failed'+(v.error?': '+v.error:'')+'. It is retried on its own.';}
 else if(!v.seeded&&v.method==='offline'){row.state='atcutover';row.reason='Copied at its cutover, while shut down. Schedule or start the cutover when downtime suits.';}
 else if(!v.seeded){row.state='seeding';row.reason='The first full copy has not finished yet.';}
 else if(v.state==='copying'){row.state='syncing';row.reason='A sync is copying the changes since the last one. A whole copy exists, so it can be cut over.';}
 else if(behind){row.state='behind';row.overdue=true;row.reason='The last sync is older than twice the plan\'s interval.';}
 else{row.state='insync';row.reason='Seeded and kept in sync. Test it, then cut over.';}
 var acts=[];if(row.state!=='cutover'&&row.state!=='cuttingover'){if(row.state!=='testing'&&row.state!=='atcutover'){acts.push('sync');}acts.push(p.paused||v.paused?'resume':'pause');if(!v.test&&v.state==='ready'){acts.push('test');}if(v.test){acts.push('endtest');}if(v.seeded||v.method==='offline'){acts.push('cutover');}acts.push('wave');}
 if(v.cutoverAt&&v.state!=='done'){acts.push('cancelcutover');}row.actions=acts;row.consoles=consolesFor(row,v);return row;}
function jobRow(a,j){var st=j.status;var row={key:'job:'+a.id+'|'+j.spec.id,kind:'job',method:'Agent replication',name:a.name,detail:'Job '+j.spec.name+' on '+a.address,agent:a.id,job:j.spec.id,host:a.address.split(':')[0],os:a.live.platform,percent:-1,lagSeconds:-1,limitMinutes:j.spec.rpoMinutes,wave:j._wave||0,nextSync:st.nextRun,lastSync:st.recoveryPoint===X.ZERO?undefined:st.recoveryPoint,usableAt:st.recoveryPoint===X.ZERO||st.state==='cut-over'?undefined:st.recoveryPoint};
 var seeded=st.initialCopyAt&&st.initialCopyAt!==X.ZERO;if(st.recoveryPoint&&st.recoveryPoint!==X.ZERO){row.lagSeconds=j.rpoSeconds;}
 if(st.state==='syncing'||st.state==='cutting-over'){var c=0,dn=0,rd=0;st.disks.forEach(function(d){c+=d.chunks;dn+=d.done;rd+=d.read;});row.percent=c?Math.floor(dn*100/c):0;row.bytesRead=rd;}
 if(j.spec.cutoverAt){row.cutoverAt=j.spec.cutoverAt;}
 if(st.state==='cut-over'){row.state='cutover';row.reason='The final round finished. The new machine can take over; nothing more runs for this job.';}
 else if(st.state==='cutting-over'){row.state='cuttingover';row.reason='Services are stopped and the final round is running.';}
 else if(st.state==='held'){row.state='testing';row.reason='A test VM runs from the copies, so rounds are held. End the test to carry on replicating.';}
 else if(st.state==='paused'){row.state='paused';row.reason='Paused by an operator. Resume to carry on.';}
 else if(!seeded){row.state='seeding';row.reason='The first full copy is running. It cannot be tested or cut over until it finishes.';}
 else if(st.state==='syncing'){row.state='syncing';row.reason='A round is copying the changes since the last recovery point. A whole copy exists, so it can be tested or cut over.';}
 else{row.state='insync';row.reason='A whole copy exists and stays current. Test it, then cut over.';}
 var acts=[];if(row.state!=='cutover'&&row.state!=='cuttingover'){if(row.state!=='testing'){acts.push('sync');}acts.push(st.state==='paused'?'resume':'pause');if(seeded&&row.state!=='testing'){acts.push('test','cutover');}acts.push('wave');}row.actions=acts;row.consoles=[];return row;}
var stateText={notconfigured:'Not configured',agent:'Agent installed, no job',unreachable:'Agent not answering',seeding:'Initial copy',atcutover:'Copies at cutover',insync:'In sync, ready to cut over',syncing:'Syncing',behind:'Behind',paused:'Paused',testing:'Testing',cuttingover:'Cutting over',cutover:'Cut over',failed:'Failed',running:'Running',finished:'Finished'};
function rows(){var out=[],known={};
 REPL.agents.forEach(function(a){known[a.name.toLowerCase()]=1;known[a.name.split('.')[0].toLowerCase()]=1;if(!a.live.jobs.length){out.push({key:'agent:'+a.id,kind:'agent',method:'Agent replication',name:a.name,detail:a.address,agent:a.id,host:a.address.split(':')[0],os:a.live.platform,percent:-1,lagSeconds:-1,state:'agent',reason:'The agent answers. Create a replication job to start copying.',actions:['createjob'],wave:0});return;}a.live.jobs.forEach(function(j){out.push(jobRow(a,j));});});
 var inPlan={};PLANS.forEach(function(p){var pv=planView(p);pv.vms.forEach(function(v){inPlan[v.id]=1;known[v.name.toLowerCase()]=1;out.push(planRow(p,pv,v));});});
 V.transfers.filter(function(t){return t.kind==='move';}).forEach(function(t){var id=t.id.replace(/^move-/,'').split('|')[0];if(inPlan[id]){return;}var name=t.source.replace(/ \(.*$/,'');known[name.toLowerCase()]=1;inPlan[id]=1;
  out.push({key:'move:'+id,kind:'move',method:'Move VMs',name:name,detail:'To '+t.target,vm:id,percent:t.state==='running'?t.percent:-1,lagSeconds:-1,state:t.state==='running'?'seeding':'insync',stateText:t.state==='running'?'Copying':'Copied',reason:t.state==='running'?'Move VMs is copying this VM.':'The last Move VMs copy finished. Copy again for a delta, or cut over in Move VMs.',actions:[],wave:0});});
 if(VM.inventory){VM.inventory.vms.forEach(function(v){if(inPlan[v.id]||v.template||(v.readiness||[]).some(function(r){return r.status==='skip';})){return;}if(known[v.name.toLowerCase()]){return;}var host=v.guestHostName||v.ipAddress||'';var w=(VM.plan.vms.filter(function(p){return p.id===v.id;})[0]||{}).wave||0;
  out.push({key:'vm:'+v.id,kind:'vm',method:'Not configured',name:v.name,detail:VM.inventory.server,vm:v.id,host:host,os:v.guestOs,state:'notconfigured',reason:'Nothing moves this VM yet. Add it to a Migration plan (nothing installed in it), or install the agent to replicate it.',percent:-1,lagSeconds:-1,wave:w,actions:host&&v.powerState==='poweredOn'?['install']:[],consoles:[{label:'VM on VMware',target:{platform:'vmware',id:v.id,name:v.name,host:v.host}}]});});}
 var c=S.convert;if(c.running||c.endedAtUnixMs>now()-12*3600000&&c.status!=='idle'){out.push({key:'task:convert',kind:'task',method:'Convert disk images',name:String(c.source||'').split('\\').pop()||'Conversion',detail:'To '+(c.target||''),state:c.running?'running':c.status==='failed'?'failed':'finished',reason:c.message,percent:c.running&&c.progress.chunks?Math.floor(100*c.progress.done/c.progress.chunks):-1,lagSeconds:-1,wave:0,actions:[]});}
 var m=S.migrate;if(m.running||(m.endedAtUnixMs&&m.endedAtUnixMs>now()-12*3600000)){out.push({key:'task:shares',kind:'task',method:'Move file shares',name:m.source||'File shares',detail:m.plan.length+' share(s) to '+(m.targetName||X.COMPUTER),state:m.running?'running':m.status==='failed'?'failed':'finished',reason:m.message,percent:-1,lagSeconds:-1,wave:0,actions:[]});}
 var r=S.restore;if(r.status==='running'||(r.endedAtUnixMs&&r.endedAtUnixMs>now()-12*3600000)){out.push({key:'task:restore',kind:'task',method:'Restore',name:(r.scan&&r.scan.sourceComputer)||'Restore',detail:'To '+X.COMPUTER,state:r.status==='running'?'running':r.status==='failed'?'failed':'finished',reason:r.message,percent:-1,lagSeconds:-1,wave:0,actions:[]});}
 out.forEach(function(x){if(!x.stateText){x.stateText=stateText[x.state]||x.state;}if(!x.actions){x.actions=[];}});
 out.sort(function(a,b){if(a.wave!==b.wave){if(!a.wave||!b.wave){return b.wave?1:-1;}return a.wave-b.wave;}return a.name.toLowerCase()<b.name.toLowerCase()?-1:1;});
 out.forEach(function(x){var t=x.kind==='plan'?'plan:'+x.plan:(x.kind==='job'||x.kind==='agent')?'agent:'+x.agent:(x.kind==='vm'||x.kind==='move')&&VM.inventory?'server:'+VM.inventory.server:'';if(t){x.customerTag=t;x.customer=custOf(t);}});
 var sum={total:out.length,states:{},scheduled:0,methods:{}};Object.keys(stateText).forEach(function(k){sum.states[k]=0;});out.forEach(function(x){sum.states[x.state]=(sum.states[x.state]||0)+1;sum.methods[x.kind]=(sum.methods[x.kind]||0)+1;if(x.cutoverAt&&x.state!=='cutover'){sum.scheduled++;}});sum.customers=custSummaries(out);return {rows:out,summary:sum};}
X.rows=rows;
/* Customers and sites (customers.go): labels on plans, agents and Discovery servers. */
var CUST={plans:{},agents:{},servers:{'vcenter.example.com':'Contoso'}};
function custMap(k){return k==='plan'?CUST.plans:k==='agent'?CUST.agents:CUST.servers;}
function custOf(tag){var i=tag.indexOf(':'),k=tag.slice(0,i),id=tag.slice(i+1);var own=custMap(k)[k==='server'?id.toLowerCase():id]||'';if(!own&&k==='plan'){var p=planById(id);if(p){own=CUST.servers[String(p.server||'').toLowerCase()]||'';}}return own;}
function custNames(){var seen={};['plans','agents','servers'].forEach(function(k){Object.keys(CUST[k]).forEach(function(id){seen[CUST[k][id]]=1;});});return Object.keys(seen).sort();}
var custRank=['failed','unreachable','behind','paused','cuttingover','testing','seeding','syncing','running','atcutover','agent','notconfigured','insync','finished','cutover'];
function custSummaries(out){var by={},order=[],any=false;out.forEach(function(r){var k=(r.customer||'').toLowerCase();if(r.customer){any=true;}if(!by[k]){by[k]={name:r.customer||'',total:0,states:{},worst:''};order.push(k);}var c=by[k];c.total++;c.states[r.state]=(c.states[r.state]||0)+1;if(!c.worst||custRank.indexOf(r.state)<custRank.indexOf(c.worst)){c.worst=r.state;}});
 if(!any){return null;}order.sort(function(a,b){if(!a!==!b){return a?-1:1;}return a<b?-1:1;});return order.map(function(k){var c=by[k];c.worstText=stateText[c.worst]||c.worst;c.worstCount=c.states[c.worst];return c;});}
on('/api/customers',function(q){var d=q.data||{};if(q.method==='POST'){var name=String(d.customer||'').trim().slice(0,64),same=custNames().filter(function(n){return n.toLowerCase()===name.toLowerCase();})[0];if(same){name=same;}
 (d.tags||[]).forEach(function(t){var i=t.indexOf(':'),k=t.slice(0,i),id=t.slice(i+1);if(k==='server'){id=id.toLowerCase();}if(name){custMap(k)[id]=name;}else{delete custMap(k)[id];}});return J(200,{ok:true,customer:name,names:custNames(),tags:CUST});}
 return J(200,{ok:true,names:custNames(),tags:CUST});});
var SUPPORT={running:false,path:'',files:0,started:0};
on('/api/support/bundle',function(q){
  if(q.method==='POST'){SUPPORT={running:true,path:'',files:0,started:Date.now()};}
  if(SUPPORT.running){var n=Math.floor((Date.now()-SUPPORT.started)/400),total=48;
    if(n<total){return J(200,{ok:true,running:true,step:'Adding Logs/VMs/APP'+String(n%12+1).padStart(2,'0')+'.log',done:n,total:total});}
    SUPPORT.running=false;SUPPORT.path='C:\\Reports\\Support\\SIMM-Support-ADMIN01-'+new Date().toISOString().replace(/\D/g,'').slice(0,8)+'-'+new Date().toISOString().replace(/\D/g,'').slice(8,14)+'.zip';SUPPORT.files=total;}
  return J(200,{ok:true,running:false,path:SUPPORT.path,files:SUPPORT.files});
});
// Write reports: the reports this version writes, a preview built from the
// demo's rows, and the files it would write (nothing is written here).
var SR_KINDS=[{"id": "executive", "title": "Executive summary", "what": "How far the move has come, what needs attention and what happens next, in plain words.", "for": "Customers and managers", "group": "migration"}, {"id": "status", "title": "Migration status", "what": "Every server and VM with its state, last copy, next sync, wave and cutover.", "for": "Daily progress", "group": "migration"}, {"id": "vms", "title": "Per-VM detail", "what": "One page per migrated VM: copies, test, cutover, fix-up, role checks and roll back.", "for": "Engineers and handover", "group": "migration"}, {"id": "schedule", "title": "Cutover schedule", "what": "What cuts over when, wave by wave, and whether each VM is ready for it.", "for": "Change windows", "group": "migration"}, {"id": "cutovers", "title": "Cutover outcomes", "what": "Each cutover with when it happened, where the new VM runs, its fix-up and role checks, and any roll back.", "for": "Change records", "group": "migration"}, {"id": "risks", "title": "Readiness and risks", "what": "Everything that needs a decision or a fix before or after a cutover, with what to do.", "for": "Review meetings", "group": "migration"}, {"id": "changes", "title": "Before and after", "what": "What each cutover changed: the old VM and the new one, renames, network and DNS changes.", "for": "Audits and tickets", "group": "migration"}, {"id": "customers", "title": "Customers and sites", "what": "Each customer or site with how many servers it has, how many moved and what needs attention.", "for": "Account reviews", "group": "migration"}, {"id": "asbuilt", "title": "As-built environment", "what": "The environment as it runs now: clusters, hosts, storage, networks and every VM with its role, host, backups and health.", "for": "Handover and documentation", "group": "environment", "needs": "environment"}, {"id": "capacity", "title": "Capacity and headroom", "what": "Processors, memory and storage in use against what the hosts have, and whether a host can be lost.", "for": "Planning and sizing", "group": "environment", "needs": "environment"}, {"id": "hardware", "title": "Host hardware and firmware", "what": "Each host's model, serial number, BIOS, processors, memory, network and storage adapters with their drivers.", "for": "Hardware and support records", "group": "environment", "needs": "environment"}, {"id": "storage", "title": "Storage", "what": "Datastores and Cluster Shared Volumes with free space, disks and LUNs, iSCSI targets and the VM disks on each.", "for": "Storage reviews", "group": "environment", "needs": "environment"}, {"id": "network", "title": "Networks and VLANs", "what": "Networks with their VLANs, each host's switches, adapters and addresses, and every VM's network adapters.", "for": "Network documentation", "group": "environment", "needs": "environment"}, {"id": "licensing", "title": "Licensing", "what": "The licenses the environment reports, how much of each is used and when it ends. Keys stay masked.", "for": "License reviews", "group": "environment", "needs": "environment"}, {"id": "backups", "title": "Backup coverage", "what": "Which backup plan covers each migrated VM, its last good backup and what is missing.", "for": "Backup reviews", "group": "operations", "needs": "backups"}, {"id": "roles", "title": "SQL Server and domain controller health", "what": "Every VM with a SQL Server or domain controller role: its checks before and after the move and what to look at.", "for": "Application owners", "group": "operations"}, {"id": "rollbacks", "title": "Roll back history", "what": "Every cutover that can be rolled back and every roll back done, with its steps and outcome.", "for": "Change records", "group": "operations"}, {"id": "changelog", "title": "Change log", "what": "Who did what and when to each VM, with the result: syncs, tests, cutovers, fix-ups and roll backs.", "for": "Audits", "group": "operations"}];
var SR_FORMATS=[{"id": "html", "name": "Interactive web page", "what": "Opens in any browser, with tiles that filter, a search and sortable columns. Works offline."}, {"id": "docx", "name": "Word", "what": "A Word document with a linked contents list, to edit or attach to a ticket."}, {"id": "pdf", "name": "PDF", "what": "A PDF with bookmarks and links, to send or print."}, {"id": "xlsx", "name": "Excel", "what": "An Excel workbook: a summary sheet and one sheet per table, with filters on every column."}, {"id": "csv", "name": "CSV", "what": "The report's main table, for a spreadsheet."}, {"id": "md", "name": "Markdown", "what": "Plain text with tables, to paste into a ticket, wiki or e-mail."}, {"id": "json", "name": "JSON", "what": "Every value of the report as data, for another tool or a script."}];
var SR_OPTIONS={"accents": [{"id": "blue", "name": "Blue", "hex": "#2563EB"}, {"id": "teal", "name": "Teal", "hex": "#0F8B8D"}, {"id": "green", "name": "Green", "hex": "#2F855A"}, {"id": "purple", "name": "Purple", "hex": "#6B46C1"}, {"id": "orange", "name": "Orange", "hex": "#C05621"}, {"id": "red", "name": "Red", "hex": "#C53030"}, {"id": "slate", "name": "Slate", "hex": "#475569"}], "groups": [{"id": "", "name": "Don't group"}, {"id": "customer", "name": "Customer or site"}, {"id": "state", "name": "State"}, {"id": "wave", "name": "Wave"}, {"id": "plan", "name": "Plan or job"}, {"id": "method", "name": "How it moves"}, {"id": "environment", "name": "Environment"}, {"id": "cluster", "name": "Cluster"}, {"id": "host", "name": "Host"}, {"id": "datastore", "name": "Datastore or volume"}, {"id": "network", "name": "Network"}, {"id": "power", "name": "Power state"}, {"id": "os", "name": "Operating system"}, {"id": "role", "name": "Role"}, {"id": "result", "name": "Result"}, {"id": "by", "name": "Who did it"}, {"id": "vm", "name": "VM"}], "sorts": [{"id": "", "name": "As the report puts them (what needs attention first)"}, {"id": "name", "name": "By name"}, {"id": "newest", "name": "Newest first"}, {"id": "oldest", "name": "Oldest first"}], "themes": [{"id": "", "name": "Light"}, {"id": "dark", "name": "Dark"}, {"id": "auto", "name": "Follow the reader's setting"}], "details": [{"id": "", "name": "Full: every row and every part"}, {"id": "summary", "name": "Summary: chapters, tiles, charts and the first rows"}]};
function srTone(state){return {cutover:'good',insync:'good',failed:'bad',behind:'warn',paused:'warn',seeding:'live',syncing:'live',cuttingover:'live',testing:'live'}[state]||'';}
function srDemoDoc(kind,list,who){var k=SR_KINDS.filter(function(x){return x.id===kind;})[0]||SR_KINDS[0],moved=list.filter(function(r){return r.state==='cutover';}).length,bad=list.filter(function(r){return r.state==='failed'||r.state==='behind';});
 var table={id:'servers',columns:['Server','How','State','Customer'],weights:[30,25,25,20],rows:list.map(function(r){return {tone:'state:'+r.state,cells:[{text:r.name,bold:true},{text:r.method||''},{text:r.stateText||r.state,tone:srTone(r.state)},{text:r.customer||''}]};})};
 if(kind==='risks'){table={id:'risks',columns:['Server','What','What to do'],weights:[25,40,35],rows:bad.map(function(r){return {cells:[{text:r.name,bold:true},{text:r.reason||r.stateText,tone:'bad'},{text:'Open it in All jobs and servers and use the fix shown there.'}]};}),empty:'Nothing needs attention.'};}
 return {kind:kind,title:k.title,subtitle:'For '+(who&&who!=='\u0000none'?who:'all servers'),facts:[['Written',new Date().toISOString().slice(0,16).replace('T',' ')],['Servers',String(list.length)],['Written by',X.COMPUTER]],
  tiles:[{value:list.length?Math.round(100*moved/list.length)+'%':'0%',label:'Moved',tone:'good'},{value:String(bad.length),label:'Need attention',tone:bad.length?'bad':'good'},{value:String(list.length-moved),label:'Still to move',tone:'live'}],
  sections:[{id:'s1',title:kind==='risks'?'What needs attention':'Servers',level:1,lead:k.what,blocks:[{kind:'chart',chart:{title:'Where the servers are',unit:'servers',bars:[{label:'Moved',value:moved,max:list.length,tone:'good'},{label:'Need attention',value:bad.length,max:list.length,tone:'bad'},{label:'Still to move',value:list.length-moved,max:list.length}]}},{kind:'table',table:table}]}]};}
on('/api/report/savecopy',function(q){return J(200,{ok:true,path:'C:\\Users\\admin\\Documents\\'+String((q.data&&q.data.kind)||'report').replace(/[^A-Za-z0-9]+/g,'-')+'-copy'});});
on('/api/servers/report',function(q){var d=q.data||{},who=d.customer||'';var list=rows().rows.filter(function(r){return !who||(who==='\u0000none'?!r.customer:String(r.customer||'').toLowerCase()===who.toLowerCase());});
 if(d.list){var envs=VM.inventory?[{server:VM.inventory.server,type:VM.inventory.serverType||'',name:VM.inventory.server}]:[];return J(200,{ok:true,kinds:SR_KINDS,formats:SR_FORMATS,options:SR_OPTIONS,environments:envs});}
 if(d.preview){return J(200,{ok:true,doc:srDemoDoc(d.preview,list,who)});}
 var tag=(who&&who!=='\u0000none'?who.replace(/[^A-Za-z0-9]+/g,'-'):'All-servers')+'-'+new Date().toISOString().replace(/\D/g,'').slice(0,12),folder='C:\\Reports\\Status-Reports';
 if(d.kinds){var files=[];d.kinds.forEach(function(id){var k=SR_KINDS.filter(function(x){return x.id===id;})[0];(d.formats||[]).forEach(function(f){var name=k.title.replace(/[^A-Za-z0-9]+/g,'-')+'-'+tag+'.'+f;files.push({kind:id,title:k.title,format:f,name:name,path:folder+'\\'+name});});});return J(200,{ok:true,files:files,folder:folder,rows:list.length});}
 return J(200,{ok:true,path:folder+'\\Status-'+tag+'.html',rows:list.length});});
on('/api/servers',function(q){var d=q.data;
 if(q.method==='GET'){var r=rows();return J(200,{ok:true,local:{hyperV:true,computer:X.COMPUTER,running:V.receiver.running,folder:V.receiver.folder||'',defaultFolder:'C:\\ClusterStorage\\Volume2\\Replicas',port:44380,addresses:['192.0.2.40']},rows:r.rows,summary:r.summary,bulk:BULK,hyperVHere:true,isAdministrator:true,inventory:VM.inventory?VM.inventory.server:'',console:true,now:iso()});}
 if(d.action==='stop'){BULK.stop=true;return ok();}
 var keys=d.keys||[];if(['cutover','test','endtest'].indexOf(d.action)>=0&&String(d.confirm)!==String(keys.length)){return bad('Confirm with the number of servers, '+keys.length+'.');}
 BULK={running:true,action:d.action,total:keys.length,results:[],started:iso()};var all=rows().rows;var i=0;
 var iv=setInterval(function(){if(i>=keys.length||BULK.stop){clearInterval(iv);BULK.running=false;BULK.ended=iso();delete BULK.stop;return;}var k=keys[i++],row=all.filter(function(r){return r.key===k;})[0]||{name:k,actions:[]};var res=bulkOne(d,row);BULK.results.push({key:k,name:row.name,ok:res.ok,text:res.text});},600);
 return J(202,{ok:true,count:keys.length});});
function bulkOne(d,row){var a=d.action;if(a!=='wave'&&a!=='createjob'&&row.actions.indexOf(a)<0){return {ok:false,text:'Skipped: '+(row.stateText||'')+' rows cannot '+a+'.'};}
 if(row.kind==='plan'){var p=planById(row.plan),v=p&&p.vms.filter(function(x){return x.id===row.vm;})[0];if(!v){return {ok:false,text:'Not found.'};}
  if(a==='sync'){v.syncNow=true;return {ok:true,text:'Sync asked.'};}if(a==='pause'||a==='resume'){var pon=a==='pause';if(!pon&&p.paused){p.paused=false;p.vms.forEach(function(o){if(o!==v&&o.state!=='done'){o.paused=true;}});}v.paused=pon;return {ok:true,text:pon?'Paused. The rest of its plan carries on.':'Resumed. The rest of its plan is left as it was.'};}
  if(a==='test'){v.state='testing';v.test={name:v.name+'-TEST',vmId:uuid(),folder:'',copies:[],children:[],started:iso()};return {ok:true,text:'Test VM '+v.name+'-TEST started, not connected.'};}
  if(a==='endtest'){delete v.test;v.state='ready';v.testedAt=iso();return {ok:true,text:'Test ended.'};}
  if(a==='cutover'){v.cutoverAt=d.at&&d.at!==X.ZERO?d.at:iso();return {ok:true,text:d.at&&d.at!==X.ZERO?'Cutover scheduled.':'Cutting over now.'};}
  if(a==='cancelcutover'){delete v.cutoverAt;return {ok:true,text:'Cutover canceled.'};}
  if(a==='wave'){v.wave=d.wave;var pv=VM.plan.vms.filter(function(x){return x.id===v.id;})[0];if(pv){pv.wave=d.wave;pv.manual=true;}return {ok:true,text:'Wave '+d.wave+'.'};}}
 if(row.kind==='job'){var ag=agentById(row.agent),j=ag&&ag.live.jobs.filter(function(x){return x.spec.id===row.job;})[0];if(!j){return {ok:false,text:'Not found.'};}
  if(a==='sync'){j.status.nextRun=iso();return {ok:true,text:'Round started.'};}if(a==='pause'){j.status.state='paused';return {ok:true,text:'Paused.'};}if(a==='resume'){j.status.state='idle';return {ok:true,text:'Resumed.'};}
  if(a==='cutover'){j.status.state='cutting-over';j._cut={t:0};return {ok:true,text:'Cutting over.'};}if(a==='wave'){j._wave=d.wave;return {ok:true,text:'Wave '+d.wave+'.'};}
  if(a==='test'){j.status.state='held';j._held='test';return {ok:true,text:'Test VM started from the copies.'};}if(a==='endtest'){j.status.state='idle';delete j._held;return {ok:true,text:'Test ended.'};}}
 if(row.kind==='agent'&&a==='createjob'){var ag2=agentById(row.agent);var nj=job('j-'+Math.random().toString(16).slice(2,10),ag2.name+' to HV01',[GB(80),GB(200)]);nj.status.state='syncing';nj.status.lastStart=iso();nj._seedLeft=true;ag2.live.jobs.push(nj);return {ok:true,text:'Job created; the first copy started.'};}
 if(row.kind==='vm'&&a==='wave'){var pv2=VM.plan.vms.filter(function(x){return x.id===row.vm;})[0];if(pv2){pv2.wave=d.wave;pv2.manual=true;}return {ok:true,text:'Wave '+d.wave+'.'};}
 return {ok:false,text:'Skipped.'};}

/* ---------- VM console ---------- */
var CN={};var cnSeq=1;
function screen(kind,o){var c=document.createElement('canvas');c.width=1024;c.height=768;var g=c.getContext('2d');
 var grad=g.createLinearGradient(0,0,1024,768);grad.addColorStop(0,'#0b3a6e');grad.addColorStop(1,'#06223f');g.fillStyle=grad;g.fillRect(0,0,1024,768);
 g.fillStyle='#fff';g.font='300 96px Segoe UI, sans-serif';var d=new Date();var hh=d.getHours(),mm=d.getMinutes();
 if(kind==='lock'){g.fillText((hh<10?'0':'')+hh+':'+(mm<10?'0':'')+mm,64,560);g.font='300 32px Segoe UI, sans-serif';g.fillText(d.toLocaleDateString('en-US',{weekday:'long',month:'long',day:'numeric'}),70,610);g.font='20px Segoe UI, sans-serif';g.fillText('Press Ctrl+Alt+Delete to sign in.',70,690);}
 else if(kind==='signin'){g.fillStyle='rgba(255,255,255,.12)';g.beginPath();g.arc(512,250,70,0,7);g.fill();g.fillStyle='#fff';g.font='36px Segoe UI, sans-serif';g.textAlign='center';g.fillText('EXAMPLE\\admin',512,370);g.fillStyle='#fff';g.fillRect(362,400,300,36);g.fillStyle='#222';g.font='22px Segoe UI, sans-serif';g.textAlign='left';g.fillText(o&&o.typed?'\u25CF'.repeat(Math.min(18,o.typed)):'Password',372,426);g.fillStyle='#ccc';g.textAlign='center';g.font='16px Segoe UI, sans-serif';g.fillText('Type with the keyboard, or use Paste as typing.',512,470);g.textAlign='left';}
 else{g.fillStyle='#1e1e1e';g.fillRect(0,0,1024,768);g.fillStyle='#f3f3f3';g.fillRect(80,60,860,560);g.fillStyle='#2b579a';g.fillRect(80,60,860,40);g.fillStyle='#fff';g.font='18px Segoe UI, sans-serif';g.fillText('Server Manager',96,86);g.fillStyle='#222';g.font='26px Segoe UI, sans-serif';g.fillText('Welcome to Server Manager',110,150);g.font='16px Segoe UI, sans-serif';
  (function(n){var v=X.findVMByName(n)||{};var ip=v.ipAddress||'192.0.2.50';var r=/^DC/i.test(n)?'Active Directory Domain Services, DNS Server':/^SQL/i.test(n)?'SQL Server 2019 (MSSQLSERVER)':/^FS|FS0/i.test(n)?'File and Storage Services':/^WEB/i.test(n)?'Web Server (IIS)':/^PRINT/i.test(n)?'Print and Document Services':'Application Server';return ['Local Server: '+n,'Roles: '+r,'Network: Ethernet  '+ip+' (static)','Activation: Windows is activated'];})(o&&o.name||'APP01').forEach(function(t,i){g.fillText(t,110,200+i*32);});g.fillStyle='#202020';g.fillRect(0,728,1024,40);g.fillStyle='#fff';g.font='14px Segoe UI, sans-serif';g.fillText(hhmmss().slice(0,5),960,752);}
 g.fillStyle='rgba(255,255,255,.55)';g.font='13px Segoe UI, sans-serif';g.textAlign='right';g.fillText('Demo console: '+(o&&o.name||'VM'),1012,20);g.textAlign='left';
 return c.toDataURL('image/png').split(',')[1];}
function push(s){var png=screen(s.screen,{name:s.view.target.name,typed:s.typed});s.listeners.forEach(function(f){f('tiles',[{x:0,y:0,png:png}]);});}
function pushState(s){s.listeners.forEach(function(f){f('state',s.view);});}
on(/^\/api\/console\/([a-z]+)$/,function(q){var a=q.match[1],d=q.data,s=CN[d.id];
 if(a==='open'){var tg=d.target||d;var plat=tg.platform||'vmware';var caps=plat==='hyperv'?{display:'live',keyboard:true,mouse:true,typeText:true,clipToGuest:true,clipFrom:false,clipFromWhy:'Hyper-V\'s console passes no clipboard out of the VM. Use Read text from the screen, or Text from a file in the VM.',filesTo:true,filesFrom:true,filesHow:'PowerShell Direct, with an account in the VM.',native:['vmconnect','rdp'],notes:['Shown through the Hyper-V host\'s console connection (port 2179, the one Virtual Machine Connection uses): only the parts of the screen that change are sent, at the VM\'s full resolution.','Works before the VM has a network.','Nothing is installed in the VM.']}
   :{display:'live',keyboard:true,mouse:true,typeText:true,clipToGuest:true,clipFrom:true,clipFromWhy:'Text the VM copies arrives here when VMware Tools passes it on.',filesTo:true,filesFrom:true,filesHow:'Through VMware Tools\' file transfer, with an account in the VM.',native:['vmrc'],notes:['Uses the vSphere session from Discovery (a WebMKS ticket); no password is asked for.','Nothing is installed in the VM.']};
  var id='cn'+(cnSeq++);CN[id]={screen:'lock',typed:0,listeners:[],view:{id:id,target:tg,platformName:plat==='hyperv'?'Hyper-V':'VMware',where:plat==='hyperv'?(tg.host||'HV01')+' (Hyper-V console)':(tg.host||'esx01.example.com')+' (WebMKS)',caps:caps,status:'connected',message:'',typing:false,started:iso()}};
  return ok({session:CN[id].view});}
 if(!s){return ok();}
 if(a==='keys'){if(d.combo==='ctrlaltdel'&&s.screen==='lock'){s.screen='signin';s.typed=0;push(s);}return ok();}
 if(a==='input'){(d.events||[]).forEach(function(e){if(e.t!=='k'||!e.d){return;}if(s.screen==='lock'&&(e.s===0xffff||e.s===0xff9f)){return;}if(s.screen==='signin'){if(e.s===0xff0d){s.screen='desktop';push(s);}else if(e.s===0xff08){s.typed=Math.max(0,s.typed-1);push(s);}else if(e.s>=32&&e.s<127){s.typed++;push(s);}}});return ok();}
 if(a==='type'){if(d.stop){s.view.typing=false;pushState(s);return ok();}var txt=String(d.text||'');s.view.typing=true;pushState(s);var n=0;var iv=setInterval(function(){if(!s.view.typing||n>=txt.length){clearInterval(iv);s.view.typing=false;pushState(s);if(s.screen==='signin'&&/\n$/.test(txt)){s.screen='desktop';push(s);}return;}if(s.screen==='signin'&&txt[n]!=='\n'){s.typed++;push(s);}n++;},Math.max(20,d.delayMs||40));return ok();}
 if(a==='file'){s.view.file={direction:d.direction,status:'done',bytes:24576,message:'Copied 24 KB.'};pushState(s);return J(202,{ok:true});}
 if(a==='ocr'){return ok({text:s.screen==='desktop'?'Welcome to Server Manager\nLocal Server: '+s.view.target.name+'\nActivation: Windows is activated':s.screen==='signin'?'EXAMPLE\\admin\nPassword':'Press Ctrl+Alt+Delete to sign in.',language:'en-US'});}
 if(a==='text'){return ok(d.guest?{text:'Windows IP Configuration\n\nEthernet adapter Ethernet:\n   IPv4 Address. . . . . . . . . . . : 192.0.2.50\n   Subnet Mask . . . . . . . . . . . : 255.255.255.0\n   Default Gateway . . . . . . . . . : 192.0.2.1'}:{ok:false,error:'Type the path of the text file in the VM.'});}
 if(a==='native'){X.demoToast('In the real application this opens '+(d.kind==='vmrc'?'VMware Remote Console':d.kind==='rdp'?'an Enhanced session (.rdp)':'Hyper-V Virtual Machine Connection')+'.');return ok();}
 if(a==='close'){s.view.status='closed';s.view.message='The console was closed.';pushState(s);delete CN[d.id];return ok();}
 return ok();});
function FakeES(url){var es=this,u=new URL(url,location.href),id=u.searchParams.get('id');this.readyState=1;this._l={};this.url=url;
 setTimeout(function(){var s=CN[id];if(!s){return;}var f=function(name,data){var h=es._l[name]||[];h.forEach(function(fn){fn({data:JSON.stringify(data)});});};s.listeners.push(f);es._f=f;es._s=s;f('size',{w:1024,h:768});push(s);f('state',s.view);},60);}
FakeES.prototype.addEventListener=function(n,fn){(this._l[n]=this._l[n]||[]).push(fn);};
FakeES.prototype.close=function(){this.readyState=2;if(this._s){var i=this._s.listeners.indexOf(this._f);if(i>=0){this._s.listeners.splice(i,1);}}};
window.EventSource=FakeES;

seedRepl();seedPlans();
})();
