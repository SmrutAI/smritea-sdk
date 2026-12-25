package ai.smritea.sdk;

import ai.smritea.sdk._internal.autogen.ApiClient;
import ai.smritea.sdk._internal.autogen.ApiException;
import ai.smritea.sdk._internal.autogen.api.SdkDocumentApi;
import ai.smritea.sdk._internal.autogen.api.SdkIngestionJobApi;
import ai.smritea.sdk._internal.autogen.api.SdkMemoryApi;
import ai.smritea.sdk._internal.autogen.model.CreateMemoryRequest;
import ai.smritea.sdk._internal.autogen.model.DecayConfig;
import ai.smritea.sdk._internal.autogen.model.DocumentCreateRequest;
import ai.smritea.sdk._internal.autogen.model.DocumentCreateScope;
import ai.smritea.sdk._internal.autogen.model.IngestionJobHandle;
import ai.smritea.sdk._internal.autogen.model.MemoryCreateScope;
import ai.smritea.sdk._internal.autogen.model.MemoryFilterScope;
import ai.smritea.sdk._internal.autogen.model.MemoryMessageInput;
import ai.smritea.sdk._internal.autogen.model.MemoryResponse;
import ai.smritea.sdk._internal.autogen.model.PublicIngestionJobView;
import ai.smritea.sdk._internal.autogen.model.RelativeStandingConfig;
import ai.smritea.sdk._internal.autogen.model.RerankerType;
import ai.smritea.sdk._internal.autogen.model.SearchMemoriesResponse;
import ai.smritea.sdk._internal.autogen.model.SearchMemoryRequest;
import ai.smritea.sdk._internal.autogen.model.SearchMemoryResponse;
import ai.smritea.sdk._internal.autogen.model.SearchMethod;
import ai.smritea.sdk.errors.SmriteaBadRequestError;
import ai.smritea.sdk.errors.SmriteaConflictError;
import ai.smritea.sdk.errors.SmriteaDeserializationError;
import ai.smritea.sdk.errors.SmriteaError;
import ai.smritea.sdk.errors.SmriteaForbiddenError;
import ai.smritea.sdk.errors.SmriteaNotFoundError;
import ai.smritea.sdk.errors.SmriteaPaymentRequiredError;
import ai.smritea.sdk.errors.SmriteaTooManyRequestsError;
import ai.smritea.sdk.errors.SmriteaUnauthorizedError;
import ai.smritea.sdk.errors.SmriteaUnprocessableError;
import ai.smritea.sdk.model.AddOptions;
import ai.smritea.sdk.model.Decay;
import ai.smritea.sdk.model.Memory;
import ai.smritea.sdk.model.Message;
import ai.smritea.sdk.model.RelativeStanding;
import ai.smritea.sdk.model.SearchOptions;
import ai.smritea.sdk.model.SearchResult;
import ai.smritea.sdk.model.SearchScope;
import java.math.BigDecimal;
import java.net.http.HttpClient;
import java.time.Duration;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Objects;
import java.util.concurrent.ThreadLocalRandom;
import java.util.regex.Pattern;

/**
 * Entry point for all Smritea memory operations. Create one instance per application and reuse it
 * across calls. All methods are safe for concurrent use.
 *
 * <p>Timeout: when you do not pass an {@link HttpClient}, every HTTP exchange has a total budget of
 * {@link #DEFAULT_TIMEOUT}, from the moment the request is sent until the whole response body is
 * read. A call that exceeds it fails with a {@link SmriteaError} whose cause is a {@link
 * java.net.http.HttpTimeoutException}. A 429 retry starts a new exchange with a new budget, and the
 * wait between retries does not count. A client that you pass is used exactly as you configured it:
 * the SDK adds no timeout to it.
 */
public class SmriteaClient {

  /**
   * The total time of one HTTP exchange with the default HTTP client: 10 seconds, from the moment
   * the request is sent until the whole response body is read. It is also the connect timeout of
   * that client. It does not apply to an {@link HttpClient} that you pass to the constructor.
   */
  public static final Duration DEFAULT_TIMEOUT = Duration.ofSeconds(10);

