package cmd

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"keystore_cli/internal/output"
	"keystore_cli/internal/validate"

	"github.com/spf13/cobra"
)

//go:embed coinglass_spec.json
var coinglassSpecData []byte

//go:embed coinglass_v3_spec.json
var coinglassV3SpecData []byte

//go:embed docs/coinglass/api.md
var coinglassDocAPI string

//go:embed docs/coinglass/params.md
var coinglassDocParams string

//go:embed docs/coinglass/examples.md
var coinglassDocExamples string

type coinglassSpec struct {
	Version        string              `json:"version"`
	BaseURL        string              `json:"base_url"`
	TotalEndpoints int                 `json:"total_endpoints"`
	Categories     []string            `json:"categories"`
	Endpoints      []coinglassEndpoint `json:"endpoints"`
}

type coinglassEndpoint struct {
	Title      string              `json:"title"`
	Path       string              `json:"path"`
	Category   string              `json:"category"`
	DocURL     string              `json:"doc_url"`
	Method     string              `json:"method"`
	Parameters []coinglassParam    `json:"parameters"`
}

type coinglassParam struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

var coinglassCmd = &cobra.Command{
	Use:   "coinglass",
	Short: "Coinglass 加密货币衍生品数据 (V4: 156 端点 + V3: 38 端点)",
	Long:  "通过 KeyStore 代理访问 Coinglass V4/V3 API。\n\nV4 (推荐): keystore coinglass <分类> <子命令>\nV3 (兼容): keystore coinglass v3 <子命令>\n\n使用 --json 输出原始 JSON。",
}

// loadSpecData 优先从 cache 目录读取，fallback 到内嵌数据
func loadSpecData(filename string, embedded []byte) []byte {
	// 尝试读 cache/<filename>
	cachePath := filepath.Join(specCacheDir(), filename)
	if data, err := os.ReadFile(cachePath); err == nil && len(data) > 0 {
		return data
	}
	return embedded
}

// specCacheDir 返回 spec 缓存目录（与 config.CacheDir() 保持一致）
// 为了避免循环依赖，这里独立实现
func specCacheDir() string {
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		return filepath.Join(filepath.Dir(exe), "cache")
	}
	return "cache"
}

func init() {
	var spec coinglassSpec
	specData := loadSpecData("coinglass_spec.json", coinglassSpecData)
	if err := json.Unmarshal(specData, &spec); err != nil {
		return
	}

	// Group endpoints by top-level category
	groups := make(map[string]*cobra.Command)
	subGroups := make(map[string]map[string]*cobra.Command) // group -> subgroup -> cmd

	for _, ep := range spec.Endpoints {
		parts := strings.SplitN(ep.Category, " > ", 2)
		groupName := slugify(parts[0])

		// Ensure group command exists
		if _, ok := groups[groupName]; !ok {
			groups[groupName] = &cobra.Command{
				Use:   groupName,
				Short: parts[0] + " 相关接口",
			}
			subGroups[groupName] = make(map[string]*cobra.Command)
			coinglassCmd.AddCommand(groups[groupName])
		}

		parentCmd := groups[groupName]

		// If there's a subcategory, create subgroup
		if len(parts) > 1 {
			subName := slugify(parts[1])
			if _, ok := subGroups[groupName][subName]; !ok {
				subGroups[groupName][subName] = &cobra.Command{
					Use:   subName,
					Short: ep.Category + " 相关接口",
				}
				parentCmd.AddCommand(subGroups[groupName][subName])
			}
			parentCmd = subGroups[groupName][subName]
		}

		// Create endpoint command
		endpointCmd := makeEndpointCmd(ep)
		parentCmd.AddCommand(endpointCmd)
	}

	// Load V3 endpoints
	var v3Spec coinglassSpec
	v3Data := loadSpecData("coinglass_v3_spec.json", coinglassV3SpecData)
	if err := json.Unmarshal(v3Data, &v3Spec); err == nil {
		v3Cmd := &cobra.Command{
			Use:   "v3",
			Short: "Coinglass V3 API (旧版兼容接口)",
		}
		v3Groups := make(map[string]*cobra.Command)
		for _, ep := range v3Spec.Endpoints {
			parts := strings.SplitN(ep.Category, " > ", 2)
			groupName := slugify(parts[len(parts)-1])

			if _, ok := v3Groups[groupName]; !ok {
				v3Groups[groupName] = &cobra.Command{
					Use:   groupName,
					Short: ep.Category + " 相关接口",
				}
				v3Cmd.AddCommand(v3Groups[groupName])
			}

			endpointCmd := makeEndpointCmdWithVersion(ep, "v3")
			v3Groups[groupName].AddCommand(endpointCmd)
		}
		coinglassCmd.AddCommand(v3Cmd)
	}

	// Add coinglass-specific docs subcommand
	coinglassCmd.AddCommand(newCoinglassDocsCmd())

	rootCmd.AddCommand(coinglassCmd)
}

func newCoinglassDocsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "docs [topic]",
		Short: "查看 Coinglass 模块文档",
		Long: `Coinglass 模块内置文档。

可用主题:
  api         全部 194 端点映射（V4 + V3）
  params      Coinglass 专用参数速查
  examples    实战示例集（套利/清算/指标等）
  all         显示全部

示例:
  keystore coinglass docs
  keystore coinglass docs api
  keystore coinglass docs examples`,
		Args: cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 {
				fmt.Println(`Coinglass 模块文档

用法: keystore coinglass docs <topic>

主题:
  api         194 个端点完整映射
  params      参数速查表
  examples    实战示例集
  all         显示全部

常用命令:
  keystore coinglass --help              查看所有分类
  keystore coinglass <cat> --help        查看子类
  keystore coinglass <cat> <sub> <ep> --cols   查看返回字段

官方文档: https://docs.coinglass.com/`)
				return
			}
			switch strings.ToLower(args[0]) {
			case "api", "a":
				fmt.Println(coinglassDocAPI)
			case "params", "param", "p":
				fmt.Println(coinglassDocParams)
			case "examples", "example", "e":
				fmt.Println(coinglassDocExamples)
			case "all":
				fmt.Println(coinglassDocAPI)
				fmt.Println("\n---")
				fmt.Println(coinglassDocParams)
				fmt.Println("\n---")
				fmt.Println(coinglassDocExamples)
			default:
				fmt.Printf("未知主题: %s\n可用: api / params / examples / all\n", args[0])
			}
		},
	}
	return cmd
}

func makeEndpointCmd(ep coinglassEndpoint) *cobra.Command {
	return makeEndpointCmdWithVersion(ep, "v4")
}

func makeEndpointCmdWithVersion(ep coinglassEndpoint, version string) *cobra.Command {
	// Derive command name from path
	cmdName := deriveCmdName(ep.Path)

	epCopy := ep       // capture for closure
	ver := version     // capture for closure
	cmd := &cobra.Command{
		Use:   cmdName,
		Short: epCopy.Title,
		Long:  fmt.Sprintf("%s [%s]\n\nAPI Path: %s\nMethod: %s\nDoc: %s", epCopy.Title, ver, epCopy.Path, epCopy.Method, epCopy.DocURL),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := make(map[string]string)
			for _, p := range epCopy.Parameters {
				val, _ := cmd.Flags().GetString(p.Name)
				if val != "" {
					params[p.Name] = val
				} else if p.Required {
					return fmt.Errorf("必填参数 --%s 缺失", p.Name)
				}
			}

			// 自动修正 symbol 格式（Binance 需要 USDT 后缀）
			if params["exchange"] != "" && params["symbol"] != "" {
				origExchange, origSymbol := params["exchange"], params["symbol"]
				params["exchange"], params["symbol"] = validate.CheckSymbolForExchange(params["exchange"], params["symbol"])
				if params["symbol"] != origSymbol || params["exchange"] != origExchange {
					if debugOut {
						fmt.Fprintf(os.Stderr, "[DEBUG] symbol 自动修正: %s → %s (exchange: %s)\n",
							origSymbol, params["symbol"], params["exchange"])
					}
				}
			}

			// 校验 interval + start_time/end_time 时间范围
			if interval := params["interval"]; interval != "" {
				if err := validate.CheckTimeRange(interval, params["start_time"], params["end_time"]); err != nil {
					return fmt.Errorf("时间范围校验失败: %v\n\n%s", err, validate.IntervalHelp())
				}
			}

			var proxyURL string
			if ver == "v3" {
				// V3 paths like /public/v2/... -> proxy as /v3/api/...
				v3Path := strings.Replace(epCopy.Path, "/public/v2/", "/v3/api/", 1)
				proxyURL = cfg.BaseURL + "/proxy/coinglass" + v3Path
			} else {
				proxyURL = cfg.BaseURL + "/proxy/coinglass" + epCopy.Path
			}
			data, err := cli.GetRaw(proxyURL, params)
			if err != nil {
				return err
			}

			showCols, _ := cmd.Flags().GetBool("cols")
			colSelect, _ := cmd.Flags().GetString("col")

			if showCols {
				printAvailableColumns(data)
				return nil
			}

			output.AutoOutput(data, func(d []byte) {
				if output.TableMode || colSelect != "" {
					output.TableMode = true
					printCoinglassTable(d, colSelect)
				} else {
					output.PrintJSON(d)
				}
			})
			return nil
		},
	}

	for _, p := range ep.Parameters {
		desc := p.Description
		if p.Required {
			desc = "[必填] " + desc
		}
		cmd.Flags().String(p.Name, "", desc)
	}

	cmd.Flags().Bool("cols", false, "列出所有可用列名")
	cmd.Flags().String("col", "", "指定显示的列，逗号分隔 (如: symbol,exchange,apr)")

	return cmd
}

