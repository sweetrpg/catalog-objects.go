package models

// VersionState is the lifecycle state of a version record, shared across every versioned
// entity type (volume, publisher, studio, person, license, system).
type VersionState string

const (
	VersionStateSubmitted         VersionState = "submitted"
	VersionStateLive              VersionState = "live"
	VersionStateArchived          VersionState = "archived"
	VersionStateRejected          VersionState = "rejected"
	VersionStatePartiallyAccepted VersionState = "partially_accepted"
	VersionStateWithdrawn         VersionState = "withdrawn"
	// VersionStateReturned: a reviewer sent the submission back, or its submitter pulled it back,
	// for revision. It holds its slot, is not in the review queue, and cannot be accepted.
	VersionStateReturned VersionState = "returned"
)
