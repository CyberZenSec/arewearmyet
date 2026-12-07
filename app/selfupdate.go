package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/birkskyum/arewearmyet/app/internal/report"
)

// Tests override these to run self-update against a local server.
var (
	releaseDownload = "https://github.com/birkskyum/arewearmyet/releases/download"
	updateOS        = runtime.GOOS
	updateArch      = runtime.GOARCH
	updateHome      = os.UserHomeDir
	updateHTTP      = &http.Client{Timeout: 2 * time.Minute}
)

// errAlreadyNewest is returned when the running binary is already on the latest release.
var errAlreadyNewest = errors.New("already on newest release")

// installLatest downloads the newest release, verifies its SHA-256, and replaces the binary.
func installLatest() (wanted, target string, migrated bool, err error) {
	if updateOS != "linux" || (updateArch != "arm64" && updateArch != "amd64") {
		return "", "", false, fmt.Errorf("hw-test has no build for %s/%s (see https://github.com/birkskyum/arewearmyet/releases)", updateOS, updateArch)
	}
	wanted = report.NewestRelease()
	switch {
	case wanted == "":
		return "", "", false, errors.New("the newest release couldn't be looked up. Is the network up?")
	case !report.After(wanted, version) && version != "dev":
		report.ForgetRelease()
		return wanted, "", false, errAlreadyNewest
	}
	archive := fmt.Sprintf("hw-test-%s-%s-%s.tar.gz", wanted, updateOS, updateArch)
	base := fmt.Sprintf("%s/v%s", strings.TrimRight(releaseDownload, "/"), wanted)

	sums, err := fetchReleaseBytes(base+"/checksums.txt", 64<<10)
	if err != nil {
		return "", "", false, fmt.Errorf("could not fetch checksums.txt: %w", err)
	}
	wantSum := checksumFor(string(sums), archive)
	if wantSum == "" {
		return "", "", false, fmt.Errorf("%s is missing from checksums.txt", archive)
	}
	tarball, err := fetchReleaseBytes(base+"/"+archive, 64<<20)
	if err != nil {
		return "", "", false, fmt.Errorf("could not fetch %s: %w", archive, err)
	}
	if gotSum := fmt.Sprintf("%x", sha256.Sum256(tarball)); gotSum != wantSum {
		return "", "", false, fmt.Errorf("checksum mismatch for %s", archive)
	}
	binary, err := extractBinary(tarball)
	if err != nil {
		return "", "", false, fmt.Errorf("could not unpack release: %w", err)
	}
	target, migrated, err = installBinary(binary)
	if err != nil {
		return "", "", false, fmt.Errorf("the update didn't go through: %w", err)
	}
	report.ForgetRelease()
	return wanted, target, migrated, nil
}

// update downloads the newest release, checks its SHA-256, and replaces the installed binary.
func update() int {
	wanted, target, migrated, err := installLatest()
	if errors.Is(err, errAlreadyNewest) {
		fmt.Fprintf(os.Stderr, "This is the newest release, %s.\n", version)
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hw-test:", err)
		return 1
	}
	if out, err := exec.Command(target, "version").Output(); err == nil {
		fmt.Fprintf(os.Stderr, "Now on %s (this run was %s).\n", strings.TrimSpace(string(out)), version)
	} else {
		fmt.Fprintf(os.Stderr, "Installed hw-test %s to %s. Start hw-test again to use it.\n", wanted, target)
	}
	if migrated {
		fmt.Fprintf(os.Stderr, "Installed to %s.\n", target)
	}
	return 0
}

// updateInApp installs the latest release for the guided menu without writing to stderr.
func updateInApp() (string, string, error) {
	wanted, target, _, err := installLatest()
	if err != nil {
		return "", "", err
	}
	return wanted, target, nil
}

// execUpdated replaces the current process with the newly installed binary and the same flags.
func execUpdated(target string) error {
	args := append([]string{target}, os.Args[1:]...)
	return syscall.Exec(target, args, os.Environ())
}

func fetchReleaseBytes(url string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("user-agent", "hw-test")
	resp, err := updateHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("download exceeds %d bytes", limit)
	}
	return data, nil
}

func checksumFor(text, name string) string {
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0])
		}
	}
	return ""
}

func extractBinary(tarball []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(tarball))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("hw-test binary not found in archive")
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag == tar.TypeReg && filepath.Base(hdr.Name) == "hw-test" {
			data, err := io.ReadAll(io.LimitReader(tr, (64<<20)+1))
			if err != nil {
				return nil, err
			}
			if len(data) > 64<<20 {
				return nil, errors.New("binary exceeds 64 MB")
			}
			return data, nil
		}
	}
}

func installBinary(data []byte) (string, bool, error) {
	self, _ := executable()
	if self != "" {
		if resolved, err := filepath.EvalSymlinks(self); err == nil {
			self = resolved
		}
	}
	localBin := ""
	if home, err := updateHome(); err == nil && home != "" {
		localBin = filepath.Join(home, ".local", "bin", "hw-test")
	}
	target := self
	// Old mise installs live in a versioned directory; replace the user-bin entrypoint instead.
	if target == "" || strings.Contains(filepath.ToSlash(target), "/mise/") {
		if localBin != "" {
			target = localBin
		}
	}
	if target == "" {
		return "", false, errors.New("could not determine install path")
	}
	if err := writeExecutable(target, data); err != nil {
		if localBin != "" && target != localBin {
			if fallbackErr := writeExecutable(localBin, data); fallbackErr == nil {
				return localBin, true, nil
			}
		}
		return "", false, err
	}
	return target, target != self, nil
}

func writeExecutable(target string, data []byte) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".hw-test-update-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}
