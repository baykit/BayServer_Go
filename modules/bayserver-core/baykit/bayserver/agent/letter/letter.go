package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type LetterType int8

// Letter carries a reference to the rudder it concerns plus the multiplexer
// that owns the rudder's state. The dispatcher looks up the live RudderState
// at delivery time via the multiplexer, so a letter never holds a stale
// pointer to a recycled RudderState.
type Letter interface {
	GetRudder() rudder.Rudder
	GetMultiplexer() common.Multiplexer
}

type LetterStruct struct {
	Rudder      rudder.Rudder
	Multiplexer common.Multiplexer
}

func (l *LetterStruct) GetRudder() rudder.Rudder {
	return l.Rudder
}

func (l *LetterStruct) GetMultiplexer() common.Multiplexer {
	return l.Multiplexer
}
