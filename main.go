package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"web_app/dao/mysql"
	"web_app/dao/redis"
	"web_app/logger"
	"web_app/routes"
	"web_app/settings"

	"go.uber.org/zap"
)

//Go Web开发比较通用的脚手架模板

func main() {
	//1.加载配置
	//方法一：从命令行获取配置文件的路径，然后调用 settings.Init() 加载配置文件。
	//终端执行PS E:\go\web_app> go build -o web_app.exe编译程序
	//PS E:\go\web_app> .\web_app.exe config.yaml//运行程序，并传入配置文件路径
	//1.1 获取配置文件
	//判断用户到底给没给文件路径
	if len(os.Args) < 2 {
		fmt.Printf("need config file.eg: web_app config.yaml\n")
		return
	}

	////方法二：使用 Go 标准库 flag 来解析命令行参数。
	////.\web_app.exe -config=config.json 那么 configFile 就会得到 config.json
	////.\web_app.exe -config=config.yaml 那么 configFile 就会得到 config.yaml。
	////如果不传 -config，就使用默认值： ./config.yaml
	//var configFile string
	////（1）.定义配置文件路径参数
	//flag.StringVar(&configFile, "config", "./config.yaml", "配置文件路径")
	////第一个	接收参数值的变量地址	&configFile
	////第二个	命令行参数的名称	"config"
	////第三个	默认值	"./config.yaml"
	////第四个	参数的说明	"配置文件路径"
	//// （2）. 解析命令行参数
	//flag.Parse()

	//1.2 加载配置
	//args[1]=config.yaml,是当前配置文件
	if err := settings.Init(os.Args[1]); err != nil {
		fmt.Printf("init settings failed, err:%v\n", err)
		return
	}

	//2.初始化日志
	//把日志配置传给 logger.Init()，让它按照配置初始化日志系统
	if err := logger.Init(settings.Conf.LogConfig); err != nil {
		fmt.Printf("init logger failed, err:%v\n", err)
		return
	}
	//zap.L() 表示获取 Zap 的全局 Logger。
	defer zap.L().Sync() //作用是将日志缓冲区中的数据刷新到对应的输出位置，因为有些日志不会立即写入文件，而是可能先暂存在缓冲区中。
	//如果程序退出时没有刷新，可能导致部分日志没有及时写入。当前函数即将返回时，执行 Sync()。
	zap.L().Debug("logger init success") //使用全局 Logger 记录一条 Debug 级别的日志。
	//3.初始化MySQL连接
	//mysql.Init(settings.Conf.LogConfig)。使用结构体获取信息
	if err := mysql.Init(settings.Conf.MySQLConfig); err != nil {
		fmt.Printf("init mysql failed, err:%v\n", err)
		return
	}
	defer mysql.Close()
	//4.初始化Redis连接
	if err := redis.Init(settings.Conf.RedisConfig); err != nil {
		fmt.Printf("init redis failed, err:%v\n", err)
		return
	}
	defer redis.Close()
	//5.注册路由
	r := routes.Setup()
	//6.启动服务（优雅关机）
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", settings.Conf.Port),
		Handler: r,
	}
	go func() {
		// 开启一个goroutine启动服务
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 等待中断信号来优雅地关闭服务器，为关闭服务器操作设置一个5秒的超时
	quit := make(chan os.Signal, 1) // 创建一个接收信号的通道
	// kill 默认会发送 syscall.SIGTERM 信号
	// kill -2 发送 syscall.SIGINT 信号，我们常用的Ctrl+C就是触发系统SIGINT信号
	// kill -9 发送 syscall.SIGKILL 信号，但是不能被捕获，所以不需要添加它
	// signal.Notify把收到的 syscall.SIGINT或syscall.SIGTERM 信号转发给quit
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 此处不会阻塞
	<-quit                                               // 阻塞在此，当接收到上述两种中的一种信号时才会往下执行
	zap.L().Info("Shutdown Server ...")
	// 创建一个5秒超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// 5秒内优雅关闭服务（将未处理完的请求处理完再关闭服务），超过5秒就超时退出
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Fatal("Server Shutdown: ", zap.Error(err))
	}
	zap.L().Info("Server exiting")
}
