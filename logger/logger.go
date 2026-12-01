package logger

import (
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"
	"time"
	"web_app/settings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type LogConfig struct {
	Filename   string `json:"filename" yaml:"filename"`
	MaxSize    int    `json:"maxsize" yaml:"maxsize"`
	MaxBackups int    `json:"maxbackups" yaml:"maxbackups"`
	MaxAge     int    `json:"maxage" yaml:"maxage"`
	Level      string `json:"level" yaml:"level"`
}

//它告诉 JSON、YAML 等工具：结构体中的 Filename 字段，在转换时对应的名称是 filename。

// Init 初始化Logger
func Init(cfg *settings.LogConfig) (err error) {
	//1.创建日志输出位置
	writeSyncer := getLogWriter(
		cfg.Filename,
		cfg.MaxSize,
		cfg.MaxBackups,
		cfg.MaxAge,
	)
	//2.创建日志编码器，这个函数决定日志最终以什么格式输出。
	encoder := getEncoder()
	//3. 解析日志级别
	var l = new(zapcore.Level)               //创建一个 zapcore.Level 类型的指针。
	err = l.UnmarshalText([]byte(cfg.Level)) //把配置文件中的字符串转换成 Zap 能识别的日志级别。
	//err = l.UnmarshalText([]byte(viper.GetString("log.level")))
	if err != nil {
		return
	}
	//4. 创建 Core，这是 Zap 的核心。你可以把它理解为：把日志格式（Encoder）、日志输出位置（WriteSyncer）、日志级别组合起来（Level）。
	core := zapcore.NewCore(encoder, writeSyncer, l)
	//5. 创建 Logger，根据刚才创建的 Core，生成一个 Logger。
	//zap.AddCaller() 表示记录日志调用者的代码位置。
	lg := zap.New(core, zap.AddCaller())
	//6. 替换全局 Logger，把 Zap 默认的全局 Logger 替换成我们刚刚配置好的 Logger。
	zap.ReplaceGlobals(lg)
	//所以，在项目其他地方就可以直接使用：
	//zap.L().Info("用户登录成功")
	//zap.L().Error("数据库连接失败")
	//zap.L().Debug("调试信息")
	//而不需要每个文件都重新初始化一个 Logger。
	//注意：这里的 zap.L() 获取的是全局 Logger。
	return
}

// 创建日志编码器，这个函数决定日志最终以什么格式输出。
func getEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder         //使用 ISO8601 时间格式。2026-12-01T22:30:00.000+08:00
	encoderConfig.TimeKey = "time"                                //设置时间字段名称，日志中的时间字段叫 time。
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder       //设置日志级别格式，将日志级别转换成大写。info -> INFO error -> ERROR
	encoderConfig.EncodeDuration = zapcore.SecondsDurationEncoder //设置耗时格式，将时间间隔转换成秒。
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder       //设置调用位置格式，记录调用日志的代码位置。logger/logger.go:50
	return zapcore.NewJSONEncoder(encoderConfig)                  //使用 JSON 格式，最终日志会以 JSON 格式输出：
}

// 创建日志输出位置
func getLogWriter(filename string, maxSize, maxBackup, maxAge int) zapcore.WriteSyncer {
	//这里使用了 lumberjack。
	//它主要负责：
	//- 把日志写入文件。
	//- 文件达到指定大小时自动切割。
	//- 保留指定数量的旧日志。
	//- 删除超过保留时间的日志。
	lumberJackLogger := &lumberjack.Logger{
		Filename:   filename, //写入filename文件中
		MaxSize:    maxSize,  //假设日志文件超过maxSize，就会进行切割。
		MaxBackups: maxBackup,
		MaxAge:     maxAge,
	}
	return zapcore.AddSync(lumberJackLogger)
}

// GinLogger：记录每次 HTTP 请求
// 这个中间件的作用是： 每当有用户请求服务器，就自动记录这次请求的信息。
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		//1. 记录请求开始时间，记录请求进入中间件的时间
		start := time.Now()
		//2. 获取请求路径和参数
		//GET /user/profile?id=10&name=Tom
		//path = "/user/profile"
		//query = "id=10&name=Tom"
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		//3. 执行后续处理，c.Next() 会等待后续处理链执行完毕，才继续执行它后面的代码
		c.Next()
		//4. 记录请求耗时
		cost := time.Since(start)
		//5. 记录请求信息
		//zap.String()、zap.Int()、zap.Duration() 都是创建结构化日志字段的方法。
		zap.L().Info(path,
			zap.Int("status", c.Writer.Status()),   //记录 HTTP 状态码，例如 200、404、500。
			zap.String("method", c.Request.Method), //记录请求方法，例如 GET、POST。
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),                                       //获取客户端 IP。
			zap.String("user-agent", c.Request.UserAgent()),                      //记录客户端使用的浏览器或客户端信息。
			zap.String("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()), //记录 Gin 中保存的私有错误。
			zap.Duration("cost", cost),                                           //记录请求耗时。
		)
	}
}

// GinRecovery 捕获 panic，防止服务崩溃
func GinRecovery(stack bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			//1.recover()：捕获当前 goroutine 中正在传播的 panic。
			if err := recover(); err != nil {
				//2.判断是否是连接断开异常

				//是不是客户端提前断开了连接，导致服务器写响应时出现错误？
				//例如：
				//1. 用户向服务器发送请求。
				//2. 服务器开始处理请求。
				//3. 用户关闭浏览器或者网络断开。
				//4. 服务器继续向客户端写入数据。
				//5. 发现连接已经断开。
				//这时候可能出现：
				//- broken pipe
				//- connection reset by peer
				//所以代码通过类型断言和字符串判断，识别这类异常。
				var brokenPipe bool
				//意思是尝试将 err 转换为 *net.OpError 类型。 转换成功，ok 就是 true。
				if ne, ok := err.(*net.OpError); ok {
					//继续判断内部错误是不是系统调用错误。
					if se, ok := ne.Err.(*os.SyscallError); ok {
						//strings.Contains(字符串, 子字符串) 作用：判断一个字符串中是否包含另一个字符串。
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}
				//3. 获取请求信息
				//这个函数用于把 HTTP 请求转换成文本。false表示不包含请求 Body。
				httpRequest, _ := httputil.DumpRequest(c.Request, false)
				//4. 如果是客户端断开连接
				if brokenPipe {
					//记录错误日志。
					zap.L().Error(c.Request.URL.Path, //这是日志消息（Message）
						//这是添加日志字段。
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
					c.Error(err.(error)) // 将错误添加到 Gin 的错误列表中。
					c.Abort()            //因为客户端已经断开连接了，服务器可能已经无法向客户端发送 HTTP 响应，终止后续中间件和 Handler 的执行。
					return
				}
				//5. 如果是普通 panic
				//如果： GinRecovery(true) 就会记录堆栈信息。
				//如果： GinRecovery(false) 就不记录堆栈信息。
				if stack {
					zap.L().Error("[Recovery from panic]", //这是日志消息（Message）
						//这是添加日志字段。
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
						zap.String("stack", string(debug.Stack())),
						//debug.Stack()，可以获取当前 goroutine 的调用堆栈。通过堆栈信息，可以帮助我们定位究竟是哪一行代码发生了异常
					)
				} else {
					zap.L().Error("[Recovery from panic]", //这是日志消息（Message）
						//这是添加日志字段。
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
				}
				//6. 返回 HTTP 500
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		//开始执行后续中间件和 Handler。 假设 Handler 中发生了 panic：那么就会触发 defer 中的函数。
		c.Next()
	}
}
