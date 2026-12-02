package tools

import (
	"context"
	"os/exec"
	"time"
)

const (
	// OmarchySudoCmd is Omarchy's built-in toggle for passwordless sudo.
	OmarchySudoCmd = "omarchy-sudo-passwordless"
	// OmarchyBootCmd is Omarchy's built-in toggle for passwordless disk unlock and login.
	OmarchyBootCmd = "omarchy-setup-security-passwordless-login"
)

// HaveOmarchySudo says whether Omarchy's built-in passwordless sudo tool is installed.
func HaveOmarchySudo() bool { return Have(OmarchySudoCmd) }

// HaveOmarchyBoot says whether Omarchy's built-in passwordless login tool is installed.
func HaveOmarchyBoot() bool { return Have(OmarchyBootCmd) }

// OmarchySudoActive says whether Omarchy's passwordless sudo is on right now.
// It asks the tool itself rather than relying on sudo's cached timestamp.
func OmarchySudoActive() bool {
	if !HaveOmarchySudo() {
		return false
	}
	return probeOK(OmarchySudoCmd, "--active")
}

// OmarchyBootActive says whether Omarchy's passwordless boot / login is on right now.
func OmarchyBootActive() bool {
	if !HaveOmarchyBoot() {
		return false
	}
	return probeOK(OmarchyBootCmd, "--active")
}

// SudoFree says whether sudo runs a command right now without asking for a password,
// whether through a NOPASSWD rule or a cached credential.
func SudoFree() bool {
	if !Have("sudo") {
		return false
	}
	return probeOK("sudo", "-n", "true")
}

// SudoPasswordless says whether a persistent passwordless sudo rule is active, ignoring
// sudo's short-lived cached timestamp. On Omarchy it delegates to omarchy-sudo-passwordless;
// elsewhere it uses sudo -kn true.
func SudoPasswordless() bool {
	if HaveOmarchySudo() {
		return OmarchySudoActive()
	}
	if !Have("sudo") {
		return false
	}
	return probeOK("sudo", "-kn", "true")
}

// WaitForNetwork waits briefly for NetworkManager to bring a connection online after a
// passwordless auto-login, where the desktop often starts seconds before Wi-Fi gets a lease.
func WaitForNetwork(timeout time.Duration) {
	if !Have("nm-online") || timeout <= 0 {
		return
	}
	secs := int(timeout / time.Second)
	if secs < 1 {
		secs = 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout+2*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, "nm-online", "-q", "-t", itoa(secs)).Run()
}

func probeOK(name string, args ...string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Run() == nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
