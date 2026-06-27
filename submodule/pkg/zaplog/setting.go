package zaplog

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/jekymicro/jekymicro/submodule/pkg/args"
	"github.com/jekymicro/jekymicro/submodule/pkg/config"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var sugarLogger *zap.SugaredLogger
var logger *zap.Logger

func InitLogger(confLog config.Log) {
	log.Println("level:", confLog.Level)
	logger = NewLogger(confLog)
	sugarLogger = logger.Sugar()
}

func NewLogger(confLog config.Log) *zap.Logger {
	writer := getWriter(confLog)

	var syncer zapcore.WriteSyncer
	if confLog.ShowConsole { //判断是否要打印到控制台
		syncer = zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(writer))
	} else {
		syncer = zapcore.AddSync(writer)
	}

	// 自定义时间输出格式
	customTimeEncoder := func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString("[" + t.Format("2006-01-02 15:04:05.000") + "]")
	}
	// 自定义日志级别显示
	customLevelEncoder := func(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString("[" + level.CapitalString() + "]")
	}

	// 自定义文件：行号输出项
	customCallerEncoder := func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString("[" + caller.TrimmedPath() + "]")
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:          "time",
		LevelKey:         "level",
		NameKey:          "logger",
		CallerKey:        "line",
		MessageKey:       "msg",
		StacktraceKey:    "stacktrace",
		LineEnding:       zapcore.DefaultLineEnding,
		EncodeLevel:      customLevelEncoder, // 小写编码器
		EncodeTime:       customTimeEncoder,
		EncodeDuration:   zapcore.SecondsDurationEncoder, //
		EncodeCaller:     customCallerEncoder,            // 全路径编码器
		EncodeName:       zapcore.FullNameEncoder,
		ConsoleSeparator: " | ",
	}

	var encoder = zapcore.NewConsoleEncoder(encoderConfig)
	var level = getLevel(confLog.Level)

	core := zapcore.NewCore(
		encoder,
		syncer,
		level,
	)
	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	if confLog.LogName != "" {
		logger = logger.Named(confLog.LogName)
	}
	return logger
}

func Logger() *zap.Logger {
	return logger
}

func getWriter(confLog config.Log) io.Writer {
	binPath := getCurrentAbPathByWorkDir()
	fileAbPath := filepath.Join(binPath, "/", confLog.FilePath)

	//work folder is absolute path
	//need to find out std log folder
	logFolder := filepath.Base(args.Data.GetWorkFolder())
	linkName := filepath.Join(binPath, "/", confLog.FilePath, "/", logFolder+".log") // soft link path which points to nas
	hook, err := rotatelogs.New(
		filepath.Join(fileAbPath, "/", logFolder+".%Y%m%d.log"), // binPath/configLog.FilePath/running_folder_name.[Ymd].log
		rotatelogs.WithLinkName(linkName),
		rotatelogs.WithMaxAge(time.Hour*24*time.Duration(confLog.MaxAge)),
		rotatelogs.WithRotationTime(time.Hour*24),
	)
	if err != nil {
		panic(err)
	}

	// logSymlink := filepath.Join(binPath, "../", workFolder, "/", "zaplog.log") // binPath/../workFolder/zaplog.log # soft link path that used to read
	// if _, err := os.Stat(logSymlink); os.IsNotExist(err) {
	// 	err := os.Symlink(linkName, logSymlink)
	// 	if err != nil {
	// 		log.Printf("create show log soft link failed, err=%s", err)
	// 	}
	// }
	return hook
}

func getLevel(l string) zapcore.Level {
	var level zapcore.Level
	switch l {
	case "debug":
		level = zap.DebugLevel
	case "info":
		level = zap.InfoLevel
	case "warn":
		level = zap.WarnLevel
	case "error":
		level = zap.ErrorLevel
	default:
		level = zap.InfoLevel
	}
	return level
}

func getCurrentAbPathByExecutable() string {
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	res, _ := filepath.EvalSymlinks(filepath.Dir(exePath))
	return res
}

func getCurrentAbPathByWorkDir() string {
	workDir, _ := os.Getwd()
	return workDir
}