  private static final String DEFAULT_BASE_URL = "https://api-us.smritea.ai";
  private static final int DEFAULT_MAX_RETRIES = 2;
  private static final double RETRY_CAP_SECONDS = 30.0;
  private static final com.fasterxml.jackson.databind.ObjectMapper OBJECT_MAPPER =
      new com.fasterxml.jackson.databind.ObjectMapper();
  private static final Pattern TRACE_ID_PATTERN = Pattern.compile("[A-Za-z0-9._:-]{8,100}");
  private static final String INVALID_TRACE_ID_MESSAGE =
      "trace_id must be 8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or hyphen";
  private static final String INVALID_MESSAGES_MESSAGE =
      "messages must be a non-empty list without null elements";
  private static final String INVALID_MESSAGES_CODE = "INVALID_MESSAGES";
  private static final int HTTP_BAD_REQUEST = 400;

  private final String appId;
  private final int maxRetries;
  private final SdkMemoryApi api;
  private final SdkDocumentApi documentApi;
  private final SdkIngestionJobApi ingestionJobApi;

  /**
   * Creates a new SmriteaClient with the default base URL and retry count.
   *
   * @param apiKey the API key for authentication
   * @param appId the application ID injected into every request
   */
  public SmriteaClient(String apiKey, String appId) {
    this(apiKey, appId, DEFAULT_BASE_URL, DEFAULT_MAX_RETRIES);
  }

  /**
   * Creates a new SmriteaClient with full configuration.
   *
   * @param apiKey the API key for authentication
   * @param appId the application ID injected into every request
   * @param baseUrl the API base URL (defaults to https://api-us.smritea.ai if null)
   * @param maxRetries maximum number of retries on 429 responses (minimum 0)
   */
  public SmriteaClient(String apiKey, String appId, String baseUrl, int maxRetries) {
    this(apiKey, appId, baseUrl, maxRetries, null);
  }

  /**
   * Creates a new SmriteaClient with full configuration and an optional Trace ID. When {@code
   * traceId} is set, it is sent as the {@code X-Trace-ID} header on every request.
   *
   * @param apiKey the API key for authentication
   * @param appId the application ID injected into every request
   * @param baseUrl the API base URL (defaults to https://api-us.smritea.ai if null)
   * @param maxRetries maximum number of retries on 429 responses (minimum 0)
   * @param traceId optional Trace ID (8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or
   *     hyphen), or null to send no header
   * @throws IllegalArgumentException if {@code traceId} is non-null and invalid
   */
  public SmriteaClient(
      String apiKey, String appId, String baseUrl, int maxRetries, String traceId) {
    this(apiKey, appId, baseUrl, maxRetries, traceId, null);
  }

  /**
   * Creates a new SmriteaClient that sends every request through the given HTTP client.
   *
   * @param apiKey the API key for authentication
   * @param appId the application ID injected into every request
   * @param baseUrl the API base URL (defaults to https://api-us.smritea.ai if null)
   * @param maxRetries maximum number of retries on 429 responses (minimum 0)
   * @param traceId optional Trace ID (8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or
   *     hyphen), or null to send no header
   * @param httpClient the HTTP client that sends every request (your own proxy, TLS, timeouts,
   *     executor or a wrapping client), or null for a new default client with a total timeout of
   *     {@link #DEFAULT_TIMEOUT} for each exchange; the SmriteaClient adds no timeout to your
   *     client and does not close it
   * @throws IllegalArgumentException if {@code traceId} is non-null and invalid
   */
  public SmriteaClient(
      String apiKey,
      String appId,
      String baseUrl,
      int maxRetries,
      String traceId,
      HttpClient httpClient) {
    this(apiKey, appId, baseUrl, maxRetries, traceId, httpClient, DEFAULT_TIMEOUT);
  }

