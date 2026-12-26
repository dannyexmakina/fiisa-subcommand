package cargo

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	cargoToml, err := os.ReadFile(filepath.Join(path, "Cargo.toml"))
	if err != nil || string(cargoToml) != "[package]\nname = \"fiisa-x-y_z\"\nversion = \"0.0.0\"\nedition = \"2024\"\n" {
		t.Fatalf("Cargo.toml = %q %v", cargoToml, err)
	}
	main, err := os.ReadFile(filepath.Join(path, "src", "main.rs"))
	if err != nil || string(main) != mainTemplate {
		t.Fatalf("main.rs = %q %v", main, err)
	}
	if entries, _ := os.ReadDir(path); len(entries) != 2 {
		t.Errorf("entries = %v", entries)
	}
	if entries, _ := os.ReadDir(filepath.Join(path, "src")); len(entries) != 1 {
		t.Errorf("src entries = %v", entries)
	}
}

func TestNewInvalidName(t *testing.T) {
	t.Chdir(t.TempDir())
	if e := New("A", ""); e == nil || e.Code != subcommand.CodeInvalidSubcommandName {
		t.Fatalf("%+v", e)
	}
}

func TestNewRun(t *testing.T) {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		t.Skip("cargo が PATH にない")
	}
	directory := t.TempDir()
	t.Chdir(directory)
	if e := New("x", ""); e != nil {
		t.Fatalf("%v", e)
	}
	writePrevious(t, directory)
	path := filepath.Join(directory, "fiisa-x")
	binary := filepath.Join(path, "target", "debug", "fiisa-x")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	unit := exec.Command(cargo, "test")
	unit.Dir = path
	if out, err := unit.CombinedOutput(); err != nil || !strings.Contains(string(out), "test tests::test_run ... ok") || strings.Contains(string(out), "warning") {
		t.Fatalf("cargo test: %v\n%s", err, out)
	}
	build(t, cargo, path)
	for _, args := range [][]string{
		{"--current", "c", "--cachedir", directory},
		{"--current", "c", "--prev", "p", "--cachedir", directory},
	} {
		if out, err := exec.Command(binary, args...).CombinedOutput(); err != nil || len(out) != 0 {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{"--current", "c", "--prev", "q", "--cachedir", directory}, 1},
		{[]string{"--x", "a"}, 2},
		{[]string{"--current"}, 2},
	} {
		var errorOutput bytes.Buffer
		command := exec.Command(binary, c.args...)
		command.Stderr = &errorOutput
		if err := command.Run(); command.ProcessState.ExitCode() != c.code || errorOutput.Len() == 0 {
			t.Errorf("%v: %v %q", c.args, err, errorOutput.String())
		}
	}
	main := filepath.Join(path, "src", "main.rs")
	source, _ := os.ReadFile(main)
	body := "fn run(_current_dir: &Path, _stdout: &[u8], _stderr: &[u8], _code: &str) -> i32 {\n    0\n}\n"
	if !strings.Contains(string(source), body) {
		t.Fatalf("run not found: %s", source)
	}
	printing := strings.Replace(string(source), body, "fn run(current_dir: &Path, stdout: &[u8], stderr: &[u8], code: &str) -> i32 {\n    let mut out = Vec::new();\n    out.extend_from_slice(current_dir.to_str().unwrap().as_bytes());\n    out.push(b'|');\n    out.extend_from_slice(stdout);\n    out.push(b'|');\n    out.extend_from_slice(stderr);\n    out.push(b'|');\n    out.extend_from_slice(code.as_bytes());\n    std::io::Write::write_all(&mut std::io::stdout(), &out).unwrap();\n    0\n}\n", 1)
	if err := os.WriteFile(main, []byte(printing), 0o666); err != nil {
		t.Fatal(err)
	}
	build(t, cargo, path)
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

func build(t *testing.T, cargo, path string) {
	t.Helper()
	command := exec.Command(cargo, "build")
	command.Dir = path
	if out, err := command.CombinedOutput(); err != nil || strings.Contains(string(out), "warning") {
		t.Fatalf("cargo build: %v\n%s", err, out)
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
