using System.Globalization;
using System.Text.Json;
using Newtonsoft.Json;
using Smritea.Internal.Autogen.Api;
using Smritea.Internal.Autogen.Client;
using Smritea.Internal.Autogen.Model;
using WireMock.RequestBuilders;
using WireMock.ResponseBuilders;
using WireMock.Server;
using Xunit;

namespace Smritea.Sdk.Tests;

public class SmriteaClientTests : IDisposable
{
    internal const string MemoriesPath = "/api/v1/sdk/memories";
    internal const string DocumentsPath = "/api/v1/sdk/documents";
    private const string SearchPath = "/api/v1/sdk/memories/search";

    private readonly WireMockServer _server;

    public SmriteaClientTests()
    {
        _server = WireMockServer.Start();
    }

    /// <summary>The two add methods; every row that must hold for both runs once per value.</summary>
    public enum AddKind
    {
        Document,
        Conversation,
    }

    public void Dispose()
    {
        _server.Stop();
        _server.Dispose();
    }

    // -----------------------------------------------------------------------
    // Test response helpers — build from autogen types so field names stay in sync
    // -----------------------------------------------------------------------

    // The 202 body of POST /memories: the handle of the queued ingestion job.
    internal static string MemCreateJson(string jobId) =>
        new IngestionJobHandle(jobId: jobId, status: IngestionJobStatus.IngestionJobStatusQueued).ToJson();

    // The 202 body of POST /documents: the handle of the queued ingestion job.
    internal static string DocCreateJson(string jobId) =>
        new IngestionJobHandle(jobId: jobId, status: IngestionJobStatus.IngestionJobStatusQueued).ToJson();

    // The helpers below are shared with the other test classes: they run one add method by kind.
    internal static Task InvokeAdd(SmriteaClient client, AddKind kind, AddOptions? opts = null, CancellationToken ct = default) =>
        kind switch
        {
            AddKind.Document => client.AddAsync("hello world", opts, ct),
            AddKind.Conversation => client.AddConversationAsync(new[] { new Message("alice", "user", "hello world") }, opts, ct),
            _ => throw new ArgumentOutOfRangeException(nameof(kind), kind, "unknown add kind"),
        };

    // Runs one add method by kind and returns the handle of the job.
    private static Task<IngestionJobHandle> InvokeAddHandle(SmriteaClient client, AddKind kind) =>
        kind switch
        {
            AddKind.Document => client.AddAsync("hello world"),
            AddKind.Conversation => client.AddConversationAsync(new[] { new Message("alice", "user", "hello world") }),
            _ => throw new ArgumentOutOfRangeException(nameof(kind), kind, "unknown add kind"),
        };

    internal static string AddPath(AddKind kind) =>
        kind == AddKind.Document ? DocumentsPath : MemoriesPath;

    internal static string AddSuccessBody(AddKind kind) =>
        kind == AddKind.Document ? DocCreateJson("job_0123456789abcdef") : MemCreateJson("job_fedcba9876543210");

    private SmriteaClient CreateClient(int maxRetries = 2)
    {
        var config = new Configuration
        {
            // Use the WireMock server root only — the autogen paths include /api/v1/... already.
            BasePath = _server.Url,
        };
        config.ApiKey["X-API-Key"] = "test-key";
        return new SmriteaClient("app-test", maxRetries, new SDKMemoryApi(config), new SDKDocumentApi(config), new SDKIngestionJobApi(config));
    }

    // Stubs a response with the given status (200 by default) for the given path.
    private void StubOk(string path, string body, int status = 200)
    {
        _server.Given(Request.Create().WithPath(path).UsingPost())
            .RespondWith(Response.Create().WithStatusCode(status)
                .WithHeader("Content-Type", "application/json")
                .WithBody(body));
    }

    private JsonDocument SentBody()
    {
        var body = Assert.Single(_server.LogEntries).RequestMessage?.Body;
        Assert.NotNull(body);
        return JsonDocument.Parse(body);
    }

    // -----------------------------------------------------------------------
    // Add (document)
    // -----------------------------------------------------------------------

    // A 202 with an IngestionJobHandle body: each add call returns the handle with the job id and the queued
    // status of its own job. The job id is not a document id, so no row uses a "doc_" prefix.
    [Theory]
    [InlineData(AddKind.Document, "job_0123456789abcdef")]
    [InlineData(AddKind.Conversation, "job_fedcba9876543210")]
    public async Task Add_Accepted_ReturnsJobHandle(AddKind kind, string jobId)
    {
        StubOk(AddPath(kind), DocCreateJson(jobId), 202);

        using var client = CreateClient();
        var result = kind == AddKind.Document
            ? await client.AddAsync("hello world")
            : await client.AddConversationAsync(new[] { new Message("alice", "user", "hello world") });

        Assert.NotNull(result);
        Assert.Equal(jobId, result.JobId);
        Assert.Equal(IngestionJobStatus.IngestionJobStatusQueued, result.Status);
    }

    // Each row is (name, document identifier, metadata, relative standing, the whole body the request must carry).
    // The expected body lists every sent top-level field with its compact JSON value, so an unset option must be absent.
    public static TheoryData<string, string?, Dictionary<string, object>?, RelativeStanding?, string> AddDocumentRows => new()
    {
        { "content only", null, null, null, "content=\"hello world\"" },
        { "with identifier", "handbook-2026", null, null, "content=\"hello world\"|scope={\"document_identifier\":\"handbook-2026\"}" },
        {
            "with metadata", null, new Dictionary<string, object> { ["team"] = "ops" }, null,
            "content=\"hello world\"|metadata={\"team\":\"ops\"}"
        },
        {
            "with importance only", null, null, new RelativeStanding().WithImportance(0.5f),
            "content=\"hello world\"|relative_standing={\"importance\":0.5}"
        },
        {
            "with exponential decay", null, null, new RelativeStanding().WithDecay(new Decay().WithFunction("exponential").WithRatePerDay(0.05f)),
            "content=\"hello world\"|relative_standing={\"decay\":{\"function\":\"exponential\",\"rate_per_day\":0.05}}"
        },
        {
            "with everything", "handbook-2026", new Dictionary<string, object> { ["team"] = "ops" },
            new RelativeStanding().WithImportance(1f).WithDecay(new Decay().WithFunction("linear").WithZeroAfterDays(90f)),
            "content=\"hello world\"|metadata={\"team\":\"ops\"}|relative_standing={\"decay\":{\"function\":\"linear\",\"zero_after_days\":90},\"importance\":1}"
            + "|scope={\"document_identifier\":\"handbook-2026\"}"
        },
    };

    [Theory]
    [MemberData(nameof(AddDocumentRows))]
    public async Task AddAsync_SendsOnlyTheOptionsThatAreSet(
        string name,
        string? identifier,
        Dictionary<string, object>? metadata,
        RelativeStanding? standing,
        string expected)
    {
        StubOk(DocumentsPath, DocCreateJson("job_0123456789abcdef"), 202);
        var opts = new AddOptions();
        if (identifier is not null)
        {
            opts.WithDocumentIdentifier(identifier);
        }

        if (metadata is not null)
        {
            opts.WithMetadata(metadata);
        }

        if (standing is not null)
        {
            opts.WithRelativeStanding(standing);
        }

        using var client = CreateClient();
        await client.AddAsync("hello world", opts);

        using var document = SentBody();
        var sent = document.RootElement.EnumerateObject()
            .Select(p => $"{p.Name}={CanonicalJson(p.Value)}")
            .OrderBy(s => s, StringComparer.Ordinal);
        var sentBody = string.Join("|", sent);
        Assert.True(expected == sentBody, $"{name}: want '{expected}', got '{sentBody}'");
    }

