# KeyStore CLI - AI 模型使用指南

> 面向 AI 大模型的极简指南。详细文档通过 `keystore docs` 和 `keystore <module> docs` 按需查询。

## 3 条核心规则

1. **所有命令必须加 `--json`** → 返回结构化 JSON 便于 AI 解析
2. **CLI 参数 = 上游 API 参数** → 命名完全一致，对照模块官方文档传值
3. **按需查文档** → 全局文档 `keystore docs`，模块文档 `keystore <module> docs`

## 快速开始

```bash
# 首次运行任何命令会自动要求输入 API Key（交互式）
# 也可提前配置：
keystore config apikey ks_live_xxxxx

# 检查版本
keystore version

# 检查订阅额度
keystore quota --json

# 查看有哪些数据模块
keystore module list --json

# 调用数据
keystore coinglass futures trading-market pairs-markets --symbol BTC --json
```

## 版本管理与升级

```bash
keystore version           # 查看当前版本
keystore upgrade check     # 检查是否有新版本
keystore upgrade           # 一键升级（自动识别 OS/Arch + SHA256 校验 + 替换）
```

## 文档体系（AI 请按需查询）

### 全局文档
```bash
keystore docs               # 主题索引
keystore docs quick         # 快速上手（推荐 AI 首先阅读）
keystore docs platform      # 平台命令（认证/订阅/钱包/配置）
```

### 模块专属文档
```bash
keystore <module> docs               # 模块文档索引
keystore <module> docs api           # 该模块全部端点映射
keystore <module> docs params        # 该模块专用参数
keystore <module> docs examples      # 该模块实战示例
```

**当前已集成模块：**
| 模块 | 说明 | 文档命令 |
|------|------|----------|
| `coinglass` | 加密货币衍生品数据（194 端点） | `keystore coinglass docs` |

## 命令结构

```
keystore <module> <分类> <子类> <端点> [--参数] --json
keystore <module> docs [topic]
keystore version | upgrade | docs | quota | config | module list | health | update
```

## 通用参数

| 参数 | 说明 |
|------|------|
| `--json` | JSON 输出（**AI 必加**） |
| `--table` | 带边框表格 |
| `--cols` | 列出返回字段 |
| `--col "a,b,c"` | 指定表格列 |
| `--debug` | 显示调试信息（请求 URL/Header/耗时/状态码） |
| `--help` | 查看命令参数 |

## Symbol 自动修正（重要）

CLI 会根据交易所自动修正 symbol 格式，**用户只需输入币名即可**：

| 输入 | 自动修正为 | 说明 |
|------|-----------|------|
| `--exchange Binance --symbol BTC` | `symbol=BTCUSDT` | Binance 用 `BTCUSDT` 格式 |
| `--exchange OKX --symbol BTC` | `symbol=BTC-USDT-SWAP` | OKX 用 `BTC-USDT-SWAP` 格式 |
| `--exchange Bybit --symbol ETH` | `symbol=ETHUSDT` | Bybit 用 `ETHUSDT` 格式 |
| `--exchange Bitmex --symbol BTC` | `symbol=XBTUSD` | Bitmex 特殊格式 |
| `--symbol BTC`（无 exchange） | 不变 `BTC` | 聚合接口用币名 |

**交易所名也会自动标准化**：`binance` → `Binance`，`okx` → `OKX`

**已有完整交易对（如 `BTCUSDT`、`BTC-USDT-SWAP`）不会重复修改。**

## 历史数据时间范围校验

查询历史 K 线时，CLI 会自动校验时间范围是否超出 Pro 套餐限制：

| interval | 最大历史 |
|----------|---------|
| `1m` | 12 天 |
| `3m` | 40 天 |
| `5m` | 60 天 |
| `15m` | 180 天 |
| `30m` | 360 天 |
| `1h` ~ `1w` | 720 天 |

校验项：
- `--start_time` 不能超过最大天数
- `--start_time` 不能在未来
- `--end_time` 不能超过当前时间
- `--start_time` 必须早于 `--end_time`
- 时间戳格式：毫秒（如 `1641522717000`）

## 配置管理

```bash
keystore config                            # 查看所有配置
keystore config apikey ks_live_xxxxx       # 设置 API Key
keystore config path                       # 配置文件路径
keystore config clear                      # 清除所有配置
```

**配置文件**: `config.json` 在 keystore 二进制同目录，首次运行自动引导创建。

## 调试排查

遇到问题加 `--debug`：
```bash
keystore coinglass futures trading-market price-history \
  --exchange Binance --symbol BTC --interval 1h --json --debug
```

输出（到 stderr，不影响 JSON）：
```
=== DEBUG ===
  CLI Version:  v0.3.1
  OS/Arch:      darwin/arm64
  Base URL:     https://www.keystore.com.cn/api/v1
  API Key:      ks_liv...6cd4
  Command:      keystore coinglass futures trading-market price-history
=============
[DEBUG] symbol 自动修正: BTC → BTCUSDT (exchange: Binance)
[DEBUG] → GET https://www.keystore.com.cn/api/v1/proxy/coinglass/api/futures/price/history?exchange=Binance&interval=1h&symbol=BTCUSDT
[DEBUG] ← 200 OK (85ms, 1234 bytes)
```

## 探索任何模块的标准流程

```bash
keystore <module> --help                              # 查看分类
keystore <module> <category> --help                   # 查看端点
keystore <module> <cat> <sub> <ep> --help             # 查看参数
keystore <module> <cat> <sub> <ep> [必填参数] --cols    # 查看返回字段
keystore <module> docs api                            # 完整端点映射
```

## 错误处理

| 响应 | 含义 | 处理 |
|------|------|------|
| `{"code":"0", ...}` | 成功 | 正常解析 `data` |
| `{"code":"400", "msg":"..."}` | 参数错误 | 按 `msg` 修正 |
| `{"code":"429", ...}` | 超速（10/min） | 降低频率 |
| `HTTP 401` | 认证失败 | `keystore config` 检查 key |
| `必填参数 --xxx 缺失` | CLI 提前校验 | 补充参数 |
| `时间范围校验失败` | 超出历史限制 | 按提示调整 start_time/interval |

## 端点定义热更新

```bash
keystore update check       # 检查 spec 更新
keystore update             # 下载最新 spec（无需重装 CLI）
```

## 典型分析流程

```bash
keystore quota --json                                                  # 检查额度
keystore coinglass docs api                                            # 查端点
keystore coinglass futures trading-market pairs-markets --symbol BTC --json
keystore coinglass futures funding-rate funding-rate-exchange-list --json
keystore coinglass indicator market fear-greed-history --json
```

---

**文档原则**：AI 不需要背下所有端点。遇到不会的：
1. `keystore <module> docs` → 看模块文档
2. `keystore <module> ... --help` / `--cols` → 实时探索
3. `--debug` → 排查问题
