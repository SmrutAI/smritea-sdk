// <copyright file="SmriteaClient.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Sdk;

using System.Reflection;
using System.Runtime.Serialization;
using Smritea.Internal.Autogen.Api;
using Smritea.Internal.Autogen.Client;
using Smritea.Internal.Autogen.Model;

/// <summary>
/// Entry point for all smritea memory operations.
/// Create one instance per application and reuse it across calls.
/// All methods delegate to the auto-generated <see cref="SDKMemoryApi"/>, <see cref="SDKDocumentApi"/> and
/// <see cref="SDKIngestionJobApi"/> for HTTP handling.
/// Implements <see cref="IDisposable"/> to release the underlying API client resources.
/// </summary>
public class SmriteaClient : IDisposable
{
    /// <summary>
    /// The total time budget of one HTTP exchange when the SDK creates its own HTTP client: from sending the
    /// request until the full response body is read. A server that never answers, or that sends the headers and
    /// then stalls the body, makes the call fail with a <see cref="TaskCanceledException"/> after this time.
    /// A retry after HTTP 429 starts a new exchange with a fresh budget; the retry sleep is not counted.
    /// An <see cref="HttpClient"/> that the caller supplies gets no SDK timeout: only its own
    /// <see cref="HttpClient.Timeout"/> and the caller's <see cref="CancellationToken"/> limit a call.
    /// </summary>
    public static readonly TimeSpan DefaultTimeout = TimeSpan.FromSeconds(10);

    private const string DefaultBaseUrl = "https://api-us.smritea.ai";
    private const int DefaultMaxRetries = 2;
    private const double RetryCap = 30.0;
    private const int TraceIdMinLength = 8;
    private const int TraceIdMaxLength = 100;
    private const int BadRequestStatus = 400;
    private const string InvalidMessagesCode = "INVALID_MESSAGES";
    private const string InvalidMessagesText = "messages must be a non-empty list";

    private readonly string appId;
    private readonly int maxRetries;
    private readonly SDKMemoryApi memoryApi;
    private readonly SDKDocumentApi documentApi;
    private readonly SDKIngestionJobApi ingestionJobApi;

    /// <summary>
    /// Initializes a new instance of the <see cref="SmriteaClient"/> class.
    /// Creates a new <see cref="SmriteaClient"/> with the default base URL and retry count.
    /// </summary>
    /// <param name="apiKey">API key for authentication.</param>
    /// <param name="appId">Application ID injected into every request.</param>
    /// <param name="baseUrl">Base URL of the smritea API. Defaults to <c>https://api-us.smritea.ai</c>.</param>
    /// <param name="maxRetries">Maximum number of retries on HTTP 429. Defaults to 2.</param>
    /// <param name="traceId">Optional Trace ID sent as the <c>X-Trace-ID</c> header on every call. When set, it must be
    /// 8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or hyphen.</param>
    /// <exception cref="ArgumentException">Thrown when <paramref name="traceId"/> is not a valid Trace ID.</exception>
    public SmriteaClient(string apiKey, string appId, string? baseUrl = null, int maxRetries = DefaultMaxRetries, string? traceId = null)
        : this(apiKey, appId, baseUrl, maxRetries, traceId, null)
    {
    }

    /// <summary>
    /// Initializes a new instance of the <see cref="SmriteaClient"/> class.
    /// Creates a new <see cref="SmriteaClient"/> with the default base URL and retry count.
    /// Sends every request through <paramref name="httpClient"/> when it is set.
    /// </summary>
    /// <param name="apiKey">API key for authentication.</param>
    /// <param name="appId">Application ID injected into every request.</param>
    /// <param name="baseUrl">Base URL of the smritea API. Defaults to <c>https://api-us.smritea.ai</c>.</param>
    /// <param name="maxRetries">Maximum number of retries on HTTP 429. Defaults to 2.</param>
    /// <param name="traceId">Optional Trace ID sent as the <c>X-Trace-ID</c> header on every call. When set, it must be
    /// 8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or hyphen.</param>
    /// <param name="httpClient">Optional HttpClient that sends every request (your own handler, proxy, TLS or timeout). Null: the SDK creates its own, with a request timeout of <see cref="DefaultTimeout"/> (10 seconds) for each HTTP exchange. A given client is used exactly as given: the SDK adds no timeout to it, so only its own <see cref="HttpClient.Timeout"/> and the <see cref="CancellationToken"/> of the call limit a request. Dispose does not dispose this client.</param>
    /// <exception cref="ArgumentException">Thrown when <paramref name="traceId"/> is not a valid Trace ID.</exception>
    public SmriteaClient(string apiKey, string appId, string? baseUrl, int maxRetries, string? traceId, HttpClient? httpClient)
        : this(apiKey, appId, baseUrl, maxRetries, traceId, httpClient, DefaultTimeout)
    {
    }

