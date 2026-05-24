package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type AcceptedLetter struct {
	LetterStruct
	ClientRudder rudder.Rudder
}

func NewAcceptedLetter(rd rudder.Rudder, mpx common.Multiplexer, clientRd rudder.Rudder) Letter {
	return &AcceptedLetter{
		LetterStruct: LetterStruct{
			Rudder:      rd,
			Multiplexer: mpx,
		},
		ClientRudder: clientRd,
	}
}
