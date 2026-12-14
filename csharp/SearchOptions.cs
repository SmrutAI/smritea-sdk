// <copyright file="SearchOptions.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Sdk;

/// <summary>
/// Builder-style options for the SearchAsync method.
/// Use fluent <c>With*</c> methods for ergonomic construction:
/// <code>new SearchOptions().WithScope(new SearchScope().WithSourceType("document")).WithLimit(10)</code>
/// </summary>
public sealed class SearchOptions
{
    /// <summary>
    /// Gets the non-filtering speaker identity for this search — identifies who is asking the
    /// query. NEVER used for filtering; it does not narrow or bias which memories are returned.
    /// The backend resolves it to the speaker's entity for speaker-context query augmentation
    /// and audit attribution. Independent of <see cref="Scope"/>, which remains the only
    /// filtering mechanism. Null for anonymous or system-initiated searches. Max 64 characters.
    /// </summary>
    public string? SpeakerActorId { get; private set; }

    /// <summary>Gets the scope that narrows the search to one document or one source type.</summary>
    public SearchScope? Scope { get; private set; }

    /// <summary>Gets the number of results; null uses the app's top_n. The value must not exceed the server's top_n_max (default 20).</summary>
    public int? Limit { get; private set; }

    /// <summary>Gets the graph traversal depth (1-5); null uses the system default.</summary>
    public int? GraphDepth { get; private set; }

    /// <summary>Gets the start of the Time filter, as canonical Instant text (RFC 3339, UTC, suffix <c>Z</c>, whole seconds, for example <c>2026-01-01T00:00:00Z</c>). Returns memories whose Validity window overlaps [FromTime, infinity). Can be used alone (open-ended). With ToTime the range is [FromTime, ToTime], and FromTime must be on or before ToTime. Cannot be combined with ValidAt. A fraction is truncated; a UTC offset (<c>+00:00</c> included) or other malformed text is rejected with code <c>INVALID_INSTANT</c>.</summary>
    public string? FromTime { get; private set; }

    /// <summary>Gets the end of the Time filter, as canonical Instant text (inclusive), for example <c>2026-06-30T23:59:59Z</c>. Returns memories whose Validity window overlaps (-infinity, ToTime]. Can be used alone (open-ended). With FromTime the range is [FromTime, ToTime]. Cannot be combined with ValidAt. A fraction is truncated; a UTC offset (<c>+00:00</c> included) or other malformed text is rejected with code <c>INVALID_INSTANT</c>.</summary>
    public string? ToTime { get; private set; }

    /// <summary>Gets the Instant for the Time filter that selects memories whose Validity window contains exactly this Instant, as canonical Instant text, for example <c>2026-06-01T09:30:00Z</c>. A memory with no start and no end matches every ValidAt. Cannot be combined with FromTime or ToTime. A fraction is truncated; a UTC offset (<c>+00:00</c> included) or other malformed text is rejected with code <c>INVALID_INSTANT</c>.</summary>
    public string? ValidAt { get; private set; }

    /// <summary>Gets the search method override. Accepted values: "quick_search", "deep_search", "context_aware_search".</summary>
    public string? Method { get; private set; }

    /// <summary>Gets the reranker type override. Accepted values: "rrf_temporal", "rrf", "temporal", "node_distance", "mmr", "cross_encoder", "cross_encoder_temporal".</summary>
    public string? RerankerType { get; private set; }

    /// <summary>
    /// Gets the MongoDB-style operator DSL filter on memory metadata.
    /// Supports $eq, $ne, $gt, $gte, $lt, $lte, $in, $nin, $and, $or, $not, and wildcard "*".
    /// Values must be string, int, long, or double — booleans and nested objects are rejected by the server.
    /// Simple equality: <c>new Dictionary&lt;string, object&gt; { ["department"] = "engineering" }</c>
    /// Range: <c>new Dictionary&lt;string, object&gt; { ["level"] = new Dictionary&lt;string, object&gt; { ["$gte"] = 4 } }</c>
    /// Note: $contains is not supported. A search that uses it is rejected with HTTP 422
    /// (code CONTAINS_NOT_SUPPORTED).
    /// </summary>
    public Dictionary<string, object>? MetadataFilter { get; private set; }

