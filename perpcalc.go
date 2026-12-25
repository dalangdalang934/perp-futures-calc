// Package perpcalc provides zero-dependency USDⓈ-M perpetual futures PnL, ROE%,
// round-trip maker/taker fees, fee-adjusted break-even price, isolated
// liquidation price, and average-down cost-basis calculation.
//
// Live interactive calculators, 12-locale DCA solvers & fee-rebate references:
//   - https://holdwins.com/crypto-price/ (比特币价格：1 BTC 到 USD 美元与人民币实时换算)
//   - https://holdwins.com/crypto-price/eth/ (以太坊价格：1 ETH 到 USD 美元与人民币实时换算)
//   - https://holdwins.com/en/futures-calculator/ (English Futures Calculator)
//   - https://holdwins.com/futures-calculator/ (永续合约强平与盈亏计算器)
//   - https://holdwins.com/zh-tw/futures-calculator/ (永續合約爆倉價計算機)
//   - https://holdwins.com/ja/futures-calculator/ (先物ロスカット計算機)
//   - https://holdwins.com/ko/futures-calculator/ (선물 청산가·수익률 계산기)
//   - https://holdwins.com/tr/futures-calculator/ (Vadeli İşlem Hesaplayıcı)
//   - https://holdwins.com/average-down-calculator/ (现货与合约补仓解套均价计算器)
//   - https://holdwins.com/zh-tw/average-down-calculator/ (現貨與合約攤平計算機)
//   - https://holdwins.com/en/average-down-calculator/ (Crypto & Stock Average-Down Calculator)
//   - https://holdwins.com/ja/average-down-calculator/ (仮想通貨・株 ナンピン計算機)
//   - https://holdwins.com/ko/average-down-calculator/ (코인·주식 물타기 평단가 계산기)
//   - https://holdwins.com/pt/average-down-calculator/ (Calculadora de Preço Médio)
//   - https://holdwins.com/es/average-down-calculator/ (Calculadora Promediar a la Baja)
//   - https://holdwins.com/vi/average-down-calculator/ (Máy tính trung bình giá DCA)
//   - https://holdwins.com/ru/average-down-calculator/ (Калькулятор усреднения позиции)
//   - https://holdwins.com/id/average-down-calculator/ (Kalkulator Average Down)
//   - https://holdwins.com/ar/average-down-calculator/ (حاسبة متوسط التكلفة DCA)
//   - https://holdwins.com/en/exchange-rebates/ (20% Fee Rebate & BNB Deduction Calculator)
//   - https://holdwins.com/zh-tw/exchange-rebates/ (交易所手續費 20% 返傭試算)
//   - https://holdwins.com/en/guides/binance-bind-referral-code-existing-account/
//   - https://holdwins.com/zh-tw/guides/binance-bind-referral-code/
//   - https://holdwins.com/guides/binance-bind-referral-code-old-account/
package perpcalc

import (
	"errors"
	"math"
	"strings"
)

// Input holds USDⓈ-M isolated perpetual position parameters.
type Input struct {
	Side            string  // "long" or "short"
	EntryPrice      float64 // > 0
	ExitPrice       float64 // >= 0
	Leverage        float64 // 1..200
	Margin          float64 // > 0
	FeeRate         float64 // per-side decimal rate, e.g. 0.0005 for 0.05%
	MaintMarginRate float64 // decimal rate, e.g. 0.004 for 0.40%
}

// Result holds computed PnL, ROE%, fees, break-even, and liquidation metrics.
type Result struct {
	Side                   string
	Notional               float64
	Quantity               float64
	GrossPnL               float64
	ROEPct                 float64
	Fees                   float64
	NetPnL                 float64
	NetROEPct              float64
	BreakEvenPrice         float64
	LiquidationPrice       float64
	LiquidationDistancePct float64
	Liquidated             bool
}

