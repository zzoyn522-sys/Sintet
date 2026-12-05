(() => {
 const root = document.documentElement;
 const system = matchMedia('(prefers-color-scheme: dark)');
 const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
 const normalize = value => ['dark','light','system'].includes(value) ? value : 'dark';
 let mode = 'dark';
 let transition;
 try { mode = normalize(localStorage.getItem('sintet.colorMode')); } catch {}

 const resolved = () => mode === 'system' ? (system.matches ? 'dark' : 'light') : mode;
 function apply() {
  const scheme = resolved();
  if (root.dataset.colorMode === scheme) return;
  root.dataset.colorMode = scheme;
  window.dispatchEvent(new CustomEvent('sintet:color-mode',{detail:scheme}));
 }

 function update() {
  transition?.skipTransition();
  if (root.dataset.colorMode === resolved()) return;
  if (!document.startViewTransition || reducedMotion.matches || document.hidden) {
   apply();
   return;
  }
  const current = document.startViewTransition(apply);
  transition = current;
  current.ready.catch(() => {});
  current.finished.catch(() => {}).finally(() => {
   if (transition === current) transition = undefined;
  });
 }

 function preview(value) {
  const next = normalize(value);
  if (mode === next) return;
  mode = next;
  update();
 }

 apply();
 system.addEventListener('change',() => { if (mode === 'system') update(); });
 window.SintetColorMode = {
  preview,
  commit(value) {
   const saved = normalize(value);
   preview(saved);
   try { localStorage.setItem('sintet.colorMode',saved); } catch {}
   const method = {system:'WindowSetSystemDefaultTheme',light:'WindowSetLightTheme',dark:'WindowSetDarkTheme'}[saved];
   window.runtime?.[method]?.();
  },
 };
})();