    /// <summary>
    /// Initializes a new instance of the <see cref="SmriteaClient"/> class.
    /// Internal constructor that sets the request timeout used when the SDK creates its own HTTP client,
    /// so tests can use a short value.
    /// </summary>
    /// <param name="apiKey">API key for authentication.</param>
    /// <param name="appId">Application ID injected into every request.</param>
    /// <param name="baseUrl">Base URL of the smritea API.</param>
    /// <param name="maxRetries">Maximum number of retries on HTTP 429.</param>
    /// <param name="traceId">Optional Trace ID.</param>
    /// <param name="httpClient">Optional caller-supplied HttpClient.</param>
    /// <param name="defaultTimeout">Request timeout when <paramref name="httpClient"/> is null; ignored otherwise.</param>
    internal SmriteaClient(string apiKey, string appId, string? baseUrl, int maxRetries, string? traceId, HttpClient? httpClient, TimeSpan defaultTimeout)
    {
        ArgumentNullException.ThrowIfNull(apiKey);
        ArgumentNullException.ThrowIfNull(appId);
        if (traceId is not null && !IsValidTraceId(traceId))
        {
            throw new ArgumentException(
                "trace_id must be 8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or hyphen",
                nameof(traceId));
        }

        this.appId = appId;
        this.maxRetries = Math.Max(0, maxRetries);

        var resolvedBaseUrl = baseUrl ?? DefaultBaseUrl;
        var config = new Configuration
        {
            // BasePath is the server root only — the autogen paths already include /api/v1/...
            BasePath = resolvedBaseUrl,
            Timeout = ResolveTimeout(httpClient, defaultTimeout),
        };
        config.ApiKey["X-API-Key"] = apiKey;
        if (traceId is not null)
        {
            config.DefaultHeaders["X-Trace-ID"] = traceId;
        }

        this.memoryApi = httpClient is null ? new SDKMemoryApi(config) : new SDKMemoryApi(httpClient, config);
        this.documentApi = httpClient is null ? new SDKDocumentApi(config) : new SDKDocumentApi(httpClient, config);
        this.ingestionJobApi = httpClient is null ? new SDKIngestionJobApi(config) : new SDKIngestionJobApi(httpClient, config);
    }

    /// <summary>
    /// Initializes a new instance of the <see cref="SmriteaClient"/> class.
    /// Internal constructor for testing. Allows injecting pre-configured <see cref="SDKMemoryApi"/>,
    /// <see cref="SDKDocumentApi"/> and <see cref="SDKIngestionJobApi"/> instances backed by a test HTTP client
    /// (e.g. pointed at WireMock).
    /// </summary>
    /// <param name="appId">Application ID injected into every request.</param>
    /// <param name="maxRetries">Maximum number of retries on HTTP 429 (minimum 0).</param>
    /// <param name="memoryApi">The pre-configured SDKMemoryApi instance.</param>
    /// <param name="documentApi">The pre-configured SDKDocumentApi instance.</param>
    /// <param name="ingestionJobApi">The pre-configured SDKIngestionJobApi instance.</param>
    internal SmriteaClient(string appId, int maxRetries, SDKMemoryApi memoryApi, SDKDocumentApi documentApi, SDKIngestionJobApi ingestionJobApi)
    {
        this.appId = appId;
        this.maxRetries = Math.Max(0, maxRetries);
        this.memoryApi = memoryApi;
        this.documentApi = documentApi;
        this.ingestionJobApi = ingestionJobApi;
    }

    /// <summary>
    /// Gets the per-exchange request timeout set on the generated API clients:
    /// <see cref="Timeout.InfiniteTimeSpan"/> when the caller supplied an <see cref="HttpClient"/>.
    /// </summary>
    internal TimeSpan RequestTimeout => this.memoryApi.Configuration.Timeout;

    /// <summary>
    /// Gets the per-exchange request timeout set on the generated document API client. It always equals
    /// <see cref="RequestTimeout"/>, because both generated clients are built from the same configuration.
    /// </summary>
    internal TimeSpan DocumentRequestTimeout => this.documentApi.Configuration.Timeout;

    /// <summary>
    /// Gets the per-exchange request timeout set on the generated ingestion job API client. It always equals
    /// <see cref="RequestTimeout"/>, because all generated clients are built from the same configuration.
    /// </summary>
    internal TimeSpan IngestionJobRequestTimeout => this.ingestionJobApi.Configuration.Timeout;

