package main

import (
	"errors"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dannyexmakina/fiisa-core"

	"github.com/dannyexmakina/fiisa-subcommand/cargo"
	golang "github.com/dannyexmakina/fiisa-subcommand/go"
	"github.com/dannyexmakina/fiisa-subcommand/npx"
	"github.com/dannyexmakina/fiisa-subcommand/pip"
)

func Run(args []string, version string) int {
	return execute(args[1:], version, os.Stdout, os.Stderr)
}

func execute(args []string, version string, stdout, stderr io.Writer) int {
	root := newRootCommand(version, stdout, stderr)
	root.SetArgs(args)
	e := toError(root.Execute())
	if e == nil {
		return 0
	}
	fiisa.PrintError(stderr, e)
	return e.Code
}

func toError(err error) *fiisa.Error {
	if err == nil {
		return nil
	}
	if e, ok := fiisa.AsError(err); ok {
		return e
	}
	return &fiisa.Error{Code: fiisa.CodeUnexpectedError, Err: errors.New(fiisa.MessageUnexpectedError), Detail: fiisa.DetailUnexpected(err), Hint: fiisa.Hints([]string{hintReportError})}
}

func asError(e *fiisa.Error) error {
	if e == nil {
		return nil
	}
	return e
}

func flagError(_ *cobra.Command, err error) error {
	return &fiisa.Error{Code: fiisa.CodeInvalidFlag, Err: errors.New(fiisa.MessageInvalidFlag), Detail: fiisa.DetailFlagParse(err), Hint: fiisa.Hints([]string{hintShowUsage})}
}

func unknownCommand(command *cobra.Command, parent, name string) *fiisa.Error {
	command.InitDefaultHelpFlag()
	command.Help()
	return &fiisa.Error{Code: fiisa.CodeUnknownCommand, Err: errors.New(fiisa.MessageUnknownCommand), Detail: fiisa.DetailUnknownCommand(parent, name), Hint: fiisa.Hints([]string{hintShowUsage})}
}

func checkNameArgs(command *cobra.Command, args []string) error {
	if len(args) == newArgumentCount {
		return nil
	}
	name := strings.TrimPrefix(command.CommandPath(), command.Root().Name()+fiisa.CommandSeparator)
	return &fiisa.Error{Code: fiisa.CodeInvalidArgumentCount, Err: errors.New(fiisa.MessageInvalidArgumentCount), Detail: fiisa.DetailArgumentCount(name, reasonOneArgument+strconv.Itoa(len(args))), Hint: fiisa.Hints([]string{hintShowUsage})}
}

func newRootCommand(version string, stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           rootUse,
		Short:         rootShort,
		Version:       version,
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.ArbitraryArgs,
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) == 0 {
				return command.Help()
			}
			return unknownCommand(command, "", args[0])
		},
	}
	root.SetVersionTemplate(versionTemplate)
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetFlagErrorFunc(flagError)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.Flags().Bool(versionFlag, false, versionUsage)

	disabled := func(name string) *cobra.Command {
		return &cobra.Command{
			Use:                name,
			Hidden:             true,
			DisableFlagParsing: true,
			RunE: func(command *cobra.Command, args []string) error {
				return unknownCommand(root, "", name)
			},
		}
	}
	root.SetHelpCommand(disabled(cobra.ShellCompRequestCmd))
	root.AddCommand(disabled(cobra.ShellCompNoDescRequestCmd))

	var directory string
	newCommand := &cobra.Command{
		Use:   newUse,
		Short: newShort,
		Args:  cobra.ArbitraryArgs,
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) == 0 {
				return command.Help()
			}
			return unknownCommand(command, newUse, args[0])
		},
	}
	goCommand := &cobra.Command{
		Use:   goUse,
		Short: goShort,
		Args:  checkNameArgs,
		RunE: func(command *cobra.Command, args []string) error {
			return asError(golang.New(args[0], directory))
		},
	}
	pipCommand := &cobra.Command{
		Use:   pipUse,
		Short: pipShort,
		Args:  checkNameArgs,
		RunE: func(command *cobra.Command, args []string) error {
			return asError(pip.New(args[0], directory))
		},
	}
	npxCommand := &cobra.Command{
		Use:   npxUse,
		Short: npxShort,
		Args:  checkNameArgs,
		RunE: func(command *cobra.Command, args []string) error {
			return asError(npx.New(args[0], directory))
		},
	}
	cargoCommand := &cobra.Command{
		Use:   cargoUse,
		Short: cargoShort,
		Args:  checkNameArgs,
		RunE: func(command *cobra.Command, args []string) error {
			return asError(cargo.New(args[0], directory))
		},
	}
	newCommand.PersistentFlags().StringVarP(&directory, directoryFlag, directoryShorthand, "", directoryUsage)
	newCommand.AddCommand(goCommand, pipCommand, npxCommand, cargoCommand)
	root.AddCommand(newCommand)
	return root
}
