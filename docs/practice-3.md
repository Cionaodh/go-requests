# Практика 3. Доставка бинарника на Linux-VM

Работа выполняется в репозитории go-requests из практики 2. Целевой сервер — отдельная VM Debian 13 в VirtualBox. Ansible подключается по SSH от пользователя deploy, использует sudo и запускает приложение через systemd под appuser.

Команды выполняются в PowerShell 7.3+ из корня go-requests. Нужны Docker Desktop с Linux containers, VirtualBox, Python 3 и доступ в Интернет. Docker Desktop и WSL не отключаются.

## 1. Проверить ресурсы

VM получает 1 ГиБ RAM, один CPU и динамический диск до 16 ГиБ. В проверенном стенде файлы VM размещены на C:, исходники — на D:. Выбирай диск с достаточным местом; не сохраняй VDI в Git.

```powershell
$vbox = 'C:\Program Files\Oracle\VirtualBox\VBoxManage.exe'
$vmDir = Join-Path $env:USERPROFILE 'VirtualBox VMs\go-requests-server'
Get-PSDrive C,D | Select-Object Name,Free,Used
docker version
& $vbox --version
& $vbox list vms
```

Перед загрузкой и распаковкой оставляй резерв места. Если места не хватает, остановись; не очищай чужие данные.

```powershell
function Test-LabSpace {
    $vmDrive = (Split-Path -Qualifier $vmDir).TrimEnd(':')
    $projectDrive = (Split-Path -Qualifier (Get-Location).Path).TrimEnd(':')
    if ((Get-PSDrive $vmDrive).Free -lt 12GB -or (Get-PSDrive $projectDrive).Free -lt 4GB) {
        throw 'Недостаточно свободного места для продолжения'
    }
}
Test-LabSpace
```

При ошибке VBoxSDS или VBoxSup сначала проверь их состояние. Включение служб — системное действие, которое требует согласования и прав администратора. В проверенном стенде понадобились только эти две службы; сетевые и USB-драйверы не включались.

Для отключённых служб после согласования выполни из PowerShell администратора:

```powershell
sc.exe config VBoxSDS start= demand
sc.exe start VBoxSDS
sc.exe config VBoxSup start= demand
sc.exe start VBoxSup
```

## 2. Подготовить Ansible и ключ клиента

Коллекция community.docker закреплена в infra/requirements.yml и потребуется в практике 5.

```powershell
New-Item -ItemType Directory -Force -Path .lab | Out-Null
docker network inspect go-requests-lab *> $null
if ($LASTEXITCODE -ne 0) { docker network create go-requests-lab }
docker build -t go-requests-lab-ansible:vm -f infra/ansible.Dockerfile infra
docker volume create go-requests-vm-ssh
docker run --rm --entrypoint sh --mount source=go-requests-vm-ssh,target=/keys go-requests-lab-ansible:vm -ec 'if [ ! -s /keys/id_ed25519 ]; then ssh-keygen -q -t ed25519 -N "" -f /keys/id_ed25519; chown 1000:1000 /keys/id_ed25519; chmod 600 /keys/id_ed25519; fi'
$publicKey = docker run --rm --entrypoint cat --mount source=go-requests-vm-ssh,target=/keys,readonly go-requests-lab-ansible:vm /keys/id_ed25519.pub
if ($LASTEXITCODE -ne 0 -or $publicKey -notmatch '^ssh-ed25519 ') { throw 'Нет открытого ключа' }
Set-Content .lab/vm-public-key.pub $publicKey -Encoding ascii
```

Закрытый ключ остаётся в отдельном Docker-томе. В cloud-init передаётся только открытый ключ. Пользователь deploy получает sudo без пароля внутри учебной VM; парольный SSH-вход отключён.

## 3. Подготовить диск и cloud-init ISO

Используется официальный Debian generic amd64, выпуск 20261208-2686. Сначала проверяется SHA-512 архива. Сжатый архив занимает около 312 МиБ, распакованный raw — 3 ГиБ. VDI будет динамическим.

```powershell
New-Item -ItemType Directory -Force -Path $vmDir | Out-Null
$base = 'https://cloud.debian.org/images/cloud/trixie/20261208-2686'
$file = 'debian-13-generic-amd64-20261208-2686.tar.xz'
$archive = Join-Path $vmDir $file
Test-LabSpace
Invoke-WebRequest "$base/$file" -OutFile $archive
$sums = (Invoke-WebRequest "$base/SHA512SUMS").Content
if ($sums -is [byte[]]) { $sums = [Text.Encoding]::UTF8.GetString($sums) }
$sumLine = ($sums -split "\n") | Where-Object { $_.TrimEnd().EndsWith($file) }
$expected = ($sumLine -split '\s+')[0]
if ((Get-FileHash $archive -Algorithm SHA512).Hash.ToLowerInvariant() -ne $expected) {
    throw 'SHA-512 не совпала'
}
Test-LabSpace
tar -xf $archive -C $vmDir disk.raw
python -m pip install --target .lab/tools pycdlib==1.14.0
python infra/vm-seed.py .lab/vm-public-key.pub (Join-Path $vmDir 'seed.iso')
& $vbox convertfromraw (Join-Path $vmDir 'disk.raw') (Join-Path $vmDir 'server.vdi') --format VDI
& $vbox modifymedium disk (Join-Path $vmDir 'server.vdi') --resize 16384
```

