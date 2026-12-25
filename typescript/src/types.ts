/**
 * Public-facing types for the smritea TypeScript SDK.
 *
 * Memory and SearchResult are re-exported directly from the auto-generated SDK
 * so that the type contract matches the API exactly. Field names are camelCase
 * as produced by the openapi-generator TypeScript mapper.
 */

export type {
  CreateMemoryResponse,
  DocumentView,
  IngestionJobHandle,
  MemoryResponse as Memory,
  PublicIngestionJobView,
  SearchMemoryResponse as SearchResult,
} from './_internal/autogen/models/index.js';
// The server answers POST /memories and POST /documents with 202 and an IngestionJobHandle
// (jobId, status): the content is queued, not yet stored. add() and addConversation() return it.
// A new document makes its own job. A duplicate create makes none: it returns the latest job of that document.
// With no job, the server answers 409 DUPLICATE_DOCUMENT. jobId (`job_...`) is a job id, never a document id.

/** One message of a conversation passed to `addConversation`. */
export interface Message {
  /** Identifier of the speaker. Required. */
  actorId: string;
  /** Role of the speaker. Required. Accepted values: `"user"`, `"agent"`, `"system"`. */
  actorType: 'user' | 'agent' | 'system';
  /** What the speaker said. Required. */
  content: string;
  /** Display name of the speaker. Optional. */
  actorName?: string;
  /**
   * RFC 3339 datetime string, UTC, whole seconds (for example `2026-05-20T18:05:00Z`):
   * when the message happened. Optional; defaults to the current time.
   */
  eventOccurredAt?: string;
}

/** Filter for `search`. Both fields are optional. */
export interface SearchScope {
  /**
   * Restrict the search to the memories of one document.
   * A document id (`doc_...`) or your own document identifier. Max 255 characters.
   */
  documentId?: string;
  /** Restrict the search by how the memories were created. Accepted values: `"conversation"`, `"document"`, `"api"`. */
  sourceType?: 'conversation' | 'document' | 'api';
}

/**
 * Temporal decay of a memory's relevance. Discriminated on `function`; each variant carries
 * exactly the one parameter that belongs to it, and no other.
 *
 * - `{ function: 'none' }`: no decay (no parameter).
 * - `{ function: 'exponential', ratePerDay }`: `ratePerDay` must be greater than 0.
 *   Weight is `e^(-ratePerDay * ageDays)`. A bigger rate decays faster.
 * - `{ function: 'linear', zeroAfterDays }`: `zeroAfterDays` must be greater than 0.
 *   Weight is `max(0, 1 - ageDays / zeroAfterDays)`. The weight reaches 0 at this age.
 * - `{ function: 'gaussian', scaleDays }`: `scaleDays` must be greater than 0.
 *   Weight is `e^(-(ageDays / scaleDays)^2)`, which is about 0.37 at `scaleDays`.
 */
export type Decay =
  | { function: 'none' }
  | { function: 'exponential'; ratePerDay: number }
  | { function: 'linear'; zeroAfterDays: number }
  | { function: 'gaussian'; scaleDays: number };

export interface RelativeStanding {
  /** How important is this memory (0.0–1.0). Higher = ranks higher in search. Default 1.0. */
  importance?: number;
  /** Temporal decay of the memory. Omit to use the app decay. See {@link Decay}. */
  decay?: Decay;
}

/** Options of `add`, which saves one document. */
export interface AddOptions {
  /** Caller-chosen identifier for the document. */
  documentIdentifier?: string;
  metadata?: Record<string, unknown>;
  /** Importance and temporal decay configuration for the memories of this document. */
  relativeStanding?: RelativeStanding;
}

/**
 * Options of `addConversation`, which saves a list of conversation messages.
 *
 * The instant of each message is `Message.eventOccurredAt`, an RFC 3339 Instant string in UTC with
 * suffix Z and whole seconds (for example `2026-05-20T18:05:00Z`). Relative words in a message, such
 * as "yesterday", are resolved from it. A fraction of a second is truncated; a UTC offset (`+00:00`
 * included) or any other form is rejected with `INVALID_INSTANT`.
 */
export interface AddConversationOptions {
  /** Caller-chosen identifier for the conversation's document. */
  documentIdentifier?: string;
  metadata?: Record<string, unknown>;
  /** Importance and temporal decay configuration for the memories of this conversation. */
  relativeStanding?: RelativeStanding;
}

