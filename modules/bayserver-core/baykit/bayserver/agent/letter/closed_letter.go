package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type ClosedLetter struct {
	LetterStruct
}

func NewClosedLetter(rd rudder.Rudder, mpx common.Multiplexer) *ClosedLetter {
	return &ClosedLetter{
		LetterStruct: LetterStruct{
			Rudder:      rd,
			Multiplexer: mpx,
		},
	}
}
