---
type: Overview
title: smritea SDK
status: stable
tags:
- readme
stale_after: 2027-04-15
generated:
  by: Claude (flow:docsmith-doc-author)
  at: 2026-10-17T11:17:22Z
---

# smritea SDK

Give your AI apps a long-term memory. Store what users tell you, search it back when relevant, and build personalized
experiences — without managing vector databases yourself.

**[Get a free API key →](https://smritea.ai)**

---

## Packages

| Language             | Package                                               | Docs                                         |
|----------------------|-------------------------------------------------------|----------------------------------------------|
| Python               | `pip install smritea-sdk`                             | [python/README.md](python/README.md)         |
| TypeScript / Node.js | `npm install smritea-sdk`                             | [typescript/README.md](typescript/README.md) |
| Go                   | `go get github.com/SmrutAI/smritea-sdk/go`            | [go/README.md](go/README.md)                 |
| Java                 | `ai.smritea:smritea-sdk` (Maven Central)              | [java/README.md](java/README.md)             |
| C#                   | `dotnet add package Smritea.Sdk`                      | [csharp/README.md](csharp/README.md)         |

---

## Get your API key

1. Sign up at **[smritea.ai](https://smritea.ai)** — free tier available
2. Create an app in the dashboard and copy your API key (`smrt_<prefix>_<secret>`) and App ID (`app_...`)
3. Export them as environment variables:

```bash
export SMRITEA_API_KEY="smrt_<prefix>_<secret>"
export SMRITEA_APP_ID="app_..."
```

---

## Quickstart

**Python**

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

**TypeScript**

```typescript
import { SmriteaClient } from 'smritea-sdk';

const client = new SmriteaClient({
  apiKey: process.env.SMRITEA_API_KEY!,
  appId: process.env.SMRITEA_APP_ID!,
});

// Save a document
const saved = await client.add('Alice is a vegetarian and loves hiking', {
  documentIdentifier: 'alice-profile',
});
console.log(saved.jobId, saved.status); // job_... queued

// Save a conversation
const created = await client.addConversation([
  { actorId: 'alice', actorType: 'user', content: 'I am a vegetarian and I love hiking' },
  { actorId: 'bot-1', actorType: 'agent', content: 'Noted, I will suggest vegetarian trail snacks' },
]);
console.log(created.jobId, created.status); // job_... queued

// Retrieve it later in a different session
const results = await client.search("What are Alice's food preferences?", {
  scope: { sourceType: 'conversation' },
});
for (const r of results) {
  console.log(r.score?.toFixed(2), r.memory?.content);
}
```

**Go**

```go
package main

import (
    "context"
    "fmt"
    "os"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func main() {
    client := smritea.NewClient(smritea.ClientConfig{
        APIKey: os.Getenv("SMRITEA_API_KEY"),
        AppID:  os.Getenv("SMRITEA_APP_ID"),
    })

    ctx := context.Background()

    // Store a conversation
    client.AddConversation(ctx, []*smritea.Message{
        smritea.NewMessage("alice", "user", "I am a vegetarian and I love hiking"),
        smritea.NewMessage("assistant", "agent", "Noted, I will remember that"),
    }, nil)

    // Or store a document
    client.Add(ctx, "Alice is a vegetarian and loves hiking", nil)

    // Retrieve it later
    results, _ := client.Search(ctx, "What are Alice's food preferences?", nil)
    for _, r := range results {
        fmt.Printf("%v  %v\n", r.Score, r.Memory.Content)
    }
}
```

**Java**

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk._internal.autogen.model.IngestionJobHandle;
import ai.smritea.sdk.model.Message;
import ai.smritea.sdk.model.SearchResult;
import java.util.List;

public class Quickstart {
    public static void main(String[] args) {
        SmriteaClient client = new SmriteaClient(
            System.getenv("SMRITEA_API_KEY"),
            System.getenv("SMRITEA_APP_ID")
        );

        // Store a document
        IngestionJobHandle document = client.add("Alice is a vegetarian and loves hiking", null);
        System.out.println(document.getJobId() + " " + document.getStatus()); // job_... queued

        // Store a conversation
        IngestionJobHandle conversation = client.addConversation(
            List.of(Message.builder("alice", "user", "I am a vegetarian").build()), null);

        // Retrieve it later
        List<SearchResult> results = client.search("What are Alice's food preferences?", null);
        for (SearchResult r : results) {
            System.out.printf("%.2f  %s%n", r.getScore(), r.getContent());
        }
    }
}
```

**C#**

```csharp
using Smritea.Sdk;

var client = new SmriteaClient(
    apiKey: Environment.GetEnvironmentVariable("SMRITEA_API_KEY")!,
    appId: Environment.GetEnvironmentVariable("SMRITEA_APP_ID")!
);

// Store a document (a note, a page, a file's text)
var docJob = await client.AddAsync("Alice is a vegetarian and loves hiking");
Console.WriteLine($"{docJob.JobId} {docJob.Status}"); // job_... IngestionJobStatusQueued

// Store a conversation
await client.AddConversationAsync(new[]
{
    new Message("alice", "user", "I stopped eating meat last year"),
    new Message("assistant-1", "agent", "Noted, I will suggest vegetarian recipes"),
});

// Retrieve it later
var results = await client.SearchAsync("What are Alice's food preferences?");
foreach (var r in results)
    Console.WriteLine($"{r.Score:F2}  {r.Memory.Content}");
```

---

## Methods

| Method              | Python             | TypeScript        | Go                | Java              | C#                     |
|---------------------|--------------------|-------------------|-------------------|-------------------|------------------------|
| Save a document     | `add`              | `add`             | `Add`             | `add`             | `AddAsync`             |
| Save a conversation | `add_conversation` | `addConversation` | `AddConversation` | `addConversation` | `AddConversationAsync` |
| Read an ingestion job | `get_ingestion_job` | `getIngestionJob` | `GetIngestionJob` | `getIngestionJob` | `GetIngestionJobAsync` |
| Search              | `search`           | `search`          | `Search`          | `search`          | `SearchAsync`          |
| Get by ID           | `get`              | `get`             | `Get`             | `get`             | `GetAsync`             |
| Delete              | `delete`           | `delete`          | `Delete`          | `delete`          | `DeleteAsync`          |
| List all            | `get_all`          | `getAll`          | `GetAll`          | `getAll`          | `GetAllAsync`          |

### `add` — Save a document

`add` saves one piece of text as a document. It has no speaker and no event time. To save what people said, use
[`add_conversation`](#add_conversation--save-a-conversation).

```python
# Python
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
print(result.job_id, result.status)  # job_... queued
```

```typescript
// TypeScript
const result = await client.add('User prefers concise replies', {
  documentIdentifier: 'reply-style',
  metadata: { source: 'chat' },
  relativeStanding: { importance: 0.8, decay: { function: 'exponential', ratePerDay: 0.1 } },
});
console.log(result.jobId, result.status);
```

`add` returns an `IngestionJobHandle`: the server answers HTTP 202 and extracts the facts in an ingestion job.
A duplicate create returns the latest job of that document. See [`IngestionJobHandle`](#ingestionjobhandle). To read the memories, poll the job with
[`get_ingestion_job`](#get_ingestion_job--read-an-ingestion-job).

**Full signature**

| Parameter (Python)    | Parameter (TypeScript) | Parameter (Go)           | Parameter (Java)         | Parameter (C#)           | Default   | Description                                                                    |
|-----------------------|------------------------|--------------------------|--------------------------|--------------------------|-----------|--------------------------------------------------------------------------------|
| `content`             | `content`              | `content`                | `content`                | `content`                | required  | Document text                                                                  |
| `document_identifier` | `documentIdentifier`   | `WithDocumentIdentifier` | `withDocumentIdentifier` | `WithDocumentIdentifier` | generated | Your own identifier for the document                                           |
| `metadata`            | `metadata`             | `WithMetadata`           | `withMetadata`           | `WithMetadata`           | `None`    | Arbitrary key-value dict / object. Values must be strings, integers or floats. |
| `relative_standing`   | `relativeStanding`     | `WithRelativeStanding`   | `withRelativeStanding`   | `WithRelativeStanding`   | `None`    | Importance and decay. See [`RelativeStanding`](#relativestanding-and-decay).   |

---

### `add_conversation` — Save a conversation

`add_conversation` saves a list of messages. Each message has its own speaker.

```python
# Python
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
print(result.job_id, result.status)  # job_... queued
```

```typescript
// TypeScript
const result = await client.addConversation(
  [
    { actorId: 'alice', actorType: 'user', content: 'Book me a flight to Pune', eventOccurredAt: '2026-05-20T18:05:00Z' },
    { actorId: 'bot-1', actorType: 'agent', actorName: 'Travel Bot', content: 'Which day?' },
  ],
  { documentIdentifier: 'chat-42', metadata: { channel: 'support' } },
);
console.log(result.jobId, result.status); // job_... queued
```

`add_conversation` returns an `IngestionJobHandle`, the same type as `add`. See
[`IngestionJobHandle`](#ingestionjobhandle).

The client rejects an empty `messages` list before it sends any request. It raises a bad-request error
(`SmriteaBadRequestError` / `SmriteaBadRequestException`). In Go, Java and C# its code is `INVALID_MESSAGES`.

**Full signature**

| Parameter (Python)    | Parameter (TypeScript) | Parameter (Go)           | Parameter (Java)         | Parameter (C#)           | Default   | Description                                                                  |
|-----------------------|------------------------|--------------------------|--------------------------|--------------------------|-----------|------------------------------------------------------------------------------|
| `messages`            | `messages`             | `messages`               | `messages`               | `messages`               | required  | Non-empty list of `Message`, in conversation order                           |
| `document_identifier` | `documentIdentifier`   | `WithDocumentIdentifier` | `withDocumentIdentifier` | `WithDocumentIdentifier` | generated | Your own identifier for the conversation's document                          |
| `metadata`            | `metadata`             | `WithMetadata`           | `withMetadata`           | `WithMetadata`           | `None`    | Arbitrary key-value dict / object                                            |
| `relative_standing`   | `relativeStanding`     | `WithRelativeStanding`   | `withRelativeStanding`   | `WithRelativeStanding`   | `None`    | Importance and decay. See [`RelativeStanding`](#relativestanding-and-decay). |

Go takes the options as `AddConversationOptions` (`NewAddConversationOptions()`). Java and C# reuse `AddOptions`.

After the call, poll the job with [`get_ingestion_job`](#get_ingestion_job--read-an-ingestion-job).

**`Message` fields**

| Field (Python)      | Field (TypeScript) | Go                              | Java                                 | C#                               | Required | Description                                                                                          |
|---------------------|--------------------|---------------------------------|--------------------------------------|----------------------------------|----------|------------------------------------------------------------------------------------------------------|
| `actor_id`          | `actorId`          | `NewMessage(actorID, ...)`      | `Message.builder(actorId, ...)`      | `new Message(actorId, ...)`      | yes      | Speaker identifier, 1–64 characters                                                                  |
| `actor_type`        | `actorType`        | `NewMessage(.., actorType, ..)` | `Message.builder(.., actorType, ..)` | `new Message(.., actorType, ..)` | yes      | `"user"` \| `"agent"` \| `"system"`                                                                  |
| `content`           | `content`          | `NewMessage(.., content)`       | `Message.builder(.., content)`       | `new Message(.., content)`       | yes      | What the speaker said                                                                                |
| `actor_name`        | `actorName`        | `WithActorName(v)`              | `actorName(v)`                       | `WithActorName(v)`               | no       | Display name of the speaker, max 255 characters                                                      |
| `event_occurred_at` | `eventOccurredAt`  | `WithEventOccurredAt(v)`        | `eventOccurredAt(v)`                 | `WithEventOccurredAt(v)`         | no       | Instant when the message happened: RFC 3339, UTC, whole seconds, for example `2026-05-20T18:05:00Z`. Used to resolve words such as "yesterday". Defaults to now. |

---

### `get_ingestion_job` — Read an ingestion job

`get_ingestion_job` takes the `job_id` of an `IngestionJobHandle`. It returns the current state of the job.
It does not wait. Call it again until `status` is `completed` or `failed`. It serves jobs from both `add`
and `add_conversation`.

```python
# Python
import time

handle = client.add("Alice is a vegetarian and loves hiking")
while True:
    job = client.get_ingestion_job(handle.job_id)
    if job.status in ("completed", "failed"):
        break
    time.sleep(1)

if job.status == "failed":
    print("failed:", job.error, "retryable:", job.retryable)
elif job.result is not None:
    for memory in job.result.memories or []:
        print(memory.id, memory.content)
```

```typescript
// TypeScript
const handle = await client.add('Alice is a vegetarian and loves hiking');
let job = await client.getIngestionJob(handle.jobId);
while (job.status !== 'completed' && job.status !== 'failed') {
  await new Promise((resolve) => setTimeout(resolve, 1000));
  job = await client.getIngestionJob(handle.jobId);
}

if (job.status === 'failed') {
  console.log('failed:', job.error, 'retryable:', job.retryable);
} else {
  job.result?.memories?.forEach((m) => console.log(m.id, m.content));
}
```

Raises / throws `SmriteaNotFoundError` if the job ID does not exist. See [`PublicIngestionJobView`](#publicingestionjobview).

**Full signature**

| Parameter (Python) | Parameter (TypeScript) | Parameter (Go) | Parameter (Java) | Parameter (C#) | Default  | Description                                  |
|--------------------|------------------------|----------------|------------------|----------------|----------|----------------------------------------------|
| `job_id`           | `jobId`                | `jobID`        | `jobId`          | `jobId`        | required | The `job_id` of the handle that `add` returned |

Go also takes a `context.Context` first. C# also takes an optional `CancellationToken`.

---

### `search` — Semantic search

```python
# Python
from smritea import SearchScope

results = client.search(
    "dietary restrictions",
    scope=SearchScope(source_type="conversation"),
    limit=5,
    method="deep_search",   # optional: "quick_search" | "deep_search" | "context_aware_search"
)
for r in results:
    if r.memory:
        print(r.score, r.memory.content)
```

```typescript
// TypeScript
const results = await client.search('dietary restrictions', {
  scope: { documentId: 'doc_123', sourceType: 'document' },
  limit: 5,
  method: 'deep_search',
});
results.forEach(r => console.log(r.score, r.memory?.content));
```

Results are ordered by relevance (descending). Each result exposes `score` (float 0–1) and a nested `memory` object containing the memory fields.

**Search methods**

| Method                 | When to use                                |
|------------------------|--------------------------------------------|
| `quick_search`         | Low-latency, keyword + vector hybrid       |
| `deep_search`          | Higher recall, traverses the memory graph  |
| `context_aware_search` | Reranks results using conversation context |

**Full signature**

| Parameter (Python) | Parameter (TypeScript) | Parameter (Go)       | Parameter (Java)     | Parameter (C#)       | Default     | Description                                                           |
|--------------------|------------------------|----------------------|----------------------|----------------------|-------------|-----------------------------------------------------------------------|
| `query`            | `query`                | `query`              | `query`              | `query`              | required    | Search text                                                           |
| `scope`            | `scope`                | `WithScope`          | `withScope`          | `WithScope`          | `None`      | Filter by document or source type. See [`SearchScope`](#searchscope). |
| `speaker_actor_id` | `speakerActorId`       | `WithSpeakerActorID` | `withSpeakerActorId` | `WithSpeakerActorId` | `None`      | Who is asking. Never filters results.                                 |
| `limit`            | `limit`                | `WithLimit`          | `withLimit`          | `WithLimit`          | app default | Max results to return; at most the server's `top_n_max`               |
| `method`           | `method`               | `WithMethod`         | `withMethod`         | `WithMethod`         | app default | Search strategy                                                       |
| `graph_depth`      | `graphDepth`           | `WithGraphDepth`     | `withGraphDepth`     | `WithGraphDepth`     | `None`      | Graph traversal depth override, 1 to 5                                |

---

### `get` — Retrieve a memory by ID

```python
# Python
memory = client.get("mem_abc123")
print(memory.content, memory.created_at)
```

```typescript
// TypeScript
const memory = await client.get('mem_abc123');
console.log(memory.content, memory.createdAt);
```

Raises / throws `SmriteaNotFoundError` if the ID does not exist.

---

### `delete` — Delete a memory by ID

```python
# Python
client.delete("mem_abc123")
```

```typescript
// TypeScript
await client.delete('mem_abc123');
```

Raises / throws `SmriteaNotFoundError` if the ID does not exist.

---

### `get_all` — List all memories

> **Not yet implemented** across all SDKs.
>
> - Python: `get_all()` raises `NotImplementedError`
> - TypeScript: `getAll()` throws an `Error`
> - Go: `GetAll()` returns an error
> - Java: `getAll()` throws `UnsupportedOperationException`
> - C#: `GetAllAsync()` throws `NotImplementedException`
>
> The list memories endpoint is pending. Use `search()` with a broad query as a workaround.

```python
# Workaround until get_all is available
from smritea import SearchScope

results = client.search("", scope=SearchScope(source_type="conversation"), limit=20)
```

`limit` must not exceed the server's `top_n_max` (default 20); a larger value returns a 400 error. Omit it to use the app's `top_n`.

---

## Error handling

All methods raise typed exceptions that map directly to HTTP status codes.

```python
# Python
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

```typescript
// TypeScript
import {
  SmriteaUnauthorizedError,
  SmriteaNotFoundError,
  SmriteaTooManyRequestsError,
  SmriteaPaymentRequiredError,
  SmriteaBadRequestError,
  SmriteaError,
} from 'smritea-sdk';

try {
  await client.delete('mem_unknown');
} catch (e) {
  if (e instanceof SmriteaNotFoundError) console.log('Memory not found');
  if (e instanceof SmriteaTooManyRequestsError) console.log(`Retry after ${e.retryAfter}s`);
  if (e instanceof SmriteaUnauthorizedError) console.log('Invalid API key');
}
```

**Exception reference**

All language SDKs now use the unified 9-category errkit hierarchy:

| Exception (Python/TS/Go/Java) | Exception (C#)                    | HTTP  | When                                                  |
|-------------------------------|------------------------------------|-------|-------------------------------------------------------|
| `SmriteaBadRequestError`      | `SmriteaBadRequestException`       | 400   | Invalid request parameters, or an empty `messages` list in `add_conversation` |
| `SmriteaUnauthorizedError`    | `SmriteaUnauthorizedException`     | 401   | Invalid or missing API key                            |
| `SmriteaPaymentRequiredError` | `SmriteaPaymentRequiredException`  | 402   | Organisation quota exceeded                           |
| `SmriteaForbiddenError`       | `SmriteaForbiddenException`        | 403   | Authenticated but not permitted to perform this action |
| `SmriteaNotFoundError`        | `SmriteaNotFoundException`         | 404   | Memory ID does not exist                              |
| `SmriteaConflictError`        | `SmriteaConflictException`         | 409   | Request conflicts with the current state of the resource. Also a duplicate `add` of a document that has no job (code `DUPLICATE_DOCUMENT`) |
| `SmriteaUnprocessableError`   | `SmriteaUnprocessableException`    | 422   | Well-formed request that is semantically invalid      |
| `SmriteaTooManyRequestsError` | `SmriteaTooManyRequestsException`  | 429   | Rate limit hit — check `.retry_after` / `.retryAfter` / `.RetryAfter` |
| `SmriteaError`                | `SmriteaException`                 | other | Unexpected server error (5xx / unknown)               |

All exceptions carry `code` / `Code` (server wire code), `httpStatus` / `HTTPStatus` (HTTP status code),
`retryable` / `Retryable` (retryability flag), and access to the full parsed response body.
`SmriteaTooManyRequestsError` also carries `retryAfter` / `RetryAfter` (seconds) from the `Retry-After` header.

Every exception also exposes the server request ID, which you can quote to support: `request_id` (Python),
`requestId` (TypeScript), `RequestID` (Go), `getRequestId()` (Java), `RequestId` (C#). The value is the response
body's `request_id` when it is a non-empty string, otherwise the `X-Request-ID` response header. When the server
sends neither, the field is unset.

---

## SearchScope

`SearchScope` is the filter passed as `scope` to `search`. Every field is optional. A search never filters by actor.

| Field (Python) | Field (TypeScript) | Field (Go)          | Field (Java)    | Field (C#)          | Type   | Description                                                                  |
|----------------|--------------------|---------------------|-----------------|---------------------|--------|------------------------------------------------------------------------------|
| `document_id`  | `documentId`       | `WithDocumentID(v)` | `documentId(v)` | `WithDocumentId(v)` | string | Only memories of this document. A `doc_...` id or your own identifier. Max 255. |
| `source_type`  | `sourceType`       | `WithSourceType(v)` | `sourceType(v)` | `WithSourceType(v)` | string | `"conversation"` \| `"document"` \| `"api"`. Only memories created this way. |

Build it with `SearchScope(...)` in Python, an object literal in TypeScript, `NewSearchScope()` in Go,
`SearchScope.builder()` in Java and `new SearchScope()` in C#.

To save content under your own name, pass `document_identifier` to `add` or `add_conversation`.

## RelativeStanding and Decay

`RelativeStanding` sets the importance and the temporal decay of what you save. Pass it as `relative_standing` to
`add` or `add_conversation`. Every field is optional. The server validates the values.

| Field (Python) | Field (TypeScript) | Field (Go)          | Field (Java)        | Field (C#)          | Type    | Description                                      |
|----------------|--------------------|---------------------|---------------------|---------------------|---------|--------------------------------------------------|
| `importance`   | `importance`       | `WithImportance(v)` | `withImportance(v)` | `WithImportance(v)` | float   | 0.0–1.0. Higher ranks higher in search.          |
| `decay`        | `decay`            | `WithDecay(v)`      | `withDecay(v)`      | `WithDecay(v)`      | `Decay` | How the relevance of the content fades with age. |

`Decay` has a required `function` and the one parameter that belongs to it. Each parameter must be greater than 0.
In Go, Java and C# you create it with `NewDecay(function)` / `new Decay(function)`.

| `function`      | Parameter (Python) | Parameter (TypeScript) | Parameter (Go, Java, C#)                        | Weight at `age_days`                     |
|-----------------|--------------------|------------------------|-------------------------------------------------|------------------------------------------|
| `"none"`        | none               | none                   | none                                            | No decay                                 |
| `"exponential"` | `rate_per_day`     | `ratePerDay`           | `WithRatePerDay(v)` / `withRatePerDay(v)`       | `e^(-rate_per_day * age_days)`           |
| `"linear"`      | `zero_after_days`  | `zeroAfterDays`        | `WithZeroAfterDays(v)` / `withZeroAfterDays(v)` | `max(0, 1 - age_days / zero_after_days)` |
| `"gaussian"`    | `scale_days`       | `scaleDays`            | `WithScaleDays(v)` / `withScaleDays(v)`         | `e^(-(age_days / scale_days)^2)`         |

## `IngestionJobHandle`

`add` and `add_conversation` return an `IngestionJobHandle`. A new document makes its own ingestion job with its own
ID. A duplicate create makes no job. It returns the handle of the latest job of that document, with the status of that job.
If that document has no job, the call fails with HTTP 409 and code `DUPLICATE_DOCUMENT`.
The handle holds no memories: the extraction runs in that job after the server accepts the request.

| Field (Python) | Field (TypeScript) | Field (Go) | Field (Java)  | Field (C#) | Type   | Description                                                                                   |
|----------------|--------------------|------------|---------------|------------|--------|-----------------------------------------------------------------------------------------------|
| `job_id`       | `jobId`            | `JobId`    | `getJobId()`  | `JobId`    | string | ID of the job of this call, with the prefix `job_`. It is not a document ID                   |
| `status`       | `status`           | `Status`   | `getStatus()` | `Status`   | enum   | Job state when the server accepted the call: `queued`, `processing`, `completed` or `failed`  |

Pass `job_id` to [`get_ingestion_job`](#get_ingestion_job--read-an-ingestion-job) to read the job.

## `PublicIngestionJobView`

`get_ingestion_job` returns a `PublicIngestionJobView`. It is the state of one job, for both `add` and
`add_conversation`. Field names follow the same casing as the other types: `snake_case` in Python, `camelCase` in
TypeScript, `PascalCase` in Go and C#, and getters in Java.

| Field (Python) | Field (TypeScript) | Field (Go) | Field (Java)    | Field (C#)   | Type    | Description                                                                                  |
|----------------|--------------------|------------|-----------------|--------------|---------|----------------------------------------------------------------------------------------------|
| `job_id`       | `jobId`            | `JobId`    | `getJobId()`    | `JobId`      | string  | ID of the job, with the prefix `job_`                                                        |
| `document_id`  | `documentId`       | `DocumentId` | `getDocumentId()` | `DocumentId` | string | ID of the saved document, with the prefix `doc_`                                         |
| `status`       | `status`           | `Status`   | `getStatus()`   | `Status`     | enum    | `queued`, `processing`, `completed` or `failed`                                              |
| `error`        | `error`            | `Error`    | `getError()`    | `Error`      | string? | Message you can show to a user. Set only when `status` is `failed`                           |
| `retryable`    | `retryable`        | `Retryable` | `getRetryable()` | `Retryable` | bool?   | `true` when sending the same request again can succeed. Set only when `status` is `failed`   |
| `result`       | `result`           | `Result`   | `getResult()`   | `Result`     | object? | The outcome of the extraction. Set on a `completed` job. See the next table                  |
| `document`     | `document`         | `Document` | `getDocument()` | `Document`   | object? | Summary of the saved document. See the table after the next                                  |

`result` holds the extraction outcome. Its `memories` hold the full memories, in the shape of the
[`Memory` type](#memory-type-reference). A job never returns an explain trace.

| Field (Python)    | Description                                                                              |
|-------------------|------------------------------------------------------------------------------------------|
| `memories`        | The memories the job created from the facts. Empty when nothing was worth storing        |
| `facts_extracted` | Number of facts found in the text. Zero for a Quick Search app                           |
| `skipped_count`   | Number of facts skipped as duplicates                                                    |
| `updated_count`   | Number of existing memories the job updated                                              |
| `explicit_skip`   | `true` when nothing was worth storing                                                    |

`document` summarizes the saved document.

| Field (Python)        | Description                                                                 |
|-----------------------|-----------------------------------------------------------------------------|
| `document_id`         | ID of the document, with the prefix `doc_`                                  |
| `document_identifier` | Your identifier, or the one generated for you                               |
| `kind`                | Kind of the source                                                          |
| `state`               | Stored state of the document                                                |
| `content_omitted`     | `true` when the content is not stored with the document                     |
| `storage_url`         | Where the original content is stored, when it is stored there               |

## `Memory` type reference

| Field (Python)    | Field (TypeScript) | Field (Go)     | Field (Java)         | Field (C#)     | Type    | Description                          |
|-------------------|--------------------|----------------|----------------------|----------------|---------|--------------------------------------|
| `id`              | `id`               | `Id`           | `getId()`            | `Id`           | string  | Memory ID (`mem_...`)                |
| `app_id`          | `appId`            | `AppId`        | `getAppId()`         | `AppId`        | string  | App this memory belongs to           |
| `content`         | `content`          | `Content`      | `getContent()`       | `Content`      | string  | Memory text                          |
| `scope`           | `scope`            | `Scope`        | `getScope()`         | `Scope`        | object? | Origin of the memory. See [response scope](#response-scope). |
| `metadata`        | `metadata`         | `Metadata`     | `getMetadata()`      | `Metadata`     | object? | Arbitrary key-value pairs            |
| `relative_standing` | `relativeStanding` | `RelativeStanding` | — | `RelativeStanding` | object? | Importance and temporal decay. See [`RelativeStanding`](#relativestanding-and-decay). |
| `active_from`     | `activeFrom`       | `ActiveFrom`   | `getActiveFrom()`    | `ActiveFrom`   | string  | ISO 8601 — when memory becomes valid |
| `active_to`       | `activeTo`         | `ActiveTo`     | `getActiveTo()`      | `ActiveTo`     | string? | ISO 8601 — when memory expires       |
| `created_at`      | `createdAt`        | `CreatedAt`    | `getCreatedAt()`     | `CreatedAt`    | string  | Instant millis, `2026-06-01T10:20:30.123Z` |
| `updated_at`      | `updatedAt`        | `UpdatedAt`    | `getUpdatedAt()`     | `UpdatedAt`    | string  | Instant millis, same form as `created_at`  |

> Python fields use `snake_case`; TypeScript fields use `camelCase`; Go and C# fields use `PascalCase`; Java uses `getFieldName()` getter methods.

### Response scope

The `scope` of a `Memory` (and of the memory inside a `SearchResult`) says who said it and where it came from.

| Field (Python) | Field (TypeScript) | Field (Go)   | Field (Java)      | Field (C#)   | Description                                 |
|----------------|--------------------|--------------|-------------------|--------------|---------------------------------------------|
| `actor_id`     | `actorId`          | `ActorId`    | `getActorId()`    | `ActorId`    | Speaker of this memory                      |
| `actor_type`   | `actorType`        | `ActorType`  | `getActorType()`  | `ActorType`  | `"user"` \| `"agent"` \| `"system"`         |
| `actor_name`   | `actorName`        | `ActorName`  | `getActorName()`  | `ActorName`  | Display name of the speaker                 |
| `document_id`  | `documentId`       | `DocumentId` | `getDocumentId()` | `DocumentId` | Document the memory belongs to              |
| `chunk_id`     | `chunkId`          | `ChunkId`    | `getChunkId()`    | `ChunkId`    | Chunk of the document the memory came from. Absent when the memory has no chunk. |
| `source_type`  | `sourceType`       | `SourceType` | `getSourceType()` | `SourceType` | `"conversation"` \| `"document"` \| `"api"` |

---

## Constructor

**Python**

```python
from smritea import SmriteaClient

client = SmriteaClient(
    api_key="smrt_<prefix>_<secret>",  # required
    app_id="app_...",  # required
    base_url="https://api-us.smritea.ai",  # optional, default shown
)
```

**TypeScript**

```typescript
import { SmriteaClient } from 'smritea-sdk';

const client = new SmriteaClient({
  apiKey: 'smrt_<prefix>_<secret>',       // required
  appId: 'app_...',                       // required
  baseUrl: 'https://api-us.smritea.ai',      // optional, default shown
});
```

**Max retries (optional, all languages)**

The client retries automatically when the server answers HTTP 429. The default is 2 retries. A value of 0 disables
retries, and a negative value is treated as 0.

| Language   | Option                                                                                          |
|------------|-------------------------------------------------------------------------------------------------|
| Python     | `max_retries` keyword argument (default `2`)                                                    |
| TypeScript | `maxRetries` field on `SmriteaClientConfig` (default `2`)                                       |
| Go         | `MaxRetries` field on `ClientConfig`, type `*int`: `nil` uses the default of 2; `smritea.Int(0)` disables retries |
| Java       | `maxRetries` fourth argument of `SmriteaClient(apiKey, appId, baseUrl, maxRetries)`             |
| C#         | `maxRetries` parameter of `SmriteaClient(apiKey, appId, baseUrl, maxRetries, traceId)`          |

**Trace ID (optional, all languages)**

The Trace ID is optional. When set, its value is sent as the `X-Trace-ID` header on every request from that client.
It must be 8 to 100 characters from A-Z, a-z, 0-9, dot, underscore, colon, or hyphen. When omitted, no
`X-Trace-ID` header is sent.

| Language   | Option                                                           | Invalid value                                                    |
|------------|------------------------------------------------------------------|------------------------------------------------------------------|
| Python     | `trace_id` keyword argument (last parameter, default `None`)     | `ValueError` raised at construction                              |
| TypeScript | `traceId` field on `SmriteaClientConfig`                         | `TypeError` thrown at construction                               |
| Go         | `TraceID` field on `ClientConfig`                                | Every client method returns `*SmriteaBadRequestError` (HTTP 400, `Code` `INVALID_TRACE_ID`); no request is sent |
| Java       | `traceId` fifth argument of `SmriteaClient(apiKey, appId, baseUrl, maxRetries, traceId)`; `null` omits it | `IllegalArgumentException` thrown at construction |
| C#         | `traceId` last parameter of `SmriteaClient(apiKey, appId, baseUrl, maxRetries, traceId)`; `null` omits it | `ArgumentException` thrown at construction |

**HTTP client (optional, all languages)**

Pass your own HTTP client to set a proxy, TLS, timeouts or instrumentation; the SDK never closes it.

| Language   | Option                                                                                                   |
|------------|----------------------------------------------------------------------------------------------------------|
| Python     | `http_client` keyword argument, a `urllib3.PoolManager` (default `None`: the SDK builds its own)         |
| TypeScript | `fetch` field on `SmriteaClientConfig` (default: the global `fetch`)                                     |
| Go         | `HTTPClient` field on `ClientConfig`, type `*http.Client` (`nil`: `http.DefaultClient`)                  |
| Java       | `httpClient` sixth argument of `SmriteaClient(apiKey, appId, baseUrl, maxRetries, traceId, httpClient)`; `null` builds a default client |
| C#         | `httpClient` sixth parameter of `SmriteaClient(apiKey, appId, baseUrl, maxRetries, traceId, httpClient)`; `null` creates one; `Dispose` does not dispose it |

---

## Development

```bash
# Regenerate auto-gen SDK layer (run after backend API changes)
make generate

# Tests
make test-python
make test-typescript
make test-go
make test-java
make test-csharp
make test             # all

# Build distribution artifacts
make build-python       # python/dist/smritea-*.whl
make build-typescript   # typescript/dist/
make build-java         # java/target/smritea-sdk-*.jar
make build-csharp       # csharp/bin/Release/Smritea.Sdk.*.nupkg

# Publish (tokens from environment variables)
PYPI_TOKEN=pypi-... make publish-python
NPM_TOKEN=npm_...  make publish-typescript
make publish-java     # requires SONATYPE_USERNAME + SONATYPE_PASSWORD
make publish-csharp   # requires NUGET_API_KEY
```
