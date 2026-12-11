(() => {
 const day = 86400000;
 // Each consecutive group of four mixes different kinds of gameplay.
 const themes = [
  {title:'Стимпанк',projects:['steam-punk','steampunk']},
  {title:'Зомби-апокалипсис',projects:['zombie-apocalypse-reborn','day-of-the-dead-zombie-apocalypse']},
  {title:'Большой город',projects:['bmtr','minecraftcity']},
  {title:'Мир Cobblemon',projects:['cobblemon-fabric','cobbleverse']},

  {title:'Вокруг Create',projects:['create_plus','create-explore-ce']},
  {title:'Хоррор с друзьями',projects:['multiplayer-mimic-horror','man-in-the-room']},
  {title:'Ферма и уют',projects:['homestead','the-farm']},
  {title:'Ролевые приключения',projects:['prominence-2-fabric','medieval-mc-neoforge-mmc5']},

  {title:'Путешествия в космос',projects:['ad-astra-remastered','the-ultimate-space-exploration-project']},
  {title:'Выживание на островах',projects:['skyblock-challenge','sky-islands-legacy']},
  {title:'Мир динозавров',projects:['dinosaurs-extinction-park','prehistoric-world-modpack']},
  {title:'Декор и интерьеры',projects:['more-decorations','decoration-perfomance']},

  {title:'Сложные цепочки GregTech',projects:['gregtech-ceu-with-optimization','gregtech-pack-forge']},
  {title:'Вечная зима',projects:['100-days-winter-survival-hardcore','eternal-winter-frozen-survival']},
  {title:'Ведьмовство',projects:['saphs-witchcraft','elden-witchcraft']},
  {title:'Тихая рыбалка',projects:['floatfishing','the-fishing-pack']},

  {title:'Железные дороги',projects:['create-trains-trams','all-the-trains-mtr']},
  {title:'Пиратские приключения',projects:['piratescraft','pirates-domain']},
  {title:'Битвы с боссами',projects:['all-the-bosses','dungeons-and-bosses']},
  {title:'Ванилла+ без перегруза',projects:['vplus','additive']},

  {title:'Магия и технологии',projects:['techmagic','wc-tech-magic']},
  {title:'Выживание в пустыне',projects:['thrites-desert-survival','desert_wastelands']},
  {title:'Колония с нуля',projects:['minecolonies-plus','minecolonies-extra']},
  {title:'Новые биомы',projects:['biomes-beyond','all-the-biomes-youll-go']},

  {title:'Автоматизация производства',projects:['automation','immersive-automation']},
  {title:'Кошмары в пещерах',projects:['from-the-caves','caves-nightmares']},
  {title:'Охота на драконов',projects:['dragon-realm','of-scales-and-claws']},
  {title:'Кулинарные эксперименты',projects:['cinematic-cooking','ultra-cooking']},

  {title:'Схемы из редстоуна',projects:['redstoned','rso']},
  {title:'Один блок',projects:['one-block-modpack','better-oneblock']},
  {title:'Подземелья и добыча',projects:['spells-swords-and-dungeons-forge','mc-java-x-mc-dungeons']},
  {title:'Питомцы и звери',projects:['more-animals','alders-animals-world']},

  {title:'Индустриальное ретро',projects:['factory-revival','techno']},
  {title:'Выживание в океане',projects:['endless-ocean-survival','abandoned-rig']},
  {title:'Расы и способности',projects:['osmp','new-origins']},
  {title:'Для слабых ПК',projects:['fabulously-optimized','simply-optimized-reloaded']},

  {title:'Цветочная магия Botania',projects:['botania-plus-plus','build-with-botania-and-create']},
  {title:'Мир паразитов',projects:['100-days-spores-infection-out-breaks','parasite']},
  {title:'Средневековая стройка',projects:['medieval-heaven','herbstlande']},
  {title:'Небесное царство Aether',projects:['aether-enhanced','aetherplus']},

  {title:'Экспертное производство',projects:['foundation-expert','the-answer-beyond-expert']},
  {title:'Хардкорное выживание',projects:['ultra-hardcore','better-than-wolves-hardcore-plus']},
  {title:'Бои в стиле Souls',projects:['eternal-trail','rabbits-soulslike-rpg']},
  {title:'Инструменты строителя',projects:['tools-for-builders','buildersessentials']},

  {title:'Заклинания Ars Nouveau',projects:['create-nouveau','create-x-ars-nouveau']},
  {title:'В глубинах океана',projects:['subnautica-in-mc','no-mans-sea']},
  {title:'Заброшенные поселения и деревни',projects:['better_villages','villages-vindicators-ii']},
  {title:'Назад к старому Minecraft',projects:['so-retro','retro-style']},

  {title:'Научная фантастика',projects:['star-factory','sci-fantasy-mc']},
  {title:'Жизнь под землёй',projects:['underworld-smp-modpack','cavestone']},
  {title:'Тёмное фэнтези',projects:['the-dark-fantasy','dark-fantasy']},
  {title:'Новое поколение миров',projects:['vanila_world_reloaded','better-world-generation']}
 ];
 const trackedMods = [
  {name:'Create',modrinth:'LNytGWDc',curseforge:'328085'},
  {name:'Cobblemon',modrinth:'MdwFAVRL',curseforge:'687131'},
  {name:'Sodium',modrinth:'AANobbMI',curseforge:'394468'},
  {name:'Distant Horizons',modrinth:'uCdwusMi',curseforge:'508933'}
 ];
 const themesPerDay = 4;
 const rotationDays = themes.length / themesPerDay;
 function dailyThemes(now = Date.now()) {
  const localDate = new Date(now);
  const dayIndex = Date.UTC(localDate.getFullYear(),localDate.getMonth(),localDate.getDate()) / day;
  const offset = (dayIndex % rotationDays) * themesPerDay;
  const cycle = Math.floor(dayIndex / rotationDays);
  return {dayIndex,cycle,picks:themes.slice(offset,offset+themesPerDay)};
 }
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
 window.SintetTrendsEditorial = {dailyThemes,trackedMods,majorUpdate};
})();
