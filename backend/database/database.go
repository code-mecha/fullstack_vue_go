package database

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"log"
	"os"
	"time"
)

var Database *gorm.DB

func Connect() error {
	var err error

	var DatabaseUri string = os.Getenv("APP_DB_USER") + ":" + os.Getenv("APP_DB_PASS") + "@" +
		"tcp(" + os.Getenv("APP_DB_HOST") + ":3306)/" + os.Getenv("APP_DB_NAME") +
		"?charset=utf8mb4&parseTime=True&loc=Local"

	logLevel := logger.Silent
	if os.Getenv("APP_DEBUG") == "1" {
		logLevel = logger.Error
	}

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second, // Slow SQL threshold
			LogLevel:                  logLevel,    // Log level
			IgnoreRecordNotFoundError: true,        // Ignore ErrRecordNotFound error for logger
			Colorful:                  false,       // Disable color
		},
	)

	Database, err = gorm.Open(mysql.Open(DatabaseUri), &gorm.Config{
		Logger:                 newLogger,
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})

	if err != nil {
		panic(err)
	}

	sqlDB, err := Database.DB()
	if err != nil {
		panic(err)
	}

	sqlDB.SetMaxIdleConns(100)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Minute * 5)

	AutoMigrateAndSeed()

	return nil
}
