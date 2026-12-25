const launcherNumbers=['memoryMB','width','height','holidaySnowSpeed','worldBackupMinutes'];
const launcherSwitches=['fullscreen','autoMemory','overlayEnabled','applyOverlayFont','discordPresence','streamerMode',
 'holidayDecorations','worldBackup','snapshots','preReleases','releaseCandidates','experimentalVersions','oldVersions',
 'startWithWindows','minimizeToTray','startInTray','onlyInstalled'];
const launcherText=['interfaceLanguage','shaderLanguage','workshopLanguage','overlayHotkey','gameStartAction','closeAction','jvmProfile'];
const gameNames={gameLanguage:'language',gameGUIScale:'guiScale',gameVolume:'masterVolume',gameFOV:'fov',
 disableMusic:'disableMusic',disableNarrator:'disableNarrator',disableBobbing:'disableBobbing'};
const buildFields=['name','icon','useGlobalSettings','minMemoryMB','memoryMB','fullscreen','width','height'];

export function launcherSettingsSnapshot(settings){
 return Object.fromEntries([...launcherNumbers,...launcherSwitches,...launcherText,...Object.keys(gameNames)]
   .map(key=>{
   const value=gameNames[key]?settings.gamePreferences?.[gameNames[key]]:settings[key];
   return [key,value??(launcherSwitches.includes(key)||key.startsWith('disable')?false:'')];
  }));
}
export function mergePixLauncherSettings(settings,patch){
 const next={...settings,gamePreferences:{...settings.gamePreferences}};
 for(const key of launcherNumbers)if(Number.isInteger(patch[key]))next[key]=patch[key];
 for(const key of launcherSwitches)if(typeof patch[key]==='boolean')next[key]=patch[key];
 if(Number.isInteger(patch.memoryMB)&&patch.autoMemory===undefined)next.autoMemory=false;
 for(const key of launcherText)if(typeof patch[key]==='string')next[key]=patch[key];
 for(const [key,field] of Object.entries(gameNames)){
  const value=patch[key];
  if(key.startsWith('disable')){
   if(typeof value==='boolean')next.gamePreferences[field]=value;
  }else if(typeof value==='string'||Number.isInteger(value)){
   next.gamePreferences[field]=String(value);
  }
 }
 return next;
}
export function buildSettingsSnapshot(build){
 const defaults={name:'',icon:'grass',useGlobalSettings:true,minMemoryMB:512,memoryMB:4096,fullscreen:false,width:1280,height:720};
 return Object.fromEntries(buildFields.map(key=>[key,build[key]??defaults[key]]));
}
export function mergePixBuildSettings(build,patch){
 const next={...buildSettingsSnapshot(build),javaPath:build.javaPath||'',jvmArgs:build.jvmArgs||''};
 for(const key of ['minMemoryMB','memoryMB','width','height'])if(Number.isInteger(patch[key]))next[key]=patch[key];
 for(const key of ['useGlobalSettings','fullscreen'])if(typeof patch[key]==='boolean')next[key]=patch[key];
 for(const key of ['name','icon'])if(typeof patch[key]==='string')next[key]=patch[key];
 if(patch.useGlobalSettings===undefined&&['minMemoryMB','memoryMB','fullscreen','width','height'].some(key=>key in patch)){
  next.useGlobalSettings=false;
 }
 return next;
}

export function settingChanges(before,after){
 return Object.entries(after).filter(([key,value])=>before[key]!==value)
  .map(([key,value])=>({key,before:before[key],after:value}));
}
export function settingRollback(current,changes){
 if(changes.some(({key,after})=>current[key]!==after))return null;
 return Object.fromEntries(changes.map(({key,before})=>[key,before]));
}
