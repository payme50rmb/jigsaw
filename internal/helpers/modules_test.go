package helpers

import (
	"fmt"
	"sync"
	"testing"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/stretchr/testify/assert"
)

func TestNewModules(t *testing.T) {
	module1 := &MockModule{name: "module1", sort: 1}
	module2 := &MockModule{name: "module2", sort: 2}
	modules := []contract.Module{module1, module2}

	ms := NewModules(modules)
	assert.NotNil(t, ms)
	assert.Len(t, ms, 2)
}

func TestNewModules_Empty(t *testing.T) {
	ms := NewModules([]contract.Module{})
	assert.NotNil(t, ms)
	assert.Len(t, ms, 0)
}

func TestModules_Append(t *testing.T) {
	ms := NewModules([]contract.Module{})
	module := &MockModule{name: "test-module", sort: 1}

	ms = ms.Append(module)
	assert.Len(t, ms, 1)
}

func TestModules_Append_ModuleWrapper(t *testing.T) {
	ms := NewModules([]contract.Module{})
	module := &MockModule{name: "test-module", sort: 1}
	wrapper := NewModuleWrapper(module)

	ms = ms.Append(wrapper)
	assert.Len(t, ms, 1)
}

func TestModules_Len(t *testing.T) {
	module1 := &MockModule{name: "module1", sort: 1}
	module2 := &MockModule{name: "module2", sort: 2}
	ms := NewModules([]contract.Module{module1, module2})

	assert.Equal(t, 2, ms.Len())
}

func TestModules_Less(t *testing.T) {
	module1 := &MockModule{name: "module1", sort: 1}
	module2 := &MockModule{name: "module2", sort: 2}
	ms := NewModules([]contract.Module{module1, module2})

	// module1 should be less than module2 (sort 1 < sort 2)
	assert.True(t, ms.Less(0, 1))
	assert.False(t, ms.Less(1, 0))
}

func TestModules_Swap(t *testing.T) {
	module1 := &MockModule{name: "module1", sort: 1}
	module2 := &MockModule{name: "module2", sort: 2}
	ms := NewModules([]contract.Module{module1, module2})

	// Swap elements
	ms.Swap(0, 1)

	// Now module2 should be at index 0
	assert.Equal(t, "module2", string(ms[0].Name()))
	assert.Equal(t, "module1", string(ms[1].Name()))
}

func TestModules_Sorted(t *testing.T) {
	module1 := &MockModule{name: "module1", sort: 3}
	module2 := &MockModule{name: "module2", sort: 1}
	module3 := &MockModule{name: "module3", sort: 2}
	ms := NewModules([]contract.Module{module1, module2, module3})

	sorted := ms.Sorted()

	// Should be sorted by sort value
	assert.Equal(t, 1, GetModuleSort(sorted[0])) // sort: 1
	assert.Equal(t, 2, GetModuleSort(sorted[1])) // sort: 2
	assert.Equal(t, 3, GetModuleSort(sorted[2])) // sort: 3
}

func TestModules_Sorted_Empty(t *testing.T) {
	ms := NewModules([]contract.Module{})
	sorted := ms.Sorted()
	assert.Len(t, sorted, 0)
}

func TestModules_Sorted_Single(t *testing.T) {
	module := &MockModule{name: "single-module", sort: 1}
	ms := NewModules([]contract.Module{module})
	sorted := ms.Sorted()

	assert.Len(t, sorted, 1)
	assert.Equal(t, 1, GetModuleSort(sorted[0]))
}

func TestModules_Sorted_AlreadySorted(t *testing.T) {
	module1 := &MockModule{name: "module1", sort: 1}
	module2 := &MockModule{name: "module2", sort: 2}
	module3 := &MockModule{name: "module3", sort: 3}
	ms := NewModules([]contract.Module{module1, module2, module3})

	sorted := ms.Sorted()

	// Should remain sorted
	assert.Equal(t, 1, GetModuleSort(sorted[0]))
	assert.Equal(t, 2, GetModuleSort(sorted[1]))
	assert.Equal(t, 3, GetModuleSort(sorted[2]))
}

func TestModules_Sorted_ReverseOrder(t *testing.T) {
	module1 := &MockModule{name: "module1", sort: 3}
	module2 := &MockModule{name: "module2", sort: 2}
	module3 := &MockModule{name: "module3", sort: 1}
	ms := NewModules([]contract.Module{module1, module2, module3})

	sorted := ms.Sorted()

	// Should be sorted in ascending order
	assert.Equal(t, 1, GetModuleSort(sorted[0])) // sort: 1
	assert.Equal(t, 2, GetModuleSort(sorted[1])) // sort: 2
	assert.Equal(t, 3, GetModuleSort(sorted[2])) // sort: 3
}

func TestModules_Sorted_WithDuplicates(t *testing.T) {
	module1 := &MockModule{name: "module1", sort: 1}
	module2 := &MockModule{name: "module2", sort: 1} // Same sort value
	module3 := &MockModule{name: "module3", sort: 2}
	ms := NewModules([]contract.Module{module1, module2, module3})

	sorted := ms.Sorted()

	// Should handle duplicates gracefully
	assert.Len(t, sorted, 3)
	// Both modules with sort 1 should come before module with sort 2
	assert.True(t, GetModuleSort(sorted[0]) <= GetModuleSort(sorted[1]))
	assert.True(t, GetModuleSort(sorted[1]) <= GetModuleSort(sorted[2]))
}

func TestModules_Integration(t *testing.T) {
	// Test complete workflow
	modules := []contract.Module{
		&MockModule{name: "module3", sort: 3},
		&MockModule{name: "module1", sort: 1},
		&MockModule{name: "module2", sort: 2},
	}

	ms := NewModules(modules)
	assert.Len(t, ms, 3)

	// Add another module
	newModule := &MockModule{name: "module4", sort: 4}
	ms = ms.Append(newModule)
	assert.Len(t, ms, 4)

	// Sort modules
	sorted := ms.Sorted()
	assert.Len(t, sorted, 4)

	// Verify order
	for i := 1; i < len(sorted); i++ {
		assert.True(t, GetModuleSort(sorted[i-1]) <= GetModuleSort(sorted[i]))
	}
}

func TestModules_ConcurrentAccess(t *testing.T) {
	ms := NewModules([]contract.Module{})
	var mu sync.Mutex

	// Test concurrent append operations
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(i int) {
			module := &MockModule{name: fmt.Sprintf("module-%d", i), sort: i}
			mu.Lock()
			ms = ms.Append(module)
			mu.Unlock()
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Should have 10 modules
	assert.Len(t, ms, 10)
}
