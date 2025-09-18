package jigsaw

import (
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/internal/helpers"
	"github.com/payme50rmb/jigsaw/providers"
	"github.com/spf13/cobra"
)

type Option func(*Options)

type Options struct {
	logger contract.Logger
	rooter contract.Rooter
}

func applyOptions(opts []Option) Options {
	opt := Options{
		logger: helpers.NoopLogger,
		rooter: providers.NewRunGroupRooter(),
	}
	for _, fn := range opts {
		fn(&opt)
	}
	return opt
}

func RunGroupRooter() Option {
	return Rooter(providers.NewRunGroupRooter())
}

func CommandRooter(rootCmd *cobra.Command) Option {
	return Rooter(providers.NewCommandRooter(rootCmd))
}

func Rooter(rooter contract.Rooter) Option {
	return func(opt *Options) {
		opt.rooter = rooter
	}
}

func Logger(logger contract.Logger) Option {
	return func(opt *Options) {
		opt.logger = logger
	}
}
