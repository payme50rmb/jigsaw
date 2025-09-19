package jigsaw

import (
	"context"
	"testing"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/modules"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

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
	name string
	sort int
}

func (m *MockModule) Name() contract.ModuleName {
	return contract.ModuleName(m.name)
}

func (m *MockModule) Sort() int {
	return m.sort
}

func (m *MockModule) Run(ctx context.Context) error {
	return nil
}

func (m *MockModule) Close() {}

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		opts     []Option
		expected func(t *testing.T, c contract.C)
	}{
		{
			name: "default options",
			opts: []Option{},
			expected: func(t *testing.T, c contract.C) {
				assert.NotNil(t, c)
				// Cannot assert on default logger/rooter directly as they are internal
			},
		},
		{
			name: "with logger option",
			opts: []Option{Logger(&MockLogger{})},
			expected: func(t *testing.T, c contract.C) {
				assert.NotNil(t, c)
				// Cannot assert on logger directly
			},
		},
		{
			name: "with run group rooter",
			opts: []Option{RunGroupRooter()},
			expected: func(t *testing.T, c contract.C) {
				assert.NotNil(t, c)
				// Cannot assert on rooter directly
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(tt.opts...)
			tt.expected(t, c)
		})
	}
}

func TestNewCommand(t *testing.T) {
	tests := []struct {
		name     string
		opts     []Option
		expected func(t *testing.T, c contract.C)
	}{
		{
			name: "with command rooter",
			opts: []Option{CommandRooter(&cobra.Command{})},
			expected: func(t *testing.T, c contract.C) {
				assert.NotNil(t, c)
			},
		},
		{
			name: "with logger and command rooter",
			opts: []Option{Logger(&MockLogger{}), CommandRooter(&cobra.Command{})},
			expected: func(t *testing.T, c contract.C) {
				assert.NotNil(t, c)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCommand(&cobra.Command{}, tt.opts...)
			tt.expected(t, c)
		})
	}
}

func TestNewRunGroup(t *testing.T) {
	tests := []struct {
		name     string
		opts     []Option
		expected func(t *testing.T, c contract.C)
	}{
		{
			name: "default run group",
			opts: []Option{},
			expected: func(t *testing.T, c contract.C) {
				assert.NotNil(t, c)
			},
		},
		{
			name: "with logger",
			opts: []Option{Logger(&MockLogger{})},
			expected: func(t *testing.T, c contract.C) {
				assert.NotNil(t, c)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewRunGroup(tt.opts...)
			tt.expected(t, c)
		})
	}
}

func TestIntegration(t *testing.T) {
	// Test with modules
	mockLogger := &MockLogger{}
	cronModule := modules.NewCron()
	signalModule := modules.NewSignal()

	c := New(
		Logger(mockLogger),
		RunGroupRooter(),
	)

	c.Register(cronModule)
	c.Register(signalModule)

	// Test basic operations
	modules := c.Modules()
	assert.Len(t, modules, 2)

	err := c.Init()
	assert.NoError(t, err)

	err = c.Apply()
	assert.NoError(t, err)

	// Test run with context cancellation
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err = c.Run(ctx)
	assert.NoError(t, err)

	c.Close()
}
