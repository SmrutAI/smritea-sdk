package ai.smritea.sdk;

import static com.github.tomakehurst.wiremock.client.WireMock.*;
import static org.junit.jupiter.api.Assertions.*;

import ai.smritea.sdk.errors.SmriteaBadRequestError;
import ai.smritea.sdk.model.AddOptions;
import ai.smritea.sdk.model.Decay;
import ai.smritea.sdk.model.Memory;
import ai.smritea.sdk.model.Message;
import ai.smritea.sdk.model.RelativeStanding;
import ai.smritea.sdk.model.SearchOptions;
import ai.smritea.sdk.model.SearchResult;
import com.github.tomakehurst.wiremock.junit5.WireMockRuntimeInfo;
import com.github.tomakehurst.wiremock.junit5.WireMockTest;
import com.github.tomakehurst.wiremock.matching.MatchesJsonPathPattern;
import java.util.List;
import java.util.stream.Stream;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.Arguments;
import org.junit.jupiter.params.provider.MethodSource;
import org.junit.jupiter.params.provider.ValueSource;

/**
 * Wire-level tests for the Instant strings and the decay object. Every time field is a String that
 * carries the canonical Instant text and must round-trip unchanged.
 */
@WireMockTest
class SmriteaInstantAndDecayTest {

  private static final String ADD_PATH = "/api/v1/sdk/memories";
  private static final String SEARCH_PATH = "/api/v1/sdk/memories/search";
  private static final String ADD_RESPONSE =
      "{\"memories\":[{\"id\":\"mem-1\",\"content\":\"c\",\"app_id\":\"app-test\"}]}";

  private SmriteaClient clientFor(WireMockRuntimeInfo wm) {
    return new SmriteaClient("test-key", "app-test", wm.getHttpBaseUrl(), 0);
  }

  // ---------------------------------------------------------------------------
  // Request Instants are sent as the exact string
  // ---------------------------------------------------------------------------

  /** A one-message conversation whose only message carries the given event time. */
  private static List<Message> messageAt(String eventOccurredAt) {
    return List.of(Message.builder("alice", "user", "c").eventOccurredAt(eventOccurredAt).build());
  }

  @ParameterizedTest(name = "event_occurred_at {0}")
  @ValueSource(
      strings = {"2026-06-01T00:00:00Z", "1999-12-31T23:59:59Z", "2026-06-01T00:00:00.123Z"})
  void addConversationSendsEventOccurredAtUnchanged(String instant, WireMockRuntimeInfo wm) {
    stubFor(
        post(ADD_PATH)
            .withRequestBody(matchingJsonPath("$.messages[0].event_occurred_at", equalTo(instant)))
            .willReturn(okJson(ADD_RESPONSE)));

    clientFor(wm).addConversation(messageAt(instant), null);

    verify(
        postRequestedFor(urlEqualTo(ADD_PATH))
            .withRequestBody(
                matchingJsonPath("$.messages[0].event_occurred_at", equalTo(instant))));
  }

