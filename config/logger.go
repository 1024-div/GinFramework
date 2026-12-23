package config

import (
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Logger *zap.Logger

// InitLogger 初始化日志配置
func InitLogger() {
	Logger = zap.New(GetCore(), zap.AddCaller())

}

func GetCore() zapcore.Core {
	zapLevel, err := zapcore.ParseLevel(ConfEnv.LoggerConfig.Level)
	if err != nil {
		fmt.Println("Error parsing log level")
		zapLevel = zapcore.InfoLevel
	}
	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "timestamp"
	encoderCfg.EncodeTime = CustomTimeMsEncoder
	return zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		GetWriteSyncer(),
		zapLevel,
	)
}

func GetWriteSyncer() zapcore.WriteSyncer {

	var writeSyncer zapcore.WriteSyncer

	if Conf.Mode == "dev" {
		writeSyncer = zapcore.AddSync(os.Stdout)
	} else if Conf.Mode == "prod" {
		writeSyncer = zapcore.AddSync(&lumberjack.Logger{
			Filename:  ConfEnv.LoggerConfig.Path,
			MaxSize:   ConfEnv.LoggerConfig.MaxSize,
			MaxAge:    ConfEnv.LoggerConfig.MaxAge,
			LocalTime: true,
		})
	}

	return zapcore.NewMultiWriteSyncer(
		writeSyncer,
	)
}

// CustomTimeMsEncoder 时间格式化
func CustomTimeMsEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
}
