"""Unit tests for SmriteaClient."""

from __future__ import annotations

import importlib.metadata
import random
import time
from unittest.mock import MagicMock, patch

import pytest
from urllib3 import HTTPHeaderDict

import smritea
from smritea import SmriteaClient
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
    raise_for_status,
)
from smritea.types import Decay, Message, PublicIngestionJobView, RelativeStanding, SearchScope
from smritea._internal.autogen.smritea_cloud_sdk.exceptions import ApiException
from smritea._internal.autogen.smritea_cloud_sdk.models import (
    IngestionJobHandle,
    IngestionJobStatus,
    SearchMemoriesResponse,
)


@pytest.fixture
def mock_api(mocker):
    """Mock SDKMemoryApi for testing."""
    mock_cls = mocker.patch('smritea.client.SDKMemoryApi')
    return mock_cls.return_value


@pytest.fixture
def mock_document_api(mocker):
    """Mock SDKDocumentApi for testing."""
    mock_cls = mocker.patch('smritea.client.SDKDocumentApi')
    return mock_cls.return_value


@pytest.fixture
def mock_ingestion_job_api_cls(mocker):
    """Mock the SDKIngestionJobApi class so the constructor argument can be asserted."""
    return mocker.patch('smritea.client.SDKIngestionJobApi')


@pytest.fixture
def mock_ingestion_job_api(mock_ingestion_job_api_cls):
    """Mock SDKIngestionJobApi instance for testing."""
    return mock_ingestion_job_api_cls.return_value


@pytest.fixture
def client(mock_api, mock_document_api, mock_ingestion_job_api):
    """Create a SmriteaClient with mocked APIs."""
    return SmriteaClient(api_key='test-key', app_id='app-123')


_MESSAGE = Message(actor_id='alice', actor_type='user', content='I love hiking')
_MESSAGE_WIRE = {'actor_id': 'alice', 'actor_type': 'user', 'content': 'I love hiking'}

# The two methods that create content: each one calls a different generated API method.
_CREATE_CALLS = {
    'add': lambda c: c.add('content'),
    'add_conversation': lambda c: c.add_conversation([_MESSAGE]),
}
_CREATE_OPERATIONS = [pytest.param(name, id=name) for name in _CREATE_CALLS]


@pytest.fixture
def create_api_methods(mock_api, mock_document_api):
    """Map each create operation name to the mocked generated API method it must call."""
    return {
        'add': mock_document_api.sdk_create_document,
        'add_conversation': mock_api.create_memory,
    }


# ==============================================================================
# Test 1: add() — documents
# ==============================================================================


class TestAdd:
    """Test client.add(): POST /documents through the generated document API."""

    @pytest.mark.parametrize(
        ('name', 'kwargs', 'want_request'),
        [
            ('content only', {}, {'content': 'doc text'}),
            (
                'with document identifier',
                {'document_identifier': 'doc-1'},
                {'content': 'doc text', 'scope': {'document_identifier': 'doc-1'}},
            ),
            (
                'with metadata',
                {'metadata': {'key': 'value', 'level': 4, 'ratio': 0.5}},
                {'content': 'doc text', 'metadata': {'key': 'value', 'level': 4, 'ratio': 0.5}},
            ),
            (
                'importance only',
                {'relative_standing': RelativeStanding(importance=0.5)},
                {'content': 'doc text', 'relative_standing': {'importance': 0.5}},
            ),
            (
                'exponential decay',
                {
                    'relative_standing': RelativeStanding(
                        importance=0.7, decay=Decay(function='exponential', rate_per_day=0.1)
                    )
                },
                {
                    'content': 'doc text',
                    'relative_standing': {
                        'importance': 0.7,
                        'decay': {'function': 'exponential', 'rate_per_day': 0.1},
                    },
                },
            ),
            (
                'linear decay',
                {
                    'relative_standing': RelativeStanding(
                        decay=Decay(function='linear', zero_after_days=30)
                    )
                },
                {
                    'content': 'doc text',
                    'relative_standing': {'decay': {'function': 'linear', 'zero_after_days': 30}},
                },
            ),
            (
                'gaussian decay',
                {
                    'relative_standing': RelativeStanding(
                        decay=Decay(function='gaussian', scale_days=14.5)
                    )
                },
                {
                    'content': 'doc text',
                    'relative_standing': {'decay': {'function': 'gaussian', 'scale_days': 14.5}},
                },
            ),
            (
                'decay none',
                {'relative_standing': RelativeStanding(decay=Decay(function='none'))},
                {'content': 'doc text', 'relative_standing': {'decay': {'function': 'none'}}},
            ),
            (
                'everything',
                {
                    'document_identifier': 'doc-2',
                    'metadata': {'source': 'wiki'},
                    'relative_standing': RelativeStanding(
                        importance=1,
                        decay=Decay(function='exponential', rate_per_day=2),
                    ),
                },
                {
                    'content': 'doc text',
                    'scope': {'document_identifier': 'doc-2'},
                    'metadata': {'source': 'wiki'},
                    'relative_standing': {
                        'importance': 1,
                        'decay': {'function': 'exponential', 'rate_per_day': 2},
                    },
                },
            ),
        ],
    )
    def test_add_builds_document_request(
        self, client, mock_api, mock_document_api, name, kwargs, want_request
    ):
        """add() sends one document request with only the fields that were set and returns the 202 job handle."""
        handle = IngestionJobHandle.from_json('{"job_id": "job_0123456789abcdef", "status": "queued"}')
        mock_document_api.sdk_create_document.return_value = handle

        result = client.add('doc text', **kwargs)

        assert result is handle, name
        assert result.job_id == 'job_0123456789abcdef', name
        assert result.status == IngestionJobStatus.IngestionJobStatusQueued, name
        mock_document_api.sdk_create_document.assert_called_once()
        call = mock_document_api.sdk_create_document.call_args.kwargs
        assert call['x_app_id'] == 'app-123', name
        assert call['request'].to_dict() == want_request, name
        mock_api.create_memory.assert_not_called()

    def test_add_rejects_non_dict_metadata_before_any_call(self, client, mock_document_api):
        """add() raises SmriteaBadRequestError for non-dict metadata and sends nothing."""
        with pytest.raises(SmriteaBadRequestError) as exc_info:
            client.add('content', metadata='not a dict')  # type: ignore[arg-type]

        assert exc_info.value.http_status == 400
        mock_document_api.sdk_create_document.assert_not_called()


# ==============================================================================
# Test 1b: add_conversation() — conversations
# ==============================================================================


