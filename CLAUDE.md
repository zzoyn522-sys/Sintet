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

В настройках аккаунта тестировщика можно выбрать DEV. Подписанная сборка DEV предлагается только аккаунту, которому назначен выпуск. Она устанавливается в `Documents/Sintet DEV` и открывается отдельно. Владелец проверяет сборку и решает, принимать ли PR.

Владелец публикует из чистой ветки командой `./release-update.ps1 -Version 1.1.6 -Channel beta -Publish`. Версию нужно заменить на версию выпуска. Для DEV укажи `-Channel dev -DevAccountId <UUID>` и версию серии `0.x.x`. DEV использует отдельный ключ подписи. Для TEST укажи `-Channel test`. При публикации открывается отдельная ветка `releases/<канал>/<версия>` с коммитом выпуска. BETA и stable также синхронизируют `main`. При другой папке сайта передай `-SiteRoot`.

Чтобы выпустить DEV самостоятельно, запушь ветку и открой GitHub → Actions → Publish DEV → Run workflow. Выбери ветку самого workflow `dev-publisher`, а в поле `source` укажи свою ветку. Или используй `gh workflow run release-dev.yml --ref dev-publisher -f source=feature/lobby-ui`. GitHub соберёт конкретный коммит и подпишет выпуск через отдельный сервис DEV. Номер выпуска и SHA появятся в итогах запуска.

Ветка `dev-publisher` закреплена на проверенном коммите в сервисе публикации. Её обновляет владелец вместе с настройкой сервиса. Храни приватные ключи подписи, токены, данные игроков и локальные конфигурации вне Git.
