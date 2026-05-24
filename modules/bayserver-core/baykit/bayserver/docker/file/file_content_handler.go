package file

import (
	"bayserver-core/baykit/bayserver/agent"
	"bayserver-core/baykit/bayserver/agent/multiplexer"
	"bayserver-core/baykit/bayserver/bayserver"
	"bayserver-core/baykit/bayserver/common"
	exception2 "bayserver-core/baykit/bayserver/common/exception"
	"bayserver-core/baykit/bayserver/common/rudderstatestore"
	"bayserver-core/baykit/bayserver/docker"
	"bayserver-core/baykit/bayserver/rudder"
	impl2 "bayserver-core/baykit/bayserver/rudder/impl"
	"bayserver-core/baykit/bayserver/ship"
	"bayserver-core/baykit/bayserver/tour"
	"bayserver-core/baykit/bayserver/tour/impl"
	"bayserver-core/baykit/bayserver/util/baylog"
	"bayserver-core/baykit/bayserver/util/exception"
	"bayserver-core/baykit/bayserver/util/httpstatus"
	"bayserver-core/baykit/bayserver/util/mimes"
	"bayserver-core/baykit/bayserver/util/sysutil"
	"os"
	"strings"
)

type FileContentHandler struct {
	tour.ReqContentHandler
	tur         tour.Tour
	store       *FileStore
	path        string
	charset     string
	mimeType    string
	abortable   bool
	fileContent *FileContent
}

// NewFileContentHandler precomputes the mime type so cache hits do not have
// to repeat the lookup. store may be nil, in which case all requests go
// through the uncached disk path.
func NewFileContentHandler(tur tour.Tour, store *FileStore, path string, charset string) *FileContentHandler {
	h := &FileContentHandler{
		tur:       tur,
		store:     store,
		path:      path,
		charset:   charset,
		abortable: true,
	}

	pos := strings.LastIndex(path, ".")
	if pos >= 0 {
		ext := strings.ToLower(path[pos+1:])
		h.mimeType = mimes.Get(ext)
	}
	if h.mimeType == "" {
		h.mimeType = "application/octet-stream"
	}
	if strings.HasPrefix(h.mimeType, "text/") && charset != "" {
		h.mimeType += "; charset=" + charset
	}
	return h
}

/****************************************/
/* Implements ReqContentHandler         */
/****************************************/

func (h *FileContentHandler) OnReadReqContent(
	tour tour.Tour,
	buf []byte,
	start int,
	length int,
	lis tour.ContentConsumeListener) exception.IOException {

	baylog.Debug("%s onReadContent(Ignore) len=%d", tour, length)
	tour.Req().Consumed(tour.TourId(), length, lis)
	return nil
}

func (h *FileContentHandler) OnEndReqContent(tour tour.Tour) (exception.IOException, exception2.HttpException) {
	baylog.Debug("%s endContent", tour)
	hterr := h.reqStartTour()
	if hterr != nil {
		return nil, hterr
	}
	h.abortable = false
	return nil, nil
}

func (h *FileContentHandler) OnAbortReq(tour tour.Tour) bool {
	baylog.Debug("%s onAbort aborted=%s", tour, h.abortable)
	return h.abortable
}

/****************************************/
/* Custom functions                     */
/****************************************/

// reqStartTour decides between serving from the cache or going to disk based
// on the store status. Java uses a Pipe-backed WaitFileShip to dedupe
// concurrent loads of the same file; this Go port skips that machinery and
// has the concurrent loader race to populate the cache (the late writer is
// effectively wasted work, but correctness is preserved because each tour
// streams from its own file descriptor).
func (h *FileContentHandler) reqStartTour() exception2.HttpException {
	if sysutil.IsDirectory(h.path) {
		return exception2.NewHttpException(httpstatus.FORBIDDEN, h.path)
	} else if !sysutil.IsFile(h.path) {
		return exception2.NewHttpException(httpstatus.NOT_FOUND, h.path)
	}

	var fileSize int64
	if fi, err := os.Stat(h.path); err != nil {
		return exception2.NewHttpException(httpstatus.NOT_FOUND, h.path)
	} else {
		fileSize = fi.Size()
	}

	if h.store != nil {
		status, fc := h.store.Get(h.path, fileSize)
		baylog.Debug("%s file content status: %d", h.tur, status)
		switch status {
		case FILE_CONTENT_STATUS_COMPLETED:
			return h.sendFileFromCache(fc)

		case FILE_CONTENT_STATUS_STARTED:
			h.fileContent = fc
			return h.sendFileAsync(fileSize)

		case FILE_CONTENT_STATUS_READING, FILE_CONTENT_STATUS_EXCEEDED:
			// Either someone else is loading or the file is over budget.
			// In both cases fall back to an uncached disk read; the in-
			// flight loader (if any) is left alone and will populate the
			// cache for the next requester.
			return h.sendFileAsync(fileSize)

		default:
			return h.sendFileAsync(fileSize)
		}
	}

	return h.sendFileAsync(fileSize)
}

