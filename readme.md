# Jigsaw - Writing Golang like a puzzle

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![Test Coverage](https://img.shields.io/badge/Coverage-88.6%25-brightgreen.svg)](https://github.com/payme50rmb/jigsaw)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Jigsaw is a modular Go framework for building 12-factor applications. It provides a clean, composable architecture that makes it easy to build maintainable and testable applications by breaking them into small, focused modules.

## 🧩 Features

- **Modular Architecture**: Build applications as a collection of small, focused modules
- **12-Factor App Principles**: Follows the 12-factor methodology for building cloud-native applications
- **Dependency Injection**: Clean dependency management through options pattern
- **Concurrent Safe**: Built-in support for concurrent module execution
- **Extensible**: Easy to add new modules and providers
- **Testable**: Comprehensive test coverage with mock support
- **Multiple Runners**: Support for both command-line and service runners

## 🚀 Quick Start

### Installation

```bash
go get github.com/payme50rmb/jigsaw
```

### Basic Usage

```go
package main

import (
    "context"
    "log"
    
    "github.com/payme50rmb/jigsaw"
    "github.com/payme50rmb/jigsaw/modules"
)

func main() {
    // Create a new Jigsaw application
    app := jigsaw.New(
        jigsaw.Logger(jigsaw.DefaultLogger()),
        jigsaw.RunGroupRooter(),
    )
    
    // Register modules
    app.Register(modules.NewCron())
    app.Register(modules.NewSignal())
    
    // Initialize and run
    if err := app.Init(); err != nil {
        log.Fatal(err)
    }
    
    if err := app.Apply(); err != nil {
        log.Fatal(err)
    }
    
    // Run the application
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    if err := app.Run(ctx); err != nil {
        log.Fatal(err)
    }
}
```

## 🏗️ Architecture

### Core Components

- **C**: The main application container that manages modules
- **Modules**: Small, focused components that implement specific functionality
- **Providers**: Infrastructure components (loggers, runners, etc.)
- **Contracts**: Interfaces that define module behavior
- **Options**: Configuration mechanism for dependency injection

### Module Lifecycle

1. **Register**: Modules are registered with the application
2. **Init**: Modules are initialized in dependency order
3. **Apply**: Modules are applied (configuration, setup)
4. **Run**: Modules are executed concurrently
5. **Close**: Modules are cleaned up when the application shuts down

## 📦 Available Modules

### Built-in Modules

- **Cron**: Schedule and run cron jobs
- **Signal**: Handle OS signals gracefully

### Example Custom Module

```go
type MyModule struct {
    name string
}

func (m *MyModule) Name() contract.ModuleName {
    return contract.ModuleName(m.name)
}

func (m *MyModule) Sort() int {
    return 100
}

func (m *MyModule) Run(ctx context.Context) error {
    // Your module logic here
    return nil
}

func (m *MyModule) Close() {
    // Cleanup logic here
}
```

## 🔧 Configuration

### Options Pattern

```go
app := jigsaw.New(
    jigsaw.Logger(customLogger),
    jigsaw.RunGroupRooter(),
    jigsaw.Rooter(customRooter),
)
```

### Available Options

- `Logger(logger)`: Set a custom logger
- `RunGroupRooter()`: Use run group for module execution
- `CommandRooter(cmd)`: Use Cobra command for CLI apps
- `Rooter(rooter)`: Set a custom rooter

## 🧪 Testing

Jigsaw is designed with testing in mind. The framework provides:

- Mock implementations for all interfaces
- Comprehensive test utilities
- High test coverage (88.6%)

### Example Test

```go
func TestMyModule(t *testing.T) {
    module := &MyModule{name: "test"}
    
    app := jigsaw.New(
        jigsaw.Logger(&MockLogger{}),
        jigsaw.RunGroupRooter(),
    )
    
    app.Register(module)
    
    err := app.Init()
    assert.NoError(t, err)
    
    err = app.Apply()
    assert.NoError(t, err)
    
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    err = app.Run(ctx)
    assert.NoError(t, err)
}
```

## 📊 Test Coverage

| Package | Coverage |
|---------|----------|
| Main Package | 100.0% |
| internal/core | 93.3% |
| modules | 100.0% |
| providers | 96.8% |
| internal/helpers | 90.9% |
| **Overall** | **88.6%** |

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Inspired by the 12-factor app methodology
- Built with Go's excellent concurrency primitives
- Tested with [testify](https://github.com/stretchr/testify)

---

**Jigsaw** - Because building applications should feel like solving a puzzle, not wrestling with complexity.
