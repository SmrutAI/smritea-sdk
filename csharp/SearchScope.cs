// <copyright file="SearchScope.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Sdk;

/// <summary>
/// Filter for <c>SearchAsync</c>: narrows a search to one document or to one source type.
/// It carries no actor, because a search never selects by actor.
/// Use fluent <c>With*</c> methods for ergonomic construction:
/// <code>new SearchScope().WithDocumentId("doc_abc123").WithSourceType("document")</code>
/// </summary>
public sealed class SearchScope
{
    /// <summary>
    /// Gets the document ID that restricts the search to the memories of one document.
    /// It is a document id (<c>doc_...</c>) or your own document identifier. Max 255 characters.
    /// </summary>
    public string? DocumentId { get; private set; }

    /// <summary>
    /// Gets the source type. Accepted values: <c>"conversation"</c>, <c>"document"</c>, <c>"api"</c>.
    /// </summary>
    public string? SourceType { get; private set; }

    /// <summary>Sets the document ID.</summary>
    /// <param name="documentId">A document id, as returned by the add calls, or your own document identifier.</param>
    /// <returns>This <see cref="SearchScope"/> instance for fluent chaining.</returns>
    public SearchScope WithDocumentId(string documentId)
    {
        this.DocumentId = documentId;
        return this;
    }

    /// <summary>Sets the source type.</summary>
    /// <param name="sourceType">The source type (<c>"conversation"</c>, <c>"document"</c> or <c>"api"</c>).</param>
    /// <returns>This <see cref="SearchScope"/> instance for fluent chaining.</returns>
    public SearchScope WithSourceType(string sourceType)
    {
        this.SourceType = sourceType;
        return this;
    }
}
