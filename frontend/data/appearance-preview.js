const colorFields=['accent','canvasColor','panelColor','barColor','textColor','mutedColor',
 'navColor','navText','navActive','profileColor','profileText','profileControl','waveColor','particleColor','glintColor'];
const switches=['gradient','animate','compact','borders','particlesEnabled','particlesSnow','glintsEnabled'];
const choices=['theme','font','shadow','waveStyle','fit'];
const numbers=['opacity','blur','radius','dim','backgroundBlur','backgroundBrightness','backgroundSaturation',
 'backgroundOpacity','textScale','buttonRadius','motionSpeed','navOpacity','navBlur','navHeight',
 'waveIntensity','waveAmplitude','particleCount','particleOpacity','particleSpeedY','shadowStrength'];
const exposed=[...colorFields,...switches,...choices,...numbers];

export function appearanceSnapshot(settings) {
 return {...Object.fromEntries(exposed.map(key=>[key,settings[key]])),hasBackground:!!settings.background};
}

export function buildAppearancePatch(patch,fields) {
 const result={};
 if(patch.clearBackground===true)result.background='';
 for(const key of exposed){
  if(!Object.hasOwn(patch,key))continue;
  const value=patch[key];
  if(colorFields.includes(key)&&typeof value==='string'&&/^#[0-9a-f]{6}$/i.test(value)){
   result[key]=value.toLowerCase();
  }else if(switches.includes(key)&&typeof value==='boolean'){
   result[key]=value;
  }else if(choices.includes(key)&&typeof value==='string'&&value!=='custom'&&
   [...fields[key].options].some(option=>!option.disabled&&option.value===value)){
   result[key]=value;
  }else if(numbers.includes(key)&&typeof value==='number'&&Number.isFinite(value)){
   const field=fields[key],min=Number(field.min),max=Number(field.max),step=Number(field.step)||1;
   result[key]=Math.min(max,Math.max(min,min+Math.round((value-min)/step)*step));
  }
 }
 return result;
}

const equal=(a,b)=>a===b||JSON.stringify(a)===JSON.stringify(b);

export function previewDifferences(before,after){
 return Object.keys(after).filter(key=>!equal(before[key],after[key]))
  .map(key=>({key,before:before[key],after:after[key]}));
}

export function revertPreview(settings,changes){
 return Object.fromEntries(changes.filter(({key,after})=>equal(settings[key],after))
  .map(({key,before})=>[key,before]));
}
