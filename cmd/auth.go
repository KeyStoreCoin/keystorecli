package cmd

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"keystore_cli/internal/output"

	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "登录并保存 Token（交互式验证码）",
	Run: func(cmd *cobra.Command, args []string) {
		email, _ := cmd.Flags().GetString("email")
		password, _ := cmd.Flags().GetString("password")
		reader := bufio.NewReader(os.Stdin)

		if email == "" {
			fmt.Print("邮箱: ")
			email, _ = reader.ReadString('\n')
			email = strings.TrimSpace(email)
		}
		if password == "" {
			fmt.Print("密码: ")
			password, _ = reader.ReadString('\n')
			password = strings.TrimSpace(password)
		}

		// 1. 获取验证码
		captchaData, err := cli.Get("/captcha/new")
		if err != nil {
			fmt.Printf("获取验证码失败: %v\n", err)
			return
		}
		var captcha struct {
			CaptchaID string `json:"captcha_id"`
		}
		if err := json.Unmarshal(captchaData, &captcha); err != nil {
			fmt.Printf("解析验证码失败: %v\n", err)
			return
		}

		// 2. 获取验证码图片
		imgData, err := cli.GetRaw(cfg.BaseURL+"/captcha/image/"+captcha.CaptchaID, nil)
		if err != nil {
			fmt.Printf("获取验证码图片失败: %v\n", err)
			return
		}

		// 3. 在终端展示验证码图片（iTerm2 inline image protocol）
		b64 := base64.StdEncoding.EncodeToString(imgData)
		fmt.Printf("\033]1337;File=inline=1;width=30;preserveAspectRatio=1:%s\a\n", b64)
		fmt.Println("(如果图片未显示，验证码已保存到 /tmp/keystore_captcha.png)")
		os.WriteFile("/tmp/keystore_captcha.png", imgData, 0644)

		// 4. 用户输入验证码
		fmt.Print("验证码: ")
		captchaCode, _ := reader.ReadString('\n')
		captchaCode = strings.TrimSpace(captchaCode)

		// 5. 登录
		data, err := cli.Post("/auth/login", map[string]string{
			"email":        email,
			"password":     password,
			"captcha_id":   captcha.CaptchaID,
			"captcha_code": captchaCode,
		})
		if err != nil {
			fmt.Printf("登录失败: %v\n", err)
			return
		}

		output.AutoOutput(data, func(d []byte) {
			var resp struct {
				Token string `json:"token"`
				User  struct {
					Email    string `json:"email"`
					Username string `json:"username"`
					Role     string `json:"role"`
				} `json:"user"`
			}
			if json.Unmarshal(d, &resp) == nil && resp.Token != "" {
				cfg.Token = resp.Token
				if err := cfg.Save(); err != nil {
					fmt.Printf("保存配置失败: %v\n", err)
					return
				}
				fmt.Printf("登录成功! 用户: %s (%s)\nToken 已保存，所有接口已可用\n", resp.User.Username, resp.User.Email)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "注册新用户",
	Run: func(cmd *cobra.Command, args []string) {
		email, _ := cmd.Flags().GetString("email")
		password, _ := cmd.Flags().GetString("password")
		username, _ := cmd.Flags().GetString("username")
		if email == "" || password == "" || username == "" {
			fmt.Println("请提供 --email, --password 和 --username")
			return
		}
		data, err := cli.Post("/auth/register", map[string]string{
			"email":    email,
			"password": password,
			"username": username,
		})
		if err != nil {
			fmt.Printf("注册失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			var resp struct {
				Token string `json:"token"`
				User  struct {
					Username string `json:"username"`
				} `json:"user"`
			}
			if json.Unmarshal(d, &resp) == nil && resp.Token != "" {
				cfg.Token = resp.Token
				cfg.Save()
				fmt.Printf("注册成功! 用户: %s\nToken 已保存\n", resp.User.Username)
			} else {
				fmt.Println(string(d))
			}
		})
	},
}

var forgotPasswordCmd = &cobra.Command{
	Use:   "forgot-password",
	Short: "发送密码重置邮件",
	Run: func(cmd *cobra.Command, args []string) {
		email, _ := cmd.Flags().GetString("email")
		if email == "" {
			fmt.Println("请提供 --email")
			return
		}
		data, err := cli.Post("/auth/forgot-password", map[string]string{"email": email})
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			return
		}
		output.AutoOutput(data, func(d []byte) {
			fmt.Println(string(d))
		})
	},
}

func init() {
	loginCmd.Flags().String("email", "", "登录邮箱")
	loginCmd.Flags().String("password", "", "密码")

	registerCmd.Flags().String("email", "", "注册邮箱")
	registerCmd.Flags().String("password", "", "密码 (≥8位)")
	registerCmd.Flags().String("username", "", "用户名")

	forgotPasswordCmd.Flags().String("email", "", "注册邮箱")

	rootCmd.AddCommand(loginCmd, registerCmd, forgotPasswordCmd)
}
