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
from smritea import MemoryScope, SmriteaClient

client = SmriteaClient(
    api_key=os.environ["SMRITEA_API_KEY"],
    app_id=os.environ["SMRITEA_APP_ID"],
)

# Store something about a user
client.add(
    "Alice is a vegetarian and loves hiking",
    scope=MemoryScope(actor_id="alice", actor_type="user"),
)

# Retrieve it later in a different session
results = client.search(
    "What are Alice's food preferences?",
    scope=MemoryScope(actor_id="alice", actor_type="user"),
)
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

// Store something about a user
await client.add('Alice is a vegetarian and loves hiking', {
  scope: { actorId: 'alice', actorType: 'user' },
});

// Retrieve it later
const results = await client.search("What are Alice's food preferences?", {
  scope: { actorId: 'alice', actorType: 'user' },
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

    // Store something about a user
    client.Add(ctx, "Alice is a vegetarian and loves hiking",
        smritea.NewAddOptions().WithScope(
            smritea.NewMemoryScope().WithActorID("alice").WithActorType("user")))

    // Retrieve it later
    results, _ := client.Search(ctx, "What are Alice's food preferences?",
        smritea.NewSearchOptions().WithScope(
            smritea.NewMemoryScope().WithActorID("alice").WithActorType("user")))
    for _, r := range results {
        fmt.Printf("%v  %v\n", *r.Score, *r.Memory.Content)
    }
}

func strPtr(s string) *string { return &s }
```

**Java**

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk.model.*;
import java.util.List;

public class Quickstart {
    public static void main(String[] args) {
        SmriteaClient client = new SmriteaClient(
            System.getenv("SMRITEA_API_KEY"),
            System.getenv("SMRITEA_APP_ID")
        );

        // Store something about a user
        MemoryCreationResult result = client.add("Alice is a vegetarian and loves hiking",
            new AddOptions().withScope(
                MemoryScope.builder().actorId("alice").actorType("user").build()));

        // Retrieve it later
        List<SearchResult> results = client.search("What are Alice's food preferences?",
            new SearchOptions().withScope(
                MemoryScope.builder().actorId("alice").actorType("user").build()));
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

// Store something about a user
var result = await client.AddAsync("Alice is a vegetarian and loves hiking",
    new AddOptions().WithScope(
        new MemoryScope().WithActorId("alice").WithActorType("user")));

// Retrieve it later
var results = await client.SearchAsync("What are Alice's food preferences?",
    new SearchOptions().WithScope(
        new MemoryScope().WithActorId("alice").WithActorType("user")));
foreach (var r in results)
    Console.WriteLine($"{r.Score:F2}  {r.Memory.Content}");
```

---

## Methods

### `add` — Store a memory

```python
# Python
from smritea import MemoryScope

result = client.add(
    "User prefers concise replies",
    scope=MemoryScope(
        actor_id="alice",              # explicit actor ID
        actor_type="user",             # "user" | "agent" | "system"
        conversation_id="conv_123",    # optional — links memory to a conversation
    ),
    metadata={"source": "chat"},       # optional arbitrary key-value pairs
)
for memory in result.memories or []:
    print(memory.id)  # mem_...
```

```typescript
// TypeScript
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

**Full signature**

| Parameter (Python) | Parameter (TypeScript) | Parameter (Go) | Parameter (Java) | Parameter (C#) | Default  | Description                             |
|--------------------|------------------------|----------------|------------------|----------------|----------|-----------------------------------------|
| `content`          | `content`              | `content`      | `content`        | `content`      | required | Memory text                             |
| `scope.actor_id`   | `scope.actorId`        | `Scope.ActorID` | `scope.actorId` | `Scope.ActorId` | `None`  | Actor ID                                |
| `scope.actor_type` | `scope.actorType`      | `Scope.ActorType` | `scope.actorType` | `Scope.ActorType` | `None` | `"user"` \| `"agent"` \| `"system"`     |
| `scope.actor_name` | `scope.actorName`      | `Scope.ActorName` | `scope.actorName` | `Scope.ActorName` | `None` | Display name                            |
| `metadata`         | `metadata`             | `Metadata`     | `metadata`       | `Metadata`     | `None`   | Arbitrary key-value dict / object       |
| `scope.conversation_id` | `scope.conversationId` | `Scope.ConversationID` | `scope.conversationId` | `Scope.ConversationId` | `None` | Conversation context                    |

Responses return `scope.conversation_id` in the service's normalized form (`cnv_` + 16 hex chars); filters accept either form.

---

### `search` — Semantic search

```python
# Python
from smritea import MemoryScope

results = client.search(
    "dietary restrictions",
    scope=MemoryScope(actor_id="alice", actor_type="user"),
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
  scope: { actorId: 'alice', actorType: 'user' },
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

| Parameter (Python) | Parameter (TypeScript) | Parameter (Go) | Parameter (Java) | Parameter (C#) | Default     | Description                    |
|--------------------|------------------------|----------------|------------------|----------------|-------------|--------------------------------|
| `query`            | `query`                | `query`        | `query`          | `query`        | required    | Search text                    |
| `scope.actor_id`   | `scope.actorId`        | `Scope.ActorID` | `scope.actorId` | `Scope.ActorId` | `None`     | Filter by actor ID             |
| `scope.actor_type` | `scope.actorType`      | `Scope.ActorType` | `scope.actorType` | `Scope.ActorType` | `None`   | Filter by actor type           |
| `limit`            | `limit`                | `Limit`        | `limit`          | `Limit`        | app default | Max results to return          |
| `method`           | `method`               | `Method`       | `method`         | `Method`       | app default | Search strategy                |
| `graph_depth`      | `graphDepth`           | `GraphDepth`   | `graphDepth`     | `GraphDepth`   | `None`      | Graph traversal depth override |
| `scope.conversation_id` | `scope.conversationId` | `Scope.ConversationID` | `scope.conversationId` | `Scope.ConversationId` | `None` | Conversation context           |

Responses return `scope.conversation_id` in the service's normalized form (`cnv_` + 16 hex chars); filters accept either form.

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
> - TypeScript: no equivalent method
> - Go: `GetAll()` returns an error
> - Java: `getAll()` throws `UnsupportedOperationException`
> - C#: `GetAllAsync()` throws `NotImplementedException`
>
> The list memories endpoint is pending. Use `search()` with a broad query as a workaround.

```python
# Workaround until get_all is available
from smritea import MemoryScope

results = client.search("", scope=MemoryScope(actor_id="alice", actor_type="user"), limit=20)
```

`limit` must not exceed the server's `top_n_max` (default 20); a larger value returns a 400 error. Omit it to use the app's `top_n`.

---

## Error handling

All methods raise typed exceptions that map directly to HTTP status codes.

```python
# Python
from smritea import (
    MemoryScope,
    SmriteaClient,
    SmriteaUnauthorizedError,
    SmriteaNotFoundError,
    SmriteaTooManyRequestsError,
    SmriteaPaymentRequiredError,
    SmriteaBadRequestError,
    SmriteaError,
)

try:
    results = client.search("preferences", scope=MemoryScope(actor_id="alice", actor_type="user"))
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
| `SmriteaBadRequestError`      | `SmriteaBadRequestException`       | 400   | Invalid request parameters                            |
| `SmriteaUnauthorizedError`    | `SmriteaUnauthorizedException`     | 401   | Invalid or missing API key                            |
| `SmriteaPaymentRequiredError` | `SmriteaPaymentRequiredException`  | 402   | Organisation quota exceeded                           |
| `SmriteaForbiddenError`       | `SmriteaForbiddenException`        | 403   | Authenticated but not permitted to perform this action |
| `SmriteaNotFoundError`        | `SmriteaNotFoundException`         | 404   | Memory ID does not exist                              |
| `SmriteaConflictError`        | `SmriteaConflictException`         | 409   | Request conflicts with the current state of the resource |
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

## MemoryScope

`MemoryScope` groups the actor and conversation context passed as `scope` to `add` and `search`.
Every field is optional.

| Field (Python) | Field (TypeScript) | Field (Go) | Field (Java) | Field (C#) | Type | Description |
|---|---|---|---|---|---|---|
| `actor_id` | `actorId` | `ActorID` | `actorId` | `ActorId` | string | Actor identifier, max 64 characters. Set together with `actor_type`. |
| `actor_type` | `actorType` | `ActorType` | `actorType` | `ActorType` | string | `"user"` \| `"agent"` \| `"system"`. Set together with `actor_id`. |
| `actor_name` | `actorName` | `ActorName` | `actorName` | `ActorName` | string | Display name, max 255 characters. |
| `conversation_id` | `conversationId` | `ConversationID` | `conversationId` | `ConversationId` | string | Conversation thread, max 64 characters. Cannot be combined with `participant_ids`. |
| `source_type` | `sourceType` | `SourceType` | `sourceType` | `SourceType` | string | `"conversation"` \| `"document"` \| `"api"`. |
| `participant_ids` | `participantIds` | `ParticipantIDs` | `participantIds` | `ParticipantIds` | list of strings | Finds memories from conversations in which all listed actors took part. Each ID is 1–64 characters. Cannot be combined with `conversation_id`. Used by `search`. |

## `Memory` type reference

| Field (Python)    | Field (TypeScript) | Field (Go)     | Field (Java)         | Field (C#)     | Type    | Description                          |
|-------------------|--------------------|----------------|----------------------|----------------|---------|--------------------------------------|
| `id`              | `id`               | `Id`           | `getId()`            | `Id`           | string  | Memory ID (`mem_...`)                |
| `app_id`          | `appId`            | `AppId`        | `getAppId()`         | `AppId`        | string  | App this memory belongs to           |
| `content`         | `content`          | `Content`      | `getContent()`       | `Content`      | string  | Memory text                          |
| `scope`           | `scope`            | `Scope`        | `getScope()`         | `Scope`        | object? | Actor and conversation context. Its parameters are listed in the [scope parameters table](#memoryscope). |
| `metadata`        | `metadata`         | `Metadata`     | `getMetadata()`      | `Metadata`     | object? | Arbitrary key-value pairs            |
| `relative_standing` | `relativeStanding` | `RelativeStanding` | `getRelativeStanding()` | `RelativeStanding` | object? | Importance and temporal decay configuration |
| `active_from`     | `activeFrom`       | `ActiveFrom`   | `getActiveFrom()`    | `ActiveFrom`   | string  | ISO 8601 — when memory becomes valid |
| `active_to`       | `activeTo`         | `ActiveTo`     | `getActiveTo()`      | `ActiveTo`     | string? | ISO 8601 — when memory expires       |
| `created_at`      | `createdAt`        | `CreatedAt`    | `getCreatedAt()`     | `CreatedAt`    | string  | Instant millis, `2026-06-01T10:20:30.123Z` |
| `updated_at`      | `updatedAt`        | `UpdatedAt`    | `getUpdatedAt()`     | `UpdatedAt`    | string  | Instant millis, same form as `created_at`  |

Responses return `scope.conversation_id` in the service's normalized form (`cnv_` + 16 hex chars); filters accept either form.

> Python fields use `snake_case`; TypeScript fields use `camelCase`; Go and C# fields use `PascalCase`; Java uses `getFieldName()` getter methods.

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
