/* Backups and identity (rule 100): two fictional migrated VMs, one covered
   by its plan after the cutover and one whose new Hyper-V VM is in no plan,
   with an add-to-plan fix and an identity map that explains the duplicate
   Acronis and RMM records. Fictional names and addresses only. */
(function(){
'use strict';
var X=window.__DEMO_INTERNAL__,on=X.on,ok=X.ok,bad=X.bad,now=X.now,iso=X.iso;
var signedIn=true,keep=true,note='',reading=false;
function vm(key,name,ip,mac,serial,hours){return {key:key,name:name,newName:name,newKind:'hyperv',sourceKind:'vmware',cutoverAt:iso(now()-hours*3600000),hostname:name.toLowerCase()+'.corp.example.com',ips:[ip+'/24'],macs:[mac],biosSerial:serial};}
var app=vm('d-app','APP01','10.20.0.11','00:50:56:9A:10:11','VMware-42 1a 2b 3c 4d 5e 6f 70',30);
var sql=vm('d-sql','SQL01','10.20.0.21','00:50:56:9A:10:21','VMware-42 1a 2b 3c 4d 5e 6f 71',14);
var sqlFixed=false;
function chk(id,title,v,status,expected,actual,evidence){return {id:id,title:title,target:v.newName,status:status,expected:expected,actual:actual,evidence:evidence,fixId:status==='fail'&&id==='backup.coverage'?'backup.addtoplan':'',at:iso(now())};}
function coverage(){
 var last=iso(now()-6*3600000),before=iso(now()-40*3600000);
 var rows=[{vm:app,matches:[],sourceCover:[{resourceId:'r1',resourceName:'APP01',via:'VMware VM',planId:'p-gold',planName:'Gold servers',enabled:true,lastSuccess:before}],newCover:[{resourceId:'r2',resourceName:'APP01',via:'Hyper-V VM',planId:'p-gold',planName:'Gold servers',enabled:true,lastSuccess:last}],lastSuccess:last,lastBefore:before,check:chk('backup.coverage','Backup coverage',app,'pass','In an enabled plan with a backup after the cutover','Gold servers, last success '+last.slice(0,16).replace('T',' '),['Acronis: APP01 (Hyper-V VM) in Gold servers','Acronis: APP01 (VMware VM) in Gold servers, last success before the cutover'])}];
 var sqlRow={vm:sql,matches:[],sourceCover:[{resourceId:'r3',resourceName:'SQL01',via:'VMware VM',planId:'p-sql',planName:'SQL nightly',enabled:true,lastSuccess:before}],newCover:[],problems:[],fixes:[],check:null};
 if(sqlFixed){sqlRow.newCover=[{resourceId:'r4',resourceName:'SQL01',via:'Hyper-V VM',planId:'p-sql',planName:'SQL nightly',enabled:true}];sqlRow.check=chk('backup.coverage','Backup coverage',sql,'warn','In an enabled plan with a backup after the cutover','In SQL nightly, no backup since the cutover yet',['Acronis: SQL01 (Hyper-V VM) in SQL nightly']);}
 else{sqlRow.problems=['The new Hyper-V VM SQL01 is in no enabled plan, so it is not backed up.'];sqlRow.fixes=[{id:'backup.addtoplan',planId:'p-sql',planName:'SQL nightly',resourceId:'r4',resourceName:'SQL01',text:'Add the Hyper-V VM SQL01 to SQL nightly, the plan its old VMware VM was in.'}];sqlRow.check=chk('backup.coverage','Backup coverage',sql,'fail','In an enabled plan with a backup after the cutover','In no enabled plan',['Acronis: SQL01 (VMware VM) in SQL nightly, last success before the cutover','Acronis: SQL01 (Hyper-V VM) in no plan']);}
 rows.push(sqlRow);return rows;
}
function identity(){
 return [{vm:app,entries:[{source:'Acronis',name:'APP01',kind:'VMware VM',by:'name',role:'old',seen:iso(now()-40*3600000)},{source:'Acronis',name:'APP01',kind:'Hyper-V VM',by:'name',role:'new',seen:iso(now()-6*3600000)},{source:'RMM',name:'APP01',kind:'device',by:'BIOS serial',role:'same',seen:iso(now()-600000)}],
   notes:['Acronis lists the VM twice: APP01 is the old VMware VM record, whose backups stopped at the cutover, and APP01 is the new Hyper-V VM. Keep the old record while you need its backups for retention, then remove it in the Acronis console.','The RMM shows one device: the new VM kept the old BIOS serial, UUID and MAC addresses, so the RMM agent recognised it.'],
   check:chk('identity.duplicates','One record per machine',app,'warn','One record per machine','2 in Acronis (old and new), 1 in the RMM',['Acronis: APP01 (VMware VM), APP01 (Hyper-V VM)','RMM: APP01 matched by BIOS serial'])},
  {vm:sql,entries:[{source:'Acronis',name:'SQL01',kind:'VMware VM',by:'name',role:'old'},{source:'Acronis',name:'SQL01',kind:'Hyper-V VM',by:'name',role:'new'},{source:'RMM',name:'SQL01',kind:'device',by:'BIOS serial',role:'old',seen:iso(now()-15*3600000)},{source:'RMM',name:'SQL01',kind:'device',by:'MAC',role:'new',seen:iso(now()-300000)}],
   notes:['The RMM lists SQL01 twice: the device last seen before the cutover is the old VMware VM; the one seen since is the new VM. The new VM kept the old identity, so this RMM keys devices on its own agent ID: remove the old device in the RMM console.'],
   check:chk('identity.duplicates','One record per machine',sql,'warn','One record per machine','2 in Acronis, 2 in the RMM',['RMM: SQL01 last seen before the cutover','RMM: SQL01 seen since the cutover'])}];
}
function view(){
 var cov=signedIn?coverage():[];
 var due=new Date(now()+86400000);due.setHours(8,0,0,0);
 return ok({settings:{server:'https://eu2-cloud.example.com',clientId:'3f2a7c10-demo-client',kept:keep},signedIn:signedIn,reading:reading,readAt:signedIn?iso(now()-120000):'',counts:{vms:2,resources:18,plans:4,rmmDevices:42},coverage:cov,identity:identity(),
  firstRuns:[{key:'d-app',name:'APP01',cutoverAt:app.cutoverAt,due:iso(now()-8*3600000),checkedAt:iso(now()-8*3600000),result:chk('backup.firstrun','First backup after the cutover',app,'pass','A successful backup after the cutover','Succeeded '+iso(now()-6*3600000).slice(0,16).replace('T',' '),[])},{key:'d-sql',name:'SQL01',cutoverAt:sql.cutoverAt,due:due.toISOString()}],
  rmm:{file:'C:\\Exports\\rmm-devices.csv',importedAt:iso(now()-3600000),columns:['Device Name','IP Address','MAC Address','Serial Number','Last Seen']},fixing:false,fixNote:note});
}
on('/api/backups',function(){return view();});
on('/api/backups/connect',function(q){if(!q.data.server||!q.data.clientId){return bad('Type the data center address and the API client ID.');}signedIn=true;keep=!!q.data.keep;return ok();});
on('/api/backups/refresh',function(){return ok();});
on('/api/backups/forget',function(){signedIn=false;return ok();});
on('/api/backups/fix',function(q){if(q.data.key!=='d-sql'||sqlFixed){return bad('That fix is no longer offered. Read Acronis again and look at the VM\'s coverage.');}if(!q.data.hash){return ok({preview:{title:'Add SQL01 to SQL nightly',steps:['Apply the Acronis plan SQL nightly to the resource SQL01 (one plan application for this resource only).','No plan is edited or removed, and the old VM keeps its plans and backups.','Read Acronis again and check the VM\'s coverage.'],hash:'demo-sql01',expected:'SQL01',key:'d-sql',planId:'p-sql',resourceId:'r4'}});}sqlFixed=true;note='Added SQL01 to SQL nightly.';return ok({note:note});});
on('/api/backups/rmm',function(q){if(q.data.clear){return ok();}return ok({devices:42,columns:['Device Name']});});
})();
