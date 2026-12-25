import { Configuration, ResponseError } from './_internal/autogen/runtime.js';
import { SDKDocumentApi } from './_internal/autogen/apis/SDKDocumentApi.js';
import { SDKIngestionJobApi } from './_internal/autogen/apis/SDKIngestionJobApi.js';
import { SDKMemoryApi } from './_internal/autogen/apis/SDKMemoryApi.js';
import { DecayConfigFunctionEnum, type DecayConfig } from './_internal/autogen/models/DecayConfig.js';
import type { RelativeStandingConfig } from './_internal/autogen/models/RelativeStandingConfig.js';
import { validateDecay } from './decay.js';
import { DEFAULT_TIMEOUT_MS, createDefaultFetch } from './default-fetch.js';
import type {
  AddConversationOptions,
  AddOptions,
  Decay,
  IngestionJobHandle,
  Memory,
  Message,
  PublicIngestionJobView,
  RelativeStanding,
  SearchOptions,
  SearchResult,
  SmriteaClientConfig,
} from './types.js';
import {
  SmriteaBadRequestError,
  SmriteaConflictError,
  SmriteaError,
  SmriteaForbiddenError,
  SmriteaNotFoundError,
  SmriteaPaymentRequiredError,
  SmriteaTooManyRequestsError,
  SmriteaUnauthorizedError,
  SmriteaUnprocessableError,
} from './errors.js';

/**
 * Map the public Decay union to the wire DecayConfig. Only the parameter that belongs to the
 * chosen function is set; the other parameters stay absent.
 */
function toWireDecay(decay: Decay | undefined): DecayConfig | undefined {
  if (decay === undefined) {
    return undefined;
  }
  switch (decay.function) {
    case 'none':
      return { _function: DecayConfigFunctionEnum.None };
    case 'exponential':
      return { _function: DecayConfigFunctionEnum.Exponential, ratePerDay: decay.ratePerDay };
    case 'linear':
      return { _function: DecayConfigFunctionEnum.Linear, zeroAfterDays: decay.zeroAfterDays };
    case 'gaussian':
      return { _function: DecayConfigFunctionEnum.Gaussian, scaleDays: decay.scaleDays };
  }
}

/** Map the public RelativeStanding onto the wire config. Absent input stays absent. */
function toWireRelativeStanding(standing: RelativeStanding | undefined): RelativeStandingConfig | undefined {
  if (standing === undefined) {
    return undefined;
  }
  return {
    importance: standing.importance,
    decay: toWireDecay(standing.decay),
  };
}

const RETRY_CAP_MS = 30_000;
const TRACE_ID_PATTERN = /^[A-Za-z0-9._:-]{8,100}$/;
const TRACE_ID_ERROR_MESSAGE =
  'trace_id must be 8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or hyphen';

export class SmriteaClient {
  private readonly appId: string;
  private readonly api: SDKMemoryApi;
  private readonly documentApi: SDKDocumentApi;
  private readonly ingestionJobApi: SDKIngestionJobApi;
  private readonly maxRetries: number;

  constructor(config: SmriteaClientConfig) {
    this.appId = config.appId;
    this.maxRetries = Math.max(0, config.maxRetries ?? 2);
    if (config.traceId !== undefined && !TRACE_ID_PATTERN.test(config.traceId)) {
      throw new TypeError(TRACE_ID_ERROR_MESSAGE);
    }
    const configuration = new Configuration({
      basePath: config.baseUrl?.replace(/\/$/, '') ?? 'https://api-us.smritea.ai',
      apiKey: config.apiKey,
      fetchApi: config.fetch ?? createDefaultFetch(DEFAULT_TIMEOUT_MS),
      headers: config.traceId !== undefined ? { 'X-Trace-ID': config.traceId } : undefined,
    });
    this.api = new SDKMemoryApi(configuration);
    this.documentApi = new SDKDocumentApi(configuration);
    this.ingestionJobApi = new SDKIngestionJobApi(configuration);
  }

  /**
   * Save one document. Calls POST /documents and returns an ingestion job handle (not the document id).
   * A new document gets its own queued job. A duplicate returns the handle of its latest job.
   * A duplicate with no job throws `SmriteaConflictError` (code `DUPLICATE_DOCUMENT`).
   */
  async add(content: string, options?: AddOptions): Promise<IngestionJobHandle> {
    validateDecay(options?.relativeStanding?.decay);
    this.validateMetadata(options?.metadata);

    return this.withRetry(() =>
      this.documentApi.sdkCreateDocument({
        xAppID: this.appId,
        request: {
          content,
          scope:
            options?.documentIdentifier !== undefined
              ? { documentIdentifier: options.documentIdentifier }
              : undefined,
          metadata: options?.metadata as never,
          relativeStanding: toWireRelativeStanding(options?.relativeStanding),
        },
      }),
    );
  }

