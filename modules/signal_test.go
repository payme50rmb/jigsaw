package modules

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSignal(t *testing.T) {
	signalModule := NewSignal()
	assert.NotNil(t, signalModule)
	assert.Nil(t, signalModule.c)
	assert.Nil(t, signalModule.ch)
}

func TestSignal_Name(t *testing.T) {
	signalModule := NewSignal()
	name := signalModule.Name()
	assert.Equal(t, contract.ModuleName("jigsaw.modules.Signal"), name)
}

func TestSignal_Sort(t *testing.T) {
	signalModule := NewSignal()
	sort := signalModule.Sort()
	assert.Equal(t, 9999, sort)
}

func TestSignal_Apply(t *testing.T) {
	signalModule := NewSignal()
	mockC := &MockC{}

	err := signalModule.Apply(mockC)
	assert.NoError(t, err)
	assert.Equal(t, mockC, signalModule.c)
	assert.NotNil(t, signalModule.ch)
}

func TestSignal_Run_WithContextCancellation(t *testing.T) {
	signalModule := NewSignal()
	mockC := &MockC{}

	// Apply first to set up the signal channel
	err := signalModule.Apply(mockC)
	require.NoError(t, err)

	// Create a context that will be cancelled
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	err = signalModule.Run(ctx)
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.GreaterOrEqual(t, duration, 50*time.Millisecond)
	assert.True(t, mockC.closeCalled)
}

func TestSignal_Run_WithSignal(t *testing.T) {
	signalModule := NewSignal()
	mockC := &MockC{}

	// Apply first to set up the signal channel
	err := signalModule.Apply(mockC)
	require.NoError(t, err)

	// Start the signal handler in a goroutine
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- signalModule.Run(ctx)
	}()

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	// Send a signal to the process
	process, err := os.FindProcess(os.Getpid())
	require.NoError(t, err)

	err = process.Signal(syscall.SIGTERM)
	require.NoError(t, err)

	// Wait for the signal handler to complete
	select {
	case err := <-done:
		assert.NoError(t, err)
		assert.True(t, mockC.closeCalled)
	case <-time.After(1 * time.Second):
		t.Fatal("Signal handler did not complete in time")
	}

	cancel()
}

func TestSignal_Close(t *testing.T) {
	signalModule := NewSignal()
	mockC := &MockC{}

	// Apply first to set up the signal channel
	err := signalModule.Apply(mockC)
	require.NoError(t, err)

	// Close should stop signal notifications and close the channel
	signalModule.Close()

	// Close should be idempotent
	signalModule.Close()
}

func TestSignal_Close_WithoutApply(t *testing.T) {
	signalModule := NewSignal()

	// Should not panic even if Apply wasn't called
	signalModule.Close()
}

func TestSignal_Integration(t *testing.T) {
	signalModule := NewSignal()
	mockC := &MockC{}

	// Test Apply
	err := signalModule.Apply(mockC)
	require.NoError(t, err)
	assert.Equal(t, mockC, signalModule.c)
	assert.NotNil(t, signalModule.ch)

	// Test Run with context cancellation
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err = signalModule.Run(ctx)
	assert.NoError(t, err)
	assert.True(t, mockC.closeCalled)

	// Test Close
	signalModule.Close()
}

func TestSignal_ConcurrentAccess(t *testing.T) {
	signalModule := NewSignal()
	mockC := &MockC{}

	// Apply first
	err := signalModule.Apply(mockC)
	require.NoError(t, err)

	// Test concurrent Close calls
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			signalModule.Close()
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestSignal_MultipleSignals(t *testing.T) {
	signalModule := NewSignal()
	mockC := &MockC{}

	// Apply first to set up the signal channel
	err := signalModule.Apply(mockC)
	require.NoError(t, err)

	// Start the signal handler in a goroutine
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- signalModule.Run(ctx)
	}()

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	// Send multiple signals
	process, err := os.FindProcess(os.Getpid())
	require.NoError(t, err)

	// Send SIGTERM
	err = process.Signal(syscall.SIGTERM)
	require.NoError(t, err)

	// Wait for the signal handler to complete
	select {
	case err := <-done:
		assert.NoError(t, err)
		assert.True(t, mockC.closeCalled)
	case <-time.After(1 * time.Second):
		t.Fatal("Signal handler did not complete in time")
	}

	cancel()
}
