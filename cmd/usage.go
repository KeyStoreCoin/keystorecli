package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var usageCmd = &cobra.Command{
	Use:   "usage",
	Short: "API 使用统计",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/usage")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var u struct {
				TodayCalls  int     `json:"today_calls"`
				TotalCalls  int     `json:"total_calls"`
				ErrorCalls  int     `json:"error_calls"`
				SuccessRate float64 `json:"success_rate"`
				AvgLatency  int     `json:"avg_latency"`
			}
			if json.Unmarshal(d, &u) == nil {
				output.PrintKV([][2]string{
					{"Today Calls", fmt.Sprintf("%d", u.TodayCalls)},
					{"Total Calls", fmt.Sprintf("%d", u.TotalCalls)},
					{"Error Calls", fmt.Sprintf("%d", u.ErrorCalls)},
					{"Success Rate", fmt.Sprintf("%.2f%%", u.SuccessRate)},
					{"Avg Latency", fmt.Sprintf("%dms", u.AvgLatency)},
				})
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var usageLogsCmd = &cobra.Command{
	Use:   "logs",
	Short: "API 调用日志明细",
	Run: func(cmd *cobra.Command, args []string) {
		path := "/usage/logs"
		module, _ := cmd.Flags().GetString("module")
		limit, _ := cmd.Flags().GetInt("limit")
		if module == "" {
			fmt.Println("请提供 --module 参数 (如: --module coinglass)")
			return
		}
		sep := "?"
		path += sep + "module=" + module
		sep = "&"
		if limit > 0 {
			path += fmt.Sprintf("%slimit=%d", sep, limit)
		}
		data, err := cli.Get(path)
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var logs []struct {
				ID         int    `json:"id"`
				ModuleSlug string `json:"module_slug"`
				Path       string `json:"path"`
				Method     string `json:"method"`
				StatusCode int    `json:"status_code"`
				LatencyMs  int    `json:"latency_ms"`
				CreatedAt  string `json:"created_at"`
			}
			if json.Unmarshal(d, &logs) == nil {
				headers := []string{"ID", "Module", "Method", "Path", "Status", "Latency", "Time"}
				rows := make([][]string, len(logs))
				for i, l := range logs {
					p := l.Path
					if len(p) > 35 {
						p = p[:35] + "..."
					}
					rows[i] = []string{
						fmt.Sprintf("%d", l.ID), l.ModuleSlug, l.Method, p,
						fmt.Sprintf("%d", l.StatusCode),
						fmt.Sprintf("%dms", l.LatencyMs), l.CreatedAt,
					}
				}
				output.PrintTable(headers, rows)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

func init() {
	usageLogsCmd.Flags().String("module", "", "按模块 slug 过滤")
	usageLogsCmd.Flags().Int("limit", 50, "返回条数")

	usageCmd.AddCommand(usageLogsCmd)
	rootCmd.AddCommand(usageCmd)
}
