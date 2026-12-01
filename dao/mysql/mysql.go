package mysql

import (
	"fmt"
	"web_app/settings"

	"go.uber.org/zap"

	_ "github.com/go-sql-driver/mysql" //提供 MySQL 数据库驱动。
	//_：导入这个包，但不直接使用包中的名称，只执行这个包的初始化操作。
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

func Init(cfg *settings.MySQLConfig) (err error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True",
		//	viper.GetString("mysql.user"),
		//	viper.GetString("mysql.password"),
		//	viper.GetString("mysql.host"),
		//	viper.GetInt("mysql.port"),
		//	viper.GetString("mysql.dbname"),
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DbName,
	)
	//也可以使用MustConnect连接不成功就panic
	//db = sqlx.MustConnect("mysql", dsn),不需要自己判断 err。
	//这里的 "mysql" 就是前面注册的驱动名称。_ "github.com/go-sql-driver/mysql" //提供 MySQL 数据库驱动。
	db, err = sqlx.Connect("mysql", dsn)
	if err != nil {
		zap.L().Error("connect DB failed", zap.Error(err))
		return
	}
	//db.SetMaxOpenConns(viper.GetInt("mysql.max_open_conns"))
	//db.SetMaxIdleConns(viper.GetInt("mysql.max_idle_conns"))
	db.SetMaxOpenConns(cfg.MaxOpenConn)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	return
}
func Close() {
	_ = db.Close()
}

//原来的代码是在 mysql 初始化函数内部主动去 Viper 中获取配置。
//修改后是由外部先读取配置，再通过参数 cfg 传递给 mysql 初始化函数。
