package vo

// Redact zeroes the created_by, updated_by and deleted_by identity fields so a
// response for a caller who may not see them carries no user IDs. Timestamps stay.
// Call it on a copy, not on a value held in a cache.

// Redact clears the identity fields on the volume.
func (v *VolumeVO) Redact() { v.CreatedBy, v.UpdatedBy, v.DeletedBy = "", "", nil }

// Redact clears the identity fields on the publisher.
func (v *PublisherVO) Redact() { v.CreatedBy, v.UpdatedBy, v.DeletedBy = "", "", nil }

// Redact clears the identity fields on the studio.
func (v *StudioVO) Redact() { v.CreatedBy, v.UpdatedBy, v.DeletedBy = "", "", nil }

// Redact clears the identity fields on the person.
func (v *PersonVO) Redact() { v.CreatedBy, v.UpdatedBy, v.DeletedBy = "", "", nil }

// Redact clears the identity fields on the license.
func (v *LicenseVO) Redact() { v.CreatedBy, v.UpdatedBy, v.DeletedBy = "", "", nil }

// Redact clears the identity fields on the system.
func (v *SystemVO) Redact() { v.CreatedBy, v.UpdatedBy, v.DeletedBy = "", "", nil }

// Redact clears the identity fields on the review and its volume relation.
func (v *ReviewVO) Redact() {
	v.CreatedBy, v.UpdatedBy, v.DeletedBy = "", "", nil
	if v.Volume != nil {
		v.Volume.Redact()
	}
}

// Redact clears the identity fields on the contribution and its person and volume relations.
func (v *ContributionVO) Redact() {
	v.CreatedBy, v.UpdatedBy, v.DeletedBy = "", "", nil
	if v.Person != nil {
		v.Person.Redact()
	}
	if v.Volume != nil {
		v.Volume.Redact()
	}
}
