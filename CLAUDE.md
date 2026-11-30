# Sintet Launcher – руководство для Claude Code

Начни с [AGENTS.md](AGENTS.md). Этот приватный репозиторий содержит рабочие исходники лаунчера. Публичный [репозиторий Sintet](https://github.com/zzoyn522-sys/Sintet) и его релизы ведёт владелец `zzoyn522-sys`.

## Работа с правками

Подтяни `main` и создай отдельную ветку для задачи. После локальной проверки запушь ветку и открой PR в `main`. В PR укажи, как воспроизвести сценарий, какие тесты прошли и какие сервисы затронуты. Владелец проверяет сборку и принимает PR.

~~~powershell
git switch main
git pull --ff-only
git switch -c feature/lobby-ui
# После проверки и коммита изменений
git push -u origin HEAD
~~~

| Где | Что находится |
| --- | --- |
| `frontend/` | Интерфейс Wails, стили и переводы |
| `internal/launcher/`, `internal/workshop/` | Запуск Minecraft, установка и мастерская |
| `native/`, `bridge/` | Оверлей Windows и Java-агент Minecraft |
| `updates.go`, `updater/`, `cmd/update-release/` | Выбор обновлений, апдейтер и подписанные манифесты |

[Сайт и серверная часть](https://github.com/zzoyn522-sys/sintet-site) живут отдельно. При правках лобби, Sintet ID или обновлений проверь контракт клиента с соответствующим API сайта и сохрани совместимость с выпущенными клиентами.

## Локальная сборка

На Windows x64 нужны Go из `go.mod`, JDK 17+, Visual Studio 2022 Build Tools с C++ и Windows SDK, WebView2 Runtime и Node.js 22+ для JS-тестов. Выполняй команды из корня проекта. После каждой команды сборки проверь успешное завершение.

~~~powershell
$version = (Get-Content VERSION -Raw).Trim()
$publicKey = [regex]::Match((Get-Content updates.go -Raw), 'var updatePublicKeyHex\s*=\s*"([0-9a-f]{64})"').Groups[1].Value
cmd.exe /d /c native\build.bat
powershell.exe -NoProfile -ExecutionPolicy Bypass -File bridge/build.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File updater/build.ps1 -Version $version -UpdatePublicKey $publicKey
go build -trimpath -tags desktop,production -ldflags '-s -w -H windowsgui' -o Sintet-launcher.exe .
go test ./...
node --test 'tests/*.test.*' _checks/workshop-sources.test.mjs
~~~

Для локальной сборки используется публичный ключ из исходников. Тестируй изменение с отдельными тестовыми аккаунтами и данными Minecraft.

## DEV и выпуск обновлений

DEV пока запланирован. Когда канал появится, участник сможет запустить выпуск DEV из своей ветки. Сборка привязывается к SHA коммита, подписывается отдельным ключом DEV и предлагается только разрешённому аккаунту владельца. Владелец вручную устанавливает сборку, проверяет её и решает, принимать ли PR. DEV использует отдельную папку данных. Автоматизация сборки ветки получает только доступ к исходникам, а изолированный этап публикации получает полномочия исключительно для DEV.

Пока для PR используется локальная сборка. Выпуск TEST, BETA и stable запускает владелец по отдельному запросу. Храни приватные ключи подписи, токены, данные игроков и локальные конфигурации вне Git.
