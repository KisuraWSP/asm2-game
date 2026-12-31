package builder

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Cache opts a deterministic custom action into caching. Bump version when
// its implementation or non-file inputs change.
func (s *Step) Cache(version string) {
	if version == "" || !s.custom {
		s.owner.fail("invalid cache version or action for %q", s.name)
	}
	s.version = version
}
func (s *Step) Input(path string)  { s.inputs = append(s.inputs, path) }
func (s *Step) Output(path string) { s.outputs = append(s.outputs, path) }

func digest(parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		fmt.Fprintf(h, "%d:", len(part))
		io.WriteString(h, part)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Include permissions so a non-executable copy is not a valid binary hit.
func fileDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("expected regular file: %s", path)
	}
	h := sha256.New()
	fmt.Fprintf(h, "%o:", info.Mode().Perm())
	if _, err := io.Copy(h, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func filesDigest(paths []string) (string, error) {
	var parts []string
	for _, path := range paths {
		sum, err := fileDigest(path)
		if err != nil {
			return "", err
		}
		parts = append(parts, path, sum)
	}
	return digest(parts...), nil
}

// Let lang resolve asm2 imports and expand macros. Hash the exact Go source
// that will be compiled, plus Go build IDs for its entire import graph.
func (b *Build) prepare(a *Artifact) (string, error) {
	dir, err := os.MkdirTemp(b.tmp, "sources-*")
	if err != nil {
		return "", err
	}
	a.generated = filepath.Join(dir, "main.go")
	var src bytes.Buffer
	cmd := b.command(lang(), "transpile", a.source)
	cmd.Stdout = &src
	if err := cmd.Run(); err != nil {
		return "", err
	}
	if err := os.WriteFile(a.generated, src.Bytes(), 0600); err != nil {
		return "", err
	}
	if b.noCache {
		return "", nil
	}

	f, err := parser.ParseFile(token.NewFileSet(), a.generated, src.Bytes(), parser.ImportsOnly)
	if err != nil {
		return "", err
	}
	args := []string{"list", "-deps", "-export", "-f", "{{.ImportPath}} {{.BuildID}}"}
	args = append(args, b.flags()...)
	args = append(args, "runtime")
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return "", err
		}
		if path != "C" && path != "runtime" {
			args = append(args, path)
		}
	}
	var ids bytes.Buffer
	list := b.goCommand(args...)
	list.Stdout = &ids
	if err := list.Run(); err != nil {
		return "", err
	}
	env := b.goCommand("env", "GOVERSION", "GOFLAGS", "CGO_ENABLED", "GOEXPERIMENT", "GOAMD64", "GOARM64", "GOARM", "GOWASM", "CC", "CGO_CFLAGS", "CGO_LDFLAGS")
	env.Stdout = &ids
	if err := env.Run(); err != nil {
		return "", err
	}
	return digest(a.source, src.String(), ids.String()), nil
}

// AON records are checked against freshly computed values. Never interpret
// a path or command from cache metadata.
func record(key, outputs string) string {
	return fmt.Sprintf(".{ .key = %q, .outputs = %q }\n", key, outputs)
}
func saveRecord(path, data string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".step-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func (b *Build) runStep(s *Step) (bool, error) {
	var deps []string
	for _, dep := range s.deps {
		deps = append(deps, dep.fingerprint)
	}
	s.fingerprint = digest(deps...)
	run := func() error {
		fmt.Fprintln(b.out, "==>", s.name)
		if s.action == nil {
			return nil
		}
		return s.action()
	}
	if s.installSource != nil {
		src, err := fileDigest(s.installSource())
		if err != nil {
			return false, err
		}
		s.fingerprint = digest(s.fingerprint, src, s.outputs[0])
		if !b.noCache && !b.refresh {
			dst, err := fileDigest(s.outputs[0])
			if err == nil && src == dst {
				return true, nil
			}
		}
		return false, run()
	}
	var code string
	var err error
	if s.compile != nil {
		code, err = b.prepare(s.compile)
		if err != nil {
			return false, err
		}
	}
	if b.noCache || (s.compile == nil && s.version == "") {
		return false, run()
	}
	if s.custom && len(s.outputs) == 0 {
		return false, fmt.Errorf("cached custom step requires at least one Output")
	}
	inputs, err := filesDigest(s.inputs)
	if err != nil {
		return false, err
	}
	key := digest("builder-v1", s.name, s.version, b.target, b.optimize, s.fingerprint, code, inputs, strings.Join(s.outputs, "\x00"))
	dir := filepath.Join(b.cacheDir, key)
	meta := filepath.Join(dir, "step.aon")
	outputs := s.outputs
	var binary string
	if s.compile != nil {
		binary = filepath.Join(dir, "bin", s.compile.filename)
		outputs = []string{binary}
	}
	if !b.refresh {
		if data, err := os.ReadFile(meta); err == nil {
			sum, err := filesDigest(outputs)
			if err == nil && string(data) == record(key, sum) {
				s.fingerprint = digest(key, sum)
				if s.compile != nil {
					s.compile.cached = binary
				}
				return true, nil
			}
		}
	}
	if err := run(); err != nil {
		return false, err
	}
	if s.compile != nil {
		if err := copyFile(s.compile.path(), binary); err != nil {
			return false, err
		}
	}
	sum, err := filesDigest(outputs)
	if err != nil {
		return false, err
	}
	s.fingerprint = digest(key, sum)
	return false, saveRecord(meta, record(key, sum))
}
