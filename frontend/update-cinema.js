import { startUpdateCutscene } from './update-cutscene/scene.js';

const legacyCopy = {
  ru: ['SINTET / БОЛЬШОЕ ОБНОВЛЕНИЕ', 'Революция лаунчеров',
    'Мы полностью переосмыслили Sintet: обновили лаунчер, сайт и оформление. От запуска Minecraft и управления сборками до скриншотов и профиля теперь всё выглядит как части одного проекта.',
    'Знакомься: Пикс и новый живой ASCII-маскот.',
    'Год вычислений Пикса бесплатно', 'Всем пользователям Sintet доступен год бесплатных вычислений Пикса в пределах квоты.',
    'Дальше – больше.', 'Понятно'],
  en: ['SINTET / MAJOR UPDATE', 'A launcher revolution',
    'We redesigned Sintet from the ground up: the launcher, the website, and the interface. From launching Minecraft and managing modpacks to browsing screenshots and profiles, it all feels like one project.',
    'Meet PIX and the new animated ASCII mascot.',
    'A year of free PIX compute', 'Every Sintet user gets a year of free PIX compute, within a usage quota.',
    'More to come.', 'Got it'],
  uk: ['SINTET / ВЕЛИКЕ ОНОВЛЕННЯ', 'Революція лаунчерів',
    'Ми повністю переосмислили Sintet: оновили лаунчер, сайт та інтерфейс. Від запуску Minecraft і керування збірками до скриншотів і профілю все тепер виглядає як частини одного проєкту.',
    'Знайомся: Пікс і новий анімований ASCII-маскот.',
    'Рік обчислень Пікса безкоштовно', 'Усім користувачам Sintet доступний рік безкоштовних обчислень Пікса в межах квоти.',
    'Далі – більше.', 'Зрозуміло'],
  pt: ['SINTET / GRANDE ATUALIZAÇÃO', 'Uma revolução nos launchers',
    'Redesenhamos o Sintet do zero: o launcher, o site e a interface. Do lançamento do Minecraft e da gestão de modpacks às capturas de ecrã e ao perfil, tudo faz parte do mesmo projeto.',
    'Conhece o PIX e a nova mascote ASCII animada.',
    'Um ano de computação PIX gratuita', 'Todos os utilizadores do Sintet têm um ano de computação PIX gratuita, dentro de uma quota de utilização.',
    'Há mais a caminho.', 'Entendido'],
  es: ['SINTET / GRAN ACTUALIZACIÓN', 'Una revolución para los launchers',
    'Rediseñamos Sintet desde cero: el launcher, el sitio web y la interfaz. Desde abrir Minecraft y gestionar modpacks hasta ver capturas y perfiles, todo forma parte del mismo proyecto.',
    'Conoce a PIX y a la nueva mascota ASCII animada.',
    'Un año de computación de PIX gratis', 'Todos los usuarios de Sintet reciben un año de computación de PIX gratis, dentro de una cuota de uso.',
    'Esto solo acaba de empezar.', 'Entendido'],
};
const releaseCopy = {
  ru: [
    "SINTET / ОБНОВЛЕНИЕ ЛАУНЧЕРА",
    "Что нового в Sintet",
    "Мы доработали анимации интерфейса, добавили новые возможности, в том числе полноэкранный режим (F11).",
    "Теперь при скачивании видно источник файла, скорость и оставшееся время.",
    "Новый игровой оверлей",
    "Переработали вкладки, виджеты и список друзей. Добавили фильтр друзей онлайн.",
    "Спасибо, что вы с нами!",
    "Понятно"
  ],
  en: [
    "SINTET / LAUNCHER UPDATE",
    "What’s new in Sintet",
    "We’ve refined interface animations and added new features, including fullscreen mode (F11).",
    "Downloads now show the file source, speed and estimated time remaining.",
    "New in-game overlay",
    "We’ve redesigned the tabs, widgets and friends list, and added an online friends filter.",
    "Thanks for being with us!",
    "Got it"
  ],
  uk: [
    "SINTET / ОНОВЛЕННЯ ЛАУНЧЕРА",
    "Що нового в Sintet",
    "Ми вдосконалили анімації інтерфейсу та додали нові можливості, зокрема повноекранний режим (F11).",
    "Під час завантаження тепер видно джерело файлу, швидкість і час, що залишився.",
    "Новий ігровий оверлей",
    "Переробили вкладки, віджети та список друзів. Додали фільтр друзів онлайн.",
    "Дякуємо, що ви з нами!",
    "Зрозуміло"
  ],
  pt: [
    "SINTET / ATUALIZAÇÃO DO LAUNCHER",
    "Novidades do Sintet",
    "Melhorámos as animações da interface e adicionámos novas funcionalidades, incluindo o modo de ecrã inteiro (F11).",
    "As transferências mostram agora a origem do ficheiro, a velocidade e o tempo restante.",
    "Novo overlay no jogo",
    "Redesenhámos os separadores, os widgets e a lista de amigos. Adicionámos um filtro de amigos online.",
    "Obrigado por estar connosco!",
    "Entendido"
  ],
  es: [
    "SINTET / ACTUALIZACIÓN DEL LAUNCHER",
    "Novedades de Sintet",
    "Hemos mejorado las animaciones de la interfaz y añadido nuevas funciones, incluido el modo de pantalla completa (F11).",
    "Las descargas ahora muestran el origen del archivo, la velocidad y el tiempo restante.",
    "Nuevo overlay en el juego",
    "Rediseñamos las pestañas, los widgets y la lista de amigos. Añadimos un filtro de amigos conectados.",
    "¡Gracias por estar con nosotros!",
    "Entendido"
  ],
};
const holidayGreeting = {
  ru: [
    "SINTET / ПРАЗДНИЧНОЕ ОБНОВЛЕНИЕ",
    "С Рождеством!",
    "Счастливых новогодних праздников!"
  ],
  en: [
    "SINTET / HOLIDAY UPDATE",
    "Merry Christmas!",
    "Happy holidays and a happy New Year!"
  ],
  uk: [
    "SINTET / СВЯТКОВЕ ОНОВЛЕННЯ",
    "З Різдвом!",
    "Щасливих новорічних свят!"
  ],
  pt: [
    "SINTET / ATUALIZAÇÃO FESTIVA",
    "Feliz Natal!",
    "Boas festas e um feliz Ano Novo!"
  ],
  es: [
    "SINTET / ACTUALIZACIÓN FESTIVA",
    "¡Feliz Navidad!",
    "¡Felices fiestas y próspero Año Nuevo!"
  ],
};

