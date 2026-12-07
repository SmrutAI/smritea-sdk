import type { Decay } from './types.js';

type DecayParameter = 'ratePerDay' | 'zeroAfterDays' | 'scaleDays';

const DECAY_PARAMETERS: readonly DecayParameter[] = ['ratePerDay', 'zeroAfterDays', 'scaleDays'];

/** The one parameter each decay function takes. `none` takes no parameter. */
const OWN_PARAMETER: ReadonlyMap<string, DecayParameter | null> = new Map<string, DecayParameter | null>([
  ['none', null],
  ['exponential', 'ratePerDay'],
  ['linear', 'zeroAfterDays'],
  ['gaussian', 'scaleDays'],
]);

/**
 * Check a decay at runtime, before any request is sent. The compile-time `Decay` union already
 * rejects most of these, but a plain JavaScript caller, a cast or data parsed from JSON bypasses it.
 *
 * `undefined` is valid: it means the app decay applies. Otherwise:
 * - `function` must be one of `none`, `exponential`, `linear` or `gaussian`.
 * - `none` takes no parameter.
 * - `exponential` requires `ratePerDay`, `linear` requires `zeroAfterDays` and `gaussian`
 *   requires `scaleDays`. That value must be a finite number greater than 0.
 * - A parameter that belongs to another function must be `undefined`.
 *
 * @throws TypeError naming the rule that failed.
 */
export function validateDecay(decay: Decay | undefined): void {
  if (decay === undefined) {
    return;
  }
  if (typeof decay !== 'object' || decay === null) {
    throw new TypeError('decay must be an object with a function');
  }

  const record = decay as unknown as Record<string, unknown>;
  const fn: unknown = record.function;
  if (typeof fn !== 'string' || !OWN_PARAMETER.has(fn)) {
    throw new TypeError(
      `unknown decay function ${JSON.stringify(fn) ?? String(fn)}: expected none, exponential, linear or gaussian`,
    );
  }

  const own = OWN_PARAMETER.get(fn) ?? null;
  if (own !== null) {
    const value = record[own];
    if (typeof value !== 'number' || !Number.isFinite(value) || value <= 0) {
      throw new TypeError(`decay function '${fn}' requires ${own} to be a finite number greater than 0`);
    }
  }

  for (const name of DECAY_PARAMETERS) {
    if (name !== own && record[name] !== undefined) {
      throw new TypeError(`decay function '${fn}' does not take the parameter ${name}`);
    }
  }
}
