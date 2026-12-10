"""Public-facing data types for the smritea SDK.

Return types (Memory, SearchResult) are the auto-generated pydantic models from
``smritea._internal.autogen`` — re-exported here as canonical SDK names so that
callers can ``from smritea import Memory`` without knowing about ``_internal``.

Input option types (AddMemoryOptions, SearchOptions) are new classes that do not
exist in the auto-gen SDK; they are defined here as pydantic models.
"""

from __future__ import annotations

from typing import Any, Literal

from pydantic import BaseModel, model_validator

from smritea._internal.autogen.smritea_cloud_sdk.models import (
    CreateMemoryResponse as MemoryCreationResult,
)
from smritea._internal.autogen.smritea_cloud_sdk.models import (
    MemoryResponse as Memory,
)
from smritea._internal.autogen.smritea_cloud_sdk.models import (
    SearchMemoriesResponse,
)
from smritea._internal.autogen.smritea_cloud_sdk.models import (
    SearchMemoryResponse as SearchResult,
)

# ---------------------------------------------------------------------------
# Re-export auto-gen return types under canonical SDK names.
# These are the real pydantic model classes produced by the openapi-generator.
# Regenerated from the platform's OpenAPI spec via: make generate-public-sdk
# ---------------------------------------------------------------------------
# MemoryCreationResult is the response from add(). Contains all memories
# created from the extracted facts (memories[]), plus extraction metadata:
# facts_extracted, skipped_count, updated_count.
# ---------------------------------------------------------------------------

__all__ = [
    "MemoryCreationResult",
    "Memory",
    "SearchResult",
    "SearchMemoriesResponse",
    "MemoryScope",
    "Decay",
    "DecayFunction",
    "RelativeStanding",
]


# ---------------------------------------------------------------------------
# Input option types — new classes that don't exist in the auto-gen SDK.
# Defined as pydantic models for validation and IDE autocomplete.
# ---------------------------------------------------------------------------


class MemoryScope(BaseModel):
    """Scope fields for actor and conversation context.

    All fields are optional. Supply only the fields relevant to your operation:

    - **add**: set ``actor_id`` + ``actor_type`` to attribute the memory to a specific
      actor, and ``conversation_id`` to link it to a conversation thread.
    - **search**: set ``actor_id`` + ``actor_type`` to restrict results to a single actor,
      or ``participant_ids`` to find memories from conversations where **all** listed actors
      participated (AND semantics — minimum 2 IDs required).
    """

    actor_id: str | None = None
    """Identifier for the actor (user, agent, or system) associated with this memory.
    Must be set together with ``actor_type``; max 64 characters."""

    actor_type: str | None = None
    """Role of the actor. Accepted values: ``"user"``, ``"agent"``, ``"system"``.
    Must be set together with ``actor_id``."""

    actor_name: str | None = None
    """Display name of the actor. Optional — used for human-readable labels; max 255 characters."""

    conversation_id: str | None = None
    """Conversation thread this memory belongs to or should be searched within; max 64 characters.
    Cannot be combined with ``participant_ids``: a search that sets both is rejected with
    HTTP 400."""

    source_type: str | None = None
    """Origin of the memory. Accepted values: ``"conversation"``, ``"document"``, ``"api"``.
    Defaults to ``"api"`` when omitted."""

    participant_ids: list[str] | None = None
    """Search across conversations where **all** listed actors participated (AND semantics).
    The service expands this list into the matching conversation IDs before querying.
    One ID selects every conversation that actor took part in. Each ID must be 1–64 characters.
    Cannot be combined with ``conversation_id``: a search that sets both is rejected with
    HTTP 400. Only relevant for ``search`` — ignored on ``add``."""


DecayFunction = Literal["none", "exponential", "linear", "gaussian"]
"""Decay curve shape. ``"none"`` keeps the memory at full weight at every age."""

_DECAY_PARAMETER_NAMES = ("rate_per_day", "zero_after_days", "scale_days")
_DECAY_PARAMETER_BY_FUNCTION: dict[str, str | None] = {
    "none": None,
    "exponential": "rate_per_day",
    "linear": "zero_after_days",
    "gaussian": "scale_days",
}


class Decay(BaseModel):
    """Temporal decay of a memory: the curve shape and the one parameter that belongs to it.

    Set exactly the parameter that belongs to ``function``; every other parameter must stay
    ``None``:

    - ``"exponential"``: ``rate_per_day`` (> 0). Weight is ``e^(-rate_per_day * age_days)``.
    - ``"linear"``: ``zero_after_days`` (> 0). Weight is
      ``max(0, 1 - age_days / zero_after_days)``.
    - ``"gaussian"``: ``scale_days`` (> 0). Weight is ``e^(-(age_days / scale_days)^2)``.
    - ``"none"``: no parameter.

    A missing parameter, a parameter of another function, or a value that is not greater
    than 0 raises ``pydantic.ValidationError`` (a ``ValueError``) before any request is sent.
    """

    function: DecayFunction
    """Decay curve shape: ``"none"``, ``"exponential"``, ``"linear"`` or ``"gaussian"``."""
    rate_per_day: float | None = None
    """Exponential only. Bigger = faster decay. Must be greater than 0."""
    zero_after_days: float | None = None
    """Linear only. Age in days at which the weight reaches 0. Bigger = slower decay.
    Must be greater than 0."""
    scale_days: float | None = None
    """Gaussian only. Age in days at which the weight is about 0.37. Bigger = slower decay.
    Must be greater than 0."""

    @model_validator(mode="after")
    def check_parameter(self) -> Decay:
        """Require exactly the parameter that belongs to ``function``, greater than 0."""
        wanted = _DECAY_PARAMETER_BY_FUNCTION[self.function]
        for name in _DECAY_PARAMETER_NAMES:
            value = getattr(self, name)
            if name != wanted:
                if value is not None:
                    raise ValueError(f"decay function {self.function!r} does not take {name}")
                continue
            if value is None:
                raise ValueError(f"decay function {self.function!r} requires {name}")
            if value <= 0:
                raise ValueError(f"{name} must be greater than 0")
        return self


