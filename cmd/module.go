package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var moduleCmd = &cobra.Command{
	Use:   "module",
	Short: "模块市场",
}

var moduleListCmd = &cobra.Command{
	Use:   "list",
	Short: "获取所有模块列表",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/modules")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var modules []struct {
				ID          int    `json:"id"`
				Name        string `json:"name"`
				Slug        string `json:"slug"`
				Category    string `json:"category"`
				Description string `json:"description"`
				IsOnline    bool   `json:"is_online"`
			}
			if json.Unmarshal(d, &modules) == nil {
				headers := []string{"ID", "Name", "Slug", "Category", "Online", "Description"}
				rows := make([][]string, len(modules))
				for i, m := range modules {
					online := "No"
					if m.IsOnline {
						online = "Yes"
					}
					desc := m.Description
					if len(desc) > 30 {
						desc = desc[:30] + "..."
					}
					rows[i] = []string{fmt.Sprintf("%d", m.ID), m.Name, m.Slug, m.Category, online, desc}
				}
				output.PrintTable(headers, rows)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var moduleInfoCmd = &cobra.Command{
	Use:   "info <slug>",
	Short: "获取模块详情",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/modules/" + args[0])
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { output.PrintJSON(d) })
	},
}

var modulePlansCmd = &cobra.Command{
	Use:   "plans <slug>",
	Short: "获取模块套餐列表",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/modules/" + args[0] + "/plans")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var plans []struct {
				ID        int     `json:"id"`
				Name      string  `json:"name"`
				Slug      string  `json:"slug"`
				Price     float64 `json:"price"`
				BillType  string  `json:"bill_type"`
				RateLimit int     `json:"rate_limit"`
				Features  json.RawMessage `json:"features"`
			}
			if json.Unmarshal(d, &plans) == nil {
				headers := []string{"ID", "Name", "Price", "Bill", "Rate Limit"}
				rows := make([][]string, len(plans))
				for i, p := range plans {
					rows[i] = []string{
						fmt.Sprintf("%d", p.ID), p.Name,
						fmt.Sprintf("%.2f", p.Price), p.BillType,
						fmt.Sprintf("%d/min", p.RateLimit),
					}
				}
				output.PrintTable(headers, rows)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var moduleAPISpecCmd = &cobra.Command{
	Use:   "api-spec <slug>",
	Short: "获取模块 API 规范",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/modules/" + args[0] + "/api-spec")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.PrintJSON(data)
	},
}

func init() {
	moduleCmd.AddCommand(moduleListCmd, moduleInfoCmd, modulePlansCmd, moduleAPISpecCmd)
	rootCmd.AddCommand(moduleCmd)
}
