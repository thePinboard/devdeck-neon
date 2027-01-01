'use strict';
function check(){
 chrome.runtime.sendNativeMessage('app.devdeck.media',{Reply:'health'},reply=>{
 const status=chrome.runtime.lastError?'missing':reply?.Status;
 const [heading,text]=({
 ready:['Mit DevDeck verbunden','Ein YouTube-Video öffnen und nach der Installation die Videoseite einmal neu laden.'],
 disabled:['Freigabe fehlt','Im PC-Fenster auf „Browser verbinden“ klicken und erneut prüfen.'],
 missing:['PC-Modul nicht erreichbar','DevDeck Studio 1.1.0 starten, „Browser verbinden“ wählen und den Browser neu öffnen.']
 })[status]||['Studio ist offline','DevDeck Studio auf diesem PC starten und erneut prüfen.'];
 document.getElementById('status').textContent=heading;
 document.getElementById('desc').textContent=text;
 });
}
document.getElementById('check').onclick=check;
check();
