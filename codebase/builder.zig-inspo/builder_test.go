package builder

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReachability(t *testing.T) {
	calls := ""
	build := func(b *Build) {
		common := b.AddAction("generate", func() { calls += "g" })
		for _, name := range []string{"a", "b", "unused"} {
			action := b.AddAction("make "+name, func() { calls += name })
			action.DependOn(common)
			b.Step(name, "").DependOn(action)
		}
	}
	var out bytes.Buffer
	if err := execute([]string{"--plan", "b", "a"}, build, &out); err != nil || calls != "" || out.String() != "generate\nmake b\nb\nmake a\na\n" {
		t.Fatal(err, calls, out.String())
	}
	if err := execute([]string{"b", "a"}, build, io.Discard); err != nil || calls != "gba" {
		t.Fatal(err, calls)
	}
}

func TestInvalidGraph(t *testing.T) {
	build := func(b *Build) {
		b.BoolOption("fast", false, "")
		a := b.Step("a", "")
		c := b.Step("c", "")
		a.DependOn(c)
		c.DependOn(a)
		b.InstallStep().DependOn(b.AddAction("unexpected", func() { t.Fatal("ran before validation") }))
	}
	for _, arg := range []string{"a", "missing", "-Dunknown", "-Dfast=wrong", "-Doptimize=nope", "-Dtarget=bad"} {
		if err := execute([]string{"install", arg}, build, io.Discard); err == nil {
			t.Fatal(arg)
		}
	}
}

func TestInstallFile(t *testing.T) {
	root := t.TempDir()
	build := func(b *Build) { b.InstallFile("testdata/main.asm2", "share/example.asm2") }
	if err := execute([]string{"-p", root}, build, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "share", "example.asm2")); err != nil {
		t.Fatal(err)
	}
	for _, dest := range []string{"../outside", "share/example.asm2"} {
		config := func(b *Build) { build(b); b.InstallFile("testdata/main.asm2", dest) }
		if err := execute([]string{"--plan"}, config, io.Discard); err == nil {
			t.Fatal(dest)
		}
	}
}

func TestAsm2Build(t *testing.T) {
	tool, err := exec.LookPath(lang())
	if err != nil {
		t.Skip("lang is not installed")
	}
	prefix := t.TempDir()
	out, err := exec.Command(tool, "run", "testdata/build.asm2", "--", "--cache-dir", t.TempDir(), "install", "run", "--prefix", prefix, "--", "hello world").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "hello world") || strings.Count(string(out), "==> compile hello") != 1 {
		t.Fatalf("%v: %s", err, out)
	}
	files, err := os.ReadDir(filepath.Join(prefix, "bin"))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
}
