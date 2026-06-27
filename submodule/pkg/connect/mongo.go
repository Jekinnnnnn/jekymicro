package connect

import (
	"time"
	"github.com/jekymicro/jekymicro/submodule/pkg/config"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoClientConfig struct {
	Addr          string `yaml:"Addr"`
	PoolLimit     uint64 `yaml:"PoolLimit"`
	SyncTimeout   int64  `yaml:"SyncTimeout"`
	SocketTimeout int64  `yaml:"SocketTimeout"`
	DialTimeout   int64  `yaml:"DialTimeout"`
}

type MongoDatabaseConfig struct {
	Database string `yaml:"Database"`
	Options  []options.Lister[options.DatabaseOptions]
}

func NewMongoClient(conf *MongoClientConfig) (*mongo.Client, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(conf.Addr),
		options.Client().SetConnectTimeout(time.Duration(conf.DialTimeout)*time.Second),
		options.Client().SetMaxPoolSize(conf.PoolLimit),
		options.Client().SetTimeout(time.Duration(conf.SocketTimeout)*time.Second))
	if err != nil {
		return nil, err
	}
	return client, err
}

func ConvertMongoYamlConfig(yamlCfg config.MongoConfig) (*MongoClientConfig, *MongoDatabaseConfig) {
	clientConfig := new(MongoClientConfig)
	clientConfig.Addr = yamlCfg.Addr
	clientConfig.DialTimeout = yamlCfg.DialTimeout
	clientConfig.PoolLimit = yamlCfg.PoolLimit
	clientConfig.SocketTimeout = yamlCfg.SocketTimeout
	clientConfig.SyncTimeout = yamlCfg.SyncTimeout

	dbConfig := new(MongoDatabaseConfig)
	dbOpts := options.Database()

	bsonOpt := new(options.BSONOptions)
	bsonOpt.OmitEmpty = true
	bsonOpt.UseLocalTimeZone = true
	dbOpts.SetBSONOptions(bsonOpt)

	dbConfig.Database = yamlCfg.Database
	dbConfig.Options = append(dbConfig.Options, dbOpts)

	return clientConfig, dbConfig
}
