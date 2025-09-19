package providers

import (
	"context"
	"testing"

	"github.com/payme50rmb/jigsaw/contract"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockC for testing
type MockC struct {
	modules []contract.Module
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

func (m *MockC) Close() {}

// MockModule that implements UseCommand
type MockUseCommandModule struct {
	name        string
	useCalled   bool
	commandUsed *cobra.Command
}

func (m *MockUseCommandModule) Name() contract.ModuleName {
	return contract.ModuleName(m.name)
}

func (m *MockUseCommandModule) Sort() int {
	return 0
}

func (m *MockUseCommandModule) UseCommand(root *cobra.Command) {
	m.useCalled = true
	m.commandUsed = root
}

func TestNewCommandRooter(t *testing.T) {
	rootCmd := &cobra.Command{
		Use: "test",
	}

	rooter := NewCommandRooter(rootCmd)
	assert.NotNil(t, rooter)
	assert.Equal(t, rootCmd, rooter.rootCmd)
	assert.NotNil(t, rooter.runGroup)
}

func TestCommandRooter_Name(t *testing.T) {
	rootCmd := &cobra.Command{Use: "test"}
	rooter := NewCommandRooter(rootCmd)

	name := rooter.Name()
	assert.Equal(t, contract.ModuleName("jigsaw.providers.Command"), name)
}

func TestCommandRooter_Sort(t *testing.T) {
	rootCmd := &cobra.Command{Use: "test"}
	rooter := NewCommandRooter(rootCmd)

	sort := rooter.Sort()
	assert.Equal(t, 9999, sort)
}

func TestCommandRooter_Init(t *testing.T) {
	rootCmd := &cobra.Command{Use: "test"}
	rooter := NewCommandRooter(rootCmd)
	mockC := &MockC{}

	err := rooter.Init(mockC)
	assert.NoError(t, err)

	// Check that serve command was added
	commands := rootCmd.Commands()
	assert.Len(t, commands, 1)
	assert.Equal(t, "serve", commands[0].Use)
}

func TestCommandRooter_Apply(t *testing.T) {
	rootCmd := &cobra.Command{Use: "test"}
	rooter := NewCommandRooter(rootCmd)

	// Create a mock module that implements UseCommand
	mockModule := &MockUseCommandModule{name: "test-module"}
	mockC := &MockC{modules: []contract.Module{mockModule}}

	err := rooter.Apply(mockC)
	assert.NoError(t, err)
	assert.True(t, mockModule.useCalled)
	assert.Equal(t, rootCmd, mockModule.commandUsed)
}

func TestCommandRooter_Apply_WithoutUseCommandModules(t *testing.T) {
	rootCmd := &cobra.Command{Use: "test"}
	rooter := NewCommandRooter(rootCmd)

	// Create a mock module that doesn't implement UseCommand
	mockModule := &MockModule{name: "test-module"}
	mockC := &MockC{modules: []contract.Module{mockModule}}

	err := rooter.Apply(mockC)
	assert.NoError(t, err)
}

func TestCommandRooter_Run(t *testing.T) {
	rootCmd := &cobra.Command{
		Use: "test",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
	rooter := NewCommandRooter(rootCmd)

	ctx := context.Background()
	err := rooter.Run(ctx)
	assert.NoError(t, err)
}

func TestCommandRooter_Close(t *testing.T) {
	rootCmd := &cobra.Command{Use: "test"}
	rooter := NewCommandRooter(rootCmd)

	// Should not panic
	rooter.Close()
}

func TestCommandRooter_NewServeCommand(t *testing.T) {
	rootCmd := &cobra.Command{Use: "test"}
	rooter := NewCommandRooter(rootCmd)

	serveCmd := rooter.NewServeCommand()
	assert.NotNil(t, serveCmd)
	assert.Equal(t, "serve", serveCmd.Use)
	assert.Equal(t, "Run all the runnable modules, and wait for the signal to close", serveCmd.Short)
	assert.True(t, serveCmd.SilenceUsage)
	assert.True(t, serveCmd.SilenceErrors)
}

func TestCommandRooter_Integration(t *testing.T) {
	rootCmd := &cobra.Command{Use: "test"}
	rooter := NewCommandRooter(rootCmd)

	// Create modules
	mockUseCommandModule := &MockUseCommandModule{name: "use-command-module"}
	mockRegularModule := &MockModule{name: "regular-module"}

	mockC := &MockC{modules: []contract.Module{mockUseCommandModule, mockRegularModule}}

	// Test Init
	err := rooter.Init(mockC)
	require.NoError(t, err)

	// Test Apply
	err = rooter.Apply(mockC)
	require.NoError(t, err)

	// Verify UseCommand was called
	assert.True(t, mockUseCommandModule.useCalled)
	assert.Equal(t, rootCmd, mockUseCommandModule.commandUsed)

	// Test Close
	rooter.Close()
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
