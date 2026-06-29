package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var orderCmd = &cobra.Command{
	Use:   "order",
	Short: "订单管理",
}

var orderListCmd = &cobra.Command{
	Use:   "list",
	Short: "获取订单列表",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/orders")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var orders []struct {
				ID        int     `json:"id"`
				Type      string  `json:"type"`
				Amount    float64 `json:"amount"`
				Status    string  `json:"status"`
				CreatedAt string  `json:"created_at"`
			}
			if json.Unmarshal(d, &orders) == nil {
				headers := []string{"ID", "Type", "Amount", "Status", "Created"}
				rows := make([][]string, len(orders))
				for i, o := range orders {
					rows[i] = []string{
						fmt.Sprintf("%d", o.ID), o.Type,
						fmt.Sprintf("%.2f", o.Amount),
						o.Status, o.CreatedAt,
					}
				}
				output.PrintTable(headers, rows)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var orderDetailCmd = &cobra.Command{
	Use:   "detail",
	Short: "获取订单详情",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := cmd.Flags().GetInt("id")
		data, err := cli.Get(fmt.Sprintf("/orders/%d", id))
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

var orderCheckoutCmd = &cobra.Command{
	Use:   "checkout",
	Short: "创建结算订单",
	Run: func(cmd *cobra.Command, args []string) {
		planID, _ := cmd.Flags().GetInt("plan-id")
		moduleID, _ := cmd.Flags().GetInt("module-id")
		promoCode, _ := cmd.Flags().GetString("promo-code")
		duration, _ := cmd.Flags().GetInt("duration")
		body := map[string]any{
			"plan_id":   planID,
			"module_id": moduleID,
		}
		if promoCode != "" {
			body["promo_code"] = promoCode
		}
		if duration > 0 {
			body["duration_months"] = duration
		}
		data, err := cli.Post("/orders/checkout", body)
		if err != nil {
			fmt.Printf("创建失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

var orderPayCmd = &cobra.Command{
	Use:   "pay",
	Short: "支付订单",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := cmd.Flags().GetInt("id")
		data, err := cli.Post(fmt.Sprintf("/orders/%d/pay", id), nil)
		if err != nil {
			fmt.Printf("支付失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

var promoVerifyCmd = &cobra.Command{
	Use:   "verify-promo",
	Short: "验证优惠码",
	Run: func(cmd *cobra.Command, args []string) {
		code, _ := cmd.Flags().GetString("code")
		data, err := cli.Post("/promo/verify", map[string]string{"code": code})
		if err != nil {
			fmt.Printf("验证失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

func init() {
	orderDetailCmd.Flags().Int("id", 0, "订单 ID")

	orderCheckoutCmd.Flags().Int("plan-id", 0, "套餐 ID")
	orderCheckoutCmd.Flags().Int("module-id", 0, "模块 ID")
	orderCheckoutCmd.Flags().String("promo-code", "", "优惠码")
	orderCheckoutCmd.Flags().Int("duration", 0, "订阅月数")

	orderPayCmd.Flags().Int("id", 0, "订单 ID")

	promoVerifyCmd.Flags().String("code", "", "优惠码")

	orderCmd.AddCommand(orderListCmd, orderDetailCmd, orderCheckoutCmd, orderPayCmd, promoVerifyCmd)
	rootCmd.AddCommand(orderCmd)
}
