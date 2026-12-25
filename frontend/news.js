(() => {
 const workspace = document.querySelector('#play-workspace');
 const toggle = document.querySelector('#news-toggle');
 const panel = document.querySelector('#minecraft-news');
 const presenceToggle = document.querySelector('#rich-presence-toggle');
 const presencePanel = document.querySelector('#rich-presence');
 const q = selector => panel.querySelector(selector);
 const photo = q('#news-photo');
 const card = q('#news-card');
 const title = q('#news-title');
 const date = q('#news-date');
 const status = q('#news-status');
 const counter = q('#news-counter');
 const controls = q('#news-controls');
 const more = q('#news-more');
 const retry = q('#news-retry');
 const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
 const dateFormat = () => new Intl.DateTimeFormat(document.documentElement.lang,{day:'numeric',month:'long',timeZone:'UTC'});
 let api, loading = false, animation;
 let entries = [];
 let index = 0;
 let collapsed = storage.get('newsCollapsed','false') === 'true';

 window.addEventListener('sintet:settings',()=>{if(entries.length)render()});

 function applyLayout() {
  workspace.classList.toggle('news-collapsed',collapsed);
  panel.inert = collapsed;
  toggle.setAttribute('aria-expanded',String(!collapsed));
  const action = collapsed ? 'Развернуть новости' : 'Свернуть новости';
  toggle.title = action;
  toggle.setAttribute('aria-label',action);
 }

 function showOffline(){
  panel.classList.add('news-offline');
  status.hidden=false;
  status.textContent=window.SintetNetwork.message;
  controls.hidden=true;
  counter.hidden=true;
  more.hidden=true;
  retry.hidden=true;
 }
 function render(direction = 0) {
  if(window.SintetNetwork.offline){showOffline();return}
  const entry = entries[index];
  if (!entry) return;
  title.textContent = entry.title.replaceAll('\u2014','–');
  photo.style.backgroundImage = entry.image ? 'url('+JSON.stringify(entry.image)+')' : 'none';
  const published = new Date(entry.date+'T00:00:00Z');
  date.hidden = !Number.isFinite(published.getTime());
  if (!date.hidden) {
   date.dateTime = entry.date;
   date.textContent = dateFormat().format(published);
  }
  counter.textContent = (index+1)+' / '+entries.length;
  counter.hidden = entries.length < 2;
  controls.hidden = entries.length < 2;
  more.hidden = false;
  status.hidden = true;
  if (direction && !reducedMotion.matches) {
   animation?.cancel();
   animation = card.animate(
    [{opacity:.15,transform:'translateX('+direction*13+'px)'},{opacity:1,transform:'translateX(0)'}],
    {duration:210,easing:'ease-out'},
   );
  }
 }

 async function load() {
  if(window.SintetNetwork.offline){showOffline();return}
  if (!api || loading) return;
  panel.classList.remove('news-offline');
  loading = true;
  status.hidden = false;
  status.textContent = 'Загружаем новости…';
  retry.hidden = true;
  try {
   entries = await api.MinecraftNews() || [];
   if (!entries.length) throw Error('Empty news feed');
   window.dispatchEvent(new CustomEvent('sintet:notification-news', {detail: entries}));
   index = 0;
   render();
  } catch {
   if(window.SintetNetwork.offline){showOffline();return}
   status.textContent = 'Не удалось загрузить новости';
   retry.hidden = false;
  } finally { loading = false; }
 }

 function move(direction) {
  if (entries.length < 2) return;
  index = (index+direction+entries.length)%entries.length;
  render(direction);
 }
 q('#news-prev').onclick = () => move(-1);
 q('#news-next').onclick = () => move(1);
 more.onclick = async () => {
  try { await api.OpenMinecraftNews(entries[index].link); }
  catch(error) { toast(String(error)); }
 };
 retry.onclick = load;
 panel.addEventListener('keydown',event=>{
  if (event.key!=='ArrowLeft'&&event.key!=='ArrowRight') return;
  if (entries.length<2) return;
  event.preventDefault();
  move(event.key==='ArrowLeft'?-1:1);
 });
 toggle.onclick = () => {
  collapsed = !collapsed;
  applyLayout();
  storage.set('newsCollapsed',String(collapsed));
  window.dispatchEvent(new Event('sintet:news-layout'));
  if (!collapsed && !entries.length) void load();
 };
 presenceToggle.onclick=()=>{
  if(presencePanel.inert)window.SintetPage('rich-presence');
  else window.SintetReturnToPage();
 };
 document.addEventListener('keydown',event=>{
  if(event.key!=='Escape'||event.defaultPrevented||presencePanel.inert||document.querySelector('dialog:modal,:popover-open'))return;
  if(event.target.matches('input[type=search]')&&event.target.value)return;
  event.preventDefault();
  window.SintetReturnToPage();
  presenceToggle.focus({preventScroll:true});
 });
 window.addEventListener('sintet:network',event=>{
  if(event.detail.offline)showOffline();
  else{panel.classList.remove('news-offline');if(!collapsed)void load()}
 });
 if(window.SintetNetwork.offline)showOffline();
 applyLayout();
 (async()=>{
  for (let i=0;i<100&&!window.go?.main?.App;i++) await new Promise(resolve=>setTimeout(resolve,100));
  api=window.go?.main?.App;
  if(api&&!collapsed) await load();
  else if(!api) status.textContent='Открой Sintet через Start.bat';
 })();
})();
