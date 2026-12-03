/**
 * Zero-dependency USDⓈ-M perpetual futures math:
 * PnL, ROE%, round-trip maker/taker fees, break-even price,
 * and isolated liquidation price (flat MMR or tiered maintenance brackets).
 *
 * Reference interactive tool: https://holdwins.com/en/futures-calculator/
 */

/**
 * Find the matching maintenance margin bracket for a given notional value.
 * Each tier is `{ floor, cap, maintMarginRate, maintAmount }`.
 */
export function resolveBracket(notional, tiers = []) {
  if (!Array.isArray(tiers) || tiers.length === 0) return null;
  for (const tier of tiers) {
    const cap = tier.cap ?? Infinity;
    if (notional >= (tier.floor ?? 0) && notional <= cap) {
      return tier;
    }
  }
  return tiers[tiers.length - 1];
}

/**
 * Calculate isolated USDⓈ-M perpetual position metrics.
 *
 * @param {Object} params
 * @param {'long'|'short'|1|-1} params.side - Position direction
 * @param {number} params.entryPrice - Average entry price (> 0)
 * @param {number} params.exitPrice - Target exit / close price (>= 0)
 * @param {number} params.leverage - Leverage multiplier (1..200)
 * @param {number} params.margin - Isolated initial margin in quote currency (> 0)
 * @param {number} [params.feeRate=0.0005] - Per-side fee rate as decimal (e.g. 0.0005 = 0.05%)
 * @param {number} [params.maintMarginRate=0.004] - Maintenance margin rate as decimal (e.g. 0.004 = 0.4%)
 * @param {Array<{floor:number, cap?:number, maintMarginRate:number, maintAmount?:number}>} [params.tiers] - Optional tiered brackets
 */
export function calculatePerpPosition({
  side = 'long',
  entryPrice,
  exitPrice,
  leverage,
  margin,
  feeRate = 0.0005,
  maintMarginRate = 0.004,
  tiers = [],
}) {
  const dir = side === 'short' || side === -1 ? -1 : 1;
  if (!(entryPrice > 0)) throw new RangeError('entryPrice must be > 0');
  if (!(leverage >= 1 && leverage <= 200)) throw new RangeError('leverage must be between 1 and 200');
  if (!(margin > 0)) throw new RangeError('margin must be > 0');
  if (!(exitPrice >= 0)) throw new RangeError('exitPrice must be >= 0');
  if (!(feeRate >= 0 && feeRate < 1)) throw new RangeError('feeRate must be in [0, 1)');
  if (!(maintMarginRate >= 0 && maintMarginRate < 1)) throw new RangeError('maintMarginRate must be in [0, 1)');

  const notional = margin * leverage;
  const quantity = notional / entryPrice;
  const bracket = resolveBracket(notional, tiers);
  const mmr = bracket ? bracket.maintMarginRate : maintMarginRate;
  const cumMaint = bracket ? (bracket.maintAmount ?? 0) : 0;

  // Isolated liquidation condition:
  // Long:  margin + cumMaint + quantity * (P_liq - entryPrice) = quantity * P_liq * mmr
  // Short: margin + cumMaint + quantity * (entryPrice - P_liq) = quantity * P_liq * mmr
  let rawLiq;
  if (dir === 1) {
    rawLiq = (quantity * entryPrice - margin - cumMaint) / (quantity * (1 - mmr));
  } else {
    rawLiq = (quantity * entryPrice + margin + cumMaint) / (quantity * (1 + mmr));
  }
  const liquidationPrice = rawLiq > 0 ? rawLiq : 0;
  const liquidatedAtOpen = liquidationPrice > 0 && (dir === 1 ? liquidationPrice >= entryPrice : liquidationPrice <= entryPrice);
  const liquidated = liquidationPrice > 0 && (liquidatedAtOpen || (dir === 1 ? exitPrice <= liquidationPrice : exitPrice >= liquidationPrice));

  const grossPnl = liquidated ? -margin : (exitPrice - entryPrice) * quantity * dir;
  const fees = liquidated ? entryPrice * quantity * feeRate : (entryPrice + exitPrice) * quantity * feeRate;
  const netPnl = grossPnl - fees;
  const roePct = (grossPnl / margin) * 100;
  const netRoePct = (netPnl / margin) * 100;
  const breakEvenPrice = dir === 1
    ? entryPrice * (1 + feeRate) / (1 - feeRate)
    : entryPrice * (1 - feeRate) / (1 + feeRate);
  const liquidationDistancePct = liquidationPrice > 0
    ? (Math.abs(liquidationPrice - entryPrice) / entryPrice) * 100
    : null;

  return {
    side: dir === 1 ? 'long' : 'short',
    entryPrice,
    exitPrice,
    leverage,
    margin,
    notional,
    quantity,
    maintMarginRate: mmr,
    maintAmount: cumMaint,
    feeRate,
    liquidationPrice,
    liquidationDistancePct,
    breakEvenPrice,
    liquidated,
    liquidatedAtOpen,
    grossPnl,
    roePct,
    fees,
    netPnl,
    netRoePct,
  };
}
