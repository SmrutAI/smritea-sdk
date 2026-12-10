"""SmriteaClient — main entry point for the smritea Python SDK."""

from __future__ import annotations

import json
import random
import re
import time
from typing import Any, Callable, NoReturn, TypeVar

import urllib3

from smritea._http_client import _default_pool_manager, _supplied_pool_manager
from smritea._internal.autogen.smritea_cloud_sdk import ApiClient, Configuration
from smritea._internal.autogen.smritea_cloud_sdk.api.sdk_memory_api import SDKMemoryApi
from smritea._internal.autogen.smritea_cloud_sdk.exceptions import ApiException
from smritea._internal.autogen.smritea_cloud_sdk.models import (
    CreateMemoryRequest,
    DecayConfig,
    RelativeStandingConfig,
    SearchMemoryRequest,
)
from smritea._internal.autogen.smritea_cloud_sdk.models import (
    MemoryScope as AutogenMemoryScope,
)
from smritea.exceptions import (
    SmriteaBadRequestError,
    SmriteaConflictError,
    SmriteaError,
    SmriteaForbiddenError,
    SmriteaNotFoundError,
    SmriteaPaymentRequiredError,
    SmriteaTooManyRequestsError,
    SmriteaUnauthorizedError,
    SmriteaUnprocessableError,
    extract_request_id,
)
from smritea.types import Memory, MemoryCreationResult, MemoryScope, RelativeStanding, SearchResult

DEFAULT_TIMEOUT_SECONDS = 10.0
"""Total time budget, in seconds, of one HTTP exchange sent by the SDK-built HTTP client."""

_T = TypeVar("_T")
_RETRY_CAP_SECONDS = 30.0
_TRACE_ID_PATTERN = re.compile(r"[A-Za-z0-9._:-]{8,100}")
_TRACE_ID_ERROR = (
    "trace_id must be 8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or hyphen"
)


