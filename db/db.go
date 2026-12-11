package db

import "github.com/ritoon/tp-api/models"

type DB interface {
	DBMovie
	// DBUser
}

type DBMovie interface {
	// CURD Movies
	CreateMovie(movie *models.Movie) error
	GetMovie(id int) (*models.Movie, error)
	UpdateMovie(id int, movie map[string]any) error
	DeleteMovie(id int) error
}

type DBUser interface {
	// CURD Users
	CreateUser(user *models.User) error
	GetUser(id int) (*models.User, error)
	UpdateUser(id int, user map[string]any) error
	DeleteUser(id int) error
}
