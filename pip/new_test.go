package pip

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
	if e := New("x-y_z", ""); e != nil {
		t.Fatalf("%v", e)
	}
	path := filepath.Join(directory, "fiisa-x-y_z")
	pyproject, err := os.ReadFile(filepath.Join(path, "pyproject.toml"))
	want := "[build-system]\nrequires = [\"setuptools>=61\"]\nbuild-backend = \"setuptools.build_meta\"\n\n[project]\nname = \"fiisa-x-y_z\"\nversion = \"0.0.0\"\n\n[project.scripts]\nfiisa-x-y_z = \"fiisa_x_y_z:main\"\n\n[tool.setuptools]\npy-modules = [\"fiisa_x_y_z\"]\n"
	if err != nil || string(pyproject) != want {
		t.Fatalf("pyproject.toml = %q %v", pyproject, err)
	}
	module, err := os.ReadFile(filepath.Join(path, "fiisa_x_y_z.py"))
	if err != nil || string(module) != moduleTemplate {
		t.Fatalf("module = %q %v", module, err)
	}
	test, err := os.ReadFile(filepath.Join(path, "test_fiisa_x_y_z.py"))
	if err != nil || !strings.Contains(string(test), "import fiisa_x_y_z\n") || strings.Contains(string(test), "<module>") {
		t.Fatalf("test = %q %v", test, err)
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

func TestNewRun(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 が PATH にない")
	}
	directory := t.TempDir()
	t.Chdir(directory)
	if e := New("x", ""); e != nil {
		t.Fatalf("%v", e)
	}
	path := filepath.Join(directory, "fiisa-x")
	check := exec.Command(python, "-I", "-c", "import tomllib, sys; d = tomllib.load(open(sys.argv[1], 'rb')); assert d['project']['scripts'] == {'fiisa-x': 'fiisa_x:main'}, d", filepath.Join(path, "pyproject.toml"))
	if out, err := check.CombinedOutput(); err != nil {
		t.Fatalf("pyproject.toml: %v\n%s", err, out)
	}
	unit := exec.Command(python, "-m", "unittest", "-v")
	unit.Dir = path
	if out, err := unit.CombinedOutput(); err != nil || !strings.Contains(string(out), "test_run (test_fiisa_x.RunTest") || !strings.Contains(string(out), "Ran 1 test") {
		t.Fatalf("unittest: %v\n%s", err, out)
	}
	writePrevious(t, directory)
	subcommand := func(args ...string) *exec.Cmd {
		command := exec.Command(python, append([]string{"-c", "import sys, fiisa_x; sys.argv[0] = 'fiisa-x'; fiisa_x.main()"}, args...)...)
		command.Dir = path
		return command
	}
	for _, args := range [][]string{
		{"--current", "c", "--cachedir", directory},
		{"--current", "c", "--prev", "p", "--cachedir", directory},
	} {
		if out, err := subcommand(args...).CombinedOutput(); err != nil || len(out) != 0 {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	var errorOutput bytes.Buffer
	missing := subcommand("--current", "c", "--prev", "q", "--cachedir", directory)
	missing.Stderr = &errorOutput
	if err := missing.Run(); missing.ProcessState.ExitCode() != 1 || errorOutput.Len() == 0 {
		t.Errorf("missing previous: %v %q", err, errorOutput.String())
	}
	module := filepath.Join(path, "fiisa_x.py")
	source, _ := os.ReadFile(module)
	body := "def run(current_dir, stdout, stderr, code):\n    return 0\n"
	if !strings.Contains(string(source), body) {
		t.Fatalf("run not found: %s", source)
	}
	printing := strings.Replace(string(source), body, "def run(current_dir, stdout, stderr, code):\n    sys.stdout.buffer.write(current_dir.encode() + b\"|\" + stdout + b\"|\" + stderr + b\"|\" + code.encode())\n    return 0\n", 1)
	if err := os.WriteFile(module, []byte(printing), 0o666); err != nil {
		t.Fatal(err)
	}
	current := filepath.Join(directory, "c")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--current", "c", "--cachedir", directory}, current + "|||"},
		{[]string{"--current", "c", "--prev", "p", "--cachedir", directory}, current + "|o\xffut\n|err|3"},
	} {
		if out, err := subcommand(c.args...).Output(); err != nil || string(out) != c.want {
			t.Errorf("%v: %q %v", c.args, out, err)
		}
	}
	command := exec.Command(python, "-c", "import fiisa_x; fiisa_x.main()", "--x")
	command.Dir = path
	if err := command.Run(); err == nil {
		t.Errorf("unknown flag: exit 0")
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
