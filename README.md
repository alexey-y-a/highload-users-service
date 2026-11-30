# Highload Users Service

Микросервис на Go для управления пользователями под высокой нагрузкой.

## Статус

Функциональность реализуется поэтапно.
- Шаг 2: подготовлена инфраструктура проекта.
- Шаг 3: приложение собирается и отвечает на GET /healthz.
- Шаг 4: настройки сервера загружаются из .env, добавлен unit-тест сборки адреса.
- Шаг 5: добавлен структурированный логгер logrus с уровнем и форматом из конфига.
- Шаг 6: добавлены таймауты сервера и graceful shutdown по SIGINT и SIGTERM.
- Шаг 7: добавлена доменная модель User с валидацией имени и email.
- Шаг 8: добавлен интерфейс UserRepository и потокобезопасная in-memory реализация.
- Шаг 9: добавлен сервисный слой с созданием, чтением, обновлением и удалением пользователей.
- Шаг 10: добавлены CRUD-эндпоинты /api/users и маппинг ошибок в HTTP-статусы.
- Шаг 11: добавлены middleware request ID, логирование запросов и recover.
- Шаг 12: добавлены метрики Prometheus и endpoint /metrics.
- Шаг 13: добавлен rate limiter с настройками RATE_LIMIT_RPS и RATE_LIMIT_BURST.
- Шаг 14: добавлен асинхронный аудит операций через goroutine и канал.
- Шаг 15: добавлен S3-клиент и экспорт пользователей в SeaweedFS.
- Шаг 16: добавлены Dockerfile и docker-compose с SeaweedFS.
- Шаг 17: проведено нагрузочное тестирование wrk, результаты зафиксированы.

## Реализовано

- [x] CRUD API: GET /api/users, GET /api/users/{id}, POST /api/users,
  PUT /api/users/{id}, DELETE /api/users/{id}
- [x] Асинхронный аудит операций через goroutines и канал
- [x] Метрики Prometheus: RPS, latency, ошибки, endpoint /metrics
- [x] Rate limiting 1000 запросов в секунду
- [x] Интеграция с S3-совместимым хранилищем: экспорт пользователей в SeaweedFS
- [x] Dockerfile и docker-compose
- [x] Нагрузочное тестирование wrk

## Архитектура

```mermaid
flowchart LR
    Client[Клиент] --> MW["middleware: request id, recover, логи, rate limit, метрики"]
    MW --> H[handler]
    H --> S[service]
    S --> R[(in-memory repository)]
    S -.-> A[audit: goroutine + канал]
    S -.-> E[export: S3 клиент]
    E --> FS[(SeaweedFS)]
    MW -.-> P[/metrics/]
```

Запрос проходит цепочку middleware, попадает в handler, затем в сервисный слой. Сервис работает с репозиторием, отправляет событие аудита в канал и при экспорте выгружает пользователей в S3.

## Стек

- Go 1.22+
- gorilla/mux
- minio-go
- golang.org/x/time/rate
- prometheus/client_golang
- logrus
- SeaweedFS (S3-совместимое хранилище)
- Docker, Docker Compose

## Переменные окружения

Значения читаются из файла `.env`, если он есть, иначе из окружения. Дефолты заданы в `internal/config/config.go`.

| Переменная | По умолчанию | Назначение |
|---|---|---|
| SERVER_HOST | 0.0.0.0 | адрес прослушивания |
| SERVER_PORT | 8080 | порт HTTP-сервера |
| LOG_LEVEL | info | уровень logrus |
| LOG_FORMAT | text | формат логов: text или json |
| RATE_LIMIT_RPS | 1000 | запросов в секунду |
| RATE_LIMIT_BURST | 5000 | burst лимитера |
| S3_ENDPOINT | localhost:8333 | адрес S3 |
| S3_ACCESS_KEY | any | ключ доступа |
| S3_SECRET_KEY | any | секретный ключ |
| S3_BUCKET | users-export | бакет для экспорта |
| S3_REGION | us-east-1 | регион |
| S3_USE_SSL | false | TLS для S3 |

## Запуск

make run
curl http://localhost:8080/healthz

## Структура

