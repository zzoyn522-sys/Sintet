(() => {
  const intro = document.querySelector('#boot-art');
  const motion = matchMedia('(prefers-reduced-motion: reduce)');
  const finish = () => {
    clearTimeout(fallback);
    intro.remove();
    document.removeEventListener('keydown',finish);
    motion.removeEventListener('change',finish);
  };
  const fallback = setTimeout(finish, 1200);
  intro.addEventListener("animationend", event => {
    if (event.target === intro) finish();
  });
  if (motion.matches || window.SintetThemePreview) return finish();
  document.addEventListener('keydown',finish);
  intro.addEventListener('pointerdown',finish);
  motion.addEventListener('change',finish);
})();
