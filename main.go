package main

import (
	"fileupload/routes"
	"fmt"
)

func main() {
	fmt.Println("Server running on http://localhost:8080")
	routes.RegisterRoutes()
}
