#!/usr/bin/env node
import { calculatePerpPosition } from '../src/index.mjs';

const args = process.argv.slice(2);
const opts = {};
for (let i = 0; i < args.length; i++) {
  const k = args[i];
  if (k.startsWith('--')) {
    opts[k.slice(2)] = args[i + 1];
    i++;
  }
}

if (args.includes('--help') || args.includes('-h')) {
  console.log(`Usage: perp-calc [--side long|short] --entry <price> --exit <price> --leverage <x> --margin <usdt> [--fee 0.05] [--mmr 0.4]

Example:
  perp-calc --side long --entry 100000 --exit 105000 --leverage 10 --margin 1000 --fee 0.05 --mmr 0.4
`);
  process.exit(0);
}

const result = calculatePerpPosition({
  side: opts.side || 'long',
  entryPrice: Number(opts.entry ?? 100000),
  exitPrice: Number(opts.exit ?? 105000),
  leverage: Number(opts.leverage ?? 10),
  margin: Number(opts.margin ?? 1000),
  feeRate: Number(opts.fee ?? 0.05) / 100,
  maintMarginRate: Number(opts.mmr ?? 0.4) / 100,
});

console.log(JSON.stringify(result, null, 2));
