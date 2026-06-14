package config

// RedisConfig redis
type RedisConfig struct {
	Addr     string `yaml:"Addr"`
	Password string `yaml:"Password"`
	PoolSize int    `yaml:"PoolSize"`
	DbIndex  int    `yaml:"DbIndex"`
}

// MysqlConfig mysql
type MysqlConfig struct {
	Connection        string `yaml:"Connection"`
	MaxConn           int    `yaml:"MaxConn"`
	MaxIdleConn       int    `yaml:"MaxIdelConn"`
	MaxLifetimeSecond int    `yaml:"MaxLifetimeSecond"`
	LogLevel          int    `yaml:"LogLevel"`
}

// SuiteConfig 企微应用信息
type SuiteConfig struct {
	SuiteID        string `yaml:"SuiteID"`
	Secret         string `yaml:"Secret"`
	EncodingAesKey string `yaml:"EncodingAesKey"`
	Token          string `yaml:"Token"`
}

type TencentCloudConfig struct {
	AppID     string `yaml:"AppID"`
	SecretID  string `yaml:"SecretID"`
	SecretKey string `yaml:"SecretKey"`
}

type Kafka struct {
	Name  string   `yaml:"Name"`
	Addr  []string `yaml:"Addr"`
	Topic string   `yaml:"Topic"`
	Group string   `yaml:"Group"`
}

type Log struct {
	Level       string `yaml:"Level"`   //日志等级 debug->info->warn->error
	LogName     string `yaml:"LogName"` //用于标记不同服务进程，为空则不显示
	FileName    string `yaml:"FileName"`
	FilePath    string `yaml:"FilePath"`
	MaxSize     int64  `yaml:"MaxSize"`     //单位为mb
	MaxBackups  int64  `yaml:"MaxBackups"`  //最多保留日志备份
	MaxAge      int64  `yaml:"MaxAge"`      //备份最大生命周期 0为长期保存 单位：天
	Compress    bool   `yaml:"Compress"`    //是否压缩
	ShowConsole bool   `yaml:"ShowConsole"` //同时输出到控制台
}

// ClickHouseConfig
type ClickHouseConfig struct {
	Connection        string `yaml:"Connection"`
	MaxConn           int    `yaml:"MaxConn"`
	MaxIdleConn       int    `yaml:"MaxIdelConn"`
	MaxLifetimeSecond int    `yaml:"MaxLifetimeSecond"`
	LogLevel          int    `yaml:"LogLevel"`
}

// NacosConfig
type NacosConfig struct {
	Addr        []string `yaml:"Addr"`
	Group       string   `yaml:"Group"`
	DataId      string   `yaml:"DataId"`
	NamespaceId string   `yaml:"NamespaceId"` // ACM的命名空间Id
	//Endpoint string `yaml:"Endpoint"` // 当使用ACM时，需要该配置. https://help.aliyun.com/document_detail/130146.html
	//RegionId string `yaml:"RegionId"` // ACM&KMS的AccessKey，用于配置中心的鉴权
	//AccessKey string `yaml:"AccessKey"` // ACM&KMS的AccessKey，用于配置中心的鉴权
	//SecretKey string `yaml:"SecretKey"` // ACM&KMS的SecretKey，用于配置中心的鉴权
	CacheDir   string `yaml:"CacheDir"`
	LogDir     string `yaml:"LogDir"`
	RotateTime string `yaml:"RotateTime"` // 日志轮转周期，比如：30m, 1h, 24h, 默认是24h
	MaxAge     int64  `yaml:"MaxAge"`     // 备份日志数量
	LogLevel   string `yaml:"LogLevel"`   // 日志默认级别，值必须是：debug,info,warn,error，默认值是info
}

type MongoConfig struct {
	Addr          string `yaml:"Addr"`
	Database      string `yaml:"Database"`
	Collection    string `yaml:"Collection"`
	PoolLimit     uint64 `yaml:"PoolLimit"`
	SyncTimeout   int64  `yaml:"SyncTimeout"`
	SocketTimeout int64  `yaml:"SocketTimeout"`
	DialTimeout   int64  `yaml:"DialTimeout"`
}

type Service struct {
	Version []string `yaml:"Version"`
}

type YKMonitorConfig struct {
	Department string              `yaml:"Department"` // 部门
	Bussiness  string              `yaml:"Bussiness"`  // 业务模块
	Alert      YKMonitorFileConfig `yaml:"Alert"`
	// Guard      YKMonitorFileConfig `yaml:"Guard"`
	// Summary      YKMonitorFileConfig `yaml:"Summary"`
}

type YKMonitorFileConfig struct {
	FilePath string `yaml:"FilePath"` // 落盘文件路径 相对路径or绝对路径
}

type CronConfig struct {
	FilePath string `yaml:"FilePath"` // 落盘文件路径 相对路径or绝对路径
}
