package shortener

import "uuid"

type Link struct {
	uuid   uuid.UUID
	srcURL string
}

func NewLink(srcURL string) *Link {
	return &Link{
		uuid:   uuid.New(),
		srcURL: srcURL,
	}
}

func (l *Link) UUID() uuid.UUID {
	return l.uuid
}

func (l *Link) SrcURL() string {
	return l.srcURL
}
