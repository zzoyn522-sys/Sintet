# Privacy policy

How the Sintet project handles data when you use the website, Sintet ID, the launcher or the in-game overlay.

## Account and sign-in

Sintet ID stores your account ID, display name, username and linked email. Passwords are stored as hashes. We use session records and email codes for sign-in, recovery and account security. With Google sign-in, Sintet receives your Google account identifier, verified email and email verification status. Microsoft and Ely.by sign-in use their respective services. The launcher uses the data needed to connect your game profile.

## Saved profiles on your device

The Windows launcher keeps a local list of saved profiles and a backup of that list. For subsequent sign-ins it stores profile data and session tokens for Sintet ID, Microsoft/Minecraft or Ely.by in files protected with Windows DPAPI under the Windows user account. Ely.by sign-in credentials, including a verification code if provided, are sent to Ely.by's authentication service. Microsoft sign-in uses Microsoft and Xbox/Minecraft services. Removing a profile removes its local session file and saved-profile entry. For Sintet ID and Ely.by, the launcher also attempts to revoke the session with the respective service if connectivity permits; for Microsoft it removes local session data. Removing a profile is not the same as deleting the online account, previously uploaded content, local backups, cached images or usage statistics.

## Profile and visibility

Other players can see profile details such as your display name, avatar and badges where the feature uses them. Published skins, themes and projects can appear in public catalogs. Sintet ID can sync playtime and a list of installed content between your devices and account dashboard. The friends panel can show activity and, if you enable sharing, the track currently playing.

## Usage statistics

For saved Sintet ID accounts, the launcher counts launcher and Minecraft usage time locally using a randomly generated device identifier. When the sync service is available, these totals, the device identifier and the Sintet ID session token are sent to Supabase to combine statistics across devices. This sync may run automatically for saved accounts. Signing out or removing a saved profile is not a request to erase previously synced statistics. The website and account service may also record the most recent sign-in or connection time and, where available, the country associated with the request for account administration and security.

## Visibility and sharing controls

Social features can send a status, Minecraft mode and version, mod loader, build name, start time and a game server's public name or hostname when available. Use the visibility settings to limit the status and game details shown to friends or to disable music sharing (track title, artist and cover). Invisible mode does not stop account usage synchronization. Discord Rich Presence can be disabled in Settings; it may be enabled by default. Upload an avatar, publish content or enter a shared lobby only if you want other people to access the corresponding information. You can leave a lobby, change available visibility settings or turn off optional sharing features.

## Lobbies and shared builds

To connect players, Sintet processes lobby membership, invitations and connection data. In a direct P2P connection, participants’ devices can see the network addresses used for the connection. When TURN is used, the relay handles the traffic and Sintet counts data transferred over it against the relay allowance. Shared builds make the shared files and their metadata available to participants who have access.

## Lobby verification and connections

For Microsoft/Minecraft and Ely.by lobby verification, the launcher sends the game access token to the corresponding provider's session service. Sintet instead receives profile information such as the provider, username and verification challenge; local profiles use a device key. Sintet uses WebRTC data channels for peer connections. Connection setup can involve STUN services (including Google and Cloudflare in the Windows launcher) and TURN relay services; those services process the network information needed to establish or relay the connection. WebRTC protects data in transit between the peer endpoints, but other participants can receive shared data and network addresses. The relay may process connection metadata and transfer volumes.

## Voice chat

In launcher versions with lobby voice chat, the microphone starts only after voice chat and the separate microphone control are enabled. It is off by default. Short audio frames are encoded with Opus and transmitted over encrypted WebRTC peer connections to listeners with voice chat enabled; the lobby host's device can relay audio to other participants. In game, character coordinates and a hashed Minecraft dimension identifier can accompany audio for proximity playback. These are in-game coordinates, not device geolocation; distance limits are applied by the receiving client. The launcher processes audio in temporary memory buffers rather than making local recording files. Other participants could record what they receive. You can disable the microphone or voice chat, mute individual players and adjust playback.

## Avatar images

When you choose an avatar and upload it, Sintet receives the selected image. The service validates and checks the image, associates it with the profile and stores the image and its reference using Cloudflare storage and Supabase. Other players may see and cache the avatar where that profile is displayed. When an avatar is replaced, the service attempts to remove the previous stored image; copies in caches or backups may remain. Removing a saved launcher profile does not erase a server-side avatar. You can request removal through the privacy contact below.

## Cookies, downloads and diagnostics

The website uses cookies for sign-in, account switching and language preferences. Hosting and security services may process IP addresses and request data to respond to requests and limit abuse. We count installer download requests by day. Network diagnostics may record connection events, errors and the launcher version to help diagnose failures.

## Service providers

