package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func findBuild(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		script := filepath.Join(dir, "build", "main.asm2")
		info, err := os.Stat(script)
		if err == nil {
			if !info.Mode().IsRegular() {
				return "", fmt.Errorf("not a file: %s", script)
			}
			return script, nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if dir == parent {
			return "", fmt.Errorf("no build/main.asm2 found above %s (use -f FILE)", start)
		}
		dir = parent
	}
}

func runBuild(args []string, out io.Writer) error {
	var script string
	var err error
	if len(args) > 0 && args[0] == "-f" {
		if len(args) < 2 {
			return fmt.Errorf("expected build script after -f")
		}
		script, err = filepath.Abs(args[1])
		args = args[2:]
	} else {
		script, err = findBuild(".")
	}
	if err != nil {
		return err
	}
	tool := os.Getenv("ASMX_LANG")
	if tool == "" {
		tool = "lang"
	}
	cmd := exec.Command(tool, append([]string{"run", script, "--"}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, os.Stderr
	return cmd.Run()
}
