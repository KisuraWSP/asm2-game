// Command asmx runs asm2 builds and generates editable macro extensions.
package main

import (
	"flag"
	"fmt"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const help = `asmx build [-f FILE] [--list | --plan] [TARGET ...]
asmx list FILE.asm2
asmx wrap [flags] FILE.asm2 TARGET NEW_NAME

Build runs the nearest build/main.asm2 with lang. Use --list to show
targets or --plan to preview dependency order. Only run trusted projects.

List reads declarations in the named file. Wrap prints an importable
extension or creates a new file with -o. Run from the project root.
  -kind macro|defmacro|keyword   default is the target's kind
  -mode around|trace|time|guard  guard adds an enabled argument first
  -before 'instructions;'        around mode only
  -after 'instructions;'         around mode only
  -lib PATH                      default codebase/extensions.asm2
  -o PATH                        create a new .asm2 file
`

type options struct{ kind, mode, before, after, lib, out string }

func (d signature) header() string {
	if d.kind == "keyword" {
		params := make([]string, len(d.params))
		for i, p := range d.params {
			params[i] = "%" + p
		}
		return "keyword " + d.name + ", [" + strings.Join(params, ", ") + "]"
	}
	return d.kind + " " + d.name + "[" + strings.Join(d.params, ", ") + "]"
}

func reference(kind, p string) string {
	switch kind {
	case "keyword":
		return "%" + p
	case "defmacro":
		return "(unquote " + p + ")"
	default:
		return "$" + p
	}
}

func block(code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return "()"
	}
	return "(\n        " + strings.ReplaceAll(code, "\n", "\n        ") + "\n    )"
}

func wrapper(src signature, name string, o options) (string, error) {
	dst := src
	dst.name = name
	if o.kind != "" {
		dst.kind = o.kind
	}
	if !isKind(dst.kind) {
		return "", fmt.Errorf("unknown kind %q", dst.kind)
	}
	args := make([]string, len(src.params))
	for i, p := range src.params {
		args[i] = reference(dst.kind, p)
	}
	forward := src.name + ", (" + strings.Join(args, ", ") + ")"
	if o.mode != "around" && (o.before != "" || o.after != "") {
		return "", fmt.Errorf("hooks require -mode around")
	}
	var body string
	switch o.mode {
	case "around":
		body = fmt.Sprintf("extend!(%s, %s, %s);", forward, block(o.before), block(o.after))
	case "trace", "time":
		helper := "traced"
		if o.mode == "time" {
			helper = "timed"
		}
		body = fmt.Sprintf("%s!(%s, %q);", helper, forward, name)
	case "guard":
		if slices.Contains(src.params, "enabled") {
			return "", fmt.Errorf("target already has an enabled parameter")
		}
		dst.params = append([]string{"enabled"}, src.params...)
		body = fmt.Sprintf("guarded!(%s, %s, ());", forward, reference(dst.kind, "enabled"))
	default:
		return "", fmt.Errorf("unknown mode %q", o.mode)
	}
	if dst.kind == "defmacro" {
		body = "quasiquote " + body
	}
	return fmt.Sprintf("%s (\n    %s\n)\n", dst.header(), body), nil
}

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, err := io.WriteString(stdout, help)
		return err
	}
	var o options
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.kind, "kind", "", "")
	fs.StringVar(&o.mode, "mode", "around", "")
	fs.StringVar(&o.before, "before", "", "")
	fs.StringVar(&o.after, "after", "", "")
	fs.StringVar(&o.lib, "lib", "codebase/extensions.asm2", "")
	fs.StringVar(&o.out, "o", "", "")
	if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
		_, err := io.WriteString(stdout, help)
		return err
	}
	switch args[0] {
	case "build":
		return runBuild(args[1:], stdout)
	case "list":
		if len(args) != 2 {
			return fmt.Errorf("usage: asmx list FILE.asm2")
		}
		defs, err := signatures(args[1])
		if err != nil {
			return err
		}
		for _, d := range defs {
			if _, err := fmt.Fprintln(stdout, d.header()); err != nil {
				return err
			}
		}
		return nil
	case "wrap":
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 3 {
			return fmt.Errorf("usage: asmx wrap [flags] FILE.asm2 TARGET NEW_NAME")
		}
	default:
		return fmt.Errorf("unknown command %q (see asmx help)", args[0])
	}
	source, target, name := fs.Arg(0), fs.Arg(1), fs.Arg(2)
	if !token.IsIdentifier(name) || name == "_" || isKind(name) {
		return fmt.Errorf("invalid wrapper name %q", name)
	}
	helpers, err := signatures(o.lib)
	if err != nil {
		return err
	}
	for _, h := range helpers {
		if h.name == name {
			return fmt.Errorf("%s already declares %s", o.lib, name)
		}
	}
	defs, err := signatures(source)
	if err != nil {
		return err
	}
	var src signature
	for _, d := range defs {
		if d.name == name {
			return fmt.Errorf("%s already declares %s", source, name)
		}
		if d.name == target {
			src = d
		}
	}
	if src.name == "" {
		return fmt.Errorf("%s does not declare %s", source, target)
	}
	body, err := wrapper(src, name, o)
	if err != nil {
		return err
	}
	dir, err := filepath.Abs(filepath.Dir(o.out))
	if err != nil {
		return err
	}
	var output strings.Builder
	for _, file := range []string{o.lib, source} {
		if filepath.Ext(file) != ".asm2" {
			return fmt.Errorf("expected an .asm2 file: %s", file)
		}
		if _, err := os.Stat(file); err != nil {
			return err
		}
		abs, err := filepath.Abs(file)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, abs)
		if err != nil {
			return err
		}
		fmt.Fprintf(&output, "import %q;\n", filepath.ToSlash(rel))
	}
	output.WriteString("\n" + body)
	if o.out == "" {
		_, err = io.WriteString(stdout, output.String())
		return err
	}
	if filepath.Ext(o.out) != ".asm2" {
		return fmt.Errorf("-o requires an .asm2 filename")
	}
	f, err := os.OpenFile(o.out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(output.String())
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "asmx:", err)
		os.Exit(1)
	}
}
