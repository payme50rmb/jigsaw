package jigsaw

import (
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/modules"
	"github.com/payme50rmb/jigsaw/providers"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jigsaw",
	Short: "jigsaw is a monorepo management tool",
}

func New(rooter contract.Rooter, modules ...contract.Module) contract.C {
	panicIf(rooter.Init())
	c := &C{rooter: rooter}
	for _, module := range modules {
		c.Register(module)
	}
	return c
}

func Default() contract.C {
	return New(
		providers.NewRunGroup(),
		modules.NewConfig(),
		modules.NewLogger(),
		modules.NewSignal(),
	)
}

func Commander(root ...*cobra.Command) contract.C {
	cmd := rootCmd
	if len(root) > 0 {
		cmd = root[0]
	}
	return New(
		providers.NewCommander(cmd),
		modules.NewConfig(),
		modules.NewLogger(),
		modules.NewSignal(),
	)
}
