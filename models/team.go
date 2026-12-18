package models

import (
	"time"
)

// Team statuses: one active roster per (user, version), unlimited enshrined
// memorials.
const (
	TeamActive    = "active"
	TeamEnshrined = "enshrined"
)

// Team is a 6-Pokemon roster for one game version.
type Team struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Version     string     `json:"version"`
	Status      string     `json:"status"`
	EnshrinedAt *time.Time `json:"enshrined_at"`
	Title       *string    `json:"title"`
	Notes       *string    `json:"notes"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User    *User         `json:"user,omitzero" model:"belongs_to"`
	Pokemon []TeamPokemon `json:"pokemon,omitzero" model:"has_many"`
}

// TeamPokemon is one member of a team, stored by name; details come from
// PokeAPI at read time.
type TeamPokemon struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
}

func (Team) TableName() string {
	return "teams"
}

func (TeamPokemon) TableName() string {
	return "team_pokemon"
}
