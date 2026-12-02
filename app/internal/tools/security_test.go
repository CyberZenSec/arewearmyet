package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFakeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestOmarchySecurityDetection(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)

	// Nothing installed on a non-Omarchy system
	if HaveOmarchySudo() || HaveOmarchyBoot() || OmarchySudoActive() || OmarchyBootActive() || SudoFree() || SudoPasswordless() {
		t.Fatal("reported tools active when PATH is empty")
	}

	// Non-Omarchy system with sudo -kn true succeeding
	writeFakeTool(t, dir, "sudo", `if [ "$1" = "-kn" ] || [ "$1" = "-n" ]; then exit 0; fi; exit 1`)
	if HaveOmarchySudo() || HaveOmarchyBoot() {
		t.Fatal("reported Omarchy tools without them in PATH")
	}
	if !SudoFree() || !SudoPasswordless() {
		t.Fatal("expected SudoFree and SudoPasswordless on non-Omarchy NOPASSWD sudo")
	}

	// Cached sudo (-n works) without a real NOPASSWD rule (-kn fails)
	writeFakeTool(t, dir, "sudo", `if [ "$1" = "-n" ]; then exit 0; fi; exit 1`)
	if !SudoFree() {
		t.Fatal("expected SudoFree when -n succeeds")
	}
	if SudoPasswordless() {
		t.Fatal("SudoPasswordless should not treat a cached timestamp as passwordless sudo")
	}

	// Omarchy system: delegates to omarchy-sudo-passwordless --active and omarchy-setup-security-passwordless-login --active
	writeFakeTool(t, dir, OmarchySudoCmd, `if [ "$1" = "--active" ]; then exit 0; fi; exit 1`)
	writeFakeTool(t, dir, OmarchyBootCmd, `if [ "$1" = "--active" ]; then exit 0; fi; exit 1`)
	if !HaveOmarchySudo() || !HaveOmarchyBoot() {
		t.Fatal("expected Omarchy security tools detected")
	}
	if !OmarchySudoActive() || !SudoPasswordless() || !OmarchyBootActive() {
		t.Fatal("expected Omarchy passwordless sudo and boot active")
	}

	// Omarchy tools installed but inactive
	writeFakeTool(t, dir, OmarchySudoCmd, `exit 1`)
	writeFakeTool(t, dir, OmarchyBootCmd, `exit 1`)
	if OmarchySudoActive() || SudoPasswordless() || OmarchyBootActive() {
		t.Fatal("expected Omarchy passwordless sudo and boot inactive")
	}
}
