package main

import (
	"fmt"
	"transferix/internal/client"
)

func main() {
	err := client.SendPacket("127.0.0.1:8080")
	if err != nil {
		fmt.Println(err)
	}
}
