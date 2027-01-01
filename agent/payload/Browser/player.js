'use strict';
function supported(){return ['/watch','/shorts/','/live/'].some(x=>location.pathname.startsWith(x))}
function video(){return document.querySelector('ytd-reel-video-renderer[is-active] video')||document.querySelector('#movie_player video')||document.querySelector('video')}
function publish(){
 const v=video();if(!v||!supported()||!v.readyState)return;
 chrome.runtime.sendMessage({Kind:'video',Title:document.title.replace(/ - YouTube$/,'').slice(0,240),Artist:(document.querySelector('ytd-watch-metadata #channel-name a')||{}).textContent||'YouTube',Playing:!v.paused&&!v.ended,Position:v.currentTime,Duration:Number.isFinite(v.duration)?v.duration:0}).catch(()=>{})
}
function click(selector){let el=document.querySelector(selector);if(!el||el.disabled)return false;el.click();return true}
async function control(m){
 let v=video();if(!v||!supported())return false;
 switch(m.Key){
 case 'play':if(v.paused)await v.play();else v.pause();break;
 case 'seek':v.currentTime=Math.max(0,Math.min(Number.isFinite(v.duration)?v.duration:Infinity,Number(m.Value)));break;
 case 'rewind':v.currentTime=Math.max(0,v.currentTime-10);break;
 case 'forward':v.currentTime=Math.min(v.duration,v.currentTime+10);break;
 case 'mute':v.muted=!v.muted;break;
 case 'next':return click('.ytp-next-button');
 case 'faster':case 'slower':v.playbackRate=Math.max(.25,Math.min(3,v.playbackRate+(m.Key==='faster'?.25:-.25)));break;
 case 'captions':return click('.ytp-subtitles-button');
 case 'theater':return click('.ytp-size-button');
 case 'fullscreen':if(document.fullscreenElement)await document.exitFullscreen();else await document.getElementById('movie_player').requestFullscreen();break;
 case 'copy':{let u=new URL(location.href);u.searchParams.set('t',Math.floor(v.currentTime)+'s');await navigator.clipboard.writeText(u.href);break}
 case 'chapterNext':case 'chapterPrev':{
 let links=Array.from(document.querySelectorAll('ytd-macro-markers-list-item-renderer a[href],#description-inline-expander a[href*="t="]'));
 let times=Array.from(new Set(links.map(a=>parseInt(new URL(a.href).searchParams.get('t'),10)).filter(Number.isFinite))).sort((a,b)=>a-b);
 let target=m.Key==='chapterNext'?times.find(s=>s>v.currentTime+1):times.reverse().find(s=>s<v.currentTime-2);
 if(target==null)return false;v.currentTime=target;break}
 default:return false;
 }publish();return true
}
chrome.runtime.onMessage.addListener((m,src,reply)=>{if(src.id!==chrome.runtime.id)return false;control(m).then(reply).catch(()=>reply(false));return true});
setInterval(publish,500);
for(const type of ['play','pause','seeked','loadedmetadata'])document.addEventListener(type,publish,true);
