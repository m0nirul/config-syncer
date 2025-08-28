package config

// Config represents the configuration for the config-syncer tool.
type Config struct {
    // FilePath is the path to the configuration file.
    FilePath string
    // FileType is the type of the configuration file (e.g. json, yaml, etc.).
    FileType string
}

// LoadConfig loads the configuration from the given file path.
func LoadConfig(filePath string) (*Config, error) {
    // implementation
}

// ParseConfig parses the configuration from the given data.
func ParseConfig(data []byte, fileType string) (*Config, error) {
    // implementation
}