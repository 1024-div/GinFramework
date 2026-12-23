package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Logger *zap.Logger

// InitLogger 初始化日志配置
func InitLogger() error {
	core, err := GetCore()
	if err != nil {
		return err
	}
	Logger = zap.New(core, zap.AddCaller())
	return nil
}

func GetCore() (zapcore.Core, error) {
	zapLevel, err := zapcore.ParseLevel(ConfEnv.LoggerConfig.Level)
	if err != nil {
		fmt.Println("Error parsing log level")
		zapLevel = zapcore.InfoLevel
	}
	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "timestamp"
	encoderCfg.EncodeTime = CustomTimeMsEncoder
	writeSyncer, err := GetWriteSyncer()
	if err != nil {
		fmt.Println("Error getting write syncer")
		return nil, err
	}
	return zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		writeSyncer,
		zapLevel,
	), nil
}

func GetWriteSyncer() (zapcore.WriteSyncer, error) {

	var writeSyncer zapcore.WriteSyncer

	if Conf.Mode == "dev" {
		writeSyncer = zapcore.AddSync(os.Stdout)
	} else if Conf.Mode == "pro" {
		err := os.MkdirAll(filepath.Dir(ConfEnv.LoggerConfig.Path), 0755)
		if err != nil {
			fmt.Println("Error creating log directory")
			return nil, err
		}
		writeSyncer = zapcore.AddSync(&lumberjack.Logger{
			Filename:  ConfEnv.LoggerConfig.Path,
			MaxSize:   ConfEnv.LoggerConfig.MaxSize,
			MaxAge:    ConfEnv.LoggerConfig.MaxAge,
			LocalTime: true,
			Compress:  true,
		})
	}

	return zapcore.NewMultiWriteSyncer(
		writeSyncer,
	), nil
}

// CustomTimeMsEncoder 时间格式化
func CustomTimeMsEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
}
