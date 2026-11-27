//go:build !mac109
// +build !mac109

package main

// macUpdates is whether this build may update itself on a Mac. Every other
// build can: the app it updates to is one this build can run.
const macUpdates = true
