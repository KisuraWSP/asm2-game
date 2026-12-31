// Package buildsys runs target graphs declared in asm2.
package buildsys

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type Plan struct {
	root    string
	names   []string
	actions map[string]func()
	deps    map[string][]string
	invalid error
	out     io.Writer
}

func New(root string) *Plan {
	return &Plan{root: root, actions: make(map[string]func()), deps: make(map[string][]string), out: os.Stdout}
}

func (p *Plan) Target(name string, action func()) {
	if p.invalid != nil {
		return
	}
	if name == "" || strings.HasPrefix(name, "-") || action == nil {
		p.invalid = fmt.Errorf("invalid target %q", name)
		return
	}
	if _, exists := p.actions[name]; exists {
		p.invalid = fmt.Errorf("duplicate target %q", name)
		return
	}
	p.names = append(p.names, name)
	p.actions[name] = action
}

func (p *Plan) Depends(name string, prerequisites ...string) {
	p.deps[name] = append(p.deps[name], prerequisites...)
}

// Resolve every requested target before running any action.
func (p *Plan) resolve(names []string) ([]string, error) {
	if p.invalid != nil {
		return nil, p.invalid
	}
	for name := range p.deps {
		if p.actions[name] == nil {
			return nil, fmt.Errorf("dependencies declared for unknown target %q", name)
		}
	}
	var order, stack []string
	done := map[string]bool{}
	var visit func(string) error
	visit = func(name string) error {
		if done[name] {
			return nil
		}
		if p.actions[name] == nil {
			return fmt.Errorf("unknown target %q (available: %s)", name, strings.Join(p.names, ", "))
		}
		if i := slices.Index(stack, name); i >= 0 {
			return fmt.Errorf("dependency cycle: %s", strings.Join(append(stack[i:], name), " -> "))
		}
		stack = append(stack, name)
		for _, dep := range p.deps[name] {
			if err := visit(dep); err != nil {
				return err
			}
		}
		stack = stack[:len(stack)-1]
		done[name] = true
		order = append(order, name)
		return nil
	}
	for _, name := range names {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func (p *Plan) Execute(defaultName string) error { return p.execute(defaultName, os.Args[1:]) }

func (p *Plan) execute(defaultName string, args []string) error {
	if p.invalid != nil {
		return p.invalid
	}
	if p.actions[defaultName] == nil {
		return fmt.Errorf("unknown default target %q", defaultName)
	}
	if len(args) == 1 && args[0] == "--list" {
		if _, err := p.resolve(p.names); err != nil {
			return err
		}
		for _, name := range p.names {
			label := name
			if name == defaultName {
				label += " (default)"
			}
			if len(p.deps[name]) > 0 {
				label += " <- " + strings.Join(p.deps[name], ", ")
			}
			fmt.Fprintln(p.out, label)
		}
		return nil
	}
	preview := len(args) > 0 && args[0] == "--plan"
	if preview {
		args = args[1:]
	}
	if len(args) == 0 {
		args = []string{defaultName}
	}
	order, err := p.resolve(args)
	if err != nil {
		return err
	}
	for _, name := range order {
		if preview {
			fmt.Fprintln(p.out, name)
			continue
		}
		fmt.Fprintln(p.out, "==>", name)
		if err := invoke(p.actions[name]); err != nil {
			return fmt.Errorf("target %s: %w", name, err)
		}
	}
	return nil
}

// asm2 target bodies are void closures. Stop the current body immediately
// on a failed command, preserving unrelated panics and deferred cleanup.
type failure struct{ err error }

func invoke(action func()) (err error) {
	defer func() {
		if problem := recover(); problem != nil {
			failed, ok := problem.(failure)
			if !ok {
				panic(problem)
			}
			err = failed.err
		}
	}()
	action()
	return nil
}

func (p *Plan) Command(tool string, args ...string) {
	cmd := exec.Command(tool, args...)
	cmd.Dir = p.root
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, p.out, os.Stderr
	if err := cmd.Run(); err != nil {
		panic(failure{fmt.Errorf("%s: %w", tool, err)})
	}
}

func (p *Plan) Lang(args ...string) {
	tool := os.Getenv("ASMX_LANG")
	if tool == "" {
		tool = "lang"
	}
	p.Command(tool, args...)
}

func (p *Plan) Build(source, output string) {
	dir := filepath.Dir(output)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(p.root, dir)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(failure{err})
	}
	p.Lang("build", "-o", output, source)
}
