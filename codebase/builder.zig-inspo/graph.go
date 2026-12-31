// Package builder implements a project-local build graph for asm2.
package builder

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

type Step struct {
	custom               bool
	inputs, outputs      []string
	version, fingerprint string
	compile              *Artifact
	installSource        func() string
	owner                *Build
	name, description    string
	deps                 []*Step
	action               func() error
}

func (s *Step) DependOn(dep *Step) {
	if dep == nil || dep.owner != s.owner {
		s.owner.fail("invalid dependency on %s", s.name)
		return
	}
	s.deps = append(s.deps, dep)
}

type Build struct {
	cacheDir                      string
	noCache, refresh              bool
	installed                     map[string]bool
	public                        map[string]*Step
	steps                         []*Step
	install                       *Step
	names, options                map[string]string
	values                        map[string]string
	targets, runArgs              []string
	prefix, tmp, target, optimize string
	preview, help                 bool
	err                           error
	out                           io.Writer
}

func (b *Build) fail(format string, a ...any) {
	if b.err == nil {
		b.err = fmt.Errorf(format, a...)
	}
}

func (b *Build) node(name string, action func() error) *Step {
	return &Step{owner: b, name: name, action: action}
}

// Step publishes a named entry point. Other nodes are private dependencies.
func (b *Build) Step(name, description string) *Step {
	if name == "" || strings.HasPrefix(name, "-") || b.public[name] != nil {
		b.fail("invalid or duplicate step %q", name)
	}
	s := b.node(name, nil)
	s.description = description
	b.steps = append(b.steps, s)
	b.public[name] = s
	return s
}

func (b *Build) InstallStep() *Step { return b.install }

func (b *Build) resolve() ([]*Step, error) {
	var order, stack []*Step
	done := map[*Step]bool{}
	var visit func(*Step) error
	visit = func(s *Step) error {
		if done[s] {
			return nil
		}
		if i := slices.Index(stack, s); i >= 0 {
			var path []string
			for _, p := range stack[i:] {
				path = append(path, p.name)
			}
			return fmt.Errorf("dependency cycle: %s", strings.Join(append(path, s.name), " -> "))
		}
		stack = append(stack, s)
		for _, dep := range s.deps {
			if err := visit(dep); err != nil {
				return err
			}
		}
		stack = stack[:len(stack)-1]
		done[s] = true
		order = append(order, s)
		return nil
	}
	for _, name := range b.targets {
		s := b.public[name]
		if s == nil {
			return nil, fmt.Errorf("unknown step %q (use --help)", name)
		}
		if err := visit(s); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func Execute(configure func(*Build)) error { return execute(os.Args[1:], configure, os.Stdout) }

func execute(args []string, configure func(*Build), out io.Writer) error {
	b := &Build{cacheDir: ".zig-inspo-cache", public: map[string]*Step{}, names: map[string]string{}, options: map[string]string{}, values: map[string]string{}, prefix: "zig-out", out: out}
	b.install = b.Step("install", "Build and install selected artifacts (default)")
	if err := b.parse(args); err != nil {
		return err
	}
	configure(b)
	if b.err != nil {
		return b.err
	}
	for name := range b.values {
		if _, ok := b.options[name]; !ok {
			return fmt.Errorf("unknown option -D%s (use --help)", name)
		}
	}
	if b.help {
		b.printHelp()
		return nil
	}
	order, err := b.resolve()
	if err != nil {
		return err
	}
	if b.preview {
		for _, s := range order {
			fmt.Fprintln(out, s.name)
		}
		return nil
	}
	b.tmp, err = os.MkdirTemp("", "asm2-zig-inspo-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(b.tmp)
	for _, s := range order {
		hit, err := b.runStep(s)
		if err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
		if hit {
			fmt.Fprintln(out, "[cached]", s.name)
		}
	}
	return nil
}

// AddAction defers custom asm2 work until its step is needed.
func (b *Build) AddAction(label string, action func()) *Step {
	s := b.node(label, func() error { action(); return nil })
	s.custom = true
	return s
}
