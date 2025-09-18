package providers

import (
	"context"

	"github.com/oklog/run"
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/internal/helpers"
)

var _ contract.Rooter = (*RunGroupRooter)(nil)

type UseRunGroup interface {
	UseRunGroup(*run.Group)
}

type RunGroupRooter struct {
	g       *run.Group
	runners []contract.Runner
	closers []contract.Closer
}

func NewRunGroupRooter() *RunGroupRooter {
	return &RunGroupRooter{
		g:       &run.Group{},
		runners: make([]contract.Runner, 0),
		closers: make([]contract.Closer, 0),
	}
}

func (r *RunGroupRooter) Name() contract.ModuleName {
	return "jigsaw.providers.RunGroup"
}

func (r *RunGroupRooter) Apply(c contract.C) error {
	for _, module := range c.Modules() {
		// Collect runners
		if runner, isRunner := module.(contract.Runner); isRunner {
			r.runners = append(r.runners, runner)
		}

		// Apply useRunGroup
		if useRunGroup, isUseRunGroup := module.(UseRunGroup); isUseRunGroup {
			useRunGroup.UseRunGroup(r.g)
		}
	}
	return c.Apply()
}

func (r *RunGroupRooter) Init(c contract.C) error {
	return c.Init()
}

func (r *RunGroupRooter) Close() {
	for _, closer := range r.closers {
		go closer.Close() // close in a new goroutine to avoid blocking the main thread
	}
}

func (r *RunGroupRooter) Run(ctx context.Context) error {
	for _, runner := range r.runners {
		_ctx, cancel := context.WithCancel(ctx)
		r.g.Add(func() error {
			return runner.Run(_ctx)
		}, func(err error) {
			cancel()
		})
		// add the cancel function to the closers
		r.closers = append(r.closers, helpers.FuncCloser(cancel))
	}
	return r.g.Run()
}

func (r *RunGroupRooter) Sort() int {
	return 9999
}
