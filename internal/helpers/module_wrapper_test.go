package helpers

import (
	"testing"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/stretchr/testify/assert"
)

// MockModule for testing
type MockModule struct {
	name string
	sort int
}

func (m *MockModule) Name() contract.ModuleName {
	return contract.ModuleName(m.name)
}

func (m *MockModule) Sort() int {
	return m.sort
}

// MockModuleWithoutInterfaces for testing
type MockModuleWithoutInterfaces struct{}

func TestNewModuleWrapper(t *testing.T) {
	module := &MockModule{name: "test-module", sort: 5}
	wrapper := NewModuleWrapper(module)

	assert.NotNil(t, wrapper)
	assert.Equal(t, module, wrapper.ref)
	assert.Equal(t, contract.ModuleName("test-module"), wrapper.name)
	assert.Equal(t, 5, wrapper.sort)
}

func TestNewModuleWrapper_WithoutInterfaces(t *testing.T) {
	module := &MockModuleWithoutInterfaces{}
	wrapper := NewModuleWrapper(module)

	assert.NotNil(t, wrapper)
	assert.Equal(t, module, wrapper.ref)
	assert.Equal(t, contract.ModuleName("*helpers.MockModuleWithoutInterfaces"), wrapper.name)
	assert.Equal(t, 0, wrapper.sort)
}

func TestNewModuleWrapperWithName(t *testing.T) {
	module := &MockModule{name: "original-name", sort: 3}
	wrapper := NewModuleWrapperWithName(module, "custom-name")

	assert.NotNil(t, wrapper)
	assert.Equal(t, module, wrapper.ref)
	assert.Equal(t, contract.ModuleName("custom-name"), wrapper.name)
	assert.Equal(t, 3, wrapper.sort)
}

func TestNewModuleWrapperWithSort(t *testing.T) {
	module := &MockModule{name: "test-module", sort: 1}
	wrapper := NewModuleWrapperWithSort(module, 5)

	assert.NotNil(t, wrapper)
	assert.Equal(t, module, wrapper.ref)
	assert.Equal(t, contract.ModuleName("test-module"), wrapper.name)
	assert.Equal(t, 5, wrapper.sort)
}

func TestNewModuleWrapperWithNameAndSort(t *testing.T) {
	module := &MockModule{name: "original-name", sort: 1}
	wrapper := NewModuleWrapperWithNameAndSort(module, "custom-name", 7)

	assert.NotNil(t, wrapper)
	assert.Equal(t, module, wrapper.ref)
	assert.Equal(t, contract.ModuleName("custom-name"), wrapper.name)
	assert.Equal(t, 7, wrapper.sort)
}

func TestModuleWrapper_Sort(t *testing.T) {
	module := &MockModule{name: "test-module", sort: 3}
	wrapper := NewModuleWrapper(module)

	assert.Equal(t, 3, wrapper.Sort())
}

func TestModuleWrapper_Name(t *testing.T) {
	module := &MockModule{name: "test-module", sort: 3}
	wrapper := NewModuleWrapper(module)

	assert.Equal(t, contract.ModuleName("test-module"), wrapper.Name())
}

func TestModuleWrapper_Module(t *testing.T) {
	module := &MockModule{name: "test-module", sort: 3}
	wrapper := NewModuleWrapper(module)

	assert.Equal(t, module, wrapper.Module())
}

func TestGetModuleName(t *testing.T) {
	t.Run("with Nameable interface", func(t *testing.T) {
		module := &MockModule{name: "nameable-module", sort: 1}
		name := GetModuleName(module)
		assert.Equal(t, contract.ModuleName("nameable-module"), name)
	})

	t.Run("without Nameable interface", func(t *testing.T) {
		module := &MockModuleWithoutInterfaces{}
		name := GetModuleName(module)
		assert.Equal(t, contract.ModuleName("*helpers.MockModuleWithoutInterfaces"), name)
	})

	t.Run("with pointer type", func(t *testing.T) {
		module := &MockModule{name: "pointer-module", sort: 1}
		name := GetModuleName(module)
		assert.Equal(t, contract.ModuleName("pointer-module"), name)
	})
}

func TestGetModuleSort(t *testing.T) {
	t.Run("with Sortable interface", func(t *testing.T) {
		module := &MockModule{name: "sortable-module", sort: 5}
		sort := GetModuleSort(module)
		assert.Equal(t, 5, sort)
	})

	t.Run("without Sortable interface", func(t *testing.T) {
		module := &MockModuleWithoutInterfaces{}
		sort := GetModuleSort(module)
		assert.Equal(t, 0, sort)
	})

	t.Run("with zero sort value", func(t *testing.T) {
		module := &MockModule{name: "zero-sort-module", sort: 0}
		sort := GetModuleSort(module)
		assert.Equal(t, 0, sort)
	})

	t.Run("with negative sort value", func(t *testing.T) {
		module := &MockModule{name: "negative-sort-module", sort: -1}
		sort := GetModuleSort(module)
		assert.Equal(t, -1, sort)
	})
}

func TestModuleWrapper_Integration(t *testing.T) {
	// Test complete workflow
	module := &MockModule{name: "integration-module", sort: 10}
	wrapper := NewModuleWrapper(module)

	// Test all methods
	assert.Equal(t, contract.ModuleName("integration-module"), wrapper.Name())
	assert.Equal(t, 10, wrapper.Sort())
	assert.Equal(t, module, wrapper.Module())

	// Test with custom name and sort
	customWrapper := NewModuleWrapperWithNameAndSort(module, "custom-name", 20)
	assert.Equal(t, contract.ModuleName("custom-name"), customWrapper.Name())
	assert.Equal(t, 20, customWrapper.Sort())
	assert.Equal(t, module, customWrapper.Module())
}

func TestModuleWrapper_EdgeCases(t *testing.T) {
	t.Run("nil module", func(t *testing.T) {
		wrapper := NewModuleWrapper(nil)
		assert.NotNil(t, wrapper)
		assert.Nil(t, wrapper.ref)
		assert.Equal(t, contract.ModuleName("<nil>"), wrapper.name)
		assert.Equal(t, 0, wrapper.sort)
	})

	t.Run("empty name", func(t *testing.T) {
		module := &MockModule{name: "", sort: 1}
		wrapper := NewModuleWrapper(module)
		assert.Equal(t, contract.ModuleName(""), wrapper.Name())
	})

	t.Run("zero sort", func(t *testing.T) {
		module := &MockModule{name: "zero-sort", sort: 0}
		wrapper := NewModuleWrapper(module)
		assert.Equal(t, 0, wrapper.Sort())
	})
}

func TestModuleWrapper_TypeReflection(t *testing.T) {
	t.Run("struct type", func(t *testing.T) {
		module := &MockModuleWithoutInterfaces{}
		name := GetModuleName(module)
		// Should get the type name via reflection
		assert.Contains(t, string(name), "MockModuleWithoutInterfaces")
	})

	t.Run("interface type", func(t *testing.T) {
		var module contract.Module = &MockModule{name: "interface-module", sort: 1}
		name := GetModuleName(module)
		// Should get the name from Nameable interface, not type name
		assert.Equal(t, contract.ModuleName("interface-module"), name)
	})
}
