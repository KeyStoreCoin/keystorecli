package cmd

import (
	"encoding/json"
	"fmt"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var meCmd = &cobra.Command{
	Use:   "me",
	Short: "获取当前登录用户信息",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/me")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var u struct {
				ID        int    `json:"id"`
				Email     string `json:"email"`
				Username  string `json:"username"`
				Role      string `json:"role"`
				CreatedAt string `json:"created_at"`
			}
			if json.Unmarshal(d, &u) == nil {
				output.PrintKV([][2]string{
					{"ID", fmt.Sprintf("%d", u.ID)},
					{"Email", u.Email},
					{"Username", u.Username},
					{"Role", u.Role},
					{"Created", u.CreatedAt},
				})
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "获取用户详细档案",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/profile")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var u struct {
				ID          int    `json:"id"`
				Email       string `json:"email"`
				Username    string `json:"username"`
				Role        string `json:"role"`
				LastLoginAt string `json:"last_login_at"`
				LastLoginIP string `json:"last_login_ip"`
				CreatedAt   string `json:"created_at"`
			}
			if json.Unmarshal(d, &u) == nil {
				output.PrintKV([][2]string{
					{"ID", fmt.Sprintf("%d", u.ID)},
					{"Email", u.Email},
					{"Username", u.Username},
					{"Role", u.Role},
					{"Last Login", u.LastLoginAt},
					{"Last IP", u.LastLoginIP},
					{"Created", u.CreatedAt},
				})
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var loginLogsCmd = &cobra.Command{
	Use:   "login-logs",
	Short: "获取登录历史记录",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := cli.Get("/login-logs")
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var logs []struct {
				ID        int    `json:"id"`
				IP        string `json:"ip"`
				UserAgent string `json:"user_agent"`
				CreatedAt string `json:"created_at"`
				Status    string `json:"status"`
			}
			if json.Unmarshal(d, &logs) == nil {
				headers := []string{"ID", "IP", "Status", "Time", "User-Agent"}
				rows := make([][]string, len(logs))
				for i, l := range logs {
					ua := l.UserAgent
					if len(ua) > 40 {
						ua = ua[:40] + "..."
					}
					rows[i] = []string{fmt.Sprintf("%d", l.ID), l.IP, l.Status, l.CreatedAt, ua}
				}
				output.PrintTable(headers, rows)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

func init() {
	rootCmd.AddCommand(meCmd, profileCmd, loginLogsCmd)
}
