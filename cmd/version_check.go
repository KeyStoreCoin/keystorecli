package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"keystore_cli/internal/config"
	"keystore_cli/internal/version"
)

// 版本检查结果（异步传递）
var (
	upgradeMsg     string
	upgradeMsgOnce sync.Once
	upgradeDone    = make(chan struct{})
)

// asyncVersionCheck 异步检查版本（每 24 小时一次，不阻塞 CLI）
func asyncVersionCheck() {
	go func() {
		defer close(upgradeDone)
		defer func() { recover() }()

		if version.Version == "dev" {
			return
		}

		// 24 小时内不重复检查
		cacheDir := config.CacheDir()
		stampFile := filepath.Join(cacheDir, ".upgrade_check")
		if data, err := os.ReadFile(stampFile); err == nil {
			if t, err := time.Parse(time.RFC3339, string(data)); err == nil {
				if time.Since(t) < 24*time.Hour {
					return
				}
			}
		}

		// 检查
		url := config.DefaultUpdateURL() + "/manifest.json"
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Get(url)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return
		}
		body, _ := io.ReadAll(resp.Body)

		var m struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(body, &m) != nil || m.Version == "" {
			return
		}

		// 记录检查时间
		os.MkdirAll(cacheDir, 0700)
		os.WriteFile(stampFile, []byte(time.Now().UTC().Format(time.RFC3339)), 0600)

		// 有新版本
		if m.Version != version.Version {
			upgradeMsgOnce.Do(func() {
				upgradeMsg = fmt.Sprintf("\n提示: 发现新版本 v%s → v%s，运行 'keystore upgrade' 升级\n", version.Version, m.Version)
			})
		}
	}()
}

// printUpgradeHint 在命令执行完后输出升级提示（如果有）
func printUpgradeHint() {
	// 最多等 3 秒，让异步检查完成
	select {
	case <-upgradeDone:
	case <-time.After(3 * time.Second):
	}
	if upgradeMsg != "" {
		fmt.Fprint(os.Stderr, upgradeMsg)
	}
}
