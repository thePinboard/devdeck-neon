'use strict';
const $=id=>document.getElementById(id),root=$('root'),native=window.DevDeck,pc=!native&&location.protocol!=='file:'&&!location.search.includes('preview')&&location.hostname==='127.0.0.1'&&location.port==='8766';
const esc=x=>String(x==null?'':x).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const store=(k,v)=>{try{localStorage.setItem('dd.'+k,JSON.stringify(v))}catch(e){}},read=(k,d)=>{try{let x=localStorage.getItem('dd.'+k);return x===null?d:JSON.parse(x)}catch(e){return d}};
const clone=x=>JSON.parse(JSON.stringify(x)),clip=(v,a,b)=>Math.max(a,Math.min(v,b)),tones=['mint','blue','violet','cyan','amber','rose','grey'];
let lang=read('language',navigator.language.split('-')[0]);if(!LANGS[lang])lang='de';
function t(k){return (WORDS[lang]&&WORDS[lang][k])||(lang==='de'?k:WORDS.en[k])||k}
function tr(k){return esc(t(k))}
function ic(n,cl=''){return '<svg class="'+cl+'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'+(ICONS[n]||ICONS.square)+'</svg>'}
function btn(act,label,icon='',cl='',title=''){return '<button type="button" class="'+cl+'" data-act="'+esc(act)+'" title="'+tr(title||label)+'" aria-label="'+tr(title||label)+'">'+(icon?ic(icon):'')+(label?'<span>'+tr(label)+'</span>':'')+'</button>'}
const ib=(act,icon,label,cl='')=>btn(act,'',icon,'ib '+cl,label);
function options(m,v){return Object.keys(m).map(id=>'<option value="'+esc(id)+'" '+(id===v?'selected':'')+'>'+esc(m[id])+'</option>').join('')}
function sel(id,map,val){return '<select id="'+id+'">'+options(map,val)+'</select>'}
function chk(id,text,on){return '<label class="entry"><span>'+tr(text)+'</span><input type="checkbox" id="'+id+'" '+(on?'checked':'')+'></label>'}
let timerToast;function toast(k){$('snack').hidden=false;$('snack').textContent=t(k);clearTimeout(timerToast);timerToast=setTimeout(()=>$('snack').hidden=true,2900)}
let dialogName='',dispose=null;
function closeModal(){if(dispose)dispose();dispose=null;dialogName='';$('overlay').hidden=true;$('dialog').innerHTML=''}
function modal(name,label,html,wide=false){closeModal();dialogName=name;$('overlay').hidden=false;$('dialog').className=wide?'wide':'';$('dialog').innerHTML='<div class="modaltop row between gap"><h2 class="truncate">'+tr(label)+'</h2>'+ib('close','x','Schließen')+'</div><div class="modalbody">'+html+'</div>'}
function back(){if(dialogName){closeModal();return true}if(historyPages.length){goPage(historyPages.pop());return true}if(demo&&native){demo=false;welcome();return true}return false}
let state={},online=false,demo=false,deck=clone(DEFAULTS),rev=0,host='',hostID='',lastApp='',lastMedia=false,stamp='',mode='start',selected=-1,pageID='home',historyPages=[],profiles=[],pinned=read('pin',true),theme=read('theme','terminal'),timer=0,editing={},changedAt={},welcomeError='',lastTap=0;
const settings=()=>read('prefs-'+hostID,{map:{},fav:[],recent:[],count:{}});let pref=settings();
function remember(){store('prefs-'+hostID,pref)}
function page(){return deck.Pages.find(p=>p.ID===pageID)||deck.Pages[0]}
function all(){return [].concat(...deck.Pages.map(p=>p.Keys))}
function byID(id){return all().find(k=>k.ID===id)}
function showLabel(k){return k.custom?esc(k.Label):tr(k.Label)}
function effective(k){if(pc||!k)return k;const m=pref.map[k.ID]||{};return Object.assign({},byID(m.Action)||k,m,{Slot:k.ID,custom:!!m.Label})}
function goPage(id,manual=false){if(!deck.Pages.some(p=>p.ID===id))return;pageID=id;selected=-1;if(manual){historyPages=[];lastApp=state.App}store('page-'+hostID,id);render()}
function selectHost(id){hostID=id;pref=settings();historyPages=[];pageID=read('page-'+id,'home');lastApp=''}
function send(c){if(!online||pc||demo){toast(demo?'Vorschau · Keine PC-Aktion':'Offline');return false}if(native){native.send(JSON.stringify(Object.assign({V:1,Rev:rev,Stamp:stamp},c)));return true}return false}
function buzz(){if(native&&read('buzz',true))native.feedback(read('sound',false));else if(native&&read('sound',false))native.click()}
function use(k){pref.recent=[k.ID].concat(pref.recent.filter(x=>x!==k.ID)).slice(0,20);pref.count[k.ID]=(pref.count[k.ID]||0)+1;remember()}
function fire(k,held=false){
 if(!k)return;
 if(k.Hold&&!held){toast('Zum Bestätigen gedrückt halten');return}
 if(k.Kind==='folder'){historyPages.push(page().ID);goPage(k.Value);closeModal();return}
 if(k.Kind==='special'){action(k.Value);return}
 if(k.Kind==='timer'){timer=Date.now()+Number(k.Value)*1000;store('timer',timer);showTimer();return}
 if(k.Kind==='youtube'&&!state.YouTube&&!demo){toast('YouTube-Erweiterung verbinden');return}
 if(k.Kind==='obs'&&!state.OBS&&!demo){toast('OBS-Verbindung prüfen');return}
 if(send({Type:'trigger',ID:k.ID,Hold:held})){buzz();use(k);if(dialogName==='list')closeModal()}
}
const brand='<img class="ddmark" src="logo.png" alt=""><div class="grow"><div class="word">Dev<i>Deck</i></div>';
function welcome(err=''){
 mode='welcome';closeModal();welcomeError=err;
 root.innerHTML='<section class="welcome"><div class="intro"><div class="row identity">'+brand+'</div>'+ib("settings","settings-2","Einstellungen","soft")+'</div><h1>'+tr('Dein PC. Ein Fingertipp.')+'</h1><p>'+tr('Öffne DevDeck Studio auf dem PC. Verbinde beide Geräte mit demselben Heimnetz und scanne den QR-Code.')+'</p>'+(err?'<p class="warn">'+tr(err)+'</p>':'')+btn("scan","QR-Code scannen","scan-line","solid full")+'<div class="row between">'+btn("devices",profiles.length?"Computer":"Code eingeben","monitor","soft")+btn("demo","Vorschau","layout-grid")+'</div></div><div class="showcase" aria-hidden="true">'+['gamepad-2','mic','briefcase-business','terminal','','play','scissors','sun','code-xml'].map((n,i)=>'<div style="color:var(--'+tones[i%6]+')">'+(n?ic(n):'<img src="logo.png" alt="">')+'</div>').join('')+'</div></section>'
}
function rail(id,icon,name,tone){return '<div class="lane col" id="lane-'+id+'" style="--tone:var(--'+tone+')">'+ib(id==='volume'?'mute':'lightInfo',icon,name)+'<div class="fader" role="slider" tabindex="0" aria-label="'+tr(name)+'" aria-orientation="vertical" aria-valuemin="0" aria-valuemax="100" data-fader="'+id+'"><div class="fill"></div></div><div class="pct">–</div><small>'+tr(name)+'</small></div>'}
function keyHTML(slot,i){
 let k=effective(slot);if(!k)return '<button class="key empty" data-index="'+i+'" data-act="slot:'+i+'">'+ic('plus')+'</button>';
 let fav=pref.fav.includes(k.ID),local=['folder','special','timer'].includes(k.Kind),marker=k.Hold?'hand':fav?'star':k.Kind==='macro'?'layers':k.Kind==='folder'?'corner-up-right':'';
 return '<button class="key '+(local?'local ':'')+(pc&&selected===i?'selected':'')+'" data-index="'+i+'" data-slot="'+('0'+(i+1)).slice(-2)+'" data-key="'+esc(k.ID)+'" data-act="slot:'+i+'" '+(pc?'draggable="true"':'')+' style="--tone:var(--'+(tones.includes(k.Tone)?k.Tone:'mint')+');'+(k.Span==='2'||k.Span==='4'?'grid-column:span 2;':'')+(k.Span==='4'?'grid-row:span 2;':'')+'" title="'+esc(k.Label)+'">'+ic(k.Icon,'mainic')+'<span>'+showLabel(k)+'</span>'+(marker?'<i class="'+(k.Hold?'holdic':'')+'">'+ic(marker)+'</i>':'')+'</button>'
}
function render(){
 mode='deck';let p=page();pageID=p.ID;
 let w=innerWidth,h=innerHeight,portrait=!pc&&w<=640&&h>w,cols=portrait?Math.min(p.Cols,w<350?2:w<530?3:4):Math.min(p.Cols,Math.max(3,Math.floor(((pc?w-316:w)-(w>890?150:110))/82)));
 let size=p.Keys.reduce((z,k)=>z+(Number(k.Span)||1),0),rows=Math.max(p.Rows,Math.ceil(size/cols)),cells=p.Keys.map(keyHTML).join('');
 if(pc){for(let i=p.Keys.length;i<p.Keys.length+Math.max(0,p.Cols*p.Rows-size);i++)cells+=keyHTML(null,i)}
 const jog=['pr','dv'].includes(p.ID);
 const d='<div id="deck" class="deck '+(pc?'editing':'')+'"><header class="topbar"><button class="brand" data-act="devices">'+brand+'<div class="linkstate truncate" id="host"></div></div></button><div class="stats" id="stats"></div><div class="mini" id="mini" hidden></div><div class="actions"><div id="clock" hidden></div>'+ib('search','search','Suchen')+(pc?'':ib('favorites','star','Favoriten','minor'))+ib('settings','settings-2','Einstellungen','soft')+'</div></header><div class="gridwrap"><div class="col grow"><div class="scroll grow" id="scroller"><div id="keys" class="keys" style="--rows:'+rows+';--cols:'+cols+';--minh:'+(rows*(h<=420?56:portrait?74:h<600?68:83))+'px">'+cells+'</div></div>'+(jog?'<div class="row gap"><div class="jog grow" id="jog"><b>‹‹ &nbsp; JOG / SHUTTLE &nbsp; ››</b></div>'+btn('exportVideo','Export','external-link','soft')+'</div>':'')+'</div><aside class="rail">'+rail('volume','volume-2','Lautstärke','mint')+rail('brightness','sun','Helligkeit','amber')+'</aside></div><footer class="nav">'+ib(historyPages.length?'back':'profiles',historyPages.length?'arrow-left':'layout-grid','Profile','soft')+'<div class="tabs hidebar" id="tabs">'+deck.Pages.map(o=>btn('page:'+o.ID,o.Name,o.Icon,'profile '+(p.ID===o.ID?'chosen':''))).join('')+'</div><div class="sep"></div>'+ib('pin',pinned?'pin':'scan-eye',pinned?'Profil fixiert':'Automatik',pinned?'':'active')+(pc?ib('devices','qr-code','Koppeln','solid'):ib('more','ellipsis','Mehr','soft'))+'</footer></div>';
 root.innerHTML=pc?'<div class="pcmain">'+d+'<aside class="editor col" id="editor"></aside></div>':d;
 const chosen=document.querySelector('.tabs .chosen');if(chosen)$('tabs').scrollLeft=Math.max(0,chosen.offsetLeft-$('tabs').offsetLeft-$('tabs').clientWidth/2+chosen.offsetWidth/2);
 if(pc)editor();bindKeys();bindRails();if(jog&&!pc)bindJog();displayState();updateTimer()
}
function fmt(v){v=Math.floor(Math.max(0,Number(v)||0));return (v>=3600?Math.floor(v/3600)+':':'')+('0'+Math.floor(v/60)%60).slice(-2)+':'+('0'+v%60).slice(-2)}
function setState(s){
 state=s||{};let app=(state.App||'').toLowerCase();
 if(!pc&&!pinned&&app&&lastApp!==app&&mode==='deck'&&!dialogName&&!dragging){
 lastApp=app;let m=deck.Pages.find(p=>p.Auto.toLowerCase().split(',').some(a=>a.trim()&&app.replace(/\.exe$/,'')===a.trim().replace(/\.exe$/,'')));
 if(m&&m.ID!==pageID){goPage(m.ID);return}}
 if(mode==='deck')displayState()
}
let dragging='',localLevels={};
function displayState(){
 if(!$('deck'))return;
 $('deck').classList.toggle('offline',!online&&!pc&&!demo);
 $('host').innerHTML='<i class="statusdot '+(demo?'demo':online||pc?'':'bad')+'"></i>'+esc(demo?t('Vorschau'):pc?host:online?host:t('Offline')+' · '+host);
 const s=state;
 $('stats').hidden=!!s.Media;
 $('stats').innerHTML=(s.App?'<span class="chip truncate">'+esc(s.App)+'</span>':'')+['CPU','RAM','GPU'].filter(k=>s[k]>=0).map(k=>'<span>'+k+' <b>'+Math.round(s[k])+'%</b></span>').join('')+(s.OBS?'<span class="truncate '+(s.Record?'warn':'accent')+'">OBS '+(s.Record?'● REC':esc(s.Scene))+'</span>':'');
 $('mini').hidden=!s.Media;
 if(s.Media){
 let ratio=s.Duration?clip(100*s.Position/s.Duration,0,100):0;
 let html='<button data-act="media" class="track grow">'+(s.Cover&&/^[A-Za-z0-9+/=]+$/.test(s.Cover)?'<img alt="" style="width:32px;height:32px;border-radius:6px;margin-right:8px" src="data:image/jpeg;base64,'+s.Cover+'">':ic(s.YouTube?'youtube':'audio-lines'))+'<div class="grow"><b class="truncate">'+esc(s.Title||s.Source||t('Medien'))+'</b><small class="truncate">'+esc(s.Artist||s.Source||'')+(s.Duration?' · '+fmt(s.Position)+' / '+fmt(s.Duration):'')+'</small></div></button>'+ib('media:'+(s.YouTube?'rewind':'prev'),s.YouTube?'rotate-ccw':'skip-back','Zurück')+ib('media:play',s.Playing?'pause':'play','Play / Pause','play sm')+ib('media:next','skip-forward','Weiter')+'<div class="progress" style="width:'+ratio+'%"></div>';
 if($('mini').dataset.html!==html){$('mini').innerHTML=html;$('mini').dataset.html=html}}
 for(let id of ['volume','brightness']){
 let n=id==='volume'?s.Volume:s.Brightness;
 if(id===dragging||Date.now()-changedAt[id]<2100)n=localLevels[id];level(id,n);
 if(id==='volume'){$('lane-volume').querySelector('button').innerHTML=ic(s.Mute?'volume-x':'volume-2');$('lane-volume').querySelector('button').classList.toggle('active',!!s.Mute)}}
 document.querySelectorAll('.key[data-key]').forEach(el=>{
 let k=byID(el.dataset.key);if(!k)return;
 let v=k.Value,active=k.Kind==='media'&&(v==='mute'&&s.Mute||v==='mic'&&s.Mic||v==='play'&&s.Playing)||k.Kind==='obs'&&(v==='record'&&s.Record||v==='stream'&&s.Stream);
 el.classList.toggle('on',!!active);
 if(k.Kind==='media'&&(v==='mic'||v==='play')){let n=v==='mic'?(s.Mic?'mic-off':'mic'):(s.Playing?'pause':'play');if(el.dataset.i!==n){el.querySelector('svg').outerHTML=ic(n,'mainic');el.dataset.i=n}}
 });
 if(dialogName==='media'&&$('seek')&&!$('seek').matches(':active')){$('seek').max=Math.max(1,s.Duration||0);$('seek').value=s.Position||0;$('elapsed').textContent=fmt(s.Position)+' / '+fmt(s.Duration);$('mediaTitle').textContent=s.Title||s.Source||t('Medien');$('bigPlay').innerHTML=ic(s.Playing?'pause':'play')}
}
function level(id,n){let lane=$('lane-'+id);if(!lane)return;let val=Number.isFinite(n)&&n>=0;lane.classList.toggle('no',!val);lane.querySelector('.fill').style.height=clip(val?n:0,0,100)+'%';lane.querySelector('.pct').textContent=val?Math.round(n)+'%':'–';lane.querySelector('.fader').setAttribute('aria-valuenow',val?n:0)}
function changeLevel(id,n){
 if(pc)return;
 localLevels[id]=n;changedAt[id]=Date.now();level(id,n);
 if(demo){state[id==='volume'?'Volume':'Brightness']=n;return}send({Type:'slider',Key:id,Value:n})
}
function bindRails(){document.querySelectorAll('[data-fader]').forEach(el=>{
 let id=el.dataset.fader,prev=0;
 const move=(e,final)=>{let r=el.getBoundingClientRect(),v=clip(Math.round((r.bottom-e.clientY)*100/r.height),0,100);level(id,v);localLevels[id]=v;if(final||Date.now()-prev>(id==='volume'?110:350)){prev=Date.now();changeLevel(id,v)}};
 el.onpointerdown=e=>{if(pc)return;if(el.parentElement.classList.contains('no')){toast('Auf diesem PC nicht verfügbar');return}if(!online&&!demo){toast('Offline');return}e.preventDefault();el.setPointerCapture(e.pointerId);dragging=id;move(e,false)};
 el.onpointermove=e=>{if(dragging===id&&el.hasPointerCapture(e.pointerId))move(e,false)};
 el.onpointerup=e=>{if(dragging===id){move(e,true);dragging=''}};
 el.onpointercancel=el.onlostpointercapture=()=>{if(dragging===id)dragging=''};
 el.onkeydown=e=>{if(e.key==='ArrowUp'||e.key==='ArrowDown')changeLevel(id,clip(Number(el.getAttribute('aria-valuenow'))+(e.key==='ArrowUp'?5:-5),0,100))};
})}
let blockClick=0;
function bindKeys(){
 if(pc){bindEditorDrag();return}
 document.querySelectorAll('.key').forEach(el=>{
 let press,x,y,k,cough=false;
 function stop(){if(cough){cough=false;el.classList.remove('on');send({Type:'cough',Key:'up',ID:k.ID});blockClick=Date.now()+450}clearTimeout(press);el.classList.remove('holding')}
 el.onpointerdown=e=>{
 k=effective(page().Keys[Number(el.dataset.index)]);x=e.clientX;y=e.clientY;
 if(k.Hold){el.classList.add('holding');send({Type:'arm',ID:k.ID})}
 if(k.Kind==='special'&&k.Value==='cough'){cough=send({Type:'cough',Key:'down',ID:k.ID});if(cough){el.classList.add('on');el.setPointerCapture(e.pointerId)}return}
 press=setTimeout(()=>{stop();blockClick=Date.now()+480;buzz();if(k.Hold){fire(k,true)}else customize(k.Slot)},k.Hold?780:540)};
 el.onpointermove=e=>{if(Math.abs(e.clientX-x)+Math.abs(e.clientY-y)>15)stop()};
 el.onpointerup=el.onpointercancel=el.onpointerleave=stop;
 el.oncontextmenu=e=>e.preventDefault()
 })
}
function bindJog(){
 let el=$('jog'),pos=0,down=false,loop=0,last=0;
 const jog=x=>{if(Date.now()-last<65)return;last=Date.now();send({Type:'jog',Key:x>0?'right':'left'})};
 el.onpointerdown=e=>{pos=e.clientX;down=true;el.setPointerCapture(e.pointerId);const r=el.getBoundingClientRect(),d=(pos-r.left)/r.width;if(d<.14||d>.86)loop=setInterval(()=>jog(d-.5),98)};
 el.onpointermove=e=>{if(down&&Math.abs(e.clientX-pos)>10){jog(e.clientX-pos);pos=e.clientX}};
 el.onpointerup=el.onpointercancel=()=>{down=false;clearInterval(loop)}
}
function settingsModal(){
 let palettes={terminal:['Terminal','#140c25','#83ff69'],slate:['Graphite','#1a222f','#66e8bf'],neon:['Neon','#241935','#c19bff'],paper:['Paper','#fff','#077657'],amber:['Amber','#24221f','#ffd27c'],black:['OLED','#000','#eee']};
 modal('settings','Einstellungen','<div class="eyebrow">'+tr('Design')+'</div><div class="themegrid">'+Object.keys(palettes).map(id=>'<button class="'+(id===theme?'chosen':'')+'" data-act="theme:'+id+'" style="background:'+palettes[id][1]+';color:'+palettes[id][2]+'">'+palettes[id][0]+'</button>').join('')+'</div><label>'+tr('Sprache')+sel('lang',LANGS,lang)+'</label>'+(pc?'':chk('auto','Automatik',!pinned)+chk('buzz','Haptik',read('buzz',true))+chk('sound','Klickton',read('sound',false))+chk('awake','Display aktiv',read('awake',true))+chk('dim','Nach 3 Minuten dimmen',read('dim',true))+chk('unlock','Gerätesperre verwenden',read('unlock',false)))+'<hr>'+btn('devices','Computer','monitor','full soft')+'<div class="entry"><small>DevDeck · 1.1.0</small>'+btn('licenses','Lizenzen','file-text')+'</div>');
 $('lang').onchange=e=>{lang=e.target.value;document.documentElement.lang=lang;store('language',lang);if(mode==='deck')render();else welcome();settingsModal()};
 if(!pc)['auto','buzz','sound','awake','dim','unlock'].forEach(id=>$(id).onchange=e=>{let v=e.target.checked;if(id==='auto'){pinned=!v;store('pin',pinned);if(mode==='deck')render()}else{store(id,v);if(native)native.pref(id,v)}})
}
function devices(){
 if(pc){pairPC();return}
 modal('devices','Computer',(profiles||[]).map((p,i)=>'<div class="entry"><button class="grow listbtn" data-act="host:'+i+'">'+ic('monitor')+'<span class="truncate">'+esc(p.Name)+' · '+esc(p.IP)+'</span></button>'+ib('wake:'+i,'power','Wake-on-LAN')+ib('forget:'+i,'trash-2','Entfernen','warn')+'</div>').join('')+'<div style="margin-top:14px">'+btn('scan','QR-Code scannen','qr-code','solid full')+'</div><hr><label>'+tr('Code eingeben')+'<textarea id="code" spellcheck="false" placeholder="DD1|…"></textarea></label>'+btn('connect','Verbinden','link','soft full')+'<hr>'+btn('demo','Vorschau','layout-grid','full'))
}
function list(name){
 let ks=all(),ids=pref.fav;
 if(name==='recent')ids=pref.recent;
 if(name!=='search')ks=ids.map(byID).filter(Boolean);
 let header=name==='search'?'<input id="query" placeholder="'+tr('Suchen')+' …">':'';
 if(name==='favorites'){let top=Object.keys(pref.count).filter(id=>!pref.fav.includes(id)&&byID(id)).sort((a,b)=>pref.count[b]-pref.count[a]).slice(0,4);if(top.length){header+='<div class="eyebrow">'+tr('Häufig benutzt')+'</div>'+top.map(id=>'<div class="row">'+btn('run:'+id,byID(id).Label,byID(id).Icon,'listbtn grow')+'<span class="badge">'+pref.count[id]+'</span>'+ib('fav:'+id,'star','Favoriten')+'</div>').join('')+'<hr>'}}
 if(name==='favorites'&&ks.length===0)header+='<p>'+tr('Taste gedrückt halten, um sie als Favorit zu speichern.')+'</p>';
 modal('list',name==='search'?'Suchen':name==='recent'?'Zuletzt':'Favoriten',header+'<div id="results"></div>');
 const draw=(s='')=>{$('results').innerHTML=ks.filter(k=>(t(k.Label)+' '+k.Label+' '+k.ID).toLowerCase().includes(s.toLowerCase())).map(k=>'<div class="row gap"><button class="listbtn grow" data-act="run:'+esc(k.ID)+'">'+ic(k.Icon)+'<span class="truncate">'+tr(k.Label)+'</span><small>'+tr(deck.Pages.find(p=>p.Keys.includes(k)).Name)+'</small></button>'+(pc?'':ib('fav:'+k.ID,'star','Favoriten',pref.fav.includes(k.ID)?'active':''))+'</div>').join('')};
 draw();if($('query')){$('query').oninput=e=>draw(e.target.value);$('query').focus()}
}
function customize(id){
 let k=effective(byID(id));if(!k)return;
 const library={};for(let a of all())library[a.ID]=t(a.Label)+' · '+a.ID;
 const slots={};page().Keys.forEach(a=>slots[a.ID]=t(a.Label));
 modal('custom','Taste bearbeiten','<label>'+tr('Name')+'<input type="text" maxlength="40" id="newName" value="'+esc(k.custom?k.Label:t(k.Label))+'"></label><label>'+tr('Aktion')+sel('assign',library,k.ID)+'</label><label>'+tr('Verschieben')+sel('swap',slots,id)+'</label><div class="row gap"><div class="grow">'+sel('newColor',Object.fromEntriesSafe(tones.map(z=>[z,z])),k.Tone)+'</div><div class="grow">'+sel('newIcon',Object.fromEntriesSafe(Object.keys(ICONS).map(z=>[z,z])),k.Icon)+'</div></div><div class="row gap">'+ib('fav:'+k.ID,'star','Favoriten',pref.fav.includes(k.ID)?'active soft':'soft')+ib('reset:'+id,'rotate-ccw','Zurücksetzen','soft')+btn('applykey','Speichern','check','solid grow')+'</div>');
 $('assign').onchange=()=>{let x=byID($('assign').value);$('newName').value=t(x.Label);$('newIcon').value=x.Icon;$('newColor').value=x.Tone};
 $('dialog').querySelector('[data-act=applykey]').onclick=()=>{
 let other=$('swap').value;store('undo-'+hostID,clone(pref));
 let custom={Action:$('assign').value,Label:$('newName').value||k.Label,Tone:$('newColor').value,Icon:$('newIcon').value};
 if(other!==id){pref.map[id]=pref.map[other]||{Action:other};pref.map[other]=custom}else pref.map[id]=custom;
 remember();closeModal();render()}
}
Object.fromEntriesSafe=a=>{let o=Object.create(null);a.forEach(k=>o[k[0]]=k[1]);return o};
function mediaDialog(){
 let s=state;
 modal('media','Medien','<div class="row gap">'+(s.Cover&&/^[A-Za-z0-9+/=]+$/.test(s.Cover)?'<img alt="" style="width:32px;height:32px;border-radius:6px;margin-right:8px" src="data:image/jpeg;base64,'+s.Cover+'">':ic(s.YouTube?'youtube':'audio-lines'))+'<div class="grow"><h3 id="mediaTitle" class="truncate">'+esc(s.Title||s.Source||t('Medien'))+'</h3><small>'+esc(s.Artist||'')+'</small></div><span class="mono" id="elapsed"></span></div><input id="seek" type="range" min="0" step="1" '+(s.Duration?'':'disabled')+'><div class="row between">'+ib('media:prev','skip-back','Vorheriger')+ib('media:rewind','rotate-ccw','−10 s')+'<button id="bigPlay" class="solid ib" data-act="media:play">'+ic(s.Playing?'pause':'play')+'</button>'+ib('media:forward','rotate-cw','+10 s')+ib('media:next','skip-forward','Weiter')+'</div><hr>'+(s.Players&&s.Players.length?sel('source',Object.fromEntriesSafe(s.Players.map((x,i)=>[i,x])),String(s.Players.indexOf(s.Source))):'')+'<div class="row gap">'+btn('mixer','Audiomixer','sliders-vertical','soft grow')+btn('page:video','YouTube','youtube','soft grow')+'</div>');
 $('seek').onchange=e=>send({Type:state.YouTube?'youtube':'media',Key:'seek',Value:+e.target.value});if($('source'))$('source').onchange=e=>send({Type:'source',X:+e.target.value});displayState()
}
function mixer(){
 modal('mixer','Audiomixer',(state.Mix||[]).map((m,i)=>'<label class="entry">'+esc(m.Name)+'<b id="mx'+i+'">'+m.Volume+'%</b></label><input type="range" min="0" max="100" data-mix="'+i+'" value="'+m.Volume+'">').join('')+(!(state.Mix||[]).length?'<p>'+tr('Keine Audiositzungen')+'</p>':'')+'<hr>'+btn('run:sys1','Audioausgang','headphones','soft full'));
 document.querySelectorAll('[data-mix]').forEach(el=>{el.oninput=()=>$('mx'+el.dataset.mix).textContent=el.value+'%';el.onchange=()=>send({Type:'mix',X:+el.dataset.mix,Value:+el.value})})
}
function pad(){
 if(!deck.Input&&!demo){toast('Eingabe im PC-Editor freigeben');return}
 modal('pad','Touchpad','<div class="pad" id="pad">'+ic('mouse-pointer-2')+'</div><div class="row gap" style="margin:9px 0">'+btn('mouse:left','L','','soft grow')+ib('mouse:up','chevron-up','Scroll','soft')+ib('mouse:down','chevron-down','Scroll','soft')+btn('mouse:right','R','','soft grow')+'</div><div class="row gap"><input class="grow" id="type" maxlength="250" placeholder="'+tr('Text')+'">'+ib('type','send','Text','solid')+ib('key:BACKSPACE','delete','Backspace','soft')+ib('key:ENTER','corner-down-left','Enter','soft')+'</div>');
 let d=$('pad'),pt=null;
 d.onpointerdown=e=>{d.setPointerCapture(e.pointerId);pt=[e.clientX,e.clientY,Date.now(),Date.now()]};
 d.onpointermove=e=>{if(pt&&Date.now()-pt[2]>=28){let x=Math.round((e.clientX-pt[0])*1.9),y=Math.round((e.clientY-pt[1])*1.9);if(x||y){send({Type:'input',Key:'move',X:x,Y:y});pt=[e.clientX,e.clientY,Date.now(),0]}}};
 d.onpointerup=()=>{if(pt&&Date.now()-pt[3]<260)action('mouse:left');pt=null};d.onpointercancel=()=>pt=null
}
function showTimer(){modal('timer','Timer','<div class="bigtime" id="countdown"></div><div class="row between gap">'+[5,15,45,60].map(n=>btn('minutes:'+n,n+' min','','soft grow')).join('')+'</div><hr>'+btn('stopTimer','Stopp','square','full warn'));updateTimer()}
function updateTimer(){let left=Math.ceil((timer-Date.now())/1000);if(timer&&left<=0){toast('Zeit abgelaufen');buzz();timer=0;store('timer',0)}
 if($('clock')){$('clock').hidden=!timer;$('clock').innerHTML=timer?btn('timer',fmt(left),'','accent mono'):''}
 if($('countdown'))$('countdown').textContent=fmt(timer?left:0)}
