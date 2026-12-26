package subcommand

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"

	"github.com/dannyexmakina/fiisa-core"
)

type File struct {
	Name    string
	Content string
}

var subcommandNamePattern = regexp.MustCompile(subcommandNameExpression)

func CommandName(name string) string {
	return commandPrefix + name
}

func Create(name, directory string, files []File) *fiisa.Error {
	if !subcommandNamePattern.MatchString(name) {
		return &fiisa.Error{Code: CodeInvalidSubcommandName, Err: errors.New(MessageInvalidSubcommandName), Detail: name, Hint: fiisa.Hints([]string{hintSubcommandNameRule})}
	}
	command := CommandName(name)
	base, err := filepath.Abs(directory)
	if err != nil {
		relative := filepath.Join(directory, command)
		return &fiisa.Error{Code: CodeSubcommandDirCreateFailed, Err: errors.New(MessageSubcommandDirCreateFailed), Detail: fiisa.DetailOSError(relative, err), Hint: fiisa.Hints([]string{hintCheckSpacePath}, hintKeyPath, relative)}
	}
	path := filepath.Join(base, command)
	err = os.Mkdir(path, dirMode)
	if errors.Is(err, os.ErrExist) {
		return &fiisa.Error{Code: CodeSubcommandDirExists, Err: errors.New(MessageSubcommandDirExists), Detail: path, Hint: fiisa.Hints([]string{hintRemoveDir}, hintKeyPath, path)}
	}
	if err != nil {
		return &fiisa.Error{Code: CodeSubcommandDirCreateFailed, Err: errors.New(MessageSubcommandDirCreateFailed), Detail: fiisa.DetailOSError(path, err), Hint: fiisa.Hints([]string{hintCheckSpacePath}, hintKeyPath, path)}
	}
	for _, f := range files {
		file := filepath.Join(path, f.Name)
		err := os.MkdirAll(filepath.Dir(file), dirMode)
		if err == nil {
			err = os.WriteFile(file, []byte(f.Content), fileMode)
		}
		if err != nil {
			os.RemoveAll(path)
			return &fiisa.Error{Code: CodeSubcommandDirCreateFailed, Err: errors.New(MessageSubcommandDirCreateFailed), Detail: fiisa.DetailOSError(file, err), Hint: fiisa.Hints([]string{hintCheckSpacePath}, hintKeyPath, path)}
		}
	}
	return nil
}
