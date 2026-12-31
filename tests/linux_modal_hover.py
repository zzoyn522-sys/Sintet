"""Build a standalone page for checking the actual modal controls in WebKitGTK.

python tests/linux_modal_hover.py output.html
Open it in WebKitGTK. Press 1 through 5 to switch cases. The page title
reports the button bounds and computed hover state for screenshot runners.
"""
import argparse
from pathlib import Path
import re


def fixture(root):
    front = root / "frontend"
    index = (front / "index.html").read_text(encoding="utf-8")
    view = (root / "pix/web/pix-view.js").read_text(encoding="utf-8")
    sheets = []
    for href in re.findall(r'<link rel="stylesheet" href="([^"]+)"', index):
        path = root / "pix/web/pix-pet.css" if href == "pix/pix-pet.css" else front / href
        sheets.append(path.read_text(encoding="utf-8"))
    journal = re.search(r'<dialog id="logs-dialog".*?</dialog>', index, re.S).group()
    pix = re.search(r'<dialog id="pix-access-dialog".*?</dialog>', view, re.S).group()
    return "<!doctype html><html lang=ru data-platform=linux><meta charset=utf-8><style>" + "\n".join(sheets) + """
html,body{height:100%;background:linear-gradient(45deg,#471f18,#15482b 58%,#22165e)}
</style><body>""" + journal + pix + """<script>
const doc=document.documentElement, pix=document.querySelector('#pix-access-dialog'),
      journal=document.querySelector('#logs-dialog'), q=id=>document.getElementById(id)
const cases=[
 ['pix-free-back','offer',false],['pix-access-dismiss','initial',false],
 ['repair-install','journal',false],['repair-install','journal',true],
 ['pix-free-submit','offer',false]
]
let mode=0, seq=0
function report(target){
 const r=target.getBoundingClientRect(),s=getComputedStyle(target)
 document.title=['QA',mode,Math.round(r.left+r.width/2),Math.round(r.top+r.height/2),
 Math.round(r.width),Math.round(r.height),target.matches(':hover')?1:0,
 s.filter==='none'?0:1,Math.round(parseFloat(s.borderTopLeftRadius)),target.disabled?1:0,
 s.backgroundColor.replace(/[^0-9.]+/g,','),++seq].join('_')
}
function show(i){
 mode=i
 if(pix.open)pix.close()
 if(journal.open)journal.close()
 const [id,stage,themed]=cases[i], dialog=stage==='journal'?journal:pix, t=q(id)
 doc.toggleAttribute('data-launcher-panels',themed)
 doc.style.setProperty('--launcher-surface','#2d3440')
 doc.style.setProperty('--launcher-opacity','70%')
 doc.style.setProperty('--launcher-blur','18px')
 if(dialog===pix){
  pix.dataset.freeStage=stage
  for(const section of pix.querySelectorAll('.pix-access-step')){
   section.hidden=section.id!==(stage==='offer'?'pix-free-offer':'pix-access-initial')
  }
 }
 dialog.showModal()
 t.scrollIntoView({block:'nearest',behavior:'instant'})
 setTimeout(()=>report(t),350)
}
document.addEventListener('keydown',e=>{if(e.key==='r')report(q(cases[mode][0]));if(/^[1-5]$/.test(e.key)){e.preventDefault();show(Number(e.key)-1)}})
document.addEventListener('pointerover',()=>setTimeout(()=>report(q(cases[mode][0])),180),true)
document.addEventListener('pointerout',()=>setTimeout(()=>report(q(cases[mode][0])),180),true)
show(0)
</script></body></html>"""


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    args.output.write_text(fixture(Path(__file__).resolve().parents[1]), encoding="utf-8")
