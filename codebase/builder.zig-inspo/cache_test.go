package builder

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestPersistentCache(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTestFile(t, "data", "original")
	calls := ""
	build := func(b *Build) {
		add := func(name string) *Step {
			s := b.AddAction(name, func() { calls += name; writeTestFile(t, name, "result") })
			s.Cache("v1")
			s.Output(name)
			b.InstallStep().DependOn(s)
			return s
		}
		a := add("a")
		a.Input("data")
		add("b").DependOn(a)
		add("c")
	}
	check := func(want string, args ...string) {
		t.Helper()
		calls = ""
		if err := execute(args, build, io.Discard); err != nil || calls != want {
			t.Fatalf("got %q want %q: %v", calls, want, err)
		}
	}
	check("abc")
	check("")
	writeTestFile(t, "data", "modified")
	check("ab")
	writeTestFile(t, "b", "corrupt")
	check("b")
	if err := os.Remove("a"); err != nil {
		t.Fatal(err)
	}
	check("a")
	check("abc", "--rebuild")
	check("abc", "--no-cache")
	check("")
	check("abc", "-Doptimize=ReleaseSmall")
}

func TestFailedStepNotCached(t *testing.T) {
	t.Chdir(t.TempDir())
	for range 2 {
		err := execute(nil, func(b *Build) {
			s := b.AddAction("bad", func() {})
			s.action = func() error { writeTestFile(t, "partial", "bad"); return errors.New("failed") }
			s.Cache("1")
			s.Output("partial")
			b.InstallStep().DependOn(s)
		}, io.Discard)
		if err == nil {
			t.Fatal("failed action was reused")
		}
	}
}

func TestExecutableCache(t *testing.T) {
	if _, err := exec.LookPath(lang()); err != nil {
		t.Skip("lang unavailable")
	}
	t.Chdir(t.TempDir())
	writeTestFile(t, "main.asm2", "import \"dep.asm2\"; show!();")
	writeTestFile(t, "dep.asm2", "macro show[] (say 1;)")
	build := func(b *Build) {
		a := b.AddExecutable("demo", "main.asm2")
		b.InstallArtifact(a)
	}
	check := func(compile, install bool) {
		t.Helper()
		var out bytes.Buffer
		if err := execute(nil, build, &out); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out.String(), "[cached] compile") != compile || strings.Contains(out.String(), "[cached] install") != install {
			t.Fatal(out.String())
		}
	}
	check(false, false)
	check(true, true)
	writeTestFile(t, "unrelated.asm2", "say 5;")
	check(true, true)
	files, _ := filepath.Glob("zig-out/bin/*")
	if len(files) != 1 {
		t.Fatal(files)
	}
	writeTestFile(t, files[0], "damaged")
	check(true, false)
	writeTestFile(t, "dep.asm2", "macro show[] (say 2;)")
	check(false, false)
	result, err := exec.Command(files[0]).CombinedOutput()
	if err != nil || strings.TrimSpace(string(result)) != "2" {
		t.Fatal(string(result), err)
	}
	for _, pattern := range []string{".zig-inspo-cache/*/step.aon", ".zig-inspo-cache/*/bin/*"} {
		paths, _ := filepath.Glob(pattern)
		for _, path := range paths {
			writeTestFile(t, path, "corrupt")
		}
		var out bytes.Buffer
		if err := execute(nil, build, &out); err != nil || strings.Contains(out.String(), "[cached] compile") {
			t.Fatal(out.String(), err)
		}
	}
}
