# 参数速查表

## 全局参数（所有命令通用）
| 参数 | 说明 |
|------|------|
| `--json` | 输出 JSON（AI 必加） |
| `--table` | 带边框表格 |
| `--cols` | 列出返回字段（Coinglass） |
| `--col "a,b,c"` | 指定表格列（Coinglass） |
| `--base-url <url>` | 覆盖 API 地址 |
| `--help` | 查看命令帮助 |

## Coinglass 通用参数

### 币种 / 交易对
| 参数 | 用于 | 示例 |
|------|------|------|
| `--symbol` (币名) | `aggregated-*`, `*-coin-*`, 带 coin 字的端点 | `BTC`, `ETH`, `SOL` |
| `--symbol` (交易对) | `*-pair-*`, 需要 exchange 的端点 | `BTCUSDT`, `ETHUSDT` |
| `--exchange` | 单交易所查询 | `Binance`, `OKX`, `Bybit`, `Bitget`, `Deribit` |
| `--exchange_list` | 多交易所过滤 | `"Binance,OKX,Bybit"` |

### 时间参数
| 参数 | 说明 | 有效值 |
|------|------|--------|
| `--interval` | K线间隔（必填历史类） | `1m` `3m` `5m` `15m` `30m` `1h` `4h` `6h` `8h` `12h` `1d` `1w` |
| `--range` | 时间窗口 | `1h` `4h` `12h` `24h` `3d` `7d` `30d` `90d` `180d` `1y` |
| `--start_time` | 起始时间戳 | 毫秒，如 `1641522717000` |
| `--end_time` | 结束时间戳 | 毫秒 |
| `--limit` | 返回条数 | 1-1000（默认 1000） |

### 其他常用
| 参数 | 说明 | 有效值 |
|------|------|--------|
| `--unit` | 数据单位 | `usd` 或 `coin` |
| `--usd` | 套利本金 | 数字，如 `10000` |
| `--ticker` | ETF 代码 | `IBIT`, `GBTC` |
| `--language` | 新闻/日历语言 | `en` 或 `zh` |
| `--per_page` | 每页条数 | 数字 |
| `--page` | 页码 | 数字 |

## 参数选择判断逻辑（AI 看这里）
```
命令路径含 "aggregated" 或 "coin-"
  → --symbol 用大写币名（BTC）
  → 不需要 --exchange

命令路径含 "pair-" 或 需交易所
  → --symbol 用交易对（BTCUSDT）
  → 必须 --exchange Binance

含 OHLC 字样的历史类
  → 必须 --interval

带 range 的端点
  → 必须 --range
```

## 错误码
| Code | 含义 |
|------|------|
| `"0"` | 成功 |
| `"400"` | 参数错误（看 msg） |
| `"429"` | 超速（10/min Pro）|
| `"40001"` | API Key 无效 |
