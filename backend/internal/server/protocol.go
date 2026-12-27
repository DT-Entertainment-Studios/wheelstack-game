package server

import "wheelstack/internal/game"

// POST /api/{local,create,join,invite,cancel,accept,decline,start,leave,mode}.
type Action struct {
	Code, Mode, User, Invite string
}

type Command struct {
	Kind, Round, Request string
	Player, Column       int
}

type Failure struct{ Error string }

type Invitation struct{ ID, Code, From, To string }

// Presence contains only the caller's invitations and reservation, never game data.
type Presence struct {
	User, Code  string
	Free        []string
	Inbox, Sent []Invitation
}

type Snapshot struct {
	Code, Mode string
	Players    [2]string
	Connected  [2]bool
	Me         int
	Closed     bool
	Game       *game.Round
}
