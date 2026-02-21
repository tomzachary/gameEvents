package calendar

import (
	"fmt"
	"net/http"

	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {

	v1 := router.Group("/api/v1/events/")
	{
		v1.GET("/:eventId", handleGetEventById)
		v1.GET("/user/:userId", handleGetEventsByUserId)
		v1.POST("/:eventId")
	}
}

func handleGetEventById(c *gin.Context) {
	eventId, found := c.Params.Get("eventId")
	if !found {
		c.String(http.StatusNotFound, "Event Not found")
	}
	if eventNum, err := strconv.Atoi(eventId); err != nil {
		fmt.Println("Error when converting event id: %w", err)
		c.String(http.StatusBadRequest, "Invalid Event ID")
	} else {
		c.IndentedJSON(http.StatusOK, getEventById(eventNum))
	}
}

func handleGetEventsByUserId(c *gin.Context) {
	userId, found := c.Params.Get("userId")
	if !found {
		c.String(http.StatusNotFound, "User not found")
	}
	if userNum, err := strconv.Atoi(userId); err != nil {
		fmt.Println("Error when converting user ID: %w", err)

		c.String(http.StatusBadRequest, "Invalid User ID")
	} else {
		c.IndentedJSON(http.StatusOK, getAllEventsForUser(int(userNum)))
	}
}
