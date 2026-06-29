package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

type Config struct {
	APIKey    string `json:"api_key,omitempty"`
	Token     string `json:"token,omitempty"`
	BaseURL   string `json:"base_url,omitempty"`
	UpdateURL string `json:"update_url,omitempty"` // OSS 根地址，结尾不带 /
}

// CacheDir returns the directory for downloaded spec/docs files.
func CacheDir() string {
	return filepath.Join(filepath.Dir(configPath()), "cache")
}

const (
	defaultBaseURL   = "https://www.keystore.com.cn/api/v1"
	defaultUpdateURL = "https://pub-19ccd795c4884febbe37862f0ed63808.r2.dev"
)

// DefaultUpdateURL returns the hardcoded default R2 bucket URL.
func DefaultUpdateURL() string {
	return defaultUpdateURL
}

// configPath returns the config file path.
// 配置文件与二进制文件同目录，便于用户查看和管理。
// 优先级：
//  1. 环境变量 KEYSTORE_CONFIG（完整文件路径）
//  2. 二进制所在目录/config.json
//  3. 当前工作目录/config.json（fallback，如 go run 场景）
func configPath() string {
	// 1. 环境变量优先
	if envPath := os.Getenv("KEYSTORE_CONFIG"); envPath != "" {
		return envPath
	}

	// 2. 二进制所在目录
	if exe, err := os.Executable(); err == nil {
		// 解析符号链接，得到真实路径
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		return filepath.Join(filepath.Dir(exe), "config.json")
	}

	// 3. fallback: 当前工作目录
	return "config.json"
}

// unused but kept for potential future use
var _ = runtime.GOOS

func Load() *Config {
	cfg := &Config{BaseURL: defaultBaseURL, UpdateURL: defaultUpdateURL}
	data, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, cfg)
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.UpdateURL == "" {
		cfg.UpdateURL = defaultUpdateURL
	}
	return cfg
}

func (c *Config) Save() error {
	p := configPath()
	// 0700/0600 在 Unix 上限制为仅用户访问；Windows 上被忽略（由 NTFS ACL 继承）
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0600)
}

// Path returns the resolved config file path (exposed for debug/CLI display).
func Path() string {
	return configPath()
}
