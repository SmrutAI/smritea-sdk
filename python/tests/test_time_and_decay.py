"""Unit tests for Instant strings, RelativeStanding decay and the INVALID_INSTANT error code."""

from __future__ import annotations

from unittest.mock import MagicMock

import pytest

from smritea import Decay, Message, RelativeStanding, SmriteaBadRequestError, SmriteaClient
from smritea._internal.autogen.smritea_cloud_sdk.exceptions import ApiException
from smritea._internal.autogen.smritea_cloud_sdk.models import (
    MemoryResponse,
    SearchMemoryResult,
)

_MESSAGE = Message(actor_id='alice', actor_type='user', content='content')
_MESSAGE_WITH_BAD_INSTANT = Message(
    actor_id='alice', actor_type='user', content='content', event_occurred_at='yesterday'
)

# The two methods that create content, each with the generated API method it must call.
_CREATE_CALLS = {
    'add': lambda c, **kwargs: c.add('content', **kwargs),
    'add_conversation': lambda c, **kwargs: c.add_conversation([_MESSAGE], **kwargs),
}
_CREATE_OPERATIONS = [pytest.param(name, id=name) for name in _CREATE_CALLS]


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
def client(mock_api, mock_document_api):
    """Create a SmriteaClient with mocked APIs."""
    return SmriteaClient(api_key='test-key', app_id='app-123')


@pytest.fixture
def create_api_methods(mock_api, mock_document_api):
    """Map each create operation name to the mocked generated API method it must call."""
    return {
        'add': mock_document_api.sdk_create_document,
        'add_conversation': mock_api.create_memory,
    }


# ==============================================================================
# Instant strings are sent and returned as the same text
# ==============================================================================


class TestInstantStrings:
    """The SDK keeps Instant strings as str and never converts them."""

    @pytest.mark.parametrize(
        ('name', 'event_occurred_at'),
        [
            ('whole seconds UTC', '2026-06-01T00:00:00Z'),
            ('end of day', '2026-12-31T23:59:59Z'),
            ('request fraction kept as given for the server to truncate', '2026-06-01T00:00:00.789Z'),
            ('malformed text is not validated client side', 'yesterday'),
        ],
    )
    def test_add_conversation_sends_event_occurred_at_unchanged(
        self, client, mock_api, name, event_occurred_at
    ):
        """add_conversation() puts each message's event_occurred_at on the request as given."""
        message = Message(
            actor_id='alice',
            actor_type='user',
            content='content',
            event_occurred_at=event_occurred_at,
        )

        client.add_conversation([message])

        request = mock_api.create_memory.call_args.kwargs['request']
        sent = request.messages[0].event_occurred_at
        assert sent == event_occurred_at, f'{name}: event_occurred_at = {sent!r}'
        assert isinstance(sent, str), f'{name}: not a str'

    @pytest.mark.parametrize(
        ('name', 'kwargs'),
        [
            ('valid_at only', {'valid_at': '2026-06-01T00:00:00Z'}),
            (
                'from_time and to_time',
                {'from_time': '2026-01-01T00:00:00Z', 'to_time': '2026-12-31T23:59:59Z'},
            ),
            ('from_time only', {'from_time': '2026-01-01T00:00:00Z'}),
            ('to_time only', {'to_time': '2026-12-31T23:59:59Z'}),
        ],
    )
    def test_search_sends_time_fields_unchanged(self, client, mock_api, name, kwargs):
        """search() puts each time field on the request exactly as given."""
        mock_response = MagicMock()
        mock_response.memories = []
        mock_api.search_memories.return_value = mock_response

        client.search('query', **kwargs)

        request = mock_api.search_memories.call_args.kwargs['request']
        for field in ('from_time', 'to_time', 'valid_at'):
            assert getattr(request, field) == kwargs.get(field), (
                f'{name}: {field} = {getattr(request, field)!r}, want {kwargs.get(field)!r}'
            )

    @pytest.mark.parametrize(
        ('name', 'active_from', 'active_to'),
        [
            ('both set', '2026-06-01T00:00:00Z', '2026-06-30T23:59:59Z'),
            ('Timeless start, still valid', None, None),
            ('still valid', '2026-06-01T00:00:00Z', None),
        ],
    )
    def test_memory_response_keeps_validity_window_as_text(self, name, active_from, active_to):
        """MemoryResponse parses active_from and active_to to the same text, never datetime."""
        payload = {'id': 'mem_1', 'active_from': active_from, 'active_to': active_to}

        memory = MemoryResponse.from_dict(payload)

        assert memory is not None
        assert memory.active_from == active_from, f'{name}: active_from = {memory.active_from!r}'
        assert memory.active_to == active_to, f'{name}: active_to = {memory.active_to!r}'
        assert memory.to_dict().get('active_from') == active_from, f'{name}: round trip'
        assert memory.to_dict().get('active_to') == active_to, f'{name}: round trip'

    @pytest.mark.parametrize(
        ('name', 'active_from', 'active_to'),
        [
            ('both set', '2026-06-01T00:00:00Z', '2026-06-30T23:59:59Z'),
            ('Timeless start, still valid', None, None),
        ],
    )
    def test_search_result_keeps_validity_window_as_text(self, name, active_from, active_to):
        """SearchMemoryResult parses active_from and active_to to the same text."""
        payload = {'id': 'mem_1', 'active_from': active_from, 'active_to': active_to}

        result = SearchMemoryResult.from_dict(payload)

        assert result is not None
        assert result.active_from == active_from, f'{name}: active_from = {result.active_from!r}'
        assert result.active_to == active_to, f'{name}: active_to = {result.active_to!r}'


