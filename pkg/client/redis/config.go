package redis

import (
	"time"

	"github.com/boxgo/box/pkg/config"
	"github.com/boxgo/box/pkg/logger"
)

type (
	Config struct {
		path                  string
		MasterName            string        `config:"masterName" desc:"The sentinel master name. Only failover clients."`
		Address               []string      `config:"address" desc:"Either a single address or a seed list of host:port addresses of cluster/sentinel nodes."`
		Password              string        `config:"password" desc:"Redis password"`
		DB                    int           `config:"db" desc:"Database to be selected after connecting to the server. Only single-node and failover clients."`
		PoolSize              int           `config:"poolSize" desc:"Connection pool size"`
		MinIdleConnCnt        int           `config:"minIdleConnCnt" desc:"Min idle connections."`
		MaxRetries            int           `config:"maxRetries" desc:"Command retries. Zero uses the go-redis default. Minus one disables retries."`
		MaxRedirects          int           `config:"maxRedirects" desc:"Cluster retries and redirects. Zero uses the go-redis default. Minus one disables them."`
		ContextTimeoutEnabled bool          `config:"contextTimeoutEnabled" desc:"Use context deadlines for Redis I/O timeouts."`
		ClientName            string        `config:"clientName" desc:"Client name sent with CLIENT SETNAME."`
		Username              string        `config:"username" desc:"Redis ACL username."`
		SentinelUsername      string        `config:"sentinelUsername" desc:"Sentinel ACL username. Only failover clients."`
		SentinelPassword      string        `config:"sentinelPassword" desc:"Sentinel password. Only failover clients."`
		DialTimeout           time.Duration `config:"dialTimeout" desc:"Timeout for establishing a connection."`
		ReadTimeout           time.Duration `config:"readTimeout" desc:"Socket read timeout."`
		WriteTimeout          time.Duration `config:"writeTimeout" desc:"Socket write timeout."`
		MinRetryBackoff       time.Duration `config:"minRetryBackoff" desc:"Minimum delay between retries."`
		MaxRetryBackoff       time.Duration `config:"maxRetryBackoff" desc:"Maximum delay between retries."`
		PoolTimeout           time.Duration `config:"poolTimeout" desc:"Maximum wait for a connection from the pool."`
		MaxIdleConns          int           `config:"maxIdleConns" desc:"Maximum number of idle connections."`
		MaxActiveConns        int           `config:"maxActiveConns" desc:"Maximum number of allocated connections."`
		ConnMaxIdleTime       time.Duration `config:"connMaxIdleTime" desc:"Maximum time a connection may stay idle."`
		ConnMaxLifetime       time.Duration `config:"connMaxLifetime" desc:"Maximum time a connection may be reused."`
	}
)

func StdConfig(key string) *Config {
	cfg := DefaultConfig(key)
	if err := config.Scan(cfg); err != nil {
		logger.Panicf("redis load config error: %s", err)
	} else {
		logger.Debugw("redis load config", "name", key)
	}

	return cfg
}

func DefaultConfig(key string) *Config {
	return &Config{
		path:           "redis." + key,
		MasterName:     "",
		Address:        []string{"127.0.0.1:6379"},
		Password:       "",
		DB:             0,
		PoolSize:       100,
		MinIdleConnCnt: 5,
	}
}

func (c *Config) Path() string {
	return c.path
}

func (c *Config) Build() *Redis {
	return newRedis(c)
}
