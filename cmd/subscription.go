package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var subCmd = &cobra.Command{
	Use:   "sub",
	Short: "订阅管理",
}

var subListCmd = &cobra.Command{
	Use:   "list",
	Short: "获取订阅列表",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/subscriptions")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var subs []struct {
				ID        int    `json:"id"`
				Status    string `json:"status"`
				AutoRenew bool   `json:"auto_renew"`
				ExpiresAt string `json:"expires_at"`
				Plan      struct {
					Name     string  `json:"name"`
					Price    float64 `json:"price"`
					BillType string  `json:"bill_type"`
				} `json:"plan"`
			}
			if json.Unmarshal(d, &subs) == nil {
				headers := []string{"ID", "Plan", "Price", "Status", "Expires", "Auto-Renew"}
				rows := make([][]string, len(subs))
				for i, s := range subs {
					renew := "No"
					if s.AutoRenew {
						renew = "Yes"
					}
					rows[i] = []string{
						fmt.Sprintf("%d", s.ID), s.Plan.Name,
						fmt.Sprintf("%.2f/%s", s.Plan.Price, s.Plan.BillType),
						s.Status, s.ExpiresAt, renew,
					}
				}
				output.PrintTable(headers, rows)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var subCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建新订阅",
	Run: func(cmd *cobra.Command, args []string) {
		planID, _ := cmd.Flags().GetInt("plan-id")
		moduleID, _ := cmd.Flags().GetInt("module-id")
		duration, _ := cmd.Flags().GetInt("duration")
		body := map[string]interface{}{
			"plan_id":   planID,
			"module_id": moduleID,
		}
		if duration > 0 {
			body["duration_months"] = duration
		}
		data, err := cli.Post("/subscriptions", body)
		if err != nil {
			fmt.Printf("创建失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

var subCancelCmd = &cobra.Command{
	Use:   "cancel",
	Short: "取消订阅",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := cmd.Flags().GetInt("id")
		data, err := cli.Delete(fmt.Sprintf("/subscriptions/%d", id))
		if err != nil {
			fmt.Printf("取消失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

var subAutoRenewCmd = &cobra.Command{
	Use:   "auto-renew",
	Short: "切换自动续费",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := cmd.Flags().GetInt("id")
		enable, _ := cmd.Flags().GetBool("enable")
		data, err := cli.Put(fmt.Sprintf("/subscriptions/%d/auto-renew", id), map[string]bool{"auto_renew": enable})
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

func init() {
	subCreateCmd.Flags().Int("plan-id", 0, "套餐 ID")
	subCreateCmd.Flags().Int("module-id", 0, "模块 ID")
	subCreateCmd.Flags().Int("duration", 1, "订阅月数")

	subCancelCmd.Flags().Int("id", 0, "订阅 ID")

	subAutoRenewCmd.Flags().Int("id", 0, "订阅 ID")
	subAutoRenewCmd.Flags().Bool("enable", true, "true 开启 / false 关闭")

	subCmd.AddCommand(subListCmd, subCreateCmd, subCancelCmd, subAutoRenewCmd)
	rootCmd.AddCommand(subCmd)
}