    /// <summary>
    /// Stores a document: the full text of a file, a page or a note. The server splits it, extracts the
    /// facts and keeps them as memories of that document. The optional <paramref name="opts"/> set the
    /// document identifier, metadata and relative standing.
    /// </summary>
    /// <param name="content">The document text to store.</param>
    /// <param name="opts">Optional document identifier, metadata and relative standing.</param>
    /// <param name="ct">Cancellation token.</param>
    /// <returns>A <see cref="Task{TResult}"/> resolving to an <see cref="IngestionJobHandle"/>, the handle
    /// of an ingestion job (its job ID and status), answered with HTTP 202. A duplicate document makes no new
    /// job: the handle is that of the latest job of the document.</returns>
    /// <exception cref="SmriteaConflictException">Thrown with HTTP status 409 and code <c>DUPLICATE_DOCUMENT</c>
    /// when the document is a duplicate and has no job.</exception>
    public async Task<IngestionJobHandle> AddAsync(string content, AddOptions? opts = null, CancellationToken ct = default)
    {
        // Must use the named-argument constructor form: the autogen constructor rejects a null content.
        var request = new DocumentCreateRequest(content: content);

        if (opts is not null)
        {
            if (opts.DocumentIdentifier is not null)
            {
                request.Scope = new DocumentCreateScope(documentIdentifier: opts.DocumentIdentifier);
            }

            if (opts.Metadata is not null)
            {
                request.Metadata = opts.Metadata;
            }

            if (opts.RelativeStanding is not null)
            {
                request.RelativeStanding = ToRelativeStandingConfig(opts.RelativeStanding);
            }
        }

        return await this.ExecuteWithRetryAsync(
            async token =>
            {
                try
                {
                    var resp = await this.documentApi.SdkCreateDocumentAsync(this.appId, request, token);
                    if (resp is null)
                    {
                        throw new SmriteaDeserializationException(
                            "Server returned null for CreateDocument. The response body could not be deserialized.");
                    }

                    return resp;
                }
                catch (ApiException e)
                {
                    throw MapError(e);
                }
            },
            ct);
    }

    /// <summary>
    /// Stores a conversation: an ordered list of messages, each with its speaker. The server extracts the
    /// facts and keeps them as memories. The optional <paramref name="opts"/> set the document identifier
    /// of the conversation, metadata and relative standing.
    /// </summary>
    /// <param name="messages">The messages of the conversation, in order. At least one.</param>
    /// <param name="opts">Optional document identifier, metadata and relative standing.</param>
    /// <param name="ct">Cancellation token.</param>
    /// <returns>A <see cref="Task{TResult}"/> resolving to an <see cref="IngestionJobHandle"/>, the handle
    /// of an ingestion job (its job ID and status), answered with HTTP 202. A duplicate document makes no new
    /// job: the handle is that of the latest job of the document.</returns>
    /// <exception cref="SmriteaConflictException">Thrown with HTTP status 409 and code <c>DUPLICATE_DOCUMENT</c>
    /// when the document is a duplicate and has no job.</exception>
    /// <exception cref="SmriteaBadRequestException">Thrown, before any request is sent, with HTTP status 400 and code
    /// <c>INVALID_MESSAGES</c> when <paramref name="messages"/> is null, empty, or holds a null element.</exception>
    /// <exception cref="ArgumentException">Thrown, before any request is sent, when a message has an actor type that
    /// is not <c>user</c>, <c>agent</c> or <c>system</c>.</exception>
    public async Task<IngestionJobHandle> AddConversationAsync(IReadOnlyList<Message> messages, AddOptions? opts = null, CancellationToken ct = default)
    {
        if (messages is null || messages.Count == 0 || messages.Any(message => message is null))
        {
            throw new SmriteaBadRequestException(InvalidMessagesText, BadRequestStatus, InvalidMessagesCode, false);
        }

        var inputs = new List<MemoryMessageInput>(messages.Count);
        foreach (var message in messages)
        {
            inputs.Add(new MemoryMessageInput(
                actorId: message.ActorId,
                actorName: message.ActorName,
                actorType: ParseWireEnum<MemoryMessageInput.ActorTypeEnum>(message.ActorType),
                content: message.Content,
                eventOccurredAt: message.EventOccurredAt));
        }

        var request = new CreateMemoryRequest(messages: inputs);

        if (opts is not null)
        {
            if (opts.DocumentIdentifier is not null)
            {
                request.Scope = new MemoryCreateScope(documentIdentifier: opts.DocumentIdentifier);
            }

            if (opts.Metadata is not null)
            {
                request.Metadata = opts.Metadata;
            }

            if (opts.RelativeStanding is not null)
            {
                request.RelativeStanding = ToRelativeStandingConfig(opts.RelativeStanding);
            }
        }

        return await this.ExecuteWithRetryAsync(
            async token =>
            {
                try
                {
                    var resp = await this.memoryApi.CreateMemoryAsync(this.appId, request, token);
                    if (resp is null)
                    {
                        throw new SmriteaDeserializationException(
                            "Server returned null for CreateMemory. The response body could not be deserialized.");
                    }

                    return resp;
                }
                catch (ApiException e)
                {
                    throw MapError(e);
                }
            },
            ct);
    }

