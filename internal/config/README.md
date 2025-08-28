# Config Module

The config module is responsible for loading and parsing configuration files.

## Usage

To load a configuration file, use the `LoadConfig` function.

```go
config, err := config.LoadConfig("path/to/config.json")
if err != nil {
    // handle error
}
```