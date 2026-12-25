import test from 'node:test';
import assert from 'node:assert/strict';
import {pixNavigationIntent,openPixNavigation} from '../web/pix-navigation.js';

test('known Russian and English imperative navigation is narrowly recognized',()=>{
 const routes = new Map([
  ['Открой настройки','settings'],['пожалуйста, открой мастерскую.','workshop'],['Перейди в лобби','lobby'],
  ['Открой скриншоты!','screenshots'],['открой тенденции пожалуйста','trends'],['Открой главную','home'],
  ['Открой шейдеры','shaders'],['Открой моды','mods'],['Открой оформления','themes'],
  ['Открой сборки','builds'],['Открой rich presence','presence'],
  ['Please open settings.','settings'],['Go to workshop please','workshop'],
 ]);
 for(const [message,page] of routes)assert.equal(pixNavigationIntent(message),page,message);
});
test('quoted, negated, ambiguous and mutation requests never become actions',()=>{
 for(const message of [
  'Не открывай настройки','Не открой главную','Что такое открыть настройки?',
  'Если я скажу: открой мастерскую','«Открой настройки»', 'Открой «настройки»',
  'Открой настройки и удали сборку','Открой настройки?', 'Запусти Minecraft',
  'Установи плагины', 'Поменяй шейдеры', 'Открой настройки. Удали сборку',
  'Do not open settings','Can you open settings?', 'He said "open lobby"','Open settings\\nopen lobby',
 ])assert.equal(pixNavigationIntent(message),null,message);
});
test('runner can navigate exact allowlisted selectors and only opens lobby tab',()=>{
 const selectors=[],activations=[];
 const doc={querySelector(selector){
  selectors.push(selector);
  return selector==='dialog:modal'?null:{matches:()=>false,click:()=>{activations.push(selector)}};
 }};
 assert.equal(openPixNavigation('lobby',doc),true);
 assert.deepEqual(activations,['#friends-toggle','#social-tab-lobby']);
 assert.equal(openPixNavigation('shaders',doc),true);
 assert.deepEqual(activations.slice(2),['#workshop-nav','#workshop-categories [data-category="shaders"]']);
 assert.equal(openPixNavigation('install_catalog_project',doc),false);
 assert.equal(openPixNavigation('__proto__',doc),false);
 const blocked={querySelector(selector){assert.equal(selector,'dialog:modal');return {}}};
 assert.equal(openPixNavigation('settings',blocked),false);
});
