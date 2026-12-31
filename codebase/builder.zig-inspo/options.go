package builder

import (
	"fmt"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

func (b *Build) Option(name, fallback, description string) string {
	if _, exists := b.options[name]; exists || name == "" {
		b.fail("invalid or duplicate option %q", name)
	}
	b.options[name] = fmt.Sprintf("%s (default %s)", description, fallback)
	if v, ok := b.values[name]; ok {
		return v
	}
	return fallback
}

func (b *Build) BoolOption(name string, fallback bool, description string) bool {
	v := b.Option(name, strconv.FormatBool(fallback), description)
	if v != "true" && v != "false" {
		b.fail("-D%s expects true or false", name)
	}
	return v == "true"
}
func (b *Build) Target() string   { return b.target }
func (b *Build) Optimize() string { return b.optimize }
func (b *Build) Prefix() string   { return b.prefix }
func host() string                { return runtime.GOOS + "/" + runtime.GOARCH }

func (b *Build) parse(args []string) error {
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		switch {
		case arg == "--":
			b.runArgs = args
			args = nil
		case arg == "--prefix" || arg == "-p":
			if len(args) == 0 || args[0] == "" {
				return fmt.Errorf("%s requires a directory", arg)
			}
			b.prefix, args = args[0], args[1:]
		case arg == "--help" || arg == "--list" || arg == "-h":
			b.help = true
		case arg == "--no-cache":
			b.noCache = true
		case arg == "--rebuild":
			b.refresh = true
		case arg == "--cache-dir":
			if len(args) == 0 || args[0] == "" {
				return fmt.Errorf("--cache-dir requires a directory")
			}
			b.cacheDir, args = args[0], args[1:]
		case arg == "--plan":
			b.preview = true
		case strings.HasPrefix(arg, "-D"):
			key, value, hasValue := strings.Cut(arg[2:], "=")
			if key == "" {
				return fmt.Errorf("expected -Dname=value")
			}
			if !hasValue {
				value = "true"
			}
			b.values[key] = value
		case strings.HasPrefix(arg, "-"):
			return fmt.Errorf("unknown flag %q", arg)
		default:
			b.targets = append(b.targets, arg)
		}
	}
	if len(b.targets) == 0 {
		b.targets = []string{"install"}
	}
	b.target = b.Option("target", host(), "Go OS/architecture")
	osName, arch, ok := strings.Cut(b.target, "/")
	if !ok || osName == "" || arch == "" || strings.Contains(arch, "/") {
		return fmt.Errorf("expected -Dtarget=os/arch")
	}
	b.optimize = b.Option("optimize", "Default", "Default, Debug or ReleaseSmall")
	switch b.optimize {
	case "Default", "Debug", "ReleaseSmall":
	default:
		return fmt.Errorf("unknown optimization mode %q", b.optimize)
	}
	return nil
}
func (b *Build) printHelp() {
	fmt.Fprintln(b.out, "[steps...] [--plan] [--prefix DIR] [--cache-dir DIR] [--no-cache | --rebuild] [-Dname=value] [-- program arguments]")
	for _, s := range b.steps {
		fmt.Fprintf(b.out, "  %-18s %s\n", s.name, s.description)
	}
	keys := make([]string, 0, len(b.options))
	for key := range b.options {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(b.out, "  -D%-16s %s\n", key, b.options[key])
	}
}
