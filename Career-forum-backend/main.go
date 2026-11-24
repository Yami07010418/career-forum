package main

import (
	"context"
	"fmt"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"web-app/controller"
	"web-app/dao/mysql"
	"web-app/dao/redis"
	"web-app/logger"
	snowflake "web-app/pkg"
	"web-app/pkg/jwt"
	"web-app/routes"
	"web-app/settings"
)

/*
Web脚手架模版
结构体变量来读取viper存储的配置信息
下面的这些注释是为了生成一个swagger接口文档的作用
写完注释后会在接口文档前面的地方会展示出来
*/

// @title bluebell项目接口文档
// @version 1.0
// @description bluebell
// @termsOfService http://swagger.io/terms/

// @contact.name 这里写联系人信息
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host 127.0.0.1:8081
// @BasePath 127.0.0.1:8081/api/v1
func main() {

	if len(os.Args) < 2 {
		//如果终端传的命令只有./web-app的话不行，要还有一个想要传进来的配置文件
		fmt.Println("need config file path")
		return
	}
	//1.加载配置文件(从配置文件中把配置进行读取，这里用viper来进行管理)
	err := settings.Init(os.Args[1])
	if err != nil {
		fmt.Printf("init settings failed,err:%v\n", err)
		return //直接跳出main函数
	}
	//2.初始化日志
	//现在初始化日志，不是从viper里面获取配置，而是从全局变量Conf结构体中
	//把日志相关的结构体信息传入
	err = logger.Init(settings.Conf.LogConfig, settings.Conf.Mode)
	if err != nil {
		fmt.Printf("init logger failed,err:%v\n", err)
		return
	}
	defer zap.L().Sync() //延迟注册把缓冲区的日志追加到日志文件中
	zap.L().Debug("logger init settings")

	//3.初始化MySQL连接
	err = mysql.Init(settings.Conf.MySQLConfig)
	if err != nil {
		fmt.Printf("init mysql failed,err:%v\n", err)
		return
	}
	defer mysql.Close() //把数据库释放掉
	//4.初始化Redis连接
	err = redis.Init()
	if err != nil {
		fmt.Printf("init redis failed,err:%v\n", err)
		return
	}
	defer redis.Close()

	//初始化分布式id生成器
	err = snowflake.Init(settings.Conf.StartTime, settings.Conf.MachineID)
	if err != nil {
		fmt.Printf("init snowflake failed,err:%v\n", err)
		return
	}
	//初始化 JWT：签名密钥和有效期从配置读取，不再写死在代码里
	if settings.Conf.AuthConfig == nil {
		fmt.Println("init jwt failed: 配置文件缺少 auth 部分")
		return
	}
	err = jwt.Init(settings.Conf.AuthConfig.JWTSecret, settings.Conf.AuthConfig.JWTExpire)
	if err != nil {
		fmt.Printf("init jwt failed,err:%v\n", err)
		return
	}
	//初始化gin框架内置的校验器使用的翻译器
	err = controller.InitTrans("zh")
	if err != nil {
		fmt.Printf("init trans failed,err:%v\n", err)
		return
	}
	//5.注册路由
	r := routes.SetupRouter(settings.Conf.Mode)
	//6.启动服务(优雅关机)
	srv := &http.Server{
		//Addr:    ":8080",
		Addr:    fmt.Sprintf(":%d", viper.GetInt("port")),
		Handler: r,
	}

	go func() {
		// 开启一个goroutine启动服务(另外开启一个进程来监听服务)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 等待中断信号来优雅地关闭服务器，为关闭服务器操作设置一个5秒的超时
	quit := make(chan os.Signal, 1)                      // 创建一个接收信号的通道
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 此处不会阻塞
	//发送到quit通道后从该通道取值(如果没有往通道里面传值会造成阻塞)因为quit里面没有值，现在要取值，造成阻塞
	<-quit // 阻塞在此，当接收到上述两种信号时才会往下执行
	//log.Println("Shutdown Server ...")
	zap.L().Info("Shutdown Server ...")
	// 创建一个5秒超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		//log.Fatal("Server Shutdown: ", err)
		zap.L().Fatal("Server Shutdown:", zap.Error(err))
	}

	//log.Println("Server exiting")
	zap.L().Info("Server exiting")
}
