// <copyright file="RelativeStandingConfigConverter.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Internal.Autogen.Model;

using Newtonsoft.Json;

/// <summary>
/// Writes a <see cref="RelativeStandingConfig"/> as the server expects it: <c>importance</c> is sent when it
/// is non-zero or was set explicitly, so an explicit <c>0</c> ("lowest importance") reaches the server instead
/// of being replaced by its default. The <c>decay</c> object is written when present.
/// Reading is not handled here, so response bodies use the default deserialization.
/// </summary>
// TODO: Remove this converter, the RelativeStandingConfig partial class and the flag assignments in
// SmriteaClient.cs once the generator emits nullable value types (decimal?) for optional fields, for example
// through an x-nullable spec marker or a template override. The change must not alter the public SDK
// contract: RelativeStanding and the With* builders keep the same signatures for SDK users.
internal sealed class RelativeStandingConfigConverter : JsonConverter<RelativeStandingConfig>
{
    /// <inheritdoc/>
    public override bool CanRead => false;

    /// <inheritdoc/>
    public override void WriteJson(JsonWriter writer, RelativeStandingConfig? value, JsonSerializer serializer)
    {
        if (value is null)
        {
            writer.WriteNull();
            return;
        }

        writer.WriteStartObject();

        if (value.Decay is not null)
        {
            writer.WritePropertyName("decay");
            serializer.Serialize(writer, value.Decay);
        }

        if (value.ImportanceIsSet || value.Importance != 0)
        {
            writer.WritePropertyName("importance");
            writer.WriteValue(value.Importance);
        }

        writer.WriteEndObject();
    }

    /// <inheritdoc/>
    public override RelativeStandingConfig ReadJson(
        JsonReader reader,
        Type objectType,
        RelativeStandingConfig? existingValue,
        bool hasExistingValue,
        JsonSerializer serializer)
    {
        throw new NotSupportedException("RelativeStandingConfigConverter only writes JSON.");
    }
}
