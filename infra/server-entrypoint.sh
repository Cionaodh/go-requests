#!/bin/sh
set -eu
install -d -m 700 /root/.ssh /var/lib/lab-state/ssh
mkdir -p /var/lib/lab-state/services /run/sshd
printf '%s\n' "${LAB_SSH_PUBLIC_KEY:?Укажите открытый ключ лаборатории}" > /root/.ssh/authorized_keys
chmod 600 /root/.ssh/authorized_keys
host_key=/var/lib/lab-state/ssh/host_ed25519
if [ ! -s "$host_key" ]; then
    ssh-keygen -q -t ed25519 -N '' -f "$host_key"
fi
exec supervisord -n -c /etc/lab-supervisord.conf
