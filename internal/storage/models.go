package storage

import "time"

type Source struct {
	ID         int
	SourceID   string
	Username   string
	UserChatID int64
	CreatedAt  time.Time
}

type DetectedToken struct {
	ID         int
	Token      string
	Blockchain string
	SourceID   string
	CreatedAt  time.Time
	MessageTS  int64
}
