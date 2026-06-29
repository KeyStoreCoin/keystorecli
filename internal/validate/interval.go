package validate

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Pro 套餐各 interval 对应的最大历史天数
var IntervalMaxDays = map[string]int{
	"1m":  12,
	"3m":  40,
	"5m":  60,
	"15m": 180,
	"30m": 360,
	"1h":  720,
	"2h":  720,
	"4h":  720,
	"6h":  720,
	"8h":  720,
	"12h": 720,
	"1d":  720,
	"1w":  720,
}

// CheckTimeRange 校验 start_time/end_time 是否在 interval 允许的最大范围内
// 参数均为毫秒时间戳字符串，interval 为 K线间隔
// 返回 nil 表示通过，否则返回错误提示
func CheckTimeRange(interval, startTimeStr, endTimeStr string) error {
	if interval == "" {
		return nil
	}

	maxDays, ok := IntervalMaxDays[interval]
	if !ok {
		return nil // 未知 interval 不校验
	}

	now := time.Now()

	// 解析 start_time
	if startTimeStr != "" {
		startMs, err := strconv.ParseInt(startTimeStr, 10, 64)
		if err != nil {
			return fmt.Errorf("--start_time 格式错误，需要毫秒时间戳（如 %d）", now.Add(-24*time.Hour).UnixMilli())
		}
		startTime := time.UnixMilli(startMs)

		// 检查 start_time 不能超过 maxDays 前
		earliest := now.AddDate(0, 0, -maxDays)
		if startTime.Before(earliest) {
			return fmt.Errorf("--start_time 超出范围：interval=%s 最多查询 %d 天历史\n"+
				"  允许最早时间: %s（%d）\n"+
				"  你传入的时间: %s（%d）",
				interval, maxDays,
				earliest.Format("2006-01-02"), earliest.UnixMilli(),
				startTime.Format("2006-01-02"), startMs)
		}

		// 检查 start_time 不能在未来
		if startTime.After(now) {
			return fmt.Errorf("--start_time 不能是未来时间")
		}
	}

	// 解析 end_time
	if endTimeStr != "" {
		endMs, err := strconv.ParseInt(endTimeStr, 10, 64)
		if err != nil {
			return fmt.Errorf("--end_time 格式错误，需要毫秒时间戳（如 %d）", now.UnixMilli())
		}
		endTime := time.UnixMilli(endMs)

		// end_time 不能超过当前时间太多（允许 1 小时误差）
		if endTime.After(now.Add(1 * time.Hour)) {
			return fmt.Errorf("--end_time 不能超过当前时间")
		}
	}

	// 检查 start_time < end_time
	if startTimeStr != "" && endTimeStr != "" {
		startMs, _ := strconv.ParseInt(startTimeStr, 10, 64)
		endMs, _ := strconv.ParseInt(endTimeStr, 10, 64)
		if startMs >= endMs {
			return fmt.Errorf("--start_time 必须早于 --end_time")
		}
	}

	return nil
}

// 各交易所 symbol 格式
// Binance: BTCUSDT
// OKX: BTC-USDT-SWAP
// Bybit: BTCUSDT
// Bitget: BTCUSDT
// 其他大多用 BTCUSDT

// CheckSymbolForExchange 自动修正 symbol 格式匹配交易所要求
func CheckSymbolForExchange(exchange, symbol string) (string, string) {
	if exchange == "" || symbol == "" {
		return exchange, symbol
	}

	exchangeLower := strings.ToLower(exchange)

	// 标准化交易所名
	exchangeNames := map[string]string{
		"binance": "Binance", "okx": "OKX", "bybit": "Bybit",
		"bitget": "Bitget", "kucoin": "KuCoin", "mexc": "MEXC",
		"gate": "Gate", "htx": "HTX", "bitmex": "Bitmex", "coinbase": "Coinbase",
		"deribit": "Deribit", "hyperliquid": "Hyperliquid",
	}
	if name, ok := exchangeNames[exchangeLower]; ok {
		exchange = name
	}

	symbolUpper := strings.ToUpper(symbol)

	// 判断是否是纯币名（不含 USDT/- 等分隔符）
	isPureCoin := !strings.Contains(symbolUpper, "USDT") &&
		!strings.Contains(symbolUpper, "USDC") &&
		!strings.Contains(symbolUpper, "USD") &&
		!strings.Contains(symbolUpper, "-") &&
		!strings.Contains(symbolUpper, "_")

	if !isPureCoin {
		// 已经是完整交易对，不修改（但统一大写）
		return exchange, symbolUpper
	}

	// 纯币名 → 按交易所格式补全
	switch exchangeLower {
	case "okx":
		// OKX: BTC → BTC-USDT-SWAP
		symbol = symbolUpper + "-USDT-SWAP"
	case "bitmex":
		// Bitmex: BTC → XBTUSD (特殊)
		if symbolUpper == "BTC" {
			symbol = "XBTUSD"
		} else {
			symbol = symbolUpper + "USD"
		}
	default:
		// Binance/Bybit/Bitget/KuCoin/MEXC/Gate/HTX 等: BTC → BTCUSDT
		symbol = symbolUpper + "USDT"
	}

	return exchange, symbol
}

// IntervalHelp 返回各 interval 的最大天数提示
func IntervalHelp() string {
	return `Pro 套餐各 interval 最大历史查询范围:
  1m   → 12 天     3m  → 40 天     5m  → 60 天
  15m  → 180 天    30m → 360 天
  1h   → 720 天    2h  → 720 天    4h  → 720 天
  6h   → 720 天    8h  → 720 天    12h → 720 天
  1d   → 720 天    1w  → 720 天`
}