class TestAddConversation:
    """Test client.add_conversation(): POST /memories through the generated memory API."""

    @pytest.mark.parametrize(
        ('name', 'messages', 'kwargs', 'want_request'),
        [
            ('one message', [_MESSAGE], {}, {'messages': [_MESSAGE_WIRE]}),
            (
                'several messages keep their order',
                [
                    Message(actor_id='alice', actor_type='user', content='Any plans?'),
                    Message(actor_id='bot-1', actor_type='agent', content='Hiking on Sunday'),
                    Message(actor_id='sys', actor_type='system', content='Session ended'),
                ],
                {},
                {
                    'messages': [
                        {'actor_id': 'alice', 'actor_type': 'user', 'content': 'Any plans?'},
                        {
                            'actor_id': 'bot-1',
                            'actor_type': 'agent',
                            'content': 'Hiking on Sunday',
                        },
                        {'actor_id': 'sys', 'actor_type': 'system', 'content': 'Session ended'},
                    ]
                },
            ),
            (
                'actor_name and event_occurred_at pass through',
                [
                    Message(
                        actor_id='alice',
                        actor_type='user',
                        content='We met yesterday',
                        actor_name='Alice Smith',
                        event_occurred_at='2026-05-20T18:05:00Z',
                    )
                ],
                {},
                {
                    'messages': [
                        {
                            'actor_id': 'alice',
                            'actor_type': 'user',
                            'content': 'We met yesterday',
                            'actor_name': 'Alice Smith',
                            'event_occurred_at': '2026-05-20T18:05:00Z',
                        }
                    ]
                },
            ),
            (
                'with document identifier',
                [_MESSAGE],
                {'document_identifier': 'conv-doc-1'},
                {
                    'messages': [_MESSAGE_WIRE],
                    'scope': {'document_identifier': 'conv-doc-1'},
                },
            ),
            (
                'with metadata',
                [_MESSAGE],
                {'metadata': {'channel': 'chat'}},
                {'messages': [_MESSAGE_WIRE], 'metadata': {'channel': 'chat'}},
            ),
            (
                'relative standing with linear decay',
                [_MESSAGE],
                {
                    'relative_standing': RelativeStanding(
                        importance=0.2, decay=Decay(function='linear', zero_after_days=10)
                    )
                },
                {
                    'messages': [_MESSAGE_WIRE],
                    'relative_standing': {
                        'importance': 0.2,
                        'decay': {'function': 'linear', 'zero_after_days': 10},
                    },
                },
            ),
        ],
    )
    def test_add_conversation_builds_memory_request(
        self, client, mock_api, mock_document_api, name, messages, kwargs, want_request
    ):
        """add_conversation() sends one memory request with only the fields that were set and returns the 202 job handle."""
        handle = IngestionJobHandle.from_json('{"job_id": "job_fedcba9876543210", "status": "queued"}')
        mock_api.create_memory.return_value = handle

        result = client.add_conversation(messages, **kwargs)

        assert result is handle, name
        assert result.job_id == 'job_fedcba9876543210', name
        assert result.status == IngestionJobStatus.IngestionJobStatusQueued, name
        mock_api.create_memory.assert_called_once()
        call = mock_api.create_memory.call_args.kwargs
        assert call['x_app_id'] == 'app-123', name
        assert call['request'].to_dict() == want_request, name
        mock_document_api.sdk_create_document.assert_not_called()

    @pytest.mark.parametrize(
        ('name', 'messages', 'metadata'),
        [
            ('empty list', [], None),
            ('non-dict metadata', [_MESSAGE], 'not a dict'),
        ],
    )
    def test_add_conversation_rejects_bad_input_before_any_call(
        self, client, mock_api, name, messages, metadata
    ):
        """Bad input raises SmriteaBadRequestError (400) and no request is sent."""
        with pytest.raises(SmriteaBadRequestError) as exc_info:
            client.add_conversation(messages, metadata=metadata)

        assert exc_info.value.http_status == 400, name
        mock_api.create_memory.assert_not_called()


# ==============================================================================
# Test 2: scope for search()
# ==============================================================================


class TestSearchScope:
    """Test the SearchScope parameter of client.search()."""

    @pytest.mark.parametrize(
        ('name', 'scope', 'want_scope'),
        [
            ('no scope', None, None),
            ('document_id only', SearchScope(document_id='doc_1'), {'document_id': 'doc_1'}),
            (
                'source_type conversation',
                SearchScope(source_type='conversation'),
                {'source_type': 'conversation'},
            ),
            (
                'source_type document',
                SearchScope(source_type='document'),
                {'source_type': 'document'},
            ),
            ('source_type api', SearchScope(source_type='api'), {'source_type': 'api'}),
            (
                'document_id and source_type',
                SearchScope(document_id='doc_1', source_type='document'),
                {'document_id': 'doc_1', 'source_type': 'document'},
            ),
            ('empty scope sends an empty object', SearchScope(), {}),
        ],
    )
    def test_search_forwards_scope(self, client, mock_api, name, scope, want_scope):
        """search() maps SearchScope onto the generated filter scope; unset fields are omitted."""
        mock_response = MagicMock()
        mock_response.memories = []
        mock_api.search_memories.return_value = mock_response

        client.search('query', scope=scope)

        mock_api.search_memories.assert_called_once()
        call = mock_api.search_memories.call_args.kwargs
        assert call['x_app_id'] == 'app-123', name
        request = call['request']
        assert request.query == 'query', name
        if want_scope is None:
            assert request.scope is None, name
        else:
            assert request.scope.to_dict() == want_scope, name

    def test_search_with_all_parameters(self, client, mock_api):
        """Test search() with all optional parameters."""
        mock_response = MagicMock()
        mock_response.memories = []
        mock_api.search_memories.return_value = mock_response

        client.search(
            'query',
            scope=SearchScope(document_id='doc_1'),
            limit=10,
            graph_depth=2,
        )

        call_args = mock_api.search_memories.call_args.kwargs['request']
        assert call_args.scope.document_id == 'doc_1'
        assert call_args.limit == 10
        assert call_args.graph_depth == 2

    def test_search_with_temporal_filters(self, client, mock_api):
        """Test search() with temporal filter parameters."""
        mock_response = MagicMock()
        mock_response.memories = []
        mock_api.search_memories.return_value = mock_response

        client.search(
            'query',
            scope=SearchScope(source_type='conversation'),
            from_time='2024-01-01T00:00:00Z',
            to_time='2024-12-31T23:59:59Z',
            valid_at='2024-06-15T12:00:00Z',
        )

        call_args = mock_api.search_memories.call_args.kwargs['request']
        assert call_args.scope.source_type == 'conversation'
        assert call_args.from_time == '2024-01-01T00:00:00Z'
        assert call_args.to_time == '2024-12-31T23:59:59Z'
        assert call_args.valid_at == '2024-06-15T12:00:00Z'

    def test_search_with_speaker_actor_id(self, client, mock_api):
        """Test speaker_actor_id is passed top-level and never inside scope."""
        mock_response = MagicMock()
        mock_response.memories = []
        mock_api.search_memories.return_value = mock_response

        result = client.search('query', speaker_actor_id='agent-ravi')

        assert result == []
        mock_api.search_memories.assert_called_once()
        call_args = mock_api.search_memories.call_args.kwargs['request']
        assert call_args.speaker_actor_id == 'agent-ravi'
        assert call_args.scope is None

    def test_search_without_speaker_actor_id(self, client, mock_api):
        """Test speaker_actor_id defaults to None (omitted)."""
        mock_response = MagicMock()
        mock_response.memories = []
        mock_api.search_memories.return_value = mock_response

        client.search('query')

        mock_api.search_memories.assert_called_once()
        call_args = mock_api.search_memories.call_args.kwargs['request']
        assert call_args.speaker_actor_id is None


class TestPublicSurface:
    """Test the names the package exports."""

    @pytest.mark.parametrize(
        ('name', 'want_exported'),
        [
            ('Message', True),
            ('SearchScope', True),
            ('Decay', True),
            ('RelativeStanding', True),
            ('IngestionJobHandle', True),
            ('PublicIngestionJobView', True),
            ('IngestionJobResult', False),
            ('DocumentCreationResult', False),
            ('MemoryCreationResult', False),
            ('MemoryScope', False),
        ],
    )
    def test_exported_names(self, name, want_exported):
        """The new types are exported and the removed MemoryScope is gone."""
        assert hasattr(smritea, name) is want_exported, name
        assert (name in smritea.__all__) is want_exported, name


