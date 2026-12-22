package vo

import (
	"time"

	modelcore "github.com/sweetrpg/model-core.go/vo"
)

// VolumeVersion value object.
// This value object is a serializable representation of the VolumeVersion model.
type VolumeVersionVO struct {
	ID             string   `json:"id" jsonapi:"primary,volume_version"`
	RecordID       string   `json:"recordId" jsonapi:"attr,record_id"`
	Version        int      `json:"version" jsonapi:"attr,version"`
	Title          string   `json:"title" jsonapi:"attr,title"`
	Description    string   `json:"description" jsonapi:"attr,description"`
	Notes          string   `json:"notes" jsonapi:"attr,notes"`
	Format         string   `json:"format" jsonapi:"attr,format"`
	CoverAssetId   string   `json:"coverAssetId" jsonapi:"attr,coverAssetId"`
	SampleAssetIds []string `json:"sampleAssetIds" jsonapi:"attr,sampleAssetIds"`
	// StagedCoverAssetId/StagedSampleAssetIds mirror VolumeVersion's staged fields - see that
	// model's doc comment.
	StagedCoverAssetId   *string  `json:"stagedCoverAssetId,omitempty" jsonapi:"attr,staged_cover_asset_id,omitempty"`
	StagedSampleAssetIds []string `json:"stagedSampleAssetIds,omitempty" jsonapi:"attr,staged_sample_asset_ids,omitempty"`
	// Staged file digests, see the model. They're for catalog-api's review check, so not serialized.
	StagedCoverDigest   *string  `json:"-" jsonapi:"-"`
	StagedSampleDigests []string `json:"-" jsonapi:"-"`
	// PendingCredits are the credits the version proposes. BaseCredits and the accept record are
	// for catalog-api's review and are not serialized.
	PendingCredits []CreditVO  `json:"pendingCredits,omitempty" jsonapi:"attr,pending_credits,omitempty"`
	Systems        []*SystemVO `json:"systems" jsonapi:"relation,system"`
	// SystemTitles: denormalized system display names keyed by system ID - see VolumeVO.
	SystemTitles map[string]string      `json:"systemTitles,omitempty" jsonapi:"attr,systemTitles,omitempty"`
	Publishers   []*PublisherVO         `json:"publishers" jsonapi:"relation,publisher"`
	Studios      []*StudioVO            `json:"studios" jsonapi:"relation,studio"`
	Licenses     []*LicenseVO           `json:"licenses" jsonapi:"relation,license"`
	Properties   []modelcore.PropertyVO `json:"properties" jsonapi:"attr,properties"`
	Tags         []modelcore.TagVO      `json:"tags" jsonapi:"attr,tags"`

	State       VersionState `json:"state" jsonapi:"attr,state"`
	BaseVersion *int         `json:"baseVersion,omitempty" jsonapi:"attr,base_version,omitempty"`
	SubmittedBy string       `json:"submittedBy" jsonapi:"attr,submitted_by"`
	// SubmittedByName: see VersionLifecycleVO.
	SubmittedByName  string     `json:"submittedByName,omitempty" jsonapi:"attr,submitted_by_name,omitempty"`
	SubmittedAt      time.Time  `json:"submittedAt" jsonapi:"attr,submitted_at"`
	ReviewedBy       *string    `json:"reviewedBy,omitempty" jsonapi:"attr,reviewed_by,omitempty"`
	ReviewedAt       *time.Time `json:"reviewedAt,omitempty" jsonapi:"attr,reviewed_at,omitempty"`
	ReviewNote       *string    `json:"reviewNote,omitempty" jsonapi:"attr,review_note,omitempty"`
	SubmissionID     string     `json:"submissionId,omitempty" jsonapi:"attr,submission_id,omitempty"`
	ResultingVersion *int       `json:"resultingVersion,omitempty" jsonapi:"attr,resulting_version,omitempty"`
}
