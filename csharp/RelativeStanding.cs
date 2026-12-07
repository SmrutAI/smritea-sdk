// <copyright file="RelativeStanding.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Sdk;

/// <summary>
/// Importance and temporal decay configuration for a memory.
/// Controls how the memory's relevance score decays over time in search results.
/// All fields are optional; an omitted importance uses the server default of 1.0, and an omitted
/// <see cref="Smritea.Sdk.Decay"/> uses the server default decay.
/// <code>new RelativeStanding().WithImportance(0.9f).WithDecay(new Decay().WithFunction("exponential").WithRatePerDay(0.05f))</code>
/// </summary>
public sealed class RelativeStanding
{
    /// <summary>Gets the importance score (0.0-1.0). Higher = ranks higher in search.</summary>
    public float? Importance { get; private set; }

    /// <summary>Gets the temporal decay: the function and exactly the one parameter that belongs to it.</summary>
    public Decay? Decay { get; private set; }

    /// <summary>Sets the importance score (0.0-1.0).</summary>
    /// <param name="importance">Memory importance — higher values rank higher in search results.</param>
    /// <returns>The current instance for method chaining.</returns>
    public RelativeStanding WithImportance(float importance)
    {
        this.Importance = importance;
        return this;
    }

    /// <summary>Sets the temporal decay.</summary>
    /// <param name="decay">The decay function with its one parameter.</param>
    /// <returns>The current instance for method chaining.</returns>
    public RelativeStanding WithDecay(Decay decay)
    {
        this.Decay = decay;
        return this;
    }
}