    /// <summary>
    /// Retrieves memories ranked by relevance to the given query.
    /// Returns an empty list when no memories match.
    /// </summary>
    /// <param name="query">The search query string.</param>
    /// <param name="opts">Optional search options for filtering and ranking.</param>
    /// <param name="ct">Cancellation token.</param>
    /// <returns>A <see cref="Task{TResult}"/> resolving to a read-only list of <see cref="SearchResult"/> items.</returns>
    public async Task<IReadOnlyList<SearchResult>> SearchAsync(string query, SearchOptions? opts = null, CancellationToken ct = default)
    {
        // Must use the named-argument constructor form.
        // The autogen constructor validates query and throws ArgumentNullException
        // if they are null. Object initializer syntax calls the constructor first with all
        // defaults (null), which triggers the guard before the setters run.
        var request = new SearchMemoryRequest(query: query);

        if (opts is not null)
        {
            if (opts.SpeakerActorId is not null)
            {
                request.SpeakerActorId = opts.SpeakerActorId;
            }

            if (opts.Scope is not null)
            {
                MemoryFilterScope.SourceTypeEnum? sourceType = null;
                if (opts.Scope.SourceType is not null)
                {
                    sourceType = ParseWireEnum<MemoryFilterScope.SourceTypeEnum>(opts.Scope.SourceType);
                }

                request.Scope = new MemoryFilterScope(documentId: opts.Scope.DocumentId, sourceType: sourceType);
            }

            if (opts.Limit is not null)
            {
                request.Limit = opts.Limit.Value;
            }

            if (opts.GraphDepth is not null)
            {
                request.GraphDepth = opts.GraphDepth.Value;
            }

            if (opts.FromTime is not null)
            {
                request.FromTime = opts.FromTime;
            }

            if (opts.ToTime is not null)
            {
                request.ToTime = opts.ToTime;
            }

            if (opts.ValidAt is not null)
            {
                request.ValidAt = opts.ValidAt;
            }

            if (opts.Method is not null)
            {
                request.Method = ParseWireEnum<SearchMethod>(opts.Method);
            }

            if (opts.RerankerType is not null)
            {
                request.RerankerType = ParseWireEnum<RerankerType>(opts.RerankerType);
            }

            if (opts.MetadataFilter is not null)
            {
                request.MetadataFilter = opts.MetadataFilter;
            }
        }

        return await this.ExecuteWithRetryAsync<IReadOnlyList<SearchResult>>(
            async token =>
            {
                try
                {
                    var resp = await this.memoryApi.SearchMemoriesAsync(this.appId, request, token);
                    var memories = resp.Memories;
                    if (memories is null || memories.Count == 0)
                    {
                        return Array.Empty<SearchResult>();
                    }

                    return memories.AsReadOnly();
                }
                catch (ApiException e)
                {
                    throw MapError(e);
                }
            },
            ct);
    }

    /// <summary>
    /// Fetches a single memory by its ID.
    /// Throws <see cref="SmriteaNotFoundException"/> when the memory does not exist.
    /// </summary>
    /// <param name="memoryId">The unique identifier of the memory to retrieve.</param>
    /// <param name="ct">Cancellation token.</param>
    /// <returns>A <see cref="Task{TResult}"/> resolving to the <see cref="Memory"/>.</returns>
    public async Task<Memory> GetAsync(string memoryId, CancellationToken ct = default)
    {
        return await this.ExecuteWithRetryAsync(
            async token =>
            {
                try
                {
                    var resp = await this.memoryApi.GetMemoryAsync(this.appId, memoryId, token);
                    if (resp is null)
                    {
                        throw new SmriteaDeserializationException(
                            "Server returned null for GetMemory. The response body could not be deserialized.");
                    }

                    return resp;
                }
                catch (ApiException e)
                {
                    throw MapError(e);
                }
            },
            ct);
    }

    /// <summary>
    /// Permanently removes a memory by its ID.
    /// Throws <see cref="SmriteaNotFoundException"/> when the memory does not exist.
    /// </summary>
    /// <param name="memoryId">The unique identifier of the memory to delete.</param>
    /// <param name="ct">Cancellation token.</param>
    /// <returns>A <see cref="Task"/> representing the asynchronous delete operation.</returns>
    public async Task DeleteAsync(string memoryId, CancellationToken ct = default)
    {
        await this.ExecuteWithRetryAsync<int>(
            async token =>
            {
                try
                {
                    await this.memoryApi.DeleteMemoryAsync(this.appId, memoryId, token);
                    return 0; // dummy return for generic retry helper
                }
                catch (ApiException e)
                {
                    throw MapError(e);
                }
            },
            ct);
    }

