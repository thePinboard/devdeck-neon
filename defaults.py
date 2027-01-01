"""Generate the editable first-run profiles for each desktop platform."""
import json, pathlib
root=pathlib.Path(__file__).parent/'agent'
def build(os):
 w=os=='windows'
 pages=[]
 def page(i,n,icon,auto=''):
  nonlocal keys
  keys=[]
  pages.append(dict(ID=i,Name=n,Icon=icon,Auto=auto,Cols=5,Rows=3,Keys=keys))
 keys=[]
 def k(i,n,icon,val,tone='mint',hold=False):
  if ':' in val: kind,v=val.split(':',1)
  else:kind,v='hotkey',val
  keys.append(dict(ID=i,Label=n,Icon=icon,Kind=kind,Value=v,Span='1',Tone=tone,Hold=hold))
 def keyrows(data):
  for r in data:k(*r)
 page('home','Studio','layout-grid')
 keyrows([
 ('files','Dateien','folder-open','system:files'),('browser','Browser','globe','system:browser','blue'),('notes','Notizen','notebook-pen','system:notes','violet'),('calc','Rechner','calculator','system:calculator','amber'),('shot','Screenshot','scan-line','system:screenshot','cyan'),
 ('copy','Kopieren','copy','CTRL+C'),('paste','Einfügen','clipboard-paste','CTRL+V','blue'),('undo','Zurück','undo-2','CTRL+Z','violet'),('save','Speichern','save','CTRL+S','amber'),('windows','Fenster','app-window','ALT+TAB','cyan'),
 ('pad','Touchpad','mouse-pointer-2','special:pad'),('mic','Mikrofon','mic','media:mic','rose'),('mixer','Audiomixer','sliders-vertical','special:mixer','violet'),('media','Medien','audio-lines','special:media','amber'),('tools','System','panels-top-left','folder:system','cyan')])
 page('gaming','Gaming','gamepad-2','steam,epicgameslauncher,battlenet,riotclientservices')
 keyrows([('gamebar','Game Bar' if w else 'Steam','gamepad-2','WIN+G' if w else 'open:steam'),('clip','Clip','clapperboard','WIN+ALT+G' if w else 'obs:replay','rose'),('rec','Aufnahme','circle-dot','WIN+ALT+R' if w else 'obs:record','rose',True),('screen','Vollbild','maximize','ALT+ENTER','blue'),('fps','Overlay','gauge','ALT+R','cyan'),
 ('voip','Discord Mic','mic-off','CTRL+SHIFT+M','rose'),('deaf','Kopfhörer','headphones','CTRL+SHIFT+D','violet'),('steam','Steam','rocket','SHIFT+TAB','blue'),('shot2','Screenshot','camera','F12','mint'),('push','Mikrofon','mic','media:mic','rose'),('prev','Vorheriger','skip-back','media:prev','blue'),('play','Play / Pause','play','media:play','mint'),('next','Weiter','skip-forward','media:next','blue'),('mixgame','Audiomixer','sliders-vertical','special:mixer','amber'),('desk','Desktop','monitor','system:desktop','cyan')])
 page('business','Business','briefcase-business','outlook,excel,winword,powerpnt,soffice,thunderbird')
 keyrows([('office','Arbeitsstart','rocket','macro:mail;wait/600;calendar;wait/400;files'),('mail','E-Mail','mail','link:https://outlook.office.com/mail/','blue'),('calendar','Kalender','calendar-days','link:https://outlook.office.com/calendar/','violet'),('meet','Teams','video','link:https://teams.microsoft.com/','cyan'),('invoice','Excel','sheet','link:https://www.office.com/launch/excel','mint'),
 ('sig','Grußformel','signature','text:Mit freundlichen Grüßen\nDaniel Kiebler','amber'),('new','Neu','file-plus','CTRL+N'),('find','Suchen','search','CTRL+F','cyan'),('print','Drucken','printer','CTRL+P','blue'),('send','Speichern','save','CTRL+S','violet'),
 ('present','Präsentieren','presentation','F5'),('back','Zurück','arrow-left','LEFT','blue'),('advance','Weiter','arrow-right','RIGHT','blue'),('black','Schwarzbild','square','B','grey'),('exit','Beenden','log-out','ESC','rose')])
 page('code','Coding','code-xml','code,code-insiders,devenv,idea64,pycharm64,androidstudio,studio64,jetbrains,rider64,codium')
 keyrows([('startcode','Projektstart','rocket','macro:ide;wait/800;terminal;wait/400;git'),('ide','VS Code','code-xml','open:$LOCALAPPDATA\\Programs\\Microsoft VS Code\\Code.exe' if w else 'open:code','blue'),('terminal','Terminal','terminal','system:terminal','cyan'),('git','GitHub','git-branch','link:https://github.com/','violet'),('cmd','Befehle','command','CTRL+SHIFT+P','amber'),
 ('build','Build','hammer','CTRL+SHIFT+B'),('test','Tests','flask-conical','CTRL+SHIFT+P','blue'),('debug','Debug','bug','F5','amber'),('step','Step over','step-forward','F10','cyan'),('break','Stopp','square','SHIFT+F5','rose'),
 ('format','Formatieren','align-left','ALT+SHIFT+F'),('search','Suchen','search','CTRL+SHIFT+F','blue'),('status','Git status','git-commit-horizontal','text:git status','violet'),('pull','Git pull','git-pull-request','text:git pull --ff-only','violet'),('comment','Kommentar','message-square-code','CTRL+SLASH','cyan')])
 page('tutor','Tutor','graduation-cap','teams,ms-teams,zoom,webex')
 keyrows([('class','Unterricht','graduation-cap','macro:meet;wait/800;board;wait/400;files'),('board','Whiteboard','pen-tool','link:https://excalidraw.com/','blue'),('material','Material','folder-open','system:files','amber'),('share','Teilen','screen-share','CTRL+SHIFT+E','violet'),('raise','Melden','hand','CTRL+SHIFT+K','cyan'),
 ('talk','Mikrofon','mic','media:mic','rose'),('cam','Kamera','video','CTRL+SHIFT+O','violet'),('plus','Zoom +','zoom-in','CTRL+PLUS','blue'),('minus','Zoom −','zoom-out','CTRL+MINUS','cyan'),('select','Aufgabe','dices','special:pick','amber'),
 ('time5','05 min','timer','timer:300'),('time15','15 min','timer','timer:900','blue'),('time45','45 min','timer','timer:2700','violet'),('time60','60 min','timer','timer:3600','amber'),('time90','90 min','timer','timer:5400','cyan')])
 page('podcast','Podcast','radio','obs64,obs,obs32,audacity,reaper')
 keyrows([('obs','OBS Studio','radio','open:$ProgramFiles\\obs-studio\\bin\\64bit\\obs64.exe' if w else 'open:obs'),('record','Aufnahme','circle-dot','obs:record','rose',True),('pause','Pause','pause','obs:pause','amber'),('marker','Kapitel','bookmark','obs:marker','blue'),('stream','Live','radio-tower','obs:stream','rose',True),
 ('s1','Intro','sparkles','obs:scene/Intro','violet'),('s2','Kamera','camera','obs:scene/Kamera','blue'),('s3','Desktop','monitor','obs:scene/Desktop','cyan'),('s4','Outro','flag','obs:scene/Outro','amber'),('replay','Replay','rewind','obs:replay','rose'),
 ('mic2','Mikrofon','mic','media:mic','rose'),('sound','Stumm','volume-x','media:mute','amber'),('mixpod','Audiomixer','sliders-vertical','special:mixer','violet'),('coughpod','Räuspern','mic-off','special:cough','amber'),('music','Medien','music','special:media','blue')])
 for pr in (False,True):
  pre='pr' if pr else 'dv'
  page(pre,'Premiere' if pr else 'Resolve','clapperboard','adobe premiere pro,premiere' if pr else 'resolve')
  for j,(label,ic,v) in enumerate([('In','arrow-right-to-line','I'),('Out','arrow-left-to-line','O'),('Schnitt','scissors','CTRL+K' if pr else 'CTRL+B'),('Ripple','eraser','SHIFT+DELETE'),('Zurück','undo-2','CTRL+Z'),('J','rewind','J'),('K','pause','K'),('L','fast-forward','L'),('Marker','bookmark','M'),('Redo','redo-2','CTRL+SHIFT+Z'),('Trim −','step-back','COMMA'),('Trim +','step-forward','PERIOD'),('Blende','blend','CTRL+D' if pr else 'CTRL+T'),('Zoom −','zoom-out','MINUS'),('Zoom +','zoom-in','PLUS')]):k(pre+str(j),label,ic,v,['mint','blue','rose','amber','violet'][j%5])
 page('extra','Werkzeuge','wrench')
 k('prExport','Premiere Export','external-link','CTRL+M','blue');k('dvExport','Resolve Export','external-link','SHIFT+8','violet')
 k('prj','Projektordner','folder-open','system:files');k('altpad','Touchpad','mouse-pointer-2','special:pad');k('favtools','Favoriten','star','special:favorites','amber')
 k('cough','Räuspern','mic-off','special:cough','rose')
 k('remote','Mediacenter','tv','special:remote','cyan')
 k('recordtools','Aufnahme','circle-dot','obs:record','rose',True)
 k('vidprev','Vorheriger','skip-back','media:prev','blue')
 k('vidplay','Play / Pause','play','media:play','mint')
 k('vidnext','Weiter','skip-forward','media:next','blue')
 k('vidfull','Vollbild','maximize','F','cyan')
 k('vidstop','Stopp','square','media:stop','rose')
 k('vidmic','Mikrofon','mic','media:mic','amber')
 k('vidmute','Stumm','volume-x','media:mute','violet')
 page('video','YouTube' ,'youtube')
 for i,(label,ic,v) in enumerate([('−10 s','rotate-ccw','rewind'),('Play / Pause','play','play'),('+10 s','rotate-cw','forward'),('Weiter','skip-forward','next'),('Stumm','volume-x','mute'),('Tempo −','minus','slower'),('Tempo +','plus','faster'),('Untertitel','captions','captions'),('Kino','rectangle-horizontal','theater'),('Vollbild','maximize','fullscreen'),('Kapitel −','step-back','chapterPrev'),('Kapitel +','step-forward','chapterNext'),('Zeitlink','link','copy')]):k('yt'+str(i),label,ic,'youtube:'+v,['mint','rose','cyan','blue','violet'][i%5])
 k('ytmedia','Medien','music','special:media','blue');k('ytopen','YouTube','youtube','link:https://www.youtube.com/','rose')
 page('admin','Admin','server','windowsterminal,powershell,cmd,gnome-terminal,konsole')
 for i,(label,ic,v) in enumerate([('Terminal','terminal','system:terminal'),('Taskmanager','list-checks','system:task'),('Netzwerk','network','system:network'),('Ereignisse','logs','open:eventvwr.msc' if w else 'text:journalctl -p err'),('Dienste','server','open:services.msc' if w else 'text:systemctl --failed'),('IP','cable','text:ipconfig /all' if w else 'text:ip address'),('Ping','activity','text:ping 127.0.0.1'),('SSH','key-round','text:ssh '),('DNS','globe','text:nslookup '),('Logs','scroll-text','text:Get-EventLog -LogName System -Newest 10' if w else 'text:journalctl -n 10'),('Prozesse','cpu','text:Get-Process' if w else 'text:ps aux'),('Abbruch','square','CTRL+C'),('Einfügen','clipboard-paste','CTRL+SHIFT+V'),('Dateien','folder-open','system:files'),('Sperren','lock','system:lock')]):k('ad'+str(i),label,ic,v,['mint','blue','cyan','amber','rose'][i%5],i==14)
 page('system','System','monitor-cog')
 for i,(label,ic,v) in enumerate([('Einstellungen','settings','system:settings'),('Audioausgang','headphones','system:audio'),('Desktop','monitor','system:desktop'),('Taskmanager','cpu','system:task'),('Netzwerk','network','system:network'),('Vorheriger','skip-back','media:prev'),('Play / Pause','play','media:play'),('Weiter','skip-forward','media:next'),('Stumm','volume-x','media:mute'),('Mikrofon','mic','media:mic'),('Favoriten','star','special:favorites'),('Zuletzt','history','special:recent'),('Suchen','search','special:search'),('Sperren','lock','system:lock'),('Standby','moon','system:sleep')]):k('sys'+str(i),label,ic,v,['mint','blue','cyan','violet','rose'][i%5],i>=13)
 (root/('defaults-'+os+'.json')).write_text(json.dumps(dict(Pages=pages,Input=False,Obs=False,YouTube=False),ensure_ascii=False,indent=2))
for os in ('windows','linux'):build(os)

