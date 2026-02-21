package calendar

import "fmt"

func getAllEventsForUser(userId int) EventResponse {
	fmt.Printf("GetAllEventForUser called for user %v!\n", userId)
	return EventResponse{}
}

func getEventById(eventId int) Event {
	fmt.Printf("GetEventsById called for %v\n", eventId)
	return Event{}
}
