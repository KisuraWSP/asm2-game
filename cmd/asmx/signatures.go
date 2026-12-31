package main

import (
	"fmt"
	"os"
	"strings"
	"text/scanner"
)

type signature struct {
	kind, name string
	params     []string
}

func isKind(name string) bool { return name == "macro" || name == "defmacro" || name == "keyword" }

// Scan signatures only. lang remains responsible for compiling macro bodies.
func signatures(path string) ([]signature, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s scanner.Scanner
	s.Init(strings.NewReader(string(data)))
	s.Filename = path
	s.Mode = scanner.GoTokens &^ scanner.ScanChars
	s.Error = func(s *scanner.Scanner, msg string) {
		if err == nil {
			err = fmt.Errorf("%s: %s", s.Pos(), msg)
		}
	}
	var result []signature
	depth := 0
	for token := s.Scan(); token != scanner.EOF; token = s.Scan() {
		if err != nil {
			return nil, err
		}
		// The Go scanner sees the first two quotes of inline Go as "".
		if token == scanner.String && s.TokenText() == `""` && s.Peek() == '"' {
			s.Next()
			quotes := 0
			for quotes < 3 {
				switch s.Next() {
				case scanner.EOF:
					return nil, fmt.Errorf("%s: unterminated inline Go", s.Position)
				case '"':
					quotes++
				default:
					quotes = 0
				}
			}
			continue
		}
		switch token {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		}
		if depth != 0 || token != scanner.Ident || !isKind(s.TokenText()) {
			continue
		}
		decl := signature{kind: s.TokenText()}
		if s.Scan() != scanner.Ident {
			return nil, fmt.Errorf("%s: expected declaration name", s.Position)
		}
		decl.name = s.TokenText()
		keyword := decl.kind == "keyword"
		if keyword && s.Scan() != ',' {
			return nil, fmt.Errorf("%s: expected comma after keyword name", s.Position)
		}
		if s.Scan() != '[' {
			return nil, fmt.Errorf("%s: expected parameter list", s.Position)
		}
		t := s.Scan()
		if t != ']' {
			for {
				if keyword && t == '%' {
					t = s.Scan()
				} else if keyword {
					return nil, fmt.Errorf("%s: expected %%parameter", s.Position)
				}
				if t != scanner.Ident {
					return nil, fmt.Errorf("%s: expected parameter", s.Position)
				}
				decl.params = append(decl.params, s.TokenText())
				t = s.Scan()
				if t == ']' {
					break
				}
				if t != ',' {
					return nil, fmt.Errorf("%s: expected comma or ]", s.Position)
				}
				t = s.Scan()
			}
		}
		if s.Scan() != '(' {
			return nil, fmt.Errorf("%s: expected declaration body", s.Position)
		}
		depth++
		result = append(result, decl)
	}
	if err != nil {
		return nil, err
	}
	if depth != 0 {
		return nil, fmt.Errorf("%s: unbalanced delimiters", path)
	}
	return result, nil
}