  /**
   * Save a conversation. Calls POST /memories and returns an ingestion job handle.
   * A new document gets its own queued job. A duplicate returns the handle of its latest job.
   * A duplicate with no job throws `SmriteaConflictError` (code `DUPLICATE_DOCUMENT`).
   */
  async addConversation(messages: Message[], options?: AddConversationOptions): Promise<IngestionJobHandle> {
    if (!Array.isArray(messages) || messages.length === 0) {
      throw new SmriteaBadRequestError('messages must be a non-empty list', 400);
    }
    validateDecay(options?.relativeStanding?.decay);
    this.validateMetadata(options?.metadata);

    return this.withRetry(() =>
      this.api.createMemory({
        xAppID: this.appId,
        request: {
          messages: messages.map((message) => ({
            actorId: message.actorId,
            actorType: message.actorType,
            content: message.content,
            actorName: message.actorName,
            eventOccurredAt: message.eventOccurredAt,
          })),
          scope:
            options?.documentIdentifier !== undefined
              ? { documentIdentifier: options.documentIdentifier }
              : undefined,
          metadata: options?.metadata as never,
          relativeStanding: toWireRelativeStanding(options?.relativeStanding),
        },
      }),
    );
  }

  async search(query: string, options?: SearchOptions): Promise<SearchResult[]> {
    const response = await this.withRetry(() =>
      this.api.searchMemories({
        xAppID: this.appId,
        request: {
          query,
          speakerActorId: options?.speakerActorId,
          scope: options?.scope
            ? {
                documentId: options.scope.documentId,
                sourceType: options.scope.sourceType,
              }
            : undefined,
          limit: options?.limit,
          graphDepth: options?.graphDepth,
          fromTime: options?.fromTime,
          toTime: options?.toTime,
          validAt: options?.validAt,
          method: options?.method,
          rerankerType: options?.rerankerType,
          metadataFilter: options?.metadataFilter as never,
        },
      }),
    );
    return response.memories ?? [];
  }

  async get(memoryId: string): Promise<Memory> {
    return this.withRetry(() => this.api.getMemory({ xAppID: this.appId, memoryId }));
  }

  /**
   * Read the state of one ingestion job. Calls GET /ingestion-jobs/{id} once and returns the job view.
   * It does not wait: poll it until `status` is `completed` or `failed`.
   */
  async getIngestionJob(jobId: string): Promise<PublicIngestionJobView> {
    return this.withRetry(() => this.ingestionJobApi.getIngestionJob({ xAppID: this.appId, id: jobId }));
  }

  async delete(memoryId: string): Promise<void> {
    await this.withRetry(async () => {
      const response = await this.api.deleteMemoryRaw({ xAppID: this.appId, memoryId });
      // The generated void response never reads the body. Read it so the exchange ends only
      // when the body is complete, which keeps a stalled body inside the timeout budget.
      await response.raw.arrayBuffer();
    });
  }

  async getAll(options?: { limit?: number; offset?: number }): Promise<Memory[]> {
    void options; // parameter reserved for future use
    throw new Error(
      'getAll() is not yet available. The list memories endpoint is pending ' +
        'dashboard testing. Use search() to find specific memories.',
    );
  }

  // ------------------------------------------------------------------
  // Private helpers
  // ------------------------------------------------------------------

  /** Reject metadata that is not a plain object, before any network call. */
  private validateMetadata(metadata: Record<string, unknown> | undefined): void {
    if (metadata !== undefined && (typeof metadata !== 'object' || metadata === null || Array.isArray(metadata))) {
      throw new SmriteaBadRequestError('metadata must be a plain object (dictionary)', 400);
    }
  }

