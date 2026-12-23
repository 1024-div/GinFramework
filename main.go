package main

import (
	"fmt"
	"gin_framework/config"
	"gin_framework/serve"
)

func main() {
	// 加载配置
	if err := config.LoadConfig(); err != nil {
		fmt.Println("配置文件加载失败:", err)
		return
	}
	// 加载日志配置
	if err := config.InitLogger(); err != nil {
		fmt.Printf("日志目录创建读取失败....")
		return
	}
	defer config.Logger.Sync()
	// 加载mysql
	if err := config.InitMysql(); err != nil {
		config.Logger.Error("mysql数据库加载失败:" + err.Error())
		return
	}
	defer config.MysqlClient.Close()
	// 加载redis
	if err := config.InitRedisClient(); err != nil {
		config.Logger.Error("Redis链接失败:" + err.Error())
		return
	}
	defer config.RedisClient.Close()
	// 启动服务
	serve.StartSever()
}
