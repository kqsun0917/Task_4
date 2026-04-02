package database

import (
	"blog-backend/config"
	"blog-backend/models"
	"blog-backend/utils"
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// logrusWriter 实现GORM的logger.Writer接口
type logrusWriter struct{}

func (w *logrusWriter) Printf(format string, args ...interface{}) {
	// 使用 Infof 而不是直接访问 Log
	utils.Infof(format, args...)
}

// Connect 连接数据库
func Connect() error {
	cfg := config.AppConfig

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	// 自定义GORM日志
	newLogger := logger.New(
		&logrusWriter{},
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		utils.LogError("数据库连接失败: ", err)
		return err
	}

	// 获取底层的sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		utils.LogError("获取数据库实例失败: ", err)
		return err
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 自动迁移表结构
	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		utils.LogError("数据库迁移失败: ", err)
		return err
	}

	DB = db
	utils.LogInfo("数据库连接成功")
	return nil
}

// GetDB 获取数据库连接
func GetDB() *gorm.DB {
	return DB
}

// IsRecordNotFound 检查是否是记录不存在的错误
func IsRecordNotFound(err error) bool {
	return err == gorm.ErrRecordNotFound
}
