package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) GetMovieByID(ctx *gin.Context) {
	log.Println(ctx.Get("claims"))

	id, err := strconv.Atoi(ctx.Param("id"))
	fmt.Println("ID:", id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid movie ID",
		})
		return
	}
	movie, err := handler.DB.GetMovie(id)
	if err != nil {
		fmt.Println("Error fetching movie:", err)
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Movie not found",
		})
		return
	}
	ctx.JSON(http.StatusOK, movie)
}
