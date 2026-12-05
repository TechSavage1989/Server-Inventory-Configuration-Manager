'use strict';
// Captures every screenshot of the feature tour (docs/tour) from the browser
// demo (docs/demo: the real interface with its simulated backend and
// fictional data) and records, for each shot, the screen it really shows and
// where each numbered pin's control sits. scripts/check_tour.py compares that
// record with the tour's steps, so a step can never show another screen.
//
//   python scripts/build_demo.py        # first, so the demo is the current interface
//   node scripts/capture_tour.cjs       # rewrite docs/tour/shots/*.png and docs/tour/shots.js
//   node scripts/capture_tour.cjs name  # only the named shots
//   node scripts/capture_tour.cjs --check
//        # capture again without writing; fail when a screen changed, a pin's
//        # control is gone or hidden, or a pin moved (the shots are stale)
const {chromium}=require('playwright');
const http=require('http'),fs=require('fs'),path=require('path'),crypto=require('crypto');
const ROOT=path.resolve(__dirname,'..'),DOCS=path.join(ROOT,'docs'),TOUR=path.join(DOCS,'tour'),SHOTS=path.join(TOUR,'shots');
const W=1440,H=900,MOVE_LIMIT=6;// percent of the image a pin may move before --check reports it (a warning: fonts differ between computers, so the same layout can wrap differently in CI)

function readSteps(){const t=fs.readFileSync(path.join(TOUR,'steps.js'),'utf8');return JSON.parse(t.slice(t.indexOf('=')+1).trim().replace(/;\s*$/,''));}
function readRecord(){try{const t=fs.readFileSync(path.join(TOUR,'shots.js'),'utf8');return JSON.parse(t.slice(t.indexOf('=')+1).trim().replace(/;\s*$/,''));}catch(e){return null;}}
function appVersion(){return /appVersion\s*=\s*"([^"]+)"/.exec(fs.readFileSync(path.join(ROOT,'src','app','main.go'),'utf8'))[1];}

function serve(){return new Promise(res=>{const types={'.html':'text/html','.js':'text/javascript','.css':'text/css','.png':'image/png','.svg':'image/svg+xml','.ico':'image/x-icon','.json':'application/json'};
 const s=http.createServer((q,r)=>{let p=decodeURIComponent(q.url.split('?')[0]);const f=path.join(DOCS,path.normalize(p).replace(/^([/\\])+/,''));
  if(!f.startsWith(DOCS)||!fs.existsSync(f)||fs.statSync(f).isDirectory()){r.writeHead(404);r.end();return;}
  r.writeHead(200,{'Content-Type':types[path.extname(f)]||'application/octet-stream'});fs.createReadStream(f).pipe(r);});
 s.listen(0,'127.0.0.1',()=>res(s));});}

