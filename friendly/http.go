package friendly

import (
	"context"
	"fmt"
	"net/http"

	"github.com/payme50rmb/jigsaw/contract"
)

var _ contract.Module = (*Http)(nil)
var _ contract.Runner = (*Http)(nil)
var _ contract.Closer = (*Http)(nil)
var _ contract.Initer = (*Http)(nil)
var _ contract.Applier = (*Http)(nil)
var _ contract.Nameable = (*Http)(nil)
var _ contract.Sortable = (*Http)(nil)

type UseHttp interface {
	UseHttp(handler http.Handler)
}

type Http struct {
	addr    string
	handler http.Handler
	server  *http.Server
}

func NewHttp(addr string, handler http.Handler) *Http {
	return &Http{addr: addr, handler: handler}
}

func (m *Http) Run(ctx context.Context) error {
	fmt.Println("Running HTTP server on", m.addr)
	return m.server.ListenAndServe()
}

func (m *Http) Close() {
	m.server.Shutdown(context.Background())
}

func (m *Http) Init(c contract.C) error {
	m.server = &http.Server{Addr: m.addr, Handler: m.handler}
	return nil
}

func (m *Http) Apply(c contract.C) error {
	for _, module := range c.Modules() {
		if u, ok := module.(UseHttp); ok {
			u.UseHttp(m.handler)
		}
	}
	return nil
}

func (m *Http) Name() contract.ModuleName {
	return "jigsaw.friendly.Http"
}

func (m *Http) Sort() int {
	return 9999
}
