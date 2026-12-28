import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { SmriteaClient } from '../src/client.js';
import { ResponseError } from '../src/_internal/autogen/runtime.js';
import type { IngestionJobHandle } from '../src/_internal/autogen/models/index.js';
import {
  IngestionJobHandleFromJSON,
  PublicIngestionJobViewFromJSON,
  SearchMemoriesResponseFromJSON,
} from '../src/_internal/autogen/models/index.js';
import type { AddConversationOptions, AddOptions, Message, SearchScope } from '../src/types.js';

// ---------------------------------------------------------------------------
// Test response helpers — build from autogen types so field names stay in sync
// ---------------------------------------------------------------------------

/** Build the 202 body of POST /memories and POST /documents through the production deserializer. */
function jobHandle(jobId: string): IngestionJobHandle {
  // Use the autogen-generated factory so field name mapping (snake_case ↔ camelCase)
  // goes through the same code path as production deserialization.
  return IngestionJobHandleFromJSON({ job_id: jobId, status: 'queued' });
}
import {
  SmriteaError,
  SmriteaBadRequestError,
  SmriteaUnauthorizedError,
  SmriteaPaymentRequiredError,
  SmriteaForbiddenError,
  SmriteaNotFoundError,
  SmriteaConflictError,
  SmriteaUnprocessableError,
  SmriteaTooManyRequestsError,
} from '../src/errors.js';

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

interface MockApi {
  createMemory: ReturnType<typeof vi.fn>;
  searchMemories: ReturnType<typeof vi.fn>;
  getMemory: ReturnType<typeof vi.fn>;
  deleteMemory: ReturnType<typeof vi.fn>;
}

interface MockDocumentApi {
  sdkCreateDocument: ReturnType<typeof vi.fn>;
}

function createClientWithMock(overrides?: { maxRetries?: number }): {
  client: SmriteaClient;
  mockApi: MockApi;
  mockDocumentApi: MockDocumentApi;
} {
  const client = new SmriteaClient({
    apiKey: 'test-key',
    appId: 'app-123',
    ...overrides,
  });

  const mockApi: MockApi = {
    createMemory: vi.fn(),
    searchMemories: vi.fn(),
    getMemory: vi.fn(),
    deleteMemory: vi.fn(),
  };
  const mockDocumentApi: MockDocumentApi = { sdkCreateDocument: vi.fn() };

  // Replace the private api properties with our mocks
  (client as any).api = mockApi;
  (client as any).documentApi = mockDocumentApi;

  return { client, mockApi, mockDocumentApi };
}

const MESSAGES: Message[] = [{ actorId: 'alice', actorType: 'user', content: 'I like tea' }];

/**
 * The two write methods share validation, retry and error handling. Each row names the method,
 * calls it, and picks the autogen mock it ends in, so one table covers both.
 */
interface WriteMethod {
  name: 'add' | 'addConversation';
  call: (client: SmriteaClient) => Promise<unknown>;
  mock: (apis: { mockApi: MockApi; mockDocumentApi: MockDocumentApi }) => ReturnType<typeof vi.fn>;
  success: () => unknown;
}

const WRITE_METHODS: WriteMethod[] = [
  {
    name: 'add',
    call: (client) => client.add('content'),
    mock: ({ mockDocumentApi }) => mockDocumentApi.sdkCreateDocument,
    success: () => jobHandle('job_doc0000000000001'),
  },
  {
    name: 'addConversation',
    call: (client) => client.addConversation(MESSAGES),
    mock: ({ mockApi }) => mockApi.createMemory,
    success: () => jobHandle('job_conv000000000001'),
  },
];

function makeResponseError(
  status: number,
  retryAfter?: string,
  message = `HTTP ${status}`,
  body?: unknown,
): ResponseError {
  const headers = new Map<string, string>();
  if (retryAfter !== undefined) {
    headers.set('Retry-After', retryAfter);
  }

  const mockResponse = {
    status,
    statusText: 'Bad Request',
    headers: { get: (h: string) => headers.get(h) ?? null },
    clone: () => mockResponse,
    json: async () => body ?? {},
  } as unknown as Response;

  return new ResponseError(mockResponse, message);
}

// ---------------------------------------------------------------------------
// 1a. add() — one document through the document API
// ---------------------------------------------------------------------------

