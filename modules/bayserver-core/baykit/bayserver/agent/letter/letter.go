package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type LetterType int8

// Letter carries a reference to the rudder it concerns, the multiplexer
// that owns the rudder's state, and the state id observed at the time
// the letter was queued. The dispatcher refuses to deliver a letter if
// the current state id no longer matches: the state has been returned
// to the pool and rebound to a different rudder.
type Letter interface {
	GetRudder() rudder.Rudder
	GetMultiplexer() common.Multiplexer
	GetStateId() int
}

type LetterStruct struct {
	StateId     int
	Rudder      rudder.Rudder
	Multiplexer common.Multiplexer
}

func (l *LetterStruct) GetRudder() rudder.Rudder {
	return l.Rudder
}

func (l *LetterStruct) GetMultiplexer() common.Multiplexer {
	return l.Multiplexer
}

func (l *LetterStruct) GetStateId() int {
	return l.StateId
}