Sintet uses Vercel for website hosting, Supabase for account and application data, Cloudflare for network services and file storage, and Gmail for verification messages. When you choose an external sign-in service, catalog or Discord integration, that service handles the requests it receives under its own terms and privacy policy.

## Account removal and retention

Removing an online account is a separate request from removing a local profile. For a Sintet ID account, contact the team below to request deletion, including associated synced data and uploaded images. For an externally authenticated lobby profile, identify the relevant provider and profile in the request. Data needed to resolve security, abuse or deletion requests, and copies retained by hosting providers, backups or other participants, may remain after an active profile is removed. Do not send passwords or session tokens with a privacy request. Account sign-in and network services use authenticated requests; provider-managed data is subject to the provider's own privacy rules.

## Retention and your choices

Verification codes expire after 10 minutes and ordinary sign-in sessions after 30 days. We keep account data and published content for as long as needed to provide their features. You can edit some profile details in your account. Email the Sintet project to request a copy, correction or deletion of your data, or to ask about privacy. We may need to verify that you own the account before processing the request.

[sintedid@gmail.com](mailto:sintedid@gmail.com)

---

# Политика конфиденциальности

Как проект Sintet обрабатывает данные на сайте, в Sintet ID, лаунчере и игровом оверлее.

## Аккаунт и вход

Sintet ID хранит ID аккаунта, ник, юзернейм и привязанную почту. Пароли хранятся в виде хешей. Записи о сессиях и коды из писем нужны для входа, восстановления доступа и защиты аккаунта. При входе через Google Sintet получает идентификатор Google, адрес почты и признак её подтверждения. Вход через Microsoft и Ely.by использует сервисы этих провайдеров. Лаунчер использует данные, необходимые для подключения игрового профиля.

## Сохранённые профили на устройстве

Лаунчер Windows хранит на устройстве список сохранённых профилей и его резервную копию. Для повторного входа данные профиля и токены сессий Sintet ID, Microsoft/Minecraft или Ely.by хранятся в файлах, защищённых Windows DPAPI в рамках учётной записи Windows. Данные для входа в Ely.by, в том числе код подтверждения, если он нужен, передаются сервису авторизации Ely.by. Вход Microsoft использует сервисы Microsoft и Xbox/Minecraft. Удаление профиля удаляет локальный файл сессии и запись из списка профилей. Для Sintet ID и Ely.by лаунчер также пытается отозвать сессию у соответствующего сервиса при доступной сети; для Microsoft удаляются локальные данные сессии. Удаление профиля не означает удаление онлайн-аккаунта, загруженных ранее материалов, локальных резервных копий, кеша изображений или статистики.

## Профиль и видимость

Другие игроки могут видеть ник, аватар и значки там, где они используются. Опубликованные скины, оформления и проекты могут появляться в общих каталогах. Sintet ID может синхронизировать игровое время и список установленного контента между устройствами и кабинетом. В панели друзей может отображаться активность, а при включённом показе музыки – текущий трек.

## Статистика использования

Для сохранённых аккаунтов Sintet ID лаунчер локально считает время работы лаунчера и Minecraft, используя случайно созданный идентификатор устройства. При доступной синхронизации эти счётчики, идентификатор устройства и токен сессии Sintet ID передаются в Supabase, чтобы объединять статистику разных устройств. Синхронизация может происходить автоматически для сохранённых аккаунтов. Выход из аккаунта или удаление сохранённого профиля не является запросом на удаление ранее синхронизированной статистики. Сайт и сервис аккаунтов также могут записывать время последнего входа или подключения и, если доступны, данные о стране запроса для управления аккаунтом и безопасности.

## Управление видимостью и доступом

Социальные функции могут передавать статус, режим и версию Minecraft, загрузчик модов, название сборки, время запуска и публичное название или доменное имя игрового сервера, если оно доступно. В настройках видимости можно ограничить показ друзьям статуса и деталей игры или отключить показ музыки (название трека, исполнитель и обложка). Режим невидимки не останавливает синхронизацию статистики аккаунта. Discord Rich Presence можно отключить в настройках; он может быть включён по умолчанию. Загружайте аватар, публикуйте материалы или вступайте в общее лобби, только если хотите предоставить другим людям доступ к соответствующей информации. Вы можете выйти из лобби, менять доступные настройки видимости и отключать дополнительные функции обмена.

## Лобби и совместные сборки

Для подключения игроков Sintet обрабатывает состав лобби, приглашения и данные соединения. При прямом P2P-подключении устройства участников могут видеть сетевые адреса соединения. При использовании TURN трафик проходит через ретранслятор, а Sintet учитывает переданные через него данные в лимите. Файлы и метаданные совместной сборки доступны участникам, которым выдан доступ.

## Проверка профиля и соединения

