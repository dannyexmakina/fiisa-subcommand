package cargo

import (
	_ "embed"
	"path/filepath"
	"strings"

	"github.com/dannyexmakina/fiisa-core"

	subcommand "github.com/dannyexmakina/fiisa-subcommand"
)

const cargoFileName = "Cargo.toml"

const sourceDirName = "src"

const mainFileName = "main.rs"

const commandPlaceholder = "<command>"

//go:embed assets/Cargo.toml.txt
var cargoTemplate string

//go:embed assets/main.rs.txt
var mainTemplate string

func New(name, directory string) *fiisa.Error {
	return subcommand.Create(name, directory, []subcommand.File{
		{Name: cargoFileName, Content: strings.ReplaceAll(cargoTemplate, commandPlaceholder, subcommand.CommandName(name))},
		{Name: filepath.Join(sourceDirName, mainFileName), Content: mainTemplate},
	})
}