    /// <summary>Sets the non-filtering speaker identity ("who is asking") for this search.</summary>
    /// <param name="speakerActorId">The speaker actor ID. Never used as a filter by the backend.</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithSpeakerActorId(string speakerActorId)
    {
        this.SpeakerActorId = speakerActorId;
        return this;
    }

    /// <summary>Sets the scope that narrows the search to one document or one source type.</summary>
    /// <param name="scope">The scope object grouping the document and source type filters.</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithScope(SearchScope scope)
    {
        this.Scope = scope;
        return this;
    }

    /// <summary>Sets the number of results. It must not exceed the server's top_n_max (default 20). Omit it to use the app's top_n.</summary>
    /// <param name="limit">The number of results (at most the server's top_n_max).</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithLimit(int limit)
    {
        this.Limit = limit;
        return this;
    }

    /// <summary>Sets the graph traversal depth, 1-5; omit it to use the system default.</summary>
    /// <param name="graphDepth">The number of graph hops to traverse when expanding results (1-5).</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithGraphDepth(int graphDepth)
    {
        this.GraphDepth = graphDepth;
        return this;
    }

    /// <summary>Sets the start of the Time filter. It can be used alone (open-ended). The text is sent as given and never converted.</summary>
    /// <param name="fromTime">Canonical Instant text (RFC 3339, UTC, suffix <c>Z</c>, whole seconds); memories whose Validity window overlaps [fromTime, infinity) are returned. A fraction is truncated; malformed text is rejected with code <c>INVALID_INSTANT</c>.</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithFromTime(string fromTime)
    {
        this.FromTime = fromTime;
        return this;
    }

    /// <summary>Sets the end of the Time filter. It can be used alone (open-ended). The text is sent as given and never converted.</summary>
    /// <param name="toTime">Canonical Instant text (RFC 3339, UTC, suffix <c>Z</c>, whole seconds); memories whose Validity window overlaps (-infinity, toTime] are returned. A fraction is truncated; malformed text is rejected with code <c>INVALID_INSTANT</c>.</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithToTime(string toTime)
    {
        this.ToTime = toTime;
        return this;
    }

    /// <summary>Sets the Instant for the Time filter that selects memories valid at it. Mutually exclusive with FromTime/ToTime. The text is sent as given and never converted.</summary>
    /// <param name="validAt">Canonical Instant text (RFC 3339, UTC, suffix <c>Z</c>, whole seconds); only memories whose Validity window contains exactly this Instant are returned. A fraction is truncated; malformed text is rejected with code <c>INVALID_INSTANT</c>.</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithValidAt(string validAt)
    {
        this.ValidAt = validAt;
        return this;
    }

    /// <summary>Sets the search method override. Defaults to app config if omitted.</summary>
    /// <param name="method">Accepted values: "quick_search", "deep_search", "context_aware_search".</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithMethod(string method)
    {
        this.Method = method;
        return this;
    }

    /// <summary>Sets the reranker type override. Only applies to deep_search. Defaults to app config if omitted.</summary>
    /// <param name="rerankerType">Accepted values: "rrf_temporal", "rrf", "temporal", "node_distance", "mmr", "cross_encoder", "cross_encoder_temporal".</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithRerankerType(string rerankerType)
    {
        this.RerankerType = rerankerType;
        return this;
    }

    /// <summary>Sets the MongoDB-style operator DSL filter on memory metadata.</summary>
    /// <param name="metadataFilter">A dictionary using MongoDB-style operators ($eq, $ne, $gt, $gte, $lt, $lte, $in, $nin, $contains, $and, $or, $not, "*").</param>
    /// <returns>The current instance for method chaining.</returns>
    public SearchOptions WithMetadataFilter(Dictionary<string, object> metadataFilter)
    {
        this.MetadataFilter = metadataFilter;
        return this;
    }
}