  /**
   * Creates a SmriteaClient whose default HTTP client limits every exchange to {@code
   * defaultTimeout}. A caller-supplied {@code httpClient} is used as it is and {@code
   * defaultTimeout} does not apply to it.
   */
  SmriteaClient(
      String apiKey,
      String appId,
      String baseUrl,
      int maxRetries,
      String traceId,
      HttpClient httpClient,
      Duration defaultTimeout) {
    Objects.requireNonNull(apiKey, "apiKey must not be null");
    Objects.requireNonNull(appId, "appId must not be null");
    if (traceId != null && !TRACE_ID_PATTERN.matcher(traceId).matches()) {
      throw new IllegalArgumentException(INVALID_TRACE_ID_MESSAGE);
    }
    this.appId = appId;
    this.maxRetries = Math.max(0, maxRetries);

    // The autogen SdkMemoryApi already includes /api/v1 in every path (e.g.
    // /api/v1/sdk/memories). updateBaseUri() parses the full URL into separate scheme/host/port
    // fields so getBaseUri() returns the bare host. setBasePath() would only set the path
    // suffix
    // and getBaseUri() would produce a malformed URL with the full URL string as the path.
    String resolvedBaseUrl = baseUrl != null ? baseUrl : DEFAULT_BASE_URL;
    ApiClient apiClient = newApiClient(httpClient, defaultTimeout);
    apiClient.updateBaseUri(resolvedBaseUrl);
    apiClient.setRequestInterceptor(
        builder -> {
          builder.header("X-API-Key", apiKey);
          if (traceId != null) {
            builder.header("X-Trace-ID", traceId);
          }
        });
    this.api = new SdkMemoryApi(apiClient);
    this.documentApi = new SdkDocumentApi(apiClient);
    this.ingestionJobApi = new SdkIngestionJobApi(apiClient);
  }

  /**
   * Builds the generated API client. A given HTTP client is used exactly as it is. Without one, the
   * default client limits every exchange to {@code defaultTimeout}.
   */
  static ApiClient newApiClient(HttpClient httpClient, Duration defaultTimeout) {
    HttpClient client =
        httpClient != null ? httpClient : TimeoutHttpClient.newDefault(defaultTimeout);
    return new ApiClient(
        new ProvidedHttpClientBuilder(client), ApiClient.createDefaultObjectMapper(), null);
  }

  /**
   * Adds a document with the given content. The server answers 202 and extracts the memories in the
   * background. A new document makes its own ingestion job, so the job ID is not a document ID. A
   * duplicate create makes no job: it returns the handle of the latest job of that document. A
   * duplicate of a document with no job fails with {@link SmriteaConflictError}, code {@code
   * DUPLICATE_DOCUMENT}.
   *
   * @param content the document text
   * @param opts optional parameters: document identifier, metadata and relative standing
   * @return the handle of the job: its ID and status, which is {@code queued} for a new document
   * @throws SmriteaConflictError when the document is a duplicate that has no job
   * @throws SmriteaError on any other API error
   */
  public IngestionJobHandle add(String content, AddOptions opts) {
    DocumentCreateRequest request = new DocumentCreateRequest();
    request.setContent(content);

    if (opts != null) {
      if (opts.getDocumentIdentifier() != null) {
        request.setScope(
            new DocumentCreateScope().documentIdentifier(opts.getDocumentIdentifier()));
      }
      if (opts.getMetadata() != null) {
        request.setMetadata(opts.getMetadata());
      }
      if (opts.getRelativeStanding() != null) {
        request.setRelativeStanding(toAutogen(opts.getRelativeStanding()));
      }
    }

    return executeWithRetry(
        () -> {
          try {
            IngestionJobHandle resp = documentApi.sdkCreateDocument(appId, request);
            if (resp == null) {
              throw new SmriteaDeserializationError(
                  "server returned null body for add() — expected an IngestionJobHandle"
                      + " object");
            }
            return resp;
          } catch (ApiException e) {
            throw mapError(e);
          }
        });
  }

  /**
   * Adds a conversation: an ordered, non-empty list of messages from one or more speakers. The
   * server answers 202 and extracts the memories in the background. A new document makes its own
   * job. A duplicate create makes no job: it returns the handle of the latest job of that document.
   * A duplicate of a document with no job fails with {@link SmriteaConflictError}, code {@code
   * DUPLICATE_DOCUMENT}.
   *
   * @param messages the messages of the conversation; must not be null, empty or contain null
   * @param opts optional parameters: document identifier, metadata and relative standing
   * @return the handle of the job: its ID and status, which is {@code queued} for a new document
   * @throws SmriteaConflictError when the document is a duplicate that has no job
   * @throws SmriteaBadRequestError when {@code messages} is null, empty or contains null, before
   *     any request is sent
   * @throws IllegalArgumentException when a message has an actor type that is not {@code "user"},
   *     {@code "agent"} or {@code "system"}, before any request is sent
   * @throws SmriteaError on any API error
   */
  public IngestionJobHandle addConversation(List<Message> messages, AddOptions opts) {
    if (messages == null || messages.isEmpty()) {
      throw invalidMessages();
    }
    CreateMemoryRequest request = new CreateMemoryRequest();
    for (int i = 0; i < messages.size(); i++) {
      Message message = messages.get(i);
      if (message == null) {
        throw invalidMessages();
      }
      request.addMessagesItem(toAutogen(message));
    }

    if (opts != null) {
      if (opts.getDocumentIdentifier() != null) {
        request.setScope(new MemoryCreateScope().documentIdentifier(opts.getDocumentIdentifier()));
      }
      if (opts.getMetadata() != null) {
        request.setMetadata(opts.getMetadata());
      }
      if (opts.getRelativeStanding() != null) {
        request.setRelativeStanding(toAutogen(opts.getRelativeStanding()));
      }
    }

    return executeWithRetry(
        () -> {
          try {
            IngestionJobHandle resp = api.createMemory(appId, request);
            if (resp == null) {
              throw new SmriteaDeserializationError(
                  "server returned null body for addConversation() — expected an"
                      + " IngestionJobHandle object");
            }
            return resp;
          } catch (ApiException e) {
            throw mapError(e);
          }
        });
  }

