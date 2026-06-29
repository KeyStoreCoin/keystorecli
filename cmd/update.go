package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"keystore_cli/internal/config"

	"github.com/spf13/cobra"
)

// Manifest 描述 OSS 上的文件清单
type Manifest struct {
	Version   string                  `json:"version"`
	UpdatedAt string                  `json:"updated_at"`
	Files     map[string]ManifestFile `json:"files"`
}

type ManifestFile struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size,omitempty"`
}

// localManaged 列出哪些文件通过 OSS 更新管理
var localManaged = []string{
	"coinglass_spec.json",
	"coinglass_v3_spec.json",
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "从 OSS 更新数据模块定义（端点、文档）",
	Long: `从 OSS 同步最新的模块定义文件（spec/docs），无需重新发版二进制即可获得新端点。

流程:
  1. 下载 {update_url}/manifest.json
  2. 比对本地 cache 目录里的文件 hash
  3. 不一致则下载更新

配置 OSS 地址:
  keystore config set update-url https://your-oss-domain.com/keystore-cli

子命令:
  keystore update check    只检查是否有更新，不下载
  keystore update          下载并应用更新
  keystore update force    强制重新下载所有文件`,
}

var updateCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "检查是否有更新（不下载）",
	Run: func(cmd *cobra.Command, args []string) {
		runUpdate(false, true)
	},
}

var updateForceCmd = &cobra.Command{
	Use:   "force",
	Short: "强制重新下载所有文件",
	Run: func(cmd *cobra.Command, args []string) {
		runUpdate(true, false)
	},
}

func runUpdateDefault(cmd *cobra.Command, args []string) {
	runUpdate(false, false)
}

// runUpdate 执行更新流程
// force: 忽略本地 hash，全部重新下载
// checkOnly: 只检查不下载
func runUpdate(force, checkOnly bool) {
	url := strings.TrimRight(cfg.UpdateURL, "/")
	if url == "" {
		url = config.DefaultUpdateURL()
	}

	// 1. 下载 manifest
	manifestURL := url + "/manifest.json"
	fmt.Println("→ 检查更新...")
	if debugOut {
		fmt.Fprintf(os.Stderr, "[DEBUG] → GET %s\n", manifestURL)
	}
	manifest, err := fetchManifest(manifestURL)
	if err != nil {
		fmt.Printf("❌ 检查失败: %v\n", err)
		return
	}
	fmt.Printf("  远程版本: %s (更新于: %s)\n\n", manifest.Version, manifest.UpdatedAt)

	// 2. 对比本地 hash
	cacheDir := config.CacheDir()
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		fmt.Printf("❌ 创建缓存目录失败: %v\n", err)
		return
	}

	needUpdate := []string{}
	for _, fname := range localManaged {
		remote, ok := manifest.Files[fname]
		if !ok {
			fmt.Printf("  %-30s (清单中不存在，跳过)\n", fname)
			continue
		}

		localPath := filepath.Join(cacheDir, fname)
		localHash := fileHash(localPath)

		if force || localHash != remote.SHA256 {
			if localHash == "" {
				fmt.Printf("  %-30s 🆕 缓存不存在\n", fname)
			} else {
				fmt.Printf("  %-30s ⚠️  hash 不一致（本地: %s... 远程: %s...）\n",
					fname, localHash[:8], remote.SHA256[:8])
			}
			needUpdate = append(needUpdate, fname)
		} else {
			fmt.Printf("  %-30s ✓ 已是最新\n", fname)
		}
	}

	if len(needUpdate) == 0 {
		fmt.Println("\n✓ 所有文件已是最新版本")
		return
	}

	if checkOnly {
		fmt.Printf("\n需更新 %d 个文件。运行 'keystore update' 下载。\n", len(needUpdate))
		return
	}

	// 3. 下载更新
	fmt.Printf("\n→ 开始下载 %d 个文件...\n", len(needUpdate))
	success := 0
	for _, fname := range needUpdate {
		fileURL := url + "/" + fname
		localPath := filepath.Join(cacheDir, fname)
		expectedHash := manifest.Files[fname].SHA256

		if debugOut {
			fmt.Fprintf(os.Stderr, "[DEBUG] → GET %s\n", fileURL)
		}
		if err := downloadFile(fileURL, localPath, expectedHash); err != nil {
			fmt.Printf("  ❌ %s: %v\n", fname, err)
			continue
		}
		fmt.Printf("  ✓ %s 已更新\n", fname)
		success++
	}

	fmt.Printf("\n完成：%d/%d 个文件更新成功\n", success, len(needUpdate))
	if success > 0 {
		fmt.Println("提示：下次运行时 CLI 会自动使用新的定义")
	}
}

func fetchManifest(url string) (*Manifest, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("manifest 解析失败: %w", err)
	}
	return &m, nil
}

func downloadFile(url, localPath, expectedHash string) error {
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// 校验 hash
	if expectedHash != "" {
		h := sha256.Sum256(data)
		gotHash := hex.EncodeToString(h[:])
		if gotHash != expectedHash {
			return fmt.Errorf("hash 不匹配 (expected %s, got %s)", expectedHash[:8], gotHash[:8])
		}
	}

	// 原子写入（先写临时文件再重命名）
	tmpPath := localPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpPath, localPath)
}

func fileHash(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func init() {
	updateCmd.Run = runUpdateDefault
	updateCmd.AddCommand(updateCheckCmd, updateForceCmd)
	rootCmd.AddCommand(updateCmd)
}
