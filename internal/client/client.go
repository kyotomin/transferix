package client

import (
	"log/slog"
	"net"
	"transferix/internal/proto"
)

func SendPacket(serverAddrString string) error {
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

	payload := []byte("Test payload")
	packet := append(headerBytes, payload...)

	_, err = conn.Write(packet)
	if err != nil {
		return err
	}

	slog.Info("Packet sent succesfully", "To", serverAddrString)
	return nil
}
