package router

import (
	calendar "gamecalendar/internal/events"

	"github.com/gin-gonic/gin"
)

func RegisterServer() {
	router := gin.Default()
	calendar.RegisterRoutes(router)
	router.Run()
}
