package helpers

import (
	"reflect"

	"github.com/payme50rmb/jigsaw/contract"
)

type ModuleWrapper struct {
	ref  contract.Module
	sort int
	name contract.ModuleName
}

func (m *ModuleWrapper) Sort() int {
	return m.sort
}

func (m *ModuleWrapper) Name() contract.ModuleName {
	return m.name
}

func (m *ModuleWrapper) Module() contract.Module {
	return m.ref
}

func NewModuleWrapper(module contract.Module) *ModuleWrapper {
	return NewModuleWrapperWithNameAndSort(module, GetModuleName(module), GetModuleSort(module))
}

func NewModuleWrapperWithName(module contract.Module, name contract.ModuleName) *ModuleWrapper {
	return NewModuleWrapperWithNameAndSort(module, name, GetModuleSort(module))
}

func NewModuleWrapperWithSort(module contract.Module, sort int) *ModuleWrapper {
	return NewModuleWrapperWithNameAndSort(module, GetModuleName(module), sort)
}

func NewModuleWrapperWithNameAndSort(module contract.Module, name contract.ModuleName, sort int) *ModuleWrapper {
	return &ModuleWrapper{ref: module, sort: sort, name: name}
}

func GetModuleName(module contract.Module) contract.ModuleName {
	if module == nil {
		return "<nil>"
	}
	if nameable, isNameable := module.(contract.Nameable); isNameable {
		return nameable.Name()
	}
	return contract.ModuleName(reflect.TypeOf(module).String())
}

func GetModuleSort(module contract.Module) int {
	if sortable, isSortable := module.(contract.Sortable); isSortable {
		return sortable.Sort()
	}
	return 0
}
