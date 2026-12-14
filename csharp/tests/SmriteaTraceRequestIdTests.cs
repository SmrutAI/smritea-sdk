using WireMock.RequestBuilders;
using WireMock.ResponseBuilders;
using WireMock.Server;
using Xunit;
using AddKind = Smritea.Sdk.Tests.SmriteaClientTests.AddKind;

namespace Smritea.Sdk.Tests;

/// <summary>
/// Covers the X-Trace-ID request header (set through the public constructor) and the
/// RequestId value populated on mapped HTTP errors (body request_id first, then X-Request-ID header).
/// </summary>
public class SmriteaTraceRequestIdTests : IDisposable
{
    private readonly WireMockServer _server;

    public SmriteaTraceRequestIdTests()
    {
        _server = WireMockServer.Start();
    }

    public void Dispose()
    {
        _server.Stop();
        _server.Dispose();
    }

    // -----------------------------------------------------------------------
    // Data sources
    // -----------------------------------------------------------------------

    public static TheoryData<AddKind, string> ValidTraceIds =>
        ForEachKind(new[] { "abcdefgh", new string('a', 100), "a.b_c:d-e" });

    public static TheoryData<string> InvalidTraceIds => new()
    {
        "abcdefg",
        new string('a', 101),
        "abc def ghi",
        string.Empty,
        "abcdefgh\n",
        "abcdefgh\0",
        "abcdefgé",
    };

    public static TheoryData<AddKind, string> RetryAfterHeaderNames =>
        ForEachKind(new[] { "Retry-After", "retry-after", "RETRY-AFTER" });

    public static TheoryData<AddKind, int> ErrorStatuses =>
        ForEachKind(new[] { 400, 401, 402, 403, 404, 409, 422, 429, 500 });

    public static TheoryData<AddKind, int, string> ErrorStatusesWithHeaderName
    {
        get
        {
            var data = new TheoryData<AddKind, int, string>();
            foreach (var kind in Enum.GetValues<AddKind>())
            {
                foreach (var status in new[] { 400, 401, 402, 403, 404, 409, 422, 429, 500 })
                {
                    data.Add(kind, status, "X-Request-ID");
                    data.Add(kind, status, "x-request-id");
                }
            }

            return data;
        }
    }

    // -----------------------------------------------------------------------
    // Helpers
    // -----------------------------------------------------------------------

    // Pairs every value with each add method, so every row runs for AddAsync and AddConversationAsync.
    private static TheoryData<AddKind, T> ForEachKind<T>(IEnumerable<T> values)
    {
        var data = new TheoryData<AddKind, T>();
        foreach (var kind in Enum.GetValues<AddKind>())
        {
            foreach (var value in values)
            {
                data.Add(kind, value);
            }
        }

        return data;
    }

    private SmriteaClient CreateClient(string? traceId = null) =>
        new SmriteaClient("test-key", "app-test", _server.Url, maxRetries: 0, traceId: traceId);

    private void StubAdd(AddKind kind, int status, string body, string? headerName = null, string? headerValue = null)
    {
        var response = Response.Create()
            .WithStatusCode(status)
            .WithHeader("Content-Type", "application/json")
            .WithBody(body);

        if (headerName is not null && headerValue is not null)
        {
            response = response.WithHeader(headerName, headerValue);
        }

        _server.Given(Request.Create().WithPath(SmriteaClientTests.AddPath(kind)).UsingPost())
            .RespondWith(response);
    }

    private List<string> ReceivedRequestHeaderValues(string headerName)
    {
        var values = new List<string>();
        foreach (var entry in _server.LogEntries)
        {
            var headers = entry.RequestMessage?.Headers;
            if (headers is null)
            {
                continue;
            }

            foreach (var header in headers)
            {
                if (string.Equals(header.Key, headerName, StringComparison.OrdinalIgnoreCase))
                {
                    values.AddRange(header.Value);
                }
            }
        }

        return values;
    }

    // -----------------------------------------------------------------------
    // 1. traceId header
    // -----------------------------------------------------------------------

