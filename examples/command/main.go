package main

import (
	"context"
	"log"

	"github.com/payme50rmb/jigsaw"
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/modules"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jigsaw",
	Short: "Jigsaw is a tool for managing your project",
}

var _ contract.Module = (*MyModule)(nil)
var _ contract.Runner = (*MyModule)(nil)
var _ contract.Closer = (*MyModule)(nil)
var _ contract.Initer = (*MyModule)(nil)
var _ contract.Applier = (*MyModule)(nil)

type MyModule struct {
}

func (m *MyModule) Run(ctx context.Context) error {
	log.Println("MyModule started")
	<-ctx.Done()
	log.Println("MyModule stopped")
	return nil
}

func (m *MyModule) Close() {
	log.Println("MyModule closed")
}

func (m *MyModule) Init(c contract.C) error {
	log.Println("MyModule init")
	return nil
}

func (m *MyModule) Apply(c contract.C) error {
	log.Println("MyModule apply")
	return nil
}

func main() {
	c := jigsaw.New(jigsaw.CommandRooter(rootCmd))
	c.Register(modules.NewSignal())

	c.Register(&MyModule{})

	if err := c.Run(context.Background()); err != nil {
		log.Fatalf("failed to run: %v", err)
	}
}
