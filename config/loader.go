package config

// DataChangeListener receives notifications when static data changes.
type DataChangeListener interface {
	OnDataChange(configs map[string][]byte)
}

// DataLoader loads and watches static data sources.
// The framework initializes the loader during BeforeStart and closes
// it during BeforeStop when provided via WithDataLoader.
type DataLoader interface {
	Init(listener DataChangeListener)
	Close()
	BatchGetData(files []string) map[string][]byte
	RefreshData(file string) ([]byte, error)
}
