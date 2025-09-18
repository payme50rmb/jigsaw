package providers

import (
	"context"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/spf13/cobra"
)

var _ contract.Rooter = (*CommandRooter)(nil)

type UseCommand interface {
	UseCommand(root *cobra.Command)
}

type CommandRooter struct {
	rootCmd  *cobra.Command
	runGroup *RunGroupRooter
}

func NewCommandRooter(rootCmd *cobra.Command) *CommandRooter {
	return &CommandRooter{rootCmd: rootCmd, runGroup: NewRunGroupRooter()}
}

func (r *CommandRooter) Name() contract.ModuleName {
	return "jigsaw.providers.Command"
}

func (r *CommandRooter) Apply(c contract.C) error {
	for _, module := range c.Modules() {
		if u, ok := module.(UseCommand); ok {
			u.UseCommand(r.rootCmd)
		}
	}
	return r.runGroup.Apply(c)
}

func (r *CommandRooter) Init(c contract.C) error {
	r.rootCmd.AddCommand(r.NewServeCommand())
	return r.runGroup.Init(c)
}

func (r *CommandRooter) Run(ctx context.Context) error {
	return r.rootCmd.ExecuteContext(ctx)
}

func (r *CommandRooter) Close() {
}

func (r *CommandRooter) Sort() int {
	return 9999
}

func (r *CommandRooter) NewServeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run all the runnable modules, and wait for the signal to close",
		RunE: func(_ *cobra.Command, _ []string) error {
			return r.runGroup.Run(context.Background())
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}
}
