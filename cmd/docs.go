package cmd

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

//go:embed docs/quick.md
var docQuick string

//go:embed docs/platform.md
var docPlatform string

var docsCmd = &cobra.Command{
	Use:   "docs [topic]",
	Short: "查看 CLI 通用文档（快速上手、平台命令）",
	Long: `KeyStore CLI 通用文档。模块专属文档请使用 "keystore <module> docs"。

可用主题:
  quick       快速上手（AI 首选阅读）
  platform    平台命令（认证、订阅、钱包等）
  all         显示全部

示例:
  keystore docs
  keystore docs quick
  keystore coinglass docs   # 查看 coinglass 模块文档
  keystore module list      # 查看所有可用模块`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			printDocsIndex()
			return
		}
		switch strings.ToLower(args[0]) {
		case "quick", "q":
			fmt.Println(docQuick)
		case "platform", "plat", "p":
			fmt.Println(docPlatform)
		case "all":
			fmt.Println(docQuick)
			fmt.Println("\n---")
			fmt.Println(docPlatform)
		default:
			fmt.Printf("未知主题: %s\n\n", args[0])
			printDocsIndex()
		}
	},
}

func printDocsIndex() {
	fmt.Println(`KeyStore CLI 通用文档

用法: keystore docs <topic>

主题:
  quick       快速上手 (AI 首选)    [keystore docs quick]
  platform    平台命令              [keystore docs platform]
  all         显示全部

模块专属文档:
  keystore coinglass docs           # Coinglass 数据模块文档
  keystore module list              # 查看所有可用模块

探索命令:
  keystore <module> --help
  keystore <module> <cmd> --help
  keystore <module> <cmd> --cols    # 查看返回字段

在线文档: https://www.keystore.com.cn/`)
}

func init() {
	rootCmd.AddCommand(docsCmd)
}
