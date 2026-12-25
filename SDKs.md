---
type: Overview
title: SDK Cross-Language Reference
status: draft
tags:
  - sdk
  - naming
  - errors
stale_after: 2027-06-16
generated:
  by: flow:docsmith-doc-author
  at: 2026-10-19T01:43:49Z
---

# SDK Cross-Language Reference

Naming conventions across all five SDK implementations.

---

## Table 1: Class Names

| Concept              | Python          | TypeScript            | Go              | Java             | C#               |
|----------------------|-----------------|-----------------------|-----------------|------------------|------------------|
| Client               | `SmriteaClient` | `SmriteaClient`       | `SmriteaClient` | `SmriteaClient`  | `SmriteaClient`  |
| Add options          | `AddOptions`    | `AddOptions`          | `AddOptions`    | `AddOptions`     | `AddOptions`     |
| Search options       | `SearchOptions` | `SearchOptions`       | `SearchOptions` | `SearchOptions`  | `SearchOptions`  |
| Add-conversation options | `add_conversation` keyword arguments | `AddConversationOptions` | `AddConversationOptions` | `AddOptions` | `AddOptions` |
| Conversation message | `Message`       | `Message`             | `Message`       | `Message`        | `Message`        |
| Search scope         | `SearchScope`   | `SearchScope`         | `SearchScope`   | `SearchScope`    | `SearchScope`    |
| Relative standing    | `RelativeStanding` | `RelativeStanding` | `RelativeStanding` | `RelativeStanding` | `RelativeStanding` |
| Decay                | `Decay`         | `Decay`               | `Decay`         | `Decay`          | `Decay`          |
| Document return type | `IngestionJobHandle` | `IngestionJobHandle` | `IngestionJobHandle` | `IngestionJobHandle` | `IngestionJobHandle` |
| Conversation return type | `IngestionJobHandle` | `IngestionJobHandle` | `IngestionJobHandle` | `IngestionJobHandle` | `IngestionJobHandle` |
| Ingestion job return type | `PublicIngestionJobView` | `PublicIngestionJobView` | `PublicIngestionJobView` | `PublicIngestionJobView` | `PublicIngestionJobView` |
| Memory return type   | `Memory`        | `Memory`              | `Memory`        | `Memory`         | `Memory`         |
| SearchResult type    | `SearchResult`  | `SearchResult`        | `SearchResult`  | `SearchResult`   | `SearchResult`   |
| Config / constructor | keyword args    | `SmriteaClientConfig` | `ClientConfig`  | constructor args | constructor args |

> **Go note**: `Memory` and `SearchResult` are type aliases over autogen structs. Field names are
> controlled by the autogen package (e.g. `ActorId`, not `ActorID`) — this is expected and cannot be
> changed without modifying the generator output.

---

## Table 2: Public Method Names

| Operation  | Python      | TypeScript | Go         | Java       | C#              |
|------------|-------------|------------|------------|------------|-----------------|
| Add document | `add()`   | `add()`    | `Add()`    | `add()`    | `AddAsync()`    |
| Add conversation | `add_conversation()` | `addConversation()` | `AddConversation()` | `addConversation()` | `AddConversationAsync()` |
| Read ingestion job | `get_ingestion_job()` | `getIngestionJob()` | `GetIngestionJob()` | `getIngestionJob()` | `GetIngestionJobAsync()` |
| Search     | `search()`  | `search()` | `Search()` | `search()` | `SearchAsync()` |
| Get by ID  | `get()`     | `get()`    | `Get()`    | `get()`    | `GetAsync()`    |
| Delete     | `delete()`  | `delete()` | `Delete()` | `delete()` | `DeleteAsync()` |
| List all   | `get_all()` | `getAll()` | `GetAll()` | `getAll()` | `GetAllAsync()` |

