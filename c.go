package jigsaw

import (
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/internal/core"
	"github.com/payme50rmb/jigsaw/providers"
	"github.com/spf13/cobra"
)

func New(opts ...Option) contract.C {
	opt := applyOptions(opts)
	return core.NewC(opt.logger, opt.rooter)
}

func NewCommand(rootCmd *cobra.Command, opts ...Option) contract.C {
	opt := applyOptions(opts)
	return core.NewC(opt.logger, providers.NewCommandRooter(rootCmd))
}

func NewRunGroup(opts ...Option) contract.C {
	opt := applyOptions(opts)
	return core.NewC(opt.logger, providers.NewRunGroupRooter())
}
