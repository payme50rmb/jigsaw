package modules

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/payme50rmb/jigsaw/contract"
)

var _ contract.Module = (*Signal)(nil)
var _ contract.Runner = (*Signal)(nil)
var _ contract.Closer = (*Signal)(nil)
var _ contract.Applier = (*Signal)(nil)
var _ contract.Nameable = (*Signal)(nil)
var _ contract.Sortable = (*Signal)(nil)

type Signal struct {
	c    contract.C
	ch   chan os.Signal
	once sync.Once
}

func NewSignal() *Signal {
	return &Signal{}
}

func (m *Signal) Name() contract.ModuleName {
	return "jigsaw.modules.Signal"
}

func (m *Signal) Apply(c contract.C) error {
	m.c = c
	m.ch = make(chan os.Signal, 1)
	return nil
}

func (m *Signal) Run(ctx context.Context) error {
	signal.Notify(m.ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	select {
	case <-ctx.Done():
		m.c.Close()
		return nil
	case <-m.ch:
		m.c.Close()
		return nil
	}
}

func (m *Signal) Close() {
	m.once.Do(func() {
		if m.ch != nil {
			signal.Stop(m.ch)
			close(m.ch)
		}
	})
}

// Sort the signal module to the last
func (m *Signal) Sort() int {
	return 9999
}