// sendFileFromCache writes the fully-loaded buffer straight to the tour's
// response without going through the multiplexer. This is the hot-path win
// of caching: no per-request open/read/close syscalls.
func (h *FileContentHandler) sendFileFromCache(fc *FileContent) exception2.HttpException {
	h.tur.Res().SetConsumeListener(tour.DevNullContentConsumeListener)
	h.tur.Res().Headers().SetContentType(h.mimeType)
	h.tur.Res().Headers().SetContentLength(len(fc.Content))

	ioerr := h.tur.Res().SendHeaders(impl.TOUR_ID_NOCHECK)
	if ioerr != nil {
		baylog.ErrorE(ioerr, "")
		return exception2.NewHttpException(httpstatus.INTERNAL_SERVER_ERROR, h.path)
	}

	if _, ioerr := h.tur.Res().SendResContent(impl.TOUR_ID_NOCHECK, fc.Content, 0, len(fc.Content)); ioerr != nil {
		baylog.ErrorE(ioerr, "")
		return exception2.NewHttpException(httpstatus.INTERNAL_SERVER_ERROR, h.path)
	}

	if ioerr := h.tur.Res().EndResContent(impl.TOUR_ID_NOCHECK); ioerr != nil {
		baylog.ErrorE(ioerr, "")
		return exception2.NewHttpException(httpstatus.INTERNAL_SERVER_ERROR, h.path)
	}
	return nil
}

func (h *FileContentHandler) sendFileAsync(fileSize int64) exception2.HttpException {
	var ioerr exception.IOException = nil
	var f *os.File = nil
	for { // try catch
		var err error
		f, err = os.Open(h.path)
		if err != nil {
			ioerr = exception.NewIOExceptionFromError(err)
			break
		}

		h.tur.Res().Headers().SetContentType(h.mimeType)
		h.tur.Res().Headers().SetContentLength(int(fileSize))
		ioerr = h.tur.Res().SendHeaders(impl.TOUR_ID_NOCHECK)
		if ioerr != nil {
			break
		}

		agt := agent.Get(h.tur.Ship().(ship.Ship).AgentId())
		var rd rudder.Rudder
		var mpx common.Multiplexer = nil

		mpxType := bayserver.Harbor().FileMultiplexer()
		switch mpxType {
		case docker.MULTI_PLEXER_TYPE_JOB:
			rd = impl2.NewFileRudder(f)
			mpx = agt.JobMultiplexer()

		default:
			bayserver.FatalError(exception.NewSink("Multiplexer type not supported: %s", docker.GetMultiplexerTypeName(mpxType)))
		}

		sip := NewSendFileShip()
		tp := multiplexer.NewPlainTransporter(mpx, sip, false, 8192, false)

		sip.Init(rd, tp, h.tur, int(fileSize), h.fileContent)
		sid := sip.ShipId()
		h.tur.Res().SetConsumeListener(func(len int, resume bool) {
			if resume {
				sip.ResumeRead(sid)
			}
		})

		st := rudderstatestore.Get(agt.AgentId()).Rent().(*common.RudderState)
		st.Init(rd, tp)
		agt.NetMultiplexer().AddRudderState(rd, st)
		agt.NetMultiplexer().ReqRead(rd)

		break
	}

	if ioerr != nil {
		// Pull the half-populated entry so a retry can attempt a fresh load.
		if h.fileContent != nil && h.store != nil {
			h.store.Drop(h.path)
		}
		baylog.ErrorE(ioerr, "")
		return exception2.NewHttpException(httpstatus.INTERNAL_SERVER_ERROR, h.path)
	}
	return nil
}
