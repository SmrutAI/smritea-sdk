package smritea

import (
	"net/http"

	"github.com/SmrutAI/smritea-sdk/go/internal/autogen"
)

// Memory is the canonical return type for a stored memory.
type Memory = autogen.MemoryResponse

// IngestionJobHandle is the 202 response of Add() and AddConversation(): the id and status of
// an ingestion job (GetJobId(), GetStatus()). A new document gets the job that call made. A
// duplicate document gets the latest job of that document. The job id is not a document id.
type IngestionJobHandle = autogen.IngestionJobHandle

// PublicIngestionJobView is the state of one ingestion job, returned by GetIngestionJob: GetJobId(),
// GetDocumentId(), GetStatus() (queued, processing, completed or failed), and, when set, GetError()
// and GetRetryable() for a failed job, GetResult() (a CreateMemoryResponse) and GetDocument() (a
// DocumentView) for a completed job.
type PublicIngestionJobView = autogen.PublicIngestionJobView

// CreateMemoryResponse is the result of a completed ingestion job: the memories with their full
// content, ExplicitSkip, FactsExtracted, SkippedCount and UpdatedCount.
type CreateMemoryResponse = autogen.CreateMemoryResponse

// DocumentView is the saved document of an ingestion job.
type DocumentView = autogen.DocumentView

// SearchResult is a single ranked search result.
type SearchResult = autogen.SearchMemoryResponse

// SearchMemoriesResponse wraps the list returned by the search endpoint.
type SearchMemoriesResponse = autogen.SearchMemoriesResponse

// ClientConfig holds constructor options for SmriteaClient.
type ClientConfig struct {
	APIKey     string //nolint:gosec // G117: APIKey is a public config field name, not a secret value.
	AppID      string
	BaseURL    string       // default: https://api-us.smritea.ai
	MaxRetries *int         // nil: default 2; pointer to 0: no retry; pointer to N: N retries
	TraceID    string       // optional; 8-100 bytes of A-Z, a-z, 0-9, '.', '_', ':', '-'; sent as X-Trace-ID on every call
	HTTPClient *http.Client // optional; sends every request as given (your own transport, proxy, TLS, timeout; the SDK adds no timeout and never closes it); nil: a new client with Timeout DefaultTimeout (10s)
}

// Int returns a pointer to v. It is a convenience for setting ClientConfig.MaxRetries,
// for example ClientConfig{MaxRetries: Int(0)} to disable retries.
func Int(v int) *int { return &v }

// Message is one conversation message passed to AddConversation.
//
// Use NewMessage with the fluent With* methods for ergonomic construction:
//
//	msg := smritea.NewMessage("alice", "user", "I am vegetarian").WithActorName("Alice")
type Message struct {
	// ActorID is the speaker's identifier. Required.
	ActorID string
	// ActorType is the speaker's type. Required. Accepted values: "user", "agent", "system".
	ActorType string
	// Content is the message text. Required.
	Content string
	// ActorName is the speaker's display name. Optional.
	ActorName *string
	// EventOccurredAt is when the message happened. Instant form: RFC 3339, UTC, suffix Z, whole
	// seconds, for example 2026-05-20T18:05:00Z. The server resolves relative words from it. A UTC
	// offset or any other form is rejected with ErrCodeInvalidInstant. Optional; the server uses the
	// current time when it is nil.
	EventOccurredAt *string
}

// NewMessage returns a Message with the three required fields set.
func NewMessage(actorID, actorType, content string) *Message {
	return &Message{ActorID: actorID, ActorType: actorType, Content: content}
}

// WithActorName sets ActorName.
func (m *Message) WithActorName(name string) *Message { m.ActorName = &name; return m }

// WithEventOccurredAt sets EventOccurredAt, an RFC 3339 datetime string.
func (m *Message) WithEventOccurredAt(t string) *Message { m.EventOccurredAt = &t; return m }

// SearchScope narrows a Search to one document or one source type. Every field is optional;
// an unset field does not filter.
type SearchScope struct {
	// DocumentID restricts results to the memories of one document.
	// A document id ("doc_...") or your own document identifier. Max 255 characters.
	DocumentID *string
	// SourceType restricts results by how the memories were created.
	// Accepted values: "conversation", "document", "api".
	SourceType *string
}

