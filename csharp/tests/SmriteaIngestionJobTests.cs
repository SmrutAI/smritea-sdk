using Smritea.Internal.Autogen.Api;
using Smritea.Internal.Autogen.Client;
using Smritea.Internal.Autogen.Model;
using WireMock.RequestBuilders;
using WireMock.ResponseBuilders;
using WireMock.Server;
using Xunit;

namespace Smritea.Sdk.Tests;

/// <summary>
/// Covers GetIngestionJobAsync, the one call that reads the state of an ingestion job. It must not wait or loop:
/// every call sends exactly one request (plus the 429 retries that every SDK call has).
/// </summary>
public class SmriteaIngestionJobTests : IDisposable
{
    private const string JobsPath = "/api/v1/sdk/ingestion-jobs";
    private const string MemoriesPath = "/api/v1/sdk/memories";
    private const string DocumentJobId = "job_0123456789abcdef";
    private const string ConversationJobId = "job_fedcba9876543210";

    private readonly WireMockServer _server;

    public SmriteaIngestionJobTests()
    {
        _server = WireMockServer.Start();
    }

    public void Dispose()
    {
        _server.Stop();
        _server.Dispose();
    }

    // Each row is (name, job id, the 200 body of the poll, the checks the returned view must pass).
    // The bodies are raw wire JSON, so every row also proves the generated model reads the wire names.
    public static TheoryData<string, string, string, Action<PublicIngestionJobView>> ViewRows => new()
    {
        {
            "completed document job: result with memories and counts, and the document",
            DocumentJobId,
            "{\"job_id\":\"" + DocumentJobId + "\",\"document_id\":\"doc_abc123\",\"status\":\"completed\","
            + "\"result\":{\"explicit_skip\":false,\"facts_extracted\":3,\"skipped_count\":1,\"updated_count\":2,"
            + "\"memories\":["
            + "{\"id\":\"mem_1\",\"content\":\"Alice moved to Berlin in 2024\",\"app_id\":\"app-test\","
            + "\"scope\":{\"document_id\":\"doc_abc123\",\"chunk_id\":\"chunk_1\",\"source_type\":\"document\"}},"
            + "{\"id\":\"mem_2\",\"content\":\"Alice works at Acme\",\"app_id\":\"app-test\","
            + "\"scope\":{\"document_id\":\"doc_abc123\",\"source_type\":\"document\"}}]},"
            + "\"document\":{\"document_id\":\"doc_abc123\",\"document_identifier\":\"handbook-2026\",\"kind\":\"document\","
            + "\"state\":\"completed\",\"content_omitted\":true,\"storage_url\":\"s3://bucket/doc_abc123\"}}",
            view =>
            {
                Assert.Equal(DocumentJobId, view.JobId);
                Assert.Equal("doc_abc123", view.DocumentId);
                Assert.Equal(IngestionJobStatus.IngestionJobStatusCompleted, view.Status);
                Assert.Null(view.Error);
                Assert.False(view.Retryable);

                var result = Assert.IsType<CreateMemoryResponse>(view.Result);
                Assert.False(result.ExplicitSkip);
                Assert.Equal(3, result.FactsExtracted);
                Assert.Equal(1, result.SkippedCount);
                Assert.Equal(2, result.UpdatedCount);
                Assert.Equal(2, result.Memories.Count);
                Assert.Equal("mem_1", result.Memories[0].Id);
                Assert.Equal("Alice moved to Berlin in 2024", result.Memories[0].Content);
                Assert.Equal("app-test", result.Memories[0].AppId);
                Assert.Equal("doc_abc123", result.Memories[0].Scope.DocumentId);
                Assert.Equal("chunk_1", result.Memories[0].Scope.ChunkId);
                Assert.Equal("document", result.Memories[0].Scope.SourceType);
                Assert.Equal("mem_2", result.Memories[1].Id);
                Assert.Equal("Alice works at Acme", result.Memories[1].Content);
                Assert.Null(result.Memories[1].Scope.ChunkId);

                var document = Assert.IsType<DocumentView>(view.Document);
                Assert.Equal("doc_abc123", document.DocumentId);
                Assert.Equal("handbook-2026", document.DocumentIdentifier);
                Assert.Equal("document", document.Kind);
                Assert.Equal("completed", document.State);
                Assert.True(document.ContentOmitted);
                Assert.Equal("s3://bucket/doc_abc123", document.StorageUrl);
            }
        },
        {
            "completed conversation job through the same method: explicit skip, nothing extracted",
            ConversationJobId,
            "{\"job_id\":\"" + ConversationJobId + "\",\"document_id\":\"doc_conv42\",\"status\":\"completed\","
            + "\"result\":{\"explicit_skip\":true,\"facts_extracted\":0,\"skipped_count\":4,\"updated_count\":0,\"memories\":[]},"
            + "\"document\":{\"document_id\":\"doc_conv42\",\"document_identifier\":\"chat-42\",\"kind\":\"conversation\","
            + "\"state\":\"completed\"}}",
            view =>
            {
                Assert.Equal(ConversationJobId, view.JobId);
                Assert.Equal("doc_conv42", view.DocumentId);
                Assert.Equal(IngestionJobStatus.IngestionJobStatusCompleted, view.Status);

                var result = Assert.IsType<CreateMemoryResponse>(view.Result);
                Assert.True(result.ExplicitSkip);
                Assert.Equal(0, result.FactsExtracted);
                Assert.Equal(4, result.SkippedCount);
                Assert.Equal(0, result.UpdatedCount);
                Assert.Empty(result.Memories);

                var document = Assert.IsType<DocumentView>(view.Document);
                Assert.Equal("conversation", document.Kind);
                Assert.Equal("chat-42", document.DocumentIdentifier);
                Assert.False(document.ContentOmitted);
                Assert.Null(document.StorageUrl);
            }
        },
        {
            "queued: no result, no document, no error",
            DocumentJobId,
            "{\"job_id\":\"" + DocumentJobId + "\",\"document_id\":\"doc_abc123\",\"status\":\"queued\"}",
            view =>
            {
                Assert.Equal(DocumentJobId, view.JobId);
                Assert.Equal(IngestionJobStatus.IngestionJobStatusQueued, view.Status);
                Assert.Null(view.Result);
                Assert.Null(view.Document);
                Assert.Null(view.Error);
                Assert.False(view.Retryable);
            }
        },
        {
            "processing: no result yet",
            ConversationJobId,
            "{\"job_id\":\"" + ConversationJobId + "\",\"document_id\":\"doc_conv42\",\"status\":\"processing\"}",
            view =>
            {
                Assert.Equal(ConversationJobId, view.JobId);
                Assert.Equal(IngestionJobStatus.IngestionJobStatusProcessing, view.Status);
                Assert.Null(view.Result);
                Assert.Null(view.Error);
                Assert.False(view.Retryable);
            }
        },
        {
            "failed and retryable: error text, retryable flag, no result",
            DocumentJobId,
            "{\"job_id\":\"" + DocumentJobId + "\",\"document_id\":\"doc_abc123\",\"status\":\"failed\","
            + "\"error\":\"extraction failed, try again\",\"retryable\":true}",
            view =>
            {
                Assert.Equal(IngestionJobStatus.IngestionJobStatusFailed, view.Status);
                Assert.Equal("extraction failed, try again", view.Error);
                Assert.True(view.Retryable);
                Assert.Null(view.Result);
            }
        },
        {
            "failed and not retryable: error text, retryable false, no result",
            ConversationJobId,
            "{\"job_id\":\"" + ConversationJobId + "\",\"document_id\":\"doc_conv42\",\"status\":\"failed\","
            + "\"error\":\"content rejected\",\"retryable\":false}",
            view =>
            {
                Assert.Equal(IngestionJobStatus.IngestionJobStatusFailed, view.Status);
                Assert.Equal("content rejected", view.Error);
                Assert.False(view.Retryable);
                Assert.Null(view.Result);
            }
        },
    };