    // -----------------------------------------------------------------------
    // Add (conversation)
    // -----------------------------------------------------------------------

    // Each row is (name, messages, document identifier, the messages array and scope the request must carry).
    public static TheoryData<string, Message[], string?, string> AddConversationRows => new()
    {
        {
            "one message", new[] { new Message("alice", "user", "I moved to Berlin") }, null,
            "messages=[{\"actor_id\":\"alice\",\"actor_type\":\"user\",\"content\":\"I moved to Berlin\"}]"
        },
        {
            "several messages keep their order",
            new[]
            {
                new Message("alice", "user", "First").WithActorName("Alice"),
                new Message("bot-1", "agent", "Second"),
                new Message("sys", "system", "Third"),
            },
            null,
            "messages=[{\"actor_id\":\"alice\",\"actor_name\":\"Alice\",\"actor_type\":\"user\",\"content\":\"First\"},"
            + "{\"actor_id\":\"bot-1\",\"actor_type\":\"agent\",\"content\":\"Second\"},"
            + "{\"actor_id\":\"sys\",\"actor_type\":\"system\",\"content\":\"Third\"}]"
        },
        {
            "event time is passed through unchanged",
            new[] { new Message("alice", "USER", "Hi").WithEventOccurredAt("2026-05-20T18:05:00Z") },
            null,
            "messages=[{\"actor_id\":\"alice\",\"actor_type\":\"user\",\"content\":\"Hi\",\"event_occurred_at\":\"2026-05-20T18:05:00Z\"}]"
        },
        {
            "with identifier", new[] { new Message("alice", "user", "Hi") }, "chat-42",
            "messages=[{\"actor_id\":\"alice\",\"actor_type\":\"user\",\"content\":\"Hi\"}]|scope={\"document_identifier\":\"chat-42\"}"
        },
    };

    [Theory]
    [MemberData(nameof(AddConversationRows))]
    public async Task AddConversationAsync_SendsTheMessagesAndOnlyTheOptionsThatAreSet(
        string name,
        Message[] messages,
        string? identifier,
        string expected)
    {
        StubOk(MemoriesPath, MemCreateJson("job_fedcba9876543210"), 202);
        var opts = identifier is null ? null : new AddOptions().WithDocumentIdentifier(identifier);

        using var client = CreateClient();
        await client.AddConversationAsync(messages, opts);

        using var document = SentBody();
        var sent = document.RootElement.EnumerateObject()
            .Select(p => $"{p.Name}={CanonicalJson(p.Value)}")
            .OrderBy(s => s, StringComparer.Ordinal);
        var sentBody = string.Join("|", sent);
        Assert.True(expected == sentBody, $"{name}: want '{expected}', got '{sentBody}'");
    }

    // Each row is (name, metadata, relative standing, expected metadata, expected relative_standing); "" means absent.
    public static TheoryData<string, Dictionary<string, object>?, RelativeStanding?, string, string> AddConversationOptionRows => new()
    {
        { "none", null, null, string.Empty, string.Empty },
        { "metadata", new Dictionary<string, object> { ["k"] = 1 }, null, "{\"k\":1}", string.Empty },
        {
            "gaussian decay with importance", null,
            new RelativeStanding().WithImportance(0.25f).WithDecay(new Decay().WithFunction("gaussian").WithScaleDays(30f)),
            string.Empty, "{\"decay\":{\"function\":\"gaussian\",\"scale_days\":30},\"importance\":0.25}"
        },
        { "decay none", null, new RelativeStanding().WithDecay(new Decay().WithFunction("none")), string.Empty, "{\"decay\":{\"function\":\"none\"}}" },
    };

    [Theory]
    [MemberData(nameof(AddConversationOptionRows))]
    public async Task AddConversationAsync_MapsMetadataAndRelativeStanding(
        string name,
        Dictionary<string, object>? metadata,
        RelativeStanding? standing,
        string expectedMetadata,
        string expectedStanding)
    {
        StubOk(MemoriesPath, MemCreateJson("job_fedcba9876543210"), 202);
        var opts = new AddOptions();
        if (metadata is not null)
        {
            opts.WithMetadata(metadata);
        }

        if (standing is not null)
        {
            opts.WithRelativeStanding(standing);
        }

        using var client = CreateClient();
        await client.AddConversationAsync(new[] { new Message("alice", "user", "Hi") }, opts);

        using var document = SentBody();
        var root = document.RootElement;
        Assert.True(
            expectedMetadata == (root.TryGetProperty("metadata", out var m) ? CanonicalJson(m) : string.Empty),
            $"{name}: metadata");
        Assert.True(
            expectedStanding == (root.TryGetProperty("relative_standing", out var s) ? CanonicalJson(s) : string.Empty),
            $"{name}: relative_standing");
    }

    // Each row is (name, messages). Every row must be rejected before a request is sent.
    public static TheoryData<string, IReadOnlyList<Message>?> InvalidConversationRows => new()
    {
        { "null list", null },
        { "empty list", Array.Empty<Message>() },
        { "list with a null element", new Message[] { new Message("alice", "user", "Hi"), null! } },
    };

    [Theory]
    [MemberData(nameof(InvalidConversationRows))]
    public async Task AddConversationAsync_InvalidMessages_ThrowsBadRequestBeforeAnyRequest(string name, IReadOnlyList<Message>? messages)
    {
        using var client = CreateClient();

        var ex = await Assert.ThrowsAsync<SmriteaBadRequestException>(() => client.AddConversationAsync(messages!));

        Assert.True(ex.HTTPStatus == 400, name);
        Assert.True(ex.Code == "INVALID_MESSAGES", name);
        Assert.True(!ex.Retryable, name);
        Assert.True(ex.Message == "messages must be a non-empty list", name);
        Assert.False(_server.LogEntries.Any(), name);
    }

    [Fact]
    public async Task AddConversationAsync_UnknownActorType_ThrowsBeforeAnyRequest()
    {
        using var client = CreateClient();

        await Assert.ThrowsAsync<ArgumentException>(
            () => client.AddConversationAsync(new[] { new Message("alice", "robot", "Hi") }));

        Assert.Empty(_server.LogEntries);
    }

    // -----------------------------------------------------------------------
    // Add -- the app id header and the API key go on both methods
    // -----------------------------------------------------------------------

    public static TheoryData<AddKind> AddKinds => new() { AddKind.Document, AddKind.Conversation };

    [Theory]
    [MemberData(nameof(AddKinds))]
    public async Task Add_SendsTheAppIdAndApiKeyHeaders(AddKind kind)
    {
        StubOk(AddPath(kind), AddSuccessBody(kind), 202);

        using var client = CreateClient();
        await InvokeAdd(client, kind);

        var headers = Assert.Single(_server.LogEntries).RequestMessage!.Headers!;
        Assert.Equal("app-test", headers["X-App-ID"].First());
        Assert.Equal("test-key", headers["X-API-Key"].First());
        using var document = SentBody();
        Assert.False(document.RootElement.TryGetProperty("app_id", out _), "app_id must never be in the body");
    }

