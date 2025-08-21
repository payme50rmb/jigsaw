package modules

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/pkg/logger"
)

type Signal struct {
	c   contract.C
	log logger.Logger
}

func NewSignal() *Signal {
	return &Signal{
		log: logger.New("init", "pkg.modules.signal"),
	}
}

func (m *Signal) Name() contract.ModuleName {
	return "pkg.modules.signal"
}

func (m *Signal) Apply(c contract.C) error {
	m.c = c
	return nil
}

func (m *Signal) Run(ctx context.Context) error {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	select {
	case <-ctx.Done():
		m.log.Info("receive signal from context, shutting down")
		m.c.Close()
		return nil
	case sign := <-ch:
		m.log.F("signal", sign).Info("receive signal from os, shutting down")
		m.c.Close()
		return nil
	}
}

func (m *Signal) Sort() int {
	return 9999
}
