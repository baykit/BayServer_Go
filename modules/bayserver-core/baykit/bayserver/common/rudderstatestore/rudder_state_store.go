package rudderstatestore

import (
	"bayserver-core/baykit/bayserver/agent"
	"bayserver-core/baykit/bayserver/common"
	"bayserver-core/baykit/bayserver/common/objectstore"
	"bayserver-core/baykit/bayserver/util"
	"bayserver-core/baykit/bayserver/util/baylog"
	"bayserver-core/baykit/bayserver/util/strutil"
)

// stores[agent_id - 1] => RudderStateStore
var stores = []*RudderStateStore{}

type RudderStateStore struct {
	objectstore.ObjectStore
}

type RudderStateStore_LifeCycleListener struct {
	common.LifecycleListener
}

func (l *RudderStateStore_LifeCycleListener) Add(agentId int) {
	for len(stores) < agentId {
		stores = append(stores, nil)
	}
	stores[agentId-1] = NewRudderStateStore()
}

func (l *RudderStateStore_LifeCycleListener) Remove(agentId int) {
	stores[agentId-1] = nil
}

func NewRudderStateStore() *RudderStateStore {
	return &RudderStateStore{
		ObjectStore: *objectstore.NewObjectStore(func() util.Reusable { return &common.RudderState{} }),
	}
}

func (s *RudderStateStore) PrintUsage(indent int) {
	baylog.Info("%sRudderStateStore Usage:", strutil.Indent(indent))
	s.ObjectStore.PrintUsage(indent + 1)
}

func Init() {
	agent.AddLifeCycleListener(&RudderStateStore_LifeCycleListener{})
}

func Get(agentId int) *RudderStateStore {
	return stores[agentId-1]
}
