// <copyright file="Decay.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Sdk;

/// <summary>
/// Temporal decay of a memory: how its relevance falls as the memory ages.
/// The <see cref="Function"/> selects the curve, and exactly the one parameter that belongs to that
/// function must be set:
/// <list type="bullet">
/// <item><description><c>exponential</c>: <see cref="RatePerDay"/> (greater than 0). Bigger is faster decay.</description></item>
/// <item><description><c>linear</c>: <see cref="ZeroAfterDays"/> (greater than 0). Bigger is slower decay.</description></item>
/// <item><description><c>gaussian</c>: <see cref="ScaleDays"/> (greater than 0). Bigger is slower decay.</description></item>
/// <item><description><c>none</c>: no parameter. The memory does not decay.</description></item>
/// </list>
/// A missing parameter or a parameter that belongs to another function is rejected with an
/// <see cref="ArgumentException"/> before any request is sent.
/// <code>new Decay().WithFunction("exponential").WithRatePerDay(0.05f)</code>
/// </summary>
public sealed class Decay
{
    /// <summary>The wire value of the function that applies no decay.</summary>
    internal const string FunctionNone = "none";

    /// <summary>The wire value of the exponential decay function.</summary>
    internal const string FunctionExponential = "exponential";

    /// <summary>The wire value of the linear decay function.</summary>
    internal const string FunctionLinear = "linear";

    /// <summary>The wire value of the gaussian decay function.</summary>
    internal const string FunctionGaussian = "gaussian";

    /// <summary>Gets the decay function. Accepted values: "none", "exponential", "linear", "gaussian".</summary>
    public string? Function { get; private set; }

    /// <summary>Gets the exponential decay rate per day (greater than 0). Only for the "exponential" function.</summary>
    public float? RatePerDay { get; private set; }

    /// <summary>Gets the number of days after which the weight reaches 0 (greater than 0). Only for the "linear" function.</summary>
    public float? ZeroAfterDays { get; private set; }

    /// <summary>Gets the number of days at which the weight is about 0.37 (greater than 0). Only for the "gaussian" function.</summary>
    public float? ScaleDays { get; private set; }

    /// <summary>Sets the decay function.</summary>
    /// <param name="function">Accepted values: "none", "exponential", "linear", "gaussian".</param>
    /// <returns>The current instance for method chaining.</returns>
    public Decay WithFunction(string function)
    {
        this.Function = function;
        return this;
    }

    /// <summary>Sets the exponential decay rate per day. Only valid with the "exponential" function.</summary>
    /// <param name="ratePerDay">Greater than 0. Bigger is faster decay.</param>
    /// <returns>The current instance for method chaining.</returns>
    public Decay WithRatePerDay(float ratePerDay)
    {
        this.RatePerDay = ratePerDay;
        return this;
    }

    /// <summary>Sets the days after which the weight reaches 0. Only valid with the "linear" function.</summary>
    /// <param name="zeroAfterDays">Greater than 0. Bigger is slower decay.</param>
    /// <returns>The current instance for method chaining.</returns>
    public Decay WithZeroAfterDays(float zeroAfterDays)
    {
        this.ZeroAfterDays = zeroAfterDays;
        return this;
    }

    /// <summary>Sets the days at which the weight is about 0.37. Only valid with the "gaussian" function.</summary>
    /// <param name="scaleDays">Greater than 0. Bigger is slower decay.</param>
    /// <returns>The current instance for method chaining.</returns>
    public Decay WithScaleDays(float scaleDays)
    {
        this.ScaleDays = scaleDays;
        return this;
    }

    /// <summary>
    /// Checks that the function is known and that exactly the parameter of that function is set,
    /// finite and greater than 0.
    /// </summary>
    /// <exception cref="ArgumentException">Thrown when the function is missing or unknown, the parameter of the function is missing or not a finite number greater than 0, or a parameter of another function is set.</exception>
    internal void Validate()
    {
        if (this.Function is null)
        {
            throw new ArgumentException("decay.function is required", nameof(this.Function));
        }

        var required = this.Function switch
        {
            FunctionNone => null,
            FunctionExponential => "rate_per_day",
            FunctionLinear => "zero_after_days",
            FunctionGaussian => "scale_days",
            _ => throw new ArgumentException(
                $"decay.function must be one of none, exponential, linear, gaussian, got '{this.Function}'",
                nameof(this.Function)),
        };

        this.CheckParameter("rate_per_day", this.RatePerDay, required);
        this.CheckParameter("zero_after_days", this.ZeroAfterDays, required);
        this.CheckParameter("scale_days", this.ScaleDays, required);
        if (required is not null && !this.IsSet(required))
        {
            throw new ArgumentException($"decay.{required} is required when decay.function is {this.Function}", required);
        }
    }

    private bool IsSet(string parameter) => parameter switch
    {
        "rate_per_day" => this.RatePerDay.HasValue,
        "zero_after_days" => this.ZeroAfterDays.HasValue,
        _ => this.ScaleDays.HasValue,
    };

    private void CheckParameter(string name, float? value, string? required)
    {
        if (value is null)
        {
            return;
        }

        if (name != required)
        {
            throw new ArgumentException($"decay.{name} must not be set when decay.function is {this.Function}", name);
        }

        if (!float.IsFinite(value.Value) || value.Value <= 0f)
        {
            throw new ArgumentException($"decay.{name} must be a finite number greater than 0", name);
        }
    }
}
