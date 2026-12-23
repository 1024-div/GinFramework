package config

import (
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var MysqlClient *sqlx.DB

func InitMysql() error {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?%s",
		ConfEnv.MysqlConfig.Username,
		ConfEnv.MysqlConfig.Password,
		ConfEnv.MysqlConfig.Host,
		ConfEnv.MysqlConfig.Port,
		ConfEnv.MysqlConfig.Database,
		"charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai",
	)
	Db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		fmt.Println("mysql数据库链接失败：", err)
		return err
	}
	Db.SetMaxOpenConns(ConfEnv.MysqlConfig.MaxOpen) // 最大连接数
	Db.SetMaxIdleConns(ConfEnv.MysqlConfig.MaxIdle) // 最大空闲连接数
	maxLifetime := time.Duration(ConfEnv.MysqlConfig.MaxLifetime)
	Db.SetConnMaxLifetime(maxLifetime * time.Hour) // 连接最大生命周期
	maxIdleTime := time.Duration(ConfEnv.MysqlConfig.MaxIdleTime)
	Db.SetConnMaxIdleTime(maxIdleTime * time.Minute) //连接最大空闲时长
	MysqlClient = Db
	return nil
}