# ==============================================================================
# Test 3: Error mapping from ApiException
# ==============================================================================


class TestErrorMapping:
    """Test mapping of HTTP status codes to typed exceptions, through both create methods."""

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_400_validation_error(self, client, create_api_methods, op):
        """HTTP 400 raises SmriteaBadRequestError."""
        exc = ApiException(status=400)
        exc.body = '{"code": "VALIDATION_ERROR", "message": "validation failed"}'
        exc.headers = {}
        create_api_methods[op].side_effect = exc

        with pytest.raises(SmriteaBadRequestError) as exc_info:
            _CREATE_CALLS[op](client)

        assert exc_info.value.http_status == 400
        assert exc_info.value.message == 'validation failed'
        assert exc_info.value.code == 'VALIDATION_ERROR'
        assert exc_info.value.retryable is False

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    @pytest.mark.parametrize(
        ('status', 'want_cls'),
        [
            (401, SmriteaUnauthorizedError),
            (402, SmriteaPaymentRequiredError),
            (403, SmriteaForbiddenError),
            (409, SmriteaConflictError),
            (422, SmriteaUnprocessableError),
        ],
    )
    def test_status_maps_to_typed_error(self, client, create_api_methods, op, status, want_cls):
        """Each HTTP status maps to its typed SmriteaError subclass."""
        exc = ApiException(status=status)
        exc.body = 'error body'
        exc.headers = {}
        create_api_methods[op].side_effect = exc

        with pytest.raises(want_cls) as exc_info:
            _CREATE_CALLS[op](client)

        assert type(exc_info.value) is want_cls, f'{op} {status}'
        assert exc_info.value.http_status == status

    def test_404_not_found_error(self, client, mock_api):
        """HTTP 404 raises SmriteaNotFoundError."""
        exc = ApiException(status=404)
        exc.body = 'memory not found'
        exc.headers = {}
        mock_api.get_memory.side_effect = exc

        with pytest.raises(SmriteaNotFoundError) as exc_info:
            client.get('nonexistent')

        assert exc_info.value.http_status == 404

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_429_rate_limit_error(self, client, create_api_methods, op):
        """HTTP 429 raises SmriteaTooManyRequestsError without retries (max_retries=0)."""
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {}
        create_api_methods[op].side_effect = exc

        client._max_retries = 0
        with pytest.raises(SmriteaTooManyRequestsError) as exc_info:
            _CREATE_CALLS[op](client)

        assert exc_info.value.http_status == 429
        assert exc_info.value.retry_after is None
        assert exc_info.value.retryable is True

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_429_with_retry_after_header(self, client, create_api_methods, op):
        """HTTP 429 with Retry-After header populates retry_after field."""
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {'Retry-After': '10'}
        create_api_methods[op].side_effect = exc

        client._max_retries = 0
        with pytest.raises(SmriteaTooManyRequestsError) as exc_info:
            _CREATE_CALLS[op](client)

        assert exc_info.value.retry_after == 10

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_500_generic_error(self, client, create_api_methods, op):
        """HTTP 500 raises SmriteaError (base class)."""
        exc = ApiException(status=500)
        exc.body = 'internal server error'
        exc.headers = {}
        create_api_methods[op].side_effect = exc

        client._max_retries = 0
        with pytest.raises(SmriteaError) as exc_info:
            _CREATE_CALLS[op](client)

        assert exc_info.value.http_status == 500
        assert type(exc_info.value) is SmriteaError

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_error_retryable_flag_from_body(self, client, create_api_methods, op):
        """retryable flag from response body is propagated onto the typed exception."""
        exc = ApiException(status=500)
        exc.body = '{"code": "INTERNAL_ERROR", "message": "internal error", "retryable": true}'
        exc.headers = {}
        create_api_methods[op].side_effect = exc

        client._max_retries = 0
        with pytest.raises(SmriteaError) as exc_info:
            _CREATE_CALLS[op](client)

        assert exc_info.value.retryable is True

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_non_api_exception_wrapped(self, client, create_api_methods, op):
        """Non-ApiException errors are wrapped as SmriteaError."""
        create_api_methods[op].side_effect = RuntimeError('network error')

        client._max_retries = 0
        with pytest.raises(SmriteaError) as exc_info:
            _CREATE_CALLS[op](client)

        assert 'network error' in exc_info.value.message


# ==============================================================================
# Test 4: Retry logic
# ==============================================================================


class TestRetryLogic:
    """Test automatic retry on HTTP 429, through both create methods."""

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_429_twice_then_success(self, client, create_api_methods, mocker, op):
        """After two 429s, third attempt succeeds. Sleeps twice."""
        sleep_mock = mocker.patch('smritea.client.time.sleep')
        mock_result = MagicMock()

        # First two calls return 429, third succeeds
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {}
        create_api_methods[op].side_effect = [exc, exc, mock_result]

        result = _CREATE_CALLS[op](client)

        assert result is mock_result
        assert create_api_methods[op].call_count == 3
        assert sleep_mock.call_count == 2

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_429_then_success_sends_app_id_on_every_attempt(
        self, client, create_api_methods, mocker, op
    ):
        """Each retried attempt carries the same X-App-ID value and the same request."""
        mocker.patch('smritea.client.time.sleep')
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {}
        create_api_methods[op].side_effect = [exc, MagicMock()]

        _CREATE_CALLS[op](client)

        calls = create_api_methods[op].call_args_list
        assert len(calls) == 2
        assert [c.kwargs['x_app_id'] for c in calls] == ['app-123', 'app-123']
        assert calls[0].kwargs['request'] is calls[1].kwargs['request']

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_max_retries_zero(self, client, create_api_methods, mocker, op):
        """With max_retries=0, no retries on 429. Raises immediately."""
        sleep_mock = mocker.patch('smritea.client.time.sleep')
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {}
        create_api_methods[op].side_effect = exc

        client._max_retries = 0
        with pytest.raises(SmriteaTooManyRequestsError):
            _CREATE_CALLS[op](client)

        assert create_api_methods[op].call_count == 1
        assert sleep_mock.call_count == 0

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_retries_exhausted(self, client, create_api_methods, mocker, op):
        """After max_retries exhausted, final exception is raised."""
        sleep_mock = mocker.patch('smritea.client.time.sleep')
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {}
        create_api_methods[op].side_effect = exc

        client._max_retries = 2
        with pytest.raises(SmriteaTooManyRequestsError):
            _CREATE_CALLS[op](client)

        # max_retries=2 means: attempt 0, attempt 1, attempt 2 (all fail)
        assert create_api_methods[op].call_count == 3
        assert sleep_mock.call_count == 2

    def test_non_429_not_retried(self, client, mock_api, mocker):
        """Non-429 errors are raised immediately without retry."""
        sleep_mock = mocker.patch('smritea.client.time.sleep')
        exc = ApiException(status=404)
        exc.body = 'not found'
        exc.headers = {}
        mock_api.get_memory.side_effect = exc

        client._max_retries = 2
        with pytest.raises(SmriteaNotFoundError):
            client.get('nonexistent')

        assert mock_api.get_memory.call_count == 1
        assert sleep_mock.call_count == 0

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    @pytest.mark.parametrize(
        ('name', 'max_retries'),
        [
            ('minus one', -1),
            ('large negative', -5),
        ],
    )
    def test_negative_max_retries_makes_one_attempt(
        self, mock_api, mock_document_api, mocker, op, name, max_retries
    ):
        """A negative max_retries is treated as 0: one request, mapped 429 error, no sleep."""
        sleep_mock = mocker.patch('smritea.client.time.sleep')
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {}
        method = {
            'add': mock_document_api.sdk_create_document,
            'add_conversation': mock_api.create_memory,
        }[op]
        method.side_effect = exc
        client = SmriteaClient(api_key='test-key', app_id='app-123', max_retries=max_retries)

        with pytest.raises(SmriteaTooManyRequestsError):
            _CREATE_CALLS[op](client)

        assert method.call_count == 1, f'{op} {name}: expected exactly 1 request'
        assert sleep_mock.call_count == 0, f'{op} {name}: expected no sleep'


