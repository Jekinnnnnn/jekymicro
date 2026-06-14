package db

// QueryHandler processes a database query and returns the response.
type QueryHandler func([]byte) ([]byte, error)

// QueryRouter routes block and async queries to registered handlers.
// Implementations are provided by the DB service; the framework stores
// the router so that the gRPC handler registered via WithHandler can
// delegate to it.
type QueryRouter interface {
	Register(queryType uint32, handler QueryHandler)
	BlockQuery(queryType uint32, args []byte) ([]byte, error)
	AsyncQuery(queryType uint32, args []byte) error
}
