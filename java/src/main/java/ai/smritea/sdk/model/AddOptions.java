package ai.smritea.sdk.model;

import java.util.Map;

/**
 * Builder-style options for {@link ai.smritea.sdk.SmriteaClient#add} and {@link
 * ai.smritea.sdk.SmriteaClient#addConversation}. All fields are optional.
 *
 * <p>Usage example:
 *
 * <pre>{@code
 * new AddOptions()
 *     .withDocumentIdentifier("handbook-v2")
 *     .withMetadata(Map.of("key", "value"));
 * }</pre>
 */
public final class AddOptions {
  private String documentIdentifier;
  private Map<String, Object> metadata;
  private RelativeStanding relativeStanding;

  /** Creates a new AddOptions with all fields unset. */
  public AddOptions() {}

  /**
   * Sets your own identifier for the document (or conversation) that the memories belong to. Sent
   * only when set.
   *
   * @param documentIdentifier the document identifier
   * @return this instance for chaining
   */
  public AddOptions withDocumentIdentifier(String documentIdentifier) {
    this.documentIdentifier = documentIdentifier;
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
   * Sets importance and temporal decay configuration for the memories.
   *
   * @param relativeStanding the relative standing configuration
   * @return this instance for chaining
   */
  public AddOptions withRelativeStanding(RelativeStanding relativeStanding) {
    this.relativeStanding = relativeStanding;
    return this;
  }

  /** Returns the document identifier. */
  public String getDocumentIdentifier() {
    return documentIdentifier;
  }

  /** Returns the metadata map. */
  public Map<String, Object> getMetadata() {
    return metadata;
  }

  /** Returns the relative standing configuration. */
  public RelativeStanding getRelativeStanding() {
    return relativeStanding;
  }
}
