package providers

import (
	"context"

	"github.com/oklog/run"
	"github.com/payme50rmb/jigsaw/contract"
)

var _ contract.Rooter = (*RunGroup)(nil)

type UseRunGroup interface {
	UseRunGroup(*run.Group)
}

type RunGroup struct {
	g       *run.Group
	runners []contract.Runner
	closers []contract.Closer
}

func NewRunGroup() *RunGroup {
	return &RunGroup{
		g:       &run.Group{},
		runners: make([]contract.Runner, 0),
		closers: make([]contract.Closer, 0),
	}
}

func (r *RunGroup) Init() error {
	return nil
}

func (r *RunGroup) Apply(c contract.C) error {
	for _, module := range c.Modules() {
		if runner, isRunner := module.(contract.Runner); isRunner {
			r.runners = append(r.runners, runner)
		}
		if useRunGroup, isUseRunGroup := module.(UseRunGroup); isUseRunGroup {
			useRunGroup.UseRunGroup(r.g)
		}
	}
	return nil
}

func (r *RunGroup) Run(ctx context.Context) error {
	for _, runner := range r.runners {
		_ctx, cancel := context.WithCancel(ctx)
		r.g.Add(func() error {
			return runner.Run(_ctx)
		}, func(err error) {
			cancel()
		})
	}
	return r.g.Run()
}

func (r *RunGroup) Close() {}
