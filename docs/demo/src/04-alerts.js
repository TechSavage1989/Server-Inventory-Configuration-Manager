/* Alerts (rule 105): one fictional e-mail channel and one Teams channel, a
   rule for failures and cutovers, quiet hours on the e-mail channel and a
   short list of what was sent. Send test answers at once; nothing leaves the
   page. Fictional names and addresses only. */
(function(){
'use strict';
var X=window.__DEMO_INTERNAL__,on=X.on,ok=X.ok,bad=X.bad,now=X.now,iso=X.iso;
var NAMES=['password','clientSecret','refreshToken','url','headerValue','signingKey'];
var events=[
 {id:'jobfailed',title:'Job or copy failed',desc:'A replication job, a migration plan\'s round, a Move VMs copy, a conversion, a restore or a file share step failed.',severity:'error'},
 {id:'rpo',title:'Copy older than its RPO',desc:'The newest whole copy is older than the job\'s RPO, or a plan VM\'s last sync is older than twice its interval.',severity:'warning'},
 {id:'cutoverdone',title:'Cutover done',desc:'A server or VM was cut over.',severity:'success'},
 {id:'cutoverfailed',title:'Cutover failed',desc:'A cutover stopped with an error.',severity:'error'},
 {id:'testready',title:'Test ready',desc:'A test VM or test failover is running and can be checked.',severity:'info'},
 {id:'verifyfailed',title:'Verification failed',desc:'The checks that keep running after a Hyper-V build found a new failure.',severity:'error'},
 {id:'agentoffline',title:'Agent offline',desc:'A replication agent has not answered for the set number of minutes.',severity:'error'},
 {id:'cleared',title:'Problem cleared',desc:'A row that was failed, behind or offline is back to normal.',severity:'success'}];
var settings={enabled:true,repeatMinutes:60,offlineMinutes:5,
 channels:[
  {id:'demomail0000001',name:'Service desk',kind:'smtp',enabled:true,host:'smtp.office365.com',port:587,security:'starttls',from:'alerts@example.com',to:['servicedesk@example.com'],auth:'microsoft',user:'alerts@example.com',tenant:'organizations',clientId:'3f2a7c10-0000-4000-8000-00000000a1e7',oauthUser:'alerts@example.com',oauthAt:iso(now()-5*86400000),quiet:{enabled:true,start:'22:00',end:'07:00',days:[],urgent:true}},
  {id:'demoteams000001',name:'Migration channel',kind:'teams',enabled:true,urlHint:'https://example.webhook.office.com/…',quiet:{enabled:false,start:'22:00',end:'07:00',days:[],urgent:true}}],
 rules:[{id:'demorule0000001',name:'Failures, cutovers and tests',enabled:true,events:['jobfailed','rpo','cutoverdone','cutoverfailed','testready','verifyfailed','agentoffline'],plans:[],match:'',channels:['demomail0000001','demoteams000001']}]};
var secrets={demomail0000001:{refreshToken:'x'},demoteams000001:{url:'x'}};
var history=[
 {time:iso(now()-50*60000),channel:'demoteams000001',name:'Migration channel',subject:'[SIMM] Cutover done: APP01',kinds:['cutoverdone'],count:1,result:'sent'},
 {time:iso(now()-55*60000),channel:'demomail0000001',name:'Service desk',subject:'[SIMM] Cutover done: APP01',kinds:['cutoverdone'],count:1,result:'sent'},
 {time:iso(now()-9*3600000),channel:'demomail0000001',name:'Service desk',subject:'[SIMM] 3 alerts',kinds:['testready','rpo','cleared'],count:3,result:'sent'},
 {time:iso(now()-14*3600000),channel:'demomail0000001',name:'Service desk',subject:'[SIMM] Copy older than its RPO: FS01',kinds:['rpo'],count:1,result:'held'}];
var oauth=null;
function problem(c,s){if(c.kind==='smtp'){if(c.auth==='password'&&!s.password){return 'Type the password or app password.';}if((c.auth==='microsoft'||c.auth==='google')&&!s.refreshToken){return 'Sign in with '+(c.auth==='microsoft'?'Microsoft':'Google')+' first.';}return '';}return s.url?'':'Paste the webhook address.';}
function view(){
 var chans=settings.channels.map(function(c){var s=secrets[c.id]||{},has={};NAMES.forEach(function(n){has[n]=!!s[n];});var x=JSON.parse(JSON.stringify(c));x.has=has;x.problem=problem(c,s);x.held=0;x.quietNow=false;return x;});
 return ok({alerts:{settings:{enabled:settings.enabled,repeatMinutes:settings.repeatMinutes,offlineMinutes:settings.offlineMinutes,channels:chans,rules:settings.rules},events:events,history:history.slice(0,50),queued:0,oauth:oauth||undefined},
  plans:[{id:'demo-plan-1',name:'Wave 1 - file and print'},{id:'demo-plan-2',name:'Wave 2 - line of business'}],computer:X.COMPUTER,redirect:{microsoft:'http://localhost',google:'http://127.0.0.1'}});
}
on('/api/alerts',function(){return view();});
on('/api/alerts/save',function(q){var d=q.data||{};var chans=d.channels||[];
 for(var i=0;i<chans.length;i++){var c=chans[i];if(c.kind==='smtp'&&!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(c.from||'')){return bad((c.name||'E-mail')+': type the sender\'s e-mail address, for example alerts@example.com.');}}
 chans.forEach(function(c){var s=secrets[c.id]||{};(c.clear||[]).forEach(function(n){delete s[n];});var sec=c.secrets||{};for(var n in sec){if(sec[n]){s[n]=sec[n];if(n==='url'){c.urlHint=String(sec[n]).replace(/^(https?:\/\/[^\/]+).*$/,'$1/…');}}}secrets[c.id]=s;delete c.secrets;delete c.clear;});
 settings={enabled:!!d.enabled,repeatMinutes:d.repeatMinutes||60,offlineMinutes:d.offlineMinutes||5,channels:chans,rules:d.rules||[]};return view();});
on('/api/alerts/test',function(q){var c=settings.channels.filter(function(x){return x.id===q.data.channel;})[0];if(!c){return bad('Save the channel first.');}
 var p=problem(c,secrets[c.id]||{});if(p){return bad('The test was not sent: '+p);}
 history.unshift({time:iso(),channel:c.id,name:c.name,subject:'[SIMM] Test message: Alert channel '+c.name,kinds:['test'],count:1,result:'sent',test:true});X.demoToast('Demo: a test alert to '+c.name+' would be sent now. Nothing leaves this page.');return view();});
on('/api/alerts/oauth',function(q){oauth={channel:q.data.channel,state:'waiting',started:iso(),url:'https://login.example.com/'};X.later(3000,function(){secrets[q.data.channel]=secrets[q.data.channel]||{};secrets[q.data.channel].refreshToken='x';oauth={channel:q.data.channel,state:'done',message:'Signed in.',started:iso()};});return ok({oauth:oauth});});
on('/api/alerts/oauth/cancel',function(){if(oauth){oauth.state='failed';oauth.message='The sign-in was stopped.';}return ok();});
on('/api/alerts/history/clear',function(){history=[];return view();});
})();
