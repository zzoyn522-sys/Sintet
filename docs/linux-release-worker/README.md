# Изолированный канал обновлений Linux Alpha

Это локальная реализация сервера и инструмента подготовки релиза для Alpha 10. **Она не развёрнута и не меняет существующие публичные Stable/Beta/TEST Windows.** При отсутствии Linux-объектов сервер должен возвращать 404; клиент не должен предлагать Windows EXE, удалять текущий релиз или менять канал.

## Протокол

- GET/HEAD https://sintet-updates.zzoyn522.workers.dev/linux/alpha/latest.json
- GET/HEAD https://sintet-updates.zzoyn522.workers.dev/linux/alpha/Sintet-1.1.28-alpha10-linux-x86_64.tar.gz
- Другие ОС, ARM, Stable/Beta/TEST, произвольные имена, методы записи и Windows rollback не поддерживаются в этом пространстве имён.
- R2 binding RELEASES; ключи: launcher/linux/alpha/latest.json и launcher/linux/alpha/Sintet-<version>-linux-x86_64.tar.gz
- Манифест представляет собой JSON {"payload":"<base64>","signature":"<base64 Ed25519>"}; подпись покрывает исходные байты decoded payload. Максимум 64 KiB. Внутри:

    {"schema":1,"platform":"linux","arch":"amd64","channel":"alpha","version":"1.1.28-alpha10","url":"https://sintet-updates.zzoyn522.workers.dev/linux/alpha/Sintet-1.1.28-alpha10-linux-x86_64.tar.gz","sha256":"<64 lowercase hex>","size":123,"notes":["optional"]}

URL, версия, платформа, размер и SHA-256 подписаны. Версия имеет четыре числовых компонента без лидирующих нулей, alpha >= 1. Компоненты сравниваются как числа; например, alpha10 новее alpha10. Размер архива <= 350 MiB. Архив ровно с 8 обычными файлами в корне, включая PACKAGE_VERSION, SHA256SUMS, исполняемый файл, библиотеку, preview, документацию, иконку и менеджер. Распаковку/установку выполняет клиент только после проверки подписи, SHA-256 и размера. Откат выполняется локально к предыдущему релизу, не через Windows beta rollback. Объекты уже выпущенных версий не заменяются.

## Локальная подготовка (тестовый ключ)

Из корня launcher, используя изолированную тестовую папку:

    go run ./cmd/update-release-linux -key build/alpha10-fixture/fixture.pem -init-key -version 1.1.28-alpha10 -archive build/Sintet-1.1.28-alpha10-linux-x86_64.tar.gz -manifest build/alpha10-fixture/latest.json
    go run ./cmd/update-release-linux -key build/alpha10-fixture/fixture.pem -public-key
    go run ./cmd/update-release-linux -key build/alpha10-fixture/fixture.pem -verify build/alpha10-fixture/latest.json -archive build/Sintet-1.1.28-alpha10-linux-x86_64.tar.gz

Ключ содержит PEM SINTET ED25519 PRIVATE KEY совместимого формата. Инструмент не ищет существующие ключи, требует явный путь, не заменяет файл ключа или манифеста, никогда не загружает их в сеть. -init-key предназначен только для локального тестирования. Тестовый ключ **не** принимается production worker; в тесте handler получает только тестовый публичный ключ. Для последующих подготовок передать -previous-manifest с предыдущим совместимым подписанным head для защиты от ошибочного понижения/переиздания версии. -note можно повторять.

## Проверка кода перед отдельным развёртыванием

    go test ./cmd/update-release-linux
    node --test docs/linux-release-worker/*.test.mjs

linux-alpha.mjs – автономный новый маршрут. index.mjs – демонстрация его точной интеграции с локальной версией существующего worker из checkout public-updates-beta-rollback-worker (прошли его 5 прежних тестов совместимости и 3 новых). Это не полная серверная копия всего сайта. Актуальный production worker может отличаться от локального. Не заменять его устаревшим файлом. Проверить текущий исходник и в отдельной ветке добавить модуль linux-alpha.mjs рядом с его index.js, затем добавить ровно импорт и проверку перед существующими ветками маршрутизации:

    import { linuxAlpha } from './linux-alpha.mjs';

    // внутри async fetch(request, env), после new URL(request.url)
    if (url.pathname.startsWith('/linux/')) return linuxAlpha(request, env.RELEASES);

Запустить весь актуальный набор тестов worker. Проверка подписи в worker использует существующий публичный Ed25519 release key (зашитый в существующий launcher); секретные ключи серверу не передаются. Подпись, оригинальные байты, точные URL/архитектура/канал и наличие объекта правильного размера проверяются перед выдачей latest.json; клиент дополнительно проверяет полный SHA-256 скачанного архива. Нет автоматического fallback на Windows.

## Только после отдельного решения публиковать

1. В актуальном release checkout собрать и воспроизвести тесты Linux x86_64. Убедиться, что фактический PACKAGE_VERSION совпадает с версией команды подписывания. Подготовить подписанный манифест своим утверждённым release key, **не** тестовым ключом, без -init-key, без передачи ключа worker.
2. Прочитать текущий Linux latest.json и проверить его подпись. Использовать -previous-manifest для строгого возрастания, если head существует.
3. Проверить отсутствие целевого versioned R2 key. Загрузить архив под точным ключом launcher/linux/alpha/<name> с условием If-None-Match: * (immutable), не изменять уже выпущенную версию. Скачать/прочитать обратно и сравнить размер и полный SHA-256 с подписанным payload.
4. Развернуть **только** новый маршрут интегрированного актуального worker, после review и проверки Windows маршрутов; он должен отдавать проверенный archive path, но новый head ещё не существует.
5. Атомарно активировать новый launcher/linux/alpha/latest.json, используя условие If-Match предыдущего ETag или If-None-Match: * для первого релиза, только после проверки архива. Проверить публичный GET head, подпись, URL и SHA-256 архива; протестировать обновление/локальный откат на отдельном тестовом профиле. Если нужна отмена, отозвать новый Linux head и выпустить исправление с новым номером; не переписывать versioned binary и не откатывать Windows Stable/Beta/TEST.

Никакие публикации/изменения R2/Cloudflare/GitHub в ходе разработки Alpha10 автоматически не выполняются.