  private static SmriteaBadRequestError invalidMessages() {
    return new SmriteaBadRequestError(
        INVALID_MESSAGES_MESSAGE, HTTP_BAD_REQUEST, INVALID_MESSAGES_CODE, false);
  }

  private static MemoryMessageInput toAutogen(Message message) {
    MemoryMessageInput input = new MemoryMessageInput();
    input.setActorId(message.getActorId());
    input.setActorType(MemoryMessageInput.ActorTypeEnum.fromValue(message.getActorType()));
    input.setContent(message.getContent());
    if (message.getActorName() != null) {
      input.setActorName(message.getActorName());
    }
    if (message.getEventOccurredAt() != null) {
      input.setEventOccurredAt(message.getEventOccurredAt());
    }
    return input;
  }

  private static RelativeStandingConfig toAutogen(RelativeStanding rs) {
    RelativeStandingConfig autogenRs = new RelativeStandingConfig();
    if (rs.getImportance() != null) {
      autogenRs.setImportance(BigDecimal.valueOf(rs.getImportance()));
    }
    if (rs.getDecay() != null) {
      autogenRs.setDecay(toAutogen(rs.getDecay()));
    }
    return autogenRs;
  }

  private static DecayConfig toAutogen(Decay decay) {
    DecayConfig autogenDecay = new DecayConfig();
    autogenDecay.setFunction(DecayConfig.FunctionEnum.fromValue(decay.getFunction()));
    if (decay.getRatePerDay() != null) {
      autogenDecay.setRatePerDay(BigDecimal.valueOf(decay.getRatePerDay()));
    }
    if (decay.getScaleDays() != null) {
      autogenDecay.setScaleDays(BigDecimal.valueOf(decay.getScaleDays()));
    }
    if (decay.getZeroAfterDays() != null) {
      autogenDecay.setZeroAfterDays(BigDecimal.valueOf(decay.getZeroAfterDays()));
    }
    return autogenDecay;
  }

  private static MemoryFilterScope toAutogen(SearchScope scope) {
    MemoryFilterScope autogenScope = new MemoryFilterScope();
    if (scope.getDocumentId() != null) {
      autogenScope.setDocumentId(scope.getDocumentId());
    }
    if (scope.getSourceType() != null) {
      autogenScope.setSourceType(MemoryFilterScope.SourceTypeEnum.fromValue(scope.getSourceType()));
    }
    return autogenScope;
  }

