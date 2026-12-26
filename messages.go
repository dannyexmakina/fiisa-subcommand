package subcommand

const (
	MessageInvalidSubcommandName     = "invalid subcommand name"
	MessageSubcommandDirExists       = "subcommand directory already exists"
	MessageSubcommandDirCreateFailed = "subcommand directory create failed"
)

const hintSubcommandNameRule = "Use a name that matches ^[a-z0-9][a-z0-9_-]*$."

const hintCheckSpacePath = "Check free disk space and the permissions of `<path>`."

const hintRemoveDir = "Remove `<path>`, then run `fiisa-subcommand new` again."