Для проверки игрового профиля Microsoft/Minecraft и Ely.by в лобби лаунчер отправляет игровой токен сервису сессий соответствующего провайдера. Sintet получает сведения о профиле, например провайдера, ник и данные проверки; локальные профили используют ключ устройства. Sintet использует каналы данных WebRTC для соединений между игроками. При установлении соединения могут использоваться STUN (в лаунчере Windows в том числе Google и Cloudflare) и TURN-ретрансляторы; эти сервисы обрабатывают сетевые данные, необходимые для соединения или ретрансляции. WebRTC защищает данные при передаче между конечными устройствами, но другие участники могут получать общие данные и сетевые адреса. Ретранслятор может обрабатывать метаданные соединения и объёмы передаваемых данных.

## Голосовой чат

В версиях лаунчера с голосовым чатом лобби микрофон начинает работать только после включения голосового чата и отдельного переключателя микрофона. По умолчанию он выключен. Короткие аудиофрагменты кодируются Opus и передаются по защищённым соединениям WebRTC участникам с включённым голосовым чатом; устройство ведущего лобби может пересылать звук другим участникам. В игре вместе со звуком могут передаваться координаты персонажа и хешированный идентификатор измерения Minecraft для расчёта дальности воспроизведения. Это игровые координаты, а не геолокация устройства; дальность ограничивается на стороне получателя. Лаунчер обрабатывает звук во временных буферах памяти, не создавая локальных файлов записи. Другие участники могут записать получаемый звук. Можно отключить микрофон или голосовой чат, заглушить отдельных игроков и изменить настройки воспроизведения.

## Изображения аватаров

Когда вы выбираете аватар и загружаете его, Sintet получает выбранное изображение. Сервис проверяет изображение, связывает его с профилем и хранит изображение и ссылку на него с использованием хранилищ Cloudflare и Supabase. Другие игроки могут видеть и кешировать аватар там, где отображается профиль. При замене аватара сервис пытается удалить прежнее изображение из хранилища; копии в кешах или резервных копиях могут оставаться. Удаление сохранённого профиля из лаунчера не удаляет аватар с сервера. Запросить его удаление можно по указанному ниже адресу.

## Cookie, загрузки и диагностика

Сайт использует cookie для входа, переключения аккаунтов и выбора языка. Хостинг и сервисы защиты могут обрабатывать IP-адреса и данные запросов, чтобы отвечать на запросы и пресекать злоупотребления. Мы считаем запросы на скачивание установщика по дням. Сетевая диагностика может фиксировать события подключения, ошибки и версию лаунчера, чтобы разобраться в сбоях.

## Сервисы, которые мы используем

Sintet использует Vercel для размещения сайта, Supabase для хранения данных аккаунтов и приложения, Cloudflare для сетевых сервисов и файлов, а Gmail – для писем с кодами. Когда вы пользуетесь внешним входом, каталогом или интеграцией Discord, соответствующий сервис обрабатывает полученные запросы по своим правилам.

## Удаление аккаунта и сроки хранения

Удаление онлайн-аккаунта и удаление локального профиля – разные действия. Для удаления аккаунта Sintet ID, связанной синхронизированной статистики и загруженных изображений обратитесь к команде по адресу ниже. Если вы используете внешний игровой профиль в лобби, укажите провайдера и профиль в запросе. Данные, необходимые для разбора вопросов безопасности, злоупотреблений и запросов на удаление, а также копии у хостинг-провайдеров, в резервных копиях или у других участников могут оставаться после удаления активного профиля. Не отправляйте пароли или токены сессий в запросе на обработку данных. Для входа и сетевых сервисов используются аутентифицированные запросы; данные на стороне внешних провайдеров регулируются их собственными правилами.

## Хранение данных и ваши права

Коды подтверждения действуют 10 минут, обычные сессии входа – 30 дней. Данные аккаунта и опубликованные материалы хранятся, пока они нужны для работы соответствующих функций. Часть данных можно изменить в кабинете. Чтобы запросить копию, исправление или удаление данных либо задать вопрос о конфиденциальности, напишите команде Sintet. Перед выполнением запроса мы можем попросить подтвердить владение аккаунтом.

[sintedid@gmail.com](mailto:sintedid@gmail.com)

---

# Політика конфіденційності

Як проєкт Sintet обробляє дані на сайті, у Sintet ID, лаунчері та ігровому оверлеї.

## Обліковий запис і вхід

Sintet ID зберігає ID облікового запису, нік, ім’я користувача та прив’язану пошту. Паролі зберігаються як хеші. Записи про сеанси й коди з листів потрібні для входу, відновлення доступу та захисту облікового запису. Під час входу через Google Sintet отримує ідентифікатор Google, адресу пошти й ознаку її підтвердження. Для входу через Microsoft та Ely.by використовуються сервіси цих провайдерів.

## Збережені профілі на пристрої

