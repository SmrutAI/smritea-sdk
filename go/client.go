package smritea

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"time"

	"github.com/SmrutAI/smritea-sdk/go/internal/autogen"
)

// DefaultTimeout is the request timeout of the HTTP client the SDK creates when
// ClientConfig.HTTPClient is nil. It is the total budget for one HTTP exchange,
// from sending the request until the whole response body has been read. A 429
// retry starts a new exchange with a fresh budget; the retry sleep is not counted.
// A caller-supplied ClientConfig.HTTPClient is used exactly as given: the SDK adds
// no timeout to it.
const DefaultTimeout = 10 * time.Second

const retryCap = 30 * time.Second

const msgInvalidTraceID = "trace_id must be 8-100 characters of A-Z, a-z, 0-9, dot, underscore, colon or hyphen"

// ErrCodeInvalidMessages is the Code of the SmriteaBadRequestError returned when the messages
// passed to AddConversation are empty or contain a nil element. It is set locally and no
// request is sent.
const ErrCodeInvalidMessages = "INVALID_MESSAGES"

const msgInvalidMessages = "messages must be a non-empty list of non-nil messages"

// SmriteaClient is the entry point for all smritea memory operations.
// Create one instance per application and reuse it across calls.
// All methods are safe for concurrent use.
type SmriteaClient struct {
	appID      string
	maxRetries int
	api        *autogen.SDKMemoryAPIService
	docs       *autogen.SDKDocumentAPIService
	jobs       *autogen.SDKIngestionJobAPIService
	cfg        *autogen.Configuration
	// initErr is set by NewClient when ClientConfig.TraceID is invalid. It is a
	// *SmriteaBadRequestError with HTTP status 400. Every method returns it before
	// making any network call.
	initErr error
}

// NewClient constructs a SmriteaClient from the provided ClientConfig.
// If cfg.BaseURL is empty, it defaults to "https://api-us.smritea.ai".
// If cfg.MaxRetries is nil, it defaults to 2. Otherwise *cfg.MaxRetries is used, and a
// negative value is treated as 0 (no retry).
// If cfg.TraceID is set and valid, it is sent as the X-Trace-ID header on every call.
// If cfg.TraceID is set but invalid, NewClient still returns a client, and every method
// returns a *SmriteaBadRequestError (HTTP 400) with Code ErrCodeInvalidTraceID without
// sending a request.
// If cfg.HTTPClient is set, it sends every request exactly as given: the SDK adds no
// timeout to it and never closes it. If cfg.HTTPClient is nil, the SDK creates its own
// http.Client with a Timeout of DefaultTimeout (10 seconds), which bounds one HTTP
// exchange including the reading of the response body. A call that exceeds it fails
// with a *SmriteaError. The ctx argument of each method can still bound a call further.
func NewClient(cfg ClientConfig) *SmriteaClient {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://api-us.smritea.ai"
	}

	maxRetries := 2
	if cfg.MaxRetries != nil {
		maxRetries = *cfg.MaxRetries
	}
	if maxRetries < 0 {
		maxRetries = 0
	}

	configuration := autogen.NewConfiguration()
	// configuration.Host is a no-op in the autogen Go client; base URL is
	// resolved via Servers[0].URL. The autogen appends operation paths (e.g.
	// "/api/v1/sdk/memories") to this value at request time.
	configuration.Servers = autogen.ServerConfigurations{{URL: baseURL}}
	configuration.AddDefaultHeader("X-API-Key", cfg.APIKey)
	// The generated client falls back to http.DefaultClient (no timeout) when this is
	// nil, so the default client must be set here, before the generated client is built.
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = newDefaultHTTPClient(DefaultTimeout)
	}
	configuration.HTTPClient = httpClient

	var initErr error
	if cfg.TraceID != "" {
		if isValidTraceID(cfg.TraceID) {
			configuration.AddDefaultHeader("X-Trace-ID", cfg.TraceID)
		} else {
			initErr = &SmriteaBadRequestError{SmriteaError: SmriteaError{
				Message:    msgInvalidTraceID,
				Code:       ErrCodeInvalidTraceID,
				HTTPStatus: http.StatusBadRequest,
			}}
		}
	}

	apiClient := autogen.NewAPIClient(configuration)

	return &SmriteaClient{
		appID:      cfg.AppID,
		maxRetries: maxRetries,
		api:        apiClient.SDKMemoryAPI,
		docs:       apiClient.SDKDocumentAPI,
		jobs:       apiClient.SDKIngestionJobAPI,
		cfg:        configuration,
		initErr:    initErr,
	}
}

