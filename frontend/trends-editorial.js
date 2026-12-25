(() => {
 const day = 86400000;
 // Each consecutive group of four mixes different kinds of gameplay.
 const themes = [
  {title:'Стимпанк',projects:['steam-punk','steampunk']},
  {title:'Дирижабли и полёты',projects:['aeroscapes','create-aeronautics-expanded']},
  {title:'Зомби-апокалипсис',projects:['zombie-apocalypse-reborn','day-of-the-dead-zombie-apocalypse']},
  {title:'Свободное приключение в духе Zelda',projects:['true-calamity','hyrule-reborn']},

  {title:'Большой город',projects:['bmtr','minecraftcity']},
  {title:'Электроника и код',projects:['helloworldcc','create-computers-aeronautics']},
  {title:'Мир Cobblemon',projects:['cobblemon-fabric','cobbleverse']},
  {title:'Походы викингов',projects:['vikings-httyd','emberfall-viking-modpack']},

  {title:'Вокруг Create',projects:['create_plus','create-explore-ce']},
  {title:'Фабрики Mekanism',projects:['mekanism-create','draconicmekanism']},
  {title:'Хоррор с друзьями',projects:['multiplayer-mimic-horror','man-in-the-room']},
  {title:'Путь самурая',projects:['jinkaizenns-samurais','sengoku-legends']},

  {title:'Ферма и уют',projects:['homestead','the-farm']},
  {title:'Умные склады',projects:['create-too-many-addons','more-mods-with-avaritia']},
  {title:'Ролевые приключения',projects:['prominence-2-fabric','medieval-mc-neoforge-mmc5']},
  {title:'Дикий Запад',projects:['western-frontier','inthewest']},

  {title:'Путешествия в космос',projects:['ad-astra-remastered','the-ultimate-space-exploration-project']},
  {title:'Логистика и конвейеры',projects:['clw','create-strongbox']},
  {title:'Выживание на островах',projects:['skyblock-challenge','sky-islands-legacy']},
  {title:'Мифы Древней Греции',projects:['ambrosia-modpack','ef-trojan-war']},

  {title:'Мир динозавров',projects:['dinosaurs-extinction-park','prehistoric-world-modpack']},
  {title:'Поездки за рулём',projects:['cars-and-plane','creative-chaos-guns-cars-blocks']},
  {title:'Декор и интерьеры',projects:['more-decorations','decoration-perfomance']},
  {title:'Вампиры и оборотни',projects:['vampires-werewolfs-and-hunters','vampirereborn']},

  {title:'Сложные цепочки GregTech',projects:['gregtech-ceu-with-optimization','gregtech-pack-forge']},
  {title:'Торнадо и грозы',projects:['tornado-alley-protomanlys-weather','weather-extreme']},
  {title:'Вечная зима',projects:['100-days-winter-survival-hardcore','eternal-winter-frozen-survival']},
  {title:'Верховая езда',projects:['homestead-horses','horse-upgrades-girlcoolkidy123450']},

  {title:'Ведьмовство',projects:['saphs-witchcraft','elden-witchcraft']},
  {title:'Приключения в джунглях',projects:['amazon-rainforest-survival','voyages-prehistoric-jungle']},
  {title:'Тихая рыбалка',projects:['floatfishing','the-fishing-pack']},
  {title:'Свой зоопарк',projects:['zoo-craft','the-zoo-mc-modpack']},

  {title:'Железные дороги',projects:['create-trains-trams','all-the-trains-mtr']},
  {title:'Тропический отпуск',projects:['tropicaland','platano-tropical-adventure']},
  {title:'Пиратские приключения',projects:['piratescraft','pirates-domain']},
  {title:'Деревня в духе Stardew Valley',projects:['society-sunlit-valley','stardew-village-3']},

  {title:'Битвы с боссами',projects:['all-the-bosses','dungeons-and-bosses']},
  {title:'Плоский мир',projects:['superflat-create','curseds-superflat-expansion-modpack']},
  {title:'Ванилла+ без перегруза',projects:['vplus','additive']},
  {title:'Жизнь в ритме Animal Crossing',projects:['time-synced','oakleaf']},

  {title:'Магия и технологии',projects:['techmagic','wc-tech-magic']},
  {title:'Начни с одного чанка',projects:['chunklock-modpack','chunkbound']},
  {title:'Выживание в пустыне',projects:['thrites-desert-survival','desert_wastelands']},
  {title:'Уютные зимние каникулы',projects:['winterlands','winter-wonderland']},

  {title:'Колония с нуля',projects:['minecolonies-plus','minecolonies-extra']},
  {title:'Расширяющаяся граница мира',projects:['neoterra','border-survival-persisting-worlds']},
  {title:'Новые биомы',projects:['biomes-beyond','all-the-biomes-youll-go']},
  {title:'Домик в сказочном лесу',projects:['lavendre','jarparzs-angel-gardens']},

  {title:'Автоматизация производства',projects:['automation','immersive-automation']},
  {title:'Испытания Lucky Block',projects:['lucky-block-challenge','mods-for-lucky-block-race']},
  {title:'Кошмары в пещерах',projects:['from-the-caves','caves-nightmares']},
  {title:'Мебельная мастерская',projects:['decorative-buildpack','furniture-tech']},

  {title:'Охота на драконов',projects:['dragon-realm','of-scales-and-claws']},
  {title:'Жизнь кочевника',projects:['minecraft-nomad','nomadic-style']},
  {title:'Кулинарные эксперименты',projects:['cinematic-cooking','ultra-cooking']},
  {title:'Ролевые королевства',projects:['mystical-medieval-roleplay','conquest-of-dragonserk-modpack']},

  {title:'Схемы из редстоуна',projects:['redstoned','rso']},
  {title:'Мир без спешки',projects:['aksus-peaceful-gameplay-pack','peaceful-world']},
  {title:'Один блок',projects:['one-block-modpack','better-oneblock']},
  {title:'Торговля и экономика',projects:['j3-create','farmers-paradise']},

  {title:'Подземелья и добыча',projects:['spells-swords-and-dungeons-forge','mc-java-x-mc-dungeons']},
  {title:'Бесконечные коридоры Backrooms',projects:['backroomsff','into-the-backrooms-found-footage']},
  {title:'Питомцы и звери',projects:['more-animals','alders-animals-world']},
  {title:'Прокачка и деревья навыков',projects:['swords-and-skills','chronicles-of-the-lost-lands']},

  {title:'Индустриальное ретро',projects:['factory-revival','techno']},
  {title:'Легенда о Хиробрине',projects:['herobrine-is-real','alpha-herobrine']},
  {title:'Выживание в океане',projects:['endless-ocean-survival','abandoned-rig']},
  {title:'Перестраиваем Край',projects:['1.22-the-end-update','end-progression-bosses']},

  {title:'Расы и способности',projects:['osmp','new-origins']},
  {title:'Аномалии фонда SCP',projects:['the-scp','scp-foundation']},
  {title:'Для слабых ПК',projects:['fabulously-optimized','simply-optimized-reloaded']},
  {title:'Археология и раскопки',projects:['fossils-archeology-unearthed','fossils-archeology-plus']},

  {title:'Цветочная магия Botania',projects:['botania-plus-plus','build-with-botania-and-create']},
  {title:'Тёмные глубины',projects:['eclipsed-depths-the-ultimate-deep-dark-experience','wisps-deep-dark']},
  {title:'Мир паразитов',projects:['100-days-spores-infection-out-breaks','parasite']},
  {title:'Путешествия на ТАРДИС',projects:['tardis-universe-modpack','adventures-of-the-tardis']},

  {title:'Средневековая стройка',projects:['medieval-heaven','herbstlande']},
  {title:'Нашествие скалка',projects:['sculk-horde-survival','evolved-sculk-apocalypse']},
  {title:'Небесное царство Aether',projects:['aether-enhanced','aetherplus']},
  {title:'Путешествия по измерениям',projects:['dimensional','dimensional-drift-realms-beyond']},

  {title:'Экспертное производство',projects:['foundation-expert','the-answer-beyond-expert']},
  {title:'Тренировка PvP',projects:['theobalds-pvp-map','fogpvp-crystal-pvp-modpack']},
  {title:'Хардкорное выживание',projects:['ultra-hardcore','better-than-wolves-hardcore-plus']},
  {title:'Спидран',projects:['speedrun','minecraftspeedrunning']},

  {title:'Бои в стиле Souls',projects:['eternal-trail','rabbits-soulslike-rpg']},
  {title:'Вечер BedWars',projects:['bwp','enhanced-bedwars']},
  {title:'Инструменты строителя',projects:['tools-for-builders','buildersessentials']},
  {title:'Minecraft в VR',projects:['vr-starter-pack','vivecraft-plus']},

  {title:'Заклинания Ars Nouveau',projects:['create-nouveau','create-x-ars-nouveau']},
  {title:'Охота на беглеца',projects:['manhuntpack','manhunt-modpack']},
  {title:'В глубинах океана',projects:['subnautica-in-mc','no-mans-sea']},
  {title:'Игра с геймпадом',projects:['controllercraft','optimized-for-controllers']},

  {title:'Заброшенные поселения и деревни',projects:['better_villages','villages-vindicators-ii']},
  {title:'Трассы для паркура',projects:['castle-exaroton-parkour-challenge','moon-exaroton-parkour-challenge']},
  {title:'Назад к старому Minecraft',projects:['so-retro','retro-style']},
  {title:'Съёмка и монтаж',projects:['cinematic-pack','create-cinematic']},

  {title:'Научная фантастика',projects:['star-factory','sci-fantasy-mc']},
  {title:'Загадки и головоломки',projects:['creative-co-operation','lumegrins-advent-masiks-puzzle-dungeon']},
  {title:'Жизнь под землёй',projects:['underworld-smp-modpack','cavestone']},
  {title:'Превращаем мир в мультфильм',projects:['cams-cartoonied','cartoonmc']},

  {title:'Тёмное фэнтези',projects:['the-dark-fantasy','dark-fantasy']},
  {title:'Побег из комнаты',projects:['project-cure','fishs-create-a-halloween-escape-room']},
  {title:'Новое поколение миров',projects:['vanila_world_reloaded','better-world-generation']},
  {title:'Реалистичное выживание',projects:['realistic-survival','realismcraft']},

  {title:'Фабрика на воздушном острове',projects:['skyblock-challenge','create-strongbox']},
  {title:'Трамвайное депо',projects:['create-trains-trams','all-the-trains-mtr']},
  {title:'Заповедник юрского периода',projects:['dinosaurs-extinction-park','prehistoric-world-modpack']},
  {title:'Караван по пустыне',projects:['thrites-desert-survival','desert_wastelands']},
  {title:'Завод с компьютерным управлением',projects:['create-computers-aeronautics','helloworldcc']},
  {title:'Деревня ремесленников',projects:['medieval-heaven','herbstlande']},
  {title:'Корабль и карта сокровищ',projects:['piratescraft','pirates-domain']},
  {title:'Зимняя база в глуши',projects:['eternal-winter-frozen-survival','100-days-winter-survival-hardcore']},
  {title:'Семейная сыроварня и ферма',projects:['society-sunlit-valley','farmers-paradise']},
  {title:'Дуэли на кристаллах',projects:['fogpvp-crystal-pvp-modpack','theobalds-pvp-map']},
  {title:'Обсерватория и космодром',projects:['ad-astra-remastered','the-ultimate-space-exploration-project']},
  {title:'Город после катастрофы',projects:['zombie-apocalypse-reborn','day-of-the-dead-zombie-apocalypse']},
  {title:'Тайны забытых руин',projects:['spells-swords-and-dungeons-forge','mc-java-x-mc-dungeons']},
  {title:'Оранжерея с магией',projects:['build-with-botania-and-create','botania-plus-plus']},
  {title:'Пути через Нижний мир',projects:['dimensional-drift-realms-beyond','dimensional']},
  {title:'Посёлок на побережье',projects:['tropicaland','platano-tropical-adventure']},
  {title:'Лаборатория аномалий',projects:['the-scp','scp-foundation']},
  {title:'Мастерская автоматонов',projects:['create_plus','create-too-many-addons']},
  {title:'Прокачка воина',projects:['swords-and-skills','chronicles-of-the-lost-lands']},
  {title:'Кабина машиниста',projects:['all-the-trains-mtr','create-trains-trams']},
  {title:'Запасы перед морозами',projects:['100-days-winter-survival-hardcore','eternal-winter-frozen-survival']},
  {title:'Охота за редкими Cobblemon',projects:['cobbleverse','cobblemon-fabric']},
  {title:'Арена на выживание',projects:['dungeons-and-bosses','all-the-bosses']},
  {title:'Усадьба с конюшней',projects:['homestead-horses','horse-upgrades-girlcoolkidy123450']},
  {title:'Готовка из своего урожая',projects:['cinematic-cooking','ultra-cooking']},
  {title:'Кабинет зельеварения',projects:['saphs-witchcraft','elden-witchcraft']},
  {title:'Модульный склад',projects:['create-strongbox','clw']},
  {title:'Городская съёмка',projects:['cinematic-pack','create-cinematic']},
  {title:'Разведка заражённой зоны',projects:['100-days-spores-infection-out-breaks','parasite']},
  {title:'Укрытие на морской платформе',projects:['abandoned-rig','endless-ocean-survival']},
  {title:'Кристаллы и эльфийские сады',projects:['lavendre','jarparzs-angel-gardens']},
  {title:'Механизмы без модов',projects:['redstoned','rso']},
  {title:'Ралли по бездорожью',projects:['cars-and-plane','creative-chaos-guns-cars-blocks']},
  {title:'Музей ископаемых',projects:['fossils-archeology-unearthed','fossils-archeology-plus']},
  {title:'Короткие забеги на время',projects:['speedrun','minecraftspeedrunning']},
  {title:'Сам себе архитектор',projects:['tools-for-builders','buildersessentials']},
  {title:'Турнир по BedWars',projects:['bwp','enhanced-bedwars']},
  {title:'В поисках воздушных храмов',projects:['aether-enhanced','aetherplus']},
  {title:'База на краю заражения',projects:['sculk-horde-survival','evolved-sculk-apocalypse']},
  {title:'Следами пропавшей экспедиции',projects:['from-the-caves','caves-nightmares']},
  {title:'Ресторан на своей ферме',projects:['ultra-cooking','society-sunlit-valley']},
  {title:'Сад с ручными зверями',projects:['zoo-craft','more-animals']},
  {title:'Мастерская звёздных машин',projects:['star-factory','sci-fantasy-mc']},
  {title:'Строим ратушу и колонию',projects:['minecolonies-plus','minecolonies-extra']},
  {title:'В поисках храма в джунглях',projects:['amazon-rainforest-survival','voyages-prehistoric-jungle']},
  {title:'Улочки старого города',projects:['medieval-heaven','minecraftcity']},
  {title:'Проклятая деревня',projects:['vampires-werewolfs-and-hunters','vampirereborn']},
  {title:'Рыбалка с домиком у воды',projects:['floatfishing','the-fishing-pack']},
  {title:'Охота за драконьими яйцами',projects:['dragon-realm','of-scales-and-claws']},
  {title:'Дуэль на трассе паркура',projects:['castle-exaroton-parkour-challenge','moon-exaroton-parkour-challenge']}
 ];
 const trackedMods = [
  {name:'Create',modrinth:'LNytGWDc',curseforge:'328085'},
  {name:'Cobblemon',modrinth:'MdwFAVRL',curseforge:'687131'},
  {name:'Sodium',modrinth:'AANobbMI',curseforge:'394468'},
  {name:'Distant Horizons',modrinth:'uCdwusMi',curseforge:'508933'}
 ];
 const themesPerDay = 4;
 const rotationDays = Math.ceil(themes.length / themesPerDay);
 function dailyThemes(now = Date.now()) {
  const localDate = new Date(now);
  const dayIndex = Date.UTC(localDate.getFullYear(),localDate.getMonth(),localDate.getDate()) / day;
  const offset = (dayIndex % rotationDays) * themesPerDay;
  const cycle = Math.floor(dayIndex / rotationDays);
  const picks = Array.from({length:themesPerDay},(_,index)=>themes[(offset+index)%themes.length]);
  return {dayIndex,cycle,picks};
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
