package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type ConnectedLetter struct {
	LetterStruct
}

func NewConnectedLetter(rd rudder.Rudder, mpx common.Multiplexer) *ConnectedLetter {
	return &ConnectedLetter{
		LetterStruct: LetterStruct{
			Rudder:      rd,
			Multiplexer: mpx,
		},
	}
}
