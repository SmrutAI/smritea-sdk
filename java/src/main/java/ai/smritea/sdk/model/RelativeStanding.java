package ai.smritea.sdk.model;

/**
 * Importance and decay configuration for a memory.
 *
 * <p>Controls how the memory's relevance score decays over time in search results. All fields are
 * optional; an omitted importance uses the server default (1.0), and an omitted decay uses the
 * server default decay.
 *
 * <p>Usage example:
 *
 * <pre>{@code
 * new RelativeStanding()
 *     .withImportance(0.9f)
 *     .withDecay(Decay.exponential(0.05));
 * }</pre>
 *
 * <p>The wire form of that example is {@code {"importance": 0.9, "decay": {"function":
 * "exponential", "rate_per_day": 0.05}}}.
 */
public final class RelativeStanding {
  private Float importance;
  private Decay decay;

  /** Creates a new RelativeStanding with all fields unset. */
  public RelativeStanding() {}

  /**
   * Sets the importance score (0.0–1.0). Higher = ranks higher in search.
   *
   * @param importance the importance score
   * @return this instance for chaining
   */
  public RelativeStanding withImportance(Float importance) {
    this.importance = importance;
    return this;
  }

  /**
   * Sets the decay curve and its parameter. See {@link Decay} for the functions and the parameter
   * each one needs.
   *
   * @param decay the decay configuration
   * @return this instance for chaining
   */
  public RelativeStanding withDecay(Decay decay) {
    this.decay = decay;
    return this;
  }

  /** Returns the importance score. */
  public Float getImportance() {
    return importance;
  }

  /** Returns the decay configuration. */
  public Decay getDecay() {
    return decay;
  }
}
