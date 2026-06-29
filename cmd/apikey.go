package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var keyCmd = &cobra.Command{
	Use:   "key",
	Short: "API Key 管理",
}

var keyListCmd = &cobra.Command{
	Use:   "list",
	Short: "获取 API Key 列表",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/apikeys")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var keys []struct {
				ID         int    `json:"id"`
				Key        string `json:"key"`
				Name       string `json:"name"`
				PlanType   string `json:"plan_type"`
				IsActive   bool   `json:"is_active"`
				LastUsedAt string `json:"last_used_at"`
			}
			if json.Unmarshal(d, &keys) == nil {
				headers := []string{"ID", "Name", "Key", "Plan", "Active", "Last Used"}
				rows := make([][]string, len(keys))
				for i, k := range keys {
					active := "No"
					if k.IsActive {
						active = "Yes"
					}
					keyDisplay := k.Key
					if len(keyDisplay) > 20 {
						keyDisplay = keyDisplay[:20] + "..."
					}
					rows[i] = []string{fmt.Sprintf("%d", k.ID), k.Name, keyDisplay, k.PlanType, active, k.LastUsedAt}
				}
				output.PrintTable(headers, rows)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var keyCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建新的 API Key",
	Run: func(cmd *cobra.Command, args []string) {
		name, _ := cmd.Flags().GetString("name")
		planType, _ := cmd.Flags().GetString("plan-type")
		body := map[string]string{"name": name}
		if planType != "" {
			body["plan_type"] = planType
		}
		data, err := cli.Post("/apikeys", body)
		if err != nil {
			fmt.Printf("创建失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var k struct {
				Key  string `json:"key"`
				Name string `json:"name"`
			}
			if json.Unmarshal(d, &k) == nil {
				fmt.Printf("API Key 已创建:\n  名称: %s\n  Key:  %s\n", k.Name, k.Key)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var keyDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "删除 API Key",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := cmd.Flags().GetInt("id")
		data, err := cli.Delete(fmt.Sprintf("/apikeys/%d", id))
		if err != nil {
			fmt.Printf("删除失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

func init() {
	keyCreateCmd.Flags().String("name", "", "Key 名称")
	keyCreateCmd.Flags().String("plan-type", "", "套餐类型: startup / professional")

	keyDeleteCmd.Flags().Int("id", 0, "API Key ID")

	keyCmd.AddCommand(keyListCmd, keyCreateCmd, keyDeleteCmd)
	rootCmd.AddCommand(keyCmd)
}
