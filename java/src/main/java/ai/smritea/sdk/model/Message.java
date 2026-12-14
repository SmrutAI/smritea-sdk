package ai.smritea.sdk.model;

import java.util.Objects;

/**
 * One message of a conversation passed to {@link ai.smritea.sdk.SmriteaClient#addConversation}.
 * Instances are immutable; create them with {@link #builder(String, String, String)}.
 *
 * <pre>{@code
 * Message message =
 *     Message.builder("alice", "user", "I am vegetarian")
 *         .actorName("Alice")
 *         .eventOccurredAt("2024-05-01T10:00:00Z")
 *         .build();
 * }</pre>
 */
public final class Message {
  private final String actorId;
  private final String actorType;
  private final String content;
  private final String actorName;
  private final String eventOccurredAt;

  private Message(Builder builder) {
    this.actorId = builder.actorId;
    this.actorType = builder.actorType;
    this.content = builder.content;
    this.actorName = builder.actorName;
    this.eventOccurredAt = builder.eventOccurredAt;
  }

  /**
   * Returns a new builder with the required fields set.
   *
   * @param actorId the speaker's ID (required)
   * @param actorType the speaker's type: {@code "user"}, {@code "agent"} or {@code "system"}
   *     (required)
   * @param content the message text (required)
   * @throws NullPointerException if any argument is null
   */
  public static Builder builder(String actorId, String actorType, String content) {
    return new Builder(actorId, actorType, content);
  }

  /** Returns the speaker's ID. */
  public String getActorId() {
    return actorId;
  }

  /** Returns the speaker's type: {@code "user"}, {@code "agent"} or {@code "system"}. */
  public String getActorType() {
    return actorType;
  }

  /** Returns the message text. */
  public String getContent() {
    return content;
  }

  /** Returns the speaker's display name, or null if not set. */
  public String getActorName() {
    return actorName;
  }

  /** Returns the time at which the message happened, as Instant text, or null if not set. */
  public String getEventOccurredAt() {
    return eventOccurredAt;
  }

  /** Builder for {@link Message}. */
  public static final class Builder {
    private final String actorId;
    private final String actorType;
    private final String content;
    private String actorName;
    private String eventOccurredAt;

    private Builder(String actorId, String actorType, String content) {
      this.actorId = Objects.requireNonNull(actorId, "actorId must not be null");
      this.actorType = Objects.requireNonNull(actorType, "actorType must not be null");
      this.content = Objects.requireNonNull(content, "content must not be null");
    }

    /**
     * Sets the speaker's display name.
     *
     * @param actorName the display name
     * @return this builder for chaining
     */
    public Builder actorName(String actorName) {
      this.actorName = actorName;
      return this;
    }

    /**
     * Sets the time at which the message happened, as Instant text. The extraction uses it to
     * resolve relative expressions such as "yesterday".
     *
     * <p>An Instant is RFC 3339 in UTC with the suffix Z and whole seconds, for example {@code
     * 2026-05-20T18:05:00Z}. The SDK sends the string unchanged. The server truncates a fraction of
     * a second, and rejects any other form with a {@link
     * ai.smritea.sdk.errors.SmriteaBadRequestError} whose code is {@code INVALID_INSTANT}.
     *
     * @param eventOccurredAt the Instant text
     * @return this builder for chaining
     */
    public Builder eventOccurredAt(String eventOccurredAt) {
      this.eventOccurredAt = eventOccurredAt;
      return this;
    }

    /** Builds an immutable {@link Message}. */
    public Message build() {
      return new Message(this);
    }
  }
}
