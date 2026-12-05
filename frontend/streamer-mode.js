(() => {
 const root = document.documentElement;
 function preview(enabled) {
  root.toggleAttribute('data-streamer-mode',enabled === true);
  if (enabled) {
   const logs = document.querySelector('#logs-dialog[open]');
   if (logs) logs.close();
  }
 }
 try { preview(localStorage.getItem('sintet.streamerMode') === 'true'); } catch {}
 document.addEventListener('click', event => {
  if (root.hasAttribute('data-streamer-mode') &&
      event.target instanceof Element &&
      event.target.closest('#account-handle,#friends-copy-room,#friends-endpoint')) {
   event.preventDefault();
   event.stopImmediatePropagation();
  }
 }, true);
 window.SintetStreamerMode = {
  preview,
  active: () => root.hasAttribute('data-streamer-mode'),
  commit(enabled) {
   preview(enabled);
   try { localStorage.setItem('sintet.streamerMode',String(!!enabled)); } catch {}
  },
 };
})();
