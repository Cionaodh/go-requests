# Практика 4. Сборка и запуск образа через Jenkins

Используется go-requests из практики 2 и подготовленная VM из практики 3. Jenkins controller управляет заданием, отдельный статический agent выполняет команды, builder содержит сборочный Docker Engine.

## 1. Файлы проекта

- Dockerfile — многоэтапная сборка приложения.
- .dockerignore — исключения из контекста.
- infra/jenkins.Dockerfile — образ существующего controller.
- infra/agent.Dockerfile — JDK, Git, Docker CLI, Buildx, Ansible и коллекция для agent.
- infra/jenkins.compose.yaml — controller, builder, agent и постоянные тома.
- infra/check-app.py — проверка формы, CRUD, валидации и экранирования.
- Jenkinsfile — последовательность стадий.

Controller сохраняет настройки и историю в jenkins-home. Agent хранит рабочую папку в agent-workspace. Он подключается к builder по TLS с клиентскими сертификатами. Закрытый SSH-ключ VM не монтируется в agent постоянно.

## 2. Проверить образ вручную

Команды PowerShell выполняются из корня репозитория.

```powershell
docker build -t go-requests:manual-check .
docker run --rm -d --name go-requests-manual-check -p 127.0.0.1:18082:8080 go-requests:manual-check
curl.exe -fsS http://127.0.0.1:18082/healthz
python infra/check-app.py http://127.0.0.1:18082
docker stop go-requests-manual-check
```

Если приложение ещё запускается, повтори HTTP-проверку. После успешной проверки останови временный контейнер.

Dockerfile и Jenkinsfile должны быть опубликованы до запуска Pipeline from SCM. Изменения оформляй осмысленными коммитами и PR, без переписывания существующей истории.

## 3. Запустить controller и builder

Для первого запуска secret agent ещё не нужен: подними только два сервиса.

```powershell
docker compose -p go-requests-ci -f infra/jenkins.compose.yaml config --quiet
docker compose -p go-requests-ci -f infra/jenkins.compose.yaml up -d --build jenkins builder
```

Открой http://127.0.0.1:18080/. При первом запуске заверши настройку администратора. Пароль мастера просмотри только в своём терминале:

```powershell
docker exec go-requests-ci-jenkins-1 cat /var/jenkins_home/secrets/initialAdminPassword
```

Не создавай новый Jenkins home при наличии рабочего стенда. Сохраняй существующее задание и его историю.

## 4. Подключить один статический agent

В Manage Jenkins → Nodes создай permanent agent:

- Name: go-requests-agent.
- Number of executors: 1.
- Remote root directory: /home/jenkins/agent.
- Labels: lab-builder.
- Usage: только задания с соответствующей меткой.
- Launch method: подключение agent к controller.
- Используй WebSocket, чтобы не публиковать дополнительный порт.

На странице agent получи его secret. Сохрани его локально, не вставляя значение в команды, историю Git или README.

```powershell
$agentSecret = Read-Host 'Secret agent из Jenkins' -MaskInput
Set-Content .lab/jenkins-agent.env "JENKINS_AGENT_SECRET=$agentSecret" -Encoding ascii
Remove-Variable agentSecret
docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml up -d --build agent
```

Дождись online в Jenkins. Затем установи Number of executors = 0 для Built-In Node. Новый Jenkinsfile использует метку lab-builder.

```powershell
docker exec go-requests-ci-agent-1 docker version
docker exec go-requests-ci-agent-1 docker buildx version
docker exec go-requests-ci-agent-1 ansible --version
docker exec go-requests-ci-agent-1 ansible-galaxy collection list
```

Все команды выполняются от пользователя jenkins. Коллекция community.docker должна иметь версию из infra/requirements.yml.

## 5. Добавить доступ к VM

В Manage Jenkins → Credentials добавь два credential:

1. SSH Username with private key: ID go-requests-vm, Username deploy. Используй закрытый ключ из тома go-requests-vm-ssh, созданного в практике 3.
2. Secret file: ID go-requests-vm-hosts. Загрузи .lab/vm-known_hosts.txt, полученный из доверенного журнала VM.

Закрытый ключ можно посмотреть в своём локальном терминале для добавления через интерфейс Jenkins. Не сохраняй его в исходниках или отчёте.

```powershell
docker run --rm --entrypoint cat --mount source=go-requests-vm-ssh,target=/keys,readonly go-requests-lab-ansible:vm /keys/id_ed25519
```

В Jenkinsfile оба credential доступны только внутри withCredentials стадии Deploy with Ansible. В журнале не должно быть содержимого закрытого ключа.

## 6. Настроить Pipeline from SCM

Создай или обнови задание go-requests:

- Type: Pipeline.
- Definition: Pipeline script from SCM.
- SCM: Git.
- URL: https://github.com/Cionaodh/go-requests.git.
- Branch: */main.
- Script Path: Jenkinsfile.
- Lightweight checkout: включён.

Для публичного репозитория Git credential не требуется. При проверке рабочей ветки временно укажи её имя; после слияния верни main.

Итоговый Jenkinsfile включает практику 5. Первые три стадии выполняют задание практики 4:

1. Checkout — получение коммита и формирование тега из SHA и номера сборки.
2. Build image — сборка образа на builder.
3. Run container — замена проверочного контейнера, healthz и функциональные проверки.

Последняя стадия доставляет тот же образ на VM. Конвейер запускается кнопкой Build Now.

## 7. Проверить результат

```powershell
curl.exe -fsS http://127.0.0.1:18084/healthz
docker exec go-requests-ci-builder-1 docker inspect go-requests-local --format '{{.Id}} {{.Config.Image}} {{.Image}}'
```

В Console Output должны быть SHA коммита, тег образа, успешные проверки и Finished: SUCCESS. Создай заявку на http://127.0.0.1:18084/, повтори сборку и проверь сохранность записи.

Том go-requests-local-data находится в Engine builder. Его не удаляют при замене контейнера. Не путай Docker Engine builder с Jenkins agent: agent исполняет команды, а Engine собирает образы и запускает контейнеры.

## 8. Остановка и возобновление

```powershell
docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml stop
docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml up -d
```

Для защиты покажи конфигурацию SCM, метку agent, первые три стадии, HTTP-проверки и сохранность заявки после замены контейнера.
