package vo

import "testing"

func ptr(s string) *string { return &s }

func TestRedactZeroesIdentityFields(t *testing.T) {
	deleted := ptr("u3")
	v := &VolumeVO{CreatedBy: "u1", UpdatedBy: "u2", DeletedBy: deleted, Title: "keep"}
	p := &PublisherVO{CreatedBy: "u1", UpdatedBy: "u2", DeletedBy: deleted}
	s := &StudioVO{CreatedBy: "u1", UpdatedBy: "u2", DeletedBy: deleted}
	pe := &PersonVO{CreatedBy: "u1", UpdatedBy: "u2", DeletedBy: deleted}
	l := &LicenseVO{CreatedBy: "u1", UpdatedBy: "u2", DeletedBy: deleted}
	sy := &SystemVO{CreatedBy: "u1", UpdatedBy: "u2", DeletedBy: deleted}
	r := &ReviewVO{CreatedBy: "u1", UpdatedBy: "u2", DeletedBy: deleted}
	c := &ContributionVO{
		CreatedBy: "u1", UpdatedBy: "u2", DeletedBy: deleted,
		Person: &PersonVO{CreatedBy: "u1"},
		Volume: &VolumeVO{CreatedBy: "u1"},
	}

	v.Redact()
	p.Redact()
	s.Redact()
	pe.Redact()
	l.Redact()
	sy.Redact()
	r.Redact()
	c.Redact()

	check := func(name, cb, ub string, db *string) {
		t.Helper()
		if cb != "" || ub != "" || db != nil {
			t.Errorf("%s not redacted: %q %q %v", name, cb, ub, db)
		}
	}
	check("volume", v.CreatedBy, v.UpdatedBy, v.DeletedBy)
	check("publisher", p.CreatedBy, p.UpdatedBy, p.DeletedBy)
	check("studio", s.CreatedBy, s.UpdatedBy, s.DeletedBy)
	check("person", pe.CreatedBy, pe.UpdatedBy, pe.DeletedBy)
	check("license", l.CreatedBy, l.UpdatedBy, l.DeletedBy)
	check("system", sy.CreatedBy, sy.UpdatedBy, sy.DeletedBy)
	check("review", r.CreatedBy, r.UpdatedBy, r.DeletedBy)
	check("contribution", c.CreatedBy, c.UpdatedBy, c.DeletedBy)
	if c.Person.CreatedBy != "" || c.Volume.CreatedBy != "" {
		t.Error("contribution relations not redacted")
	}
	if v.Title != "keep" {
		t.Error("Redact touched non-identity fields")
	}
}
