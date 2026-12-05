(() => {
 const q = id => document.getElementById(id);
 const scope = q('launcher-settings-backup');
 const profiles = q('backup-profiles');
 const files = [...scope.querySelectorAll('[data-backup-item]')];
 const all = q('backup-all');
 const directory = q('backup-directory');
 const interval = q('world-backup-minutes');
 const run = q('backup-run');
 const status = q('backup-status');
 const api = () => window.go?.main?.App;
 let selected = new Set();
 let busy = false;
 let configured = false;
 let latestRequest = 0;
 let profilesRequest = 0;

 function formatLast(value) {
  const date = new Date(value);
  q('backup-last').textContent = date.getUTCFullYear() > 1 ? date.toLocaleString(document.documentElement.lang) : 'Пока нет копий';
 }
 function update() {
  profiles.hidden = all.checked;
  q('backup-mod-format').hidden = !files.find(input => input.dataset.backupItem === 'mods').checked;
  interval.disabled = !q('world-backup').checked;
  window.SintetUI?.select.refresh(interval);
  run.disabled = !configured || busy || (!all.checked && !selected.size) || !files.some(input => input.checked);
 }
 function markChanged() {
  q('settings-status').textContent = 'Есть несохранённые изменения';
  update();
 }
 function read() {
  return {
   directory: directory.value.trim(),
   keep: Number(q('backup-keep').value),
   all: all.checked,
   profiles: [...selected],
   items: files.filter(input => input.checked).map(input => input.dataset.backupItem),
   modList: q('backup-mod-list').value === 'list',
  };
 }
 async function refreshLast() {
  const request = ++latestRequest;
  try {
   const date = await api()?.LastInstanceBackup(directory.value.trim());
   if (request === latestRequest) formatLast(date);
  } catch {}
 }
 async function refreshProfiles() {
  const request = ++profilesRequest;
  try {
   const list = await api()?.Installations();
   if (request !== profilesRequest || !list) return;
   const rows = list.map(profile => {
    const row = document.createElement('label');
    row.className = 'check-label';
    const input = document.createElement('input');
    input.type = 'checkbox';
    input.checked = selected.has(profile.id);
    input.addEventListener('change', () => {
     if (input.checked) selected.add(profile.id);
     else selected.delete(profile.id);
     markChanged();
    });
    const label = document.createElement('span');
    label.textContent = [profile.name, profile.base, profile.loader].filter(Boolean).join(' · ');
    row.append(input,label);
    return row;
   });
   profiles.replaceChildren(...rows);
   if (!rows.length) profiles.textContent = 'Пока нет установленных сборок и версий';
  } catch {}
 }
 function fill(settings) {
  configured = true;
  directory.value = settings?.directory || '';
  q('backup-keep').value = String(settings?.keep || 5);
  q('backup-mod-list').value = settings?.modList ? 'list' : 'full';
  all.checked = settings?.all !== false;
  selected = new Set(settings?.profiles || []);
  const items = settings?.items || ['worlds'];
  for (const input of files) input.checked = items.includes(input.dataset.backupItem);
  for (const id of ['backup-keep','backup-mod-list']) window.SintetUI?.select.refresh(q(id));
  update();
  void refreshLast();
  void refreshProfiles();
 }
 for (const input of [...files,all,q('backup-keep'),q('backup-mod-list')]) input.addEventListener('change',()=>{
  markChanged();
  if (input === all && !all.checked) void refreshProfiles();
 });
 q('world-backup').addEventListener('change',update);
 q('settings-nav').addEventListener('click',()=>{void refreshProfiles(); void refreshLast()});
 q('backup-browse').addEventListener('click',async () => {
  try {
   const folder = await api()?.ChooseInstanceBackupDirectory();
   if (folder) {
    directory.value = folder;
    markChanged();
    await refreshLast();
   }
  } catch (error) { status.textContent = String(error); }
 });
 q('backup-reset-directory').addEventListener('click',()=>{
  directory.value = '';
  markChanged();
  void refreshLast();
 });
 q('open-world-backups').addEventListener('click', async () => {
  try { await api()?.OpenInstanceBackupDirectory(directory.value.trim()); }
  catch (error) { status.textContent = String(error); }
 });
 run.addEventListener('click', async () => {
  const draft = read();
  busy = true;
  update();
  status.textContent = 'Создаём резервные копии…';
  try {
   const result = await api().RunInstanceBackup(draft);
   status.textContent = window.SintetText.format('Создано копий: %d',result.copied);
  } catch (error) {
   status.textContent = window.SintetStreamerMode.active() ? 'Не удалось создать резервную копию' : String(error);
  } finally {
   busy = false;
   update();
   void refreshLast();
  }
 });
 let subscribed = false;
 window.addEventListener('sintet:settings', () => {
  if (subscribed || !window.runtime?.EventsOn) return;
  subscribed = true;
  window.runtime.EventsOn('sintet:instance-backup', () => void refreshLast());
  window.runtime.EventsOn('sintet:instance-backup-error',message=>{if(!busy)status.textContent=message});
 });
 window.SintetBackups = {fill,read};
})();
