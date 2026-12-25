const navigation = new Map([
 ['workshop', ['#workshop-nav']],
 ['settings', ['#settings-nav']],
 ['home', ['[data-page="home"]']],
 ['screenshots', ['#screenshots-toggle']],
 ['notifications', ['#notifications-toggle']],
 ['friends', ['#friends-toggle']],
 ['wardrobe', ['#wardrobe-toggle']],
 ['profile', ['#account-button']],
 ['logs', ['#open-logs']],
 ['game_folder', ['#settings-nav', '#open-game-folder']],
 ['build_folder', ['[data-page="home"]', '#open-profile-folder']],
 ['appearance', ['#settings-nav', '#settings-tab-appearance']],
 ['memory', ['#settings-nav', '#settings-tab-launcher', '[href="#launcher-settings-runtime"]']],
 ['overlay', ['#settings-nav', '#settings-tab-launcher', '[href="#launcher-settings-social"]']],
 ['backups', ['#settings-nav', '#settings-tab-launcher', '[href="#launcher-settings-backup"]']],
 ['storage', ['#settings-nav', '#settings-tab-launcher', '[href="#launcher-settings-storage"]']],
]);
export function openPixLauncherPage(target) {
 const buttons=navigation.get(target);
 if(!buttons)return false;
 for(const selector of buttons){
  const button=document.querySelector(selector);
  if(!button||button.disabled)return false;
  if(selector==='#open-logs'&&window.SintetStreamerMode.active())return false;
  if(button.matches('[aria-expanded="true"], #screenshots-toggle[aria-pressed="true"]'))continue;
  button.click();
 }
 return true;
}