Лаунчер Windows зберігає на пристрої список збережених профілів та його резервну копію. Для повторного входу дані профілю й токени сеансів Sintet ID, Microsoft/Minecraft або Ely.by зберігаються у файлах, захищених Windows DPAPI в межах облікового запису Windows. Дані для входу в Ely.by, зокрема код підтвердження за потреби, надсилаються сервісу авторизації Ely.by. Вхід Microsoft використовує сервіси Microsoft та Xbox/Minecraft. Видалення профілю видаляє локальний файл сеансу й запис зі списку профілів. Для Sintet ID та Ely.by лаунчер також намагається відкликати сеанс у відповідного сервісу за наявності зв’язку; для Microsoft видаляються локальні дані сеансу. Видалення профілю не означає видалення онлайн-акаунту, раніше завантажених матеріалів, локальних резервних копій, кешу зображень чи статистики.

## Профіль і видимість

Інші гравці можуть бачити нік, аватар і значки там, де вони використовуються. Опубліковані скіни, оформлення й проєкти можуть з’являтися в загальних каталогах. Sintet ID може синхронізувати ігровий час і список установленого вмісту між пристроями й кабінетом. Панель друзів може показувати активність, а за ввімкненого поширення музики – поточний трек.

## Статистика використання

Для збережених облікових записів Sintet ID лаунчер локально підраховує час роботи лаунчера й Minecraft за допомогою випадково створеного ідентифікатора пристрою. За доступної синхронізації ці лічильники, ідентифікатор пристрою й токен сеансу Sintet ID передаються в Supabase для об’єднання статистики різних пристроїв. Синхронізація може відбуватися автоматично для збережених облікових записів. Вихід або видалення збереженого профілю не є запитом на видалення раніше синхронізованої статистики. Сайт і сервіс облікових записів також можуть записувати час останнього входу чи підключення та, якщо доступні, дані про країну запиту для керування обліковим записом і безпеки.

## Керування видимістю та доступом

Соціальні функції можуть передавати статус, режим і версію Minecraft, завантажувач модів, назву збірки, час запуску й публічну назву чи доменне ім’я ігрового сервера, якщо воно доступне. У налаштуваннях видимості можна обмежити показ друзям статусу й деталей гри або вимкнути показ музики (назва композиції, виконавець і обкладинка). Режим невидимості не зупиняє синхронізацію статистики облікового запису. Discord Rich Presence можна вимкнути в налаштуваннях; його може бути ввімкнено типово. Завантажуйте аватар, публікуйте матеріали чи входьте до спільного лобі лише якщо хочете надати іншим людям доступ до відповідної інформації. Ви можете вийти з лобі, змінювати доступні налаштування видимості та вимикати додаткові функції обміну.

## Лобі та спільні збірки

Для підключення Sintet обробляє учасників лобі, запрошення й дані з’єднання. За прямого P2P-підключення пристрої учасників можуть бачити мережеві адреси з’єднання. За використання TURN трафік проходить через ретранслятор, а Sintet враховує передані через нього дані в ліміті. Файли та метадані спільної збірки доступні учасникам, які мають доступ.

## Перевірка профілю та з’єднання

Для перевірки ігрового профілю Microsoft/Minecraft та Ely.by у лобі лаунчер надсилає ігровий токен сервісу сеансів відповідного провайдера. Sintet отримує відомості про профіль, зокрема провайдера, нік і дані перевірки; локальні профілі використовують ключ пристрою. Sintet використовує канали даних WebRTC для з’єднань між гравцями. Під час встановлення з’єднання можуть використовуватися STUN (у лаунчері Windows зокрема Google та Cloudflare) і ретранслятори TURN; ці сервіси обробляють мережеві дані, необхідні для з’єднання чи ретрансляції. WebRTC захищає дані під час передавання між кінцевими пристроями, але інші учасники можуть отримувати спільні дані й мережеві адреси. Ретранслятор може обробляти метадані з’єднання та обсяги переданих даних.

## Голосовий чат

У версіях лаунчера з голосовим чатом лобі мікрофон починає працювати лише після ввімкнення голосового чату й окремого перемикача мікрофона. Типово він вимкнений. Короткі фрагменти звуку кодуються Opus і передаються захищеними з’єднаннями WebRTC учасникам з увімкненим голосовим чатом; пристрій ведучого лобі може пересилати звук іншим учасникам. У грі разом зі звуком можуть передаватися координати персонажа й хешований ідентифікатор виміру Minecraft для відтворення залежно від відстані. Це ігрові координати, а не геолокація пристрою; відстань обмежується на боці отримувача. Лаунчер обробляє звук у тимчасових буферах пам’яті, не створюючи локальних файлів запису. Інші учасники можуть записати отриманий звук. Можна вимкнути мікрофон або голосовий чат, заглушити окремих гравців і змінити параметри відтворення.

