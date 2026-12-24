package ai.smritea.sdk;

import static com.github.tomakehurst.wiremock.client.WireMock.*;
import static org.junit.jupiter.api.Assertions.*;

import ai.smritea.sdk._internal.autogen.model.CreateMemoryResponse;
import ai.smritea.sdk._internal.autogen.model.IngestionJobStatus;
import ai.smritea.sdk._internal.autogen.model.MemoryResponse;
import ai.smritea.sdk._internal.autogen.model.PublicIngestionJobView;
import ai.smritea.sdk.errors.SmriteaBadRequestError;
import ai.smritea.sdk.errors.SmriteaDeserializationError;
import ai.smritea.sdk.errors.SmriteaError;
import ai.smritea.sdk.errors.SmriteaNotFoundError;
import ai.smritea.sdk.errors.SmriteaTooManyRequestsError;
import com.github.tomakehurst.wiremock.junit5.WireMockRuntimeInfo;
import com.github.tomakehurst.wiremock.junit5.WireMockTest;
import java.util.List;
import java.util.function.Consumer;
import java.util.stream.Stream;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.Arguments;
import org.junit.jupiter.params.provider.MethodSource;

@WireMockTest
class SmriteaIngestionJobTest {

  private static final String JOB_PATH_PREFIX = "/api/v1/sdk/ingestion-jobs/";

  private SmriteaClient clientFor(WireMockRuntimeInfo wm) {
    return new SmriteaClient("test-key", "app-test", wm.getHttpBaseUrl(), 2);
  }

  private static final String COMPLETED_RESULT_JSON =
      "\"result\":{\"memories\":[{\"id\":\"mem-1\",\"content\":\"Alice lives in Berlin\","
          + "\"app_id\":\"app-test\"},{\"id\":\"mem-2\",\"content\":\"Alice likes hiking\","
          + "\"app_id\":\"app-test\"}],\"facts_extracted\":3,\"skipped_count\":1,"
          + "\"updated_count\":0,\"explicit_skip\":false}";

  private static void assertCompletedWithResult(PublicIngestionJobView view) {
    assertEquals(
        IngestionJobStatus.IngestionJobStatusCompleted, view.getStatus(), "status of the job");
    CreateMemoryResponse result = view.getResult();
    assertNotNull(result, "a completed job carries its result");
    List<MemoryResponse> memories = result.getMemories();
    assertEquals(2, memories.size(), "number of memories in the result");
    assertEquals("mem-1", memories.get(0).getId(), "id of the first memory");
    assertEquals(
        "Alice lives in Berlin", memories.get(0).getContent(), "content of the first memory");
    assertEquals("Alice likes hiking", memories.get(1).getContent(), "content of the second");
    assertEquals(3, result.getFactsExtracted(), "facts extracted");
    assertEquals(1, result.getSkippedCount(), "skipped count");
    assertEquals(0, result.getUpdatedCount(), "updated count");
    assertEquals(false, result.getExplicitSkip(), "explicit skip");
    assertNull(view.getError(), "a completed job has no error");
  }

  /** One row of the job-view table: a name, the 200 body and the assertions on the parsed view. */
  private static final class ViewCase {
    private final String name;
    private final String jobId;
    private final String body;
    private final Consumer<PublicIngestionJobView> check;

    ViewCase(String name, String jobId, String body, Consumer<PublicIngestionJobView> check) {
      this.name = name;
      this.jobId = jobId;
      this.body = body;
      this.check = check;
    }

    @Override
    public String toString() {
      return name;
    }
  }