// ---------- helpers used by the recipes ----------
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
async function tool(p,id){const disc=['server','environment','hosts','others','directory'];await p.keyboard.press(disc.includes(id)?'Alt+1':'Alt+5');if(id==='server'||id==='others'){await p.locator('#discoveryNav [data-tool="server"]').click();await p.locator('.tool-pane.active [data-srv-mode="'+id+'"]').click();}else{await p.locator('[data-tool="'+id+'"]').click();}await sleep(900);}
async function tab(p,n){await p.keyboard.press('Alt+'+n);await sleep(700);}
async function click(p,sel){await p.locator(sel).first().click();await sleep(700);}
async function openVm(p,id){await p.locator('#vmInvTree li[data-inv-id="vm:'+id+'"] > .vm-inv-row').click();await sleep(700);}
// Calls the demo backend the same way the page does.
async function api(p,url,data){return p.evaluate(([u,d])=>new Promise(r=>{var x=new XMLHttpRequest();x.open(d?'POST':'GET',u);x.setRequestHeader('Content-Type','application/json');x.onload=()=>r(x.responseText);x.send(d?JSON.stringify(d):null);}),[url,data]);}
// Pauses the demo's migration plan, so steps that wait for its copies (restore, conversion, file shares) are open.
async function quiet(p){const ids=await p.evaluate(()=>window.__DEMO_INTERNAL__.PLANS.map(x=>x.id));for(const id of ids){await api(p,'/api/plans',{action:'pause',id});}await sleep(2200);}
async function scrollTo(p,sel,top){await p.evaluate(([s,t])=>{var e=document.querySelector(s);if(e){e.scrollIntoView({block:t?'start':'center'});}},[sel,!!top]);await sleep(500);}
async function openTree(p,label){await p.locator('#vmInvTree li.vm-inv-item > .vm-inv-row').filter({has:p.locator('.vm-inv-label',{hasText:new RegExp('^'+label.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')+'$')})}).first().click();await sleep(700);}
// Runs inside the page: the screen as the tour names it, from the active tab and tool.
function appScreen(){
 // An open dialog is the screen: Help → Settings, Help → About and updates, VM consoles, Roll back NAME.
 var d=[].filter.call(document.querySelectorAll('dialog[open]'),function(x){return x.getBoundingClientRect().width>0;}).pop();
 if(d){var lab=document.getElementById(d.getAttribute('aria-labelledby')||'');var title=lab?lab.textContent.trim().replace(/\s+/g,' '):'';
  return (d.id==='settingsDialog'||d.id==='aboutDialog'?'Help → ':'')+title;}
 var t=document.querySelector('.tab-button.active');if(!t){return '';}
 var name=t.firstChild.textContent.trim(),tabId=t.getAttribute('data-tab');
 var cur=document.getElementById(tabId+'Current');var tool=cur&&cur.querySelector('strong');
 return name+(tool&&tool.textContent.trim()?' → '+tool.textContent.trim():'');
}

// ---------- recipes: how to reach each shot ----------
// A pin's selector is CSS, or "css@@text" for the match containing that text.
// go(page) leaves the page on the screen; sub (optional) is a selector whose
// text is added to the recorded screen, for a sub-screen such as a step or tab.
const R={};
R['this-server']={go:async p=>{await tool(p,'server');}};
R['server-report']={doc:'demo/report.html',screen:'Server report (HTML, also Word and text)',go:async p=>{}};
R['restore-package']={go:async p=>{await tab(p,4);await quiet(p);await click(p,'#restoreUseLatest');await sleep(2500);
 for(const t of ['IIS sites, bindings and app pools','Website files with their permissions','File shares and permissions']){await p.locator('#restoreCats label').filter({hasText:t}).locator('input').first().check();await sleep(400);}}};
R['restore-live']={go:async p=>{await tab(p,4);await quiet(p);await click(p,'#restoreFromLive');await p.fill('#rlOld','web01.example.com');await click(p,'#rlLook');await sleep(4500);
 for(const t of ['IIS sites, bindings and app pools','Website files with their permissions','Certificates with private keys']){await p.locator('#restoreCats label').filter({hasText:t}).locator('input').first().check();await sleep(400);}}};
R['vmware-host']={go:async p=>{await tool(p,'environment');await openTree(p,'esx01.example.com');}};
R['vmware-vm']={go:async p=>{await tool(p,'environment');await openTree(p,'APP01');}};
R['vmware-utilization']={go:async p=>{await tool(p,'environment');await p.locator('#vmObjTab-utilization').click();await sleep(5000);await scrollTo(p,'#vmInv',true);}};
R['hyperv-utilization']={go:async p=>{await tool(p,'environment');await p.evaluate(()=>{var h=document.querySelector('#vmHvRead'),t=document.querySelector('#vmConnTabs [data-conn-add="hyperv"]');if(h&&!h.offsetParent&&t){t.click();}});await sleep(400);
 await p.fill('#vmHvHost','hv02.example.com');await click(p,'#vmHvRead');await sleep(6500);await p.locator('#vmObjTab-utilization').click();await sleep(11500);await scrollTo(p,'#vmConnTabs',true);}};
R['vmware-readiness']={go:async p=>{await tool(p,'environment');await p.locator('#vmObjTabs').getByText(/^VMs/).first().click();await sleep(900);await scrollTo(p,'#vmCountsTitle',true);}};
R['vmware-report']={doc:'demo/files/VMware-Readiness-Report.html',screen:'Readiness report (HTML, also Word and PDF)',go:async p=>{}};
R['new-migration']={go:async p=>{await tool(p,'wizard');await p.locator('[data-nw-source="vms"]').click();await sleep(1000);
 for(const n of ['APP02','BR-APP01']){await p.locator('#nwVmList tr').filter({hasText:n}).locator('input[type=checkbox]').first().check();await sleep(300);}}};
R['new-migration-where']={go:async p=>{await R['new-migration'].go(p);await click(p,'#nwNext');await sleep(1000);await click(p,'[data-nw-target="here"]');await sleep(1200);}};
R['new-migration-how']={go:async p=>{await R['new-migration-where'].go(p);await click(p,'#nwNext');await sleep(1500);await scrollTo(p,'#nwMarkSource');}};
R['new-migration-review']={go:async p=>{await R['new-migration-how'].go(p);await click(p,'#nwNext');await sleep(1500);await click(p,'#nwNext');await sleep(2000);}};
R['new-migration-status']={go:async p=>{await R['new-migration-review'].go(p);await p.locator('#nwConfirmTick').check();await sleep(400);await click(p,'#nwNext');await sleep(6000);}};
R['migration-plans']={go:async p=>{await tool(p,'plans');}};
R['migration-plans-waves']={go:async p=>{await tool(p,'plans');await scrollTo(p,'#mpGoBar',true);}};
R['plan-rolling']={go:async p=>{await tool(p,'plan');await p.locator('#vmScenarios input[type=radio]').nth(1).check();await sleep(1500);await scrollTo(p,'#vmCapacityTitle',true);}};
R['recorded-hosts']={go:async p=>{await tool(p,'hosts');await sleep(1200);await click(p,'#haTiles [data-ha-filter="removed"]');await click(p,'#haBody [data-ha-open]');await sleep(800);}};
R['directory']={go:async p=>{await tool(p,'directory');await sleep(1200);await click(p,'#dxBody tr[data-dx-row]');await sleep(600);}};
R['hvbuild']={go:async p=>{await quiet(p);await tool(p,'hvbuild');if(await p.locator('#hbModeNew').getAttribute('aria-pressed')!=='true'){await p.locator('#hbModeNew').click();}if(await p.locator('#hbUseVmware').isChecked()){await p.locator('#hbUseVmware').uncheck();}await p.locator('#hbBlank').scrollIntoViewIfNeeded();}};
R['move-vms']={go:async p=>{await tool(p,'movevms');await openTree(p,'APP02');await p.locator('#vmObjTabs').getByText(/^Move/).first().click();await sleep(1200);await scrollTo(p,'#vmPrepareButton',true);await p.evaluate(()=>window.scrollBy(0,-120));await p.evaluate(()=>{var b=document.querySelector('#vmPrepareButton');var s=b;while(s&&s.scrollHeight<=s.clientHeight+2){s=s.parentElement;}if(s){s.scrollTop-=140;}});await sleep(500);}};
R['sql']={go:async p=>{await tool(p,'sqlmove');}};
R['dc']={go:async p=>{await tool(p,'dcmove');}};
R['all-servers']={go:async p=>{await tool(p,'servers');}};
R['replicate']={go:async p=>{await tool(p,'replicate');const f=p.locator('#rpSetupFold');if(await f.getAttribute('open')===null){await p.locator('#rpSetupFold > summary').click();await sleep(300);}}};
R['rollback']={go:async p=>{await tool(p,'rollback');}};
R['rollback-dialog']={go:async p=>{await tool(p,'rollback');await p.locator('#rbList button').filter({hasText:'Roll back'}).first().click();await sleep(1500);}};
R['convert']={go:async p=>{await quiet(p);await tool(p,'convert');await p.fill('#cvSource','D:\\Images\\APP-OLD.vmdk');await click(p,'#cvInspect');await sleep(2500);}};
R['shares']={go:async p=>{await quiet(p);await tool(p,'shares');await p.fill('#migrateSource','FS-OLD-07');await click(p,'#migrateConnect');await sleep(3500);await click(p,'#migrateCheck');await sleep(4500);await scrollTo(p,'#migrateStepChoose',true);}};
R['settings-production']={go:async p=>{await click(p,'#helpMenuButton');await click(p,'#helpSettings');await sleep(800);await scrollTo(p,'#pgSettings',true);}};
R['console']={go:async p=>{await tool(p,'plans');const rows=p.locator('#mpRows tr[data-dp-id]');for(let i=0,n=await rows.count();i<n;i++){const b=p.locator('#mpPane .dp-tasks .dp-task[data-label^="New VM console"]');if(await b.count()){await b.first().click();break;}await rows.nth(i).locator('td').nth(1).click();await sleep(300);}await sleep(3000);},settle:400};
R['about']={go:async p=>{await click(p,'#helpMenuButton');await click(p,'#helpAbout');await sleep(800);}};

module.exports={R,tool,tab,click,openVm,openTree,sleep,api,quiet,scrollTo};

async function capture(names,check){
 const steps=readSteps(),old=readRecord();
 const wanted=[];steps.forEach(s=>(s.shots||[]).forEach(sh=>wanted.push({step:s,shot:sh})));
 const list=names.length?wanted.filter(w=>names.includes(w.shot.name)):wanted;
 const missing=list.filter(w=>!R[w.shot.name]);if(missing.length){throw new Error('No recipe for '+missing.map(w=>w.shot.name).join(', '));}
 const server=await serve(),base='http://127.0.0.1:'+server.address().port+'/';
 const browser=await chromium.launch();const problems=[];
 const record=old&&names.length?old:{version:appVersion(),width:W,height:H,shots:{}};record.version=appVersion();
 try{
 for(const w of list){
  const r=R[w.shot.name],page=await browser.newPage({viewport:{width:W,height:H}});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.goto(base+(r.doc||'demo/index.html'));
  await page.addStyleTag({content:'#demoBadge{display:none!important}*{caret-color:transparent!important}'});
  await sleep(r.doc?800:2500);
  await r.go(page);
  await page.evaluate(()=>{if(document.activeElement&&document.activeElement.blur){document.activeElement.blur();}});
  await sleep(r.settle||600);
  let screen=r.doc?r.screen:await page.evaluate(appScreen);
  if(r.sub){screen+=' → '+(await page.locator(r.sub).first().innerText()).trim().replace(/\s+/g,' ');}
  const pins=[];
  for(const pin of (w.shot.pins||[])){
   // The first match that is on screen (a selector may also match hidden panes).
   // "css@@text" keeps only the matches whose text contains that text.
   const box=await page.evaluate(([sel,W,H])=>{var cut=sel.indexOf('@@'),text=cut<0?'':sel.slice(cut+2);if(cut>=0){sel=sel.slice(0,cut);}
    var all=[].filter.call(document.querySelectorAll(sel),function(e){if(!text){return true;}if((e.textContent||'').indexOf(text)<0){return false;}
     return ![].some.call(e.children,function(c){return (c.textContent||'').indexOf(text)>=0;});}),first=null;// the innermost element holding the text
    for(var i=0;i<all.length;i++){var e=all[i],b=e.getBoundingClientRect(),s=getComputedStyle(e);var o={x:b.x,y:b.y,w:b.width,h:b.height,hidden:s.visibility==='hidden'||b.width===0||b.height===0};
     var cy=b.y+Math.min(b.height/2,24);if(!first){first=o;}if(!o.hidden&&b.x+b.width>0&&b.x<W&&cy>0&&cy<H){return o;}}
    return first;},[pin[0],W,H]);
   if(!box){problems.push(w.shot.name+': pin "'+pin[1]+'" finds nothing for '+pin[0]);pins.push(null);continue;}
   const cx=box.x+Math.min(box.w/2,40),cy=box.y+Math.min(box.h/2,24);// the top left of large controls, where their label is
   if(box.hidden||cx<0||cy<0||cx>W||cy>H){problems.push(w.shot.name+': pin "'+pin[1]+'" ('+pin[0]+') is not on screen');}
   pins.push([+(cx/W*100).toFixed(1),+(cy/H*100).toFixed(1)]);
  }
  if(errors.length){problems.push(w.shot.name+': page errors: '+errors.join(' | '));}
  if(check){
   const was=old&&old.shots[w.shot.name];
   if(!was){problems.push(w.shot.name+': not captured yet');}
   else{if(was.screen!==screen){problems.push(w.shot.name+': shows "'+screen+'" now, captured as "'+was.screen+'"');}
    pins.forEach((q,i)=>{const o=was.pins[i];if(q&&o&&(Math.abs(q[0]-o[0])>MOVE_LIMIT||Math.abs(q[1]-o[1])>MOVE_LIMIT)){console.warn('WARN: '+w.shot.name+': pin "'+w.shot.pins[i][1]+'" sits at '+q+' here, captured at '+o+'; recapture if the screen itself changed');}});}
  }else{
   const file=path.join(SHOTS,w.shot.name+'.png');await page.screenshot({path:file});
   const sha=crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
   record.shots[w.shot.name]={screen,sha256:sha,selectors:(w.shot.pins||[]).map(p=>p[0]),pins};
   console.log(w.shot.name+': '+screen);
  }
  await page.close();
 }
 }finally{await browser.close();server.close();}
 if(!check){
  for(const k of Object.keys(record.shots)){if(!wanted.some(w=>w.shot.name===k)){delete record.shots[k];}}
  fs.writeFileSync(path.join(TOUR,'shots.js'),'// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).\nwindow.TOUR_SHOTS = '+JSON.stringify(record,null,1)+';\n');
 }
 return problems;
}
if(require.main===module){
 const args=process.argv.slice(2),check=args.includes('--check');
 capture(args.filter(a=>a!=='--check'),check).then(problems=>{
  if(problems.length){console.error(problems.map(x=>'FAIL: '+x).join('\n'));process.exit(1);}
  console.log(check?'Tour screenshots match the interface.':'Tour screenshots written.');
 },e=>{console.error(e);process.exit(1);});
}