describe('add() document request mapping', () => {
  interface AddCase {
    name: string;
    options: AddOptions | undefined;
    expectedScope: { documentIdentifier: string } | undefined;
    expectedMetadata: Record<string, unknown> | undefined;
    expectedRelativeStanding: Record<string, unknown> | undefined;
  }

  const cases: AddCase[] = [
    {
      name: 'no options',
      options: undefined,
      expectedScope: undefined,
      expectedMetadata: undefined,
      expectedRelativeStanding: undefined,
    },
    {
      name: 'a document identifier',
      options: { documentIdentifier: 'handbook-v2' },
      expectedScope: { documentIdentifier: 'handbook-v2' },
      expectedMetadata: undefined,
      expectedRelativeStanding: undefined,
    },
    {
      name: 'metadata',
      options: { metadata: { source: 'wiki', level: 3 } },
      expectedScope: undefined,
      expectedMetadata: { source: 'wiki', level: 3 },
      expectedRelativeStanding: undefined,
    },
    {
      name: 'importance only',
      options: { relativeStanding: { importance: 0.7 } },
      expectedScope: undefined,
      expectedMetadata: undefined,
      expectedRelativeStanding: { importance: 0.7, decay: undefined },
    },
    {
      name: 'exponential decay',
      options: { relativeStanding: { importance: 0.5, decay: { function: 'exponential', ratePerDay: 0.1 } } },
      expectedScope: undefined,
      expectedMetadata: undefined,
      expectedRelativeStanding: {
        importance: 0.5,
        decay: { _function: 'exponential', ratePerDay: 0.1, scaleDays: undefined, zeroAfterDays: undefined },
      },
    },
    {
      name: 'linear decay',
      options: { relativeStanding: { decay: { function: 'linear', zeroAfterDays: 30 } } },
      expectedScope: undefined,
      expectedMetadata: undefined,
      expectedRelativeStanding: {
        importance: undefined,
        decay: { _function: 'linear', ratePerDay: undefined, scaleDays: undefined, zeroAfterDays: 30 },
      },
    },
    {
      name: 'gaussian decay',
      options: { relativeStanding: { decay: { function: 'gaussian', scaleDays: 14 } } },
      expectedScope: undefined,
      expectedMetadata: undefined,
      expectedRelativeStanding: {
        importance: undefined,
        decay: { _function: 'gaussian', ratePerDay: undefined, scaleDays: 14, zeroAfterDays: undefined },
      },
    },
    {
      name: 'no decay',
      options: { relativeStanding: { decay: { function: 'none' } } },
      expectedScope: undefined,
      expectedMetadata: undefined,
      expectedRelativeStanding: {
        importance: undefined,
        decay: { _function: 'none', ratePerDay: undefined, scaleDays: undefined, zeroAfterDays: undefined },
      },
    },
    {
      name: 'every option',
      options: {
        documentIdentifier: 'doc-all',
        metadata: { k: 'v' },
        relativeStanding: { importance: 1, decay: { function: 'exponential', ratePerDay: 2 } },
      },
      expectedScope: { documentIdentifier: 'doc-all' },
      expectedMetadata: { k: 'v' },
      expectedRelativeStanding: {
        importance: 1,
        decay: { _function: 'exponential', ratePerDay: 2, scaleDays: undefined, zeroAfterDays: undefined },
      },
    },
  ];

  // Tests: add() maps each option onto the document request and returns the queued job handle.
  // Expects: one sdkCreateDocument call with the mapped body, and the handle's jobId and status.
  it.each(cases)('maps $name onto the document request', async (c) => {
    const { client, mockApi, mockDocumentApi } = createClientWithMock();
    mockDocumentApi.sdkCreateDocument.mockResolvedValue(jobHandle('job_doc0000000000001'));

    const result = await client.add('the whole document', c.options);

    expect(mockDocumentApi.sdkCreateDocument).toHaveBeenCalledOnce();
    expect(mockApi.createMemory).not.toHaveBeenCalled();
    const arg = mockDocumentApi.sdkCreateDocument.mock.calls[0][0];
    expect(arg.xAppID).toBe('app-123');
    expect(arg.request.content).toBe('the whole document');
    expect(arg.request.scope, c.name).toEqual(c.expectedScope);
    expect(arg.request.metadata, c.name).toEqual(c.expectedMetadata);
    expect(arg.request.relativeStanding, c.name).toEqual(c.expectedRelativeStanding);
    expect(result.jobId, `${c.name}: jobId`).toBe('job_doc0000000000001');
    expect(result.status, `${c.name}: status`).toBe('queued');
  });
});

// ---------------------------------------------------------------------------
// 1b. addConversation() — a list of messages through the memory API
// ---------------------------------------------------------------------------

describe('addConversation() memory request mapping', () => {
  interface ConversationCase {
    name: string;
    messages: Message[];
    options: AddConversationOptions | undefined;
    expectedMessages: Array<Record<string, unknown>>;
    expectedScope: { documentIdentifier: string } | undefined;
  }

  const cases: ConversationCase[] = [
    {
      name: 'one message with only required fields',
      messages: [{ actorId: 'alice', actorType: 'user', content: 'I like tea' }],
      options: undefined,
      expectedMessages: [
        { actorId: 'alice', actorType: 'user', content: 'I like tea', actorName: undefined, eventOccurredAt: undefined },
      ],
      expectedScope: undefined,
    },
    {
      name: 'several messages with all three actor types',
      messages: [
        { actorId: 'alice', actorType: 'user', content: 'Book me a flight' },
        { actorId: 'bot-1', actorType: 'agent', content: 'Which city?', actorName: 'Travel Bot' },
        { actorId: 'sys', actorType: 'system', content: 'Session started' },
      ],
      options: undefined,
      expectedMessages: [
        { actorId: 'alice', actorType: 'user', content: 'Book me a flight', actorName: undefined, eventOccurredAt: undefined },
        { actorId: 'bot-1', actorType: 'agent', content: 'Which city?', actorName: 'Travel Bot', eventOccurredAt: undefined },
        { actorId: 'sys', actorType: 'system', content: 'Session started', actorName: undefined, eventOccurredAt: undefined },
      ],
      expectedScope: undefined,
    },
    {
      name: 'eventOccurredAt passed through unchanged',
      messages: [{ actorId: 'alice', actorType: 'user', content: 'Yesterday I ran', eventOccurredAt: '2026-05-20T18:05:00Z' }],
      options: undefined,
      expectedMessages: [
        { actorId: 'alice', actorType: 'user', content: 'Yesterday I ran', actorName: undefined, eventOccurredAt: '2026-05-20T18:05:00Z' },
      ],
      expectedScope: undefined,
    },
    {
      name: 'a document identifier',
      messages: [{ actorId: 'alice', actorType: 'user', content: 'hi' }],
      options: { documentIdentifier: 'chat-42' },
      expectedMessages: [{ actorId: 'alice', actorType: 'user', content: 'hi', actorName: undefined, eventOccurredAt: undefined }],
      expectedScope: { documentIdentifier: 'chat-42' },
    },
  ];

  // Tests: addConversation() maps messages and options onto the memory request and returns the job handle.
  // Expects: one createMemory call with the mapped body, and the handle's jobId and status.
  it.each(cases)('maps $name onto the memory request', async (c) => {
    const { client, mockApi, mockDocumentApi } = createClientWithMock();
    mockApi.createMemory.mockResolvedValue(jobHandle('job_conv000000000001'));

    const result = await client.addConversation(c.messages, c.options);

    expect(mockApi.createMemory).toHaveBeenCalledOnce();
    expect(mockDocumentApi.sdkCreateDocument).not.toHaveBeenCalled();
    const arg = mockApi.createMemory.mock.calls[0][0];
    expect(arg.xAppID).toBe('app-123');
    expect(arg.request.messages, c.name).toEqual(c.expectedMessages);
    expect(arg.request.scope, c.name).toEqual(c.expectedScope);
    expect(arg.request.metadata).toBeUndefined();
    expect(arg.request.relativeStanding).toBeUndefined();
    expect(result.jobId, `${c.name}: jobId`).toBe('job_conv000000000001');
    expect(result.status, `${c.name}: status`).toBe('queued');
  });

  // Tests: metadata and relativeStanding with a gaussian decay reach the memory request.
  // Expects: the wire-shaped metadata and decay on the createMemory argument.
  it('maps metadata and relativeStanding with decay', async () => {
    const { client, mockApi } = createClientWithMock();
    mockApi.createMemory.mockResolvedValue(jobHandle('job_conv000000000001'));

    await client.addConversation(MESSAGES, {
      metadata: { channel: 'support' },
      relativeStanding: { importance: 0.9, decay: { function: 'gaussian', scaleDays: 7 } },
    });

    const arg = mockApi.createMemory.mock.calls[0][0];
    expect(arg.request.metadata).toEqual({ channel: 'support' });
    expect(arg.request.relativeStanding).toEqual({
      importance: 0.9,
      decay: { _function: 'gaussian', ratePerDay: undefined, scaleDays: 7, zeroAfterDays: undefined },
    });
  });

  it.each([
    ['an empty list', [] as Message[]],
    ['a non-array value', undefined as unknown as Message[]],
  ])('rejects %s with SmriteaBadRequestError before any network call', async (_label, messages) => {
    const { client, mockApi, mockDocumentApi } = createClientWithMock();

    const error: unknown = await client.addConversation(messages).then(
      () => undefined,
      (err: unknown) => err,
    );

    expect(error).toBeInstanceOf(SmriteaBadRequestError);
    expect((error as SmriteaBadRequestError).httpStatus).toBe(400);
    expect(mockApi.createMemory).not.toHaveBeenCalled();
    expect(mockDocumentApi.sdkCreateDocument).not.toHaveBeenCalled();
  });
});

