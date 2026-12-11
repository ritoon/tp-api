package sqlite

import (
	"log"

	"gorm.io/gorm"

	"github.com/glebarez/sqlite"
	"github.com/ritoon/tp-api/models"
)

type DBSqlite struct {
	conn *gorm.DB
}

func New(fileName string) (*DBSqlite, error) {
	conn, err := gorm.Open(sqlite.Open(fileName), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = conn.AutoMigrate(&models.Movie{})
	if err != nil {
		log.Println("AutoMigrate failed:", err)
		return nil, err
	}

	return &DBSqlite{conn: conn}, nil
}

// CreateMovie creates a new movie record in the database.
// it implements the DB interface for SQLite.
func (db *DBSqlite) CreateMovie(movie *models.Movie) error {
	return db.conn.Create(movie).Error
}

func (db *DBSqlite) GetMovie(id int) (*models.Movie, error) {
	var movie models.Movie
	if err := db.conn.First(&movie, id).Error; err != nil {
		return nil, err
	}
	return &movie, nil
}

func (db *DBSqlite) UpdateMovie(id int, movie map[string]any) error {
	return db.conn.Model(&models.Movie{}).Where("id = ?", id).Updates(movie).Error
}

func (db *DBSqlite) DeleteMovie(id int) error {
	return db.conn.Delete(&models.Movie{}, id).Error
}