> **C# note**: all methods are `async Task<T>` — the `Async` suffix is mandatory per C# naming
> conventions. All other languages expose synchronous methods (Go uses `context.Context` but is still
> synchronous from the caller's perspective with blocking I/O).
>
> **Go note**: method names are `PascalCase` (exported). Python uses `snake_case`. TypeScript and
> Java use `camelCase`. These are language-idiomatic and intentional.
>
> **`add()` and `add_conversation()`**: `add()` saves a document and returns an `IngestionJobHandle`. It
> takes `document_identifier`, `metadata` and `relative_standing`. `add_conversation()` saves a non-empty
> list of `Message` (each with its own speaker) and returns an `IngestionJobHandle`. An empty list is rejected
> before any request with a bad-request error (code `INVALID_MESSAGES` in Go, Java and C#).
>
> **`IngestionJobHandle`**: the server answers both create calls with HTTP 202. The handle holds `job_id`
> (`jobId` in TypeScript, `JobId` in Go and C#, `getJobId()` in Java) and `status`. A new document makes its own
> ingestion job with its own prefixed ID, such as `job_...`. The job ID is not a document ID.
> A duplicate create makes no job. It returns the handle of the latest job of that document, with the status of that job.
> If that document has no job, the call fails with HTTP 409 and code `DUPLICATE_DOCUMENT`.
>
> **`get_ingestion_job()`**: takes the job ID and returns a `PublicIngestionJobView` for both create calls.
> It does not wait. The caller polls until `status` is `completed` or `failed`. `result` holds the
> memories with full content. `document` holds the document summary. A failed job sets `error` and `retryable`.
>
> **`search()` scope**: `SearchScope` holds `document_id` and `source_type`. It has no actor filter.
>
> **`get_all()` / `GetAll()` / `GetAllAsync()`**: all implementations raise
> `NotImplementedError` / `UnsupportedOperationException` / `NotImplementedException` — the
> list-memories endpoint is pending server-side implementation.

---

## Table 3: Exception / Error Class Names

> **Status (errkit alignment)**: all
> five languages (Python, TypeScript, Go, Java, C#) are converted to the full 9-category errkit
> hierarchy — `Code`/`HTTPStatus`/`Retryable` base fields with category-exact subclass names, as shown
> in the table below.

| HTTP status     | Python                        | TypeScript                    | Go                            | Java                          | C#                                |
|-----------------|-------------------------------|-------------------------------|-------------------------------|-------------------------------|-----------------------------------|
| base (5xx/unknown) | `SmriteaError`             | `SmriteaError`                | `SmriteaError`                | `SmriteaError`                | `SmriteaException`                |
| 400 Bad Request | `SmriteaBadRequestError`      | `SmriteaBadRequestError`      | `SmriteaBadRequestError`      | `SmriteaBadRequestError`      | `SmriteaBadRequestException`      |
| 401 Unauthorized | `SmriteaUnauthorizedError`   | `SmriteaUnauthorizedError`    | `SmriteaUnauthorizedError`    | `SmriteaUnauthorizedError`    | `SmriteaUnauthorizedException`    |
| 402 Payment Required | `SmriteaPaymentRequiredError` | `SmriteaPaymentRequiredError` | `SmriteaPaymentRequiredError` | `SmriteaPaymentRequiredError` | `SmriteaPaymentRequiredException` |
| 403 Forbidden   | `SmriteaForbiddenError`       | `SmriteaForbiddenError`       | `SmriteaForbiddenError`       | `SmriteaForbiddenError`       | `SmriteaForbiddenException`       |
| 404 Not Found   | `SmriteaNotFoundError`        | `SmriteaNotFoundError`        | `SmriteaNotFoundError`        | `SmriteaNotFoundError`        | `SmriteaNotFoundException`        |
| 409 Conflict (also a duplicate create of a document with no job: `DUPLICATE_DOCUMENT`) | `SmriteaConflictError`        | `SmriteaConflictError`        | `SmriteaConflictError`        | `SmriteaConflictError`        | `SmriteaConflictException`        |
| 422 Unprocessable | `SmriteaUnprocessableError` | `SmriteaUnprocessableError`   | `SmriteaUnprocessableError`   | `SmriteaUnprocessableError`   | `SmriteaUnprocessableException`   |
| 429 Too Many Requests | `SmriteaTooManyRequestsError` | `SmriteaTooManyRequestsError` | `SmriteaTooManyRequestsError` | `SmriteaTooManyRequestsError` | `SmriteaTooManyRequestsException` |
| deserialization | `SmriteaDeserializationError` | `SmriteaDeserializationError` | `SmriteaDeserializationError` | `SmriteaDeserializationError` | `SmriteaDeserializationException` |

> **C# naming convention**: C# uses `*Exception` suffix (e.g. `SmriteaException`) instead of
> `*Error` — this is intentional to follow C# idioms (`ArgumentException`, `HttpRequestException`).
> All other languages use `*Error`.
>
> **C# base fields (errkit alignment)**: every C# exception carries `Code` (server wire code),
> `HTTPStatus`, `Retryable`, `Body` (full parsed response body), and `RequestId` (`null` when absent;
> read from the body `request_id` field, else the `X-Request-ID` response header —
> `csharp/SmriteaException.cs#RequestId`). `SmriteaTooManyRequestsException` additionally carries
> `RetryAfter`.

---

## Retry-After Header Lookup

All five SDKs read `Retry-After` from the 429 response with the header name matched
case-insensitively: `Retry-After`, `retry-after`, and `RETRY-AFTER` are equivalent. The parsed value
populates the 429 error's `retry_after` / `retryAfter` / `RetryAfter` field and drives the retry sleep.

| Language   | Case-insensitive lookup                                                                                              |
|------------|----------------------------------------------------------------------------------------------------------------------|
| Python     | `python/src/smritea/exceptions.py#raise_for_status` compares `name.lower()`; `python/src/smritea/client.py#_parse_retry_after` indexes *urllib3* response headers |
| TypeScript | `typescript/src/client.ts#parseRetryAfter` uses `Headers.get` (Fetch spec)                                           |
| Go         | `go/errors.go#parseRetryAfter` uses `http.Header.Get` (canonicalizes the key)                                        |
| Java       | `java/src/main/java/ai/smritea/sdk/SmriteaClient.java#getRetryAfterHeader` uses `HttpHeaders.firstValue`             |
| C#         | `csharp/SmriteaClient.cs#GetRetryAfterHeader` compares with `StringComparison.OrdinalIgnoreCase`                     |
