(() => {
 const button = document.querySelector('#window-fullscreen');
 const root = document.documentElement;
 const api = () => window.go?.main?.App;
 let active = false;
 let pending = false;
 let frame = 0;
 let revision = 0;

 function render(fullscreen) {
  active = fullscreen;
  root.toggleAttribute('data-window-fullscreen',fullscreen);
  button.setAttribute('aria-pressed',String(fullscreen));
  button.setAttribute('aria-description',fullscreen ? 'F11 / Esc' : 'F11');
 }

 function sync() {
  if (pending || frame || !api()?.LauncherIsFullscreen) return;
  frame = requestAnimationFrame(async () => {
   frame = 0;
   if (pending) return;
   const request = ++revision;
   try {
    const fullscreen = await api().LauncherIsFullscreen();
    if (request === revision) {
     render(fullscreen);
     button.disabled = false;
    }
   } catch {}
  });
 }

 async function set(fullscreen) {
  if (pending || button.disabled) return;
  pending = true;
  ++revision;
  try {
   const actual = await api().SetLauncherFullscreen(fullscreen);
   render(actual);
   if (actual !== fullscreen) toast('Не удалось переключить полноэкранный режим');
  } catch {
   toast('Не удалось переключить полноэкранный режим');
  } finally {
   pending = false;
   sync();
  }
 }

 button.addEventListener('click',() => void set(!active));
 document.addEventListener('keydown',event => {
  if (event.defaultPrevented || event.repeat || event.isComposing || button.disabled ||
      event.altKey || event.ctrlKey || event.metaKey || event.shiftKey ||
      event.target?.id === 'overlay-hotkey') return;
  if (event.key === 'F11') {
   event.preventDefault();
   void set(!active);
  } else if (event.key === 'Escape' && active &&
      !document.querySelector('dialog:modal, [popover]:popover-open:not(#toast)')) {
   event.preventDefault();
   void set(false);
  }
 });
 window.addEventListener('sintet:settings',sync);
 window.addEventListener('resize',sync);
 window.addEventListener('focus',sync);
 sync();
})();
