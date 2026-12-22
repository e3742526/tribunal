package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/e3742526/tribunal/internal/tribunal/app"
)

func TestDoctorHumanOutputShowsNonRunnableAdapterHint(t *testing.T) {
	t.Setenv("PATH", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	root := NewRootCommand()
	var output bytes.Buffer
	root.SetOut(&output)
	root.SetErr(&output)
	root.SetArgs([]string{"--state-root", t.TempDir(), "doctor"})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v\n%s", err, output.String())
	}
	if !strings.Contains(output.String(), "hint: install claude") {
		t.Fatalf("doctor output omitted the non-runnable adapter hint:\n%s", output.String())
	}
	if strings.Contains(output.String(), `"schema_version"`) {
		t.Fatalf("human doctor output unexpectedly used JSON: %s", output.String())
	}

	root = NewRootCommand()
	output.Reset()
	root.SetOut(&output)
	root.SetErr(&output)
	root.SetArgs([]string{"--json", "--state-root", t.TempDir(), "doctor"})
	if err := root.Execute(); err != nil {
		t.Fatalf("JSON Execute() error = %v\n%s", err, output.String())
	}
	var report app.DoctorReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatalf("doctor JSON is not a stable report: %v\n%s", err, output.String())
	}
	if report.SchemaVersion != 1 || len(report.Adapters) == 0 {
		t.Fatalf("unexpected doctor JSON report: %+v", report)
	}
}

func TestModelsCommandBeforeFirstWorkspace(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fake CLI")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("PATH", home)
	state := filepath.Join(home, "missing-state")
	if err := os.WriteFile(filepath.Join(home, "agy"), []byte("#!/bin/sh\n[ \"$1\" = models ] || exit 1\nprintf 'new-id\\tNew Model\\n'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	root := NewRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"models", "--json", "--state-root", state})
	if err := root.Execute(); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	var report app.ModelCatalogReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil || report.SchemaVersion != 1 {
		t.Fatalf("invalid models report %s", out.String())
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatal("models initialized workspace state")
	}
	for _, entry := range report.Adapters {
		if entry.Adapter == "agy" {
			if entry.Error != "" || entry.Source != "cli" || !slices.Contains(entry.Models, "new-id") {
				t.Fatalf("missing live result: %+v", entry)
			}
			return
		}
	}
	t.Fatal("missing agy adapter")
}