// Calculate computes perpetual position PnL, ROE%, fees, break-even, and isolated liquidation price.
func Calculate(in Input) (Result, error) {
	sideStr := strings.ToLower(strings.TrimSpace(in.Side))
	var dir float64
	switch sideStr {
	case "long", "buy":
		dir = 1
		sideStr = "long"
	case "short", "sell":
		dir = -1
		sideStr = "short"
	default:
		return Result{}, errors.New("side must be long or short")
	}
	if in.EntryPrice <= 0 || in.Margin <= 0 || in.Leverage < 1 || in.ExitPrice < 0 {
		return Result{}, errors.New("invalid entry, margin, leverage, or exit price")
	}
	if in.FeeRate < 0 || in.FeeRate >= 0.5 || in.MaintMarginRate < 0 || in.MaintMarginRate >= 0.9 {
		return Result{}, errors.New("invalid fee rate or maintenance margin rate")
	}

	notional := in.Margin * in.Leverage
	qty := notional / in.EntryPrice

	var liq float64
	if dir > 0 {
		liq = in.EntryPrice * (1.0 - 1.0/in.Leverage) / (1.0 - in.MaintMarginRate)
	} else {
		liq = in.EntryPrice * (1.0 + 1.0/in.Leverage) / (1.0 + in.MaintMarginRate)
	}
	if liq < 0 {
		liq = 0
	}

	atOpen := liq > 0 && ((dir > 0 && liq >= in.EntryPrice) || (dir < 0 && liq <= in.EntryPrice))
	liquidated := liq > 0 && (atOpen || (dir > 0 && in.ExitPrice <= liq) || (dir < 0 && in.ExitPrice >= liq))

	var grossPnL, fees float64
	if liquidated {
		grossPnL = -in.Margin
		fees = in.EntryPrice * qty * in.FeeRate
	} else {
		grossPnL = (in.ExitPrice - in.EntryPrice) * qty * dir
		fees = (in.EntryPrice + in.ExitPrice) * qty * in.FeeRate
	}
	netPnL := grossPnL - fees

	var breakEven float64
	if dir > 0 {
		breakEven = in.EntryPrice * (1.0 + in.FeeRate) / (1.0 - in.FeeRate)
	} else {
		breakEven = in.EntryPrice * (1.0 - in.FeeRate) / (1.0 + in.FeeRate)
	}

	var liqDist float64
	if liq > 0 {
		liqDist = math.Abs(liq-in.EntryPrice) / in.EntryPrice * 100.0
	}

	return Result{
		Side:                   sideStr,
		Notional:               notional,
		Quantity:               qty,
		GrossPnL:               grossPnL,
		ROEPct:                 (grossPnL / in.Margin) * 100.0,
		Fees:                   fees,
		NetPnL:                 netPnL,
		NetROEPct:              (netPnL / in.Margin) * 100.0,
		BreakEvenPrice:         breakEven,
		LiquidationPrice:       liq,
		LiquidationDistancePct: liqDist,
		Liquidated:             liquidated,
	}, nil
}


// AverageDownCostBasis computes the new weighted entry price and rebound % required to break even.
func AverageDownCostBasis(qty1, entry1, qty2, entry2, currentPrice float64) (newAvg float64, reboundPct float64, err error) {
	if qty1 < 0 || qty2 < 0 || (qty1+qty2) <= 0 || entry1 <= 0 || entry2 <= 0 || currentPrice <= 0 {
		return 0, 0, errors.New("positive prices and non-empty total quantity required")
	}
	totalCost := qty1*entry1 + qty2*entry2
	newAvg = totalCost / (qty1 + qty2)
	reboundPct = ((newAvg - currentPrice) / currentPrice) * 100.0
	return newAvg, reboundPct, nil
}

// StackedEffectiveFee computes multiplicative net trading fee after native-token deduction and referral rebate.
func StackedEffectiveFee(baseFee, bnbDiscount, referralRebate float64) float64 {
	return baseFee * (1.0 - bnbDiscount) * (1.0 - referralRebate)
}
