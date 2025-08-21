package providers

import (
	"context"

	"github.com/payme50rmb/jigsaw/contract"
	logger2 "github.com/payme50rmb/jigsaw/pkg/logger"
	"github.com/robfig/cron/v3"
)

type UseCron interface {
	UseCron(cron *cron.Cron)
}

type CronProvider struct {
	cron *cron.Cron
	log  logger2.Logger
}

func NewCronProvider() *CronProvider {
	return &CronProvider{
		cron: cron.New(cron.WithSeconds()),
		log:  logger2.New("init", "pkg.providers.CronProvider"),
	}
}

func (p *CronProvider) Name() contract.ModuleName {
	return "pkg.providers.CronProvider"
}

func (p *CronProvider) Apply(c contract.C) error {
	for _, module := range c.Modules() {
		if m, ok := module.(UseCron); ok {
			m.UseCron(p.cron)
		}
	}
	return nil
}

func (p *CronProvider) Run(ctx context.Context) error {
	go func() {
		p.log.Info("cron provider run")
		p.cron.Start()
	}()
	<-ctx.Done()
	p.log.Info("cron provider stop")
	p.cron.Stop()
	return nil
}
