package golang

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	subcommand "github.com/dannyexmakina/fiisa-subcommand"
)

func TestNew(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	if e := New("x", ""); e != nil {
		t.Fatalf("%v", e)
	}
	path := filepath.Join(directory, "fiisa-x")
	goMod, err := os.ReadFile(filepath.Join(path, "go.mod"))
	if err != nil || string(goMod) != "module fiisa-x\n\ngo 1.26.0\n" {
		t.Fatalf("go.mod = %q %v", goMod, err)
	}
	main, err := os.ReadFile(filepath.Join(path, "main.go"))
	if err != nil || string(main) != mainTemplate {
		t.Fatalf("main.go = %q %v", main, err)
	}
	mainTest, err := os.ReadFile(filepath.Join(path, "main_test.go"))
	if err != nil || string(mainTest) != mainTestTemplate {
		t.Fatalf("main_test.go = %q %v", mainTest, err)
	}
	entries, _ := os.ReadDir(path)
	if len(entries) != 3 {
		t.Errorf("entries = %v", entries)
	}
}

func TestNewInvalidName(t *testing.T) {
	t.Chdir(t.TempDir())
	if e := New("A", ""); e == nil || e.Code != subcommand.CodeInvalidSubcommandName {
		t.Fatalf("%+v", e)
	}
}

func TestNewBuild(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	if e := New("x", ""); e != nil {
		t.Fatalf("%v", e)
	}
	writePrevious(t, directory)
	path := filepath.Join(directory, "fiisa-x")
	binary := filepath.Join(directory, "subcommand")
	build(t, path, binary)
	for _, args := range [][]string{
		{"--current", "c", "--cachedir", directory},
		{"--current", "c", "--prev", "p", "--cachedir", directory},
	} {
		if out, err := exec.Command(binary, args...).CombinedOutput(); err != nil || len(out) != 0 {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	var errorOutput bytes.Buffer
	command := exec.Command(binary, "--current", "c", "--prev", "q", "--cachedir", directory)
	command.Stderr = &errorOutput
	if err := command.Run(); command.ProcessState.ExitCode() != 1 || errorOutput.Len() == 0 {
		t.Errorf("missing previous: %v %q", err, errorOutput.String())
	}
	main := filepath.Join(path, "main.go")
	source, _ := os.ReadFile(main)
	body := "func run(currentDir string, stdout, stderr []byte, code string) int {\n\treturn 0\n}\n"
	if !strings.Contains(string(source), body) {
		t.Fatalf("run not found: %s", source)
	}
	printing := strings.Replace(string(source), body, "func run(currentDir string, stdout, stderr []byte, code string) int {\n\tfmt.Printf(\"%s|%s|%s|%s\", currentDir, stdout, stderr, code)\n\treturn 0\n}\n", 1)
	if err := os.WriteFile(main, []byte(printing), 0o666); err != nil {
		t.Fatal(err)
	}
	build(t, path, binary)
	current := filepath.Join(directory, "c")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--current", "c", "--cachedir", directory}, current + "|||"},
		{[]string{"--current", "c", "--prev", "p", "--cachedir", directory}, current + "|o\xffut\n|err|3"},
	} {
		if out, err := exec.Command(binary, c.args...).Output(); err != nil || string(out) != c.want {
			t.Errorf("%v: %q %v", c.args, out, err)
		}
	}
}

func build(t *testing.T, path, binary string) {
	t.Helper()
	for _, args := range [][]string{{"vet", "."}, {"test", "."}, {"build", "-o", binary, "."}} {
		command := exec.Command("go", args...)
		command.Dir = path
		if out, err := command.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
}

func writePrevious(t *testing.T, directory string) {
	t.Helper()
	previous := filepath.Join(directory, "p")
	if err := os.Mkdir(previous, 0o777); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"stdout": "o\xffut\n", "stderr": "err", "code": "3"} {
		if err := os.WriteFile(filepath.Join(previous, name), []byte(content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
}