// deriveCmdName extracts a command name from the API path.
// V4: /api/futures/funding-rate/current -> funding-rate-current
// V3: /public/v2/indicator/open_interest_ohlc -> open-interest-ohlc
func deriveCmdName(path string) string {
	// V3 paths: /public/v2/<category>/<name> or /public/v2/<name>
	if strings.HasPrefix(path, "/public/v2/") {
		path = strings.TrimPrefix(path, "/public/v2/")
		// Remove category prefix like "indicator/", "index/", "futures/"
		parts := strings.SplitN(path, "/", 2)
		name := path
		if len(parts) == 2 {
			name = parts[1]
		}
		return slugify(strings.ReplaceAll(name, "_", "-"))
	}

	// V4 paths: /api/<category>/...
	path = strings.TrimPrefix(path, "/api/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) < 2 {
		return slugify(parts[0])
	}
	return slugify(parts[1])
}

// printAvailableColumns lists all available column names from a response.
func printAvailableColumns(data []byte) {
	var resp struct {
		Code string          `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		fmt.Println("无法解析响应")
		return
	}

	// Try array of objects
	var arr []map[string]any
	if err := json.Unmarshal(resp.Data, &arr); err == nil && len(arr) > 0 {
		fmt.Println("可用列名:")
		fmt.Println(strings.Repeat("-", 60))
		for k, v := range arr[0] {
			typeName := fmt.Sprintf("%T", v)
			if nested, ok := v.(map[string]any); ok {
				// Show nested keys
				fmt.Printf("  %-30s (object)\n", k)
				for nk, nv := range nested {
					fmt.Printf("    %-28s (%T)\n", k+"."+nk, nv)
				}
			} else {
				sample := formatValue(v)
				if len(sample) > 25 {
					sample = sample[:25] + "..."
				}
				fmt.Printf("  %-30s (%s)  示例: %s\n", k, typeName, sample)
			}
		}
		fmt.Println(strings.Repeat("-", 60))
		fmt.Println("用法: --col \"symbol,exchange,apr\" --table")
		fmt.Println("嵌套列用点号: --col \"symbol,buy.exchange,buy.funding_rate,sell.exchange\"")
		return
	}

	// Try single object
	var obj map[string]any
	if err := json.Unmarshal(resp.Data, &obj); err == nil {
		fmt.Println("可用字段:")
		for k, v := range obj {
			fmt.Printf("  %-30s (%T)\n", k, v)
		}
		return
	}

	fmt.Println("该接口返回的数据不支持列选择")
}

// printCoinglassTable auto-parses Coinglass JSON response into a bordered table.
func printCoinglassTable(data []byte, colSelect string) {
	var resp struct {
		Code string      `json:"code"`
		Msg  string      `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		output.PrintJSON(data)
		return
	}
	if resp.Code != "0" {
		fmt.Printf("Error (code %s): %s\n", resp.Code, resp.Msg)
		return
	}

	// Parse selected columns
	var selectedCols []string
	if colSelect != "" {
		for _, c := range strings.Split(colSelect, ",") {
			c = strings.TrimSpace(c)
			if c != "" {
				selectedCols = append(selectedCols, c)
			}
		}
	}

	// Try as array of objects
	var arr []map[string]any
	if err := json.Unmarshal(resp.Data, &arr); err == nil && len(arr) > 0 {
		printMapArrayTable(arr, selectedCols)
		return
	}

	// Try as array of strings
	var strArr []string
	if err := json.Unmarshal(resp.Data, &strArr); err == nil {
		headers := []string{"#", "Value"}
		rows := make([][]string, len(strArr))
		for i, s := range strArr {
			rows[i] = []string{fmt.Sprintf("%d", i+1), s}
		}
		output.PrintTable(headers, rows)
		return
	}

	// Try as single object
	var obj map[string]any
	if err := json.Unmarshal(resp.Data, &obj); err == nil {
		// Check if it has a nested list field
		for _, v := range obj {
			if nested, ok := v.([]any); ok && len(nested) > 0 {
				if first, ok := nested[0].(map[string]any); ok {
					_ = first
					mapArr := make([]map[string]any, 0, len(nested))
					for _, item := range nested {
						if m, ok := item.(map[string]any); ok {
							mapArr = append(mapArr, m)
						}
					}
					if len(mapArr) > 0 {
						printMapArrayTable(mapArr, selectedCols)
						return
					}
				}
			}
		}
		// Flat object -> KV table
		pairs := make([][2]string, 0)
		for k, v := range obj {
			pairs = append(pairs, [2]string{k, formatValue(v)})
		}
		output.PrintKV(pairs)
		return
	}

	// Fallback
	output.PrintJSON(data)
}

