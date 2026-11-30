/* Switches and storage array (Build Hyper-V hosts): one fictional switch and
   one fictional ME5 array. Connecting asks to trust the key first; the array
   preview lists the steps in the array's order and Approve runs them. Read
   only on the switch: nothing here pretends to change a switch. */
(function(){
'use strict';
var X=window.__DEMO_INTERNAL__,on=X.on,ok=X.ok,bad=X.bad,now=X.now,iso=X.iso,hhmmss=X.hhmmss;
var NC={switchVendors:[{id:'procurve',label:'HPE Aruba ProCurve / ArubaOS-Switch'},{id:'aoscx',label:'HPE Aruba AOS-CX'},{id:'ios',label:'Cisco IOS / IOS-XE'},{id:'os10',label:'Dell EMC SmartFabric OS10'},{id:'junos',label:'Juniper Junos'}],
 arrayVendors:[{id:'me',label:'Dell PowerVault ME4 / ME5',ready:true},{id:'nimble',label:'HPE Nimble / Alletra 5000 and 6000',ready:false},{id:'powerstore',label:'Dell PowerStore',ready:false},{id:'pure',label:'Pure Storage FlashArray',ready:false}],
 switches:[{host:'core-sw1.example.com',vendor:'procurve',user:'manager',label:'HPE Aruba ProCurve / ArubaOS-Switch',saved:true,readAt:iso(now()-600000),ports:52,macs:118,lldp:6}],arrays:[],log:[]};
var joined={};
function log(t){NC.log.push(hhmmss(now())+'  '+t);if(NC.log.length>100){NC.log.shift();}}
log('Switch core-sw1.example.com: 52 ports, 118 MAC entries, 6 LLDP neighbours');
function st(extra){var o={state:NC};if(extra){for(var k in extra){o[k]=extra[k];}}return o;}
on(/^\/api\/(netconn|san)\/state$/,function(){return ok(st());});
on('/api/netconn/connect',function(q){var d=q.data;if(!d.host){return bad('Type the switch address.',st());}if(!d.hostKey){return bad('The SSH host key of '+d.host+' is not trusted yet.',st({trust:'SHA256:3m0Zr1vK8xGdemoFingerprintOnly'}));}
 NC.switches=NC.switches.filter(function(s){return s.host!==d.host;}).concat([{host:d.host,vendor:d.vendor,user:d.user||'manager',label:(NC.switchVendors.filter(function(v){return v.id===d.vendor;})[0]||{}).label,saved:true,readAt:iso(now()),ports:28,macs:64,lldp:4}]);log('Switch '+d.host+': 28 ports, 64 MAC entries, 4 LLDP neighbours');return ok(st());});
on('/api/netconn/read',function(q){NC.switches.forEach(function(s){if(s.host===q.data.host){s.readAt=iso(now());}});log('Read switch '+q.data.host+' again');return ok(st());});
on(/^\/api\/(netconn|san)\/forget$/,function(q){NC.switches=NC.switches.filter(function(s){return s.host!==q.data.host;});NC.arrays=NC.arrays.filter(function(a){return a.host!==q.data.host;});log('Forgot '+q.data.host+' and its password');return ok(st());});
on(/^\/api\/san\/(connect|read)$/,function(q){var d=q.data;if(!d.host){return bad('Type the array address.',st());}if(!d.thumbprint&&!NC.arrays.some(function(a){return a.host===d.host;})){return bad('The array\'s certificate is not trusted by this computer.',st({trust:'7A:31:C2:09:5E:DE:40:11:9B:6F:2D:83:00:AA:14:3C:58:E2:91:0D:B7:66:4F:21:C9:85:3E:7B:12:D0:6A:F4'}));}
 NC.arrays=NC.arrays.filter(function(a){return a.host!==d.host;}).concat([{host:d.host,vendor:'me',user:d.user||'manage',label:'Dell PowerVault ME4 / ME5',saved:true,readAt:iso(now()),system:'ME5-01',model:'ME5024',hosts:1,groups:1,volumes:3}]);log('Array '+d.host+': 1 hosts, 1 host groups, 3 volumes, 3 mappings');return ok(st());});
on('/api/san/apply',function(q){var d=q.data,parts=String(d.target||'').split(' on '),node=parts[0],array=parts[1]||'';
 if(!d.hash){var steps=joined[d.target]?[]:[{kind:'host',text:'Create host '+node+' with initiator iqn.1991-05.com.microsoft:'+node.toLowerCase(),command:'create host initiators iqn.1991-05.com.microsoft:'+node.toLowerCase()+' '+node},
   {kind:'nickname',text:'Name initiator iqn.1991-05.com.microsoft:'+node.toLowerCase()+' '+node+'-1',command:'set initiator id iqn.1991-05.com.microsoft:'+node.toLowerCase()+' nickname '+node+'-1'},
   {kind:'map',text:'Map volume CSV01 to host '+node+' as LUN 1, read-write, ports A0,A1,B0,B1',command:'map volume access read-write lun 1 ports A0,A1,B0,B1 initiator '+node+'.* CSV01'},
   {kind:'map',text:'Map volume CSV02 to host '+node+' as LUN 2, read-write, ports A0,A1,B0,B1',command:'map volume access read-write lun 2 ports A0,A1,B0,B1 initiator '+node+'.* CSV02'},
   {kind:'map',text:'Map volume Witness to host '+node+' as LUN 0, read-write, ports A0,A1,B0,B1',command:'map volume access read-write lun 0 ports A0,A1,B0,B1 initiator '+node+'.* Witness'},
   {kind:'group',text:'Add host '+node+' to host group HVCLUS01',command:'add host-group-members hosts '+node+' HVCLUS01'}];
  log('Previewed '+steps.length+' step(s) on '+array+' for '+node);return ok(st({preview:{array:array,node:node,req:{node:node},steps:steps,hash:'demo-'+steps.length,at:iso(now())}}));}
 if(String(d.confirm||'').toLowerCase()!==node.toLowerCase()){return bad('Confirm with the node\'s name, '+node+'.',st());}
 joined[d.target]=true;log(array+': ran 6 steps for '+node+'; '+node+' sees the same 3 volumes as the existing nodes');return ok(st({done:[1,2,3,4,5,6]}));});
})();