# ==============================================================================
# RelativeStanding decay
# ==============================================================================


class TestRelativeStandingDecay:
    """RelativeStanding maps onto the generated request with the new decay object."""

    @pytest.mark.parametrize(
        ('name', 'decay', 'want_wire'),
        [
            (
                'exponential',
                Decay(function='exponential', rate_per_day=0.05),
                {'function': 'exponential', 'rate_per_day': 0.05},
            ),
            (
                'linear',
                Decay(function='linear', zero_after_days=90),
                {'function': 'linear', 'zero_after_days': 90},
            ),
            (
                'gaussian',
                Decay(function='gaussian', scale_days=30.5),
                {'function': 'gaussian', 'scale_days': 30.5},
            ),
            ('none', Decay(function='none'), {'function': 'none'}),
        ],
    )
    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_create_maps_decay_function(
        self, client, create_api_methods, op, name, decay, want_wire
    ):
        """Both create calls send decay with only the parameter that belongs to the function."""
        _CREATE_CALLS[op](client, relative_standing=RelativeStanding(importance=0.8, decay=decay))

        request = create_api_methods[op].call_args.kwargs['request']
        wire = request.to_dict()['relative_standing']
        assert wire == {'importance': 0.8, 'decay': want_wire}, f'{op} {name}: wire = {wire!r}'

    @pytest.mark.parametrize(
        ('name', 'relative_standing', 'want_wire'),
        [
            ('importance only', RelativeStanding(importance=0.5), {'importance': 0.5}),
            (
                'decay only keeps the importance unset',
                RelativeStanding(decay=Decay(function='none')),
                {'decay': {'function': 'none'}},
            ),
            ('empty', RelativeStanding(), {}),
        ],
    )
    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_create_omits_unset_standing_fields(
        self, client, create_api_methods, op, name, relative_standing, want_wire
    ):
        """An unset importance or decay stays off the wire, so the server defaults apply."""
        _CREATE_CALLS[op](client, relative_standing=relative_standing)

        request = create_api_methods[op].call_args.kwargs['request']
        assert request.to_dict()['relative_standing'] == want_wire, f'{op} {name}'

    @pytest.mark.parametrize('op', _CREATE_OPERATIONS)
    def test_create_without_relative_standing_sends_none(self, client, create_api_methods, op):
        """No relative_standing argument sends no relative_standing."""
        _CREATE_CALLS[op](client)

        request = create_api_methods[op].call_args.kwargs['request']
        assert request.relative_standing is None, op

    @pytest.mark.parametrize(
        ('name', 'field'),
        [
            ('decay_factor is gone', 'decay_factor'),
            ('decay_function is gone', 'decay_function'),
        ],
    )
    def test_old_decay_fields_are_removed(self, name, field):
        """The old flat decay fields no longer exist on RelativeStanding."""
        assert field not in RelativeStanding.model_fields, name
        with pytest.raises(AttributeError):
            getattr(RelativeStanding(), field)


