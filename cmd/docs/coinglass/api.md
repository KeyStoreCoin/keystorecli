# Coinglass API 全端点映射（194 个）

> CLI 参数名与 Coinglass 官方 API 参数名完全一致，直接对照官方文档 https://docs.coinglass.com/

## Futures 合约 (73 端点)

### trading-market (9)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `supported-coins` | `/api/futures/supported-coins` | 无 |
| `supported-exchanges` | `/api/futures/supported-exchanges` | 无 |
| `supported-exchange-pairs` | `/api/futures/supported-exchange-pairs` | 无（`--exchange` 可选） |
| `coins-markets` | `/api/futures/coins-markets` | 无（`--exchange_list/--per_page/--page` 可选） |
| `pairs-markets` | `/api/futures/pairs-markets` | `--symbol` (BTC) |
| `coins-price-change` | `/api/futures/coins-price-change` | 无 |
| `price-history` | `/api/futures/price/history` | `--exchange --symbol --interval` |
| `exchange-rank` | `/api/futures/exchange-rank` | 无 |
| `delisted-exchange-pairs` | `/api/futures/delisted-exchange-pairs` | 无 |

### open-interest (6)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `open-interest-history` | `/api/futures/open-interest/history` | `--exchange --symbol --interval` |
| `open-interest-aggregated-history` | `/api/futures/open-interest/aggregated-history` | `--symbol --interval` |
| `open-interest-aggregated-stablecoin-history` | `/api/futures/open-interest/aggregated-stablecoin-history` | `--symbol --interval` |
| `open-interest-aggregated-coin-margin-history` | `/api/futures/open-interest/aggregated-coin-margin-history` | `--symbol --interval` |
| `open-interest-exchange-list` | `/api/futures/open-interest/exchange-list` | `--symbol` 可选 |
| `open-interest-exchange-history-chart` | `/api/futures/open-interest/exchange-history-chart` | `--symbol --range` |

### funding-rate (6)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `funding-rate-exchange-list` | `/api/futures/funding-rate/exchange-list` | 无 |
| `funding-rate-history` | `/api/futures/funding-rate/history` | `--exchange --symbol --interval` |
| `funding-rate-oi-weight-history` | `/api/futures/funding-rate/oi-weight-history` | `--symbol --interval` |
| `funding-rate-vol-weight-history` | `/api/futures/funding-rate/vol-weight-history` | `--symbol --interval` |
| `funding-rate-accumulated-exchange-list` | `/api/futures/funding-rate/accumulated-exchange-list` | `--range` |
| `funding-rate-arbitrage` | `/api/futures/funding-rate/arbitrage` | `--usd` |

### long-short-ratio (6)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `global-long-short-account-ratio-history` | `/api/futures/global-long-short-account-ratio/history` | `--exchange --symbol --interval` |
| `top-long-short-account-ratio-history` | `/api/futures/top-long-short-account-ratio/history` | `--exchange --symbol --interval` |
| `top-long-short-position-ratio-history` | `/api/futures/top-long-short-position-ratio/history` | `--exchange --symbol --interval` |
| `taker-buy-sell-volume-exchange-list` | `/api/futures/taker-buy-sell-volume/exchange-list` | `--symbol --range` |
| `net-position-history` | `/api/futures/net-position/history` | `--exchange --symbol --interval` |
| `v2-net-position-history` | `/api/futures/v2/net-position/history` | `--exchange --symbol --interval` |

