package config

import (
	"fmt"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type Config struct {
	AppName string `mapstructure:"AppName"`
	Version string `mapstructure:"Version"`
	Port    string `mapstructure:"Port"`
	Mode    string `mapstructure:"Mode"`
}

type ConfigEnv struct {
	MysqlConfig  `mapstructure:"Mysql"`
	RedisConfig  `mapstructure:"Redis"`
	LoggerConfig `mapstructure:"Logger"`
}

type MysqlConfig struct {
	Host        string `mapstructure:"Host"`
	Port        string `mapstructure:"Port"`
	Username    string `mapstructure:"Username"`
	Password    string `mapstructure:"Password"`
	Database    string `mapstructure:"Database"`
	MaxOpen     int    `mapstructure:"MaxOpen"`
	MaxIdle     int    `mapstructure:"MaxIdle"`
	MaxLifetime int    `mapstructure:"MaxLifetime"`
	MaxIdleTime int    `mapstructure:"MaxIdleTime"`
}

type RedisConfig struct {
	Host            string `mapstructure:"Host"`
	Port            string `mapstructure:"Port"`
	Password        string `mapstructure:"Password"`
	Db              int    `mapstructure:"Db"`
	MaxRetries      int    `mapstructure:"MaxRetries"`
	MinRetryBackoff int    `mapstructure:"MinRetryBackoff"`
	MaxRetryBackoff int    `mapstructure:"MaxRetryBackoff"`
	PoolSize        int    `mapstructure:"PoolSize"`
}

type LoggerConfig struct {
	Level   string `mapstructure:"Level"`
	Path    string `mapstructure:"Path"`
	MaxSize int    `mapstructure:"MaxSize"`
	MaxAge  int    `mapstructure:"MaxAge"`
}

var Conf = new(Config)
var ConfEnv = new(ConfigEnv)

func LoadConfig() error {
	// 读取基础配置文件
	viper.SetConfigFile("./config.yaml")
	err := viper.ReadInConfig()
	if err != nil {
		fmt.Printf("配置文件读取失败: %s\n", err)
		return err
	}
	UnmarshalErr := viper.Unmarshal(Conf)
	if UnmarshalErr != nil {
		fmt.Printf("配置文件载入失败，请检查配置文件格式: %s\n", UnmarshalErr)
		return UnmarshalErr
	}

	// 定义环境参数，默认 dev
	env := pflag.StringP("env", "e", "pro", "运行环境：dev / pro")
	pflag.Parse()

	// 绑定到 viper
	_ = viper.BindPFlag("env", pflag.Lookup("env"))

	// 根据环境选择配置文件名
	switch *env {
	case "pro":
		fmt.Println("启动生产环境.....")
		Conf.Mode = "pro"
	default:
		fmt.Println("启动开发环境.....")
		Conf.Mode = "dev"
	}
	path := fmt.Sprintf("./config_%s.yaml", Conf.Mode)
	viper.SetConfigFile(path)
	if err = viper.ReadInConfig(); err != nil {
		fmt.Printf("环境配置文件读取失败: %s\n", err)
		return err
	}
	UnmarshalErr = viper.Unmarshal(ConfEnv)
	if UnmarshalErr != nil {
		fmt.Printf("环境配置文件载入失败，请检查配置文件格式: %s\n", UnmarshalErr)
		return UnmarshalErr
	}
	return nil
}
