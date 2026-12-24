#!/bin/sh
cd "$(dirname "$0")" || exit 1
case "$(uname -s)" in
  Linux) S=linux E= ;;
  MINGW*|MSYS*|CYGWIN*) S=windows E=.exe ;;
  *) echo "Unsupported system: $(uname -s)"; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64|amd64) A=amd64 ;;
  aarch64|arm64) A=arm64 ;;
  *) echo "Unsupported processor: $(uname -m)"; exit 1 ;;
esac
[ "$S" = windows ] && A=amd64
B="bin/$S-$A"
chmod +x "$B"/* 2>/dev/null
[ -f .env ] || [ ! -t 0 ] || set -- --setup "$@"
exec "$B/nostr2telegram$E" "$@"
