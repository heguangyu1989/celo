package gitlab

import "time"

type Author struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	State     string `json:"state"`
	AvatarURL string `json:"avatar_url"`
	WebURL    string `json:"web_url"`
}

type Position struct {
	BaseSHA      string `json:"base_sha"`
	StartSHA     string `json:"start_sha"`
	HeadSHA      string `json:"head_sha"`
	OldPath      string `json:"old_path"`
	NewPath      string `json:"new_path"`
	PositionType string `json:"position_type"`
	OldLine      *int   `json:"old_line"`
	NewLine      *int   `json:"new_line"`
}

type Note struct {
	ID         int        `json:"id"`
	Type       string     `json:"type"`
	Body       string     `json:"body"`
	Author     Author     `json:"author"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	System     bool       `json:"system"`
	NoteableID int        `json:"noteable_id"`
	ProjectID  int        `json:"project_id"`
	Resolvable bool       `json:"resolvable"`
	Resolved   bool       `json:"resolved"`
	Position   *Position  `json:"position"`
}

type Discussion struct {
	ID            string `json:"id"`
	IndividualNote bool  `json:"individual_note"`
	Notes         []Note `json:"notes"`
}

func (d Discussion) FirstNote() *Note {
	if len(d.Notes) == 0 {
		return nil
	}
	return &d.Notes[0]
}

func (d Discussion) IsResolved() bool {
	n := d.FirstNote()
	if n == nil {
		return false
	}
	return n.Resolved
}

func (d Discussion) IsResolvable() bool {
	n := d.FirstNote()
	if n == nil {
		return false
	}
	return n.Resolvable
}

func (d Discussion) AuthorUsername() string {
	n := d.FirstNote()
	if n == nil {
		return ""
	}
	return n.Author.Username
}
