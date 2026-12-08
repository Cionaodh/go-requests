# Практика 5. Доставка Docker-образа на Linux-VM через Ansible

Jenkins получает исходники из GitHub, собирает и проверяет образ на builder. Затем docker save сохраняет этот образ в архив. Ansible передаёт архив по SSH в VM, загружает его в другой Docker Engine и запускает контейнер.

| Узел | Роль | Адрес с Windows |
|---|---|---|
| Jenkins controller | Задание и история | http://127.0.0.1:18080 |
| Builder | Сборка и проверочный контейнер | http://127.0.0.1:18084 |
| Linux-VM | Systemd, практика 3 | http://127.0.0.1:28083 |
| Linux-VM | Контейнер, практика 5 | http://127.0.0.1:28085 |

Данные каждого экземпляра независимы. Старые серверные данные переносить не нужно.

## 1. Подготовка

Выполни подготовку VM и SSH из практики 3, затем настрой agent и Credentials по практике 4. Проверь свободное место перед сборками.

```powershell
$vbox = 'C:\Program Files\Oracle\VirtualBox\VBoxManage.exe'
& $vbox showvminfo go-requests-server --machinereadable
Get-PSDrive C,D | Select-Object Name,Free
docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml up -d
```

Если VM выключена, запусти её headless. Не выполняй повторно создание диска или cloud-init ISO.

## 2. Как работает плейбук

Исходник — infra/deploy-image.yml. Общие параметры — infra/group_vars/servers.yml.

Плейбук использует become и выполняет:

1. Проверку параметров образа.
2. Установку docker.io и python3-requests из репозитория Debian, включение Docker.
3. Проверку существующего образа.
4. Передачу и загрузку архива, если образ отсутствует или ID отличается.
5. Сверку ID с ожидаемым.
6. Обеспечение конфигурации контейнера через community.docker.docker_container.
7. Проверку HTTP внутри VM.

Модуль задаёт образ, порты, переменные, том и restart policy. При правильном состоянии контейнер сохраняется. При расхождении конфигурации плейбук исправляет её. Безусловных restart и recreate нет.

Образ на VM повторно не собирается. Предыдущие образы сохраняются для возврата.

## 3. Запуск из Jenkins

В задании go-requests используй GitHub main с актуальным Jenkinsfile. Проверь, что Dockerfile и плейбук уже находятся в репозитории. Нажми Build Now.

В стадии Deploy with Ansible:

- SSH-ключ и known_hosts предоставляются через Credentials;
- образ сохраняется в рабочую папку agent;
- передаются image_ref, image_id и image_archive;
- после доставки проверяются healthz и функции приложения;
- локальный архив удаляется после успешного завершения.

Ожидаемый результат — SUCCESS. Сверь SHA Checkout с опубликованным коммитом. Ручной запуск команд отдельно от Jenkins не подтверждает Pipeline from SCM.

## 4. Сверить сборщик и сервер

Для ручных команд подготовь переменные из раздела 6 практики 3: project, control и connection.

```powershell
docker exec go-requests-ci-agent-1 docker info --format '{{.ID}}'
$ssh = @('ssh','-i','/run/lab-ssh/id_ed25519','-p','2223','-o','StrictHostKeyChecking=yes','-o','UserKnownHostsFile=/run/lab-ssh/known_hosts','-o','IdentitiesOnly=yes','deploy@host.docker.internal')
docker @control @ssh "sudo docker info --format '{{.ID}}'"
```

Для диагностических команд используется SSH с тем же закреплённым ключом хоста. Engine сборщика и VM должны быть разными.

Проверь тег и ID образа на сборщике:

```powershell
docker exec go-requests-ci-builder-1 docker inspect go-requests-local --format '{{.Config.Image}} {{.Image}}'
docker @control @ssh "sudo docker inspect go-requests-remote --format '{{.Config.Image}} {{.Image}}'"
```

Сравни Config.Image и Image: тег и ID должны совпасть на двух узлах.

```powershell
curl.exe -fsS http://127.0.0.1:28085/healthz
python infra/check-app.py http://127.0.0.1:28085
```

## 5. Повторить ту же версию

Получить тег и ID можно со сборщика. Для неизменного образа действительный архив повторно не нужен.

```powershell
$tag = docker exec go-requests-ci-builder-1 docker inspect go-requests-local --format '{{.Config.Image}}'
$id = docker exec go-requests-ci-builder-1 docker inspect go-requests-local --format '{{.Image}}'
@{image_ref=$tag.Trim();image_id=$id.Trim();image_archive='/tmp/not-needed.tar'} | ConvertTo-Json | Set-Content .lab/repeat-image.json -Encoding utf8
docker @control ansible-playbook -i infra/inventory.ini infra/deploy-image.yml @connection -e '@/work/.lab/repeat-image.json'
```

При неизменном состоянии ожидай changed=0, failed=0, unreachable=0 и прежний ID контейнера. В PowerShell путь после -e начинается с @, поэтому он взят в кавычки.

Новый запуск Jenkins создаёт новый тег с номером сборки. Поэтому повтор без изменений проверяется с уже выпущенным тегом.

## 6. Проверить обновление и исправление конфигурации

Создай заявку на 28085 и запиши текущие тег, ID образа и ID контейнера. После следующего выпуска проверь новый тег, замену контейнера и сохранность заявки.

Перед обновлением сохрани JSON из предыдущего раздела:

```powershell
Copy-Item .lab/repeat-image.json .lab/previous-image.json
docker @control @ssh "sudo docker inspect go-requests-remote --format '{{.Id}}'"
```

Для проверки конфигурации временно измени только restart policy контейнера go-requests-remote на no через docker update на VM. Повтори плейбук с прежним тегом и ID. Он должен вернуть unless-stopped. Заявка должна сохраниться.

```powershell
docker @control @ssh 'sudo docker update --restart=no go-requests-remote'
docker @control ansible-playbook -i infra/inventory.ini infra/deploy-image.yml @connection -e '@/work/.lab/repeat-image.json'
docker @control @ssh "sudo docker inspect go-requests-remote --format '{{.HostConfig.RestartPolicy.Name}}'"
```

Проверки выполняются только над учебным контейнером VM. Записи других экземпляров не изменяются.

## 7. Возврат предыдущего образа

Перед обновлением сохрани старые image_ref и image_id в отдельный JSON. После обновления не удаляй этот образ из Engine VM.

Для возврата передай сохранённые значения тому же плейбуку. Если образ уже есть в VM, архив не используется. Том go-requests-remote-data сохраняется.

```powershell
docker @control ansible-playbook -i infra/inventory.ini infra/deploy-image.yml @connection -e '@/work/.lab/previous-image.json'
```

Проверь HTTP и прежнюю заявку. После проверки можно тем же способом вернуть последнюю рабочую версию.

Для проверки отказа используй отдельное имя контейнера, порт и пустой том. Например, задай неправильный APP_ADDR только для этого экземпляра. Плейбук должен завершиться ошибкой готовности; рабочие данные основного приложения не затрагиваются. После проверки удали только созданный проверочный контейнер.

## 8. Остановка, возобновление и сдача

```powershell
docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml stop
& $vbox controlvm go-requests-server acpipowerbutton
```

Для возобновления запусти VM headless и Compose с тем же env-файлом. Systemd и Docker на VM включены в автозапуск, контейнер использует unless-stopped.

На защите покажи исходники в GitHub, историю коммитов, agent, Credentials без содержимого ключа, полный успешный конвейер, разные Engine и одинаковый образ. Затем покажи заявку после обновления и повтор плейбука с changed=0.
