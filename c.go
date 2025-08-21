package jigsaw

import (
	"context"
	"reflect"
	"sync"

	"github.com/payme50rmb/jigsaw/contract"
)

type C struct {
	modules sync.Map
	rooter  contract.Rooter
}

func (c *C) Modules() []contract.Module {
	modules := make([]contract.Module, 0)
	c.modules.Range(func(key, value interface{}) bool {
		modules = append(modules, value.(contract.Module))
		return true
	})
	return NewModules(modules).Sorted()
}

func (c *C) Register(module contract.Module) {
	name := moduleName(module)
	if _, ok := c.modules.Load(name); ok {
		panic("module " + name + " duplicated")
	}
	if initer, isIniter := module.(contract.Initer); isIniter {
		panicIf(initer.Init())
	}
	c.modules.Store(name, module)
}

func (c *C) Run(ctx context.Context) error {
	panicIf(c.rooter.Apply(c))
	panicIf(c.Apply(nil))
	return c.rooter.Run(ctx)
}

func (c *C) Close() {
	wg := sync.WaitGroup{}
	for _, module := range c.Modules() {
		closer, isCloser := module.(contract.Closer)
		if !isCloser {
			continue
		}
		wg.Add(1)
		go func() {
			closer.Close()
			wg.Done()
		}()
	}
	wg.Wait()
	c.rooter.Close()
}

func (c *C) Init() error {
	for _, module := range c.Modules() {
		if initer, isIniter := module.(contract.Initer); isIniter {
			err := initer.Init()
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *C) Apply(_ contract.C) error {
	for _, module := range c.Modules() {
		applier, ok := module.(contract.Provider)
		if !ok {
			continue
		}
		err := applier.Apply(c)
		if err != nil {
			return err
		}
	}
	return nil
}

func panicIf(err error) {
	if err != nil {
		panic(err)
	}
}

func moduleName(module contract.Module) string {
	name := ""
	if mt, ok := module.(contract.Nameable); ok {
		name = string(mt.Name())
	} else {
		typ := reflect.TypeOf(module).Elem()
		name = typ.String()
	}
	return name
}
