package mcts

import (
	"bytes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"sort"

	"xiloe.fr/paserver/internal/utils"
)

type Packet struct {
	Size         uint16            `json:"size"`
	Encrypted    uint16            `json:"encrypted"`
	FunctionHash uint32            `json:"-"`
	FunctionName string            `json:"function_name"`
	EntryCount   uint16            `json:"entry_count"`
	Data         []byte            `json:"-"`
	Entries      map[string]*Entry `json:"entries,omitempty"`
}

var Key = [32]byte{}
var IV = [8]byte{}
var Enc cipher.Stream
var Dec cipher.Stream

func (p *Packet) Encrypt() {
	Enc.XORKeyStream(p.Data, p.Data)
	//fmt.Println("Encrypted packet:", hex.EncodeToString(p.Data))
}

func (p *Packet) Decrypt() {
	Dec.XORKeyStream(p.Data, p.Data)
	fmt.Println("Decrypted packet:", hex.EncodeToString(p.Data))
}

func (p *Packet) Send(conn net.Conn) error {
	// If packetSize is > 0x7FE send multiple packets
	packetCount := float64(p.Size) / float64(0x7FE)
	for i := 0; i < int(packetCount)+1; i++ {
		if p.Encrypted == 0x0001 {
			p.Encrypt()
		}

		if p.Size > 0x7FE {
			p.Size -= 0x7FE
			p.Data = p.Data[0x7FE:]
		}

		// TODO: account for 0x0801 packet type
		packetSize := make([]byte, 2)
		binary.LittleEndian.PutUint16(packetSize, p.Size)
		p.Data = append([]byte{packetSize[0], packetSize[1], 0x00, byte(p.Encrypted)}, p.Data...)

		if _, err := conn.Write(p.Data); err != nil {
			return fmt.Errorf("failed to send packet: %w", err)
		}

		fmt.Println("Sent packet:", p.Size)
	}

	return nil
}

func (p *Packet) Unmarshal() error {
	if len(p.Data) < 5 {
		return errors.New("packet data is too short")
	}

	reader := bytes.NewReader(p.Data)
	zeroByte := make([]byte, 1)
	if err := binary.Read(reader, binary.LittleEndian, &zeroByte); err == nil {
		if zeroByte[0] != 0x00 {
			return fmt.Errorf("zero byte is not 0x00: 0x%X", zeroByte[0])
		}
	}

	// Get the function hash
	if err := binary.Read(reader, binary.LittleEndian, &p.FunctionHash); err != nil {
		return fmt.Errorf("failed to read function hash: %w", err)
	}
	p.FunctionName = Functions[p.FunctionHash]
	if p.FunctionName == "" {
		return fmt.Errorf("unknown function hash: 0x%X", p.FunctionHash)
	}

	// Get the field count
	if err := binary.Read(reader, binary.LittleEndian, &p.EntryCount); err != nil {
		return fmt.Errorf("failed to read field count: %w", err)
	}

	i := 0
	p.Entries = map[string]*Entry{}
	for i < int(p.EntryCount) {
		entries, err := UnmarshalEntry(reader)
		if err != nil {
			return err
		}

		for key, entry := range entries {
			p.Entries[key] = entry
		}
		i += len(entries)
	}

	return nil
}

func (p *Packet) Marshal() ([]byte, error) {
	if p.FunctionName == "" {
		return nil, errors.New("function name is empty")
	}

	var keys []string
	for k := range p.Entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	buf := new(bytes.Buffer)
	buf.WriteByte(0x00) // Add the first byte

	// Write the function hash
	p.FunctionHash = utils.FNV1_32(p.FunctionName)
	if err := binary.Write(buf, binary.LittleEndian, p.FunctionHash); err != nil {
		return nil, fmt.Errorf("failed to write function hash: %w", err)
	}

	// Write the entry count
	p.EntryCount = uint16(len(p.Entries))
	if err := binary.Write(buf, binary.LittleEndian, p.EntryCount); err != nil {
		return nil, fmt.Errorf("failed to write entry count: %w", err)
	}

	// calculate the bytesize of each entry
	calcEntriesByteSize(p.Entries)

	// Write the entries
	for _, k := range keys {
		entry := p.Entries[k]
		if !isGroupable(entry.Type) {
			if err := entry.Marshal(k, buf); err != nil {
				return nil, err
			}
		}
	}

	// Write the groups
	groups := GroupByByteSize(p.Entries)
	for _, group := range groups {
		if err := group.Marshal(buf); err != nil {
			return nil, err
		}
	}

	p.Size = uint16(len(buf.Bytes()))
	return buf.Bytes(), nil
}

func calcEntriesByteSize(entries map[string]*Entry) {
	for _, entry := range entries {
		switch entry.Value.(type) {
		case []byte:
			entry.ByteSize = len(entry.Value.([]byte))
		default:
			if isGroupable(entry.Type) {
				if entry.Value != nil {
					entry.ByteSize = calculateByteSize(entry.Value)
				}
			} else if entry.Type == DataSet {
				for _, row := range entry.DataSet.Rows {
					for _, entry := range row.Entries {
						if entry.Value != nil {
							entry.ByteSize = calculateByteSize(entry.Value)
						}
					}
				}
			}
		}
	}
}
