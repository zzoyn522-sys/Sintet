(() => {
 const q = selector => document.querySelector(selector);
 const screen = q('#trends');
 const toggle = q('#trends-toggle');
 q('#trends-server-cards').after(q('#trends-servers-status'));
 const cache = new Map(), pending = new Map();
 const renderedProjects = new Map();
 const providers = {mods:'modrinth',modpacks:'modrinth'};
 const serverCards = new Map();
 const featuredProjects = [
  {kind:'modpacks',title:'Сборка за последние 7 дней',empty:'За последние 7 дней новых сборок нет'},
  {kind:'shaders',title:'Шейдеры за последние 7 дней',empty:'За последние 7 дней новых шейдеров нет'}
 ];
 const week = 7 * 86400000;
 const featuredRefreshInterval = 60 * 60 * 1000;
 let currentView = 'overview', serverRequest = null, serverItems = [], serverPayload = null, serverUpdatedAt = 0, serverVisibleCount = 12;
 let featuresRequest, featuredCheckedAt = 0, serverTimer;
 const featuredPicks = new Map();
 const api = () => window.go?.main?.App;
 const t = value => window.SintetText?.translate(value) || value;
 const label = provider => provider === 'curseforge' ? 'CurseForge' : 'Modrinth';
 const logo = provider => provider === 'curseforge' ? 'assets/launcher-import/curseforge.svg' : 'assets/launcher-import/modrinth.svg';
 const freshDays = 14, freshDownloads = 1000, freshPageSize = 20, freshMaxPages = 5;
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
 function projectCard(item, kind, feature) {
  const card = text('article',feature ? 'trends-project-card trends-feature-card' : 'trends-project-card');
  const visual = text('div','trends-project-visual');
  const preview = text('img','trends-project-preview');
  preview.alt = '';
  preview.loading = 'lazy';
  preview.referrerPolicy = 'no-referrer';
  const gallery = [...new Set([item.preview,...(item.screenshots||[])].filter(Boolean))].slice(0,4);
  const fallback = item.icon || '';
  if (gallery[0] || fallback) preview.src = gallery[0] || fallback;
  if (!gallery.length || gallery[0] === item.icon) visual.dataset.logoOnly = 'true';
  preview.onerror = () => {
   if (fallback && preview.src !== fallback) { preview.src = fallback; visual.dataset.logoOnly = 'true'; }
   else { preview.removeAttribute('src'); visual.dataset.logoOnly = 'true'; }
  };
  visual.append(preview);
  if (feature) visual.append(text('span','trends-feature-label',t(feature.title)));
  if (item.icon) {
   const icon = text('span','trends-project-icon');
   const image = text('img'); image.src = item.icon; image.alt = ''; image.loading = 'lazy'; image.referrerPolicy = 'no-referrer'; image.onerror = () => icon.remove();
   icon.append(image); visual.append(icon);
  }

  const body = text('div','trends-project-body');
  const meta = text('div','trends-project-meta');
  const brand = text('span','trends-brand');
  const brandIcon = text('img'); brandIcon.src = logo(item.provider); brandIcon.alt = '';
  brand.append(brandIcon,text('span','',label(item.provider)));
  meta.append(brand);
  const age = publicationAge(item.createdAt);
  if (age) meta.append(text('span','trends-project-stat',age));
  if (item.downloads != null && Number.isFinite(Number(item.downloads))) {
   meta.append(text('span','trends-project-stat',compact(item.downloads)+' '+t('загрузок')));
  }
  const title = text('h3','',item.name || t('Без названия')); title.dataset.noTranslate = '';
  const description = text('p','',item.description || ''); description.dataset.noTranslate = '';
  const tags = text('div','trends-project-tags');
  for (const value of [...(item.loaders||[]).slice(0,2),...(item.games||[]).slice(-1)]) tags.append(text('span','',value[0]?.toUpperCase()+value.slice(1)));
  const facts = text('div','trends-project-facts');
  if (item.author) { const author=text('span','',item.author); author.dataset.noTranslate=''; facts.append(author); }
  const actions = text('div','trends-project-actions');
  const open = text('button','trends-project-open',t('В мастерскую')+' →');
  open.type = 'button';
  open.onclick = async () => {
   try {
    const openProject = window.SintetWorkshop?.openCatalogProject;
    if (!openProject) throw new Error(t('Мастерская ещё загружается'));
    await openProject({...item,kind});
   } catch (error) { window.toast?.(String(error?.message || error)); }
  };
  actions.append(facts,open);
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
    body.insertBefore(thumbs,actions);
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
 function renderProjects(kind, items) {
  const cards = q(`#trends-${kind}-cards`);
  if (renderedProjects.get(kind) !== items) {
   cards.replaceChildren(...items.slice(0,6).map(item=>projectCard(item,kind)));
   renderedProjects.set(kind,items);
  }
  setStatus(kind,items.length ? '' : 'Пока нет свежих проектов с 1 000+ загрузок');
 }
 async function loadProjects(kind, provider = providers[kind], force = false) {
  const key = `${kind}:${provider}`;
  if (!force && cache.has(key)) { renderProjects(kind,cache.get(key)); return; }
  if (pending.has(key)) return pending.get(key);
  setStatus(kind,'Ищем свежие проекты…');
  const task = (async () => {
   try {
    const itemsByID = new Map();
    const cutoff = Date.now() - freshDays * 24 * 60 * 60 * 1000;
    let offset = 0;
    for (let pageIndex = 0; pageIndex < freshMaxPages && itemsByID.size < 6; pageIndex++) {
     const result = await api().SearchModsFiltered(provider,'',offset,{
      kind,sort:'newest',
      ...(provider === 'modrinth' ? {minDownloads:freshDownloads,createdAfter:Math.floor(cutoff/1000)} : {})
     });
     const page = result?.items || [];
     for (const item of page) {
      const created = Date.parse(item.createdAt || '');
      if (created >= cutoff && created <= Date.now() && Number(item.downloads) >= freshDownloads) {
       itemsByID.set(item.id || item.slug || item.url,item);
      }
     }
     if (page.length < freshPageSize) break;
     const nextOffset = Number(result?.nextOffset);
     offset = Number.isFinite(nextOffset) && nextOffset > offset ? nextOffset : offset + page.length;
    }
    const items = [...itemsByID.values()].sort((a,b)=>Date.parse(b.createdAt||'')-Date.parse(a.createdAt||'')||Number(b.downloads)-Number(a.downloads));
    cache.set(key,items);
    if (providers[kind] === provider) renderProjects(kind,items);
   } catch {
    if (providers[kind] === provider) setStatus(kind,'Не удалось загрузить подборку',true);
   } finally { pending.delete(key); }
  })();
  pending.set(key,task);
  return task;
 }
 function setProvider(kind, provider) {
  providers[kind] = provider;
  screen.querySelectorAll(`[data-trend-provider-group="${kind}"] [data-provider]`).forEach(button=>{
   button.setAttribute('aria-pressed',String(button.dataset.provider === provider));
  });
  const cached = cache.get(`${kind}:${provider}`);
  if (cached) renderProjects(kind,cached);
  else {
   q(`#trends-${kind}-cards`).replaceChildren();
   renderedProjects.delete(kind);
  }
  void loadProjects(kind,provider);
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
   const title = text('h3','',entry.title);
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
 const serverHosts = ['minecraftservers.gg','minecraft-java-servers.com'];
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
   const art = text('div','trends-server-art');
   const artImage = text('img');
   artImage.alt = ''; artImage.loading = 'lazy'; artImage.decoding = 'async'; artImage.referrerPolicy = 'no-referrer';
   artImage.onerror = () => artImage.remove();
   artImage.src = iconURL;
   art.append(artImage);
   const top = text('div','trends-server-top');
   const mark = text('span','trends-server-mark',(server.name || server.address || '?').trim().slice(0,1).toUpperCase());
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
   actions.append(website);
   top.append(mark,title,live);
   const content = text('div','trends-server-content');
   const addressBar = text('div','trends-server-address-bar');
   addressBar.append(address,copy);
   content.append(top);
   if (server.description?.trim()) {
    const description = text('p','trends-server-description',server.description.trim());
    description.dataset.noTranslate = '';
    content.append(description);
   }
   content.append(addressBar,actions);
   card.append(art,content);
   return {card,live};
 }
 function renderServers() {
  const cards = q('#trends-server-cards');
  const shown = serverItems.slice(0,serverVisibleCount);
  const visible = new Set(shown.map(server=>server.address));
  for (const [address, entry] of serverCards) {
   if (visible.has(address)) continue;
   entry.card.remove();
   serverCards.delete(address);
  }
  let cursor = cards.firstElementChild;
  for (const server of shown) {
   const key = JSON.stringify([server.name,server.gamemodes,server.version,server.description,server.url]);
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
  if (summary) summary.textContent = `${serverNumber(serverItems.length)} ${t('серверов сейчас онлайн')}`;
  const updated = q('#trends-server-updated');
  const sourceLink = q('#trends-server-source-link');
  if (sourceLink && serverPayload?.cite) sourceLink.textContent = new URL(serverPayload.cite).hostname;
  if (updated && serverPayload?.generated_at) {
   const date = new Date(serverPayload.generated_at);
   updated.textContent = `${t('Данные обновлены')} ${new Intl.DateTimeFormat(document.documentElement.lang || navigator.language || 'ru',{hour:'2-digit',minute:'2-digit'}).format(date)}`;
  }
  const more = q('#trends-server-more');
  more.hidden = serverVisibleCount >= serverItems.length;
  if (!more.dataset.bound) {
   more.dataset.bound = 'true';
   more.onclick = () => { serverVisibleCount += 12; renderServers(); };
  }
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
    const sorted = payload.servers
     .filter(server=>server?.online === true && Number(server.players) > 0 && server.address && server.name)
     .sort((a,b)=>Number(Boolean(b.languages?.includes(language)))-Number(Boolean(a.languages?.includes(language))) || Number(b.players)-Number(a.players));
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
    serverVisibleCount = Math.max(12,Math.min(serverVisibleCount,serverItems.length));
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
 function showView(view) {
  const scroll = q('.trends-scroll');
  const changed = scroll.dataset.view !== view;
  currentView = view;
  scroll.dataset.view = view;
  screen.querySelectorAll('.trends-tab').forEach(button=>{
   const selected = button.dataset.trendsView === view;
   button.setAttribute('aria-pressed',String(selected));
  });
  screen.querySelectorAll('[data-trends-section]').forEach(section=>{
   section.hidden = view === 'overview' ? section.dataset.trendsSection === 'modpacks' : section.dataset.trendsSection !== view;
  });
  if (changed) scroll.scrollTop = 0;
  if (view === 'overview') void loadOverview();
  else if (view === 'servers') void loadServers();
  else if (view === 'mods' || view === 'modpacks') void loadProjects(view);
  else if (view === 'news') void loadNews();
 }
 async function loadOverview(force = false) {
  await Promise.allSettled([loadServers(force),loadFeatured(force),loadProjects('mods',providers.mods,force),loadNews(force)]);
 }
 async function refresh() {
  if (currentView === 'servers') { await loadServers(true); return; }
  if (currentView === 'overview') await loadOverview(true);
  else if (currentView === 'mods' || currentView === 'modpacks') await loadProjects(currentView,providers[currentView],true);
  else if (currentView === 'news') await loadNews(true);
 }
 function open() {
  if (!screen.classList.contains('hidden')) { (window.SintetReturnToPage || (()=>window.SintetPage?.('home')))(); return; }
  window.SintetPage?.('trends');
  screen.closest('main').scrollTop = 0;
  showView(currentView);
  clearInterval(serverTimer);
  serverTimer = setInterval(() => {
   if (screen.classList.contains('hidden')) { clearInterval(serverTimer); return; }
   if (!document.hidden && ['overview','servers'].includes(currentView)) void loadServers();
  },serverRefreshInterval);
 }
 toggle.onclick = open;
 q('#trends-refresh').onclick = () => void refresh();
 const serverPage = text('button','trends-server-overview-link',t('Все серверы')+' →');
 serverPage.type = 'button';
 serverPage.onclick = () => showView('servers');
 q('[data-trends-section="servers"] .trends-section-heading > div').append(serverPage);
 q('#trends-server-source-link').onclick = async () => {
  try {
   const cite = new URL(serverPayload?.cite || 'https://minecraftservers.gg/russian-servers');
   if (cite.protocol !== 'https:' || !serverHosts.includes(cite.hostname)) throw new Error(t('Недопустимая ссылка'));
   await api().OpenWorkshopAuthorLink(cite.href);
  } catch (error) { window.toast?.(String(error?.message || error)); }
 };
 screen.querySelectorAll('.trends-tab').forEach(button=>button.onclick=()=>showView(button.dataset.trendsView));
 screen.querySelectorAll('[data-trends-source]').forEach(button=>button.onclick=()=>{
  setProvider('mods',button.dataset.trendsSource);
  showView('mods');
 });
 screen.querySelectorAll('[data-trend-provider-group] [data-provider]').forEach(button=>button.onclick=()=>setProvider(button.closest('[data-trend-provider-group]').dataset.trendProviderGroup,button.dataset.provider));
 screen.addEventListener('keydown',event=>{
  if (!['ArrowLeft','ArrowRight'].includes(event.key) || event.target.closest('button')) return;
  const tabs=[...screen.querySelectorAll('.trends-tab')], index=tabs.findIndex(button=>button.dataset.trendsView===currentView);
  event.preventDefault();
  tabs[(index+(event.key==='ArrowRight'?1:-1)+tabs.length)%tabs.length]?.click();
 });
})();
