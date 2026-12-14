// <copyright file="Message.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Sdk;

/// <summary>
/// One message of a conversation passed to <c>AddConversationAsync</c>.
/// The actor ID, actor type and content are required; the actor name and the event time are optional.
/// <code>new Message("alice", "user", "I moved to Berlin").WithActorName("Alice")</code>
/// </summary>
public sealed class Message
{
    /// <summary>
    /// Initializes a new instance of the <see cref="Message"/> class.
    /// </summary>
    /// <param name="actorId">The speaker's identifier. Max 64 characters.</param>
    /// <param name="actorType">The speaker's type. Accepted values: <c>"user"</c>, <c>"agent"</c>, <c>"system"</c>.</param>
    /// <param name="content">The message text.</param>
    public Message(string actorId, string actorType, string content)
    {
        ArgumentNullException.ThrowIfNull(actorId);
        ArgumentNullException.ThrowIfNull(actorType);
        ArgumentNullException.ThrowIfNull(content);
        this.ActorId = actorId;
        this.ActorType = actorType;
        this.Content = content;
    }

    /// <summary>Gets the speaker's identifier.</summary>
    public string ActorId { get; }

    /// <summary>Gets the speaker's type: <c>"user"</c>, <c>"agent"</c> or <c>"system"</c>.</summary>
    public string ActorType { get; }

    /// <summary>Gets the message text.</summary>
    public string Content { get; }

    /// <summary>Gets the speaker's display name. Optional.</summary>
    public string? ActorName { get; private set; }

    /// <summary>
    /// Gets when the message happened, as an RFC 3339 instant in UTC with whole seconds,
    /// for example <c>2026-05-20T18:05:00Z</c>. Optional; the server uses the current time when it is omitted.
    /// </summary>
    public string? EventOccurredAt { get; private set; }

    /// <summary>Sets the speaker's display name.</summary>
    /// <param name="actorName">The display name.</param>
    /// <returns>This <see cref="Message"/> instance for fluent chaining.</returns>
    public Message WithActorName(string actorName)
    {
        this.ActorName = actorName;
        return this;
    }

    /// <summary>Sets when the message happened.</summary>
    /// <param name="eventOccurredAt">RFC 3339 instant in UTC with whole seconds.</param>
    /// <returns>This <see cref="Message"/> instance for fluent chaining.</returns>
    public Message WithEventOccurredAt(string eventOccurredAt)
    {
        this.EventOccurredAt = eventOccurredAt;
        return this;
    }
}
