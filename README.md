# Заявки в ИТ-поддержку

Учебное веб-приложение на Go. Записи хранятся в JSON.

```powershell
go run .
```

Откройте http://127.0.0.1:8080. Параметры APP_ADDR и APP_DATA задают адрес и путь к данным.

## Учебный стенд

После подготовки сети и SSH-ключей:

```powershell
docker compose --env-file .lab/server.env -p go-requests-server -f infra/server.compose.yaml up -d
docker compose -p go-requests-ci -f infra/jenkins.compose.yaml up -d --build
```

Jenkins: http://127.0.0.1:18080, задание `go-requests`.

| Практика | Приложение |
|---|---|
| 3 — доставка бинарника | http://127.0.0.1:18083 |
| 4 — контейнер на сборщике | http://127.0.0.1:18084 |
| 5 — контейнер на сервере | http://127.0.0.1:18085 |

Для остановки используйте те же команды Compose с `stop` вместо `up -d`. Данные находятся в именованных томах Docker.