  /**
   * Retrieves memories ranked by relevance to the given query. Returns an empty (non-null) list
   * when no memories match.
   *
   * @param query the search query text
   * @param opts optional parameters controlling actor scoping, result count, graph depth, etc.
   * @return a list of SearchResult instances, never null
   * @throws SmriteaError on any API error
   */
  public List<SearchResult> search(String query, SearchOptions opts) {
    SearchMemoryRequest request = new SearchMemoryRequest();
    request.setQuery(query);

    if (opts != null) {
      if (opts.getSpeakerActorId() != null) {
        request.setSpeakerActorId(opts.getSpeakerActorId());
      }
      if (opts.getScope() != null) {
        request.setScope(toAutogen(opts.getScope()));
      }
      if (opts.getLimit() != null) {
        request.setLimit(opts.getLimit());
      }
      if (opts.getGraphDepth() != null) {
        request.setGraphDepth(opts.getGraphDepth());
      }
      if (opts.getFromTime() != null) {
        request.setFromTime(opts.getFromTime());
      }
      if (opts.getToTime() != null) {
        request.setToTime(opts.getToTime());
      }
      if (opts.getValidAt() != null) {
        request.setValidAt(opts.getValidAt());
      }
      if (opts.getMethod() != null) {
        request.setMethod(SearchMethod.fromValue(opts.getMethod()));
      }
      if (opts.getRerankerType() != null) {
        request.setRerankerType(RerankerType.fromValue(opts.getRerankerType()));
      }
      if (opts.getMetadataFilter() != null) {
        request.setMetadataFilter(opts.getMetadataFilter());
      }
    }

    return executeWithRetry(
        () -> {
          try {
            SearchMemoriesResponse resp = api.searchMemories(appId, request);
            List<SearchMemoryResponse> memories = resp.getMemories();
            if (memories == null || memories.isEmpty()) {
              return Collections.emptyList();
            }
            List<SearchResult> results = new ArrayList<>(memories.size());
            for (int i = 0; i < memories.size(); i++) {
              results.add(new SearchResult(memories.get(i)));
            }
            return results;
          } catch (ApiException e) {
            throw mapError(e);
          }
        });
  }

  /**
   * Fetches a single memory by its ID.
   *
   * @param memoryId the memory ID to retrieve
   * @return the Memory
   * @throws SmriteaNotFoundError when the memory does not exist
   * @throws SmriteaError on any other API error
   */
  public Memory get(String memoryId) {
    return executeWithRetry(
        () -> {
          try {
            MemoryResponse resp = api.getMemory(appId, memoryId);
            if (resp == null) {
              throw new SmriteaDeserializationError(
                  "server returned null body for get() — expected a MemoryResponse object");
            }
            return new Memory(resp);
          } catch (ApiException e) {
            throw mapError(e);
          }
        });
  }

  /**
   * Reads the state of one ingestion job. The call does not wait: it returns the job as the server
   * holds it now. To get the result, call it again until the status is {@code completed} or {@code
   * failed}. It serves the jobs of {@link #add} and {@link #addConversation} alike.
   *
   * @param jobId the job ID that {@link #add} or {@link #addConversation} returned
   * @return the job view: status, and when the job has ended, the result or the error
   * @throws SmriteaNotFoundError when the job does not exist
   * @throws SmriteaError on any other API error
   */
  public PublicIngestionJobView getIngestionJob(String jobId) {
    return executeWithRetry(
        () -> {
          try {
            PublicIngestionJobView resp = ingestionJobApi.getIngestionJob(appId, jobId);
            if (resp == null) {
              throw new SmriteaDeserializationError(
                  "server returned null body for getIngestionJob() — expected a"
                      + " PublicIngestionJobView object");
            }
            return resp;
          } catch (ApiException e) {
            throw mapError(e);
          }
        });
  }

  /**
   * Permanently removes a memory by its ID.
   *
   * @param memoryId the memory ID to delete
   * @throws SmriteaNotFoundError when the memory does not exist
   * @throws SmriteaError on any other API error
   */
  public void delete(String memoryId) {
    executeWithRetry(
        () -> {
          try {
            api.deleteMemory(appId, memoryId);
            return null;
          } catch (ApiException e) {
            throw mapError(e);
          }
        });
  }

  /**
   * Not yet implemented. The list memories endpoint is pending server-side implementation. This
   * method is provided for forward compatibility.
   *
   * @return never returns normally
   * @throws UnsupportedOperationException always
   */
  public List<Memory> getAll() {
    throw new UnsupportedOperationException(
        "getAll() is not yet available. The list memories endpoint is pending server-side"
            + " implementation.");
  }

  // ---------------------------------------------------------------------------
  // Retry logic
  // ---------------------------------------------------------------------------

  @FunctionalInterface
  private interface SupplierWithException<T> {
    T get() throws Exception;
  }

