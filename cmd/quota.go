package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

type subscription struct {
	ID       int    `json:"id"`
	ModuleID int    `json:"module_id"`
	Status   string `json:"status"`
	Plan     struct {
		Name      string  `json:"name"`
		Slug      string  `json:"slug"`
		BillType  string  `json:"bill_type"`
		Price     float64 `json:"price"`
		RateLimit int     `json:"rate_limit"`
		TierSlug  string  `json:"tier_slug"`
	} `json:"plan"`
	StartedAt string `json:"started_at"`
	ExpiresAt string `json:"expires_at"`
	AutoRenew bool   `json:"auto_renew"`
}

type usageSummary struct {
	TodayCalls  int             `json:"today_calls"`
	TotalCalls  int             `json:"total_calls"`
	ErrorCalls  int             `json:"error_calls"`
	SuccessRate float64         `json:"success_rate"`
	AvgLatency  float64         `json:"avg_latency"`
	Modules     json.RawMessage `json:"modules"`
	Recent      json.RawMessage `json:"recent"`
}

var quotaCmd = &cobra.Command{
	Use:   "quota",
	Short: "查看当前用户的订阅额度和 API 使用情况",
	Long:  "查询订阅状态、套餐等级、到期时间、API 调用量等信息，方便了解剩余额度。",
	Run: func(cmd *cobra.Command, args []string) {
		moduleFilter, _ := cmd.Flags().GetString("module")

		// Fetch subscriptions
		subData, subErr := cli.Get("/subscriptions")
		// Fetch usage
		usageData, usageErr := cli.Get("/usage")

		if output.JSONMode {
			result := map[string]json.RawMessage{}
			if subErr == nil {
				result["subscriptions"] = subData
			}
			if usageErr == nil {
				result["usage"] = usageData
			}
			out, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(out))
			return
		}

		// Parse and display subscriptions
		fmt.Println("=== 订阅额度 ===")
		if subErr != nil {
			fmt.Printf("获取订阅失败: %v\n", subErr)
		} else {
			var subs []subscription
			if json.Unmarshal(subData, &subs) == nil {
				filtered := subs
				if moduleFilter != "" {
					filtered = nil
					for _, s := range subs {
						if fmt.Sprintf("%d", s.ModuleID) == moduleFilter {
							filtered = append(filtered, s)
						}
					}
				}
				if len(filtered) == 0 {
					fmt.Println("  无活跃订阅")
				} else {
					headers := []string{"Module", "Plan", "Status", "Rate Limit", "Expires", "Auto-Renew"}
					rows := make([][]string, len(filtered))
					for i, s := range filtered {
						renew := "No"
						if s.AutoRenew {
							renew = "Yes"
						}
						// Trim timezone from expires
						expires := s.ExpiresAt
						if len(expires) > 19 {
							expires = expires[:10]
						}
						rows[i] = []string{
							fmt.Sprintf("module_%d", s.ModuleID),
							fmt.Sprintf("%s (%s)", s.Plan.Name, s.Plan.BillType),
							s.Status,
							fmt.Sprintf("%d/min", s.Plan.RateLimit),
							expires,
							renew,
						}
					}
					output.PrintTable(headers, rows)
				}
			} else {
				fmt.Println(string(subData))
			}
		}

		fmt.Println()

		// Parse and display usage
		fmt.Println("=== API 使用量 ===")
		if usageErr != nil {
			fmt.Printf("获取使用量失败: %v\n", usageErr)
		} else {
			var u usageSummary
			if json.Unmarshal(usageData, &u) == nil {
				output.PrintKV([][2]string{
					{"Today Calls", fmt.Sprintf("%d", u.TodayCalls)},
					{"Total Calls", fmt.Sprintf("%d", u.TotalCalls)},
					{"Error Calls", fmt.Sprintf("%d", u.ErrorCalls)},
					{"Success Rate", fmt.Sprintf("%.2f%%", u.SuccessRate)},
					{"Avg Latency", fmt.Sprintf("%.0fms", u.AvgLatency)},
				})

				// Show recent calls summary
				var recent []struct {
					Path       string `json:"path"`
					Method     string `json:"method"`
					StatusCode int    `json:"status_code"`
					LatencyMs  int    `json:"latency_ms"`
					Module     string `json:"module_slug"`
					CreatedAt  string `json:"created_at"`
				}
				if json.Unmarshal(u.Recent, &recent) == nil && len(recent) > 0 {
					fmt.Printf("\n最近 %d 次调用:\n", len(recent))
					limit := len(recent)
					if limit > 5 {
						limit = 5
					}
					headers := []string{"Module", "Method", "Path", "Status", "Latency", "Time"}
					rows := make([][]string, limit)
					for i := 0; i < limit; i++ {
						r := recent[i]
						p := r.Path
						if len(p) > 40 {
							p = p[:40] + "..."
						}
						t := r.CreatedAt
						if len(t) > 16 {
							t = t[:16]
						}
						rows[i] = []string{r.Module, r.Method, p, fmt.Sprintf("%d", r.StatusCode), fmt.Sprintf("%dms", r.LatencyMs), t}
					}
					output.PrintTable(headers, rows)
				}
			} else {
				output.PrintJSON(usageData)
			}
		}
	},
}

func init() {
	quotaCmd.Flags().String("module", "", "按模块 ID 过滤")
	rootCmd.AddCommand(quotaCmd)
}
