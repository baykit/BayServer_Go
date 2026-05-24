package letter

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/rudder"
	"bayserver-core/baykit/bayserver/util/exception"
)

type ErrorLetter struct {
	LetterStruct
	Err exception.Exception
}

func NewErrorLetter(rd rudder.Rudder, mpx common.Multiplexer, err exception.Exception) *ErrorLetter {
	return &ErrorLetter{
		LetterStruct: LetterStruct{
			Rudder:      rd,
			Multiplexer: mpx,
		},
		Err: err,
	}
}
