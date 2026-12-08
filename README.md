# Заявки в ИТ-поддержку

Учебное веб-приложение на Go. Записи хранятся в JSON.

```powershell
go run .
```

Откройте http://127.0.0.1:8080. Параметры APP_ADDR и APP_DATA задают адрес и путь к данным.

## Учебный стенд

Подготовка: [VM и Ansible](docs/practice-3.md), [Jenkins и agent](docs/practice-4.md), [доставка образа](docs/practice-5.md).

После первоначальной настройки:

```powershell
& 'C:\Program Files\Oracle\VirtualBox\VBoxManage.exe' startvm go-requests-server --type headless
docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml up -d
```

| Сервис | Адрес |
|---|---|
| Jenkins | http://127.0.0.1:18080 |
| Бинарник на VM, практика 3 | http://127.0.0.1:28083 |
| Контейнер на сборщике, практика 4 | http://127.0.0.1:18084 |
| Контейнер на VM, практика 5 | http://127.0.0.1:28085 |

[Порядок показа](docs/demo.md). Остановка и возобновление описаны в инструкциях. Данные VM и Docker-тома сохраняются между запусками.
