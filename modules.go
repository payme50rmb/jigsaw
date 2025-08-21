package jigsaw

import (
	"sort"

	"github.com/payme50rmb/jigsaw/contract"
)

type zeroSortable struct {
	ref contract.Module
}

func (z *zeroSortable) Sort() int {
	return 0
}

func newZeroSortable(module contract.Module) contract.Sortable {
	return &zeroSortable{ref: module}
}

type Modules []contract.Sortable

func NewModules(modules []contract.Module) Modules {
	sortables := make([]contract.Sortable, 0, len(modules))
	for _, module := range modules {
		if sortable, isSortable := module.(contract.Sortable); isSortable {
			sortables = append(sortables, sortable)
			continue
		}
		sortables = append(sortables, newZeroSortable(module))
	}
	return sortables
}

func (s Modules) Len() int {
	return len(s)
}

func (s Modules) Less(i, j int) bool {
	return s[i].Sort() < s[j].Sort()
}

func (s Modules) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func (s Modules) Sorted() []contract.Module {
	sort.Sort(s)
	ms := make([]contract.Module, 0, len(s))
	for _, m := range s {
		if _m, ok := m.(*zeroSortable); ok {
			ms = append(ms, _m.ref)
			continue
		}
		ms = append(ms, m)
	}
	return ms
}