class RelativeStanding(BaseModel):
    """Importance and temporal decay configuration for a memory.

    Controls how the memory's relevance score decays over time in search results.
    All fields are optional — omitted fields use server defaults (importance=1.0; the app
    decay applies, else the system decay).
    """

    importance: float | None = None
    """How important is this memory (0.0–1.0). Higher = ranks higher in search."""
    decay: Decay | None = None
    """Temporal decay of the memory, for example
    ``Decay(function="exponential", rate_per_day=0.05)``. See ``Decay``."""


class AddOptions(BaseModel):
    """Options for SmriteaClient.add()."""

    scope: MemoryScope | None = None
    metadata: dict[str, Any] | None = None
    event_occurred_at: str | None = None
    """When the content happened or was written, as an Instant string: RFC 3339, UTC, suffix Z,
    whole seconds, for example ``"2026-05-20T18:05:00Z"``. Relative words in the content, such as
    "yesterday", are resolved from it. When an extracted fact states no date of its own, this time
    becomes the memory's ``active_from``. When omitted, relative words resolve from the server's
    current time and ``active_from`` stays empty for such a fact. A fraction of a second is
    truncated; a UTC offset (``+00:00`` included) or any other form is rejected with HTTP 400
    (code ``INVALID_INSTANT``)."""
    relative_standing: RelativeStanding | None = None
    """Importance and temporal decay configuration for this memory."""


class SearchOptions(BaseModel):
    """Options for SmriteaClient.search().

    Every time option is an Instant string: RFC 3339, UTC, suffix Z, whole seconds, for example
    ``"2026-06-01T00:00:00Z"``. The letters T and Z are upper case. A fraction of a second is
    truncated; a UTC offset (``+00:00`` included) or any other form is rejected with HTTP 400
    (code ``INVALID_INSTANT``).
    """

    scope: MemoryScope | None = None
    limit: int | None = None
    graph_depth: int | None = None
    from_time: str | None = None
    """Instant string — start of a Time filter, for example ``"2026-01-01T00:00:00Z"``. Returns
    memories whose Validity window overlaps [from_time, infinity). Can be used alone (open-ended).
    With to_time the range is [from_time, to_time], and from_time must be on or before to_time.
    Cannot be combined with valid_at."""
    to_time: str | None = None
    """Instant string — end of a Time filter (inclusive), for example ``"2026-06-30T23:59:59Z"``.
    Returns memories whose Validity window overlaps (-infinity, to_time]. Can be used alone
    (open-ended). With from_time the range is [from_time, to_time]. Cannot be combined with
    valid_at."""
    valid_at: str | None = None
    """Instant string — Reference time, for example ``"2026-06-01T09:30:00Z"``: return memories
    whose Validity window covers this Instant. A memory with no start and no end matches every
    valid_at. Cannot be combined with from_time or to_time."""
    method: str | None = None
    """Search method override. Accepted values: ``"quick_search"``, ``"deep_search"``,
    ``"context_aware_search"``. Defaults to app config if omitted."""
    reranker_type: str | None = None
    """Reranker override. Accepted values: ``"rrf_temporal"``, ``"rrf"``, ``"temporal"``,
    ``"node_distance"``, ``"mmr"``, ``"cross_encoder"``, ``"cross_encoder_temporal"``. Only
    applies to deep_search. Defaults to app config if omitted."""
    metadata_filter: dict[str, Any] | None = None
    """MongoDB-style operator DSL for filtering search results by their metadata.
    Supports ``$eq``, ``$ne``, ``$gt``, ``$gte``, ``$lt``, ``$lte``, ``$in``, ``$nin``,
    ``$and``, ``$or``, ``$not``, and wildcard ``"*"``.
    Values must be str, int, or float — booleans and nested objects are rejected.
    Simple equality: ``{"department": "engineering"}``
    Range: ``{"level": {"$gte": 4}}``
    Logical: ``{"$and": [{"department": "eng"}, {"level": {"$gt": 3}}]}``
    Note: ``$contains`` is not supported. A search that uses it is rejected with HTTP 422
    (code ``CONTAINS_NOT_SUPPORTED``).
    ``None`` = no metadata filtering."""
