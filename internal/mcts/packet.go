package mcts

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"sort"
)

type Packet struct {
	Size         uint16            `json:"size"`
	FunctionId   uint16            `json:"-"`
	FunctionName string            `json:"function_name"`
	EntryCount   uint16            `json:"entry_count"`
	Data         []byte            `json:"-"`
	Entries      map[string]*Entry `json:"entries,omitempty"`
}

func (p *Packet) Send(conn net.Conn) error {
	// TODO: check this
	/*	if p.Size >= 0x7FE {
		totalBytesSent := 0
		buf := bytes.NewBuffer(make([]byte, 0, 0x5B4))
		for p.Size > 0 {
			buf.Reset()

			for buf.Available() > 0 && p.Size > 0 {
				var chunkSize int
				if totalBytesSent%0x7FE == 0 {
					packetHeader := []byte{0x00, 0x00}

					if p.Size >= 0x7FE {
						chunkSize = buf.Available()
					} else {
						chunkSize = min(int(p.Size), buf.Available())
						packetSize := make([]byte, 2)
						binary.LittleEndian.PutUint16(packetSize, uint16(p.Size))
						packetHeader = []byte{packetSize[0], packetSize[1]}
					}

					buf.Write(packetHeader)

				} else {
					remainder := totalBytesSent % 0x7FE
					chunkSize = 0x7FE - remainder
					chunkSize = min(int(chunkSize), int(buf.Available()))
					if p.Size < 0x7FE {
						chunkSize = min(int(p.Size), chunkSize)
					}
				}

				buf.Write(p.Data[:chunkSize])
				p.Data = p.Data[chunkSize:]
				p.Size -= uint16(chunkSize)

				if totalBytesSent%0x7FE == 0 {
					chunkSize += 4
					totalBytesSent += chunkSize - 4
				} else {
					totalBytesSent += chunkSize
				}
			}

			if _, err := conn.Write(buf.Bytes()); err != nil {
				return fmt.Errorf("failed to send packet: %w", err)
			}
			//fmt.Println("Sent packet:", len(buf.Bytes()))
		}

		return nil
	}*/

	// Smaller packets handling
	packetSize := make([]byte, 2)
	binary.LittleEndian.PutUint16(packetSize, uint16(p.Size))
	packetHeader := []byte{packetSize[0], packetSize[1]}
	p.Data = append(packetHeader, p.Data...)

	if _, err := conn.Write(p.Data); err != nil {
		return fmt.Errorf("failed to send packet: %w", err)
	}
	//fmt.Println("Sent packet:", len(p.Data))

	return nil
}

func (p *Packet) Unmarshal() error {
	if len(p.Data) < 6 {
		log.Printf("packet data is too short: %d, data: 0x%X", len(p.Data), p.Data)
		return errors.New("packet data is too short")
	}

	reader := bytes.NewReader(p.Data)

	// Get the function id
	if err := binary.Read(reader, binary.LittleEndian, &p.FunctionId); err != nil {
		return fmt.Errorf("failed to read function id: %w", err)
	}
	p.FunctionName = Functions[p.FunctionId]
	if p.FunctionName == "" {
		log.Printf("unknown function id: %d ", p.FunctionId)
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
	p.FunctionId = FunctionIndex[p.FunctionName]

	// TODO: figure out if this could ever be 0
	if p.FunctionName == "" && p.FunctionId == 0 {
		return nil, errors.New("function name/id is zero")
	}

	buf := new(bytes.Buffer)

	// Write the function ID
	if err := binary.Write(buf, binary.LittleEndian, p.FunctionId); err != nil {
		return nil, fmt.Errorf("failed to write entry count: %w", err)
	}

	// Write the entry count
	p.EntryCount = uint16(len(p.Entries))
	if err := binary.Write(buf, binary.LittleEndian, p.EntryCount); err != nil {
		return nil, fmt.Errorf("failed to write entry count: %w", err)
	}

	var keys []string
	for k := range p.Entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Write the entries
	for _, k := range keys {
		entry := p.Entries[k]
		if err := entry.Marshal(k, buf); err != nil {
			return nil, err
		}
	}

	p.Size = uint16(len(buf.Bytes()))
	return buf.Bytes(), nil
}
