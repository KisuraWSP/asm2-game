package buildsys

import (
	"bytes"
	"strings"
	"testing"
)

func TestGraph(t *testing.T) {
	p := New(t.TempDir())
	var output bytes.Buffer
	p.out = &output
	var ran []string
	for _, name := range []string{"package", "app", "assets", "generate"} {
		p.Target(name, func() { ran = append(ran, name) })
	}
	p.Depends("package", "assets", "app")
	p.Depends("assets", "generate")
	p.Depends("app", "generate")
	for _, arg := range []string{"--list", "--plan"} {
		output.Reset()
		if err := p.execute("package", []string{arg}); err != nil {
			t.Fatal(err)
		}
		if len(ran) != 0 {
			t.Fatal("preview ran a target")
		}
		if arg == "--plan" && output.String() != "generate\nassets\napp\npackage\n" {
			t.Fatal(output.String())
		}
	}
	if err := p.execute("package", []string{"package", "app"}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(ran, ",") != "generate,assets,app,package" {
		t.Fatal(ran)
	}
}

func TestInvalidGraphs(t *testing.T) {
	for _, problem := range []string{"duplicate", "cycle", "unknown"} {
		t.Run(problem, func(t *testing.T) {
			p := New(".")
			fail := func() { t.Fatal("action ran before validation") }
			p.Target("first", fail)
			p.Target("last", fail)
			switch problem {
			case "duplicate":
				p.Target("first", fail)
			case "cycle":
				p.Depends("last", "first")
				p.Depends("first", "last")
			case "unknown":
				p.Depends("last", "missing")
			}
			err := p.execute("first", []string{"first", "last"})
			if err == nil || !strings.Contains(err.Error(), problem) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestFailedCommandStopsGraph(t *testing.T) {
	p := New(t.TempDir())
	p.Target("fail", func() {
		p.Command("asmx-nonexistent-example-tool")
		t.Fatal("continued after failed command")
	})
	p.Target("default", func() { t.Fatal("dependent ran") })
	p.Depends("default", "fail")
	if err := p.execute("default", nil); err == nil || !strings.Contains(err.Error(), "target fail:") {
		t.Fatal(err)
	}
}
