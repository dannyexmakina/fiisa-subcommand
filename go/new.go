package golang

import (
	_ "embed"
	"strings"

	"github.com/dannyexmakina/fiisa-core"

	subcommand "github.com/dannyexmakina/fiisa-subcommand"
)

const goModFileName = "go.mod"

const mainFileName = "main.go"

const mainTestFileName = "main_test.go"

const modulePlaceholder = "<module>"

//go:embed assets/go.mod.txt
var goModTemplate string

//go:embed assets/main.go.txt
var mainTemplate string

//go:embed assets/main_test.go.txt
var mainTestTemplate string

func New(name, directory string) *fiisa.Error {
	return subcommand.Create(name, directory, []subcommand.File{
		{Name: goModFileName, Content: strings.ReplaceAll(goModTemplate, modulePlaceholder, subcommand.CommandName(name))},
		{Name: mainFileName, Content: mainTemplate},
		{Name: mainTestFileName, Content: mainTestTemplate},
	})
}