    /// <summary>
    /// Reads the state of one ingestion job: the job that <see cref="AddAsync"/> or
    /// <see cref="AddConversationAsync"/> returned a handle for. It sends one request and returns the job view
    /// as the server answered. It does not wait: while the job is <c>queued</c> or <c>processing</c> the view
    /// carries no result, and the caller polls this method until the status is <c>completed</c> or <c>failed</c>.
    /// </summary>
    /// <param name="jobId">The <c>JobId</c> of the <see cref="IngestionJobHandle"/> that the add call returned.</param>
    /// <param name="ct">Cancellation token.</param>
    /// <returns>A <see cref="Task{TResult}"/> resolving to the <see cref="PublicIngestionJobView"/> of the job.</returns>
    /// <exception cref="SmriteaNotFoundException">Thrown when the server answers HTTP 404 for the job ID.</exception>
    public async Task<PublicIngestionJobView> GetIngestionJobAsync(string jobId, CancellationToken ct = default)
    {
        return await this.ExecuteWithRetryAsync(
            async token =>
            {
                try
                {
                    var resp = await this.ingestionJobApi.GetIngestionJobAsync(this.appId, jobId, token);
                    if (resp is null)
                    {
                        throw new SmriteaDeserializationException(
                            "Server returned null for GetIngestionJob. The response body could not be deserialized.");
                    }

                    return resp;
                }
                catch (ApiException e)
                {
                    throw MapError(e);
                }
            },
            ct);
    }

    /// <summary>
    /// Not yet implemented. The list memories endpoint is pending server-side implementation.
    /// </summary>
    /// <param name="ct">Cancellation token.</param>
    /// <returns>A <see cref="Task{TResult}"/> resolving to a read-only list of all <see cref="Memory"/> items.</returns>
    public Task<IReadOnlyList<Memory>> GetAllAsync(CancellationToken ct = default)
    {
        throw new NotImplementedException(
            "GetAllAsync() is not yet available. The list memories endpoint is pending server-side implementation.");
    }

    /// <summary>Disposes the underlying <see cref="SDKMemoryApi"/> and <see cref="SDKDocumentApi"/> and their HTTP resources.</summary>
    public void Dispose()
    {
        this.memoryApi.Dispose();
        this.documentApi.Dispose();
        this.ingestionJobApi.Dispose();
        GC.SuppressFinalize(this);
    }

    // ---------------------------------------------------------------------------
    // Static helpers — must appear before non-static member per SA1204
    // ---------------------------------------------------------------------------

    /// <summary>
    /// Chooses the request timeout of the generated API client. The SDK applies <paramref name="defaultTimeout"/>
    /// only to an HTTP client it creates itself. A caller-supplied client is used exactly as given, so the SDK
    /// timeout is switched off and only the client's own <see cref="HttpClient.Timeout"/> applies.
    /// </summary>
    /// <param name="httpClient">The caller-supplied HTTP client, or null when the SDK creates its own.</param>
    /// <param name="defaultTimeout">The timeout for an SDK-created HTTP client.</param>
    /// <returns><paramref name="defaultTimeout"/> when <paramref name="httpClient"/> is null; otherwise <see cref="Timeout.InfiniteTimeSpan"/>.</returns>
    internal static TimeSpan ResolveTimeout(HttpClient? httpClient, TimeSpan defaultTimeout)
    {
        return httpClient is null ? defaultTimeout : Timeout.InfiniteTimeSpan;
    }

    /// <summary>
    /// Maps the public <see cref="RelativeStanding"/> onto the generated <see cref="RelativeStandingConfig"/>.
    /// Only the fields the caller set are copied, so the server applies its own default to the others.
    /// </summary>
    /// <param name="standing">The caller's relative standing.</param>
    /// <returns>The generated model to put on a request.</returns>
    /// <exception cref="ArgumentException">Thrown when the decay of <paramref name="standing"/> fails <see cref="Decay.Validate"/>.</exception>
    private static RelativeStandingConfig ToRelativeStandingConfig(RelativeStanding standing)
    {
        var config = new RelativeStandingConfig();
        if (standing.Importance.HasValue)
        {
            config.Importance = (decimal)standing.Importance.Value;

            // The generated field is a non-nullable decimal: mark it as chosen so an explicit 0 is still sent.
            // TODO: Remove the IsSet flag assignment, RelativeStandingConfigConverter and the partial class
            // once the generator emits nullable value types (decimal?) for optional fields. The public SDK
            // contract (RelativeStanding and its With* builders) must stay unchanged for SDK users.
            config.ImportanceIsSet = true;
        }

        if (standing.Decay is not null)
        {
            config.Decay = MapDecay(standing.Decay);
        }

        return config;
    }

