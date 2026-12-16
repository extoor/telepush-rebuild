[English](README.md) | [Українська](README.uk.md) | **Русский**

# telepush-rebuild

[![image](https://github.com/extoor/telepush-rebuild/actions/workflows/image.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/image.yml)
[![image scan](https://github.com/extoor/telepush-rebuild/actions/workflows/scan.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/scan.yml)
[![checks](https://github.com/extoor/telepush-rebuild/actions/workflows/checks.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/checks.yml)
[![upstream](https://github.com/extoor/telepush-rebuild/actions/workflows/upstream.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/upstream.yml)
[![license](https://img.shields.io/github/license/extoor/telepush-rebuild)](LICENSE)

[Telepush](https://github.com/muety/telepush) (бот Telegram, пересылающий вебхуки и сообщения в чаты), собранный из
релиза upstream без известных уязвимостей HIGH / CRITICAL, без shell, от непривилегированного пользователя и без
секретов в командной строке и в логе.

Образ: `ghcr.io/extoor/telepush-rebuild`, linux/amd64 и linux/arm64.

## Зачем

У образа upstream 4.2.2 53 находки HIGH / CRITICAL (trivy): старый Alpine и бинарник, собранный Go 1.26.0. Его скрипт
entrypoint к тому же передаёт токен бота и секрет URL флагами командной строки (их видно в `ps` на хосте), а telepush
пишет в лог секрет URL, выданные push-токены и, при сетевых ошибках, URL API с токеном бота.

## Чем отличается от upstream

| | upstream | этот образ |
|---|---|---|
| Сборка | `golang:alpine`, `alpine` (не закреплены) | текущий Go и `distroless/static-debian13:nonroot`, оба закреплены по digest (Dependabot) |
| Пользователь | root | 65532:65532, корневая ФС только для чтения работает |
| Shell, менеджер пакетов | есть | нет |
| Настройки | скрипт entrypoint превращает `APP_*` во флаги | те же `APP_*` читаются внутри процесса (`rebuild/env.go`), в argv ничего секретного |
| Лог | секрет URL, push-токены, токен в URL ошибок | токен бота и секрет URL заменены на `***`, push-токены не пишутся |
| Проверка здоровья | нет | `HEALTHCHECK` с `telepush -healthcheck` (GET `/`) |
| Данные | `VOLUME /srv/data` | `/srv/data` принадлежит 65532, без `VOLUME` |

Переменные те же, что в [entrypoint](upstream/entrypoint.sh) upstream: `APP_TOKEN`, `APP_MODE` (по умолчанию
`webhook`), `APP_METRICS`, `APP_URL_SECRET`, `APP_RATE_LIMIT`, `APP_CMD_RATE_LIMIT`, `APP_BLACKLIST`,
`APP_WHITELIST`, `APP_USE_HTTPS`, `APP_CERT_PATH`, `APP_KEY_PATH`, плюс `APP_PORT` (по умолчанию 8080). Флаги в
команде контейнера тоже работают и важнее переменных; `-token` так не передавайте (он снова окажется в argv).

## Теги

- `<version>-sec` (например `4.2.2-sec`), `<version>-sec-r<n>` для пересборки той же версии upstream с изменениями
  здесь (см. [CHANGELOG.md](CHANGELOG.md)); закрепляйте вместе с digest;
- `latest` и `sha-<commit>` из `main`; `weekly-<date>` из еженедельной пересборки (текущие базовые образы).

## Использование (docker compose)

```yaml
services:
  telepush:
    image: ghcr.io/extoor/telepush-rebuild:4.2.2-sec@sha256:<digest>
    environment:
      APP_TOKEN: ${TELEPUSH_TOKEN}          # из .env, игнорируемого git
      APP_URL_SECRET: ${TELEPUSH_URL_SECRET}
    volumes:
      - ./data:/srv/data                     # владелец 65532:65532
    read_only: true
    cap_drop: [ALL]
    security_opt: [no-new-privileges:true]
    mem_limit: 64m
    pids_limit: 64
```

Данные, записанные образом upstream, принадлежат root: один раз отдайте их 65532 (`chown -R 65532:65532 ./data`).

## Как собирается и проверяется

- `upstream.env` закрепляет релиз и его коммит; `fetch-upstream.sh` клонирует его в `./src`, проверяет коммит и
  останавливается, если изменились Dockerfile или entrypoint upstream (копии в `upstream/`).
- `test.yml` (каждый pull request и push): сборка, trivy (любая HIGH / CRITICAL — ошибка), не root и без shell,
  запуск только для чтения с одноразовым токеном: `/` отвечает, healthy, токена и секрета URL нет ни в командной
  строке, ни в логе.
- `image.yml`: на `main` публикует образ с аттестацией происхождения и SBOM, создаёт git-тег нового релиза;
  еженедельная пересборка; pull requests Dependabot сливаются, когда зелёные (мажорные обновления остаются человеку).
- `scan.yml`: ежедневное сканирование trivy образа `latest` (вкладка Security, красный бейдж при новой CVE);
  `upstream.yml`: ежедневная проверка нового релиза telepush (красный бейдж, дальше обновление вручную).

Новый релиз upstream: прочитать его заметки, в `upstream.env` указать `TELEPUSH_VERSION`, `TELEPUSH_COMMIT` и
`REVISION=1`, запустить `./fetch-upstream.sh`, добавить запись в CHANGELOG, push.

## Лицензия

MIT, как у upstream ([LICENSE](LICENSE)).
