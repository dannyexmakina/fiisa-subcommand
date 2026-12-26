package subcommand

const (
	CodeInvalidSubcommandName     = 140
	CodeSubcommandDirExists       = 141
	CodeSubcommandDirCreateFailed = 142
)

const subcommandNameExpression = `^[a-z0-9][a-z0-9_-]*$`

const commandPrefix = "fiisa-"

const dirMode = 0o777

const fileMode = 0o666

const hintKeyPath = "path"