function localize(variant) {
  const lang = document.documentElement.lang.toLowerCase().split('-')[0];
  const nodes = scene.querySelectorAll('[data-cinema-copy]');
  const source = variant === 'legacy' ? legacyCopy : releaseCopy;
  const content = [...(source[lang] ?? source.en)];
  if (variant === 'holiday') {
    [content[0], content[1], content[6]] = holidayGreeting[lang] ?? holidayGreeting.en;
  }
  nodes.forEach((node, index) => { node.textContent = content[index]; });
}
const scene = document.createElement('dialog');
scene.id = 'update-cinema';
scene.classList.add('sintet-primary-modal');
scene.setAttribute('aria-labelledby', 'update-cinema-title');
scene.setAttribute('aria-describedby', 'update-cinema-description');
scene.setAttribute('data-no-translate', '');
scene.innerHTML = `<div class="update-cinema-visual" aria-hidden="true"></div>
<div class="update-cinema-copy">
  <header>
    <span class="update-cinema-kicker" data-cinema-copy></span>
    <h2 id="update-cinema-title" data-cinema-copy></h2>
  </header>
  <div id="update-cinema-description">
    <p data-cinema-copy></p>
    <p data-cinema-copy></p>
    <div class="update-cinema-offer">
      <h3 data-cinema-copy></h3>
      <p data-cinema-copy></p>
    </div>
  </div>
  <p class="update-cinema-closer" data-cinema-copy></p>
  <footer><button type="button" class="update-cinema-primary" data-cinema-copy disabled></button></footer>
</div>`;
document.body.append(scene);
const primary = scene.querySelector('button');
let session;

scene.addEventListener('cancel', event => {
  if (!session?.ready) event.preventDefault();
});
scene.addEventListener('close', () => {
  if (!session) return;
  const { dispose, timer, focused } = session;
  session = undefined;
  clearTimeout(timer);
  dispose?.();
  if (focused instanceof HTMLElement && focused.isConnected) focused.focus();
});
primary.addEventListener('click', () => {
  if (session?.ready) scene.close();
});

function play(variant, onPresented) {
  const run = { ready: false, focused: document.activeElement };
  session = run;
  localize(variant);
  scene.scrollTop = 0;
  primary.disabled = true;
  scene.removeAttribute('data-ready');
  function finishEntrance() {
    if (session !== run || run.ready || !scene.open) return;
    run.ready = true;
    clearTimeout(run.timer);
    primary.disabled = false;
    scene.setAttribute('data-ready', '');
    if (scene.scrollHeight <= scene.clientHeight) primary.focus({ preventScroll: true });
    if (variant === 'legacy') onPresented?.();
  }
  try {
    scene.showModal();
    // The release is consumed when its dialog becomes visible, even if closed mid-animation.
    if (variant !== 'legacy') onPresented?.();
    // The information and dismissal remain available if the renderer fails.
    run.timer = setTimeout(finishEntrance, 1800);
    run.dispose = startUpdateCutscene(scene, { variant, onFinish: finishEntrance });
  } catch (error) {
    console.warn('Sintet update illustration could not start:', error);
    if (!scene.open) session = undefined;
  }
}
const campaignBlocked = () => document.hidden || !document.hasFocus() || !!session ||
  !!window.SintetIdentity?.startupNoticePending?.() ||
  !!document.querySelector('dialog[open], [popover]:popover-open, .launcher-invitation:not([hidden])');

async function startOfficialCampaign() {
  await window.SintetImport?.onboarding;
  for (let attempt = 0; attempt < 120 && !window.go?.main?.App; attempt++) {
    await new Promise(resolve => setTimeout(resolve, 100));
  }
  const app = window.go?.main?.App;
  if (!app?.UpdateCinemaPending || !app?.UpdateCinemaVariant || !app?.AcknowledgeUpdateCinema ||
      !await app.UpdateCinemaPending()) return;
  const retryOffer = () => setTimeout(() => void offer().catch(report), 900);
  async function offer() {
    if (campaignBlocked()) {
      retryOffer();
      return;
    }
    // Resolve the season at presentation time, not when startup begins.
    const variant = await app.UpdateCinemaVariant();
    if (!['legacy', 'holiday', 'standard'].includes(variant)) return;
    if (campaignBlocked()) {
      retryOffer();
      return;
    }
    play(variant, () => void app.AcknowledgeUpdateCinema().then(saved => {
      if (!saved) report(new Error('campaign acknowledgement could not be saved'));
    }).catch(report));
  }
  await offer();
}
function report(error) {
  console.warn('Sintet official update illustration could not start:', error);
}
if (document.readyState === 'complete') void startOfficialCampaign().catch(report);
else window.addEventListener('load', () => void startOfficialCampaign().catch(report), { once: true });