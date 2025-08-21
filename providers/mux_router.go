package providers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/spf13/viper"
)

type UseMuxRouter interface {
	UseMuxRouter(r *mux.Router)
}

type MuxRouterConfig struct {
	Addr string
}

type MuxRouterProvider struct {
	server   *http.Server
	router   *mux.Router
	isClosed bool
	done     chan struct{}
}

func NewMuxRouterProvider() *MuxRouterProvider {
	return &MuxRouterProvider{
		done: make(chan struct{}),
	}
}

func (p *MuxRouterProvider) Name() contract.ModuleName {
	return "jigsaw.providers.MuxRouterProvider"
}

func (p *MuxRouterProvider) Apply(c contract.C) error {
	if p.router == nil {
		p.router = mux.NewRouter()
	}
	for _, module := range c.Modules() {
		if m, ok := module.(UseMuxRouter); ok {
			m.UseMuxRouter(p.router)
		}
	}
	return nil
}

func (p *MuxRouterProvider) Run(ctx context.Context) error {
	if p.router == nil {
		return errors.New("the MuxRouterProvider is not register any router")
	}
	var cfg MuxRouterConfig
	err := viper.UnmarshalKey("http", &cfg)
	if err != nil {
		return err
	}
	p.server = &http.Server{
		Addr:    cfg.Addr,
		Handler: p.router,
	}
	errCh := make(chan error)
	go func() {
		if err := p.server.ListenAndServe(); err != nil {
			errCh <- err
			return
		}
		p.done <- struct{}{}
	}()
	for {
		select {
		case e := <-errCh:
			return e
		case <-ctx.Done():
			p.Close()
			return nil
		case <-p.done:
			p.Close()
			return nil
		}
	}
}

func (p *MuxRouterProvider) Close() {
	if p.isClosed {
		return
	}
	defer func() {
		p.isClosed = true
	}()
	if p.server != nil {
		_ = p.server.Close()
	}
}