// newDefaultHTTPClient returns a new http.Client whose Timeout is timeout. Timeout
// covers the whole exchange, including reading the response body. It leaves
// http.DefaultClient and http.DefaultTransport untouched.
func newDefaultHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// isValidTraceID reports whether id is 8-100 bytes long and every byte is one of
// A-Z, a-z, 0-9, '.', '_', ':' or '-'.
func isValidTraceID(id string) bool {
	if len(id) < 8 || len(id) > 100 {
		return false
	}
	for i := range len(id) {
		b := id[i]
		isAlnum := (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
		if !isAlnum && b != '.' && b != '_' && b != ':' && b != '-' {
			return false
		}
	}
	return true
}

// toRelativeStandingConfig maps the public RelativeStanding onto the generated request type.
// It returns nil when rs is nil, so no relative_standing key is sent. Each decay parameter is
// copied as the caller set it; the SDK adds or drops no parameter. Callers run
// validateRelativeStanding first, so only a valid decay reaches this function.
func toRelativeStandingConfig(rs *RelativeStanding) *autogen.RelativeStandingConfig {
	if rs == nil {
		return nil
	}
	cfg := &autogen.RelativeStandingConfig{Importance: rs.Importance}
	if rs.Decay != nil {
		cfg.Decay = &autogen.DecayConfig{
			Function:      rs.Decay.Function,
			RatePerDay:    rs.Decay.RatePerDay,
			ZeroAfterDays: rs.Decay.ZeroAfterDays,
			ScaleDays:     rs.Decay.ScaleDays,
		}
	}
	return cfg
}

// validateRelativeStanding rejects an invalid Decay before any request is sent. A nil
// RelativeStanding or a nil Decay is valid. See validateDecay.
func validateRelativeStanding(rs *RelativeStanding) error {
	if rs == nil {
		return nil
	}
	return validateDecay(rs.Decay)
}

// Add saves one document with the given content. The optional AddOptions set the document
// identifier, metadata and relative standing. Returns an IngestionJobHandle. A new document
// makes its own queued ingestion job (its job id is not a document id). A duplicate document
// makes no job: the handle is the latest job of that document, with that job's status. A
// duplicate document that has no job returns a *SmriteaConflictError (HTTP 409, Code
// DUPLICATE_DOCUMENT). A Decay that fails validation returns a
// *SmriteaBadRequestError (Code ErrCodeInvalidDecay) and sends no request.
func (c *SmriteaClient) Add(ctx context.Context, content string, opts *AddOptions) (*IngestionJobHandle, error) {
	if c.initErr != nil {
		return nil, c.initErr
	}

	if opts != nil {
		if err := validateRelativeStanding(opts.RelativeStanding); err != nil {
			return nil, err
		}
	}

	req := autogen.DocumentCreateRequest{
		Content: content,
	}

	if opts != nil {
		if opts.DocumentIdentifier != nil {
			req.Scope = &autogen.DocumentCreateScope{DocumentIdentifier: opts.DocumentIdentifier}
		}
		if opts.Metadata != nil {
			req.Metadata = opts.Metadata
		}
		req.RelativeStanding = toRelativeStandingConfig(opts.RelativeStanding)
	}

	return withRetry[*IngestionJobHandle](ctx, c.maxRetries, func() (*IngestionJobHandle, error) {
		result, httpResp, err := c.docs.SdkCreateDocument(ctx).XAppID(c.appID).Request(req).Execute()
		if wErr := wrapHTTPError(httpResp, err); wErr != nil {
			return nil, wErr
		}
		return result, nil
	})
}

// AddConversation stores a conversation. messages must be non-empty and hold no
// nil element; otherwise it returns a *SmriteaBadRequestError (HTTP 400, Code
// ErrCodeInvalidMessages) and sends no request. The optional
// AddConversationOptions set the document identifier, metadata and relative
// standing. A Decay that fails validation returns a *SmriteaBadRequestError (Code
// ErrCodeInvalidDecay) and sends no request. Returns an IngestionJobHandle; it holds no
// memories. A new conversation makes its own queued ingestion job. A duplicate conversation
// makes no job: the handle is the latest job of that document, with that job's status. A
// duplicate that has no job returns a *SmriteaConflictError (HTTP 409, Code DUPLICATE_DOCUMENT).
func (c *SmriteaClient) AddConversation(
	ctx context.Context,
	messages []*Message,
	opts *AddConversationOptions,
) (*IngestionJobHandle, error) {
	if c.initErr != nil {
		return nil, c.initErr
	}

	inputs, err := toAutogenMessages(messages)
	if err != nil {
		return nil, err
	}

	if opts != nil {
		if err := validateRelativeStanding(opts.RelativeStanding); err != nil {
			return nil, err
		}
	}

	req := autogen.CreateMemoryRequest{
		Messages: inputs,
	}

	if opts != nil {
		if opts.DocumentIdentifier != nil {
			req.Scope = &autogen.MemoryCreateScope{DocumentIdentifier: opts.DocumentIdentifier}
		}
		if opts.Metadata != nil {
			req.Metadata = opts.Metadata
		}
		req.RelativeStanding = toRelativeStandingConfig(opts.RelativeStanding)
	}

	return withRetry[*IngestionJobHandle](ctx, c.maxRetries, func() (*IngestionJobHandle, error) {
		result, httpResp, callErr := c.api.CreateMemory(ctx).XAppID(c.appID).Request(req).Execute()
		if wErr := wrapHTTPError(httpResp, callErr); wErr != nil {
			return nil, wErr
		}
		return result, nil
	})
}

// toAutogenMessages converts the public messages to the generated request type.
// It returns a *SmriteaBadRequestError when messages is empty or holds a nil element.
func toAutogenMessages(messages []*Message) ([]autogen.MemoryMessageInput, error) {
	if len(messages) == 0 {
		return nil, newInvalidMessagesError()
	}
	inputs := make([]autogen.MemoryMessageInput, 0, len(messages))
	for i := range messages {
		m := messages[i]
		if m == nil {
			return nil, newInvalidMessagesError()
		}
		inputs = append(inputs, autogen.MemoryMessageInput{
			ActorId:         m.ActorID,
			ActorType:       m.ActorType,
			Content:         m.Content,
			ActorName:       m.ActorName,
			EventOccurredAt: m.EventOccurredAt,
		})
	}
	return inputs, nil
}

func newInvalidMessagesError() error {
	return &SmriteaBadRequestError{SmriteaError: SmriteaError{
		Message:    msgInvalidMessages,
		Code:       ErrCodeInvalidMessages,
		HTTPStatus: http.StatusBadRequest,
	}}
}

// Search retrieves memories ranked by relevance to the given query.
// The optional SearchOptions control the document and source type scope,
// result count, and graph traversal depth.
// Returns an empty (non-nil) slice when no memories match.
func (c *SmriteaClient) Search(ctx context.Context, query string, opts *SearchOptions) ([]*SearchResult, error) {
	if c.initErr != nil {
		return nil, c.initErr
	}

	// Query is a non-pointer required field in SearchMemoryRequest.
	req := autogen.SearchMemoryRequest{
		Query: query,
	}

	if opts != nil {
		if opts.Scope != nil {
			req.Scope = &autogen.MemoryFilterScope{
				DocumentId: opts.Scope.DocumentID,
				SourceType: opts.Scope.SourceType,
			}
		}
		// SearchOptions uses *int32 to match the autogen types directly.
		req.Limit = opts.Limit
		req.GraphDepth = opts.GraphDepth
		req.FromTime = opts.FromTime
		req.ToTime = opts.ToTime
		req.ValidAt = opts.ValidAt
		if opts.Method != nil {
			method := autogen.SearchMethod(*opts.Method)
			req.Method = &method
		}
		if opts.RerankerType != nil {
			rt := autogen.RerankerType(*opts.RerankerType)
			req.RerankerType = &rt
		}
		if opts.MetadataFilter != nil {
			req.MetadataFilter = opts.MetadataFilter
		}
		req.SpeakerActorId = opts.SpeakerActorID
	}

	return withRetry[[]*SearchResult](ctx, c.maxRetries, func() ([]*SearchResult, error) {
		// Method is SearchMemories (plural), not SearchMemory.
		respBody, httpResp, err := c.api.SearchMemories(ctx).XAppID(c.appID).Request(req).Execute()
		if wErr := wrapHTTPError(httpResp, err); wErr != nil {
			return nil, wErr
		}
		// GetMemories() returns []SearchResult (value slice); convert to
		// []*SearchResult so callers can safely retain individual pointers.
		memories := respBody.GetMemories()
		results := make([]*SearchResult, len(memories))
		for i := range memories {
			m := memories[i]
			results[i] = &m
		}
		return results, nil
	})
}

// Get fetches a single memory by its ID. Returns SmriteaNotFoundError when
// the memory does not exist.
func (c *SmriteaClient) Get(ctx context.Context, memoryID string) (*Memory, error) {
	if c.initErr != nil {
		return nil, c.initErr
	}

	return withRetry[*Memory](ctx, c.maxRetries, func() (*Memory, error) {
		result, httpResp, err := c.api.GetMemory(ctx, memoryID).XAppID(c.appID).Execute()
		if wErr := wrapHTTPError(httpResp, err); wErr != nil {
			return nil, wErr
		}
		return result, nil
	})
}

// GetIngestionJob reads the current state of one ingestion job and returns it. It does not wait:
// the caller polls until the status is completed or failed. Returns SmriteaNotFoundError when
// the job does not exist.
func (c *SmriteaClient) GetIngestionJob(ctx context.Context, jobID string) (*PublicIngestionJobView, error) {
	if c.initErr != nil {
		return nil, c.initErr
	}

	return withRetry[*PublicIngestionJobView](ctx, c.maxRetries, func() (*PublicIngestionJobView, error) {
		result, httpResp, err := c.jobs.GetIngestionJob(ctx, jobID).XAppID(c.appID).Execute()
		if wErr := wrapHTTPError(httpResp, err); wErr != nil {
			return nil, wErr
		}
		return result, nil
	})
}

// Delete permanently removes a memory by its ID. Returns SmriteaNotFoundError
// when the memory does not exist.
func (c *SmriteaClient) Delete(ctx context.Context, memoryID string) error {
	if c.initErr != nil {
		return c.initErr
	}

	_, err := withRetry[struct{}](ctx, c.maxRetries, func() (struct{}, error) {
		httpResp, err := c.api.DeleteMemory(ctx, memoryID).XAppID(c.appID).Execute()
		if wErr := wrapHTTPError(httpResp, err); wErr != nil {
			return struct{}{}, wErr
		}
		return struct{}{}, nil
	})
	return err
}

// GetAll is not yet implemented. The list memories endpoint is pending server-side
// implementation. This method is provided for forward compatibility.
func (c *SmriteaClient) GetAll(_ context.Context) ([]*Memory, error) {
	if c.initErr != nil {
		return nil, c.initErr
	}

	return nil, errors.New("smritea: GetAll() is not yet available. " +
		"The list memories endpoint is pending server-side implementation")
}

// withRetry executes fn up to maxRetries+1 times, retrying only on
// SmriteaTooManyRequestsError. Other errors are returned immediately. After all
// retries are exhausted, the last SmriteaTooManyRequestsError is returned.
func withRetry[T any](ctx context.Context, maxRetries int, fn func() (T, error)) (T, error) {
	for attempt := 0; attempt <= maxRetries; attempt++ {
		result, err := fn()
		if err == nil {
			return result, nil
		}

		var rateErr *SmriteaTooManyRequestsError
		if errors.As(err, &rateErr) && attempt < maxRetries {
			delay := retryDelay(attempt, rateErr.RetryAfter)
			select {
			case <-ctx.Done():
				var zero T
				// Wrap with %w so wrapcheck is satisfied while preserving the
				// error chain — errors.Is(err, context.Canceled) still works.
				return zero, fmt.Errorf("%w", ctx.Err())
			case <-time.After(delay):
				continue
			}
		}

		var zero T
		return zero, err
	}

	// Unreachable for maxRetries >= 0: the loop always returns. NewClient clamps negative values to 0.
	var zero T
	return zero, &SmriteaError{Message: "max retries exceeded"}
}

// retryDelay computes how long to sleep before the next retry attempt.
// When retryAfter is provided by the server, 90 % of that value is used (to
// account for clock skew) capped at retryCap. Otherwise exponential backoff
// with ±25 % jitter is applied, also capped at retryCap.
func retryDelay(attempt int, retryAfter *int) time.Duration {
	if retryAfter != nil && *retryAfter > 0 {
		// Compute in nanoseconds first to avoid float64→Duration truncation
		// (time.Duration(0.9) truncates to 0 nanoseconds).
		advised := time.Duration(float64(*retryAfter) * 0.9 * float64(time.Second))
		return min(advised, retryCap)
	}

	base := min(
		time.Duration(math.Pow(2, float64(attempt)))*time.Second,
		retryCap,
	)
	// Apply ±25 % jitter: multiply base by a factor in [0.75, 1.25].
	//nolint:gosec // math/rand is intentional here; jitter does not require cryptographic randomness.
	jitter := time.Duration(float64(base) * (0.75 + 0.5*rand.Float64()))
	return min(jitter, retryCap)
}

// wrapHTTPError translates a raw HTTP error into a typed SmriteaError.
// When resp is available the body is read and mapError is used to produce
// the most specific error subtype. Without a response a generic SmriteaError
// is returned. Returns nil when err is nil.
func wrapHTTPError(resp *http.Response, err error) error {
	if err == nil {
		return nil
	}
	if resp != nil {
		defer resp.Body.Close()
		body, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			// Body unreadable; still map by status code with an empty body.
			body = []byte{}
		}
		return mapError(resp, body)
	}
	return &SmriteaError{Message: err.Error()}
}
