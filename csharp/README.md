---
type: Overview
title: smritea SDK — C#
status: stable
tags:
- readme
stale_after: 2026-12-31
generated:
  by: Tushar Dwivedi
  at: 2026-08-25T00:00:00Z
---

# smritea SDK — C#


| Section | What it covers |
|---------|----------------|
| [Installation](#installation) | Install the NuGet package; requires .NET 10 |
| [Get your API key](#get-your-api-key) | Sign up at smritea.ai — free account, no credit card required |
| [Quickstart](#quickstart) | Store a document and a conversation, then search |
| [Constructor](#constructor) | Client options, `IDisposable`, the default timeout and retries |
| [Methods](#methods) | `AddAsync`, `AddConversationAsync`, `GetIngestionJobAsync`, `SearchAsync`, `GetAsync`, `DeleteAsync`, `GetAllAsync` |
| [Instant text](#instant-text) | The text form of every time input and output |
| [Result types](#result-types) | Real type names behind `Memory` and `SearchResult`, and the types that the add calls and `GetIngestionJobAsync` return |
| [Relative standing](#relative-standing) | Importance and decay of what you store |
| [Error handling](#error-handling) | Exception types, timeouts and retry on HTTP 429 |
| [Request IDs](#request-ids) | The server request ID on every exception |
| [Input types](#input-types) | Public members of `Message`, `SearchScope`, `RelativeStanding` and `Decay` |
| [`SearchScope`](#searchscope) | Narrow a search to one document or source type |
| [`Memory` type reference](#memory-type-reference) | Properties of a stored memory |
| [Search result memory reference](#search-result-memory-reference) | Properties of the memory inside a search result |
| [`IngestionJobHandle` reference](#ingestionjobhandle-reference) | Properties returned by `AddAsync` and `AddConversationAsync` |
| [`PublicIngestionJobView` reference](#publicingestionjobview-reference) | Properties returned by `GetIngestionJobAsync` |

C# SDK for the [smritea](https://smritea.ai) AI memory system.

**[Get a free API key →](https://smritea.ai)**

---

## Installation

```bash
dotnet add package Smritea.Sdk
```

Requires .NET 10. The package targets `net10.0` only, so a project on .NET 8 or 9 cannot reference it.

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

```csharp
using Smritea.Sdk;

using var client = new SmriteaClient(
    apiKey: Environment.GetEnvironmentVariable("SMRITEA_API_KEY")!,
    appId: Environment.GetEnvironmentVariable("SMRITEA_APP_ID")!
);

// Store a document (a note, a page, a file's text). The server accepts it and returns the handle of an ingestion job.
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

## Constructor

```csharp
using Smritea.Sdk;

using var client = new SmriteaClient(
    apiKey: "smrt_<prefix>_<secret>",           // required
    appId: "app_...",                           // required
    baseUrl: "https://api-us.smritea.ai",         // optional, default shown
    maxRetries: 2,                              // optional, default 2; 0 disables retry
    traceId: "checkout-flow-7f3a9c"             // optional, default null
);
```

| Parameter | Type | Default | Description |
|---|---|---|---|
| `apiKey` | `string` | required | Your API key (`smrt_<prefix>_<secret>`) |
| `appId` | `string` | required | Your App ID (`app_...`), sent with every request |
| `baseUrl` | `string?` | `https://api-us.smritea.ai` | Base URL of the smritea API |
| `maxRetries` | `int` | `2` | Retries on HTTP 429. `0` disables retry |
| `traceId` | `string?` | `null` | Trace ID sent as the `X-Trace-ID` header on every call |

When set, `traceId` must be 8-100 characters long and contain only ASCII letters, digits, dots (`.`),
underscores (`_`), colons (`:`) or hyphens (`-`). An invalid value throws `ArgumentException` when the client
is constructed. Leave it unset to send no `X-Trace-ID` header.

### Your own `HttpClient`

To send every request through your own `HttpClient` (your handler, proxy or TLS settings), use the
six-argument constructor. This overload has no default values, so pass all six arguments. Named arguments
are fine, but none may be left out:

```csharp
using Smritea.Sdk;

var http = new HttpClient { Timeout = TimeSpan.FromSeconds(30) };
using var client = new SmriteaClient(
    apiKey: "smrt_<prefix>_<secret>",
    appId: "app_...",
    baseUrl: null,          // null: https://api-us.smritea.ai
    maxRetries: 2,
    traceId: null,
    httpClient: http);
```

`new SmriteaClient(apiKey: k, appId: a, httpClient: h)` does not compile. Pass `null` for `httpClient` (or
use the five-argument form) to let the SDK create its own client. `Dispose` never disposes the `HttpClient`
you supply; you own its life cycle.

### Dispose and reuse

`SmriteaClient` implements `IDisposable`. `Dispose` releases the two generated API clients it holds. Create
one instance and reuse it for all calls; wrap it in `using` (as above) or dispose it when your app stops.

### Timeout

When the SDK builds its own HTTP client, it limits each HTTP exchange to `SmriteaClient.DefaultTimeout` (10
seconds, a public `TimeSpan`). The 10 seconds cover one exchange from sending the request until the whole
response body is read. A retry after HTTP 429 starts a new exchange with a new budget, and the retry sleep is
not counted. A timeout is never retried.

There is no timeout parameter. A `HttpClient` you supply gets no SDK timeout: only its own
`HttpClient.Timeout` and the `CancellationToken` of the call limit a request. To use another limit, supply a
client configured with it. See [Error handling](#error-handling) for the exception a timeout throws.

### Result types

`AddAsync` and `AddConversationAsync` return `IngestionJobHandle`, and `GetIngestionJobAsync` returns
`PublicIngestionJobView`. Both types are in the `Smritea.Internal.Autogen.Model` namespace. The names `Memory` and `SearchResult` used in this README are `global using` aliases that are
visible only inside the SDK's own compilation. They do not exist in your code. Use `var`, or the real types
from the same namespace:

| Name used in this README | Real type |
|---|---|
| `Memory` | `MemoryResponse` |
| `SearchResult` | `SearchMemoryResponse` |

The examples below use `var`.

---

## Methods

### `AddAsync` — Store a document

```csharp
using Smritea.Sdk;

var result = await client.AddAsync("User prefers concise replies",
    new AddOptions()
        .WithDocumentIdentifier("support-notes-2026")                                   // optional
        .WithMetadata(new Dictionary<string, object> { ["source"] = "chat" })           // optional
        .WithRelativeStanding(new RelativeStanding()                                    // optional
            .WithImportance(0.8f)
            .WithDecay(new Decay().WithFunction("exponential").WithRatePerDay(0.05f))));
Console.WriteLine($"{result.JobId} {result.Status}"); // job_... IngestionJobStatusQueued
```

`AddAsync` returns an `IngestionJobHandle` (see the [`IngestionJobHandle` reference](#ingestionjobhandle-reference)).
The server answers HTTP 202 and extracts the facts in an ingestion job. The handle holds that job's
`JobId` and `Status`. `JobId` identifies a job. It is not the ID of the document.
A call that is not a duplicate makes a new job. A duplicate makes no job: see
[Duplicate documents](#duplicate-documents).

| `AddOptions` method | Type | Default | Description |
|---|---|---|---|
| `WithDocumentIdentifier(v)` | `string` | generated | Your own identifier for the document |
| `WithMetadata(v)` | `Dictionary<string, object>` | `null` | Key-value dictionary; values must be string, integer or float |
| `WithRelativeStanding(v)` | `RelativeStanding` | `null` | Importance and decay configuration (see [Relative standing](#relative-standing)) |

`AddAsync` takes no actor and no event time: a document is saved whole. To attribute text to a speaker or to
give it a time, store it with `AddConversationAsync`.

### Instant text

Every time input (`SearchOptions` time filters, `Message.WithEventOccurredAt`), and the `ActiveFrom` and `ActiveTo` outputs, is a `string` that carries the canonical Instant
text: RFC 3339, UTC, suffix `Z`, whole seconds, for example `2026-06-01T00:00:00Z`. The SDK sends and returns the text as given and never converts it
to `DateTime` or `DateTimeOffset`. A fraction of a second is truncated by the server, not rejected. Text that is
not an Instant, a UTC offset (`+00:00` included) among it, is rejected with HTTP 400 and the code `INVALID_INSTANT` (a `SmriteaBadRequestException`).

### Relative standing

`RelativeStanding` sets the importance of what you store and how its relevance decays as it ages. The `Decay` object
holds the decay function and exactly the one parameter that belongs to it:

| `Function` | Parameter | Meaning |
|---|---|---|
| `"none"` | none | The memory does not decay |
| `"exponential"` | `WithRatePerDay(v)`, greater than 0 | Bigger is faster decay |
| `"linear"` | `WithZeroAfterDays(v)`, greater than 0 | Days until the weight reaches 0; bigger is slower decay |
| `"gaussian"` | `WithScaleDays(v)`, greater than 0 | Days at which the weight is about 0.37; bigger is slower decay |

```csharp
using Smritea.Sdk;

var standing = new RelativeStanding()
    .WithImportance(0.9f)
    .WithDecay(new Decay().WithFunction("exponential").WithRatePerDay(0.05f));
await client.AddAsync("User prefers concise replies", new AddOptions().WithRelativeStanding(standing));
```

On the wire this is `{"importance": 0.9, "decay": {"function": "exponential", "rate_per_day": 0.05}}`. A
missing parameter, a parameter that belongs to another function, or a value that is not a finite number greater
than 0 throws `ArgumentException` before any request is sent. An omitted importance uses the server default of 1.0.

---

### `AddConversationAsync` — Store a conversation

```csharp
using Smritea.Sdk;

var result = await client.AddConversationAsync(
    new[]
    {
        new Message("alice", "user", "I moved to Berlin in March").WithActorName("Alice")
            .WithEventOccurredAt("2026-05-20T18:05:00Z"),
        new Message("assistant-1", "agent", "Congratulations on the move"),
    },
    new AddOptions().WithDocumentIdentifier("chat-42"));   // optional
Console.WriteLine($"{result.JobId} {result.Status}"); // job_... IngestionJobStatusQueued
```

`AddConversationAsync` returns an `IngestionJobHandle`, the same type as `AddAsync`; see the
[`IngestionJobHandle` reference](#ingestionjobhandle-reference). A call that is not a duplicate makes a new job with its own `JobId`.
The handle holds no memories: the extraction runs in the job after the server accepts the request. It takes the same `AddOptions` as `AddAsync`. `AddConversationAsync` rejects a null list, an empty list, or a list
with a null element with a `SmriteaBadRequestException` (HTTP status 400, code `INVALID_MESSAGES`), before any request is sent.
A message whose `actorType` is not `"user"`, `"agent"` or `"system"` throws `ArgumentException`, also before any request is sent.

| `Message` member | Type | Description |
|---|---|---|
| `new Message(actorId, actorType, content)` | `string`, `string`, `string` | Required. `actorType` is `"user"` \| `"agent"` \| `"system"`. |
| `WithActorName(v)` | `string` | Display name of the speaker |
| `WithEventOccurredAt(v)` | `string` | When the message happened, as [Instant text](#instant-text). Relative words in the message resolve from it. |

All methods accept an optional `CancellationToken` as the last parameter.

---

### `GetIngestionJobAsync` — Read the state of an ingestion job

```csharp
var job = await client.AddAsync("Alice is a vegetarian and loves hiking");

// One call reads the state of the job once. It does not wait.
var view = await client.GetIngestionJobAsync(job.JobId);
Console.WriteLine($"{view.JobId} {view.Status}"); // job_... IngestionJobStatusQueued
```

`GetIngestionJobAsync(jobId, ct)` reads the state of one ingestion job and returns a `PublicIngestionJobView` (see
the [`PublicIngestionJobView` reference](#publicingestionjobview-reference)). It works for the job of
`AddAsync` and for the job of `AddConversationAsync`. It sends one request and returns what the server answered.
It does not wait, and it has no loop, delay or timeout parameter: while the status is `IngestionJobStatusQueued` or
`IngestionJobStatusProcessing`, call it again yourself. Stop when the status is `IngestionJobStatusCompleted` or
`IngestionJobStatusFailed`.

```csharp
using Smritea.Internal.Autogen.Model;

var job = await client.AddAsync("Alice is a vegetarian and loves hiking");

PublicIngestionJobView view;
do
{
    await Task.Delay(TimeSpan.FromSeconds(1));
    view = await client.GetIngestionJobAsync(job.JobId);
}
while (view.Status is IngestionJobStatus.IngestionJobStatusQueued or IngestionJobStatus.IngestionJobStatusProcessing);

if (view.Status == IngestionJobStatus.IngestionJobStatusCompleted && view.Result?.Memories != null)
{
    foreach (var memory in view.Result.Memories)
        Console.WriteLine($"{memory.Id} {memory.Content}");
}
else
{
    Console.WriteLine($"{view.Error} (retryable: {view.Retryable})");
}
```

The call sends the app ID, the API key and the Trace ID like every other call, retries on HTTP 429 like every other
call, and throws the same [exceptions](#error-handling). An unknown job ID throws `SmriteaNotFoundException`.

---

### `SearchAsync` — Semantic search

```csharp
using Smritea.Sdk;

var results = await client.SearchAsync("dietary restrictions",
    new SearchOptions()
        .WithScope(new SearchScope().WithSourceType("conversation"))
        .WithLimit(5));
foreach (var r in results)
    Console.WriteLine($"{r.Score}  {r.Memory.Content}");
```

`SearchAsync(string query, SearchOptions? opts = null, CancellationToken ct = default)` takes the search text as
its first parameter. It is required and is not part of `SearchOptions`. The call returns an `IReadOnlyList` of
`SearchResult`, empty when nothing matches.

Results are ordered by relevance (descending). Each result exposes `Score` (0.0–1.0) and `Memory`, a smaller
memory object that holds only `ActiveFrom`, `ActiveTo`, `Content`, `Id`, `Metadata` and `Scope` (see the
[search result memory reference](#search-result-memory-reference)). It has no `AppId`, `RelativeStanding`,
`CreatedAt` or `UpdatedAt`; call `GetAsync` with its `Id` to read the full memory.

`WithLimit(v)` sets the number of results. It must not exceed the server's `top_n_max` (default 20); a larger
value returns a 400 error. Omit it to use the app's `top_n`.

| `SearchOptions` method | Type | Default | Description |
|---|---|---|---|
| `WithScope(v)` | `SearchScope` | `null` | Filter by document ID or source type (see [`SearchScope`](#searchscope)) |
| `WithLimit(v)` | `int` | app default | Max results to return; at most the server's `top_n_max` |
| `WithGraphDepth(v)` | `int` | `null` | Graph traversal depth, 1 to 5 |
| `WithFromTime(v)` | `string` | `null` | Start of the Time filter, as [Instant text](#instant-text). Cannot be combined with `WithValidAt`. |
| `WithToTime(v)` | `string` | `null` | End of the Time filter, as Instant text. Cannot be combined with `WithValidAt`. |
| `WithValidAt(v)` | `string` | `null` | Instant as Instant text; returns memories whose Validity window contains it |
| `WithMethod(v)` | `string` | app default | `"quick_search"` \| `"deep_search"` \| `"context_aware_search"` |
| `WithRerankerType(v)` | `string` | app default | Applies to `deep_search` only. One of `"rrf"`, `"mmr"`, `"temporal"`, `"cross_encoder"`, `"node_distance"`, `"rrf_temporal"`, `"cross_encoder_temporal"` |
| `WithMetadataFilter(v)` | `Dictionary<string, object>` | `null` | Operator filter over memory metadata |
| `WithSpeakerActorId(v)` | `string` | `null` | Who is asking. Never filters results. |

An unknown `WithRerankerType` value (or an unknown `WithMethod` value) throws `ArgumentException` before any
request is sent. Matching is case-insensitive.

---

### `GetAsync` — Retrieve a memory by ID

```csharp
var memory = await client.GetAsync("mem_abc123");
Console.WriteLine($"{memory.Content} {memory.CreatedAt}");
// Throws SmriteaNotFoundException if the ID does not exist
```

---

### `DeleteAsync` — Delete a memory by ID

```csharp
await client.DeleteAsync("mem_abc123");
// Throws SmriteaNotFoundException if the ID does not exist
```

---

### `GetAllAsync` — List all memories

> **Not yet implemented.** Throws `NotImplementedException`.
> Use `SearchAsync()` with a broad query as a workaround:

```csharp
using Smritea.Sdk;

var results = await client.SearchAsync("",
    new SearchOptions().WithLimit(20));
```

---

## Error handling

```csharp
using Smritea.Sdk;

try
{
    var results = await client.SearchAsync("preferences",
        new SearchOptions().WithScope(new SearchScope().WithSourceType("document")));
}
catch (SmriteaUnauthorizedException)
{
    Console.WriteLine("Check your API key");
}
catch (SmriteaTooManyRequestsException ex)
{
    Console.WriteLine($"Rate limited — retry after {ex.RetryAfter}s");
}
catch (SmriteaPaymentRequiredException)
{
    Console.WriteLine("Plan quota exceeded");
}
catch (SmriteaException ex)
{
    Console.WriteLine($"Unexpected error: {ex.Message} (code={ex.Code}, retryable={ex.Retryable})");
}
```

| Exception | HTTP | When |
|---|---|---|
| `SmriteaBadRequestException` | 400 | Invalid request parameters, including malformed Instant text (code `INVALID_INSTANT`) |
| `SmriteaUnauthorizedException` | 401 | Invalid or missing API key |
| `SmriteaPaymentRequiredException` | 402 | Organisation quota exceeded |
| `SmriteaForbiddenException` | 403 | Authenticated but not permitted to perform this action |
| `SmriteaNotFoundException` | 404 | Memory ID does not exist |
| `SmriteaConflictException` | 409 | Request conflicts with the current state of the resource, for example a [duplicate document](#duplicate-documents) that has no job (code `DUPLICATE_DOCUMENT`) |
| `SmriteaUnprocessableException` | 422 | Well-formed request that is semantically invalid |
| `SmriteaTooManyRequestsException` | 429 | Rate limit hit — check `.RetryAfter` |
| `SmriteaDeserializationException` | — | Server returned an unexpected response body |
| `SmriteaException` | other | Unexpected server error (5xx / unknown) |

Every exception carries these properties:

| Property | Type | Description |
|---|---|---|
| `Code` | `string?` | The server's machine-readable wire code; `"INTERNAL_ERROR"` when none is given |
| `HTTPStatus` | `int?` | The HTTP status code; `null` when there is none |
| `Retryable` | `bool` | `true` when the server marked the error retryable |
| `Body` | `object?` | The full parsed response body; `null` when not available |
| `RequestId` | `string?` | See [Request IDs](#request-ids) |

`SmriteaTooManyRequestsException` adds `RetryAfter` (`int?`, seconds), read from the `Retry-After` response header.

### Duplicate documents

A duplicate create has the same document identifier or the same content hash as a document that is already
ingested. It makes no new job.

- The document has a job: the call returns the handle of its latest job. The HTTP status is 202. `Status` is the
  status of that job.
- The document has no job: the call throws `SmriteaConflictException` (HTTP 409, code `DUPLICATE_DOCUMENT`,
  message "This document is already ingested. No new ingestion job was created.").

### Retry on HTTP 429

The SDK retries only HTTP 429. Other errors are thrown at once.

- `maxRetries` defaults to 2. A negative value is treated as 0, which turns retry off.
- The sleep before a retry is 90 % of the `Retry-After` header, when the server sends one above 0. Otherwise it is
  `1s * 2^attempt` with plus or minus 25 % random jitter.
- Each sleep is capped at 30 seconds.
- When the retries run out, the last `SmriteaTooManyRequestsException` is thrown with `RetryAfter` set from the
  last response, so you can apply your own backoff.

### Timeouts

A call that exceeds the [timeout](#timeout) does not throw a `SmriteaException`. It throws
`TaskCanceledException` from the generated client, and its `InnerException` is a `TimeoutException`. So
`catch (SmriteaException)` does not catch it.

```csharp
using Smritea.Sdk;

try
{
    var results = await client.SearchAsync("preferences");
}
catch (TaskCanceledException ex) when (ex.InnerException is TimeoutException)
{
    Console.WriteLine("The request timed out");
}
catch (SmriteaException ex)
{
    Console.WriteLine($"smritea error: {ex.Code}");
}
```

### Request IDs

Every exception also carries `RequestId`, the server-assigned ID for the failed call. It is read from the
`request_id` field of the error body when present and non-empty, otherwise from the `X-Request-ID` response
header. It is `null` when neither is available.

```csharp
using Smritea.Sdk;

try
{
    await client.DeleteAsync("mem_abc123");
}
catch (SmriteaException e)
{
    Console.WriteLine(e.RequestId);
}
```

---

## Input types

Each type below is built with a constructor or with chained `With*` methods, as in the examples above.

| Type | Member | Type | Description |
|---|---|---|---|
| `Message` | `ActorId` | `string` | Speaker identifier (constructor argument). Max 64 characters. |
| `Message` | `ActorType` | `string` | `"user"` \| `"agent"` \| `"system"` (constructor argument) |
| `Message` | `Content` | `string` | Message text (constructor argument) |
| `Message` | `ActorName` | `string?` | Display name; set with `WithActorName(v)` |
| `Message` | `EventOccurredAt` | `string?` | [Instant text](#instant-text); set with `WithEventOccurredAt(v)` |
| `SearchScope` | `DocumentId` | `string?` | See [`SearchScope`](#searchscope) |
| `SearchScope` | `SourceType` | `string?` | See [`SearchScope`](#searchscope) |
| `RelativeStanding` | `Importance` | `float?` | 0.0 to 1.0; higher ranks higher. Set with `WithImportance(v)` |
| `RelativeStanding` | `Decay` | `Decay?` | Set with `WithDecay(v)` |
| `Decay` | `Function` | `string?` | `"none"` \| `"exponential"` \| `"linear"` \| `"gaussian"`; set with `WithFunction(v)` |
| `Decay` | `RatePerDay` | `float?` | Greater than 0; only with `"exponential"` |
| `Decay` | `ZeroAfterDays` | `float?` | Greater than 0; only with `"linear"` |
| `Decay` | `ScaleDays` | `float?` | Greater than 0; only with `"gaussian"` |

---

## SearchScope

`new SearchScope()` builds the filter passed to `WithScope(...)` on `SearchOptions`. Every field is optional.
Each field is set through a chained method. A search never filters by actor.

| Method | Type | Description |
|---|---|---|
| `WithDocumentId(v)` | `string` | Only memories of this document. A `doc_...` id or your own document identifier. Max 255 characters. |
| `WithSourceType(v)` | `string` | `"conversation"` \| `"document"` \| `"api"` |

## `Memory` type reference

| Property | Type | Description |
|---|---|---|
| `Id` | `string?` | Memory ID (`mem_...`) |
| `AppId` | `string?` | App this memory belongs to |
| `Content` | `string?` | Memory text |
| `Scope` | `MemoryResponseScope?` | Who said it and where it came from: `ActorId`, `ActorType`, `ActorName`, `DocumentId`, `ChunkId`, `SourceType`. |
| `Metadata` | `Object` | The key-value pairs you stored. The input is a `Dictionary<string, object>`; the output is typed as `Object` |
| `RelativeStanding` | `RelativeStandingConfig?` | Importance and temporal decay configuration. Its `Decay` holds the function and its one parameter. |
| `ActiveFrom` | `string?` | Start of the Validity window, as [Instant text](#instant-text) |
| `ActiveTo` | `string?` | End of the Validity window, as Instant text; `null` when open-ended |
| `CreatedAt` | `string?` | Creation time, Instant millis text such as `2026-06-01T10:20:30.123Z` |
| `UpdatedAt` | `string?` | Last update time, same form as `CreatedAt` |

## Search result memory reference

`SearchResult.Memory` is a smaller object than `Memory`. It has no `AppId`, `RelativeStanding`, `CreatedAt`
or `UpdatedAt`.

| Property | Type | Description |
|---|---|---|
| `Id` | `string` | Memory ID (`mem_...`) |
| `Content` | `string` | Memory text |
| `Scope` | `MemoryResponseScope` | Same scope object as in the `Memory` table |
| `Metadata` | `Object` | The stored key-value pairs. Typed as `Object` on output |
| `ActiveFrom` | `string` | Start of the Validity window, as [Instant text](#instant-text) |
| `ActiveTo` | `string` | End of the Validity window, as Instant text; `null` when open-ended |

## `IngestionJobHandle` reference

The result of `AddAsync` and `AddConversationAsync`: the handle of an ingestion job, answered with HTTP 202.
A call that is not a duplicate makes a new job. A duplicate returns the handle of the latest job of that document.

| Property | Type | Description |
|---|---|---|
| `JobId` | `string` | ID of the job, with the prefix `job_`. It is not a document ID |
| `Status` | `IngestionJobStatus` | Status of that job when the server answered. The enum members are `IngestionJobStatusQueued`, `IngestionJobStatusProcessing`, `IngestionJobStatusCompleted` and `IngestionJobStatusFailed` |

The generated models carry no nullability annotations, so these property types are shown without `?`.

## `PublicIngestionJobView` reference

The result of `GetIngestionJobAsync`: the state of one ingestion job, for both create calls.

| Property | Type | Description |
|---|---|---|
| `JobId` | `string` | ID of the job, with the prefix `job_` |
| `DocumentId` | `string` | ID of the document of the job |
| `Status` | `IngestionJobStatus` | `IngestionJobStatusQueued`, `IngestionJobStatusProcessing`, `IngestionJobStatusCompleted` or `IngestionJobStatusFailed` |
| `Error` | `string` | The error text of a failed job; `null` otherwise |
| `Retryable` | `bool` | Whether a failed job may be tried again; `false` otherwise |
| `Result` | `CreateMemoryResponse` | The result of a completed job; `null` when the server sends none. It holds `Memories` (a list of `MemoryResponse` with full content), `ExplicitSkip`, `FactsExtracted`, `SkippedCount` and `UpdatedCount` |
| `Document` | `DocumentView` | The document of the job: `DocumentId`, `DocumentIdentifier`, `Kind`, `State`, `ContentOmitted` and `StorageUrl`. `State` is `pending`, `ingested`, `completed`, `archived` or `emptied`. `null` when the server sends none |

The generated models carry no nullability annotations, so these property types are shown without `?`.