  /**
   * Execute fn, retrying on HTTP 429 up to maxRetries times.
   *
   * Sleep strategy per attempt:
   * 1. Retry-After header value (seconds), capped at 30 s.
   * 2. Exponential backoff (1 s, 2 s, 4 s, …) with ±25 % jitter, capped at 30 s.
   *
   * After all retries are exhausted the 429 is re-raised as SmriteaTooManyRequestsError
   * with retryAfter populated from the final response header if available.
   */
  private async withRetry<T>(fn: () => Promise<T>): Promise<T> {
    for (let attempt = 0; attempt <= this.maxRetries; attempt++) {
      try {
        return await fn();
      } catch (err) {
        if (err instanceof ResponseError && err.response.status === 429 && attempt < this.maxRetries) {
          await new Promise<void>((resolve) =>
            setTimeout(resolve, this.retryDelayMs(attempt, this.parseRetryAfter(err.response))),
          );
          continue;
        }
        await this.handleError(err);
      }
    }
    throw new Error('unreachable');
  }

  /** Calculate sleep duration in milliseconds for a retry attempt. */
  private retryDelayMs(attempt: number, retryAfterSeconds?: number): number {
    if (retryAfterSeconds !== undefined && retryAfterSeconds > 0) {
      // Sleep for 90% of the server-specified wait time. The 10% headroom
      // accounts for one-way network latency: by the time the request
      // arrives at the server the rate-limit window will have expired.
      return Math.min(retryAfterSeconds * 0.9 * 1000, RETRY_CAP_MS);
    }
    // Exponential backoff: 1 s, 2 s, 4 s, …
    const baseMs = Math.min(1000 * Math.pow(2, attempt), RETRY_CAP_MS);
    // ±25 % jitter
    const jitter = baseMs * (0.75 + 0.5 * Math.random());
    return Math.min(jitter, RETRY_CAP_MS);
  }

  /** Extract the Retry-After header value in seconds, or undefined. */
  private parseRetryAfter(response: Response): number | undefined {
    const header = response.headers.get('Retry-After');
    if (header === null) return undefined;
    const parsed = parseInt(header, 10);
    return isNaN(parsed) ? undefined : parsed;
  }

  private async handleError(err: unknown): Promise<never> {
    if (err instanceof ResponseError) {
      const status = err.response.status;
      const errorData = await this.extractErrorData(err.response);
      const message = errorData.message || err.message;
      const code = errorData.code;
      const body = errorData.body;
      const retryable = errorData.retryable;
      const requestId = this.extractRequestId(err.response, body);
      switch (status) {
        case 400: throw new SmriteaBadRequestError(message, status, code, body, retryable, requestId);
        case 401: throw new SmriteaUnauthorizedError(message, status, code, body, retryable, requestId);
        case 402: throw new SmriteaPaymentRequiredError(message, status, code, body, retryable, requestId);
        case 403: throw new SmriteaForbiddenError(message, status, code, body, retryable, requestId);
        case 404: throw new SmriteaNotFoundError(message, status, code, body, retryable, requestId);
        case 409: throw new SmriteaConflictError(message, status, code, body, retryable, requestId);
        case 422: throw new SmriteaUnprocessableError(message, status, code, body, retryable, requestId);
        case 429: throw new SmriteaTooManyRequestsError(message, status, this.parseRetryAfter(err.response), code, body, true, requestId);
        default: throw new SmriteaError(message, status, code, body, retryable, requestId);
      }
    }
    throw new SmriteaError(String(err));
  }

  /**
   * Resolve the server request ID: the non-empty body `request_id` string, else the
   * `X-Request-ID` response header. `Headers.get` is case-insensitive by the Fetch spec.
   */
  private extractRequestId(response: Response, body: unknown): string | undefined {
    if (body && typeof body === 'object') {
      const bodyRequestId = (body as Record<string, unknown>).request_id;
      if (typeof bodyRequestId === 'string' && bodyRequestId) {
        return bodyRequestId;
      }
    }
    return response.headers.get('X-Request-ID') || undefined;
  }

  /** Attempt to extract error data ("message", "code", and "retryable" fields) from the response body JSON. */
  private async extractErrorData(response: Response): Promise<{ message: string; code?: string; body?: unknown; retryable?: boolean }> {
    try {
      const body = await response.clone().json();
      if (body && typeof body === 'object') {
        const message = (body as Record<string, unknown>).message;
        const code = (body as Record<string, unknown>).code;
        const retryable = (body as Record<string, unknown>).retryable;
        if (typeof message === 'string' && message) {
          return {
            message,
            code: typeof code === 'string' ? code : undefined,
            retryable: typeof retryable === 'boolean' ? retryable : undefined,
            body,
          };
        }
      }
      return { message: '', body };
    } catch {
      // JSON parsing failed; fall through to caller-provided fallback.
    }
    return { message: '' };
  }
}
