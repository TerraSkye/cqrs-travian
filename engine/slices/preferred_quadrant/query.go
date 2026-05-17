package preffered_quadrant

import (
	"cqrs-travian/engine/support"
)

type Query struct {
	Username string
}

func (q Query) ID() []byte {
	return []byte(q.Username)
}

type ReadModel struct {
	Data support.Quadrant
}