// maxTableCols limits table columns to keep it readable
const maxTableCols = 8

func printMapArrayTable(arr []map[string]any, selectedCols []string) {
	if len(arr) == 0 {
		return
	}

	var keys, labels []string

	if len(selectedCols) > 0 {
		// User specified columns
		keys = selectedCols
		labels = selectedCols
	} else {
		// Auto-detect: all columns
		keys, labels = collectSmartKeys(arr[0])
	}

	// Build rows
	rows := make([][]string, len(arr))
	for i, item := range arr {
		row := make([]string, len(keys))
		for j, k := range keys {
			row[j] = resolveNestedValue(item, k)
		}
		rows[i] = row
	}

	output.PrintTable(labels, rows)
}

func collectAllKeys(obj map[string]any) []string {
	var keys []string
	for k := range obj {
		keys = append(keys, k)
	}
	return keys
}

func collectSmartKeys(obj map[string]any) (keys []string, labels []string) {
	// Prioritize common important fields first
	priority := []string{"symbol", "exchange", "exchange_name", "ticker", "name", "coin"}
	for _, pk := range priority {
		if _, ok := obj[pk]; ok {
			keys = append(keys, pk)
			labels = append(labels, pk)
		}
	}

	for k, v := range obj {
		// Skip already added priority keys
		skip := false
		for _, pk := range priority {
			if k == pk {
				skip = true
				break
			}
		}
		if skip {
			continue
		}

		switch v.(type) {
		case map[string]any:
			// Nested object -> compress into one column with summary
			keys = append(keys, k+".*")
			labels = append(labels, k)
		case []any:
			// Skip arrays in table view
			continue
		default:
			keys = append(keys, k)
			labels = append(labels, k)
		}
	}
	return
}

func resolveSmartValue(obj map[string]any, key string) string {
	if strings.HasSuffix(key, ".*") {
		// Compressed nested object
		realKey := strings.TrimSuffix(key, ".*")
		val, ok := obj[realKey]
		if !ok {
			return ""
		}
		nested, ok := val.(map[string]any)
		if !ok {
			return formatValue(val)
		}
		return formatNestedSummary(nested)
	}
	return resolveNestedValue(obj, key)
}

// formatNestedSummary creates a readable summary for nested objects like buy/sell
func formatNestedSummary(obj map[string]any) string {
	// Common patterns: exchange + funding_rate, exchange + value, name + value
	exchange, _ := obj["exchange"].(string)
	fr, hasFR := obj["funding_rate"].(float64)
	oi, hasOI := obj["open_interest_usd"].(float64)

	if exchange != "" && hasFR {
		s := fmt.Sprintf("%s (%.4f%%)", exchange, fr)
		if hasOI {
			s += fmt.Sprintf(" OI:$%.0f", oi)
		}
		return s
	}

	// Generic: show up to 3 key=value pairs
	parts := make([]string, 0, 3)
	count := 0
	for k, v := range obj {
		if count >= 3 {
			break
		}
		parts = append(parts, fmt.Sprintf("%s=%s", k, formatValue(v)))
		count++
	}
	return strings.Join(parts, " ")
}

func resolveNestedValue(obj map[string]any, key string) string {
	parts := strings.SplitN(key, ".", 2)
	val, ok := obj[parts[0]]
	if !ok {
		return ""
	}
	if len(parts) == 2 {
		if nested, ok := val.(map[string]any); ok {
			return formatValue(nested[parts[1]])
		}
		return ""
	}
	return formatValue(val)
}

func formatValue(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case float64:
		if val == float64(int64(val)) {
			return fmt.Sprintf("%d", int64(val))
		}
		if val > 1000000 {
			return fmt.Sprintf("%.0f", val)
		}
		if val > 100 {
			return fmt.Sprintf("%.2f", val)
		}
		return fmt.Sprintf("%.6f", val)
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	default:
		b, _ := json.Marshal(v)
		s := string(b)
		if len(s) > 50 {
			s = s[:50] + "..."
		}
		return s
	}
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "/", "-")
	// Remove consecutive dashes
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	s = strings.Trim(s, "-")
	return s
}
