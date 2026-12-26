package subcommand

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCommandName(t *testing.T) {
	if got := CommandName("x"); got != "fiisa-x" {
		t.Errorf("got %q", got)
	}
}

func TestCreate(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	files := []File{{"a", "1"}, {"b", ""}, {filepath.Join("c", "d", "e"), "2"}}
	if e := Create("x", "", files); e != nil {
		t.Fatalf("%v", e)
	}
	path := filepath.Join(directory, "fiisa-x")
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(path, f.Name))
		if err != nil || string(b) != f.Content {
			t.Errorf("%s = %q %v", f.Name, b, err)
		}
	}
	entries, _ := os.ReadDir(path)
	if len(entries) != 3 {
		t.Errorf("entries = %v", entries)
	}
	if e := Create("y", "", nil); e != nil {
		t.Fatalf("%v", e)
	}
	if entries, _ := os.ReadDir(filepath.Join(directory, "fiisa-y")); len(entries) != 0 {
		t.Errorf("entries = %v", entries)
	}
}

func TestCreateName(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"0", "a", "a-b", "a_b", "a--b"} {
		if e := Create(name, "", nil); e != nil {
			t.Errorf("%q: %v", name, e)
		}
	}
	for _, name := range []string{"", "A", "-a", "_a", "a.b", "a/b", "a b", "../a", "あ"} {
		e := Create(name, "", nil)
		if e == nil || e.Code != CodeInvalidSubcommandName || e.Err.Error() != MessageInvalidSubcommandName || e.Detail != name || len(e.Hint) != 1 || e.Hint[0] != "Use a name that matches ^[a-z0-9][a-z0-9_-]*$." {
			t.Errorf("%q: %+v", name, e)
		}
	}
	entries, _ := os.ReadDir(".")
	if len(entries) != 5 {
		t.Errorf("entries = %v", entries)
	}
}

func TestCreateExists(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	path := filepath.Join(directory, "fiisa-x")
	os.Mkdir(path, 0o777)
	os.WriteFile(filepath.Join(path, "a"), []byte("y"), 0o666)
	e := Create("x", "", []File{{"a", "1"}})
	if e == nil || e.Code != CodeSubcommandDirExists || e.Err.Error() != MessageSubcommandDirExists || e.Detail != path || len(e.Hint) != 1 || e.Hint[0] != "Remove "+path+", then run `fiisa-subcommand new` again." {
		t.Fatalf("%+v", e)
	}
	if b, _ := os.ReadFile(filepath.Join(path, "a")); string(b) != "y" {
		t.Errorf("a = %q", b)
	}
	os.RemoveAll(path)
	os.WriteFile(path, []byte("z"), 0o666)
	if e := Create("x", "", nil); e == nil || e.Code != CodeSubcommandDirExists {
		t.Errorf("file: %+v", e)
	}
}

func TestCreateDirFailed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("権限の変更は Unix のみ")
	}
	directory := t.TempDir()
	t.Chdir(directory)
	os.Chmod(directory, 0o555)
	t.Cleanup(func() { os.Chmod(directory, 0o755) })
	path := filepath.Join(directory, "fiisa-x")
	e := Create("x", "", nil)
	if e == nil || e.Code != CodeSubcommandDirCreateFailed || e.Err.Error() != MessageSubcommandDirCreateFailed || len(e.Hint) != 1 || e.Hint[0] != "Check free disk space and the permissions of "+path+"." {
		t.Fatalf("%+v", e)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("stat = %v", err)
	}
}

func TestCreateFileFailed(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	path := filepath.Join(directory, "fiisa-x")
	e := Create("x", "", []File{{"a", "1"}, {filepath.Join("a", "b"), "2"}})
	if e == nil || e.Code != CodeSubcommandDirCreateFailed || e.Hint[0] != "Check free disk space and the permissions of "+path+"." {
		t.Fatalf("%+v", e)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("stat = %v", err)
	}
}

func TestCreateDirectory(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	other := t.TempDir()
	if e := Create("x", other, []File{{"a", "1"}}); e != nil {
		t.Fatalf("%v", e)
	}
	if b, err := os.ReadFile(filepath.Join(other, "fiisa-x", "a")); err != nil || string(b) != "1" {
		t.Errorf("absolute: %q %v", b, err)
	}
	os.Mkdir("r", 0o777)
	if e := Create("x", "r", nil); e != nil {
		t.Fatalf("%v", e)
	}
	if _, err := os.Stat(filepath.Join(directory, "r", "fiisa-x")); err != nil {
		t.Errorf("relative: %v", err)
	}
	if e := Create("x", other, nil); e == nil || e.Code != CodeSubcommandDirExists || e.Detail != filepath.Join(other, "fiisa-x") {
		t.Errorf("exists: %+v", e)
	}
	path := filepath.Join(directory, "m", "fiisa-x")
	e := Create("x", "m", nil)
	if e == nil || e.Code != CodeSubcommandDirCreateFailed || e.Hint[0] != "Check free disk space and the permissions of "+path+"." {
		t.Errorf("missing: %+v", e)
	}
	if _, err := os.Stat("m"); !os.IsNotExist(err) {
		t.Errorf("stat = %v", err)
	}
}
