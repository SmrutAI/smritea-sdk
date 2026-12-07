import { afterEach, describe, expect, it, vi } from 'vitest';
import { SmriteaClient } from '../src/client.js';
import { validateDecay } from '../src/decay.js';
import type { Decay } from '../src/types.js';

const BASE_CONFIG = { apiKey: 'test-key', appId: 'app_test', baseUrl: 'https://api.test.local' };

afterEach(() => {
  vi.unstubAllGlobals();
});

// Each invalid decay is built with a cast: the compile-time union rejects most of them, which is
// the point; the runtime check covers callers that bypass it.
const INVALID_DECAYS: ReadonlyArray<readonly [string, unknown, string]> = [
  ['missing function', {}, 'unknown decay function'],
  ['unknown function', { function: 'fast' }, 'unknown decay function "fast"'],
  ['wrong-case function', { function: 'Exponential', ratePerDay: 0.1 }, 'unknown decay function "Exponential"'],
  ['inherited property name as function', { function: 'toString' }, 'unknown decay function "toString"'],
  ['non-object decay', 'exponential', 'decay must be an object'],
  ['exponential without ratePerDay', { function: 'exponential' }, 'requires ratePerDay'],
  ['exponential with zero ratePerDay', { function: 'exponential', ratePerDay: 0 }, 'requires ratePerDay'],
  ['exponential with negative ratePerDay', { function: 'exponential', ratePerDay: -1 }, 'requires ratePerDay'],
  ['exponential with NaN ratePerDay', { function: 'exponential', ratePerDay: NaN }, 'requires ratePerDay'],
  [
    'exponential with infinite ratePerDay',
    { function: 'exponential', ratePerDay: Number.POSITIVE_INFINITY },
    'requires ratePerDay',
  ],
  ['exponential with string ratePerDay', { function: 'exponential', ratePerDay: '0.1' }, 'requires ratePerDay'],
  [
    'exponential with foreign zeroAfterDays',
    { function: 'exponential', ratePerDay: 0.1, zeroAfterDays: 5 },
    'does not take the parameter zeroAfterDays',
  ],
  [
    'exponential with foreign scaleDays',
    { function: 'exponential', ratePerDay: 0.1, scaleDays: 5 },
    'does not take the parameter scaleDays',
  ],
  ['exponential with only a foreign parameter', { function: 'exponential', zeroAfterDays: 5 }, 'requires ratePerDay'],
  ['linear without zeroAfterDays', { function: 'linear' }, 'requires zeroAfterDays'],
  ['linear with zero zeroAfterDays', { function: 'linear', zeroAfterDays: 0 }, 'requires zeroAfterDays'],
  ['linear with negative zeroAfterDays', { function: 'linear', zeroAfterDays: -30 }, 'requires zeroAfterDays'],
  ['linear with NaN zeroAfterDays', { function: 'linear', zeroAfterDays: NaN }, 'requires zeroAfterDays'],
  [
    'linear with infinite zeroAfterDays',
    { function: 'linear', zeroAfterDays: Number.POSITIVE_INFINITY },
    'requires zeroAfterDays',
  ],
  [
    'linear with foreign ratePerDay',
    { function: 'linear', zeroAfterDays: 90, ratePerDay: 0.1 },
    'does not take the parameter ratePerDay',
  ],
  [
    'linear with foreign scaleDays',
    { function: 'linear', zeroAfterDays: 90, scaleDays: 3 },
    'does not take the parameter scaleDays',
  ],
  ['gaussian without scaleDays', { function: 'gaussian' }, 'requires scaleDays'],
  ['gaussian with zero scaleDays', { function: 'gaussian', scaleDays: 0 }, 'requires scaleDays'],
  ['gaussian with negative scaleDays', { function: 'gaussian', scaleDays: -2 }, 'requires scaleDays'],
  ['gaussian with NaN scaleDays', { function: 'gaussian', scaleDays: NaN }, 'requires scaleDays'],
  [
    'gaussian with infinite scaleDays',
    { function: 'gaussian', scaleDays: Number.POSITIVE_INFINITY },
    'requires scaleDays',
  ],
  [
    'gaussian with foreign ratePerDay',
    { function: 'gaussian', scaleDays: 30, ratePerDay: 0.1 },
    'does not take the parameter ratePerDay',
  ],
  [
    'gaussian with foreign zeroAfterDays',
    { function: 'gaussian', scaleDays: 30, zeroAfterDays: 90 },
    'does not take the parameter zeroAfterDays',
  ],
  ['none with ratePerDay', { function: 'none', ratePerDay: 0.1 }, 'does not take the parameter ratePerDay'],
  ['none with zeroAfterDays', { function: 'none', zeroAfterDays: 90 }, 'does not take the parameter zeroAfterDays'],
  ['none with scaleDays', { function: 'none', scaleDays: 30 }, 'does not take the parameter scaleDays'],
];

const VALID_DECAYS: ReadonlyArray<readonly [string, Decay | undefined]> = [
  ['undefined decay', undefined],
  ['none', { function: 'none' }],
  ['exponential', { function: 'exponential', ratePerDay: 0.05 }],
  ['linear', { function: 'linear', zeroAfterDays: 90 }],
  ['gaussian', { function: 'gaussian', scaleDays: 30 }],
  ['exponential with the smallest positive rate', { function: 'exponential', ratePerDay: Number.MIN_VALUE }],
];

describe('validateDecay', () => {
  it.each(VALID_DECAYS)('accepts %s', (_name, decay) => {
    expect(() => validateDecay(decay)).not.toThrow();
  });

  it.each(INVALID_DECAYS)('rejects %s with a TypeError naming the rule', (_name, decay, message) => {
    expect(() => validateDecay(decay as Decay)).toThrow(TypeError);
    expect(() => validateDecay(decay as Decay)).toThrow(message);
  });
});

describe('add() rejects an invalid decay before any request', () => {
  it.each(INVALID_DECAYS)('%s', async (_name, decay, message) => {
    const fetchMock = vi.fn(async () => new Response(JSON.stringify({ memories: [] }), { status: 200 }));
    vi.stubGlobal('fetch', fetchMock);
    const client = new SmriteaClient(BASE_CONFIG);

    const call = client.add('Alice moved to Berlin', { relativeStanding: { decay: decay as Decay } });

    await expect(call).rejects.toThrow(TypeError);
    await expect(call).rejects.toThrow(message);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it.each(VALID_DECAYS)('sends the request for %s', async (_name, decay) => {
    const fetchMock = vi.fn(async () => new Response(JSON.stringify({ memories: [] }), { status: 200 }));
    vi.stubGlobal('fetch', fetchMock);
    const client = new SmriteaClient(BASE_CONFIG);

    await client.add('Alice moved to Berlin', { relativeStanding: { decay } });

    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
});
