package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/birkskyum/arewearmyet/app/internal/report"
)

func makeReleaseTarball(t *testing.T, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "hw-test", Mode: 0o755, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSelfUpdateDownloadsVerifiesAndReplacesBinary(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "bin", "hw-test")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho hw-test 0.22.21\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	nextBinary := []byte("#!/bin/sh\necho hw-test 0.23.0\n")
	tarball := makeReleaseTarball(t, nextBinary)
	sum := fmt.Sprintf("%x", sha256.Sum256(tarball))
	badChecksum := false

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			w.Header().Set("Location", "/releases/tag/v0.23.0")
			w.WriteHeader(http.StatusFound)
		case "/releases/download/v0.23.0/checksums.txt":
			got := sum
			if badChecksum {
				got = strings.Repeat("0", 64)
			}
			fmt.Fprintf(w, "%s  hw-test-0.23.0-linux-arm64.tar.gz\n", got)
		case "/releases/download/v0.23.0/hw-test-0.23.0-linux-arm64.tar.gz":
			_, _ = w.Write(tarball)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	oldReleases, oldDownload, oldOS, oldArch, oldExec, oldHome, oldVersion :=
		report.Releases, releaseDownload, updateOS, updateArch, executable, updateHome, version
	defer func() {
		report.Releases, releaseDownload, updateOS, updateArch, executable, updateHome, version =
			oldReleases, oldDownload, oldOS, oldArch, oldExec, oldHome, oldVersion
	}()

	report.Releases = srv.URL + "/releases/latest"
	releaseDownload = srv.URL + "/releases/download"
	updateOS, updateArch = "linux", "arm64"
	updateHome = func() (string, error) { return home, nil }
	executable = func() (string, error) { return bin, nil }
	version = "0.22.21"

	// Checksum mismatch leaves the existing binary untouched.
	badChecksum = true
	if code := update(); code != 1 {
		t.Fatalf("bad checksum returned %d, want 1", code)
	}
	if got, _ := os.ReadFile(bin); !strings.Contains(string(got), "0.22.21") {
		t.Fatalf("binary changed after checksum mismatch: %q", got)
	}

	// Valid checksum replaces the binary in place.
	badChecksum = false
	if code := update(); code != 0 {
		t.Fatalf("update returned %d, want 0", code)
	}
	if got, _ := os.ReadFile(bin); string(got) != string(nextBinary) {
		t.Fatalf("installed binary = %q, want %q", got, nextBinary)
	}

	// Already up to date returns 0 without rewriting.
	version = "0.23.0"
	if code := update(); code != 0 {
		t.Fatalf("up-to-date update returned %d, want 0", code)
	}

	// Old mise install migrates cleanly to ~/.local/bin/hw-test.
	version = "0.22.21"
	miseBin := filepath.Join(home, ".local", "share", "mise", "installs", "github-birkskyum-arewearmyet", "0.22.21", "hw-test")
	if err := os.MkdirAll(filepath.Dir(miseBin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(miseBin, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.Remove(bin)
	executable = func() (string, error) { return miseBin, nil }
	if code := update(); code != 0 {
		t.Fatalf("mise migration returned %d, want 0", code)
	}
	if got, _ := os.ReadFile(bin); string(got) != string(nextBinary) {
		t.Fatalf("migrated binary = %q, want %q", got, nextBinary)
	}
	if got, _ := os.ReadFile(miseBin); string(got) != "old" {
		t.Fatalf("mise binary should stay untouched, got %q", got)
	}
}