# ==============================================================================
# Test 5: _retry_delay calculation
# ==============================================================================


class TestRetryDelay:
    """Test _retry_delay() calculation logic."""

    def test_retry_delay_with_server_provided_90_percent(self):
        """With retry_after=10, returns 90% (9.0), not capped."""
        client = SmriteaClient(api_key='test', app_id='app')
        delay = client._retry_delay(0, retry_after=10)
        assert delay == 9.0

    def test_retry_delay_with_server_provided_capped_at_30(self):
        """With retry_after=40, 90% is 36.0, capped at 30.0."""
        client = SmriteaClient(api_key='test', app_id='app')
        delay = client._retry_delay(0, retry_after=40)
        assert delay == 30.0

    def test_retry_delay_with_zero_retry_after_uses_exponential(self):
        """With retry_after=0, falls back to exponential (not 0*0.9=0)."""
        client = SmriteaClient(api_key='test', app_id='app')
        delay = client._retry_delay(0, retry_after=0)
        # attempt=0: base = 1.0 * 2^0 = 1.0
        # jitter = 1.0 * (0.75 + 0.5 * random) = [0.75, 1.25]
        # capped at 30
        assert 0.75 <= delay <= 1.25

    def test_retry_delay_with_none_retry_after_uses_exponential(self):
        """With retry_after=None, uses exponential backoff with jitter."""
        client = SmriteaClient(api_key='test', app_id='app')
        delay = client._retry_delay(0, retry_after=None)
        # attempt=0: base = 1.0, jitter = [0.75, 1.25]
        assert 0.75 <= delay <= 1.25

    def test_retry_delay_exponential_backoff_attempt_1(self):
        """Attempt 1 with exponential: base = 2.0, jitter = [1.5, 2.5]."""
        client = SmriteaClient(api_key='test', app_id='app')
        delay = client._retry_delay(1, retry_after=None)
        # attempt=1: base = 1.0 * 2^1 = 2.0
        # jitter = 2.0 * (0.75 + 0.5 * random) = [1.5, 2.5]
        assert 1.5 <= delay <= 2.5

    def test_retry_delay_exponential_capped_at_30(self):
        """Large attempt values are capped at 30 seconds."""
        client = SmriteaClient(api_key='test', app_id='app')
        delay = client._retry_delay(10, retry_after=None)
        # attempt=10: base = 1.0 * 2^10 = 1024, capped at 30
        # jitter of 30 = [22.5, 30.0]
        assert 22.5 <= delay <= 30.0


# ==============================================================================
# Test 5b: raise_for_status Retry-After header parsing
# ==============================================================================


class TestRaiseForStatusRetryAfter:
    """Test Retry-After parsing in raise_for_status() for HTTP 429."""

    @pytest.mark.parametrize(
        ('name', 'headers', 'want_retry_after'),
        [
            ('canonical header name', {'Retry-After': '7'}, 7),
            ('lowercase header name', {'retry-after': '7'}, 7),
            ('uppercase header name', {'RETRY-AFTER': '7'}, 7),
            ('non-numeric value', {'Retry-After': 'soon'}, None),
            ('header absent', {'X-Request-ID': 'req_1'}, None),
        ],
    )
    def test_retry_after_parsing(self, name, headers, want_retry_after):
        """Retry-After is matched case-insensitively; a non-integer value yields None."""
        with pytest.raises(SmriteaTooManyRequestsError) as exc_info:
            raise_for_status(429, 'rate limited', headers=headers)

        assert exc_info.value.retry_after == want_retry_after, (
            f'{name}: retry_after = {exc_info.value.retry_after!r}, want {want_retry_after!r}'
        )


# ==============================================================================
# Test 6: get_all raises NotImplementedError
# ==============================================================================


class TestGetAll:
    """Test get_all() raises NotImplementedError."""

    def test_get_all_not_implemented(self, client):
        """get_all() always raises NotImplementedError."""
        with pytest.raises(NotImplementedError) as exc_info:
            client.get_all()

        assert 'not yet available' in str(exc_info.value).lower()

    def test_get_all_with_parameters_not_implemented(self, client):
        """get_all() with parameters still raises NotImplementedError."""
        with pytest.raises(NotImplementedError):
            client.get_all(limit=10, offset=0)


# ==============================================================================
# Additional integration tests
# ==============================================================================


class TestRetryWithActualSleep:
    """Test retry with mocked time.sleep to verify sleep calls."""

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_retry_sleeps_with_exponential_backoff(self, client, create_api_methods, mocker, op):
        """Verify that sleep is called with approximately correct exponential values."""
        sleep_calls = []

        def capture_sleep(duration):
            sleep_calls.append(duration)

        mocker.patch('smritea.client.time.sleep', side_effect=capture_sleep)
        mock_result = MagicMock()
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {}

        create_api_methods[op].side_effect = [exc, exc, mock_result]

        result = _CREATE_CALLS[op](client)

        assert result is mock_result
        assert len(sleep_calls) == 2
        # First sleep: base = 1.0, jitter range [0.75, 1.25]
        assert 0.75 <= sleep_calls[0] <= 1.25
        # Second sleep: base = 2.0, jitter range [1.5, 2.5]
        assert 1.5 <= sleep_calls[1] <= 2.5

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_retry_respects_retry_after_header(self, client, create_api_methods, mocker, op):
        """Verify that Retry-After header is respected (90% of value, capped at 30)."""
        sleep_calls = []

        def capture_sleep(duration):
            sleep_calls.append(duration)

        mocker.patch('smritea.client.time.sleep', side_effect=capture_sleep)
        mock_result = MagicMock()

        exc1 = ApiException(status=429)
        exc1.body = 'rate limited'
        exc1.headers = {'Retry-After': '10'}

        exc2 = ApiException(status=429)
        exc2.body = 'rate limited'
        exc2.headers = {'Retry-After': '5'}

        create_api_methods[op].side_effect = [exc1, exc2, mock_result]

        result = _CREATE_CALLS[op](client)

        assert result is mock_result
        assert len(sleep_calls) == 2
        # 10 * 0.9 = 9.0
        assert sleep_calls[0] == 9.0
        # 5 * 0.9 = 4.5
        assert sleep_calls[1] == 4.5


