#!/bin/sh
set -eu
url=$1
attempt=0
until curl --fail --silent --show-error --max-time 3 "$url"; do
    attempt=$((attempt + 1))
    if [ "$attempt" -ge 15 ]; then
        exit 1
    fi
    sleep 2
done
