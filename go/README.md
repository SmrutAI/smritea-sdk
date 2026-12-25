---
type: Overview
title: smritea SDK — Go
status: stable
tags:
- readme
stale_after: 2027-04-15
generated:
  by: Tushar Dwivedi
  at: 2026-12-19T00:00:00Z
---

# smritea SDK — Go


| Section | What it covers |
|---------|----------------|
| [Installation](#installation) | Install the module. Requires Go 1.22+. |
| [Get your API key](#get-your-api-key) | Create an app and export the API key and App ID |
| [Quickstart](#quickstart) | Store a conversation and a document, then search |
| [Constructor](#constructor) | `ClientConfig` options: base URL, trace ID, retries, HTTP client |
| [Methods](#methods) | `Add`, `AddConversation`, `GetIngestionJob`, `Search`, `Get`, `Delete`, `GetAll` and their options |
| [Error handling](#error-handling) | Typed errors and their fields |
| [Request IDs](#request-ids) | Read the server request ID of a failed call |
| [Retry](#retry) | Automatic retry on HTTP 429 |
| [Time values (Instant)](#time-values-instant) | Time input and output format |
| [`RelativeStanding` and `Decay`](#relative-standing-and-decay) | Importance and temporal decay |
| [`SearchScope`](#searchscope) | Document and source type filter for `Search` |
| [`Memory` type reference](#memory-type-reference) | Fields of a stored memory |
| [`SearchResult` type reference](#searchresult-type-reference) | Fields of a search hit |
| [`IngestionJobHandle` type reference](#ingestionjobhandle-type-reference) | Fields of the `Add` and `AddConversation` result |
| [`PublicIngestionJobView` type reference](#publicingestionjobview-type-reference) | Fields of the `GetIngestionJob` result |

Go SDK for the [smritea](https://smritea.ai) AI memory system.

**[Get a free API key →](https://smritea.ai)**

---

## Installation

```bash
go get github.com/SmrutAI/smritea-sdk/go
```

Requires Go 1.22+.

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
        fmt.Printf("%v  %v\n", r.GetScore(), r.Memory.GetContent())
    }
}
```

---

## Constructor

```go
import smritea "github.com/SmrutAI/smritea-sdk/go"

func newClient() *smritea.SmriteaClient {
    return smritea.NewClient(smritea.ClientConfig{
        APIKey:     "smrt_<prefix>_<secret>",   // required
        AppID:      "app_...",                  // required
        BaseURL:    "https://api-us.smritea.ai",   // optional, default shown
        TraceID:    "checkout-flow-7f3a",       // optional; 8-100 chars of A-Z, a-z, 0-9, '.', '_', ':', '-'
        MaxRetries: smritea.Int(2),             // optional; nil = default 2; smritea.Int(0) disables retry; a negative value counts as 0
    })
}
```

`TraceID` (optional) is sent as the `X-Trace-ID` header on every request, including retries. It must be
8-100 bytes long and contain only `A-Z`, `a-z`, `0-9`, `.`, `_`, `:`, or `-`.

An invalid `TraceID` does not stop the constructor: `NewClient` still returns a client, but every method
returns a `*SmriteaBadRequestError` (HTTP 400) with `Code` `"INVALID_TRACE_ID"` (constant
`smritea.ErrCodeInvalidTraceID`) and sends no request. `errors.As` to `*SmriteaError` does not match it; use
`*SmriteaBadRequestError` instead.

`HTTPClient` (optional, `*http.Client`) sends every request exactly as given: set your own transport, proxy, TLS
or timeout. The SDK adds no timeout to it and never closes it. `nil` makes the SDK create a client whose
`Timeout` is 10 seconds (`smritea.DefaultTimeout`), which bounds one HTTP exchange including the response body.

---

## Methods

### `Add` — Store a document

```go
import (
    "context"
    "fmt"
    "log"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func addDocument(ctx context.Context, client *smritea.SmriteaClient) {
    result, err := client.Add(ctx, "Our refund window is 30 days from delivery.",
        smritea.NewAddOptions().
            WithDocumentIdentifier("refund-policy").                    // optional
            WithMetadata(map[string]any{"source": "handbook"}).        // optional
            WithRelativeStanding(smritea.NewRelativeStanding().        // optional
                WithImportance(0.8).
                WithDecay(smritea.NewExponentialDecay(0.02))))
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(result.GetJobId(), result.GetStatus()) // job_... queued
}
```

`Add` returns a `*IngestionJobHandle`. See [`IngestionJobHandle` type reference](#ingestionjobhandle-type-reference).
The server answers 202 and ingests the document in the background, so the response holds no document and no memories.

| `AddOptions` method | Type | Default | Description |
|---|---|---|---|
| `content` | `string` | required | Document text |
| `WithDocumentIdentifier(v)` | `string` | generated | Your own identifier for the document |
| `WithMetadata(v)` | `map[string]any` | `nil` | Arbitrary key-value map |
| `WithRelativeStanding(v)` | `*RelativeStanding` | `nil` | Importance and temporal decay. See [`RelativeStanding` and `Decay`](#relative-standing-and-decay). |

---

### `AddConversation` — Store a conversation

```go
import (
    "context"
    "fmt"
    "log"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func addConversation(ctx context.Context, client *smritea.SmriteaClient) {
    result, err := client.AddConversation(ctx,
        []*smritea.Message{
            smritea.NewMessage("alice", "user", "I moved to Pune last month").
                WithActorName("Alice").
                WithEventOccurredAt("2026-05-20T18:05:00Z"), // optional
            smritea.NewMessage("assistant", "agent", "Noted"),
        },
        smritea.NewAddConversationOptions().
            WithDocumentIdentifier("standup-2026-05-20").               // optional
            WithMetadata(map[string]any{"channel": "chat"}))            // optional
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(result.GetJobId(), result.GetStatus()) // job_... queued
}
```

`messages` must hold at least one message and no `nil` element. Otherwise `AddConversation` returns a
`*SmriteaBadRequestError` (HTTP 400, `Code` `"INVALID_MESSAGES"`, constant `smritea.ErrCodeInvalidMessages`) and sends
no request. It returns a `*IngestionJobHandle`. See [`IngestionJobHandle` type reference](#ingestionjobhandle-type-reference).
The server answers 202 and extracts the memories in the background, so the response holds no memories.

| `Message` field or method | Type | Description |
|---|---|---|
| `NewMessage(actorID, actorType, content)` | `string`, `string`, `string` | Required. `actorType` is `"user"` \| `"agent"` \| `"system"`. |
| `WithActorName(v)` | `string` | Display name of the speaker |
| `WithEventOccurredAt(v)` | `string` | Instant when the message happened, for example `2026-05-20T18:05:00Z`. See [Time values](#time-values-instant). |

| `AddConversationOptions` method | Type | Default | Description |
|---|---|---|---|
| `messages` | `[]*Message` | required | The conversation, in order |
| `WithDocumentIdentifier(v)` | `string` | generated | Your own name for the conversation's document |
| `WithMetadata(v)` | `map[string]any` | `nil` | Arbitrary key-value map |
| `WithRelativeStanding(v)` | `*RelativeStanding` | `nil` | Importance and decay configuration; see [`RelativeStanding`](#relative-standing-and-decay) |

---

### `GetIngestionJob` — Read an ingestion job

```go
import (
    "context"
    "fmt"
    "time"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func readJob(ctx context.Context, client *smritea.SmriteaClient, jobID string) error {
    // GetIngestionJob reads the job once and returns at once. You poll.
    for {
        job, err := client.GetIngestionJob(ctx, jobID)
        if err != nil {
            return err
        }
        switch job.GetStatus() {
        case "completed":
            if job.HasResult() {
                result := job.GetResult()
                for _, memory := range result.GetMemories() {
                    fmt.Println(memory.GetId(), memory.GetContent())
                }
            }
            return nil
        case "failed":
            fmt.Println(job.GetError(), job.GetRetryable())
            return nil
        }
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-time.After(time.Second):
        }
    }
}
```

`GetIngestionJob` reads the state of one ingestion job and returns a `*PublicIngestionJobView`. Pass the job id
from the `IngestionJobHandle` of `Add` or `AddConversation`; the method is the same for both. It does not wait:
call it again until the status is `completed` or `failed`. A completed job has a `Result` with the memories and a
`Document`. A failed job has an `Error` and a `Retryable` flag. An unknown id returns a `*SmriteaNotFoundError`.
See [`PublicIngestionJobView` type reference](#publicingestionjobview-type-reference).

---

### `Search` — Semantic search

```go
import (
    "context"
    "fmt"
    "log"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func searchMemories(ctx context.Context, client *smritea.SmriteaClient) {
    results, err := client.Search(ctx, "dietary restrictions",
        smritea.NewSearchOptions().
            WithScope(smritea.NewSearchScope().WithSourceType("conversation")).
            WithLimit(5))
    if err != nil {
        log.Fatal(err)
    }
    for _, r := range results {
        fmt.Println(r.GetScore(), r.Memory.GetContent())
    }
}
```

Results are ordered by relevance (descending). Fields are pointers, so read them with the generated getters.
The getters are safe on a `nil` field, including `r.Memory`. Each result holds a `Score` and a `Memory` of type
`*SearchMemoryResult`, which is not the `Memory` type. See
[`SearchResult` type reference](#searchresult-type-reference).

| `SearchOptions` method | Type | Default | Description |
|---|---|---|---|
| `query` | `string` | required | Search text |
| `WithScope(v)` | `*SearchScope` | `nil` | Filter by document or source type; see [`SearchScope`](#searchscope) |
| `WithLimit(v)` | `int32` | app default | Max results to return; at most the server's `top_n_max` |
| `WithGraphDepth(v)` | `int32` | `nil` | Graph traversal depth, 1 to 5 |
| `WithFromTime(v)` | `string` | `nil` | Start of the Time filter, an Instant. Cannot be combined with `WithValidAt`. |
| `WithToTime(v)` | `string` | `nil` | End of the Time filter, an Instant (inclusive). Cannot be combined with `WithValidAt`. |
| `WithValidAt(v)` | `string` | `nil` | Reference time of the Time filter, an Instant; returns memories whose Validity window covers it |
| `WithMethod(v)` | `string` | app default | `"quick_search"` \| `"deep_search"` \| `"context_aware_search"` |
| `WithRerankerType(v)` | `string` | app default | Applies to `deep_search` only |
| `WithMetadataFilter(v)` | `map[string]any` | `nil` | Operator filter over memory metadata |
| `WithSpeakerActorID(v)` | `string` | `nil` | Who is asking. Never filters results. |

---

### `Get` — Retrieve a memory by ID

```go
import (
    "context"
    "fmt"
    "log"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func getMemory(ctx context.Context, client *smritea.SmriteaClient) {
    memory, err := client.Get(ctx, "mem_abc123")
    // Returns *SmriteaNotFoundError if the ID does not exist
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(memory.GetContent(), memory.GetCreatedAt())
}
```

---

### `Delete` — Delete a memory by ID

```go
import (
    "context"
    "log"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func deleteMemory(ctx context.Context, client *smritea.SmriteaClient) {
    err := client.Delete(ctx, "mem_abc123")
    // Returns *SmriteaNotFoundError if the ID does not exist
    if err != nil {
        log.Fatal(err)
    }
}
```

---

### `GetAll` — List all memories

> **Not yet implemented.** Returns an error.
> Use `Search()` with a broad query as a workaround:

```go
import (
    "context"
    "log"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func listMemories(ctx context.Context, client *smritea.SmriteaClient) {
    results, err := client.Search(ctx, "",
        smritea.NewSearchOptions().WithScope(
            smritea.NewSearchScope().WithSourceType("conversation")).WithLimit(20))
    if err != nil {
        log.Fatal(err)
    }
    log.Println(len(results))
}
```

`limit` must not exceed the server's `top_n_max` (default 20); a larger value returns a 400 error. Omit it to use the app's `top_n`.

---

## Error handling

```go
import (
    "context"
    "errors"
    "fmt"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func handleSearchError(ctx context.Context, client *smritea.SmriteaClient) {
    _, err := client.Search(ctx, "preferences",
        smritea.NewSearchOptions().WithScope(
            smritea.NewSearchScope().WithSourceType("conversation")))
    if err != nil {
        var badRequestErr *smritea.SmriteaBadRequestError
        var authErr *smritea.SmriteaUnauthorizedError
        var paymentErr *smritea.SmriteaPaymentRequiredError
        var forbiddenErr *smritea.SmriteaForbiddenError
        var notFoundErr *smritea.SmriteaNotFoundError
        var conflictErr *smritea.SmriteaConflictError
        var unprocessableErr *smritea.SmriteaUnprocessableError
        var tooManyErr *smritea.SmriteaTooManyRequestsError
        var deserErr *smritea.SmriteaDeserializationError
        var smriteaErr *smritea.SmriteaError

        // Typed errors embed SmriteaError by value and do not unwrap to it, so each
        // typed error must be matched first. *smritea.SmriteaError only matches the
        // base error returned for statuses without a dedicated type (e.g. 5xx) and for
        // failures with no HTTP response (network errors and timeouts).
        switch {
        case errors.As(err, &badRequestErr):
            fmt.Printf("Invalid request: %s\n", badRequestErr.Message)
        case errors.As(err, &authErr):
            fmt.Println("Check your API key")
        case errors.As(err, &paymentErr):
            fmt.Println("Plan quota exceeded")
        case errors.As(err, &forbiddenErr):
            fmt.Println("Access denied")
        case errors.As(err, &notFoundErr):
            fmt.Printf("Not found: %s\n", notFoundErr.Message)
        case errors.As(err, &conflictErr):
            // Includes DUPLICATE_DOCUMENT: a duplicate create of a document that has no job.
            fmt.Println("Conflicting resource state")
        case errors.As(err, &unprocessableErr):
            fmt.Printf("Cannot process request: %s\n", unprocessableErr.Message)
        case errors.As(err, &tooManyErr):
            if tooManyErr.RetryAfter != nil {
                fmt.Printf("Rate limited — retry after %ds\n", *tooManyErr.RetryAfter)
            } else {
                fmt.Println("Rate limited — no Retry-After header")
            }
        case errors.As(err, &deserErr):
            fmt.Printf("Unreadable response: %s\n", deserErr.Message)
        case errors.As(err, &smriteaErr):
            fmt.Printf("Unexpected error: %s\n", smriteaErr.Message)
        default:
            fmt.Printf("Non-API error: %v\n", err)
        }
    }
}
```

| Error type | HTTP | When |
|---|---|---|
| `SmriteaBadRequestError` | 400 | Invalid request parameters. Includes `INVALID_INSTANT`: a time input is not an Instant (`smritea.ErrCodeInvalidInstant`); `INVALID_DECAY`: the decay of `Add` or `AddConversation` is invalid, rejected locally (`smritea.ErrCodeInvalidDecay`); `INVALID_TRACE_ID`: the constructor `TraceID` is invalid, rejected locally (`smritea.ErrCodeInvalidTraceID`); and `INVALID_MESSAGES`: `AddConversation` got no message or a `nil` message, rejected locally (`smritea.ErrCodeInvalidMessages`) |
| `SmriteaUnauthorizedError` | 401 | Invalid or missing API key |
| `SmriteaPaymentRequiredError` | 402 | Organisation quota exceeded |
| `SmriteaForbiddenError` | 403 | Access denied |
| `SmriteaNotFoundError` | 404 | Memory ID does not exist |
| `SmriteaConflictError` | 409 | Conflicting resource state. Includes `DUPLICATE_DOCUMENT`: a duplicate create of a document that has no job; no job is created |
| `SmriteaUnprocessableError` | 422 | Request understood but cannot be processed |
| `SmriteaTooManyRequestsError` | 429 | Rate limit hit. The SDK has already retried (see [Retry](#retry)); check `.RetryAfter` |
| `SmriteaDeserializationError` | none | Defined for completeness. The client does not return it today. |
| `SmriteaError` | other, or none | A status without a dedicated type (for example 5xx), or a failure with no HTTP response such as a network error or a timeout |

Every error type also carries `.Code` (machine-readable wire code), `.HTTPStatus`, and `.Retryable`
(parsed from the response body's optional `retryable` field, always `true` for 429).

A failure with no HTTP response returns a bare `*SmriteaError`: `HTTPStatus` is `0` and `Code` is empty. This
covers network errors and timeouts. The default client has a 10 second timeout (see
[Constructor](#constructor)); a timeout is never retried. A server that sends the headers and then stalls the
body surfaces as `*SmriteaError` with `Code` `"INTERNAL_ERROR"`, `HTTPStatus` `200` and message `"Unknown error"`.

A response body that is not a valid error envelope does not return `*SmriteaDeserializationError`. The error
has the type of its HTTP status, with `Code` `"INTERNAL_ERROR"` and message `"Unknown error"`.

---

## Request IDs

`RequestID` holds the server's request ID for the failed call: the response body's `request_id` when present,
otherwise the `X-Request-ID` response header. It is empty when neither is returned.

Typed errors such as `*SmriteaNotFoundError` embed the base `SmriteaError`, so `RequestID` is available on them
as a promoted field. `errors.As` into `*smritea.SmriteaError` matches only the base error (for example, a status
without a dedicated type), so check the typed errors first:

```go
import (
    "context"
    "errors"
    "fmt"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func printRequestID(ctx context.Context, client *smritea.SmriteaClient) {
    _, err := client.Get(ctx, "mem_missing")

    var notFound *smritea.SmriteaNotFoundError
    var se *smritea.SmriteaError
    switch {
    case errors.As(err, &notFound):
        fmt.Println("request id:", notFound.RequestID)
    case errors.As(err, &se):
        fmt.Println("request id:", se.RequestID)
    }
}
```

---

## Retry

The SDK retries a call automatically on HTTP 429 and on nothing else.

- **Count:** `ClientConfig.MaxRetries` is a `*int`. `nil` means the default of 2. Set it with `smritea.Int(n)`;
  `smritea.Int(0)` turns retry off. A negative value counts as 0.
- **Wait:** with a `Retry-After` header, the SDK sleeps for 90 % of that many seconds. Without it, the SDK sleeps
  `1s × 2^attempt` with ±25 % random jitter.
- **Cap:** one sleep never exceeds 30 seconds.
- **Timeouts:** a timeout is never retried. Each retry sends a new HTTP exchange with a new timeout.
- **Out of retries:** the call returns the last `*SmriteaTooManyRequestsError`.
- **Cancelled context:** if `ctx` ends during a sleep, the call returns `ctx.Err()`.

```go
import smritea "github.com/SmrutAI/smritea-sdk/go"

func clientWithoutRetry() *smritea.SmriteaClient {
    return smritea.NewClient(smritea.ClientConfig{
        APIKey:     "smrt_<prefix>_<secret>",
        AppID:      "app_...",
        MaxRetries: smritea.Int(0), // no retry
    })
}
```

---

## Time values (Instant)

Every time input, and the `ActiveFrom` and `ActiveTo` outputs, is an **Instant**: an RFC 3339 string in UTC,
with suffix `Z` and whole seconds, for example `2026-06-01T00:00:00Z`.

- **Inputs:** `Message.EventOccurredAt` (on `AddConversation`), `SearchOptions.FromTime`, `SearchOptions.ToTime` and
  `SearchOptions.ValidAt`. The SDK sends the string exactly as you pass it. It does not parse or convert it.
- **Truncation:** a fraction of a second in an input is truncated, not rejected. `2026-06-01T00:00:00.9Z`
  is sent as an Instant with the fraction removed.
- **Rejection:** a UTC offset (`+00:00` included) or any other form returns HTTP 400 with code `INVALID_INSTANT`. See [Error handling](#error-handling).
- **Outputs:** `ActiveFrom` and `ActiveTo` are `*string` and hold the Instant text the
  server returned, unchanged. `ActiveFrom` is `nil` for a Timeless start. `ActiveTo` is `nil` while the
  Validity window is still open.
- **Record times:** `CreatedAt` and `UpdatedAt` are `*string` in Instant millis form: UTC, three fraction
  digits, for example `2026-06-01T10:20:30.123Z`.

```go
import (
    "context"
    "fmt"
    "log"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func timeFilters(ctx context.Context, client *smritea.SmriteaClient) {
    msg := smritea.NewMessage("alice", "user", "Alice started at Acme").
        WithEventOccurredAt("2026-06-01T00:00:00Z")
    if _, err := client.AddConversation(ctx, []*smritea.Message{msg}, nil); err != nil {
        log.Fatal(err)
    }

    search := smritea.NewSearchOptions().
        WithFromTime("2026-06-01T00:00:00Z").
        WithToTime("2026-12-31T23:59:59Z")
    results, err := client.Search(ctx, "where did Alice work", search)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(len(results))
}
```

---

## Relative standing and decay

`RelativeStanding` sets a memory's importance and its temporal decay. Build the decay with one of the
constructors below. Each function takes exactly one parameter, and the constructor sets only that one.

```go
import (
    "context"
    "log"

    smritea "github.com/SmrutAI/smritea-sdk/go"
)

func relativeStanding(ctx context.Context, client *smritea.SmriteaClient) {
    rs := smritea.NewRelativeStanding().
        WithImportance(0.8).
        WithDecay(smritea.NewExponentialDecay(0.05))

    if _, err := client.Add(ctx, "Alice moved to Pune",
        smritea.NewAddOptions().WithRelativeStanding(rs)); err != nil {
        log.Fatal(err)
    }
}
```

| Constructor | `decay.function` | Parameter set | Must be | Weight of a memory of age `age_days` |
|---|---|---|---|---|
| `NewNoDecay()` | `none` | none | | No decay |
| `NewExponentialDecay(ratePerDay)` | `exponential` | `rate_per_day` (`RatePerDay`) | > 0 | e^(-rate_per_day × age_days) |
| `NewLinearDecay(zeroAfterDays)` | `linear` | `zero_after_days` (`ZeroAfterDays`) | > 0 | max(0, 1 − age_days / zero_after_days) |
| `NewGaussianDecay(scaleDays)` | `gaussian` | `scale_days` (`ScaleDays`) | > 0 | e^(-(age_days / scale_days)²) |

The request body carries the decay as one object:

```json
"relative_standing": {"importance": 0.8, "decay": {"function": "exponential", "rate_per_day": 0.05}}
```

`Importance` is a `*float32` in the range 0.0 to 1.0 and is optional. The default is 1.0. A higher value ranks the
memory higher in search. If `Decay` is `nil`, the app decay applies, or the system decay when the app has none.
An invalid `Decay` is rejected before any request is sent: `Add` and `AddConversation` return a `*SmriteaBadRequestError` (HTTP 400)
with `Code` `"INVALID_DECAY"` (constant `smritea.ErrCodeInvalidDecay`). Invalid means an unknown `Function`, a
missing, non-finite or non-positive own parameter, or a parameter that belongs to another function.

---

## `SearchScope`

`NewSearchScope()` builds the filter passed as `WithScope(...)` to `Search`. Every field is optional and an
unset field does not filter. Each field is set through a chained method.

| Method | Type | Description |
|---|---|---|
| `WithDocumentID(v)` | `string` | Only memories of this document. A `doc_...` id or your own document identifier. Max 255 characters. |
| `WithSourceType(v)` | `string` | `"conversation"` \| `"document"` \| `"api"` |

## `Memory` type reference

`Get` returns a `*Memory`. Every field is optional on the wire, so scalar fields are pointers. Read them with the
getters, for example `GetId()` and `GetCreatedAt()`.

| Field | Type | Description |
|---|---|---|
| `Id` | *string | Memory ID (`mem_...`) |
| `AppId` | *string | App this memory belongs to |
| `Content` | *string | Memory text |
| `Scope` | *MemoryResponseScope | The speaker of the memory (`ActorId`, `ActorType`, `ActorName`), its `DocumentId`, its `ChunkId` and its `SourceType` |
| `Metadata` | map[string]any | Arbitrary key-value pairs |
| `RelativeStanding` | *RelativeStandingConfig | Importance and temporal decay. Its `Decay` field is a `*DecayConfig` with `Function` and the one matching parameter. |
| `ActiveFrom` | *string | Instant when the Validity window starts. `nil` = Timeless start. |
| `ActiveTo` | *string | Instant when the Validity window ends. `nil` = still valid. |
| `CreatedAt` | *string | When the memory was created, Instant millis text such as `2026-06-01T10:20:30.123Z`. Omitted when not set. |
| `UpdatedAt` | *string | When the memory was last updated, same form as `CreatedAt`. Omitted when not set. |

## `SearchResult` type reference

`Search` returns a `[]*SearchResult`. `Memory` is a `*SearchMemoryResult`, a smaller type than `Memory`.

| Field | Type | Description |
|---|---|---|
| `Score` | *float32 | Relevance score. Read it with `GetScore()`. |
| `Memory` | *SearchMemoryResult | The matching memory. Read it with `GetMemory()` or through its own getters. |

`SearchMemoryResult` has these fields. It has no `AppId`, `RelativeStanding`, `CreatedAt` or `UpdatedAt`.

| Field | Type | Description |
|---|---|---|
| `Id` | *string | Memory ID (`mem_...`) |
| `Content` | *string | Memory text |
| `Scope` | *MemoryResponseScope | Same as in the `Memory` type |
| `Metadata` | map[string]any | Arbitrary key-value pairs |
| `ActiveFrom` | *string | Instant when the Validity window starts. `nil` = Timeless start. |
| `ActiveTo` | *string | Instant when the Validity window ends. `nil` = still valid. |

## `IngestionJobHandle` type reference

`Add` and `AddConversation` return a `*IngestionJobHandle`. The server answers 202. A new document makes its own
job with its own id, which is not a document id. A duplicate create makes no job. It returns the handle of the
latest job of that document, with the status of that job. A duplicate has the same identifier or the same content
as a document already ingested or completed. A duplicate document that has no job returns a `*SmriteaConflictError`.

| Field | Type | Getter | Description |
|---|---|---|---|
| `JobId` | string | `GetJobId()` | Id of the job, such as `job_...`. For a duplicate, the latest job of the document |
| `Status` | IngestionJobStatus | `GetStatus()` | `queued` for a new document. For a duplicate, the status of the latest job |

The response holds no memories. Read the job with [`GetIngestionJob`](#getingestionjob--read-an-ingestion-job)
to get the outcome.

## `PublicIngestionJobView` type reference

`GetIngestionJob` returns a `*PublicIngestionJobView`. It is the same for the job of `Add` and of `AddConversation`.

| Field | Type | Getter | Description |
|---|---|---|---|
| `JobId` | string | `GetJobId()` | Id of the job, such as `job_...` |
| `DocumentId` | string | `GetDocumentId()` | Id of the saved document |
| `Status` | IngestionJobStatus | `GetStatus()` | `queued`, `processing`, `completed` or `failed` |
| `Error` | *string | `GetError()` | Customer-safe failure message. Set only when the status is `failed` |
| `Retryable` | *bool | `GetRetryable()` | Whether sending the same request again can succeed. Set only when the status is `failed` |
| `Result` | *CreateMemoryResponse | `GetResult()` | Set only when the status is `completed`. `Memories` (full content), `ExplicitSkip`, `FactsExtracted`, `SkippedCount`, `UpdatedCount` |
| `Document` | *DocumentView | `GetDocument()` | The saved document: `DocumentId`, `DocumentIdentifier`, `Kind`, `State`, `ContentOmitted`, `StorageUrl`. `State` is `pending`, `ingested`, `completed`, `archived` or `emptied` |
