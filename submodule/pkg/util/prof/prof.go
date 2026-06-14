package prof

import (
	"runtime"
	"yverse-pkg/args"
	"yverse-pkg/zaplog"
)

func PrintInUseMemoryWithMB(from string) {
	if !args.Data.WithPprof() {
		return
	}
	mem := new(runtime.MemStats)
	runtime.ReadMemStats(mem)
	zaplog.Infof("from=%s.in use memory=%fMB\n", from, float64(mem.Alloc)/1024.0/1024.0)
}
