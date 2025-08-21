# Jigsaw - Writing Golang like a puzzle

The Jigsaw is a modular 12-factor apps. 

## Core

核心模块仅提供 RunGroup 注册, 除此之外不提供任何能力.

所有能力都是通过模块注册来实现的.

```go

c := core.New(viperConfigProvider())

c.Register(loggerModule())

```