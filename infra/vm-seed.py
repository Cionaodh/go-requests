#!/usr/bin/env python3
import argparse
import io
import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent.parent / '.lab' / 'tools'))
import pycdlib

parser = argparse.ArgumentParser(description='Создать cloud-init ISO для учебной VM')
parser.add_argument('public_key', type=pathlib.Path)
parser.add_argument('output', type=pathlib.Path)
args = parser.parse_args()
if args.output.exists():
    parser.error('ISO уже существует; не перезаписываем настройки готовой VM')
key_parts = args.public_key.read_text().split()
if len(key_parts) < 2 or key_parts[0] != 'ssh-ed25519':
    parser.error('Нужен открытый ключ Ed25519')
key = ' '.join(key_parts[:2])
user_data = f'''#cloud-config
hostname: go-requests-server
manage_etc_hosts: true
ssh_pwauth: false
disable_root: true
users:
  - name: deploy
    groups: [sudo]
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
    lock_passwd: true
    ssh_authorized_keys:
      - {key}
runcmd:
  - [sh, -c, 'printf "LAB_HOST_KEY " > /dev/ttyS0; cat /etc/ssh/ssh_host_ed25519_key.pub >> /dev/ttyS0']
'''.encode()
meta_data = b'instance-id: go-requests-server-001\nlocal-hostname: go-requests-server\n'
iso = pycdlib.PyCdlib()
iso.new(interchange_level=3, joliet=3, vol_ident='CIDATA', rock_ridge='1.09')
for name, iso_name, data in [('user-data', 'USERDATA', user_data), ('meta-data', 'METADATA', meta_data)]:
    iso.add_fp(io.BytesIO(data), len(data), iso_path=f'/{iso_name}.;1', rr_name=name, joliet_path='/' + name)
iso.write(str(args.output))
iso.close()
print('Cloud-init ISO: ' + str(args.output))