export interface SearchOptions {
  /**
   * Identifies who is asking this search query. NEVER used for filtering — it
   * does not narrow or bias which memories are returned. The backend resolves
   * it to the speaker's entity and uses it for speaker-context query
   * augmentation and audit attribution. Independent of `scope`, which remains
   * the only filtering mechanism. Omit for anonymous or system-initiated
   * searches. Max 64 characters.
   */
  speakerActorId?: string;
  scope?: SearchScope;
  /** Number of results. It must not exceed the server's top_n_max (default 20). Omit to use the app's top_n. */
  limit?: number;
  /** Graph traversal depth, 1-5; omit to use the system default. */
  graphDepth?: number;
  /**
   * Instant (RFC 3339, UTC, suffix Z, whole seconds, for example `2026-01-01T00:00:00Z`) starting a
   * Time filter. Returns memories whose Validity window overlaps [fromTime, infinity). Can be used
   * alone (open-ended). With toTime the range is [fromTime, toTime], and fromTime must be on or
   * before toTime. Cannot be combined with validAt. The letters T and Z are upper case. A fraction
   * of a second is truncated; a UTC offset (`+00:00` included) or any other form is rejected with
   * `INVALID_INSTANT`.
   */
  fromTime?: string;
  /**
   * Instant (same form as fromTime, for example `2026-06-30T23:59:59Z`) ending a Time filter
   * (inclusive). Returns memories whose Validity window overlaps (-infinity, toTime]. Can be used
   * alone (open-ended). With fromTime the range is [fromTime, toTime]. Cannot be combined with
   * validAt. Truncation and rejection as for fromTime.
   */
  toTime?: string;
  /**
   * Instant (same form as fromTime, for example `2026-06-01T09:30:00Z`) used as the Reference time:
   * returns memories whose Validity window contains it. A memory with no start and no end matches
   * every validAt. Cannot be combined with fromTime or toTime. Truncation and rejection as for
   * fromTime.
   */
  validAt?: string;
  /** Search method override. Accepted values: `"quick_search"`, `"deep_search"`,
   * `"context_aware_search"`. Defaults to app config if omitted. */
  method?: 'quick_search' | 'deep_search' | 'context_aware_search';
  /** Reranker override. Accepted values: `"rrf_temporal"`, `"rrf"`, `"temporal"`,
   * `"node_distance"`, `"mmr"`, `"cross_encoder"`, `"cross_encoder_temporal"`. Only applies to
   * deep_search. Defaults to app config if omitted. */
  rerankerType?:
    | 'rrf_temporal'
    | 'rrf'
    | 'temporal'
    | 'node_distance'
    | 'mmr'
    | 'cross_encoder'
    | 'cross_encoder_temporal';
  /**
   * MongoDB-style operator DSL for filtering search results by their metadata.
   * Supports `$eq`, `$ne`, `$gt`, `$gte`, `$lt`, `$lte`, `$in`, `$nin`,
   * `$and`, `$or`, `$not`, and wildcard `"*"`.
   * Values must be string, number (int or float). Booleans and nested objects
   * are rejected by the server.
   *
   * Simple equality: `{ department: "engineering" }`
   * Range: `{ level: { $gte: 4 } }`
   * Logical: `{ $and: [{ department: "eng" }, { level: { $gt: 3 } }] }`
   *
   * Note: `$contains` is not supported. A search that uses it is rejected with
   * HTTP 422 (code `CONTAINS_NOT_SUPPORTED`).
   */
  metadataFilter?: Record<string, unknown>;
}

export interface SmriteaClientConfig {
  apiKey: string;
  appId: string;
  /** Override API base URL. Defaults to https://api-us.smritea.ai */
  baseUrl?: string;
  /**
   * Automatic retries on HTTP 429. Uses Retry-After header when the server
   * provides one, otherwise exponential backoff with jitter (capped at 30 s).
   * Default: 2. Set to 0 to disable retries. A negative value is treated as 0.
   */
  maxRetries?: number;
  /**
   * Optional trace ID sent as the `X-Trace-ID` header on every request.
   * Must be 8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or hyphen.
   * An invalid value throws a `TypeError` from the constructor, before any network call.
   */
  traceId?: string;
  /**
   * Optional `fetch` function that sends every request. Use it to set your own HTTP agent,
   * proxy, timeout or instrumentation. It is used exactly as given: the SDK adds no timeout
   * or signal to it.
   *
   * Default: the global `fetch`, limited to `DEFAULT_TIMEOUT_MS` (10 seconds) in total for one
   * HTTP exchange, from sending the request until the full response body has been read. A
   * retry after HTTP 429 starts a new exchange with a fresh 10 second budget.
   */
  fetch?: typeof fetch;
}
