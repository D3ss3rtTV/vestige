package broker_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/D3ss3rtTV/vestige/internal/broker"
)

func TestLoadFile_valid(t *testing.T) {
	yaml := `
id: testbroker
name: Test Broker
url: https://example.com/optout
method: form
recheck_days: 90
fields:
  - name: email
    type: input
    selector: "#email"
`
	path := writeTempYAML(t, "testbroker.yaml", yaml)
	b, err := broker.LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if b.ID != "testbroker" {
		t.Errorf("ID = %q, want %q", b.ID, "testbroker")
	}
	if b.Method != broker.MethodForm {
		t.Errorf("Method = %q, want %q", b.Method, broker.MethodForm)
	}
	if len(b.Fields) != 1 {
		t.Errorf("len(Fields) = %d, want 1", len(b.Fields))
	}
}

func TestLoadFile_manual(t *testing.T) {
	yaml := `
id: manual-broker
name: Manual Broker
url: https://example.com/optout
method: manual
recheck_days: 180
manual_steps: |
  1. Visit the site
  2. Fill in the form
`
	path := writeTempYAML(t, "manual-broker.yaml", yaml)
	b, err := broker.LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if b.Method != broker.MethodManual {
		t.Errorf("Method = %q, want %q", b.Method, broker.MethodManual)
	}
}

func TestLoadFile_missingID(t *testing.T) {
	yaml := `
name: No ID
url: https://example.com/optout
method: form
recheck_days: 90
`
	path := writeTempYAML(t, "noid.yaml", yaml)
	_, err := broker.LoadFile(path)
	if err == nil {
		t.Fatal("expected error for missing id, got nil")
	}
}

func TestLoadFile_missingManualSteps(t *testing.T) {
	yaml := `
id: bad-manual
name: Bad Manual
url: https://example.com/optout
method: manual
recheck_days: 90
`
	path := writeTempYAML(t, "bad-manual.yaml", yaml)
	_, err := broker.LoadFile(path)
	if err == nil {
		t.Fatal("expected error for manual broker without manual_steps")
	}
}

func TestLoadFile_unknownMethod(t *testing.T) {
	yaml := `
id: unknown
name: Unknown
url: https://example.com/optout
method: fax
recheck_days: 90
`
	path := writeTempYAML(t, "unknown.yaml", yaml)
	_, err := broker.LoadFile(path)
	if err == nil {
		t.Fatal("expected error for unknown method")
	}
}

func TestLoadFile_invalidRecheckDays(t *testing.T) {
	yaml := `
id: bad-recheck
name: Bad Recheck
url: https://example.com/optout
method: form
recheck_days: 0
`
	path := writeTempYAML(t, "bad-recheck.yaml", yaml)
	_, err := broker.LoadFile(path)
	if err == nil {
		t.Fatal("expected error for recheck_days = 0")
	}
}

func TestLoadDir(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"a.yaml": `id: a
name: A
url: https://example.com/a
method: form
recheck_days: 30`,
		"b.yaml": `id: b
name: B
url: https://example.com/b
method: manual
recheck_days: 60
manual_steps: "1. Do the thing"`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	brokers, err := broker.LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if len(brokers) != 2 {
		t.Errorf("len(brokers) = %d, want 2", len(brokers))
	}
}

func TestFindByID(t *testing.T) {
	brokers := []*broker.Broker{
		{ID: "foo", Name: "Foo", URL: "https://example.com", Method: broker.MethodForm, RecheckDays: 90},
		{ID: "bar", Name: "Bar", URL: "https://example.com", Method: broker.MethodManual, RecheckDays: 90},
	}
	if b := broker.FindByID(brokers, "foo"); b == nil || b.ID != "foo" {
		t.Errorf("FindByID(foo) = %v", b)
	}
	if b := broker.FindByID(brokers, "nope"); b != nil {
		t.Errorf("FindByID(nope) should be nil, got %v", b)
	}
}

func writeTempYAML(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
