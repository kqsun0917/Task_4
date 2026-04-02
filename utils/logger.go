package utils

import (
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

// InitLogger 初始化日志
func InitLogger() {
	if Log == nil {
		Log = logrus.New()
	}

	// 设置日志格式为JSON
	Log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	// 设置日志输出到文件和控制台
	file, err := os.OpenFile("blog.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		Log.SetOutput(file)
	} else {
		Log.SetOutput(os.Stdout)
	}

	// 设置日志级别
	Log.SetLevel(logrus.InfoLevel)

	// 添加调用者信息
	Log.SetReportCaller(true)
}

// 便捷方法 - 添加nil检查
func LogInfo(args ...interface{}) {
	if Log != nil {
		Log.Info(args...)
	}
}

func LogError(args ...interface{}) {
	if Log != nil {
		Log.Error(args...)
	}
}

func LogDebug(args ...interface{}) {
	if Log != nil {
		Log.Debug(args...)
	}
}

func LogWarn(args ...interface{}) {
	if Log != nil {
		Log.Warn(args...)
	}
}

// Infof 格式化日志
func Infof(format string, args ...interface{}) {
	if Log != nil {
		Log.Infof(format, args...)
	}
}

func Errorf(format string, args ...interface{}) {
	if Log != nil {
		Log.Errorf(format, args...)
	}
}
