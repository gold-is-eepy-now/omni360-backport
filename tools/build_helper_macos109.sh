#!/bin/sh
# Builds Omni360 Helper for Mac OS X 10.9 Mavericks, Intel only. Run it on a
# Mac (or a Mac VM) that has Xcode with the 10.9 SDK - the tray is cgo, so it
# can't be cross-compiled from Linux or Windows.
#
# What's different from the macOS workflow (.github/workflows/helper-macos.yml):
#   - Go 1.10.8, the last Go that runs on 10.9. Go 1.11 and later need 10.10+,
#     and the current helper needs Go 1.22, so the helper's code is written to
#     the 1.10 library (the -tags mac109 build is what checks it).
#   - Intel only: 10.9 doesn't run Apple Silicon code.
#   - The tray library gets tools/patches/fyne-systray-v1.11.0-macos109.patch
#     (NSStatusItem's button is 10.10+).
#   - Self-update is switched off (helper/macupdates_mac109.go): the newest
#     release is built for macOS 11 and wouldn't start here.
#
# Needs: GO110 (a go1.10.8 binary; default: the one on PATH), git, and
# network for the systray clone. Output: Release/mac109/Omni360Helper-macos109.zip
set -e
root=$(cd "$(dirname "$0")/.." && pwd)
GO110=${GO110:-go}
SYSTRAY_TAG=v1.11.0
work="$root/Release/mac109"
gopath="$work/gopath"

"$GO110" version | grep -q 'go1\.10\.' || { echo "need a Go 1.10.x toolchain (GO110=/path/to/go1.10.8/bin/go)" >&2; exit 1; }

rm -rf "$work"
mkdir -p "$gopath/src/fyne.io" "$gopath/src/omni360helper"

# The tray library, at the version go.mod names, with the 10.9 patch.
git clone -q --depth 1 --branch "$SYSTRAY_TAG" https://github.com/fyne-io/systray "$gopath/src/fyne.io/systray"
(cd "$gopath/src/fyne.io/systray" && git apply "$root/tools/patches/fyne-systray-v1.11.0-macos109.patch")

# Go 1.10 ignores //go:build lines, and systray only has those, so its unix
# files would be built on a Mac. Give them the +build lines Go 1.10 reads.
st="$gopath/src/fyne.io/systray"
perl -0pi -e 's#^(//go:build !ios\n)#$1// +build !ios\n#m' "$st/systray_darwin.go"
for f in systray_unix.go systray_menu_unix.go; do
  perl -0pi -e 's#^(//go:build [^\n]*\n)#$1// +build linux,!android freebsd,!android openbsd,!android netbsd,!android\n#m' "$st/$f"
done

# The helper, as a GOPATH package (Go 1.10 has no modules).
cp -R "$root/helper/." "$gopath/src/omni360helper/"
rm -f "$gopath/src/omni360helper/go.mod" "$gopath/src/omni360helper/go.sum"

export GOPATH="$gopath" GOOS=darwin GOARCH=amd64 CGO_ENABLED=1
export CGO_CFLAGS="-mmacosx-version-min=10.9" CGO_LDFLAGS="-mmacosx-version-min=10.9"
cd "$gopath/src/omni360helper"
"$GO110" build -tags mac109 -ldflags "-s -w" -o "$work/Omni360Helper" .
file "$work/Omni360Helper"

# The app bundle, as the workflow makes it, with the 10.9 minimum.
version=$(sed -n 's/^const helperVersion = "\([^"]*\)".*/\1/p' version.go)
app="$work/Omni360 Helper.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp "$work/Omni360Helper" "$app/Contents/MacOS/Omni360Helper"
cp macos/Info.plist "$app/Contents/Info.plist"
plutil -replace CFBundleShortVersionString -string "$version" "$app/Contents/Info.plist"
plutil -replace CFBundleVersion -string "$version" "$app/Contents/Info.plist"
plutil -replace LSMinimumSystemVersion -string "10.9" "$app/Contents/Info.plist"

# The icon, as the workflow draws it (cmd/preview, sips, iconutil).
"$GO110" run ./cmd/preview "$work/png"
set_dir="$work/icon.iconset"
mkdir -p "$set_dir"
for s in 16 32 128 256 512; do
  sips -z $s $s "$work/png/icon-256.png" --out "$set_dir/icon_${s}x${s}.png" >/dev/null
  d=$((s * 2))
  sips -z $d $d "$work/png/icon-256.png" --out "$set_dir/icon_${s}x${s}@2x.png" >/dev/null
done
cp "$work/png/icon-16.png" "$set_dir/icon_16x16.png"
cp "$work/png/icon-32.png" "$set_dir/icon_16x16@2x.png"
cp "$work/png/icon-32.png" "$set_dir/icon_32x32.png"
iconutil -c icns "$set_dir" -o "$app/Contents/Resources/icon.icns"

# Not signed: Intel Macs run unsigned code. First open: right-click > Open.
cd "$work"
ditto -c -k --keepParent "Omni360 Helper.app" Omni360Helper-macos109.zip
ls -la "$work/Omni360Helper-macos109.zip"
