package vo

// CreditVO is one (person, role) pair on a volume version.
type CreditVO struct {
	PersonID string `json:"personId" jsonapi:"attr,person_id"`
	Role     string `json:"role" jsonapi:"attr,role"`
}
