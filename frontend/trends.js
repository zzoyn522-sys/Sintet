import {catalogDescription,catalogText} from './data/workshop-translation.js';

(() => {
 const q = selector => document.querySelector(selector);
 const screen = q('#trends');
 const toggle = q('#trends-toggle');
 const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
 let viewMotion;
 reducedMotion.addEventListener('change',event=>{if(event.matches) viewMotion?.cancel();});
 q('#trends-server-cards').after(q('#trends-servers-status'));
 const cache = new Map(), pending = new Map();
 const renderedProjects = new Map();
 const providers = {mods:'modrinth',modpacks:'modrinth',shaders:'modrinth',resources:'modrinth'};
 const projectModes = {mods:'fresh',modpacks:'fresh',shaders:'popular',resources:'popular'};
 let visualKind = 'shaders';
 const editorial = window.SintetTrendsEditorial;
 const serverCards = new Map();
 let serverRegion = storage.get('trends.serverRegion','all');
 let offlineOnly = storage.get('trends.offlineOnly','false') === 'true';
 if (!['all','cis','eu'].includes(serverRegion)) serverRegion = 'all';
 const preferredRegion = () => {
  const country = new Intl.Locale(navigator.language || 'en-US').maximize().region;
  if (['RU','BY','KZ','AM','AZ','KG','MD','TJ','TM','UZ','GE','UA'].includes(country)) return 'cis';
  if (['AT','BE','BG','HR','CY','CZ','DK','EE','FI','FR','DE','GR','HU','IE','IT','LV','LT','LU','MT','NL','PL','PT','RO','SK','SI','ES','SE','GB','CH','IS','LI','NO','RS'].includes(country)) return 'eu';
  return 'global';
 };
 const featuredProjects = [
  {kind:'modpacks',title:'Сборка за последние 7 дней',empty:'За последние 7 дней новых сборок нет'},
  {kind:'shaders',title:'Шейдеры за последние 7 дней',empty:'За последние 7 дней новых шейдеров нет'}
 ];
 const week = 7 * 86400000;
 const featuredRefreshInterval = 60 * 60 * 1000;
 const serverPageSize = 24;
 let currentView = 'overview', serverRequest = null, serverItems = [], serverPayload = null, serverUpdatedAt = 0, serverPageIndex = 0;
 let featuresRequest, featuredCheckedAt = 0, serverTimer, themeTimer;
 const featuredPicks = new Map();
 const api = () => window.go?.main?.App;
 const t = value => window.SintetText?.translate(value) || value;
 const label = provider => provider === 'curseforge' ? 'CurseForge' : 'Modrinth';
 const logo = provider => provider === 'curseforge' ? 'assets/launcher-import/curseforge.svg' : 'assets/launcher-import/modrinth.svg';
 const freshDays = 14, popularDownloads = 1000, projectLimit = 12, projectPageSize = 20, projectMaxPages = 4;
 const serverRefreshInterval = 3 * 60 * 1000;
 const compact = value => new Intl.NumberFormat(document.documentElement.lang || 'ru',{notation:'compact',maximumFractionDigits:1}).format(value || 0);
 function publicationAge(createdAt) {
  const timestamp = Date.parse(createdAt || '');
  if (!Number.isFinite(timestamp) || timestamp > Date.now()) return '';
  const days = Math.floor((Date.now()-timestamp)/86400000);
  return new Intl.RelativeTimeFormat(document.documentElement.lang || 'ru',{numeric:'auto'}).format(-days,'day');
 }
 const text = (tag, className, value) => {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (value != null) element.textContent = value;
  return element;
 };
 function setStatus(kind, message, error = false) {
  const status = q(`#trends-${kind}-status`);
  status.hidden = !message;
  status.textContent = message ? t(message) : '';
  status.classList.toggle('is-error',error);
 }
 function projectButton(item, kind, title = 'В мастерскую') {
  const open = text('button','trends-project-open');
  open.type = 'button';
  const caption = text('span','',title === null ? item.name : t(title));
  if (title === null) caption.dataset.noTranslate = '';
  open.append(caption,document.createTextNode(' →'));
  open.onclick = async () => {
   try {
    const openProject = window.SintetWorkshop?.openCatalogProject;
    if (!openProject) throw new Error(t('Мастерская ещё загружается'));
    await openProject({...item,kind});
   } catch (error) { window.toast?.(String(error?.message || error)); }
  };
  return open;
 }
 function providerBadge(provider) {
  const brand = text('span','trends-brand');
  const source = text('img');
  source.src = logo(provider);
  source.alt = '';
  brand.append(source,text('span','',label(provider)));
  return brand;
 }
 function visualRating(item, kind) {
  const tags = item.tags || [];
  if (kind === 'resources') return tags.find(value=>/^\d+x$/i.test(value)) || '';
  const tiers = {potato:'Lite',low:'Lite',medium:'Medium',high:'Ultra',screenshot:'Ultra'};
  const levels = [...new Set(tags.map(value=>tiers[value]).filter(Boolean))];
  return levels.length ? t('Нагрузка по каталогу')+': '+levels.join(' / ') : '';
 }
 function projectCard(item, kind, feature) {
  const visualProject = !feature && (kind === 'shaders' || kind === 'resources');
  const card = text('article',feature ? 'trends-project-card trends-feature-card' : visualProject ? 'trends-project-card trends-visual-card' : 'trends-project-card');
  const visual = text('div','trends-project-visual');
  const preview = text('img','trends-project-preview');
  preview.alt = '';
  preview.loading = 'lazy';
  preview.referrerPolicy = 'no-referrer';
  const gallery = [...new Set([item.preview,...(item.screenshots||[])].filter(url=>url && url !== item.icon))].slice(0,visualProject ? 6 : 4);
  const fallback = item.icon || '';
  if (gallery[0] || fallback) preview.src = gallery[0] || fallback;
  if (!gallery.length || gallery[0] === item.icon) visual.dataset.logoOnly = 'true';
  preview.onerror = () => {
   if (fallback && preview.src !== fallback) { preview.src = fallback; visual.dataset.logoOnly = 'true'; }
   else { preview.removeAttribute('src'); visual.dataset.logoOnly = 'true'; }
  };
  visual.append(preview);
  if (feature) visual.append(text('span','trends-feature-label',t(feature.title)));
  if (item.icon && !visualProject) {
   const icon = text('span','trends-project-icon');
   const image = text('img'); image.src = item.icon; image.alt = ''; image.loading = 'lazy'; image.referrerPolicy = 'no-referrer'; image.onerror = () => icon.remove();
   icon.append(image); visual.append(icon);
  }

  const body = text('div','trends-project-body');
  const meta = text('div','trends-project-meta');
  meta.append(providerBadge(item.provider));
  const age = visualProject ? '' : publicationAge(item.createdAt);
  if (age) meta.append(text('span','trends-project-stat',age));
  if (item.downloads != null && Number.isFinite(Number(item.downloads))) {
   meta.append(text('span','trends-project-stat',compact(item.downloads)+' '+t('загрузок')));
  }
  const title = text('h3','',item.name || t('Без названия')); title.dataset.noTranslate = '';
  const description = catalogDescription(item.description || '');
  description.dataset.noTranslate = '';
  const tags = text('div','trends-project-tags');
  for (const value of [...(item.loaders||[]).slice(0,2),...(item.games||[]).slice(-1)]) tags.append(text('span','',value[0]?.toUpperCase()+value.slice(1)));
  const rating = visualProject ? visualRating(item,kind) : '';
  if (rating) visual.append(text('span','trends-feature-label trends-visual-tier',rating));
  const facts = text('div','trends-project-facts');
  if (item.author) { const author=text('span','',item.author); author.dataset.noTranslate=''; facts.append(author); }
  const actions = text('div','trends-project-actions');
  actions.append(facts,projectButton(item,kind));
  body.append(meta,title,description,tags,actions);
  card.append(visual,body);
  if (gallery.length > 1 && !feature) {
   const thumbs = text('div','trends-project-thumbs');
   gallery.forEach((src,index)=>{
    const button=text('button','',null); button.type='button'; button.setAttribute('aria-label',t('Показать изображение')+' '+(index+1)); button.setAttribute('aria-pressed',String(index===0));
    const image=text('img'); image.src=src; image.alt=''; image.loading='lazy'; image.referrerPolicy='no-referrer'; button.append(image);
    button.onclick=()=>{preview.src=src;visual.dataset.logoOnly=String(src===item.icon);thumbs.querySelectorAll('button').forEach((other,i)=>other.setAttribute('aria-pressed',String(i===index)))};
    thumbs.append(button);
   });
   if (visualProject) card.insertBefore(thumbs,body);
   else body.insertBefore(thumbs,actions);
  }
  return card;
 }
 const isWeeklyProject = (item, now) => {
  const published = Date.parse(item?.createdAt || '');
  return Boolean(item?.id) && published >= now-week && published <= now;
 };
 function renderFeaturedMessage(slot, feature, message) {
  slot.replaceChildren(text('span','trends-feature-message-label',t(feature.title)),text('p','',t(message)));
 }
 async function loadFeatured(force = false) {
  if (featuresRequest) return featuresRequest;
  const now = Date.now();
  const expired = [...featuredPicks.values()].some(item=>!isWeeklyProject(item,now));
  if (!force && !expired && now-featuredCheckedAt < featuredRefreshInterval) return;
  featuresRequest = Promise.all(featuredProjects.map(async feature => {
   const slot = q(`[data-trends-feature="${feature.kind}"]`);
   let previous = featuredPicks.get(feature.kind);
   if (!isWeeklyProject(previous,now)) {
    previous = null;
    featuredPicks.delete(feature.kind);
    renderFeaturedMessage(slot,feature,'Загружаем подборку…');
   }
   try {
    const result = await api().SearchModsFiltered('modrinth','',0,{
     kind:feature.kind,sort:'downloads',createdAfter:Math.floor((now-week)/1000)
    });
    const item = (result?.items || []).find(candidate=>candidate.kind === feature.kind && isWeeklyProject(candidate,Date.now()));
    if (item) {
     if (item.id !== previous?.id || item.downloads !== previous.downloads) {
      slot.replaceChildren(projectCard(item,feature.kind,feature));
     }
     featuredPicks.set(feature.kind,item);
    } else {
     featuredPicks.delete(feature.kind);
     renderFeaturedMessage(slot,feature,feature.empty);
    }
    return true;
   } catch {
    if (!previous) renderFeaturedMessage(slot,feature,'Не удалось загрузить подборку');
    return false;
   }
  })).then(results=>{
   if (results.every(Boolean)) featuredCheckedAt = Date.now();
  }).finally(() => { featuresRequest = null; });
  return featuresRequest;
 }
 const projectMode = kind => currentView === 'overview' ? 'fresh' : projectModes[kind];
 function renderProjects(kind, mode, items, key) {
  const cards = q(`#trends-${kind}-cards`);
  if (renderedProjects.get(kind) !== items) {
   cards.replaceChildren(...items.map(item=>projectCard(item,kind)));
   renderedProjects.set(kind,items);
  }
  cards.dataset.projectKey = key;
  setStatus(kind,items.length ? '' : mode === 'fresh' ? 'Пока нет проектов за последние 14 дней' : 'Пока нет проектов');
 }
 async function loadProjects(kind, provider = providers[kind], force = false) {
  const mode = projectMode(kind);
  const key = `${kind}:${provider}:${mode}`;
  const selected = () => projectMode(kind) === mode && providers[kind] === provider;
  const section = q(`[data-trends-section="${kind}"]`);
  if (section) {
   const freshTitle = kind === 'mods' ? 'Новые моды' : 'Новые сборки';
   const popularTitle = kind === 'mods' ? 'Популярные моды' : 'Популярные сборки';
   section.querySelector('h2').textContent = t(mode === 'fresh' ? freshTitle : popularTitle);
   section.querySelector('[data-trends-project-caption]').textContent = t(mode === 'fresh' ?
    'За последние 14 дней · сначала проекты от 1 000 скачиваний' : 'По общему числу скачиваний');
  }
  if (!force && cache.has(key)) { renderProjects(kind,mode,cache.get(key),key); return; }
  const cards = q(`#trends-${kind}-cards`);
  if (cards.dataset.projectKey && cards.dataset.projectKey !== key) {
   cards.replaceChildren();
   delete cards.dataset.projectKey;
   renderedProjects.delete(kind);
  }
  if (!cards.childElementCount) setStatus(kind,'Загружаем подборку…');
  if (pending.has(key)) return pending.get(key);
  const task = (async () => {
   try {
    const itemsByID = new Map();
    const now = Date.now();
    const cutoff = now - freshDays * 86400000;
    const fresh = mode === 'fresh';
    let offset = 0;
    for (let pageIndex = 0; pageIndex < projectMaxPages && itemsByID.size < projectLimit; pageIndex++) {
     const result = await api().SearchModsFiltered(provider,'',offset,{
      kind,sort:fresh && provider === 'curseforge' ? 'newest' : 'downloads',
      ...(fresh && provider === 'modrinth' ? {createdAfter:Math.floor(cutoff/1000)} : {})
     });
     const page = result?.items || [];
     for (const item of page) {
      const created = Date.parse(item.createdAt || '');
      if (item.id && (!fresh || created >= cutoff && created <= now)) itemsByID.set(item.id,item);
     }
     if (page.length < projectPageSize || result?.next === false) break;
     const nextOffset = Number(result?.nextOffset);
     offset = Number.isFinite(nextOffset) && nextOffset > offset ? nextOffset : offset + page.length;
    }
    const items = [...itemsByID.values()].sort((a,b)=>{
     if (!fresh) return Number(b.downloads)-Number(a.downloads);
     const hitA = Number(a.downloads) >= popularDownloads;
     const hitB = Number(b.downloads) >= popularDownloads;
     if (hitA !== hitB) return Number(hitB)-Number(hitA);
     return hitA ? Number(b.downloads)-Number(a.downloads) || Date.parse(b.createdAt)-Date.parse(a.createdAt) :
      Date.parse(b.createdAt)-Date.parse(a.createdAt);
    }).slice(0,projectLimit);
    cache.set(key,items);
    if (selected()) renderProjects(kind,mode,items,key);
   } catch {
    if (selected()) setStatus(kind,'Не удалось загрузить подборку',true);
   } finally { pending.delete(key); }
  })();
  pending.set(key,task);
  return task;
 }
 function selectProjects(kind, provider = providers[kind], mode = projectModes[kind]) {
  providers[kind] = provider;
  projectModes[kind] = mode;
  screen.querySelectorAll(`[data-trend-provider-group="${kind}"] [data-provider]`).forEach(button=>{
   button.setAttribute('aria-pressed',String(button.dataset.provider === provider));
  });
  screen.querySelectorAll(`[data-trend-mode-group="${kind}"] [data-mode]`).forEach(button=>{
   button.setAttribute('aria-pressed',String(button.dataset.mode === mode));
  });
  void loadProjects(kind,provider);
 }
 function visualGallery(kind = visualKind, provider = providers[kind], force = false) {
  visualKind = kind;
  providers[kind] = provider;
  screen.querySelectorAll('[data-trend-visual]').forEach(button=>{
   button.setAttribute('aria-pressed',String(button.dataset.trendVisual === kind));
  });
  screen.querySelectorAll('[data-trend-visual-panel]').forEach(panel=>{ panel.hidden = panel.dataset.trendVisualPanel !== kind; });
  screen.querySelectorAll('[data-trend-visual-source] [data-provider]').forEach(button=>{
   button.setAttribute('aria-pressed',String(button.dataset.provider === provider));
  });
  return loadProjects(kind,provider,force);
 }
 function themeCard(theme, item) {
  const card = text('article','trends-theme-card');
  const cover = text('div','trends-theme-cover');
  const artwork = item.preview || item.icon;
  if (artwork) {
   const image = text('img');
   image.alt = ''; image.loading = 'lazy'; image.decoding = 'async'; image.referrerPolicy = 'no-referrer';
   if (artwork === item.icon) cover.dataset.icon = 'true';
   image.onerror = () => image.remove();
   image.src = artwork;
   cover.append(image);
  }
  const body = text('div','trends-theme-body');
  const name = text('p','',item.name);
  name.dataset.noTranslate = '';
  body.append(text('h3','',t(theme.title)),name,providerBadge(item.provider),projectButton(item,'modpacks','Открыть сборку'));
  card.append(cover,body);
  return card;
 }
 async function loadThemes(force = false) {
  const {dayIndex,cycle,picks} = editorial.dailyThemes();
  if (!force && cache.get('themes') === dayIndex) return;
  const request = 'themes:'+dayIndex;
  if (pending.has(request)) return pending.get(request);
  const grid = q('#trends-theme-cards');
  if (grid.dataset.day !== String(dayIndex)) {
   grid.replaceChildren();
   grid.dataset.day = String(dayIndex);
  }
  if (!grid.childElementCount) setStatus('themes','Загружаем подборку…');
  const task = Promise.allSettled(picks.map(async theme=>{
   const index = cycle % theme.projects.length;
   for (let i=0; i<theme.projects.length; i++) {
    try {
     const project = await api().ModDetails('modrinth',theme.projects[(index+i)%theme.projects.length]);
     if (project?.id && project.kind === 'modpacks') return themeCard(theme,project);
    } catch { /* Try the other curated modpack for this theme. */ }
   }
   return null;
  })).then(results=>{
   if (grid.dataset.day !== String(dayIndex)) return;
   const cards = results.flatMap(result=>result.status === 'fulfilled' && result.value ? [result.value] : []);
   if (cards.length) grid.replaceChildren(...cards);
   if (cards.length === picks.length) cache.set('themes',dayIndex);
   setStatus('themes',cards.length ? '' : 'Не удалось загрузить подборку',!cards.length);
  }).finally(()=>pending.delete(request));
  pending.set(request,task);
  return task;
 }
 function scheduleThemeRotation() {
  clearTimeout(themeTimer);
  if (currentView !== 'overview' || screen.classList.contains('hidden')) return;
  const midnight = new Date();
  midnight.setHours(24,0,0,0);
  themeTimer = setTimeout(() => {
   if (currentView !== 'overview' || screen.classList.contains('hidden')) return;
   void loadThemes();
   scheduleThemeRotation();
  },Math.max(1,midnight.getTime()-Date.now()));
 }
 function majorCard(item, update) {
  const card = text('article','trends-major-card');
  const icon = text('div','trends-major-icon',(item.name || '?').slice(0,1).toUpperCase());
  if (item.icon) {
   const image = text('img');
   image.alt = ''; image.loading = 'lazy'; image.referrerPolicy = 'no-referrer';
   image.onerror = () => image.remove();
   image.src = item.icon;
   icon.append(image);
  }
  const copy = text('div','trends-major-copy');
  const name = text('h3','',item.name);
  name.dataset.noTranslate = '';
  const version = update.previous ? update.previous+' → '+update.number : update.number;
  const meta = text('div','trends-project-meta');
  meta.append(providerBadge(item.provider),text('span','trends-project-stat',publicationAge(update.date)));
  copy.append(name,text('p','trends-major-version',version),meta);
  if (update.games.length) {
   const games = update.games.slice(0,3).join(', ');
   copy.append(text('p','trends-major-games',(update.newGame ? t('Новая поддержка')+' · ' : '')+'Minecraft '+games));
  }
  card.append(icon,copy,projectButton(item,'mods'));
  return card;
 }
 async function loadMajorUpdates(force = false) {
  const cached = cache.get('major');
  if (!force && cached && Date.now()-cached < featuredRefreshInterval) return;
  if (pending.has('major')) return pending.get('major');
  const grid = q('#trends-major-cards');
  if (!grid.childElementCount) setStatus('major','Проверяем обновления…');
  const task = Promise.allSettled(editorial.trackedMods.map(async mod=>{
   const sources = await Promise.allSettled(['modrinth','curseforge'].map(async provider=>{
    const history = await api().TrendsReleaseHistory(provider,mod[provider]);
    return (history || []).map(record=>({...record,provider}));
   }));
   if (sources.every(source=>source.status === 'rejected')) throw new Error(mod.name);
   const history = sources.flatMap(source=>source.status === 'fulfilled' ? source.value : []);
   const update = editorial.majorUpdate(history,mod.name);
   if (!update) return null;
   for (const provider of [...new Set([update.provider,'modrinth','curseforge'])]) {
    try {
     const project = await api().ModDetails(provider,mod[provider]);
     if (project?.id) return {date:update.date,card:majorCard(project,update)};
    } catch { /* Try the same project's other catalog entry. */ }
   }
   return null;
  })).then(results=>{
   const cards = results.flatMap(result=>result.status === 'fulfilled' && result.value ? [result.value] : [])
    .sort((a,b)=>Date.parse(b.date)-Date.parse(a.date));
   const unavailable = results.every(result=>result.status === 'rejected');
   if (!unavailable) {
    cache.set('major',Date.now());
    grid.replaceChildren(...cards.map(entry=>entry.card));
   }
   setStatus('major',unavailable ? 'Не удалось проверить обновления' : cards.length ? '' : 'За последние 30 дней крупных обновлений нет',unavailable);
  }).finally(()=>pending.delete('major'));
  pending.set('major',task);
  return task;
 }
 async function loadNews(force = false) {
  if (cache.has('news') && !force) return;
  setStatus('news','Загружаем новости…');
  try {
   const entries = await api().MinecraftNews();
   cache.set('news',entries || []);
   renderNews(entries || []);
  } catch { setStatus('news','Не удалось загрузить новости',true); }
 }
 function renderNews(entries) {
  const cards = q('#trends-news-cards');
  const chosen = [...entries].sort((a,b)=>(Date.parse(b.date)||0)-(Date.parse(a.date)||0)).slice(0,8);
  if (!chosen.length) { cards.replaceChildren(); setStatus('news','Пока нет новостей'); return; }
  cards.replaceChildren(...chosen.map(entry=>{
   const card = text('article','trends-news-card');
   const cover = text('div','trends-news-cover');
   if (entry.image) {
    const image = text('img');
    image.src = entry.image;
    image.alt = '';
    image.loading = 'lazy';
    image.decoding = 'async';
    image.referrerPolicy = 'no-referrer';
    image.onerror = () => image.remove();
    cover.append(image);
   }
   const title = catalogText(text('h3'),entry.title);
   title.dataset.noTranslate = '';
   const meta = text('div','trends-news-meta');
   meta.append(text('span','','Minecraft.net'));
   if (Number.isFinite(Date.parse(entry.date))) {
    const date = text('time','',new Intl.DateTimeFormat(document.documentElement.lang,{day:'numeric',month:'short',timeZone:'UTC'}).format(new Date(entry.date)));
    date.dateTime = entry.date;
    meta.append(date);
   }
   const open = text('button','trends-project-open');
   open.append(text('span','',t('Читать')),document.createTextNode(' ↗'));
   open.type = 'button';
   open.onclick = async () => { try { await api().OpenMinecraftNews(entry.link); } catch (error) { window.toast?.(String(error?.message || error)); } };
   const body = text('div','trends-news-body');
   body.append(meta,title,open);
   card.append(cover,body);
   return card;
  }));
  setStatus('news','');
 }
 const serverLanguage = () => {
  const locale = (document.documentElement.lang || navigator.language || 'ru').toLowerCase();
  const code = locale.split('-')[0];
  return ['en','es','de','pt','fr','ru','tr'].includes(code) ? code : '';
 };
 const serverNumber = value => new Intl.NumberFormat(document.documentElement.lang || navigator.language || 'ru').format(value || 0);
 const serverHosts = ['minecraftservers.gg','minecraft-java-servers.com','fly-monitoring.net','mclist.ru','monitoringminecraft.com'];
 function serverMode(value) {
  const labels = {survival:'Выживание',minigames:'Мини-игры',skyblock:'Скайблок',creative:'Креатив',pvp:'PvP',rpg:'RPG',parkour:'Паркур',vanilla:'Ванильный'};
  const label = labels[String(value || '').toLowerCase()];
  return label ? t(label) : value;
 }
 function updateServerOnline(live, server) {
   const max = Number(server.players_max);
   const count = serverNumber(server.players)+(max > 0 ? ' / '+serverNumber(max) : '');
   live.setAttribute('aria-label',count+' '+t('онлайн'));
   if (live.lastChild.data !== count) live.lastChild.data = count;
 }
 function serverCard(server) {
   const card = text('article','trends-server-card');
   const iconURL = `https://api.mcsrvstat.us/icon/${encodeURIComponent(server.address)}`;
   const initial = (server.name || server.address || '?').trim().slice(0,1).toUpperCase();
   const art = text('div','trends-server-art',initial);
   art.setAttribute('aria-hidden','true');
   const artImage = text('img');
   artImage.alt = ''; artImage.loading = 'lazy'; artImage.decoding = 'async'; artImage.referrerPolicy = 'no-referrer';
   artImage.onload = () => { artImage.dataset.loaded = 'true'; };
   artImage.onerror = () => artImage.remove();
   artImage.src = iconURL;
   art.append(artImage);
   const top = text('div','trends-server-top');
   const mark = text('span','trends-server-mark',initial);
   mark.setAttribute('aria-hidden','true');
   const icon = text('img');
   icon.alt = ''; icon.loading = 'lazy'; icon.referrerPolicy = 'no-referrer';
   icon.src = iconURL;
   icon.onerror = () => icon.remove();
   mark.append(icon);
   const title = text('div','trends-server-title');
   const nameRow = text('div','trends-server-name-row');
   nameRow.append(text('h3','',server.name || server.address));
   const modes = text('div','trends-server-modes');
   (server.gamemodes || []).slice(0,3).forEach(mode=>modes.append(text('span','',serverMode(mode))));
   if (server.version && !modes.childElementCount) modes.append(text('span','',server.version));
   if (!modes.childElementCount) modes.append(text('span','',t('Java Edition')));
   if (server.cracked === true) modes.append(text('span','',t('Без лицензии')));
   title.append(nameRow,modes);
   const live = text('span','trends-server-live');
   live.append(text('span','trends-server-online-dot'),document.createTextNode(''));
   const address = text('code','trends-server-address',server.address);
   const actions = text('div','trends-server-actions');
   const copy = text('button','trends-copy');
   copy.type = 'button';
   copy.setAttribute('aria-label',t('Копировать адрес'));
   copy.innerHTML = '<svg viewBox="0 0 20 20" aria-hidden="true"><rect x="7" y="7" width="9" height="9" rx="2"/><path d="M5 13H4V4h9v1"/></svg>';
   copy.append(text('span','',t('Копировать')));
   copy.onclick = async () => { try { await navigator.clipboard.writeText(server.address); window.toast?.(t('Адрес скопирован')); } catch { window.toast?.(t('Не удалось скопировать адрес')); } };
   const website = text('button','trends-site');
   website.append(text('span','',t('Подробнее')),document.createTextNode(' →'));
   website.type = 'button';
   website.onclick = async () => {
    try {
     const link = new URL(server.url);
     if (link.protocol !== 'https:' || !serverHosts.includes(link.hostname)) throw new Error(t('Недопустимая ссылка'));
     await api().OpenWorkshopAuthorLink(link.href);
    } catch (error) { window.toast?.(String(error?.message || error)); }
   };
   const play = text('button','trends-server-play',t('Играть'));
   play.type = 'button';
   play.onclick = async () => {
    play.disabled = true;
    try { await window.SintetLauncher.playServer(server.address); }
    finally { play.disabled = false; }
   };
   actions.append(play,website);
   top.append(mark,title,live);
   const content = text('div','trends-server-content');
   const addressBar = text('div','trends-server-address-bar');
   addressBar.append(address,copy);
   content.append(top);
   if (server.description?.trim()) {
    const description = catalogDescription(server.description.trim());
    description.className = 'trends-server-description';
    description.dataset.noTranslate = '';
    content.append(description);
   }
   content.append(addressBar,actions);
   card.append(art,content);
   return {card,live};
 }
 function renderServers() {
  const cards = q('#trends-server-cards');
  const available = serverItems.filter(server=>(serverRegion === 'all' || server.region === serverRegion) && (!offlineOnly || server.cracked === true));
  const pageCount = Math.ceil(available.length/serverPageSize);
  serverPageIndex = Math.min(serverPageIndex,Math.max(0,pageCount-1));
  const start = serverPageIndex*serverPageSize;
  const shown = currentView === 'overview' ? available.slice(0,3) : available.slice(start,start+serverPageSize);
  q('#trends-server-no-matches').hidden = !serverItems.length || !!available.length;
  const visible = new Set(shown.map(server=>server.address));
  for (const [address, entry] of serverCards) {
   if (visible.has(address)) continue;
   entry.card.remove();
   serverCards.delete(address);
  }
  let cursor = cards.firstElementChild;
  for (const server of shown) {
   const key = JSON.stringify([server.name,server.gamemodes,server.version,server.description,server.url,server.cracked]);
   let entry = serverCards.get(server.address);
   if (!entry || entry.key !== key) {
    if (entry?.card === cursor) cursor = cursor.nextElementSibling;
    entry?.card.remove();
    entry = {...serverCard(server),key};
    serverCards.set(server.address,entry);
   }
   updateServerOnline(entry.live,server);
   if (entry.card !== cursor) cards.insertBefore(entry.card,cursor);
   cursor = entry.card.nextElementSibling;
  }
  const summary = q('#trends-server-summary');
  if (summary) summary.textContent = `${serverNumber(available.length)} ${t('серверов сейчас онлайн')}`;
  const updated = q('#trends-server-updated');
  if (updated && serverPayload?.generated_at) {
   const date = new Date(serverPayload.generated_at);
   updated.textContent = `${t('Данные обновлены')} ${new Intl.DateTimeFormat(document.documentElement.lang || navigator.language || 'ru',{hour:'2-digit',minute:'2-digit'}).format(date)}`;
  }
  q('#trends-server-pager').hidden = currentView !== 'servers' || pageCount < 2;
  q('#trends-server-page').textContent = `${serverNumber(serverPageIndex+1)} / ${serverNumber(pageCount)}`;
  q('#trends-server-prev').disabled = serverPageIndex === 0;
  q('#trends-server-more').disabled = serverPageIndex+1 >= pageCount;
 }
 async function loadServers(force = false) {
  if (serverRequest) return serverRequest;
  if (!force && serverPayload && Date.now() - serverUpdatedAt < serverRefreshInterval) { renderServers(); return; }
  if (!serverItems.length) setStatus('servers','Загружаем список серверов…');
  const task = (async () => {
   try {
    const payload = await api().TrendsServers();
    if (!Array.isArray(payload?.servers)) throw new Error('Invalid server list');
    serverPayload = payload;
    const language = serverLanguage();
    const region = preferredRegion();
    const sorted = payload.servers
     .filter(server=>server?.online === true && Number(server.players) > 0 && server.address && server.name)
     .sort((a,b)=>Number(b.region === region)-Number(a.region === region) ||
      Number(Boolean(b.languages?.includes(language)))-Number(Boolean(a.languages?.includes(language))) || Number(b.players)-Number(a.players));
    const byAddress = new Map(sorted.map(server=>[server.address,server]));
    const ordered = [];
    if (!force) {
     for (const {address} of serverItems) {
      const server = byAddress.get(address);
      if (server) ordered.push(server);
      byAddress.delete(address);
     }
    }
    serverItems = [...ordered,...byAddress.values()];
    serverUpdatedAt = Date.now();
    renderServers();
    setStatus('servers',serverItems.length ? '' : 'Пока нет активных серверов',false);
   } catch {
    setStatus('servers',serverItems.length ? 'Не удалось обновить список, показаны последние данные' : 'Не удалось загрузить серверы',true);
   } finally { serverRequest = null; }
  })();
  serverRequest = task;
  return task;
 }
 function showView(view, load = true) {
  const scroll = q('.trends-scroll');
  const changed = scroll.dataset.view !== view;
  currentView = view;
  moreProjects.hidden = view !== 'overview';
  scheduleThemeRotation();
  scroll.dataset.view = view;
  screen.querySelectorAll('.trends-tab').forEach(button=>{
   const selected = button.dataset.trendsView === view;
   button.setAttribute('aria-pressed',String(selected));
  });
  screen.querySelectorAll('[data-trends-section]').forEach(section=>{
   section.hidden = view === 'overview' ? ['modpacks','visuals'].includes(section.dataset.trendsSection) : section.dataset.trendsSection !== view;
  });
  if (changed) {
   scroll.scrollTop = 0;
   viewMotion?.cancel();
   if (!reducedMotion.matches) {
    // Keep the scroll area opaque as a group so card filters can sample the launcher wallpaper.
    viewMotion = scroll.animate([
     {translate:'8px 0'},
     {translate:'none'}
    ],{duration:170,easing:'cubic-bezier(.2,.75,.3,1)'});
   }
  }
  if (!load) return;
  if (view === 'overview') void loadOverview();
  else if (view === 'servers') void loadServers();
  else if (view === 'mods' || view === 'modpacks') void loadProjects(view);
  else if (view === 'visuals') void visualGallery();
  else if (view === 'news') void loadNews();
 }
 async function loadOverview(force = false) {
  await Promise.allSettled([loadServers(force),loadFeatured(force),loadThemes(force),loadMajorUpdates(force),loadProjects('mods',providers.mods,force),loadNews(force),...moreProjectGroups.map(group=>loadMoreProjects(group,force))]);
 }
 async function refresh() {
  if (currentView === 'servers') { await loadServers(true); return; }
  if (currentView === 'overview') await loadOverview(true);
  else if (currentView === 'mods' || currentView === 'modpacks') await loadProjects(currentView,providers[currentView],true);
  else if (currentView === 'visuals') await visualGallery(visualKind,providers[visualKind],true);
  else if (currentView === 'news') await loadNews(true);
 }
 function open() {
  if (!screen.classList.contains('hidden')) { close(); return; }
  window.SintetPage?.('trends');
  q('#trends-back').focus({preventScroll:true});
  screen.closest('main').scrollTop = 0;
  showView(currentView);
  clearInterval(serverTimer);
  serverTimer = setInterval(() => {
   if (screen.classList.contains('hidden')) { clearInterval(serverTimer); return; }
   if (!document.hidden && ['overview','servers'].includes(currentView)) void loadServers();
  },serverRefreshInterval);
 }
 function close() {
  clearTimeout(themeTimer);
  clearInterval(serverTimer);
  viewMotion?.cancel();
  window.SintetPage?.('home');
  toggle.focus({preventScroll:true});
 }
 toggle.onclick = open;
 q('#trends-back').onclick = close;
 q('#trends-refresh').onclick = () => void refresh();
 const regionButtons = [...screen.querySelectorAll('[data-server-region]')];
 const offlineFilter = q('#trends-offline-only');
 function paintServerFilter() {
  regionButtons.forEach(button=>button.setAttribute('aria-pressed',String(button.dataset.serverRegion === serverRegion)));
  offlineFilter.checked = offlineOnly;
 }
 regionButtons.forEach(button=>button.onclick=()=>{
  serverRegion = button.dataset.serverRegion;
  storage.set('trends.serverRegion',serverRegion);
  serverPageIndex = 0;
  paintServerFilter();
  renderServers();
 });
 offlineFilter.onchange = () => {
  offlineOnly = offlineFilter.checked;
  storage.set('trends.offlineOnly',String(offlineOnly));
  serverPageIndex = 0;
  renderServers();
 };
 paintServerFilter();
 function moveServerPage(step) {
  serverPageIndex += step;
  renderServers();
  q('.trends-scroll').scrollTop = 0;
 }
 q('#trends-server-prev').onclick = () => moveServerPage(-1);
 q('#trends-server-more').onclick = () => moveServerPage(1);
 const serverPage = text('button','trends-server-overview-link',t('Все серверы')+' →');
 serverPage.type = 'button';
 serverPage.onclick = () => showView('servers');
 q('[data-trends-section="servers"] .trends-section-heading > div').append(serverPage);
 const moreProjects = text('div','trends-overview-more');
 const morePanel = text('section','trends-overview-more-panel');
 morePanel.append(text('h2','',t('Что ещё попробовать')));
 moreProjects.append(morePanel);
 q('.trends-overview-side').append(moreProjects);
 const moreProjectGroups = [
  {kind:'modpacks',view:'modpacks',title:'Сборки'},
  {kind:'shaders',view:'visuals',title:'Шейдеры и визуал'}
 ].map(group=>{
  const list = text('div','trends-overview-picks');
  const browse = text('button','trends-overview-browse',t(group.title)+' →');
  browse.type = 'button';
  browse.onclick = () => {
   if (group.kind === 'shaders') {
    showView('visuals',false);
    void visualGallery('shaders');
   } else {
    showView(group.view);
   }
  };
  morePanel.append(browse,list);
  return {...group,list};
 });
 async function loadMoreProjects({kind,list}, force) {
  const key = 'overview-picks:'+kind;
  if (pending.has(key)) return pending.get(key);
  if (!force && cache.has(key)) return;
  const task = (async () => {
   try {
    const result = await api().SearchModsFiltered('modrinth','',0,{kind,sort:'downloads'});
    const picks = (result?.items || []).filter(item=>item.id && item.name && item.kind === kind).slice(0,2);
    list.replaceChildren(...picks.map(item=>{
     const button = projectButton(item,kind,null);
     button.title = item.name;
     if (item.icon) {
      const icon = text('img');
      icon.alt = ''; icon.loading = 'lazy'; icon.referrerPolicy = 'no-referrer';
      icon.onerror = () => icon.remove();
      icon.src = item.icon;
      button.prepend(icon);
     }
     return button;
    }));
    cache.set(key,true);
   } catch { /* Keep the category links and any projects already shown. */ }
  })().finally(()=>pending.delete(key));
  pending.set(key,task);
  return task;
 }
 screen.querySelectorAll('.trends-tab').forEach(button=>button.onclick=()=>showView(button.dataset.trendsView));
 screen.querySelectorAll('[data-trends-source]').forEach(button=>button.onclick=()=>{
  showView('mods',false);
  selectProjects('mods',button.dataset.trendsSource);
 });
 screen.querySelectorAll('[data-trend-provider-group] [data-provider]').forEach(button=>button.onclick=()=>selectProjects(button.closest('[data-trend-provider-group]').dataset.trendProviderGroup,button.dataset.provider));
 screen.querySelectorAll('[data-trend-mode-group] [data-mode]').forEach(button=>button.onclick=()=>{
  const kind = button.closest('[data-trend-mode-group]').dataset.trendModeGroup;
  selectProjects(kind,providers[kind],button.dataset.mode);
 });
 screen.querySelectorAll('[data-trend-visual]').forEach(button=>button.onclick=()=>void visualGallery(button.dataset.trendVisual));
 screen.querySelectorAll('[data-trend-visual-source] [data-provider]').forEach(button=>button.onclick=()=>void visualGallery(visualKind,button.dataset.provider));
 screen.addEventListener('keydown',event=>{
  if (event.key === 'Escape' && !event.defaultPrevented) { event.preventDefault(); close(); return; }
  if (!['ArrowLeft','ArrowRight'].includes(event.key) || event.target.closest('button')) return;
  const tabs=[...screen.querySelectorAll('.trends-tab')], index=tabs.findIndex(button=>button.dataset.trendsView===currentView);
  event.preventDefault();
  tabs[(index+(event.key==='ArrowRight'?1:-1)+tabs.length)%tabs.length]?.click();
 });
})();