class TestDecayValidation:
    """Decay requires exactly the parameter that belongs to its function, greater than 0."""

    @pytest.mark.parametrize(
        ('name', 'kwargs'),
        [
            ('exponential without rate_per_day', {'function': 'exponential'}),
            ('linear without zero_after_days', {'function': 'linear'}),
            ('gaussian without scale_days', {'function': 'gaussian'}),
            (
                'exponential with the linear parameter',
                {'function': 'exponential', 'zero_after_days': 10},
            ),
            (
                'exponential with its own and a foreign parameter',
                {'function': 'exponential', 'rate_per_day': 0.1, 'scale_days': 5},
            ),
            ('linear with the gaussian parameter', {'function': 'linear', 'scale_days': 10}),
            ('gaussian with the exponential parameter', {'function': 'gaussian', 'rate_per_day': 1}),
            ('none with a parameter', {'function': 'none', 'rate_per_day': 0.1}),
            ('exponential rate zero', {'function': 'exponential', 'rate_per_day': 0}),
            ('exponential rate negative', {'function': 'exponential', 'rate_per_day': -0.1}),
            ('linear zero', {'function': 'linear', 'zero_after_days': 0}),
            ('linear negative', {'function': 'linear', 'zero_after_days': -5}),
            ('gaussian zero', {'function': 'gaussian', 'scale_days': 0}),
            ('gaussian negative', {'function': 'gaussian', 'scale_days': -1}),
            ('unknown function', {'function': 'step', 'rate_per_day': 1}),
            ('missing function', {'rate_per_day': 1}),
        ],
    )
    def test_invalid_decay_is_rejected(self, name, kwargs):
        """An invalid decay raises ValueError (pydantic.ValidationError) before any request."""
        with pytest.raises(ValueError):
            Decay(**kwargs)

    @pytest.mark.parametrize(
        ('name', 'kwargs'),
        [
            ('exponential', {'function': 'exponential', 'rate_per_day': 0.001}),
            ('linear', {'function': 'linear', 'zero_after_days': 1}),
            ('gaussian', {'function': 'gaussian', 'scale_days': 365}),
            ('none', {'function': 'none'}),
        ],
    )
    def test_valid_decay_is_accepted(self, name, kwargs):
        """A decay with the matching parameter, greater than 0, is accepted."""
        decay = Decay(**kwargs)

        assert decay.function == kwargs['function'], name


# ==============================================================================
# INVALID_INSTANT wire code
# ==============================================================================


class TestInvalidInstant:
    """A malformed time input comes back as HTTP 400 with code INVALID_INSTANT."""

    @pytest.mark.parametrize(
        ('name', 'call'),
        [
            (
                'add_conversation event_occurred_at',
                lambda c: c.add_conversation([_MESSAGE_WITH_BAD_INSTANT]),
            ),
            ('search valid_at', lambda c: c.search('query', valid_at='2026-06-01')),
            ('search from_time', lambda c: c.search('query', from_time='2026-06-01 00:00:00')),
            ('search to_time', lambda c: c.search('query', to_time='2026-06-01T00:00:00+02:00')),
        ],
    )
    def test_invalid_instant_maps_to_bad_request(self, client, mock_api, name, call):
        """The wire code INVALID_INSTANT raises SmriteaBadRequestError and keeps the code."""
        exc = ApiException(status=400)
        exc.body = (
            '{"code": "INVALID_INSTANT", "message": "invalid instant", '
            '"request_id": "req_42", "retryable": false}'
        )
        exc.headers = {}
        mock_api.create_memory.side_effect = exc
        mock_api.search_memories.side_effect = exc

        with pytest.raises(SmriteaBadRequestError) as exc_info:
            call(client)

        error = exc_info.value
        assert error.http_status == 400, f'{name}: http_status = {error.http_status!r}'
        assert error.code == 'INVALID_INSTANT', f'{name}: code = {error.code!r}'
        assert error.message == 'invalid instant', f'{name}: message = {error.message!r}'
        assert error.retryable is False, f'{name}: retryable = {error.retryable!r}'
        assert error.request_id == 'req_42', f'{name}: request_id = {error.request_id!r}'
