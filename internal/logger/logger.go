package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	log         *zap.Logger
	sugar       *zap.SugaredLogger
	initialized bool = false
)

func Init() {
	if initialized {
		return
	}

	encoder := getEncoder()

	core := zapcore.NewCore(
		encoder,
		zapcore.AddSync(os.Stdout),
		zapcore.InfoLevel,
	)

	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	log = logger
	sugar = logger.Sugar()
	initialized = true
}

func Logger() *zap.Logger {
	if !initialized {
		Init()
	}
	return log
}

func Sugar() *zap.SugaredLogger {
	if !initialized {
		Init()
	}
	return sugar
}

func getEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	return zapcore.NewConsoleEncoder(encoderConfig)
}
