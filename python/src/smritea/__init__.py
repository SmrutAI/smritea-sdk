"""smritea — Python SDK for smritea AI memory system."""

from importlib.metadata import PackageNotFoundError as _PackageNotFoundError
from importlib.metadata import version as _distribution_version

from smritea.client import DEFAULT_TIMEOUT_SECONDS, SmriteaClient
from smritea.exceptions import (
    SmriteaBadRequestError,
    SmriteaConflictError,
    SmriteaDeserializationError,
    SmriteaError,
    SmriteaForbiddenError,
    SmriteaNotFoundError,
    SmriteaPaymentRequiredError,
    SmriteaTooManyRequestsError,
    SmriteaUnauthorizedError,
    SmriteaUnprocessableError,
)
from smritea.types import (
    Decay,
    DocumentCreationResult,
    Memory,
    MemoryCreationResult,
    Message,
    RelativeStanding,
    SearchResult,
    SearchScope,
)

__all__ = [
    "DEFAULT_TIMEOUT_SECONDS",
    "SmriteaClient",
    "Decay",
    "DocumentCreationResult",
    "Memory",
    "MemoryCreationResult",
    "Message",
    "RelativeStanding",
    "SearchResult",
    "SearchScope",
    "SmriteaError",
    "SmriteaBadRequestError",
    "SmriteaUnauthorizedError",
    "SmriteaPaymentRequiredError",
    "SmriteaForbiddenError",
    "SmriteaDeserializationError",
    "SmriteaNotFoundError",
    "SmriteaConflictError",
    "SmriteaUnprocessableError",
    "SmriteaTooManyRequestsError",
]

try:
    __version__ = _distribution_version("smritea-sdk")
except _PackageNotFoundError:  # pragma: no cover - running from a source checkout
    __version__ = "0.0.0"
