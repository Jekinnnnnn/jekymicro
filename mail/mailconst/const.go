package mailconst

// ServiceName is the default service name for the mail DB service.
const ServiceName = "mail"

// Query types for the mail DB service.
const (
	QueryTypeFetch       uint32 = 1
	QueryTypeFetchUnread uint32 = 2
	QueryTypeInsert      uint32 = 3
	QueryTypeBatchInsert uint32 = 4
	QueryTypeDelete      uint32 = 5
	QueryTypeBatchDelete uint32 = 6
	QueryTypeMarkRead    uint32 = 7
	QueryTypeClaimReward uint32 = 8
)

// Client message IDs for mail-related packets.
const (
	MsgIDMailUnreadList uint32 = 5001
	MsgIDMailNotify     uint32 = 5002
	MsgIDMailMarkRead   uint32 = 5003
)

// Cache sizing defaults.
const (
	CacheMailUserCount = 1000
	CacheMailNum       = 30
)

// Mail field defaults.
const (
	NilMailCreateTime = int64(0)
)
