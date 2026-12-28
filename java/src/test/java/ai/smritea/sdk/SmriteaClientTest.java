package ai.smritea.sdk;

import static com.github.tomakehurst.wiremock.client.WireMock.*;
import static org.junit.jupiter.api.Assertions.*;

import ai.smritea.sdk._internal.autogen.model.IngestionJobHandle;
import ai.smritea.sdk._internal.autogen.model.IngestionJobStatus;
import ai.smritea.sdk._internal.autogen.model.PublicIngestionJobView;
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
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.github.tomakehurst.wiremock.client.ResponseDefinitionBuilder;
import com.github.tomakehurst.wiremock.junit5.WireMockRuntimeInfo;
import com.github.tomakehurst.wiremock.junit5.WireMockTest;
import com.github.tomakehurst.wiremock.verification.LoggedRequest;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.Map;
import java.util.function.Consumer;
import java.util.stream.Stream;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.Arguments;
import org.junit.jupiter.params.provider.EnumSource;
import org.junit.jupiter.params.provider.MethodSource;

@WireMockTest
class SmriteaClientTest {

  // ---------------------------------------------------------------------------
  // Test response helpers — build from autogen types so field names stay in sync
  // ---------------------------------------------------------------------------

  private static final ObjectMapper MAPPER = new ObjectMapper();

  /** The body the server sends with 202 for an accepted ingestion job. */
  private static String jobHandleJson(String jobId, IngestionJobStatus status) {
    IngestionJobHandle resp = new IngestionJobHandle().jobId(jobId).status(status);
    try {
      return MAPPER.writeValueAsString(resp);
    } catch (Exception e) {
      throw new RuntimeException("jobHandleJson failed", e);
    }
  }

  private static String queuedJobJson(String jobId) {
    return jobHandleJson(jobId, IngestionJobStatus.IngestionJobStatusQueued);
  }

  /** A 202 Accepted response with the given JSON body. */
  private static ResponseDefinitionBuilder accepted(String body) {
    return aResponse()
        .withStatus(202)
        .withHeader("Content-Type", "application/json")
        .withBody(body);
  }

  private SmriteaClient clientFor(WireMockRuntimeInfo wm) {
    return new SmriteaClient("test-key", "app-test", wm.getHttpBaseUrl(), 2);
  }

  private static final String DOCUMENTS_PATH = "/api/v1/sdk/documents";
  private static final String MEMORIES_PATH = "/api/v1/sdk/memories";
  private static final String SEARCH_PATH = "/api/v1/sdk/memories/search";

  private static final List<Message> ONE_MESSAGE =
      List.of(Message.builder("alice", "user", "hello").build());

  /** The body of the only request that WireMock received on the path, parsed. */
  private static JsonNode sentBody(String path) throws Exception {
    List<LoggedRequest> requests = findAll(postRequestedFor(urlEqualTo(path)));
    assertEquals(1, requests.size(), "requests sent to " + path);
    return MAPPER.readTree(requests.get(0).getBodyAsString());
  }

  /** One of the two add operations, so that the shared contract is asserted for both. */
  private static final class AddOperation {
    private final String name;
    private final String path;
    private final String okBody;
    private final Consumer<SmriteaClient> call;

    AddOperation(String name, String path, String okBody, Consumer<SmriteaClient> call) {
      this.name = name;
      this.path = path;
      this.okBody = okBody;
      this.call = call;
    }

    @Override
    public String toString() {
      return name;
    }
  }

  private static List<AddOperation> addOperations() {
    return List.of(
        new AddOperation("add", DOCUMENTS_PATH, queuedJobJson("job-doc-ok"), c -> c.add("x", null)),
        new AddOperation(
            "addConversation",
            MEMORIES_PATH,
            queuedJobJson("job-mem-ok"),
            c -> c.addConversation(ONE_MESSAGE, null)));
  }

  static Stream<AddOperation> addOperationStream() {
    return addOperations().stream();
  }

  // -----------------------------------------------------------------------
  // Add (document)
  // -----------------------------------------------------------------------

  // Tests add(): a 202 body with a job id and a status is exposed as the job id and the status.
  @Test
  void testAdd_Success(WireMockRuntimeInfo wm) {
    stubFor(post(DOCUMENTS_PATH).willReturn(accepted(queuedJobJson("job-1"))));

    IngestionJobHandle result = clientFor(wm).add("hello world", null);

    assertNotNull(result, "add must return a result for a 202 response");
    assertEquals("job-1", result.getJobId(), "job id of the 202 body");
    assertEquals(
        IngestionJobStatus.IngestionJobStatusQueued, result.getStatus(), "status of the 202 body");
  }

  // Tests add(): an empty 202 body gives a result with no job id and no status.
  @Test
  void testAdd_NoJobHandleFieldsInResponse(WireMockRuntimeInfo wm) {
    stubFor(post(DOCUMENTS_PATH).willReturn(accepted("{}")));

    IngestionJobHandle result = clientFor(wm).add("hello", null);

    assertNull(result.getJobId(), "job id must be null when the body omits it");
    assertNull(result.getStatus(), "status must be null when the body omits it");
  }

