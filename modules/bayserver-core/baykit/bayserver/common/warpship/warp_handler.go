package warpship

import (
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/tour"
	"bayserver-core/baykit/bayserver/util/exception"
)

type WarpHandler interface {

	NextWarpId() int
	NewWarpData(warpId int) *WarpData

	// Sends request headers to server
	SendReqHeaders(tur tour.Tour) exception.IOException

	// Sends request content to server
	SendReqContent(tur tour.Tour, bytes []byte, ofs int, length int, lis common.DataConsumeListener) exception.IOException

	// Send end of request to server
	SendEndReq(tur tour.Tour, keepAlive bool, lis common.DataConsumeListener) exception.IOException

	/**
	 * Verifies if protocol is allowed
	 */
	VerifyProtocol(protocol string) exception.IOException
}
