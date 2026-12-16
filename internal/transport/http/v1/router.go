package v1

import (
	"oomly/internal/usecase/users"

	"github.com/labstack/echo/v4"
)

type Router struct {
	users *users.UseCase
}

func NewRouter(userUseCase *users.UseCase) *Router {
	return &Router{users: userUseCase}
}

func (r *Router) Register(group *echo.Group) {
	group.POST("/echo", echoHandler)

	if r.users != nil {
		group.POST("/users", r.createUser)
		group.GET("/users/:id", r.getUser)
		group.PUT("/users/:id", r.updateUser)
		group.DELETE("/users/:id", r.deleteUser)
	}
}
