package zaplog

import (
	"fmt"
	"testing"

	"github.com/jekymicro/jekymicro/submodule/pkg/config"

	"go.uber.org/zap"
)

func getConfig() config.Log {
	confLog := new(config.Log)
	confLog.Level = "debug" // just show and write log level >= info
	confLog.FileName = "server"
	confLog.FilePath = "../log/"
	confLog.MaxSize = 100
	confLog.MaxBackups = 30
	confLog.MaxAge = 30
	confLog.Compress = true
	confLog.ShowConsole = true
	return *confLog
}

// go test -v -run=TestSetLog
func TestSetLog(t *testing.T) {
	InitLogger(getConfig())
	Debugf("这是日志测试 类型:%s 是否打印:%v", "debug", true)

	var m = make(map[string]string)
	m["a"] = "aa"

	// pkg function
	Info("test sugar info", 123, "abc", m)
	Infof("test sugar infof %d, %v", 111, m)
	Infow("test sugar infow", zap.String("key1", "value1"), zap.Any("key2", m))

	fmt.Println("")

	// sugar
	sugarLogger.Info("test looger info", 111, m)
	sugarLogger.Infof("test sugar infof %d,%+v", 111, m)
	sugarLogger.Infow("this is a sugar msg", zap.Any("fields1", "value1"), zap.Int64("fields2", 222))

	fmt.Println("")

	// logger
	logger.Info("test looger info", zap.String("fields1", "value1"))

	// sugar with tags
	ss := sugarLogger.With("ss", "always with fields ss")
	ss.Infof("test with suger %d, %+v", 111, m)

	fmt.Println("")

	// logger with tags
	ll := logger.With(zap.String("xx", "always with xx, this will insert into first place"))
	ll.Info("this is info msg", zap.Any("fields1", []interface{}{"111", 2222, "ccc"}), zap.String("fields2", "are you ok?"), zap.Int64("fields3", 1024))
	ll.Warn("this is warning msg", zap.Any("fields1", "222"))
	ll.Error("this is error msg", zap.Any("fields1", "333"))
	//Info("这是日志测试", zap.Int("数字", 1), zap.String("字符串", "test"), zap.Any("任意类型", m))
}
