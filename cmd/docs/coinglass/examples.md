# 实战示例集

## 基础查询
```bash
# BTC 所有交易所合约价格和持仓
keystore coinglass futures trading-market pairs-markets --symbol BTC --json

# BTC 各交易所资金费率
keystore coinglass futures funding-rate funding-rate-exchange-list --json

# 24h 清算统计
keystore coinglass futures liquidation liquidation-exchange-list --range 24h --json

# 恐惧贪婪指数
keystore coinglass indicator market fear-greed-history --json

# BTC ETF 资金流
keystore coinglass etf bitcoin bitcoin-flow-history --json
```

## 历史数据（OHLC）
```bash
# Binance BTC 1h K线，最近 100 根
keystore coinglass futures trading-market price-history \
  --exchange Binance --symbol BTCUSDT --interval 1h --limit 100 --json

# 全市场聚合持仓量历史（BTC 1天间隔）
keystore coinglass futures open-interest open-interest-aggregated-history \
  --symbol BTC --interval 1d --limit 30 --json

# BTC 资金费率历史（Binance 1小时）
keystore coinglass futures funding-rate funding-rate-history \
  --exchange Binance --symbol BTCUSDT --interval 1h --json
```

## 套利与大户
```bash
# 资金费率套利机会（1万美元本金）
keystore coinglass futures funding-rate funding-rate-arbitrage \
  --usd 10000 --exchange_list "Binance,OKX,Bybit" --json

# 大户多空账户比
keystore coinglass futures long-short-ratio top-long-short-account-ratio-history \
  --exchange Binance --symbol BTCUSDT --interval 1h --json

# Hyperliquid 鲸鱼持仓
keystore coinglass futures hyperliquid whale-position --json
```

## 清算热力图
```bash
# 币种聚合清算热力图
keystore coinglass futures liquidation liquidation-aggregated-heatmap-model3 \
  --symbol BTC --range 7d --json

# 单交易对清算地图
keystore coinglass futures liquidation liquidation-map \
  --exchange Binance --symbol BTCUSDT --range 1d --json

# 清算订单（大于 1 万美元）
keystore coinglass futures liquidation liquidation-order \
  --exchange Binance --symbol BTC --min_liquidation_amount 10000 --json
```

## 链上 & ETF
```bash
# 交易所持有资产
keystore coinglass on-chain exchange-data assets --exchange Binance --json

# 鲸鱼链上转账
keystore coinglass on-chain transactions v2-whale-transfer --symbol BTC --json

# 代币解锁日历
keystore coinglass on-chain token unlock-list --json

# 某只 Bitcoin ETF 详情
keystore coinglass etf bitcoin bitcoin-detail --ticker IBIT --json
```

## 指标
```bash
# BTC AHR999 指标（抄底指标）
keystore coinglass indicator bitcoin ahr999 --json

# 山寨币季节指数
keystore coinglass indicator market altcoin-season --json

# RSI 14 周期（Binance BTC 1h）
keystore coinglass indicator futures indicators-rsi \
  --exchange Binance --symbol BTCUSDT --interval 1h --json
```

## 表格输出（人类可读）
```bash
# 查看所有列名
keystore coinglass futures funding-rate funding-rate-arbitrage --usd 10000 --cols

# 选择列生成表格
keystore coinglass futures funding-rate funding-rate-arbitrage --usd 10000 \
  --col "symbol,buy.exchange,buy.funding_rate,sell.exchange,apr" --table
```

## 典型分析流程（AI 参考）
```bash
# 1. 检查额度
keystore quota --json

# 2. 查看支持币种
keystore coinglass futures trading-market supported-coins --json

# 3. 市场全景
keystore coinglass futures trading-market pairs-markets --symbol BTC --json

# 4. 情绪指标
keystore coinglass indicator market fear-greed-history --json
keystore coinglass futures funding-rate funding-rate-exchange-list --json

# 5. 持仓变化
keystore coinglass futures open-interest open-interest-exchange-list --symbol BTC --json

# 6. 清算风险
keystore coinglass futures liquidation liquidation-aggregated-map --symbol BTC --range 7d --json
```
