package ai.smritea.sdk.model;

import java.util.Map;

/**
 * Builder-style options for adding a memory.
 *
 * <p>Usage example:
 *
 * <pre>{@code
 * new AddOptions()
 *     .withScope(MemoryScope.builder().actorId("alice").actorType("user").build())
 *     .withMetadata(Map.of("key", "value"));
 * }</pre>
 */
public final class AddOptions {
  private MemoryScope scope;
  private Map<String, Object> metadata;
  private String eventOccurredAt;
  private RelativeStanding relativeStanding;

  /** Creates a new AddOptions with all fields unset. */
  public AddOptions() {}

  /**
   * Sets the memory scope (actor and conversation context).
   *
   * @param scope the memory scope
   * @return this instance for chaining
   */
  public AddOptions withScope(MemoryScope scope) {
    this.scope = scope;
    return this;
  }

  /**
   * Sets arbitrary key-value metadata.
   *
   * @param metadata the metadata map
   * @return this instance for chaining
   */
  public AddOptions withMetadata(Map<String, Object> metadata) {
    this.metadata = metadata;
    return this;
  }

  /**
   * Sets the Reference time for extraction, as Instant text. The extraction LLM resolves relative
   * time expressions like "last year" or "yesterday" against it. Defaults to the current time if
   * omitted.
   *
   * <p>The Instant says when the content happened or was written. Relative words in the content,
   * such as "yesterday", are resolved from it. When an extracted fact states no date of its own,
   * this time becomes the memory's active-from time. When omitted, relative words resolve from the
   * server's current time and the active-from time stays empty for such a fact.
   *
   * <p>An Instant is RFC 3339 in UTC with the suffix Z and whole seconds, for example {@code
   * 2026-05-20T18:05:00Z}. The SDK sends the string unchanged. The server truncates a fraction of a
   * second, and rejects any other form (a UTC offset such as {@code +00:00} or {@code +05:30}, a
   * date-only value, an epoch number) with a {@link ai.smritea.sdk.errors.SmriteaBadRequestError}
   * whose code is {@code INVALID_INSTANT}.
   *
   * @param eventOccurredAt the Instant text
   * @return this instance for chaining
   */
  public AddOptions withEventOccurredAt(String eventOccurredAt) {
    this.eventOccurredAt = eventOccurredAt;
    return this;
  }

  /**
   * Sets importance and decay configuration for this memory.
   *
   * @param relativeStanding the relative standing configuration
   * @return this instance for chaining
   */
  public AddOptions withRelativeStanding(RelativeStanding relativeStanding) {
    this.relativeStanding = relativeStanding;
    return this;
  }

  /** Returns the memory scope. */
  public MemoryScope getScope() {
    return scope;
  }

  /** Returns the metadata map. */
  public Map<String, Object> getMetadata() {
    return metadata;
  }

  /** Returns the Reference time of the text, as Instant text. */
  public String getEventOccurredAt() {
    return eventOccurredAt;
  }

  /** Returns the relative standing configuration. */
  public RelativeStanding getRelativeStanding() {
    return relativeStanding;
  }
}