// ---------------------------------------------------------------------------
// 1c. metadata validation, shared by both write methods
// ---------------------------------------------------------------------------

describe('metadata validation', () => {
  const invalidMetadata: Array<[string, unknown]> = [
    ['an array', ['a']],
    ['null', null],
    ['a string', 'text'],
    ['a number', 7],
  ];

  describe.each(WRITE_METHODS)('$name()', (method) => {
    it.each(invalidMetadata)('rejects %s before any network call', async (_label, metadata) => {
      const apis = createClientWithMock();
      const call =
        method.name === 'add'
          ? apis.client.add('content', { metadata: metadata as never })
          : apis.client.addConversation(MESSAGES, { metadata: metadata as never });

      await expect(call).rejects.toBeInstanceOf(SmriteaBadRequestError);
      expect(method.mock(apis)).not.toHaveBeenCalled();
    });
  });
});

// ---------------------------------------------------------------------------
// 1d. search() — SearchScope and speakerActorId
// ---------------------------------------------------------------------------

describe('search() scope mapping', () => {
  const scopeCases: Array<{ name: string; scope: SearchScope; expected: Record<string, unknown> }> = [
    { name: 'documentId only', scope: { documentId: 'doc-1' }, expected: { documentId: 'doc-1', sourceType: undefined } },
    { name: 'sourceType conversation', scope: { sourceType: 'conversation' }, expected: { documentId: undefined, sourceType: 'conversation' } },
    { name: 'sourceType document', scope: { sourceType: 'document' }, expected: { documentId: undefined, sourceType: 'document' } },
    { name: 'sourceType api', scope: { sourceType: 'api' }, expected: { documentId: undefined, sourceType: 'api' } },
    {
      name: 'documentId and sourceType',
      scope: { documentId: 'doc-1', sourceType: 'document' },
      expected: { documentId: 'doc-1', sourceType: 'document' },
    },
    { name: 'an empty scope', scope: {}, expected: { documentId: undefined, sourceType: undefined } },
  ];

  it.each(scopeCases)('forwards $name and nothing else', async ({ scope, expected }) => {
    const { client, mockApi } = createClientWithMock();
    mockApi.searchMemories.mockResolvedValue({ memories: [] });

    await client.search('find stuff', { scope });

    expect(mockApi.searchMemories).toHaveBeenCalledOnce();
    const arg = mockApi.searchMemories.mock.calls[0][0];
    expect(arg.request.scope).toEqual(expected);
  });

  it('omits scope when none is given', async () => {
    const { client, mockApi } = createClientWithMock();
    mockApi.searchMemories.mockResolvedValue({ memories: [] });

    await client.search('find stuff');

    expect(mockApi.searchMemories.mock.calls[0][0].request.scope).toBeUndefined();
  });

  it('search() passes speakerActorId through when set', async () => {
    const { client, mockApi } = createClientWithMock();
    mockApi.searchMemories.mockResolvedValue({ memories: [] });

    await client.search('find stuff', { speakerActorId: 'agent-ravi' });

    expect(mockApi.searchMemories).toHaveBeenCalledOnce();
    const arg = mockApi.searchMemories.mock.calls[0][0];
    expect(arg.request.speakerActorId).toBe('agent-ravi');
    // Must remain top-level, never inside scope
    expect(arg.request.scope).toBeUndefined();
  });

  it('search() omits speakerActorId when not set', async () => {
    const { client, mockApi } = createClientWithMock();
    mockApi.searchMemories.mockResolvedValue({ memories: [] });

    await client.search('find stuff');

    const arg = mockApi.searchMemories.mock.calls[0][0];
    expect(arg.request.speakerActorId).toBeUndefined();
  });
});

// ---------------------------------------------------------------------------
// 1b. Temporal filter pass-through
// ---------------------------------------------------------------------------

