package ai.smritea.sdk.model;

/**
 * Builder-style options for searching memories.
 *
 * <p>Usage example:
 *
 * <pre>{@code
 * new SearchOptions()
 *     .withScope(MemoryScope.builder().actorId("alice").actorType("user").build())
 *     .withLimit(10);
 * }</pre>
 */
public final class SearchOptions {
  private String speakerActorId;
  private MemoryScope scope;
  private Integer limit;
  private Integer graphDepth;
  private String fromTime;
  private String toTime;
  private String validAt;
  private String method;
  private String rerankerType;
  private java.util.Map<String, Object> metadataFilter;

  /** Creates a new SearchOptions with all fields unset. */
  public SearchOptions() {}

  /**
   * Sets the non-filtering speaker identity for this search. Identifies who is asking the query —
   * NEVER used for filtering; it does not narrow or bias which memories are returned. The backend
   * resolves it to the speaker's entity for speaker-context query augmentation and audit
   * attribution. Independent of scope, which remains the only filtering mechanism. Omit for
   * anonymous or system-initiated searches. Max 64 characters.
   *
   * @param speakerActorId the speaker actor ID
   * @return this instance for chaining
   */
  public SearchOptions withSpeakerActorId(String speakerActorId) {
    this.speakerActorId = speakerActorId;
    return this;
  }

  /**
   * Sets the memory scope (actor and conversation context).
   *
   * @param scope the memory scope
   * @return this instance for chaining
   */
  public SearchOptions withScope(MemoryScope scope) {
    this.scope = scope;
    return this;
  }

  /**
   * Sets the number of results. It must not exceed the server's top_n_max (default 20). Omit it to
   * use the app's top_n.
   *
   * @param limit the number of results (at most the server's top_n_max)
   * @return this instance for chaining
   */
  public SearchOptions withLimit(Integer limit) {
    this.limit = limit;
    return this;
  }

  /**
   * Sets the graph traversal depth for graph-aware search, 1-5; omit it to use the system default.
   *
   * @param graphDepth the graph traversal depth (1-5)
   * @return this instance for chaining
   */
  public SearchOptions withGraphDepth(Integer graphDepth) {
    this.graphDepth = graphDepth;
    return this;
  }

  /**
   * Sets the start of a Time filter, as Instant text. Returns memories whose Validity window
   * overlaps [fromTime, infinity). Can be used alone (open-ended). With toTime the range is
   * [fromTime, toTime], and fromTime must be on or before toTime. Cannot be combined with validAt.
   *
   * <p>An Instant is RFC 3339 in UTC with the suffix Z and whole seconds, for example {@code
   * 2026-01-01T00:00:00Z}. The SDK sends the string unchanged. The server truncates a fraction of a
   * second, and rejects any other form, a UTC offset such as {@code +00:00} included, with a {@link
   * ai.smritea.sdk.errors.SmriteaBadRequestError} whose code is {@code INVALID_INSTANT}.
   *
   * @param fromTime the start of the Time filter (Instant text)
   * @return this instance for chaining
   */
  public SearchOptions withFromTime(String fromTime) {
    this.fromTime = fromTime;
    return this;
  }

  /**
   * Sets the end of a Time filter, as Instant text (inclusive). Returns memories whose Validity
   * window overlaps (-infinity, toTime]. Can be used alone (open-ended). With fromTime the range is
   * [fromTime, toTime]. Cannot be combined with validAt. For example {@code 2026-06-30T23:59:59Z}.
   * The Instant form and the {@code INVALID_INSTANT} error are the same as for {@link
   * #withFromTime(String)}.
   *
   * @param toTime the end of the Time filter (Instant text)
   * @return this instance for chaining
   */
  public SearchOptions withToTime(String toTime) {
    this.toTime = toTime;
    return this;
  }

  /**
   * Sets a Time filter at one Instant: memories whose Validity window contains it. A memory with no
   * start and no end matches every validAt. Cannot be combined with fromTime or toTime. For example
   * {@code 2026-06-01T09:30:00Z}. The Instant form and the {@code INVALID_INSTANT} error are the
   * same as for {@link #withFromTime(String)}.
   *
   * @param validAt the Instant text to filter by
   * @return this instance for chaining
   */
  public SearchOptions withValidAt(String validAt) {
    this.validAt = validAt;
    return this;
  }

  /** Returns the non-filtering speaker actor ID ("who is asking"). */
  public String getSpeakerActorId() {
    return speakerActorId;
  }

  /** Returns the memory scope. */
  public MemoryScope getScope() {
    return scope;
  }

  /** Returns the result limit. */
  public Integer getLimit() {
    return limit;
  }

  /** Returns the graph depth. */
  public Integer getGraphDepth() {
    return graphDepth;
  }

  /** Returns the start of the time range filter. */
  public String getFromTime() {
    return fromTime;
  }

  /** Returns the end of the time range filter. */
  public String getToTime() {
    return toTime;
  }

  /** Returns the Time filter Instant text. */
  public String getValidAt() {
    return validAt;
  }

  /**
   * Sets the search method override. Accepted values: "quick_search", "deep_search",
   * "context_aware_search". Defaults to app config if omitted.
   *
   * @param method the search method
   * @return this instance for chaining
   */
  public SearchOptions withMethod(String method) {
    this.method = method;
    return this;
  }

  /**
   * Sets the reranker type override. Accepted values: "rrf_temporal", "rrf", "temporal",
   * "node_distance", "mmr", "cross_encoder", "cross_encoder_temporal". Only applies to deep_search.
   * Defaults to app config if omitted.
   *
   * @param rerankerType the reranker type
   * @return this instance for chaining
   */
  public SearchOptions withRerankerType(String rerankerType) {
    this.rerankerType = rerankerType;
    return this;
  }

  /** Returns the search method override. */
  public String getMethod() {
    return method;
  }

  /** Returns the reranker type override. */
  public String getRerankerType() {
    return rerankerType;
  }

  /**
   * Sets the metadata filter using a MongoDB-style operator DSL. Supported operators: $eq, $ne,
   * $gt, $gte, $lt, $lte, $in, $nin, $and, $or, $not, and wildcard "*". Values must be String,
   * Integer, Long, or Double — booleans and nested objects are rejected by the server. Simple
   * equality: {@code Map.of("department", "engineering")}. Range: {@code Map.of("level",
   * Map.of("$gte", 4))}. Note: $contains is not supported. A search that uses it is rejected with
   * HTTP 422 (code CONTAINS_NOT_SUPPORTED).
   *
   * @param metadataFilter the metadata filter DSL map
   * @return this instance for chaining
   */
  public SearchOptions withMetadataFilter(java.util.Map<String, Object> metadataFilter) {
    this.metadataFilter = metadataFilter;
    return this;
  }

  /** Returns the metadata filter. */
  public java.util.Map<String, Object> getMetadataFilter() {
    return metadataFilter;
  }
}