class TestGetAndDelete:
    """Test get() and delete() methods."""

    def test_get_memory(self, client, mock_api):
        """get() calls get_memory with the ID."""
        mock_memory = MagicMock()
        mock_api.get_memory.return_value = mock_memory

        result = client.get('mem-123')

        assert result is mock_memory
        mock_api.get_memory.assert_called_once_with(x_app_id='app-123', memory_id='mem-123')

    def test_delete_memory(self, client, mock_api):
        """delete() calls delete_memory with the ID."""
        mock_api.delete_memory.return_value = None

        result = client.delete('mem-123')

        assert result is None
        mock_api.delete_memory.assert_called_once_with(x_app_id='app-123', memory_id='mem-123')

    def test_get_memory_not_found(self, client, mock_api):
        """get() with nonexistent ID raises SmriteaNotFoundError."""
        exc = ApiException(status=404)
        exc.body = 'not found'
        exc.headers = {}
        mock_api.get_memory.side_effect = exc

        client._max_retries = 0
        with pytest.raises(SmriteaNotFoundError):
            client.get('nonexistent')

    def test_delete_memory_not_found(self, client, mock_api):
        """delete() with nonexistent ID raises SmriteaNotFoundError."""
        exc = ApiException(status=404)
        exc.body = 'not found'
        exc.headers = {}
        mock_api.delete_memory.side_effect = exc

        client._max_retries = 0
        with pytest.raises(SmriteaNotFoundError):
            client.delete('nonexistent')


_MEMORY_WIRE = {
    'id': 'mem_1',
    'app_id': 'app-123',
    'content': 'Alice is a vegetarian',
    'scope': {'document_id': 'doc_1', 'source_type': 'document'},
}
_CONVERSATION_MEMORY_WIRE = {
    'id': 'mem_2',
    'app_id': 'app-123',
    'content': 'Alice moved to Berlin',
    'scope': {'actor_id': 'alice', 'actor_type': 'user', 'source_type': 'conversation'},
}


class TestGetIngestionJob:
    """Test client.get_ingestion_job(): GET /ingestion-jobs/{id} through the generated job API."""

    @pytest.mark.parametrize(
        ('name', 'job_id', 'wire', 'want'),
        [
            (
                'completed document job holds memories, counts and the document',
                'job_doc0123456789ab',
                {
                    'job_id': 'job_doc0123456789ab',
                    'document_id': 'doc_1',
                    'status': 'completed',
                    'result': {
                        'memories': [_MEMORY_WIRE],
                        'facts_extracted': 3,
                        'skipped_count': 1,
                        'updated_count': 1,
                        'explicit_skip': False,
                    },
                    'document': {
                        'document_id': 'doc_1',
                        'document_identifier': 'notes-1',
                        'kind': 'document',
                        'state': 'completed',
                    },
                },
                {
                    'status': IngestionJobStatus.IngestionJobStatusCompleted,
                    'memory_contents': ['Alice is a vegetarian'],
                    'facts_extracted': 3,
                    'skipped_count': 1,
                    'updated_count': 1,
                    'explicit_skip': False,
                    'document_kind': 'document',
                    'error': None,
                    'retryable': None,
                },
            ),
            (
                'completed conversation job goes through the same method',
                'job_conv0123456789a',
                {
                    'job_id': 'job_conv0123456789a',
                    'document_id': 'doc_2',
                    'status': 'completed',
                    'result': {
                        'memories': [_CONVERSATION_MEMORY_WIRE],
                        'facts_extracted': 1,
                        'skipped_count': 0,
                        'updated_count': 0,
                        'explicit_skip': False,
                    },
                    'document': {'document_id': 'doc_2', 'kind': 'conversation'},
                },
                {
                    'status': IngestionJobStatus.IngestionJobStatusCompleted,
                    'memory_contents': ['Alice moved to Berlin'],
                    'facts_extracted': 1,
                    'skipped_count': 0,
                    'updated_count': 0,
                    'explicit_skip': False,
                    'document_kind': 'conversation',
                    'error': None,
                    'retryable': None,
                },
            ),
            (
                'completed job with an explicit skip holds no memories',
                'job_skip0123456789a',
                {
                    'job_id': 'job_skip0123456789a',
                    'document_id': 'doc_3',
                    'status': 'completed',
                    'result': {'memories': [], 'facts_extracted': 0, 'explicit_skip': True},
                },
                {
                    'status': IngestionJobStatus.IngestionJobStatusCompleted,
                    'memory_contents': [],
                    'facts_extracted': 0,
                    'skipped_count': None,
                    'updated_count': None,
                    'explicit_skip': True,
                    'document_kind': None,
                    'error': None,
                    'retryable': None,
                },
            ),
            (
                'queued job has no result',
                'job_queued01234567',
                {'job_id': 'job_queued01234567', 'document_id': 'doc_4', 'status': 'queued'},
                {'status': IngestionJobStatus.IngestionJobStatusQueued},
            ),
            (
                'processing job has no result',
                'job_proc012345678',
                {'job_id': 'job_proc012345678', 'document_id': 'doc_5', 'status': 'processing'},
                {'status': IngestionJobStatus.IngestionJobStatusProcessing},
            ),
            (
                'failed job holds the error and retryable flag but no result',
                'job_fail012345678',
                {
                    'job_id': 'job_fail012345678',
                    'document_id': 'doc_6',
                    'status': 'failed',
                    'error': 'extraction failed',
                    'retryable': True,
                },
                {
                    'status': IngestionJobStatus.IngestionJobStatusFailed,
                    'error': 'extraction failed',
                    'retryable': True,
                },
            ),
        ],
    )
    def test_get_ingestion_job_returns_view(
        self, client, mock_ingestion_job_api, name, job_id, wire, want
    ):
        """get_ingestion_job() reads one job once, scoped by app id, and returns the view as is."""
        view = PublicIngestionJobView.from_dict(wire)
        mock_ingestion_job_api.get_ingestion_job.return_value = view

        result = client.get_ingestion_job(job_id)

        assert result is view, name
        mock_ingestion_job_api.get_ingestion_job.assert_called_once_with(
            x_app_id='app-123', id=job_id
        )
        assert result.job_id == job_id, name
        assert result.status == want['status'], name
        assert result.error == want.get('error'), name
        assert result.retryable == want.get('retryable'), name
        if 'memory_contents' not in want:
            assert result.result is None, f'{name}: a job that has not completed holds no result'
            return
        assert [m.content for m in result.result.memories] == want['memory_contents'], name
        assert result.result.facts_extracted == want['facts_extracted'], name
        assert result.result.skipped_count == want['skipped_count'], name
        assert result.result.updated_count == want['updated_count'], name
        assert result.result.explicit_skip is want['explicit_skip'], name
        document_kind = result.document.kind if result.document is not None else None
        assert document_kind == want['document_kind'], name

    @pytest.mark.parametrize(
        ('status', 'body', 'want_cls', 'want_code'),
        [
            (
                404,
                '{"code": "INGESTION_JOB_NOT_FOUND", "message": "job not found"}',
                SmriteaNotFoundError,
                'INGESTION_JOB_NOT_FOUND',
            ),
            (401, 'unauthorized', SmriteaUnauthorizedError, 'INTERNAL_ERROR'),
            (403, 'forbidden', SmriteaForbiddenError, 'INTERNAL_ERROR'),
            (429, 'rate limited', SmriteaTooManyRequestsError, 'INTERNAL_ERROR'),
            (500, 'internal server error', SmriteaError, 'INTERNAL_ERROR'),
        ],
    )
    def test_get_ingestion_job_maps_http_errors(
        self, client, mock_ingestion_job_api, status, body, want_cls, want_code
    ):
        """An HTTP error status raises its typed SDK exception, with the server's wire code."""
        exc = ApiException(status=status)
        exc.body = body
        exc.headers = {}
        mock_ingestion_job_api.get_ingestion_job.side_effect = exc
        client._max_retries = 0

        with pytest.raises(want_cls) as exc_info:
            client.get_ingestion_job('job_missing0123456')

        assert type(exc_info.value) is want_cls, f'status {status}'
        assert exc_info.value.http_status == status, f'status {status}'
        assert exc_info.value.code == want_code, f'status {status}'

    def test_get_ingestion_job_wraps_non_api_exception(self, client, mock_ingestion_job_api):
        """A non-ApiException error is wrapped as SmriteaError, like every other call."""
        mock_ingestion_job_api.get_ingestion_job.side_effect = RuntimeError('network error')
        client._max_retries = 0

        with pytest.raises(SmriteaError) as exc_info:
            client.get_ingestion_job('job_net0123456789a')

        assert 'network error' in exc_info.value.message

    def test_get_ingestion_job_retries_429_then_succeeds(
        self, client, mock_ingestion_job_api, mocker
    ):
        """After two 429s the third attempt succeeds; each attempt sends the same app id and job id."""
        sleep_mock = mocker.patch('smritea.client.time.sleep')
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {}
        view = PublicIngestionJobView.from_dict(
            {'job_id': 'job_retry01234567', 'document_id': 'doc_7', 'status': 'queued'}
        )
        mock_ingestion_job_api.get_ingestion_job.side_effect = [exc, exc, view]

        result = client.get_ingestion_job('job_retry01234567')

        assert result is view
        calls = mock_ingestion_job_api.get_ingestion_job.call_args_list
        assert [c.kwargs for c in calls] == [
            {'x_app_id': 'app-123', 'id': 'job_retry01234567'}
        ] * 3
        assert sleep_mock.call_count == 2

    def test_get_ingestion_job_429_exhausts_max_retries(
        self, client, mock_ingestion_job_api, mocker
    ):
        """With max_retries=1 the call is made twice, sleeps once, then raises SmriteaTooManyRequestsError."""
        sleep_mock = mocker.patch('smritea.client.time.sleep')
        exc = ApiException(status=429)
        exc.body = 'rate limited'
        exc.headers = {'Retry-After': '4'}
        mock_ingestion_job_api.get_ingestion_job.side_effect = exc
        client._max_retries = 1

        with pytest.raises(SmriteaTooManyRequestsError) as exc_info:
            client.get_ingestion_job('job_limit0123456')

        assert exc_info.value.retry_after == 4
        assert mock_ingestion_job_api.get_ingestion_job.call_count == 2
        sleep_mock.assert_called_once_with(pytest.approx(3.6))

    def test_get_ingestion_job_does_not_retry_non_429(self, client, mock_ingestion_job_api, mocker):
        """A 404 is raised at once: one call, no sleep."""
        sleep_mock = mocker.patch('smritea.client.time.sleep')
        exc = ApiException(status=404)
        exc.body = 'not found'
        exc.headers = {}
        mock_ingestion_job_api.get_ingestion_job.side_effect = exc
        client._max_retries = 2

        with pytest.raises(SmriteaNotFoundError):
            client.get_ingestion_job('job_gone01234567')

        assert mock_ingestion_job_api.get_ingestion_job.call_count == 1
        assert sleep_mock.call_count == 0

    def test_get_ingestion_job_forwards_empty_id_like_get(
        self, client, mock_api, mock_ingestion_job_api
    ):
        """Like get(), an empty id is not validated by the SDK: it is forwarded for the server to answer."""
        client.get('')
        client.get_ingestion_job('')

        mock_api.get_memory.assert_called_once_with(x_app_id='app-123', memory_id='')
        mock_ingestion_job_api.get_ingestion_job.assert_called_once_with(x_app_id='app-123', id='')

    def test_get_ingestion_job_uses_the_configured_api_client(
        self, mock_api, mock_document_api, mock_ingestion_job_api_cls
    ):
        """The job API shares the ApiClient that holds the API key, trace header and HTTP client."""
        client = SmriteaClient(api_key='test-key', app_id='app-123', trace_id='trace-0123456789')

        mock_ingestion_job_api_cls.assert_called_once_with(client._api_client)
        assert client._api_client.default_headers['X-Trace-ID'] == 'trace-0123456789'


