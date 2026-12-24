import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { SmriteaClient } from '../src/client.js';
import {
  SmriteaError,
  SmriteaNotFoundError,
  SmriteaTooManyRequestsError,
  SmriteaUnauthorizedError,
} from '../src/errors.js';
import type { PublicIngestionJobView } from '../src/types.js';

const BASE_CONFIG = { apiKey: 'test-key', appId: 'app_test', baseUrl: 'https://api.test.local' };
const JOB_ID = 'job_0000000000000001';

function jsonResponse(body: unknown, status = 200, headers: Record<string, string> = {}): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json', ...headers },
  });
}

function stubFetch(makeResponse: () => Response): ReturnType<typeof vi.fn> {
  const fetchMock = vi.fn(async () => makeResponse());
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

function sentUrl(fetchMock: ReturnType<typeof vi.fn>, callIndex = 0): string {
  return String(fetchMock.mock.calls[callIndex][0]);
}

function sentInit(fetchMock: ReturnType<typeof vi.fn>, callIndex = 0): RequestInit {
  return fetchMock.mock.calls[callIndex][1] as RequestInit;
}

/** Wire body of one memory, as the server sends it. */
function wireMemory(id: string, content: string): Record<string, unknown> {
  return {
    id,
    content,
    app_id: 'app_test',
    scope: { document_id: 'doc_1', source_type: 'document' },
  };
}

const DOCUMENT_WIRE = {
  document_id: 'doc_1',
  document_identifier: 'handbook-v2',
  kind: 'document',
  state: 'ready',
};

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('getIngestionJob() returns the job view', () => {
  interface ViewCase {
    name: string;
    wire: Record<string, unknown>;
    assertView: (view: PublicIngestionJobView) => void;
  }

  const cases: ViewCase[] = [
    {
      // A completed document job: result carries full memories and counters, and the document is set.
      name: 'completed document job with result and document',
      wire: {
        job_id: JOB_ID,
        document_id: 'doc_1',
        status: 'completed',
        result: {
          memories: [wireMemory('mem_1', 'Handbook says tea at 4pm'), wireMemory('mem_2', 'Handbook says no meetings on Friday')],
          facts_extracted: 5,
          skipped_count: 2,
          updated_count: 1,
          explicit_skip: false,
        },
        document: DOCUMENT_WIRE,
      },
      assertView: (view) => {
        expect(view.jobId, 'jobId').toBe(JOB_ID);
        expect(view.documentId, 'documentId').toBe('doc_1');
        expect(view.status, 'status').toBe('completed');
        expect(view.error, 'error absent').toBeUndefined();
        expect(view.result?.memories?.map((m) => [m.id, m.content]), 'memory ids and content').toEqual([
          ['mem_1', 'Handbook says tea at 4pm'],
          ['mem_2', 'Handbook says no meetings on Friday'],
        ]);
        expect(view.result?.memories?.[0].scope?.documentId, 'memory scope').toBe('doc_1');
        expect(view.result?.factsExtracted, 'factsExtracted').toBe(5);
        expect(view.result?.skippedCount, 'skippedCount').toBe(2);
        expect(view.result?.updatedCount, 'updatedCount').toBe(1);
        expect(view.result?.explicitSkip, 'explicitSkip').toBe(false);
        expect(view.document?.documentId, 'document.documentId').toBe('doc_1');
        expect(view.document?.documentIdentifier, 'document.documentIdentifier').toBe('handbook-v2');
        expect(view.document?.kind, 'document.kind').toBe('document');
      },
    },
    {
      // A completed conversation job, read through the same method: explicit_skip set, no memories stored.
      name: 'completed conversation job with explicit skip',
      wire: {
        job_id: 'job_0000000000000002',
        document_id: 'doc_2',
        status: 'completed',
        result: { memories: [], facts_extracted: 0, skipped_count: 3, updated_count: 0, explicit_skip: true },
        document: { ...DOCUMENT_WIRE, document_id: 'doc_2', kind: 'conversation' },
      },
      assertView: (view) => {
        expect(view.jobId, 'jobId').toBe('job_0000000000000002');
        expect(view.status, 'status').toBe('completed');
        expect(view.result?.memories, 'memories').toEqual([]);
        expect(view.result?.explicitSkip, 'explicitSkip').toBe(true);
        expect(view.result?.skippedCount, 'skippedCount').toBe(3);
        expect(view.document?.kind, 'document.kind').toBe('conversation');
      },
    },
    {
      // A queued job has no result, no document and no error yet.
      name: 'queued job has no result, document or error',
      wire: { job_id: JOB_ID, document_id: 'doc_1', status: 'queued' },
      assertView: (view) => {
        expect(view.status, 'status').toBe('queued');
        expect(view.result, 'result absent').toBeUndefined();
        expect(view.document, 'document absent').toBeUndefined();
        expect(view.error, 'error absent').toBeUndefined();
      },
    },
    {
      // A processing job is still running: same shape as queued.
      name: 'processing job has no result',
      wire: { job_id: JOB_ID, document_id: 'doc_1', status: 'processing' },
      assertView: (view) => {
        expect(view.status, 'status').toBe('processing');
        expect(view.result, 'result absent').toBeUndefined();
      },
    },
    {
      // A failed job carries a customer-safe error and the retryable flag, and no result.
      name: 'failed job carries error and retryable, no result',
      wire: {
        job_id: JOB_ID,
        document_id: 'doc_1',
        status: 'failed',
        error: 'extraction failed',
        retryable: true,
      },
      assertView: (view) => {
        expect(view.status, 'status').toBe('failed');
        expect(view.error, 'error').toBe('extraction failed');
        expect(view.retryable, 'retryable').toBe(true);
        expect(view.result, 'result absent').toBeUndefined();
      },
    },
  ];

  it.each(cases)('$name', async ({ wire, assertView }) => {
    const fetchMock = stubFetch(() => jsonResponse(wire));
    const client = new SmriteaClient(BASE_CONFIG);

    const view = await client.getIngestionJob(String(wire.job_id));

    assertView(view);
    expect(fetchMock, 'one request, no polling loop').toHaveBeenCalledTimes(1);
  });
});

describe('getIngestionJob() request', () => {
  interface RequestCase {
    name: string;
    config: Record<string, unknown>;
    jobId: string;
    expectedPath: string;
    expectedHeaders: Record<string, string>;
  }

  const cases: RequestCase[] = [
    {
      // The call is a GET on the job path with the app id and API key headers.
      name: 'GET on the job path with app id and API key',
      config: {},
      jobId: JOB_ID,
      expectedPath: `/api/v1/sdk/ingestion-jobs/${JOB_ID}`,
      expectedHeaders: { 'X-App-ID': 'app_test', 'X-API-Key': 'test-key' },
    },
    {
      // The trace id from the constructor is sent as X-Trace-ID.
      name: 'trace id header when configured',
      config: { traceId: 'trace-abc12345' },
      jobId: JOB_ID,
      expectedPath: `/api/v1/sdk/ingestion-jobs/${JOB_ID}`,
      expectedHeaders: { 'X-App-ID': 'app_test', 'X-Trace-ID': 'trace-abc12345' },
    },
    {
      // A job id with a reserved character is path-encoded, so it cannot change the route.
      name: 'job id is path-encoded',
      config: {},
      jobId: 'job/../x',
      expectedPath: '/api/v1/sdk/ingestion-jobs/job%2F..%2Fx',
      expectedHeaders: { 'X-App-ID': 'app_test' },
    },
  ];

  it.each(cases)('$name', async ({ config, jobId, expectedPath, expectedHeaders }) => {
    const fetchMock = stubFetch(() => jsonResponse({ job_id: jobId, document_id: 'doc_1', status: 'queued' }));
    const client = new SmriteaClient({ ...BASE_CONFIG, ...config });

    await client.getIngestionJob(jobId);

    expect(sentUrl(fetchMock), 'url').toBe(`https://api.test.local${expectedPath}`);
    expect(sentInit(fetchMock).method, 'method').toBe('GET');
    expect(sentInit(fetchMock).headers, 'headers').toMatchObject(expectedHeaders);
  });
});

describe('getIngestionJob() input validation', () => {
  // The same rule as get(): the generated client rejects a missing id before any request.
  it.each([
    { label: 'undefined', jobId: undefined },
    { label: 'null', jobId: null },
  ])('$label job id is rejected with SmriteaError and sends no request', async ({ jobId }) => {
    const fetchMock = stubFetch(() => jsonResponse({}));
    const client = new SmriteaClient(BASE_CONFIG);

    await expect(client.getIngestionJob(jobId as never), String(jobId)).rejects.toBeInstanceOf(SmriteaError);
    expect(fetchMock, String(jobId)).not.toHaveBeenCalled();
  });
});

describe('getIngestionJob() error mapping', () => {
  interface ErrorCase {
    name: string;
    status: number;
    body: Record<string, unknown>;
    errorClass: new (...args: never[]) => SmriteaError;
    expected: Record<string, unknown>;
  }

  const cases: ErrorCase[] = [
    {
      // An unknown job id: 404 becomes the not-found error with the server code and request id.
      name: '404 maps to SmriteaNotFoundError',
      status: 404,
      body: { code: 'INGESTION_JOB_NOT_FOUND', message: 'Ingestion job not found', request_id: 'req_1' },
      errorClass: SmriteaNotFoundError,
      expected: { httpStatus: 404, code: 'INGESTION_JOB_NOT_FOUND', message: 'Ingestion job not found', requestId: 'req_1' },
    },
    {
      // A bad API key: 401 becomes the unauthorized error.
      name: '401 maps to SmriteaUnauthorizedError',
      status: 401,
      body: { code: 'UNAUTHORIZED', message: 'bad key' },
      errorClass: SmriteaUnauthorizedError,
      expected: { httpStatus: 401, message: 'bad key' },
    },
    {
      // A 5xx falls to the base error and keeps the retryable flag from the body.
      name: '500 maps to base SmriteaError with retryable flag',
      status: 500,
      body: { code: 'INTERNAL_ERROR', message: 'boom', retryable: true },
      errorClass: SmriteaError,
      expected: { httpStatus: 500, retryable: true },
    },
  ];

  it.each(cases)('$name', async ({ status, body, errorClass, expected }) => {
    const fetchMock = stubFetch(() => jsonResponse(body, status));
    const client = new SmriteaClient({ ...BASE_CONFIG, maxRetries: 0 });

    const error: unknown = await client.getIngestionJob(JOB_ID).then(
      () => undefined,
      (err: unknown) => err,
    );

    expect(error, 'error class').toBeInstanceOf(errorClass);
    expect(error, 'error fields').toMatchObject(expected);
    expect(fetchMock, 'not retried').toHaveBeenCalledTimes(1);
  });
});

describe('getIngestionJob() retry on 429', () => {
  interface RetryCase {
    name: string;
    maxRetries: number | undefined;
    responses: Array<'429' | 'ok'>;
    expectedCalls: number;
    expectOk: boolean;
  }

  const cases: RetryCase[] = [
    {
      // Default maxRetries is 2: two 429s then success is three requests and a view.
      name: 'two 429s then success with default retries',
      maxRetries: undefined,
      responses: ['429', '429', 'ok'],
      expectedCalls: 3,
      expectOk: true,
    },
    {
      // Three 429s exhaust two retries: three requests, then the too-many-requests error.
      name: 'three 429s exhaust the retries',
      maxRetries: 2,
      responses: ['429', '429', '429'],
      expectedCalls: 3,
      expectOk: false,
    },
    {
      // maxRetries 0 disables retry: one request, then the error.
      name: 'maxRetries 0 does not retry',
      maxRetries: 0,
      responses: ['429'],
      expectedCalls: 1,
      expectOk: false,
    },
  ];

  it.each(cases)('$name', async ({ maxRetries, responses, expectedCalls, expectOk }) => {
    const queue = [...responses];
    const fetchMock = stubFetch(() =>
      queue.shift() === '429'
        ? jsonResponse({ code: 'TOO_MANY_REQUESTS', message: 'slow down' }, 429, { 'Retry-After': '1' })
        : jsonResponse({ job_id: JOB_ID, document_id: 'doc_1', status: 'queued' }),
    );
    const client = new SmriteaClient({ ...BASE_CONFIG, ...(maxRetries === undefined ? {} : { maxRetries }) });

    const outcome = client.getIngestionJob(JOB_ID).then(
      (view) => ({ view }),
      (err: unknown) => ({ err }),
    );
    await vi.runAllTimersAsync();
    const result = await outcome;

    if (expectOk) {
      expect('view' in result && result.view.jobId, 'view returned').toBe(JOB_ID);
    } else {
      expect('err' in result && result.err, 'error class').toBeInstanceOf(SmriteaTooManyRequestsError);
    }
    expect(fetchMock, 'request count').toHaveBeenCalledTimes(expectedCalls);
    for (let i = 0; i < expectedCalls; i++) {
      expect(sentInit(fetchMock, i).headers, `app id on attempt ${i}`).toMatchObject({ 'X-App-ID': 'app_test' });
    }
  });
});
