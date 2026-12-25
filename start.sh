#!/bin/sh
{
cd "$(dirname "$0")" || exit 1
R=https://github.com/weskerty/Nostr2Telegram/releases
if [ -f VERSION ] && [ -z "$N2T_UPDATED" ] && ! grep -q '^AUTO_UPDATE=0' .env 2>/dev/null; then
  V=$(curl -fsSLI --connect-timeout 10 -m 20 -o /dev/null -w '%{url_effective}' "$R/latest" 2>/dev/null)
  V=${V##*/}
  case "$V" in
    "$(cat VERSION)") ;;
    v[0-9]*)
      echo "Updating to $V"
      if curl -fsSL --connect-timeout 10 -m 300 -o update.tgz "$R/download/$V/Nostr2Telegram.tar.gz" && tar tzf update.tgz >/dev/null && tar xzf update.tgz --no-same-owner --strip-components=1; then
        rm -f update.tgz
        N2T_UPDATED=1 exec sh ./start.sh "$@"
      fi
      rm -f update.tgz
      echo "Update failed, starting the current version" ;;
    *) echo "Could not check for updates" ;;
  esac
fi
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
}
