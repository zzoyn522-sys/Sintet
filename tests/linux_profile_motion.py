"""Generate a self-contained profile fixture for offline WebKitGTK testing.

Run from the checkout: python tests/linux_profile_motion.py path/to/profile.html
Open the generated page in a WebKitGTK view. It uses the real profile click/close
handlers, markup and stylesheet order. No account, network or microphone is used.
"""
import base64
import json
import mimetypes
import re
import sys
from pathlib import Path

front = Path(__file__).resolve().parents[1] / "frontend"
html = (front / "index.html").read_text(encoding="utf-8")
html = re.sub(r"<script\b[^>]*>[\s\S]*?</script>", "", html, flags=re.I)
html = re.sub(r'<link\b[^>]+rel="stylesheet"[^>]+href="([^"]+)"[^>]*>',
              lambda m: "<style>" + ((front.parent / "pix/web" / m[1][4:]) if m[1].startswith("pix/")
                                     else (front / m[1])).read_text(encoding="utf-8") + "</style>", html)
html = html.replace("<head>", """<head><meta http-equiv="Content-Security-Policy"
content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:">""", 1)
init = """
window.SintetNetwork={offline:false};
const html=document.documentElement;
for(const name of ['data-panel-borders','data-launcher-panels','data-profile-wave-off'])html.setAttribute(name,'');
html.dataset.platform='linux';
for(const [key,val] of Object.entries({'--border-width':'3px','--border-opacity':'.76','--launcher-blur':'12px','--launcher-opacity':'75%','--launcher-radius':'18px'}))html.style.setProperty(key,val);
"""
check = r"""
(async()=>{
 const q=s=>document.querySelector(s);
 const d=q('#account-dialog'), txt=q('#account-dialog-content'), card=q('#account-profile-card');
 const results=[];
 const step=s=>{ document.title='PROFILE_STEP '+s; };
 const within=(promise,name)=>Promise.race([promise,new Promise((_,reject)=>setTimeout(()=>reject(Error('timeout '+name)),3500))]);
 function ok(test,msg){if(!test)throw Error(msg);results.push(msg);step(msg)}
 function near(a,b){return Math.abs(a-b)<.02}
 function paint(){return new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)))}
 let pass=false;
 try{
  ok(!!window.SintetAccount,'actual profile handlers loaded');
  q('#profile-name').textContent='Profile QA';
  window.SintetAccount.setAccount({id:'qa',username:'Profile QA',handle:'qa'},'sintet');
  q('#account-button').click();
  ok(d.matches(':modal'),'header opens profile');
  const findAnim=()=>d.getAnimations().find(a=>a.animationName==='account-profile-motion-in');
  const red=matchMedia('(prefers-reduced-motion:reduce)').matches;
  let values=[];
  if(!red){
   const a=findAnim();
   ok(!!a,'opening animation exists');
   a.pause();
   for(const t of [0,65,220]){
    a.currentTime=t;
    const n=Number(getComputedStyle(txt).opacity);
    values.push(n);
    ok(near(Number(getComputedStyle(d).opacity),1),'glass layer stays opaque at '+t+'ms');
   }
   ok(near(values[0],0)&&values[1]>values[0]&&values[1]<values[2]&&near(values[2],1),'ink fades '+values.map(v=>v.toFixed(2)).join(' / '));
   ok(!['none',''].includes(getComputedStyle(card).backdropFilter || getComputedStyle(card).webkitBackdropFilter),'blur retained');
   a.play();
  } else {ok(!findAnim()&&near(Number(getComputedStyle(txt).opacity),1),'reduced motion is static')}
  const shadow=getComputedStyle(card).boxShadow;
  ok(shadow.includes('inset')&&shadow.includes('3px')&&getComputedStyle(card).outlineStyle==='none','3px theme stroke is inside the card');
  html.removeAttribute('data-panel-borders');
  ok(!getComputedStyle(card).boxShadow.includes('3px')&&parseFloat(getComputedStyle(card).borderTopWidth)>=1,'native hairline when theme stroke is off');
  html.setAttribute('data-panel-borders','');
  if(!red)await within(findAnim().finished,"opening");
  q('#account-done').click();
  if(!red){
    const reverse=findAnim();
    const closed=d.open?new Promise(r=>d.addEventListener('close',r,{once:true})):Promise.resolve();
    step('reverse '+(reverse?.playState)+' rate '+reverse?.playbackRate);
    if(reverse)await within(reverse.ready,"reverse readiness");
    ok(!!reverse&&reverse.playbackRate<0,'Done reverses opening');
    await within(closed,"actual close");
  }
  ok(!d.open,'close completes');
  q('#account-button').click();
  ok(d.open,'profile reopens');
  if(!red)await within(findAnim().finished,"reopen");
  pass=true;
 }catch(e){results.push('FAIL '+String(e));}
 const box=document.createElement('output');box.setAttribute('popover','manual');
 box.style.cssText='position:fixed;inset:auto auto 2px 2px;margin:0;padding:7px;max-width:91vw;color:white;font:14px sans-serif;z-index:10000;background:'+(pass?'#206600':'#b00020');
 box.textContent=(pass?'PASS  ':'FAIL  ')+results.join(' | ');document.body.append(box);
 if(box.showPopover)box.showPopover();else (d.open?d:document.body).append(box);
 document.title='PROFILE_'+(pass?'PASS ':'FAIL ')+results.join(' | ');
 document.addEventListener('keydown',e=>{if(e.key==='h')box.hidePopover?.()});
 document.documentElement.dataset.profileQa=pass?'pass':'fail';
})();
"""
account = (front / "account.js").read_text(encoding="utf-8")
paths = set(re.findall(r'\bsrc="(assets/brand/[^"]+)"', html)) | {"assets/brand/default-avatar.webp","assets/brand/sintet-id-icon-light.svg"}
assets = {p: "data:"+str(mimetypes.guess_type(p)[0])+";base64,"+base64.b64encode((front/p).read_bytes()).decode()
          for p in paths if (front/p).is_file()}
init += "\nconst localImages="+json.dumps(assets)+";\n"+"""
const paintImage=img=>{const src=img.getAttribute('src');if(localImages[src])img.setAttribute('src',localImages[src]);};
document.querySelectorAll('img').forEach(paintImage);
new MutationObserver(items=>items.forEach(x=>{
  if(x.type==='attributes')paintImage(x.target);
  else for(const obj of x.addedNodes){
    if(obj.nodeType!==1)continue;
    if(obj.tagName==='IMG')paintImage(obj);
    else obj.querySelectorAll('img').forEach(paintImage);
  }
})).observe(document.body,{subtree:true,childList:true,attributes:true,attributeFilter:['src']});
"""
out = Path(sys.argv[1])
out.write_text(html.replace("</body>", "<script>"+init+"</script><script>"+account+"</script><script>"+check+"</script></body>"), encoding="utf-8")
