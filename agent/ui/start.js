function demoState(){return {Volume:62,Brightness:78,CPU:14,RAM:36,App:'Code',Media:true,Title:'Midnight Session',Artist:'Studio Mix',Playing:true,Duration:314,Position:117,Mix:[{Name:'Music',Volume:62},{Name:'Browser',Volume:45}]}}
function eventFromPC(m){
 switch(m.Type){
 case 'profiles':profiles=m.List||[];break;
 case 'ready':if(!profiles.length)welcome();else{selectHost(m.ID);host=m.Host||'';let cached=read('deck-'+hostID,null);if(cached){deck=cached;render()}else welcome('Verbindung wird aufgebaut …')}break;
 case 'hello':demo=false;online=false;host=m.Host;selectHost(m.ID);state={};closeModal();break;
 case 'layout':deck=m.Data;rev=m.Rev;store('deck-'+hostID,deck);render();break;
 case 'state':online=true;stamp=m.Stamp;if(mode!=='deck'&&!dialogName)render();setState(m.Data);break;
 case 'offline':if(demo)break;online=false;stamp='';if(mode==='deck')displayState();else if(!dialogName)welcome('Offline');break;
 case 'failure':online=false;demo=false;stamp='';if(!dialogName)welcome(m.Error);else toast(m.Error);break;
 case 'result':if(!m.OK)toast({stale:'Verbindung wird aufgebaut …',busy:'PC beschäftigt',denied:'Nicht freigegeben',disabled:'Eingabe im PC-Editor freigeben'}[m.Error]||'Aktion nicht verfügbar');break;
 case 'note':toast(m.Text);break
 }}
document.body.dataset.theme=theme;document.documentElement.lang=lang;
timer=read('timer',0);if(timer<Date.now())timer=0;
if(pc)startEditor();else if(native){welcome();native.ready()}else action('demo');
