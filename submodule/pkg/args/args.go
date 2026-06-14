package args

import (
	"flag"
)

// global args in cmd
type data struct {
	env        string
	withPprof  string
	name       string
	config     string
	workFolder string
	verse      string
	vid        string
	group      string
	cfgDataId  string
}

var Data data

func Init() {
	flag.StringVar(&Data.env, "env", "dev", "应用环境，默认是dev环境")
	flag.StringVar(&Data.withPprof, "withPprof", "false", "是否开启pprof")
	flag.StringVar(&Data.name, "name", "", "服务名")
	flag.StringVar(&Data.config, "config", "", "配置文件路径")
	flag.StringVar(&Data.workFolder, "folder", "", "服务进程文件输出目录")
	flag.StringVar(&Data.verse, "verse", "", "verse服务指定宇宙")
	flag.StringVar(&Data.vid, "vid", "", "verse服务指定宇宙进程uuid")
	flag.StringVar(&Data.group, "group", "data_config", "服务指定读取配置nacos-group版本")
	flag.StringVar(&Data.cfgDataId, "cfgDataId", "", "服务指定预设配置版本映射dataid")
	flag.StringVar(&Data.withPprof, "scaleOut", "false", "是否需要水平扩容")
	flag.Parse()
	if Data.workFolder == "" {
		panic("global args init fail,miss folder args")
	}
}

func (d *data) GetEnv() string {
	return d.env
}

func (d *data) WithPprof() bool {
	pflag := false
	switch d.withPprof {
	case "true", "1":
		pflag = true
	}
	return pflag
}

func (d *data) IsOnlineEnv() bool {
	return d.env == "prod" || d.IsPreEnv()
}

func (d *data) IsProdEnv() bool {
	return d.env == "prod"
}

func (d *data) IsPreEnv() bool {
	return d.env == "pre"
}

func (d *data) IsTimeEnv() bool {
	return d.env == "time"
}

func (d *data) IsDevEnv() bool {
	return d.env == "dev"
}

func (d *data) IsTestEnv() bool {
	return d.env == "test"
}

func (d *data) IsPrometheusEnv() bool {
	return d.IsProdEnv() || d.IsTestEnv()
}

func (d *data) GetCmdServiceName() string {
	return d.name
}

func (d *data) GetCmdConfig() string {
	return d.config
}

func (d *data) GetWorkFolder() string {
	return d.workFolder
}

func (d *data) GetVerse() string {
	return d.verse
}

func (d *data) GetVerseVid() string {
	return d.vid
}

func (d *data) GetGroup() string {
	return d.group
}

func (d *data) GetCfgDataId() string {
	return d.cfgDataId
}

func (d *data) CanScaleOut() bool {
	flag := false
	switch d.withPprof {
	case "true", "1":
		flag = true
	}
	return flag
}
