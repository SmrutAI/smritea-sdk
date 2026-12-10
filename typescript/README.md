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
| [Installation](#installation) | Requires Node.js 18+. Ships as ESM + CJS with bundled type declarations. |
| [Get your API key](#get-your-api-key) | Sign up at smritea.ai — free account, no credit card required |
| [Quickstart](#quickstart) | Quickstart |
| [Constructor](#constructor) | Constructor |
| [Methods](#methods) | All methods are async and return Promises. |
| [Error handling](#error-handling) | Error handling |
| [`Memory` type reference](#memory-type-reference) | All fields use camelCase. |

TypeScript SDK for the [smritea](https://smritea.ai) AI memory system.

**[Get a free API key →](https://smritea.ai)**

---

## Installation

```bash
npm install smritea-sdk
```

Requires Node.js 18+. Ships as ESM + CJS with bundled type declarations.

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

// Store something about a user
const created = await client.add('Alice is a vegetarian and loves hiking', {
  scope: { actorId: 'alice', actorType: 'user' },
});
console.log(created.memories?.[0]?.id); // mem_...

// Retrieve it later in a different session
const results = await client.search("What are Alice's food preferences?", {
  scope: { actorId: 'alice', actorType: 'user' },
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
  baseUrl: 'https://api-us.smritea.ai',      // optional, default shown
  maxRetries: 2,                          // optional, default 2; 0 disables retry
  traceId: 'checkout-flow-2026',          // optional, see below
});
```

`traceId` is sent as the `X-Trace-ID` header on every request, so your own logs and the smritea request logs can be correlated. It must be 8-100 characters, limited to A-Z, a-z, 0-9, `.`, `_`, `:` and `-`. An invalid value throws a `TypeError` from the constructor, before any network call is made.

`fetch` (optional) is the `fetch` function that sends every request: pass your own for an HTTP agent, proxy, timeout or instrumentation. The default is the global `fetch`.

---

## Methods

All methods are async and return Promises.

### `add` — Store a memory

```typescript
const result = await client.add('User prefers concise replies', {
  scope: {
    actorId: 'alice',
    actorType: 'user',
    conversationId: 'conv_123',
  },
  metadata: { source: 'chat' },
});
console.log(result.memories?.[0]?.id); // mem_...
```

| Option | Default | Description |
|---|---|---|
| `scope.actorId` | `undefined` | Actor ID |
| `scope.actorType` | `undefined` | `"user"` \| `"agent"` \| `"system"` |
| `scope.actorName` | `undefined` | Display name |
| `scope.conversationId` | `undefined` | Conversation context |
| `scope.sourceType` | `undefined` | `"conversation"` \| `"document"` \| `"api"` |
| `scope.participantIds` | `undefined` | Participants in the conversation |
| `metadata` | `undefined` | Arbitrary key-value object |
| `eventOccurredAt` | `undefined` | Instant when the content happened, in the form described under [Time values](#time-values), for example `2026-05-20T18:05:00Z`. Relative words such as "yesterday" resolve from it. A fact with no date of its own gets it as `activeFrom`. When omitted, relative words resolve from the server's current time and `activeFrom` stays empty for such a fact. |
| `relativeStanding` | `undefined` | `{ importance?, decay? }`; see [Relative standing](#relative-standing). |

#### Relative standing

`relativeStanding` sets how a memory ranks. `importance` is 0.0 to 1.0 (default 1.0). `decay` is the temporal decay, and its `function` decides which parameter is set:

```typescript
await client.add('Alice moved to Berlin', {
  relativeStanding: {
    importance: 0.8,
    decay: { function: 'exponential', ratePerDay: 0.05 },
  },
});
```

| `decay.function` | Parameter (required) | Must be | Weight at age `ageDays` |
|---|---|---|---|
| `'none'` | none | — | no decay |
| `'exponential'` | `ratePerDay` | greater than 0 | `e^(-ratePerDay * ageDays)` |
| `'linear'` | `zeroAfterDays` | greater than 0 | `max(0, 1 - ageDays / zeroAfterDays)` |
| `'gaussian'` | `scaleDays` | greater than 0 | `e^(-(ageDays / scaleDays)^2)` |

The `Decay` type is a union on `function`, so TypeScript rejects a missing parameter or a parameter that belongs to another function. Omit `decay` to use the app decay. An invalid decay object (unknown `function`, missing, non-finite or non-positive own parameter, or a foreign parameter) is rejected with a `TypeError` before any request is sent.

---

### `search` — Semantic search

```typescript
const results = await client.search('dietary restrictions', {
  scope: { actorId: 'alice', actorType: 'user' },
  limit: 5,
  method: 'deep_search',  // "quick_search" | "deep_search" | "context_aware_search"
});
results.forEach(r => console.log(r.score, r.memory?.content));
```

Results are ordered by relevance (descending). Each result exposes `score` (0.0–1.0) and a `memory` object holding the `Memory` fields.

| Search method | When to use |
|---|---|
| `quick_search` | Low-latency, keyword + vector hybrid |
| `deep_search` | Higher recall, traverses the memory graph |
| `context_aware_search` | Reranks results using conversation context |

| Option | Default | Description |
|---|---|---|
| `scope` | `undefined` | Filter by `actorId`, `actorType`, `conversationId`, `sourceType` or `participantIds` |
| `limit` | app default | Max results to return; at most the server's `top_n_max` |
| `method` | app default | Search strategy |
| `rerankerType` | app default | Applies to `deep_search` only |
| `graphDepth` | `undefined` | Graph traversal depth, 1 to 5 |
| `fromTime` | `undefined` | Instant (see [Time values](#time-values)) starting a time range. Cannot be combined with `validAt`. |
| `toTime` | `undefined` | Instant ending a time range. Cannot be combined with `validAt`. |
| `validAt` | `undefined` | Instant used as the Reference time; returns memories whose Validity window contains it. Cannot be combined with `fromTime` or `toTime`. |
| `metadataFilter` | `undefined` | Operator filter over memory metadata |
| `speakerActorId` | `undefined` | Who is asking. Never filters results. |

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
const results = await client.search('', { scope: { actorId: 'alice', actorType: 'user' }, limit: 20 });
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

Every `SmriteaError` and its subclasses expose `requestId`, the server's request ID for the failed call. It is taken from the response body's `request_id` field when that is a non-empty string, otherwise from the `X-Request-ID` response header. It is `undefined` when neither is present:

```typescript
import { SmriteaError } from 'smritea-sdk';

try {
  await client.add('Alice prefers morning meetings', { scope: { actorId: 'alice', actorType: 'user' } });
} catch (e) {
  if (e instanceof SmriteaError) console.log(e.requestId);
}
```

| Exception | HTTP | When |
|---|---|---|
| `SmriteaBadRequestError` | 400 | Invalid request parameters. A malformed time value is code `INVALID_INSTANT` (see [Time values](#time-values)). |
| `SmriteaUnauthorizedError` | 401 | Invalid or missing API key |
| `SmriteaPaymentRequiredError` | 402 | Organisation quota exceeded |
| `SmriteaForbiddenError` | 403 | Access denied |
| `SmriteaNotFoundError` | 404 | Memory ID does not exist |
| `SmriteaConflictError` | 409 | Resource conflict |
| `SmriteaUnprocessableError` | 422 | Unprocessable entity |
| `SmriteaTooManyRequestsError` | 429 | Rate limit hit — check `.retryAfter` |
| `SmriteaError` | other | Unexpected server error |

---

## MemoryScope

`MemoryScope` groups the actor and conversation context passed as `scope` to `add` and `search`.
Every field is optional.

| Field | Type | Description |
|---|---|---|
| `actorId` | `string` | Actor identifier, max 64 characters. Set together with `actorType`. |
| `actorType` | `"user"` \| `"agent"` \| `"system"` | Actor role. Set together with `actorId`. |
| `actorName` | `string` | Display name, max 255 characters. |
| `conversationId` | `string` | Conversation thread, max 64 characters. Cannot be combined with `participantIds`. |
| `sourceType` | `"conversation"` \| `"document"` \| `"api"` | Origin of the memory. |
| `participantIds` | `string[]` | Finds memories from conversations in which all listed actors took part. Each ID is 1–64 characters. Cannot be combined with `conversationId`. Used by `search`. |

## `Memory` type reference

All fields use `camelCase`.

| Field | Type | Description |
|---|---|---|
| `id` | `string` | Memory ID (`mem_...`) |
| `appId` | `string` | App this memory belongs to |
| `content` | `string` | Memory text |
| `scope` | `MemoryScope?` | Actor and conversation context. Its parameters are listed in the [scope parameters table](#memoryscope). |
| `metadata` | `object?` | Arbitrary key-value pairs |
| `relativeStanding` | `RelativeStanding?` | Importance and temporal decay; see [Relative standing](#relative-standing). |
| `activeFrom` | `string` | Instant (see [Time values](#time-values)) when the memory becomes valid |
| `activeTo` | `string?` | Instant when the memory expires |
| `createdAt` | `string` | Creation time, Instant millis text such as `2026-06-01T10:20:30.123Z` |
| `updatedAt` | `string` | Last update time, same form as `createdAt` |
