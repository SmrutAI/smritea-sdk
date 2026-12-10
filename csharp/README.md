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
| [Installation](#installation) | Requires .NET 8+. |
| [Get your API key](#get-your-api-key) | Sign up at smritea.ai — free account, no credit card required |
| [Quickstart](#quickstart) | Quickstart |
| [Constructor](#constructor) | Constructor |
| [Methods](#methods) | Methods |
| [Error handling](#error-handling) | Error handling |
| [`Memory` type reference](#memory-type-reference) | Memory type reference |

C# SDK for the [smritea](https://smritea.ai) AI memory system.

**[Get a free API key →](https://smritea.ai)**

---

## Installation

```bash
dotnet add package Smritea.Sdk
```

Requires .NET 8+.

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

## Constructor

```csharp
using Smritea.Sdk;

var client = new SmriteaClient(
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
| `httpClient` | `HttpClient?` | `null` | Sends every request (your own handler, proxy, TLS or timeout). `null`: the SDK creates its own. `Dispose` does not dispose this client. Sixth constructor parameter |

When set, `traceId` must be 8-100 characters long and contain only ASCII letters, digits, dots (`.`),
underscores (`_`), colons (`:`) or hyphens (`-`). An invalid value throws `ArgumentException` when the client
is constructed. Leave it unset to send no `X-Trace-ID` header.

---

## Methods

### `AddAsync` — Store a memory

```csharp
using Smritea.Sdk;

var result = await client.AddAsync("User prefers concise replies",
    new AddOptions()
        .WithScope(new MemoryScope()
            .WithActorId("alice")                                      // explicit actor ID
            .WithActorType("user")                                     // "user" | "agent" | "system"
            .WithConversationId("conv_123"))                           // optional
        .WithMetadata(new Dictionary<string, object> { ["source"] = "chat" }));  // optional
Console.WriteLine(result.Memories[0].Id); // mem_...
```

`AddAsync` returns a `MemoryCreationResult`. One call can store several facts, so read each one from `Memories`.

| `AddOptions` method | Type | Default | Description |
|---|---|---|---|
| `WithScope(v)` | `MemoryScope` | `null` | Actor and conversation context (see the scope methods below) |
| `WithMetadata(v)` | `Dictionary<string, object>` | `null` | Key-value dictionary; values must be string, integer or float |
| `WithEventOccurredAt(v)` | `string` | `null` | The Instant the event in the text happened, as Instant text (see [Instant text](#instant-text)), for example `2026-05-20T18:05:00Z`. Relative words resolve from it. A fact with no date of its own gets it as `ActiveFrom`. When `null`, relative words resolve from the server's current time and `ActiveFrom` stays empty for such a fact. |
| `WithRelativeStanding(v)` | `RelativeStanding` | `null` | Importance and decay configuration (see [Relative standing](#relative-standing)) |

### Instant text

Every time input, and the `ActiveFrom` and `ActiveTo` outputs, is a `string` that carries the canonical Instant
text: RFC 3339, UTC, suffix `Z`, whole seconds, for example `2026-06-01T00:00:00Z`. The SDK sends and returns the text as given and never converts it
to `DateTime` or `DateTimeOffset`. A fraction of a second is truncated by the server, not rejected. Text that is
not an Instant, a UTC offset (`+00:00` included) among it, is rejected with HTTP 400 and the code `INVALID_INSTANT` (a `SmriteaBadRequestException`).

### Relative standing

`RelativeStanding` sets the importance of a memory and how its relevance decays as it ages. The `Decay` object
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

`new MemoryScope()` sets the scope fields through chained methods. Every field is optional.

| `MemoryScope` method | Type | Description |
|---|---|---|
| `WithActorId(v)` | `string` | Actor ID. Pair it with `WithActorType`. |
| `WithActorType(v)` | `string` | `"user"` \| `"agent"` \| `"system"` |
| `WithActorName(v)` | `string` | Display name |
| `WithConversationId(v)` | `string` | Conversation ID. Cannot be combined with participant IDs. |
| `WithSourceType(v)` | `string` | `"conversation"` \| `"document"` \| `"api"` |
| `WithParticipantIds(v)` | `IReadOnlyList<string>` | Search only: every listed actor took part. Cannot be combined with a conversation ID. |

All methods accept an optional `CancellationToken` as the last parameter.

---

### `SearchAsync` — Semantic search

```csharp
using Smritea.Sdk;

var results = await client.SearchAsync("dietary restrictions",
    new SearchOptions()
        .WithScope(new MemoryScope().WithActorId("alice").WithActorType("user"))
        .WithLimit(5));
foreach (var r in results)
    Console.WriteLine($"{r.Score}  {r.Memory.Content}");
```

Results are ordered by relevance (descending). Each result exposes `Score` (0.0–1.0) and `Memory`, which holds the memory fields such as `Content` and `Id`.

| `SearchOptions` method | Type | Default | Description |
|---|---|---|---|
| `query` | `string` | required | Search text |
| `WithScope(v)` | `MemoryScope` | `null` | Filter by actor, conversation, source type or participants |
| `WithLimit(v)` | `int` | app default | Max results to return; at most the server's `top_n_max` |
| `WithGraphDepth(v)` | `int` | `null` | Graph traversal depth, 1 to 5 |
| `WithFromTime(v)` | `string` | `null` | Start of the Time filter, as [Instant text](#instant-text). Cannot be combined with `WithValidAt`. |
| `WithToTime(v)` | `string` | `null` | End of the Time filter, as Instant text. Cannot be combined with `WithValidAt`. |
| `WithValidAt(v)` | `string` | `null` | Instant as Instant text; returns memories whose Validity window contains it |
| `WithMethod(v)` | `string` | app default | `"quick_search"` \| `"deep_search"` \| `"context_aware_search"` |
| `WithRerankerType(v)` | `string` | app default | Applies to `deep_search` only |
| `WithMetadataFilter(v)` | `Dictionary<string, object>` | `null` | Operator filter over memory metadata |
| `WithSpeakerActorId(v)` | `string` | `null` | Who is asking. Never filters results. |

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
    new SearchOptions()
        .WithScope(new MemoryScope().WithActorId("alice").WithActorType("user"))
        .WithLimit(20));
```

`limit` must not exceed the server's `top_n_max` (default 20); a larger value returns a 400 error. Omit it to use the app's `top_n`.

---

## Error handling

```csharp
using Smritea.Sdk;

try
{
    var results = await client.SearchAsync("preferences",
        new SearchOptions().WithScope(
            new MemoryScope().WithActorId("alice").WithActorType("user")));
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
| `SmriteaConflictException` | 409 | Request conflicts with the current state of the resource |
| `SmriteaUnprocessableException` | 422 | Well-formed request that is semantically invalid |
| `SmriteaTooManyRequestsException` | 429 | Rate limit hit — check `.RetryAfter` |
| `SmriteaDeserializationException` | — | Server returned an unexpected response body |
| `SmriteaException` | other | Unexpected server error (5xx / unknown) |

Every exception carries `Code` (the server's machine-readable wire code), `HTTPStatus`, `Retryable`,
and `Body` (the full parsed response body).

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

## MemoryScope

`new MemoryScope()` builds the actor and conversation context passed to `WithScope(...)` on `AddOptions` and
`SearchOptions`. Every field is optional. Each field is set through a chained method.

| Method | Type | Description |
|---|---|---|
| `WithActorId(v)` | `string` | Actor identifier, max 64 characters. Pair it with `WithActorType`. |
| `WithActorType(v)` | `string` | `"user"` \| `"agent"` \| `"system"` |
| `WithActorName(v)` | `string` | Display name, max 255 characters. |
| `WithConversationId(v)` | `string` | Conversation thread, max 64 characters. Cannot be combined with `WithParticipantIds`. |
| `WithSourceType(v)` | `string` | `"conversation"` \| `"document"` \| `"api"` |
| `WithParticipantIds(v)` | `IReadOnlyList<string>` | Finds memories from conversations in which all listed actors took part. Each ID is 1–64 characters. Cannot be combined with `WithConversationId`. Used by search. |

## `Memory` type reference

| Property | Type | Description |
|---|---|---|
| `Id` | `string?` | Memory ID (`mem_...`) |
| `AppId` | `string?` | App this memory belongs to |
| `Content` | `string?` | Memory text |
| `Scope` | `MemoryScope?` | Actor and conversation context. Its methods are listed in the [scope parameters table](#memoryscope). |
| `Metadata` | `Dictionary<string, object>?` | Arbitrary key-value pairs |
| `RelativeStanding` | `RelativeStandingConfig?` | Importance and temporal decay configuration. Its `Decay` holds the function and its one parameter. |
| `ActiveFrom` | `string?` | Start of the Validity window, as [Instant text](#instant-text) |
| `ActiveTo` | `string?` | End of the Validity window, as Instant text; `null` when open-ended |
| `CreatedAt` | `string?` | Creation time, Instant millis text such as `2026-06-01T10:20:30.123Z` |
| `UpdatedAt` | `string?` | Last update time, same form as `CreatedAt` |
