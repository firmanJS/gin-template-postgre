package model

import "time"

type Gallery struct {
	ID        string     `db:"id" json:"id"`
	Title     string     `db:"title" json:"title"`
	File      *string    `db:"file" json:"file,omitempty"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at" json:"deleted_at,omitempty"`
}
