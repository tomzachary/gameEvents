package main

import (
	"fmt"
	"gamecalendar/internal/router"
)

func main() {
	fmt.Println("Starting Service!!!")
	router.RegisterServer()
}
