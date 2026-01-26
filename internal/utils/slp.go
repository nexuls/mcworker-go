package utils

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"time"
)

// SLPResponse represents the response from a Server List Ping.
type SLPResponse struct {
	Version       string
	MOTD          string
	OnlinePlayers int
	MaxPlayers    int
	Players       []SLPPlayer
}

// SLPPlayer represents a player in the SLP response.
type SLPPlayer struct {
	UUID string
	Name string
}

// slpJSONResponse is the internal JSON structure from SLP.
type slpJSONResponse struct {
	Version struct {
		Name     string `json:"name"`
		Protocol int    `json:"protocol"`
	} `json:"version"`
	Players struct {
		Max    int `json:"max"`
		Online int `json:"online"`
		Sample []struct {
			Name string `json:"name"`
			ID   string `json:"id"`
		} `json:"sample"`
	} `json:"players"`
	Description interface{} `json:"description"`
}

// ServerListPing performs a Minecraft Server List Ping on localhost.
func ServerListPing(port int) (*SLPResponse, error) {
	return ServerListPingAddr(fmt.Sprintf("127.0.0.1:%d", port))
}

// ServerListPingAddr performs a Minecraft Server List Ping on the given address.
func ServerListPingAddr(addr string) (*SLPResponse, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(10 * time.Second))

	// Send handshake packet
	if err := sendHandshake(conn, addr); err != nil {
		return nil, fmt.Errorf("handshake failed: %w", err)
	}

	// Send status request
	if err := sendStatusRequest(conn); err != nil {
		return nil, fmt.Errorf("status request failed: %w", err)
	}

	// Read response
	response, err := readStatusResponse(conn)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return response, nil
}

func sendHandshake(conn net.Conn, addr string) error {
	host, _, _ := net.SplitHostPort(addr)

	// Build handshake packet
	data := []byte{0x00}                     // Packet ID
	data = append(data, encodeVarInt(-1)...) // Protocol version (-1 for unknown)
	data = append(data, encodeString(host)...)
	data = append(data, 0x63, 0xDD) // Port placeholder (25565)
	data = append(data, 0x01)       // Next state: Status

	// Send with length prefix
	return sendPacket(conn, data)
}

func sendStatusRequest(conn net.Conn) error {
	return sendPacket(conn, []byte{0x00}) // Packet ID 0x00 for status request
}

func readStatusResponse(conn net.Conn) (*SLPResponse, error) {
	// Read packet length
	packetLen, err := readVarInt(conn)
	if err != nil {
		return nil, err
	}
	if packetLen < 1 || packetLen > 65535 {
		return nil, fmt.Errorf("invalid packet length: %d", packetLen)
	}

	// Read packet ID
	packetID, err := readVarInt(conn)
	if err != nil {
		return nil, err
	}
	if packetID != 0x00 {
		return nil, fmt.Errorf("unexpected packet ID: %d", packetID)
	}

	// Read JSON string length
	jsonLen, err := readVarInt(conn)
	if err != nil {
		return nil, err
	}
	if jsonLen < 1 || jsonLen > 65535 {
		return nil, fmt.Errorf("invalid JSON length: %d", jsonLen)
	}

	// Read JSON data
	jsonData := make([]byte, jsonLen)
	if _, err := conn.Read(jsonData); err != nil {
		return nil, err
	}

	// Parse JSON
	var resp slpJSONResponse
	if err := json.Unmarshal(jsonData, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Convert to our response format
	result := &SLPResponse{
		Version:       resp.Version.Name,
		OnlinePlayers: resp.Players.Online,
		MaxPlayers:    resp.Players.Max,
	}

	// Parse MOTD (can be string or object)
	switch motd := resp.Description.(type) {
	case string:
		result.MOTD = motd
	case map[string]interface{}:
		if text, ok := motd["text"].(string); ok {
			result.MOTD = text
		}
	}

	// Parse player sample
	for _, p := range resp.Players.Sample {
		result.Players = append(result.Players, SLPPlayer{
			UUID: p.ID,
			Name: p.Name,
		})
	}

	return result, nil
}

func sendPacket(conn net.Conn, data []byte) error {
	length := encodeVarInt(len(data))
	packet := append(length, data...)
	_, err := conn.Write(packet)
	return err
}

func encodeVarInt(value int) []byte {
	var buf []byte
	for {
		b := byte(value & 0x7F)
		value >>= 7
		if value != 0 {
			b |= 0x80
		}
		buf = append(buf, b)
		if value == 0 {
			break
		}
	}
	return buf
}

func encodeString(s string) []byte {
	return append(encodeVarInt(len(s)), []byte(s)...)
}

func readVarInt(conn net.Conn) (int, error) {
	var result int
	var shift uint
	buf := make([]byte, 1)

	for {
		if _, err := conn.Read(buf); err != nil {
			return 0, err
		}
		b := buf[0]
		result |= int(b&0x7F) << shift
		if (b & 0x80) == 0 {
			break
		}
		shift += 7
		if shift >= 35 {
			return 0, fmt.Errorf("VarInt too big")
		}
	}

	return result, nil
}

// Helper for reading big-endian values (used by NBT)
func readBEInt16(data []byte) int16 {
	return int16(binary.BigEndian.Uint16(data))
}

func readBEInt32(data []byte) int32 {
	return int32(binary.BigEndian.Uint32(data))
}

func readBEInt64(data []byte) int64 {
	return int64(binary.BigEndian.Uint64(data))
}

func readBEFloat32(data []byte) float32 {
	bits := binary.BigEndian.Uint32(data)
	return math.Float32frombits(bits)
}

func readBEFloat64(data []byte) float64 {
	bits := binary.BigEndian.Uint64(data)
	return math.Float64frombits(bits)
}
