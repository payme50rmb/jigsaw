package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/payme50rmb/jigsaw"
	"github.com/payme50rmb/jigsaw/friendly"
	"github.com/payme50rmb/jigsaw/modules"
)

func MuxRouterProvider() *friendly.Http {
	return friendly.NewHttp(":8080", mux.NewRouter())
}

type MyModule struct {
}

func (m *MyModule) UseHttp(handler http.Handler) {
	r := handler.(*mux.Router)
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	})
}

func main() {
	c := jigsaw.New(jigsaw.RunGroupRooter())
	c.Register(modules.NewSignal())

	c.Register(MuxRouterProvider())
	c.Register(&MyModule{})

	if err := c.Run(context.Background()); err != nil {
		log.Fatalf("failed to run: %v", err)
	}
}
