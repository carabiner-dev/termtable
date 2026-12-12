// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package termtable_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// sampleImports are the packages a sample may use without importing
// them: the import is added when the sample names the package.
var sampleImports = map[string]string{
	"bytes.":     "bytes",
	"errors.":    "errors",
	"fmt.":       "fmt",
	"io.":        "io",
	"os.":        "os",
	"strings.":   "strings",
	"termtable.": "github.com/carabiner-dev/termtable",
	"color.":     "github.com/fatih/color",
}

// A sample is a Go block followed by a block with no language: the
// output it prints. Nothing but blank lines may come between them,
// or a line reading "Output:".
var sampleRE = regexp.MustCompile("(?s)```go\n(.*?)```\n\\s*(?:Output:\n\\s*)?```\n(.*?)```")

type docSample struct {
	name string // file and line of the Go block
	code string
	want string
}

// docSamples returns the samples of the README and of every page
// under examples/. The pages under docs/ are not read: most of their
// snippets are fragments of a table built over several steps.
func docSamples(t *testing.T) []docSample {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("examples", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, "README.md")

	var samples []docSample
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, m := range sampleRE.FindAllStringSubmatchIndex(text, -1) {
			line := 1 + strings.Count(text[:m[0]], "\n")
			samples = append(samples, docSample{
				name: fmt.Sprintf("%s:%d", file, line),
				code: text[m[2]:m[3]],
				want: text[m[4]:m[5]],
			})
		}
	}
	return samples
}

// sampleProgram turns a snippet into a program. A snippet that is a
// whole file is used as it is. Otherwise its statements become the
// body of main, with its import block replaced by the imports it
// needs and its type and method declarations moved to the top level.
func sampleProgram(code string) string {
	if strings.Contains(code, "package main") {
		return code
	}
	var decls, body []string
	lines := strings.Split(code, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.HasPrefix(line, "import ("):
			for i < len(lines) && lines[i] != ")" {
				i++
			}
		case strings.HasPrefix(line, "import "):
		case strings.HasPrefix(line, "type "), strings.HasPrefix(line, "func "):
			block := []string{line}
			if strings.HasSuffix(line, "{") {
				for i++; i < len(lines); i++ {
					block = append(block, lines[i])
					if lines[i] == "}" {
						break
					}
				}
			}
			decls = append(decls, strings.Join(block, "\n"), "")
		default:
			body = append(body, "\t"+line)
		}
	}

	var b strings.Builder
	b.WriteString("package main\n\nimport (\n")
	for use, pkg := range sampleImports {
		if strings.Contains(code, use) {
			fmt.Fprintf(&b, "\t%q\n", pkg)
		}
	}
	b.WriteString(")\n\n")
	b.WriteString(strings.Join(decls, "\n"))
	b.WriteString("\nfunc main() {\n")
	b.WriteString(strings.Join(body, "\n"))
	b.WriteString("\n}\n")
	return b.String()
}

// sampleEnv is the environment samples run in: no colour, no screen
// and no terminal to detect the emoji width of, so that the output
// does not depend on where the tests run.
func sampleEnv() []string {
	drop := map[string]bool{
		"COLUMNS": true, "TERM": true, "TERM_PROGRAM": true, "WT_SESSION": true,
		"VTE_VERSION": true, "TERMTABLE_EMOJI_WIDTH": true, "NO_COLOR": true,
	}
	var env []string
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); !drop[name] {
			env = append(env, kv)
		}
	}
	return append(env, "NO_COLOR=1", "TERM=dumb")
}

// sampleLines splits output into lines for comparison. Blank lines
// around it are not significant, and neither are spaces at the end of
// a line: editors strip them from the pages.
func sampleLines(s string) []string {
	lines := strings.Split(strings.Trim(s, "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return lines
}

// TestDocSamples builds and runs the samples of the README and of
// the examples, and compares what they print with the output shown
// under them, so the pages cannot drift from the library.
//
// A sample must be complete: statements that build a table and print
// it. A snippet with text between it and its output is not taken for
// one: that is how a page shows a fragment, or an output that depends
// on the terminal.
func TestDocSamples(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program per sample")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("the go tool is not in PATH")
	}
	samples := docSamples(t)
	if len(samples) == 0 {
		t.Fatal("no samples found")
	}

	// The samples are built together in a module of their own that
	// uses this checkout of the library.
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gomod := fmt.Sprintf(
		"module samples\n\ngo 1.26.0\n\nrequire github.com/carabiner-dev/termtable v0.0.0\n\nreplace github.com/carabiner-dev/termtable => %s\n",
		root,
	)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o600); err != nil {
		t.Fatal(err)
	}
	if sum, err := os.ReadFile("go.sum"); err == nil {
		if err := os.WriteFile(filepath.Join(dir, "go.sum"), sum, 0o600); err != nil { //nolint:gosec // a file of the test's own directory
			t.Fatal(err)
		}
	}
	for i, s := range samples {
		pkg := filepath.Join(dir, fmt.Sprintf("s%02d", i))
		if err := os.Mkdir(pkg, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkg, "main.go"), []byte(sampleProgram(s.code)), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	env := append(sampleEnv(), "GOWORK=off", "GOFLAGS=-mod=mod")
	bin := filepath.Join(dir, "bin")
	build := exec.CommandContext(t.Context(), goTool, "build", "-o", bin+string(filepath.Separator), "./...") //nolint:gosec // the go tool, on the samples of this repository
	build.Dir = dir
	build.Env = env
	if out, err := build.CombinedOutput(); err != nil {
		// Name the page of each sample that does not compile.
		msg := string(out)
		for i, s := range samples {
			msg = strings.ReplaceAll(msg, fmt.Sprintf("s%02d%cmain.go", i, filepath.Separator), s.name+" → main.go")
		}
		t.Fatalf("building the samples: %v\n%s", err, msg)
	}

	for i, s := range samples {
		t.Run(s.name, func(t *testing.T) {
			run := exec.CommandContext(t.Context(), filepath.Join(bin, fmt.Sprintf("s%02d", i))) //nolint:gosec // a sample of this repository, just built
			run.Env = env
			out, err := run.CombinedOutput()
			if err != nil {
				t.Fatalf("running the sample: %v\n%s", err, out)
			}
			got, want := sampleLines(string(out)), sampleLines(s.want)
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("the page shows:\n%s\n\nthe sample prints:\n%s",
					strings.Join(want, "\n"), strings.Join(got, "\n"))
			}
		})
	}
}
