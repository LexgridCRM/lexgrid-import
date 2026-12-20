package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LexgridCRM/lexgrid-import/internal/importer"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestExampleIsClean(t *testing.T) {
	code, out, errOut := runCLI(t, "validate", "-data", "example", "-meta", "example/metadata.json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("example must validate cleanly, exit %d\n%s\n%s", code, out, errOut)
	}
}

func TestColumnsDocIsCurrent(t *testing.T) {
	code, out, errOut := runCLI(t, "columns")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	doc, err := os.ReadFile("skills/lexgrid-import/COLUMNS.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(doc) != out {
		t.Fatal("COLUMNS.md is stale; run: go run . columns > skills/lexgrid-import/COLUMNS.md")
	}
}

func TestValidateReportsFileProblems(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"Contacts.csv":   "ref,first_name,last_name\nc1,Jo,Li\n",
		"old_export.csv": "id,name\n1,x\n",
		"matters.csv":    "ref,title,billing_method\nm1,A v B,hourly\nm2,,barter\n",
		"notes.txt":      "ignored",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	meta, err := os.ReadFile("example/metadata.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "metadata.json"), meta, 0o644); err != nil {
		t.Fatal(err)
	}

	code, out, errOut := runCLI(t, "validate", "-data", dir)
	if code != 1 {
		t.Fatalf("want exit 1, got %d: %s", code, errOut)
	}
	var issues []importer.Issue
	if err := json.Unmarshal([]byte(out), &issues); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"Contacts.csv": true, "old_export.csv": true, "matters.csv": true}
	for _, is := range issues {
		delete(want, is.File)
		if is.File == "Contacts.csv" && is.Reason != "rename to contacts.csv" {
			t.Errorf("Contacts.csv: %q", is.Reason)
		}
	}
	if len(want) > 0 {
		t.Fatalf("missing issues for %v in %+v", want, issues)
	}
}

func TestValidateNeedsTemplatesAndMetadata(t *testing.T) {
	dir := t.TempDir()
	if code, _, errOut := runCLI(t, "validate", "-data", dir); code != 2 || !strings.Contains(errOut, "metadata.json") {
		t.Fatalf("missing metadata: exit %d, %s", code, errOut)
	}
	if code, _, errOut := runCLI(t, "validate", "-data", dir, "-meta", "example"); code != 2 || !strings.Contains(errOut, "no template CSV files") {
		t.Fatalf("empty folder: exit %d, %s", code, errOut)
	}
	other := filepath.Join(dir, "metadata (1).json")
	if err := os.WriteFile(other, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI(t, "validate", "-data", "example", "-meta", other); code != 2 || !strings.Contains(errOut, "rename") {
		t.Fatalf("misnamed metadata: exit %d, %s", code, errOut)
	}
}

func TestTemplateRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	if code, _, errOut := runCLI(t, "template", dir); code != 0 {
		t.Fatalf("first run: exit %d, %s", code, errOut)
	}
	if code, _, _ := runCLI(t, "template", dir); code != 2 {
		t.Fatalf("second run must refuse, got exit %d", code)
	}
}

func TestColumnsOneFile(t *testing.T) {
	code, out, _ := runCLI(t, "columns", "-format", "json", "notes.csv")
	if code != 0 || !strings.Contains(out, `"file": "notes.csv"`) || strings.Contains(out, "matters.csv\"") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if code, _, _ := runCLI(t, "columns", "nope.csv"); code != 2 {
		t.Fatalf("unknown file: exit %d", code)
	}
}
