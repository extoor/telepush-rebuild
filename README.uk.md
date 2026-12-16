[English](README.md) | **Українська** | [Русский](README.ru.md)

# telepush-rebuild

[![image](https://github.com/extoor/telepush-rebuild/actions/workflows/image.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/image.yml)
[![image scan](https://github.com/extoor/telepush-rebuild/actions/workflows/scan.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/scan.yml)
[![checks](https://github.com/extoor/telepush-rebuild/actions/workflows/checks.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/checks.yml)
[![upstream](https://github.com/extoor/telepush-rebuild/actions/workflows/upstream.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/upstream.yml)
[![license](https://img.shields.io/github/license/extoor/telepush-rebuild)](LICENSE)

[Telepush](https://github.com/muety/telepush) (бот Telegram, що пересилає вебхуки й повідомлення в чати), зібраний з
релізу upstream без відомих вразливостей HIGH / CRITICAL, без shell, від непривілейованого користувача й без секретів
у командному рядку та в лозі.

Образ: `ghcr.io/extoor/telepush-rebuild`, linux/amd64 і linux/arm64.

## Навіщо

Образ upstream 4.2.2 має 53 знахідки HIGH / CRITICAL (trivy): старий Alpine і бінарник, зібраний Go 1.26.0. Його
скрипт entrypoint ще й передає токен бота й секрет URL прапорцями командного рядка (їх видно в `ps` на хості), а
telepush пише в лог секрет URL, видані push-токени й, при мережевих помилках, URL API з токеном бота.

## Чим відрізняється від upstream

| | upstream | цей образ |
|---|---|---|
| Збирання | `golang:alpine`, `alpine` (не закріплені) | поточний Go і `distroless/static-debian13:nonroot`, обидва закріплені за digest (Dependabot) |
| Користувач | root | 65532:65532, коренева ФС лише для читання працює |
| Shell, менеджер пакетів | є | немає |
| Налаштування | скрипт entrypoint перетворює `APP_*` на прапорці | ті самі `APP_*` читаються всередині процесу (`rebuild/env.go`), в argv нічого секретного |
| Лог | секрет URL, push-токени, токен в URL помилок | токен бота й секрет URL замінено на `***`, push-токени не пишуться |
| Перевірка здоров'я | немає | `HEALTHCHECK` з `telepush -healthcheck` (GET `/`) |
| Дані | `VOLUME /srv/data` | `/srv/data` належить 65532, без `VOLUME` |

Змінні ті самі, що в [entrypoint](upstream/entrypoint.sh) upstream: `APP_TOKEN`, `APP_MODE` (типово `webhook`),
`APP_METRICS`, `APP_URL_SECRET`, `APP_RATE_LIMIT`, `APP_CMD_RATE_LIMIT`, `APP_BLACKLIST`, `APP_WHITELIST`,
`APP_USE_HTTPS`, `APP_CERT_PATH`, `APP_KEY_PATH`, а ще `APP_PORT` (типово 8080). Прапорці в команді контейнера теж
працюють і мають перевагу над змінними; `-token` так не передавайте (він знову опиниться в argv).

## Теги

- `<version>-sec` (наприклад `4.2.2-sec`), `<version>-sec-r<n>` для перезбирання тієї самої версії upstream зі
  змінами тут (див. [CHANGELOG.md](CHANGELOG.md)); закріплюйте разом із digest;
- `latest` і `sha-<commit>` з `main`; `weekly-<date>` з щотижневого перезбирання (поточні базові образи).

## Використання (docker compose)

```yaml
services:
  telepush:
    image: ghcr.io/extoor/telepush-rebuild:4.2.2-sec@sha256:<digest>
    environment:
      APP_TOKEN: ${TELEPUSH_TOKEN}          # з .env, ігнорованого git
      APP_URL_SECRET: ${TELEPUSH_URL_SECRET}
    volumes:
      - ./data:/srv/data                     # власник 65532:65532
    read_only: true
    cap_drop: [ALL]
    security_opt: [no-new-privileges:true]
    mem_limit: 64m
    pids_limit: 64
```

Дані, записані образом upstream, належать root: один раз віддайте їх 65532 (`chown -R 65532:65532 ./data`).

## Як збирається й перевіряється

- `upstream.env` закріплює реліз і його коміт; `fetch-upstream.sh` клонує його в `./src`, перевіряє коміт і
  зупиняється, якщо змінилися Dockerfile чи entrypoint upstream (копії в `upstream/`).
- `test.yml` (кожен pull request і push): збирання, trivy (будь-яка HIGH / CRITICAL — помилка), не root і без shell,
  запуск лише для читання з одноразовим токеном: `/` відповідає, healthy, токена й секрету URL немає ні в командному
  рядку, ні в лозі.
- `image.yml`: на `main` публікує образ з атестацією походження й SBOM, створює git-тег нового релізу; щотижневе
  перезбирання; pull requests Dependabot зливаються, коли зелені (мажорні оновлення лишаються людині).
- `scan.yml`: щоденне сканування trivy образу `latest` (вкладка Security, червоний бейдж при новій CVE);
  `upstream.yml`: щоденна перевірка нового релізу telepush (червоний бейдж, далі оновлення вручну).

Новий реліз upstream: прочитати його нотатки, у `upstream.env` вказати `TELEPUSH_VERSION`, `TELEPUSH_COMMIT` і
`REVISION=1`, запустити `./fetch-upstream.sh`, додати запис у CHANGELOG, push.

## Ліцензія

MIT, як у upstream ([LICENSE](LICENSE)).
