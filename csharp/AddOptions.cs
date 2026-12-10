// <copyright file="AddOptions.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Sdk;

/// <summary>
/// Builder-style options for the AddAsync method.
/// Use fluent <c>With*</c> methods for ergonomic construction:
/// <code>new AddOptions().WithScope(new MemoryScope().WithActorId("alice").WithActorType("user"))</code>
/// </summary>
public sealed class AddOptions
{
    /// <summary>Gets the scope containing actor and conversation context.</summary>
    public MemoryScope? Scope { get; private set; }

    /// <summary>Gets the arbitrary key-value metadata.</summary>
    public Dictionary<string, object>? Metadata { get; private set; }

    /// <summary>
    /// Gets when the content happened or was written, as canonical Instant text: RFC 3339, UTC, suffix <c>Z</c>,
    /// whole seconds, for example <c>2026-05-20T18:05:00Z</c>. Relative words in the content, such as "yesterday",
    /// are resolved from it. When an extracted fact states no date of its own, this time becomes the memory's
    /// <c>ActiveFrom</c>. When omitted, relative words resolve from the server's current time and <c>ActiveFrom</c>
    /// stays empty for such a fact. A fraction of a second is truncated, not rejected. A UTC offset
    /// (<c>+00:00</c> included) or any other malformed text is rejected with HTTP 400 and code <c>INVALID_INSTANT</c>.
    /// </summary>
    public string? EventOccurredAt { get; private set; }

    /// <summary>Gets the importance and temporal decay configuration.</summary>
    public RelativeStanding? RelativeStanding { get; private set; }

    /// <summary>Sets the scope containing actor and conversation context.</summary>
    /// <param name="scope">The scope object grouping actor and conversation fields.</param>
    /// <returns>The current instance for method chaining.</returns>
    public AddOptions WithScope(MemoryScope scope)
    {
        this.Scope = scope;
        return this;
    }

    /// <summary>Sets the metadata dictionary attached to the memory.</summary>
    /// <param name="metadata">Arbitrary key-value pairs to store alongside the memory.</param>
    /// <returns>The current instance for method chaining.</returns>
    public AddOptions WithMetadata(Dictionary<string, object> metadata)
    {
        this.Metadata = metadata;
        return this;
    }

    /// <summary>Sets when the content happened or was written, as canonical Instant text.
    /// Relative temporal expressions like "last year" are resolved from it. When omitted, they resolve from
    /// the server's current time and <c>ActiveFrom</c> stays empty for a fact that states no date.
    /// The text is sent as given and never converted.</summary>
    /// <param name="eventOccurredAt">Canonical Instant text: RFC 3339, UTC, suffix <c>Z</c>, whole seconds, for example <c>2026-05-20T18:05:00Z</c>. A fraction is truncated. A UTC offset (<c>+00:00</c> included) or other malformed text is rejected with code <c>INVALID_INSTANT</c>.</param>
    /// <returns>The current instance for method chaining.</returns>
    public AddOptions WithEventOccurredAt(string eventOccurredAt)
    {
        this.EventOccurredAt = eventOccurredAt;
        return this;
    }

    /// <summary>Sets importance and temporal decay configuration for this memory.</summary>
    /// <param name="relativeStanding">The relative standing configuration.</param>
    /// <returns>The current instance for method chaining.</returns>
    public AddOptions WithRelativeStanding(RelativeStanding relativeStanding)
    {
        this.RelativeStanding = relativeStanding;
        return this;
    }
}
