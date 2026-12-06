/* Directory and Exchange (rule 175): a fictional domain, Exchange Server
   organization and Microsoft 365 tenant, read in the demo with progress.
   Fictional names and addresses only. */
(function(){
'use strict';
var X=window.__DEMO_INTERNAL__,on=X.on,ok=X.ok,bad=X.bad,now=X.now,iso=X.iso;
var steps={ad:['connect','domain','dcs','replication','sites','policy','accounts','dns'],exchange:['connect','organization','servers','databases','mailboxes','mailflow','certificates','urls'],online:['organization','domains','licenses','users','groups','mailboxes']};
var kindName={ad:'Active Directory',exchange:'Exchange Server',online:'Exchange Online'};
function results(){var t=iso(now()-3*3600000);return {
 ad:{schema:1,kind:'ad',name:'corp.example.com',readAt:t,readAs:'EXAMPLE\\svc-migrate',warnings:[],
  ad:{server:'dc01.corp.example.com',forest:'corp.example.com',domain:'corp.example.com',netbios:'EXAMPLE',forestLevel:6,domainLevel:6,recycleBin:false,sysvol:'DFSR',fsmo:{pdc:'DC01',rid:'DC01',infrastructure:'DC01',domainNaming:'DC01',schema:'DC01'},
   dcs:[{name:'DC01',os:'Windows Server 2016 Standard',site:'HQ',gc:true,addresses:['192.0.2.10'],replication:[{nc:'DC=corp,DC=example,DC=com',partner:'DC02',result:0,failures:0,lastSuccess:iso(now()-900000)}]},
        {name:'DC02',os:'Windows Server 2012 R2 Standard',site:'Branch',gc:true,addresses:['198.51.100.10'],replication:[{nc:'DC=corp,DC=example,DC=com',partner:'DC01',result:1722,failures:4,lastSuccess:iso(now()-2*86400000)}]}],
   domainDn:'DC=corp,DC=example,DC=com',domainLinks:[{id:'{31B2F340-016D-11D2-945F-00C04FB984F9}',order:1,enforced:false,disabled:false}],
   ous:[{dn:'OU=Corp,DC=corp,DC=example,DC=com',name:'Corp'},{dn:'OU=Workstations,OU=Corp,DC=corp,DC=example,DC=com',name:'Workstations',gpLinks:[{id:'{6AC1786C-016F-11D2-945F-00C04FB98401}',order:1}]},{dn:'OU=Servers,OU=Corp,DC=corp,DC=example,DC=com',name:'Servers',blocked:true,gpLinks:[{id:'{6AC1786C-016F-11D2-945F-00C04FB98402}',order:1,enforced:true}]},{dn:'OU=Staff,OU=Corp,DC=corp,DC=example,DC=com',name:'Staff'}],
   gpos:[{id:'{31B2F340-016D-11D2-945F-00C04FB984F9}',name:'Default Domain Policy',version:65540,linkDetails:[{target:'DC=corp,DC=example,DC=com',label:'corp.example.com',order:1}]},{id:'{6AC1786C-016F-11D2-945F-00C04FB98401}',name:'Workstation baseline',version:131074,linkDetails:[{target:'OU=Workstations,OU=Corp,DC=corp,DC=example,DC=com',label:'Workstations',order:1}]},{id:'{6AC1786C-016F-11D2-945F-00C04FB98402}',name:'Server baseline',version:3,linkDetails:[{target:'OU=Servers,OU=Corp,DC=corp,DC=example,DC=com',label:'Servers',order:1,enforced:true}]},{id:'{6AC1786C-016F-11D2-945F-00C04FB98403}',name:'Old printer mapping',flags:3}],
   sites:[{name:'HQ',subnets:['192.0.2.0/24'],dcs:['DC01']},{name:'Branch',subnets:['198.51.100.0/24'],dcs:['DC02']}],siteLinks:[{name:'DEFAULTIPSITELINK',cost:100,interval:180,sites:['HQ','Branch']}],
   dnsZones:[{name:'corp.example.com',partition:'DomainDnsZones'},{name:'_msdcs.corp.example.com',partition:'ForestDnsZones'},{name:'2.0.192.in-addr.arpa',partition:'DomainDnsZones',reverse:true}],
   admins:[{group:'Domain Admins',account:'Administrator',name:'Administrator',enabled:true,lastLogon:iso(now()-86400000)},{group:'Domain Admins',account:'demo.admin',name:'Demo Admin',enabled:true,lastLogon:iso(now()-3600000)}],
   staleUsers:[{account:'jsmith',name:'Jo Smith',lastLogon:iso(now()-140*86400000)},{account:'temp1',name:'Temp 1',lastLogon:''}],staleComputers:[{account:'KIOSK02$',name:'KIOSK02',os:'Windows 10 Pro',lastLogon:iso(now()-200*86400000)}],dhcpServers:['dc01.corp.example.com'],users:{total:184,enabled:162,stale:11},computers:{total:96,enabled:90,servers:14,stale:6},exchangeOrg:'Example'},
  findings:[{severity:'bad',area:'Replication',say:'DC02 fails to replicate the domain from DC01 (error 1722, 4 failures in a row).',do:'Run repadmin /showrepl DC02 and fix the error it names.',evidence:'The RPC server is unavailable.'},
   {severity:'warn',area:'Forest',say:'The Active Directory Recycle Bin is off, so deleted objects can only come back from a backup.',do:'Turn it on with Turn on the Recycle Bin… (it cannot be turned off again).',fix:'recyclebin'},
   {severity:'warn',area:'Accounts',say:'11 enabled user accounts have not signed in for 90 days.',do:'Turn off the ones nobody uses with Turn off stale accounts…',fix:'disableusers'}]},
 exchange:{schema:1,kind:'exchange',name:'exch01.corp.example.com',readAt:t,readAs:'EXAMPLE\\svc-migrate',warnings:[],
  exchange:{server:'exch01.corp.example.com',organization:'Example',servers:[{name:'EXCH01',version:'Exchange Server Subscription Edition',roles:'Mailbox',site:'HQ'}],
   databases:[{name:'DB01',server:'EXCH01',mounted:true,sizeBytes:268435456000,mailboxes:142,lastFullBackup:iso(now()-20*3600000)},{name:'DB02',server:'EXCH01',mounted:true,sizeBytes:96636764160,mailboxes:38,lastFullBackup:''}],
   mailboxCount:180,mailboxBytes:310000000000,hybrid:{domains:['example.com']},
   mailboxes:[{name:'Alex Rivera',primary:'alex.rivera@example.com',type:'UserMailbox',bytes:8589934592,items:42110,database:'DB01',lastLogon:iso(now()-3600000)},{name:'Front desk',primary:'frontdesk@example.com',type:'SharedMailbox',bytes:2147483648,items:9210,database:'DB02'}],
   sendConnectors:[{name:'To Microsoft 365',addressSpaces:['example.mail.onmicrosoft.com'],smartHosts:[],enabled:true,sources:['EXCH01'],tls:true}],
   receiveConnectors:[{name:'Default Frontend EXCH01',server:'EXCH01',bindings:['0.0.0.0:25'],remoteRanges:['0.0.0.0-255.255.255.255'],auth:'Tls, Integrated',enabled:true}],
   acceptedDomains:[{name:'example.com',type:'Authoritative',default:true}],
   certificates:[{server:'EXCH01',subject:'CN=mail.example.com',services:'IIS, SMTP',notAfter:iso(now()+24*86400000)}]},
  findings:[{severity:'bad',area:'Databases',say:'DB02 has never had a full backup.',do:'Back it up with an Exchange-aware backup before moving anything.'},
   {severity:'warn',area:'Certificates',say:'The certificate for mail.example.com ends in 24 days.',do:'Renew it and assign it to IIS and SMTP.'}]},
 online:{schema:1,kind:'online',name:'organizations',readAt:t,readAs:'reader@example.com',warnings:[],
  online:{name:'Example Ltd',defaultDomain:'example.com',syncEnabled:true,lastSync:iso(now()-1800000),userCount:210,guestCount:14,licensedUsers:171,mailboxCount:175,mailboxBytes:880000000000,
   licenses:[{name:'Microsoft 365 Business Premium',total:170,used:171},{name:'Exchange Online (Plan 1)',total:20,used:12}]},
  findings:[{severity:'bad',area:'Licenses',say:'Microsoft 365 Business Premium has 171 assigned but only 170 bought.',do:'Buy more or take licenses from people who left.'}]}
};}
var list=null,live={},res=null,changes={},done={};
var stale=['jsmith','temp1','kiosk02','old.admin','test.user'];
var offerDefs={recyclebin:{id:'recyclebin',kind:'recyclebin',button:'Turn on the Recycle Bin…',title:'Turn on the Active Directory Recycle Bin',say:'Turns on the Recycle Bin for the whole forest on the domain naming master, DC01.',undo:'This cannot be undone: Active Directory has no way to turn the Recycle Bin off again.',irreversible:true},
 disableusers:{id:'disableusers',kind:'disableusers',button:'Turn off stale accounts…',title:'Turn off stale user accounts',say:'Turns off the accounts you tick. Nothing is deleted, and the built-in Administrator and krbtgt are never offered.',undo:'Undo turns the same accounts on again.',maxItems:200,items:stale.map(function(n,i){return {key:n,label:n,detail:i%2?'Never signed in':'Last sign-in '+iso(now()-(120+i*30)*86400000).slice(0,10)};})}};
var people={'ou=staff,ou=corp,dc=corp,dc=example,dc=com':[['Alex Rivera','arivera','user'],['Sam Lee','slee','user'],['Jo Smith','jsmith','user',true],['Finance team','finance','group']],
 'ou=workstations,ou=corp,dc=corp,dc=example,dc=com':[['WS-101','WS-101$','computer'],['WS-102','WS-102$','computer'],['KIOSK02','KIOSK02$','computer',true]],
 'ou=servers,ou=corp,dc=corp,dc=example,dc=com':[['APP01','APP01$','computer'],['FILE01','FILE01$','computer']],
 'dc=corp,dc=example,dc=com':[['Users','','container'],['Computers','','container'],['Builtin','','builtinDomain']],
 'cn=users,dc=corp,dc=example,dc=com':[['Administrator','Administrator','user'],['Domain Admins','Domain Admins','group'],['Demo Admin','demo.admin','user']]};
function browse(dn){var k=String(dn||'').toLowerCase();return {items:(people[k]||[]).map(function(p){return {dn:'CN='+p[0]+','+dn,name:p[0],class:p[2],account:p[1],disabled:!!p[3],lastLogon:p[3]?iso(now()-150*86400000):iso(now()-7200000),os:p[2]==='computer'?'Windows Server 2019 Standard':''};}),more:false};}
function object(dn){var k=String(dn||'').toLowerCase(),name=String(dn).replace(/^[A-Z]+=/i,'').split(',')[0],grp=/finance|admins/.test(k);
 return {dn:dn,name:name,class:grp?'group':(/ws-|kiosk|app01|file01/.test(k)?'computer':'user'),account:name.replace(/ /g,'.').toLowerCase(),upn:grp?'':name.replace(/ /g,'.').toLowerCase()+'@corp.example.com',sid:'S-1-5-21-1004336348-1177238915-682003330-'+(1100+k.length),guid:'5f0c2a7e-3b1d-4c55-9a7e-'+('000000000000'+(k.length*7919).toString(16)).slice(-12),displayName:name,mail:grp?'':name.replace(/ /g,'.').toLowerCase()+'@example.com',department:'Operations',title:grp?'':'Systems engineer',company:'Example Ltd',office:grp?'':'HQ 2.14',phone:grp?'':'+1 555 0100',givenName:grp?'':name.split(' ')[0],sn:grp?'':name.split(' ').slice(1).join(' '),city:grp?'':'Springfield',country:grp?'':'United States',uac:grp?0:512,passwordSet:iso(now()-30*86400000),passwordExpires:grp?'':iso(now()+60*86400000),primaryGroup:grp?'':'CN=Domain Users,CN=Users,DC=corp,DC=example,DC=com',scope:grp?'Global':'',security:grp,canonicalName:'corp.example.com/'+name,created:iso(now()-400*86400000),changed:iso(now()-5*86400000),lastLogon:iso(now()-7200000),
  memberOf:grp?[]:['CN=Finance team,OU=Staff,OU=Corp,DC=corp,DC=example,DC=com'],members:grp?['CN=Alex Rivera,OU=Staff,OU=Corp,DC=corp,DC=example,DC=com','CN=Sam Lee,OU=Staff,OU=Corp,DC=corp,DC=example,DC=com']:[]};}
var last={};
function offersFor(id){if(id!=='dx-ad'){return [];}return Object.keys(offerDefs).filter(function(k){return !done[k];}).map(function(k){return offerDefs[k];});}
function planFor(d){var undo=/^undo:/.test(d.fix);
 if(undo){var rec=(changes[d.id]||[]).filter(function(c){return c.id===d.fix.slice(5);})[0];if(!rec){return null;}return {fix:d.fix,title:rec.undo||'Turn the accounts on again',confirm:d.id==='dx-ex'?'exch01.corp.example.com':'corp.example.com',changes:rec.changes.map(function(c){return {target:c.target,what:c.what,before:c.after,after:c.before};}),met:[],blocks:[],undo:'',at:iso(now())};}
 var tk=String(d.fix).split(':')[0],tt=String(d.fix).slice(tk.length+1),tn=tt.replace(/^[A-Z]+=/i,'').split(',')[0],it=d.items||[];
 var tv={gplinkon:['Turn on the link at '+tn,'Link','Off','On'],gplinkoff:['Turn off the link at '+tn,'Link','On','Off'],gplinkenforce:['Enforce the policy at '+tn,'Enforced','No','Yes'],gplinkunenforce:['Stop enforcing the policy at '+tn,'Enforced','Yes','No'],gplinkremove:['Remove the link at '+tn,'Link','Linked','Removed'],blockinherit:['Block inheritance on '+tn,'Inheritance','Inherited','Blocked'],unblockinherit:['Allow inheritance on '+tn,'Inheritance','Blocked','Inherited'],acctenable:['Enable '+tn,'Account','Off','On'],acctdisable:['Disable '+tn,'Account','On','Off'],acctunlock:['Unlock '+tn,'Lockout','Locked','Unlocked'],move:['Move '+tn,'Location',tt.split(',').slice(1).join(','),it[0]||''],newou:['Make the OU '+(it[0]||''),'New OU','',(it[0]||'')],dismountdb:['Dismount the database '+tt,'Mounted','Yes','No']}[tk];
 if(tv){return {fix:d.fix,title:tv[0],confirm:d.id==='dx-ex'?'exch01.corp.example.com':'corp.example.com',changes:[{target:tt,what:tv[1],before:tv[2],after:tv[3]}],met:[],blocks:[],undo:'',canUndo:!/^(acctunlock|newou)$/.test(tk),at:iso(now())};}
 var o=offerDefs[d.fix];if(!o){return null;}
 if(d.fix==='recyclebin'){return {fix:d.fix,title:o.title,confirm:'corp.example.com',changes:[{target:'corp.example.com',what:'Recycle Bin',before:'Off',after:'On'}],met:[],blocks:[],irreversible:true,undo:o.undo,at:iso(now())};}
 return {fix:d.fix,title:o.title,confirm:'corp.example.com',changes:(d.items||[]).map(function(k){return {target:k,what:'Account',before:'On',after:'Off'};}),met:[],blocks:[],undo:o.undo,at:iso(now())};}
function init(){if(list){return;}res=results();var t=iso(now()-3*3600000);
 list=[{id:'dx-ad',kind:'ad',name:'corp.example.com',state:'done',lastRead:t,title:'corp.example.com',summary:'2 domain controllers, 162 users, 90 computers',bad:1,warn:2,folder:'C:\\Users\\demo\\Documents\\Server Inventory and Migration Manager\\Directory\\AD_corp.example.com',added:t},
  {id:'dx-ex',kind:'exchange',name:'exch01.corp.example.com',state:'done',lastRead:t,title:'Example (Exchange)',summary:'1 server, 2 databases, 180 mailboxes',bad:1,warn:1,folder:'C:\\Users\\demo\\Documents\\Server Inventory and Migration Manager\\Directory\\Exchange_Example',added:t},
  {id:'dx-on',kind:'online',name:'organizations',state:'done',lastRead:t,title:'Example Ltd',summary:'210 users, 175 mailboxes, 2 licenses',bad:1,warn:0,folder:'C:\\Users\\demo\\Documents\\Server Inventory and Migration Manager\\Directory\\ExchangeOnline_example.com',added:t,signedIn:true}];
 res['dx-ad']=res.ad;res['dx-ex']=res.exchange;res['dx-on']=res.online;}
function tick(){list.forEach(function(s){var l=live[s.id];if(!l){return;}var st=steps[s.kind],i=Math.floor((now()-l)/1500);
 if(i>=st.length){delete live[s.id];s.state='done';s.step='';s.percent=0;s.lastRead=iso(now());if(!res[s.id]){var r=JSON.parse(JSON.stringify(res[s.kind]));r.name=s.name;res[s.id]=r;s.title=s.title||s.name;s.bad=r.findings.filter(function(f){return f.severity==='bad';}).length;s.warn=r.findings.length-s.bad;s.summary={ad:'2 domain controllers, 162 users, 90 computers',exchange:'1 server, 2 databases, 180 mailboxes',online:'210 users, 175 mailboxes, 2 licenses'}[s.kind];}return;}
 s.state='reading';s.step=st[i];s.percent=Math.round(i*100/st.length);});}
function view(){init();tick();return {view:{serial:1,sources:list.map(function(s){var v=JSON.parse(JSON.stringify(s));v.kindName=kindName[s.kind];v.hasPassword=true;return v;})}};}
on('/api/directory',function(q){
 init();
 if(q.method==='GET'){var id=q.query.get('id');if(id){var r=res[id];return r?ok({result:r,offers:offersFor(id),changes:changes[id]||[]}):bad('Nothing has been read from that source yet.');}return ok(view());}
 var d=q.data,s=list.filter(function(x){return x.id===d.id;})[0];
 if(d.action==='add'){var k=d.kind;if(!steps[k]){return bad('Unknown kind.');}if(k==='exchange'&&!d.name){return bad('Type the Exchange server\u2019s DNS name.');}
  var id2='dx-'+Math.floor(now()%1e8);list.push({id:id2,kind:k,name:k==='online'?(d.name||'organizations'):(d.name||'corp.example.com'),state:'new',added:iso(now()),user:d.user||'',bad:0,warn:0,signedIn:k==='online'});
  if(d.read){live[id2]=now();}var v=view();v.id=id2;return ok(v);}
 if(!s){return bad('That source is no longer listed.');}
 if(d.action==='read'){if(live[s.id]){return bad('That source is already being read.');}live[s.id]=now();return ok(view());}
 if(d.action==='stop'){delete live[s.id];s.state='stopped';s.message='The read was stopped. Nothing was saved from it.';return ok(view());}
 if(d.action==='account'){s.user=d.user||'';return ok(view());}
 if(d.action==='remove'){list=list.filter(function(x){return x!==s;});return ok(view());}
 if(d.action==='report'){var v2=view(),fm=d.formats&&d.formats.length?d.formats:['html'];v2.folder='C:\\Output\\Directory\\Reports';v2.files=fm.map(function(x){return {kind:'directory',title:'Active Directory and Exchange',format:x,name:'Directory-demo.'+x,path:'C:\\Output\\Directory\\Reports\\Directory-demo.'+x};});v2.error='';return ok(v2);}
 if(d.action==='folder'||d.action==='signin'){return ok(view());}
 if(d.action==='browse'||d.action==='object'){if(s.kind!=='ad'){return bad('Only Active Directory is read this way.');}var b0=view();b0[d.action]=d.action==='browse'?browse(d.dn):{object:object(d.dn)};return ok(b0);}
 if(d.action==='changes'){var c0=view();c0.changes=changes[s.id]||[];return ok(c0);}
 if(d.action==='fixPreview'){if(s.kind==='online'){return bad('Exchange Online is only read here; nothing in it is changed.');}var pv=planFor(d);last[d.id]=pv;if(!pv){return bad('That change is no longer offered. Read the source again.');}if(!pv.changes.length){return bad('Tick the accounts to change first.');}var v3=view();v3.preview=pv;return ok(v3);}
 if(d.action==='fixApply'){var pa=last[d.id]&&last[d.id].fix===d.fix?last[d.id]:planFor(d);if(!pa){return bad('Preview the change first.');}if(d.confirm!==pa.confirm){return bad('Type '+pa.confirm+' to confirm.');}
  var list2=changes[s.id]=changes[s.id]||[];
  if(/^undo:/.test(d.fix)){list2.forEach(function(c){if(c.id===d.fix.slice(5)){c.undoneAt=iso(now());c.canUndo=false;}});}
  else{list2.unshift({id:'demo-'+Math.floor(now()%1e8)+'-'+d.fix,title:pa.title,appliedAt:iso(now()),by:'EXAMPLE\\demo.admin',done:pa.changes.length,failed:0,canUndo:pa.canUndo!==undefined?pa.canUndo:!pa.irreversible,undo:pa.canUndo!==undefined?(pa.canUndo?'Put back: '+pa.title:''):(pa.irreversible?'':'Turn the accounts on again'),changes:pa.changes.map(function(c){c.ok=true;return c;})});done[d.fix]=true;
   if(d.fix==='recyclebin'){res[s.id].ad.recycleBin=true;}res[s.id].findings=res[s.id].findings.filter(function(f){return f.fix!==d.fix;});s.warn=Math.max(0,s.warn-1);}
  live[s.id]=now();var v4=view();v4.note=pa.title+': changes made; reading '+s.name+' again.';return ok(v4);}
 return bad('Unknown action.');
});
})();