// NewSearchScope returns a new empty SearchScope ready for fluent configuration.
func NewSearchScope() *SearchScope { return &SearchScope{} }

// WithDocumentID sets DocumentID.
func (s *SearchScope) WithDocumentID(id string) *SearchScope { s.DocumentID = &id; return s }

// WithSourceType sets SourceType.
func (s *SearchScope) WithSourceType(t string) *SearchScope { s.SourceType = &t; return s }

// Decay function names accepted by Decay.Function. Each function takes exactly one parameter.
const (
	// DecayNone turns temporal decay off. It takes no parameter.
	DecayNone = "none"
	// DecayExponential decays the weight as e^(-RatePerDay * age_days). It takes RatePerDay, which must be > 0.
	DecayExponential = "exponential"
	// DecayLinear decays the weight as max(0, 1 - age_days/ZeroAfterDays). It takes ZeroAfterDays, which must be > 0.
	DecayLinear = "linear"
	// DecayGaussian decays the weight as e^(-(age_days/ScaleDays)^2). It takes ScaleDays, which must be > 0.
	DecayGaussian = "gaussian"
)

// Decay is the temporal decay of a memory. Function selects the shape. Set exactly the
// parameter that belongs to Function and leave the other two nil. The NewNoDecay,
// NewExponentialDecay, NewLinearDecay and NewGaussianDecay constructors build a matching value.
type Decay struct {
	// Function is one of DecayNone, DecayExponential, DecayLinear or DecayGaussian. Required.
	Function string
	// RatePerDay is the exponential decay rate per day. Set it only when Function is
	// DecayExponential. Must be > 0.
	RatePerDay *float32
	// ZeroAfterDays is the age in days at which a linear weight reaches zero. Set it only when
	// Function is DecayLinear. Must be > 0.
	ZeroAfterDays *float32
	// ScaleDays is the gaussian scale in days; the weight is about 0.37 at ScaleDays. Set it only
	// when Function is DecayGaussian. Must be > 0.
	ScaleDays *float32
}

// NewNoDecay returns a Decay that turns temporal decay off.
func NewNoDecay() *Decay { return &Decay{Function: DecayNone} }

// NewExponentialDecay returns an exponential Decay with the given rate per day. ratePerDay must be > 0.
func NewExponentialDecay(ratePerDay float32) *Decay {
	return &Decay{Function: DecayExponential, RatePerDay: &ratePerDay}
}

// NewLinearDecay returns a linear Decay that reaches zero after zeroAfterDays. zeroAfterDays must be > 0.
func NewLinearDecay(zeroAfterDays float32) *Decay {
	return &Decay{Function: DecayLinear, ZeroAfterDays: &zeroAfterDays}
}

// NewGaussianDecay returns a gaussian Decay with the given scale in days. scaleDays must be > 0.
func NewGaussianDecay(scaleDays float32) *Decay {
	return &Decay{Function: DecayGaussian, ScaleDays: &scaleDays}
}

// RelativeStanding groups per-memory importance and temporal decay parameters.
type RelativeStanding struct {
	// Importance is the memory importance score (0-1). Higher ranks higher in search.
	Importance *float32
	// Decay is the temporal decay of the memory. nil: the app decay applies, else the system decay.
	Decay *Decay
}

// NewRelativeStanding returns a new empty RelativeStanding ready for fluent configuration.
func NewRelativeStanding() *RelativeStanding { return &RelativeStanding{} }

// WithImportance sets the importance score.
func (r *RelativeStanding) WithImportance(v float32) *RelativeStanding { r.Importance = &v; return r }

// WithDecay sets the temporal decay. Build d with NewNoDecay, NewExponentialDecay,
// NewLinearDecay or NewGaussianDecay.
func (r *RelativeStanding) WithDecay(d *Decay) *RelativeStanding { r.Decay = d; return r }

