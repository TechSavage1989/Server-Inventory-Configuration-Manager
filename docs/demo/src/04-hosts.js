/* Recorded hosts (host archive, rule 124): every host and cluster the demo's
   reads list, plus a fictional ESXi host removed from vCenter last week and
   rebuilt since, still recorded and usable in Build Hyper-V hosts, and a
   recorded Hyper-V host that can be drafted from too.
   Fictional names and addresses only. */
(function(){
'use strict';
var X=window.__DEMO_INTERNAL__,D=X.D,on=X.on,ok=X.ok,bad=X.bad,clone=X.clone,now=X.now,iso=X.iso;
var records=null,deleted={};
function mac(n,p){return '00:50:56:a1:0'+n+':0'+p;}
function hostRecord(h,server,serverType,lastSeen,firstSeen,status,why){
 var d=h.details||{},nics=d.physicalNics||[],vlans=[];(d.vmkernel||[]).forEach(function(k){if(k.vlan&&vlans.indexOf(k.vlan)<0){vlans.push(k.vlan);}});
 var key='vsphere|'+server+'|host|'+h.name;
 return {sum:{key:key,kind:'host',platform:serverType==='Hyper-V host'?'hyperv':'vsphere',server:server,serverType:serverType,datacenter:h.datacenter,cluster:h.cluster||'',name:h.name,status:status,why:why||'',firstSeen:firstSeen,lastSeen:lastSeen,serverRead:iso(now()-3600000),managementIp:d.managementIp||'',model:[h.vendor,h.model].filter(Boolean).join(' '),serial:d.serialNumber||'',version:h.version||'',cpu:h.cpuModel||'',memoryBytes:h.memoryBytes||0,nics:nics.length,macs:nics.map(function(n){return n.mac;}),vlans:vlans,datastores:1,vms:h.vmCount||0,buildable:serverType!=='Hyper-V host'&&nics.length>0},
  rec:{schema:1,key:key,kind:'host',platform:'vsphere',server:server,serverType:serverType,datacenter:h.datacenter,cluster:h.cluster||'',name:h.name,firstSeen:firstSeen,lastSeen:lastSeen,readBy:'EXAMPLE\\svc-migrate',host:h,datastores:(D.inventory.datastores||[]).filter(function(s){return (s.hosts||[]).indexOf(h.name)>=0;}),networks:[]}};
}
function build(){
 var list=[],inv=D.inventory,first=iso(now()-9*86400000),read=iso(now()-3600000);
 (inv.hosts||[]).forEach(function(h){list.push(hostRecord(h,inv.server,inv.serverType||'vCenter Server',read,first,'present'));});
 var gone=clone((inv.hosts||[])[2]||(inv.hosts||[])[0]);gone.name='esx04.example.com';gone.vmCount=0;
 if(gone.details){gone.details.managementIp='192.0.2.24';gone.details.serialNumber='DEMO-SN-0004';(gone.details.physicalNics||[]).forEach(function(n,i){n.mac=mac(4,i);});(gone.details.vmkernel||[]).forEach(function(k,i){if(i===0){k.ip='192.0.2.24';}});}
 var seen=iso(now()-6*86400000);
 list.push(hostRecord(gone,inv.server,inv.serverType||'vCenter Server',seen,first,'removed','Not listed by the read of '+inv.server+' on '+read.slice(0,16).replace('T',' ')+'; last seen '+seen.slice(0,16).replace('T',' ')+'.'));
 var hosts=list.filter(function(r){return r.sum.cluster==='Production';}).map(function(r){return r.sum.name;});
 list.push({sum:{key:'vsphere|'+inv.server+'|cluster|DC1|Production',kind:'cluster',platform:'vsphere',server:inv.server,serverType:inv.serverType||'vCenter Server',datacenter:'DC1',cluster:'Production',name:'Production',status:'present',firstSeen:first,lastSeen:read,nics:0,datastores:2,vms:12,members:hosts,buildable:false},rec:{schema:1,kind:'cluster',platform:'vsphere',server:inv.server,name:'Production',firstSeen:first,lastSeen:read,members:hosts,datastores:[],networks:[]}});
 list.push({sum:{key:'hyperv|hv-host01.example.com|host|hv-host01',kind:'host',platform:'hyperv',server:'hv-host01.example.com',serverType:'Hyper-V host',cluster:'HVCLU01',name:'HV-HOST01',status:'present',firstSeen:iso(now()-2*86400000),lastSeen:iso(now()-7200000),managementIp:'192.0.2.32/24',model:'Example Systems R750',nics:0,datastores:1,vms:5,buildable:true},rec:{schema:1,kind:'host',platform:'hyperv',server:'hv-host01.example.com',serverType:'Hyper-V host',name:'HV-HOST01',firstSeen:iso(now()-2*86400000),lastSeen:iso(now()-7200000),host:{name:'HV-HOST01',cluster:'HVCLU01'},datastores:[],networks:[]}});
 return list;
}
function all(){if(!records){records=build();}return records.filter(function(r){return !deleted[r.sum.key];});}
function find(key){return all().filter(function(r){return r.sum.key===key;})[0];}
on('/api/hostarchive',function(q){
 if(q.method==='GET'){var key=q.query.get('key');if(key){var r=find(key);return r?ok({record:r.rec}):bad('A recorded host was not found; it may have been deleted.');}return ok({records:all().map(function(r){return r.sum;}),serial:1});}
 var d=q.data;
 if(d.action==='scan'){return ok({records:all().map(function(r){return r.sum;}),serial:1});}
 if(d.action==='delete'){var r2=find(d.key);if(!r2){return bad('A recorded host was not found; it may have been deleted.');}if(String(d.confirm||'').toLowerCase()!==r2.sum.name.toLowerCase()){return bad('Confirm deleting the record of '+r2.sum.name+' first.');}deleted[d.key]=true;return ok({records:all().map(function(r){return r.sum;}),serial:1});}
 return bad('Unknown action.');
});
// Build Hyper-V hosts drafts from recorded hosts: the demo's own plan, with
// a node per picked host (a removed host takes a copy of a drafted node).
X.archiveDraft=function(draft,d){
 var picked=(d.archive||[]).map(find).filter(Boolean);
 if(!picked.length){return 'A recorded host was not found; it may have been deleted.';}
 if(picked.some(function(r){return r.sum.platform==='hyperv';})){
  if(picked.some(function(r){return r.sum.platform!=='hyperv';})){return 'Choose recorded Hyper-V hosts only.';}
  draft.noVmware=true;draft.source=picked[0].sum.server;draft.layouts=[];draft.sizing=[];
  var tpl=clone(draft.nodes[0]);draft.nodes=picked.map(function(r){var n=clone(tpl);n.esxi='';n.later=false;n.name=r.sum.name;n.managementIp=r.sum.managementIp||'';return n;});
  draft.cluster.enabled=picked.length>1;draft.name=picked.length>1?'HVCLU01':picked[0].sum.name;
  draft.notes=['Each virtual switch the recorded hosts had is drafted as a SET switch with the same name. Tick each switch\'s adapters after Read nodes.','Drafted from the host archive: what '+picked[0].sum.server+' reported for these hosts when it last listed them. Every value can be changed.'];
  return '';
 }
 var names=picked.map(function(r){return r.sum.name;}),template=draft.nodes.filter(function(n){return n.esxi;})[0];
 var nodes=[];names.forEach(function(name){var n=draft.nodes.filter(function(x){return x.esxi===name;})[0];if(!n&&template){n=clone(template);n.esxi=name;n.name='';}if(n){nodes.push(n);}});
 draft.nodes=nodes.concat(draft.nodes.filter(function(n){return n.existingHost;}));
 if(d.host){draft.cluster.enabled=false;draft.cluster.name='';draft.name=d.host;draft.sourceCluster='';}
 draft.notes=(draft.notes||[]).concat(['Drafted from the host archive: what '+picked[0].sum.server+' reported for these hosts when it last listed them. Every value can be changed.']);
 return '';
};
})();
