package pip

import (
	_ "embed"
	"strings"

	"github.com/dannyexmakina/fiisa-core"

	subcommand "github.com/dannyexmakina/fiisa-subcommand"
)

const pyprojectFileName = "pyproject.toml"

const moduleExtension = ".py"

const testPrefix = "test_"

const commandPlaceholder = "<command>"

const modulePlaceholder = "<module>"

const commandSeparator = "-"

const moduleSeparator = "_"

//go:embed assets/pyproject.toml.txt
var pyprojectTemplate string

//go:embed assets/module.py.txt
var moduleTemplate string

//go:embed assets/test_module.py.txt
var testTemplate string

func New(name, directory string) *fiisa.Error {
	command := subcommand.CommandName(name)
	module := strings.ReplaceAll(command, commandSeparator, moduleSeparator)
	pyproject := strings.ReplaceAll(strings.ReplaceAll(pyprojectTemplate, commandPlaceholder, command), modulePlaceholder, module)
	return subcommand.Create(name, directory, []subcommand.File{
		{Name: pyprojectFileName, Content: pyproject},
		{Name: module + moduleExtension, Content: moduleTemplate},
		{Name: testPrefix + module + moduleExtension, Content: strings.ReplaceAll(testTemplate, modulePlaceholder, module)},
	})
}
