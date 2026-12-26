package npx

import (
	"bytes"
	"encoding/json"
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
	packageJSON, err := os.ReadFile(filepath.Join(path, "package.json"))
	want := "{\n  \"name\": \"fiisa-x-y_z\",\n  \"version\": \"0.0.0\",\n  \"bin\": {\n    \"fiisa-x-y_z\": \"index.js\"\n  }\n}\n"
	if err != nil || string(packageJSON) != want {
		t.Fatalf("package.json = %q %v", packageJSON, err)
	}
	var parsed struct {
		Name    string
		Version string
		Bin     map[string]string
	}
	if err := json.Unmarshal(packageJSON, &parsed); err != nil || parsed.Name != "fiisa-x-y_z" || len(parsed.Bin) != 1 || parsed.Bin["fiisa-x-y_z"] != "index.js" {
		t.Fatalf("parsed = %+v %v", parsed, err)
	}
	index, err := os.ReadFile(filepath.Join(path, "index.js"))
	if err != nil || string(index) != indexTemplate {
		t.Fatalf("index.js = %q %v", index, err)
	}
	indexTest, err := os.ReadFile(filepath.Join(path, "index.test.js"))
	if err != nil || string(indexTest) != indexTestTemplate {
		t.Fatalf("index.test.js = %q %v", indexTest, err)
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
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node が PATH にない")
	}
	directory := t.TempDir()
	t.Chdir(directory)
	if e := New("x", ""); e != nil {
		t.Fatalf("%v", e)
	}
	writePrevious(t, directory)
	index := filepath.Join(directory, "fiisa-x", "index.js")
	unit := exec.Command(node, "--test", "--test-reporter=tap")
	unit.Dir = filepath.Join(directory, "fiisa-x")
	if out, err := unit.CombinedOutput(); err != nil || !strings.Contains(string(out), "# pass 1\n") {
		t.Fatalf("node --test: %v\n%s", err, out)
	}
	if out, err := exec.Command(node, "-e", "process.stdout.write(typeof require(process.argv[1]).run)", "--", index, "--x").CombinedOutput(); err != nil || string(out) != "function" {
		t.Fatalf("require: %q %v", out, err)
	}
	for _, args := range [][]string{
		{"--current", "c", "--cachedir", directory},
		{"--current", "c", "--prev", "p", "--cachedir", directory},
	} {
		if out, err := exec.Command(node, append([]string{index}, args...)...).CombinedOutput(); err != nil || len(out) != 0 {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	var errorOutput bytes.Buffer
	missing := exec.Command(node, index, "--current", "c", "--prev", "q", "--cachedir", directory)
	missing.Stderr = &errorOutput
	if err := missing.Run(); missing.ProcessState.ExitCode() != 1 || errorOutput.Len() == 0 {
		t.Errorf("missing previous: %v %q", err, errorOutput.String())
	}
	source, _ := os.ReadFile(index)
	body := "function run(currentDir, stdout, stderr, code) {\n  return 0;\n}\n"
	if !strings.Contains(string(source), body) {
		t.Fatalf("run not found: %s", source)
	}
	printing := strings.Replace(string(source), body, "function run(currentDir, stdout, stderr, code) {\n  process.stdout.write(Buffer.concat([Buffer.from(currentDir + \"|\"), stdout, Buffer.from(\"|\"), stderr, Buffer.from(\"|\" + code)]));\n  return 0;\n}\n", 1)
	if err := os.WriteFile(index, []byte(printing), 0o666); err != nil {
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
		if out, err := exec.Command(node, append([]string{index}, c.args...)...).Output(); err != nil || string(out) != c.want {
			t.Errorf("%v: %q %v", c.args, out, err)
		}
	}
	if err := exec.Command(node, index, "--x").Run(); err == nil {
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
