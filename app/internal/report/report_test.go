package report

import (
	"net/url"
	"strings"
	"testing"
)

func TestAddModelURL(t *testing.T) {
	run := &Run{
		OS: "Omarchy",
		Hardware: map[string]string{
			"maker":   "ASUS",
			"family":  "Zenbook 14",
			"product": "UX3480QA",
		},
		Chids: []string{
			"HardwareID-03:11111111-2222-3333-4444-555555555555",
			"HardwareID-04:aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
		},
	}

	got := AddModelURL(run, "RUN-K7Q2M9XH4P")
	if !strings.HasPrefix(got, "https://github.com/birkskyum/arewearmyet/discussions/new?") {
		t.Fatalf("unexpected base URL: %s", got)
	}

	parsed, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse URL: %v", err)
	}
	q := parsed.Query()
	for key, want := range map[string]string{
		"category":     "models",
		"title":        "ASUS Zenbook 14 (UX3480QA)",
		"model":        "ASUS Zenbook 14",
		"model-number": "UX3480QA",
		"distro":       "Omarchy",
		"run":          "RUN-K7Q2M9XH4P",
	} {
		if q.Get(key) != want {
			t.Errorf("query %q = %q, want %q", key, q.Get(key), want)
		}
	}
	if q.Get("probe") != "" {
		t.Errorf("legacy probe param should not be set, got %q", q.Get("probe"))
	}
	wantHwids := "HardwareID-03 11111111-2222-3333-4444-555555555555\nHardwareID-04 aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	if q.Get("hwids") != wantHwids {
		t.Errorf("hwids = %q, want %q", q.Get("hwids"), wantHwids)
	}
}
