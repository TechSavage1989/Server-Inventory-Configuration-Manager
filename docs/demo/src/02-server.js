/* Collection, restore, file shares and the disk converter. */
(function(){
'use strict';
var X=window.__DEMO_INTERNAL__,S=X.S,on=X.on,ok=X.ok,bad=X.bad,J=X.J,clone=X.clone,now=X.now,stamp=X.stamp,hhmmss=X.hhmmss,rnd=X.rnd,GB=X.GB,log=X.log;
var tickers=X.tickers=X.tickers||[];

/* ---------- collection of this server ---------- */
var stepNames={SystemInfo:'System identity and baseline',OperatingSystem:'Operating system',Hardware:'Hardware and firmware',Storage:'Disks and volumes',Network:'Network configuration',Roles:'Roles and features',Updates:'Installed updates',Services:'Services',ScheduledTasks:'Scheduled tasks',Applications:'Installed applications',Security:'Local accounts and security policy',Firewall:'Windows Firewall',Shares:'SMB shares and permissions',Printers:'Printers',Certificates:'Certificates',EventLogs:'Event logs',HyperV:'Hyper-V',Cluster:'Failover clustering',DHCP:'DHCP Server',DNS:'DNS Server',AD:'Active Directory',IIS:'IIS',NPS:'Network Policy Server',WSUS:'WSUS',GPO:'Group Policy'};
var col=null;
on('/api/start',function(q){
 if(S.running){return bad('A collection is already running.');}
 var o=q.data||{},inv=(o.inventoryCategories||[]).slice(),exp=(o.exportCategories||[]).slice();
 X.setPrefs({schema:1,options:Object.assign({},o,{includeSensitive:false})});
 var steps=['Preflight validation'].concat(inv.map(function(c){return 'Inventory: '+(stepNames[c]||c.replace(/([a-z])([A-Z])/g,'$1 $2'));})).concat(exp.map(function(c){return 'Export: '+(stepNames[c]||c.replace(/([a-z])([A-Z])/g,'$1 $2'));})).concat(['Writing Word report','Writing HTML report','Writing summary and manifest','Validating package']);
 var stampDir=(function(){var d=new Date(),p=function(n){return (n<10?'0':'')+n;};return d.getFullYear()+'-'+p(d.getMonth()+1)+'-'+p(d.getDate())+'_'+p(d.getHours())+p(d.getMinutes());})();
 var root=(o.outputRoot||S.defaultOutputRoot||'D:\\Reports').replace(/\\+$/,'');
 col={steps:steps,i:0,root:root,dir:root+'\\HV01_'+stampDir,cancel:false};
 Object.assign(S,{running:true,status:'running',phase:'Preparing collection',currentStep:'Preflight validation',progress:2,completedSteps:0,totalSteps:steps.length,warningCount:0,errorCount:0,startedAtUnixMs:now(),endedAtUnixMs:0,runId:X.uuid(),outputRoot:root,message:'Collecting the inventory of HV01. Nothing is changed on this server.',packagePath:col.dir});
 log('[INFO] Server Inventory and Migration Manager 3.4.12 collector started on HV01 as '+X.ACCOUNT+'.');
 log('[INFO] Output folder: '+col.dir);
 return ok();
});
on('/api/cancel',function(){if(col){col.cancel=true;}return J(202,{ok:true});});
tickers.push(function(){
 if(!col||!S.running){return;}
 if(col.cancel){S.running=false;S.status='canceled';S.phase='Collection canceled';S.message='The collection was canceled. Partial output and diagnostic files may remain.';S.currentStep='Review the execution log for details.';S.endedAtUnixMs=now();log('[WARN] Collection canceled by the operator.');col=null;return;}
 var step=col.steps[col.i];
 if(step){
  S.currentStep=step;S.phase=/^Inventory/.test(step)?'Collecting inventory':/^Export/.test(step)?'Exporting configuration':/^Writing|Validating/.test(step)?'Writing reports':'Preparing collection';
  log('[INFO] Started: '+step);
  if(/Printers/.test(step)){log('[WARN] Printers: the Print Spooler service is disabled on this server; the collector is marked unavailable.');S.warningCount++;}
  else if(/Event logs/.test(step)){log('[INFO] Read 214 critical, error and warning events from the last 30 days.');}
  else if(/Hyper-V/.test(step)){log('[INFO] Found 6 virtual machines and 1 virtual switch.');}
  else if(/Failover clustering/.test(step)){log('[INFO] Node of cluster HVCLU01 (3 nodes, 2 Cluster Shared Volumes).');}
  log('[INFO] Completed: '+step);
  col.i++;S.completedSteps=col.i;S.progress=Math.min(99,Math.round(2+97*col.i/col.steps.length));
  return;
 }
 S.running=false;S.status='success';S.phase='Inventory complete';S.message='The consolidated reports and supporting package passed validation.';
 S.currentStep='Open the engineering report or summary to review the server inventory and configuration information.';S.progress=100;S.endedAtUnixMs=now();
 S.htmlReportPath=col.dir+'\\HV01-Server-Inventory.html';S.docxReportPath=col.dir+'\\HV01-Server-Inventory.docx';S.summaryTextPath=col.dir+'\\HV01-Summary.txt';S.zipPath=col.dir+'.zip';S.launcherLogPath=col.dir+'\\Logs\\launcher.log';S.diagnosticPath=col.dir+'\\Logs';
 S.loadedReportAvailable=true;S.loadedReportPath=S.htmlReportPath;S.loadedReportPackage=col.dir;S.loadedReportDocxPath=S.docxReportPath;S.loadedReportSummaryPath=S.summaryTextPath;S.loadedReportName=col.dir.split('\\').pop();S.loadedReportSerial++;
 S.restore.packages.lastCollection=col.dir;S.restore.packages.loadedReport=col.dir;
 log('[OK] SUCCESS: package validated (SHA-256 manifest written for 186 files). Completed: collection of HV01.');
 col=null;
});

/* ---------- restore ---------- */
function restoreScan(path,q,noFiles){var r=S.restore,pp=(q&&q.passphrase)||'';if(pp){r.unlocked=pp.length>=12;r.wrong=!r.unlocked;}var ok=!!r.unlocked;var ch=(q&&q.changes)||{};var ip=(ch.ip&&ch.ip['10.0.0.5'])||'192.0.2.21';var drv=(ch.path&&ch.path['E:'])||'D:';
 function it(id,title,detail,o){return Object.assign({id:id,title:title,detail:detail||'',available:true,blockedReason:'',defaultSelected:true},o||{});}
 function cmp(id,title,desc,impact,items,warn){return {id:id,title:title,description:desc,impact:impact,available:true,blockedReason:'',warnings:warn||[],items:items};}
 var lock=ok?{}:{available:false,blockedReason:'Unlock the migration bundle with its passphrase first.'};
 return {packagePath:path,sourceComputer:'FS-OLD-07',currentComputer:X.COMPUTER,collectedAt:'2026-11-21 09:14',sameComputer:false,isAdministrator:true,manifestVerified:true,manifestMessage:'All 231 export files match the package manifest (SHA-256).',
 bundle:{present:true,usable:ok,passphrase:ok?'ok':(r.wrong?'wrong':'none'),message:ok?'Unlocked: certificates and passwords can be restored.':(r.wrong?'The passphrase is not right.':'Type the bundle passphrase to restore certificates and IIS passwords.'),createdAt:'2026-11-21 09:14',warnings:['Certificate CN=legacy.example.com is not in the bundle: its private key was marked not exportable.']},
 mappings:[{kind:'ip',from:'10.0.0.5',to:ip,suggested:'192.0.2.21',why:'The address on this server in the same network.',options:['*','192.0.2.21','192.0.2.22'],usedBy:['IIS site Intranet','IIS site Shop']},{kind:'path',from:'E:',to:drv,suggested:'D:',why:'E: does not exist here; D: is the largest data drive.',options:['C:','D:'],usedBy:['IIS site Intranet','Share Finance','Share Projects']}],
 notMovable:[{role:'SQL Server',guidance:'Move the databases with Move SQL databases in Migration and replication.'},{role:'Active Directory Certificate Services',guidance:'Back up the CA and restore it with the AD CS tools; the package keeps its reference export.'}],
 components:[
 cmp('features','Roles and features','Windows roles and features the old server had and this server does not.','normal',[it('features:Web-Server','Web Server (IIS)','With 9 role services'),it('features:Print-Server','Print Server',''),it('features:FS-DFS-Namespace','DFS Namespaces','')],['Installed first, so items that need a role are offered now.']),
 cmp('accounts','Local users and groups','Local users, local groups and group members of the old server.','high',[it('accounts:user:svcweb','svcweb','Local user',{needsSecret:'account:svcweb',secretLabel:'Password for FS-OLD-07\\svcweb',secretOptional:true}),it('accounts:group:WebEditors','WebEditors','Local group, 3 members')],['Old SIDs in permissions and policies become this server\'s.']),
 cmp('shares','File shares','Share names, folders, settings and share permissions.','normal',[it('shares:Finance','Finance',drv+'\\Data\\Finance'),it('shares:Projects','Projects',drv+'\\Data\\Projects')]),
 cmp('certificates','Certificates','Certificates with their private keys, and public certificates missing from this server\'s stores.','high',[it('certificates:shop','CN=shop.example.com','With private key, LocalMachine\\My',lock)]),
 cmp('iis','IIS web server','Website files, sites, bindings, application pools, applications and virtual directories.','high',[it('iis','IIS configuration','2 sites, 3 application pools',ok?{}:{detail:'2 sites, 3 application pools; passwords need the bundle unlocked'})].concat(noFiles?[]:[it('iis:files:1','Website files: '+drv+'\\Sites\\intranet','118.4 MB, copied with their permissions'),it('iis:files:2','Website files: '+drv+'\\Sites\\shop','36.6 MB, copied with their permissions')]),['HTTPS bindings use '+ip+'.']),
 cmp('dns','DNS server','Missing zones, conditional forwarders and forwarders.','normal',[it('dns:forwarders','Forwarders','192.0.2.53, 198.51.100.53, then root hints'),it('dns:zone:partner.example.com','partner.example.com','Conditional forwarder to 198.51.100.10')]),
 cmp('dhcp','DHCP Server','Scopes, options, reservations, exclusions, policies and leases.','high',[it('dhcp','DHCP configuration and leases','DHCP-Configuration-and-Leases.xml'),it('dhcp:authorize','Authorize this server in Active Directory','The old server was authorized as fs-old-07.example.com')]),
 cmp('firewall','Windows Firewall','Firewall rules, IPsec rules and profile settings.','high',[it('firewall','Windows Firewall policy','Windows-Firewall-Policy.wfw')]),
 cmp('registry','Registry settings','Exported registry branches such as TLS (SCHANNEL), Remote Desktop, SMB and role settings.','high',[it('registry:SCHANNEL.reg','SCHANNEL.reg','HKLM\\SYSTEM\\CurrentControlSet\\Control\\SecurityProviders\\SCHANNEL',{defaultSelected:false})]),
 cmp('tasks','Scheduled tasks','Custom scheduled tasks (Microsoft tasks are not included).','normal',[it('tasks:nightly','Nightly export','Runs as FS-OLD-07\\svcweb',{needsSecret:'account:svcweb',secretLabel:'Password for FS-OLD-07\\svcweb',secretOptional:false})]),
 cmp('printers','Printers and print drivers','Print queues, printer drivers, ports and print processors (PrintBRM).','normal',[it('printers','4 print queues and their ports','')]),
 {id:'nps',title:'Network Policy Server (NPS)',description:'RADIUS clients, policies and server settings.',impact:'high',available:false,blockedReason:'The full NPS export was not selected when the package was collected.',warnings:[],items:[it('nps','Full NPS configuration','',{available:false,blockedReason:'The full NPS export was not selected when the package was collected.'})]}]};}
var rs=null;
on(/^\/api\/restore\/(browse|scan|start|cancel)$/,function(q){
 var a=q.match[1],r=S.restore;
 if(a==='browse'){return ok({selected:true,path:'D:\\Restore\\FS-OLD-07_2026-11-21_0914'});}
 if(a==='scan'){r.status='scanning';r.message='Checking the package against its manifest.';r.packagePath=q.data.packagePath;if(q.data.packagePath!==r.lastPath){r.unlocked=false;r.wrong=false;r.lastPath=q.data.packagePath;}var keep=r.scan;if(!keep){r.scan=null;}var d=q.data;X.later(keep?500:1800,function(){r.status='ready';r.message='The package is verified. Choose what to restore.';r.scan=r.live&&S.serverMove.selection?liveScan(S.serverMove.selection,String(S.serverMove.old).split('.')[0].toUpperCase(),r.target,d.packagePath):restoreScan(d.packagePath,d,false);});return ok();}
 if(a==='start'){var sc=r.scan,items=[];(q.data.selections||q.data.components||[]).forEach(function(sel){var c=(sc.components||[]).filter(function(x){return x.id===sel.id;})[0];if(!c){return;}(sel.items||[]).forEach(function(id){var it=c.items.filter(function(x){return x.id===id;})[0];if(it){items.push({component:c.id,id:id,title:c.title+': '+it.title,status:'waiting',message:''});}});});
  if(!items.length){return bad('Choose at least one item to restore.');}
  Object.assign(r,{status:'running',message:'Restoring '+items.length+' item(s). Each item\'s current configuration is saved first.',items:items,logs:[],startedAtUnixMs:now(),endedAtUnixMs:0,cancelRequested:false,rollbackPath:'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\Restore-Rollback\\'+stamp().replace(/[: ]/g,'-')});
  rs={i:0,phase:0};r.logs.push({text:stamp()+' [INFO] Re-checked every file of the package against SHA256-Manifest.csv.'});return J(202,{ok:true});}
 if(a==='cancel'){r.cancelRequested=true;return J(202,{ok:true});}
});
tickers.push(function(){
 var r=S.restore;if(!rs||r.status!=='running'){return;}
 var it=r.items[rs.i];
 if(!it){r.status=r.cancelRequested?'canceled':'success';r.message=r.cancelRequested?'Stopped between items. Items already restored stay restored.':'Restore complete. Every item was saved to the rollback folder before it changed.';r.endedAtUnixMs=now();r.logs.push({text:stamp()+' [OK] Restore finished.'});rs=null;return;}
 if(r.cancelRequested&&it.status==='waiting'){r.items.slice(rs.i).forEach(function(x){x.status='skipped';x.message='Stopped before this item.';});rs.i=r.items.length;return;}
 if(rs.phase===0){it.status='running';it.message='Saving the current configuration.';r.logs.push({text:stamp()+' [INFO] '+it.title+': saved the current configuration to the rollback folder.'});rs.phase=1;return;}
 it.status='success';it.message='Restored and checked.';r.logs.push({text:stamp()+' [OK] '+it.title+': restored.'});rs.i++;rs.phase=0;
});

/* ---------- move a server live (Restore tab) ---------- */
S.serverMove={status:'idle',logs:[]};
// What the old server has: listed by Look at the old server, picked before
// anything is read or copied. Only the picks are copied.
function liveDiscovery(old){var up=String(old).split('.')[0].toUpperCase();return {computer:up,osCaption:'Microsoft Windows Server 2016 Standard',
 features:[{name:'Web-Server',displayName:'Web Server (IIS)'},{name:'Web-Asp-Net45',displayName:'ASP.NET 4.6'},{name:'Web-Windows-Auth',displayName:'Windows Authentication'},{name:'FS-DFS-Namespace',displayName:'DFS Namespaces'},{name:'Print-Server',displayName:'Print Server'}],
 users:[{name:'svcweb',fullName:'Web service account',disabled:false},{name:'kiosk',fullName:'',disabled:true}],groups:[{name:'WebEditors',builtIn:false,members:3},{name:'Administrators',builtIn:true,members:2}],
 shares:[{name:'Finance',path:'E:\\Data\\Finance'},{name:'Projects',path:'E:\\Data\\Projects'}],
 iis:{installed:true,sites:[{name:'Intranet',bindings:['http *:80:intranet.example.com']},{name:'Shop',bindings:['https 10.0.0.5:443:shop.example.com']}],appPools:3,roots:[{path:'E:\\Sites\\intranet',sizeBytes:124151398,reason:''},{path:'E:\\Sites\\shop',sizeBytes:38377882,reason:''},{path:'C:\\Windows\\web',sizeBytes:0,reason:'The folder is inside C:\\Windows, so it is never copied.'}]},
 certificates:[{thumbprint:'3F2A9C41D0E7B5',subject:'CN=shop.example.com',friendlyName:'Shop TLS',notAfter:'2027-06-30',exportable:true,usedBy:['IIS site Shop']},{thumbprint:'91BC7E0042AA13',subject:'CN=legacy.example.com',friendlyName:'',notAfter:'2027-01-31',exportable:false,usedBy:[]}],
 dns:{installed:true,forwarders:['192.0.2.53','198.51.100.53'],zones:[{name:'partner.example.com',type:'Forwarder'}]},dhcp:{installed:true,authorized:true},warnings:[]};}
// The restore check of a live copy lists only what was picked.
function liveScan(sel,short,target,pkg){var full=restoreScan(pkg,null,false),want={};
 (sel.features||[]).forEach(function(n){want['features:'+n]=1;});(sel.users||[]).forEach(function(n){want['accounts:user:'+n]=1;});(sel.groups||[]).forEach(function(n){want['accounts:group:'+n]=1;});
 (sel.shares||[]).forEach(function(n){want['shares:'+n]=1;});if((sel.certificates||[]).length){want['certificates:shop']=1;}if(sel.iis){want.iis=1;}
 (sel.webRoots||[]).forEach(function(p){if(/intranet/i.test(p)){want['iis:files:1']=1;}if(/shop/i.test(p)){want['iis:files:2']=1;}});
 if(sel.dnsForwarders){want['dns:forwarders']=1;}(sel.dnsZones||[]).forEach(function(n){want['dns:zone:'+n]=1;});if(sel.dhcp){want['dhcp:authorize']=1;}
 var names={'features:Web-Asp-Net45':'ASP.NET 4.6','features:Web-Windows-Auth':'Windows Authentication','accounts:user:kiosk':'kiosk'};
 full.components=full.components.filter(function(c){return ['features','accounts','shares','certificates','iis','dns','dhcp'].indexOf(c.id)>=0;}).map(function(c){
  var items=c.items.filter(function(i){return want[i.id];});
  Object.keys(want).forEach(function(k){if(names[k]&&k.indexOf(c.id==='accounts'?'accounts:':c.id+':')===0&&!items.some(function(i){return i.id===k;})){items.push({id:k,title:names[k],detail:c.id==='accounts'?'Local user, disabled on the old server':'Installed on the old server, not here',available:true,blockedReason:'',defaultSelected:true});}});
  return Object.assign({},c,{items:items});}).filter(function(c){return c.items.length;});
 full.sourceComputer=short;full.currentComputer=String(target).split('.')[0].toUpperCase();full.mappings=full.mappings.filter(function(x){return x.kind==='ip'||(sel.webRoots||[]).length||(sel.shares||[]).length;});return full;}
on(/^\/api\/servermove\/(discover|read|sites|forget)$/,function(q){
 var a=q.match[1],m=S.serverMove,d=q.data||{};
 if(a==='discover'){
  if(!d.old){return bad('Type the old server\'s name.');}
  var same=m.old&&String(m.old).toLowerCase()===String(d.old).toLowerCase();
  if(!same){S.serverMove=m={status:'idle',logs:[]};}
  Object.assign(m,{status:'discovering',step:'discover',message:'Looking at '+d.old+'.',old:d.old,oldUser:d.oldUser||m.oldUser||''});m.logs=(m.logs||[]).concat([{index:(m.logs||[]).length+1,text:stamp()+' [INFO] Looking at what '+d.old+' has. Nothing is copied or changed.'}]);
  X.later(1800,function(){m.discovery=liveDiscovery(d.old);m.discoveredAt=stamp();m.status=m.read?'ready':'picking';m.step=m.read?'check':'pick';m.message='Pick what to move from '+d.old+'.';
   m.logs.push({index:m.logs.length+1,text:stamp()+' [INFO] Found 5 role(s) and feature(s), 2 local user(s), 2 share(s), 2 IIS site(s), 2 certificate(s) and 3 website folder(s).'});});
  return J(202,{ok:true});
 }
 if(a==='read'){
  if(!d.old){return bad('Type the old server\'s name.');}
  if(!m.discovery||String(m.old).toLowerCase()!==String(d.old).toLowerCase()){return J(409,{ok:false,error:'Look at '+d.old+' first, then pick what to move.'});}
  var sel=d.selection||{},count=0;['features','webRoots','certificates','users','groups','shares','dnsZones'].forEach(function(k){count+=(sel[k]||[]).length;});['iis','dnsForwarders','dhcp'].forEach(function(k){if(sel[k]){count++;}});
  if(!count){return bad('Pick at least one thing to move.');}
  if((sel.webRoots||[]).length&&!sel.iis){return bad('Website files go with IIS sites and app pools: pick IIS too, or untick the website folders.');}
  var target=d.newIsHere?X.COMPUTER:(d['new']||'');if(!target){return bad('Type the new server\'s name.');}
  var short=String(d.old).split('.')[0].toUpperCase(),pkg=(d.newIsHere?'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\Server-Move\\':'C:\\ProgramData\\Server Inventory and Migration Manager\\Server-Move\\')+short+'_TO_'+String(target).split('.')[0].toUpperCase()+'\\Package\\'+short+'_ServerInventory_20261128_101500';
  var bytes=0;(sel.webRoots||[]).forEach(function(p){(m.discovery.iis.roots||[]).forEach(function(r){if(r.path===p){bytes+=r.sizeBytes;}});});
  Object.assign(m,{status:'reading',step:'read',message:'Reading '+d.old+'.','new':target,newIsHere:!!d.newIsHere,oldUser:d.oldUser||'',newUser:d.newUser||'',includeFiles:(sel.webRoots||[]).length>0,selection:sel,limitGB:d.limitGB||10,read:null,sites:[],stoppedSites:m.stoppedSites||[]});
  m.logs=[{index:1,text:stamp()+' [INFO] Connecting to '+d.old+' through PowerShell remoting.'},{index:2,text:stamp()+' [GUI] Reading '+d.old+': only the '+count+' item(s) picked.'}];
  X.later(1500,function(){m.status='copying';m.message='Copying the package to '+target+'.';if(sel.iis){m.logs.push({index:3,text:stamp()+' [INFO] Saving the IIS configuration.'});}else{m.logs.push({index:3,text:stamp()+' [INFO] IIS was not picked, so its configuration is not read.'});}(sel.webRoots||[]).forEach(function(p,i){m.logs.push({index:4+i,text:stamp()+' [INFO] Copying website files from '+p});});});
  X.later(3200,function(){m.status='ready';m.step='check';m.message='Copied. Checking the package on '+target+'.';m.packagePath=pkg;m.readAt='2026-11-28 10:15:00';
   var sites=sel.iis?['Intranet','Shop']:[];
   m.read={features:(sel.features||[]).length,localUsers:(sel.users||[]).length,localGroups:(sel.groups||[]).length,shares:(sel.shares||[]).length,iisSites:sites.length,siteNames:sites,certificatesInBundle:(sel.certificates||[]).length,certificatesLeftOut:0,iisPasswords:sel.iis?2:0,webContentFolders:(sel.webRoots||[]).length,warnings:[],sizeBytes:bytes+2097152};m.sites=sites.slice();
   m.logs.push({index:m.logs.length+1,text:stamp()+' [INFO] The package is on '+target+'. Checking what can be restored there.'});
   var r=S.restore;r.live=true;r.target=target;r.status='scanning';r.packagePath=pkg;r.scan=null;r.unlocked=true;
   X.later(1500,function(){r.status='ready';r.message='Choose what to restore.';r.scan=liveScan(sel,short,target,pkg);});});
  return J(202,{ok:true});
 }
 if(a==='sites'){if(d.action==='stop'){m.stoppedSites=(m.sites||[]).slice();m.message='Stopped '+m.stoppedSites.length+' site(s) on '+m.old+'.';}else{m.message='Started '+(m.stoppedSites||[]).length+' site(s) on '+m.old+' again.';m.stoppedSites=[];}return J(202,{ok:true});}
 if(a==='forget'){if((m.stoppedSites||[]).length){return J(409,{ok:false,error:'Sites this move stopped on '+m.old+' are still stopped. Start them again first.'});}S.serverMove={status:'idle',logs:[]};var r2=S.restore;if(r2.live){r2.live=false;r2.target='';r2.status='idle';r2.scan=null;r2.packagePath='';}return ok();}
});

/* ---------- move file shares ---------- */
function migrateIdle(){return {running:false,action:'',status:'idle',message:'',source:'',discovery:null,plan:[],space:[],prechecked:false,canCopy:false,canCutover:false,dfs:null,alias:null,sourceReadOnly:false,aliasAdded:'',logs:[],workPath:'',cancelRequested:false,startedAtUnixMs:0,endedAtUnixMs:0,account:'',accessDenied:false,target:'',targetName:'',targetAccount:'',autoSyncMinutes:0,nextAutoSyncUnixMs:0,autoSyncWaiting:'',throttle:{limitMbps:0},throttleNowMbps:0};}
S.migrate=migrateIdle();
function discovery(src){var up=src.split('.')[0].toUpperCase();return {source:up,sourceFqdn:up.toLowerCase()+'.example.com',currentComputer:X.COMPUTER,sameServer:false,isAdministrator:true,
 shares:[
  {name:'Finance',path:'E:\\Data\\Finance',description:'Finance team',system:false,remotePath:'\\\\'+up+'\\E$\\Data\\Finance',access:[{account:'EXAMPLE\\Finance',type:'Allow',right:'Change'},{account:'EXAMPLE\\Domain Admins',type:'Allow',right:'Full'}],warnings:[],bytes:GB(182),files:41210},
  {name:'Projects',path:'E:\\Data\\Projects',description:'Project files',system:false,remotePath:'\\\\'+up+'\\E$\\Data\\Projects',access:[{account:'EXAMPLE\\Staff',type:'Allow',right:'Change'}],warnings:[],bytes:GB(415),files:120332},
  {name:'Scans',path:'E:\\Data\\Scans',description:'Scanner drop folder',system:false,remotePath:'\\\\'+up+'\\E$\\Data\\Scans',access:[{account:up+'\\Scanner',type:'Allow',right:'Change'}],warnings:['Permissions name local accounts of the old server, which do not exist here: '+up+'\\Scanner.'],bytes:GB(12),files:3821},
  {name:'Users$',path:'F:\\Users',description:'Home folders',system:false,remotePath:'\\\\'+up+'\\F$\\Users',access:[{account:'EXAMPLE\\Domain Users',type:'Allow',right:'Change'}],warnings:[],bytes:GB(640),files:388120},
  {name:'NETLOGON',path:'C:\\Windows\\SYSVOL\\sysvol\\example.com\\SCRIPTS',description:'Logon server share',system:true,remotePath:'',access:[],warnings:['System share. It is normally re-created by its role.']}],
 localShares:['ADMIN$','C$','IPC$'],volumes:[{drive:'C:',freeBytes:GB(402),sizeBytes:GB(479)},{drive:'E:',freeBytes:GB(3100),sizeBytes:GB(4000)},{drive:'F:',freeBytes:GB(1500),sizeBytes:GB(2000)}],warnings:[]};}
var mg=null;
function mlog(t){S.migrate.logs.push({text:stamp()+' '+t});}
on(/^\/api\/migrate\/([a-z-]+)$/,function(q){
 var a=q.match[1],m=S.migrate,d=q.data||{};
 if(m.running&&['cancel','throttle','autosync'].indexOf(a)<0){return bad('A step is running. Wait for it or stop it.');}
 if(a==='discover'){var src=String(d.source||'FS-OLD-07').trim()||'FS-OLD-07';Object.assign(m,{running:true,action:'discover',status:'discovering',message:'Connecting to '+src+'.',source:src.split('.')[0].toUpperCase(),account:d.user||'',target:d.target||'',targetName:d.target?String(d.target).split('.')[0].toUpperCase():'',targetAccount:d.targetUser||'',startedAtUnixMs:now(),logs:[],workPath:'C:\\Users\\admin\\AppData\\Local\\Server Inventory Configuration Manager\\Migrations\\'+src.split('.')[0].toUpperCase()});
  mlog('[INFO] Reading shares, permissions and volumes of '+src+' (read only).');mg={kind:'discover',t:0};return J(202,{ok:true});}
 if(a==='plan'){m.plan=(d.shares||[]).map(function(s){return {name:s.name,destName:s.destName||s.name,destPath:s.destPath,status:'planned',message:'',percent:0,processed:0,expected:0,precheck:null,previouslySynced:false,lastSyncUnixMs:0,createdShare:false,allowOverwrite:!!s.allowOverwrite,verified:false};});
  if(!m.plan.length){return bad('Select at least one share to move.');}m.prechecked=false;m.canCopy=false;m.canCutover=false;m.status='planned';m.message='Plan saved. Run the check next.';return ok();}
 if(a==='precheck'){Object.assign(m,{running:true,action:'precheck',status:'checking',message:'Checking each share, the destination folders and free space.',startedAtUnixMs:now()});m.plan.forEach(function(s){s.status='checking';});mg={kind:'precheck',t:0};return J(202,{ok:true});}
 if(a==='sync'){if(!m.canCopy){return bad('Run the check, and fix any problem it finds, before copying.');}Object.assign(m,{running:true,action:'sync',status:'copying',message:'Copying. Users can keep working on the old server; run Copy again later to bring over what changed.',startedAtUnixMs:now()});m.plan.forEach(function(s){s.status='copying';s.percent=0;s.processed=0;s.expected=s._bytes;});mg={kind:'sync',t:0,i:0};mlog('[INFO] Robocopy /MIR /COPY:DATSO /DCOPY:DAT /B /R:1 /W:1 /MT:16 for each share.');return J(202,{ok:true});}
 if(a==='cutover'){Object.assign(m,{running:true,action:'cutover',status:'cuttingover',message:'Cutting over: last copy, then the shares are created here with their permissions.',startedAtUnixMs:now()});mg={kind:'cutover',t:0,i:0};return J(202,{ok:true});}
 if(a==='source-readonly'){Object.assign(m,{running:true,action:'readonly',status:'readonly-running',message:'Making the old shares read-only.'});mg={kind:'readonly',t:0};return J(202,{ok:true});}
 if(a==='source-restore'){Object.assign(m,{running:true,action:'restoresource',status:'restoring',message:'Putting the old permissions back.'});mg={kind:'restoresource',t:0};return J(202,{ok:true});}
 if(a==='dfs'){m.dfs={available:true,message:'1 DFS namespace folder points at the old server.',targets:[{namespacePath:'\\\\example.com\\Files\\Finance',target:'\\\\'+m.source+'\\Finance',suggested:'\\\\'+(m.targetName||X.COMPUTER)+'\\Finance'}]};return ok();}
 if(a==='alias-check'){m.alias={possible:false,reasons:[m.source+' still answers on the network. Add the old name only after the old server is turned off.'],oldName:m.source,oldFqdn:m.source.toLowerCase()+'.example.com',thisFqdn:'hv01.example.com',added:'',restartRequired:false};return ok();}
 if(a==='alias'){return bad(m.source+' still answers on the network.');}
 if(a==='cancel'){m.cancelRequested=true;return J(202,{ok:true});}
 if(a==='reset'){S.migrate=migrateIdle();mg=null;return ok();}
 if(a==='autosync'){m.autoSyncMinutes=d.minutes||0;m.nextAutoSyncUnixMs=d.minutes?now()+d.minutes*60000:0;return ok();}
 if(a==='throttle'){m.throttle=d.throttle||{limitMbps:d.limitMbps||0};return ok();}
 if(a==='browse'){return ok({selected:true,path:d.parent?'F:\\Shares':'F:\\Shares\\'+(d.share||'Share')});}
 return ok();
});
tickers.push(function(){
 var m=S.migrate;if(!mg||!m.running){return;}mg.t++;
 function finish(status,msg){m.running=false;m.action='';m.status=status;m.message=msg;m.endedAtUnixMs=now();m.cancelRequested=false;mg=null;}
 if(m.cancelRequested){m.plan.forEach(function(s){if(/copying|checking|sharing/.test(s.status)){s.status='canceled';}});mlog('[WARN] Stopped by the operator.');finish('canceled','Stopped. Run it again to continue where it left off.');return;}
 if(mg.kind==='discover'){if(mg.t<3){return;}var disc=discovery(m.source);m.discovery=disc;disc.shares.forEach(function(s){s._b=s.bytes;});mlog('[INFO] Found '+disc.shares.length+' shares ('+(disc.shares.length-1)+' to move).');finish('discovered','Found '+disc.shares.length+' shares on '+m.source+'.');return;}
 if(mg.kind==='precheck'){if(mg.t<3){return;}var by={};(m.discovery.shares||[]).forEach(function(s){by[s.name]=s;});var need={};
  m.plan.forEach(function(s){var src=by[s.name]||{};s._bytes=src.bytes||GB(50);s.status='ready';s.message='Ready to copy.';s.precheck={ok:true,problems:[],warnings:(src.warnings||[]),files:src.files||1000,bytes:s._bytes};var dr=(s.destPath||'F:').slice(0,2).toUpperCase();need[dr]=(need[dr]||0)+s._bytes;});
  m.space=Object.keys(need).map(function(dr){var free=dr==='E:'?GB(3100):dr==='C:'?GB(402):GB(1500);return {drive:dr,neededBytes:need[dr],freeBytes:free,ok:free>need[dr]};});
  m.prechecked=true;m.canCopy=m.space.every(function(x){return x.ok;});mlog('[INFO] Check finished: '+m.plan.length+' share(s) ready.');finish('checked',m.canCopy?'Everything is ready to copy.':'Fix the problems shown before copying.');return;}
 if(mg.kind==='sync'||mg.kind==='cutover'){
  var s=m.plan[mg.i];
  if(!s){
   if(mg.kind==='sync'){m.canCutover=true;m.plan.forEach(function(x){x.previouslySynced=true;x.lastSyncUnixMs=now();});m.nextAutoSyncUnixMs=m.autoSyncMinutes?now()+m.autoSyncMinutes*60000:0;finish('copied','Copy finished. Run Copy again any time to bring over changes, then cut over.');}
   else{finish('cutover','Cutover complete. The shares are live on '+(m.targetName||X.COMPUTER)+' and match the old ones.');}
   return;}
  if(mg.kind==='cutover'){
   if(s.status!=='sharing'&&s.status!=='verifying'){s.status='copying';s.percent=100;s.message='Final copy of changes.';mlog('[INFO] '+s.name+': final copy, 12 changed files.');s.status='sharing';return;}
   if(s.status==='sharing'){s.createdShare=true;s.status='verifying';s.message='Share created with its permissions; comparing files.';mlog('[INFO] '+s.name+': created \\\\'+(m.targetName||X.COMPUTER)+'\\'+s.destName+' with the old share permissions.');return;}
   s.verified=true;s.status='done';s.message='Live here. Files and permissions match.';mlog('[OK] '+s.name+': verified.');mg.i++;return;}
  var step=Math.max(GB(18),s._bytes/6);s.processed=Math.min(s._bytes,(s.processed||0)+step);s.expected=s._bytes;s.percent=Math.floor(100*s.processed/s._bytes);s.message='Copying with Robocopy.';
  if(s.processed>=s._bytes){s.status='succeeded';s.message='Copied. Run Copy again to bring over changes.';mlog('[OK] '+s.name+': copied '+Math.round(s._bytes/1073741824)+' GB.');mg.i++;}
  return;}
 if(mg.kind==='readonly'){if(mg.t<2){return;}m.sourceReadOnly=true;m.plan.forEach(function(x){x.status='readonly';});finish('readonly','The old shares are read-only. Their previous permissions are saved and can be put back.');return;}
 if(mg.kind==='restoresource'){if(mg.t<2){return;}m.sourceReadOnly=false;m.plan.forEach(function(x){x.status='restored';});finish('restoredsource','The old shares\' permissions are back.');}
});

/* ---------- disk converter ---------- */
S.convert={running:false,status:'idle',message:'',source:'',target:'',format:'',info:null,progress:{pass:0,chunks:0,done:0,bytesRead:0,bytesWritten:0,changed:0,zero:0},result:null,cancelRequested:false,serial:0,startedAtUnixMs:0,endedAtUnixMs:0,
 formats:[{id:'vhdx',name:'VHDX (dynamic)',extension:'.vhdx',use:'Hyper-V, Scale HyperCore, Nutanix AHV',limit:70368744177664},{id:'vhdx-fixed',name:'VHDX (fixed)',extension:'.vhdx',use:'Hyper-V disks that should never grow, such as busy databases',limit:70368744177664},{id:'qcow2',name:'qcow2',extension:'.qcow2',use:'Proxmox VE, Nutanix AHV, Scale HyperCore, KVM',limit:4611686018427387904},{id:'vmdk',name:'VMDK (monolithic sparse)',extension:'.vmdk',use:'VMware Workstation, vmkfstools -i on ESXi, Nutanix AHV',limit:2190433320960},{id:'vmdk-flat',name:'VMDK (ESXi flat)',extension:'.vmdk',use:'ESXi datastores (descriptor plus -flat.vmdk)',limit:4611686018427387904},{id:'vhd',name:'VHD (dynamic)',extension:'.vhd',use:'Older Hyper-V, Scale HyperCore, Azure (fixed)',limit:2190433320960},{id:'vhd-fixed',name:'VHD (fixed)',extension:'.vhd',use:'Azure, older Hyper-V',limit:2190433320960},{id:'vdi',name:'VDI (dynamic)',extension:'.vdi',use:'Oracle VirtualBox',limit:1125899905794048},{id:'vdi-fixed',name:'VDI (fixed)',extension:'.vdi',use:'Oracle VirtualBox, pre-allocated',limit:1125899905794048},{id:'raw',name:'Raw image',extension:'.img',use:'Any hypervisor, dd, physical disks',limit:4611686018427387904}],
 repairTargets:[{id:'hyperv',label:'Hyper-V',driver:'hyperv',virtio:false},{id:'scale',label:'Scale Computing HyperCore',driver:'kvm',virtio:true},{id:'nutanix',label:'Nutanix AHV',driver:'kvm',virtio:true},{id:'proxmox',label:'Proxmox VE (KVM)',driver:'kvm',virtio:true},{id:'vsphere',label:'VMware ESXi',driver:'vmware',virtio:false},{id:'physical',label:'Physical server',driver:'physical',virtio:false}],task:'convert',repairTarget:'',repair:null,log:[],
 send:{platforms:[{id:'vsphere',name:'VMware ESXi or vCenter',detail:'Imported as a new VM through vSphere (stream-optimized VMDK).'},{id:'hyperv',name:'Hyper-V on this computer',detail:'A VHDX in the folder you choose, attached to a new VM.'},{id:'proxmox',name:'Proxmox VE',detail:'Uploaded to a storage with the Import content type, then imported into a new VM.'},{id:'nutanix',name:'Nutanix AHV',detail:'Uploaded as a disk image in Prism Central, then cloned into a new VM.'},{id:'scale',name:'Scale HyperCore',detail:'Uploaded as a virtual disk (HyperCore 9.2 or later), then attached to a new VM.'}],platform:'',server:'',user:'',connected:false,inventory:null}};
var cv=null;
function cinfo(path){var phys=/^\\\\\.\\PhysicalDrive(\d+)$/.exec(path);
 if(phys){return {info:{path:path,format:'raw',formatName:'Disk '+phys[1]+' of this computer',variant:X.COMPUTER,virtualSize:GB(480),fileSize:GB(480),dataBytes:GB(77),notes:['C: (NTFS, 479 GB): read from a new shadow copy.']},boot:{partitionStyle:'GPT',firmware:'uefi',systemPartition:true,partitions:4,note:''}};}
 var fmt=/\.vhdx$/i.test(path)?['vhdx','VHDX','dynamic']:/\.vhd$/i.test(path)?['vhd','VHD','dynamic']:/\.qcow2$/i.test(path)?['qcow2','qcow2','v3']:/\.(img|raw)$/i.test(path)?['raw','Raw','']:['vmdk','VMDK','monolithicSparse'];
 return {info:{path:path,format:fmt[0],formatName:fmt[1],variant:fmt[2],virtualSize:GB(120),fileSize:GB(41),dataBytes:GB(38),chain:[path],notes:[]},boot:{partitionStyle:'GPT',firmware:'uefi',systemPartition:true,partitions:3,note:''}};}
on(/^\/api\/convert\/([a-z]+)$/,function(q){
 var a=q.match[1],c=S.convert,d=q.data||{};
 if(a==='browse'){if(d.kind==='drivers'){return ok({selected:true,path:'D:\\Drivers\\virtio-win-0.1.262'});}if(d.kind==='fixup'){return ok({selected:true,path:'E:\\Converted\\PRINT01.vhdx'});}return ok(d.kind==='folder'?{selected:true,path:'E:\\Converted'}:{selected:true,path:'D:\\Exports\\PRINT01\\PRINT01.vmdk'});}
 if(a==='localdisks'){return ok({computer:X.COMPUTER,disks:[{number:0,size:GB(480),system:true,volumes:[{name:'\\\\?\\Volume{1}\\',mounts:['C:\\'],fileSystem:'NTFS',length:GB(479)}]},{number:1,size:GB(8192),system:false,volumes:[{name:'\\\\?\\Volume{2}\\',mounts:['C:\\ClusterStorage\\Volume1\\'],fileSystem:'CSVFS',length:GB(8192)}]}]});}
 if(a==='inspect'){var ci=cinfo(d.path||'');var base=(d.path||'disk').split('\\').pop().replace(/\.[^.]+$/,'');var ext={vhdx:'.vhdx',qcow2:'.qcow2',raw:'.img',vhd:'.vhd','vhd-fixed':'.vhd','vhdx-fixed':'.vhdx',vdi:'.vdi','vdi-fixed':'.vdi',vmdk:'.vmdk','vmdk-flat':'.vmdk'}[d.format]||'.vhdx';
  return ok({info:ci.info,boot:ci.boot,suggested:'E:\\Converted\\'+(/PhysicalDrive/.test(d.path)?X.COMPUTER+'-PhysicalDrive0':base)+ext});}
 if(a==='start'){if(c.running){return bad('A conversion is running.');}var ci2=cinfo(d.source||'');var chunks=Math.ceil(ci2.info.virtualSize/4194304);
  Object.assign(c,{running:true,status:'running',task:'convert',source:d.source,target:d.target,format:d.format,message:'Converting '+String(d.source).split('\\').pop()+'.',startedAtUnixMs:now(),endedAtUnixMs:0,result:null,cancelRequested:false,info:ci2.info,progress:{pass:1,chunks:chunks,done:0,bytesRead:0,bytesWritten:0,changed:0,zero:0},serial:c.serial+1});
  cv={kind:'convert',data:ci2.info.dataBytes};return ok();}
 if(a==='cancel'){c.cancelRequested=true;return ok();}
 if(a==='connect'){c.send=Object.assign({},c.send,{platform:d.platform,server:d.server,user:d.user,node:d.node||'pve1',connected:true,certificate:null,version:{proxmox:'Proxmox VE 8.3',nutanix:'Prism Central pc.2024.2',scale:'HyperCore 9.4.27',vsphere:'VMware vCenter Server 8.0.2'}[d.platform]||'',inventory:{platform:d.platform,version:'',nodes:[{id:'pve1',name:'pve1'},{id:'pve2',name:'pve2'}],networks:[{id:'vmbr0',name:'vmbr0'},{id:'vmbr1',name:'vmbr1'}],storages:[{id:'local-lvm',name:'local-lvm',detail:'lvmthin, 1.2 TB free'},{id:'ceph-vm',name:'ceph-vm',detail:'rbd, 9.0 TB free'}]}});return ok({send:c.send});}
 if(a==='forget'){c.send=Object.assign({},c.send,{platform:'',server:'',user:'',connected:false,inventory:null});return ok();}
 if(a==='send'){if(c.running){return bad('A conversion is running.');}Object.assign(c,{running:true,status:'running',task:'send',message:'Sending '+String(d.source||'the disk').split('\\').pop()+' to '+(c.send.server||'the host')+' as '+((d.spec&&d.spec.name)||'a new VM')+'.',serial:c.serial+1,startedAtUnixMs:now(),endedAtUnixMs:0,result:null});c.send=Object.assign({},c.send,{stage:'Uploading',done:0,total:100});cv={kind:'send',name:(d.spec&&d.spec.name)||'the VM'};return ok();}
 if(a==='repair'){Object.assign(c,{running:true,status:'running',task:'repair',repairTarget:d.target,message:(d.mode==='check'?'Checking ':'Fixing up ')+String(d.path).split('\\').pop()+'.',serial:c.serial+1,log:['Opening '+d.path+(d.mode==='check'?' read only.':' for changes.')],repair:null});cv={kind:'repair',mode:d.mode||'apply',path:d.path,t:0};return ok();}
 return ok();
});
tickers.push(function(){
 var c=S.convert;if(!cv||!c.running){return;}
 function end(status,msg){c.running=false;c.status=status;c.message=msg;c.endedAtUnixMs=now();c.cancelRequested=false;c.serial++;cv=null;}
 if(c.cancelRequested){end('canceled','Stopped. Run it again to continue where it stopped.');return;}
 if(cv.kind==='convert'){var p=c.progress,per=Math.ceil(p.chunks/14);p.done=Math.min(p.chunks,p.done+per);p.bytesRead=Math.round(cv.data*p.done/p.chunks);p.bytesWritten=p.bytesRead;p.changed=p.done;p.zero=Math.round(p.done*0.62);
  if(p.done>=p.chunks){c.result={target:c.target,format:c.format,bytesRead:p.bytesRead,bytesWritten:p.bytesWritten,chunks:p.chunks,changed:p.changed,zero:p.zero,verified:true,seconds:Math.round((now()-c.startedAtUnixMs)/1000)};end('success','Converted and verified. Every 4 MB chunk matches its SHA-256.');}return;}
 if(cv.kind==='send'){var s=c.send;s.done=Math.min(100,(s.done||0)+9);s.stage=s.done<70?'Uploading':s.done<90?'Importing':'Creating the VM';if(s.done>=100){end('success',cv.name+' was created on '+(s.server||'the host')+'. It was not started.');}return;}
 if(cv.kind==='repair'){cv.t++;var lines=['Copied the SYSTEM hive and recorded every value it changes.','Set storport, vmbus, storvsc and netvsc to start at boot.','Added 0 driver packages with DISM.','Set the VMware Tools services to disabled (Start 4).','Detached the image and unloaded the hives.'];
  if(cv.mode==='check'){lines=['Read a copy of the SYSTEM hive.','Hyper-V storage and network drivers are present and will start at boot.','VMware Tools services are set to start automatically.'];}
  if(cv.t<=lines.length){c.log.push(lines[cv.t-1]);return;}
  c.repair={mode:cv.mode,ok:true,changes:cv.mode==='check'?0:6};end('success',cv.mode==='check'?'Check finished. Nothing was changed.':'Fixed up for '+(c.repairTarget||'the new platform')+'. Undo puts every value back.');}
});
/* ---------- Discovery > Other servers (read other Windows servers) ---------- */
var RD={view:{servers:[
 {name:'fs01.contoso.example.com',source:'ad',addedAt:'2026-12-01T09:00:00Z',state:'done',percent:100,warnings:2,errors:0,sections:49,readAt:'2026-12-01T09:12:00Z',checkedAt:'2026-12-01T09:01:00Z',package:'D:\\Reports\\FS01_ServerInventory_20261201_0900',
  facts:{connected:true,computer:'FS01',domain:'contoso.example.com',admin:true,is64:true,psVersion:'5.1',os:'Microsoft Windows Server 2022 Standard',freeBytes:85899345920,account:'CONTOSO\\admin'},
  checks:[{id:'winrm',state:'ok',title:'PowerShell remoting',say:'FS01 answers on WinRM.'},{id:'admin',state:'ok',title:'Administrator rights',say:'CONTOSO\\admin is an administrator there.'},{id:'ps',state:'ok',title:'Windows PowerShell',say:'5.1, 64-bit.'},{id:'space',state:'ok',title:'Free space',say:'80 GB free on C:.'}],log:['Connected to FS01.','Read 49 sections.','Copied the package (12 MB).']},
 {name:'legacy-app.contoso.example.com',source:'typed',addedAt:'2026-12-01T09:00:00Z',state:'problem',percent:0,warnings:0,errors:0,sections:0,checkedAt:'2026-12-01T09:02:00Z',message:'legacy-app.contoso.example.com cannot be read yet: fix the checks below.',
  checks:[{id:'winrm',state:'fail',title:'PowerShell remoting',say:'legacy-app.contoso.example.com did not answer on WinRM.',do:'Turn on PowerShell remoting on the server, then check again.',command:'Enable-PSRemoting -Force',details:'WinRM cannot complete the operation. Verify that the specified computer name is valid.'}]}
],atOnce:2,account:'',serial:1},directory:{domain:'contoso.example.com',computers:[{name:'FS01',dns:'fs01.contoso.example.com',os:'Windows Server 2022 Standard',lastLogon:'2026-12-01T08:00:00Z'},{name:'APP02',dns:'app02.contoso.example.com',os:'Windows Server 2019 Standard',lastLogon:'2026-12-01T07:00:00Z'},{name:'PRINT01',dns:'print01.contoso.example.com',os:'Windows Server 2016 Standard',lastLogon:'2026-11-30T19:00:00Z'}]}};
function rdFindRow(n){n=String(n).toLowerCase();for(var i=0;i<RD.view.servers.length;i++){if(RD.view.servers[i].name.toLowerCase()===n){return RD.view.servers[i];}}return null;}
function rdShortName(n){return String(n).split('.')[0].toUpperCase();}
function rdOkFacts(r){return {connected:true,computer:rdShortName(r.name),domain:'contoso.example.com',admin:true,is64:true,psVersion:'5.1',os:'Microsoft Windows Server 2019 Standard',freeBytes:64424509440,account:RD.view.account||ACCOUNT};}
function rdOkChecks(r){return [{id:'winrm',state:'ok',title:'PowerShell remoting',say:rdShortName(r.name)+' answers on WinRM.'},{id:'admin',state:'ok',title:'Administrator rights',say:(RD.view.account||ACCOUNT)+' is an administrator there.'},{id:'ps',state:'ok',title:'Windows PowerShell',say:'5.1, 64-bit.'},{id:'space',state:'ok',title:'Free space',say:'60 GB free on C:.'}];}
function rdStartRead(r){
 Object.assign(r,{state:'reading',step:'connect',percent:3,current:'Connecting',sections:0,startedAt:new Date().toISOString(),log:['Connecting to '+r.name+' through PowerShell remoting.']});RD.view.serial++;
 var steps=['Hardware','Operating system','Storage','Networking','Installed software','Services','Scheduled tasks','Local users and groups','Shares and permissions','Event logs'];
 steps.forEach(function(s,i){X.later(900*(i+1),function(){if(r.state!=='reading'){return;}r.step='collect';r.current='Collecting '+s;r.sections=(i+1)*5;r.percent=Math.min(92,8+Math.round((i+1)*84/steps.length));r.log.push('Completed: '+s);RD.view.serial++;});});
 X.later(900*(steps.length+1),function(){if(r.state!=='reading'){return;}r.step='copy';r.current='Copying the package';r.percent=96;r.copyDone=6291456;r.copyTotal=12582912;RD.view.serial++;});
 X.later(900*(steps.length+2),function(){if(r.state!=='reading'){return;}Object.assign(r,{state:'done',step:'',current:'',percent:100,copyDone:0,copyTotal:0,warnings:1,errors:0,sections:49,readAt:new Date().toISOString(),package:'D:\\Reports\\'+rdShortName(r.name)+'_ServerInventory_20261202_1000',facts:rdOkFacts(r),checks:rdOkChecks(r),message:''});r.log.push('Copied the package (12 MB).');RD.view.serial++;});
}
on('/api/remotediscovery',function(q){
 if(q.method==='GET'){return ok({view:RD.view});}
 var d=q.data||{},reply={view:RD.view};
 if(d.action==='add'){reply.added=[];reply.refused=[];(d.servers||[]).forEach(function(x){var n=String(x.name||'').trim();if(!n){return;}if(rdFindRow(n)){reply.refused.push(n+' is already in the list.');return;}RD.view.servers.push({name:n,source:x.source||'typed',addedAt:new Date().toISOString(),state:'idle',percent:0,warnings:0,errors:0,sections:0});reply.added.push(n);});}
 else if(d.action==='remove'){RD.view.servers=RD.view.servers.filter(function(r){return !(d.names||[]).some(function(n){return n.toLowerCase()===r.name.toLowerCase();});});}
 else if(d.action==='account'){RD.view.account=d.user||'';}
 else if(d.action==='atonce'){RD.view.atOnce=d.atOnce;}
 else if(d.action==='check'||d.action==='read'){reply.queued=[];reply.skipped=[];(d.names||[]).forEach(function(n){var r=rdFindRow(n);if(!r){return;}reply.queued.push(r.name);
   if(/legacy/i.test(r.name)){Object.assign(r,{state:'checking',step:'check'});X.later(1200,function(){r.state='problem';r.checkedAt=new Date().toISOString();RD.view.serial++;});return;}
   if(d.action==='check'){Object.assign(r,{state:'checking',step:'check'});X.later(1200,function(){Object.assign(r,{state:'ready',step:'',facts:rdOkFacts(r),checks:rdOkChecks(r),checkedAt:new Date().toISOString(),message:''});RD.view.serial++;});}
   else{rdStartRead(r);}});}
 else if(d.action==='stop'){(d.names||[]).forEach(function(n){var r=rdFindRow(n);if(r){r.state='stopped';r.percent=0;r.message='Stopped. Nothing was left on the server.';}});}
 else if(d.action==='directory'){reply.domain=RD.directory.domain;reply.computers=RD.directory.computers;}
 else if(d.action==='open'||d.action==='folder'){var r=rdFindRow((d.names||[])[0]||'');if(!r||!r.package){return J(404,{ok:false,error:'That server has not been read yet. Read it first.'});}
   if(d.action==='open'){S.loadedReportAvailable=true;S.loadedReportSerial++;}}
 else{return bad('That action is not known.');}
 RD.view.serial++;return ok(reply);
});
})();