describe('temporal filter fields', () => {
  it('search() passes fromTime, toTime, and validAt to the autogen API', async () => {
    const { client, mockApi } = createClientWithMock();
    mockApi.searchMemories.mockResolvedValue({ memories: [] });

    await client.search('find stuff', {
      fromTime: '2024-01-01T00:00:00Z',
      toTime: '2024-12-31T23:59:59Z',
      validAt: '2024-06-15T12:00:00Z',
    });

    expect(mockApi.searchMemories).toHaveBeenCalledOnce();
    const arg = mockApi.searchMemories.mock.calls[0][0];
    expect(arg.request.fromTime).toBe('2024-01-01T00:00:00Z');
    expect(arg.request.toTime).toBe('2024-12-31T23:59:59Z');
    expect(arg.request.validAt).toBe('2024-06-15T12:00:00Z');
  });

  it('search() omits temporal fields when not provided', async () => {
    const { client, mockApi } = createClientWithMock();
    mockApi.searchMemories.mockResolvedValue({ memories: [] });

    await client.search('find stuff');

    const arg = mockApi.searchMemories.mock.calls[0][0];
    expect(arg.request.fromTime).toBeUndefined();
    expect(arg.request.toTime).toBeUndefined();
    expect(arg.request.validAt).toBeUndefined();
  });
});

// ---------------------------------------------------------------------------
// 2. Error mapping
// ---------------------------------------------------------------------------

describe('error mapping', () => {
  const statusToError: Array<[number, new (...args: any[]) => SmriteaError]> = [
    [400, SmriteaBadRequestError],
    [401, SmriteaUnauthorizedError],
    [402, SmriteaPaymentRequiredError],
    [403, SmriteaForbiddenError],
    [404, SmriteaNotFoundError],
    [409, SmriteaConflictError],
    [422, SmriteaUnprocessableError],
    [429, SmriteaTooManyRequestsError],
    [500, SmriteaError],
  ];

  describe.each(WRITE_METHODS)('$name()', (method) => {
    it.each(statusToError)('HTTP %i maps to %s', async (status, ExpectedErrorClass) => {
      const apis = createClientWithMock({ maxRetries: 0 });
      method.mock(apis).mockRejectedValue(makeResponseError(status));

      await expect(method.call(apis.client)).rejects.toBeInstanceOf(ExpectedErrorClass);
    });

    it('HTTP 429 populates retryAfter from Retry-After header', async () => {
      const apis = createClientWithMock({ maxRetries: 0 });
      method.mock(apis).mockRejectedValue(makeResponseError(429, '10'));

      try {
        await method.call(apis.client);
        expect.unreachable('should have thrown');
      } catch (err) {
        expect(err).toBeInstanceOf(SmriteaTooManyRequestsError);
        expect((err as SmriteaTooManyRequestsError).retryAfter).toBe(10);
      }
    });

    it('uses message from response body JSON when present', async () => {
      const apis = createClientWithMock({ maxRetries: 0 });
      method
        .mock(apis)
        .mockRejectedValue(makeResponseError(404, undefined, 'transport message', { message: 'Memory not found' }));

      await expect(method.call(apis.client)).rejects.toMatchObject({
        name: 'SmriteaNotFoundError',
        message: 'Memory not found',
        httpStatus: 404,
      });
    });

    it('non-ResponseError becomes base SmriteaError', async () => {
      const apis = createClientWithMock({ maxRetries: 0 });
      method.mock(apis).mockRejectedValue(new Error('network failure'));

      await expect(method.call(apis.client)).rejects.toBeInstanceOf(SmriteaError);
      await expect(method.call(apis.client)).rejects.not.toBeInstanceOf(SmriteaUnauthorizedError);
    });

    it('parses retryable field from response body', async () => {
      const apis = createClientWithMock({ maxRetries: 0 });
      method
        .mock(apis)
        .mockRejectedValue(makeResponseError(400, undefined, 'Bad request', { message: 'Bad request', retryable: true }));

      try {
        await method.call(apis.client);
        expect.unreachable('should have thrown');
      } catch (err) {
        expect(err).toBeInstanceOf(SmriteaBadRequestError);
        expect((err as SmriteaBadRequestError).retryable).toBe(true);
      }
    });

    it('defaults retryable to false when not in response body', async () => {
      const apis = createClientWithMock({ maxRetries: 0 });
      method
        .mock(apis)
        .mockRejectedValue(makeResponseError(400, undefined, 'Bad request', { message: 'Bad request' }));

      try {
        await method.call(apis.client);
        expect.unreachable('should have thrown');
      } catch (err) {
        expect(err).toBeInstanceOf(SmriteaBadRequestError);
        expect((err as SmriteaBadRequestError).retryable).toBe(false);
      }
    });

    it('HTTP 429 always has retryable=true regardless of response body', async () => {
      const apis = createClientWithMock({ maxRetries: 0 });
      method
        .mock(apis)
        .mockRejectedValue(
          makeResponseError(429, '5', 'Too many requests', { message: 'Too many requests', retryable: false }),
        );

      try {
        await method.call(apis.client);
        expect.unreachable('should have thrown');
      } catch (err) {
        expect(err).toBeInstanceOf(SmriteaTooManyRequestsError);
        expect((err as SmriteaTooManyRequestsError).retryable).toBe(true);
      }
    });
  });
});

// ---------------------------------------------------------------------------
// 3. Retry logic
// ---------------------------------------------------------------------------