Структура проекта:

    cmd/api/             точка входа
    internal/app/        сборка приложения и запуск сервера
    internal/config/     конфигурация
    internal/domain/     модель User и валидация
    internal/repository/ хранение пользователей
    internal/service/    бизнес-логика
    internal/handler/    HTTP-обработчики
    internal/middleware/ логирование, recover, метрики, rate limit
    internal/metrics/    Prometheus
    internal/audit/      асинхронный аудит
    internal/storage/    клиент S3 (SeaweedFS)
    internal/logger/     обёртка над logrus

| Элемент из задания | Где в проекте |
|---|---|
| main.go | cmd/api/main.go |
| handlers/ | internal/handler/ |
| services/ | internal/service/ |
| models/ | internal/domain/ |
| utils/ | internal/middleware/ |
| metrics/ | internal/metrics/ |

## API

| Метод | Путь | Описание |
|---|---|---|
| GET | /api/users | список пользователей |
| GET | /api/users/{id} | пользователь по ID |
| POST | /api/users | создание пользователя |
| PUT | /api/users/{id} | обновление пользователя |
| DELETE | /api/users/{id} | удаление пользователя |
| POST | /api/users/export | экспорт пользователей в S3 |
| GET | /healthz | проверка живости сервиса |
| GET | /metrics | метрики Prometheus |

## Примеры запросов

```sh
curl -s -X POST http://localhost:8080/api/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com"}' -w '[%{http_code}]\n'

curl -s http://localhost:8080/api/users/1 -w '[%{http_code}]\n'

curl -s -X PUT http://localhost:8080/api/users/1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice Smith","email":"alice@example.com"}' -w '[%{http_code}]\n'

curl -s http://localhost:8080/api/users -w '[%{http_code}]\n'

curl -s -X DELETE http://localhost:8080/api/users/1 -w '[%{http_code}]\n'
```

## Тесты

```sh
make test
make lint
```

`make test` запускает `go test ./... -race -count=1`, `make lint` проверяет форматирование, импорты и прогоняет golangci-lint.


## Запуск в Docker

```sh
docker compose -f deploy/docker-compose.yml up -d --build
curl http://localhost:8080/healthz
```

Проверка экспорта:

```sh
curl -X POST http://localhost:8080/api/users/export
```

## Нагрузочное тестирование

wrk запускается в контейнере Alpine в сети docker compose, поэтому клиент не зависит от проброса портов на хост. Сервис при этом работает в Docker, как требует задание.

```sh
make docker-up
make loadtest
```

Под капотом выполняется:

```sh
docker compose -f deploy/docker-compose.yml --profile loadtest run --rm loadtest
wrk -t12 -c500 -d60s --timeout 30s http://app:8080/api/users
```

Результат прогона на рабочей машине:

| Показатель | Значение |
|---|---|
| Requests/sec | 299053.11 |
| Latency avg | 3.81 ms |
| Latency max | 67.24 ms |
| Всего запросов | 17960415 |
| Ошибки сокетов | 0 |
| Прочитано данных | 11.66 GB |
| Transfer/sec | 198.78 MB/s |
| Ответы не 2xx | 0 |

Значения зависят от железа и настроек Docker Desktop. Требования задания: RPS > 1000, latency < 10 мс, 0 ошибок.

Метрики после теста:

```sh
curl http://localhost:8080/metrics | grep http_requests_total
```

## Проверка rate limiter

В конфиге лимит по умолчанию 1000 запросов в секунду с burst 5000. В docker-compose он поднят до 1000000, чтобы нагрузочный тест измерял сервис, а не лимитер. Чтобы увидеть 429, поднимите сервис со штатным лимитом и прогоните короткий тест:

```sh
RATE_LIMIT_RPS=1000 RATE_LIMIT_BURST=5000 docker compose -f deploy/docker-compose.yml up -d --force-recreate app
WRK_DURATION=15s make loadtest
```

Ответ при превышении лимита:

```text
HTTP/1.1 429 Too Many Requests
Content-Type: application/json
Retry-After: 1

{"error":"too many requests"}
```

## Ограничения

- пользователи хранятся в памяти, при рестарте сервиса данные теряются;
- аудит пишется в лог, отдельного хранилища событий нет;
- экспорт выгружает весь список пользователей целиком, пагинации нет;
- метрики живут в процессе сервиса и собираются через `/metrics`.
