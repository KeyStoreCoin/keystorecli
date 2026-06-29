# KeyStore CLI

KeyStore 平台命令行工具，通过统一接口访问加密货币数据服务。支持 Coinglass 等数据模块的 194 个 API 端点，适用于终端用户和 AI 大模型调用。

## 安装

### 直接下载（推荐）

```bash
# macOS (Apple Silicon)
curl -L https://pub-19ccd795c4884febbe37862f0ed63808.r2.dev/bin/keystore-darwin-arm64 -o keystore && chmod +x keystore

# macOS (Intel)
curl -L https://pub-19ccd795c4884febbe37862f0ed63808.r2.dev/bin/keystore-darwin-amd64 -o keystore && chmod +x keystore

# Linux (x86_64)
curl -L https://pub-19ccd795c4884febbe37862f0ed63808.r2.dev/bin/keystore-linux-amd64 -o keystore && chmod +x keystore

# Windows (PowerShell)
Invoke-WebRequest -Uri https://pub-19ccd795c4884febbe37862f0ed63808.r2.dev/bin/keystore-windows-amd64.exe -OutFile keystore.exe
```

### 从源码编译

```bash
git clone git@github.com:YOUR_ORG/keystore-cli.git
cd keystore-cli
./build.sh all    # 输出到 dist/
```

## 快速开始

```bash
# 首次运行会要求输入 API Key
./keystore health

# 或提前配置
./keystore config apikey ks_live_xxxxx

# 查看额度
./keystore quota

# 查询 BTC 合约数据
./keystore coinglass futures trading-market pairs-markets --symbol BTC --json
```

## 功能概览

### 平台命令
| 命令 | 说明 |
|------|------|
| `keystore health` | 系统健康检查 |
| `keystore quota` | 订阅额度 + API 使用量 |
| `keystore module list` | 查看所有数据模块 |
| `keystore config` | 查看/管理配置 |
| `keystore login` | 交互式登录 |
| `keystore version` | 当前版本 |
| `keystore upgrade` | 检查并升级到最新版本 |
| `keystore update` | 更新端点定义（无需重装） |

### 数据模块 — Coinglass（194 端点）

```bash
# V4 接口（推荐）
keystore coinglass futures ...        # 合约数据
keystore coinglass spot ...           # 现货数据
keystore coinglass etf ...            # ETF 数据
keystore coinglass indicator ...      # 技术指标
keystore coinglass on-chain ...       # 链上数据
keystore coinglass options ...        # 期权数据
keystore coinglass other ...          # 新闻/经济日历

# V3 接口（旧版兼容）
keystore coinglass v3 ...
```

### 常用查询示例

```bash
# BTC 各交易所合约行情
keystore coinglass futures trading-market pairs-markets --symbol BTC --json

# 资金费率
keystore coinglass futures funding-rate funding-rate-exchange-list --json

# 资金费率套利
keystore coinglass futures funding-rate funding-rate-arbitrage --usd 10000 --json

# BTC 持仓量
keystore coinglass futures open-interest open-interest-exchange-list --symbol BTC --json

# 清算数据
keystore coinglass futures liquidation liquidation-exchange-list --range 24h --json

# 恐惧贪婪指数
keystore coinglass indicator market fear-greed-history --json

# BTC ETF 资金流
keystore coinglass etf bitcoin bitcoin-flow-history --json
```

## 输出格式

```bash
keystore ... --json              # JSON（AI/脚本推荐）
keystore ... --table             # 带边框表格
keystore ... --cols              # 列出返回字段
keystore ... --col "a,b,c"      # 选择列生成表格
keystore ... --debug             # 调试信息（请求URL/耗时/状态码）
```

## Symbol 自动修正

CLI 会根据交易所自动补全 symbol 格式，用户只需输入币名：

```bash
# 输入 BTC，自动补为 BTCUSDT（Binance）/ BTC-USDT-SWAP（OKX）
keystore coinglass futures trading-market price-history --exchange Binance --symbol BTC --interval 1h --json
keystore coinglass futures trading-market price-history --exchange OKX --symbol BTC --interval 1h --json
```

## 历史数据时间校验

Pro 套餐各 interval 最大历史范围：

| interval | 最大天数 |
|----------|---------|
| 1m | 12 天 |
| 5m | 60 天 |
| 15m | 180 天 |
| 30m | 360 天 |
| 1h ~ 1w | 720 天 |

CLI 会在请求前自动校验，超出范围直接报错提示。

## 内置文档

```bash
keystore docs                   # CLI 通用文档
keystore docs quick             # 快速上手
keystore coinglass docs         # Coinglass 模块文档
keystore coinglass docs api     # 194 端点完整映射
keystore coinglass docs examples # 实战示例
```

## 配置

`config.json` 保存在二进制同目录：

```bash
keystore config                 # 查看配置
keystore config apikey <key>    # 设置 API Key
keystore config path            # 配置文件路径
keystore config clear           # 清除配置
```

自定义配置路径：`export KEYSTORE_CONFIG=/path/to/config.json`

## 自动升级

```bash
keystore upgrade check          # 检查新版本
keystore upgrade                # 一键升级（自动识别系统 + SHA256 校验）
```

CLI 运行时会每 24 小时自动检测版本，发现新版本会提示。

## AI 模型集成

详见 [AI_GUIDE.md](AI_GUIDE.md)，核心规则：

1. 所有命令加 `--json`
2. 参数名与上游 API 完全一致
3. 用 `keystore <module> docs` 按需查文档

## 开发

```bash
# 编译当前平台
./build.sh current

# 编译全平台 (darwin/linux/windows × amd64/arm64)
./build.sh all
```

编译产物在 `dist/` 目录下。

## 项目结构

```
keystore_cli/
├── main.go                         # 入口
├── cmd/                            # 命令定义
│   ├── root.go                     # 根命令 + 全局参数
│   ├── coinglass.go                # Coinglass 动态命令（194 端点）
│   ├── auth.go / account.go        # 认证 / 用户信息
│   ├── subscription.go / apikey.go # 订阅 / API Key
│   ├── wallet.go / order.go        # 钱包 / 订单
│   ├── quota.go / usage.go         # 额度 / 使用统计
│   ├── module.go / system.go       # 模块市场 / 系统命令
│   ├── upgrade.go / update.go      # 升级 / spec 更新
│   ├── version_check.go            # 后台版本检测
│   ├── docs.go                     # 内置文档命令
│   ├── docs/                       # 文档内容（go:embed）
│   │   ├── quick.md / platform.md
│   │   └── coinglass/              # api / params / examples
│   ├── coinglass_spec.json         # V4 端点定义（156 个）
│   └── coinglass_v3_spec.json      # V3 端点定义（38 个）
├── internal/
│   ├── client/client.go            # HTTP 客户端（含 debug）
│   ├── config/config.go            # 配置管理
│   ├── output/output.go            # 输出格式化（表格/JSON）
│   ├── version/version.go          # 版本号（编译时注入）
│   └── validate/interval.go        # 时间/symbol 校验
├── build.sh                        # 多平台编译脚本
├── VERSION                         # 版本号文件
├── AI_GUIDE.md                     # AI 模型使用指南
└── README.md
```

## License

MIT