describe('retry logic', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  describe.each(WRITE_METHODS)('$name()', (method) => {
    it('retries on 429 twice then succeeds (default maxRetries=2)', async () => {
      const apis = createClientWithMock();
      const mock = method.mock(apis);

      mock
        .mockRejectedValueOnce(makeResponseError(429, '1'))
        .mockRejectedValueOnce(makeResponseError(429, '1'))
        .mockResolvedValueOnce(method.success());

      // Attach handler before advancing timers to avoid unhandled rejection
      const resultPromise = method.call(apis.client).then((r) => r);

      await vi.runAllTimersAsync();

      const result = await resultPromise;
      expect(result).toEqual(method.success());
      expect(mock).toHaveBeenCalledTimes(3);
    });

    it('sends x-app-id on every attempt, including the retried ones', async () => {
      const apis = createClientWithMock();
      const mock = method.mock(apis);
      mock.mockRejectedValueOnce(makeResponseError(429, '1')).mockResolvedValueOnce(method.success());

      const resultPromise = method.call(apis.client).then((r) => r);
      await vi.runAllTimersAsync();
      await resultPromise;

      expect(mock.mock.calls.map((call) => call[0].xAppID)).toEqual(['app-123', 'app-123']);
    });

    it('maxRetries=0 raises SmriteaTooManyRequestsError immediately without retrying', async () => {
      const apis = createClientWithMock({ maxRetries: 0 });
      const mock = method.mock(apis);
      mock.mockRejectedValue(makeResponseError(429, '5'));

      await expect(method.call(apis.client)).rejects.toBeInstanceOf(SmriteaTooManyRequestsError);
      expect(mock).toHaveBeenCalledTimes(1);
    });

    it('three 429s with maxRetries=2 exhausts retries and throws', async () => {
      const apis = createClientWithMock({ maxRetries: 2 });
      const mock = method.mock(apis);

      mock
        .mockRejectedValueOnce(makeResponseError(429, '1'))
        .mockRejectedValueOnce(makeResponseError(429, '1'))
        .mockRejectedValueOnce(makeResponseError(429, '1'));

      // Attach rejection handler before advancing timers to avoid unhandled rejection
      const assertion = expect(method.call(apis.client)).rejects.toBeInstanceOf(SmriteaTooManyRequestsError);

      await vi.runAllTimersAsync();

      await assertion;
      // 1 initial + 2 retries = 3 total calls
      expect(mock).toHaveBeenCalledTimes(3);
    });

    it('non-429 error (404) is not retried', async () => {
      const apis = createClientWithMock();
      const mock = method.mock(apis);
      mock.mockRejectedValue(makeResponseError(404));

      await expect(method.call(apis.client)).rejects.toBeInstanceOf(SmriteaNotFoundError);
      expect(mock).toHaveBeenCalledTimes(1);
    });

    it.each([{ maxRetries: -1 }, { maxRetries: -5 }])(
      'negative maxRetries=$maxRetries sends one request and maps the 429 without "unreachable"',
      async ({ maxRetries }) => {
        const apis = createClientWithMock({ maxRetries });
        const mock = method.mock(apis);
        mock.mockRejectedValue(makeResponseError(429, '1'));

        const error: unknown = await method.call(apis.client).then(
          () => undefined,
          (err: unknown) => err,
        );

        expect(mock, `maxRetries=${maxRetries}`).toHaveBeenCalledTimes(1);
        expect(error, `maxRetries=${maxRetries}`).toBeInstanceOf(SmriteaTooManyRequestsError);
      },
    );
  });

  it.each([{ maxRetries: -1 }, { maxRetries: -5 }])(
    'constructor clamps negative maxRetries=$maxRetries to 0',
    ({ maxRetries }) => {
      const { client } = createClientWithMock({ maxRetries });

      expect((client as any).maxRetries, `maxRetries=${maxRetries}`).toBe(0);
    },
  );
});

// ---------------------------------------------------------------------------
// 4. retryDelayMs calculation
// ---------------------------------------------------------------------------

describe('retryDelayMs calculation', () => {
  it('uses 90% of Retry-After in milliseconds', () => {
    const { client } = createClientWithMock();
    const delay = (client as any).retryDelayMs(0, 10);
    // 10 * 0.9 * 1000 = 9000
    expect(delay).toBe(9000);
  });

  it('caps at 30s (RETRY_CAP_MS) even with large Retry-After', () => {
    const { client } = createClientWithMock();
    const delay = (client as any).retryDelayMs(0, 40);
    // 40 * 0.9 * 1000 = 36000, capped at 30000
    expect(delay).toBe(30_000);
  });

  it('falls back to exponential backoff with jitter when no Retry-After', () => {
    const { client } = createClientWithMock();
    const delay = (client as any).retryDelayMs(0, undefined);
    // Exponential base for attempt 0: min(1000 * 2^0, 30000) = 1000
    // Jitter: 1000 * (0.75 + 0.5 * random) => [750, 1250], capped at 30000
    expect(delay).toBeGreaterThanOrEqual(750);
    expect(delay).toBeLessThanOrEqual(30_000);
  });

  it('treats retryAfter=0 as missing and falls back to exponential', () => {
    const { client } = createClientWithMock();
    const delay = (client as any).retryDelayMs(0, 0);
    // Same jitter range as undefined case
    expect(delay).toBeGreaterThanOrEqual(750);
    expect(delay).toBeLessThanOrEqual(30_000);
  });
});

// ---------------------------------------------------------------------------
// 4a. Wire level: URL, x-app-id header and JSON body of the two write methods
// ---------------------------------------------------------------------------

