"""CLI entry point for perp-futures-calc."""

from __future__ import annotations

import argparse
import json
from decimal import Decimal

from . import calculate_perp_position


def main() -> int:
    parser = argparse.ArgumentParser(
        prog="perp-calc",
        description="Calculate USDⓈ-M perpetual futures PnL, ROE%, break-even, and isolated liquidation price.",
    )
    parser.add_argument("--side", choices=["long", "short"], default="long")
    parser.add_argument("--entry", required=True, help="Entry price (e.g. 100000)")
    parser.add_argument("--exit", required=True, help="Target exit price (e.g. 105000)")
    parser.add_argument("--leverage", default="10", help="Leverage multiplier (1..200)")
    parser.add_argument("--margin", default="1000", help="Isolated margin in quote currency")
    parser.add_argument("--fee", default="0.05", help="Per-side fee percentage (default: 0.05 for 0.05%%)")
    parser.add_argument("--mmr", default="0.4", help="Maintenance margin percentage (default: 0.4 for 0.40%%)")
    args = parser.parse_args()

    res = calculate_perp_position(
        side=args.side,
        entry_price=args.entry,
        exit_price=args.exit,
        leverage=args.leverage,
        margin=args.margin,
        fee_rate=Decimal(args.fee) / Decimal("100"),
        maint_margin_rate=Decimal(args.mmr) / Decimal("100"),
    )
    print(json.dumps(res.to_dict(), indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
