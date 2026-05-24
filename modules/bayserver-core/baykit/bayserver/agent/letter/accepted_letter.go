package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type AcceptedLetter struct {
	LetterStruct
	ClientRudder rudder.Rudder
}

func NewAcceptedLetter(stateId int, rd rudder.Rudder, mpx common.Multiplexer, clientRd rudder.Rudder) Letter {
	return &AcceptedLetter{
		LetterStruct: LetterStruct{
			StateId:     stateId,
			Rudder:      rd,
			Multiplexer: mpx,
		},
		ClientRudder: clientRd,
	}
}
