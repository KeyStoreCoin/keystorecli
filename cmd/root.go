package cmd

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"keystore_cli/internal/client"
	"keystore_cli/internal/config"
	"keystore_cli/internal/output"
	"keystore_cli/internal/version"

	"github.com/spf13/cobra"
)

var (
	cfg      *config.Config
	cli      *client.Client
	jsonOut  bool
	tableOut bool
	debugOut bool
)

var rootCmd = &cobra.Command{
	Use:   "keystore",
	Short: "KeyStore Platform CLI - 管理订阅、API Key、钱包和模块数据",
	Long:  "KeyStore CLI 是 keystore.com.cn 平台的命令行工具，支持用户管理、订阅、钱包、模块 API 调用等功能。",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		cfg = config.Load()
		if baseURL, _ := cmd.Flags().GetString("base-url"); baseURL != "" {
			cfg.BaseURL = baseURL
		}
		cli = client.New(cfg)
		cli.Debug = debugOut
		output.JSONMode = jsonOut
		output.TableMode = tableOut

		if debugOut {
			printDebugInfo(cmd)
		}

		// 异步检查版本更新（每 24h 一次）
		asyncVersionCheck()

		// 首次运行：无 config.json 时交互式引导输入 API Key
		name := cmd.Name()
		skipInit := name == "config" || name == "version" || name == "docs" ||
			name == "apikey" || name == "api-key" || name == "help" || name == "path" ||
			name == "set" || name == "get" || name == "clear" || name == "completion"
		if !skipInit {
			if _, err := os.Stat(config.Path()); os.IsNotExist(err) {
				initFirstRun()
			} else if cfg.APIKey == "" {
				initFirstRun()
			}
		}
	},
}

func printDebugInfo(cmd *cobra.Command) {
	fmt.Fprintln(os.Stderr, "=== DEBUG ===")
	fmt.Fprintf(os.Stderr, "  CLI Version:  v%s\n", version.Version)
	fmt.Fprintf(os.Stderr, "  OS/Arch:      %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(os.Stderr, "  Go Version:   %s\n", runtime.Version())
	fmt.Fprintf(os.Stderr, "  Config Path:  %s\n", config.Path())
	fmt.Fprintf(os.Stderr, "  Cache Dir:    %s\n", config.CacheDir())
	fmt.Fprintf(os.Stderr, "  Base URL:     %s\n", cfg.BaseURL)
	fmt.Fprintf(os.Stderr, "  Update URL:   %s\n", cfg.UpdateURL)
	fmt.Fprintf(os.Stderr, "  API Key:      %s\n", maskDebugKey(cfg.APIKey))
	fmt.Fprintf(os.Stderr, "  Token:        %s\n", maskDebugKey(cfg.Token))
	fmt.Fprintf(os.Stderr, "  Command:      %s\n", cmd.CommandPath())
	fmt.Fprintf(os.Stderr, "  Time:         %s\n", time.Now().Format(time.RFC3339))
	fmt.Fprintln(os.Stderr, "=============")
}

func maskDebugKey(s string) string {
	if s == "" {
		return "(empty)"
	}
	if len(s) <= 10 {
		return "***"
	}
	return s[:6] + "..." + s[len(s)-4:]
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// 命令执行完后输出升级提示（如果有新版本）
	printUpgradeHint()
}

func initFirstRun() {
	fmt.Println("欢迎使用 KeyStore CLI!")
	fmt.Println()
	fmt.Println("首次使用需要配置 API Key 才能继续。")
	fmt.Println("请访问 https://www.keystore.com.cn/ 获取 API Key。")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("请输入 API Key: ")
		key, _ := reader.ReadString('\n')
		key = strings.TrimSpace(key)
		if key == "" {
			fmt.Println("API Key 不能为空，请重新输入。")
			continue
		}
		cfg.APIKey = key
		if err := cfg.Save(); err != nil {
			fmt.Printf("保存失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\n✓ API Key 已保存\n")
		fmt.Printf("  配置文件: %s\n\n", config.Path())
		cli = client.New(cfg)
		cli.Debug = debugOut
		break
	}
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示当前版本",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("keystore v%s\n", version.Version)
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOut, "json", false, "输出原始 JSON 格式")
	rootCmd.PersistentFlags().BoolVar(&tableOut, "table", false, "输出带边框的表格格式")
	rootCmd.PersistentFlags().BoolVar(&debugOut, "debug", false, "显示调试信息（请求URL/耗时/状态码）")
	rootCmd.PersistentFlags().String("base-url", "", "覆盖 API 地址")
	rootCmd.AddCommand(versionCmd)
}
