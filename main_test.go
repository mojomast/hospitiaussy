package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	var out, er bytes.Buffer
	if code := run([]string{"--help"}, &out, &er); code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains(out.String(), "Hospitia") {
		t.Fatal(out.String())
	}
}
func TestRunDemo(t *testing.T) {
	var out, er bytes.Buffer
	if code := run([]string{"demo"}, &out, &er); code != 0 {
		t.Fatal(code, er.String())
	}
	s := out.String()
	for _, want := range []string{"TOUCHPOINT BLUEPRINT", "BOUNDARY SCRIPTS", "GUEST-FACING CARD", "work window"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %s in %s", want, s)
		}
	}
}
func TestSampleAndPlanMarkdown(t *testing.T) {
	dir := t.TempDir()
	sample := filepath.Join(dir, "visit.json")
	report := filepath.Join(dir, "report.md")
	var out, er bytes.Buffer
	if code := run([]string{"sample", "--output", sample}, &out, &er); code != 0 {
		t.Fatal(code, er.String())
	}
	if _, err := os.Stat(sample); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	er.Reset()
	if code := run([]string{"plan", "--input", sample, "--format", "markdown", "--output", report}, &out, &er); code != 0 {
		t.Fatal(code, er.String())
	}
	data, _ := os.ReadFile(report)
	s := string(data)
	if !strings.Contains(s, "# Hospitia blueprint") || strings.Contains(s, "I get resentful") {
		t.Fatalf("bad report: %s", s)
	}
}
func TestPlanRequiresInput(t *testing.T) {
	var out, er bytes.Buffer
	if code := run([]string{"plan"}, &out, &er); code != 2 {
		t.Fatal(code)
	}
}
func TestUnknownCommand(t *testing.T) {
	var out, er bytes.Buffer
	if code := run([]string{"bogus"}, &out, &er); code != 2 {
		t.Fatal(code)
	}
	if !strings.Contains(er.String(), "unknown command") {
		t.Fatal(er.String())
	}
}