class TestSearchResponseHandling:
    """Test search() response handling."""

    def test_search_empty_response(self, client, mock_api):
        """search() with no results returns empty list."""
        mock_response = MagicMock()
        mock_response.memories = None
        mock_api.search_memories.return_value = mock_response

        result = client.search('query')

        assert result == []

    def test_search_with_results(self, client, mock_api):
        """search() returns list of SearchResult objects."""
        mock_result1 = MagicMock()
        mock_result2 = MagicMock()
        mock_response = MagicMock()
        mock_response.memories = [mock_result1, mock_result2]
        mock_api.search_memories.return_value = mock_response

        result = client.search('query')

        assert len(result) == 2
        assert result[0] is mock_result1
        assert result[1] is mock_result2


_DEEP_HIT_WIRE = {
    'score': 0.91,
    'memory': {
        'id': 'mem_deep0001',
        'content': 'Alice is a vegetarian',
        'scope': {'document_id': 'doc_1', 'source_type': 'document'},
    },
}
_CHUNK_HIT_ONE_WIRE = {
    'score': 0.8,
    'memory': {
        'id': 'chk_0001',
        'content': 'First stored chunk, whole text. It runs over several sentences.',
        'scope': {'document_id': 'doc_2', 'chunk_id': 'chk_0001', 'source_type': 'document'},
    },
}
_CHUNK_HIT_TWO_WIRE = {
    'score': 0.8,
    'memory': {
        'id': 'chk_0002',
        'content': 'Second stored chunk, whole text.\nIt keeps its line break.',
        'scope': {'document_id': 'doc_2', 'chunk_id': 'chk_0002', 'source_type': 'document'},
    },
}


