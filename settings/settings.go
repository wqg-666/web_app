package settings

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// Conf 保存程序的所有配置信息。
var Conf = new(AppConfig)

type AppConfig struct {
	Name         string `mapstructure:"name"`
	Mode         string `mapstructure:"mode"`
	Version      string `mapstructure:"version"`
	Port         int    `mapstructure:"port"`
	*LogConfig   `mapstructure:"log"`
	*MySQLConfig `mapstructure:"mysql"`
	*RedisConfig `mapstructure:"redis"`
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
	DbName       string `mapstructure:"db_name"`
	Port         int    `mapstructure:"port"`
	MaxOpenConn  int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Password string `mapstructure:"password"`
	Port     int    `mapstructure:"port"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

func Init(filePath string) (err error) {
	//方式一：直接告诉 Viper 配置文件的完整路径或相对路径。
	// 相对路径：相对执行的可执行文件的相对路径
	//viper.SetConfigFile("./config.yaml") //去当前工作目录下寻找 config.yaml 配置文件
	//绝对路径
	//viper.SetConfigFile("E:\\go\\web_app\\config.yaml")

	// 方式二：告诉 Viper 配置文件叫什么名字，以及去哪些目录寻找
	//viper.SetConfigName("config") // 指定配置文件名（不带后缀）
	//告诉 Viper 去哪个目录寻找配置文件。
	//viper.AddConfigPath(".")      // 在当前工作目录下找
	//viper.AddConfigPath("./conf")//在conf目录下找，表示config在目录conf下。
	//viper.SetConfigType("yaml")    // 指定配置文件类型(专用于从原创获取配置信息时指定配置文件类型的)

	// 1. 指定配置文件路径
	viper.SetConfigFile(filePath)
	err = viper.ReadInConfig() // 读取配置信息
	if err != nil {
		// 读取配置信息失败
		fmt.Printf("viper.ReadInConfig() failed, err:%v\n", err)
		return
	}
	//把读取到的配置信息反序列化到Conf变量中
	if err := viper.Unmarshal(Conf); err != nil {
		fmt.Printf("viper.Unmarshal() failed, err:%v\n", err)
	}
	viper.WatchConfig()

	viper.OnConfigChange(func(in fsnotify.Event) {
		fmt.Printf("配置文件修改了...")
		if err := viper.Unmarshal(Conf); err != nil {
			fmt.Printf("viper.Unmarshal() failed, err:%v\n", err)
		}
	})
	return
}
