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
	"runtime"
	"time"

	"keystore_cli/internal/config"
	"keystore_cli/internal/version"

	"github.com/spf13/cobra"
)

// UpgradeManifest 升级清单
type UpgradeManifest struct {
	Version   string                       `json:"version"`
	UpdatedAt string                       `json:"updated_at"`
	Files     map[string]ManifestFile      `json:"files"`
	Binaries  map[string]UpgradeBinaryInfo `json:"binaries"`
}

type UpgradeBinaryInfo struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "检查并升级到最新版本",
	Long: `从 OSS 检查是否有新版本，自动下载并替换当前二进制。

流程:
  1. 下载 manifest.json 获取最新版本号
  2. 对比当前版本
  3. 自动识别 OS/Arch 下载对应二进制
  4. 校验 SHA256 后替换

子命令:
  keystore upgrade check    只检查不下载
  keystore upgrade          检查 + 下载 + 替换`,
	Run: func(cmd *cobra.Command, args []string) {
		runUpgrade(false)
	},
}

var upgradeCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "检查是否有新版本（不下载）",
	Run: func(cmd *cobra.Command, args []string) {
		runUpgrade(true)
	},
}

func runUpgrade(checkOnly bool) {
	url := cfg.UpdateURL
	if url == "" {
		url = config.DefaultUpdateURL()
	}

	fmt.Printf("当前版本: v%s\n", version.Version)
	fmt.Printf("系统: %s/%s\n\n", runtime.GOOS, runtime.GOARCH)

	// 1. 下载 manifest
	manifestURL := url + "/manifest.json"
	fmt.Println("→ 检查更新...")
	if debugOut {
		fmt.Fprintf(os.Stderr, "[DEBUG] → GET %s\n", manifestURL)
	}
	manifest, err := fetchUpgradeManifest(manifestURL)
	if err != nil {
		fmt.Printf("❌ 检查失败: %v\n", err)
		return
	}
	fmt.Printf("  最新版本: v%s (更新于: %s)\n\n", manifest.Version, manifest.UpdatedAt)

	// 2. 对比版本
	if manifest.Version == version.Version {
		fmt.Println("✓ 当前已是最新版本，无需升级")
		return
	}

	if version.Version == "dev" {
		fmt.Println("当前为开发版本 (dev)，可升级到正式版")
	} else {
		fmt.Printf("发现新版本: v%s → v%s\n", version.Version, manifest.Version)
	}

	// 3. 确定下载目标
	binKey := binaryKey()
	binInfo, ok := manifest.Binaries[binKey]
	if !ok {
		fmt.Printf("❌ 不支持当前系统 %s，可用版本:\n", binKey)
		for k := range manifest.Binaries {
			fmt.Printf("  - %s\n", k)
		}
		return
	}

	binURL := url + "/bin/" + binKey
	fmt.Printf("下载目标: %s (%.1f MB)\n", binKey, float64(binInfo.Size)/1024/1024)

	if checkOnly {
		fmt.Printf("\n运行 'keystore upgrade' 执行升级\n")
		return
	}

	// 4. 下载
	fmt.Printf("\n→ 下载中...\n")
	if debugOut {
		fmt.Fprintf(os.Stderr, "[DEBUG] → GET %s\n", binURL)
	}
	data, err := downloadBinary(binURL)
	if err != nil {
		fmt.Printf("❌ 下载失败: %v\n", err)
		return
	}

	// 5. 校验 SHA256
	h := sha256.Sum256(data)
	gotHash := hex.EncodeToString(h[:])
	if binInfo.SHA256 != "" && gotHash != binInfo.SHA256 {
		fmt.Printf("❌ SHA256 校验失败\n  期望: %s\n  实际: %s\n", binInfo.SHA256, gotHash)
		return
	}
	fmt.Printf("  ✓ SHA256 校验通过 (%s...)\n", gotHash[:12])

	// 6. 替换二进制
	exePath, err := os.Executable()
	if err != nil {
		fmt.Printf("❌ 获取当前二进制路径失败: %v\n", err)
		return
	}
	exePath, _ = filepath.EvalSymlinks(exePath)

	// 先写到临时文件
	tmpPath := exePath + ".new"
	if err := os.WriteFile(tmpPath, data, 0755); err != nil {
		fmt.Printf("❌ 写入临时文件失败: %v\n", err)
		return
	}

	// 备份旧版本
	backupPath := exePath + ".bak"
	os.Remove(backupPath) // 删除旧备份
	if err := os.Rename(exePath, backupPath); err != nil {
		fmt.Printf("❌ 备份旧版本失败: %v\n", err)
		os.Remove(tmpPath)
		return
	}

	// 替换
	if err := os.Rename(tmpPath, exePath); err != nil {
		fmt.Printf("❌ 替换失败，回滚: %v\n", err)
		os.Rename(backupPath, exePath) // 回滚
		return
	}

	fmt.Printf("\n✓ 升级成功: v%s → v%s\n", version.Version, manifest.Version)
	fmt.Printf("  二进制: %s\n", exePath)
	fmt.Printf("  备份: %s\n", backupPath)
	fmt.Println("\n重新运行 'keystore version' 确认新版本")
}

// binaryKey 返回当前系统对应的二进制文件名
func binaryKey() string {
	key := fmt.Sprintf("keystore-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		key += ".exe"
	}
	return key
}

func fetchUpgradeManifest(url string) (*UpgradeManifest, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, _ := io.ReadAll(resp.Body)
	var m UpgradeManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func downloadBinary(url string) ([]byte, error) {
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func init() {
	upgradeCmd.AddCommand(upgradeCheckCmd)
	rootCmd.AddCommand(upgradeCmd)
}
