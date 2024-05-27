# config-syncer
A tool for synchronizing configuration files across multiple environments.

## Installation
To install dependencies, run:
	go mod download

## Usage
To sync configurations:
	go run main.go sync --source /path/to/source --target /path/to/target
To test with dry-run mode:
	go run main.go sync --dry-run --source /path/to/source --target /path/to/target