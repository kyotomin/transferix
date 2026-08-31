package server

import (
	"encoding/hex"
	"log/slog"
	"net"
	"os"
	"transferix/internal/crypto"
	"transferix/internal/proto"

	"github.com/joho/godotenv"
)

func MaintainUDPConnection(addrString string) error {
	addr, err := net.ResolveUDPAddr("udp", addrString)
	if err != nil {
		return err
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	slog.Info("UDP server started and listening on", "Address", addrString)

	buf := make([]byte, 1500)
	for {
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			slog.Info("Unable to read from UDP", "Remote", remoteAddr)
			continue
		}

		go handlePacket(remoteAddr, buf[:n])
	}
}

func handlePacket(remoteAddr *net.UDPAddr, data []byte) {
	if len(data) < 26 {
		slog.Info(
			"Received packet is too short",
			"Remote", remoteAddr,
			"Received bytes", len(data))
		return
	}

	headerBytes := data[:26]
	payload := data[26:]

	header, err := proto.Unmarshal(headerBytes)
	if err != nil {
		slog.Error(
			"unable to unmarshal header",
			"error", err,
		)
		return
	}

	_ = godotenv.Load(".env")
	rawKey := os.Getenv("SECRET_KEY")
	key, _ := hex.DecodeString(rawKey)

	plaintext, err := crypto.Decrypt(key, header.Nonce, payload)
	if err != nil {
		slog.Error("Decryption failed (bad key or corrupted packet)", "error", err)
		return
	}

	slog.Info(
		"Received packet",
		"From", remoteAddr,
		"Version", header.Version,
		"Type", header.Type,
		"PayloadLen", len(payload),
		"Message", plaintext,
	)
}