## Зображення аватарів

Коли ви обираєте аватар і завантажуєте його, Sintet отримує вибране зображення. Сервіс перевіряє зображення, пов’язує його з профілем і зберігає зображення та посилання на нього з використанням сховищ Cloudflare і Supabase. Інші гравці можуть бачити й кешувати аватар там, де показано профіль. Під час заміни аватара сервіс намагається видалити попереднє зображення зі сховища; копії в кешах або резервних копіях можуть залишатися. Видалення збереженого профілю з лаунчера не видаляє аватар із сервера. Запитати його видалення можна за адресою нижче.

## Cookie, завантаження й діагностика

Сайт використовує cookie для входу, перемикання облікових записів і вибору мови. Хостинг і сервіси захисту можуть обробляти IP-адреси й дані запитів, щоб відповідати на них і запобігати зловживанням. Ми підраховуємо запити на завантаження інсталятора за днями. Мережева діагностика може фіксувати події підключення, помилки та версію лаунчера для пошуку причин збоїв.

## Сервіси, які ми використовуємо

Sintet використовує Vercel для розміщення сайту, Supabase для даних облікових записів та застосунку, Cloudflare для мережевих сервісів і файлів, а Gmail – для листів з кодами. Коли ви користуєтеся зовнішнім входом, каталогом або інтеграцією Discord, відповідний сервіс обробляє отримані запити за власними правилами.

## Видалення облікового запису та строки зберігання

Видалення онлайн-акаунту й видалення локального профілю – різні дії. Для видалення облікового запису Sintet ID, пов’язаної синхронізованої статистики й завантажених зображень зверніться до команди за адресою нижче. Для зовнішнього ігрового профілю в лобі вкажіть провайдера та профіль у запиті. Дані, необхідні для розгляду питань безпеки, зловживань і запитів на видалення, а також копії у хостинг-провайдерів, резервних копіях або в інших учасників можуть залишатися після видалення активного профілю. Не надсилайте паролі чи токени сеансів із запитом щодо даних. Для входу й мережевих сервісів використовуються автентифіковані запити; дані зовнішніх провайдерів регулюються їхніми правилами.

## Зберігання даних і ваші права

Коди підтвердження діють 10 хвилин, звичайні сеанси входу – 30 днів. Дані облікового запису й опубліковані матеріали зберігаються, поки потрібні для роботи відповідних функцій. Частину даних можна змінити в кабінеті. Щоб запросити копію, виправлення чи видалення даних або поставити запитання, напишіть команді Sintet. Ми можемо попросити підтвердити, що обліковий запис належить вам.

[sintedid@gmail.com](mailto:sintedid@gmail.com)

---

# Política de privacidade

Como o projeto Sintet trata os dados no site, no Sintet ID, no launcher e na sobreposição no jogo.

## Conta e início de sessão

O Sintet ID guarda o ID da conta, o nome visível, o nome de utilizador e o e-mail associado. As palavras-passe são guardadas como hashes. As sessões e os códigos de e-mail servem para iniciar sessão, recuperar o acesso e proteger a conta. A autenticação Google fornece o identificador da conta, o e-mail e o estado da sua verificação. O início de sessão com Microsoft ou Ely.by utiliza os serviços desses fornecedores.

## Perfis guardados no dispositivo

O launcher Windows guarda no dispositivo uma lista de perfis e uma cópia de segurança dessa lista. Para futuros inícios de sessão, os dados dos perfis e os tokens de sessão do Sintet ID, Microsoft/Minecraft ou Ely.by são guardados em ficheiros protegidos por Windows DPAPI na conta de utilizador Windows. As credenciais de Ely.by, incluindo o código de verificação quando necessário, são enviadas ao serviço de autenticação da Ely.by. A autenticação Microsoft utiliza os serviços Microsoft e Xbox/Minecraft. Remover um perfil elimina o ficheiro local da sessão e a entrada na lista de perfis. Para Sintet ID e Ely.by, o launcher também tenta revogar a sessão junto do respetivo serviço se houver ligação; para Microsoft, elimina os dados locais da sessão. Remover um perfil não elimina a conta online, conteúdo anteriormente enviado, cópias de segurança locais, imagens em cache nem estatísticas de utilização.

## Perfil e visibilidade

Outros jogadores podem ver o nome, o avatar e os distintivos onde essas funções os utilizam. Skins, temas e projetos publicados podem aparecer em catálogos públicos. O Sintet ID pode sincronizar o tempo de jogo e a lista de conteúdo instalado entre dispositivos e o painel da conta. O painel de amigos pode mostrar atividade e, se ativar a partilha de música, a faixa atual.

## Estatísticas de utilização

