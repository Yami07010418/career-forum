package redis

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

var rdb *redis.Client

// Init 初始化连接
func Init() (err error) {
	rdb = redis.NewClient(&redis.Options{
		//Addr:     "localhost:6379",
		Addr: fmt.Sprintf("%s:%d",
			viper.GetString("redis.host"),
			viper.GetInt("redis.port"),
		),
		//Password: "",  //灭有密码就是空
		Password: viper.GetString("redis.password"), //取不到的话password为0
		//DB:       0,   //使用哪个库
		DB: viper.GetInt("redis.db"),
		//PoolSize: 100, //连接池的大小
		PoolSize: viper.GetInt("redis.poolSize"),
	})
	ctx := context.Background()
	_, err = rdb.Ping(ctx).Result()
	return err
}

// Close 对外封装一个close方法因为这文件里面的db是小写的,所以其他的包无法使用，只能在这里面封装一个close,在main里面调用
func Close() {
	_ = rdb.Close()
}
