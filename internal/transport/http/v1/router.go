package v1

import (
	"oomly/internal/usecase/calendars"
	"oomly/internal/usecase/users"

	"github.com/labstack/echo/v4"
)

type Router struct {
	calendars *calendars.UseCase
	users     *users.UseCase
}

func NewRouter(userUseCase *users.UseCase, calendarUseCase *calendars.UseCase) *Router {
	return &Router{users: userUseCase, calendars: calendarUseCase}
}

func (r *Router) Register(group *echo.Group) {
	group.POST("/echo", echoHandler)

	if r.calendars != nil {
		group.POST("/meetings", r.bookMeeting)
		group.GET("/users/:id/calendar", r.listMeetings)
	}

	if r.users != nil {
		group.POST("/users", r.createUser)
		group.GET("/users/:id", r.getUser)
		group.PUT("/users/:id", r.updateUser)
		group.DELETE("/users/:id", r.deleteUser)
	}
}
