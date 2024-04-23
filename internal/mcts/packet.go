package mcts

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	"golang.org/x/crypto/salsa20"
)

type Packet struct {
	Size         uint16  `json:"size,omitempty"`
	Encrypted    uint16  `json:"encrypted,omitempty"`
	FunctionHash uint32  `json:"-"`
	FunctionName string  `json:"function_name,omitempty"`
	FieldCount   uint16  `json:"field_count,omitempty"`
	Data         []byte  `json:"-"`
	Entries      []Entry `json:"entries,omitempty"`
}

var EncKey, DecKey = [32]byte{}, [32]byte{}
var EncIV, DecIV = [8]byte{}, [8]byte{}

func (p *Packet) Encrypt() {
	salsa20.XORKeyStream(p.Data, p.Data, EncIV[:], &EncKey)
}

func (p *Packet) Decrypt() {
	salsa20.XORKeyStream(p.Data, p.Data, DecIV[:], &DecKey)
}

func (p *Packet) Unmarshal() error {
	if len(p.Data) < 5 {
		return errors.New("packet data is too short")
	}

	reader := bytes.NewReader(p.Data)
	reader.Seek(1, 0) // Skip the first byte

	// Get the function hash
	if err := binary.Read(reader, binary.LittleEndian, &p.FunctionHash); err != nil {
		return fmt.Errorf("failed to read function hash: %w", err)
	}
	p.FunctionName = Functions[p.FunctionHash]

	// Get the field count
	if err := binary.Read(reader, binary.LittleEndian, &p.FieldCount); err != nil {
		return fmt.Errorf("failed to read field count: %w", err)
	}

	i := 0
	p.Entries = []Entry{}
	for i < int(p.FieldCount) {
		entries, err := UnmarshalEntry(reader)
		if err != nil {
			return err
		}

		p.Entries = append(p.Entries, entries...)
		i += len(entries)
	}

	return nil
}
