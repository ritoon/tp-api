package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ritoon/tp-api/data"
	store "github.com/ritoon/tp-api/db"
	"github.com/ritoon/tp-api/db/sqlite"
	"github.com/ritoon/tp-api/handler"
	"github.com/ritoon/tp-api/pkg/jwt"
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
	handler := handler.NewHandler(db)

	router.POST("/login", handler.Login)

	router.GET("/movies/:id", jwt.Validate("AllYourBase"), handler.GetMovieByID)

	router.GET("/pong", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "ping",
		})
	})
	router.GET("/favicon.ico", func(c *gin.Context) {
		// c.JSON(http.StatusOK, gin.H{
		// 	"message": "pong",
		// })
	})

	router.Run(":8081")
}
