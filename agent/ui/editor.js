let token='',info={},dirty=false,section='key',undoStack=[],dropAt=null,qrTime=0,qrCode='',qrImg='',ip='',savedJSON='',newPassword=null;
const kinds={hotkey:'Tastenkürzel',open:'Programm / Datei / Ordner',link:'URL',text:'Text',script:'Skript',sound:'Soundboard · WAV',media:'Medien',system:'System',folder:'Ordner / Profil',macro:'Makro',obs:'OBS',youtube:'YouTube',timer:'Timer',special:'Werkzeug'};
const choices={system:'lock sleep task desktop settings audio network files terminal calculator notes screenshot browser',media:'play next prev stop rewind forward mute mic',special:'pad mixer media favorites pick recent search remote cough',youtube:'play rewind forward next captions theater fullscreen faster slower copy mute chapterPrev chapterNext'};
const fields={hotkey:'CTRL+SHIFT+B',text:'Text',open:'C:\\…',link:'https://',script:'C:\\…\\script.ps1',macro:'mail;wait/500;calendar',obs:'record · stream · pause · marker · replay · scene/Name',timer:'300'};
const convert=m=>Object.fromEntriesSafe(Object.keys(m).map(k=>[k,t(m[k])]));
const generated=prefix=>prefix+Date.now().toString(36)+Math.random().toString(36).slice(2,7);
async function api(Op,extra={}){
 let res=await fetch('/api',{method:'POST',headers:{'X-DevDeck':token,'Content-Type':'application/json'},body:JSON.stringify(Object.assign({Op},extra))});
 if(!res.ok)throw new Error((await res.text()).slice(0,160));return res.json()
}
function badEditor(){root.innerHTML='<div class="closeup"><h2>DevDeck Studio</h2><br><p>'+tr('Starte DevDeck erneut über das Startmenü.')+'</p></div>'}
async function startEditor(){
 token=location.hash.substring(1)||sessionStorage.getItem('dd-session')||'';history.replaceState(null,'','/');sessionStorage.setItem('dd-session',token);
 try{info=await api('load')}catch(e){badEditor();return}
 host=info.Host;deck=info.Deck;state=info.State;online=true;rev=info.Rev;savedJSON=JSON.stringify(deck);pageID=read('page-','home');ip=info.IPs[0];render();
 if(!Object.keys(info.Devices).length&&sessionStorage.getItem('seen')!=='1'){sessionStorage.setItem('seen','1');pairPC()}
 window.addEventListener('beforeunload',e=>{if(dirty){e.preventDefault();e.returnValue=''}});
 async function poll(){
 try{
 let m=await api('status');if(!online){online=true;toast('Verbunden')}
 if(m.Rev!==rev&&!dirty){const n=await api('load');deck=n.Deck;rev=n.Rev;savedJSON=JSON.stringify(deck);render()}
 if(m.Drop!==info.Drop&&m.Drop&&dropAt){let at=dropAt;dropAt=null;assignPath(at,m.Drop)}
 if(dialogName==='devices'&&JSON.stringify(m.Devices)!==JSON.stringify(info.Devices)){
 if(Object.keys(m.Devices).length>Object.keys(info.Devices).length){qrTime=0;qrCode='';qrImg='';toast('Verbunden')}
 info=m;pairPC()
 }
 info=m;setState(m.State);if($('connections'))$('connections').textContent=String(Object.values(m.Devices).filter(x=>x.Online).length)
 }catch(e){online=false;if($('host'))$('host').textContent=t('Offline')}
 setTimeout(poll,1600)
 }poll()
}
function checkpoint(){undoStack.push({deck:clone(deck),pageID,selected});if(undoStack.length>24)undoStack.shift();dirty=true;saveMark()}
function saveMark(){if($('savebtn')){$('savebtn').disabled=!dirty;$('savebtn').querySelector('span').textContent=t(dirty?'Speichern':'Gespeichert')}}
function emptyKey(){return {ID:generated('k'),Label:t('Neue Taste'),Tone:'mint',Icon:'zap',Kind:'hotkey',Value:'CTRL+S',Hold:false,Span:'1'}}
function choose(i){
 if(i>=page().Keys.length){checkpoint();page().Keys.push(emptyKey());i=page().Keys.length-1}
 selected=i;section='key';render()
}
function field(name,id,value,extra=''){return '<label>'+tr(name)+'<input type="text" id="'+id+'" value="'+esc(value)+'" '+extra+'></label>'}
function setupKey(k){
 let menu=null;
 if(k.Kind==='folder')menu=Object.fromEntriesSafe(deck.Pages.map(p=>[p.ID,p.Name]));
 if(choices[k.Kind])menu=Object.fromEntriesSafe(choices[k.Kind].split(' ').map(x=>[x,x]));
 return '<div class="row gap" style="align-items:flex-end"><div class="grow">'+field('Name','label',k.Label,'maxlength="55"')+'</div>'+ib('icon',k.Icon,'Symbol','soft')+'</div><div class="palette">'+tones.map(x=>'<button data-act="color:'+x+'" class="swatch '+(x===k.Tone?'selected':'')+'" title="'+x+'" style="background:var(--'+x+')"></button>').join('')+'</div><label>'+tr('Aktion')+sel('kind',convert(kinds),k.Kind)+'</label><label>'+tr('Wert')+(menu?sel('value',menu,k.Value):'<textarea spellcheck="false" id="value" placeholder="'+esc(fields[k.Kind]||'')+'">'+esc(k.Value)+'</textarea>')+'</label>'+
 (['script','open','sound'].includes(k.Kind)&&info.Platform==='windows'?'<div class="row gap">'+btn('pickpath','Datei','folder-open','soft grow')+btn('dropfile','Ablegen','mouse-pointer-2','soft grow')+'</div>':'')+
 (k.Kind==='macro'?'<p>'+tr('Schritte mit Semikolon trennen. wait/500 wartet 500 ms. if/code prüft die aktive App.')+'</p>'+sel('step',Object.fromEntriesSafe([['',t('Schritt hinzufügen')]].concat(all().filter(x=>!['macro','timer','special','folder'].includes(x.Kind)).map(x=>[x.ID,t(x.Label)+' · '+x.ID]))),''):'')+
 (k.Kind==='script'?'<p class="warn">'+tr('Nur vertrauenswürdige lokale Skripte verwenden.')+'</p>':'')+
 '<label>'+tr('Größe')+sel('size',{'1':'1 × 1','2':'2 × 1','4':'2 × 2'},k.Span)+'</label>'+chk('hold','Gedrückt halten',k.Hold)+'<div class="row between"><small class="mono truncate">'+esc(k.ID)+'</small>'+ib('copykey','copy','Kopieren')+ib('deletekey','trash-2','Entfernen','warn')+'</div>'
}
function setupPage(p){
 const grid=n=>Object.fromEntriesSafe(Array.from({length:n-2},(_,i)=>[String(i+3),String(i+3)]));
 return field('Profilname','pname',p.Name,'maxlength="44"')+'<div class="row gap"><label class="grow">'+tr('Spalten')+sel('cols',grid(8),String(p.Cols))+'</label><label class="grow">'+tr('Zeilen')+sel('rows',grid(6),String(p.Rows))+'</label>'+ib('icon',p.Icon,'Symbol','soft')+'</div>'+field('Automatik','autoapp',p.Auto,'placeholder="code, devenv"')+'<p>'+tr('Prozessnamen durch Kommas trennen.')+'</p><hr>'+btn('newpage','Neues Profil','plus','soft full')+btn('copypage','Profil kopieren','copy','full')+btn('delpage','Profil löschen','trash-2','warn full')+'<hr>'+btn('export','JSON exportieren','download','full')+btn('import','JSON importieren','upload','full')+'<input type="file" accept=".json" id="importfile" hidden>'+btn('factory','Vorlagen laden','rotate-ccw','full')
}
function setupAgent(){
 return '<p class="note">'+tr('Nur für eigene Geräte im privaten Netz freigeben.')+'</p>'+chk('allowInput','Touchpad + Tastatur',deck.Input)+chk('allowObs','OBS WebSocket · 4455',deck.Obs)+'<label>'+tr('OBS-Passwort')+'<input type="password" id="password" autocomplete="off" placeholder="'+(info.HasPassword?'••••••••':'')+'"></label>'+chk('allowYT','YouTube · Native Messaging',deck.YouTube)+'<p>'+tr('Für YouTube die Erweiterung aus dem Projekt installieren.')+'</p><hr>'+btn('devices','Computer','qr-code','full soft')+btn('settings','Einstellungen','settings-2','full')+btn('quit','Agent beenden','power','warn full')+'<hr><small>DevDeck · '+esc(info.Version)+' · '+esc(info.Platform)+'<br>WSS · 8765 &nbsp; / &nbsp; Studio · 8766</small>'
}
function editor(){
 let p=page(),k=p.Keys[selected],body;
 if(section==='key'&&!k)body='<h2>'+tr(p.Name)+'</h2><p style="margin:8px 0 15px">'+tr('Wähle eine Taste zum Bearbeiten. Ziehe Tasten zum Sortieren oder lege eine URL darauf ab.')+'</p>'+btn('addkey','Neue Taste','plus','soft full')+'<hr><div class="row between"><span class="eyebrow">'+tr('Profile')+'</span><span class="badge">'+p.Cols+' × '+p.Rows+'</span></div>'+deck.Pages.map(x=>btn('page:'+x.ID,x.Name,x.Icon,'listbtn '+(x.ID===p.ID?'active':''))).join('');else body=section==='page'?setupPage(p):section==='agent'?setupAgent():setupKey(k);
 $('editor').innerHTML='<div class="edithead row between"><div class="word">Studio</div><div class="row gap"><span class="badge" id="connections">'+Object.values(info.Devices).filter(x=>x.Online).length+'</span>'+btn('devices','Koppeln','qr-code','solid')+'</div></div><div class="editbody"><div class="subnav">'+[['key','Taste'],['page','Profil'],['agent','Agent']].map(x=>btn('section:'+x[0],x[1],'',section===x[0]?'active':'')).join('')+'</div>'+body+'</div><div class="editfoot row gap">'+ib('undo','undo-2','Rückgängig','soft')+'<button id="savebtn" data-act="save" class="grow solid">'+ic('check')+'<span></span></button></div>';
 saveMark();
 function edit(id,obj,attr,cb=()=>{},val=e=>e.target.value){
 let el=$(id);if(!el)return;let old=false;
 el.oninput=e=>{if(!old){checkpoint();old=true}obj[attr]=val(e);if(el.tagName==='SELECT'||el.type==='checkbox')cb();else{let button=document.querySelector('.key.selected span');if(id==='label'&&button)button.textContent=obj.Label}};
 el.onblur=()=>old=false;
 }
 if(section==='key'&&k){
 edit('label',k,'Label');edit('kind',k,'Kind',()=>{k.Value=k.Kind==='folder'?deck.Pages[0].ID:choices[k.Kind]?choices[k.Kind].split(' ')[0]:k.Kind==='hotkey'?'CTRL+S':k.Kind==='timer'?'300':'';if(k.Kind==='script')k.Hold=true;render()});
 edit('value',k,'Value',()=>{if(k.Kind==='system'&&['lock','sleep'].includes(k.Value)||k.Kind==='open'&&/\.(ps1|cmd|bat|sh|js|vbs|wsf|hta)$/i.test(k.Value)){k.Hold=true;render()}});edit('size',k,'Span',render);edit('hold',k,'Hold',render,e=>e.target.checked);
 if(k.Kind==='script'||k.Kind==='system'&&['lock','sleep'].includes(k.Value))$('hold').disabled=true;
 if($('step'))$('step').onchange=e=>{if(e.target.value){checkpoint();k.Value+=(k.Value?';':'')+e.target.value;editor()}}
 }else if(section==='page'){
 edit('pname',p,'Name');edit('autoapp',p,'Auto');edit('cols',p,'Cols',render,e=>+e.target.value);edit('rows',p,'Rows',render,e=>+e.target.value);
 $('importfile').onchange=e=>{const f=e.target.files[0];if(!f||f.size>1500000)return;const reader=new FileReader();reader.onload=()=>{try{let d=JSON.parse(reader.result);if(!Array.isArray(d.Pages)||!d.Pages.length||!d.Pages.every(p=>Array.isArray(p.Keys)&&p.Keys.every(k=>k&&typeof k.Label==='string'&&tones.includes(k.Tone))&&Number.isInteger(p.Cols)&&Number.isInteger(p.Rows)&&p.Rows<=6&&p.Cols<=8))throw Error();review(d)}catch(x){toast('Ungültiges Profil')}};reader.readAsText(f)}
 }else if(section==='agent'){
 ['Input','Obs','YouTube'].forEach((a,i)=>edit(['allowInput','allowObs','allowYT'][i],deck,a,()=>{},e=>e.target.checked));
 $('password').value=newPassword||'';$('password').oninput=e=>{newPassword=e.target.value;dirty=true;saveMark()}
 }
}
function review(d){
 d.Input=false;d.Obs=false;d.YouTube=false;
 let paths=[].concat(...d.Pages.map(p=>p.Keys)).map(k=>'<div class="entry"><div style="overflow-wrap:anywhere;white-space:pre-wrap"><b>'+esc(k.Label)+'</b> · '+esc(k.Kind)+'<br><small>'+esc(k.Value)+'</small></div></div>').join('');
 modal('review','Import','<p class="warn">'+tr('Alle Belegungen prüfen. Beim Speichern werden die bisherigen Profile ersetzt.')+'</p><hr>'+paths+btn('importyes','Übernehmen','check','solid full'),true);
 $('dialog').querySelector('[data-act=importyes]').onclick=()=>{checkpoint();deck=d;pageID=d.Pages[0].ID;selected=-1;closeModal();render()}
}
function assignPath(at,path){
 let p=deck.Pages.find(x=>x.ID===at.page),k=p&&p.Keys.find(x=>x.ID===at.key);if(!k)return;
 checkpoint();k.Value=path;k.Label=path.split(/[\\/]/).filter(Boolean).pop().slice(0,40);k.Icon='folder-open';if(k.Kind!=='script'&&k.Kind!=='sound')k.Kind='open';if(/\.(ps1|cmd|bat|sh|js|vbs|wsf|hta)$/i.test(path))k.Hold=true;render()
}
function bindEditorDrag(){
 let from=-1;document.querySelectorAll('.key').forEach(el=>{
 let i=+el.dataset.index;
 el.ondragstart=e=>{from=i;e.dataTransfer.setData('text/plain',page().Keys[i].Label);e.dataTransfer.effectAllowed='move'};
 el.ondragend=()=>from=-1;
 el.ondragover=e=>{e.preventDefault();el.classList.add('over')};el.ondragleave=()=>el.classList.remove('over');
 el.ondrop=e=>{e.preventDefault();el.classList.remove('over');let p=page();
 if(from>=0){checkpoint();let source=p.Keys.splice(from,1)[0];selected=Math.min(i,p.Keys.length);p.Keys.splice(selected,0,source);from=-1;section='key';render();return}
 let text=(e.dataTransfer.getData('text/uri-list')||e.dataTransfer.getData('text/plain')).split('\n').filter(l=>!l.startsWith('#'))[0]||'';
 if(e.dataTransfer.files.length){choose(i);if(info.Platform==='windows'){editorAction('dropfile','');toast('Datei in das Windows-Fenster ziehen')}else toast('Vollständigen Pfad eintragen');return}
 if(/^https?:\/\//i.test(text)){choose(i);checkpoint();let k=page().Keys[selected];k.Value=text.trim();k.Kind='link';k.Icon='globe';k.Label=new URL(text).hostname;render()}
 else if(/^([A-Za-z]:[\\/]|\/)/.test(text)){choose(i);assignPath({page:p.ID,key:p.Keys[selected].ID},text)}
 }
 })
}
async function performSave(){
 if(info.Rev&&rev!==info.Rev){toast('Neu laden · Profil geändert');return}
 try{
 let newRev=await api('save',{Deck:deck,Password:newPassword||'',ChangePassword:newPassword!==null,Rev:rev});
 rev=info.Rev=newRev;dirty=false;newPassword=null;savedJSON=JSON.stringify(deck);render();toast('Gespeichert')
 }catch(e){toast(t('Prüfe die Belegung')+' · '+e.message)}
}
function pairPC(){
 let html='<div class="row gap"><div class="grow"><h3>'+esc(host)+'</h3><p>'+tr('IP des PCs im selben WLAN auswählen.')+'</p></div></div>'+sel('ip',Object.fromEntriesSafe(info.IPs.map(x=>[x,x==='127.0.0.1'?'USB · ADB 127.0.0.1':x+' · LAN'])),ip)+'<div id="showqr"></div>'+btn('qr','QR-Code erstellen','qr-code','solid full')+'<hr><div class="eyebrow">'+tr('Computer')+' · '+tr('Geräte')+'</div>'+
 (Object.keys(info.Devices).map(id=>{let d=info.Devices[id];return '<div class="entry"><div><b><i class="statusdot '+(d.Online?'':'bad')+'"></i>'+esc(d.Name)+'</b><br><small>'+esc(d.Since)+'</small></div>'+ib('revoke:'+id,'unlink','Widerrufen','warn soft')+'</div>'}).join('')||'<p style="margin-top:8px">'+tr('Noch keine Geräte')+'</p>');
 modal('devices','Koppeln',html);$('ip').onchange=()=>{ip=$('ip').value;qrTime=0;api('cancel');showQR()};showQR();let tick=setInterval(showQR,1000);dispose=()=>clearInterval(tick)
}
function showQR(){if(!$('showqr'))return;let secs=Math.ceil((qrTime-Date.now())/1000);if(secs<1){$('showqr').innerHTML='';qrCode='';qrImg='';return}
 if(!$('qrtime'))$('showqr').innerHTML='<img class="qr" src="data:image/png;base64,'+qrImg+'" alt="QR"><div class="row between"><span class="mono accent" id="qrtime"></span>'+btn('copycode','Code kopieren','copy')+ib('qrdelete','x','Abbrechen')+'</div>';
 $('qrtime').textContent=fmt(secs)
}
function editorAction(a,v){
 let p=page(),k=p.Keys[selected];
 switch(a){
 case 'slot':choose(+v);break;
 case 'run':{let pg=deck.Pages.find(x=>x.Keys.some(k=>k.ID===v));if(pg){closeModal();pageID=pg.ID;choose(pg.Keys.findIndex(k=>k.ID===v))}break}
 case 'section':section=v;editor();break;
 case 'addkey':if(p.Keys.length>=p.Cols*p.Rows){section='page';editor();toast('Raster vergrößern')}else choose(p.Keys.length);break;
 case 'save':performSave();break;
 case 'undo':if(undoStack.length){let s=undoStack.pop();pageID=s.pageID;selected=s.selected;deck=s.deck;dirty=JSON.stringify(deck)!==savedJSON||newPassword!==null;render()}break;
 case 'copykey':if(p.Keys.length>=p.Rows*p.Cols){toast('Raster vergrößern');break}checkpoint();p.Keys.push(Object.assign(clone(k),{ID:generated('k')}));selected=p.Keys.length-1;render();break;
 case 'deletekey':checkpoint();p.Keys.splice(selected,1);selected=-1;render();break;
 case 'color':checkpoint();k.Tone=v;render();break;
 case 'icon':modal('icon','Symbol','<div class="icons">'+Object.keys(ICONS).map(n=>ib('sym:'+n,n,n,'soft')).join('')+'</div>',true);break;
 case 'sym':checkpoint();(section==='page'?p:k).Icon=v;closeModal();render();break;
 case 'newpage':case 'copypage':{
 checkpoint();let x=a==='newpage'?{Name:t('Neues Profil'),Icon:'grid-2x2',Auto:'',Rows:3,Cols:5,Keys:[]}:clone(p);x.ID=generated('p');x.Auto='';x.Keys.forEach(k=>k.ID=generated('k'));if(a!=='newpage')x.Name+=' 2';deck.Pages.push(x);goPage(x.ID);break}
 case 'delpage':if(deck.Pages.length<=1)break;checkpoint();deck.Pages.splice(deck.Pages.indexOf(p),1);goPage(deck.Pages[0].ID);break;
 case 'pickpath':case 'dropfile':dropAt={page:p.ID,key:k.ID};api(a==='pickpath'?'pick':'drop').catch(()=>toast('Offline'));break;
 case 'export':{let link=document.createElement('a');link.download='DevDeck-Profile.json';link.href=URL.createObjectURL(new Blob([JSON.stringify(deck,null,2)],{type:'application/json'}));link.click();setTimeout(()=>URL.revokeObjectURL(link.href),1000);break}
 case 'import':$('importfile').click();break;
 case 'factory':api('defaults').then(review);break;
 case 'devices':pairPC();break;
 case 'qr':api('qr',{IP:ip}).then(q=>{qrImg=q.QR;qrCode=q.Code;qrTime=Date.now()+q.Seconds*1000;$('showqr').innerHTML='';showQR()}).catch(()=>toast('Offline'));break;
 case 'qrdelete':api('cancel');qrTime=0;showQR();break;
 case 'copycode':navigator.clipboard.writeText(qrCode).then(()=>toast('Kopiert')).catch(()=>toast('Aktion nicht verfügbar'));break;
 case 'revoke':api('revoke',{ID:v}).then(()=>{delete info.Devices[v];pairPC()});break;
 case 'quit':modal('quit','Agent beenden',btn('exit','Agent beenden','power','soft warn full'));break;
 case 'exit':api('exit').then(()=>{dirty=false;closeModal();badEditor()});break;
 case 'pin':toast('Automatik direkt am Android-Gerät einstellen');break;
 case 'mute':case 'media':case 'exportVideo':toast('Bedienung am Android-Gerät');break;
 default:return false
 }return true
}
