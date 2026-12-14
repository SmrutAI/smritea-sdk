// <copyright file="AddOptions.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Sdk;

/// <summary>
/// Builder-style options shared by the <c>AddAsync</c> (document) and <c>AddConversationAsync</c> methods.
/// Use fluent <c>With*</c> methods for ergonomic construction:
/// <code>new AddOptions().WithDocumentIdentifier("handbook-2026").WithMetadata(new Dictionary&lt;string, object&gt; { ["team"] = "ops" })</code>
/// </summary>
public sealed class AddOptions
{
    /// <summary>
    /// Gets the caller-chosen identifier of the document. For <c>AddAsync</c> it names the document;
    /// for <c>AddConversationAsync</c> it names the conversation's document. Omitted: the server generates one.
    /// </summary>
    public string? DocumentIdentifier { get; private set; }

    /// <summary>Gets the arbitrary key-value metadata.</summary>
    public Dictionary<string, object>? Metadata { get; private set; }

    /// <summary>Gets the importance and temporal decay configuration.</summary>
    public RelativeStanding? RelativeStanding { get; private set; }

    /// <summary>Sets the caller-chosen document identifier.</summary>
    /// <param name="documentIdentifier">The identifier of the document.</param>
    /// <returns>The current instance for method chaining.</returns>
    public AddOptions WithDocumentIdentifier(string documentIdentifier)
    {
        this.DocumentIdentifier = documentIdentifier;
        return this;
    }

    /// <summary>Sets the metadata dictionary attached to the content.</summary>
    /// <param name="metadata">Arbitrary key-value pairs to store alongside the content.</param>
    /// <returns>The current instance for method chaining.</returns>
    public AddOptions WithMetadata(Dictionary<string, object> metadata)
    {
        this.Metadata = metadata;
        return this;
    }

    /// <summary>Sets importance and temporal decay configuration.</summary>
    /// <param name="relativeStanding">The relative standing configuration.</param>
    /// <returns>The current instance for method chaining.</returns>
    public AddOptions WithRelativeStanding(RelativeStanding relativeStanding)
    {
        this.RelativeStanding = relativeStanding;
        return this;
    }
}
