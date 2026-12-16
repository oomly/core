package v1

import (
	"grow-together/internal/db"

	"github.com/labstack/echo/v4"
)

type Router struct {
	db *db.DB
}

func NewRouter(database *db.DB) *Router {
	return &Router{db: database}
}

func (r *Router) Register(group *echo.Group) {
	group.POST("/echo", echoHandler)

	if r.db != nil {
		group.POST("/users", r.createUser)
		group.GET("/users/:id", r.getUser)
		group.PUT("/users/:id", r.updateUser)
		group.DELETE("/users/:id", r.deleteUser)
	}
}
