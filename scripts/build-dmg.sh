#!/bin/sh
# Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
# Packs an app made by build-mac.sh into a DMG for other Macs. The app given is not changed.
# Usage: [IDENTITY="Developer ID Application: ..."] [NOTARY_PROFILE=name] scripts/build-dmg.sh <app> <output .dmg> [output .zip]
# The ZIP holds the same app. The app fetches it to update itself.
# IDENTITY=- signs without a certificate, for free: macOS then blocks the first start until the person allows the app in the system settings.
# NOTARY_KEYCHAIN names the keychain with the profile when it is not the usual one.
# Without NOTARY_PROFILE (made once with "xcrun notarytool store-credentials") the DMG is signed but not checked by Apple, and macOS blocks the first start.
set -eu
[ -d "${1:-}/Contents/MacOS" ] || { echo "give an app made by build-mac.sh" >&2; exit 1; }
src="${1%/}"
dmg="${2:?give the DMG to write}"
zip="${3:-}"
[ ! -e "$dmg" ] || { echo "$dmg exists already" >&2; exit 1; }
identity="${IDENTITY:-Developer ID Application}"
name=$(basename "$src" .app)
# Without a certificate there is no time stamp. The hardened runtime has to stay off too, because it refuses libraries that no team has signed.
if [ "$identity" = - ]; then stamp=--timestamp=none runtime=; else stamp=--timestamp runtime=--options=runtime; fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root="$work/root"
app="$root/$name.app"
mkdir "$root"
ditto "$src" "$app"
xattr -cr "$app"
# macOS checks this number before starting; the engine asks for more than the app itself.
least=$(find "$app/Contents/MacOS" -type f -exec otool -l {} + | awk '$1=="minos"{print $2}' | sort -t. -k1,1n -k2,2n | tail -1)
plutil -replace LSMinimumSystemVersion -string "$least" "$app/Contents/Info.plist"
# The microphone, and the PDF library, which is compiled while the app runs.
cat > "$work/rights.plist" <<P
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>com.apple.security.device.audio-input</key><true/>
<key>com.apple.security.cs.allow-unsigned-executable-memory</key><true/>
</dict></plist>
P
# The parts are signed first, because the app's signature covers theirs.
for part in engine speech vectors; do
  [ ! -d "$app/Contents/MacOS/$part" ] || find "$app/Contents/MacOS/$part" -type f -exec codesign --force "$stamp" $runtime --sign "$identity" {} +
done
codesign --force "$stamp" $runtime --entitlements "$work/rights.plist" --sign "$identity" "$app"
codesign --verify --deep --strict "$app"
ln -s /Applications "$root/Applications"
hdiutil create -quiet -volname "$name" -srcfolder "$root" -fs HFS+ -format UDZO "$dmg"
codesign "$stamp" --sign "$identity" "$dmg"
if [ -n "${NOTARY_PROFILE:-}" ]; then
  xcrun notarytool submit "$dmg" --keychain-profile "$NOTARY_PROFILE" ${NOTARY_KEYCHAIN:+--keychain "$NOTARY_KEYCHAIN"} --wait
  xcrun stapler staple "$dmg"
  # Apple has seen the app inside the DMG, so it answers for the app as well.
  xcrun stapler staple "$app"
fi
[ -z "$zip" ] || ditto -c -k --norsrc --noextattr --keepParent "$app" "$zip"
echo "$dmg"
