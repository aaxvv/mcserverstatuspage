package remotesystem

import (
	"bytes"
	"log"
	"net"
	"os/exec"
	"runtime"
)

type System struct {
	Host string
	Mac  string
}

// Pings the server IP to determine if it is online
func IsUp(s System) (bool, error) {
	return pingIsUp(s.Host)
}

// Attempts to start the server by sending a Wake-On-LAN packet to it's MAC address
func Wake(s System) error {
	return sendMagicPacket(s.Mac)
}

func sendMagicPacket(targetMac string) error {
	// get a udp broadcast connection
	conn, err := net.Dial("udp", "255.255.255.255:9")

	if err != nil {
		return err
	}
	defer conn.Close()

	// write FF bytes
	buf := make([]byte, 0, 6+(16*6))
	buffer := bytes.NewBuffer(buf)

	for range 6 {
		buffer.WriteByte(0xFF)
	}

	// write MAC
	mac, err := net.ParseMAC(targetMac)
	if err != nil {
		return err
	}

	for range 16 {
		buffer.Write(mac)
	}

	// send
	_, err = conn.Write(buffer.Bytes())
	if err != nil {
		return err
	}

	return nil
}

func pingIsUp(targetIp string) (bool, error) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("ping", "-c", "1", "-W", "1", targetIp)
	case "windows":
		cmd = exec.Command("ping", "-n", "1", "-w", "1", targetIp)
	default:
		log.Fatalf("Operating system not supported: %s", runtime.GOOS)
	}

	cmd.Stdout = nil
	err := cmd.Run()

	if err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return false, nil
		} else {
			return false, err
		}
	} else {
		return true, nil
	}
}
