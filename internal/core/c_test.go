package core

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/stretchr/testify/assert"
)

// MockRooter for testing
type MockRooter struct {
	initCalled  bool
	applyCalled bool
	runCalled   bool
	closeCalled bool
	initError   error
	applyError  error
	runError    error
}

func (m *MockRooter) Name() contract.ModuleName {
	return "mock.rooter"
}

func (m *MockRooter) Sort() int {
	return 0
}

func (m *MockRooter) Init(c contract.C) error {
	m.initCalled = true
	return m.initError
}

func (m *MockRooter) Apply(c contract.C) error {
	m.applyCalled = true
	return m.applyError
}

func (m *MockRooter) Run(ctx context.Context) error {
	m.runCalled = true
	return m.runError
}

func (m *MockRooter) Close() {
	m.closeCalled = true
}

// MockLogger for testing
type MockLogger struct {
	Messages []string
}

func (m *MockLogger) Print(msg string, kvs ...any) {
	m.Messages = append(m.Messages, "print")
}

func (m *MockLogger) Error(msg string, err error, kvs ...any) {
	m.Messages = append(m.Messages, "error")
}

// MockModule for testing
type MockModule struct {
	name        string
	sort        int
	initError   error
	applyError  error
	runError    error
	initCalled  bool
	applyCalled bool
	runCalled   bool
	closeCalled bool
}

func (m *MockModule) Name() contract.ModuleName {
	return contract.ModuleName(m.name)
}

func (m *MockModule) Sort() int {
	return m.sort
}

func (m *MockModule) Run(ctx context.Context) error {
	m.runCalled = true
	return m.runError
}

func (m *MockModule) Close() {
	m.closeCalled = true
}

func (m *MockModule) Init(c contract.C) error {
	m.initCalled = true
	return m.initError
}

func (m *MockModule) Apply(c contract.C) error {
	m.applyCalled = true
	return m.applyError
}

func TestNewC(t *testing.T) {
	mockLogger := &MockLogger{}
	mockRooter := &MockRooter{}

	t.Run("without modules", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		assert.NotNil(t, c)
		assert.Empty(t, c.Modules())
	})

	t.Run("with modules", func(t *testing.T) {
		module1 := &MockModule{name: "module1", sort: 1}
		module2 := &MockModule{name: "module2", sort: 2}

		c := NewC(mockLogger, mockRooter, module1, module2)
		assert.NotNil(t, c)
		assert.Len(t, c.Modules(), 2)
	})
}

func TestRegister(t *testing.T) {
	mockLogger := &MockLogger{}
	mockRooter := &MockRooter{}

	t.Run("register single module", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		module := &MockModule{name: "test-module", sort: 1}
		c.Register(module)

		modules := c.Modules()
		assert.Len(t, modules, 1)
		assert.Equal(t, module, modules[0])
	})

	t.Run("register duplicate module", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		module1 := &MockModule{name: "duplicate-module", sort: 1}
		module2 := &MockModule{name: "duplicate-module", sort: 1} // Same name, different instance
		c.Register(module1)
		c.Register(module2) // Register module with same name again

		modules := c.Modules()
		assert.Len(t, modules, 1) // Should still be 1, not 2
	})

	t.Run("register multiple modules with different sort orders", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		module1 := &MockModule{name: "module1", sort: 3}
		module2 := &MockModule{name: "module2", sort: 1}
		module3 := &MockModule{name: "module3", sort: 2}

		c.Register(module1)
		c.Register(module2)
		c.Register(module3)

		modules := c.Modules()
		assert.Len(t, modules, 3)
		// Should be sorted by sort order
		assert.Equal(t, module2, modules[0])
		assert.Equal(t, module3, modules[1])
		assert.Equal(t, module1, modules[2])
	})
}

func TestModules(t *testing.T) {
	mockLogger := &MockLogger{}
	mockRooter := &MockRooter{}
	c := NewC(mockLogger, mockRooter)

	module1 := &MockModule{name: "module1", sort: 2}
	module2 := &MockModule{name: "module2", sort: 1}

	c.Register(module1)
	c.Register(module2)

	modules := c.Modules()
	assert.Len(t, modules, 2)
	// Should be sorted by sort order
	assert.Equal(t, module2, modules[0])
	assert.Equal(t, module1, modules[1])
}

