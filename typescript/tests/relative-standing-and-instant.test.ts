import { afterEach, describe, expect, it, vi } from 'vitest';
import { SmriteaClient } from '../src/client.js';
import { SmriteaBadRequestError } from '../src/errors.js';
import type { Decay } from '../src/types.js';

const BASE_CONFIG = { apiKey: 'test-key', appId: 'app_test', baseUrl: 'https://api.test.local' };
const INSTANT = '2026-06-01T00:00:00Z';

function stubFetch(makeResponse: () => Response): ReturnType<typeof vi.fn> {
  const fetchMock = vi.fn(async () => makeResponse());
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

// sentJson returns the JSON body of the latest request sent through the stub.
function sentJson(fetchMock: ReturnType<typeof vi.fn>): Record<string, unknown> {
  const init = fetchMock.mock.calls[fetchMock.mock.calls.length - 1][1] as RequestInit;
  return JSON.parse(init.body as string) as Record<string, unknown>;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

const DECAY_WIRE_CASES: ReadonlyArray<readonly [string, Decay, Record<string, unknown>]> = [
  ['none', { function: 'none' }, { function: 'none' }],
  ['exponential', { function: 'exponential', ratePerDay: 0.05 }, { function: 'exponential', rate_per_day: 0.05 }],
  ['linear', { function: 'linear', zeroAfterDays: 90 }, { function: 'linear', zero_after_days: 90 }],
  ['gaussian', { function: 'gaussian', scaleDays: 30 }, { function: 'gaussian', scale_days: 30 }],
];

describe('relativeStanding decay mapping', () => {
  it.each(DECAY_WIRE_CASES)('sends decay %s in snake_case with only its own parameter', async (_name, decay, expectedWire) => {
    const fetchMock = stubFetch(() => new Response(JSON.stringify({ memories: [] }), { status: 200 }));
    const client = new SmriteaClient(BASE_CONFIG);

    await client.add('Alice moved to Berlin', { relativeStanding: { importance: 0.8, decay } });

    expect(sentJson(fetchMock).relative_standing).toEqual({ importance: 0.8, decay: expectedWire });
  });
});

describe('Instant time fields round-trip as strings', () => {
  it('sends eventOccurredAt and the search time fields unchanged', async () => {
    const fetchMock = stubFetch(() => new Response(JSON.stringify({ memories: [] }), { status: 200 }));
    const client = new SmriteaClient(BASE_CONFIG);

    await client.addConversation([
      { actorId: 'alice', actorType: 'user', content: 'Alice moved to Berlin', eventOccurredAt: INSTANT },
    ]);
    expect(sentJson(fetchMock).messages).toEqual([
      expect.objectContaining({ event_occurred_at: INSTANT }),
    ]);

    await client.search('Berlin', { fromTime: INSTANT, toTime: '2026-07-01T00:00:00Z', validAt: INSTANT });
    expect(sentJson(fetchMock)).toMatchObject({
      from_time: INSTANT,
      to_time: '2026-07-01T00:00:00Z',
      valid_at: INSTANT,
    });
  });

  it('returns activeFrom and activeTo as the same Instant strings', async () => {
    stubFetch(() =>
      new Response(JSON.stringify({ id: 'mem_1', active_from: INSTANT, active_to: '2026-07-01T00:00:00Z' }), {
        status: 200,
      }),
    );
    const client = new SmriteaClient(BASE_CONFIG);

    const memory = await client.get('mem_1');

    expect(memory.activeFrom).toBe(INSTANT);
    expect(memory.activeTo).toBe('2026-07-01T00:00:00Z');
  });
});

const INVALID_INSTANT_BODY = { message: 'time value must be an Instant', code: 'INVALID_INSTANT' };

const INVALID_INSTANT_CALLS: ReadonlyArray<readonly [string, (client: SmriteaClient) => Promise<unknown>]> = [
  [
    'addConversation message eventOccurredAt',
    (client) =>
      client.addConversation([
        { actorId: 'alice', actorType: 'user', content: 'Alice moved to Berlin', eventOccurredAt: '2026-06-01 10:00' },
      ]),
  ],
  ['search fromTime', (client) => client.search('Berlin', { fromTime: '2026-06-01 10:00' })],
];

describe('INVALID_INSTANT mapping', () => {
  it.each(INVALID_INSTANT_CALLS)('maps %s to SmriteaBadRequestError with code INVALID_INSTANT', async (_name, call) => {
    stubFetch(() => new Response(JSON.stringify(INVALID_INSTANT_BODY), { status: 400 }));
    const client = new SmriteaClient(BASE_CONFIG);

    await expect(call(client)).rejects.toBeInstanceOf(SmriteaBadRequestError);
    await expect(call(client)).rejects.toMatchObject({ httpStatus: 400, code: 'INVALID_INSTANT' });
  });
});
