package builder

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Artifact struct {
	step                                *Step
	filename, source, generated, cached string
}

func (a *Artifact) Step() *Step { return a.step }
func (a *Artifact) path() string {
	if a.cached != "" {
		return a.cached
	}
	return filepath.Join(a.step.owner.tmp, a.filename)
}

func lang() string {
	if tool := os.Getenv("ASMX_LANG"); tool != "" {
		return tool
	}
	return "lang"
}

func (b *Build) command(tool string, args ...string) *exec.Cmd {
	cmd := exec.Command(tool, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, b.out, os.Stderr
	return cmd
}

func (b *Build) AddExecutable(name, source string) *Artifact {
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		b.fail("invalid executable name %q", name)
	}
	if strings.HasPrefix(b.target, "windows/") && !strings.HasSuffix(name, ".exe") {
		name += ".exe"
	}
	if _, exists := b.names[name]; exists {
		b.fail("duplicate executable %q", name)
	}
	b.names[name] = source
	a := &Artifact{filename: name, source: source}
	a.step = b.node("compile "+name+" ("+b.target+", "+b.optimize+")", func() error {
		flags := append([]string{"build", "-o", a.path()}, b.flags()...)
		return b.goCommand(append(flags, a.generated)...).Run()
	})
	a.step.compile = a
	return a
}

func (b *Build) AddRunArtifact(a *Artifact) *Step {
	s := b.node("run "+a.filename, func() error {
		if b.target != host() {
			return fmt.Errorf("cannot run %s on %s", b.target, host())
		}
		return b.command(a.path(), b.runArgs...).Run()
	})
	s.DependOn(a.step)
	return s
}

func (b *Build) InstallArtifact(a *Artifact) *Step {
	s := b.installFile(a.path, filepath.Join("bin", a.filename))
	s.DependOn(a.step)
	return s
}

func (b *Build) InstallFile(source, destination string) *Step {
	return b.installFile(func() string { return source }, destination)
}

func (b *Build) installFile(source func() string, destination string) *Step {
	if !filepath.IsLocal(destination) || filepath.Clean(destination) == "." {
		b.fail("expected prefix-relative install path, got %q", destination)
	}
	path := filepath.Join(b.prefix, destination)
	if b.installed == nil {
		b.installed = make(map[string]bool)
	}
	if b.installed[path] {
		b.fail("duplicate install destination %q", path)
	}
	b.installed[path] = true
	s := b.node("install "+path, func() error {
		return copyFile(source(), path)
	})
	s.installSource = source
	s.outputs = []string{path}
	b.install.DependOn(s)
	return s
}

func (b *Build) AddTest(source string) *Step {
	return b.node("test "+source, func() error { return b.command(lang(), "run", source).Run() })
}
func (b *Build) AddSystemCommand(tool string, args ...string) *Step {
	s := b.node(strings.Join(append([]string{tool}, args...), " "), func() error { return b.command(tool, args...).Run() })
	s.custom = true
	return s
}

func copyFile(src, path string) error {
	input, err := os.Open(src)
	if err != nil {
		return err
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".install-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, input)
	if err == nil {
		err = tmp.Chmod(info.Mode().Perm())
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}
func (b *Build) flags() []string {
	switch b.optimize {
	case "Debug":
		return []string{"-gcflags=all=-N -l"}
	case "ReleaseSmall":
		return []string{"-trimpath", "-ldflags=-s -w"}
	}
	return nil
}
func (b *Build) goCommand(args ...string) *exec.Cmd {
	cmd := b.command("go", args...)
	targetOS, arch, _ := strings.Cut(b.target, "/")
	cmd.Env = append(os.Environ(), "GOOS="+targetOS, "GOARCH="+arch)
	return cmd
}
