package cmd

import (
	"fmt"

	"keystore_cli/internal/config"
	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "管理 CLI 配置 (API Key / Token / Base URL)",
	Long:  "查看和管理 KeyStore CLI 的本地配置，包括 API Key、JWT Token 和 Base URL。\n配置文件跨平台自动存放（Windows: %APPDATA%\\keystore, macOS: ~/.keystore, Linux: ~/.config/keystore）。",
	Run: func(cmd *cobra.Command, args []string) {
		// 无子命令时展示当前配置
		updateURL := cfg.UpdateURL
		if updateURL == "" {
			updateURL = "(未设置)"
		}
		pairs := [][2]string{
			{"Config Path", config.Path()},
			{"API Key", maskKey(cfg.APIKey)},
			{"Token", maskKey(cfg.Token)},
			{"Base URL", cfg.BaseURL},
			{"Update URL", updateURL},
		}
		output.PrintKV(pairs)
	},
}

// maskKey 部分隐藏敏感信息，只显示前 10 后 4 位
func maskKey(s string) string {
	if s == "" {
		return "(未设置)"
	}
	if len(s) <= 14 {
		return s
	}
	return s[:10] + "..." + s[len(s)-4:]
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "设置配置项 (api-key, token, base-url)",
	Example: `  keystore config set api-key ks_live_xxxxxxxxxxxxx
  keystore config set token eyJhbGc...
  keystore config set base-url https://www.keystore.com.cn/api/v1`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		key, value := args[0], args[1]
		switch key {
		case "api-key":
			cfg.APIKey = value
		case "token":
			cfg.Token = value
		case "base-url":
			cfg.BaseURL = value
		case "update-url":
			cfg.UpdateURL = value
		default:
			fmt.Printf("未知配置项: %s (可用: api-key, token, base-url, update-url)\n", key)
			return
		}
		if err := cfg.Save(); err != nil {
			fmt.Printf("保存失败: %v\n", err)
			return
		}
		fmt.Printf("已设置 %s -> %s\n", key, maskKey(value))
		fmt.Printf("配置文件: %s\n", config.Path())
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "获取配置项",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "api-key":
			fmt.Println(cfg.APIKey)
		case "token":
			fmt.Println(cfg.Token)
		case "base-url":
			fmt.Println(cfg.BaseURL)
		case "update-url":
			fmt.Println(cfg.UpdateURL)
		case "path":
			fmt.Println(config.Path())
		default:
			fmt.Printf("未知配置项: %s (可用: api-key, token, base-url, update-url, path)\n", args[0])
		}
	},
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "显示配置文件路径",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(config.Path())
	},
}

// 快捷命令：直接设置 API Key
var configApiKeyCmd = &cobra.Command{
	Use:     "apikey <your_api_key>",
	Aliases: []string{"api-key"},
	Short:   "设置 API Key (快捷命令)",
	Long:    "等同于 `keystore config set api-key <key>`，但更方便。",
	Example: "  keystore config apikey ks_live_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg.APIKey = args[0]
		if err := cfg.Save(); err != nil {
			fmt.Printf("保存失败: %v\n", err)
			return
		}
		fmt.Printf("API Key 已保存 -> %s\n", maskKey(args[0]))
		fmt.Printf("配置文件: %s\n", config.Path())
	},
}

var configClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "清除所有配置",
	Run: func(cmd *cobra.Command, args []string) {
		cfg.APIKey = ""
		cfg.Token = ""
		if err := cfg.Save(); err != nil {
			fmt.Printf("清除失败: %v\n", err)
			return
		}
		fmt.Println("已清除 API Key 和 Token")
	},
}

func init() {
	configCmd.AddCommand(configSetCmd, configGetCmd, configPathCmd, configApiKeyCmd, configClearCmd)
	rootCmd.AddCommand(configCmd)
}
