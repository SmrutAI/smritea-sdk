---
type: Overview
title: smritea SDK — TypeScript / Node.js
status: stable
tags:
- readme
stale_after: 2026-12-31
generated:
  by: Tushar Dwivedi
  at: 2026-08-25T00:00:00Z
---

# smritea SDK — TypeScript / Node.js


| Section | What it covers |
|---------|----------------|
| [Installation](#installation) | Install the package from npm. |
| [Get your API key](#get-your-api-key) | Create an account, an app and your credentials. |
| [Quickstart](#quickstart) | Save a document and a conversation, then search. |
| [Constructor](#constructor) | Client options: base URL, retries, trace ID and custom `fetch`. Retry and timeout behaviour. |
| [Methods](#methods) | `add`, `addConversation`, `getIngestionJob`, `search`, `get`, `delete` and `getAll`. |
| [Time values](#time-values) | The Instant form used for every time input and output. |
| [Error handling](#error-handling) | Error classes, error fields and when each is thrown. |
| [SearchScope](#searchscope) | The `scope` filter of `search`. |
| [RelativeStanding](#relativestanding) | Importance and temporal decay of a memory. |
| [`Memory` type reference](#memory-type-reference) | Fields of the result types: `Memory`, `SearchResult` and the ingestion job handle. |

TypeScript SDK for the [smritea](https://smritea.ai) AI memory system.

**[Get a free API key →](https://smritea.ai)**

---

## Installation

```bash
npm install smritea-sdk
```

Ships as ESM + CJS with bundled type declarations.

---

## Get your API key

1. Sign up at **[smritea.ai](https://smritea.ai)** — free account, no credit card required
2. Create an app in the dashboard and copy your API key (`smrt_<prefix>_<secret>`) and App ID (`app_...`)
3. Export them as environment variables:

```bash
export SMRITEA_API_KEY="smrt_<prefix>_<secret>"
export SMRITEA_APP_ID="app_..."
```

---

## Quickstart

```typescript
import { SmriteaClient } from 'smritea-sdk';

const client = new SmriteaClient({
  apiKey: process.env.SMRITEA_API_KEY!,
  appId: process.env.SMRITEA_APP_ID!,
});

// Save a document: the content is queued, and the call returns a job handle
const saved = await client.add('Alice is a vegetarian and loves hiking', {
  documentIdentifier: 'alice-profile',
});
console.log(saved.jobId, saved.status); // job_..., queued

// Save a conversation: queued the same way, as a new document with its own job
const created = await client.addConversation([
  { actorId: 'alice', actorType: 'user', content: 'I am a vegetarian and I love hiking' },
  { actorId: 'bot-1', actorType: 'agent', content: 'Noted, I will suggest vegetarian trail snacks' },
]);
console.log(created.jobId, created.status); // job_..., queued

// Retrieve it later in a different session
const results = await client.search("What are Alice's food preferences?", {
  scope: { sourceType: 'conversation' },
});
for (const r of results) {
  console.log(r.score, r.memory?.content);
}
```

---

## Constructor

```typescript
import { SmriteaClient } from 'smritea-sdk';

const client = new SmriteaClient({
  apiKey: 'smrt_<prefix>_<secret>',       // required
  appId: 'app_...',                       // required
  baseUrl: 'https://api-us.smritea.ai',   // optional, default shown
  maxRetries: 2,                          // optional, default 2; 0 disables retry
  traceId: 'checkout-flow-2026',          // optional, see below
  fetch: globalThis.fetch,                // optional, see below
});
```

| Option | Default | Description |
|---|---|---|
| `apiKey` | required | Your API key (format `smrt_<prefix>_<secret>`) |
| `appId` | required | The app ID used for all memory operations |
| `baseUrl` | `https://api-us.smritea.ai` | Override the API base URL. One trailing slash is removed. |
| `maxRetries` | `2` | Automatic retries on HTTP 429. `0` disables retry. A negative value is treated as `0`. See [Retries](#retries). |
| `traceId` | `undefined` | Trace ID sent as the `X-Trace-ID` header. See below. |
| `fetch` | the global `fetch`, with a 10 s timeout | The `fetch` function that sends every request. See [Timeout](#timeout). |

`traceId` is sent as the `X-Trace-ID` header on every request, so your own logs and the smritea request logs can be correlated. It must be 8-100 characters, limited to A-Z, a-z, 0-9, `.`, `_`, `:` and `-`. An invalid value throws a `TypeError` from the constructor, before any network call is made.

### Retries

The SDK retries on HTTP 429 only. Other errors are never retried.

- `maxRetries` is the number of retries after the first attempt. The default is 2.
- When the response has a `Retry-After` header, the SDK sleeps 90 % of that many seconds.
- Otherwise it sleeps `1s * 2^attempt` with ±25 % random jitter.
- A sleep never exceeds 30 seconds.
- When the retries run out, the SDK throws `SmriteaTooManyRequestsError`. Its `retryAfter` holds the `Retry-After` value of the last response, in seconds, when the header was present.

### Timeout

When you pass no `fetch`, the SDK uses the global `fetch` limited to 10 seconds in total for one HTTP exchange, from sending the request until the whole response body has been read. The value is exported as `DEFAULT_TIMEOUT_MS` (`10_000`).

- A retry after a 429 starts a new exchange with a fresh 10 second budget. The retry sleep does not count.
- There is no timeout option. For another value, pass your own `fetch` that applies it.
- A `fetch` you pass is used exactly as given. The SDK adds no timeout or signal to it.
- A timeout or a network failure throws `SmriteaError`. See [Error handling](#error-handling).

---

## Methods

All methods are async and return Promises.

### `add` — Save a document

```typescript
const result = await client.add('User prefers concise replies', {
  documentIdentifier: 'reply-style',
  metadata: { source: 'chat' },
  relativeStanding: { importance: 0.8, decay: { function: 'exponential', ratePerDay: 0.1 } },
});
console.log(result.jobId, result.status); // job_..., queued
```

Returns an `IngestionJobHandle`, see [Ingestion job handle](#ingestion-job-handle).

| Option | Default | Description |
|---|---|---|
| `documentIdentifier` | `undefined` | Your own identifier for the document |
| `metadata` | `undefined` | Plain key-value object. An array, `null` or a non-object throws `SmriteaBadRequestError` (message `metadata must be a plain object (dictionary)`, HTTP status 400, default code `INTERNAL_ERROR`) before any request is sent. |
| `relativeStanding` | `undefined` | Importance and temporal decay, see [`RelativeStanding`](#relativestanding) |

---

### `addConversation` — Save a conversation

```typescript
const result = await client.addConversation(
  [
    { actorId: 'alice', actorType: 'user', content: 'Book me a flight to Pune', eventOccurredAt: '2026-05-20T18:05:00Z' },
    { actorId: 'bot-1', actorType: 'agent', actorName: 'Travel Bot', content: 'Which day?' },
  ],
  { documentIdentifier: 'chat-42', metadata: { channel: 'support' } },
);
console.log(result.jobId, result.status); // job_..., queued
```

Returns an `IngestionJobHandle`, see [Ingestion job handle](#ingestion-job-handle).

`messages` must hold at least one message. An empty list throws `SmriteaBadRequestError` before any request is sent. `metadata` that is not a plain object throws `SmriteaBadRequestError` in the same way, as for `add`.

| `Message` field | Required | Description |
|---|---|---|
| `actorId` | yes | Speaker identifier |
| `actorType` | yes | `"user"` \| `"agent"` \| `"system"` |
| `content` | yes | What the speaker said |
| `actorName` | no | Display name of the speaker |
| `eventOccurredAt` | no | Instant when the message happened, in the form described under [Time values](#time-values), for example `2026-05-20T18:05:00Z`. Relative words such as "yesterday" resolve from it. When an extracted fact states no date of its own, this time becomes its `activeFrom`. When omitted, it defaults to the current time. |

| Option | Default | Description |
|---|---|---|
| `documentIdentifier` | `undefined` | Your own identifier for the conversation's document |
| `metadata` | `undefined` | Plain key-value object, validated as for `add` |
| `relativeStanding` | `undefined` | Importance and temporal decay, see [`RelativeStanding`](#relativestanding) |

---

### `getIngestionJob` — Read one ingestion job

```typescript
const handle = await client.add('User prefers concise replies');

// getIngestionJob reads the job once and returns at once. You poll.
let job = await client.getIngestionJob(handle.jobId);
while (job.status !== 'completed' && job.status !== 'failed') {
  await new Promise((resolve) => setTimeout(resolve, 1000));
  job = await client.getIngestionJob(handle.jobId);
}

if (job.status === 'completed' && job.result) {
  for (const memory of job.result.memories ?? []) {
    console.log(memory.id, memory.content);
  }
} else {
  console.log(job.error, job.retryable);
}
```

Reads the state of one ingestion job and returns a `PublicIngestionJobView`. It makes one request and does not wait: poll it until `status` is `completed` or `failed`. It serves the jobs of both `add` and `addConversation`.

| `PublicIngestionJobView` field | Description |
|---|---|
| `jobId` | Id of the job (`job_...`) |
| `documentId` | Id of the document the job belongs to |
| `status` | `queued`, `processing`, `completed` or `failed` |
| `result` | A `CreateMemoryResponse`, present when the job has completed: `memories` (full memories), `factsExtracted`, `skippedCount`, `updatedCount`, `explicitSkip` |
| `document` | A `DocumentView`, present when the job saved a document |
| `error` | Customer-safe error text, present when the job has failed |
| `retryable` | `true` when a failed job may be retried |

An unknown job id throws `SmriteaNotFoundError`. Errors, retries and headers are as for `get`.

---

### `search` — Semantic search

```typescript
const results = await client.search('dietary restrictions', {
  scope: { documentId: 'doc_123', sourceType: 'document' },
  limit: 5,
  method: 'deep_search',  // "quick_search" | "deep_search" | "context_aware_search"
});
results.forEach(r => console.log(r.score, r.memory?.content));
```

Results are ordered by relevance (descending). Each result is a `SearchResult`, see the [result types](#memory-type-reference). Its `memory` is a `SearchMemoryResult`, a smaller object than `Memory`: it has no `appId`, `relativeStanding`, `createdAt` or `updatedAt`.

| Search method | When to use |
|---|---|
| `quick_search` | Low-latency, keyword + vector hybrid |
| `deep_search` | Higher recall, traverses the memory graph |
| `context_aware_search` | Reranks results using conversation context |

| Option | Default | Description |
|---|---|---|
| `scope` | `undefined` | Filter by `documentId` or `sourceType`, see [`SearchScope`](#searchscope) |
| `limit` | app default | Max results to return; at most the server's `top_n_max` |
| `method` | app default | Search strategy |
| `rerankerType` | app default | Reranker override. Applies to `deep_search` only. One of `rrf_temporal`, `rrf`, `temporal`, `node_distance`, `mmr`, `cross_encoder`, `cross_encoder_temporal`. |
| `graphDepth` | `undefined` | Graph traversal depth, 1 to 5 |
| `fromTime` | `undefined` | Instant (see [Time values](#time-values)) starting a time range. Cannot be combined with `validAt`. |
| `toTime` | `undefined` | Instant ending a time range. Cannot be combined with `validAt`. |
| `validAt` | `undefined` | Instant used as the Reference time; returns memories whose Validity window contains it. Cannot be combined with `fromTime` or `toTime`. |
| `metadataFilter` | `undefined` | MongoDB-style operator filter over memory metadata. See [`metadataFilter`](#metadatafilter). |
| `speakerActorId` | `undefined` | Who is asking. Never filters results. Max 64 characters. |

#### `metadataFilter`

Supported operators: `$eq`, `$ne`, `$gt`, `$gte`, `$lt`, `$lte`, `$in`, `$nin`, `$and`, `$or`, `$not` and the wildcard `"*"`.

- Values must be a string or a number (integer or float). The server rejects booleans and nested objects.
- `$contains` is not supported. A search that uses it is rejected with HTTP 422 and code `CONTAINS_NOT_SUPPORTED`.

```typescript
await client.search('engineers', {
  metadataFilter: { $and: [{ department: 'eng' }, { level: { $gt: 3 } }] },
});
```

---

### `get` — Retrieve a memory by ID

```typescript
const memory = await client.get('mem_abc123');
console.log(memory.content, memory.createdAt);
// Throws SmriteaNotFoundError if the ID does not exist
```

---

### `delete` — Delete a memory by ID

```typescript
await client.delete('mem_abc123');
// Throws SmriteaNotFoundError if the ID does not exist
```

---

### `getAll` — List all memories

> **Not yet implemented.** `getAll()` throws an `Error` when called.
> Use `search()` with a broad query as a workaround:

```typescript
const results = await client.search('', { scope: { sourceType: 'conversation' }, limit: 20 });
```

`limit` must not exceed the server's `top_n_max` (default 20); a larger value returns a 400 error. Omit it to use the app's `top_n`.

---

## Time values

Time inputs (`eventOccurredAt`, `fromTime`, `toTime`, `validAt`) and time fields on responses (`activeFrom`, `activeTo`) use the Instant form: an RFC 3339 string in UTC with the suffix `Z` and whole seconds, for example `2026-06-01T00:00:00Z`.

- The SDK sends the time inputs as the strings you pass. It never converts them to `Date`, and it returns the response fields in the same string form. Convert with `new Date(value)` when you need a `Date`.
- A request value with a fraction of a second is truncated to whole seconds by the server, not rejected.
- A UTC offset (`+00:00` included) or any value in another form is rejected with HTTP 400 and code `INVALID_INSTANT`. The SDK throws `SmriteaBadRequestError` with `code === 'INVALID_INSTANT'`.

```typescript
import { SmriteaBadRequestError } from 'smritea-sdk';

try {
  await client.search('travel', { fromTime: '2026-06-01 10:00' });
} catch (e) {
  if (e instanceof SmriteaBadRequestError && e.code === 'INVALID_INSTANT') console.log('Use the Instant form');
}
```

## Error handling

```typescript
import {
  SmriteaBadRequestError,
  SmriteaUnauthorizedError,
  SmriteaPaymentRequiredError,
  SmriteaForbiddenError,
  SmriteaNotFoundError,
  SmriteaConflictError,
  SmriteaUnprocessableError,
  SmriteaTooManyRequestsError,
  SmriteaDeserializationError,
  SmriteaError,
} from 'smritea-sdk';

try {
  await client.delete('mem_unknown');
} catch (e) {
  if (e instanceof SmriteaNotFoundError) console.log('Memory not found');
  if (e instanceof SmriteaTooManyRequestsError) console.log(`Retry after ${e.retryAfter}s`);
  if (e instanceof SmriteaUnauthorizedError) console.log('Invalid API key');
  if (e instanceof SmriteaPaymentRequiredError) console.log('Plan quota exceeded');
}
```

Every error class extends `SmriteaError` and has these fields:

| Field | Type | Description |
|---|---|---|
| `message` | `string` | The server's `message` when the response body has one, otherwise a fallback text. |
| `httpStatus` | `number?` | The HTTP status code. `undefined` for a timeout or network failure. |
| `code` | `string` | The server's stable error code, for example `MEMORY_NOT_FOUND`. `'INTERNAL_ERROR'` when none is available. |
| `body` | `unknown` | The full parsed response body, when it was JSON. |
| `retryable` | `boolean` | `true` when the server marked the error retryable. Always `true` on `SmriteaTooManyRequestsError`. Otherwise `false` when the server did not say. |
| `requestId` | `string?` | See below. |
| `retryAfter` | `number?` | Only on `SmriteaTooManyRequestsError`. The `Retry-After` header value in seconds, when present. |

Every `SmriteaError` and its subclasses expose `requestId`, the server's request ID for the failed call. It is taken from the response body's `request_id` field when that is a non-empty string, otherwise from the `X-Request-ID` response header. It is `undefined` when neither is present:

```typescript
import { SmriteaError } from 'smritea-sdk';

try {
  await client.add('Alice prefers morning meetings');
} catch (e) {
  if (e instanceof SmriteaError) console.log(e.requestId);
}
```

| Exception | HTTP | When |
|---|---|---|
| `SmriteaBadRequestError` | 400 | Invalid request parameters. A malformed time value is code `INVALID_INSTANT` (see [Time values](#time-values)). Also thrown by the SDK, before any request, for an empty `messages` list or `metadata` that is not a plain object. |
| `SmriteaUnauthorizedError` | 401 | Invalid or missing API key |
| `SmriteaPaymentRequiredError` | 402 | Organisation quota exceeded |
| `SmriteaForbiddenError` | 403 | Access denied |
| `SmriteaNotFoundError` | 404 | Memory ID does not exist |
| `SmriteaConflictError` | 409 | Resource conflict. Also a duplicate create of a document that has no job: code `DUPLICATE_DOCUMENT`. |
| `SmriteaUnprocessableError` | 422 | Unprocessable entity |
| `SmriteaTooManyRequestsError` | 429 | Rate limit hit and the retries ran out. Check `.retryAfter`. See [Retries](#retries). |
| `SmriteaDeserializationError` | none | Exported for a response that cannot be deserialized. The SDK does not throw it today. |
| `SmriteaError` | other | Any other status, for example 5xx. Also a timeout or a network failure: then `message` is `String(err)` of the underlying error, `httpStatus` is `undefined` and `code` is `'INTERNAL_ERROR'`. |

---

## SearchScope

`SearchScope` is the `scope` filter passed to `search`. Every field is optional.

| Field | Type | Description |
|---|---|---|
| `documentId` | `string` | Return only memories of this document. A `doc_...` id or your own document identifier. Max 255 characters. |
| `sourceType` | `"conversation"` \| `"document"` \| `"api"` | Return only memories created this way. |

## RelativeStanding

`RelativeStanding` sets how a memory ranks and how its relevance decays over time. It is passed as `relativeStanding` to `add` and `addConversation`. Every field is optional.

```typescript
await client.add('Alice moved to Berlin', {
  relativeStanding: {
    importance: 0.8,
    decay: { function: 'exponential', ratePerDay: 0.05 },
  },
});
```

| Field | Type | Description |
|---|---|---|
| `importance` | `number` | 0.0–1.0 (default 1.0). Higher ranks higher in search. |
| `decay` | `Decay` | Temporal decay. Omit to use the app decay. |

`Decay` is a union on `function`, so TypeScript rejects a missing parameter or a parameter that belongs to another function. Its `function` decides which parameter is set:

| `decay.function` | Parameter (required) | Must be | Weight at age `ageDays` |
|---|---|---|---|
| `'none'` | none | — | no decay |
| `'exponential'` | `ratePerDay` | greater than 0 | `e^(-ratePerDay * ageDays)` |
| `'linear'` | `zeroAfterDays` | greater than 0 | `max(0, 1 - ageDays / zeroAfterDays)` |
| `'gaussian'` | `scaleDays` | greater than 0 | `e^(-(ageDays / scaleDays)^2)` |

An invalid decay object (unknown `function`, missing, non-finite or non-positive own parameter, or a foreign parameter) is rejected with a `TypeError` before any request is sent.

## `Memory` type reference

All fields use `camelCase`. Every field of every result type below is optional in the generated types, so check for `undefined` before use.

### Memory

Returned by `get`.

| Field | Type | Description |
|---|---|---|
| `id` | `string?` | Memory ID (`mem_...`) |
| `appId` | `string?` | App this memory belongs to |
| `content` | `string?` | Memory text |
| `scope` | `object?` | `actorId`, `actorType` and `actorName` of the speaker of this memory, plus `documentId`, `chunkId` and `sourceType`. |
| `metadata` | `object?` | Arbitrary key-value pairs |
| `relativeStanding` | `object?` | Importance and temporal decay configuration, see [`RelativeStanding`](#relativestanding). |
| `activeFrom` | `string?` | Instant (see [Time values](#time-values)) when the memory becomes valid |
| `activeTo` | `string?` | Instant when the memory expires |
| `createdAt` | `string?` | Creation time, Instant millis text such as `2026-06-01T10:20:30.123Z` |
| `updatedAt` | `string?` | Last update time, same form as `createdAt` |

### SearchResult

Returned by `search`, as a list.

| Field | Type | Description |
|---|---|---|
| `score` | `number?` | Relevance score, 0.0–1.0 |
| `memory` | `SearchMemoryResult?` | The matching memory, see below |

`SearchMemoryResult` has only these fields:

| Field | Type | Description |
|---|---|---|
| `id` | `string?` | Memory ID (`mem_...`) |
| `content` | `string?` | Memory text |
| `scope` | `object?` | Same as the `Memory` `scope`: `actorId`, `actorType`, `actorName`, `documentId`, `chunkId` and `sourceType`. |
| `metadata` | `object?` | Arbitrary key-value pairs |
| `activeFrom` | `string?` | Instant when the memory becomes valid |
| `activeTo` | `string?` | Instant when the memory expires |

### Ingestion job handle

Returned by `add` and `addConversation`. The server answers with HTTP 202: the content is queued, not yet stored. The response holds no memories.

A new document makes its own job. A duplicate create makes no job. It returns the handle of the latest job of that document, with the status of that job. When the document has no job, the call throws `SmriteaConflictError` with code `DUPLICATE_DOCUMENT`.

| Field | Type | Description |
|---|---|---|
| `jobId` | `string` | Id of the ingestion job (`job_...`). A new document gets its own job. It is not a document id. |
| `status` | `string` | Job status. `queued` for a new document. For a duplicate, the status of its latest job. |

The outcome of the extraction is stored on the job. Read it with [`getIngestionJob`](#getingestionjob--read-one-ingestion-job). When the job has completed, its view holds a `result` with `memories`, `factsExtracted`, `skippedCount`, `updatedCount` and `explicitSkip`, and a `document` when the job saved one. `result` is absent until the job has completed.
