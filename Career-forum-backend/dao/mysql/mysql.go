package mysql

import (
	"fmt"
	_ "github.com/go-sql-driver/mysql" // 不要忘了导入数据库驱动
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
	"web-app/settings"
)

var db *sqlx.DB

func Init(cfg *settings.MySQLConfig) (err error) {
	//数据库的连接信息应该由配置文件来填充
	//dsn := "user:password@tcp(127.0.0.1:3306)/sql_test?charset=utf8mb4&parseTime=True"
	//dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True",
	//	//%s代表string %d代表int
	//	viper.GetString("mysql.user"),
	//	viper.GetString("mysql.password"),
	//	viper.GetString("mysql.host"),
	//	viper.GetInt("mysql.port"),
	//	viper.GetString("mysql.dbname"),
	//)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
	)
	// 也可以使用MustConnect连接不成功就panic
	db, err = sqlx.Connect("mysql", dsn)
	if err != nil {
		//不要打印到终端上
		//fmt.Printf("connect DB failed, err:%v\n", err)
		//打印到日志库里面
		zap.L().Error("connect DB failed", zap.Error(err))
		return
	}
	//最多同时打开20个连接
	//db.SetMaxOpenConns(20)
	//db.SetMaxOpenConns(viper.GetInt("mysql.max_open_conns"))
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	//最多保持10个空闲连接
	//db.SetMaxIdleConns(10)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	return
}

// Close 对外封装一个close方法因为这文件里面的db是小写的,所以其他的包无法使用，只能在这里面封装一个close,在main里面调用
func Close() {
	_ = db.Close()
}
