package main

import (
	"errors"

	"github.com/dannyexmakina/fiisa-core"
)

const subcommandName = "fetch"

const (
	CodeNoFetchStep  = 150
	CodeNotFetchStep = 151
)

func runConfig(config, dir string, names []string, terminal *fiisa.Terminal) *fiisa.Error {
	fiisa.IgnoreSIGPIPE()
	interrupt := fiisa.NewInterrupt()
	fiisa.WatchSignals(interrupt)
	d, e := fiisa.LoadConfig(config)
	if e == nil {
		names, e = fetchStepNames(d, names)
	}
	if e == nil {
		e = fiisa.Run(d, dir, names, terminal, interrupt)
	}
	if interrupt.Interrupted() {
		return fiisa.InterruptedError()
	}
	return e
}

func fetchStepNames(d *fiisa.Config, names []string) ([]string, *fiisa.Error) {
	steps, e := fiisa.SelectSteps(d, names)
	if e != nil {
		return nil, e
	}
	var out []string
	for _, s := range steps {
		if s.Subcommand == subcommandName {
			out = append(out, s.Name)
		} else if len(names) > 0 {
			return nil, &fiisa.Error{Code: CodeNotFetchStep, Err: errors.New(MessageNotFetchStep), Detail: s.Name, Hint: fiisa.Hints([]string{hintSetSubcommand})}
		}
	}
	if len(out) == 0 {
		return nil, &fiisa.Error{Code: CodeNoFetchStep, Err: errors.New(MessageNoFetchStep), Detail: d.RootName, Hint: fiisa.Hints([]string{hintSetSubcommand})}
	}
	return out, nil
}