    /// <summary>
    /// Validates a <see cref="Decay"/> and maps it to the generated model. Only the one parameter that
    /// belongs to the function is copied, so the request carries exactly that parameter.
    /// </summary>
    /// <param name="decay">The caller's decay.</param>
    /// <returns>The generated decay model, ready to send.</returns>
    /// <exception cref="ArgumentException">Thrown when <paramref name="decay"/> fails <see cref="Decay.Validate"/>.</exception>
    private static DecayConfig MapDecay(Decay decay)
    {
        decay.Validate();

        // The generated constructor is the only public one; an object initializer would not compile.
        return new DecayConfig(
            function: ParseWireEnum<DecayConfig.FunctionEnum>(decay.Function!),
            ratePerDay: (decimal)(decay.RatePerDay ?? 0f),
            scaleDays: (decimal)(decay.ScaleDays ?? 0f),
            zeroAfterDays: (decimal)(decay.ZeroAfterDays ?? 0f));
    }

    /// <summary>
    /// Checks that a Trace ID is 8-100 characters long and made only of ASCII letters, digits,
    /// dot, underscore, colon or hyphen. Any non-ASCII character fails the check.
    /// </summary>
    /// <param name="traceId">The candidate Trace ID.</param>
    /// <returns><c>true</c> when the Trace ID is valid; otherwise <c>false</c>.</returns>
    private static bool IsValidTraceId(string traceId)
    {
        if (traceId.Length < TraceIdMinLength || traceId.Length > TraceIdMaxLength)
        {
            return false;
        }

        foreach (var c in traceId)
        {
            if (!char.IsAsciiLetterOrDigit(c) && c != '.' && c != '_' && c != ':' && c != '-')
            {
                return false;
            }
        }

        return true;
    }

    /// <summary>
    /// Parses a generated enum from its wire value, the <see cref="EnumMemberAttribute"/> value such as
    /// <c>quick_search</c> or <c>rrf</c>. A value that matches no wire value is parsed as a member name,
    /// such as <c>SearchMethodQuickSearch</c>, so callers that used member names keep working.
    /// Matching is case-insensitive.
    /// </summary>
    /// <typeparam name="TEnum">The generated enum type to parse into.</typeparam>
    /// <param name="value">The wire value or member name to parse.</param>
    /// <returns>The matching enum member.</returns>
    /// <exception cref="ArgumentException">Thrown when <paramref name="value"/> matches no wire value and no member name.</exception>
    private static TEnum ParseWireEnum<TEnum>(string value)
        where TEnum : struct, Enum
    {
        foreach (var field in typeof(TEnum).GetFields(BindingFlags.Public | BindingFlags.Static))
        {
            var wireValue = field.GetCustomAttribute<EnumMemberAttribute>()?.Value;
            if (wireValue is not null && string.Equals(wireValue, value, StringComparison.OrdinalIgnoreCase))
            {
                return (TEnum)field.GetValue(null)!;
            }
        }

        return Enum.Parse<TEnum>(value, ignoreCase: true);
    }

    /// <summary>
    /// Computes how long to sleep before the next retry attempt.
    /// When <paramref name="retryAfter"/> is provided by the server, 90% of that value is used
    /// (to account for clock skew) capped at <see cref="RetryCap"/>. Otherwise exponential backoff
    /// with +/-25% jitter is applied, also capped at <see cref="RetryCap"/>.
    /// </summary>
    /// <param name="attempt">The zero-based retry attempt number.</param>
    /// <param name="retryAfter">Seconds from the server Retry-After header, or null if absent.</param>
    /// <returns>The number of seconds to sleep before the next attempt.</returns>
    private static double RetryDelay(int attempt, int? retryAfter)
    {
        if (retryAfter is > 0)
        {
            return Math.Min(retryAfter.Value * 0.9, RetryCap);
        }

        var baseDelay = Math.Min(Math.Pow(2, attempt), RetryCap);
        var jitter = baseDelay * (0.75 + (0.5 * Random.Shared.NextDouble()));
        return Math.Min(jitter, RetryCap);
    }

