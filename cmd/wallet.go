package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var walletCmd = &cobra.Command{
	Use:   "wallet",
	Short: "钱包信息与充值",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/wallet")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var w struct {
				Balance      float64 `json:"balance"`
				Transactions []struct {
					ID        int     `json:"id"`
					Type      string  `json:"type"`
					Amount    float64 `json:"amount"`
					Balance   float64 `json:"balance"`
					RefType   string  `json:"ref_type"`
					CreatedAt string  `json:"created_at"`
				} `json:"transactions"`
			}
			if json.Unmarshal(d, &w) == nil {
				fmt.Printf("余额: %.2f\n\n", w.Balance)
				if len(w.Transactions) > 0 {
					headers := []string{"ID", "Type", "Amount", "Balance", "Ref", "Time"}
					rows := make([][]string, len(w.Transactions))
					for i, t := range w.Transactions {
						rows[i] = []string{
							fmt.Sprintf("%d", t.ID), t.Type,
							fmt.Sprintf("%.2f", t.Amount),
							fmt.Sprintf("%.2f", t.Balance),
							t.RefType, t.CreatedAt,
						}
					}
					output.PrintTable(headers, rows)
				}
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var walletTopupCmd = &cobra.Command{
	Use:   "topup",
	Short: "钱包充值",
	Run: func(cmd *cobra.Command, args []string) {
		amount, _ := cmd.Flags().GetFloat64("amount")
		data, err := cli.Post("/wallet/topup", map[string]float64{"amount": amount})
		if err != nil {
			fmt.Printf("充值失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) { fmt.Println(string(d)) })
	},
}

func init() {
	walletTopupCmd.Flags().Float64("amount", 0, "充值金额 (最小 1)")

	walletCmd.AddCommand(walletTopupCmd)
	rootCmd.AddCommand(walletCmd)
}