### liquidation (14)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `liquidation-history` | `/api/futures/liquidation/history` | `--exchange --symbol --interval` |
| `liquidation-aggregated-history` | `/api/futures/liquidation/aggregated-history` | `--symbol --interval` |
| `liquidation-coin-list` | `/api/futures/liquidation/coin-list` | `--exchange` |
| `liquidation-exchange-list` | `/api/futures/liquidation/exchange-list` | `--range` |
| `liquidation-order` | `/api/futures/liquidation/order` | `--exchange --symbol --min_liquidation_amount` |
| `liquidation-heatmap-model1/2/3` | `/api/futures/liquidation/heatmap/model1-3` | `--exchange --symbol --range` |
| `liquidation-aggregated-heatmap-model1/2/3` | `/api/futures/liquidation/aggregated-heatmap/model1-3` | `--symbol --range` |
| `liquidation-map` | `/api/futures/liquidation/map` | `--exchange --symbol --range` |
| `liquidation-aggregated-map` | `/api/futures/liquidation/aggregated-map` | `--symbol --range` |
| `liquidation-max-pain` | `/api/futures/liquidation/max-pain` | `--range` 可选 |

### orderbook (5)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `orderbook-ask-bids-history` | `/api/futures/orderbook/ask-bids-history` | `--exchange --symbol --interval` |
| `orderbook-aggregated-ask-bids-history` | `/api/futures/orderbook/aggregated-ask-bids-history` | `--symbol --interval` |
| `orderbook-history` | `/api/futures/orderbook/history` | `--exchange --symbol` |
| `orderbook-large-limit-order` | `/api/futures/orderbook/large-limit-order` | `--exchange --symbol` |
| `orderbook-large-limit-order-history` | `/api/futures/orderbook/large-limit-order-history` | `--exchange --symbol --start_time --end_time` |

### taker-buy-sell (7)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `aggregated-taker-buy-sell-volume-history` | `/api/futures/aggregated-taker-buy-sell-volume/history` | `--symbol --interval --exchange_list` |
| `v2-taker-buy-sell-volume-history` | `/api/futures/v2/taker-buy-sell-volume/history` | `--exchange --symbol --interval` |
| `volume-footprint-history` | `/api/futures/volume/footprint-history` | `--exchange --symbol --interval` |
| `cvd-history` | `/api/futures/cvd/history` | `--exchange --symbol --interval` |
| `aggregated-cvd-history` | `/api/futures/aggregated-cvd/history` | `--symbol --interval` |
| `netflow-list` | `/api/futures/netflow-list` | 无 |
| `coin-netflow` | `/api/furures/coin/netflow` | `--symbol` |

### hyperliquid (7)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `whale-alert` | `/api/hyperliquid/whale-alert` | 无 |
| `whale-position` | `/api/hyperliquid/whale-position` | 无 |
| `position` | `/api/hyperliquid/position` | `--symbol` |
| `user-position` | `/api/hyperliquid/user-position` | `--userAddress --user_address` |
| `wallet-position-distribution` | `/api/hyperliquid/wallet/position-distribution` | 无 |
| `wallet-pnl-distribution` | `/api/hyperliquid/wallet/pnl-distribution` | 无 |
| `global-long-short-account-ratio-history` | `/api/hyperliquid/global-long-short-account-ratio/history` | `--symbol --interval` |

## Spot 现货 (17 端点)

### trading-market (5)
`supported-coins` `supported-exchange-pairs` `coins-markets` `pairs-markets --symbol` `price-history --exchange --symbol --interval`

### orderbook (5)
`orderbook-ask-bids-history` `orderbook-aggregated-ask-bids-history` `orderbook-history` `orderbook-large-limit-order` `orderbook-large-limit-order-history`

### taker-buy-sell (7)
`taker-buy-sell-volume-history` `aggregated-taker-buy-sell-volume-history` `volume-footprint-history` `cvd-history` `aggregated-cvd-history` `netflow-list` `coin-netflow`

## ETF (16 端点)

### bitcoin (9)
`bitcoin-list` `bitcoin-flow-history` `bitcoin-net-assets-history` `bitcoin-history --ticker` `bitcoin-price-history --ticker --range` `bitcoin-detail --ticker` `bitcoin-aum --exchange --symbol --interval` `bitcoin-premium-discount-history`（HK-ETF 路径 `/api/hk-etf/bitcoin/flow-history` 在 bitcoin-flow-history 命令下重名）

