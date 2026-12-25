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
