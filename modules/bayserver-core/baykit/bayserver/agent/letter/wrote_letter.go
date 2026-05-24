package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type WroteLetter struct {
	LetterStruct
	NBytes int
}

func NewWroteLetter(rd rudder.Rudder, mpx common.Multiplexer, n int) *WroteLetter {
	return &WroteLetter{
		LetterStruct: LetterStruct{
			Rudder:      rd,
			Multiplexer: mpx,
		},
		NBytes: n,
	}
}