describe('wire format of the write methods', () => {
  interface WireCase {
    name: string;
    call: (client: SmriteaClient) => Promise<unknown>;
    expectedPath: string;
    expectedBody: Record<string, unknown>;
    responseBody: Record<string, unknown>;
  }

  const wireCases: WireCase[] = [
    {
      name: 'add() posts a document',
      call: (client) =>
        client.add('the whole document', {
          documentIdentifier: 'handbook-v2',
          metadata: { source: 'wiki' },
          relativeStanding: { importance: 0.5, decay: { function: 'exponential', ratePerDay: 0.1 } },
        }),
      expectedPath: '/api/v1/sdk/documents',
      expectedBody: {
        content: 'the whole document',
        scope: { document_identifier: 'handbook-v2' },
        metadata: { source: 'wiki' },
        relative_standing: { importance: 0.5, decay: { function: 'exponential', rate_per_day: 0.1 } },
      },
      responseBody: { job_id: 'job_doc0000000000001', status: 'queued' },
    },
    {
      name: 'add() without options sends only content',
      call: (client) => client.add('plain'),
      expectedPath: '/api/v1/sdk/documents',
      expectedBody: { content: 'plain' },
      responseBody: { job_id: 'job_doc0000000000001', status: 'queued' },
    },
    {
      name: 'addConversation() posts messages',
      call: (client) =>
        client.addConversation(
          [
            { actorId: 'alice', actorType: 'user', content: 'Hello', eventOccurredAt: '2026-05-20T18:05:00Z' },
            { actorId: 'bot-1', actorType: 'agent', content: 'Hi', actorName: 'Helper' },
          ],
          { documentIdentifier: 'chat-42', relativeStanding: { decay: { function: 'linear', zeroAfterDays: 30 } } },
        ),
      expectedPath: '/api/v1/sdk/memories',
      expectedBody: {
        messages: [
          { actor_id: 'alice', actor_type: 'user', content: 'Hello', event_occurred_at: '2026-05-20T18:05:00Z' },
          { actor_id: 'bot-1', actor_type: 'agent', content: 'Hi', actor_name: 'Helper' },
        ],
        scope: { document_identifier: 'chat-42' },
        relative_standing: { decay: { function: 'linear', zero_after_days: 30 } },
      },
      responseBody: { job_id: 'job_1', status: 'queued' },
    },
    {
      name: 'addConversation() without options sends only messages',
      call: (client) => client.addConversation([{ actorId: 'alice', actorType: 'user', content: 'Hello' }]),
      expectedPath: '/api/v1/sdk/memories',
      expectedBody: { messages: [{ actor_id: 'alice', actor_type: 'user', content: 'Hello' }] },
      responseBody: { job_id: 'job_1', status: 'queued' },
    },
  ];

  // Tests: each write method sends the right URL, headers and JSON body, and accepts a 202 job handle.
  // Expects: one POST to the expected path with X-App-ID, X-API-Key and the expected body.
  it.each(wireCases)('$name', async ({ call, expectedPath, expectedBody, responseBody }) => {
    const customFetch = vi.fn(
      async (..._args: Parameters<typeof fetch>) =>
        new Response(JSON.stringify(responseBody), { status: 202, headers: { 'Content-Type': 'application/json' } }),
    );
    const client = new SmriteaClient({
      apiKey: 'test-key',
      appId: 'app-123',
      baseUrl: 'https://api.test.local',
      fetch: customFetch,
    });

    await call(client);

    expect(customFetch).toHaveBeenCalledTimes(1);
    const [url, init] = customFetch.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe(`https://api.test.local${expectedPath}`);
    expect(init.method).toBe('POST');
    const headers = init.headers as Record<string, string>;
    expect(headers['X-App-ID']).toBe('app-123');
    expect(headers['X-API-Key']).toBe('test-key');
    expect(JSON.parse(init.body as string)).toEqual(expectedBody);
  });

  // Tests: add() parses the 202 body into the camelCase job handle.
  // Expects: the result equals { jobId: 'job_doc0000000000001', status: 'queued' }.
  it('returns the parsed job handle from add()', async () => {
    const customFetch = vi.fn(
      async (..._args: Parameters<typeof fetch>) =>
        new Response(JSON.stringify({ job_id: 'job_doc0000000000001', status: 'queued' }), {
          status: 202,
          headers: { 'Content-Type': 'application/json' },
        }),
    );
    const client = new SmriteaClient({ apiKey: 'test-key', appId: 'app-123', fetch: customFetch });

    const result = await client.add('content');

    expect(result, 'add() must return the parsed IngestionJobHandle').toEqual({
      jobId: 'job_doc0000000000001',
      status: 'queued',
    });
  });
});

// ---------------------------------------------------------------------------
// 4b. parseRetryAfter header-name case-insensitivity (real Headers, not a Map)
// ---------------------------------------------------------------------------

describe('parseRetryAfter header name', () => {
  const cases: Array<{ name: string; headerName: string; headerValue: string; expected: number | undefined }> = [
    { name: 'canonical case', headerName: 'Retry-After', headerValue: '15', expected: 15 },
    { name: 'lowercase', headerName: 'retry-after', headerValue: '15', expected: 15 },
    { name: 'uppercase', headerName: 'RETRY-AFTER', headerValue: '15', expected: 15 },
    { name: 'lowercase with non-integer value', headerName: 'retry-after', headerValue: 'soon', expected: undefined },
  ];

  it.each(cases)('$name', ({ name, headerName, headerValue, expected }) => {
    const { client } = createClientWithMock();
    const response = new Response(null, { status: 429, headers: { [headerName]: headerValue } });

    const result = (client as any).parseRetryAfter(response);

    expect(result, `${name}: header ${headerName}=${headerValue}`).toBe(expected);
  });
});

// ---------------------------------------------------------------------------
// 4c. search() result shape for Deep and Quick search, through the generated transport mock
// ---------------------------------------------------------------------------