    // -----------------------------------------------------------------------
    // Search
    // -----------------------------------------------------------------------

    [Fact]
    public async Task SearchAsync_Success_ReturnsList()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[{\"memory\":{\"id\":\"mem-1\",\"content\":\"found\"},\"score\":0.9}]}"));

        using var client = CreateClient();
        var results = await client.SearchAsync("found");

        Assert.NotNull(results);
        Assert.Single(results);
        Assert.Equal("mem-1", results[0].Memory!.Id);
        Assert.Equal("found", results[0].Memory!.Content);
        Assert.Equal(0.9m, results[0].Score!, 3);
    }

    [Fact]
    public async Task SearchAsync_EmptyResult_ReturnsEmptyList()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[]}"));

        using var client = CreateClient();
        var results = await client.SearchAsync("nothing");

        Assert.NotNull(results);
        Assert.Empty(results);
    }

    [Fact]
    public async Task SearchAsync_TemporalFilters_SentInRequest()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost()
                .WithBody(b => b != null
                    && b.Contains("\"from_time\":\"2024-01-01T00:00:00Z\"")
                    && b.Contains("\"to_time\":\"2024-12-31T23:59:59Z\"")
                    && b.Contains("\"valid_at\":\"2024-06-15T12:00:00Z\"")))
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[{\"memory\":{\"id\":\"mem-t1\",\"content\":\"temporal\"},\"score\":0.8}]}"));

        using var client = CreateClient();
        var opts = new SearchOptions()
            .WithFromTime("2024-01-01T00:00:00Z")
            .WithToTime("2024-12-31T23:59:59Z")
            .WithValidAt("2024-06-15T12:00:00Z");
        var results = await client.SearchAsync("temporal", opts);

        Assert.NotNull(results);
        Assert.Single(results);
        Assert.Equal("mem-t1", results[0].Memory!.Id);
    }

    [Fact]
    public async Task SearchAsync_SpeakerActorId_SentTopLevelInRequest()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost()
                .WithBody(b => b != null && b.Contains("\"speaker_actor_id\":\"agent-ravi\"")))
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[]}"));

        using var client = CreateClient();
        var opts = new SearchOptions().WithSpeakerActorId("agent-ravi");
        var results = await client.SearchAsync("find stuff", opts);

        Assert.NotNull(results);
        Assert.Empty(results);
    }

    // Each row is (name, document ID, source type, the whole scope the request must carry).
    // The expected scope lists every sent field, so an unset field must be absent.
    public static TheoryData<string, string?, string?, string> SearchScopeRows => new()
    {
        { "document id only", "doc_abc123", null, "document_id=doc_abc123" },
        { "source type conversation", null, "conversation", "source_type=conversation" },
        { "source type document", null, "document", "source_type=document" },
        { "source type api", null, "api", "source_type=api" },
        { "source type is case-insensitive", null, "DOCUMENT", "source_type=document" },
        { "document id with source type", "doc_abc123", "document", "document_id=doc_abc123|source_type=document" },
    };

    [Theory]
    [MemberData(nameof(SearchScopeRows))]
    public async Task SearchAsync_Scope_SentInRequest(string name, string? documentId, string? sourceType, string expectedScope)
    {
        StubOk(SearchPath, "{\"memories\":[]}");
        var scope = new SearchScope();
        if (documentId is not null)
        {
            scope.WithDocumentId(documentId);
        }

        if (sourceType is not null)
        {
            scope.WithSourceType(sourceType);
        }

        using var client = CreateClient();
        var results = await client.SearchAsync("find docs", new SearchOptions().WithScope(scope));

        Assert.Empty(results);
        using var document = SentBody();
        var sent = document.RootElement.GetProperty("scope").EnumerateObject()
            .Select(p => $"{p.Name}={FormatJsonValue(p.Value)}")
            .OrderBy(s => s, StringComparer.Ordinal);
        var sentScope = string.Join("|", sent);
        Assert.True(expectedScope == sentScope, $"{name}: want '{expectedScope}', got '{sentScope}'");
    }

    [Fact]
    public async Task SearchAsync_UnknownSourceType_ThrowsBeforeAnyRequest()
    {
        using var client = CreateClient();
        var opts = new SearchOptions().WithScope(new SearchScope().WithSourceType("not_a_source"));

        await Assert.ThrowsAsync<ArgumentException>(() => client.SearchAsync("find docs", opts));

        Assert.Empty(_server.LogEntries);
    }

    [Fact]
    public async Task SearchAsync_SendsTheAppIdHeader()
    {
        StubOk(SearchPath, "{\"memories\":[]}");

        using var client = CreateClient();
        await client.SearchAsync("find docs");

        var headers = Assert.Single(_server.LogEntries).RequestMessage!.Headers!;
        Assert.Equal("app-test", headers["X-App-ID"].First());
    }

    // Each row is (name, the 200 body of the search, the checks the returned list must pass).
    // The bodies are raw wire JSON, so every row also proves the generated model reads the wire names.
    // Rows C1 to C3: a deep search entry is a stored memory; a quick search entry is a whole chunk in the same fields.
    public static TheoryData<string, string, Action<IReadOnlyList<SearchMemoryResponse>>> SearchResponseRows => new()
    {
        {
            "C1 deep search: the stored memory text and a mem_ id",
            "{\"memories\":[{\"memory\":{\"id\":\"mem_deep1\",\"content\":\"Alice moved to Berlin in 2024\",\"app_id\":\"app-test\","
            + "\"scope\":{\"document_id\":\"doc_abc123\",\"source_type\":\"document\"}},\"score\":0.9}]}",
            results =>
            {
                var result = Assert.Single(results);
                Assert.True(result.Memory!.Id == "mem_deep1", "deep search: the memory id");
                Assert.True(result.Memory.Id.StartsWith("mem_", StringComparison.Ordinal), "deep search: a mem_ id");
                Assert.True(result.Memory.Content == "Alice moved to Berlin in 2024", "deep search: the stored memory text");
                Assert.True(result.Memory.Scope.DocumentId == "doc_abc123", "deep search: the scope document id");
                Assert.True(result.Memory.Scope.SourceType == "document", "deep search: the scope source type");
                Assert.True(result.Memory.Scope.ChunkId is null, "deep search: a memory without a chunk has no chunk id");
                Assert.Equal(0.9m, result.Score!, 3);
            }
        },
        {
            "C2 quick search: two entries with the whole chunk content in order, chk_ ids in Id and Scope.ChunkId",
            "{\"memories\":["
            + "{\"memory\":{\"id\":\"chk_first\",\"content\":\"Alice moved to Berlin in 2024. She works at Acme.\",\"app_id\":\"app-test\","
            + "\"scope\":{\"document_id\":\"doc_abc123\",\"chunk_id\":\"chk_first\",\"source_type\":\"document\"}},\"score\":0.8},"
            + "{\"memory\":{\"id\":\"chk_second\",\"content\":\"Bob joined the team in 2025.\\nHe lives in Pune.\",\"app_id\":\"app-test\","
            + "\"scope\":{\"document_id\":\"doc_abc123\",\"chunk_id\":\"chk_second\",\"source_type\":\"document\"}},\"score\":0.6}]}",
            results =>
            {
                Assert.True(results.Count == 2, $"quick search: want 2 entries, got {results.Count}");
                Assert.True(results[0].Memory!.Id == "chk_first", "quick search: first entry id");
                Assert.True(results[0].Memory.Scope.ChunkId == "chk_first", "quick search: first entry chunk id");
                Assert.True(
                    results[0].Memory.Content == "Alice moved to Berlin in 2024. She works at Acme.",
                    "quick search: first entry carries the whole chunk content");
                Assert.Equal(0.8m, results[0].Score!, 3);
                Assert.True(results[1].Memory!.Id == "chk_second", "quick search: second entry id");
                Assert.True(results[1].Memory.Scope.ChunkId == "chk_second", "quick search: second entry chunk id");
                Assert.True(
                    results[1].Memory.Content == "Bob joined the team in 2025.\nHe lives in Pune.",
                    "quick search: second entry carries the whole chunk content");
                Assert.Equal(0.6m, results[1].Score!, 3);
                Assert.True(
                    results.All(r => r.Memory!.Id.StartsWith("chk_", StringComparison.Ordinal) && r.Memory.Scope.SourceType == "document"
                        && r.Memory.Scope.DocumentId == "doc_abc123"),
                    "quick search: every entry has a chk_ id and the same scope types");
            }
        },
        {
            "C3 zero matches: an empty list",
            "{\"memories\":[]}",
            results => Assert.True(results is not null && results.Count == 0, "zero matches: an empty list, not null")
        },
    };

    [Theory]
    [MemberData(nameof(SearchResponseRows))]
    public async Task SearchAsync_ReturnsTheEntriesOfTheResponse(string name, string body, Action<IReadOnlyList<SearchMemoryResponse>> check)
    {
        StubOk(SearchPath, body);

        using var client = CreateClient();
        var results = await client.SearchAsync("find stuff");

        Assert.NotNull(results);
        check(results);
        Assert.True(_server.LogEntries.Count() == 1, $"{name}: one request");
    }

    // Each row is (name, the options, the whole request body as sorted "name=value" pairs; a nested object gets a "parent." prefix).
    // Row C4: scope, filters, limit, method and times are forwarded unchanged.
    public static TheoryData<string, SearchOptions, string> SearchForwardRows => new()
    {
        { "C4 query only", new SearchOptions(), "query=find stuff" },
        {
            "C4 document id and source type",
            new SearchOptions().WithScope(new SearchScope().WithDocumentId("doc_abc123").WithSourceType("conversation")),
            "query=find stuff|scope.document_id=doc_abc123|scope.source_type=conversation"
        },
        {
            "C4 metadata filter",
            new SearchOptions().WithMetadataFilter(new Dictionary<string, object> { ["team"] = "ops" }),
            "metadata_filter.team=ops|query=find stuff"
        },
        { "C4 limit", new SearchOptions().WithLimit(7), "limit=7|query=find stuff" },
        { "C4 deep method", new SearchOptions().WithMethod("deep_search"), "method=deep_search|query=find stuff" },
        { "C4 quick method", new SearchOptions().WithMethod("quick_search"), "method=quick_search|query=find stuff" },
        {
            "C4 from, to and valid-at",
            new SearchOptions().WithFromTime("2026-01-01T00:00:00Z").WithToTime("2026-06-30T23:59:59Z").WithValidAt("2026-03-15T12:00:00Z"),
            "from_time=2026-01-01T00:00:00Z|query=find stuff|to_time=2026-06-30T23:59:59Z|valid_at=2026-03-15T12:00:00Z"
        },
        {
            "C4 everything together",
            new SearchOptions()
                .WithScope(new SearchScope().WithDocumentId("doc_abc123").WithSourceType("document"))
                .WithMetadataFilter(new Dictionary<string, object> { ["team"] = "ops" })
                .WithLimit(3)
                .WithMethod("quick_search")
                .WithFromTime("2026-01-01T00:00:00Z")
                .WithToTime("2026-06-30T23:59:59Z")
                .WithValidAt("2026-03-15T12:00:00Z"),
            "from_time=2026-01-01T00:00:00Z|limit=3|metadata_filter.team=ops|method=quick_search|query=find stuff"
            + "|scope.document_id=doc_abc123|scope.source_type=document|to_time=2026-06-30T23:59:59Z|valid_at=2026-03-15T12:00:00Z"
        },
    };

    [Theory]
    [MemberData(nameof(SearchForwardRows))]
    public async Task SearchAsync_ForwardsTheOptionsUnchanged(string name, SearchOptions opts, string expected)
    {
        StubOk(SearchPath, "{\"memories\":[]}");

        using var client = CreateClient();
        await client.SearchAsync("find stuff", opts);

        using var document = SentBody();
        var sentBody = FlattenObject(document.RootElement);
        Assert.True(expected == sentBody, $"{name}: want '{expected}', got '{sentBody}'");
    }

    // -----------------------------------------------------------------------
    // Get
    // -----------------------------------------------------------------------

    [Fact]
    public async Task GetAsync_Success_ReturnsMemory()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/mem-99").UsingGet())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"id\":\"mem-99\",\"content\":\"stored content\",\"app_id\":\"app-test\"}"));

        using var client = CreateClient();
        var mem = await client.GetAsync("mem-99");

        Assert.NotNull(mem);
        Assert.Equal("mem-99", mem.Id);
        Assert.Equal("stored content", mem.Content);
    }

    // -----------------------------------------------------------------------
    // Delete
    // -----------------------------------------------------------------------

    [Fact]
    public async Task DeleteAsync_Success_NoException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/mem-99").UsingDelete())
            .RespondWith(Response.Create().WithStatusCode(204));

        using var client = CreateClient();
        await client.DeleteAsync("mem-99");
    }

    // -----------------------------------------------------------------------
    // Error mapping
    // -----------------------------------------------------------------------

    // Each row is (add method, HTTP status, the exception type it must map to).
    public static TheoryData<AddKind, int, Type> AddErrorRows
    {
        get
        {
            var statuses = new (int Status, Type Error)[]
            {
                (400, typeof(SmriteaBadRequestException)),
                (401, typeof(SmriteaUnauthorizedException)),
                (402, typeof(SmriteaPaymentRequiredException)),
                (403, typeof(SmriteaForbiddenException)),
                (404, typeof(SmriteaNotFoundException)),
                (409, typeof(SmriteaConflictException)),
                (422, typeof(SmriteaUnprocessableException)),
                (500, typeof(SmriteaException)),
            };
            var data = new TheoryData<AddKind, int, Type>();
            foreach (var kind in Enum.GetValues<AddKind>())
            {
                foreach (var (status, error) in statuses)
                {
                    data.Add(kind, status, error);
                }
            }

            return data;
        }
    }

    [Theory]
    [MemberData(nameof(AddErrorRows))]
    public async Task Add_ErrorStatus_MapsToTheTypedException(AddKind kind, int status, Type expected)
    {
        _server.Given(Request.Create().WithPath(AddPath(kind)).UsingPost())
            .RespondWith(Response.Create().WithStatusCode(status)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"detail\":\"boom\"}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAnyAsync<SmriteaException>(() => InvokeAdd(client, kind));

        Assert.Equal(expected, ex.GetType());
        Assert.Equal(status, ex.HTTPStatus);
    }

    [Fact]
    public async Task SearchAsync_404_ThrowsSmriteaNotFoundException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(404)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"detail\":\"not found\"}"));

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaNotFoundException>(
            () => client.SearchAsync("x"));
    }

    [Theory]
    [MemberData(nameof(AddKinds))]
    public async Task Add_ErrorResponse_MapsCodeAndRetryableFields(AddKind kind)
    {
        _server.Given(Request.Create().WithPath(AddPath(kind)).UsingPost())
            .RespondWith(Response.Create().WithStatusCode(400)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"code\":\"MEMORY_VALIDATION_FAILED\",\"message\":\"content required\",\"retryable\":true}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaBadRequestException>(() => InvokeAdd(client, kind));

        Assert.Equal("MEMORY_VALIDATION_FAILED", ex.Code);
        Assert.Equal("content required", ex.Message);
        Assert.Equal(400, ex.HTTPStatus);
        Assert.True(ex.Retryable);
        Assert.NotNull(ex.Body);
    }

    // Each row is (add method, server code, the retryable flag the server marked). Row C5: the 409 conflicts of a
    // duplicate document and of an active revision come back as the conflict exception with the server's flag.
    public static TheoryData<AddKind, string, bool> ConflictRows => new()
    {
        { AddKind.Document, "DUPLICATE_DOCUMENT", false },
        { AddKind.Document, "DOCUMENT_REVISION_ACTIVE", true },
        { AddKind.Conversation, "DUPLICATE_DOCUMENT", false },
        { AddKind.Conversation, "DOCUMENT_REVISION_ACTIVE", true },
    };

    [Theory]
    [MemberData(nameof(ConflictRows))]
    public async Task Add_409Conflict_KeepsTheCodeAndTheServerRetryableFlag(AddKind kind, string code, bool retryable)
    {
        _server.Given(Request.Create().WithPath(AddPath(kind)).UsingPost())
            .RespondWith(Response.Create().WithStatusCode(409)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"code\":\"" + code + "\",\"message\":\"conflict\",\"retryable\":" + (retryable ? "true" : "false") + "}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaConflictException>(() => InvokeAdd(client, kind));

        Assert.True(ex.Code == code, $"{kind} {code}: code is {ex.Code}");
        Assert.True(ex.Retryable == retryable, $"{kind} {code}: retryable is {ex.Retryable}");
        Assert.True(ex.HTTPStatus == 409, $"{kind} {code}: status is {ex.HTTPStatus}");
        Assert.True(ex.Message == "conflict", $"{kind} {code}: message is {ex.Message}");
        Assert.True(_server.LogEntries.Count() == 1, $"{kind} {code}: a conflict is not retried");
    }

    // Each row is (HTTP status, server code, the exception type it must map to, the retryable flag the server marked).
    // Row C5: a search keeps the existing error mapping.
    public static TheoryData<int, string, Type, bool> SearchErrorRows => new()
    {
        { 400, "INVALID_INSTANT", typeof(SmriteaBadRequestException), false },
        { 401, "UNAUTHORIZED", typeof(SmriteaUnauthorizedException), false },
        { 403, "FORBIDDEN", typeof(SmriteaForbiddenException), false },
        { 404, "APP_NOT_FOUND", typeof(SmriteaNotFoundException), false },
        { 409, "DOCUMENT_REVISION_ACTIVE", typeof(SmriteaConflictException), true },
        { 422, "UNPROCESSABLE", typeof(SmriteaUnprocessableException), false },
        { 500, "INTERNAL_ERROR", typeof(SmriteaException), true },
    };

    [Theory]
    [MemberData(nameof(SearchErrorRows))]
    public async Task SearchAsync_ErrorStatus_MapsToTheTypedExceptionWithCodeAndRetryable(int status, string code, Type expected, bool retryable)
    {
        StubOk(SearchPath, "{\"code\":\"" + code + "\",\"message\":\"boom\",\"retryable\":" + (retryable ? "true" : "false") + "}", status);

        using var client = CreateClient();
        var ex = await Assert.ThrowsAnyAsync<SmriteaException>(() => client.SearchAsync("find stuff"));

        Assert.True(ex.GetType() == expected, $"{status}: type is {ex.GetType()}");
        Assert.True(ex.HTTPStatus == status, $"{status}: status is {ex.HTTPStatus}");
        Assert.True(ex.Code == code, $"{status}: code is {ex.Code}");
        Assert.True(ex.Retryable == retryable, $"{status}: retryable is {ex.Retryable}");
    }

    // -----------------------------------------------------------------------
    // Ingestion job shapes -- row C6: the create handle and the get-job view
    // -----------------------------------------------------------------------

    // Each row is (add method, the status of the handle). A duplicate create returns the handle of the latest job of
    // that document with the status of that job, so every status can come back.
    public static TheoryData<AddKind, IngestionJobStatus> HandleStatusRows
    {
        get
        {
            var data = new TheoryData<AddKind, IngestionJobStatus>();
            foreach (var kind in Enum.GetValues<AddKind>())
            {
                foreach (var status in Enum.GetValues<IngestionJobStatus>())
                {
                    data.Add(kind, status);
                }
            }

            return data;
        }
    }

    [Theory]
    [MemberData(nameof(HandleStatusRows))]
    public async Task Add_Accepted_ReturnsTheHandleWithTheStatusOfTheJob(AddKind kind, IngestionJobStatus status)
    {
        StubOk(AddPath(kind), new IngestionJobHandle(jobId: "job_0123456789abcdef", status: status).ToJson(), 202);

        using var client = CreateClient();
        var handle = await InvokeAddHandle(client, kind);

        Assert.True(handle.JobId == "job_0123456789abcdef", $"{kind} {status}: job id is {handle.JobId}");
        Assert.True(handle.Status == status, $"{kind} {status}: status is {handle.Status}");
    }

    // Each row is (name, the 200 body of the job read, the checks the returned view must pass).
    public static TheoryData<string, string, Action<PublicIngestionJobView>> JobViewRows => new()
    {
        {
            "completed: document and result",
            "{\"job_id\":\"job_0123456789abcdef\",\"document_id\":\"doc_abc123\",\"status\":\"completed\","
            + "\"result\":{\"explicit_skip\":false,\"facts_extracted\":1,\"skipped_count\":0,\"updated_count\":0,"
            + "\"memories\":[{\"id\":\"mem_1\",\"content\":\"Alice moved to Berlin\",\"app_id\":\"app-test\","
            + "\"scope\":{\"document_id\":\"doc_abc123\",\"chunk_id\":\"chk_1\",\"source_type\":\"document\"}}]},"
            + "\"document\":{\"document_id\":\"doc_abc123\",\"document_identifier\":\"handbook-2026\",\"kind\":\"document\",\"state\":\"completed\"}}",
            view =>
            {
                Assert.True(view.Status == IngestionJobStatus.IngestionJobStatusCompleted, "completed: status");
                Assert.True(view.Error is null && !view.Retryable, "completed: no error, not retryable");
                Assert.True(view.Document!.DocumentIdentifier == "handbook-2026", "completed: document identifier");
                Assert.True(view.Document.State == "completed", "completed: document state");
                var memory = Assert.Single(view.Result!.Memories);
                Assert.True(memory.Id == "mem_1" && memory.Scope.ChunkId == "chk_1", "completed: memory id and chunk id");
                Assert.True(view.Result.FactsExtracted == 1, "completed: facts extracted");
            }
        },
        {
            "failed and retryable: error text and flag, no result",
            "{\"job_id\":\"job_0123456789abcdef\",\"document_id\":\"doc_abc123\",\"status\":\"failed\","
            + "\"error\":\"extraction failed, try again\",\"retryable\":true}",
            view =>
            {
                Assert.True(view.Status == IngestionJobStatus.IngestionJobStatusFailed, "failed: status");
                Assert.True(view.Error == "extraction failed, try again", "failed: error text");
                Assert.True(view.Retryable, "failed: the server marked it retryable");
                Assert.True(view.Result is null && view.Document is null, "failed: no result and no document");
            }
        },
    };

    [Theory]
    [MemberData(nameof(JobViewRows))]
    public async Task GetIngestionJobAsync_ReturnsTheDocumentResultErrorAndRetryable(
        string name,
        string body,
        Action<PublicIngestionJobView> check)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/ingestion-jobs/job_0123456789abcdef").UsingGet())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(body));

        using var client = CreateClient();
        var view = await client.GetIngestionJobAsync("job_0123456789abcdef");

        Assert.NotNull(view);
        check(view);
        Assert.True(_server.LogEntries.Count() == 1, $"{name}: one request");
    }

    // -----------------------------------------------------------------------
    // Retry behaviour
    // -----------------------------------------------------------------------

    [Theory]
    [MemberData(nameof(AddKinds))]
    public async Task Add_429_RetryThenSuccess(AddKind kind)
    {
        // First stub has no WhenStateIs() — it matches in ANY state (including whatever
        // the initial scenario state is in this WireMock.Net version).  WillSetStateTo
        // transitions the scenario to "retried" so that subsequent requests hit stub 2.
        _server.Given(Request.Create().WithPath(AddPath(kind)).UsingPost())
            .InScenario("retry")
            .WillSetStateTo("retried")
            .RespondWith(Response.Create().WithStatusCode(429)
                .WithHeader("Retry-After", "1")
                .WithBody("{\"detail\":\"rate limited\"}"));
        _server.Given(Request.Create().WithPath(AddPath(kind)).UsingPost())
            .InScenario("retry")
            .WhenStateIs("retried")
            .RespondWith(Response.Create().WithStatusCode(202)
                .WithHeader("Content-Type", "application/json")
                .WithBody(AddSuccessBody(kind)));

        using var client = CreateClient();
        await InvokeAdd(client, kind);

        Assert.Equal(2, _server.LogEntries.Count());
    }

    [Theory]
    [MemberData(nameof(AddKinds))]
    public async Task Add_429_Exhausted_ThrowsSmriteaTooManyRequestsException(AddKind kind)
    {
        // maxRetries=2 means 3 total attempts; all return 429 -> SmriteaTooManyRequestsException
        _server.Given(Request.Create().WithPath(AddPath(kind)).UsingPost())
            .RespondWith(Response.Create().WithStatusCode(429)
                .WithHeader("Retry-After", "1")
                .WithBody("{\"detail\":\"rate limited\"}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaTooManyRequestsException>(() => InvokeAdd(client, kind));

        Assert.NotNull(ex.RetryAfter);
        Assert.Equal(1, ex.RetryAfter);
        Assert.Equal(3, _server.LogEntries.Count());
    }

    // -----------------------------------------------------------------------
    // Deserialization error
    // -----------------------------------------------------------------------

    [Theory]
    [MemberData(nameof(AddKinds))]
    public async Task Add_NullBody_ThrowsSmriteaDeserializationException(AddKind kind)
    {
        StubOk(AddPath(kind), "null");

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaDeserializationException>(() => InvokeAdd(client, kind));
    }

    [Fact]
    public async Task GetAsync_NullBody_ThrowsSmriteaDeserializationException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/mem-null").UsingGet())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("null"));

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaDeserializationException>(
            () => client.GetAsync("mem-null"));
    }

    // -----------------------------------------------------------------------
    // GetAll -- not yet implemented
    // -----------------------------------------------------------------------

    [Fact]
    public async Task GetAllAsync_ThrowsNotImplementedException()
    {
        using var client = CreateClient();
        await Assert.ThrowsAsync<NotImplementedException>(
            () => client.GetAllAsync());
    }

    // -----------------------------------------------------------------------
    // Search method and reranker -- wire values and member names both parse
    // -----------------------------------------------------------------------

    // Each row is (value passed to the option, wire value expected in the request body).
    public static TheoryData<string, string> MethodRows => new()
    {
        { "quick_search", "quick_search" },
        { "deep_search", "deep_search" },
        { "context_aware_search", "context_aware_search" },
        { "QUICK_SEARCH", "quick_search" },
        { "SearchMethodQuickSearch", "quick_search" },
        { "searchmethoddeepsearch", "deep_search" },
    };

    public static TheoryData<string, string> RerankerRows => new()
    {
        { "rrf", "rrf" },
        { "mmr", "mmr" },
        { "temporal", "temporal" },
        { "cross_encoder", "cross_encoder" },
        { "node_distance", "node_distance" },
        { "rrf_temporal", "rrf_temporal" },
        { "RRF_TEMPORAL", "rrf_temporal" },
        { "RerankerRRF", "rrf" },
        { "rerankercrossencoder", "cross_encoder" },
    };

    [Theory]
    [MemberData(nameof(MethodRows))]
    public async Task SearchAsync_Method_SentAsWireValue(string method, string wireValue)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost()
                .WithBody(b => b != null && b.Contains($"\"method\":\"{wireValue}\"")))
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[]}"));

        using var client = CreateClient();
        var results = await client.SearchAsync("find stuff", new SearchOptions().WithMethod(method));

        Assert.Empty(results);
    }

    [Theory]
    [MemberData(nameof(RerankerRows))]
    public async Task SearchAsync_RerankerType_SentAsWireValue(string rerankerType, string wireValue)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost()
                .WithBody(b => b != null && b.Contains($"\"reranker_type\":\"{wireValue}\"")))
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[]}"));

        using var client = CreateClient();
        var results = await client.SearchAsync("find stuff", new SearchOptions().WithRerankerType(rerankerType));

        Assert.Empty(results);
    }

    [Theory]
    [InlineData("method", "not_a_method")]
    [InlineData("reranker", "not_a_reranker")]
    public async Task SearchAsync_UnknownMethodOrReranker_ThrowsBeforeAnyRequest(string option, string value)
    {
        using var client = CreateClient();
        var opts = option == "method"
            ? new SearchOptions().WithMethod(value)
            : new SearchOptions().WithRerankerType(value);

        await Assert.ThrowsAsync<ArgumentException>(() => client.SearchAsync("find stuff", opts));

        Assert.Empty(_server.LogEntries);
    }

    // -----------------------------------------------------------------------
    // Relative standing -- an explicit 0 must reach the server, an unset field must be omitted
    // -----------------------------------------------------------------------

    // Each row is (importance, decay function, rate per day, zero after days, scale days,
    // expected relative_standing fields). A null decay function sends no decay object.
    // The generated model drops a plain 0 importance, and the server then applies its default (1.0).
    // The decay parameters are always greater than 0, so the generated model never drops one.
    public static TheoryData<float?, string?, float?, float?, float?, string> RelativeStandingRows => new()
    {
        { 0f, null, null, null, null, "importance=0" },
        { 0.5f, null, null, null, null, "importance=0.5" },
        { null, "none", null, null, null, "decay.function=none" },
        { 1f, "none", null, null, null, "decay.function=none|importance=1" },
        { null, "exponential", 0.05f, null, null, "decay.function=exponential|decay.rate_per_day=0.05" },
        { 0.5f, "linear", null, 90f, null, "decay.function=linear|decay.zero_after_days=90|importance=0.5" },
        { 0f, "gaussian", null, null, 30f, "decay.function=gaussian|decay.scale_days=30|importance=0" },
    };

    public static TheoryData<AddKind, float?, string?, float?, float?, float?, string> RelativeStandingByKindRows
    {
        get
        {
            var data = new TheoryData<AddKind, float?, string?, float?, float?, float?, string>();
            foreach (var kind in Enum.GetValues<AddKind>())
            {
                foreach (var row in RelativeStandingRows)
                {
                    data.Add(kind, (float?)row[0], (string?)row[1], (float?)row[2], (float?)row[3], (float?)row[4], (string)row[5]!);
                }
            }

            return data;
        }
    }

    [Theory]
    [MemberData(nameof(RelativeStandingByKindRows))]
    public async Task Add_RelativeStanding_SendsExplicitValuesAndOmitsUnset(
        AddKind kind, float? importance, string? decayFunction, float? ratePerDay, float? zeroAfterDays, float? scaleDays, string expected)
    {
        StubOk(AddPath(kind), AddSuccessBody(kind), 202);
        var standing = BuildStanding(importance, decayFunction, ratePerDay, zeroAfterDays, scaleDays);

        using var client = CreateClient();
        await InvokeAdd(client, kind, new AddOptions().WithRelativeStanding(standing));

        using var document = SentBody();
        Assert.Equal(expected, FlattenObject(document.RootElement.GetProperty("relative_standing")));
        var body = document.RootElement.GetRawText();
        Assert.DoesNotContain("decay_factor", body);
        Assert.DoesNotContain("decay_function", body);
    }

    // Each row is (decay function, rate per day, zero after days, scale days, the parameter name the
    // ArgumentException names). Every row is a missing, foreign or out-of-range parameter, or an unusable function.
    public static TheoryData<string?, float?, float?, float?, string> InvalidDecayRows => new()
    {
        { null, 0.1f, null, null, "Function" },
        { "bogus", null, null, null, "Function" },
        { "sine", null, null, null, "Function" },
        { "Exponential", 0.1f, null, null, "Function" },
        { "exponential", null, null, null, "rate_per_day" },
        { "exponential", null, 30f, null, "zero_after_days" },
        { "exponential", 0.1f, null, 30f, "scale_days" },
        { "exponential", 0f, null, null, "rate_per_day" },
        { "exponential", -0.1f, null, null, "rate_per_day" },
        { "exponential", float.NaN, null, null, "rate_per_day" },
        { "exponential", float.PositiveInfinity, null, null, "rate_per_day" },
        { "linear", null, null, null, "zero_after_days" },
        { "linear", 0.1f, 90f, null, "rate_per_day" },
        { "linear", null, 0f, null, "zero_after_days" },
        { "gaussian", null, null, null, "scale_days" },
        { "gaussian", null, 90f, 30f, "zero_after_days" },
        { "gaussian", null, null, -30f, "scale_days" },
        { "none", 0.1f, null, null, "rate_per_day" },
        { "none", null, 90f, null, "zero_after_days" },
        { "none", null, null, 30f, "scale_days" },
    };

    public static TheoryData<AddKind, string?, float?, float?, float?, string> InvalidDecayByKindRows
    {
        get
        {
            var data = new TheoryData<AddKind, string?, float?, float?, float?, string>();
            foreach (var kind in Enum.GetValues<AddKind>())
            {
                foreach (var row in InvalidDecayRows)
                {
                    data.Add(kind, (string?)row[0], (float?)row[1], (float?)row[2], (float?)row[3], (string)row[4]!);
                }
            }

            return data;
        }
    }

    [Theory]
    [MemberData(nameof(InvalidDecayByKindRows))]
    public async Task Add_InvalidDecay_ThrowsBeforeAnyRequest(
        AddKind kind, string? decayFunction, float? ratePerDay, float? zeroAfterDays, float? scaleDays, string expectedParameter)
    {
        var standing = BuildStanding(null, decayFunction, ratePerDay, zeroAfterDays, scaleDays);

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<ArgumentException>(
            () => InvokeAdd(client, kind, new AddOptions().WithRelativeStanding(standing)));

        Assert.Equal(expectedParameter, ex.ParamName);
        Assert.Empty(_server.LogEntries);
    }

    // Each row is (a relative_standing JSON as the server sends it, the fields the converter writes back).
    // The converter writes only; reading uses the generated deserialization, so the pair is a round trip.
    // An importance of 0 is not written back after a read, because only a caller's explicit 0 sets the flag.
    public static TheoryData<string, string> RelativeStandingWireRows => new()
    {
        { "{\"importance\":0.5}", "importance=0.5" },
        { "{\"importance\":0.5,\"decay\":{\"function\":\"none\"}}", "decay.function=none|importance=0.5" },
        {
            "{\"decay\":{\"function\":\"exponential\",\"rate_per_day\":0.05}}",
            "decay.function=exponential|decay.rate_per_day=0.05"
        },
        {
            "{\"importance\":1,\"decay\":{\"function\":\"linear\",\"zero_after_days\":90}}",
            "decay.function=linear|decay.zero_after_days=90|importance=1"
        },
        {
            "{\"importance\":0.8,\"decay\":{\"function\":\"gaussian\",\"scale_days\":30}}",
            "decay.function=gaussian|decay.scale_days=30|importance=0.8"
        },
    };

    [Theory]
    [MemberData(nameof(RelativeStandingWireRows))]
    public void RelativeStandingConfigConverter_ReadThenWrite_RoundTripsTheDecayObject(string wire, string expected)
    {
        var config = JsonConvert.DeserializeObject<RelativeStandingConfig>(wire);

        Assert.NotNull(config);
        var written = JsonConvert.SerializeObject(config);
        using var document = JsonDocument.Parse(written);
        Assert.Equal(expected, FlattenObject(document.RootElement));
        Assert.DoesNotContain("decay_factor", written);
        Assert.DoesNotContain("decay_function", written);
    }

    // -----------------------------------------------------------------------
    // Instant text -- every time field is a string that is sent and returned as given
    // -----------------------------------------------------------------------

    // Each row is the canonical Instant text and the same Instant with a fraction. The wrapper never
    // converts, trims or validates it, so the server decides: it truncates the fraction, and it rejects
    // text that is not an Instant with INVALID_INSTANT.
    public static TheoryData<string> InstantTextRows => new()
    {
        "2026-06-01T00:00:00Z",
        "2026-12-31T23:59:59Z",
        "2026-06-01T00:00:00.123456Z",
        "not-an-instant",
    };

    [Theory]
    [MemberData(nameof(InstantTextRows))]
    public async Task AddConversationAsync_MessageEventOccurredAt_SentAsGivenText(string instant)
    {
        StubOk(MemoriesPath, MemCreateJson("job_fedcba9876543210"), 202);

        using var client = CreateClient();
        await client.AddConversationAsync(new[] { new Message("alice", "user", "content").WithEventOccurredAt(instant) });

        using var document = SentBody();
        var message = document.RootElement.GetProperty("messages")[0];
        Assert.Equal(instant, message.GetProperty("event_occurred_at").GetString());
    }

    [Theory]
    [MemberData(nameof(InstantTextRows))]
    public async Task SearchAsync_TimeFilter_SentAsGivenText(string instant)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[]}"));

        using var client = CreateClient();
        var opts = new SearchOptions().WithFromTime(instant).WithToTime(instant).WithValidAt(instant);
        await client.SearchAsync("temporal", opts);

        var body = Assert.Single(_server.LogEntries).RequestMessage?.Body;
        Assert.NotNull(body);
        using var document = JsonDocument.Parse(body);
        foreach (var field in new[] { "from_time", "to_time", "valid_at" })
        {
            Assert.Equal(instant, document.RootElement.GetProperty(field).GetString());
        }
    }

    // Each row is (active_from, active_to) as the server returns them; a null is an open end.
    public static TheoryData<string, string?> ValidityWindowRows => new()
    {
        { "2026-06-01T00:00:00Z", "2026-12-31T23:59:59Z" },
        { "2026-06-01T00:00:00Z", null },
        { "1999-12-31T23:59:59Z", "2000-01-01T00:00:00Z" },
    };

    [Theory]
    [MemberData(nameof(ValidityWindowRows))]
    public async Task GetAsync_ValidityWindow_ReturnedAsGivenText(string activeFrom, string? activeTo)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/mem-win").UsingGet())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(WindowJson("{\"id\":\"mem-win\",\"content\":\"c\"", activeFrom, activeTo)));

        using var client = CreateClient();
        var mem = await client.GetAsync("mem-win");

        Assert.Equal(activeFrom, mem.ActiveFrom);
        Assert.Equal(activeTo, mem.ActiveTo);
    }

    [Theory]
    [MemberData(nameof(ValidityWindowRows))]
    public async Task SearchAsync_ValidityWindow_ReturnedAsGivenText(string activeFrom, string? activeTo)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[{\"memory\":" + WindowJson("{\"id\":\"mem-win\",\"content\":\"c\"", activeFrom, activeTo) + ",\"score\":0.5}]}"));

        using var client = CreateClient();
        var results = await client.SearchAsync("window");

        var result = Assert.Single(results);
        Assert.Equal(activeFrom, result.Memory.ActiveFrom);
        Assert.Equal(activeTo, result.Memory.ActiveTo);
    }

    // The server answers malformed Instant text with HTTP 400 and the code INVALID_INSTANT.
    [Theory]
    [InlineData("conversation")]
    [InlineData("search")]
    public async Task InvalidInstant_400_ThrowsBadRequestWithCode(string operation)
    {
        var path = operation == "conversation" ? MemoriesPath : SearchPath;
        _server.Given(Request.Create().WithPath(path).UsingPost())
            .RespondWith(Response.Create().WithStatusCode(400)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"code\":\"INVALID_INSTANT\",\"message\":\"valid_at is not an Instant\",\"retryable\":false}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaBadRequestException>(
            () => operation == "conversation"
                ? client.AddConversationAsync(new[] { new Message("alice", "user", "content").WithEventOccurredAt("not-an-instant") })
                : client.SearchAsync("q", new SearchOptions().WithValidAt("not-an-instant")));

        Assert.Equal("INVALID_INSTANT", ex.Code);
        Assert.Equal(400, ex.HTTPStatus);
        Assert.False(ex.Retryable);
        Assert.Equal("valid_at is not an Instant", ex.Message);
    }

    private static RelativeStanding BuildStanding(
        float? importance, string? decayFunction, float? ratePerDay, float? zeroAfterDays, float? scaleDays)
    {
        var standing = new RelativeStanding();
        if (importance is not null)
        {
            standing.WithImportance(importance.Value);
        }

        if (decayFunction is not null || ratePerDay is not null || zeroAfterDays is not null || scaleDays is not null)
        {
            var decay = new Decay();
            if (decayFunction is not null)
            {
                decay.WithFunction(decayFunction);
            }

            if (ratePerDay is not null)
            {
                decay.WithRatePerDay(ratePerDay.Value);
            }

            if (zeroAfterDays is not null)
            {
                decay.WithZeroAfterDays(zeroAfterDays.Value);
            }

            if (scaleDays is not null)
            {
                decay.WithScaleDays(scaleDays.Value);
            }

            standing.WithDecay(decay);
        }

        return standing;
    }

    // Builds a JSON object from an opening fragment that has no closing brace, plus the validity window.
    private static string WindowJson(string openObject, string activeFrom, string? activeTo) =>
        openObject
        + ",\"active_from\":\"" + activeFrom + "\""
        + (activeTo is null ? string.Empty : ",\"active_to\":\"" + activeTo + "\"")
        + "}";

    // Flattens a JSON object to sorted "name=value" pairs joined by "|"; a nested object gets a "parent." prefix.
    private static string FlattenObject(JsonElement element)
    {
        var pairs = new List<string>();
        foreach (var property in element.EnumerateObject())
        {
            if (property.Value.ValueKind == JsonValueKind.Object)
            {
                pairs.AddRange(property.Value.EnumerateObject()
                    .Select(inner => $"{property.Name}.{inner.Name}={FormatJsonValue(inner.Value)}"));
            }
            else
            {
                pairs.Add($"{property.Name}={FormatJsonValue(property.Value)}");
            }
        }

        return string.Join("|", pairs.OrderBy(s => s, StringComparer.Ordinal));
    }

    private static string FormatJsonValue(JsonElement value) =>
        value.ValueKind == JsonValueKind.Number
            ? value.GetDouble().ToString(CultureInfo.InvariantCulture)
            : value.GetString()!;

    // Compact JSON with the object keys sorted, so a comparison does not depend on the order the SDK wrote them in.
    private static string CanonicalJson(JsonElement value) =>
        value.ValueKind switch
        {
            JsonValueKind.Object => "{" + string.Join(
                ",",
                value.EnumerateObject()
                    .OrderBy(p => p.Name, StringComparer.Ordinal)
                    .Select(p => $"\"{p.Name}\":{CanonicalJson(p.Value)}")) + "}",
            JsonValueKind.Array => "[" + string.Join(",", value.EnumerateArray().Select(CanonicalJson)) + "]",
            JsonValueKind.Number => value.GetDouble().ToString(CultureInfo.InvariantCulture),
            _ => value.GetRawText(),
        };
}
