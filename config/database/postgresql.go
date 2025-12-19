package database

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func PostgresConnection(dbHost, dbUser, dbPassword, dbName, dbPort string) (*gorm.DB, error) {
    dsn := fmt.Sprintf(
        "host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
        dbHost, dbUser, dbPassword, dbName, dbPort,
    )

    return gorm.Open(postgres.Open(dsn), &gorm.Config{
        NowFunc: func() time.Time {
            return time.Now().Local()
        },
    })
}