package zaplog

// log like fmt.Sprintf / log.Printf, format message in line
func Debugf(template string, args ...interface{}) {
	sugarLogger.Debugf(template, args...)
}

func Infof(template string, args ...interface{}) {
	sugarLogger.Infof(template, args...)
}

func Warnf(template string, args ...interface{}) {
	sugarLogger.Warnf(template, args...)
}

func Errorf(template string, args ...interface{}) {
	sugarLogger.Errorf(template, args...)
}

func Panicf(template string, args ...interface{}) {
	sugarLogger.Panicf(template, args...)
}

func Fatalf(template string, args ...interface{}) {
	sugarLogger.Fatalf(template, args...)
}

// message with keys and values
func Debugw(template string, keysAndValues ...interface{}) {
	sugarLogger.Debugw(template, keysAndValues...)
}

func Infow(template string, keysAndValues ...interface{}) {
	sugarLogger.Infow(template, keysAndValues...)
}

func Warnw(template string, keysAndValues ...interface{}) {
	sugarLogger.Warnw(template, keysAndValues...)
}

func Errorw(template string, keysAndValues ...interface{}) {
	sugarLogger.Errorw(template, keysAndValues...)
}

func Panicw(template string, keysAndValues ...interface{}) {
	sugarLogger.Panicw(template, keysAndValues...)
}

func Fatalw(template string, keysAndValues ...interface{}) {
	sugarLogger.Fatalw(template, keysAndValues...)
}

// sugar log like fmt.Sprint / log.Println
func Debug(args ...interface{}) {
	sugarLogger.Debug(args)
}

func Info(args ...interface{}) {
	sugarLogger.Info(args)
}

func Warn(args ...interface{}) {
	sugarLogger.Warn(args)
}

func Error(args ...interface{}) {
	sugarLogger.Error(args)
}

func Panic(args ...interface{}) {
	sugarLogger.Panic(args)
}

func Fatal(args ...interface{}) {
	sugarLogger.Fatal(args)
}
