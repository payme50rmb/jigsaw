package modules

import (
	"context"
	"testing"
	"time"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/robfig/cron/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockC for testing
type MockC struct {
	modules     []contract.Module
	closeCalled bool
}

func (m *MockC) Modules() []contract.Module {
	return m.modules
}

func (m *MockC) Register(module contract.Module) {
	m.modules = append(m.modules, module)
}

func (m *MockC) Init() error {
	return nil
}

func (m *MockC) Apply() error {
	return nil
}

func (m *MockC) Run(ctx context.Context) error {
	return nil
}

func (m *MockC) Close() {
	m.closeCalled = true
}

// MockModule that implements UseCron
type MockUseCronModule struct {
	name      string
	useCalled bool
	cronUsed  *cron.Cron
}

func (m *MockUseCronModule) Name() contract.ModuleName {
	return contract.ModuleName(m.name)
}

func (m *MockUseCronModule) Sort() int {
	return 0
}

func (m *MockUseCronModule) UseCron(c *cron.Cron) {
	m.useCalled = true
	m.cronUsed = c
}

func TestNewCron(t *testing.T) {
	t.Run("with default options", func(t *testing.T) {
		cronModule := NewCron()
		assert.NotNil(t, cronModule)
		assert.NotNil(t, cronModule.cron)
	})

	t.Run("with custom options", func(t *testing.T) {
		cronModule := NewCron(cron.WithLocation(time.UTC))
		assert.NotNil(t, cronModule)
		assert.NotNil(t, cronModule.cron)
	})

	t.Run("with multiple options", func(t *testing.T) {
		cronModule := NewCron(
			cron.WithLocation(time.UTC),
			cron.WithSeconds(),
		)
		assert.NotNil(t, cronModule)
		assert.NotNil(t, cronModule.cron)
	})
}

func TestCron_Name(t *testing.T) {
	cronModule := NewCron()
	name := cronModule.Name()
	assert.Equal(t, contract.ModuleName("jigsaw.modules.Cron"), name)
}

func TestCron_Sort(t *testing.T) {
	cronModule := NewCron()
	sort := cronModule.Sort()
	assert.Equal(t, 0, sort)
}

func TestCron_Run(t *testing.T) {
	cronModule := NewCron()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := cronModule.Run(ctx)
	assert.NoError(t, err)
}

func TestCron_Run_WithContextCancellation(t *testing.T) {
	cronModule := NewCron()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := cronModule.Run(ctx)
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.GreaterOrEqual(t, duration, 10*time.Millisecond)
}

func TestCron_Close(t *testing.T) {
	cronModule := NewCron()

	// Start the cron in a goroutine
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		cronModule.Run(ctx)
	}()

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	// Close should stop the cron
	cronModule.Close()

	// Wait a bit to ensure it's stopped
	time.Sleep(10 * time.Millisecond)

	// Cancel context to clean up
	cancel()
}

func TestCron_Apply(t *testing.T) {
	cronModule := NewCron()

	// Create a mock module that implements UseCron
	mockModule := &MockUseCronModule{name: "test-module"}
	mockC := &MockC{modules: []contract.Module{mockModule}}

	err := cronModule.Apply(mockC)
	assert.NoError(t, err)
	assert.True(t, mockModule.useCalled)
	assert.Equal(t, cronModule.cron, mockModule.cronUsed)
}

func TestCron_Apply_WithoutUseCronModules(t *testing.T) {
	cronModule := NewCron()

	// Create a mock module that doesn't implement UseCron
	mockModule := &MockModule{name: "test-module"}
	mockC := &MockC{modules: []contract.Module{mockModule}}

	err := cronModule.Apply(mockC)
	assert.NoError(t, err)
}

func TestCron_Apply_WithMultipleModules(t *testing.T) {
	cronModule := NewCron()

	// Create multiple modules, some implementing UseCron
	useCronModule1 := &MockUseCronModule{name: "use-cron-1"}
	useCronModule2 := &MockUseCronModule{name: "use-cron-2"}
	regularModule := &MockModule{name: "regular-module"}

	mockC := &MockC{modules: []contract.Module{useCronModule1, regularModule, useCronModule2}}

	err := cronModule.Apply(mockC)
	assert.NoError(t, err)

	// Both UseCron modules should be called
	assert.True(t, useCronModule1.useCalled)
	assert.True(t, useCronModule2.useCalled)
	assert.Equal(t, cronModule.cron, useCronModule1.cronUsed)
	assert.Equal(t, cronModule.cron, useCronModule2.cronUsed)
}

func TestCron_Integration(t *testing.T) {
	cronModule := NewCron()

	// Create modules
	useCronModule := &MockUseCronModule{name: "use-cron-module"}
	regularModule := &MockModule{name: "regular-module"}

	mockC := &MockC{modules: []contract.Module{useCronModule, regularModule}}

	// Test Apply
	err := cronModule.Apply(mockC)
	require.NoError(t, err)
	assert.True(t, useCronModule.useCalled)

	// Test Run
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err = cronModule.Run(ctx)
	assert.NoError(t, err)

	// Test Close
	cronModule.Close()
}

func TestCron_ConcurrentAccess(t *testing.T) {
	cronModule := NewCron()

	// Test concurrent Apply calls
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(i int) {
			mockModule := &MockUseCronModule{name: "concurrent-module"}
			mockC := &MockC{modules: []contract.Module{mockModule}}
			cronModule.Apply(mockC)
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestCron_WithJobScheduling(t *testing.T) {
	cronModule := NewCron()

	// Add a job that runs every second
	jobExecuted := false
	_, err := cronModule.cron.AddFunc("* * * * * *", func() {
		jobExecuted = true
	})
	require.NoError(t, err)

	// Run for a short time
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go func() {
		cronModule.Run(ctx)
	}()

	// Wait for job to execute
	time.Sleep(1500 * time.Millisecond)
	cancel()

	// Give it a moment to execute
	time.Sleep(100 * time.Millisecond)

	assert.True(t, jobExecuted)
}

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
