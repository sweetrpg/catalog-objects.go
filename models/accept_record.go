package models

import "time"

// Accept decisions a reviewer records for a linked entry when accepting a submission.
const (
	AcceptDecisionPublish      = "publish"
	AcceptDecisionLeaveOut     = "leave_out"
	AcceptDecisionRejectReturn = "reject_return"
	AcceptDecisionRejectRemove = "reject_remove"
)

// AcceptDecision is the reviewer's decision, and optional comment, for one unpublished entry
// (publisher, studio, person, or license) referenced by the submission being accepted.
type AcceptDecision struct {
	EntryType string `bson:"entry_type" json:"entry_type"`
	EntryID   string `bson:"entry_id" json:"entry_id"`
	Decision  string `bson:"decision" json:"decision"`
	Comment   string `bson:"comment,omitempty" json:"comment,omitempty"`
}

// AcceptRecord is stored on the submission being published. A Leave out doesn't change its
// entry, so the comment lives here rather than on the entry's own version.
type AcceptRecord struct {
	Decisions []AcceptDecision `bson:"decisions" json:"decisions"`
}

// Credit is one (person, role) pair on a volume, as held on a version before it is applied.
type Credit struct {
	PersonID string `bson:"person_id" json:"person_id"`
	Role     string `bson:"role" json:"role"`
}

// ReviewClaim is the exclusive hold a review takes on a submitted version. While it is set the
// version stays submitted but can't be retracted, pulled back, or reviewed by another request.
// Releasing or resuming a claim must present Token, so a stale holder can't undo a newer claim.
type ReviewClaim struct {
	By    string    `bson:"by" json:"by"`
	Token string    `bson:"token" json:"token"`
	At    time.Time `bson:"at" json:"at"`
}
