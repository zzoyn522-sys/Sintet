# PIX

Код и ресурсы Пикса собраны в этой папке.

- `native/pix_renderer.cpp` — модель, свет и OpenGL шейдер.
- `native/pix_window.cpp` — прозрачное окно, размещение и передача ввода.
- `web/pix-pet.js` и `web/pix-pet.css` — поведение и внешний вид Пикса.
- `web/pix-model.js` — резервный рендер Three.js.
- `web/assets/` — геометрия модели и атлас текстур.
- `tools/export-pix.mjs` — экспорт модели Blockbench.

У лаунчера остаются несколько точек подключения к общей папке. Настройки и разметка находятся в `frontend/index.html`, вызовы лаунчера — в `app.go`, выдача ресурсов — в `avatar_cache.go`, а сборка Windows DLL — в `native/build.bat`.

Изменения в `native/pix_renderer.cpp` или `native/pix_window.cpp` включаются в приложение командой сборки проекта `native/build.bat`.

## Анимации

В сборку попадает 21 именованный клип. Технические клипы Blockbench с префиксом
`transition_` не пакуются: в лаунчере плавный переход строится из текущей позы.
`PixSetState(name)` принимает оригинальные имена клипов, включая `Idle`, `Thinking`
и `Sleep`. Обычные клики по-прежнему идут через `PixInput` и перебирают
только клипы `click_`. При возврате `Idle` продолжает текущую фазу.

`native/build.bat test` проверяет все клипы на OpenGL и повторные клики
на разных фазах. Экспорт из рабочего файла выполняется через
`node pix/tools/export-pix.mjs <model.bbmodel> pix/web/assets`.

## Публикация тестировщикам

Из корня проекта закоммить изменения, затем запусти в PowerShell:

```powershell
git add -A
git commit -m "Fix PIX renderer"
$env:Path = 'C:\Users\zzoyn\Documents\Codex\2026-11-06\new-chat-3\work\toolchain\go\bin;' + $env:Path
.\release-update.ps1 -Version 0.1.183 -Channel test -Publish -SiteRoot 'C:\Users\zzoyn\Documents\Codex\2026-11-06\new-chat-3\outputs\sintet-id'
```

`release-update.ps1` сам пересобирает нативную DLL через `native/build.bat`, собирает лаунчер, публикует обновление тестировщикам и отправляет релизную ветку на GitHub. Перед запуском репозиторий должен быть закоммичен без незакоммиченных изменений. Для следующей тестовой версии увеличь номер в `-Version`.
