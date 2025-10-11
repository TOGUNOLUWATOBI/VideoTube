package database
 
import (
	"log"
 
	"auth/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)
 
// Init initializes the database connection and runs migrations.
func Init(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
 
	log.Println("Running database migrations...")
	db.AutoMigrate(&models.User{})
 
	return db, nil
}

