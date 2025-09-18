package modules

import (
	"context"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/robfig/cron/v3"
)

var _ contract.Module = (*Cron)(nil)
var _ contract.Runner = (*Cron)(nil)
var _ contract.Closer = (*Cron)(nil)
var _ contract.Provider = (*Cron)(nil)
var _ contract.Nameable = (*Cron)(nil)
var _ contract.Sortable = (*Cron)(nil)

type UseCron interface {
	UseCron(*cron.Cron)
}

type Cron struct {
	cron *cron.Cron
}

func NewCron(opts ...cron.Option) *Cron {
	if len(opts) == 0 {
		opts = append(opts, cron.WithSeconds())
	}
	return &Cron{cron: cron.New(opts...)}
}

func (m *Cron) Name() contract.ModuleName {
	return "jigsaw.modules.Cron"
}

func (m *Cron) Run(ctx context.Context) error {
	m.cron.Start()
	<-ctx.Done()
	return nil
}

func (m *Cron) Close() {
	m.cron.Stop()
}

func (m *Cron) Apply(c contract.C) error {
	for _, module := range c.Modules() {
		if u, ok := module.(UseCron); ok {
			u.UseCron(m.cron)
		}
	}
	return nil
}

func (m *Cron) Sort() int {
	return 0
}
