#!/bin/bash
# Sestaví program pro Mac (jeden pro Apple i Intel) a pro Windows do složky hotovo/. Potřebuje Go a Mac.
set -euo pipefail; cd "$(dirname "$0")"; H=hotovo; T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; rm -rf "$H"; export CGO_ENABLED=0
V=$(sed -n 's/^\tverzeProgramu = "\([0-9.]*\)"$/\1/p' main.go); A="$H/3D Mapa Prahy.app/Contents"; mkdir -p "$A/MacOS" "$A/Resources" "$T/i.iconset"
s() { GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "-s -w $4" -o "$3" .; }
s darwin arm64 "$T/arm" ""; s darwin amd64 "$T/intel" ""; s windows amd64 "$H/3D-Mapa-Prahy.exe" "-H windowsgui"; s windows arm64 "$H/3D-Mapa-Prahy-ARM.exe" "-H windowsgui"
lipo -create -output "$A/MacOS/mapa" "$T/arm" "$T/intel"
for n in 16 32 128 256 512; do sips -z $n $n ikona.png --out "$T/i.iconset/icon_${n}x$n.png" >/dev/null; done; iconutil -c icns -o "$A/Resources/ikona.icns" "$T/i.iconset"
cat > "$A/Info.plist" <<P
<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"><plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>mapa</string><key>CFBundleIdentifier</key><string>cz.mapaprahy.vlastni</string><key>CFBundleName</key><string>3D Mapa Prahy</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>$V</string><key>CFBundleVersion</key><string>$V</string><key>CFBundleIconFile</key><string>ikona</string><key>LSUIElement</key><true/></dict></plist>
P
codesign --force --sign - "$H/3D Mapa Prahy.app"
echo "Hotovo: $PWD/$H"
