(() => {
 const day = 86400000;
 const themes = [
  {title:'Для слабых ПК',projects:['fabulously-optimized','simply-optimized-reloaded']},
  {title:'Хоррор с друзьями',projects:['multiplayer-mimic-horror','man-in-the-room']},
  {title:'Ванилла+ без перегруза',projects:['vplus','additive']},
  {title:'Вокруг Create',projects:['create_plus','create-explore-ce']},
  {title:'Ферма и уют',projects:['homestead','the-farm']},
  {title:'Ролевые приключения',projects:['prominence-2-fabric','medieval-mc-neoforge-mmc5']},
  {title:'Выживание на островах',projects:['skyblock-challenge','sky-islands-legacy']},
  {title:'Мир Cobblemon',projects:['cobblemon-fabric','cobbleverse']}
 ];
 const trackedMods = [
  {name:'Create',modrinth:'LNytGWDc',curseforge:'328085'},
  {name:'Cobblemon',modrinth:'MdwFAVRL',curseforge:'687131'},
  {name:'Sodium',modrinth:'AANobbMI',curseforge:'394468'},
  {name:'Distant Horizons',modrinth:'uCdwusMi',curseforge:'508933'}
 ];
 const utcWeek = now => Math.floor((now + 3 * day) / (7 * day));
 const releaseGame = value => /^\d+\.\d+(?:\.\d+)?$/.test(value);
 function versionParts(raw, name, games) {
  let value = String(raw || '').trim();
  if (value.toLowerCase().startsWith(name.toLowerCase()+' ')) value = value.slice(name.length).trim();
  value = value.replace(/^mc\d+\.\d+(?:\.\d+)?[-_]/i,'');
  const match = value.match(/^v?(\d+)\.(\d+)(?:\.(\d+))?/i);
  if (!match || games.includes(match[0])) return null;
  return [Number(match[1]),Number(match[2]),Number(match[3] || 0)];
 }
 function compare(a,b) {
  return a[0]-b[0] || a[1]-b[1] || a[2]-b[2];
 }
 function majorUpdate(records, name, now = Date.now()) {
  const history = (records || [])
   .map(record=>({...record,time:Date.parse(record.published),games:(record.games || []).filter(releaseGame)}))
   .filter(record=>record.channel === 'release' && Number.isFinite(record.time) && record.time <= now)
   .sort((a,b)=>a.time-b.time);
  const seenGames = new Set();
  let latestUpgrade = null, latestGame = null, highest = null;
  for (const record of history) {
   const version = versionParts(record.number,name,record.games);
   const upgrade = version && highest && (version[0] > highest[0] || version[0] === highest[0] && version[1] > highest[1]);
   const newGames = record.games.filter(game=>!seenGames.has(game));
   if (seenGames.size > 0 && record.time >= now-30*day && (upgrade || newGames.length) && record.number) {
    const update = {
     number:version ? version.join('.') : record.number,
     previous:upgrade ? highest.join('.') : '',
     date:record.published,
     games:upgrade ? record.games : newGames,
     newGame:!upgrade,
     provider:record.provider
    };
    if (upgrade) latestUpgrade = update;
    else latestGame = update;
   }
   if (version && (!highest || compare(version,highest)>0)) highest = version;
   record.games.forEach(game=>seenGames.add(game));
  }
  return latestUpgrade || latestGame;
 }
 window.SintetTrendsEditorial = {themes,trackedMods,utcWeek,majorUpdate};
})();