Генератор infra/vm-seed.py создаёт ISO CIDATA с пользователем deploy и открытым ключом. Повторно накладывать новый cloud-init ISO на готовую VM не требуется.

## 4. Создать и запустить VM

Эти команды выполняются один раз. Если VM уже существует, используй раздел возобновления.

```powershell
& $vbox createvm --name go-requests-server --ostype Debian_64 --basefolder (Split-Path $vmDir) --register
& $vbox modifyvm go-requests-server --memory 1024 --cpus 1 --nic1 nat --natpf1 'ssh,tcp,127.0.0.1,2223,,22' --natpf1 'native,tcp,127.0.0.1,28083,,8083' --natpf1 'container,tcp,127.0.0.1,28085,,8085' --uart1 0x3f8 4 --uartmode1 file (Join-Path $vmDir 'serial.log') --boot1 disk --boot2 none --boot3 none --boot4 none
& $vbox storagectl go-requests-server --name SATA --add sata --controller IntelAhci
& $vbox storageattach go-requests-server --storagectl SATA --port 0 --device 0 --type hdd --medium (Join-Path $vmDir 'server.vdi')
& $vbox storageattach go-requests-server --storagectl SATA --port 1 --device 0 --type dvddrive --medium (Join-Path $vmDir 'seed.iso')
& $vbox startvm go-requests-server --type headless
```

NAT даёт VM доступ в Интернет. Пробросы слушают только loopback Windows. Из контейнеров Windows доступна как host.docker.internal. SSH использует порт 2223, приложение systemd — 28083, контейнер практики 5 — 28085.

## 5. Закрепить ключ сервера

Дождись завершения cloud-init. Открытый ключ SSH выводится в serial.log самой VM. Это доверенный источник, доступный через управление VirtualBox.

```powershell
$serial = Get-Content (Join-Path $vmDir 'serial.log') -Raw
$found = [regex]::Match($serial, 'LAB_HOST_KEY (ssh-ed25519 [A-Za-z0-9+/=]+)')
if (-not $found.Success) { throw 'VM ещё не завершила подготовку' }
$knownHost = '[host.docker.internal]:2223,[127.0.0.1]:2223 ' + $found.Groups[1].Value
Set-Content .lab/vm-known_hosts.txt $knownHost -Encoding ascii
$knownHost | docker run -i --rm --entrypoint sh --mount source=go-requests-vm-ssh,target=/keys go-requests-lab-ansible:vm -ec 'tr -d "\r" > /keys/known_hosts; chmod 644 /keys/known_hosts'
```

При неожиданном изменении ключа сначала сравни его с журналом VM. Не отключай проверку ключа хоста.

После успешной загрузки и SSH-проверки промежуточный disk.raw можно удалить. Не удаляй server.vdi: это рабочий диск VM.

## 6. Собрать программу и выполнить плейбук

```powershell
$project = (Get-Location).Path
docker run --rm --mount "type=bind,source=$project,target=/work" --workdir /work -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH=amd64 golang:1.27.3-bookworm go build -trimpath -o .lab/go-requests-vm .
if ($LASTEXITCODE -ne 0) { throw 'Не собран бинарник' }
$control = @('run','--rm','--network','go-requests-lab','--mount',"type=bind,source=$project,target=/work,readonly",'--mount','source=go-requests-vm-ssh,target=/run/lab-ssh,readonly','go-requests-lab-ansible:vm')
$connection = @('--private-key','/run/lab-ssh/id_ed25519','--ssh-common-args','-o StrictHostKeyChecking=yes -o UserKnownHostsFile=/run/lab-ssh/known_hosts -o IdentitiesOnly=yes')
docker @control ansible-inventory -i infra/inventory.ini --graph
docker @control ansible servers -i infra/inventory.ini @connection -m ansible.builtin.ping
docker @control ansible-playbook -i infra/inventory.ini infra/deploy-native.yml --syntax-check
docker @control ansible-playbook -i infra/inventory.ini infra/deploy-native.yml @connection -e native_binary=/work/.lab/go-requests-vm
```

Ожидай pong, failed=0 и unreachable=0. Пользователь appuser, каталоги и systemd unit создаются плейбуком. Общие пути и порты заданы в infra/group_vars/servers.yml.

```powershell
curl.exe -fsS http://127.0.0.1:28083/healthz
python infra/check-app.py http://127.0.0.1:28083
docker @control ansible servers -i infra/inventory.ini @connection -b -m ansible.builtin.command -a 'systemctl show go-requests-native --property=MainPID --property=User --property=ActiveState'
```

Запусти тот же плейбук повторно. При неизменном состоянии ожидай changed=0 и прежний MainPID.

Для проверки обновления создай заявку, собери изменённую версию и повтори доставку. Проверь новую версию и сохранность заявки. Копирование бинарника и unit уведомляет один handler; flush_handlers выполняет его до HTTP-проверки. Это обрабатывает и одновременные изменения программы и unit.

## 7. Остановка и возобновление

```powershell
& $vbox controlvm go-requests-server acpipowerbutton
```

Дождись состояния poweroff в showvminfo. Для возобновления:

```powershell
& $vbox startvm go-requests-server --type headless
```

systemd запускает приложение автоматически. Ключ сервера и данные остаются на VDI. Существующие данные старого контейнерного сервера переносить не требуется.

На защите покажи inventory, плейбук, unit, pong, первый и повторный прогоны, MainPID и приложение на 28083.
