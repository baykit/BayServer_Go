package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type ClosedLetter struct {
	LetterStruct
}

func NewClosedLetter(stateId int, rd rudder.Rudder, mpx common.Multiplexer) *ClosedLetter {
	return &ClosedLetter{
		LetterStruct: LetterStruct{
			StateId:     stateId,
			Rudder:      rd,
			Multiplexer: mpx,
		},
	}
}