// AddOptions are the optional parameters for Client.Add.
//
// Use NewAddOptions() with fluent With* methods for ergonomic construction:
//
//	opts := smritea.NewAddOptions().WithDocumentIdentifier("handbook-2026")
//	doc, err := client.Add(ctx, "content", opts)
type AddOptions struct {
	// DocumentIdentifier is a caller-chosen identifier for the document. When nil, the server
	// generates one.
	DocumentIdentifier *string
	Metadata           map[string]any
	// RelativeStanding sets importance and temporal decay configuration for this document.
	RelativeStanding *RelativeStanding
}

// NewAddOptions returns a new empty AddOptions ready for fluent configuration.
func NewAddOptions() *AddOptions { return &AddOptions{} }

// WithDocumentIdentifier sets DocumentIdentifier.
func (o *AddOptions) WithDocumentIdentifier(id string) *AddOptions {
	o.DocumentIdentifier = &id
	return o
}

// WithMetadata sets Metadata.
func (o *AddOptions) WithMetadata(m map[string]any) *AddOptions { o.Metadata = m; return o }

// WithRelativeStanding sets importance and decay configuration.
func (o *AddOptions) WithRelativeStanding(r *RelativeStanding) *AddOptions {
	o.RelativeStanding = r
	return o
}

// AddConversationOptions are the optional parameters for Client.AddConversation.
//
// Use NewAddConversationOptions() with fluent With* methods for ergonomic construction:
//
//	opts := smritea.NewAddConversationOptions().WithDocumentIdentifier("standup-2026-05-20")
//	result, err := client.AddConversation(ctx, messages, opts)
type AddConversationOptions struct {
	// DocumentIdentifier is a custom name for the conversation's document. When nil, the server
	// generates one.
	DocumentIdentifier *string
	Metadata           map[string]any
	// RelativeStanding sets importance and temporal decay configuration for the memories
	// extracted from this conversation.
	RelativeStanding *RelativeStanding
}

// NewAddConversationOptions returns a new empty AddConversationOptions ready for fluent configuration.
func NewAddConversationOptions() *AddConversationOptions { return &AddConversationOptions{} }

// WithDocumentIdentifier sets DocumentIdentifier.
func (o *AddConversationOptions) WithDocumentIdentifier(id string) *AddConversationOptions {
	o.DocumentIdentifier = &id
	return o
}

// WithMetadata sets Metadata.
func (o *AddConversationOptions) WithMetadata(m map[string]any) *AddConversationOptions {
	o.Metadata = m
	return o
}

// WithRelativeStanding sets importance and decay configuration.
func (o *AddConversationOptions) WithRelativeStanding(r *RelativeStanding) *AddConversationOptions {
	o.RelativeStanding = r
	return o
}

// SearchOptions are the optional parameters for Client.Search.
//
// Use NewSearchOptions() with fluent With* methods for ergonomic construction:
//
//	opts := smritea.NewSearchOptions().WithScope(smritea.NewSearchScope().WithSourceType("document")).WithLimit(10)
//	results, err := client.Search(ctx, "query", opts)
type SearchOptions struct {
	// SpeakerActorID identifies who is asking this search query. NEVER used for
	// filtering — it does not narrow or bias which memories are returned. The
	// backend resolves it to the speaker's entity and uses it for
	// speaker-context query augmentation and audit attribution. Independent of
	// Scope, which remains the only filtering mechanism. Nil = anonymous or
	// system-initiated search. Max 64 characters.
	SpeakerActorID *string
	Scope          *SearchScope
	Limit          *int32
	GraphDepth     *int32
	// FromTime is the start of a Time filter, an Instant in RFC 3339 form (UTC, suffix Z, whole
	// seconds, for example 2026-01-01T00:00:00Z; a fraction is truncated; a UTC offset, +00:00
	// included, or any other form is rejected with ErrCodeInvalidInstant).
	// Returns memories whose Validity window overlaps [FromTime, infinity). Can be used alone
	// (open-ended). With ToTime the range is [FromTime, ToTime], and FromTime must be on or before
	// ToTime. Cannot be combined with ValidAt.
	FromTime *string
	// ToTime is the end of a Time filter, an Instant in the same form as FromTime, for example
	// 2026-06-30T23:59:59Z. The end is inclusive. Returns memories whose Validity window overlaps
	// (-infinity, ToTime]. Can be used alone (open-ended). With FromTime the range is
	// [FromTime, ToTime]. Cannot be combined with ValidAt.
	ToTime *string
	// ValidAt is the Reference time of a Time filter, an Instant in the same form as FromTime, for
	// example 2026-06-01T09:30:00Z. Returns memories whose Validity window covers this Instant. A
	// memory with no start and no end matches every ValidAt. Cannot be combined with FromTime or
	// ToTime.
	ValidAt *string
	// Method overrides the search method. Accepted values: "quick_search", "deep_search",
	// "context_aware_search". Defaults to app config if nil.
	Method *string
	// RerankerType overrides the reranker. Accepted values: "rrf_temporal", "rrf", "temporal",
	// "node_distance", "mmr", "cross_encoder", "cross_encoder_temporal". Only applies to
	// deep_search. Defaults to app config if nil.
	RerankerType *string
	// MetadataFilter is a MongoDB-style operator DSL for filtering search results by their metadata.
	// Supports $eq, $ne, $gt, $gte, $lt, $lte, $in, $nin, $and, $or, $not, and wildcard "*".
	// Values must be string, int64, or float64. Booleans and nested objects are rejected by the server.
	// Example: map[string]any{"department": "engineering"} or
	// map[string]any{"level": map[string]any{"$gte": 4}}.
	// Note: $contains is not supported. A search that uses it is rejected with HTTP 422
	// (code CONTAINS_NOT_SUPPORTED).
	MetadataFilter map[string]any
}

