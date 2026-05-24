package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
)

type ReadLetter struct {
	LetterStruct
	NBytes  int
	Address string
}

func NewReadLetter(stateId int, rd rudder.Rudder, mpx common.Multiplexer, n int, adr string) *ReadLetter {
	return &ReadLetter{
		LetterStruct: LetterStruct{
			StateId:     stateId,
			Rudder:      rd,
			Multiplexer: mpx,
		},
		NBytes:  n,
		Address: adr,
	}
}
