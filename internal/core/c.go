package core

import (
	"context"
	"errors"
	"sync"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/internal/helpers"
)

var _ contract.C = (*C)(nil)

var ErrModuleAlreadyRegistered = errors.New("module already registered")

type C struct {
	rooter     contract.Rooter
	modules    helpers.Modules
	modulesMap map[contract.ModuleName]contract.Module

	mu sync.RWMutex

	log contract.Logger
}

func NewC(logger contract.Logger, rooter contract.Rooter, modules ...contract.Module) contract.C {
	c := &C{
		rooter:     rooter,
		modules:    make(helpers.Modules, 0),
		modulesMap: make(map[contract.ModuleName]contract.Module),
		log:        logger,
	}
	for _, module := range modules {
		c.Register(module)
	}
	return c
}

func (c *C) Register(module contract.Module) {
	c.mu.Lock()
	defer c.mu.Unlock()
	mw := helpers.NewModuleWrapper(module)
	if _, ok := c.modulesMap[mw.Name()]; ok {
		c.log.Error("[jigsaw.C] register module", ErrModuleAlreadyRegistered, "module", mw.Name())
		return
	}
	c.modulesMap[mw.Name()] = module
	c.log.Print("[jigsaw.C] register module", "module", mw.Name(), "sort", mw.Sort())
	c.modules = c.modules.Append(mw)
}

func (c *C) Modules() []contract.Module {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.modules.Sorted()
}

func (c *C) Init() error {
	c.log.Print("[jigsaw.C] init modules", "modules count", len(c.Modules()))
	for _, module := range c.Modules() {
		initer, isIniter := module.(contract.Initer)
		c.log.Print("[jigsaw.C] init module", "module", helpers.GetModuleName(module), "isIniter", isIniter)
		if !isIniter {
			continue
		}
		if err := initer.Init(c); err != nil {
			return err
		}
	}
	return nil
}

func (c *C) Apply() error {
	c.log.Print("[jigsaw.C] apply modules", "modules count", len(c.Modules()))
	for _, module := range c.Modules() {
		applier, isApplier := module.(contract.Applier)
		c.log.Print("[jigsaw.C] apply module", "module", helpers.GetModuleName(module), "isApplier", isApplier)
		if !isApplier {
			continue
		}
		if err := applier.Apply(c); err != nil {
			return err
		}
	}
	return nil
}

func (c *C) Run(ctx context.Context) error {
	c.rooter.Init(c)
	c.rooter.Apply(c)
	c.log.Print("[jigsaw.C] run modules")
	return c.rooter.Run(ctx)
}

func (c *C) Close() {
	for _, module := range c.Modules() {
		closer, isCloser := module.(contract.Closer)
		c.log.Print("[jigsaw.C] close module", "module", helpers.GetModuleName(module), "isCloser", isCloser)
		if !isCloser {
			continue
		}
		closer.Close()
	}
	c.rooter.Close()
}
