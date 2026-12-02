package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Trust is the owner's word that their agent works on its own for a while: it restarts and
// changes system settings without asking first, and sudo asks it for no password. It is kept on
// the computer and never sent.
type Trust struct {
	Until time.Time `json:"until"`
	// SudoVia records how passwordless sudo was arranged: "omarchy" (omarchy-sudo-passwordless),
	// "sudoers" (/etc/sudoers.d/hw-test-trust), or "existing" (already active before hw-test trust).
	SudoVia string `json:"sudoVia,omitempty"`
	// ManagedBoot is true when hw-test trust --boot enabled Omarchy's passwordless login itself,
	// so hw-test trust --end knows to turn it back off.
	ManagedBoot bool `json:"managedBoot,omitempty"`
}

func trustFile() string { return filepath.Join(stateDir(), "trust.json") }

// LastTrust reads the stored trust record, even if its time has passed.
func LastTrust() (Trust, bool) {
	var trust Trust
	data, err := os.ReadFile(trustFile())
	if err != nil || json.Unmarshal(data, &trust) != nil || trust.Until.IsZero() {
		return Trust{}, false
	}
	return trust, true
}

// TrustRecord returns the stored trust record when it is in force at now.
func TrustRecord(now time.Time) (Trust, bool) {
	trust, ok := LastTrust()
	if !ok || !now.Before(trust.Until) {
		return Trust{}, false
	}
	return trust, true
}

// Trusted says until when the owner's word holds, when it holds now.
func Trusted(now time.Time) (time.Time, bool) {
	trust, ok := TrustRecord(now)
	if !ok {
		return time.Time{}, false
	}
	return trust.Until, true
}

// SetTrustRecord keeps the owner's word and how it was set up.
func SetTrustRecord(trust Trust) error {
	if err := os.MkdirAll(stateDir(), 0o700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(trust, "", " ")
	return os.WriteFile(trustFile(), data, 0o600)
}

// SetTrust keeps the owner's word until the given time.
func SetTrust(until time.Time) error {
	return SetTrustRecord(Trust{Until: until})
}

// EndTrust takes the owner's word back.
func EndTrust() { os.Remove(trustFile()) }