    // Each row is (HTTP status, the exception type it must map to).
    public static TheoryData<int, Type> ErrorRows => new()
    {
        { 400, typeof(SmriteaBadRequestException) },
        { 401, typeof(SmriteaUnauthorizedException) },
        { 402, typeof(SmriteaPaymentRequiredException) },
        { 403, typeof(SmriteaForbiddenException) },
        { 404, typeof(SmriteaNotFoundException) },
        { 409, typeof(SmriteaConflictException) },
        { 422, typeof(SmriteaUnprocessableException) },
        { 500, typeof(SmriteaException) },
    };

    // Each row is (name, the argument). GetAsync(memoryId) has no check of its own for an empty ID, so the job call must
    // treat a null and an empty ID exactly as it does.
    public static TheoryData<string, string?> EmptyIdRows => new()
    {
        { "null id", null },
        { "empty id", string.Empty },
    };

    [Theory]
    [MemberData(nameof(ViewRows))]
    public async Task GetIngestionJobAsync_ReturnsTheStateOfTheJob(
        string name,
        string jobId,
        string body,
        Action<PublicIngestionJobView> check)
    {
        StubJob(jobId, 200, body);

        using var client = CreateClient();
        var view = await client.GetIngestionJobAsync(jobId);

        Assert.NotNull(view);
        check(view);

        // It reads the state once and returns: no wait, no loop, so a queued or processing job comes back as it is.
        var entry = Assert.Single(_server.LogEntries);
        Assert.True(entry.RequestMessage!.Method == "GET", name);
        Assert.True(entry.RequestMessage.Path == $"{JobsPath}/{jobId}", name);
    }

