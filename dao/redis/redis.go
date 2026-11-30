package redis

import (
	"fmt"
	"web_app/settings"

	"github.com/go-redis/redis"
)

// 声明一个全局的rdb变量
var rdb *redis.Client

// 初始化连接
func Init(cfg *settings.RedisConfig) (err error) {
	rdb = redis.NewClient(&redis.Options{
		//Addr: fmt.Sprintf("%s:%d",
		//	viper.GetString("redis.host"),
		//	viper.GetInt("redis.port"),
		//),
		Addr: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		//Password: viper.GetString("redis.password"),
		Password: cfg.Password,
		//DB: viper.GetInt("redis.db"),
		DB: cfg.DB,
		//PoolSize: viper.GetInt("redis.pool_size"),
		PoolSize: cfg.PoolSize,
	})

	_, err = rdb.Ping().Result()

	return
}
func Close() {
	_ = rdb.Close()
}

//原来的代码是在 Redis 初始化函数内部主动去 Viper 中获取配置。
//修改后是由外部先读取配置，再通过参数 cfg 传递给 Redis 初始化函数。
