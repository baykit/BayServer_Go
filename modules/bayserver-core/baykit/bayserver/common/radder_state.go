package common

import (
	"bayserver-core/baykit/bayserver/rudder"
	"bayserver-core/baykit/bayserver/util"
	"sync"
	"time"
)

// STATE_ID_NOCHECK is the placeholder id used by letters / callers that
// want to opt out of the stale-state guard.
const STATE_ID_NOCHECK = -1

// idCounter assigns a unique id to every RudderState the moment Init runs.
// The id lets the letter dispatcher detect that the state behind a given
// rudder has been recycled by the pool since the letter was queued.
var idCounter = util.NewCounter()

type RudderState struct {
	// Id changes every time the state is initialised, so it doubles as a
	// generation counter for pooled RudderState instances.
	Id          int
	Rudder      rudder.Rudder
	Transporter Transporter
	Multiplexer Multiplexer

	LastAccessTime int64
	Connecting     bool
	Closing        bool
	ReadBuf        []byte
	ReadPos        int
	WriteQueue     []*WriteUnit
	QueueLock      sync.Mutex
	ReadLock       sync.Mutex
	WriteLock      sync.Mutex
	CloseLock      sync.Mutex
	Reading        bool
	Writing        bool
	BytesRead      int
	BytesWrote     int
	Closed         bool
	Finale         bool
}

// NewRudderState is a convenience constructor that allocates a fresh
// RudderState and calls Init. Callers that pool instances should obtain
// an empty RudderState from rudderstatestore and call Init directly.
func NewRudderState(rd rudder.Rudder, tp Transporter) *RudderState {
	st := &RudderState{}
	st.Init(rd, tp)
	return st
}

// Init initialises the RudderState fields for the given rudder/transporter.
// The read buffer is reused when its existing capacity is large enough.
func (st *RudderState) Init(rd rudder.Rudder, tp Transporter) {
	if rd == nil {
		panic("nil rudder")
	}
	st.Id = idCounter.Next()
	st.Rudder = rd
	st.Transporter = tp

	bufsize := 8192
	if tp != nil {
		bufsize = tp.GetReadBufferSize()
	}
	if cap(st.ReadBuf) < bufsize {
		st.ReadBuf = make([]byte, bufsize)
	} else {
		st.ReadBuf = st.ReadBuf[:bufsize]
	}
	if st.WriteQueue == nil {
		st.WriteQueue = make([]*WriteUnit, 0)
	}
}

////////////////////////////////////////////
// Implements util.Reusable
////////////////////////////////////////////

// Reset returns the RudderState to a clean state suitable for reuse via
// the pool. The ReadBuf and WriteQueue backing arrays are retained so a
// subsequent Init can reuse them.
func (st *RudderState) Reset() {
	st.Id = STATE_ID_NOCHECK
	st.Rudder = nil
	st.Transporter = nil
	st.Multiplexer = nil
	st.LastAccessTime = 0
	st.Connecting = false
	st.Closing = false
	st.ReadPos = 0
	st.WriteQueue = st.WriteQueue[:0]
	st.Reading = false
	st.Writing = false
	st.BytesRead = 0
	st.BytesWrote = 0
	st.Closed = false
	st.Finale = false
}

func (st *RudderState) String() string {
	return "RudderState"
}

func (st *RudderState) Access() {
	st.LastAccessTime = time.Now().Unix()
}

func (st *RudderState) End() {
	st.Finale = true
}