func TestInit(t *testing.T) {
	mockLogger := &MockLogger{}
	mockRooter := &MockRooter{}

	t.Run("init without modules", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		err := c.Init()
		assert.NoError(t, err)
		// Note: rooter.Init() is called in Run(), not in Init()
	})

	t.Run("init with modules that implement Initer", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		module := &MockModule{name: "init-module", sort: 1}
		c.Register(module)

		err := c.Init()
		assert.NoError(t, err)
		// Note: rooter.Init() is called in Run(), not in Init()
		assert.True(t, module.initCalled)
	})

	t.Run("init with module that returns error", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		expectedError := errors.New("init error")
		module := &MockModule{name: "error-module", sort: 1, initError: expectedError}
		c.Register(module)

		err := c.Init()
		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
		assert.True(t, module.initCalled)
	})

	t.Run("init with rooter that returns error", func(t *testing.T) {
		expectedError := errors.New("rooter init error")
		mockRooter := &MockRooter{initError: expectedError}
		c := NewC(mockLogger, mockRooter)

		err := c.Init()
		assert.NoError(t, err) // Init() doesn't call rooter.Init()
		// rooter.Init() is called in Run()
	})
}

func TestApply(t *testing.T) {
	mockLogger := &MockLogger{}
	mockRooter := &MockRooter{}

	t.Run("apply without modules", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		err := c.Apply()
		assert.NoError(t, err)
		// Note: rooter.Apply() is called in Run(), not in Apply()
	})

	t.Run("apply with modules that implement Applier", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		module := &MockModule{name: "apply-module", sort: 1}
		c.Register(module)

		err := c.Apply()
		assert.NoError(t, err)
		// Note: rooter.Apply() is called in Run(), not in Apply()
		assert.True(t, module.applyCalled)
	})

	t.Run("apply with module that returns error", func(t *testing.T) {
		c := NewC(mockLogger, mockRooter)
		expectedError := errors.New("apply error")
		module := &MockModule{name: "error-module", sort: 1, applyError: expectedError}
		c.Register(module)

		err := c.Apply()
		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
		assert.True(t, module.applyCalled)
	})

	t.Run("apply with rooter that returns error", func(t *testing.T) {
		expectedError := errors.New("rooter apply error")
		mockRooter := &MockRooter{applyError: expectedError}
		c := NewC(mockLogger, mockRooter)

		err := c.Apply()
		assert.NoError(t, err) // Apply() doesn't call rooter.Apply()
		// rooter.Apply() is called in Run()
	})
}

func TestRun(t *testing.T) {
	mockLogger := &MockLogger{}

	t.Run("run with successful rooter", func(t *testing.T) {
		mockRooter := &MockRooter{}
		c := NewC(mockLogger, mockRooter)

		ctx := context.Background()
		err := c.Run(ctx)
		assert.NoError(t, err)
		assert.True(t, mockRooter.initCalled)
		assert.True(t, mockRooter.applyCalled)
		assert.True(t, mockRooter.runCalled)
	})

	t.Run("run with rooter that returns error", func(t *testing.T) {
		expectedError := errors.New("run error")
		mockRooter := &MockRooter{runError: expectedError}
		c := NewC(mockLogger, mockRooter)

		ctx := context.Background()
		err := c.Run(ctx)
		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
	})
}

func TestClose(t *testing.T) {
	mockLogger := &MockLogger{}

	t.Run("close without modules", func(t *testing.T) {
		mockRooter := &MockRooter{}
		c := NewC(mockLogger, mockRooter)

		c.Close()
		assert.True(t, mockRooter.closeCalled)
	})

	t.Run("close with modules that implement Closer", func(t *testing.T) {
		mockRooter := &MockRooter{}
		c := NewC(mockLogger, mockRooter)
		module := &MockModule{name: "close-module", sort: 1}
		c.Register(module)

		c.Close()
		assert.True(t, mockRooter.closeCalled)
		assert.True(t, module.closeCalled)
	})
}

func TestErrModuleAlreadyRegistered(t *testing.T) {
	mockLogger := &MockLogger{}
	mockRooter := &MockRooter{}
	c := NewC(mockLogger, mockRooter)

	module := &MockModule{name: "duplicate-module", sort: 1}
	c.Register(module)
	c.Register(module) // Register same module again

	// Should not panic and should log error
	assert.Len(t, c.Modules(), 1)
	assert.Contains(t, mockLogger.Messages, "error")
}

func TestConcurrentAccess(t *testing.T) {
	mockLogger := &MockLogger{}
	mockRooter := &MockRooter{}
	c := NewC(mockLogger, mockRooter)

	// Test concurrent registration
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(i int) {
			module := &MockModule{name: fmt.Sprintf("concurrent-module-%d", i), sort: i}
			c.Register(module)
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Should have 10 modules registered
	assert.Len(t, c.Modules(), 10)
}