describe('search() result shape', () => {
  const CHUNK_ONE = 'First stored chunk, whole and unshortened.\nIt has two lines.';
  const CHUNK_TWO = 'Second stored chunk, also whole.';

  interface ShapeCase {
    name: string;
    method: 'deep_search' | 'quick_search';
    wire: Record<string, unknown>;
    expected: Array<{ id: string; content: string; score: number; chunkId?: string; sourceType: string }>;
  }

  const shapeCases: ShapeCase[] = [
    {
      // C1: Deep search returns the stored memory text and a mem_ id in the existing fields.
      name: 'C1 deep search returns the memory text and a mem_ id',
      method: 'deep_search',
      wire: {
        memories: [
          {
            memory: {
              id: 'mem_0000000000000001',
              content: 'Alice likes green tea',
              scope: { actor_id: 'alice', actor_type: 'user', document_id: 'doc_1', source_type: 'conversation' },
            },
            score: 0.91,
          },
        ],
      },
      expected: [{ id: 'mem_0000000000000001', content: 'Alice likes green tea', score: 0.91, sourceType: 'conversation' }],
    },
    {
      // C2: Quick search returns two ordinary entries with the whole chunk content in order, chk_ ids
      // in id and scope.chunkId, and the same score and scope types as a memory entry.
      name: 'C2 quick search returns whole chunk content in order with chk_ ids',
      method: 'quick_search',
      wire: {
        memories: [
          {
            memory: {
              id: 'chk_0000000000000001',
              content: CHUNK_ONE,
              scope: { chunk_id: 'chk_0000000000000001', document_id: 'doc_1', source_type: 'document' },
            },
            score: 0.8,
          },
          {
            memory: {
              id: 'chk_0000000000000002',
              content: CHUNK_TWO,
              scope: { chunk_id: 'chk_0000000000000002', document_id: 'doc_1', source_type: 'document' },
            },
            score: 0.7,
          },
        ],
      },
      expected: [
        { id: 'chk_0000000000000001', content: CHUNK_ONE, score: 0.8, chunkId: 'chk_0000000000000001', sourceType: 'document' },
        { id: 'chk_0000000000000002', content: CHUNK_TWO, score: 0.7, chunkId: 'chk_0000000000000002', sourceType: 'document' },
      ],
    },
    {
      // C3: zero matches return an empty array, never undefined.
      name: 'C3 zero matches return an empty array',
      method: 'quick_search',
      wire: { memories: [] },
      expected: [],
    },
  ];

  // Tests: search() maps the wire body through the generated deserializer and returns it unchanged.
  // Expects: result entries equal the expected id, content, score, scope.chunkId and scope.sourceType, in order.
  it.each(shapeCases)('$name', async ({ name, method, wire, expected }) => {
    const { client, mockApi } = createClientWithMock();
    mockApi.searchMemories.mockResolvedValue(SearchMemoriesResponseFromJSON(wire));

    const result = await client.search('what is stored', { method });

    expect(Array.isArray(result), `${name}: result must be an array`).toBe(true);
    expect(result.length, `${name}: entry count`).toBe(expected.length);
    expected.forEach((want, i) => {
      expect(result[i].memory?.id, `${name}: entry ${i} id`).toBe(want.id);
      expect(result[i].memory?.content, `${name}: entry ${i} content`).toBe(want.content);
      expect(result[i].score, `${name}: entry ${i} score`).toBe(want.score);
      expect(result[i].memory?.scope?.chunkId, `${name}: entry ${i} scope.chunkId`).toBe(want.chunkId);
      expect(result[i].memory?.scope?.sourceType, `${name}: entry ${i} scope.sourceType`).toBe(want.sourceType);
    });
  });

  // C4: scope, filters, limit, method and the temporal fields reach the generated call unchanged.
  // Expects: the request carries exactly the given values; the query and app id are set.
  it('C4 forwards scope, filters, limit, method and temporal fields unchanged', async () => {
    const { client, mockApi } = createClientWithMock();
    mockApi.searchMemories.mockResolvedValue(SearchMemoriesResponseFromJSON({ memories: [] }));
    const metadataFilter = { department: 'eng', level: { $gte: 4 } };

    await client.search('find stuff', {
      scope: { documentId: 'doc_1', sourceType: 'document' },
      metadataFilter,
      limit: 5,
      method: 'quick_search',
      fromTime: '2024-01-01T00:00:00Z',
      toTime: '2024-12-31T23:59:59Z',
      validAt: '2024-06-15T12:00:00Z',
    });

    expect(mockApi.searchMemories, 'one generated call').toHaveBeenCalledOnce();
    const arg = mockApi.searchMemories.mock.calls[0][0];
    expect(arg.xAppID, 'app id header value').toBe('app-123');
    expect(arg.request.query, 'query').toBe('find stuff');
    expect(arg.request.scope, 'scope').toEqual({ documentId: 'doc_1', sourceType: 'document' });
    expect(arg.request.metadataFilter, 'metadataFilter').toEqual(metadataFilter);
    expect(arg.request.limit, 'limit').toBe(5);
    expect(arg.request.method, 'method').toBe('quick_search');
    expect(arg.request.fromTime, 'fromTime').toBe('2024-01-01T00:00:00Z');
    expect(arg.request.toTime, 'toTime').toBe('2024-12-31T23:59:59Z');
    expect(arg.request.validAt, 'validAt').toBe('2024-06-15T12:00:00Z');
  });
});

// ---------------------------------------------------------------------------
// 4d. C5: error mapping, including the retryable 409 codes
// ---------------------------------------------------------------------------

