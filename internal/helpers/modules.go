package helpers

import (
	"sort"

	"github.com/payme50rmb/jigsaw/contract"
)

type Modules []*ModuleWrapper

func NewModules(modules []contract.Module) Modules {
	ms := make(Modules, 0)
	for _, module := range modules {
		ms = ms.Append(module)
	}
	return ms
}

func (ms Modules) Append(module contract.Module) Modules {
	if mw, ok := module.(*ModuleWrapper); ok {
		return append(ms, mw)
	}
	return append(ms, NewModuleWrapper(module))
}

func (ms Modules) Len() int {
	return len(ms)
}

func (ms Modules) Less(i, j int) bool {
	return ms[i].Sort() < ms[j].Sort()
}

func (ms Modules) Swap(i, j int) {
	ms[i], ms[j] = ms[j], ms[i]
}

func (ms Modules) Sorted() []contract.Module {
	sort.Sort(ms)
	modules := make([]contract.Module, 0, len(ms))
	for _, m := range ms {
		modules = append(modules, m.Module())
	}
	return modules
}
