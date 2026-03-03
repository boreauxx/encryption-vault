package database

import (
	"encoding/json"
	"fmt"
	"time"
)

type Secret struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	Secrets   []byte    `db:"secrets"`
	Notes     string    `db:"notes"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (s *Secret) GetSecrets() []string {
	var out []string
	_ = json.Unmarshal(s.Secrets, &out)
	return out
}

func (s *Secret) String() string {
	return fmt.Sprintf(
		"\n"+
			"ID: %d\n"+
			"Name: %q\n"+
			"Secrets: %v\n"+
			"Notes: %q\n"+
			"Created at: %s\n"+
			"Updated at: %s",
		s.ID,
		s.Name,
		s.GetSecrets(),
		s.Notes,
		s.CreatedAt.Format(time.DateTime),
		s.UpdatedAt.Format(time.DateTime),
	)
}
