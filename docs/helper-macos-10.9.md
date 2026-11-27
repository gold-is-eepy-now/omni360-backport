# Omni360 Helper on Mac OS X 10.9 Mavericks

A separate build of the Mac helper for Intel Macs on 10.9.5. The normal
macOS build (`.github/workflows/helper-macos.yml`) needs macOS 11 and
Apple Silicon-or-Intel; this one doesn't.

## Build (on a Mac)

Needs Xcode with the 10.9 SDK and a Go 1.10.8 toolchain (the last Go with
10.9 support; Go 1.11 needs 10.10). Then:

    GO110=/path/to/go1.10.8/bin/go sh tools/build_helper_macos109.sh

Output: `Release/mac109/Omni360Helper-macos109.zip`.

## What changed from the normal build

- Go 1.10 library: `os.ReadFile` and friends became `io/ioutil`, the
  `atomic.Int64`/`Bool` types became plain ints with `atomic.*` calls,
  `errors.As`, `%w`, `Transport.Clone`, `io.NewOffsetWriter`,
  `ecdsa.VerifyASN1`, `os.UserCacheDir`, and `0o` literals were replaced.
  The same code still builds for Windows, Linux and macOS 11+.
- `-tags mac109` turns self-update off (`helper/macupdates_mac109.go`). The
  newest release's app needs macOS 11, so an update would replace a working
  helper with one that won't start.
- Tray library: `tools/patches/fyne-systray-v1.11.0-macos109.patch` keeps
  NSStatusItem's `button` (10.10+) out of the 10.9 build.
- `LSMinimumSystemVersion` is 10.9 in the built app.
- Not signed. First open: right-click > Open.

## Test on the Mac

1. Open the app; the menu bar icon appears, and no crash dialog.
2. Power the Xbox 360, check the console finds the helper and shows the pairing code.
3. Start a download; check it reaches the console. This is the test that
   matters most: archive.org's TLS certificate has to verify against the
   10.9 keychain. If downloads fail with a certificate error, the 10.9 root
   store is the cause, and the fix is to embed the roots from
   `tools/trust-anchors` for this build.
4. Change the downloads folder from the tray.
5. Quit from the tray.

## Known limits

- No self-update; update by hand from a 10.9 build.
- Unverified: nothing here has been compiled for darwin yet. The Go code was
  checked on Linux and Windows with Go 1.24, and the darwin-only file was
  typechecked; the cgo tray and the build itself are not.
