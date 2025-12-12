package wol

import (
	"fmt"
	"net"

	"github.com/sabhiram/go-wol/wol"
)

// SendMagicPacket sends a Wake-on-LAN magic packet to the specified MAC address
func SendMagicPacket(macAddress string) error {
	// Parse MAC address
	mac, err := net.ParseMAC(macAddress)
	if err != nil {
		return fmt.Errorf("invalid MAC address: %w", err)
	}

	// Create magic packet
	mp, err := wol.New(mac.String())
	if err != nil {
		return fmt.Errorf("failed to create magic packet: %w", err)
	}

	// Get broadcast address (255.255.255.255:9)
	// Port 9 is the standard Wake-on-LAN port
	broadcastAddr := "255.255.255.255:9"

	// Send the packet
	bytes, err := mp.Marshal()
	if err != nil {
		return fmt.Errorf("failed to marshal magic packet: %w", err)
	}

	// Create UDP connection
	addr, err := net.ResolveUDPAddr("udp", broadcastAddr)
	if err != nil {
		return fmt.Errorf("failed to resolve broadcast address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return fmt.Errorf("failed to create UDP connection: %w", err)
	}
	defer conn.Close()

	// Send packet
	_, err = conn.Write(bytes)
	if err != nil {
		return fmt.Errorf("failed to send magic packet: %w", err)
	}

	return nil
}
