package config

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
	"go.uber.org/zap"
)

// LocalDataLoader watches a local directory via fsnotify and loads data files.
type LocalDataLoader struct {
	dir      string
	watcher  *fsnotify.Watcher
	listener DataChangeListener
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewLocalDataLoader creates a loader for the given directory.
func NewLocalDataLoader(dir string) *LocalDataLoader {
	return &LocalDataLoader{
		dir:    dir,
		stopCh: make(chan struct{}),
	}
}

// Init starts watching the directory.
func (l *LocalDataLoader) Init(listener DataChangeListener) {
	l.listener = listener
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		zap.L().Fatal("fsnotify watcher init failed", zap.Error(err))
	}
	l.watcher = watcher
	if err := l.watcher.Add(l.dir); err != nil {
		zap.L().Fatal("fsnotify add watch failed", zap.Error(err))
	}
	l.wg.Add(1)
	go l.loop()
}

// Close stops the watcher.
func (l *LocalDataLoader) Close() {
	close(l.stopCh)
	if l.watcher != nil {
		l.watcher.Close()
	}
	l.wg.Wait()
}

// BatchGetData reads multiple files from the watched directory.
func (l *LocalDataLoader) BatchGetData(files []string) map[string][]byte {
	result := make(map[string][]byte, len(files))
	for _, f := range files {
		data, err := l.RefreshData(f)
		if err != nil {
			zap.L().Error("batch get data failed", zap.String("file", f), zap.Error(err))
			continue
		}
		result[f] = data
	}
	return result
}

// RefreshData reads a single file from the watched directory.
func (l *LocalDataLoader) RefreshData(file string) ([]byte, error) {
	path := filepath.Join(l.dir, file)
	return os.ReadFile(path)
}

func (l *LocalDataLoader) loop() {
	defer l.wg.Done()
	const createOrWriteMask = fsnotify.Create | fsnotify.Write
	for {
		select {
		case event, ok := <-l.watcher.Events:
			if !ok {
				return
			}
			if event.Op&createOrWriteMask != 0 {
				name := filepath.Base(event.Name)
				data, err := l.RefreshData(name)
				if err != nil {
					zap.L().Error("refresh data failed", zap.String("file", name), zap.Error(err))
					continue
				}
				if l.listener != nil {
					l.listener.OnDataChange(map[string][]byte{name: data})
				}
			}
		case err, ok := <-l.watcher.Errors:
			if !ok {
				return
			}
			zap.L().Error("fsnotify error", zap.Error(err))
		case <-l.stopCh:
			return
		}
	}
}
