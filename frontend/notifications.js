(() => {
 const q = selector => document.querySelector(selector);
 const trigger = q('#notifications-toggle');
 const center = q('#notification-center');
 const count = trigger.querySelector('sup');
 const scroller = center.querySelector('.notification-scroller');
 const lists = {system: q('#notification-system'), friends: q('#notification-friends')};
 const tabs = [...center.querySelectorAll('[role="tab"]')];
 const settingsButton = q('#notification-settings-toggle');
 const settings = q('#notification-settings');
 const api = () => window.go?.main?.App;
 const t = value => window.SintetText?.translate(value) ?? value;
 const refreshEvery = 15 * 60_000;

 let section = 'system';
 let identity = '';
 let accountGeneration = 0;
 let announcementRequest = 0;
 let lastAnnouncementFetch = 0;
 let announcements = [], news = [], minecraft = '', update = null;
 let friends = {key: '', pending: [], renderRow: null};
 let friendRows = [], systemView = '';
 let preferences = {minecraft: storage.get('notificationMinecraft', 'true') === 'true',
                    news: storage.get('notificationNews', 'true') === 'true'};
 let markTimer;

 function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text) node.textContent = text;
  return node;
 }

 function open() { return center.matches(':popover-open'); }

 function position() {
  const bounds = trigger.getBoundingClientRect();
  const top = bounds.bottom + 10;
  const width = Math.min(404, innerWidth - 24);
  center.style.left = Math.max(12, Math.min(bounds.left, innerWidth - width - 12)) + 'px';
  center.style.top = top + 'px';
  center.style.maxHeight = Math.max(120, innerHeight - top - 12) + 'px';
 }

 function items() {
  const values = announcements.map(message => ({
   id: 'announcement:' + message.id, kind: 'important', title: message.title, body: message.body,
   author: message.author, date: message.created_at,
  }));
  if (update?.available && update.latestVersion) {
   values.push({id: 'sintet:' + update.latestVersion, kind: 'sintet',
    title: 'Обновление лаунчера', body: update.latestLabel || update.latestVersion,
    label: 'Обновить Sintet', action: () => q('#update-button').click()});
  }
  if (preferences.minecraft && minecraft) {
   values.push({id: 'minecraft:' + minecraft, kind: 'minecraft',
    title: 'Новая версия Minecraft', body: minecraft});
  }
  if (preferences.news) {
   for (const entry of news.slice(0, 5)) {
    values.push({id: 'news:' + entry.link, kind: 'news', title: 'Новости Minecraft', body: entry.title,
     date: entry.date, label: 'Читать новость', action: () => api()?.OpenMinecraftNews(entry.link)});
   }
  }
  return values;
 }

 function seen(kind) {
  const key = 'notificationSeen.' + kind + '.' + (kind === 'friends' ? friends.key : identity || 'device');
  try {
   const stored = JSON.parse(storage.get(key, '[]'));
   return {key, ids: new Set(Array.isArray(stored) ? stored : [])};
  } catch { return {key, ids: new Set()}; }
 }

 function ids(kind) {
  return kind === 'system' ? items().map(item => item.id)
   : friends.pending.filter(item => item.incoming).map(item => item.id);
 }

 function showCount() {
  let total = 0;
  for (const tab of tabs) {
   const kind = tab.dataset.section;
   const read = seen(kind).ids;
   const n = ids(kind).filter(id => !read.has(id)).length;
   const badge = tab.querySelector('b');
   badge.hidden = n === 0;
   badge.textContent = n > 99 ? '99+' : String(n);
   total += n;
  }
  count.hidden = total === 0;
  count.textContent = total > 99 ? '99+' : String(total);
 }

 function markVisible() {
  clearTimeout(markTimer);
  if (!open() || document.hidden) return;
  markTimer = setTimeout(() => {
   if (!open() || document.hidden) return;
   const {key, ids: read} = seen(section);
   const current = ids(section);
   if (current.every(id => read.has(id))) return;
   storage.set(key, JSON.stringify([...new Set([...current, ...read])].slice(0, 160)));
   showCount();
  }, 350);
 }

 function card(item) {
  const node = element('article', 'notification-card' + (item.kind === 'important' ? ' notification-important' : ''));
  const meta = element('div', 'notification-meta');
  if (item.author) {
   meta.append(element('strong', 'notification-pin', t('Главное')));
  } else {
   meta.append(element('span', '', item.kind === 'sintet' ? 'Sintet' : 'Minecraft'));
  }
  if (item.date) {
   const date = new Date(item.date);
   if (!Number.isNaN(date.getTime())) {
    const time = element('time', '', new Intl.DateTimeFormat(document.documentElement.lang, {day:'numeric', month:'short'}).format(date));
    time.dateTime = item.date;
    meta.append(time);
   }
  }
  node.append(meta);
  if (item.author) {
   const author = element('div', 'notification-author');
   const name = element('strong');
   window.SintetAccount.renderName(name, item.author.username, item.author);
   author.append(window.SintetNotificationAvatar(item.author), name);
   node.append(author);
  }
  node.append(element('strong', '', item.author ? item.title : t(item.title)), element('p', '', item.body));
  if (item.action) {
   const button = element('button', 'friend-action', t(item.label));
   button.type = 'button';
   button.onclick = async () => {
    if (item.kind === 'sintet') center.hidePopover();
    try { await item.action(); } catch (error) { window.toast?.(String(error)); }
   };
   node.append(button);
  }
  return node;
 }

 function render(force = false) {
  showCount();
  if (!open()) return;
  const system = items();
  const key = JSON.stringify([document.documentElement.lang, system]);
  if (force || key !== systemView) {
   systemView = key;
   lists.system.replaceChildren(...(system.length ? system.map(card)
    : [element('div', 'notification-empty', t('Пока нет системных уведомлений'))]));
  }
  if (force && friends.renderRow) friendRows = friends.pending.map(friends.renderRow);
  if (force || (friendRows.length ? lists.friends.firstChild !== friendRows[0] : !lists.friends.querySelector('.notification-empty'))) {
   lists.friends.replaceChildren(...(friendRows.length ? friendRows
    : [element('div', 'notification-empty', t('Новых заявок нет'))]));
  }
  markVisible();
 }

 function select(kind, focus = false) {
  section = kind;
  scroller.scrollTop = 0;
  for (const tab of tabs) {
   const active = tab.dataset.section === kind;
   tab.setAttribute('aria-selected', String(active));
   tab.tabIndex = active ? 0 : -1;
   lists[tab.dataset.section].hidden = !active;
   if (active && focus) tab.focus();
  }
  render();
 }

 for (const tab of tabs) {
  tab.onclick = () => select(tab.dataset.section);
  tab.onkeydown = event => {
   if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return;
   event.preventDefault();
   select(section === 'system' ? 'friends' : 'system', true);
  };
 }
 settingsButton.onclick = () => {
  settings.hidden = !settings.hidden;
  settingsButton.setAttribute('aria-expanded', String(!settings.hidden));
 };
 for (const input of settings.querySelectorAll('input')) {
  input.checked = preferences[input.name];
  input.onchange = () => {
   preferences[input.name] = input.checked;
   storage.set(input.name === 'news' ? 'notificationNews' : 'notificationMinecraft', String(input.checked));
   render();
   if (input.checked && (input.name === 'news' ? !news.length : !minecraft)) {
    lastCatalogFetch = 0;
    void refreshMinecraftFeeds();
   }
  };
 }

 async function refreshAnnouncements(force = false) {
  const client = api();
  if (!client?.LauncherAnnouncements || !identity || document.hidden || window.SintetNetwork?.offline ||
      announcementRequest || (!force && Date.now() - lastAnnouncementFetch < refreshEvery)) return;
  const generation = accountGeneration;
  const request = generation + 1;
  announcementRequest = request;
  lastAnnouncementFetch = Date.now();
  try {
   const items = await client.LauncherAnnouncements(identity);
   if (generation !== accountGeneration) return;
   announcements = Array.isArray(items) ? items : [];
   render();
  } catch { /* Keep the current feed during temporary network failures. */ }
  finally { if (announcementRequest === request) announcementRequest = 0; }
 }

 let checkingCatalog = false;
 let lastCatalogFetch = 0;
 async function refreshMinecraftFeeds() {
  const client = api();
  if (!client || document.hidden || window.SintetNetwork?.offline || checkingCatalog ||
      Date.now() - lastCatalogFetch < refreshEvery) return;
  checkingCatalog = true;
  lastCatalogFetch = Date.now();
  try {
   const results = await Promise.allSettled([
    preferences.news ? client.MinecraftNews() : Promise.resolve(null),
    preferences.minecraft ? client.ListVersions() : Promise.resolve(null),
   ]);
   if (results[0].status === 'fulfilled' && results[0].value?.length) news = results[0].value;
   if (results[1].status === 'fulfilled' && results[1].value?.latest) minecraft = results[1].value.latest;
   render();
  } finally { checkingCatalog = false; }
 }

 window.addEventListener('sintet:identity', ({detail}) => {
  const next = detail.provider === 'sintet' ? detail.account?.id || '' : '';
  if (next === identity) return;
  identity = next;
  accountGeneration++;
  announcementRequest = 0;
  lastAnnouncementFetch = 0;
  announcements = [];
  update = null;
  friends = {key: '', pending: [], renderRow: null};
  friendRows = [];
  lists.friends.replaceChildren(element('div', 'notification-empty', t('Новых заявок нет')));
  render();
  void refreshAnnouncements();
 });
 window.addEventListener('sintet:notification-friends', ({detail}) => {
  friends = detail;
  friendRows = detail.pending.map(detail.renderRow);
  render();
 });
 window.addEventListener('sintet:notification-update', ({detail}) => { update = detail; render(); });
 window.addEventListener('sintet:notification-news', ({detail}) => { news = detail; render(); });
 window.addEventListener('sintet:notification-minecraft', ({detail}) => { minecraft = detail; render(); });
 window.addEventListener('sintet:profile-badges', () => render(true));
 window.addEventListener('sintet:settings', () => render(true));
 window.addEventListener('sintet:network', () => {
  if (!window.SintetNetwork?.offline) {
   void refreshAnnouncements();
   if (open()) void refreshMinecraftFeeds();
  }
 });
 center.addEventListener('beforetoggle', event => { if (event.newState === 'open') position(); });
 center.addEventListener('toggle', event => {
  const visible = event.newState === 'open';
  trigger.setAttribute('aria-expanded', String(visible));
  if (visible) {
   render();
   if (Date.now() - lastAnnouncementFetch > 60_000) void refreshAnnouncements(true);
   void refreshMinecraftFeeds();
  }
 });
 document.addEventListener('visibilitychange', () => {
  if (document.hidden) return;
  void refreshAnnouncements();
  if (open()) void refreshMinecraftFeeds();
  markVisible();
 });
 window.addEventListener('resize', () => { if (open()) position(); });
 setInterval(() => {
  void refreshAnnouncements();
  void refreshMinecraftFeeds();
 }, 60_000);
 select('system');
})();
