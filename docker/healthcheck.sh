#!/usr/bin/env bash
# Healthy when the server answers a UDP "getinfo" query on its game port.
# Two quick attempts so a single dropped UDP packet is not a failure.
port="${COD2_PORT:-28960}"
for _ in 1 2; do
  reply=$(printf '\xff\xff\xff\xffgetinfo hc\n' | nc -u -w 2 127.0.0.1 "$port" 2>/dev/null | head -c 64)
  [[ "$reply" == *infoResponse* ]] && exit 0
done
exit 1