  private static Stream<Arguments> viewCases() {
    return Stream.of(
        // Completed document job: result with memory content and counts, plus the document.
        Arguments.of(
            new ViewCase(
                "completed document job with result and document",
                "job_doc_1",
                "{\"job_id\":\"job_doc_1\",\"document_id\":\"doc_1\",\"status\":\"completed\","
                    + COMPLETED_RESULT_JSON
                    + ",\"document\":{\"document_id\":\"doc_1\",\"kind\":\"document\","
                    + "\"state\":\"ready\",\"document_identifier\":\"handbook-v2\"}}",
                view -> {
                  assertEquals("job_doc_1", view.getJobId(), "job id");
                  assertEquals("doc_1", view.getDocumentId(), "document id");
                  assertCompletedWithResult(view);
                  assertNotNull(view.getDocument(), "a completed job carries its document");
                  assertEquals("document", view.getDocument().getKind(), "document kind");
                  assertEquals(
                      "handbook-v2",
                      view.getDocument().getDocumentIdentifier(),
                      "document identifier");
                })),
        // Completed conversation job: the same method and the same view, with kind conversation.
        Arguments.of(
            new ViewCase(
                "completed conversation job with result and document",
                "job_conv_1",
                "{\"job_id\":\"job_conv_1\",\"document_id\":\"doc_2\",\"status\":\"completed\","
                    + COMPLETED_RESULT_JSON
                    + ",\"document\":{\"document_id\":\"doc_2\",\"kind\":\"conversation\","
                    + "\"state\":\"ready\"}}",
                view -> {
                  assertEquals("job_conv_1", view.getJobId(), "job id");
                  assertCompletedWithResult(view);
                  assertEquals("conversation", view.getDocument().getKind(), "document kind");
                })),
        // Completed with explicit_skip: no memories, the skip flag is true.
        Arguments.of(
            new ViewCase(
                "completed job with explicit skip",
                "job_skip_1",
                "{\"job_id\":\"job_skip_1\",\"document_id\":\"doc_3\",\"status\":\"completed\","
                    + "\"result\":{\"memories\":[],\"facts_extracted\":0,\"skipped_count\":0,"
                    + "\"updated_count\":0,\"explicit_skip\":true}}",
                view -> {
                  assertEquals(
                      IngestionJobStatus.IngestionJobStatusCompleted, view.getStatus(), "status");
                  assertEquals(true, view.getResult().getExplicitSkip(), "explicit skip");
                  assertTrue(view.getResult().getMemories().isEmpty(), "no memories");
                  assertNull(view.getDocument(), "document is absent when the body omits it");
                })),
        // Queued: no result, no document, no error.
        Arguments.of(
            new ViewCase(
                "queued job",
                "job_q_1",
                "{\"job_id\":\"job_q_1\",\"document_id\":\"doc_4\",\"status\":\"queued\"}",
                view -> {
                  assertEquals(
                      IngestionJobStatus.IngestionJobStatusQueued, view.getStatus(), "status");
                  assertNull(view.getResult(), "a queued job has no result");
                  assertNull(view.getDocument(), "a queued job has no document");
                  assertNull(view.getError(), "a queued job has no error");
                })),
        // Processing: no result yet.
        Arguments.of(
            new ViewCase(
                "processing job",
                "job_p_1",
                "{\"job_id\":\"job_p_1\",\"document_id\":\"doc_5\",\"status\":\"processing\"}",
                view -> {
                  assertEquals(
                      IngestionJobStatus.IngestionJobStatusProcessing, view.getStatus(), "status");
                  assertNull(view.getResult(), "a processing job has no result");
                  assertNull(view.getError(), "a processing job has no error");
                })),
        // Failed and retryable: error text and retryable flag are set, result is null.
        Arguments.of(
            new ViewCase(
                "failed job, retryable",
                "job_f_1",
                "{\"job_id\":\"job_f_1\",\"document_id\":\"doc_6\",\"status\":\"failed\","
                    + "\"error\":\"extraction timed out\",\"retryable\":true}",
                view -> {
                  assertEquals(
                      IngestionJobStatus.IngestionJobStatusFailed, view.getStatus(), "status");
                  assertEquals("extraction timed out", view.getError(), "error text");
                  assertEquals(Boolean.TRUE, view.getRetryable(), "retryable flag");
                  assertNull(view.getResult(), "a failed job has no result");
                })),
        // Failed and not retryable: the flag is false, not absent.
        Arguments.of(
            new ViewCase(
                "failed job, not retryable",
                "job_f_2",
                "{\"job_id\":\"job_f_2\",\"document_id\":\"doc_7\",\"status\":\"failed\","
                    + "\"error\":\"unsupported content\",\"retryable\":false}",
                view -> {
                  assertEquals("unsupported content", view.getError(), "error text");
                  assertEquals(Boolean.FALSE, view.getRetryable(), "retryable flag");
                  assertNull(view.getResult(), "a failed job has no result");
                })));
  }

  // Tests getIngestionJob(): each job state parses into the generated view with the right fields.
  @ParameterizedTest(name = "{0}")
  @MethodSource("viewCases")
  void testGetIngestionJob_ParsesView(ViewCase tc, WireMockRuntimeInfo wm) {
    stubFor(get(JOB_PATH_PREFIX + tc.jobId).willReturn(okJson(tc.body)));

    PublicIngestionJobView view = clientFor(wm).getIngestionJob(tc.jobId);

    assertNotNull(view, "a 200 response must give a view");
    tc.check.accept(view);
    verify(1, getRequestedFor(urlEqualTo(JOB_PATH_PREFIX + tc.jobId)));
  }

  // Tests getIngestionJob(): the request carries the app id, the API key and the Trace ID headers.
  @Test
  void testGetIngestionJob_SendsHeaders(WireMockRuntimeInfo wm) {
    stubFor(
        get(JOB_PATH_PREFIX + "job_h_1")
            .willReturn(
                okJson("{\"job_id\":\"job_h_1\",\"document_id\":\"d\",\"status\":\"queued\"}")));
    SmriteaClient client =
        new SmriteaClient("test-key", "app-test", wm.getHttpBaseUrl(), 2, "trace-abcdef-1");

    client.getIngestionJob("job_h_1");

    verify(
        1,
        getRequestedFor(urlEqualTo(JOB_PATH_PREFIX + "job_h_1"))
            .withHeader("X-App-ID", equalTo("app-test"))
            .withHeader("X-API-Key", equalTo("test-key"))
            .withHeader("X-Trace-ID", equalTo("trace-abcdef-1")));
  }

