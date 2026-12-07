(() => {
 const q = selector => document.querySelector(selector);
 const screen = q('#trends');
 const toggle = q('#trends-toggle');
 const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
 const cache = new Map(), pending = new Map();
 const providers = {mods:'modrinth',modpacks:'modrinth'};
 let currentView = 'overview', hasOpened = false;
 const api = () => window.go?.main?.App;
 const t = value => window.SintetText?.translate(value) || value;
 const label = provider => provider === 'curseforge' ? 'CurseForge' : 'Modrinth';
 const logo = provider => provider === 'curseforge' ? 'assets/launcher-import/curseforge.svg' : 'assets/launcher-import/modrinth.svg';
 const compact = value => new Intl.NumberFormat(document.documentElement.lang || 'ru',{notation:'compact',maximumFractionDigits:1}).format(value || 0);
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
 function projectCard(item, kind) {
  const card = text('article','trends-project-card');
  const icon = text('span','trends-project-icon');
  if (item.icon) {
   const image = text('img');
   image.src = item.icon;
   image.alt = '';
   image.loading = 'lazy';
   image.referrerPolicy = 'no-referrer';
   image.onerror = () => image.remove();
   icon.append(image);
  } else icon.textContent = (item.name || '?').slice(0,1).toUpperCase();

  const body = text('div','trends-project-body');
  const meta = text('div','trends-project-meta');
  const brand = text('span','trends-brand');
  const brandIcon = text('img');
  brandIcon.src = logo(item.provider);
  brandIcon.alt = '';
  brand.append(brandIcon,text('span','',label(item.provider)));
  meta.append(brand,text('span','trends-project-kind',kind === 'modpacks' ? t('Сборка') : t('Мод')));
  const title = text('h3','',item.name || t('Без названия'));
  title.dataset.noTranslate = '';
  const description = text('p','',item.description || '');
  description.dataset.noTranslate = '';
  const facts = text('div','trends-project-facts');
  facts.append(text('span','',compact(item.downloads)+' '+t('загрузок')));
  if (Array.isArray(item.loaders) && item.loaders.length) facts.append(text('span','',item.loaders.slice(0,2).map(x=>x[0].toUpperCase()+x.slice(1)).join(' · ')));
  const open = text('button','trends-project-open',t('Подробнее'));
  open.type = 'button';
  open.onclick = async () => {
   try { await api().OpenWorkshopProject(item.provider,item.id); }
   catch (error) { window.toast?.(String(error?.message || error)); }
  };
  body.append(meta,title,description,facts,open);
  card.append(icon,body);
  return card;
 }
 function renderProjects(kind, provider, items) {
  const cards = q(`#trends-${kind}-cards`);
  cards.replaceChildren(...items.slice(0,6).map(item=>projectCard(item,kind)));
  setStatus(kind,'');
 }
 async function loadProjects(kind, provider = providers[kind], force = false) {
  const key = `${kind}:${provider}`;
  if (!force && cache.has(key)) { renderProjects(kind,provider,cache.get(key)); return; }
  if (pending.has(key)) return pending.get(key);
  setStatus(kind,'Загружаем подборку…');
  const task = (async () => {
   try {
    const result = await api().SearchModsFiltered(provider,'',0,{kind,sort:kind === 'mods' ? 'newest' : 'downloads'});
    const items = result?.items || [];
    cache.set(key,items);
    if (providers[kind] === provider) {
     if (items.length) renderProjects(kind,provider,items);
     else setStatus(kind,'Пока нет подходящих проектов');
    }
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
  if (cached) renderProjects(kind,provider,cached);
  else q(`#trends-${kind}-cards`).replaceChildren();
  void loadProjects(kind,provider);
 }
 async function loadNews(force = false) {
  if (cache.has('news') && !force) { renderNews(cache.get('news')); return; }
  setStatus('news','Загружаем новости…');
  try {
   const entries = await api().MinecraftNews();
   cache.set('news',entries || []);
   renderNews(entries || []);
  } catch { setStatus('news','Не удалось загрузить новости',true); }
 }
 function renderNews(entries) {
  const cards = q('#trends-news-cards');
  const chosen = entries.slice(0,4);
  if (!chosen.length) { cards.replaceChildren(); setStatus('news','Пока нет новостей'); return; }
  cards.replaceChildren(...chosen.map(entry=>{
   const card = text('article','trends-news-card');
   const cover = text('div','trends-news-cover');
   if (entry.image) cover.style.backgroundImage = `linear-gradient(180deg,transparent,#090909aa),url("${entry.image.replaceAll('"','%22')}")`;
   const title = text('h3','',entry.title);
   title.dataset.noTranslate = '';
   const date = text('time','',entry.date ? new Date(entry.date+'T00:00:00Z').toLocaleDateString(document.documentElement.lang,{day:'numeric',month:'long'}) : 'Minecraft.net');
   const open = text('button','trends-project-open',t('Читать'));
   open.type = 'button';
   open.onclick = async () => { try { await api().OpenMinecraftNews(entry.link); } catch (error) { window.toast?.(String(error?.message || error)); } };
   card.append(cover,date,title,open);
   return card;
  }));
  setStatus('news','');
 }
 const servers = [
  {name:'Hypixel',tag:'МИНИ-ИГРЫ',description:'Bed Wars, SkyBlock и другие режимы для Java Edition.',address:'mc.hypixel.net',url:'https://hypixel.net',tone:'violet',mark:'H'},
  {name:'CubeCraft',tag:'АРКАДЫ',description:'Короткие матчи, паркур и командные режимы.',address:'play.cubecraft.net',url:'https://www.cubecraft.net',tone:'blue',mark:'C'},
  {name:'Wynncraft',tag:'MMORPG',description:'Большой мир, задания и классы персонажей.',address:'play.wynncraft.com',url:'https://wynncraft.com',tone:'amber',mark:'W'},
 ];
 function renderServers() {
  q('#trends-server-cards').replaceChildren(...servers.map(server=>{
   const card = text('article',`trends-server-card ${server.tone}`);
   const top = text('div','trends-server-top');
   const mark = text('span','trends-server-mark',server.mark);
   const title = text('div','');
   title.append(text('span','trends-server-tag',server.tag),text('h3','',server.name));
   const textBlock = text('p','',server.description);
   textBlock.dataset.noTranslate = '';
   const address = text('code','trends-server-address',server.address);
   const actions = text('div','trends-server-actions');
   const copy = text('button','trends-copy',t('Копировать адрес'));
   copy.type = 'button';
   copy.onclick = async () => { try { await navigator.clipboard.writeText(server.address); window.toast?.(t('Адрес скопирован')); } catch { window.toast?.(t('Не удалось скопировать адрес')); } };
   const website = text('button','trends-site',t('Сайт'));
   website.type = 'button';
   website.onclick = async () => { try { await api().OpenWorkshopAuthorLink(server.url); } catch (error) { window.toast?.(String(error?.message || error)); } };
   actions.append(copy,website);
   top.append(mark,title);
   card.append(top,textBlock,address,actions);
   return card;
  }));
 }
 function showView(view) {
  currentView = view;
  screen.querySelectorAll('.trends-tab').forEach(button=>{
   const selected = button.dataset.trendsView === view;
   button.setAttribute('aria-pressed',String(selected));
  });
  screen.querySelectorAll('[data-trends-section]').forEach(section=>{
   section.hidden = view !== 'overview' && section.dataset.trendsSection !== view;
  });
  const active = view === 'overview' ? screen.querySelector('.trends-scroll') : q(`[data-trends-section="${view}"]`);
  if (active && !reducedMotion.matches && active.animate) active.animate([{translate:'0 8px'},{translate:'none'}],{duration:170,easing:'ease-out'});
  q('.trends-scroll').scrollTop = 0;
  if (view === 'overview') void loadOverview();
  else if (view === 'mods' || view === 'modpacks') void loadProjects(view);
  else if (view === 'news') void loadNews();
 }
 async function loadOverview(force = false) {
  await Promise.allSettled([loadProjects('modpacks','modrinth',force),loadProjects('mods','modrinth',force),loadNews(force)]);
 }
 async function refresh() {
  cache.delete(`${currentView === 'overview' ? 'modpacks' : currentView}:${providers[currentView] || 'modrinth'}`);
  if (currentView === 'overview') await loadOverview(true);
  else if (currentView === 'mods' || currentView === 'modpacks') await loadProjects(currentView,providers[currentView],true);
  else if (currentView === 'news') await loadNews(true);
 }
 function open() {
  if (!screen.classList.contains('hidden')) { (window.SintetReturnToPage || (()=>window.SintetPage?.('home')))(); return; }
  window.SintetPage?.('trends');
  screen.closest('main').scrollTop = 0;
  q('.trends-scroll').scrollTop = 0;
  if (!hasOpened) { hasOpened = true; void loadOverview(); }
 }
 toggle.onclick = open;
 q('#trends-refresh').onclick = () => void refresh();
 screen.querySelectorAll('.trends-tab').forEach(button=>button.onclick=()=>showView(button.dataset.trendsView));
 screen.querySelectorAll('[data-trend-provider-group] [data-provider]').forEach(button=>button.onclick=()=>setProvider(button.closest('[data-trend-provider-group]').dataset.trendProviderGroup,button.dataset.provider));
 screen.addEventListener('keydown',event=>{
  if (!['ArrowLeft','ArrowRight'].includes(event.key) || event.target.closest('button')) return;
  const tabs=[...screen.querySelectorAll('.trends-tab')], index=tabs.findIndex(button=>button.dataset.trendsView===currentView);
  event.preventDefault();
  tabs[(index+(event.key==='ArrowRight'?1:-1)+tabs.length)%tabs.length]?.click();
 });
 renderServers();
})();
