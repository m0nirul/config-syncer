# config-syncer

A tool for synchronizing configuration files across multiple environments.

## Features

* File synchronization across environments
* Support for multiple configuration file formats
* Dry-run mode for testing

## Usage

To use config-syncer, simply run the following command:

```bash
go run main.go --source=/path/to/source --destination=/path/to/destination
```

You can also use the `--dry-run` flag to test the synchronization without actually making any changes:

```bash
go run main.go --source=/path/to/source --destination=/path/to/destination --dry-run
```

For more information on the available flags and options, run:

```bash
go run main.go --help
```