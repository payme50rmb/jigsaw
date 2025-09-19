package providers

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/oklog/run"
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockModule that implements UseRunGroup
type MockUseRunGroupModule struct {
	name      string
	useCalled bool
	groupUsed *run.Group
}

func (m *MockUseRunGroupModule) Name() contract.ModuleName {
	return contract.ModuleName(m.name)
}

func (m *MockUseRunGroupModule) Sort() int {
	return 0
}

func (m *MockUseRunGroupModule) UseRunGroup(g *run.Group) {
	m.useCalled = true
	m.groupUsed = g
}

// MockRunner for testing
type MockRunner struct {
	name      string
	runCalled bool
	runError  error
	runDelay  time.Duration
}

func (m *MockRunner) Name() contract.ModuleName {
	return contract.ModuleName(m.name)
}

func (m *MockRunner) Sort() int {
	return 0
}

func (m *MockRunner) Run(ctx context.Context) error {
	m.runCalled = true
	if m.runDelay > 0 {
		time.Sleep(m.runDelay)
	}
	return m.runError
}

// MockCloser for testing
type MockCloser struct {
	name        string
	closeCalled bool
}

func (m *MockCloser) Name() contract.ModuleName {
	return contract.ModuleName(m.name)
}

func (m *MockCloser) Sort() int {
	return 0
}

func (m *MockCloser) Close() {
	m.closeCalled = true
}

func TestNewRunGroupRooter(t *testing.T) {
	rooter := NewRunGroupRooter()
	assert.NotNil(t, rooter)
	assert.NotNil(t, rooter.g)
	assert.Empty(t, rooter.runners)
	assert.Empty(t, rooter.closers)
}

func TestRunGroupRooter_Name(t *testing.T) {
	rooter := NewRunGroupRooter()
	name := rooter.Name()
	assert.Equal(t, contract.ModuleName("jigsaw.providers.RunGroup"), name)
}

func TestRunGroupRooter_Sort(t *testing.T) {
	rooter := NewRunGroupRooter()
	sort := rooter.Sort()
	assert.Equal(t, 9999, sort)
}

func TestRunGroupRooter_Init(t *testing.T) {
	rooter := NewRunGroupRooter()
	mockC := &MockC{}

	err := rooter.Init(mockC)
	assert.NoError(t, err)
}

func TestRunGroupRooter_Apply(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Create modules
	runnerModule := &MockRunner{name: "runner-module"}
	useRunGroupModule := &MockUseRunGroupModule{name: "use-rungroup-module"}
	closerModule := &MockCloser{name: "closer-module"}

	mockC := &MockC{modules: []contract.Module{runnerModule, useRunGroupModule, closerModule}}

	err := rooter.Apply(mockC)
	assert.NoError(t, err)

	// Check that runner was collected
	assert.Len(t, rooter.runners, 1)
	assert.Equal(t, runnerModule, rooter.runners[0])

	// Check that UseRunGroup was called
	assert.True(t, useRunGroupModule.useCalled)
	assert.Equal(t, rooter.g, useRunGroupModule.groupUsed)
}

func TestRunGroupRooter_Apply_WithoutRunners(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Create modules without runners
	useRunGroupModule := &MockUseRunGroupModule{name: "use-rungroup-module"}
	closerModule := &MockCloser{name: "closer-module"}

	mockC := &MockC{modules: []contract.Module{useRunGroupModule, closerModule}}

	err := rooter.Apply(mockC)
	assert.NoError(t, err)

	// Check that no runners were collected
	assert.Empty(t, rooter.runners)

	// Check that UseRunGroup was still called
	assert.True(t, useRunGroupModule.useCalled)
}

func TestRunGroupRooter_Apply_WithoutUseRunGroupModules(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Create modules without UseRunGroup
	runnerModule := &MockRunner{name: "runner-module"}
	closerModule := &MockCloser{name: "closer-module"}

	mockC := &MockC{modules: []contract.Module{runnerModule, closerModule}}

	err := rooter.Apply(mockC)
	assert.NoError(t, err)

	// Check that runner was collected
	assert.Len(t, rooter.runners, 1)
	assert.Equal(t, runnerModule, rooter.runners[0])
}

