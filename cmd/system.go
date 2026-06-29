package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var healthCmd = &cobra.Command{
	Use:   "health",
	Short: "系统健康检查",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/health")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var h struct {
				Status   string `json:"status"`
				Services []struct {
					Name   string `json:"name"`
					Status string `json:"status"`
					Info   string `json:"info"`
				} `json:"services"`
				Time string `json:"time"`
			}
			if json.Unmarshal(d, &h) == nil {
				fmt.Printf("Status: %s\n", h.Status)
				fmt.Printf("Time:   %s\n\n", h.Time)
				if len(h.Services) > 0 {
					headers := []string{"Service", "Status", "Info"}
					rows := make([][]string, len(h.Services))
					for i, s := range h.Services {
						rows[i] = []string{s.Name, s.Status, s.Info}
					}
					output.PrintTable(headers, rows)
				}
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var settingsCmd = &cobra.Command{
	Use:   "settings",
	Short: "获取平台公开配置",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/settings/public")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { output.PrintJSON(d) })
	},
}

func init() {
	rootCmd.AddCommand(healthCmd, settingsCmd)
}
