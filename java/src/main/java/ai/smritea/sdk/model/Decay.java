package ai.smritea.sdk.model;

import java.util.Objects;

/**
 * Decay curve of a memory's relevance score over time, part of {@link RelativeStanding}.
 *
 * <p>The {@code function} selects the curve, and exactly the parameter that belongs to that
 * function must be set; every other parameter must be {@code null}:
 *
 * <table>
 *   <caption>Decay functions and their parameters</caption>
 *   <tr><th>function</th><th>parameter</th><th>constraint</th></tr>
 *   <tr><td>{@code none}</td><td>none</td><td>no parameter</td></tr>
 *   <tr><td>{@code exponential}</td><td>{@code ratePerDay}</td><td>greater than 0</td></tr>
 *   <tr><td>{@code linear}</td><td>{@code zeroAfterDays}</td><td>greater than 0</td></tr>
 *   <tr><td>{@code gaussian}</td><td>{@code scaleDays}</td><td>greater than 0</td></tr>
 * </table>
 *
 * <p>The constructor and the factory methods reject a missing or foreign parameter with an {@link
 * IllegalArgumentException}, before any network call.
 *
 * <p>Usage example:
 *
 * <pre>{@code
 * Decay.exponential(0.05);
 * Decay.linear(90.0);
 * Decay.gaussian(30.0);
 * Decay.none();
 * }</pre>
 */
public final class Decay {

  /** Wire value of the function that applies no decay. */
  public static final String FUNCTION_NONE = "none";

  /** Wire value of the exponential function; needs {@code ratePerDay}. */
  public static final String FUNCTION_EXPONENTIAL = "exponential";

  /** Wire value of the linear function; needs {@code zeroAfterDays}. */
  public static final String FUNCTION_LINEAR = "linear";

  /** Wire value of the gaussian function; needs {@code scaleDays}. */
  public static final String FUNCTION_GAUSSIAN = "gaussian";

  private final String function;
  private final Double ratePerDay;
  private final Double zeroAfterDays;
  private final Double scaleDays;

  /**
   * Creates a decay and validates it.
   *
   * @param function one of "none", "exponential", "linear", "gaussian"
   * @param ratePerDay required (greater than 0) for "exponential", otherwise must be null
   * @param zeroAfterDays required (greater than 0) for "linear", otherwise must be null
   * @param scaleDays required (greater than 0) for "gaussian", otherwise must be null
   * @throws IllegalArgumentException if the function is missing or unknown, if its parameter is
   *     missing or not greater than 0, or if a parameter that belongs to another function is set
   */
  public Decay(String function, Double ratePerDay, Double zeroAfterDays, Double scaleDays) {
    validate(function, ratePerDay, zeroAfterDays, scaleDays);
    this.function = function;
    this.ratePerDay = ratePerDay;
    this.zeroAfterDays = zeroAfterDays;
    this.scaleDays = scaleDays;
  }

  /**
   * Creates a decay that applies no decay.
   *
   * @return the decay
   */
  public static Decay none() {
    return new Decay(FUNCTION_NONE, null, null, null);
  }

  /**
   * Creates an exponential decay.
   *
   * @param ratePerDay the decay rate per day, greater than 0
   * @return the decay
   * @throws IllegalArgumentException if {@code ratePerDay} is not greater than 0
   */
  public static Decay exponential(double ratePerDay) {
    return new Decay(FUNCTION_EXPONENTIAL, ratePerDay, null, null);
  }

  /**
   * Creates a linear decay.
   *
   * @param zeroAfterDays the number of days after which the score reaches zero, greater than 0
   * @return the decay
   * @throws IllegalArgumentException if {@code zeroAfterDays} is not greater than 0
   */
  public static Decay linear(double zeroAfterDays) {
    return new Decay(FUNCTION_LINEAR, null, zeroAfterDays, null);
  }

  /**
   * Creates a gaussian decay.
   *
   * @param scaleDays the scale of the curve in days, greater than 0
   * @return the decay
   * @throws IllegalArgumentException if {@code scaleDays} is not greater than 0
   */
  public static Decay gaussian(double scaleDays) {
    return new Decay(FUNCTION_GAUSSIAN, null, null, scaleDays);
  }

  /** Returns the decay function name. */
  public String getFunction() {
    return function;
  }

  /** Returns the decay rate per day, or null when the function is not "exponential". */
  public Double getRatePerDay() {
    return ratePerDay;
  }

  /** Returns the days until the score reaches zero, or null when the function is not "linear". */
  public Double getZeroAfterDays() {
    return zeroAfterDays;
  }

  /** Returns the scale of the curve in days, or null when the function is not "gaussian". */
  public Double getScaleDays() {
    return scaleDays;
  }

  private static void validate(
      String function, Double ratePerDay, Double zeroAfterDays, Double scaleDays) {
    Objects.requireNonNull(function, "decay function is required");
    switch (function) {
      case FUNCTION_NONE:
        requireOnly(function, null, ratePerDay, zeroAfterDays, scaleDays);
        break;
      case FUNCTION_EXPONENTIAL:
        requireOnly(function, "ratePerDay", ratePerDay, zeroAfterDays, scaleDays);
        break;
      case FUNCTION_LINEAR:
        requireOnly(function, "zeroAfterDays", zeroAfterDays, ratePerDay, scaleDays);
        break;
      case FUNCTION_GAUSSIAN:
        requireOnly(function, "scaleDays", scaleDays, ratePerDay, zeroAfterDays);
        break;
      default:
        throw new IllegalArgumentException(
            "unknown decay function '"
                + function
                + "': expected none, exponential, linear or gaussian");
    }
  }

  /**
   * Checks that the one parameter of the function is set and greater than 0, and that the foreign
   * parameters are null.
   *
   * @param function the decay function name
   * @param ownName the name of the parameter of the function, or null when the function has none
   * @param own the value of that parameter
   * @param foreign the values of the parameters that belong to other functions
   */
  private static void requireOnly(String function, String ownName, Double own, Double... foreign) {
    if (ownName == null) {
      if (own != null) {
        throw new IllegalArgumentException("decay function 'none' takes no parameter");
      }
    } else if (own == null || !(own > 0) || Double.isInfinite(own)) {
      throw new IllegalArgumentException(
          "decay function '" + function + "' requires " + ownName + " greater than 0");
    }
    for (Double other : foreign) {
      if (other != null) {
        throw new IllegalArgumentException(
            "decay function '" + function + "' does not take the parameter that was set");
      }
    }
  }
}
