package calendar

import "time"

type EventResponse struct {
	Id     int     `json:"id"`
	UserId int     `json:"userId"`
	Events []Event `json:"events"`
}

type Event struct {
	Id             int       `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Time           time.Time `json:"timeStamp"`
	Users          []int     `json:"users"`
	IsDeleted      bool      `json:"isDeleted"`
	CreatedAt      time.Time `json:"createdAt"`
	LastModifiedAt time.Time `json:"lastModifiedAt"`
}
