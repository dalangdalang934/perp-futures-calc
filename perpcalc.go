// Package perpcalc provides zero-dependency USDⓈ-M perpetual futures PnL, ROE%,
// round-trip maker/taker fees, fee-adjusted break-even price, and isolated
// liquidation price calculation.
//
// Live interactive calculators & formula derivation:
//   - https://holdwins.com/en/futures-calculator/ (English Web Calculator)
//   - https://holdwins.com/futures-calculator/ (在线合约计算器)
//   - https://holdwins.com/guides/binance-futures-pnl-liquidation-calc/
//   - https://holdwins.com/en/guides/binance-fee-guide/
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
