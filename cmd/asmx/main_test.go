package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `// macro ignored[] ()
""" // keyword ignored, [] ( " ) "
""", declare;
macro inc[x] (add $x, 1;)
defmacro block[body] (quasiquote (splice body))
keyword bump, [%x] (add %x, 1;)
keyword ping, [] (say "pong";)
`

func fixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "base.asm2")
	if err := os.WriteFile(path, []byte(sample), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestList(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"list", fixture(t)}, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "macro inc[x]\ndefmacro block[body]\nkeyword bump, [%x]\nkeyword ping, []\n" {
		t.Fatal(got)
	}
}

func TestInvalid(t *testing.T) {
	src := fixture(t)
	for _, args := range [][]string{
		{"wrap", src, "inc", "inc"},
		{"wrap", src, "missing", "newName"},
		{"wrap", src, "inc", "bad-name"},
		{"wrap", "-mode", "other", src, "inc", "newName"},
		{"wrap", "-mode", "guard", "-before", "say 1;", src, "inc", "other"},
	} {
		if run(args, io.Discard) == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}

func TestGeneratedExtensions(t *testing.T) {
	lang, err := exec.LookPath("lang")
	if err != nil {
		t.Skip("lang is not installed")
	}
	src := fixture(t)
	dir := t.TempDir()
	var imports, body strings.Builder
	generate := func(target, name string, flags ...string) {
		t.Helper()
		path := filepath.Join(dir, name+".asm2")
		args := append([]string{"wrap", "-lib", "../../codebase/extensions.asm2", "-o", path}, flags...)
		args = append(args, src, target, name)
		if err := run(args, io.Discard); err != nil {
			t.Fatal(err)
		}
		if err := run(args, io.Discard); !os.IsExist(err) {
			t.Fatalf("overwrite: %v", err)
		}
		fmt.Fprintf(&imports, "import %q;\n", name+".asm2")
	}
	body.WriteString("var n, 0;\n")
	for _, target := range []string{"inc", "block", "bump"} {
		for _, kind := range []string{"macro", "defmacro", "keyword"} {
			name := target + "As" + kind
			generate(target, name, "-kind", kind, "-before", "add n, 10;", "-after", "add n, 100;")
			arg := "n"
			if target == "block" {
				arg = "(add n, 1;)"
			}
			if kind == "keyword" && target != "block" {
				fmt.Fprintf(&body, "%s %s;\n", name, arg)
			} else {
				fmt.Fprintf(&body, "%s!(%s);\n", name, arg)
			}
		}
	}
	generate("ping", "logPing", "-mode", "trace")
	generate("inc", "safeInc", "-mode", "guard")
	generate("bump", "timeBump", "-mode", "time")
	body.WriteString("logPing; safeInc!(FALSE, n); safeInc!(TRUE, n); timeBump n; say n;\n")
	entry := filepath.Join(dir, "demo.asm2")
	if err := os.WriteFile(entry, []byte(imports.String()+body.String()), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(lang, "run", entry).CombinedOutput()
	if err != nil || !strings.HasPrefix(string(out), "BEGIN logPing\npong\nEND logPing\ntimeBump ") || !strings.HasSuffix(string(out), "\n1001\n") {
		t.Fatalf("%v: %s", err, out)
	}
}
