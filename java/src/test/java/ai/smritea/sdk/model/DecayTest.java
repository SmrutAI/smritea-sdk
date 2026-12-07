package ai.smritea.sdk.model;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;

import java.util.stream.Stream;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.Arguments;
import org.junit.jupiter.params.provider.MethodSource;

class DecayTest {

  static Stream<Arguments> validCases() {
    return Stream.of(
        Arguments.of("none", null, null, null),
        Arguments.of("exponential", 0.05, null, null),
        Arguments.of("linear", null, 90.0, null),
        Arguments.of("gaussian", null, null, 30.0));
  }

  @ParameterizedTest(name = "{0} accepts its own parameter")
  @MethodSource("validCases")
  void constructorAcceptsExactlyTheParameterOfTheFunction(
      String function, Double ratePerDay, Double zeroAfterDays, Double scaleDays) {
    Decay decay = new Decay(function, ratePerDay, zeroAfterDays, scaleDays);

    assertEquals(function, decay.getFunction());
    assertEquals(ratePerDay, decay.getRatePerDay());
    assertEquals(zeroAfterDays, decay.getZeroAfterDays());
    assertEquals(scaleDays, decay.getScaleDays());
  }

  static Stream<Arguments> invalidCases() {
    return Stream.of(
        Arguments.of("unknown function", "fast", null, null, null),
        Arguments.of("exponential without rate", "exponential", null, null, null),
        Arguments.of("exponential with zero rate", "exponential", 0.0, null, null),
        Arguments.of("exponential with negative rate", "exponential", -1.0, null, null),
        Arguments.of("exponential with NaN rate", "exponential", Double.NaN, null, null),
        Arguments.of(
            "exponential with infinite rate", "exponential", Double.POSITIVE_INFINITY, null, null),
        Arguments.of("exponential with foreign linear parameter", "exponential", 0.1, 5.0, null),
        Arguments.of("exponential with foreign gaussian parameter", "exponential", 0.1, null, 5.0),
        Arguments.of("exponential with only a foreign parameter", "exponential", null, 5.0, null),
        Arguments.of("linear without zero_after_days", "linear", null, null, null),
        Arguments.of("linear with zero zero_after_days", "linear", null, 0.0, null),
        Arguments.of("linear with foreign rate", "linear", 0.1, 90.0, null),
        Arguments.of("linear with foreign scale", "linear", null, 90.0, 3.0),
        Arguments.of("gaussian without scale_days", "gaussian", null, null, null),
        Arguments.of("gaussian with negative scale_days", "gaussian", null, null, -2.0),
        Arguments.of("gaussian with foreign rate", "gaussian", 0.1, null, 30.0),
        Arguments.of("gaussian with foreign zero_after_days", "gaussian", null, 90.0, 30.0),
        Arguments.of("none with rate", "none", 0.1, null, null),
        Arguments.of("none with zero_after_days", "none", null, 90.0, null),
        Arguments.of("none with scale_days", "none", null, null, 30.0));
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("invalidCases")
  void constructorRejectsMissingOrForeignParameter(
      String name, String function, Double ratePerDay, Double zeroAfterDays, Double scaleDays) {
    assertThrows(
        IllegalArgumentException.class,
        () -> new Decay(function, ratePerDay, zeroAfterDays, scaleDays),
        name);
  }

  @Test
  void constructorRejectsNullFunction() {
    assertThrows(NullPointerException.class, () -> new Decay(null, null, null, null));
  }

  @Test
  void factoriesSetOnlyTheirOwnParameter() {
    Decay none = Decay.none();
    assertEquals("none", none.getFunction());
    assertNull(none.getRatePerDay());
    assertNull(none.getZeroAfterDays());
    assertNull(none.getScaleDays());

    Decay exponential = Decay.exponential(0.05);
    assertEquals("exponential", exponential.getFunction());
    assertEquals(0.05, exponential.getRatePerDay());
    assertNull(exponential.getZeroAfterDays());
    assertNull(exponential.getScaleDays());

    Decay linear = Decay.linear(90.0);
    assertEquals("linear", linear.getFunction());
    assertNull(linear.getRatePerDay());
    assertEquals(90.0, linear.getZeroAfterDays());
    assertNull(linear.getScaleDays());

    Decay gaussian = Decay.gaussian(30.0);
    assertEquals("gaussian", gaussian.getFunction());
    assertNull(gaussian.getRatePerDay());
    assertNull(gaussian.getZeroAfterDays());
    assertEquals(30.0, gaussian.getScaleDays());
  }

  @ParameterizedTest(name = "{0}")
  @MethodSource("invalidFactoryCases")
  void factoriesRejectNonPositiveParameter(String name, Runnable factory) {
    assertThrows(IllegalArgumentException.class, factory::run, name);
  }

  static Stream<Arguments> invalidFactoryCases() {
    return Stream.of(
        Arguments.of("exponential(0)", (Runnable) () -> Decay.exponential(0)),
        Arguments.of("exponential(-0.5)", (Runnable) () -> Decay.exponential(-0.5)),
        Arguments.of("linear(0)", (Runnable) () -> Decay.linear(0)),
        Arguments.of("linear(-1)", (Runnable) () -> Decay.linear(-1)),
        Arguments.of("gaussian(0)", (Runnable) () -> Decay.gaussian(0)),
        Arguments.of("gaussian(-1)", (Runnable) () -> Decay.gaussian(-1)));
  }
}
