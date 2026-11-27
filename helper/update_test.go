package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/asn1"
	"io/ioutil"
	"math/big"
	"os"
	"path/filepath"
	"testing"
)

// tempDir makes a folder for a test to use - t.TempDir is Go 1.15.
func tempDir(t *testing.T) string {
	dir, err := ioutil.TempDir("", "omni360-test-")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// fillBytes writes n into buf, big-endian and padded - big.Int.FillBytes is Go 1.15.
func fillBytes(n *big.Int, buf []byte) {
	b := n.Bytes()
	for i := range buf {
		buf[i] = 0
	}
	copy(buf[len(buf)-len(b):], b)
}

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"1.1.0", "1.0.0", true},
		{"1.0.0", "1.1.0", false},
		{"1.1.0", "1.1.0", false},
		{"1.10.0", "1.9.0", true},
		{"2.0", "1.9.9", true},
		{"1.1.1", "1.1", true},
		{"", "1.1.0", false},
	}
	for _, c := range cases {
		if got := newerVersion(c.a, c.b); got != c.want {
			t.Errorf("newerVersion(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestIsDownloadFile(t *testing.T) {
	for name, want := range map[string]bool{
		"0123456789abcdef":          true,
		"0123456789abcdef.progress": true,
		"pairing.json":              false,
		"helper.log":                false,
		"README":                    false,
		"0123456789abcdeg":          false,
		"0123456789abcdef0":         false,
	} {
		if got := isDownloadFile(name); got != want {
			t.Errorf("isDownloadFile(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestDownloadsFolderFor(t *testing.T) {
	d := filepath.Join("D:", "Games")
	if got := downloadsFolderFor(d); got != filepath.Join(d, downloadsSubfolder) {
		t.Errorf("got %s", got)
	}
	if got := downloadsFolderFor(filepath.Join(d, downloadsSubfolder)); got != filepath.Join(d, downloadsSubfolder) {
		t.Errorf("a folder already called %s got another inside: %s", downloadsSubfolder, got)
	}
}

func TestVerifySignature(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	saved := updatePublicKey
	defer func() { updatePublicKey = saved }()
	updatePublicKey[0] = 4
	fillBytes(key.PublicKey.X, updatePublicKey[1:33])
	fillBytes(key.PublicKey.Y, updatePublicKey[33:65])

	dir := tempDir(t)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "update")
	ioutil.WriteFile(path, []byte("a new helper"), 0644)
	sum := sha256.Sum256([]byte("a new helper"))
	r, s, err := ecdsa.Sign(rand.Reader, key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	sig, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	if err != nil {
		t.Fatal(err)
	}
	if err := verifySignature(path, sig); err != nil {
		t.Errorf("a good signature failed: %v", err)
	}
	ioutil.WriteFile(path, []byte("a changed helper"), 0644)
	if verifySignature(path, sig) == nil {
		t.Error("a changed file passed")
	}
	updatePublicKey = saved
	ioutil.WriteFile(path, []byte("a new helper"), 0644)
	if verifySignature(path, sig) == nil {
		t.Error("another key's signature passed")
	}
}

func TestEmptyDownloadsKeepsOtherFiles(t *testing.T) {
	root := tempDir(t)
	defer os.RemoveAll(root)
	dir := filepath.Join(root, downloadsSubfolder)
	os.MkdirAll(dir, 0755)
	for _, n := range []string{"0123456789abcdef", "0123456789abcdef.progress", "notes.txt", "README"} {
		ioutil.WriteFile(filepath.Join(dir, n), []byte("x"), 0644)
	}
	emptyDownloads(dir, func() {})
	left, _ := ioutil.ReadDir(dir)
	if len(left) != 2 {
		t.Errorf("want notes.txt and README left, got %d files", len(left))
	}
}
