# KeyStore 平台命令

## 认证
```bash
# 设置 API Key（3 种方式）
keystore config apikey ks_live_xxxxx       # 最简单
keystore config set api-key ks_live_xxxxx
keystore config api-key ks_live_xxxxx

# 交互式登录（含验证码）
keystore login --email <email> --password <pwd>

# 注册
keystore register --email <email> --password <pwd> --username <name>
```

## 配置管理
```bash
keystore config                            # 查看所有配置
keystore config path                       # 配置文件路径
keystore config get api-key                # 获取值
keystore config clear                      # 清除
```

**配置文件位置：** 二进制同目录下的 `config.json`
- 自定义：设置环境变量 `KEYSTORE_CONFIG=/path/to/config.json`
- 跨平台：Windows / macOS / Linux 都是二进制同目录

## 用户信息（需认证）
```bash
keystore me --json                         # 基本信息
keystore profile --json                    # 详细档案
keystore login-logs --json                 # 登录历史
keystore quota --json                      # 订阅额度 + API 使用量（重要）
```

## 订阅（需认证）
```bash
keystore sub list --json
keystore sub create --plan-id N --module-id N --duration N --json
keystore sub cancel --id N --json
keystore sub auto-renew --id N --enable=true --json
```

## API Key（需认证）
```bash
keystore key list --json
keystore key create --name "名称" --plan-type professional --json
keystore key delete --id N --json
```

## 钱包与订单（需认证）
```bash
keystore wallet --json
keystore wallet topup --amount 100 --json

keystore order list --json
keystore order checkout --plan-id N --module-id N --json
keystore order pay --id N --json
keystore order verify-promo --code CODE --json
```

## 模块市场（公开）
```bash
keystore module list --json                # 所有模块
keystore module info <slug> --json         # 如 module info coinglass
keystore module plans <slug> --json        # 套餐列表
keystore module api-spec <slug> --json     # API 规范
```

## 系统（公开）
```bash
keystore health --json                     # 健康检查
keystore settings --json                   # 公开配置
```

## 使用统计（需认证）
```bash
keystore usage --json                      # 统计摘要
keystore usage logs --module coinglass --limit 20 --json
```
