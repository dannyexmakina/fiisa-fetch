package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/dannyexmakina/fiisa-core"
)

func Run(args []string) int {
	return execute(args[1:], fiisa.NewTerminal(os.Stdout, os.Stderr))
}

func execute(args []string, terminal *fiisa.Terminal) int {
	code := 0
	root := newRootCommand(terminal, &code)
	root.SetArgs(args)
	if e := toError(root.Execute()); e != nil {
		fiisa.PrintError(writerFunction(terminal.Stderr), e)
		return e.Code
	}
	return code
}

type writerFunction func([]byte)

func (f writerFunction) Write(b []byte) (int, error) {
	f(b)
	return len(b), nil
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

func flagError(_ *cobra.Command, err error) error {
	return &fiisa.Error{Code: fiisa.CodeInvalidFlag, Err: errors.New(fiisa.MessageInvalidFlag), Detail: fiisa.DetailFlagParse(err), Hint: fiisa.Hints([]string{hintShowUsage})}
}

func newRootCommand(terminal *fiisa.Terminal, code *int) *cobra.Command {
	var current, previous, cacheDir string
	root := &cobra.Command{
		Use:           "fiisa-fetch",
		Short:         rootShort,
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.ArbitraryArgs,
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) > 0 {
				command.Help()
				return &fiisa.Error{Code: fiisa.CodeUnknownCommand, Err: errors.New(fiisa.MessageUnknownCommand), Detail: fiisa.DetailUnknownCommand("", args[0]), Hint: fiisa.Hints([]string{hintShowUsage})}
			}
			if current == "" || cacheDir == "" {
				return command.Help()
			}
			*code = runStep(filepath.Join(cacheDir, current))
			return nil
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetHelpCommand(&cobra.Command{Use: "no-help", Hidden: true})
	root.SetFlagErrorFunc(flagError)
	root.SetOut(writerFunction(terminal.Stdout))
	root.SetErr(writerFunction(terminal.Stderr))
	root.Flags().StringVar(&current, "current", "", currentUsage)
	root.Flags().StringVar(&previous, "prev", "", previousUsage)
	root.Flags().StringVar(&cacheDir, "cachedir", "", cacheDirUsage)

	var config, dir string
	run := &cobra.Command{
		Use:   "run [<step>...]",
		Short: runShort,
		Args:  cobra.ArbitraryArgs,
		RunE: func(command *cobra.Command, args []string) error {
			if e := runConfig(config, dir, args, terminal); e != nil {
				return e
			}
			return nil
		},
	}
	run.Flags().StringVarP(&config, "config", "c", "", configUsage)
	run.Flags().StringVarP(&dir, "dir", "d", "", dirUsage)
	root.AddCommand(run)
	return root
}
