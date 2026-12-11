package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ritoon/tp-api/db"
	"github.com/ritoon/tp-api/pkg/jwt"
)

type Handler struct {
	DB db.DB
}

func New(db db.DB, router *gin.Engine, secret string) {
	initRoutes(&Handler{DB: db}, router, secret)
}

func initRoutes(h *Handler, router *gin.Engine, secret string) {
	router.POST("/login", h.Login)

	router.GET("/movies/:id", jwt.Validate(secret), h.GetMovieByID)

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
}
