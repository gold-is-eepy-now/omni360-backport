//go:build mac109
// +build mac109

package main

// macUpdates is false in the Mac OS X 10.9 build (go build -tags mac109).
// The newest release's app is built for macOS 11 and later and won't start
// on 10.9, so updating would replace a working helper with one that can't
// run. Update by hand from the release page instead, when there's a 10.9
// build to get.
const macUpdates = false
