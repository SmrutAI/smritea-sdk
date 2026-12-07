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
    private readonly WireMockServer _server;

    public SmriteaClientTests()
    {
        _server = WireMockServer.Start();
    }

    public void Dispose()
    {
        _server.Stop();
        _server.Dispose();
    }

    // -----------------------------------------------------------------------
    // Test response helpers — build from autogen types so field names stay in sync
    // -----------------------------------------------------------------------

    private static string MemCreateJson(string id, string content) =>
        new CreateMemoryResponse(
            memories: new List<MemoryResponse>
            {
                new MemoryResponse(id: id, content: content, appId: "app-test"),
            }).ToJson();

    private SmriteaClient CreateClient(int maxRetries = 2)
    {
        var config = new Configuration
        {
            // Use the WireMock server root only — the autogen paths include /api/v1/... already.
            BasePath = _server.Url,
        };
        config.ApiKey["X-API-Key"] = "test-key";
        var api = new SDKMemoryApi(config);
        return new SmriteaClient("app-test", maxRetries, api);
    }

    // -----------------------------------------------------------------------
    // Add
    // -----------------------------------------------------------------------

    [Fact]
    public async Task AddAsync_Success_ReturnsMemory()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(MemCreateJson("mem-1", "hello world")));

        using var client = CreateClient();
        var mem = await client.AddAsync("hello world");

        Assert.NotNull(mem);
        Assert.NotNull(mem.Memories);
        Assert.Single(mem.Memories);
        Assert.Equal("mem-1", mem.Memories[0].Id);
        Assert.Equal("hello world", mem.Memories[0].Content);
        Assert.Equal("app-test", mem.Memories[0].AppId);
    }

    [Fact]
    public async Task AddAsync_ActorIdWithUserType_SetsActorFields()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost()
                .WithBody(b => b != null && b.Contains("\"scope\"") && b.Contains("\"actor_id\":\"user-42\"") && b.Contains("\"actor_type\":\"user\"")))
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(MemCreateJson("mem-2", "content")));

        using var client = CreateClient();
        var mem = await client.AddAsync("content", new AddOptions().WithScope(new MemoryScope().WithActorId("user-42").WithActorType("user")));

        Assert.NotNull(mem);
        Assert.Equal("mem-2", mem.Memories![0].Id);
    }

    [Fact]
    public async Task AddAsync_ExplicitActorIdAndType()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost()
                .WithBody(b => b != null && b.Contains("\"scope\"") && b.Contains("\"actor_id\":\"agent-7\"") && b.Contains("\"actor_type\":\"agent\"")))
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(MemCreateJson("mem-3", "content")));

        using var client = CreateClient();
        var mem = await client.AddAsync("content",
            new AddOptions().WithScope(new MemoryScope().WithActorId("agent-7").WithActorType("agent")));

        Assert.NotNull(mem);
        Assert.Equal("mem-3", mem.Memories![0].Id);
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

    // Each row is (name, actor ID, actor type, actor name, conversation ID, source type,
    // comma-separated participant IDs, the whole scope the request must carry).
    // The expected scope lists every sent field, so an omitted source type must be absent.
    public static TheoryData<string, string?, string?, string?, string?, string?, string?, string> SearchScopeRows => new()
    {
        { "source_type only", null, null, null, null, "conversation", null, "source_type=conversation" },
        {
            "source_type with actor", "alice", "user", null, null, "document", null,
            "actor_id=alice|actor_type=user|source_type=document"
        },
        {
            "source_type with conversation", null, null, null, "conv-123", "api", null,
            "conversation_id=conv-123|source_type=api"
        },
        {
            "source_type with participants", null, null, null, null, "conversation", "a-1,b-2",
            "participant_ids=a-1,b-2|source_type=conversation"
        },
        {
            "source_type with actor_name (not a search filter, so not sent)", "alice", "user", "Alice Smith", null, "document", null,
            "actor_id=alice|actor_type=user|source_type=document"
        },
        { "source_type omitted is not sent", "alice", "user", null, null, null, null, "actor_id=alice|actor_type=user" },
    };

    [Theory]
    [MemberData(nameof(SearchScopeRows))]
    public async Task SearchAsync_ScopeSourceType_SentInRequest(
        string name,
        string? actorId,
        string? actorType,
        string? actorName,
        string? conversationId,
        string? sourceType,
        string? participantIds,
        string expectedScope)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories/search").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"memories\":[]}"));
        var scope = new MemoryScope();
        if (actorId is not null)
        {
            scope.WithActorId(actorId);
        }

        if (actorType is not null)
        {
            scope.WithActorType(actorType);
        }

        if (actorName is not null)
        {
            scope.WithActorName(actorName);
        }

        if (conversationId is not null)
        {
            scope.WithConversationId(conversationId);
        }

        if (sourceType is not null)
        {
            scope.WithSourceType(sourceType);
        }

        if (participantIds is not null)
        {
            scope.WithParticipantIds(participantIds.Split(','));
        }

        using var client = CreateClient();
        var results = await client.SearchAsync("find docs", new SearchOptions().WithScope(scope));

        Assert.Empty(results);
        var body = Assert.Single(_server.LogEntries).RequestMessage?.Body;
        Assert.NotNull(body);
        using var document = JsonDocument.Parse(body);
        var sent = document.RootElement.GetProperty("scope").EnumerateObject()
            .Select(p => $"{p.Name}={FormatScopeValue(p.Value)}")
            .OrderBy(s => s, StringComparer.Ordinal);
        var sentScope = string.Join("|", sent);
        Assert.True(expectedScope == sentScope, $"{name}: want '{expectedScope}', got '{sentScope}'");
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

    [Fact]
    public async Task AddAsync_401_ThrowsSmriteaUnauthorizedException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(401)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"detail\":\"invalid api key\"}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaUnauthorizedException>(
            () => client.AddAsync("x"));

        Assert.Equal(401, ex.HTTPStatus);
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

    [Fact]
    public async Task AddAsync_400_ThrowsSmriteaBadRequestException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(400)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"detail\":\"content required\"}"));

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaBadRequestException>(
            () => client.AddAsync(""));
    }

    [Fact]
    public async Task AddAsync_402_ThrowsSmriteaPaymentRequiredException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(402)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"detail\":\"quota exceeded\"}"));

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaPaymentRequiredException>(
            () => client.AddAsync("x"));
    }

    [Fact]
    public async Task AddAsync_403_ThrowsSmriteaForbiddenException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(403)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"detail\":\"forbidden\"}"));

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaForbiddenException>(
            () => client.AddAsync("x"));
    }

    [Fact]
    public async Task AddAsync_409_ThrowsSmriteaConflictException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(409)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"detail\":\"conflict\"}"));

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaConflictException>(
            () => client.AddAsync("x"));
    }

    [Fact]
    public async Task AddAsync_422_ThrowsSmriteaUnprocessableException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(422)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"detail\":\"unprocessable\"}"));

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaUnprocessableException>(
            () => client.AddAsync("x"));
    }

    [Fact]
    public async Task AddAsync_ErrorResponse_MapsCodeAndRetryableFields()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(400)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"code\":\"MEMORY_VALIDATION_FAILED\",\"message\":\"content required\",\"retryable\":true}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaBadRequestException>(
            () => client.AddAsync(""));

        Assert.Equal("MEMORY_VALIDATION_FAILED", ex.Code);
        Assert.Equal("content required", ex.Message);
        Assert.Equal(400, ex.HTTPStatus);
        Assert.True(ex.Retryable);
        Assert.NotNull(ex.Body);
    }

    // -----------------------------------------------------------------------
    // Retry behaviour
    // -----------------------------------------------------------------------

    [Fact]
    public async Task AddAsync_429_RetryThenSuccess()
    {
        // First stub has no WhenStateIs() — it matches in ANY state (including whatever
        // the initial scenario state is in this WireMock.Net version).  WillSetStateTo
        // transitions the scenario to "retried" so that subsequent requests hit stub 2.
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .InScenario("retry")
            .WillSetStateTo("retried")
            .RespondWith(Response.Create().WithStatusCode(429)
                .WithHeader("Retry-After", "1")
                .WithBody("{\"detail\":\"rate limited\"}"));
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .InScenario("retry")
            .WhenStateIs("retried")
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(MemCreateJson("mem-ok", "ok")));

        using var client = CreateClient();
        var mem = await client.AddAsync("x");

        Assert.Equal("mem-ok", mem.Memories![0].Id);
    }

    [Fact]
    public async Task AddAsync_429_Exhausted_ThrowsSmriteaTooManyRequestsException()
    {
        // maxRetries=2 means 3 total attempts; all return 429 -> SmriteaTooManyRequestsException
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(429)
                .WithHeader("Retry-After", "1")
                .WithBody("{\"detail\":\"rate limited\"}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaTooManyRequestsException>(
            () => client.AddAsync("x"));

        Assert.NotNull(ex.RetryAfter);
        Assert.Equal(1, ex.RetryAfter);
    }

    // -----------------------------------------------------------------------
    // Deserialization error
    // -----------------------------------------------------------------------

    [Fact]
    public async Task AddAsync_NullBody_ThrowsSmriteaDeserializationException()
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody("null"));

        using var client = CreateClient();
        await Assert.ThrowsAsync<SmriteaDeserializationException>(
            () => client.AddAsync("x"));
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

    [Theory]
    [MemberData(nameof(RelativeStandingRows))]
    public async Task AddAsync_RelativeStanding_SendsExplicitValuesAndOmitsUnset(
        float? importance, string? decayFunction, float? ratePerDay, float? zeroAfterDays, float? scaleDays, string expected)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(MemCreateJson("mem-rs", "content")));
        var standing = BuildStanding(importance, decayFunction, ratePerDay, zeroAfterDays, scaleDays);

        using var client = CreateClient();
        await client.AddAsync("content", new AddOptions().WithRelativeStanding(standing));

        var body = Assert.Single(_server.LogEntries).RequestMessage?.Body;
        Assert.NotNull(body);
        using var document = JsonDocument.Parse(body);
        Assert.Equal(expected, FlattenObject(document.RootElement.GetProperty("relative_standing")));
        Assert.DoesNotContain("decay_factor", body);
        Assert.DoesNotContain("decay_function", body);
    }

    // Each row is (decay function, rate per day, zero after days, scale days, the parameter name the
    // ArgumentException names). Every row is a missing, foreign or out-of-range parameter, or an unusable function.
    public static TheoryData<string?, float?, float?, float?, string> InvalidDecayRows => new()
    {
        { null, 0.1f, null, null, "Function" },
        { "bogus", null, null, null, "Function" },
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

    [Theory]
    [MemberData(nameof(InvalidDecayRows))]
    public async Task AddAsync_InvalidDecay_ThrowsBeforeAnyRequest(
        string? decayFunction, float? ratePerDay, float? zeroAfterDays, float? scaleDays, string expectedParameter)
    {
        var standing = BuildStanding(null, decayFunction, ratePerDay, zeroAfterDays, scaleDays);

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<ArgumentException>(
            () => client.AddAsync("content", new AddOptions().WithRelativeStanding(standing)));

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
    public async Task AddAsync_EventOccurredAt_SentAsGivenText(string instant)
    {
        _server.Given(Request.Create().WithPath("/api/v1/sdk/memories").UsingPost())
            .RespondWith(Response.Create().WithStatusCode(200)
                .WithHeader("Content-Type", "application/json")
                .WithBody(MemCreateJson("mem-ev", "content")));

        using var client = CreateClient();
        await client.AddAsync("content", new AddOptions().WithEventOccurredAt(instant));

        var body = Assert.Single(_server.LogEntries).RequestMessage?.Body;
        Assert.NotNull(body);
        using var document = JsonDocument.Parse(body);
        Assert.Equal(instant, document.RootElement.GetProperty("event_occurred_at").GetString());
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
    [InlineData("add")]
    [InlineData("search")]
    public async Task InvalidInstant_400_ThrowsBadRequestWithCode(string operation)
    {
        var path = operation == "add" ? "/api/v1/sdk/memories" : "/api/v1/sdk/memories/search";
        _server.Given(Request.Create().WithPath(path).UsingPost())
            .RespondWith(Response.Create().WithStatusCode(400)
                .WithHeader("Content-Type", "application/json")
                .WithBody("{\"code\":\"INVALID_INSTANT\",\"message\":\"valid_at is not an Instant\",\"retryable\":false}"));

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaBadRequestException>(
            () => operation == "add"
                ? client.AddAsync("content", new AddOptions().WithEventOccurredAt("not-an-instant"))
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

    private static string FormatScopeValue(JsonElement value) =>
        value.ValueKind == JsonValueKind.Array
            ? string.Join(",", value.EnumerateArray().Select(item => item.GetString()))
            : FormatJsonValue(value);

    private static string FormatJsonValue(JsonElement value) =>
        value.ValueKind == JsonValueKind.Number
            ? value.GetDouble().ToString(CultureInfo.InvariantCulture)
            : value.GetString()!;
}
