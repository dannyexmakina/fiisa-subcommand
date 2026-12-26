package npx

import (
	_ "embed"
	"strings"

	"github.com/dannyexmakina/fiisa-core"

	subcommand "github.com/dannyexmakina/fiisa-subcommand"
)

const packageFileName = "package.json"

const indexFileName = "index.js"

const indexTestFileName = "index.test.js"

const commandPlaceholder = "<command>"

//go:embed assets/package.json.txt
var packageTemplate string

//go:embed assets/index.js.txt
var indexTemplate string

//go:embed assets/index.test.js.txt
var indexTestTemplate string

func New(name, directory string) *fiisa.Error {
	return subcommand.Create(name, directory, []subcommand.File{
		{Name: packageFileName, Content: strings.ReplaceAll(packageTemplate, commandPlaceholder, subcommand.CommandName(name))},
		{Name: indexFileName, Content: indexTemplate},
		{Name: indexTestFileName, Content: indexTestTemplate},
	})
}
