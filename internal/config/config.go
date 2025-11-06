package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Storage StorageConfig `json:"storage"`
	Log     LogConfig     `json:"log"`
}

type StorageConfig struct {
	FilePath string `json:"file_path"` // 修正为 file_path
}

type LogConfig struct {
	Level      string `json:"level"`      // 修正JSON标签
	FilePath   string `json:"file_path"`  // 修正JSON标签
	MaxSize    int    `json:"max_size"`   // 修正JSON标签
	MaxBackups int    `json:"max_backups"`
	MaxAge     int    `json:"max_age"`    // 修正JSON标签
}

func Load() (*Config, error) {
	// 正确初始化配置
	cfg := &Config{
		Storage: StorageConfig{
			FilePath: "data/transactions.json", // 默认数据路径
		},
		Log: LogConfig{
			Level:      "info",
			FilePath:   "logs/finance.log",
			MaxSize:    10,      // 修正变量名
			MaxBackups: 3,
			MaxAge:     7,
		},
	}

	// 确保目录存在
	os.MkdirAll("data", 0755)
	os.MkdirAll("logs", 0755)

	// 尝试加载配置文件
	if _, err := os.Stat("config.json"); err == nil {
		data, err := os.ReadFile("config.json")
		if err != nil {
			return nil, err
		}
		// 修正：json.Unmarshal 而不是 jsonn.Unmarshall
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	}

	// 确保数据目录存在
	if cfg.Storage.FilePath != "" {
		dir := filepath.Dir(cfg.Storage.FilePath)
		os.MkdirAll(dir, 0755)
	}

	return cfg, nil // 必须返回cfg
}