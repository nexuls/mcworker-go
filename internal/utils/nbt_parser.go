package utils

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// NBTPlayerData represents parsed player data from an NBT file.
type NBTPlayerData struct {
	UUID       string
	Name       string // May be empty if not stored in NBT
	GameMode   int
	LastPlayed time.Time
	PosX       float64
	PosY       float64
	PosZ       float64
	Health     float32
	FoodLevel  int
	XPLevel    int
}

// ReadAllPlayerData reads all player data files from a directory.
func ReadAllPlayerData(playerDataDir string) ([]NBTPlayerData, error) {
	var players []NBTPlayerData

	entries, err := os.ReadDir(playerDataDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read playerdata directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".dat") {
			continue
		}

		filePath := filepath.Join(playerDataDir, entry.Name())
		player, err := ReadPlayerData(filePath)
		if err != nil {
			// Skip files that can't be parsed
			continue
		}

		// Extract UUID from filename (format: UUID.dat)
		uuid := strings.TrimSuffix(entry.Name(), ".dat")
		player.UUID = uuid

		players = append(players, *player)
	}

	return players, nil
}

// ReadPlayerData reads and parses a single player NBT data file.
func ReadPlayerData(filePath string) (*NBTPlayerData, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Player data files are gzip compressed
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer reader.Close()

	uncompressed, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to decompress: %w", err)
	}

	return parsePlayerNBT(uncompressed)
}

// parsePlayerNBT parses the NBT data and extracts player information.
func parsePlayerNBT(data []byte) (*NBTPlayerData, error) {
	player := &NBTPlayerData{}

	if len(data) < 3 {
		return nil, fmt.Errorf("data too short")
	}

	// NBT starts with a TAG_Compound (0x0A)
	if data[0] != 0x0A {
		return nil, fmt.Errorf("expected TAG_Compound, got %x", data[0])
	}

	// Skip the root compound name
	nameLen := binary.BigEndian.Uint16(data[1:3])
	offset := 3 + int(nameLen)

	// Parse the compound contents
	offset, err := parseCompound(data, offset, player)
	if err != nil {
		return nil, err
	}

	return player, nil
}

// parseCompound parses a compound tag and extracts relevant player data.
func parseCompound(data []byte, offset int, player *NBTPlayerData) (int, error) {
	for offset < len(data) {
		if offset >= len(data) {
			return offset, nil
		}

		tagType := data[offset]
		offset++

		// TAG_End
		if tagType == 0x00 {
			return offset, nil
		}

		// Read tag name
		if offset+2 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		nameLen := binary.BigEndian.Uint16(data[offset : offset+2])
		offset += 2

		if offset+int(nameLen) > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		name := string(data[offset : offset+int(nameLen)])
		offset += int(nameLen)

		// Parse the value based on tag type
		var err error
		offset, err = parseTag(data, offset, tagType, name, player)
		if err != nil {
			return offset, err
		}
	}

	return offset, nil
}

