const pages = Object.freeze({
 profile:{label:'Профиль',selector:'#account-button'},
 wardrobe:{label:'Скин и плащ',selector:'#wardrobe-toggle'},
 friends:{label:'Друзья',selector:'#friends-toggle'},
 logs:{label:'Журнал игры',selector:'#open-logs'},
 appearance:{label:'Оформление',selector:'#settings-nav',tab:'#settings-tab-appearance'},
 resources:{label:'Ресурс-паки',selector:'#workshop-nav',category:'resources'},
 home:{label:'Главная',selector:'[data-page="home"]'},
 settings:{label:'Настройки',selector:'#settings-nav'},
 workshop:{label:'Мастерская',selector:'#workshop-nav'},
 screenshots:{label:'Скриншоты',selector:'#screenshots-toggle'},
 trends:{label:'Тенденции',selector:'#trends-toggle'},
 presence:{label:'Rich Presence',selector:'#rich-presence-toggle'},
 builds:{label:'Сборки',selector:'#workshop-nav',category:'modpacks'},
 mods:{label:'Моды',selector:'#workshop-nav',category:'mods'},
 shaders:{label:'Шейдеры',selector:'#workshop-nav',category:'shaders'},
 themes:{label:'Оформления',selector:'#workshop-nav',category:'themes'},
 lobby:{label:'Лобби',selector:'#friends-toggle',tab:'#social-tab-lobby'},
});
const aliases = new Map(Object.entries({
 'профиль':'profile','гардероб':'wardrobe','скин и плащ':'wardrobe','друзей':'friends','друзья':'friends',
 'журнал':'logs','журнал игры':'logs','логи':'logs','оформление':'appearance','ресурс-паки':'resources',
 'главную':'home','главную страницу':'home','home':'home',
 'настройки':'settings','settings':'settings','мастерскую':'workshop','workshop':'workshop',
 'скриншоты':'screenshots','screenshots':'screenshots',
 'тенденции':'trends','тренды':'trends','trends':'trends',
 'rich presence':'presence','сборки':'builds','modpacks':'builds','builds':'builds',
 'моды':'mods','mods':'mods','шейдеры':'shaders','shaders':'shaders',
 'оформления':'themes','themes':'themes','лобби':'lobby','lobby':'lobby',
}));
export function pixNavigationIntent(message) {
 if(typeof message!=='string'||/[\n\r"'«»`]/.test(message))return null;
 const normalized=message.trim().toLowerCase().replace(/[ \t]+/g,' ').replace(/[.!]$/,'');
 const command=/^(?:пожалуйста,? )?(?:открой|откройте|перейди в|open|go to) (.+?)(?:,? пожалуйста| please)?$/.exec(normalized.replace(/^please /,''));
 return command?aliases.get(command[1])??null:null;
}
export function pixNavigationLabel(target) {
 return Object.hasOwn(pages,target)?pages[target].label:'';
}
export function openPixNavigation(target,doc=document) {
 if(target==='logs'&&window.SintetStreamerMode?.active())return false;
 if(!Object.hasOwn(pages,target)||doc.querySelector('dialog:modal'))return false;
 const {selector,category,tab}=pages[target];
 const link=doc.querySelector(selector);
 const targetTab=tab?doc.querySelector(tab):category?doc.querySelector('#workshop-categories [data-category="'+category+'"]'):null;
 if(!link||link.disabled||((tab||category)&&(!targetTab||targetTab.disabled)))return false;
 if(!link.matches('.active,[aria-pressed="true"],[aria-expanded="true"]'))link.click();
 if(targetTab&&!targetTab.matches('[aria-selected="true"]'))targetTab.click();
 return true;
}
