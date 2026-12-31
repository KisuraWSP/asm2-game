package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildDiscovery(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	for _, root := range []string{dir, sub} {
		if err := os.MkdirAll(filepath.Join(root, "build"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "build", "main.asm2"), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := findBuild(filepath.Join(sub, "build"))
	if err != nil || got != filepath.Join(sub, "build", "main.asm2") {
		t.Fatal(got, err)
	}
}
func TestBuildPreview(t *testing.T) {
	if _, err := exec.LookPath("lang"); err != nil {
		t.Skip("lang is not installed")
	}
	var out bytes.Buffer
	if err := run([]string{"build", "--plan", "game", "check"}, &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "check\ngame\n" {
		t.Fatalf("preview: %q", out.String())
	}
	out.Reset()
	if err := run([]string{"build", "-f", "../../build/main.asm2", "--list"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "game (default) <- check") {
		t.Fatal(out.String())
	}
}