Para as contas Sintet ID guardadas, o launcher conta localmente o tempo de utilização do launcher e do Minecraft com um identificador de dispositivo gerado aleatoriamente. Quando a sincronização está disponível, os totais, o identificador e o token de sessão Sintet ID são enviados à Supabase para combinar estatísticas de vários dispositivos. A sincronização pode ocorrer automaticamente para contas guardadas. Terminar sessão ou remover um perfil não é um pedido de eliminação das estatísticas já sincronizadas. O site e o serviço de contas também podem registar a hora do último início de sessão ou ligação e, quando disponível, o país do pedido para gestão e segurança da conta.

## Controlos de visibilidade e partilha

As funções sociais podem enviar o estado, o modo e a versão do Minecraft, o carregador de mods, o nome da compilação, a hora de início e o nome público ou domínio do servidor de jogo quando disponível. Nas definições de visibilidade pode limitar o estado e os detalhes do jogo apresentados aos amigos, ou desligar a partilha de música (título, artista e capa). O modo invisível não interrompe a sincronização das estatísticas da conta. Pode desativar o Discord Rich Presence nas definições; este pode estar ativo por predefinição. Envie um avatar, publique conteúdo ou entre numa sala partilhada apenas se pretender disponibilizar os dados correspondentes a outras pessoas. Pode sair da sala, alterar as definições de visibilidade disponíveis ou desativar as funções opcionais de partilha.

## Salas e compilações partilhadas

O Sintet trata os participantes, os convites e os dados de ligação para ligar os jogadores. Numa ligação P2P direta, os dispositivos podem ver os endereços usados na ligação. Com TURN, o tráfego passa pelo retransmissor e os dados transferidos contam para o limite. Os ficheiros e metadados das compilações partilhadas ficam disponíveis aos participantes com acesso.

## Verificação de perfil e ligações

Para verificar perfis Microsoft/Minecraft e Ely.by numa sala, o launcher envia o token de acesso do jogo ao serviço de sessões do respetivo fornecedor. O Sintet recebe dados do perfil como o fornecedor, o nome de utilizador e o desafio de verificação; perfis locais utilizam uma chave do dispositivo. O Sintet usa canais de dados WebRTC para ligar os jogadores. O estabelecimento da ligação pode envolver STUN (incluindo Google e Cloudflare no launcher Windows) e retransmissores TURN, que tratam os dados de rede necessários para ligar ou retransmitir. O WebRTC protege os dados em trânsito entre dispositivos, mas outros participantes podem receber dados partilhados e endereços de rede. O retransmissor pode tratar metadados e volumes de transferência.

## Conversa por voz

Nas versões do launcher com conversa por voz na sala, o microfone só funciona depois de ativar a conversa por voz e o controlo separado do microfone. Está desligado por predefinição. Pequenos segmentos de áudio são codificados em Opus e enviados através de ligações WebRTC cifradas aos participantes com voz ativada; o dispositivo do anfitrião da sala pode retransmitir áudio a outros participantes. No jogo, as coordenadas da personagem e um identificador de dimensão Minecraft em hash podem acompanhar o áudio para calcular a proximidade na reprodução. São coordenadas do jogo, não geolocalização do dispositivo; a distância é limitada pelo cliente recetor. O launcher trata áudio em buffers temporários de memória, sem criar ficheiros de gravação locais. Outros participantes podem gravar o áudio recebido. Pode desativar o microfone ou a conversa por voz, silenciar jogadores e ajustar a reprodução.

## Imagens de avatar

Quando escolhe e envia um avatar, o Sintet recebe a imagem selecionada. O serviço valida e verifica a imagem, associa-a ao perfil e guarda a imagem e a sua referência com armazenamento Cloudflare e Supabase. Outros jogadores podem ver e guardar a imagem em cache onde o perfil é mostrado. Ao substituir o avatar, o serviço tenta remover a imagem anterior do armazenamento; podem permanecer cópias em caches ou cópias de segurança. Remover um perfil do launcher não elimina o avatar no servidor. Pode pedir a remoção através do contacto de privacidade abaixo.

## Cookies, transferências e diagnóstico

O site usa cookies para iniciar sessão, alternar entre contas e escolher o idioma. Os serviços de alojamento e segurança podem tratar endereços IP e dados dos pedidos para responder e limitar abusos. Contamos as transferências pedidas por dia. O diagnóstico de rede pode registar eventos de ligação, erros e a versão do launcher para identificar falhas.

## Serviços que utilizamos

O Sintet utiliza a Vercel para alojar o site, a Supabase para os dados das contas e da aplicação, a Cloudflare para a rede e o armazenamento de ficheiros e o Gmail para os códigos de confirmação. Os serviços externos de autenticação, catálogo ou integração com o Discord tratam os pedidos que recebem segundo as suas próprias políticas.