// NewSearchOptions returns a new empty SearchOptions ready for fluent configuration.
func NewSearchOptions() *SearchOptions { return &SearchOptions{} }

// WithSpeakerActorID sets the non-filtering speaker identity for this search.
// The backend resolves it to the speaker's entity for speaker-context query
// augmentation and audit attribution; it never narrows results.
func (o *SearchOptions) WithSpeakerActorID(id string) *SearchOptions {
	o.SpeakerActorID = &id
	return o
}

// WithScope sets the document and source type filter for this search operation.
func (o *SearchOptions) WithScope(s *SearchScope) *SearchOptions { o.Scope = s; return o }

// WithLimit sets the number of results. It must not exceed the server's top_n_max
// (default 20); omit it to use the app's top_n.
func (o *SearchOptions) WithLimit(n int32) *SearchOptions { o.Limit = &n; return o }

// WithGraphDepth sets the graph traversal depth, 1-5; omit it to use the system default.
func (o *SearchOptions) WithGraphDepth(d int32) *SearchOptions { o.GraphDepth = &d; return o }

// WithFromTime sets the start of a time range filter. It can be used alone (open-ended).
func (o *SearchOptions) WithFromTime(t string) *SearchOptions {
	o.FromTime = &t
	return o
}

// WithToTime sets the end of a time range filter. It can be used alone (open-ended).
func (o *SearchOptions) WithToTime(t string) *SearchOptions {
	o.ToTime = &t
	return o
}

// WithValidAt sets the Reference time of the Time filter: memories whose Validity window covers
// this Instant. t must be in the Instant form described on SearchOptions.ValidAt.
func (o *SearchOptions) WithValidAt(t string) *SearchOptions {
	o.ValidAt = &t
	return o
}

// WithMethod sets the search method override.
func (o *SearchOptions) WithMethod(m string) *SearchOptions {
	o.Method = &m
	return o
}

// WithRerankerType sets the reranker type override.
func (o *SearchOptions) WithRerankerType(r string) *SearchOptions {
	o.RerankerType = &r
	return o
}

// WithMetadataFilter sets a MongoDB-style operator DSL filter on memory metadata.
// Supports $eq, $ne, $gt, $gte, $lt, $lte, $in, $nin, $and, $or, $not,
// and wildcard "*". Values must be string, int64, or float64.
// Note: $contains is not supported. A search that uses it is rejected with HTTP 422
// (code CONTAINS_NOT_SUPPORTED).
func (o *SearchOptions) WithMetadataFilter(m map[string]any) *SearchOptions {
	o.MetadataFilter = m
	return o
}
