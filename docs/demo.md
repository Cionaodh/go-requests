# Показ практик 3–5

Все команды выполняются в PowerShell из корня go-requests.

## 1. Запуск

```powershell
$vbox = 'C:\Program Files\Oracle\VirtualBox\VBoxManage.exe'
& $vbox startvm go-requests-server --type headless
docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml up -d
```

Если VM уже работает, повторно запускать её не нужно.

Jenkins: http://127.0.0.1:18080/job/go-requests/. Используй свою учётную запись; в подготовленном стенде сохранён пользователь admin. Команда просмотра первоначального пароля приведена в практике 4.

## 2. Приложение и systemd

Покажи CRUD на http://127.0.0.1:28085/. Затем открой http://127.0.0.1:28083/.

Объяснение практики 3: Ansible подключается к отдельной Debian VM по SSH от deploy, использует sudo, доставляет бинарник и создаёт systemd unit. Программа работает как appuser. Изменения бинарника и unit вызывают один handler до HTTP-проверки. При повторе без изменений процесс сохраняется.

Покажи infra/inventory.ini, infra/deploy-native.yml и infra/templates/go-requests.service.j2.

## 3. Jenkins и Docker

Открой последнюю успешную сборку. В журнале должно быть Running on go-requests-agent и путь /home/jenkins/agent/workspace/go-requests.

- Controller управляет заданием; Built-In Node имеет 0 исполнителей.
- Статический agent с меткой lab-builder выполняет команды.
- Отдельный builder содержит Docker Engine для сборки.
- Целевой сервер — VM с собственным Docker Engine.

Покажи стадии Checkout, Build image, Run container и Deploy with Ansible. Первые три относятся к практике 4, последняя добавлена в практике 5.

Покажи Dockerfile и Jenkinsfile в GitHub. На сборщике приложение доступно на http://127.0.0.1:18084/.

## 4. Доставка на VM

Открой infra/deploy-image.yml. Jenkins сохраняет уже собранный образ, Ansible передаёт архив по SSH и загружает его в VM. Повторной сборки на сервере нет.

Модуль docker_container обеспечивает образ, порты, env, том и restart policy. Заявки контейнера хранятся в go-requests-remote-data на VM. У бинарника systemd отдельный каталог /var/lib/go-requests-native.

Покажи разные Engine ID и совпадающие тег и ID приложения по командам раздела 4 практики 5.

## 5. Проверки

- Healthz подтверждает готовность HTTP.
- infra/check-app.py проверяет форму, CRUD, валидацию и экранирование.
- Повтор того же тега даёт changed=0 и сохраняет контейнер.
- Изменение restart policy исправляется плейбуком.
- Обновление и возврат предыдущего образа сохраняют заявку.
- Неудачный запуск проверяется отдельно на пустом проверочном томе.

Для команд используй разделы 5–7 практики 5. Не запускай одновременно два обновления одного контейнера.

## 6. Остановка

```powershell
docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml stop
& $vbox controlvm go-requests-server acpipowerbutton
```

Дождись завершения VM. Её диск, данные и Jenkins home не удаляются.
