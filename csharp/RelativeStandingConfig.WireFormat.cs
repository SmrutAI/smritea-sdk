// <copyright file="RelativeStandingConfig.WireFormat.cs" company="Bytonomics LLP">
// Copyright (c) Bytonomics LLP. All rights reserved.
// </copyright>

namespace Smritea.Internal.Autogen.Model;

using Newtonsoft.Json;

/// <summary>
/// Hand-written half of the generated <see cref="RelativeStandingConfig"/>. It lives outside
/// <c>_internal/autogen</c> so a regeneration never overwrites it.
/// The generator declares <c>Importance</c> as a non-nullable <c>decimal</c> with
/// <c>EmitDefaultValue = false</c>, so a plain serialization drops an explicit <c>0</c> and the server then
/// applies its default (importance 1.0) instead of the value the caller chose.
/// <see cref="RelativeStandingConfigConverter"/> writes the importance when it is non-zero or was set explicitly.
/// If the generator ever emits this field as nullable, the flag stays correct and this file can be deleted.
/// </summary>
// TODO: Remove this partial class, RelativeStandingConfigConverter and the flag assignments in SmriteaClient.cs
// once the generator emits nullable value types (decimal?) for optional fields, for example through an
// x-nullable spec marker or a template override. The change must not alter the public SDK contract:
// RelativeStanding and the With* builders keep the same signatures for SDK users.
[JsonConverter(typeof(RelativeStandingConfigConverter))]
public partial class RelativeStandingConfig
{
    /// <summary>Gets or sets a value indicating whether <see cref="Importance"/> was chosen by the caller, so a <c>0</c> must still be sent.</summary>
    internal bool ImportanceIsSet { get; set; }
}