function action(raw){
 const i=raw.indexOf(':'),a=i<0?raw:raw.slice(0,i),v=i<0?'':raw.slice(i+1);
 if(pc&&editorAction(a,v))return;
 switch(a){
 case 'close':closeModal();break;case 'back':back();break;
 case 'page':closeModal();goPage(v,true);break;
 case 'profiles':modal('profiles','Profile',deck.Pages.map(p=>btn('page:'+p.ID,p.Name,p.Icon,'listbtn '+(pageID===p.ID?'active':''))).join(''));break;
 case 'slot':if(Date.now()>blockClick)fire(effective(page().Keys[+v]));break;
 case 'run':{let k=byID(v);if(!k)return;if(k.Hold){closeModal();goPage(deck.Pages.find(p=>p.Keys.includes(k)).ID);toast('Zum Bestätigen gedrückt halten')}else fire(k);break}
 case 'settings':settingsModal();break;
 case 'theme':theme=v;store('theme',v);document.body.dataset.theme=v;settingsModal();break;
 case 'pin':pinned=!pinned;store('pin',pinned);lastApp='';render();toast(pinned?'Profil fixiert':'Automatik');break;
 case 'media':if(!v)mediaDialog();else send({Type:state.YouTube&&v!=='prev'?'youtube':'media',Key:v});break;
 case 'mute':send({Type:'media',Key:'mute'});break;
 case 'lightInfo':toast('PC-Helligkeit · WMI / DDC/CI / brightnessctl');break;
 case 'remote':modal('remote','Mediacenter','<div class="remote">'+[['ESC','log-out'],['UP','chevron-up'],['BACKSPACE','delete'],['LEFT','arrow-left'],['ENTER','check'],['RIGHT','arrow-right'],['SPACE','play'],['DOWN','chevron-down']].map(x=>ib('navkey:'+x[0],x[1],x[0],x[0]==='ENTER'?'solid':'soft')).join('')+ib('media:mute','volume-x','Stumm','soft')+'</div>');break;
 case 'navkey':send({Type:'remote',Key:v});break;
 case 'cough':toast('Zum Stummschalten gedrückt halten');break;
 case 'mixer':mixer();break;case 'pad':pad();break;
 case 'mouse':send({Type:'input',Key:v==='up'||v==='down'?'scroll':v,Y:v==='up'?1:-1});break;
 case 'type':if($('type').value&&send({Type:'input',Key:'type',Text:$('type').value}))$('type').value='';break;
 case 'key':send({Type:'input',Key:'key',Text:v});break;
 case 'demo':if(native)native.pauseDeck();demo=true;online=false;host='Demo';selectHost('preview');deck=clone(DEFAULTS);state=demoState();closeModal();render();break;
 case 'scan':if(native){closeModal();native.scan(t('QR-Code scannen'),t('Abbrechen'))}else toast('Android');break;
 case 'connect':if(native){let raw=$('code').value.trim();closeModal();native.pair(raw)}break;
 case 'devices':devices();break;
 case 'host':if(native){closeModal();native.select(+v)}break;
 case 'wake':if(native)native.wake(+v);break;
 case 'forget':modal('forget','Entfernen','<p>'+esc(profiles[+v].Name)+'</p><hr>'+btn('confirmForget:'+v,'Entfernen','trash-2','warn soft full'));break;
 case 'confirmForget':if(native){closeModal();native.forget(+v)}break;
 case 'more':modal('more','Mehr',[['devices','Computer','monitor'],['favorites','Favoriten','star'],['recent','Zuletzt','history'],['media','Medien','audio-lines'],['remote','Mediacenter','tv'],['mixer','Audiomixer','sliders-vertical'],['pad','Touchpad','mouse-pointer-2'],['timer','Timer','timer'],['editkey','Taste bearbeiten','pen-line'],['undo','Rückgängig','undo-2'],['settings','Einstellungen','settings-2']].map(r=>btn(...r,'listbtn')).join(''));break;
 case 'recent':case 'search':case 'favorites':list(a);break;
 case 'fav':pref.fav=pref.fav.includes(v)?pref.fav.filter(x=>x!==v):pref.fav.concat(v);remember();render();closeModal();toast('Favoriten');break;
 case 'reset':delete pref.map[v];remember();render();closeModal();break;
 case 'editkey':modal('edit','Taste bearbeiten',page().Keys.map(k=>btn('custom:'+k.ID,k.Label,k.Icon,'listbtn')).join(''));break;
 case 'custom':customize(v);break;
 case 'undo':{let old=read('undo-'+hostID,null);if(old){pref=old;store('undo-'+hostID,null);remember();render()}closeModal();break}
 case 'timer':showTimer();break;case 'minutes':timer=Date.now()+60000*Number(v);store('timer',timer);updateTimer();break;
 case 'stopTimer':timer=0;store('timer',0);closeModal();updateTimer();break;
 case 'pick':modal('pick','Aufgabe','<div class="bigtime" id="number">–</div><input id="max" type="number" min="1" max="10000" value="20">'+btn('random','Zufall','dices','solid full'));break;
 case 'random':$('number').textContent=String(1+Math.floor(Math.random()*clip(parseInt($('max').value)||1,1,10000)));break;
 case 'exportVideo':fire(byID(pageID+'Export'));break;
 case 'licenses':modal('licenses','Lizenzen','<p>BedTimer · Go · Gorilla WebSocket · go-qrcode · ZXing · OkHttp · Okio · Kotlin · Lucide · DM Sans · DM Mono</p><pre style="white-space:pre-wrap;user-select:text;font-size:12px">'+esc(typeof NOTICES==='string'?NOTICES:'')+'</pre>');break
 }}
document.addEventListener('click',e=>{if(e.target===$('overlay'))closeModal();let b=e.target.closest('[data-act]');if(b&&!b.disabled)action(b.dataset.act)});
document.addEventListener('keydown',e=>{if(e.key==='Escape')back()});
window.addEventListener('resize',()=>{clearTimeout(window.resizeDelay);window.resizeDelay=setTimeout(()=>{if(mode==='deck'&&(!dialogName||pc)&&!['INPUT','TEXTAREA'].includes(document.activeElement.tagName))render()},140)});
setInterval(updateTimer,1000);
