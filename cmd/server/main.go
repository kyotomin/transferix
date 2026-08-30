package main

import (
	"fmt"
	"transferix/internal/server"
)

func main() {
	err := server.MaintainUDPConnection("127.0.0.1:8080")
	if err != nil {
		fmt.Println(err)
	}
}
