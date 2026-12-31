(() => {
 const q = selector => document.querySelector(selector);
 const trigger = q('#notifications-toggle');
 const center = q('#notification-center');
 const count = trigger.querySelector('sup');
 const scroller = center.querySelector('.notification-scroller');
 const lists = {system: q('#notification-system'), friends: q('#notification-friends')};
 const tabs = [...center.querySelectorAll('[role="tab"]')];
 const settingsButton = q('#notification-settings-toggle');
 const clearButton = q('#notification-clear');
 const settings = q('#notification-settings');
 const backButton = q('#notification-back');
 const categories = center.querySelector('.notification-tabs');
 const headingMark = center.querySelector('.notification-heading-mark');
 const warningDialog = q('#launcher-warning');
 const warningMark = warningDialog.querySelector('.launcher-warning-mark');
 const warningAuthor = warningDialog.querySelector('.launcher-warning-author');
 const warningTitle = q('#launcher-warning-title');
 const warningBody = q('#launcher-warning-body');
 const api = () => window.go?.main?.App;
 const t = value => window.SintetText?.translate(value) ?? value;
 const refreshEvery = 15 * 60_000;
 const announcementIdleInterval = 5 * 60_000;
 const announcementOpenInterval = 20_000;

 const iconPaths = {
  bell: 'M18 9a6 6 0 0 0-12 0c0 5-2 6-3 8h18c-1-2-3-3-3-8M10 21h4',
  settings: 'M4 7h5m6 0h5M4 17h9m6 0h1M15 7a3 3 0 1 1-6 0 3 3 0 0 1 6 0Zm4 10a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z',
  close: 'm6 6 12 12M18 6 6 18',
  trash: 'M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13m-8 4v5m4-5v5',
  back: 'm14 6-6 6 6 6',
  system: 'M4 11h4l3-5 3 12 3-7h3',
  friends: 'M12 8a3 3 0 1 1-6 0 3 3 0 0 1 6 0Zm-9 12v-2a6 6 0 0 1 12 0v2M16 5a3 3 0 0 1 0 6m2 3a5 5 0 0 1 3 4v2',
  sintet: 'M12 3v12m-4-4 4 4 4-4M4 15v4a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-4',
  minecraft: 'm12 3 8 4.5v9L12 21l-8-4.5v-9L12 3Zm0 9 8-4.5M12 12 4 7.5M12 12v9',
  news: 'M7 4h13v16H6a2 2 0 0 1-2-2V8h3m0-4v14a2 2 0 0 1-2 2m6-12h5m-5 4h5m-5 4h3',
  pin: 'm14 3 7 7-4 1-3 5-3-1-4-4-1-3 5-3 3-2ZM9 15l-5 5',
  arrow: 'M7 17 17 7M8 7h9v9',
  check: 'm6 12 4 4 8-8',
  alert: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18Zm0 5v5m0 3h.01',
  warning: 'M12 3 2.5 20h19L12 3Zm0 6v4m0 3h.01',
 };
 function icon(name) {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('class', 'notification-icon');
  svg.setAttribute('aria-hidden', 'true');
  const path = document.createElementNS(ns, 'path');
  path.setAttribute('d', iconPaths[name]);
  svg.append(path);
  return svg;
 }
 for (const node of center.querySelectorAll('[data-notification-icon]')) {
  node.append(icon(node.dataset.notificationIcon));
 }
 for (const node of document.querySelectorAll('#friends-panel [data-panel-icon]')) {
  node.append(icon(node.dataset.panelIcon));
 }

 let section = 'system';
 let feedScroll = 0;
 let identity = '';
 let accountGeneration = 0;
 let announcementRequest = 0;
 let lastAnnouncementFetch = 0;
 let announcements = [], news = [], minecraft = '', update = null;
 let activeWarning = null;
 const announcementTranslations = new Map();
 const translating = new Set();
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
   id: 'announcement:' + message.id, kind: 'important', ...announcementText(message),
   author: message.author, date: message.created_at,
   ...(isWarning(message) ? {
    presentation: message.presentation,
    label: 'Открыть предупреждение',
    action: () => showWarning(message),
   } : {}),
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
    values.push({id: 'news:' + entry.link, kind: 'news', title: entry.title,
     date: entry.date, label: 'Читать новость', action: () => api()?.OpenMinecraftNews(entry.link)});
   }
  }
  const dismissed = storedIDs(dismissedKey());
  return values.filter(item => !dismissed.has(item.id));
 }

 function dismissedKey() { return 'notificationDismissed.system.' + (identity || 'device'); }

 function storedIDs(key) {
  try {
   const stored = JSON.parse(storage.get(key, '[]'));
   return new Set(Array.isArray(stored) ? stored : []);
  } catch { return new Set(); }
 }

 function announcementKey(message, language = document.documentElement.lang) {
  return accountGeneration + ':' + language + ':' + message.id;
 }

 function announcementText(message) {
  const translated = announcementTranslations.get(announcementKey(message))?.text;
  return {title: translated?.title || message.title, body: translated?.body || message.body};
 }

 function updateWarningText() {
  if (!warningDialog.open || !activeWarning) return;
  const {title, body} = announcementText(activeWarning.message);
  if (warningTitle.textContent !== title) warningTitle.textContent = title;
  if (warningBody.textContent !== body) warningBody.textContent = body;
 }

 function translateAnnouncements() {
  const client = api();
  const language = document.documentElement.lang;
  if (!client?.TranslateLauncherAnnouncement || !identity || !language || document.hidden ||
      window.SintetNetwork?.offline || translating.size >= 2) return;
  const dismissed = storedIDs(dismissedKey());
  const visible = open() && section === 'system' && settings.hidden ?
   announcements.filter(message => !dismissed.has('announcement:' + message.id)) : [];
  const candidates = warningDialog.open && activeWarning ? [activeWarning.message, ...visible] : visible;
  const generation = accountGeneration;
  for (const message of candidates) {
   if (translating.size >= 2) break;
   const key = announcementKey(message, language);
   const cached = announcementTranslations.get(key);
   if (translating.has(key) || (cached && cached.retryAfter > Date.now())) continue;
   translating.add(key);
   void client.TranslateLauncherAnnouncement(message.title, message.body, language)
    .then(text => {
     if (generation === accountGeneration) announcementTranslations.set(key, {text, retryAfter: Infinity});
    }, () => {
     if (generation === accountGeneration) announcementTranslations.set(key, {retryAfter: Date.now() + 2 * 60_000});
    }).finally(() => {
     translating.delete(key);
     while (announcementTranslations.size > 160) announcementTranslations.delete(announcementTranslations.keys().next().value);
     if (generation === accountGeneration && language === document.documentElement.lang) {
      updateWarningText();
      render();
     }
     translateAnnouncements();
    });
  }
 }

 function isWarning(message) {
  return message.presentation === 'alert' || message.presentation === 'warning';
 }

 function warningKey() { return 'launcherWarningClosed.' + identity; }

 function showWarning(message) {
  if (!identity || document.hidden || document.querySelector('dialog[open]')) return;
  if (open()) center.hidePopover();
  warningDialog.dataset.presentation = message.presentation;
  warningMark.replaceChildren(icon(message.presentation));
  const {title, body} = announcementText(message);
  warningTitle.textContent = title;
  warningBody.textContent = body;
  const name = element('strong');
  window.SintetAccount.renderName(name, message.author.username, message.author);
  warningAuthor.replaceChildren(window.SintetNotificationAvatar(message.author), name);
  warningBody.scrollTop = 0;
  activeWarning = {id: message.id, key: warningKey(), message};
  warningDialog.showModal();
  translateAnnouncements();
 }

 function showNextWarning() {
  if (!identity || document.hidden || document.querySelector('dialog[open]')) return;
  const closed = storedIDs(warningKey());
  const cleared = storedIDs(dismissedKey());
  const next = announcements.findLast(message => isWarning(message) &&
   !closed.has(message.id) && !cleared.has('announcement:' + message.id));
  if (next) showWarning(next);
 }

 for (const button of warningDialog.querySelectorAll('.launcher-warning-x, .launcher-warning-close')) {
  button.addEventListener('click', () => warningDialog.close());
 }
 document.addEventListener('close', event => {
  if (event.target === warningDialog && warningDialog.open) return;
  if (event.target === warningDialog && activeWarning) {
   const {key, id} = activeWarning;
   const closed = storedIDs(key);
   storage.set(key, JSON.stringify([id, ...[...closed].filter(previous => previous !== id)].slice(0, 160)));
   activeWarning = null;
  }
  if (event.target instanceof HTMLDialogElement) showNextWarning();
 }, true);

 function seen(kind) {
  const key = 'notificationSeen.' + kind + '.' + (kind === 'friends' ? friends.key : identity || 'device');
  return {key, ids: storedIDs(key)};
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
  if (!open() || document.hidden || !settings.hidden) return;
  markTimer = setTimeout(() => {
   if (!open() || document.hidden || !settings.hidden) return;
   const {key, ids: read} = seen(section);
   const current = ids(section);
   if (current.every(id => read.has(id))) return;
   storage.set(key, JSON.stringify([...new Set([...current, ...read])].slice(0, 160)));
   showCount();
  }, 350);
 }

 function timeLabel(value) {
  if (!value) return null;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  const options = {day:'numeric', month:'short'};
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) options.timeZone = 'UTC';
  const time = element('time', '', new Intl.DateTimeFormat(document.documentElement.lang, options).format(date));
  time.dateTime = value;
  return time;
 }

 function card(item) {
  const node = element('article', 'notification-row');
  node.dataset.kind = item.kind;
  const content = element('div', 'notification-content');
  const heading = element('div', 'notification-title-line');
  const news = item.kind === 'news';
  const title = element('strong', 'notification-title', item.author || news ? item.title : t(item.title));
  if (item.author) title.setAttribute('data-no-translate', '');
  heading.append(title);
  const time = timeLabel(item.date);
  if (time && !news) heading.append(time);

  if (item.author) {
   const author = element('div', 'notification-author');
   const name = element('strong');
   window.SintetAccount.renderName(name, item.author.username, item.author);
   const pin = element('span', 'notification-pin');
   pin.append(icon(item.presentation || 'pin'), element('span', '', t(item.presentation ? 'Предупреждение' : 'Главное')));
   author.append(name, pin);
   content.append(author);
   node.append(window.SintetNotificationAvatar(item.author));
  } else {
   const mark = element('span', 'notification-mark');
   mark.append(icon(item.kind));
   node.append(mark);
  }

  content.append(heading);
  if (news && time) content.append(time);
  if (item.body) {
   const body = element('p', '', item.body);
   if (item.author) body.setAttribute('data-no-translate', '');
   content.append(body);
  }
  node.append(content);
  if (item.action) {
   const button = element('button', 'notification-action');
   button.type = 'button';
   button.append(icon(item.kind === 'sintet' ? 'sintet' : 'arrow'));
   if (news) {
    button.setAttribute('aria-label', t(item.label) + ' – ' + item.title);
    button.title = t(item.label);
   } else {
    button.append(element('span', '', t(item.label)));
   }
   button.onclick = async () => {
    if (item.kind === 'sintet') center.hidePopover();
    try { await item.action(); } catch (error) { window.toast?.(String(error)); }
   };
   (news ? node : content).append(button);
  }
  return node;
 }

 function empty(kind) {
  const node = element('div', 'notification-empty');
  node.append(icon(kind === 'system' ? 'bell' : 'friends'),
   element('span', '', t(kind === 'system' ? 'Пока нет системных уведомлений' : 'Новых заявок нет')));
  return node;
 }

 function requestRow(friend) {
  const row = friends.renderRow(friend);
  if (friend.incoming) row.querySelector('.friend-action')?.classList.add('notification-accept');
  return row;
 }

 function render(force = false) {
  showCount();
  if (!open()) return;
  const system = items();
  clearButton.hidden = section !== 'system' || !settings.hidden;
  clearButton.disabled = system.length === 0;
  const key = JSON.stringify([document.documentElement.lang, system]);
  if (force || key !== systemView) {
   systemView = key;
   lists.system.replaceChildren(...(system.length ? system.map(card)
    : [empty('system')]));
  }
  if (force && friends.renderRow) friendRows = friends.pending.map(requestRow);
  if (force || (friendRows.length ? lists.friends.firstChild !== friendRows[0] : !lists.friends.querySelector('.notification-empty'))) {
   lists.friends.replaceChildren(...(friendRows.length ? friendRows
    : [empty('friends')]));
  }
  markVisible();
  translateAnnouncements();
 }

 function select(kind, focus = false) {
  section = kind;
  scroller.scrollTop = 0;
  for (const tab of tabs) {
   const active = tab.dataset.section === kind;
   tab.setAttribute('aria-selected', String(active));
   tab.tabIndex = active ? 0 : -1;
   lists[tab.dataset.section].hidden = !active || !settings.hidden;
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
 function showSettings(show, restoreFocus = true) {
  if (show === !settings.hidden) return;
  if (show) feedScroll = scroller.scrollTop;
  settings.hidden = !show;
  categories.hidden = show;
  headingMark.hidden = show;
  settingsButton.hidden = show;
  clearButton.hidden = show || section !== 'system';
  backButton.hidden = !show;
  q('#notification-feed-title').hidden = show;
  q('#notification-preferences-title').hidden = !show;
  settingsButton.setAttribute('aria-expanded', String(show));
  for (const [kind, list] of Object.entries(lists)) list.hidden = show || kind !== section;
  scroller.scrollTop = show ? 0 : feedScroll;
  if (restoreFocus) (show ? backButton : settingsButton).focus({preventScroll:true});
  markVisible();
 }
 clearButton.onclick = () => {
  const visible = items();
  if (!visible.length || section !== 'system' || !settings.hidden) return;
  const key = dismissedKey();
  storage.set(key, JSON.stringify([...new Set([...visible.map(item => item.id), ...storedIDs(key)])].slice(0, 160)));
  q('#notification-system-tab').focus({preventScroll:true});
  render();
 };
 settingsButton.onclick = () => showSettings(true);
 backButton.onclick = () => showSettings(false);
 center.addEventListener('keydown', event => {
  if (event.key !== 'Escape' || settings.hidden) return;
  event.preventDefault();
  event.stopPropagation();
  showSettings(false);
 });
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

 async function refreshAnnouncements(active = open()) {
  const client = api();
  const interval = active ? announcementOpenInterval : announcementIdleInterval;
  if (!client?.LauncherAnnouncements || !identity || document.hidden || window.SintetNetwork?.offline ||
      announcementRequest || Date.now() - lastAnnouncementFetch < interval) return;
  const generation = accountGeneration;
  const request = generation + 1;
  announcementRequest = request;
  lastAnnouncementFetch = Date.now();
  try {
   const items = await client.LauncherAnnouncements(identity);
   if (generation !== accountGeneration) return;
   announcements = Array.isArray(items) ? items : [];
   render();
   showNextWarning();
   translateAnnouncements();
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
  announcementTranslations.clear();
  activeWarning = null;
  if (warningDialog.open) warningDialog.close();
  update = null;
  friends = {key: '', pending: [], renderRow: null};
  friendRows = [];
  lists.friends.replaceChildren(empty('friends'));
  render();
  void refreshAnnouncements();
 });
 window.addEventListener('sintet:notification-friends', ({detail}) => {
  friends = detail;
  friendRows = detail.pending.map(requestRow);
  render();
 });
 window.addEventListener('sintet:notification-update', ({detail}) => { update = detail; render(); });
 window.addEventListener('sintet:notification-news', ({detail}) => { news = detail; render(); });
 window.addEventListener('sintet:notification-minecraft', ({detail}) => { minecraft = detail; render(); });
 window.addEventListener('sintet:profile-badges', () => render(true));
 window.addEventListener('sintet:settings', () => render(true));
 new MutationObserver(() => {
  updateWarningText();
  render(true);
  translateAnnouncements();
 }).observe(document.documentElement, {attributes:true, attributeFilter:['lang']});
 window.addEventListener('sintet:network', () => {
  if (!window.SintetNetwork?.offline) {
   void refreshAnnouncements();
   if (open()) void refreshMinecraftFeeds();
  }
 });
 center.addEventListener('beforetoggle', event => {
  if (event.newState !== 'open') return;
  showSettings(false, false);
  position();
 });
 center.addEventListener('toggle', event => {
  const visible = event.newState === 'open';
  trigger.setAttribute('aria-expanded', String(visible));
  if (visible) {
   render();
   void refreshAnnouncements(true);
   void refreshMinecraftFeeds();
  }
 });
 document.addEventListener('visibilitychange', () => {
  if (document.hidden) return;
  void refreshAnnouncements(true);
  if (open()) void refreshMinecraftFeeds();
  markVisible();
  showNextWarning();
  translateAnnouncements();
 });
 window.addEventListener('resize', () => { if (open()) position(); });
 window.addEventListener('focus', () => void refreshAnnouncements(true));
 setInterval(() => void refreshAnnouncements(), announcementOpenInterval);
 setInterval(() => {
  void refreshMinecraftFeeds();
 }, 60_000);
 select('system');
})();
