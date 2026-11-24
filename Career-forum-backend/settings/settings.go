package settings

import (
	"fmt"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"strings"
)

// Conf 去定义好程序用到的配置项有哪些
// 全局的变量用来保存程序的所有配置信息
// var Conf = new(AppConfig)
var Conf = &AppConfig{}

// AppConfig 整个项目用到的配置选项
type AppConfig struct {
	Name         string `mapstructure:"name"`
	Mode         string `mapstructure:"mode"`
	Version      string `mapstructure:"version"`
	Port         string `mapstructure:"port"`
	StartTime    string `mapstructure:"start_time"`
	MachineID    int64  `mapstructure:"machine_id"`
	*LogConfig   `mapstructure:"log"`
	*MySQLConfig `mapstructure:"mysql"`
	*RedisConfig `mapstructure:"redis"`
	*AuthConfig  `mapstructure:"auth"`
}

// AuthConfig 登录认证相关配置
type AuthConfig struct {
	JWTSecret string `mapstructure:"jwt_secret"` // JWT 签名密钥，至少 32 个字符，不能泄露
	JWTExpire int    `mapstructure:"jwt_expire"` // token 有效期，单位小时
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
}

type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DBName       string `mapstructure:"dbname"`
	Port         int    `mapstructure:"port"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Password string `mapstructure:"password"`
	Port     int    `mapstructure:"port"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"poolsize"`
}

// Init 使用 viper来加载配置，然后把配置反序列化到上面的结构体变量里面
// 后续在程序中使用配置信息时,直接使用配置的结构体变量，而不是从viper里面获取
func Init(filepath string) (err error) {
	//读取配置文件
	//viper.SetConfigFile("./config.yaml") // 指定配置文件路径(具体的路径)
	//
	//viper.SetConfigName("config") // 配置文件名称(无扩展名)
	////在本地的配置文件寻找只会执行上面这一个代码，执行查找所有叫config的文件，
	//viper.SetConfigType("yaml") // 如果配置文件的名称中没有扩展名，则需要配置此项
	////指定配置文件类型，(专用于从远程获取配置信息时，指定配置文件类型)如果是在本地项目这句代码不生效
	////viper.AddConfigPath("/etc/appname/")  // 查找配置文件所在的路径
	////viper.AddConfigPath("$HOME/.appname") // 多次调用以添加多个搜索路径
	//viper.AddConfigPath(".")   // 还可以在工作目录中查找配置(使用的是相对路径)

	//通过外面传进来的文件来读取文件配置
	viper.SetConfigFile(filepath)

	//敏感配置可以用环境变量覆盖，部署到服务器时就不用把密码写进配置文件：
	//  CF_MYSQL_PASSWORD  CF_REDIS_PASSWORD  CF_AUTH_JWT_SECRET
	viper.SetEnvPrefix("CF")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	for _, key := range []string{"mysql.password", "redis.password", "auth.jwt_secret", "mode"} {
		_ = viper.BindEnv(key)
	}

	err = viper.ReadInConfig() // 查找并读取配置文件
	if err != nil {            // 处理读取配置文件的错误
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}
	//把读取到的配置信息反序列化到Conf变量中
	if err = viper.Unmarshal(Conf); err != nil {
		fmt.Printf("unable to decode into struct, %v", err)
	}
	//写入配置文件，从配置文件读取配置，可以动态修改配置文件重写写入到配置文件

	//实时监控配置文件的变化
	viper.WatchConfig() //实时去更新配置文件
	viper.OnConfigChange(func(e fsnotify.Event) {
		//后面的func就是一个回调函数
		//当OnConfigChange函数执行时，就执行回调函数，就是修改Config
		//监控发现配置文件如果发生变化,函数回调,更新配置文件,在执行一遍反序列化操作
		//把最新的文件发序列化到Conf变量去
		fmt.Println("配置文件修改了", e.Name)
		//Conf是一个指针变量，所以在这里修改，Conf,本身也会修改
		if err := viper.Unmarshal(Conf); err != nil {
			fmt.Printf("unable to decode into struct, %v", err)
		}
	})
	return

}
