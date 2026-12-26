package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/dannyexmakina/fiisa-core"

	subcommand "github.com/dannyexmakina/fiisa-subcommand"
)

type result struct {
	code             int
	out, errorOutput string
}

func run(t *testing.T, args ...string) result {
	t.Helper()
	var out, errorOutput bytes.Buffer
	code := execute(args, "1.2.3", &out, &errorOutput)
	return result{code, out.String(), errorOutput.String()}
}

func TestVersion(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"--version", "foo"}} {
		if r := run(t, args...); r.code != 0 || r.out != "fiisa-subcommand 1.2.3\n" || r.errorOutput != "" {
			t.Errorf("%v: %+v", args, r)
		}
	}
	for _, args := range [][]string{{"new", "--version"}, {"new", "go", "--version", "a"}, {"-v"}} {
		if r := run(t, args...); r.code != fiisa.CodeInvalidFlag {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

func TestHelp(t *testing.T) {
	root := run(t, "--help")
	if root.code != 0 || !strings.Contains(root.out, "Usage:") || root.errorOutput != "" {
		t.Fatalf("%+v", root)
	}
	if strings.Contains(root.out, "\n  help ") || strings.Contains(root.out, "__complete") || strings.Contains(root.out, "completion") {
		t.Fatalf("disabled commands listed: %s", root.out)
	}
	for _, args := range [][]string{{}, {"-h", "x"}} {
		if r := run(t, args...); r.code != 0 || r.out != root.out || r.errorOutput != "" {
			t.Errorf("%v: %+v", args, r)
		}
	}
	newHelp := run(t, "new", "--help")
	if newHelp.code != 0 || !strings.Contains(newHelp.out, "\n  go ") || !strings.Contains(newHelp.out, "\n  pip ") || !strings.Contains(newHelp.out, "\n  npx ") || !strings.Contains(newHelp.out, "\n  cargo ") || newHelp.errorOutput != "" {
		t.Errorf("%+v", newHelp)
	}
	if r := run(t, "new"); r.code != 0 || r.out != newHelp.out || r.errorOutput != "" {
		t.Errorf("%+v", r)
	}
	if r := run(t, "new", "go", "--help"); r.code != 0 || !strings.Contains(r.out, "new go <name>") || !strings.Contains(r.out, "-d, --directory string") {
		t.Errorf("%+v", r)
	}
	if r := run(t, "new", "pip", "--help"); r.code != 0 || !strings.Contains(r.out, "new pip <name>") {
		t.Errorf("%+v", r)
	}
	if r := run(t, "new", "npx", "--help"); r.code != 0 || !strings.Contains(r.out, "new npx <name>") {
		t.Errorf("%+v", r)
	}
	if r := run(t, "new", "cargo", "--help"); r.code != 0 || !strings.Contains(r.out, "new cargo <name>") {
		t.Errorf("%+v", r)
	}
}

func TestUnknownCommand(t *testing.T) {
	usage := run(t, "--help").out
	for _, name := range []string{"__complete", "__completeNoDesc", "help", "completion", "a"} {
		r := run(t, name, "new", "")
		if r.code != fiisa.CodeUnknownCommand || r.out != usage || r.errorOutput != "Error: unknown command: "+name+".\n  - Run `fiisa-subcommand --help` to show usage.\n" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	newUsage := run(t, "new", "--help").out
	r := run(t, "new", "a", "b")
	if r.code != fiisa.CodeUnknownCommand || r.out != newUsage || r.errorOutput != "Error: unknown command: new a.\n  - Run `fiisa-subcommand --help` to show usage.\n" {
		t.Errorf("%+v", r)
	}
}

func TestInvalidFlag(t *testing.T) {
	r := run(t, "new", "go", "--x", "a")
	if r.code != fiisa.CodeInvalidFlag || r.out != "" || r.errorOutput != "Error: invalid flag: unknown flag: --x.\n  - Run `fiisa-subcommand --help` to show usage.\n" {
		t.Errorf("%+v", r)
	}
}

func TestArgumentCount(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"new", "go"}, {"new", "go", "a", "b"}, {"new", "pip"}, {"new", "pip", "a", "b"}, {"new", "npx"}, {"new", "npx", "a", "b"}, {"new", "cargo"}, {"new", "cargo", "a", "b"}} {
		r := run(t, args...)
		want := "Error: invalid argument count: new " + args[1] + ": accepts 1 argument, received " + strconv.Itoa(len(args)-2) + ".\n  - Run `fiisa-subcommand --help` to show usage.\n"
		if r.code != fiisa.CodeInvalidArgumentCount || r.out != "" || r.errorOutput != want {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if entries, _ := os.ReadDir("."); len(entries) != 0 {
		t.Errorf("entries = %v", entries)
	}
}

func TestNewGo(t *testing.T) {
	t.Chdir(t.TempDir())
	if r := run(t, "new", "go", "a"); r.code != 0 || r.out != "" || r.errorOutput != "" {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat("fiisa-a/main.go"); err != nil {
		t.Fatal(err)
	}
	if r := run(t, "new", "go", "a"); r.code != subcommand.CodeSubcommandDirExists || !strings.HasPrefix(r.errorOutput, "Error: subcommand directory already exists: ") {
		t.Errorf("%+v", r)
	}
	if r := run(t, "new", "go", "A"); r.code != subcommand.CodeInvalidSubcommandName || r.errorOutput != "Error: invalid subcommand name: A.\n  - Use a name that matches ^[a-z0-9][a-z0-9_-]*$.\n" {
		t.Errorf("%+v", r)
	}
}

func TestNewDirectory(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"new", "go", "--directory", directory, "a"},
		{"new", "pip", "-d", directory, "b"},
		{"new", "-d", directory, "npx", "c"},
		{"new", "cargo", "d", "--directory=" + directory},
	} {
		if r := run(t, args...); r.code != 0 || r.out != "" || r.errorOutput != "" {
			t.Errorf("%v: %+v", args, r)
		}
	}
	for _, name := range []string{"a", "b", "c", "d"} {
		if _, err := os.Stat(filepath.Join(directory, "fiisa-"+name)); err != nil {
			t.Error(err)
		}
	}
	if entries, _ := os.ReadDir("."); len(entries) != 0 {
		t.Errorf("entries = %v", entries)
	}
	if r := run(t, "new", "go", "a", "-d"); r.code != fiisa.CodeInvalidFlag {
		t.Errorf("%+v", r)
	}
}

func TestToError(t *testing.T) {
	if toError(nil) != nil {
		t.Fatal("nil")
	}
	e := &fiisa.Error{Code: 1}
	if toError(e) != e {
		t.Fatal("same")
	}
	got := toError(os.ErrClosed)
	if got.Code != fiisa.CodeUnexpectedError || got.Error() != "unexpected error: file already closed" || len(got.Hint) != 1 || got.Hint[0] != "Report this error to the fiisa-subcommand developers." {
		t.Errorf("%+v", got)
	}
}

func TestNewPip(t *testing.T) {
	t.Chdir(t.TempDir())
	if r := run(t, "new", "pip", "a"); r.code != 0 || r.out != "" || r.errorOutput != "" {
		t.Fatalf("%+v", r)
	}
	for _, f := range []string{"fiisa-a/pyproject.toml", "fiisa-a/fiisa_a.py"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(err)
		}
	}
	if r := run(t, "new", "pip", "a"); r.code != subcommand.CodeSubcommandDirExists {
		t.Errorf("%+v", r)
	}
	if r := run(t, "new", "pip", "A"); r.code != subcommand.CodeInvalidSubcommandName {
		t.Errorf("%+v", r)
	}
}

func TestNewNpx(t *testing.T) {
	t.Chdir(t.TempDir())
	if r := run(t, "new", "npx", "a"); r.code != 0 || r.out != "" || r.errorOutput != "" {
		t.Fatalf("%+v", r)
	}
	for _, f := range []string{"fiisa-a/package.json", "fiisa-a/index.js"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(err)
		}
	}
	if r := run(t, "new", "npx", "a"); r.code != subcommand.CodeSubcommandDirExists {
		t.Errorf("%+v", r)
	}
	if r := run(t, "new", "npx", "A"); r.code != subcommand.CodeInvalidSubcommandName {
		t.Errorf("%+v", r)
	}
}

func TestNewCargo(t *testing.T) {
	t.Chdir(t.TempDir())
	if r := run(t, "new", "cargo", "a"); r.code != 0 || r.out != "" || r.errorOutput != "" {
		t.Fatalf("%+v", r)
	}
	for _, f := range []string{"fiisa-a/Cargo.toml", "fiisa-a/src/main.rs"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(err)
		}
	}
	if r := run(t, "new", "cargo", "a"); r.code != subcommand.CodeSubcommandDirExists {
		t.Errorf("%+v", r)
	}
	if r := run(t, "new", "cargo", "A"); r.code != subcommand.CodeInvalidSubcommandName {
		t.Errorf("%+v", r)
	}
}