  private static Stream<Arguments> addRequestCases() {
    return Stream.of(
        Arguments.of("no options", null, "{\"content\":\"hello\"}"),
        Arguments.of("empty options", new AddOptions(), "{\"content\":\"hello\"}"),
        Arguments.of(
            "document identifier",
            new AddOptions().withDocumentIdentifier("handbook-v2"),
            "{\"content\":\"hello\",\"scope\":{\"document_identifier\":\"handbook-v2\"}}"),
        Arguments.of(
            "metadata",
            new AddOptions().withMetadata(Map.of("team", "core", "level", 3)),
            "{\"content\":\"hello\",\"metadata\":{\"team\":\"core\",\"level\":3}}"),
        Arguments.of(
            "importance only",
            new AddOptions().withRelativeStanding(new RelativeStanding().withImportance(0.5f)),
            "{\"content\":\"hello\",\"relative_standing\":{\"importance\":0.5}}"),
        Arguments.of(
            "decay none",
            new AddOptions().withRelativeStanding(new RelativeStanding().withDecay(Decay.none())),
            "{\"content\":\"hello\",\"relative_standing\":{\"decay\":{\"function\":\"none\"}}}"),
        Arguments.of(
            "decay exponential",
            new AddOptions()
                .withRelativeStanding(new RelativeStanding().withDecay(Decay.exponential(0.05))),
            "{\"content\":\"hello\",\"relative_standing\":{\"decay\":"
                + "{\"function\":\"exponential\",\"rate_per_day\":0.05}}}"),
        Arguments.of(
            "decay linear",
            new AddOptions()
                .withRelativeStanding(new RelativeStanding().withDecay(Decay.linear(30.0))),
            "{\"content\":\"hello\",\"relative_standing\":{\"decay\":"
                + "{\"function\":\"linear\",\"zero_after_days\":30.0}}}"),
        Arguments.of(
            "decay gaussian",
            new AddOptions()
                .withRelativeStanding(new RelativeStanding().withDecay(Decay.gaussian(7.5))),
            "{\"content\":\"hello\",\"relative_standing\":{\"decay\":"
                + "{\"function\":\"gaussian\",\"scale_days\":7.5}}}"),
        Arguments.of(
            "everything",
            new AddOptions()
                .withDocumentIdentifier("handbook-v2")
                .withMetadata(Map.of("team", "core"))
                .withRelativeStanding(
                    new RelativeStanding().withImportance(0.5f).withDecay(Decay.exponential(0.25))),
            "{\"content\":\"hello\",\"scope\":{\"document_identifier\":\"handbook-v2\"},"
                + "\"metadata\":{\"team\":\"core\"},\"relative_standing\":{\"importance\":0.5,"
                + "\"decay\":{\"function\":\"exponential\",\"rate_per_day\":0.25}}}"));
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("addRequestCases")
  void testAdd_SendsRequest(String name, AddOptions opts, String wantBody, WireMockRuntimeInfo wm)
      throws Exception {
    stubFor(post(DOCUMENTS_PATH).willReturn(accepted(queuedJobJson("job-1"))));

    clientFor(wm).add("hello", opts);

    assertEquals(MAPPER.readTree(wantBody), sentBody(DOCUMENTS_PATH), name);
  }

  @Test
  void testAdd_RejectsUnknownDecayFunctionBeforeNetwork(WireMockRuntimeInfo wm) {
    assertThrows(
        IllegalArgumentException.class,
        () ->
            clientFor(wm)
                .add(
                    "hello",
                    new AddOptions()
                        .withRelativeStanding(
                            new RelativeStanding()
                                .withDecay(new Decay("sine", null, null, null)))));

    verify(0, anyRequestedFor(anyUrl()));
  }

  // -----------------------------------------------------------------------
  // Add conversation
  // -----------------------------------------------------------------------

  // Tests addConversation(): a 202 body with a job id and a status is exposed unchanged.
  @Test
  void testAddConversation_Success(WireMockRuntimeInfo wm) {
    stubFor(post(MEMORIES_PATH).willReturn(accepted(queuedJobJson("job-1"))));

    IngestionJobHandle result = clientFor(wm).addConversation(ONE_MESSAGE, null);

    assertNotNull(result, "addConversation must return a result for a 202 response");
    assertEquals("job-1", result.getJobId(), "job id of the 202 body");
    assertEquals(
        IngestionJobStatus.IngestionJobStatusQueued, result.getStatus(), "status of the 202 body");
  }

  private static Stream<Arguments> addConversationRequestCases() {
    return Stream.of(
        Arguments.of(
            "one message",
            ONE_MESSAGE,
            null,
            "{\"messages\":[{\"actor_id\":\"alice\",\"actor_type\":\"user\","
                + "\"content\":\"hello\"}]}"),
        Arguments.of(
            "several messages with every actor type, names and event times",
            List.of(
                Message.builder("alice", "user", "I am vegetarian")
                    .actorName("Alice")
                    .eventOccurredAt("2024-05-01T10:00:00Z")
                    .build(),
                Message.builder("bot-1", "agent", "Noted").build(),
                Message.builder("sys", "system", "Session started")
                    .eventOccurredAt("2024-05-01T09:59:00Z")
                    .build()),
            null,
            "{\"messages\":["
                + "{\"actor_id\":\"alice\",\"actor_type\":\"user\",\"actor_name\":\"Alice\","
                + "\"content\":\"I am vegetarian\",\"event_occurred_at\":\"2024-05-01T10:00:00Z\"},"
                + "{\"actor_id\":\"bot-1\",\"actor_type\":\"agent\",\"content\":\"Noted\"},"
                + "{\"actor_id\":\"sys\",\"actor_type\":\"system\","
                + "\"content\":\"Session started\","
                + "\"event_occurred_at\":\"2024-05-01T09:59:00Z\"}]}"),
        Arguments.of(
            "empty options",
            ONE_MESSAGE,
            new AddOptions(),
            "{\"messages\":[{\"actor_id\":\"alice\",\"actor_type\":\"user\","
                + "\"content\":\"hello\"}]}"),
        Arguments.of(
            "document identifier",
            ONE_MESSAGE,
            new AddOptions().withDocumentIdentifier("conv-1"),
            "{\"messages\":[{\"actor_id\":\"alice\",\"actor_type\":\"user\","
                + "\"content\":\"hello\"}],\"scope\":{\"document_identifier\":\"conv-1\"}}"),
        Arguments.of(
            "metadata and relative standing",
            ONE_MESSAGE,
            new AddOptions()
                .withMetadata(Map.of("team", "core"))
                .withRelativeStanding(
                    new RelativeStanding().withImportance(0.5f).withDecay(Decay.gaussian(7.5))),
            "{\"messages\":[{\"actor_id\":\"alice\",\"actor_type\":\"user\","
                + "\"content\":\"hello\"}],\"metadata\":{\"team\":\"core\"},"
                + "\"relative_standing\":{\"importance\":0.5,"
                + "\"decay\":{\"function\":\"gaussian\",\"scale_days\":7.5}}}"));
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("addConversationRequestCases")
  void testAddConversation_SendsRequest(
      String name, List<Message> messages, AddOptions opts, String wantBody, WireMockRuntimeInfo wm)
      throws Exception {
    stubFor(post(MEMORIES_PATH).willReturn(accepted(queuedJobJson("job-1"))));

    clientFor(wm).addConversation(messages, opts);

    assertEquals(MAPPER.readTree(wantBody), sentBody(MEMORIES_PATH), name);
  }

  private static Stream<Arguments> invalidMessagesCases() {
    return Stream.of(
        Arguments.of("null list", null),
        Arguments.of("empty list", List.of()),
        Arguments.of("list with a null element", Arrays.asList(ONE_MESSAGE.get(0), null)));
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("invalidMessagesCases")
  void testAddConversation_RejectsInvalidMessagesBeforeNetwork(
      String name, List<Message> messages, WireMockRuntimeInfo wm) {
    SmriteaBadRequestError err =
        assertThrows(
            SmriteaBadRequestError.class,
            () -> clientFor(wm).addConversation(messages, null),
            name);

    assertEquals(400, err.getHttpStatus(), name);
    assertEquals("INVALID_MESSAGES", err.getCode(), name);
    assertFalse(err.isRetryable(), name);
    verify(0, anyRequestedFor(anyUrl()));
  }

  @Test
  void testAddConversation_RejectsUnknownActorTypeBeforeNetwork(WireMockRuntimeInfo wm) {
    List<Message> messages = List.of(Message.builder("alice", "human", "hello").build());

    assertThrows(
        IllegalArgumentException.class, () -> clientFor(wm).addConversation(messages, null));

    verify(0, anyRequestedFor(anyUrl()));
  }

  @Test
  void testMessage_BuilderRequiresRequiredFields() {
    assertThrows(NullPointerException.class, () -> Message.builder(null, "user", "hello"));
    assertThrows(NullPointerException.class, () -> Message.builder("alice", null, "hello"));
    assertThrows(NullPointerException.class, () -> Message.builder("alice", "user", null));
  }

  // -----------------------------------------------------------------------
  // Headers of both add operations
  // -----------------------------------------------------------------------

  @ParameterizedTest(name = "{0}")
  @MethodSource("addOperationStream")
  void testAddOperations_SendAppIdAndApiKeyHeaders(AddOperation op, WireMockRuntimeInfo wm) {
    stubFor(post(op.path).willReturn(accepted(op.okBody)));

    op.call.accept(clientFor(wm));

    verify(
        1,
        postRequestedFor(urlEqualTo(op.path))
            .withHeader("X-App-ID", equalTo("app-test"))
            .withHeader("X-API-Key", equalTo("test-key")));
  }

  // -----------------------------------------------------------------------
  // Response mapping of addConversation
  // -----------------------------------------------------------------------

  // Tests addConversation(): every job status of the 202 body is exposed as the same status.
  @ParameterizedTest(name = "{0}")
  @EnumSource(IngestionJobStatus.class)
  void testAddConversation_JobStatus(IngestionJobStatus status, WireMockRuntimeInfo wm) {
    stubFor(post(MEMORIES_PATH).willReturn(accepted(jobHandleJson("job-1", status))));

    IngestionJobHandle result = clientFor(wm).addConversation(ONE_MESSAGE, null);

    assertEquals(status, result.getStatus(), "status must map one to one from the 202 body");
  }

  // Tests addConversation(): an empty 202 body gives a result with no job id and no status.
  @Test
  void testAddConversation_NoJobHandleFieldsInResponse(WireMockRuntimeInfo wm) {
    stubFor(post(MEMORIES_PATH).willReturn(accepted("{}")));

    IngestionJobHandle result = clientFor(wm).addConversation(ONE_MESSAGE, null);

    assertNull(result.getJobId(), "job id must be null when the body omits it");
    assertNull(result.getStatus(), "status must be null when the body omits it");
  }

  // -----------------------------------------------------------------------
  // Get ingestion job
  // -----------------------------------------------------------------------

  private static final String JOB_PATH = "/api/v1/sdk/ingestion-jobs/job_1";

  private static Stream<Arguments> jobViewCases() {
    return Stream.of(
        // Queued job: handle fields only; document, result and error are absent.
        Arguments.of(
            "queued",
            "{\"job_id\":\"job_1\",\"document_id\":\"doc_1\",\"status\":\"queued\"}",
            IngestionJobStatus.IngestionJobStatusQueued,
            false,
            false,
            null,
            null),
        // Completed job: document and result are present, with the result counts.
        Arguments.of(
            "completed",
            "{\"job_id\":\"job_1\",\"document_id\":\"doc_1\",\"status\":\"completed\","
                + "\"document\":{\"document_id\":\"doc_1\",\"document_identifier\":\"handbook\","
                + "\"kind\":\"document\",\"state\":\"active\",\"content_omitted\":false,"
                + "\"storage_url\":\"https://files.example.test/doc_1\"},"
                + "\"result\":{\"memories\":[],\"explicit_skip\":false,\"facts_extracted\":3,"
                + "\"skipped_count\":1,\"updated_count\":2}}",
            IngestionJobStatus.IngestionJobStatusCompleted,
            true,
            true,
            null,
            null),
        // Failed job: error and the retryable flag as the server marked it.
        Arguments.of(
            "failed retryable",
            "{\"job_id\":\"job_1\",\"document_id\":\"doc_1\",\"status\":\"failed\","
                + "\"error\":\"extraction failed\",\"retryable\":true}",
            IngestionJobStatus.IngestionJobStatusFailed,
            false,
            false,
            "extraction failed",
            true),
        // Failed job that is not retryable.
        Arguments.of(
            "failed not retryable",
            "{\"job_id\":\"job_1\",\"document_id\":\"doc_1\",\"status\":\"failed\","
                + "\"error\":\"bad input\",\"retryable\":false}",
            IngestionJobStatus.IngestionJobStatusFailed,
            false,
            false,
            "bad input",
            false));
  }

  // Tests getIngestionJob(): the job view exposes job id, document id, status, document, result,
  // error and retryable exactly as the server body carries them.
  @ParameterizedTest(name = "{0}")
  @MethodSource("jobViewCases")
  void testGetIngestionJob_MapsView(
      String name,
      String body,
      IngestionJobStatus wantStatus,
      boolean wantDocument,
      boolean wantResult,
      String wantError,
      Boolean wantRetryable,
      WireMockRuntimeInfo wm) {
    stubFor(get(JOB_PATH).willReturn(okJson(body)));

    PublicIngestionJobView view = clientFor(wm).getIngestionJob("job_1");

    assertEquals("job_1", view.getJobId(), name + ": job id");
    assertEquals("doc_1", view.getDocumentId(), name + ": document id");
    assertEquals(wantStatus, view.getStatus(), name + ": status");
    assertEquals(wantError, view.getError(), name + ": error");
    assertEquals(wantRetryable, view.getRetryable(), name + ": retryable");
    assertEquals(wantDocument, view.getDocument() != null, name + ": document presence");
    assertEquals(wantResult, view.getResult() != null, name + ": result presence");
    if (wantDocument) {
      assertEquals("handbook", view.getDocument().getDocumentIdentifier(), name + ": identifier");
      assertEquals("document", view.getDocument().getKind(), name + ": kind");
      assertEquals("active", view.getDocument().getState(), name + ": state");
      assertEquals(false, view.getDocument().getContentOmitted(), name + ": content omitted");
    }
    if (wantResult) {
      assertEquals(3, view.getResult().getFactsExtracted(), name + ": facts extracted");
      assertEquals(1, view.getResult().getSkippedCount(), name + ": skipped count");
      assertEquals(2, view.getResult().getUpdatedCount(), name + ": updated count");
      assertEquals(false, view.getResult().getExplicitSkip(), name + ": explicit skip");
    }
    verify(1, getRequestedFor(urlEqualTo(JOB_PATH)));
  }

  // -----------------------------------------------------------------------
  // Search
  // -----------------------------------------------------------------------

  @Test
  void testSearch_Success(WireMockRuntimeInfo wm) {
    stubFor(
        post("/api/v1/sdk/memories/search")
            .willReturn(
                okJson(
                    "{\"memories\":[{\"memory\":{\"id\":\"mem-1\",\"content\":\"found\"},\"score\":0.9}]}")));

    SmriteaClient client = clientFor(wm);
    List<SearchResult> results = client.search("found", null);

    assertNotNull(results);
    assertEquals(1, results.size());
    assertEquals("mem-1", results.get(0).getMemory().getId());
    assertEquals("found", results.get(0).getContent());
    assertEquals(0.9, results.get(0).getScore(), 0.001);
  }

  @Test
  void testSearch_EmptyResult(WireMockRuntimeInfo wm) {
    stubFor(post("/api/v1/sdk/memories/search").willReturn(okJson("{\"memories\":[]}")));

    SmriteaClient client = clientFor(wm);
    List<SearchResult> results = client.search("nothing", null);

    assertNotNull(results);
    assertTrue(results.isEmpty());
  }

  @Test
  void testSearch_TemporalFilters(WireMockRuntimeInfo wm) {
    stubFor(
        post("/api/v1/sdk/memories/search")
            .withRequestBody(matchingJsonPath("$.from_time", equalTo("2024-01-01T00:00:00Z")))
            .withRequestBody(matchingJsonPath("$.to_time", equalTo("2024-12-31T23:59:59Z")))
            .willReturn(
                okJson(
                    "{\"memories\":[{\"memory\":{\"id\":\"mem-t1\",\"content\":\"temporal\"},\"score\":0.8}]}")));

    SmriteaClient client = clientFor(wm);
    List<SearchResult> results =
        client.search(
            "temporal",
            new SearchOptions()
                .withFromTime("2024-01-01T00:00:00Z")
                .withToTime("2024-12-31T23:59:59Z"));

    assertNotNull(results);
    assertEquals(1, results.size());
    assertEquals("mem-t1", results.get(0).getMemory().getId());
  }

  @Test
  void testSearch_ValidAtFilter(WireMockRuntimeInfo wm) {
    stubFor(
        post("/api/v1/sdk/memories/search")
            .withRequestBody(matchingJsonPath("$.valid_at", equalTo("2024-06-15T12:00:00Z")))
            .willReturn(
                okJson(
                    "{\"memories\":[{\"memory\":{\"id\":\"mem-v1\",\"content\":\"valid-at\"},\"score\":0.7}]}")));

    SmriteaClient client = clientFor(wm);
    List<SearchResult> results =
        client.search("valid-at", new SearchOptions().withValidAt("2024-06-15T12:00:00Z"));

    assertNotNull(results);
    assertEquals(1, results.size());
    assertEquals("mem-v1", results.get(0).getMemory().getId());
  }

  @Test
  void testSearch_SendsSpeakerActorIdTopLevel(WireMockRuntimeInfo wm) {
    stubFor(post("/api/v1/sdk/memories/search").willReturn(okJson("{\"memories\":[]}")));

    SmriteaClient client = clientFor(wm);
    client.search("find stuff", new SearchOptions().withSpeakerActorId("agent-ravi"));

    verify(
        postRequestedFor(urlEqualTo("/api/v1/sdk/memories/search"))
            .withRequestBody(matchingJsonPath("$.speaker_actor_id", equalTo("agent-ravi"))));
  }

  private static Stream<Arguments> searchScopeCases() {
    return Stream.of(
        Arguments.of("no scope", null, "{\"query\":\"find docs\"}"),
        Arguments.of(
            "empty scope", SearchScope.builder().build(), "{\"query\":\"find docs\",\"scope\":{}}"),
        Arguments.of(
            "document id only",
            SearchScope.builder().documentId("doc_123").build(),
            "{\"query\":\"find docs\",\"scope\":{\"document_id\":\"doc_123\"}}"),
        Arguments.of(
            "source type conversation",
            SearchScope.builder().sourceType("conversation").build(),
            "{\"query\":\"find docs\",\"scope\":{\"source_type\":\"conversation\"}}"),
        Arguments.of(
            "source type document",
            SearchScope.builder().sourceType("document").build(),
            "{\"query\":\"find docs\",\"scope\":{\"source_type\":\"document\"}}"),
        Arguments.of(
            "source type api",
            SearchScope.builder().sourceType("api").build(),
            "{\"query\":\"find docs\",\"scope\":{\"source_type\":\"api\"}}"),
        Arguments.of(
            "document id and source type",
            SearchScope.builder().documentId("doc_123").sourceType("document").build(),
            "{\"query\":\"find docs\",\"scope\":{\"document_id\":\"doc_123\","
                + "\"source_type\":\"document\"}}"));
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("searchScopeCases")
  void testSearch_ForwardsScope(
      String name, SearchScope scope, String wantBody, WireMockRuntimeInfo wm) throws Exception {
    stubFor(post(SEARCH_PATH).willReturn(okJson("{\"memories\":[]}")));

    clientFor(wm).search("find docs", scope == null ? null : new SearchOptions().withScope(scope));

    assertEquals(MAPPER.readTree(wantBody), sentBody(SEARCH_PATH), name);
  }

  @Test
  void testSearch_RejectsUnknownSourceTypeBeforeNetwork(WireMockRuntimeInfo wm) {
    SearchOptions opts =
        new SearchOptions().withScope(SearchScope.builder().sourceType("email").build());

    assertThrows(IllegalArgumentException.class, () -> clientFor(wm).search("find docs", opts));

    verify(0, anyRequestedFor(anyUrl()));
  }

  @Test
  void testSearch_SendsAppIdHeader(WireMockRuntimeInfo wm) {
    stubFor(post(SEARCH_PATH).willReturn(okJson("{\"memories\":[]}")));

    clientFor(wm).search("find docs", null);

    verify(
        1, postRequestedFor(urlEqualTo(SEARCH_PATH)).withHeader("X-App-ID", equalTo("app-test")));
  }

  @Test
  void testSearch_MapsSpeakerScopeOfResult(WireMockRuntimeInfo wm) {
    stubFor(
        post(SEARCH_PATH)
            .willReturn(
                okJson(
                    "{\"memories\":[{\"memory\":{\"id\":\"mem-1\",\"content\":\"found\","
                        + "\"scope\":{\"actor_id\":\"alice\",\"actor_type\":\"user\","
                        + "\"actor_name\":\"Alice\",\"document_id\":\"doc_123\","
                        + "\"source_type\":\"document\"}},\"score\":0.9}]}")));

    SearchResult result = clientFor(wm).search("found", null).get(0);

    assertNotNull(result.getScope());
    assertEquals("alice", result.getScope().getActorId());
    assertEquals("user", result.getScope().getActorType());
    assertEquals("Alice", result.getScope().getActorName());
    assertEquals("doc_123", result.getScope().getDocumentId());
    assertEquals("document", result.getScope().getSourceType());
  }

  @Test
  void testSearch_ResultWithoutScope(WireMockRuntimeInfo wm) {
    stubFor(
        post(SEARCH_PATH)
            .willReturn(okJson("{\"memories\":[{\"memory\":{\"id\":\"mem-1\"},\"score\":0.9}]}")));

    assertNull(clientFor(wm).search("found", null).get(0).getScope());
  }

  // Search results of the stored-memory and stored-chunk shapes: id, content, chunk id, score.
  private static final String CHUNK_ONE =
      "Line one of the stored chunk.\nLine two, with \"quotes\" and unicode: café.\n\n"
          + "Line four after a blank line.";
  private static final String CHUNK_TWO = "A second stored chunk, returned whole and unshortened.";

  private static String resultJson(String id, String content, String chunkId, double score)
      throws Exception {
    java.util.Map<String, Object> scope = new java.util.LinkedHashMap<>();
    scope.put("document_id", "doc_123");
    scope.put("source_type", "document");
    if (chunkId != null) {
      scope.put("chunk_id", chunkId);
    }
    java.util.Map<String, Object> memory = new java.util.LinkedHashMap<>();
    memory.put("id", id);
    memory.put("content", content);
    memory.put("scope", scope);
    java.util.Map<String, Object> entry = new java.util.LinkedHashMap<>();
    entry.put("memory", memory);
    entry.put("score", score);
    return MAPPER.writeValueAsString(entry);
  }

  private static String memoriesJson(String... entries) {
    return "{\"memories\":[" + String.join(",", entries) + "]}";
  }

  private static Stream<Arguments> searchResponseCases() throws Exception {
    return Stream.of(
        // Deep search: the stored memory text and a mem_ id come back in the existing fields.
        Arguments.of(
            "deep search memory",
            memoriesJson(resultJson("mem_abc123", "Alice is vegetarian", null, 0.91)),
            List.of("mem_abc123"),
            List.of("Alice is vegetarian"),
            Arrays.asList((String) null),
            List.of(0.91)),
        // Quick search: two ordinary entries holding the WHOLE stored chunk, in order, chk_ ids in
        // the id getter and in the scope chunk id, with the same score and scope types.
        Arguments.of(
            "quick search chunks",
            memoriesJson(
                resultJson("chk_0001", CHUNK_ONE, "chk_0001", 0.82),
                resultJson("chk_0002", CHUNK_TWO, "chk_0002", 0.82)),
            List.of("chk_0001", "chk_0002"),
            List.of(CHUNK_ONE, CHUNK_TWO),
            List.of("chk_0001", "chk_0002"),
            List.of(0.82, 0.82)),
        // Zero matches: an empty list, never null.
        Arguments.of(
            "zero matches",
            memoriesJson(),
            List.<String>of(),
            List.<String>of(),
            List.<String>of(),
            List.<Double>of()));
  }

  // Tests search(): each response shape maps to results with the id, whole content, scope chunk id
  // and score of the server entry, in the server order; zero matches gives an empty list.
  @ParameterizedTest(name = "{0}")
  @MethodSource("searchResponseCases")
  void testSearch_MapsResponseShapes(
      String name,
      String responseBody,
      List<String> wantIds,
      List<String> wantContents,
      List<String> wantChunkIds,
      List<Double> wantScores,
      WireMockRuntimeInfo wm) {
    stubFor(post(SEARCH_PATH).willReturn(okJson(responseBody)));

    List<SearchResult> results = clientFor(wm).search("find", null);

    assertNotNull(results, name + ": search must return a list, never null");
    assertEquals(wantIds.size(), results.size(), name + ": number of results");
    for (int i = 0; i < wantIds.size(); i++) {
      SearchResult result = results.get(i);
      assertEquals(wantIds.get(i), result.getId(), name + ": id of result " + i);
      assertEquals(wantContents.get(i), result.getContent(), name + ": content of result " + i);
      assertEquals(wantScores.get(i), result.getScore(), 0.0001, name + ": score of result " + i);
      assertEquals(
          wantChunkIds.get(i),
          result.getScope().getChunkId(),
          name + ": scope chunk id of result " + i);
      assertEquals(
          "document", result.getScope().getSourceType(), name + ": scope type of result " + i);
    }
  }

  private static Stream<Arguments> searchForwardedOptionCases() {
    return Stream.of(
        // Document id, source type and limit are forwarded unchanged.
        Arguments.of(
            "scope and limit",
            new SearchOptions()
                .withScope(
                    SearchScope.builder().documentId("doc_123").sourceType("document").build())
                .withLimit(5),
            "{\"query\":\"q\",\"limit\":5,\"scope\":{\"document_id\":\"doc_123\","
                + "\"source_type\":\"document\"}}"),
        // The metadata filter DSL is forwarded unchanged.
        Arguments.of(
            "metadata filter",
            new SearchOptions()
                .withMetadataFilter(Map.of("team", "core", "level", Map.of("$gte", 4))),
            "{\"query\":\"q\",\"metadata_filter\":{\"team\":\"core\",\"level\":{\"$gte\":4}}}"),
        // The quick search method is forwarded as its wire value.
        Arguments.of(
            "quick method",
            new SearchOptions().withMethod("quick_search"),
            "{\"query\":\"q\",\"method\":\"quick_search\"}"),
        // The deep search method is forwarded as its wire value.
        Arguments.of(
            "deep method",
            new SearchOptions().withMethod("deep_search"),
            "{\"query\":\"q\",\"method\":\"deep_search\"}"),
        // The from and to time range is forwarded unchanged.
        Arguments.of(
            "from and to",
            new SearchOptions()
                .withFromTime("2024-01-01T00:00:00Z")
                .withToTime("2024-12-31T23:59:59Z"),
            "{\"query\":\"q\",\"from_time\":\"2024-01-01T00:00:00Z\","
                + "\"to_time\":\"2024-12-31T23:59:59Z\"}"),
        // The valid-at instant is forwarded unchanged.
        Arguments.of(
            "valid at",
            new SearchOptions().withValidAt("2024-06-15T12:00:00Z"),
            "{\"query\":\"q\",\"valid_at\":\"2024-06-15T12:00:00Z\"}"),
        // Every option together is forwarded in one request.
        Arguments.of(
            "everything",
            new SearchOptions()
                .withScope(SearchScope.builder().documentId("doc_9").sourceType("api").build())
                .withMetadataFilter(Map.of("team", "core"))
                .withLimit(20)
                .withMethod("deep_search")
                .withFromTime("2024-01-01T00:00:00Z")
                .withToTime("2024-12-31T23:59:59Z"),
            "{\"query\":\"q\",\"limit\":20,\"method\":\"deep_search\","
                + "\"scope\":{\"document_id\":\"doc_9\",\"source_type\":\"api\"},"
                + "\"metadata_filter\":{\"team\":\"core\"},\"from_time\":\"2024-01-01T00:00:00Z\","
                + "\"to_time\":\"2024-12-31T23:59:59Z\"}"));
  }

  // Tests search(): scope, filters, limit, method and time options reach the request body as given.
  @ParameterizedTest(name = "{0}")
  @MethodSource("searchForwardedOptionCases")
  void testSearch_ForwardsOptionsUnchanged(
      String name, SearchOptions opts, String wantBody, WireMockRuntimeInfo wm) throws Exception {
    stubFor(post(SEARCH_PATH).willReturn(okJson(memoriesJson())));

    clientFor(wm).search("q", opts);

    assertEquals(MAPPER.readTree(wantBody), sentBody(SEARCH_PATH), name);
  }

  // -----------------------------------------------------------------------
  // Get
  // -----------------------------------------------------------------------

  @Test
  void testGet_Success(WireMockRuntimeInfo wm) {
    stubFor(
        get("/api/v1/sdk/memories/mem-99")
            .willReturn(
                okJson(
                    "{\"id\":\"mem-99\",\"content\":\"stored content\",\"app_id\":\"app-test\"}")));

    SmriteaClient client = clientFor(wm);
    Memory mem = client.get("mem-99");

    assertNotNull(mem);
    assertEquals("mem-99", mem.getId());
    assertEquals("stored content", mem.getContent());
    assertNull(mem.getScope());
  }

  @Test
  void testGet_MapsSpeakerScope(WireMockRuntimeInfo wm) {
    stubFor(
        get("/api/v1/sdk/memories/mem-99")
            .willReturn(
                okJson(
                    "{\"id\":\"mem-99\",\"content\":\"stored content\",\"app_id\":\"app-test\","
                        + "\"scope\":{\"actor_id\":\"bot-1\",\"actor_type\":\"agent\","
                        + "\"document_id\":\"doc_123\",\"source_type\":\"conversation\"}}")));

    Memory mem = clientFor(wm).get("mem-99");

    assertNotNull(mem.getScope());
    assertEquals("bot-1", mem.getScope().getActorId());
    assertEquals("agent", mem.getScope().getActorType());
    assertNull(mem.getScope().getActorName());
    assertEquals("doc_123", mem.getScope().getDocumentId());
    assertEquals("conversation", mem.getScope().getSourceType());
  }

  // -----------------------------------------------------------------------
  // Delete
  // -----------------------------------------------------------------------

  @Test
  void testDelete_Success(WireMockRuntimeInfo wm) {
    stubFor(delete("/api/v1/sdk/memories/mem-99").willReturn(aResponse().withStatus(204)));

    SmriteaClient client = clientFor(wm);
    assertDoesNotThrow(() -> client.delete("mem-99"));
  }

  // -----------------------------------------------------------------------
  // Error mapping
  // -----------------------------------------------------------------------

  private static Stream<Arguments> addOperationStatusCases() {
    List<Arguments> cases = new ArrayList<>();
    for (AddOperation op : addOperations()) {
      cases.add(Arguments.of(op, 400, SmriteaBadRequestError.class));
      cases.add(Arguments.of(op, 401, SmriteaUnauthorizedError.class));
      cases.add(Arguments.of(op, 402, SmriteaPaymentRequiredError.class));
      cases.add(Arguments.of(op, 403, SmriteaForbiddenError.class));
      cases.add(Arguments.of(op, 404, SmriteaNotFoundError.class));
      cases.add(Arguments.of(op, 409, SmriteaConflictError.class));
      cases.add(Arguments.of(op, 422, SmriteaUnprocessableError.class));
    }
    return cases.stream();
  }

  @ParameterizedTest(name = "{0} / {1}")
  @MethodSource("addOperationStatusCases")
  void testAddOperations_MapStatusToTypedError(
      AddOperation op, int status, Class<? extends SmriteaError> want, WireMockRuntimeInfo wm) {
    stubFor(
        post(op.path)
            .willReturn(
                aResponse()
                    .withStatus(status)
                    .withHeader("Content-Type", "application/json")
                    .withBody("{\"message\":\"nope\",\"code\":\"SOME_CODE\"}")));

    SmriteaError err = assertThrows(SmriteaError.class, () -> op.call.accept(clientFor(wm)));

    assertEquals(want, err.getClass());
    assertEquals(status, err.getHttpStatus());
    assertEquals("nope", err.getMessage());
    assertEquals("SOME_CODE", err.getCode());
    assertFalse(err.isRetryable());
  }

  @Test
  void testSearch_404_MapsToNotFoundError(WireMockRuntimeInfo wm) {
    stubFor(
        post("/api/v1/sdk/memories/search")
            .willReturn(
                aResponse()
                    .withStatus(404)
                    .withHeader("Content-Type", "application/json")
                    .withBody("{\"detail\":\"not found\"}")));

    SmriteaClient client = clientFor(wm);
    assertThrows(SmriteaNotFoundError.class, () -> client.search("x", null));
  }

  private static Stream<Arguments> conflictCodeCases() {
    List<Arguments> cases = new ArrayList<>();
    for (AddOperation op : addOperations()) {
      // A 409 the server marked retryable keeps the code and the retryable flag.
      cases.add(Arguments.of(op, "DOCUMENT_REVISION_ACTIVE", true));
      // A 409 the server did not mark retryable keeps the code and a false flag.
      cases.add(Arguments.of(op, "DUPLICATE_DOCUMENT", false));
      // A retryable flag set on a duplicate is passed through as the server set it.
      cases.add(Arguments.of(op, "DUPLICATE_DOCUMENT", true));
    }
    return cases.stream();
  }

  // Tests both add calls: a 409 maps to the conflict error class with the wire code and the
  // retryable flag exactly as the server sent them, and is not retried.
  @ParameterizedTest(name = "{0} / {1} retryable={2}")
  @MethodSource("conflictCodeCases")
  void testAddOperations_409_KeepsCodeAndRetryableFlag(
      AddOperation op, String code, boolean retryable, WireMockRuntimeInfo wm) {
    stubFor(
        post(op.path)
            .willReturn(
                aResponse()
                    .withStatus(409)
                    .withHeader("Content-Type", "application/json")
                    .withBody(
                        "{\"message\":\"conflict\",\"code\":\""
                            + code
                            + "\",\"retryable\":"
                            + retryable
                            + "}")));

    SmriteaConflictError err =
        assertThrows(SmriteaConflictError.class, () -> op.call.accept(clientFor(wm)));

    assertEquals(409, err.getHttpStatus(), "http status of the conflict");
    assertEquals(code, err.getCode(), "wire code of the conflict");
    assertEquals(retryable, err.isRetryable(), "retryable flag as the server marked it");
    verify(1, postRequestedFor(urlEqualTo(op.path)));
  }

  // -----------------------------------------------------------------------
  // Retry behaviour
  // -----------------------------------------------------------------------

  @ParameterizedTest(name = "{0}")
  @MethodSource("addOperationStream")
  void testAddOperations_429_RetryThenSuccess(AddOperation op, WireMockRuntimeInfo wm) {
    stubFor(
        post(op.path)
            .inScenario("retry-" + op.name)
            .whenScenarioStateIs("Started")
            .willReturn(
                aResponse()
                    .withStatus(429)
                    .withHeader("Retry-After", "1")
                    .withBody("{\"detail\":\"rate limited\"}"))
            .willSetStateTo("retried"));
    stubFor(
        post(op.path)
            .inScenario("retry-" + op.name)
            .whenScenarioStateIs("retried")
            .willReturn(accepted(op.okBody)));

    assertDoesNotThrow(() -> op.call.accept(clientFor(wm)));

    verify(2, postRequestedFor(urlEqualTo(op.path)));
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("addOperationStream")
  void testAddOperations_429_Exhausted_MapsToRateLimitError(
      AddOperation op, WireMockRuntimeInfo wm) {
    // maxRetries=2 means 3 total attempts; all return 429 -> SmriteaTooManyRequestsError
    stubFor(
        post(op.path)
            .willReturn(
                aResponse()
                    .withStatus(429)
                    .withHeader("Retry-After", "1")
                    .withBody("{\"detail\":\"rate limited\"}")));

    SmriteaTooManyRequestsError err =
        assertThrows(SmriteaTooManyRequestsError.class, () -> op.call.accept(clientFor(wm)));

    assertNotNull(err.getRetryAfter());
    assertEquals(1, err.getRetryAfter());
    assertTrue(err.isRetryable());
    verify(3, postRequestedFor(urlEqualTo(op.path)));
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("addOperationStream")
  void testAddOperations_503_RetryableFieldFromBody_SetsIsRetryableTrue(
      AddOperation op, WireMockRuntimeInfo wm) {
    stubFor(
        post(op.path)
            .willReturn(
                aResponse()
                    .withStatus(503)
                    .withBody(
                        "{\"message\":\"try"
                            + " later\",\"code\":\"UNAVAILABLE\",\"retryable\":true}")));

    SmriteaError err = assertThrows(SmriteaError.class, () -> op.call.accept(clientFor(wm)));

    assertTrue(
        err.isRetryable(),
        "isRetryable() must be true when the response body's \"retryable\" field is true, even for"
            + " a non-429 status");
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("addOperationStream")
  void testAddOperations_400_NoRetryableFieldInBody_SetsIsRetryableFalse(
      AddOperation op, WireMockRuntimeInfo wm) {
    stubFor(
        post(op.path)
            .willReturn(
                aResponse()
                    .withStatus(400)
                    .withBody("{\"message\":\"bad input\",\"code\":\"BAD_INPUT\"}")));

    SmriteaBadRequestError err =
        assertThrows(SmriteaBadRequestError.class, () -> op.call.accept(clientFor(wm)));

    assertFalse(
        err.isRetryable(),
        "isRetryable() must default to false when the response body omits the \"retryable\" field");
  }

  // -----------------------------------------------------------------------
  // Deserialization error
  // -----------------------------------------------------------------------

  @ParameterizedTest(name = "{0}")
  @MethodSource("addOperationStream")
  void testAddOperations_NullBody_ThrowsDeserializationError(
      AddOperation op, WireMockRuntimeInfo wm) {
    stubFor(post(op.path).willReturn(okJson("null")));

    assertThrows(SmriteaDeserializationError.class, () -> op.call.accept(clientFor(wm)));
  }

  @Test
  void testGet_NullBody_ThrowsDeserializationError(WireMockRuntimeInfo wm) {
    stubFor(get("/api/v1/sdk/memories/mem-null").willReturn(okJson("null")));

    SmriteaClient client = clientFor(wm);
    assertThrows(SmriteaDeserializationError.class, () -> client.get("mem-null"));
  }

  // -----------------------------------------------------------------------
  // GetAll -- not yet implemented
  // -----------------------------------------------------------------------

  @Test
  void testGetAll_NotImplemented() {
    SmriteaClient client = new SmriteaClient("test-key", "app-test");
    assertThrows(UnsupportedOperationException.class, client::getAll);
  }
}
