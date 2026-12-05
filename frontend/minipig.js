(() => {
 const trail = document.getElementById('minipig-trail');
 const pig = document.getElementById('minipig');
 const translate = text => window.SintetText.translate(text);
 const api = () => window.go?.main?.App;
 const states = new Map();
 let account = '';
 let inView = false;

 function show() {
  const state = states.get(account);
  trail.hidden = !account || state === 'claimed';
  pig.hidden = !inView || (state !== 'available' && state !== 'claiming' && state !== 'leaving');
  pig.disabled = state === 'claiming' || state === 'leaving';
  trail.classList.toggle('minipig-leaving',state === 'leaving');
 }

 async function load() {
  const id = account;
  if (!id || !inView || !api() || states.has(id)) return;
  states.set(id,'loading');
  try {
   const reward = await api().MinipigStatus(id);
   states.set(id,reward.claimed ? 'claimed' : 'available');
  } catch {
   states.set(id,'unavailable');
  }
  show();
 }

 const observer = new IntersectionObserver(([entry]) => {
  inView = entry.isIntersecting;
  if (!inView && states.get(account) === 'unavailable') states.delete(account);
  show();
  void load();
 });
 observer.observe(trail);

 function setAccount(detail) {
  account = detail?.provider === 'sintet' ? detail.account?.id || '' : '';
  show();
  void load();
 }
 window.addEventListener('sintet:identity',({detail}) => setAccount(detail));
 setAccount(window.SintetIdentity?.current());

 pig.addEventListener('click',async () => {
  const id = account;
  if (!id || states.get(id) !== 'available') return;
  states.set(id,'claiming');
  show();
  try {
   const reward = await api().ClaimMinipig(id);
   if (!reward.claimed) throw new Error('Minipig claim not confirmed');
   if (account !== id) {
    states.set(id,'claimed');
    return;
   }
   states.set(id,'leaving');
   show();
   if (reward.awarded) toast(translate('Получен значок «Минипиг»'));
   window.dispatchEvent(new Event('sintet:badge-catalog'));
   window.dispatchEvent(new Event('sintet:badge-assignments'));
   const animation = pig.querySelector('.minipig-sprite').getAnimations().find(item => item.animationName === 'minipig-escape');
   if (animation) await animation.finished.catch(() => {});
   states.set(id,'claimed');
  } catch {
   states.set(id,'available');
   if (account === id) toast(translate('Не удалось получить значок. Попробуй ещё раз.'));
  } finally {
   show();
  }
 });
})();
