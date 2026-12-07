package ai.smritea.sdk.model;

import ai.smritea.sdk._internal.autogen.model.MemoryResponse;
import java.util.Map;

/**
 * Public-facing Memory type. Delegates to the auto-generated {@link MemoryResponse}.
 *
 * <p>Scope fields (actor, conversation, source) are accessed via the nested {@link #getScope()}
 * object, matching the Python/TypeScript/Go/C# SDKs:
 *
 * <pre>{@code
 * Memory mem = client.add("hello", opts);
 * String actorId = mem.getScope().getActorId();
 * String actorType = mem.getScope().getActorType();
 * }</pre>
 *
 * <p>Use the {@link Builder} to construct instances in tests — avoids error-prone positional args.
 * In production, instances are created internally by {@code SmriteaClient} from deserialized
 * autogen responses.
 */
public final class Memory {
  private final MemoryResponse inner;

  /**
   * Creates a Memory from the auto-generated response type. Called by SmriteaClient after
   * deserializing the server response. External callers should not use this constructor directly
   * (the autogen type is an internal implementation detail).
   *
   * @param inner the autogen response object
   */
  public Memory(MemoryResponse inner) {
    this.inner = inner;
  }

  /**
   * Returns a new builder with required fields pre-set.
   *
   * @param id the memory ID (required)
   * @param appId the app ID this memory belongs to (required)
   * @param content the memory content text (required)
   * @param createdAt ISO-8601 creation timestamp (required)
   * @param updatedAt ISO-8601 last update timestamp (required)
   */
  public static Builder builder(
      String id, String appId, String content, String createdAt, String updatedAt) {
    return new Builder(id, appId, content, createdAt, updatedAt);
  }

  /** Returns the memory ID. */
  public String getId() {
    return inner.getId();
  }

  /** Returns the app ID this memory belongs to. */
  public String getAppId() {
    return inner.getAppId();
  }

  /** Returns the memory content text. */
  public String getContent() {
    return inner.getContent();
  }

  /**
   * Returns the scope containing actor and conversation context, or null if not set. Access scope
   * fields via the returned object:
   *
   * <pre>{@code
   * MemoryScope scope = mem.getScope();
   * if (scope != null) {
   *     String actorId = scope.getActorId();
   *     String actorType = scope.getActorType();
   * }
   * }</pre>
   */
  public MemoryScope getScope() {
    ai.smritea.sdk._internal.autogen.model.MemoryScope scope = inner.getScope();
    return scope != null ? new MemoryScope(scope) : null;
  }

  /**
   * Returns the arbitrary key-value metadata, or null if not set. The autogen type stores metadata
   * as {@code Object}; this getter casts it to a typed map.
   */
  @SuppressWarnings("unchecked")
  public Map<String, Object> getMetadata() {
    Object raw = inner.getMetadata();
    if (raw instanceof Map) {
      return (Map<String, Object>) raw;
    }
    return null;
  }

  /**
   * Returns the start of the Validity window as Instant text, for example {@code
   * 2026-06-01T00:00:00Z}. The string is the server's text, unchanged.
   */
  public String getActiveFrom() {
    return inner.getActiveFrom();
  }

  /**
   * Returns the end of the Validity window as Instant text, for example {@code
   * 2026-06-01T00:00:00Z}. The string is the server's text, unchanged; null when unset.
   */
  public String getActiveTo() {
    return inner.getActiveTo();
  }

  /** Returns the ISO-8601 timestamp for creation time. */
  public String getCreatedAt() {
    return inner.getCreatedAt();
  }

  /** Returns the ISO-8601 timestamp for last update time. */
  public String getUpdatedAt() {
    return inner.getUpdatedAt();
  }

  /**
   * Builder for constructing {@link Memory} instances with named fields. Internally populates a
   * {@link MemoryResponse} and wraps it.
   */
  public static final class Builder {
    private final MemoryResponse delegate;
    private ai.smritea.sdk._internal.autogen.model.MemoryScope scope;

    private Builder(String id, String appId, String content, String createdAt, String updatedAt) {
      delegate = new MemoryResponse();
      delegate.setId(id);
      delegate.setAppId(appId);
      delegate.setContent(content);
      delegate.setCreatedAt(createdAt);
      delegate.setUpdatedAt(updatedAt);
    }

    private ai.smritea.sdk._internal.autogen.model.MemoryScope ensureScope() {
      if (scope == null) {
        scope = new ai.smritea.sdk._internal.autogen.model.MemoryScope();
      }
      return scope;
    }

    public Builder actorId(String actorId) {
      ensureScope().setActorId(actorId);
      return this;
    }

    public Builder actorType(String actorType) {
      ensureScope()
          .setActorType(
              ai.smritea.sdk._internal.autogen.model.MemoryScope.ActorTypeEnum.fromValue(
                  actorType));
      return this;
    }

    public Builder actorName(String actorName) {
      ensureScope().setActorName(actorName);
      return this;
    }

    public Builder metadata(Map<String, Object> metadata) {
      delegate.setMetadata(metadata);
      return this;
    }

    public Builder conversationId(String conversationId) {
      ensureScope().setConversationId(conversationId);
      return this;
    }

    public Builder activeFrom(String activeFrom) {
      delegate.setActiveFrom(activeFrom);
      return this;
    }

    public Builder activeTo(String activeTo) {
      delegate.setActiveTo(activeTo);
      return this;
    }

    /** Builds an immutable {@link Memory} instance. */
    public Memory build() {
      if (scope != null) {
        delegate.setScope(scope);
      }
      return new Memory(delegate);
    }
  }
}