    [Theory]
    [MemberData(nameof(ValidTraceIds))]
    public async Task Constructor_ValidTraceId_SendsXTraceIdHeader(AddKind kind, string traceId)
    {
        StubAdd(kind, 200, SmriteaClientTests.AddSuccessBody(kind));

        using var client = CreateClient(traceId);
        await SmriteaClientTests.InvokeAdd(client, kind);

        Assert.Single(_server.LogEntries);
        Assert.Equal(traceId, Assert.Single(ReceivedRequestHeaderValues("X-Trace-ID")));
    }

    [Theory]
    [MemberData(nameof(SmriteaClientTests.AddKinds), MemberType = typeof(SmriteaClientTests))]
    public async Task Constructor_NullTraceId_SendsNoXTraceIdHeader(AddKind kind)
    {
        StubAdd(kind, 200, SmriteaClientTests.AddSuccessBody(kind));

        using var client = CreateClient(traceId: null);
        await SmriteaClientTests.InvokeAdd(client, kind);

        Assert.Single(_server.LogEntries);
        Assert.Empty(ReceivedRequestHeaderValues("X-Trace-ID"));
    }

    // -----------------------------------------------------------------------
    // 2. invalid traceId
    // -----------------------------------------------------------------------

    [Theory]
    [MemberData(nameof(InvalidTraceIds))]
    public void Constructor_InvalidTraceId_ThrowsArgumentException_AndSendsNoRequests(string traceId)
    {
        Assert.Throws<ArgumentException>(() => CreateClient(traceId));

        Assert.Empty(_server.LogEntries);
    }

    // -----------------------------------------------------------------------
    // 3. Retry-After header name casing
    // -----------------------------------------------------------------------

    [Theory]
    [MemberData(nameof(RetryAfterHeaderNames))]
    public async Task MappedError_429_RetryAfterHeaderNameIsCaseInsensitive(AddKind kind, string headerName)
    {
        StubAdd(kind, 429, "{\"message\":\"slow down\",\"code\":\"RATE_LIMITED\"}", headerName, "7");

        using var client = CreateClient();
        var ex = await Assert.ThrowsAsync<SmriteaTooManyRequestsException>(() => SmriteaClientTests.InvokeAdd(client, kind));

        Assert.Equal(7, ex.RetryAfter);
    }

    // -----------------------------------------------------------------------
    // 4. RequestId on mapped errors
    // -----------------------------------------------------------------------

    [Theory]
    [MemberData(nameof(ErrorStatuses))]
    public async Task MappedError_BodyRequestId_IsUsedAsRequestId(AddKind kind, int status)
    {
        // The X-Request-ID header carries a different value to prove the body value takes precedence.
        var bodyRequestId = $"req-body-{status}";
        var body = $"{{\"detail\":\"boom\",\"request_id\":\"{bodyRequestId}\"}}";
        StubAdd(kind, status, body, "X-Request-ID", $"req-header-{status}");

        using var client = CreateClient();
        var ex = await Assert.ThrowsAnyAsync<SmriteaException>(() => SmriteaClientTests.InvokeAdd(client, kind));

        Assert.Equal(status, ex.HTTPStatus);
        Assert.Equal(bodyRequestId, ex.RequestId);
    }

    [Theory]
    [MemberData(nameof(ErrorStatusesWithHeaderName))]
    public async Task MappedError_NoBodyRequestId_UsesXRequestIdHeader(AddKind kind, int status, string headerName)
    {
        var headerValue = $"req-header-{status}";
        StubAdd(kind, status, "{\"detail\":\"boom\"}", headerName, headerValue);

        using var client = CreateClient();
        var ex = await Assert.ThrowsAnyAsync<SmriteaException>(() => SmriteaClientTests.InvokeAdd(client, kind));

        Assert.Equal(status, ex.HTTPStatus);
        Assert.Equal(headerValue, ex.RequestId);
    }

    [Theory]
    [MemberData(nameof(ErrorStatuses))]
    public async Task MappedError_NoRequestIdAnywhere_RequestIdIsNull(AddKind kind, int status)
    {
        StubAdd(kind, status, "{\"detail\":\"boom\"}");

        using var client = CreateClient();
        var ex = await Assert.ThrowsAnyAsync<SmriteaException>(() => SmriteaClientTests.InvokeAdd(client, kind));

        Assert.Equal(status, ex.HTTPStatus);
        Assert.Null(ex.RequestId);
    }
}
