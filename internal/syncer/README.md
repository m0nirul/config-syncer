# Syncer Package

The syncer package is responsible for synchronizing configuration files across multiple environments.

## Overview

The syncer package provides a simple and efficient way to synchronize configuration files.
It supports multiple configuration file formats and provides a dry-run mode for testing.

## Usage

To use the syncer package, create a new instance of the `Syncer` struct and call the `Sync` method.

```go
syncer := NewSyncer(config)
syncer.Sync()
```