package config

import (
	"fmt"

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
	MysqlClient = Db
	return nil
}
