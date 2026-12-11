package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/ritoon/tp-api/config"
	"github.com/ritoon/tp-api/data"
	store "github.com/ritoon/tp-api/db"
	"github.com/ritoon/tp-api/db/sqlite"
	"github.com/ritoon/tp-api/handler"
)

//var Movies map[int]models.Movie = make(map[int]models.Movie)

const (
	MovieCSVPath = "./data/movies.csv"
	DBName       = "movies.db"
)

var db store.DB

func init() {

	var err error

	db, err = sqlite.New(DBName)
	if err != nil {
		panic(err)
	}

	// lire le csv et remplir la base
	movies, err := data.ParseMovie(MovieCSVPath)
	if err != nil {
		log.Fatalf("parsing du CSV: %v", err)
	}
	for i := range movies {
		if err := db.CreateMovie(&movies[i]); err != nil {
			log.Printf("insertion du film %d: %v", movies[i].ID, err)
		}
	}

}

func main() {
	router := gin.Default()
	config, err := config.Load()
	if err != nil {
		log.Fatalf("unable to load config: %v", err)
	}

	handler.New(db, router, config.JWTSecret)
	router.Run(":" + config.Port)
}
