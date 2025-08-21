package providers

import (
	"context"

	"github.com/oklog/run"
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/spf13/cobra"
)

type UseCommand interface {
	UseCommand(root *cobra.Command)
}

type Commander struct {
	rootCmd *cobra.Command
	g       *run.Group
	runners []contract.Runner
}

func NewCommander(rootCmd *cobra.Command) *Commander {
	return &Commander{
		rootCmd: rootCmd,
		g:       &run.Group{},
		runners: make([]contract.Runner, 0),
	}
}

func (p *Commander) Name() contract.ModuleName {
	return "jigsaw.providers.Commander"
}

func (p *Commander) Apply(c contract.C) error {
	p.rootCmd.AddCommand(p._ServeCommand())
	for _, module := range c.Modules() {
		if runner, isRunner := module.(contract.Runner); isRunner {
			p.runners = append(p.runners, runner)
		}
		if u, ok := module.(UseCommand); ok {
			u.UseCommand(p.rootCmd)
		}
	}
	return nil
}

func (p *Commander) Init() error {
	return nil
}

func (p *Commander) Close() {
}

func (p *Commander) Run(ctx context.Context) error {
	return p.rootCmd.ExecuteContext(ctx)
}

func (p *Commander) _ServeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run all the runnable modules, and wait for the signal to close",
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, runner := range p.runners {
				_ctx, cancel := context.WithCancel(cmd.Context())
				p.g.Add(func() error {
					return runner.Run(_ctx)
				}, func(err error) {
					cancel()
				})
			}
			return p.g.Run()
		},
	}
	return cmd
}
