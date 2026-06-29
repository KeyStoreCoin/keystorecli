# KeyStore CLI 快速上手（AI 友好版）

## 3 步开始
```bash
# 1. 配置 API Key
keystore config apikey ks_live_xxxxx

# 2. 检查额度
keystore quota --json

# 3. 调用数据模块
keystore coinglass futures trading-market pairs-markets --symbol BTC --json
```

## 核心规则
1. **AI 调用必须加 `--json`** → 返回 JSON 便于解析
2. **参数名 = 上游 API 参数名** → 直接按模块官方文档传
3. **每个数据模块有自己的文档** → `keystore <module> docs`

## 命令结构
```
# 数据调用
keystore <module> <分类> <子类> <端点> [--参数] --json

# 模块文档
keystore <module> docs [主题]
```

## 可用模块
查看所有在线模块：
```bash
keystore module list --json
```

目前已集成：
- `coinglass` — 加密货币衍生品数据（V4: 156 + V3: 38 = 194 端点）

## 探索任何模块
```bash
keystore <module> --help              # 查看模块下分类
keystore <module> <分类> --help        # 查看子类
keystore <module> <分类> <子类> <端点> --help   # 查看参数
keystore <module> <分类> <子类> <端点> --cols   # 查看返回字段

# 查看模块内置文档（例如 coinglass）
keystore coinglass docs
keystore coinglass docs api           # 端点映射
keystore coinglass docs examples      # 实战示例
```

## 通用输出参数（所有命令）
| 参数 | 说明 |
|------|------|
| `--json` | JSON 输出（AI 必加） |
| `--table` | 带边框表格 |
| `--cols` | 列出返回字段（模块数据命令） |
| `--col "a,b,c"` | 指定表格显示的列 |
