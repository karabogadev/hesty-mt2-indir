#!/bin/bash
# İki sistemin zip'ini cikti/ klasörüne hazırlar. Mac'te çalışır (osacompile, lipo, codesign gerekir).
# Kullanım: ./paketle.sh 1.0.0
set -euo pipefail
cd "$(dirname "$0")"
SURUM="${1:?sürüm yaz, örnek: 1.0.0}"
G="$(mktemp -d)"; trap 'rm -rf "$G"' EXIT
mkdir -p cikti "$G/win/Hesty MT2" "$G/mac/Hesty MT2"
export CGO_ENABLED=0

GOOS=windows GOARCH=amd64 go build -trimpath -ldflags '-s -w' -o "$G/win/Hesty MT2/Hesty MT2.exe" . & P1=$!
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags '-s -w' -o "$G/arm64" . & P2=$!
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags '-s -w' -o "$G/amd64" . & P3=$!
wait $P1; wait $P2; wait $P3

APP="$G/mac/Hesty MT2/Hesty MT2.app"
osacompile -o "$APP" mac/baslat.applescript
/usr/bin/lipo -create "$G/arm64" "$G/amd64" -output "$APP/Contents/Resources/hesty"
rm -f "$APP/Contents/Resources/Assets.car"
cp mac/simge.icns "$APP/Contents/Resources/applet.icns"
P="$APP/Contents/Info.plist"
plutil -remove CFBundleIconName "$P" 2>/dev/null || true
# osacompile'ın eklediği, burada kullanılmayan izin metinleri
for IZIN in $(plutil -p "$P" | sed -n 's/^  "\(NS[A-Za-z]*UsageDescription\)".*/\1/p'); do plutil -remove "$IZIN" "$P"; done
plutil -replace CFBundleIdentifier -string dev.karaboga.hestymt2 "$P"
plutil -replace CFBundleName -string "Hesty MT2" "$P"
plutil -replace CFBundleShortVersionString -string "$SURUM" "$P"
plutil -replace CFBundleVersion -string "$SURUM" "$P"
xattr -cr "$APP"
codesign --force --sign - "$APP/Contents/Resources/hesty"
codesign --force --sign - "$APP"
codesign --verify --strict "$APP"

rm -f cikti/*.zip
(cd "$G/win" && zip -qr - "Hesty MT2") > cikti/Hesty-MT2-Windows.zip
(cd "$G/mac" && ditto -c -k --norsrc --keepParent "Hesty MT2" "$G/mac.zip") && mv "$G/mac.zip" cikti/Hesty-MT2-Mac.zip
cp yama/yama.json cikti/ # depodan sürüm kalkınca eski başlatıcılar bunu okur
(cd cikti && shasum -a 256 *.zip yama.json > SHA256SUMS.txt && cat SHA256SUMS.txt)
