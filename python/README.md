---
type: Overview
title: smritea SDK — Python
status: stable
tags:
- readme
stale_after: 2026-12-31
generated:
  by: Tushar Dwivedi
  at: 2026-08-25T00:00:00Z
---

# smritea SDK — Python


| Section | What it covers |
|---------|----------------|
| [Installation](#installation) | Requires Python 3.9+. |
| [Get your API key](#get-your-api-key) | Sign up at smritea.ai — free account, no credit card required |
| [Quickstart](#quickstart) | Quickstart |
| [Constructor](#constructor) | Constructor |
| [Methods](#methods) | Methods |
| [Input types](#input-types) | `Message`, `SearchScope`, `RelativeStanding` and `Decay` |
| [Instant strings](#instant-strings) | The text form of every time field |
| [Error handling](#error-handling) | Error handling |
| [`Memory` type reference](#memory-type-reference) | Memory type reference |

Python SDK for the [smritea](https://smritea.ai) AI memory system.

**[Get a free API key →](https://smritea.ai)**

---

## Installation

```bash
pip install smritea-sdk
```

Requires Python 3.9+.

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

```python
import os
from smritea import Message, SmriteaClient

client = SmriteaClient(
    api_key=os.environ["SMRITEA_API_KEY"],
    app_id=os.environ["SMRITEA_APP_ID"],
)

# Store a document
client.add("Alice is a vegetarian and loves hiking")

# Store a conversation
client.add_conversation(
    [
        Message(actor_id="alice", actor_type="user", content="I switched to a vegan diet last week"),
        Message(actor_id="bot-1", actor_type="agent", content="Noted, I will suggest vegan recipes"),
    ]
)

# Retrieve it later in a different session
results = client.search("What are Alice's food preferences?")
for r in results:
    if r.memory:
        print(f"{r.score:.2f}  {r.memory.content}")
```

---

## Constructor

```python
from smritea import SmriteaClient

client = SmriteaClient(
    api_key="smrt_<prefix>_<secret>",    # required
    app_id="app_...",                    # required
    base_url="https://api-us.smritea.ai",  # optional, default shown
    max_retries=2,                       # optional, default 2; 0 disables retry
    trace_id="checkout-flow-7f3a9c",     # optional, default None
)
```

| Parameter | Default | Description |
|---|---|---|
| `api_key` | required | Your API key (format `smrt_<prefix>_<secret>`) |
| `app_id` | required | The app ID used for all memory operations |
| `base_url` | `https://api-us.smritea.ai` | Override the API base URL |
| `max_retries` | `2` | Automatic retries on HTTP 429. Uses the `Retry-After` header when present, otherwise exponential backoff with jitter (capped at 30 s). `0` disables retry. |
| `trace_id` | `None` | Trace ID sent as the `X-Trace-ID` header on every request. Must be 8-100 characters of `A-Z`, `a-z`, `0-9`, `.`, `_`, `:` or `-`. An invalid value raises `ValueError` at construction. When omitted, the server assigns one. |
| `http_client` | `None` | A `urllib3.PoolManager` (or a subclass such as `ProxyManager`) that sends every request. Use it to set your own proxy, TLS, timeout or pool settings. The client does not close it. When omitted, the SDK builds its own. |

Pass `trace_id` to tie the SDK's requests to a trace in your own system, for example one per user
session or workflow run:

```python
import os
from smritea import SmriteaClient

client = SmriteaClient(
    api_key=os.environ["SMRITEA_API_KEY"],
    app_id=os.environ["SMRITEA_APP_ID"],
    trace_id="checkout-flow-7f3a9c",
)
```

---

## Methods

### `add` — Store a document

```python
from smritea import Decay, RelativeStanding

result = client.add(
    "Meeting notes: the team agreed to ship the beta on Friday.",
    document_identifier="notes-2026-05-20",  # optional
    metadata={"source": "wiki"},              # optional
    relative_standing=RelativeStanding(       # optional
        importance=0.8,
        decay=Decay(function="exponential", rate_per_day=0.05),
    ),
)
print(result.job_id)  # job_...
print(result.status)  # queued
```

The service answers with HTTP 202 and returns an `IngestionJobHandle` (`job_id`, `status`). The
memories are created asynchronously, so the response holds none. A new document makes its own
ingestion job with its own `job_id`, which is not a document id. A new job has the status `queued`.

A duplicate create makes no job. The document is already ingested, so the call returns the handle of
its latest job, with the status of that job. When the document has no job, the call raises
`SmriteaConflictError`. See [Error handling](#error-handling).

To read the outcome, pass `job_id` to [`get_ingestion_job`](#get_ingestion_job--read-an-ingestion-job).

| Parameter | Default | Description |
|---|---|---|
| `content` | required | Document text |
| `document_identifier` | `None` | Your own identifier for the document. When omitted, the service generates one. |
| `metadata` | `None` | Arbitrary key-value dict; values must be strings, integers or floats |
| `relative_standing` | `None` | `RelativeStanding` object with `importance` and `decay`. See [Input types](#input-types). |

---

### `add_conversation` — Store a conversation

```python
from smritea import Message

result = client.add_conversation(
    [
        Message(
            actor_id="alice",                      # required, 1-64 characters
            actor_type="user",                     # required: "user" | "agent" | "system"
            content="I moved to Berlin last month",  # required
            actor_name="Alice Smith",              # optional
            event_occurred_at="2026-05-20T18:05:00Z",  # optional, RFC 3339
        ),
        Message(actor_id="bot-1", actor_type="agent", content="Welcome to Berlin!"),
    ],
    document_identifier="chat-42",  # optional
    metadata={"channel": "chat"},   # optional
)
print(result.job_id)  # job_...
print(result.status)  # queued
```

Like `add`, it answers with HTTP 202 and returns an `IngestionJobHandle` (`job_id`, `status`). A new
document makes its own ingestion job. A duplicate create returns the latest job of the document, or
raises `SmriteaConflictError` when the document has no job. The response holds no memories. Read the
outcome with [`get_ingestion_job`](#get_ingestion_job--read-an-ingestion-job).

| Parameter | Default | Description |
|---|---|---|
| `messages` | required | Non-empty list of `Message` objects, in conversation order. An empty list raises `SmriteaBadRequestError` before any request is sent. See [Input types](#input-types). |
| `document_identifier` | `None` | Your own identifier for the conversation's document |
| `metadata` | `None` | Arbitrary key-value dict; values must be strings, integers or floats |
| `relative_standing` | `None` | `RelativeStanding` object with `importance` and `decay`. See [Input types](#input-types). |

The time of each message is set per message, with `Message.event_occurred_at` (see
[Instant strings](#instant-strings)). Relative words such as "yesterday" resolve from it. A fact with
no date of its own gets it as `active_from`. When it is omitted, relative words resolve from the
server's current time and `active_from` stays empty for such a fact.

---

### `get_ingestion_job` — Read an ingestion job

```python
import time

handle = client.add("Meeting notes: the team agreed to ship the beta on Friday.")

# get_ingestion_job reads the job once and returns at once. You poll.
view = client.get_ingestion_job(handle.job_id)
while view.status not in ("completed", "failed"):
    time.sleep(1)
    view = client.get_ingestion_job(handle.job_id)

if view.status == "completed" and view.result is not None:
    for memory in view.result.memories or []:
        print(memory.id, memory.content)
else:
    print(view.error, view.retryable)
```

It takes the `job_id` of the handle that `add` or `add_conversation` returned, and returns a
`PublicIngestionJobView`. One method reads the jobs of both calls. It never waits: each call returns
the state of the job at that moment, and you decide how often to poll and when to stop.

| Field | Type | Description |
|---|---|---|
| `job_id` | str | The job id (`job_...`) |
| `document_id` | str | The id of the saved document (`doc_...`) |
| `status` | `IngestionJobStatus` | `queued`, `processing`, `completed` or `failed` |
| `error` | str \| None | A customer-safe failure message. Set only when `status` is `failed`. |
| `retryable` | bool \| None | Whether sending the same request again can succeed. Set only when `status` is `failed`. |
| `result` | object \| None | Set only when `status` is `completed`: `memories` (each with its full content), `explicit_skip`, `facts_extracted`, `skipped_count` and `updated_count`. |
| `document` | object \| None | The saved document: `document_id`, `document_identifier`, `kind`, `state`, `content_omitted` and `storage_url`. |

Raises `SmriteaNotFoundError` if no job with this id exists. The call follows the same app id, API
key, retry, timeout and error rules as `get`.

---

### `search` — Semantic search

```python
from smritea import SearchScope

results = client.search(
    "dietary restrictions",
    scope=SearchScope(source_type="conversation"),
    limit=5,
)
for r in results:
    if r.memory:
        print(r.score, r.memory.content)
```

Results are ordered by relevance (descending). Each result exposes `score` (0.0–1.0) and a `memory` object holding the `Memory` fields.

| Parameter | Default | Description |
|---|---|---|
| `query` | required | Search text |
| `scope` | `None` | `SearchScope` object that restricts results to one document (`document_id`) or one source type (`source_type`). See [Input types](#input-types). |
| `speaker_actor_id` | `None` | Identifies who is asking. It never filters results; it is used for query augmentation and audit. Max 64 characters. |
| `limit` | app default | Number of results. Must not exceed the server's `top_n_max` (default 20). Omit to use the app's `top_n`. |
| `graph_depth` | `None` | Graph traversal depth override, 1–5 |
| `from_time` | `None` | Instant string, start of a Time filter. Returns memories whose Validity window overlaps `[from_time, infinity)`. Can be used alone. With `to_time`, the range is `[from_time, to_time]`. Cannot be combined with `valid_at`. See [Instant strings](#instant-strings). |
| `to_time` | `None` | Instant string, end of a Time filter (inclusive). Returns memories whose Validity window overlaps `(-infinity, to_time]`. Can be used alone. Cannot be combined with `valid_at`. See [Instant strings](#instant-strings). |
| `valid_at` | `None` | Instant string, the Reference time. Returns memories whose Validity window covers this Instant. Cannot be combined with `from_time` or `to_time`. See [Instant strings](#instant-strings). |
| `method` | app default | Search method override: `"quick_search"`, `"deep_search"` or `"context_aware_search"`. |
| `reranker_type` | app default | Reranker override: `"rrf_temporal"`, `"rrf"`, `"temporal"`, `"node_distance"`, `"mmr"`, `"cross_encoder"` or `"cross_encoder_temporal"`. Applies only to `deep_search`. |
| `metadata_filter` | `None` | MongoDB-style operator filter on memory metadata. Supports `$eq`, `$ne`, `$gt`, `$gte`, `$lt`, `$lte`, `$in`, `$nin`, `$and`, `$or`, `$not` and the wildcard `"*"`. Values must be strings, integers or floats. `$contains` is not supported. Example: `{"level": {"$gte": 4}}`. |

---

### `get` — Retrieve a memory by ID

```python
memory = client.get("mem_abc123")
print(memory.content, memory.created_at)
# Raises SmriteaNotFoundError if the ID does not exist
```

---

### `delete` — Delete a memory by ID

```python
client.delete("mem_abc123")
# Raises SmriteaNotFoundError if the ID does not exist
```

---

### `get_all` — List all memories

> **Not yet implemented.** Raises `NotImplementedError`.
> Use `search()` with a broad query as a workaround:

```python
results = client.search("", limit=20)
```

`limit` must not exceed the server's `top_n_max` (default 20); a larger value returns a 400 error. Omit it to use the app's `top_n`.

---

## Input types

Import them from `smritea`, for example `from smritea import Message, SearchScope`.

**`Message`** — one message of a conversation, passed in the list given to `add_conversation()`.

| Field | Type | Description |
|---|---|---|
| `actor_id` | str | Required. Speaker identifier, 1–64 characters. |
| `actor_type` | str | Required. `"user"` \| `"agent"` \| `"system"`. |
| `content` | str | Required. Message text. |
| `actor_name` | str \| None | Display name of the speaker, max 255 characters. |
| `event_occurred_at` | str \| None | Instant string (see [Instant strings](#instant-strings)), for example `2026-05-20T18:05:00Z`, of when the message happened. Used to resolve relative expressions such as "yesterday". Defaults to now. |

**`SearchScope`** — filters passed as `scope=` to `search()`. Every field is optional.

| Field | Type | Description |
|---|---|---|
| `document_id` | str \| None | Restrict results to the memories of one document. A `doc_...` id or your own document identifier. Max 255 characters. |
| `source_type` | str \| None | `"conversation"` \| `"document"` \| `"api"`. Restrict results by how the memories were created. |

**`RelativeStanding`** — importance and temporal decay of the stored content, passed as `relative_standing=` to `add()` and `add_conversation()`. Every field is optional.

| Field | Type | Description |
|---|---|---|
| `importance` | float \| None | 0.0–1.0. Higher ranks higher in search. Server default: 1.0. |
| `decay` | `Decay` \| None | How the relevance of the content fades with age. When omitted, the app decay applies, else the system decay. |

```python
from smritea import Decay, RelativeStanding

client.add(
    "The Q3 launch is on 2026-09-01",
    relative_standing=RelativeStanding(
        importance=0.8,
        decay=Decay(function="exponential", rate_per_day=0.05),
    ),
)
```

**`Decay`** — holds the curve shape and exactly the one parameter that belongs to it. Every other
parameter must stay `None`, and the parameter must be greater than 0.

| `function` | Parameter to set | Weight at age `age_days` |
|---|---|---|
| `"none"` | none | no decay |
| `"exponential"` | `rate_per_day` (> 0) | `e^(-rate_per_day * age_days)` |
| `"linear"` | `zero_after_days` (> 0) | `max(0, 1 - age_days / zero_after_days)` |
| `"gaussian"` | `scale_days` (> 0) | `e^(-(age_days / scale_days)^2)` |

A missing parameter, a parameter of another function, or a value that is not greater than 0 raises
`pydantic.ValidationError` (a `ValueError`) when you build the `Decay`, before any request is sent.

---

## Instant strings

Every time field the SDK sends or returns (`event_occurred_at`, `from_time`, `to_time`, `valid_at`,
and the `active_from` and `active_to` fields of a `Memory` or `SearchResult`) is a `str` holding an
Instant: RFC 3339, UTC, suffix `Z`, whole seconds, for example `2026-06-01T00:00:00Z`.

- The SDK never converts these strings to `datetime`; it sends and returns the text unchanged.
  Format a `datetime` yourself, for example `dt.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")`.
- A request fraction of a second (`2026-06-01T00:00:00.789Z`) is truncated, not rejected.
- A UTC offset (`+00:00` included) or any other malformed value is rejected with `SmriteaBadRequestError` (HTTP 400, `code`
  `INVALID_INSTANT`).
- A `None` `active_from` is a Timeless start; a `None` `active_to` means the memory is still valid.

---

## Error handling

```python
from smritea import (
    SearchScope,
    SmriteaClient,
    SmriteaUnauthorizedError,
    SmriteaNotFoundError,
    SmriteaTooManyRequestsError,
    SmriteaPaymentRequiredError,
    SmriteaBadRequestError,
    SmriteaError,
)

try:
    results = client.search("preferences", scope=SearchScope(source_type="conversation"))
except SmriteaUnauthorizedError:
    print("Check your API key")
except SmriteaTooManyRequestsError as e:
    print(f"Rate limited — retry after {e.retry_after}s")
except SmriteaPaymentRequiredError:
    print("Plan quota exceeded")
except SmriteaError as e:
    print(f"Unexpected error: {e}")
```

| Exception | HTTP | When |
|---|---|---|
| `SmriteaBadRequestError` | 400 | Invalid request parameters, including a malformed Instant string (`code` `INVALID_INSTANT`) |
| `SmriteaUnauthorizedError` | 401 | Invalid or missing API key |
| `SmriteaPaymentRequiredError` | 402 | Organisation quota exceeded |
| `SmriteaForbiddenError` | 403 | Caller is not permitted to perform this action |
| `SmriteaNotFoundError` | 404 | Memory ID or ingestion job ID does not exist |
| `SmriteaConflictError` | 409 | Request conflicts with the current state of the resource. Also a duplicate create of a document that has no job (`code` `DUPLICATE_DOCUMENT`) |
| `SmriteaUnprocessableError` | 422 | Request was well-formed but semantically invalid |
| `SmriteaTooManyRequestsError` | 429 | Rate limit hit — check `.retry_after` |
| `SmriteaDeserializationError` | none | The response body could not be deserialized, usually because of an unexpected response format or a malformed body from the server |
| `SmriteaError` | other | Unexpected server error |

Every exception carries `message`, `http_status`, `code` (the server's stable machine-readable wire
code), `retryable` (`True` when the server marked the error safe to retry), the full parsed response
`body`, and `request_id`.

`request_id` is the server's request ID for the failed call, taken from the response body's
`request_id` field or, if that is absent, the `X-Request-ID` response header. It is `None` when the
server sent neither. Include it when you contact support about a failed request:

```python
from smritea import SmriteaError

try:
    client.get("mem_abc123")
except SmriteaError as e:
    print(e.request_id)
```

---

## `Memory` type reference

| Field | Type | Description |
|---|---|---|
| `id` | str | Memory ID (`mem_...`) |
| `app_id` | str | App this memory belongs to |
| `content` | str | Memory text |
| `scope` | object \| None | Origin of the memory: `actor_id`, `actor_type` and `actor_name` of its speaker, plus `document_id`, `chunk_id` and `source_type`. |
| `metadata` | dict \| None | Arbitrary key-value pairs |
| `relative_standing` | object \| None | Importance and temporal decay configuration. See [Input types](#input-types). |
| `active_from` | str \| None | Instant string: start of the Validity window; `None` is a Timeless start. See [Instant strings](#instant-strings). |
| `active_to` | str \| None | Instant string: end of the Validity window; `None` means still valid. |
| `created_at` | str | Creation time, Instant millis text such as `2026-06-01T10:20:30.123Z` |
| `updated_at` | str | Last update time, same form as `created_at` |