class TestSearchResultShape:
    """Test the shape of what client.search() returns for each search method."""

    @pytest.mark.parametrize(
        ('name', 'method', 'hits_wire', 'want'),
        [
            (
                # C1: a deep search returns the stored memory text and a mem_ id.
                'deep search returns the memory text and a mem_ id',
                'deep_search',
                [_DEEP_HIT_WIRE],
                [
                    {
                        'id': 'mem_deep0001',
                        'content': 'Alice is a vegetarian',
                        'chunk_id': None,
                        'document_id': 'doc_1',
                        'source_type': 'document',
                        'score': 0.91,
                    }
                ],
            ),
            (
                # C2: a quick search returns ordinary memories entries holding the whole chunk.
                'quick search returns whole chunks in order with chk_ ids',
                'quick_search',
                [_CHUNK_HIT_ONE_WIRE, _CHUNK_HIT_TWO_WIRE],
                [
                    {
                        'id': 'chk_0001',
                        'content': 'First stored chunk, whole text. It runs over several sentences.',
                        'chunk_id': 'chk_0001',
                        'document_id': 'doc_2',
                        'source_type': 'document',
                        'score': 0.8,
                    },
                    {
                        'id': 'chk_0002',
                        'content': 'Second stored chunk, whole text.\nIt keeps its line break.',
                        'chunk_id': 'chk_0002',
                        'document_id': 'doc_2',
                        'source_type': 'document',
                        'score': 0.8,
                    },
                ],
            ),
            (
                # C3: zero matches return an empty list, not None.
                'zero matches return an empty list',
                'quick_search',
                [],
                [],
            ),
        ],
    )
    def test_search_returns_stored_entries(
        self, client, mock_api, name, method, hits_wire, want
    ):
        """search() returns each hit unchanged: id, whole content, scope ids, score and order."""
        mock_api.search_memories.return_value = SearchMemoriesResponse.from_dict(
            {'memories': hits_wire}
        )

        result = client.search('what is stored', method=method)

        got = [
            {
                'id': hit.memory.id,
                'content': hit.memory.content,
                'chunk_id': hit.memory.scope.chunk_id,
                'document_id': hit.memory.scope.document_id,
                'source_type': hit.memory.scope.source_type,
                'score': hit.score,
            }
            for hit in result
        ]
        assert got == want, name
        mock_api.search_memories.assert_called_once()
        request = mock_api.search_memories.call_args.kwargs['request']
        assert request.method == method, f'{name}: the method is forwarded'

    @pytest.mark.parametrize(
        ('name', 'kwargs', 'want_request'),
        [
            (
                # C4: scope document_id and source_type are forwarded unchanged.
                'scope document and source type',
                {'scope': SearchScope(document_id='doc_9', source_type='document')},
                {'query': 'q', 'scope': {'document_id': 'doc_9', 'source_type': 'document'}},
            ),
            (
                # C4: metadata_filter and limit are forwarded unchanged.
                'metadata filter and limit',
                {
                    'metadata_filter': {'$and': [{'department': 'eng'}, {'level': {'$gte': 4}}]},
                    'limit': 7,
                },
                {
                    'query': 'q',
                    'limit': 7,
                    'metadata_filter': {'$and': [{'department': 'eng'}, {'level': {'$gte': 4}}]},
                },
            ),
            (
                # C4: the method is forwarded unchanged.
                'method deep search',
                {'method': 'deep_search'},
                {'query': 'q', 'method': 'deep_search'},
            ),
            (
                # C4: from_time and to_time are forwarded unchanged.
                'time range',
                {'from_time': '2026-01-01T00:00:00Z', 'to_time': '2026-02-01T00:00:00Z'},
                {
                    'query': 'q',
                    'from_time': '2026-01-01T00:00:00Z',
                    'to_time': '2026-02-01T00:00:00Z',
                },
            ),
            (
                # C4: valid_at is forwarded unchanged.
                'valid at',
                {'valid_at': '2026-06-01T00:00:00Z'},
                {'query': 'q', 'valid_at': '2026-06-01T00:00:00Z'},
            ),
            (
                # C4: every filter together reaches the request unchanged.
                'every filter together',
                {
                    'scope': SearchScope(document_id='doc_9', source_type='api'),
                    'metadata_filter': {'department': 'eng'},
                    'limit': 3,
                    'method': 'quick_search',
                    'from_time': '2026-01-01T00:00:00Z',
                    'to_time': '2026-02-01T00:00:00Z',
                },
                {
                    'query': 'q',
                    'scope': {'document_id': 'doc_9', 'source_type': 'api'},
                    'metadata_filter': {'department': 'eng'},
                    'limit': 3,
                    'method': 'quick_search',
                    'from_time': '2026-01-01T00:00:00Z',
                    'to_time': '2026-02-01T00:00:00Z',
                },
            ),
        ],
    )
    def test_search_forwards_filters_unchanged(
        self, client, mock_api, name, kwargs, want_request
    ):
        """search() sends the scope, filters, limit, method and times as given, and sets nothing else."""
        mock_api.search_memories.return_value = SearchMemoriesResponse.from_dict({'memories': []})

        client.search('q', **kwargs)

        mock_api.search_memories.assert_called_once()
        call = mock_api.search_memories.call_args.kwargs
        assert call['x_app_id'] == 'app-123', name
        assert call['request'].to_dict() == want_request, name


class TestConflictErrorMapping:
    """Test the retryable 409 errors of both create methods."""

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    @pytest.mark.parametrize(
        ('name', 'body', 'want_code', 'want_message', 'want_retryable'),
        [
            (
                # C5: a duplicate create of a document without a job is a non-retryable conflict.
                'duplicate document is not retryable',
                '{"code": "DUPLICATE_DOCUMENT", "message": "document exists", "retryable": false}',
                'DUPLICATE_DOCUMENT',
                'document exists',
                False,
            ),
            (
                # C5: a revision still active is a conflict the server marks retryable.
                'revision active is retryable',
                '{"code": "DOCUMENT_REVISION_ACTIVE", "message": "revision active", '
                '"retryable": true}',
                'DOCUMENT_REVISION_ACTIVE',
                'revision active',
                True,
            ),
            (
                # C5: a conflict body without the retryable field reads as not retryable.
                'retryable absent reads as false',
                '{"code": "DUPLICATE_DOCUMENT", "message": "document exists"}',
                'DUPLICATE_DOCUMENT',
                'document exists',
                False,
            ),
        ],
    )
    def test_409_maps_to_conflict_error(
        self,
        client,
        create_api_methods,
        op,
        name,
        body,
        want_code,
        want_message,
        want_retryable,
    ):
        """A 409 raises SmriteaConflictError with the server's code, message and retryable flag."""
        exc = ApiException(status=409)
        exc.body = body
        exc.headers = {}
        create_api_methods[op].side_effect = exc
        client._max_retries = 2

        with pytest.raises(SmriteaConflictError) as exc_info:
            _CREATE_CALLS[op](client)

        assert type(exc_info.value) is SmriteaConflictError, f'{op} {name}'
        assert exc_info.value.http_status == 409, f'{op} {name}'
        assert exc_info.value.code == want_code, f'{op} {name}'
        assert exc_info.value.message == want_message, f'{op} {name}'
        assert exc_info.value.retryable is want_retryable, f'{op} {name}'
        assert create_api_methods[op].call_count == 1, f'{op} {name}: a 409 is not retried'