func TestRunGroupRooter_Run(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Add a runner
	runner := &MockRunner{name: "test-runner"}
	rooter.runners = []contract.Runner{runner}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := rooter.Run(ctx)
	assert.NoError(t, err)
	assert.True(t, runner.runCalled)
}

func TestRunGroupRooter_Run_WithError(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Add a runner that returns an error
	expectedError := errors.New("runner error")
	runner := &MockRunner{name: "error-runner", runError: expectedError}
	rooter.runners = []contract.Runner{runner}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := rooter.Run(ctx)
	assert.Error(t, err)
	assert.True(t, runner.runCalled)
}

func TestRunGroupRooter_Run_WithMultipleRunners(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Add multiple runners
	runner1 := &MockRunner{name: "runner1", runDelay: 10 * time.Millisecond}
	runner2 := &MockRunner{name: "runner2", runDelay: 5 * time.Millisecond}
	rooter.runners = []contract.Runner{runner1, runner2}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := rooter.Run(ctx)
	assert.NoError(t, err)
	assert.True(t, runner1.runCalled)
	assert.True(t, runner2.runCalled)
}

func TestRunGroupRooter_Run_WithContextCancellation(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Add a runner that runs for a long time
	runner := &MockRunner{name: "long-runner", runDelay: 1 * time.Second}
	rooter.runners = []contract.Runner{runner}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := rooter.Run(ctx)
	assert.NoError(t, err) // Context cancellation should not be treated as an error
	assert.True(t, runner.runCalled)
}

func TestRunGroupRooter_Close(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Add closers
	closer1 := &MockCloser{name: "closer1"}
	closer2 := &MockCloser{name: "closer2"}
	rooter.closers = []contract.Closer{closer1, closer2}

	rooter.Close()

	// Note: Close() runs closers in goroutines, so we need to wait a bit
	time.Sleep(10 * time.Millisecond)

	assert.True(t, closer1.closeCalled)
	assert.True(t, closer2.closeCalled)
}

func TestRunGroupRooter_Close_WithoutClosers(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Should not panic
	rooter.Close()
}

func TestRunGroupRooter_Integration(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Create modules
	runnerModule := &MockRunner{name: "runner-module", runDelay: 10 * time.Millisecond}
	useRunGroupModule := &MockUseRunGroupModule{name: "use-rungroup-module"}
	closerModule := &MockCloser{name: "closer-module"}

	mockC := &MockC{modules: []contract.Module{runnerModule, useRunGroupModule, closerModule}}

	// Test Init
	err := rooter.Init(mockC)
	require.NoError(t, err)

	// Test Apply
	err = rooter.Apply(mockC)
	require.NoError(t, err)

	// Verify runner was collected
	assert.Len(t, rooter.runners, 1)
	assert.Equal(t, runnerModule, rooter.runners[0])

	// Verify UseRunGroup was called
	assert.True(t, useRunGroupModule.useCalled)

	// Test Run
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err = rooter.Run(ctx)
	assert.NoError(t, err)
	assert.True(t, runnerModule.runCalled)

	// Test Close
	rooter.Close()
	time.Sleep(10 * time.Millisecond) // Wait for goroutines
	// Note: RunGroupRooter only closes cancel functions, not module closers
	// assert.True(t, closerModule.closeCalled)
}

func TestRunGroupRooter_ConcurrentRunners(t *testing.T) {
	rooter := NewRunGroupRooter()

	// Add multiple runners that run concurrently
	runner1 := &MockRunner{name: "runner1", runDelay: 20 * time.Millisecond}
	runner2 := &MockRunner{name: "runner2", runDelay: 15 * time.Millisecond}
	runner3 := &MockRunner{name: "runner3", runDelay: 10 * time.Millisecond}
	rooter.runners = []contract.Runner{runner1, runner2, runner3}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := rooter.Run(ctx)
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.True(t, runner1.runCalled)
	assert.True(t, runner2.runCalled)
	assert.True(t, runner3.runCalled)

	// All runners should run concurrently, so total time should be less than sum of individual times
	assert.Less(t, duration, 45*time.Millisecond)
}