  static Stream<Arguments> searchInstantCases() {
    return Stream.of(
        Arguments.of(
            "valid_at only",
            new SearchOptions().withValidAt("2026-06-01T00:00:00Z"),
            "$.valid_at",
            "2026-06-01T00:00:00Z"),
        Arguments.of(
            "from_time only",
            new SearchOptions().withFromTime("2026-01-01T00:00:00Z"),
            "$.from_time",
            "2026-01-01T00:00:00Z"),
        Arguments.of(
            "to_time only",
            new SearchOptions().withToTime("2026-12-31T23:59:59Z"),
            "$.to_time",
            "2026-12-31T23:59:59Z"),
        Arguments.of(
            "from_time and to_time",
            new SearchOptions()
                .withFromTime("2026-01-01T00:00:00Z")
                .withToTime("2026-12-31T23:59:59Z"),
            "$.to_time",
            "2026-12-31T23:59:59Z"));
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("searchInstantCases")
  void searchSendsInstantsUnchanged(
      String name, SearchOptions opts, String path, String expected, WireMockRuntimeInfo wm) {
    stubFor(post(SEARCH_PATH).willReturn(okJson("{\"memories\":[]}")));

    clientFor(wm).search("q", opts);

    verify(
        postRequestedFor(urlEqualTo(SEARCH_PATH))
            .withRequestBody(matchingJsonPath(path, equalTo(expected))));
  }

  // ---------------------------------------------------------------------------
  // Response Instants stay the server's text
  // ---------------------------------------------------------------------------

  static Stream<Arguments> responseInstantCases() {
    return Stream.of(
        Arguments.of("2026-06-01T00:00:00Z", "2026-06-02T12:30:45Z"),
        Arguments.of("2026-06-01T00:00:00Z", null),
        Arguments.of("1970-01-01T00:00:00Z", "9999-12-31T23:59:59Z"));
  }

  private static String instantFields(String from, String to) {
    String toJson = to == null ? "" : ",\"active_to\":\"" + to + "\"";
    return "\"active_from\":\"" + from + "\"" + toJson;
  }

  @ParameterizedTest(name = "get {0} to {1}")
  @MethodSource("responseInstantCases")
  void getReturnsActiveFromAndToUnchanged(String from, String to, WireMockRuntimeInfo wm) {
    stubFor(
        get("/api/v1/sdk/memories/mem-1")
            .willReturn(
                okJson(
                    "{\"id\":\"mem-1\",\"content\":\"c\",\"app_id\":\"app-test\","
                        + instantFields(from, to)
                        + "}")));

    Memory memory = clientFor(wm).get("mem-1");

    assertEquals(from, memory.getActiveFrom());
    assertEquals(to, memory.getActiveTo());
  }

  @ParameterizedTest(name = "search {0} to {1}")
  @MethodSource("responseInstantCases")
  void searchReturnsActiveFromAndToUnchanged(String from, String to, WireMockRuntimeInfo wm) {
    stubFor(
        post(SEARCH_PATH)
            .willReturn(
                okJson(
                    "{\"memories\":[{\"memory\":{\"id\":\"mem-1\",\"content\":\"c\","
                        + instantFields(from, to)
                        + "},\"score\":0.5}]}")));

    List<SearchResult> results = clientFor(wm).search("q", null);

    assertEquals(1, results.size());
    assertEquals(from, results.get(0).getMemory().getActiveFrom());
    assertEquals(to, results.get(0).getMemory().getActiveTo());
  }

  // ---------------------------------------------------------------------------
  // INVALID_INSTANT maps to the bad-request family
  // ---------------------------------------------------------------------------

  static Stream<Arguments> invalidInstantCases() {
    return Stream.of(
        Arguments.of("offset", "2026-06-01T00:00:00+05:30"),
        Arguments.of("date only", "2026-06-01"),
        Arguments.of("epoch number", "1780272000"),
        Arguments.of("unknown", "unknown"),
        Arguments.of("second 60", "2026-06-01T00:00:60Z"));
  }

  @ParameterizedTest(name = "addConversation {0}")
  @MethodSource("invalidInstantCases")
  void addConversationMapsInvalidInstantToBadRequest(
      String name, String input, WireMockRuntimeInfo wm) {
    stubInvalidInstant(ADD_PATH, input);

    SmriteaBadRequestError err =
        assertThrows(
            SmriteaBadRequestError.class,
            () -> clientFor(wm).addConversation(messageAt(input), null));

    assertInvalidInstant(err);
  }

  @ParameterizedTest(name = "search {0}")
  @MethodSource("invalidInstantCases")
  void searchMapsInvalidInstantToBadRequest(String name, String input, WireMockRuntimeInfo wm) {
    stubInvalidInstant(SEARCH_PATH, input);

    SmriteaBadRequestError err =
        assertThrows(
            SmriteaBadRequestError.class,
            () -> clientFor(wm).search("q", new SearchOptions().withValidAt(input)));

    assertInvalidInstant(err);
  }

  private static void stubInvalidInstant(String path, String input) {
    stubFor(
        post(path)
            .willReturn(
                aResponse()
                    .withStatus(400)
                    .withHeader("Content-Type", "application/json")
                    .withBody(
                        "{\"code\":\"INVALID_INSTANT\",\"message\":\"invalid instant: "
                            + input
                            + "\",\"request_id\":\"req-9\"}")));
  }

  private static void assertInvalidInstant(SmriteaBadRequestError err) {
    assertEquals("INVALID_INSTANT", err.getCode());
    assertEquals(400, err.getHttpStatus());
    assertFalse(err.isRetryable());
    assertEquals("req-9", err.getRequestId());
  }

  // ---------------------------------------------------------------------------
  // RelativeStanding decay object on the wire
  // ---------------------------------------------------------------------------

  static Stream<Arguments> decayWireCases() {
    return Stream.of(
        Arguments.of("exponential", Decay.exponential(0.05), "exponential", "rate_per_day", "0.05"),
        Arguments.of("linear", Decay.linear(90.0), "linear", "zero_after_days", "90.0"),
        Arguments.of("gaussian", Decay.gaussian(30.0), "gaussian", "scale_days", "30.0"),
        Arguments.of("none", Decay.none(), "none", null, null));
  }

  @ParameterizedTest(name = "decay {0}")
  @MethodSource("decayWireCases")
  void addSendsDecayObjectWithOnlyItsParameter(
      String name,
      Decay decay,
      String function,
      String parameterKey,
      String parameterValue,
      WireMockRuntimeInfo wm)
      throws Exception {
    stubFor(post(ADD_PATH).willReturn(okJson(ADD_RESPONSE)));

    clientFor(wm)
        .addConversation(
            messageAt(null),
            new AddOptions()
                .withRelativeStanding(
                    new RelativeStanding().withImportance(0.9f).withDecay(decay)));

    var requests = findAll(postRequestedFor(urlEqualTo(ADD_PATH)));
    assertEquals(1, requests.size());
    var rs =
        new com.fasterxml.jackson.databind.ObjectMapper()
            .readTree(requests.get(0).getBodyAsString())
            .get("relative_standing");

    assertEquals(0.9, rs.get("importance").asDouble(), 1e-6);
    assertFalse(rs.has("decay_factor"));
    assertFalse(rs.has("decay_function"));
    var decayNode = rs.get("decay");
    assertEquals(function, decayNode.get("function").asText());
    for (String key : List.of("rate_per_day", "zero_after_days", "scale_days")) {
      if (key.equals(parameterKey)) {
        assertEquals(Double.parseDouble(parameterValue), decayNode.get(key).asDouble(), 1e-9);
      } else {
        assertFalse(decayNode.has(key), "foreign parameter " + key + " must be absent");
      }
    }
  }

  @ParameterizedTest(name = "importance only {0}")
  @ValueSource(floats = {0.0f, 0.5f, 1.0f})
  void addWithoutDecayOmitsTheDecayObject(float importance, WireMockRuntimeInfo wm) {
    stubFor(post(ADD_PATH).willReturn(okJson(ADD_RESPONSE)));

    clientFor(wm)
        .addConversation(
            messageAt(null),
            new AddOptions()
                .withRelativeStanding(new RelativeStanding().withImportance(importance)));

    verify(
        postRequestedFor(urlEqualTo(ADD_PATH))
            .withRequestBody(new MatchesJsonPathPattern("$.relative_standing.importance"))
            .withRequestBody(notMatching(".*\"decay\".*")));
  }
}
