package ai.smritea.sdk.model;

import ai.smritea.sdk._internal.autogen.model.DocumentCreateResponse;
import ai.smritea.sdk._internal.autogen.model.DocumentView;

/**
 * Response from {@link ai.smritea.sdk.SmriteaClient#add}. Contains the stored document.
 *
 * <pre>{@code
 * DocumentCreationResult result = client.add("Alice works at Acme", null);
 * System.out.println(result.getDocument().getDocumentId());
 * }</pre>
 */
public final class DocumentCreationResult {
  private final DocumentCreateResponse inner;

  /**
   * Creates a DocumentCreationResult from the auto-generated response type. Called by SmriteaClient
   * after deserializing the server response. External callers should not use this constructor
   * directly (the autogen type is an internal implementation detail).
   *
   * @param inner the autogen response object
   */
  public DocumentCreationResult(DocumentCreateResponse inner) {
    this.inner = inner;
  }

  /**
   * Returns the stored document: {@code documentId}, {@code documentIdentifier}, {@code kind},
   * {@code state}, {@code contentOmitted} and {@code storageUrl}. Null if the server did not return
   * it.
   */
  public DocumentView getDocument() {
    return inner.getDocument();
  }
}