class TestJobShapes:
    """Test the create handle and the get-job view shapes."""

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    @pytest.mark.parametrize(
        ('name', 'job_id', 'status'),
        [
            # C6: a new create returns a queued handle.
            ('queued handle', 'job_0123456789abcdef', IngestionJobStatus.IngestionJobStatusQueued),
            # C6: a duplicate create returns the handle of the latest job with that job's status.
            (
                'completed handle of a duplicate',
                'job_fedcba9876543210',
                IngestionJobStatus.IngestionJobStatusCompleted,
            ),
        ],
    )
    def test_create_returns_handle_with_job_id_and_status(
        self, client, create_api_methods, op, name, job_id, status
    ):
        """Both create calls return the generated handle as is: only job_id and status."""
        handle = IngestionJobHandle.from_dict({'job_id': job_id, 'status': status.value})
        create_api_methods[op].return_value = handle

        result = _CREATE_CALLS[op](client)

        assert result is handle, f'{op} {name}'
        assert result.to_dict() == {'job_id': job_id, 'status': status.value}, f'{op} {name}'

    @pytest.mark.parametrize(
        ('name', 'wire', 'want'),
        [
            (
                # C6: a completed job holds the document view and the full create result.
                'completed job with document and result',
                {
                    'job_id': 'job_done0123456789',
                    'document_id': 'doc_1',
                    'status': 'completed',
                    'document': {
                        'document_id': 'doc_1',
                        'document_identifier': 'notes-1',
                        'kind': 'document',
                        'state': 'completed',
                        'content_omitted': False,
                        'storage_url': 'https://storage.example/doc_1',
                    },
                    'result': {
                        'memories': [_MEMORY_WIRE],
                        'facts_extracted': 2,
                        'skipped_count': 0,
                        'updated_count': 1,
                        'explicit_skip': False,
                    },
                },
                {
                    'document': {
                        'document_id': 'doc_1',
                        'document_identifier': 'notes-1',
                        'kind': 'document',
                        'state': 'completed',
                        'content_omitted': False,
                        'storage_url': 'https://storage.example/doc_1',
                    },
                    'memory_ids': ['mem_1'],
                    'counts': (2, 0, 1, False),
                    'error': None,
                    'retryable': None,
                },
            ),
            (
                # C6: a failed job holds the error and the retryable flag, and no result.
                'failed job with error and retryable',
                {
                    'job_id': 'job_fail0123456789',
                    'document_id': 'doc_2',
                    'status': 'failed',
                    'error': 'extraction failed',
                    'retryable': True,
                },
                {
                    'document': None,
                    'memory_ids': None,
                    'counts': None,
                    'error': 'extraction failed',
                    'retryable': True,
                },
            ),
        ],
    )
    def test_get_ingestion_job_view_shape(
        self, client, mock_ingestion_job_api, name, wire, want
    ):
        """get_ingestion_job() returns the view with document, result, error and retryable as sent."""
        mock_ingestion_job_api.get_ingestion_job.return_value = PublicIngestionJobView.from_dict(
            wire
        )

        result = client.get_ingestion_job(wire['job_id'])

        document = result.document.to_dict() if result.document is not None else None
        assert document == want['document'], name
        assert result.error == want['error'], name
        assert result.retryable == want['retryable'], name
        if want['memory_ids'] is None:
            assert result.result is None, f'{name}: a failed job holds no result'
            return
        assert [m.id for m in result.result.memories] == want['memory_ids'], name
        counts = (
            result.result.facts_extracted,
            result.result.skipped_count,
            result.result.updated_count,
            result.result.explicit_skip,
        )
        assert counts == want['counts'], name


class TestClientInitialization:
    """Test SmriteaClient initialization."""

    def test_default_initialization(self, mock_api, mock_document_api):
        """Client initializes with default base_url and max_retries."""
        client = SmriteaClient(api_key='test-key', app_id='app-123')

        assert client._app_id == 'app-123'
        assert client._max_retries == 2

    def test_custom_base_url(self, mock_api, mock_document_api):
        """Client accepts custom base_url."""
        client = SmriteaClient(
            api_key='test-key',
            app_id='app-123',
            base_url='https://custom.api.com',
        )

        assert client._api_client.configuration.host == 'https://custom.api.com'

    def test_custom_max_retries(self, mock_api, mock_document_api):
        """Client accepts custom max_retries."""
        client = SmriteaClient(
            api_key='test-key',
            app_id='app-123',
            max_retries=5,
        )

        assert client._max_retries == 5

    def test_zero_max_retries(self, mock_api, mock_document_api):
        """Client accepts max_retries=0 to disable retries."""
        client = SmriteaClient(
            api_key='test-key',
            app_id='app-123',
            max_retries=0,
        )

        assert client._max_retries == 0

    @pytest.mark.parametrize(
        ('name', 'max_retries', 'expected'),
        [
            ('negative one clamps to zero', -1, 0),
            ('large negative clamps to zero', -100, 0),
            ('zero stays zero', 0, 0),
            ('positive is kept', 3, 3),
        ],
    )
    def test_max_retries_clamped_at_zero(
        self, mock_api, mock_document_api, name, max_retries, expected
    ):
        """Constructor clamps a negative max_retries to 0 and keeps other values."""
        client = SmriteaClient(
            api_key='test-key',
            app_id='app-123',
            max_retries=max_retries,
        )

        assert client._max_retries == expected, (
            f'{name}: max_retries={max_retries} gave {client._max_retries}, want {expected}'
        )


class TestParseRetryAfter:
    """Test _parse_retry_after() header parsing."""

    def test_parse_retry_after_valid(self):
        """_parse_retry_after() returns integer when header is valid."""
        client = SmriteaClient(api_key='test', app_id='app')
        exc = ApiException(status=429)
        exc.headers = {'Retry-After': '15'}

        result = client._parse_retry_after(exc)

        assert result == 15

    def test_parse_retry_after_no_headers(self):
        """_parse_retry_after() returns None when headers is None."""
        client = SmriteaClient(api_key='test', app_id='app')
        exc = ApiException(status=429)
        exc.headers = None

        result = client._parse_retry_after(exc)

        assert result is None

    def test_parse_retry_after_missing_header(self):
        """_parse_retry_after() returns None when Retry-After is missing."""
        client = SmriteaClient(api_key='test', app_id='app')
        exc = ApiException(status=429)
        exc.headers = {'Content-Type': 'application/json'}

        result = client._parse_retry_after(exc)

        assert result is None

    def test_parse_retry_after_invalid_value(self):
        """_parse_retry_after() returns None when header value is not an integer."""
        client = SmriteaClient(api_key='test', app_id='app')
        exc = ApiException(status=429)
        exc.headers = {'Retry-After': 'not-a-number'}

        result = client._parse_retry_after(exc)

        assert result is None

    @pytest.mark.parametrize(
        ('name', 'header_name', 'header_value', 'expected'),
        [
            ('canonical case', 'Retry-After', '15', 15),
            ('lowercase', 'retry-after', '15', 15),
            ('uppercase', 'RETRY-AFTER', '15', 15),
            ('lowercase with non-integer value', 'retry-after', 'soon', None),
        ],
    )
    def test_parse_retry_after_header_name_is_case_insensitive(
        self, name, header_name, header_value, expected
    ):
        """_parse_retry_after() matches the header name case-insensitively on HTTPHeaderDict."""
        client = SmriteaClient(api_key='test', app_id='app')
        exc = ApiException(status=429)
        headers = HTTPHeaderDict()
        headers.add(header_name, header_value)
        exc.headers = headers

        result = client._parse_retry_after(exc)

        assert result == expected, f'{name}: header {header_name}={header_value!r}'


# ==============================================================================
# Test 7: __version__ matches installed distribution metadata
# ==============================================================================


class TestVersion:
    """Test that smritea.__version__ matches the installed distribution metadata."""

    @pytest.mark.parametrize(
        ('name', 'dist_name'),
        [
            ('canonical distribution name', 'smritea-sdk'),
            ('normalized distribution name', 'smritea_sdk'),
            ('case-insensitive distribution name', 'Smritea-SDK'),
        ],
    )
    def test_version_matches_installed_distribution(self, name, dist_name):
        """smritea.__version__ equals importlib.metadata.version(dist_name)."""
        want = importlib.metadata.version(dist_name)
        assert smritea.__version__ == want, (
            f'{name}: smritea.__version__ = {smritea.__version__!r}, want {want!r}'
        )
