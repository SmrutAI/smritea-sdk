---
type: Overview
title: smritea SDK — Java
status: stable
tags:
- readme
stale_after: 2026-12-31
generated:
  by: Tushar Dwivedi
  at: 2026-08-25T00:00:00Z
---

# smritea SDK — Java


| Section | What it covers |
|---------|----------------|
| [Installation](#installation) | Maven and Gradle dependency snippets |
| [Get your API key](#get-your-api-key) | Sign up at smritea.ai — free account, no credit card required |
| [Quickstart](#quickstart) | Store a document and a conversation, then search |
| [Constructor](#constructor) | Client options: base URL, retries, Trace ID, HTTP client, timeout |
| [Methods](#methods) | `add`, `addConversation`, `getIngestionJob`, `search`, `get`, `delete`, `getAll` |
| [Retries](#retries) | Automatic retry on HTTP 429 |
| [Error handling](#error-handling) | Exception types, error codes and timeouts |
| [`SearchScope`](#searchscope) | The search filter |
| [Time values](#time-values) | Instant strings for time filters and Validity windows |
| [`RelativeStanding` and `Decay`](#relativestanding-and-decay) | Importance and decay configuration |
| [`Memory` type reference](#memory-type-reference) | Getters of `Memory` |

Java SDK for the [smritea](https://smritea.ai) AI memory system.

[![Maven Central](https://img.shields.io/maven-central/v/ai.smritea/smritea-sdk)](https://central.sonatype.com/artifact/ai.smritea/smritea-sdk)

**[Get a free API key →](https://smritea.ai)**

---

## Installation

**Maven**

```xml
<dependency>
    <groupId>ai.smritea</groupId>
    <artifactId>smritea-sdk</artifactId>
    <version>0.1.16</version> <!-- check the Maven Central badge above for a newer release -->
</dependency>
```

**Gradle**

```groovy
implementation 'ai.smritea:smritea-sdk:0.1.16' // check the Maven Central badge above for a newer release
```

Requires Java 11+.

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

        // Store a document: the server answers 202 with a job handle and extracts in the background
        IngestionJobHandle document = client.add("Alice is a vegetarian and loves hiking", null);

        // Store a conversation: the same handle type, with a job ID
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

---

## Constructor

```java
import ai.smritea.sdk.SmriteaClient;

class ConstructorExamples {
    static void build() {
        // Minimal (uses default base URL and 2 retries)
        SmriteaClient minimal = new SmriteaClient("smrt_<prefix>_<secret>", "app_...");

        // Full
        SmriteaClient full = new SmriteaClient(
            "smrt_<prefix>_<secret>",           // apiKey — required
            "app_...",                          // appId — required
            "https://api-us.smritea.ai",           // baseUrl — optional, default shown
            2                                   // maxRetries — optional, default 2; 0 disables retry
        );

        // With a Trace ID — the 5th argument
        SmriteaClient traced = new SmriteaClient(
            "smrt_<prefix>_<secret>",
            "app_...",
            "https://api-us.smritea.ai",
            2,
            "checkout-req-7f3a9c"               // traceId — optional; pass null to send no header
        );
    }
}
```

`traceId` is sent as the `X-Trace-ID` header on every request the client makes. It must be 8–100
characters long and use only letters A–Z, a–z, digits 0–9, dot (`.`), underscore (`_`), colon (`:`)
and hyphen (`-`). An invalid value throws `IllegalArgumentException` from the constructor. The
four-argument constructors send no trace header.

The sixth argument `httpClient` (a `java.net.http.HttpClient`, optional) sends every request: configure
your own proxy, TLS, timeouts or executor on it before you pass it. `null` builds a default client. The
`SmriteaClient` does not close it.

### Request timeout

The default client allows 10 seconds (`SmriteaClient.DEFAULT_TIMEOUT`) for one HTTP exchange, from
sending the request until the whole response body is read. A server that never answers, or that
stalls the body, fails the call within that time. A 429 retry starts a new exchange with a new
10 seconds. The constructors have no timeout option.

A client you pass in gets no SDK timeout: set the timeouts on it yourself. A timeout throws a plain
`SmriteaError` with `getHttpStatus()` 0 and a `java.net.http.HttpTimeoutException` as the cause. The
SDK does not retry a timeout. The stalled-body timeout was verified on JDK 21 only.

All methods are **synchronous** and return values directly. For async use, wrap calls in a
`CompletableFuture` or virtual thread (`Thread.ofVirtual()`).

---

## Methods

### `add` — Store a document

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk._internal.autogen.model.IngestionJobHandle;
import ai.smritea.sdk.model.AddOptions;
import ai.smritea.sdk.model.Decay;
import ai.smritea.sdk.model.RelativeStanding;
import java.util.Map;

class AddExample {
    static void run(SmriteaClient client) {
        IngestionJobHandle job = client.add("User prefers concise replies",
            new AddOptions()
                .withDocumentIdentifier("preferences-v1")               // optional
                .withMetadata(Map.of("source", "chat"))                 // optional
                .withRelativeStanding(new RelativeStanding()            // optional
                    .withImportance(0.8f)
                    .withDecay(Decay.exponential(0.05))));
        System.out.println(job.getJobId() + " " + job.getStatus()); // job_... queued
    }
}
```

`add` returns an `IngestionJobHandle` after the server accepts the request with HTTP 202. The call does not wait
for extraction. A new document makes its own ingestion job: `getJobId()` is that job's ID (`job_...`), not a
document ID, and `getStatus()` is `queued` at first. A duplicate create (same identifier or same content, already
ingested or completed) makes no job. It returns the handle of the latest job of that document, with the status of
that job. The extraction result is stored on the job. To read it, pass
`getJobId()` to [`getIngestionJob`](#getingestionjob--read-the-state-of-an-ingestion-job). Fetch a stored memory by
its ID with [`get`](#get--retrieve-a-memory-by-id).

| Parameter | Type | Default | Description |
|---|---|---|---|
| `content` | `String` | required | Document text |
| `withDocumentIdentifier(v)` | `String` | `null` | Your own identifier for the document |
| `withMetadata(v)` | `Map<String, Object>` | `null` | Key-value map; values must be string, integer or float |
| `withRelativeStanding(v)` | `RelativeStanding` | `null` | Importance and decay configuration (see [`RelativeStanding` and `Decay`](#relativestanding-and-decay)) |

---

### `addConversation` — Store a conversation

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk._internal.autogen.model.IngestionJobHandle;
import ai.smritea.sdk.model.AddOptions;
import ai.smritea.sdk.model.Message;
import java.util.List;

class AddConversationExample {
    static void run(SmriteaClient client) {
        IngestionJobHandle job = client.addConversation(
            List.of(
                Message.builder("alice", "user", "I moved to Berlin last year")
                    .actorName("Alice")                                 // optional
                    .eventOccurredAt("2024-05-01T10:00:00Z")            // optional
                    .build(),
                Message.builder("assistant-1", "agent", "Noted, Berlin it is").build()),
            new AddOptions().withDocumentIdentifier("chat-42"));        // optional
        System.out.println(job.getJobId() + " " + job.getStatus()); // job_... queued
    }
}
```

`addConversation` returns an `IngestionJobHandle` after the server accepts the request with HTTP 202, with the
same contract as `add`: a job ID, a status, and extraction in the background. Read the outcome with
[`getIngestionJob`](#getingestionjob--read-the-state-of-an-ingestion-job). It throws
`SmriteaBadRequestError` (code `INVALID_MESSAGES`) when the list is null, empty or contains a null element, before
any request is sent. It uses the same `AddOptions` as `add`.

`IngestionJobHandle` getters:

| Getter | Type | Description |
|---|---|---|
| `getJobId()` | `String` | ID of the ingestion job (`job_...`): the job this call created, or the latest job of a duplicate document |
| `getStatus()` | `IngestionJobStatus` | `queued`, `processing`, `completed` or `failed`; `queued` for a new document |

| Parameter | Type | Default | Description |
|---|---|---|---|
| `messages` | `List<Message>` | required | The messages of the conversation; at least one |
| `opts` | `AddOptions` | `null` | The same options as `add` |

`Message.builder(actorId, actorType, content)` takes the three required fields:

| Field | Type | Description |
|---|---|---|
| `actorId` | `String` | Speaker ID, required |
| `actorType` | `String` | `"user"` \| `"agent"` \| `"system"`, required. Any other value throws `IllegalArgumentException` before any request is sent. |
| `content` | `String` | Message text, required |
| `actorName(v)` | `String` | Display name, optional |
| `eventOccurredAt(v)` | `String` | Instant string (see [Time values](#time-values)) of when the message happened, optional |

---

### `getIngestionJob` — Read the state of an ingestion job

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk._internal.autogen.model.IngestionJobHandle;
import ai.smritea.sdk._internal.autogen.model.IngestionJobStatus;
import ai.smritea.sdk._internal.autogen.model.MemoryResponse;
import ai.smritea.sdk._internal.autogen.model.PublicIngestionJobView;

class GetIngestionJobExample {
    static void run(SmriteaClient client) throws InterruptedException {
        IngestionJobHandle handle = client.add("User prefers concise replies", null);

        // getIngestionJob reads the job once and returns at once. You poll.
        PublicIngestionJobView job = client.getIngestionJob(handle.getJobId());
        while (job.getStatus() == IngestionJobStatus.IngestionJobStatusQueued
                || job.getStatus() == IngestionJobStatus.IngestionJobStatusProcessing) {
            Thread.sleep(1000);
            job = client.getIngestionJob(handle.getJobId());
        }

        if (job.getStatus() == IngestionJobStatus.IngestionJobStatusCompleted
                && job.getResult() != null
                && job.getResult().getMemories() != null) {
            for (MemoryResponse memory : job.getResult().getMemories()) {
                System.out.println(memory.getId() + " " + memory.getContent());
            }
        } else {
            System.out.println(job.getError() + " " + job.getRetryable());
        }
    }
}
```

`getIngestionJob` reads the state of one job and returns it as the server holds it now. It does not wait. The
caller calls it again until `getStatus()` is `completed` or `failed`. It serves the jobs of `add` and
`addConversation` alike. It throws `SmriteaNotFoundError` when the job does not exist.

`PublicIngestionJobView` getters:

| Getter | Type | Description |
|---|---|---|
| `getJobId()` | `String` | ID of the job (`job_...`) |
| `getDocumentId()` | `String` | ID of the document of the job |
| `getStatus()` | `IngestionJobStatus` | `queued`, `processing`, `completed` or `failed` |
| `getError()` | `String` | Error text; set when the status is `failed` |
| `getRetryable()` | `Boolean` | `true` when a failed job can be retried; set when the status is `failed` |
| `getResult()` | `CreateMemoryResponse` | Set when the status is `completed`: `getMemories()` (full content), `getExplicitSkip()`, `getFactsExtracted()`, `getSkippedCount()`, `getUpdatedCount()` |
| `getDocument()` | `DocumentView` | The document: `getDocumentId()`, `getDocumentIdentifier()`, `getKind()`, `getState()` (`pending`, `ingested`, `completed`, `archived` or `emptied`), `getContentOmitted()`, `getStorageUrl()` |

| Parameter | Type | Default | Description |
|---|---|---|---|
| `jobId` | `String` | required | The job ID that `add` or `addConversation` returned |

---

### `search` — Semantic search

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk.model.SearchOptions;
import ai.smritea.sdk.model.SearchResult;
import ai.smritea.sdk.model.SearchScope;
import java.util.List;

class SearchExample {
    static void run(SmriteaClient client) {
        List<SearchResult> results = client.search("dietary restrictions",
            new SearchOptions()
                .withScope(SearchScope.builder().sourceType("conversation").build())
                .withLimit(5));
        for (SearchResult r : results) {
            System.out.println(r.getScore() + "  " + r.getContent());
        }
    }
}
```

Results are ordered by relevance (descending). Each `SearchResult` has the getters in the table
below. It is not a `Memory`: `getAppId()`, `getCreatedAt()` and `getUpdatedAt()` do not exist on it, and
`getMetadata()`, `getActiveFrom()` and `getActiveTo()` exist only on `getMemory()`.

| Getter | Type | Description |
|---|---|---|
| `getId()` | `String` | Memory ID (`mem_...`) |
| `getContent()` | `String` | Memory text |
| `getScore()` | `Double` | Relevance score |
| `getScope()` | `MemoryResponseScope` | Same scope as `Memory.getScope()` |
| `getMemory()` | `SearchMemoryResult` | The memory itself: `getId()`, `getContent()`, `getScope()`, `getMetadata()`, `getActiveFrom()`, `getActiveTo()` |

| Parameter | Type | Default | Description |
|---|---|---|---|
| `query` | `String` | required | Search text |
| `withScope(v)` | `SearchScope` | `null` | Filter by document and/or source type (see [`SearchScope`](#searchscope)) |
| `withLimit(v)` | `Integer` | app default | Max results to return. Must not exceed the server's `top_n_max` (default 20); a larger value returns a 400 error. Omit it to use the app's `top_n`. |
| `withGraphDepth(v)` | `Integer` | `null` | Graph traversal depth. `0` or omitted uses the system default. The server sets the upper limit. |
| `withFromTime(v)` | `String` | `null` | Instant string, start of a Time filter. Cannot be combined with `withValidAt`. |
| `withToTime(v)` | `String` | `null` | Instant string, end of a Time filter. Cannot be combined with `withValidAt`. |
| `withValidAt(v)` | `String` | `null` | Instant string; returns memories whose Validity window contains it |
| `withMethod(v)` | `String` | app default | `"quick_search"` \| `"deep_search"` \| `"context_aware_search"` |
| `withRerankerType(v)` | `String` | app default | Applies to `deep_search` only |
| `withMetadataFilter(v)` | `Map<String, Object>` | `null` | Operator filter over memory metadata |
| `withSpeakerActorId(v)` | `String` | `null` | Who is asking. Never filters results. |

---

### `get` — Retrieve a memory by ID

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk.model.Memory;

class GetExample {
    static void run(SmriteaClient client) {
        Memory memory = client.get("mem_abc123");
        System.out.println(memory.getContent() + " " + memory.getCreatedAt());
        // Throws SmriteaNotFoundError if the ID does not exist
    }
}
```

---

### `delete` — Delete a memory by ID

```java
import ai.smritea.sdk.SmriteaClient;

class DeleteExample {
    static void run(SmriteaClient client) {
        client.delete("mem_abc123");
        // Throws SmriteaNotFoundError if the ID does not exist
    }
}
```

---

### `getAll` — List all memories

> **Not yet implemented.** Throws `UnsupportedOperationException`.
> Use `search()` with a broad query as a workaround:

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk.model.SearchOptions;
import ai.smritea.sdk.model.SearchResult;
import java.util.List;

class ListAllExample {
    static void run(SmriteaClient client) {
        List<SearchResult> results = client.search("", new SearchOptions().withLimit(20));
    }
}
```

---

## Retries

The client retries a request only on HTTP 429. `maxRetries` defaults to 2; `0` disables retry and a
negative value counts as 0. Before each retry it sleeps 90 % of the `Retry-After` header when the server
sends one. Otherwise it uses exponential backoff with random jitter. A sleep never exceeds 30 seconds.
When the retries run out, the client throws `SmriteaTooManyRequestsError`. No other error is retried,
and a timeout is not retried.

---

## Error handling

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk.errors.SmriteaError;
import ai.smritea.sdk.errors.SmriteaPaymentRequiredError;
import ai.smritea.sdk.errors.SmriteaTooManyRequestsError;
import ai.smritea.sdk.errors.SmriteaUnauthorizedError;
import ai.smritea.sdk.model.SearchOptions;
import ai.smritea.sdk.model.SearchResult;
import ai.smritea.sdk.model.SearchScope;
import java.util.List;

class ErrorHandlingExample {
    static void run(SmriteaClient client) {
        try {
            List<SearchResult> results = client.search("preferences",
                new SearchOptions().withScope(
                    SearchScope.builder().sourceType("document").build()));
        } catch (SmriteaUnauthorizedError e) {
            System.out.println("Check your API key");
        } catch (SmriteaTooManyRequestsError e) {
            System.out.printf("Rate limited — retry after %ds%n", e.getRetryAfter());
        } catch (SmriteaPaymentRequiredError e) {
            System.out.println("Plan quota exceeded");
        } catch (SmriteaError e) {
            System.out.printf("Unexpected error: %s (code=%s, retryable=%b)%n",
                e.getMessage(), e.getCode(), e.isRetryable());
            System.out.println("Request ID: " + e.getRequestId());
        }
    }
}
```

| Exception | HTTP | When |
|---|---|---|
| `SmriteaBadRequestError` | 400 | Invalid request parameters. Code `INVALID_INSTANT` marks a malformed time value (see [Time values](#time-values)). Code `INVALID_MESSAGES` marks a null, empty or null-containing message list in `addConversation`. |
| `SmriteaUnauthorizedError` | 401 | Invalid or missing API key |
| `SmriteaPaymentRequiredError` | 402 | Organisation quota exceeded |
| `SmriteaForbiddenError` | 403 | Caller is authenticated but not permitted to perform the action |
| `SmriteaNotFoundError` | 404 | Memory ID does not exist |
| `SmriteaConflictError` | 409 | Request conflicts with existing state. Code `DUPLICATE_DOCUMENT` marks a duplicate create of a document that has no job: no new job was created. |
| `SmriteaUnprocessableError` | 422 | Request body is well-formed but semantically invalid |
| `SmriteaTooManyRequestsError` | 429 | Rate limit hit — check `.getRetryAfter()` |
| `SmriteaDeserializationError` | — | Server returned an unexpected response body |
| `SmriteaError` | other | Unexpected server error. A transport failure or a timeout is also a plain `SmriteaError`, with `getHttpStatus()` 0 and the original exception as its cause. |

Every exception carries `getCode()` (the server's machine-readable wire code, e.g.
`MEMORY_NOT_FOUND`), `getHttpStatus()`, and `isRetryable()`, in addition to `getBody()` for the
full parsed response body. `getHttpStatus()` returns an `Integer` and can be `null`.

`getRequestId()` returns the server's request ID for the failed call. It is taken from the response
body's `request_id` field, or from the `X-Request-ID` response header if the body has none. It
returns `null` when neither is present.

---

## `SearchScope`

`SearchScope.builder()` builds the filter passed to `withScope(...)` on `SearchOptions`. Every field is optional.

| Builder method | Type | Description |
|---|---|---|
| `documentId(v)` | `String` | Only memories of this document. A `doc_...` id or your own document identifier. Max 255 characters. |
| `sourceType(v)` | `String` | `"conversation"` \| `"document"` \| `"api"` |

## Time values

Every time value the SDK sends or returns for a message's Reference time, a memory's Validity window and
the Time filter (`Message.eventOccurredAt`, `withFromTime`, `withToTime`, `withValidAt`, and the
`getActiveFrom()` and `getActiveTo()` getters) is a `String` that holds an Instant. The SDK never
converts it to a date or time object and returns the server's text unchanged.

An Instant is RFC 3339 in UTC, with the suffix `Z` and whole seconds, for example
`2026-06-01T00:00:00Z`. The server truncates a fraction of a second in a request. It rejects every
other form (an offset such as `+05:30`, a date-only value, an epoch number, `unknown`, second 60)
with a `SmriteaBadRequestError` whose `getCode()` is `INVALID_INSTANT`. A `null` value means the
field is unset.

## `RelativeStanding` and `Decay`

`new RelativeStanding()` sets the importance and the decay of the memories. Pass it to
`AddOptions.withRelativeStanding(...)`. Both fields are optional.

| Method | Type | Description |
|---|---|---|
| `withImportance(v)` | `Float` | Importance score, 0.0 to 1.0. Higher ranks higher in search. |
| `withDecay(v)` | `Decay` | Decay curve and its parameter |

`Decay` selects a function and carries exactly the one parameter that belongs to it. The factory
methods set it for you. The constructor and the factory methods throw an `IllegalArgumentException`
for a missing, non-positive or foreign parameter, before any network call.

| Factory | Wire `function` | Parameter | Constraint |
|---|---|---|---|
| `Decay.none()` | `none` | none | no parameter |
| `Decay.exponential(ratePerDay)` | `exponential` | `rate_per_day` | greater than 0 |
| `Decay.linear(zeroAfterDays)` | `linear` | `zero_after_days` | greater than 0 |
| `Decay.gaussian(scaleDays)` | `gaussian` | `scale_days` | greater than 0 |

```java
import ai.smritea.sdk.SmriteaClient;
import ai.smritea.sdk.model.AddOptions;
import ai.smritea.sdk.model.Decay;
import ai.smritea.sdk.model.RelativeStanding;

class DecayExample {
    static void run(SmriteaClient client) {
        client.add("Alice moved to Berlin",
            new AddOptions()
                .withRelativeStanding(new RelativeStanding()
                    .withImportance(0.9f)
                    .withDecay(Decay.exponential(0.05))));
    }
}
```

The request carries `"relative_standing": {"importance": 0.9, "decay": {"function": "exponential", "rate_per_day": 0.05}}`.

## `Memory` type reference

| Getter method | Type | Description |
|---|---|---|
| `getId()` | String | Memory ID (`mem_...`) |
| `getAppId()` | String | App this memory belongs to |
| `getContent()` | String | Memory text |
| `getScope()` | MemoryResponseScope | Speaker of the memory (`getActorId()`, `getActorType()`, `getActorName()`), `getDocumentId()`, `getChunkId()` and `getSourceType()` (nullable) |
| `getMetadata()` | Map<String, Object> | Arbitrary key-value pairs (nullable) |
| `getActiveFrom()` | String | Instant string (`2026-06-01T00:00:00Z`) — start of the Validity window |
| `getActiveTo()` | String | Instant string — end of the Validity window (nullable) |
| `getCreatedAt()` | String | Creation time, Instant millis text such as `2026-06-01T10:20:30.123Z` |
| `getUpdatedAt()` | String | Last update time, same form as `getCreatedAt()` |
