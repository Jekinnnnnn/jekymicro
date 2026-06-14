package data

import (
	"fmt"
	"log"
	"sync"

	"github.com/panjf2000/ants/v2"
)

// IData defines the interface for hot-reloadable static data handlers.
type IData interface {
	Validate([]byte) ([]byte, error)
	GetValidByteData() []byte
	Apply([]byte) error
	Rollback()
}

var (
	mgr *DataManager
)

// DataManager manages hot-reloadable data with dependency ordering.
type DataManager struct {
	data         map[string]IData
	beforeInit   map[string][]string
	dependencies map[string][]string
	fileInDegree map[string]int

	pool *ants.Pool
}

func init() {
	mgr = &DataManager{
		data:         make(map[string]IData),
		beforeInit:   make(map[string][]string),
		dependencies: make(map[string][]string),
		fileInDegree: make(map[string]int),
	}
	pool, err := ants.NewPool(2000, ants.WithNonblocking(false))
	if err != nil {
		log.Fatal(err)
	}
	mgr.pool = pool
}

// GetDataManager returns the global DataManager instance.
func GetDataManager() *DataManager {
	return mgr
}

// Add registers a data handler for a file with optional init dependencies.
func (mgr *DataManager) Add(file string, data IData, initDepends ...string) {
	mgr.data[file] = data
	mgr.beforeInit[file] = initDepends

	for _, callFile := range initDepends {
		if _, exists := mgr.dependencies[callFile]; !exists {
			mgr.dependencies[callFile] = make([]string, 0)
		}
		mgr.dependencies[callFile] = append(mgr.dependencies[callFile], file)
		mgr.fileInDegree[file]++
	}
}

// Get retrieves a data handler by key.
func (mgr *DataManager) Get(key string) (IData, bool) {
	data, isExists := mgr.data[key]
	return data, isExists
}

// GetDependency returns files that depend on the given file.
func (mgr *DataManager) GetDependency(file string) ([]string, bool) {
	dependencies, ok := mgr.dependencies[file]
	return dependencies, ok
}

// GetAllDataFileName returns all registered file names.
func (mgr *DataManager) GetAllDataFileName() []string {
	files := make([]string, 0, len(mgr.data))
	for file := range mgr.data {
		files = append(files, file)
	}
	return files
}

// GetFileInDegree returns the dependency in-degree for a file.
func (mgr *DataManager) GetFileInDegree(file string) int {
	return mgr.fileInDegree[file]
}

// GetAllDataHanlder returns all registered data handlers.
func (mgr *DataManager) GetAllDataHanlder() map[string]IData {
	return mgr.data
}

// BatchApplyData applies raw data to all registered handlers in parallel.
func (mgr *DataManager) BatchApplyData(rawDataTable map[string][]byte) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(rawDataTable))
	var errors []error

	for dataName, rawData := range rawDataTable {
		applyFile := dataName
		dataHandler, ok := mgr.Get(applyFile)
		if !ok {
			errors = append(errors, fmt.Errorf("data:%s not find", applyFile))
			continue
		}
		applyData := rawData
		wg.Add(1)
		applyFunc := func() {
			defer wg.Done()
			if err := dataHandler.Apply(applyData); err != nil {
				errChan <- err
			}
		}
		if err := mgr.pool.Submit(applyFunc); err != nil {
			errors = append(errors, err)
			wg.Done()
		}
	}
	wg.Wait()
	close(errChan)

	for err := range errChan {
		if err != nil {
			errors = append(errors, err)
		}
	}
	if len(errors) > 0 {
		return fmt.Errorf("encountered %d errors during data apply: %v", len(errors), errors)
	}
	return nil
}

// Release cleans up the DataManager resources.
func (mgr *DataManager) Release() {
	if mgr.pool != nil {
		mgr.pool.Release()
	}
}