class SmriteaClient:
    """Python SDK client for smritea AI memory system.

    Example::

        client = SmriteaClient(api_key='smrt_<prefix>_<secret>', app_id='app_xyz')
        client.add('I love hiking', scope=MemoryScope(actor_id='alice', actor_type='user'))
        scope = MemoryScope(actor_id='alice', actor_type='user')
        results = client.search('outdoor activities', scope=scope)
    """

    def __init__(
        self,
        api_key: str,
        app_id: str,
        base_url: str = "https://api-us.smritea.ai",
        max_retries: int = 2,
        trace_id: str | None = None,
        http_client: urllib3.PoolManager | None = None,
    ) -> None:
        """Initialise the smritea client.

        Args:
            api_key: Your smritea API key (starts with smrt_).
            app_id: The app ID to use for all memory operations.
            base_url: Override the default API base URL.
            max_retries: Automatic retries on HTTP 429. Uses Retry-After header
                when provided, otherwise exponential backoff with jitter (capped
                at 30 s). Set to 0 to disable auto-retry. A negative value is
                treated as 0. Default: 2.
            trace_id: Optional Trace ID sent as the X-Trace-ID header on every
                request. Must be 8-100 characters of A-Z, a-z, 0-9, dot, underscore,
                colon or hyphen. Default: None (the server assigns one).
            http_client: Optional urllib3 PoolManager (or a subclass such as
                ProxyManager) that sends every request. Use it to set your own proxy,
                TLS, timeout or pool settings. The SDK adds no timeout to it, so
                the timeout of this PoolManager applies (none if you set none), and
                the client does not close it.
                Default: None (the SDK builds its own, with a timeout of
                DEFAULT_TIMEOUT_SECONDS, 10 s: the connection and the response
                headers must arrive within it, and the response body may not stall
                for longer than it; a body that keeps sending data is not cut off).
                The SDK does not retry a timeout, and a retry after HTTP 429 gets
                a fresh timeout. A timeout surfaces as SmriteaError.

        Raises:
            ValueError: If trace_id is set and does not match the allowed format.
        """
        if trace_id is not None and not _TRACE_ID_PATTERN.fullmatch(trace_id):
            raise ValueError(_TRACE_ID_ERROR)
        self._app_id = app_id
        self._max_retries = max(0, max_retries)
        configuration = Configuration(host=base_url)
        configuration.api_key["ApiKeyAuth"] = api_key
        self._api_client = ApiClient(configuration)
        rest_client = self._api_client.rest_client
        if http_client is not None:
            rest_client.pool_manager = _supplied_pool_manager(http_client)
        else:
            rest_client.pool_manager = _default_pool_manager(
                rest_client.pool_manager, DEFAULT_TIMEOUT_SECONDS
            )
        if trace_id is not None:
            self._api_client.set_default_header("X-Trace-ID", trace_id)
        self._memory_api = SDKMemoryApi(self._api_client)

    # ------------------------------------------------------------------
    # Public API
    # ------------------------------------------------------------------

    def add(
        self,
        content: str,
        *,
        scope: MemoryScope | None = None,
        metadata: dict[str, Any] | None = None,
        event_occurred_at: str | None = None,
        relative_standing: RelativeStanding | None = None,
    ) -> MemoryCreationResult:
        """Add a new memory.

        Args:
            content: The memory content to store.
            scope: Optional MemoryScope object for actor and conversation context.
            metadata: Optional key-value metadata attached to the memory. Values must be
                strings, integers or floats; booleans, null, objects and arrays are rejected.
            event_occurred_at: Instant string (RFC 3339, UTC, suffix Z, whole seconds,
                for example "2026-06-01T00:00:00Z") — when this content was created
                or occurred. Used by the extraction LLM to resolve relative temporal
                expressions like "last year" or "yesterday". Defaults to current time
                if omitted. A fraction of a second is truncated; any other form is
                rejected with SmriteaBadRequestError (code INVALID_INSTANT).
            relative_standing: Optional importance and temporal decay configuration,
                for example RelativeStanding(importance=0.8,
                decay=Decay(function="exponential", rate_per_day=0.05)). Set exactly
                the Decay parameter that belongs to the function.

        Returns:
            MemoryCreationResult containing all memories created from the extracted
            facts (result.memories), plus metadata: facts_extracted,
            skipped_count, updated_count.
        """
        if metadata is not None and not isinstance(metadata, dict):
            raise SmriteaBadRequestError(
                f"metadata must be a dictionary, got {type(metadata).__name__}", 400
            )

        # Build autogen scope from the MemoryScope object (scope is required by the backend)
        if scope is not None:
            autogen_scope = AutogenMemoryScope(
                actor_id=scope.actor_id,
                actor_type=scope.actor_type,
                actor_name=scope.actor_name,
                conversation_id=scope.conversation_id,
                source_type=scope.source_type,
                participant_ids=scope.participant_ids,
            )
        else:
            autogen_scope = AutogenMemoryScope()

        # Build autogen relative_standing from SDK type
        autogen_relative_standing = self._to_autogen_relative_standing(relative_standing)

        request = CreateMemoryRequest(
            content=content,
            scope=autogen_scope,
            metadata=metadata,
            event_occurred_at=event_occurred_at,
            relative_standing=autogen_relative_standing,
        )
        return self._execute_with_retry(
            lambda: self._memory_api.create_memory(x_app_id=self._app_id, request=request)
        )

    def search(
        self,
        query: str,
        *,
        speaker_actor_id: str | None = None,
        scope: MemoryScope | None = None,
        limit: int | None = None,
        graph_depth: int | None = None,
        from_time: str | None = None,
        to_time: str | None = None,
        valid_at: str | None = None,
        method: str | None = None,
        reranker_type: str | None = None,
        metadata_filter: dict[str, Any] | None = None,
    ) -> list[SearchResult]:
        """Search for memories semantically.

        Args:
            query: Natural language search query.
            speaker_actor_id: Identifies who is asking this query. NEVER used for
                filtering — it does not narrow or bias which memories are returned.
                The backend resolves it to the speaker's entity and uses it for
                speaker-context query augmentation and audit attribution.
                Independent of ``scope``, which remains the only filtering
                mechanism. Omit for anonymous or system-initiated searches.
                Max 64 characters.
            scope: Optional MemoryScope object for actor and conversation context.
            limit: Number of results. It must not exceed the server's top_n_max
                (default 20). Omit to use the app's top_n.
            graph_depth: Graph traversal depth, 1-5; omit to use the system default.
            from_time: Instant string — start of a Time filter. Returns memories whose
                Validity window overlaps [from_time, infinity). Can be used alone (open-ended).
                With to_time the range is [from_time, to_time]. Cannot be combined with valid_at.
            to_time: Instant string — end of a Time filter (inclusive). Returns memories whose
                Validity window overlaps (-infinity, to_time]. Can be used alone (open-ended).
                With from_time the range is [from_time, to_time]. Cannot be combined with
                valid_at.
            valid_at: Instant string — Reference time: return memories whose Validity window
                covers this Instant. Cannot be combined with from_time or to_time.
                Every Instant string is RFC 3339, UTC, suffix Z, whole seconds, for example
                "2026-06-01T00:00:00Z". The SDK passes the text through unchanged. A
                fraction of a second is truncated; any other form is rejected with
                SmriteaBadRequestError (code INVALID_INSTANT).
            method: Search method override. Accepted values: ``"quick_search"``,
                ``"deep_search"``, ``"context_aware_search"``. Defaults to app config.
            reranker_type: Reranker override. Accepted values: ``"rrf_temporal"``,
                ``"rrf"``, ``"temporal"``, ``"node_distance"``, ``"mmr"``,
                ``"cross_encoder"``, ``"cross_encoder_temporal"``. Only applies to
                deep_search. Defaults to app config.
            metadata_filter: MongoDB-style operator DSL for filtering search results by
                their metadata. Supports ``$eq``, ``$ne``, ``$gt``, ``$gte``, ``$lt``,
                ``$lte``, ``$in``, ``$nin``, ``$and``, ``$or``, ``$not``,
                and wildcard ``"*"``. Values must be str, int, or float — booleans and
                nested objects are rejected by the server.
                Simple equality: ``{"department": "engineering"}``
                Range: ``{"level": {"$gte": 4}}``
                Logical: ``{"$and": [{"department": "eng"}, {"level": {"$gt": 3}}]}``
                Note: ``$contains`` is not supported and is rejected with HTTP 422
                (code ``CONTAINS_NOT_SUPPORTED``).
                None = no metadata filtering.

        Returns:
            List of SearchResult objects ordered by relevance score.
        """
        # Build autogen scope from the MemoryScope object
        autogen_scope = None
        if scope is not None:
            autogen_scope = AutogenMemoryScope(
                actor_id=scope.actor_id,
                actor_type=scope.actor_type,
                conversation_id=scope.conversation_id,
                source_type=scope.source_type,
                participant_ids=scope.participant_ids,
            )

        request = SearchMemoryRequest(
            query=query,
            speaker_actor_id=speaker_actor_id,
            scope=autogen_scope,
            limit=limit,
            graph_depth=graph_depth,
            from_time=from_time,
            to_time=to_time,
            valid_at=valid_at,
            method=method,
            reranker_type=reranker_type,
            metadata_filter=metadata_filter,
        )
        response = self._execute_with_retry(
            lambda: self._memory_api.search_memories(x_app_id=self._app_id, request=request)
        )
        return list(response.memories or [])

    def get(self, memory_id: str) -> Memory:
        """Get a single memory by ID.

        Args:
            memory_id: The memory ID (e.g. 'mem_abc123').

        Returns:
            The Memory object.

        Raises:
            SmriteaNotFoundError: If no memory with this ID exists.
        """
        return self._execute_with_retry(
            lambda: self._memory_api.get_memory(x_app_id=self._app_id, memory_id=memory_id)
        )

    def delete(self, memory_id: str) -> None:
        """Delete a memory by ID.

        Args:
            memory_id: The memory ID to delete.

        Raises:
            SmriteaNotFoundError: If no memory with this ID exists.
        """
        self._execute_with_retry(
            lambda: self._memory_api.delete_memory(x_app_id=self._app_id, memory_id=memory_id)
        )

    def get_all(
        self,
        *,
        limit: int = 50,
        offset: int = 0,
    ) -> list[Memory]:
        """List all memories.

        Note: The list endpoint is not yet available in the SDK API.

        Raises:
            NotImplementedError: Always — endpoint not yet available.
        """
        raise NotImplementedError(
            "get_all() is not yet available. The list memories endpoint is pending "
            "dashboard testing. Use search() to find specific memories."
        )

    # ------------------------------------------------------------------
    # Internal helpers
    # ------------------------------------------------------------------

    @staticmethod
    def _to_autogen_relative_standing(
        relative_standing: RelativeStanding | None,
    ) -> RelativeStandingConfig | None:
        """Map the public RelativeStanding onto the generated request model."""
        if relative_standing is None:
            return None
        decay = relative_standing.decay
        autogen_decay = None
        if decay is not None:
            autogen_decay = DecayConfig(
                function=decay.function,
                rate_per_day=decay.rate_per_day,
                zero_after_days=decay.zero_after_days,
                scale_days=decay.scale_days,
            )
        return RelativeStandingConfig(
            importance=relative_standing.importance,
            decay=autogen_decay,
        )

    def _execute_with_retry(self, fn: Callable[[], _T]) -> _T:
        """Execute fn, retrying on HTTP 429 up to max_retries times.

        On each 429 the SDK sleeps before retrying:
        - Uses the Retry-After header value when the server provides one.
        - Falls back to exponential backoff with ±25 % jitter otherwise.
        - Sleep duration is always capped at 30 seconds.

        After all retries are exhausted the final exception is re-raised as a
        typed SmriteaError subclass with retry_after populated if available.
        """
        for attempt in range(self._max_retries + 1):
            try:
                return fn()
            except ApiException as exc:
                if exc.status == 429 and attempt < self._max_retries:
                    time.sleep(self._retry_delay(attempt, self._parse_retry_after(exc)))
                    continue
                self._handle_error(exc)
            except Exception as exc:
                self._handle_error(exc)
        raise AssertionError("unreachable")  # _handle_error always raises

    def _retry_delay(self, attempt: int, retry_after: int | None) -> float:
        """Calculate seconds to sleep before the next retry attempt.

        Uses Retry-After if provided and positive. Otherwise uses exponential
        backoff starting at 1 s, doubling per attempt, with ±25 % jitter.
        Always capped at 30 seconds.
        """
        if retry_after is not None and retry_after > 0:
            # Sleep for 90% of the server-specified wait time. The 10% headroom
            # accounts for one-way network latency: by the time the request
            # arrives at the server the rate-limit window will have expired.
            return min(float(retry_after) * 0.9, _RETRY_CAP_SECONDS)
        base = min(1.0 * (2.0**attempt), _RETRY_CAP_SECONDS)
        jitter = base * (0.75 + 0.5 * random.random())
        return min(jitter, _RETRY_CAP_SECONDS)

    def _parse_retry_after(self, exc: ApiException) -> int | None:
        """Extract the Retry-After header value in seconds, or None."""
        if not exc.headers:
            return None
        try:
            return int(exc.headers["Retry-After"])
        except (KeyError, ValueError, TypeError):
            return None

    def _handle_error(self, exc: Exception) -> NoReturn:
        """Map auto-gen ApiException to typed SDK exceptions. Always raises."""
        if isinstance(exc, ApiException):
            status = exc.status
            message = "Unknown error"
            error_code = "INTERNAL_ERROR"
            retryable = False
            body_dict: dict | None = None
            try:
                body_dict = json.loads(exc.body) if isinstance(exc.body, (str, bytes)) else exc.body
                message = body_dict.get("message", "Unknown error")
                error_code = body_dict.get("code", "INTERNAL_ERROR")
                retryable = bool(body_dict.get("retryable", False))
            except (json.JSONDecodeError, TypeError, KeyError):
                pass  # defaults ("Unknown error" / "INTERNAL_ERROR" / False) are preserved
            request_id = extract_request_id(body_dict, exc.headers)
            if status == 400:
                raise SmriteaBadRequestError(
                    message, status, error_code, body_dict, retryable, request_id=request_id
                ) from exc
            if status == 401:
                raise SmriteaUnauthorizedError(
                    message, status, error_code, body_dict, retryable, request_id=request_id
                ) from exc
            if status == 402:
                raise SmriteaPaymentRequiredError(
                    message, status, error_code, body_dict, retryable, request_id=request_id
                ) from exc
            if status == 403:
                raise SmriteaForbiddenError(
                    message, status, error_code, body_dict, retryable, request_id=request_id
                ) from exc
            if status == 404:
                raise SmriteaNotFoundError(
                    message, status, error_code, body_dict, retryable, request_id=request_id
                ) from exc
            if status == 409:
                raise SmriteaConflictError(
                    message, status, error_code, body_dict, retryable, request_id=request_id
                ) from exc
            if status == 422:
                raise SmriteaUnprocessableError(
                    message, status, error_code, body_dict, retryable, request_id=request_id
                ) from exc
            if status == 429:
                retry_after = self._parse_retry_after(exc)
                raise SmriteaTooManyRequestsError(
                    message,
                    status,
                    retry_after=retry_after,
                    code=error_code,
                    body=body_dict,
                    retryable=True,
                    request_id=request_id,
                ) from exc
            raise SmriteaError(
                message, status, error_code, body_dict, retryable, request_id=request_id
            ) from exc
        raise SmriteaError(str(exc)) from exc