## Eliminação da conta e conservação

Eliminar uma conta online é um pedido distinto de remover um perfil local. Para eliminar uma conta Sintet ID, incluindo estatísticas sincronizadas e imagens enviadas, contacte a equipa abaixo. Para um perfil de sala autenticado por um fornecedor externo, indique o fornecedor e o perfil. Os dados necessários para tratar questões de segurança, abuso ou pedidos de eliminação, bem como cópias conservadas por alojamentos, em cópias de segurança ou por outros participantes, podem permanecer depois de removido o perfil ativo. Não envie palavras-passe nem tokens de sessão num pedido de privacidade. O início de sessão e os serviços de rede usam pedidos autenticados; os dados dos fornecedores externos estão sujeitos às respetivas políticas.

## Conservação e os seus direitos

Os códigos expiram após 10 minutos e as sessões normais após 30 dias. Conservamos os dados da conta e o conteúdo publicado enquanto forem necessários às respetivas funções. Pode editar alguns dados no painel da conta. Contacte o Sintet para pedir uma cópia, retificação ou eliminação dos dados, ou esclarecer dúvidas. Podemos precisar de verificar se a conta lhe pertence.

[sintedid@gmail.com](mailto:sintedid@gmail.com)

---

# Política de privacidad

Cómo trata el proyecto Sintet los datos en el sitio, en Sintet ID, en el lanzador y en la interfaz superpuesta del juego.

## Cuenta e inicio de sesión

Sintet ID guarda el ID de la cuenta, el nombre visible, el nombre de usuario y el correo vinculado. Las contraseñas se guardan como hashes. Las sesiones y los códigos de correo sirven para iniciar sesión, recuperar el acceso y proteger la cuenta. El inicio con Google proporciona el identificador de cuenta, el correo y su estado de verificación. Microsoft y Ely.by usan los servicios de sus respectivos proveedores.

## Perfiles guardados en el dispositivo

El lanzador de Windows guarda en el dispositivo una lista de perfiles y una copia de seguridad de la lista. Para futuros inicios de sesión guarda datos de perfil y tokens de sesión de Sintet ID, Microsoft/Minecraft o Ely.by en archivos protegidos por Windows DPAPI en la cuenta de usuario de Windows. Las credenciales de Ely.by, incluido el código de verificación si se requiere, se envían al servicio de autenticación de Ely.by. El inicio de sesión de Microsoft utiliza los servicios de Microsoft y Xbox/Minecraft. Eliminar un perfil borra el archivo local de sesión y la entrada de la lista de perfiles. Para Sintet ID y Ely.by, el lanzador también intenta revocar la sesión con el servicio correspondiente si hay conexión; para Microsoft elimina los datos locales de sesión. Eliminar un perfil no equivale a eliminar la cuenta en línea, contenido subido antes, copias de seguridad locales, imágenes en caché ni estadísticas de uso.

## Perfil y visibilidad

Otros jugadores pueden ver tu nombre, avatar e insignias donde se usen. Las skins, los temas y los proyectos publicados pueden aparecer en catálogos públicos. Sintet ID puede sincronizar el tiempo de juego y la lista de contenido instalado entre tus dispositivos y tu cuenta. El panel de amigos puede mostrar la actividad y, si activas la opción, la canción actual.

## Estadísticas de uso

Para las cuentas Sintet ID guardadas, el lanzador cuenta localmente el tiempo de uso del lanzador y de Minecraft mediante un identificador de dispositivo generado al azar. Cuando hay sincronización, los totales, el identificador y el token de sesión Sintet ID se envían a Supabase para reunir estadísticas de distintos dispositivos. La sincronización puede realizarse automáticamente para las cuentas guardadas. Cerrar sesión o eliminar un perfil no es una solicitud de eliminación de las estadísticas ya sincronizadas. El sitio y el servicio de cuentas también pueden registrar la hora del último inicio de sesión o conexión y, cuando esté disponible, el país de la solicitud para administrar y proteger la cuenta.

## Controles de visibilidad y uso compartido

Las funciones sociales pueden enviar el estado, el modo y la versión de Minecraft, el cargador de mods, el nombre del paquete, la hora de inicio y el nombre público o dominio del servidor de juego cuando esté disponible. Usa los ajustes de visibilidad para limitar el estado y los detalles del juego que ven tus amigos, o desactivar la música compartida (título, artista y portada). El modo invisible no detiene la sincronización de las estadísticas de la cuenta. Discord Rich Presence se puede desactivar en los ajustes; puede estar activado por defecto. Sube un avatar, publica contenido o entra en una sala compartida solo si quieres que otras personas accedan a la información correspondiente. Puedes salir de la sala, cambiar los ajustes de visibilidad disponibles o desactivar funciones opcionales de uso compartido.

## Salas y paquetes compartidos

