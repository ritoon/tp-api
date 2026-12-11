package handler

import (
	"github.com/ritoon/tp-api/db"
)

type Handler struct {
	DB db.DB
}

func NewHandler(db db.DB) *Handler {
	return &Handler{DB: db}
}
