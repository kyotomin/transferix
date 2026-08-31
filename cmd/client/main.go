package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"transferix/internal/client"
)

func main() {

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		text, err := reader.ReadString('\n')
		if err != nil {
			slog.Info("Failed to read input: %v", err)
			continue
		}

		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}

		if text == "exit" {
			slog.Info("Terminating...")
			break
		}

		err = client.SendPacket("127.0.0.1:8080", []byte(text))
		if err != nil {
			fmt.Println(err)
		}
	}
}