  private static Stream<Arguments> errorCases() {
    return Stream.of(
        // 404: the job does not exist for this app; typed not-found error with code and request id.
        Arguments.of(404, SmriteaNotFoundError.class, "INGESTION_JOB_NOT_FOUND", "req-404"),
        // 400: typed bad-request error.
        Arguments.of(400, SmriteaBadRequestError.class, "BAD_INPUT", "req-400"));
  }

  // Tests getIngestionJob(): an error status maps to the typed SDK error with its envelope fields.
  @ParameterizedTest(name = "status {0}")
  @MethodSource("errorCases")
  void testGetIngestionJob_MapsStatusToTypedError(
      int status,
      Class<? extends SmriteaError> want,
      String code,
      String requestId,
      WireMockRuntimeInfo wm) {
    stubFor(
        get(JOB_PATH_PREFIX + "job_x")
            .willReturn(
                aResponse()
                    .withStatus(status)
                    .withHeader("Content-Type", "application/json")
                    .withBody(
                        "{\"message\":\"nope\",\"code\":\""
                            + code
                            + "\",\"request_id\":\""
                            + requestId
                            + "\"}")));

    SmriteaError err =
        assertThrows(SmriteaError.class, () -> clientFor(wm).getIngestionJob("job_x"));

    assertEquals(want, err.getClass(), "error class");
    assertEquals(status, err.getHttpStatus(), "http status");
    assertEquals("nope", err.getMessage(), "message");
    assertEquals(code, err.getCode(), "code");
    assertEquals(requestId, err.getRequestId(), "request id");
    verify(1, getRequestedFor(urlEqualTo(JOB_PATH_PREFIX + "job_x")));
  }

  // Tests getIngestionJob(): a null id is rejected as bad request, as get() does, with no request.
  @Test
  void testGetIngestionJob_NullIdRejectedBeforeRequest(WireMockRuntimeInfo wm) {
    SmriteaBadRequestError err =
        assertThrows(SmriteaBadRequestError.class, () -> clientFor(wm).getIngestionJob(null));

    assertEquals(400, err.getHttpStatus(), "http status");
    verify(0, getRequestedFor(urlMatching(".*")));
  }

  // Tests getIngestionJob(): one 429 then a 200 gives the view after exactly two requests.
  @Test
  void testGetIngestionJob_429_RetryThenSuccess(WireMockRuntimeInfo wm) {
    String path = JOB_PATH_PREFIX + "job_r_1";
    stubFor(
        get(path)
            .inScenario("job-retry")
            .whenScenarioStateIs("Started")
            .willReturn(
                aResponse()
                    .withStatus(429)
                    .withHeader("Retry-After", "1")
                    .withBody("{\"detail\":\"rate limited\"}"))
            .willSetStateTo("retried"));
    stubFor(
        get(path)
            .inScenario("job-retry")
            .whenScenarioStateIs("retried")
            .willReturn(
                okJson("{\"job_id\":\"job_r_1\",\"document_id\":\"d\",\"status\":\"queued\"}")));

    PublicIngestionJobView view = clientFor(wm).getIngestionJob("job_r_1");

    assertEquals("job_r_1", view.getJobId(), "job id after the retry");
    verify(2, getRequestedFor(urlEqualTo(path)));
  }

  // Tests getIngestionJob(): 429 on every attempt ends in the rate-limit error after 3 requests.
  @Test
  void testGetIngestionJob_429_Exhausted(WireMockRuntimeInfo wm) {
    String path = JOB_PATH_PREFIX + "job_r_2";
    stubFor(
        get(path)
            .willReturn(
                aResponse()
                    .withStatus(429)
                    .withHeader("Retry-After", "1")
                    .withBody("{\"detail\":\"rate limited\"}")));

    SmriteaTooManyRequestsError err =
        assertThrows(
            SmriteaTooManyRequestsError.class, () -> clientFor(wm).getIngestionJob("job_r_2"));

    assertEquals(1, err.getRetryAfter(), "retry after from the header");
    assertTrue(err.isRetryable(), "429 is retryable");
    verify(3, getRequestedFor(urlEqualTo(path)));
  }

  // Tests getIngestionJob(): a JSON null body raises the deserialization error, as get() does.
  @Test
  void testGetIngestionJob_NullBody_ThrowsDeserializationError(WireMockRuntimeInfo wm) {
    stubFor(get(JOB_PATH_PREFIX + "job_null").willReturn(okJson("null")));

    assertThrows(
        SmriteaDeserializationError.class, () -> clientFor(wm).getIngestionJob("job_null"));
  }
}
