package ai.smritea.sdk.model;

/**
 * Filter for {@link ai.smritea.sdk.SmriteaClient#search}: limits the search to one document and/or
 * one kind of source. Instances are immutable; create them with {@link #builder()}.
 *
 * <pre>{@code
 * SearchScope scope = SearchScope.builder().documentId("doc_123").sourceType("document").build();
 * }</pre>
 */
public final class SearchScope {
  private final String documentId;
  private final String sourceType;

  private SearchScope(Builder builder) {
    this.documentId = builder.documentId;
    this.sourceType = builder.sourceType;
  }

  /** Returns a new builder with all fields unset. */
  public static Builder builder() {
    return new Builder();
  }

  /** Returns the document ID filter, or null if not set. */
  public String getDocumentId() {
    return documentId;
  }

  /**
   * Returns the source type filter ({@code "conversation"}, {@code "document"} or {@code "api"}),
   * or null if not set.
   */
  public String getSourceType() {
    return sourceType;
  }

  /** Builder for {@link SearchScope}. */
  public static final class Builder {
    private String documentId;
    private String sourceType;

    private Builder() {}

    /**
     * Sets the document ID filter.
     *
     * @param documentId a document id ({@code "doc_..."}) or your own document identifier, max 255
     *     characters
     * @return this builder for chaining
     */
    public Builder documentId(String documentId) {
      this.documentId = documentId;
      return this;
    }

    /**
     * Sets the source type filter. Accepted values: {@code "conversation"}, {@code "document"},
     * {@code "api"}.
     *
     * @param sourceType the source type
     * @return this builder for chaining
     */
    public Builder sourceType(String sourceType) {
      this.sourceType = sourceType;
      return this;
    }

    /** Builds an immutable {@link SearchScope}. */
    public SearchScope build() {
      return new SearchScope(this);
    }
  }
}