// parseTag parses a single NBT tag.
func parseTag(data []byte, offset int, tagType byte, name string, player *NBTPlayerData) (int, error) {
	switch tagType {
	case 0x01: // TAG_Byte
		if offset >= len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		offset++

	case 0x02: // TAG_Short
		if offset+2 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		offset += 2

	case 0x03: // TAG_Int
		if offset+4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		value := int32(binary.BigEndian.Uint32(data[offset : offset+4]))
		offset += 4

		switch name {
		case "playerGameType":
			player.GameMode = int(value)
		case "foodLevel":
			player.FoodLevel = int(value)
		case "XpLevel":
			player.XPLevel = int(value)
		}

	case 0x04: // TAG_Long
		if offset+8 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		value := int64(binary.BigEndian.Uint64(data[offset : offset+8]))
		offset += 8

		if name == "lastPlayed" || name == "LastPlayed" {
			// Convert milliseconds to time
			player.LastPlayed = time.UnixMilli(value)
		}

	case 0x05: // TAG_Float
		if offset+4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		bits := binary.BigEndian.Uint32(data[offset : offset+4])
		value := math.Float32frombits(bits)
		offset += 4

		if name == "Health" {
			player.Health = value
		}

	case 0x06: // TAG_Double
		if offset+8 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		bits := binary.BigEndian.Uint64(data[offset : offset+8])
		value := math.Float64frombits(bits)
		offset += 8

		// Note: Position is typically in a list, but some versions store it directly
		switch name {
		case "PosX":
			player.PosX = value
		case "PosY":
			player.PosY = value
		case "PosZ":
			player.PosZ = value
		}

	case 0x07: // TAG_Byte_Array
		if offset+4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		length := int32(binary.BigEndian.Uint32(data[offset : offset+4]))
		offset += 4
		if offset+int(length) > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		offset += int(length)

	case 0x08: // TAG_String
		if offset+2 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		strLen := binary.BigEndian.Uint16(data[offset : offset+2])
		offset += 2
		if offset+int(strLen) > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		offset += int(strLen)

	case 0x09: // TAG_List
		if offset+5 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		listType := data[offset]
		offset++
		listLen := int32(binary.BigEndian.Uint32(data[offset : offset+4]))
		offset += 4

		// Handle Pos list (contains 3 doubles: x, y, z)
		if name == "Pos" && listType == 0x06 && listLen == 3 {
			if offset+24 > len(data) {
				return offset, fmt.Errorf("unexpected end of data")
			}
			player.PosX = math.Float64frombits(binary.BigEndian.Uint64(data[offset : offset+8]))
			player.PosY = math.Float64frombits(binary.BigEndian.Uint64(data[offset+8 : offset+16]))
			player.PosZ = math.Float64frombits(binary.BigEndian.Uint64(data[offset+16 : offset+24]))
			offset += 24
		} else {
			// Skip other lists
			for i := int32(0); i < listLen; i++ {
				var err error
				offset, err = skipTag(data, offset, listType)
				if err != nil {
					return offset, err
				}
			}
		}

	case 0x0A: // TAG_Compound
		return parseCompound(data, offset, player)

	case 0x0B: // TAG_Int_Array
		if offset+4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		length := int32(binary.BigEndian.Uint32(data[offset : offset+4]))
		offset += 4
		if offset+int(length)*4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		offset += int(length) * 4

	case 0x0C: // TAG_Long_Array
		if offset+4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		length := int32(binary.BigEndian.Uint32(data[offset : offset+4]))
		offset += 4
		if offset+int(length)*8 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		offset += int(length) * 8
	}

	return offset, nil
}

// skipTag skips over a tag value without parsing it.
func skipTag(data []byte, offset int, tagType byte) (int, error) {
	switch tagType {
	case 0x01: // TAG_Byte
		return offset + 1, nil
	case 0x02: // TAG_Short
		return offset + 2, nil
	case 0x03: // TAG_Int
		return offset + 4, nil
	case 0x04: // TAG_Long
		return offset + 8, nil
	case 0x05: // TAG_Float
		return offset + 4, nil
	case 0x06: // TAG_Double
		return offset + 8, nil
	case 0x07: // TAG_Byte_Array
		if offset+4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		length := int32(binary.BigEndian.Uint32(data[offset : offset+4]))
		return offset + 4 + int(length), nil
	case 0x08: // TAG_String
		if offset+2 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		strLen := binary.BigEndian.Uint16(data[offset : offset+2])
		return offset + 2 + int(strLen), nil
	case 0x09: // TAG_List
		if offset+5 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		listType := data[offset]
		listLen := int32(binary.BigEndian.Uint32(data[offset+1 : offset+5]))
		offset += 5
		for i := int32(0); i < listLen; i++ {
			var err error
			offset, err = skipTag(data, offset, listType)
			if err != nil {
				return offset, err
			}
		}
		return offset, nil
	case 0x0A: // TAG_Compound
		for {
			if offset >= len(data) {
				return offset, fmt.Errorf("unexpected end of data")
			}
			subTagType := data[offset]
			offset++
			if subTagType == 0x00 {
				return offset, nil
			}
			if offset+2 > len(data) {
				return offset, fmt.Errorf("unexpected end of data")
			}
			nameLen := binary.BigEndian.Uint16(data[offset : offset+2])
			offset += 2 + int(nameLen)
			var err error
			offset, err = skipTag(data, offset, subTagType)
			if err != nil {
				return offset, err
			}
		}
	case 0x0B: // TAG_Int_Array
		if offset+4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		length := int32(binary.BigEndian.Uint32(data[offset : offset+4]))
		return offset + 4 + int(length)*4, nil
	case 0x0C: // TAG_Long_Array
		if offset+4 > len(data) {
			return offset, fmt.Errorf("unexpected end of data")
		}
		length := int32(binary.BigEndian.Uint32(data[offset : offset+4]))
		return offset + 4 + int(length)*8, nil
	}
	return offset, nil
}