    /// <summary>
    /// Extracts the Retry-After header value from an <see cref="ApiException"/>. The header name is
    /// matched case-insensitively, because HTTP header names are case-insensitive.
    /// </summary>
    /// <param name="e">The API exception whose headers to inspect.</param>
    /// <returns>The first header value string, or null if not present.</returns>
    private static string? GetRetryAfterHeader(ApiException e)
    {
        if (e.Headers is null)
        {
            return null;
        }

        foreach (var (name, values) in e.Headers)
        {
            if (string.Equals(name, "Retry-After", StringComparison.OrdinalIgnoreCase))
            {
                return values.FirstOrDefault();
            }
        }

        return null;
    }

    /// <summary>
    /// Parses the Retry-After header string into an integer number of seconds.
    /// Returns null if the header is absent or not a valid integer.
    /// </summary>
    /// <param name="header">The raw Retry-After header string, or null if absent.</param>
    /// <returns>The parsed number of seconds, or null if the header is absent or unparseable.</returns>
    private static int? ParseRetryAfter(string? header)
    {
        if (string.IsNullOrEmpty(header))
        {
            return null;
        }

        return int.TryParse(header, out var val) ? val : null;
    }

    /// <summary>
    /// Converts an <see cref="ApiException"/> into the appropriate typed SDK exception.
    /// Matches the Java/Go/Python mapError function exactly. Mirrors the server's HTTP error categories.
    /// </summary>
    /// <param name="e">The autogen API exception to convert.</param>
    /// <returns>A typed <see cref="SmriteaException"/> matching the HTTP status code.</returns>
    private static SmriteaException MapError(ApiException e)
    {
        var httpStatus = e.ErrorCode;
        var (message, code, bodyRetryable, body) = ExtractErrorFieldsWithBody(e.ErrorContent as string);
        var retryable = bodyRetryable || httpStatus == 429;
        SmriteaException error = httpStatus switch
        {
            400 => new SmriteaBadRequestException(message, httpStatus, code, retryable, body),
            401 => new SmriteaUnauthorizedException(message, httpStatus, code, retryable, body),
            402 => new SmriteaPaymentRequiredException(message, httpStatus, code, retryable, body),
            403 => new SmriteaForbiddenException(message, httpStatus, code, retryable, body),
            404 => new SmriteaNotFoundException(message, httpStatus, code, retryable, body),
            409 => new SmriteaConflictException(message, httpStatus, code, retryable, body),
            422 => new SmriteaUnprocessableException(message, httpStatus, code, retryable, body),
            429 => new SmriteaTooManyRequestsException(message, httpStatus, ParseRetryAfter(GetRetryAfterHeader(e)), code, retryable, body),
            _ => new SmriteaException(message, httpStatus, code, retryable, body),
        };
        error.RequestId = ExtractRequestId(e);
        return error;
    }

    /// <summary>
    /// Resolves the server request ID for a failed call. The body <c>request_id</c> field wins;
    /// otherwise the <c>X-Request-ID</c> response header is used.
    /// </summary>
    /// <param name="e">The API exception whose body and headers to inspect.</param>
    /// <returns>The request ID, or null if neither source carries a non-empty value.</returns>
    private static string? ExtractRequestId(ApiException e)
    {
        return ExtractRequestIdFromBody(e.ErrorContent as string) ?? GetRequestIdHeader(e);
    }

    /// <summary>
    /// Reads the <c>request_id</c> string field from a JSON error body.
    /// </summary>
    /// <param name="body">The raw JSON response body string, possibly null.</param>
    /// <returns>The non-empty <c>request_id</c> value, or null if absent, empty, or the body is not a JSON object.</returns>
    private static string? ExtractRequestIdFromBody(string? body)
    {
        if (string.IsNullOrEmpty(body))
        {
            return null;
        }

        try
        {
            using var json = System.Text.Json.JsonDocument.Parse(body);
            var root = json.RootElement;
            if (root.ValueKind == System.Text.Json.JsonValueKind.Object
                && root.TryGetProperty("request_id", out var requestIdProp)
                && requestIdProp.ValueKind == System.Text.Json.JsonValueKind.String)
            {
                var extracted = requestIdProp.GetString();
                if (!string.IsNullOrEmpty(extracted))
                {
                    return extracted;
                }
            }

            return null;
        }
        catch (System.Text.Json.JsonException)
        {
            // Body is not valid JSON — no request_id can be read from it.
            return null;
        }
    }

    /// <summary>
    /// Reads the <c>X-Request-ID</c> response header. The header name is matched case-insensitively
    /// because the Go server sends the canonical <c>X-Request-Id</c> casing.
    /// </summary>
    /// <param name="e">The API exception whose response headers to inspect.</param>
    /// <returns>The first non-empty header value, or null if absent.</returns>
    private static string? GetRequestIdHeader(ApiException e)
    {
        if (e.Headers is null)
        {
            return null;
        }

        foreach (var (name, values) in e.Headers)
        {
            if (string.Equals(name, "X-Request-ID", StringComparison.OrdinalIgnoreCase))
            {
                var value = values.FirstOrDefault();
                if (!string.IsNullOrEmpty(value))
                {
                    return value;
                }
            }
        }

        return null;
    }

