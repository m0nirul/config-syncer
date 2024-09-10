package config

type Config struct {
    FilePath string
    FileType string
}

func NewConfig(filePath, fileType string) *Config {
    return &Config{
        FilePath: filePath,
        FileType: fileType,
    }
}