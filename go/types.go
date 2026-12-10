package smritea

import (
	"net/http"

	"github.com/SmrutAI/smritea-sdk/go/internal/autogen"
)

// Memory is the canonical return type for a stored memory.
type Memory = autogen.MemoryResponse

// MemoryCreationResult is the response from Add(). Contains all memories
// created from the extracted facts (GetMemories()), plus extraction metadata:
// GetFactsExtracted(), GetSkippedCount(), GetUpdatedCount().
type MemoryCreationResult = autogen.CreateMemoryResponse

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

// MemoryScope groups actor and conversation context fields for memory operations.
// This is the public OSS-aligned name; wire values map to commondto.MemoryScope in API requests.
type MemoryScope struct {
	// ActorID is the identifier for the actor (user, agent, or system) associated
	// with this memory. Must be set together with ActorType; max 64 characters.
	ActorID *string
	// ActorType is the role of the actor. Accepted values: "user", "agent", "system".
	// Must be set together with ActorID.
	ActorType *string
	// ActorName is the human-readable display name of the actor. Optional; max 255 characters.
	ActorName *string
	// ConversationID scopes this memory to a specific conversation thread; max 64 characters.
	// Cannot be combined with ParticipantIDs: a search that sets both is rejected with HTTP 400.
	ConversationID *string
	// SourceType is the origin of the memory. Accepted values: "conversation", "document",
	// "api". Defaults to "api" when omitted.
	SourceType *string
	// ParticipantIDs searches across conversations where all listed actors participated
	// (AND semantics). The service expands this list into the matching conversation IDs
	// before querying. One ID selects every conversation that actor took part in. Each ID must
	// be 1–64 characters. Cannot be combined with ConversationID: a search that sets both is
	// rejected with HTTP 400. Only relevant for Search — ignored on Add.
	ParticipantIDs []string
}

// NewMemoryScope returns a new empty MemoryScope ready for fluent configuration.
func NewMemoryScope() *MemoryScope { return &MemoryScope{} }

// WithActorID sets ActorID.
func (s *MemoryScope) WithActorID(id string) *MemoryScope { s.ActorID = &id; return s }

// WithActorType sets ActorType.
func (s *MemoryScope) WithActorType(t string) *MemoryScope { s.ActorType = &t; return s }

// WithActorName sets ActorName.
func (s *MemoryScope) WithActorName(name string) *MemoryScope { s.ActorName = &name; return s }

// WithConversationID sets ConversationID.
func (s *MemoryScope) WithConversationID(id string) *MemoryScope { s.ConversationID = &id; return s }

// WithSourceType sets SourceType.
func (s *MemoryScope) WithSourceType(t string) *MemoryScope { s.SourceType = &t; return s }

// WithParticipantIDs sets ParticipantIDs to search across conversations where all listed
// actors participated. One ID selects every conversation that actor took part in. Cannot be
// combined with ConversationID.
func (s *MemoryScope) WithParticipantIDs(ids []string) *MemoryScope { s.ParticipantIDs = ids; return s }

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
//	opts := smritea.NewAddOptions().WithScope(smritea.NewMemoryScope().WithActorID("actor-42").WithActorType("user"))
//	mem, err := client.Add(ctx, "content", opts)
type AddOptions struct {
	Scope    *MemoryScope
	Metadata map[string]any
	// EventOccurredAt is when the content happened or was written. Instant form: RFC 3339, UTC,
	// suffix Z, whole seconds, for example 2026-05-20T18:05:00Z. Relative words in the content,
	// such as "yesterday", are resolved from it. When an extracted fact states no date of its own,
	// this time becomes the memory's ActiveFrom. nil: relative words resolve from the server's
	// current time and ActiveFrom stays empty for such a fact. A fraction of a second is
	// truncated. A UTC offset (+00:00 included) or any other form is rejected with
	// ErrCodeInvalidInstant.
	EventOccurredAt *string
	// RelativeStanding sets importance and temporal decay configuration for this memory.
	RelativeStanding *RelativeStanding
}

// NewAddOptions returns a new empty AddOptions ready for fluent configuration.
func NewAddOptions() *AddOptions { return &AddOptions{} }

// WithScope sets the actor and conversation context for this add operation.
func (o *AddOptions) WithScope(s *MemoryScope) *AddOptions { o.Scope = s; return o }

// WithMetadata sets Metadata.
func (o *AddOptions) WithMetadata(m map[string]any) *AddOptions { o.Metadata = m; return o }

// WithEventOccurredAt sets the temporal anchor for extraction.
func (o *AddOptions) WithEventOccurredAt(t string) *AddOptions { o.EventOccurredAt = &t; return o }

// WithRelativeStanding sets importance and decay configuration.
func (o *AddOptions) WithRelativeStanding(r *RelativeStanding) *AddOptions {
	o.RelativeStanding = r
	return o
}

// SearchOptions are the optional parameters for Client.Search.
//
// Use NewSearchOptions() with fluent With* methods for ergonomic construction:
//
//	opts := smritea.NewSearchOptions().WithScope(smritea.NewMemoryScope().WithActorID("actor-42")).WithLimit(10)
//	results, err := client.Search(ctx, "query", opts)
type SearchOptions struct {
	// SpeakerActorID identifies who is asking this search query. NEVER used for
	// filtering — it does not narrow or bias which memories are returned. The
	// backend resolves it to the speaker's entity and uses it for
	// speaker-context query augmentation and audit attribution. Independent of
	// Scope, which remains the only filtering mechanism. Nil = anonymous or
	// system-initiated search. Max 64 characters.
	SpeakerActorID *string
	Scope          *MemoryScope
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

// WithScope sets the actor and conversation context for this search operation.
func (o *SearchOptions) WithScope(s *MemoryScope) *SearchOptions { o.Scope = s; return o }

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
