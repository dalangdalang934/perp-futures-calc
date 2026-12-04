"""Zero-dependency exact Decimal perpetual futures math (PnL, ROE, break-even & liquidation)."""

from __future__ import annotations

from dataclasses import asdict, dataclass
from decimal import Decimal, getcontext
from typing import Iterable, Optional, Sequence, Union

getcontext().prec = 36

NumberLike = Union[int, float, str, Decimal]


def _dec(val: NumberLike) -> Decimal:
    if isinstance(val, Decimal):
        return val
    return Decimal(str(val))


@dataclass(frozen=True)
class MarginBracket:
    floor: Decimal
    cap: Optional[Decimal]
    maint_margin_rate: Decimal
    maint_amount: Decimal = Decimal("0")


@dataclass(frozen=True)
class PerpPositionResult:
    side: str
    entry_price: Decimal
    exit_price: Decimal
    leverage: Decimal
    margin: Decimal
    notional: Decimal
    quantity: Decimal
    maint_margin_rate: Decimal
    maint_amount: Decimal
    fee_rate: Decimal
    liquidation_price: Decimal
    liquidation_distance_pct: Optional[Decimal]
    break_even_price: Decimal
    liquidated: bool
    liquidated_at_open: bool
    gross_pnl: Decimal
    roe_pct: Decimal
    fees: Decimal
    net_pnl: Decimal
    net_roe_pct: Decimal

    def to_dict(self) -> dict[str, object]:
        out: dict[str, object] = {}
        for k, v in asdict(self).items():
            out[k] = float(v) if isinstance(v, Decimal) else v
        return out


def resolve_bracket(
    notional: Decimal, tiers: Optional[Sequence[MarginBracket]] = None
) -> Optional[MarginBracket]:
    if not tiers:
        return None
    for tier in tiers:
        if notional >= tier.floor and (tier.cap is None or notional <= tier.cap):
            return tier
    return tiers[-1]


def calculate_perp_position(
    *,
    side: str = "long",
    entry_price: NumberLike,
    exit_price: NumberLike,
    leverage: NumberLike,
    margin: NumberLike,
    fee_rate: NumberLike = "0.0005",
    maint_margin_rate: NumberLike = "0.004",
    tiers: Optional[Iterable[Union[MarginBracket, dict[str, NumberLike]]]] = None,
) -> PerpPositionResult:
    """Calculate exact USDⓈ-M isolated perpetual futures metrics using Decimal arithmetic."""
    norm_side = side.strip().lower()
    if norm_side not in ("long", "short"):
        raise ValueError("side must be 'long' or 'short'")
    dir_sign = Decimal("1") if norm_side == "long" else Decimal("-1")

    p0 = _dec(entry_price)
    p1 = _dec(exit_price)
    lev = _dec(leverage)
    m0 = _dec(margin)
    fee = _dec(fee_rate)
    mmr = _dec(maint_margin_rate)

    if p0 <= 0:
        raise ValueError("entry_price must be > 0")
    if not (Decimal("1") <= lev <= Decimal("200")):
        raise ValueError("leverage must be between 1 and 200")
    if m0 <= 0:
        raise ValueError("margin must be > 0")
    if p1 < 0:
        raise ValueError("exit_price must be >= 0")
    if not (Decimal("0") <= fee < Decimal("1")):
        raise ValueError("fee_rate must be in [0, 1)")
    if not (Decimal("0") <= mmr < Decimal("1")):
        raise ValueError("maint_margin_rate must be in [0, 1)")

    parsed_tiers: list[MarginBracket] = []
    if tiers:
        for t in tiers:
            if isinstance(t, MarginBracket):
                parsed_tiers.append(t)
            else:
                parsed_tiers.append(
                    MarginBracket(
                        floor=_dec(t.get("floor", 0)),
                        cap=_dec(t["cap"]) if t.get("cap") is not None else None,
                        maint_margin_rate=_dec(t["maint_margin_rate"]),
                        maint_amount=_dec(t.get("maint_amount", 0)),
                    )
                )

    notional = m0 * lev
    qty = notional / p0
    bracket = resolve_bracket(notional, parsed_tiers)
    eff_mmr = bracket.maint_margin_rate if bracket else mmr
    cum_maint = bracket.maint_amount if bracket else Decimal("0")

    one = Decimal("1")
    if dir_sign > 0:
        raw_liq = (qty * p0 - m0 - cum_maint) / (qty * (one - eff_mmr))
    else:
        raw_liq = (qty * p0 + m0 + cum_maint) / (qty * (one + eff_mmr))

    liq_price = raw_liq if raw_liq > 0 else Decimal("0")
    liq_at_open = liq_price > 0 and (
        liq_price >= p0 if dir_sign > 0 else liq_price <= p0
    )
    liquidated = liq_price > 0 and (
        liq_at_open or (p1 <= liq_price if dir_sign > 0 else p1 >= liq_price)
    )

    gross_pnl = -m0 if liquidated else (p1 - p0) * qty * dir_sign
    fees = p0 * qty * fee if liquidated else (p0 + p1) * qty * fee
    net_pnl = gross_pnl - fees
    roe_pct = (gross_pnl / m0) * Decimal("100")
    net_roe_pct = (net_pnl / m0) * Decimal("100")

    if dir_sign > 0:
        breakeven = p0 * (one + fee) / (one - fee)
    else:
        breakeven = p0 * (one - fee) / (one + fee)

    liq_dist_pct = (
        (abs(liq_price - p0) / p0) * Decimal("100") if liq_price > 0 else None
    )

    return PerpPositionResult(
        side=norm_side,
        entry_price=p0,
        exit_price=p1,
        leverage=lev,
        margin=m0,
        notional=notional,
        quantity=qty,
        maint_margin_rate=eff_mmr,
        maint_amount=cum_maint,
        fee_rate=fee,
        liquidation_price=liq_price,
        liquidation_distance_pct=liq_dist_pct,
        break_even_price=breakeven,
        liquidated=liquidated,
        liquidated_at_open=liq_at_open,
        gross_pnl=gross_pnl,
        roe_pct=roe_pct,
        fees=fees,
        net_pnl=net_pnl,
        net_roe_pct=net_roe_pct,
    )


__all__ = [
    "MarginBracket",
    "PerpPositionResult",
    "calculate_perp_position",
    "resolve_bracket",
]