  /**
   * Executes the supplier with retry on 429 (rate limit) errors. Other errors bubble up
   * immediately. Matches the Go withRetry implementation exactly.
   */
  private <T> T executeWithRetry(SupplierWithException<T> fn) {
    for (int attempt = 0; attempt <= maxRetries; attempt++) {
      try {
        return fn.get();
      } catch (SmriteaTooManyRequestsError e) {
        if (attempt < maxRetries) {
          double delay = retryDelay(attempt, e.getRetryAfter());
          try {
            Thread.sleep((long) (delay * 1000));
          } catch (InterruptedException ie) {
            Thread.currentThread().interrupt();
            throw new SmriteaError("Request interrupted during retry", null);
          }
          continue;
        }
        throw e;
      } catch (SmriteaError e) {
        throw e;
      } catch (Exception e) {
        throw new SmriteaError(e.getMessage(), null);
      }
    }
    // Unreachable: the loop always returns on success or throws on non-retriable errors.
    // On the final attempt, SmriteaTooManyRequestsError is rethrown directly.
    // This satisfies the Java compiler's requirement for a return/throw after the loop.
    throw new SmriteaError("max retries exceeded", null);
  }

  /**
   * Computes sleep duration before the next retry attempt. When retryAfter is provided by the
   * server, 90% of that value is used (to account for clock skew) capped at RETRY_CAP_SECONDS.
   * Otherwise exponential backoff with jitter in [0.75, 1.25] is applied.
   */
  private double retryDelay(int attempt, Integer retryAfter) {
    if (retryAfter != null && retryAfter > 0) {
      return Math.min(retryAfter * 0.9, RETRY_CAP_SECONDS);
    }
    double base = Math.min(Math.pow(2, attempt), RETRY_CAP_SECONDS);
    double jitter = base * (0.75 + 0.5 * ThreadLocalRandom.current().nextDouble());
    return Math.min(jitter, RETRY_CAP_SECONDS);
  }

  // ---------------------------------------------------------------------------
  // Error mapping
  // ---------------------------------------------------------------------------

  /**
   * Extracts the Retry-After header value from an {@link ApiException}.
   *
   * @return the header value, or null if not present
   */
  private String getRetryAfterHeader(ApiException e) {
    if (e.getResponseHeaders() == null) {
      return null;
    }
    return e.getResponseHeaders().firstValue("Retry-After").orElse(null);
  }

  /**
   * Extracts the X-Request-ID response header value from an {@link ApiException}. Header names are
   * matched case-insensitively by {@code HttpHeaders}.
   *
   * @return the non-empty header value, or null if not present
   */
  private String getRequestIdHeader(ApiException e) {
    if (e.getResponseHeaders() == null) {
      return null;
    }
    return e.getResponseHeaders().firstValue("X-Request-ID").filter(v -> !v.isEmpty()).orElse(null);
  }

  /**
   * Parses a Retry-After header string into an Integer (seconds).
   *
   * @return the parsed value, or null if unparseable
   */
  private Integer parseRetryAfter(String header) {
    if (header == null || header.isEmpty()) {
      return null;
    }
    try {
      return Integer.parseInt(header);
    } catch (NumberFormatException e) {
      return null;
    }
  }

  /**
   * Converts an {@link ApiException} into the appropriate typed SDK error. Matches the Go mapError
   * function exactly.
   */
  private SmriteaError mapError(ApiException e) {
    int httpStatus = e.getCode();
    if (httpStatus == 0 && e.getResponseBody() == null && e.getCause() != null) {
      // No HTTP response: the exchange failed in transport (for example a timeout).
      Throwable cause = e.getCause();
      String detail = cause.getMessage() != null ? cause.getMessage() : cause.toString();
      SmriteaError error = new SmriteaError("request failed: " + detail, httpStatus);
      error.initCause(cause);
      return error;
    }
    ExtractedErrorFields fields = extractErrorFieldsWithBody(e.getResponseBody());
    String message = fields.message;
    String code = fields.errorCode;
    Object body = fields.body;
    String requestId = fields.requestId != null ? fields.requestId : getRequestIdHeader(e);
    boolean retryable = fields.retryable || httpStatus == 429;
    switch (httpStatus) {
      case 400:
        return new SmriteaBadRequestError(message, httpStatus, code, retryable, body, requestId);
      case 401:
        return new SmriteaUnauthorizedError(message, httpStatus, code, retryable, body, requestId);
      case 402:
        return new SmriteaPaymentRequiredError(
            message, httpStatus, code, retryable, body, requestId);
      case 403:
        return new SmriteaForbiddenError(message, httpStatus, code, retryable, body, requestId);
      case 404:
        return new SmriteaNotFoundError(message, httpStatus, code, retryable, body, requestId);
      case 409:
        return new SmriteaConflictError(message, httpStatus, code, retryable, body, requestId);
      case 422:
        return new SmriteaUnprocessableError(message, httpStatus, code, retryable, body, requestId);
      case 429:
        Integer retryAfter = parseRetryAfter(getRetryAfterHeader(e));
        return new SmriteaTooManyRequestsError(
            message, httpStatus, retryAfter, code, retryable, body, requestId);
      default:
        return new SmriteaError(message, httpStatus, code, retryable, body, requestId);
    }
  }