    [Fact]
    public async Task GetIngestionJobAsync_SendsTheAppIdAndApiKeyHeaders()
    {
        StubJob(DocumentJobId, 200, QueuedBody(DocumentJobId));

        using var client = CreateClient();
        await client.GetIngestionJobAsync(DocumentJobId);

        var headers = Assert.Single(_server.LogEntries).RequestMessage!.Headers!;
        Assert.Equal("app-test", headers["X-App-ID"].First());
        Assert.Equal("test-key", headers["X-API-Key"].First());
    }

    [Fact]
    public async Task GetIngestionJobAsync_SendsTheTraceIdHeader()
    {
        StubJob(DocumentJobId, 200, QueuedBody(DocumentJobId));

        using var client = new SmriteaClient("test-key", "app-test", _server.Url, maxRetries: 0, traceId: "trace-abc12345");
        await client.GetIngestionJobAsync(DocumentJobId);

        var headers = Assert.Single(_server.LogEntries).RequestMessage!.Headers!;
        Assert.Equal("trace-abc12345", headers["X-Trace-ID"].First());
    }

    [Theory]
    [MemberData(nameof(ErrorRows))]
    public async Task GetIngestionJobAsync_ErrorStatus_MapsToTheTypedException(int status, Type expected)
    {
        StubJob(DocumentJobId, status, "{\"code\":\"SOME_CODE\",\"message\":\"boom\",\"retryable\":true,\"request_id\":\"req_body_1\"}");

        using var client = CreateClient();
        var ex = await Assert.ThrowsAnyAsync<SmriteaException>(() => client.GetIngestionJobAsync(DocumentJobId));

        Assert.Equal(expected, ex.GetType());
        Assert.Equal(status, ex.HTTPStatus);
        Assert.Equal("SOME_CODE", ex.Code);
        Assert.Equal("boom", ex.Message);
        Assert.True(ex.Retryable);
        Assert.Equal("req_body_1", ex.RequestId);
        Assert.NotNull(ex.Body);
    }