Sintet procesa los miembros, las invitaciones y los datos de conexión de las salas. En una conexión P2P directa, los dispositivos pueden ver las direcciones de red utilizadas. Con TURN, el tráfico pasa por el retransmisor y los datos transferidos se descuentan de su límite. Los archivos y metadatos de los paquetes compartidos están disponibles para los participantes con acceso.

## Verificación de perfil y conexiones

Para verificar un perfil Microsoft/Minecraft o Ely.by en una sala, el lanzador envía el token de acceso al juego al servicio de sesiones del proveedor correspondiente. Sintet recibe datos del perfil como el proveedor, el nombre de usuario y el desafío de verificación; los perfiles locales utilizan una clave del dispositivo. Sintet usa canales de datos WebRTC para conectar a los jugadores. La conexión puede utilizar STUN (incluidos Google y Cloudflare en el lanzador de Windows) y retransmisores TURN, que tratan la información de red necesaria para conectar o retransmitir. WebRTC protege los datos en tránsito entre los dispositivos, pero otros participantes pueden recibir datos compartidos y direcciones de red. El retransmisor puede tratar metadatos de conexión y volúmenes de transferencia.

## Chat de voz

En las versiones del lanzador con chat de voz en salas, el micrófono solo funciona al habilitar el chat de voz y el control independiente del micrófono. Está desactivado por defecto. Los fragmentos de audio se codifican con Opus y se transmiten por conexiones WebRTC cifradas a los participantes con voz habilitada; el dispositivo del anfitrión de la sala puede retransmitir el audio a otros participantes. En el juego, las coordenadas del personaje y un identificador de dimensión de Minecraft en forma de hash pueden acompañar el audio para calcular la proximidad durante la reproducción. Son coordenadas del juego, no geolocalización del dispositivo; la distancia se limita en el cliente receptor. El lanzador trata el audio en búferes temporales de memoria sin crear archivos locales de grabación. Otros participantes pueden grabar el audio recibido. Puedes desactivar el micrófono o el chat de voz, silenciar jugadores y ajustar la reproducción.

## Imágenes de avatar

Cuando eliges y subes un avatar, Sintet recibe la imagen seleccionada. El servicio valida y comprueba la imagen, la vincula al perfil y guarda la imagen y su referencia utilizando el almacenamiento de Cloudflare y Supabase. Otros jugadores pueden ver y guardar el avatar en caché donde se muestra el perfil. Al cambiar un avatar, el servicio intenta eliminar la imagen anterior del almacenamiento; pueden quedar copias en cachés o copias de seguridad. Eliminar un perfil del lanzador no elimina el avatar del servidor. Puedes solicitar su eliminación mediante el contacto de privacidad indicado abajo.

## Cookies, descargas y diagnóstico

El sitio usa cookies para iniciar sesión, cambiar de cuenta y elegir el idioma. Los servicios de alojamiento y seguridad pueden tratar direcciones IP y datos de solicitudes para responder y limitar abusos. Contamos las solicitudes de descarga del instalador por día. El diagnóstico de red puede registrar eventos de conexión, errores y la versión del lanzador para investigar fallos.

## Servicios que utilizamos

Sintet usa Vercel para alojar el sitio, Supabase para los datos de la aplicación y las cuentas, Cloudflare para la red y el almacenamiento de archivos y Gmail para los códigos de verificación. Los servicios externos de inicio de sesión, los catálogos y la integración con Discord tratan las solicitudes que reciben según sus propias políticas.

## Eliminación de la cuenta y conservación

Eliminar una cuenta en línea es una solicitud distinta de eliminar un perfil local. Para eliminar una cuenta Sintet ID, incluidas las estadísticas sincronizadas y las imágenes subidas, contacta con el equipo mediante la dirección de abajo. Para un perfil de sala autenticado por un proveedor externo, indica el proveedor y el perfil. Los datos necesarios para resolver cuestiones de seguridad, abuso o solicitudes de eliminación, así como las copias en proveedores de alojamiento, copias de seguridad o en otros participantes, pueden permanecer tras eliminar el perfil activo. No envíes contraseñas ni tokens de sesión en una solicitud de privacidad. El inicio de sesión y los servicios de red usan solicitudes autenticadas; los datos de proveedores externos están sujetos a sus propias políticas.

## Conservación y tus derechos

Los códigos caducan en 10 minutos y las sesiones normales en 30 días. Conservamos los datos de la cuenta y el contenido publicado mientras sean necesarios para sus funciones. Puedes editar parte de tus datos en tu cuenta. Escribe a Sintet para pedir una copia, corrección o eliminación de tus datos, o plantear dudas. Podemos pedirte que acredites que la cuenta es tuya.

[sintedid@gmail.com](mailto:sintedid@gmail.com)