describe('409 conflict codes and search errors', () => {
  interface ConflictCase {
    name: string;
    code: string;
    retryable: boolean;
  }

  const conflictCases: ConflictCase[] = [
    // C5: a duplicate create with no job is a conflict error with its code, not retryable.
    { name: 'DUPLICATE_DOCUMENT not retryable', code: 'DUPLICATE_DOCUMENT', retryable: false },
    // C5: a create while a revision is active is a conflict error with its code, retryable as marked.
    { name: 'DOCUMENT_REVISION_ACTIVE retryable', code: 'DOCUMENT_REVISION_ACTIVE', retryable: true },
  ];

  describe.each(WRITE_METHODS)('$name()', (method) => {
    // Tests: a 409 body with a code and retryable flag becomes SmriteaConflictError.
    // Expects: class, httpStatus 409, the body code and the retryable flag as the server marked it.
    it.each(conflictCases)('maps $name to SmriteaConflictError', async ({ name, code, retryable }) => {
      const apis = createClientWithMock();
      const mock = method.mock(apis);
      mock.mockRejectedValue(makeResponseError(409, undefined, 'conflict', { message: 'conflict', code, retryable }));

      const error: unknown = await method.call(apis.client).then(
        () => undefined,
        (err: unknown) => err,
      );

      expect(error, `${name}: error class`).toBeInstanceOf(SmriteaConflictError);
      const conflict = error as SmriteaConflictError;
      expect(conflict.httpStatus, `${name}: httpStatus`).toBe(409);
      expect(conflict.code, `${name}: code`).toBe(code);
      expect(conflict.retryable, `${name}: retryable`).toBe(retryable);
      expect(mock, `${name}: a 409 is never retried by the SDK`).toHaveBeenCalledTimes(1);
    });
  });

  // C5: search keeps the existing mapping of 404 and 422 bodies to their typed errors.
  // Expects: the error class, status and body code of each row.
  it.each([
    { name: 'search 404', status: 404, code: 'MEMORY_NOT_FOUND', ErrorClass: SmriteaNotFoundError },
    { name: 'search 422', status: 422, code: 'CONTAINS_NOT_SUPPORTED', ErrorClass: SmriteaUnprocessableError },
  ])('$name keeps its typed error', async ({ name, status, code, ErrorClass }) => {
    const { client, mockApi } = createClientWithMock({ maxRetries: 0 });
    mockApi.searchMemories.mockRejectedValue(makeResponseError(status, undefined, 'failed', { message: 'failed', code }));

    const error: unknown = await client.search('q').then(
      () => undefined,
      (err: unknown) => err,
    );

    expect(error, `${name}: error class`).toBeInstanceOf(ErrorClass);
    expect((error as SmriteaError).httpStatus, `${name}: httpStatus`).toBe(status);
    expect((error as SmriteaError).code, `${name}: code`).toBe(code);
  });
});

// ---------------------------------------------------------------------------
// 4e. C6: create handle and get-job view shapes
// ---------------------------------------------------------------------------

describe('create handle and job view shapes', () => {
  // C6: both create calls return the handle with jobId and status only.
  // Expects: the handle equals { jobId, status } for add() and addConversation().
  it.each(WRITE_METHODS)('C6 $name() returns the { jobId, status } handle', async (method) => {
    const apis = createClientWithMock();
    method.mock(apis).mockResolvedValue(method.success());

    const result = await method.call(apis.client);

    expect(Object.keys(result as object).sort(), `${method.name}: handle keys`).toEqual(['jobId', 'status']);
    expect((result as IngestionJobHandle).status, `${method.name}: status`).toBe('queued');
  });

  interface JobCase {
    name: string;
    wire: Record<string, unknown>;
    expected: { status: string; hasDocument: boolean; hasResult: boolean; error?: string; retryable?: boolean };
  }

  const DOCUMENT_WIRE = {
    document_id: 'doc_1',
    document_identifier: 'handbook-v2',
    kind: 'document',
    state: 'ready',
    content_omitted: false,
    storage_url: 'https://storage.test.local/doc_1',
  };

  const jobCases: JobCase[] = [
    {
      // C6: a completed job carries the document and the full create result, and no error.
      name: 'completed job carries document and result',
      wire: {
        job_id: 'job_000000000000001',
        document_id: 'doc_1',
        status: 'completed',
        document: DOCUMENT_WIRE,
        result: { memories: [{ id: 'mem_0000000000000001', content: 'Alice likes tea' }], facts_extracted: 1, skipped_count: 0, updated_count: 0, explicit_skip: false },
      },
      expected: { status: 'completed', hasDocument: true, hasResult: true },
    },
    {
      // C6: a failed job carries the error text and the retryable flag, and no result.
      name: 'failed job carries error and retryable',
      wire: { job_id: 'job_000000000000002', document_id: 'doc_1', status: 'failed', error: 'extraction failed', retryable: true },
      expected: { status: 'failed', hasDocument: false, hasResult: false, error: 'extraction failed', retryable: true },
    },
    {
      // C6: a queued job has only the ids and status.
      name: 'queued job has ids and status only',
      wire: { job_id: 'job_000000000000003', document_id: 'doc_1', status: 'queued' },
      expected: { status: 'queued', hasDocument: false, hasResult: false },
    },
  ];

  // Tests: getIngestionJob() returns the generated view for each job state.
  // Expects: ids and status, and document, result, error, retryable present only where the state sets them.
  it.each(jobCases)('$name', async ({ name, wire, expected }) => {
    const { client } = createClientWithMock();
    const getIngestionJob = vi.fn().mockResolvedValue(PublicIngestionJobViewFromJSON(wire));
    (client as any).ingestionJobApi = { getIngestionJob };

    const view = await client.getIngestionJob(String(wire.job_id));

    expect(getIngestionJob, `${name}: generated call`).toHaveBeenCalledWith({ xAppID: 'app-123', id: wire.job_id });
    expect(view.jobId, `${name}: jobId`).toBe(wire.job_id);
    expect(view.documentId, `${name}: documentId`).toBe('doc_1');
    expect(view.status, `${name}: status`).toBe(expected.status);
    expect(view.document !== undefined, `${name}: document presence`).toBe(expected.hasDocument);
    expect(view.result !== undefined, `${name}: result presence`).toBe(expected.hasResult);
    expect(view.error, `${name}: error`).toBe(expected.error);
    expect(view.retryable, `${name}: retryable`).toBe(expected.retryable);
    if (expected.hasDocument) {
      expect(view.document?.documentIdentifier, `${name}: document identifier`).toBe('handbook-v2');
      expect(view.document?.contentOmitted, `${name}: contentOmitted`).toBe(false);
    }
    if (expected.hasResult) {
      expect(view.result?.memories?.[0]?.id, `${name}: result memory id`).toBe('mem_0000000000000001');
      expect(view.result?.factsExtracted, `${name}: factsExtracted`).toBe(1);
    }
  });
});

// ---------------------------------------------------------------------------
// 5. getAll throws not-implemented
// ---------------------------------------------------------------------------

describe('getAll', () => {
  it('throws an error containing "not yet available"', async () => {
    const { client } = createClientWithMock();
    await expect(client.getAll()).rejects.toThrow(/not yet available/);
  });
});
