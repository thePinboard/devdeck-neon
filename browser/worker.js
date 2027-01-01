'use strict';
let port, current, seen=0, retryAt=0;
function link(){
 if(port || Date.now()<retryAt)return;
 const p=chrome.runtime.connectNative('app.devdeck.media');
 port=p;
 p.onDisconnect.addListener(()=>{void chrome.runtime.lastError;if(port===p){port=null;retryAt=Date.now()+4500}});
 p.onMessage.addListener(async m=>{
  if(!m.ID||current===undefined)return;
  let ok=false;
  try{ok=await chrome.tabs.sendMessage(current,m)===true}catch(e){}
  if(port===p)p.postMessage({Reply:m.ID,OK:ok});
 });
}
chrome.runtime.onMessage.addListener((s,source)=>{
 if(!source.tab||!source.url||!source.url.startsWith('https://www.youtube.com/')||s.Kind!=='video')return;
 if(current!==source.tab.id&&!s.Playing&&Date.now()-seen<1600)return;
 if(!s.Playing&&!source.tab.active&&current!==source.tab.id)return;
 current=source.tab.id;seen=Date.now();
 try{link();if(port)port.postMessage({Title:s.Title,Playing:s.Playing,Artist:s.Artist,Position:s.Position,Duration:s.Duration})}catch(e){port=null;retryAt=Date.now()+4500}
});
chrome.tabs.onRemoved.addListener(id=>{if(id===current){current=undefined;seen=0;if(port){port.disconnect();port=null}}});