### ethereum (3)
`ethereum-list` `ethereum-flow-history` `ethereum-net-assets-history`

### grayscale (2)
`holdings-list` `premium-history --symbol`

### solana (1)
`solana-flow-history`

### xrp (1)
`xrp-flow-history`

## Indicator 指标 (51 端点)

### bitcoin (24)
`ahr999` `puell-multiple` `stock-flow` `pi-cycle-indicator` `golden-ratio-multiplier` `bitcoin-profitable-days` `bitcoin-rainbow-chart` `bitcoin-bubble-index` `bull-market-peak-indicator` `2-year-ma-multiplier` `200-week-moving-average-heatmap` `bitcoin-sth-sopr` `bitcoin-lth-sopr` `bitcoin-sth-realized-price` `bitcoin-lth-realized-price` `bitcoin-rhodl-ratio` `bitcoin-short-term-holder-supply` `bitcoin-long-term-holder-supply` `bitcoin-new-addresses` `bitcoin-active-addresses` `bitcoin-reserve-risk` `bitcoin-net-unrealized-profit-loss` `bitcoin-correlation` `bitcoin-macro-oscillator`（均无必填参数）

### futures (14)
`rsi-list` `avg-true-range-list` `macd-list` `cgdi-index-history` `cdri-index-history`（无参数）
`indicators-td` `indicators-rsi` `indicators-ma` `indicators-ema` `indicators-macd` `indicators-boll` `indicators-avg-true-range` `basis-history` `whale-index-history`（需 `--exchange --symbol --interval`）

### spot (3)
`coinbase-premium-index --interval` `bitfinex-margin-long-short` `borrow-interest-rate-history --exchange --symbol --interval`

### market (10)
`fear-greed-history` `stableCoin-marketCap-history` `altcoin-season` `option-vs-futures-oi-ratio` `bitcoin-dominance` `list`（交易所透明度）`bitcoin-vs-global-m2-growth` `bitcoin-vs-us-m2-growth`（均无参数）
`futures_spot_volume_ratio --symbol --interval`

## On-Chain (8 端点)

### exchange-data (3)
`assets --exchange` `balance-list --symbol` `balance-chart --symbol`

### transactions (2)
`chain-tx-list --symbol` `v2-whale-transfer --symbol`

### token (2)
`unlock-list` `vesting --symbol`

其他：`exchange_assets_transparency/list`

## Options 期权 (4)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `info` | `/api/option/info` | `--symbol` |
| `max-pain` | `/api/option/max-pain` | `--exchange` |
| `exchange-oi-history` | `/api/option/exchange-oi-history` | `--symbol` |
| `exchange-vol-history` | `/api/option/exchange-vol-history` | `--symbol` |

## Other 其他 (2)
| CLI | API 路径 | 必填参数 |
|-----|---------|---------|
| `economic-data` | `/api/calendar/economic-data` | 可选 `--start_time --end_time --language` |
| `list` | `/api/article/list` | 可选 `--language --per_page --page` |

## V3 兼容层 (38 端点)
`keystore coinglass v3 <子类> <端点>`
- `v3 market`: `perpetual-market` `futures-market` `funding` `open-interest` `long-short` `statistics`（V3 独有）`ticker`（V3 独有）`fundingratearbitrage` 等
- `v3 indicator`: `open-interest-ohlc` `funding-ohlc` `liquidation-symbol` `long-short-accounts` 等
- `v3 liquidation`: `liqmap` `liqheatmap` `liquidation-top`（V3 独有）`liquidation-order` 等
- `v3 index`: `ahr999` `log-log-regression`（V3 独有）`grayscale-market-history`
- `v3 options`: `option` `option-history`
- `v3 etf`: `etf-list`

> 注：V3 端点需服务端代理支持，部分 V3-only 端点可能返回 404