  /** Helper class to hold extracted error fields plus the parsed body. */
  private static class ExtractedErrorFields {
    final String message;
    final String errorCode;
    final boolean retryable;
    final Object body;
    final String requestId;

    ExtractedErrorFields(
        String message, String errorCode, boolean retryable, Object body, String requestId) {
      this.message = message;
      this.errorCode = errorCode;
      this.retryable = retryable;
      this.body = body;
      this.requestId = requestId;
    }
  }

  /**
   * Parses the JSON response body once and extracts the human-readable {@code "message"}, the
   * machine-readable {@code "code"}, and the optional boolean {@code "retryable"} field from the
   * server's error payload, along with the full parsed body. Falls back to "Unknown error" /
   * "INTERNAL_ERROR" / {@code false} if the body is absent, unparseable, or missing the expected
   * fields. Never returns the raw response body as the message.
   *
   * @param body the raw JSON response body, possibly null
   * @return ExtractedErrorFields with message, errorCode, retryable, and parsed body (or null if
   *     parsing fails)
   */
  private ExtractedErrorFields extractErrorFieldsWithBody(String body) {
    if (body == null || body.isEmpty()) {
      return new ExtractedErrorFields("Unknown error", "INTERNAL_ERROR", false, null, null);
    }

    try {
      Object parsedBody = OBJECT_MAPPER.readValue(body, Object.class);
      com.fasterxml.jackson.databind.JsonNode json = OBJECT_MAPPER.readTree(body);

      String message = "Unknown error";
      if (json != null && json.has("message")) {
        com.fasterxml.jackson.databind.JsonNode messageNode = json.get("message");
        if (messageNode != null && !messageNode.isNull()) {
          String extracted = messageNode.asText();
          if (extracted != null && !extracted.isEmpty()) {
            message = extracted;
          }
        }
      }

      String errorCode = "INTERNAL_ERROR";
      if (json != null && json.has("code")) {
        com.fasterxml.jackson.databind.JsonNode codeNode = json.get("code");
        if (codeNode != null && !codeNode.isNull()) {
          String extracted = codeNode.asText();
          if (extracted != null && !extracted.isEmpty()) {
            errorCode = extracted;
          }
        }
      }

      boolean retryable = false;
      if (json != null && json.has("retryable")) {
        com.fasterxml.jackson.databind.JsonNode retryableNode = json.get("retryable");
        if (retryableNode != null && retryableNode.isBoolean()) {
          retryable = retryableNode.asBoolean();
        }
      }

      String requestId = null;
      if (json != null && json.has("request_id")) {
        com.fasterxml.jackson.databind.JsonNode requestIdNode = json.get("request_id");
        if (requestIdNode != null && requestIdNode.isTextual()) {
          String extracted = requestIdNode.asText();
          if (!extracted.isEmpty()) {
            requestId = extracted;
          }
        }
      }

      return new ExtractedErrorFields(message, errorCode, retryable, parsedBody, requestId);
    } catch (Exception e) {
      // JSON parsing failed — body is not valid JSON
      return new ExtractedErrorFields("Unknown error", "INTERNAL_ERROR", false, null, null);
    }
  }

  /**
   * Parses the JSON response body once and extracts both the human-readable {@code "message"} and
   * machine-readable {@code "code"} fields from the server's error payload. Falls back to {@code
   * {"Unknown error", "INTERNAL_ERROR"}} if the body is absent, unparseable, or missing the
   * expected fields. Never returns the raw response body as the message.
   *
   * @param body the raw JSON response body, possibly null
   * @return a two-element array: {@code [message, errorCode]}
   */
  private String[] extractErrorFields(String body) {
    ExtractedErrorFields fields = extractErrorFieldsWithBody(body);
    return new String[] {fields.message, fields.errorCode};
  }
}