    /// <summary>
    /// Parses the JSON response body once and extracts the human-readable "message", the
    /// machine-readable "code", and the "retryable" fields from the server's error payload,
    /// along with the full parsed body. Falls back to ("Unknown error", "INTERNAL_ERROR", false)
    /// if the body is absent or unparseable. Never returns the raw response body as the message.
    /// </summary>
    /// <param name="body">The raw JSON response body string, possibly null.</param>
    /// <returns>A tuple of (message, code, retryable, parsedBody) where parsedBody is null if parsing fails.</returns>
    private static (string Message, string Code, bool Retryable, object? Body) ExtractErrorFieldsWithBody(string? body)
    {
        if (string.IsNullOrEmpty(body))
        {
            return ("Unknown error", "INTERNAL_ERROR", false, null);
        }

        try
        {
            object? parsedBody = System.Text.Json.JsonSerializer.Deserialize<object>(body);
            var json = System.Text.Json.JsonDocument.Parse(body);
            var root = json.RootElement;

            var message = "Unknown error";
            if (root.TryGetProperty("message", out var messageProp) && messageProp.ValueKind == System.Text.Json.JsonValueKind.String)
            {
                var extracted = messageProp.GetString();
                if (!string.IsNullOrEmpty(extracted))
                {
                    message = extracted;
                }
            }

            var code = "INTERNAL_ERROR";
            if (root.TryGetProperty("code", out var codeProp) && codeProp.ValueKind == System.Text.Json.JsonValueKind.String)
            {
                var extracted = codeProp.GetString();
                if (!string.IsNullOrEmpty(extracted))
                {
                    code = extracted;
                }
            }

            var retryable = false;
            if (root.TryGetProperty("retryable", out var retryableProp)
                && (retryableProp.ValueKind == System.Text.Json.JsonValueKind.True || retryableProp.ValueKind == System.Text.Json.JsonValueKind.False))
            {
                retryable = retryableProp.GetBoolean();
            }

            return (message, code, retryable, parsedBody);
        }
        catch
        {
            // JSON parsing failed — body is not valid JSON
            return ("Unknown error", "INTERNAL_ERROR", false, null);
        }
    }

    /// <summary>
    /// Parses the JSON response body once and extracts both the human-readable "message"
    /// and machine-readable "code" fields from the server's error payload.
    /// Falls back to ("Unknown error", "INTERNAL_ERROR") if the body is absent or unparseable.
    /// Never returns the raw response body as the message.
    /// </summary>
    /// <param name="body">The raw JSON response body string, possibly null.</param>
    /// <returns>A tuple of (message, code).</returns>
    private static (string Message, string Code) ExtractErrorFields(string? body)
    {
        var (message, code, _, _) = ExtractErrorFieldsWithBody(body);
        return (message, code);
    }

    // ---------------------------------------------------------------------------
    // Retry logic — non-static, comes after static helpers per SA1204
    // ---------------------------------------------------------------------------

    /// <summary>
    /// Executes <paramref name="fn"/> up to <c>maxRetries + 1</c> times, retrying only on
    /// <see cref="SmriteaTooManyRequestsException"/>. Other errors propagate immediately.
    /// After all retries are exhausted, the last <see cref="SmriteaTooManyRequestsException"/> is rethrown.
    /// </summary>
    /// <param name="fn">The async function to execute, receiving a <see cref="CancellationToken"/>.</param>
    /// <param name="ct">Cancellation token forwarded to <paramref name="fn"/> and delay calls.</param>
    /// <returns>A <see cref="Task{TResult}"/> resolving to the result of <paramref name="fn"/>.</returns>
    private async Task<T> ExecuteWithRetryAsync<T>(Func<CancellationToken, Task<T>> fn, CancellationToken ct)
    {
        SmriteaTooManyRequestsException? lastRateLimitEx = null;
        for (var attempt = 0; attempt <= this.maxRetries; attempt++)
        {
            try
            {
                return await fn(ct);
            }
            catch (SmriteaTooManyRequestsException ex)
            {
                lastRateLimitEx = ex;
                if (attempt < this.maxRetries)
                {
                    var delay = RetryDelay(attempt, ex.RetryAfter);
                    await Task.Delay(TimeSpan.FromSeconds(delay), ct);
                }
            }
        }

        // All retries exhausted — rethrow the last rate limit exception so callers
        // can inspect RetryAfter for their own backoff logic.
        throw lastRateLimitEx ?? new SmriteaException("max retries exceeded");
    }
}
