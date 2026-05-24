package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type ConnectedLetter struct {
	LetterStruct
}

func NewConnectedLetter(stateId int, rd rudder.Rudder, mpx common.Multiplexer) *ConnectedLetter {
	return &ConnectedLetter{
		LetterStruct: LetterStruct{
			StateId:     stateId,
			Rudder:      rd,
			Multiplexer: mpx,
		},
	}
}
