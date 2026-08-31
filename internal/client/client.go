package client

import (
	"encoding/hex"
	"log/slog"
	"net"
	"os"
	"transferix/internal/crypto"
	"transferix/internal/errors"
	"transferix/internal/proto"

	"github.com/joho/godotenv"
)

func SendPacket(serverAddrString string, data []byte) error {
	if err := godotenv.Load(".env"); err != nil {
		slog.Warn("No .env file found, using environment variables", "error", err)
	}

	keyRaw := os.Getenv("SECRET_KEY")
	key, err := hex.DecodeString(keyRaw)
	if err != nil || len(key) != 32 {
		return errors.ErrInvalidKey
	}

	serverAddr, err := net.ResolveUDPAddr("udp", serverAddrString)
	if err != nil {
		return err
	}

	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	header := &proto.Header{
		Version: 0x01,
		Type:    0x01,
	}

	headerBytes, err := header.Marshal()
	if err != nil {
		return err
	}

	payload, err := crypto.Encrypt(key, header.Nonce, data)
	if err != nil {
		return err
	}

	packet := append(headerBytes, payload...)

	_, err = conn.Write(packet)
	if err != nil {
		return err
	}

	slog.Info("Packet sent succesfully", "To", serverAddrString)
	return nil
}
