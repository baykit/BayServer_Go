package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type WroteLetter struct {
	LetterStruct
	NBytes int
}

func NewWroteLetter(stateId int, rd rudder.Rudder, mpx common.Multiplexer, n int) *WroteLetter {
	return &WroteLetter{
		LetterStruct: LetterStruct{
			StateId:     stateId,
			Rudder:      rd,
			Multiplexer: mpx,
		},
		NBytes: n,
	}
}
