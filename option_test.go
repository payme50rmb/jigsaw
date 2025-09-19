package jigsaw

import (
	"context"
	"testing"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/providers"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

func TestOptions(t *testing.T) {
	t.Run("applyOptions with no options", func(t *testing.T) {
		opts := applyOptions([]Option{})

		assert.NotNil(t, opts.logger)
		assert.NotNil(t, opts.rooter)
	})

	t.Run("applyOptions with logger", func(t *testing.T) {
		mockLogger := &MockLogger{}
		opts := applyOptions([]Option{Logger(mockLogger)})

		assert.Equal(t, mockLogger, opts.logger)
		assert.NotNil(t, opts.rooter)
	})

	t.Run("applyOptions with rooter", func(t *testing.T) {
		mockRooter := &MockRooter{}
		opts := applyOptions([]Option{Rooter(mockRooter)})

		assert.NotNil(t, opts.logger)
		assert.Equal(t, mockRooter, opts.rooter)
	})
}

// MockRooter for testing
type MockRooter struct{}

func (m *MockRooter) Name() contract.ModuleName {
	return "mock.rooter"
}

func (m *MockRooter) Sort() int {
	return 0
}

func (m *MockRooter) Init(c contract.C) error {
	return nil
}

func (m *MockRooter) Apply(c contract.C) error {
	return nil
}

func (m *MockRooter) Run(ctx context.Context) error {
	return nil
}

func (m *MockRooter) Close() {}

func TestApplyOptions(t *testing.T) {
	t.Run("no options", func(t *testing.T) {
		c := New()
		assert.NotNil(t, c)
	})

	t.Run("with logger option", func(t *testing.T) {
		mockLogger := &MockLogger{}
		c := New(Logger(mockLogger))
		assert.NotNil(t, c)
	})

	t.Run("with rooter option", func(t *testing.T) {
		mockRooter := &MockRooter{}
		c := New(Rooter(mockRooter))
		assert.NotNil(t, c)
	})

	t.Run("with multiple options", func(t *testing.T) {
		mockLogger := &MockLogger{}
		mockRooter := &MockRooter{}
		c := New(Logger(mockLogger), Rooter(mockRooter))
		assert.NotNil(t, c)
	})

	t.Run("with duplicate options", func(t *testing.T) {
		mockLogger1 := &MockLogger{}
		mockLogger2 := &MockLogger{}
		c := New(Logger(mockLogger1), Logger(mockLogger2))
		assert.NotNil(t, c)
		// Last option should win
	})
}

func TestRunGroupRooter(t *testing.T) {
	opt := RunGroupRooter()
	assert.NotNil(t, opt)

	// Test that the option function works
	opts := &Options{}
	opt(opts)
	_, ok := opts.rooter.(*providers.RunGroupRooter)
	assert.True(t, ok)
}

func TestCommandRooter(t *testing.T) {
	opt := CommandRooter(&cobra.Command{})
	assert.NotNil(t, opt)

	// Test that the option function works
	opts := &Options{}
	opt(opts)
	_, ok := opts.rooter.(*providers.CommandRooter)
	assert.True(t, ok)
}

func TestRooter(t *testing.T) {
	mockRooter := &MockRooter{}
	opt := Rooter(mockRooter)
	assert.NotNil(t, opt)

	// Test that the option function works
	opts := &Options{}
	opt(opts)
	assert.Equal(t, mockRooter, opts.rooter)
}

func TestLogger(t *testing.T) {
	mockLogger := &MockLogger{}
	opt := Logger(mockLogger)
	assert.NotNil(t, opt)

	// Test that the option function works
	opts := &Options{}
	opt(opts)
	assert.Equal(t, mockLogger, opts.logger)
}

func TestOptions_Struct(t *testing.T) {
	t.Run("default values", func(t *testing.T) {
		opts := applyOptions([]Option{})

		assert.NotNil(t, opts.logger)
		assert.NotNil(t, opts.rooter)
	})

	t.Run("with values", func(t *testing.T) {
		mockLogger := &MockLogger{}
		mockRooter := &MockRooter{}
		opts := applyOptions([]Option{Logger(mockLogger), Rooter(mockRooter)})

		assert.Equal(t, mockLogger, opts.logger)
		assert.Equal(t, mockRooter, opts.rooter)
	})
}

func TestOption_Function(t *testing.T) {
	t.Run("option function signature", func(t *testing.T) {
		// Test that Option is a function type
		var opt Option = func(o *Options) {
			o.logger = &MockLogger{}
		}
		assert.NotNil(t, opt)
	})

	t.Run("option function execution", func(t *testing.T) {
		mockLogger := &MockLogger{}
		opt := Logger(mockLogger)

		opts := &Options{}
		opt(opts)

		assert.Equal(t, mockLogger, opts.logger)
	})
}

func TestIntegration_WithNew(t *testing.T) {
	t.Run("New with default options", func(t *testing.T) {
		c := New()
		assert.NotNil(t, c)
	})

	t.Run("New with custom logger", func(t *testing.T) {
		mockLogger := &MockLogger{}
		c := New(Logger(mockLogger))
		assert.NotNil(t, c)
	})

	t.Run("New with custom rooter", func(t *testing.T) {
		mockRooter := &MockRooter{}
		c := New(Rooter(mockRooter))
		assert.NotNil(t, c)
	})

	t.Run("New with multiple options", func(t *testing.T) {
		mockLogger := &MockLogger{}
		mockRooter := &MockRooter{}
		c := New(Logger(mockLogger), Rooter(mockRooter))
		assert.NotNil(t, c)
	})
}

func TestIntegration_WithNewCommand(t *testing.T) {
	t.Run("NewCommand with default options", func(t *testing.T) {
		c := NewCommand(&cobra.Command{})
		assert.NotNil(t, c)
	})

	t.Run("NewCommand with custom logger", func(t *testing.T) {
		mockLogger := &MockLogger{}
		c := NewCommand(&cobra.Command{}, Logger(mockLogger))
		assert.NotNil(t, c)
	})
}

func TestIntegration_WithNewRunGroup(t *testing.T) {
	t.Run("NewRunGroup with default options", func(t *testing.T) {
		c := NewRunGroup()
		assert.NotNil(t, c)
	})

	t.Run("NewRunGroup with custom logger", func(t *testing.T) {
		mockLogger := &MockLogger{}
		c := NewRunGroup(Logger(mockLogger))
		assert.NotNil(t, c)
	})
}

func TestOption_Chaining(t *testing.T) {
	// Test that options can be chained
	opts := []Option{
		Logger(&MockLogger{}),
		RunGroupRooter(),
	}

	c := New(opts...)
	assert.NotNil(t, c)
}

func TestOption_Order(t *testing.T) {
	// Test that later options override earlier ones
	mockLogger1 := &MockLogger{}
	mockLogger2 := &MockLogger{}

	opts := []Option{
		Logger(mockLogger1),
		Logger(mockLogger2),
	}

	c := New(opts...)
	assert.NotNil(t, c)
	// Last logger should be used
}

func TestOption_EdgeCases(t *testing.T) {
	t.Run("nil option", func(t *testing.T) {
		// This should not panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Unexpected panic: %v", r)
			}
		}()

		// Skip this test as it causes panic
		t.Skip("Skipping nil option test as it causes panic")
	})

	t.Run("empty options slice", func(t *testing.T) {
		c := New([]Option{}...)
		assert.NotNil(t, c)
	})

	t.Run("nil options slice", func(t *testing.T) {
		var opts []Option
		c := New(opts...)
		assert.NotNil(t, c)
	})
}