    [Fact]
    public async Task GetIngestionJobAsync_UnknownJob_ThrowsNotFoundWithTheCodeAndRequestIdHeader()
    {
        // The request ID comes from the X-Request-ID header when the body has none.
        _server.Given(Request.Create().WithPath($"{JobsPath}/job_missing").UsingGet())
            .RespondWith(Response.Create().WithStatusCode(404)
                .WithHeader("Content-Type", "application/json")
                .WithHeader("X-Request-ID", "req_header_9")
                .WithBody("{\"code\":\"JOB_NOT_FOUND\",\"message\":\"no such job\"}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaNotFoundException>(() => client.GetIngestionJobAsync("job_missing"));

        Assert.Equal("JOB_NOT_FOUND", ex.Code);
        Assert.Equal("no such job", ex.Message);
        Assert.Equal(404, ex.HTTPStatus);
        Assert.Equal("req_header_9", ex.RequestId);
    }

    [Fact]
    public async Task GetIngestionJobAsync_NullBody_ThrowsSmriteaDeserializationException()
    {
        StubJob(DocumentJobId, 200, "null");

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaDeserializationException>(() => client.GetIngestionJobAsync(DocumentJobId));
    }

    // GetAsync and GetIngestionJobAsync must answer a null or empty ID the same way: same exception type, same
    // number of requests. The row also pins the type, so a change in both would still be seen.
    [Theory]
    [MemberData(nameof(EmptyIdRows))]
    public async Task GetIngestionJobAsync_EmptyId_BehavesLikeGetAsync(string name, string? id)
    {
        using var client = CreateClient();

        var memoryError = await Assert.ThrowsAnyAsync<SmriteaException>(() => client.GetAsync(id!));
        var memoryRequests = _server.LogEntries.Count();
        var jobError = await Assert.ThrowsAnyAsync<SmriteaException>(() => client.GetIngestionJobAsync(id!));
        var jobRequests = _server.LogEntries.Count() - memoryRequests;

        Assert.True(memoryError.GetType() == jobError.GetType(), $"{name}: GetAsync {memoryError.GetType()}, job {jobError.GetType()}");
        Assert.True(memoryError.HTTPStatus == jobError.HTTPStatus, name);
        Assert.True(memoryRequests == jobRequests, $"{name}: GetAsync sent {memoryRequests}, job sent {jobRequests}");
        Assert.True(
            id is null
                ? jobError is SmriteaBadRequestException && jobRequests == 0
                : jobError is SmriteaNotFoundException && jobRequests == 1,
            $"{name}: got {jobError.GetType()} after {jobRequests} requests");
    }

    [Fact]
    public async Task GetIngestionJobAsync_429_RetryThenSuccess()
    {
        // The first stub matches in any state and moves the scenario to "retried"; the second stub then answers.
        _server.Given(Request.Create().WithPath($"{JobsPath}/{DocumentJobId}").UsingGet())
            .InScenario("retry")
            .WillSetStateTo("retried")
            .RespondWith(Response.Create().WithStatusCode(429)
                .WithHeader("Retry-After", "1")
                .WithBody("{\"detail\":\"rate limited\"}"));
        _server.Given(Request.Create().WithPath($"{JobsPath}/{DocumentJobId}").UsingGet())
            .InScenario("retry")
            .WhenStateIs("retried")
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(QueuedBody(DocumentJobId)));

        using var client = CreateClient();
        var view = await client.GetIngestionJobAsync(DocumentJobId);

        Assert.Equal(IngestionJobStatus.IngestionJobStatusQueued, view.Status);
        Assert.Equal(2, _server.LogEntries.Count());
    }

    [Fact]
    public async Task GetIngestionJobAsync_429_Exhausted_ThrowsSmriteaTooManyRequestsException()
    {
        // maxRetries=2 means 3 attempts; every one returns 429.
        StubJob(DocumentJobId, 429, "{\"detail\":\"rate limited\"}", retryAfter: "1");

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaTooManyRequestsException>(() => client.GetIngestionJobAsync(DocumentJobId));

        Assert.Equal(1, ex.RetryAfter);
        Assert.Equal(3, _server.LogEntries.Count());
    }

    [Fact]
    public async Task GetIngestionJobAsync_429_WithNoRetries_SendsOneRequest()
    {
        StubJob(DocumentJobId, 429, "{\"detail\":\"rate limited\"}", retryAfter: "1");

        using var client = CreateClient(maxRetries: 0);
        await Assert.ThrowsAsync<SmriteaTooManyRequestsException>(() => client.GetIngestionJobAsync(DocumentJobId));

        Assert.Single(_server.LogEntries);
    }

    [Fact]
    public async Task GetIngestionJobAsync_CancelledToken_ThrowsBeforeAnyResponse()
    {
        StubJob(DocumentJobId, 200, QueuedBody(DocumentJobId));
        using var cts = new CancellationTokenSource();
        await cts.CancelAsync();

        using var client = CreateClient();
        await Assert.ThrowsAnyAsync<OperationCanceledException>(() => client.GetIngestionJobAsync(DocumentJobId, cts.Token));
    }

    private static string QueuedBody(string jobId) =>
        new PublicIngestionJobView(jobId: jobId, documentId: "doc_abc123", status: IngestionJobStatus.IngestionJobStatusQueued).ToJson();

    private SmriteaClient CreateClient(int maxRetries = 2)
    {
        var config = new Configuration
        {
            // The server root only: the generated paths already include /api/v1/...
            BasePath = _server.Url,
        };
        config.ApiKey["X-API-Key"] = "test-key";
        return new SmriteaClient(
            "app-test",
            maxRetries,
            new SDKMemoryApi(config),
            new SDKDocumentApi(config),
            new SDKIngestionJobApi(config));
    }

    private void StubJob(string jobId, int status, string body, string? retryAfter = null)
    {
        var response = Response.Create()
            .WithStatusCode(status)
            .WithHeader("Content-Type", "application/json")
            .WithBody(body);
        if (retryAfter is not null)
        {
            response = response.WithHeader("Retry-After", retryAfter);
        }

        _server.Given(Request.Create().WithPath($"{JobsPath}/{jobId}").UsingGet())
            .RespondWith(response);
    }
}
