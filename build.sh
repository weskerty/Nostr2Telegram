#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

LOTTIE=https://github.com/ed-asriyan/lottie-converter/releases/download/v1.2.0
WEBP=https://storage.googleapis.com/downloads.webmproject.org/releases/webp
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
O=$T/Nostr2Telegram
mkdir -p "$O/LICENSES/go" dist

get() {
  curl -fsSL --retry 3 -o "$T/a" "$1"
  echo "$2  $T/a" | sha256sum -c --quiet
  rm -rf "$T/x"
  mkdir "$T/x"
  case "$1" in
    *.zip) unzip -q "$T/a" -d "$T/x" ;;
    *) tar xzf "$T/a" -C "$T/x" ;;
  esac
}

pack() {
  local d=$O/bin/$1-$2 e=
  [ "$1" = windows ] && e=.exe
  mkdir -p "$d"
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags '-s -w' -o "$d/nostr2telegram$e" .
  get "$LOTTIE/$3" "$4"
  install -m755 "$T/x/bin/lottie_to_png$e" "$d/"
  get "$WEBP/$5" "$6"
  install -m755 "$T"/x/*/bin/img2webp$e "$d/"
}

pack linux amd64 lottie-converter.linux.amd64.zip 3f0803ec9762a7895aaf04f41315b602495767c04d77238ef5f0779096005645 \
  libwebp-1.6.0-linux-x86-64.tar.gz 1c5ffab71efecefa0e3c23516c3a3a1dccb45cc310ae1095c6f14ae268e38067
pack linux arm64 lottie-converter.linux.arm64.zip 2486b686e853d7117ceff9626c9d401142a5039c9560088505110a599b29e72f \
  libwebp-1.6.0-linux-aarch64.tar.gz 69f5eebe203e0f3942fe37986209a1725741be19c152950a4283b376c95ec798
pack windows amd64 lottie-converter.windows.amd64.exe.zip b0f663926efb92348b365d5443b512c61a8b791faadd009d6b8f8d2e352e91ef \
  libwebp-1.6.0-windows-x64.zip 48886f506b21f62e4661f0f4cbfca19800897c385128e8902542d29a950c93f1

for s in linux windows; do
  GOOS=$s go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}' .
done | sort -u | while IFS='|' read -r m d; do
  [ -n "$m" ] || continue
  f=$O/LICENSES/go/${m//\//_}.txt
  find "$d" -maxdepth 1 -type f \( -iname 'licen*' -o -iname 'copying*' \) -exec cat {} + > "$f"
  [ -s "$f" ] || { echo "No license: $m"; exit 1; }
done
cp "$(go env GOROOT)/LICENSE" "$O/LICENSES/go/go.txt" 2>/dev/null || curl -fsSL -o "$O/LICENSES/go/go.txt" https://raw.githubusercontent.com/golang/go/master/LICENSE

cp LICENSES/*.txt "$O/LICENSES/"
cp start.sh README.md LICENSE .env.example .env.example.es nostr2telegram.service "$O/"
chmod 755 "$O/start.sh"
echo "${GITHUB_REF_NAME:-$(git describe --tags --always)}" > "$O/VERSION"
rm -f dist/Nostr2Telegram.*
(cd "$T" && zip -qr9 a.zip Nostr2Telegram)
mv "$T/a.zip" dist/Nostr2Telegram.zip
tar cf "$T/a.tar" -C "$T" --owner=0 --group=0 --exclude=Nostr2Telegram/VERSION Nostr2Telegram
tar rf "$T/a.tar" -C "$T" --owner=0 --group=0 Nostr2Telegram/VERSION
gzip -9 < "$T/a.tar" > dist/Nostr2Telegram.tar.gz
ls -l dist
