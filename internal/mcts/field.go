package mcts

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type FieldType uint16

const (
	String = iota
	Float
	Int
	Dword //_ // ID / Unknown
	Word
	Byte
	DataSet
	DateTime
	Qword
	Guid
	Blob
	AccountId = 0x0A03
	// TODO: Add more ID fields
	Custom = 0xFFFF
)

var fieldTypeToString = map[FieldType]string{
	String:    "String",
	Float:     "Float",
	Int:       "Int",
	Dword:     "Dword",
	Word:      "Word",
	Byte:      "Byte",
	DataSet:   "DataSet",
	DateTime:  "DateTime",
	Qword:     "Qword",
	Guid:      "Guid",
	Blob:      "Blob",
	AccountId: "AccountId",
	Custom:    "Custom",
}

type Field struct {
	Header uint16
	Type   FieldType
	Name   string
	Index  uint16
}

var (
	Fields     map[string]Field // Maps names to fields
	FieldIndex []Field          // Slice for index-based access
)

var customFields = []Field{
	// {Type: Custom, Name: "KEY", Index: 3731},
	// {Type: Custom, Name: "IV", Index: 3732},
}

func (t FieldType) String() string {
	if str, ok := fieldTypeToString[t]; ok {
		return str
	}
	return "Unknown"
}

func (f *Field) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Header uint16 `json:"-"`
		Type   string `json:"type,omitempty"`
		Name   string `json:"name,omitempty"`
		Index  uint16 `json:"-"`
	}{
		Header: f.Header,
		Type:   f.Type.String(),
		Name:   f.Name,
		Index:  f.Index,
	})
}

func LoadFieldsFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	Fields = map[string]Field{}
	FieldIndex = []Field{}
	reader := io.Reader(file)

	index := uint16(0)
	for {
		var fieldHeader, fieldType uint16
		var fieldName strings.Builder

		// Read field header
		if err := binary.Read(reader, binary.BigEndian, &fieldHeader); err != nil {
			if err == io.EOF {
				break // End of file reached, stop reading
			}
			return fmt.Errorf("failed to read field header: %w", err)
		}

		// Read field type
		if err := binary.Read(reader, binary.BigEndian, &fieldType); err != nil {
			if err == io.EOF {
				break // End of file reached, stop reading
			}
			return fmt.Errorf("failed to read field type: %w", err)
		}

		// Read field name
		var char [1]byte
		for {
			if _, err := reader.Read(char[:]); err != nil {
				if err == io.EOF {
					break // End of file reached, stop reading
				}
				return fmt.Errorf("failed to read field name: %w", err)
			}
			if char[0] == 0 {
				break // Null terminator
			}
			fieldName.WriteByte(char[0])
		}

		field := Field{
			Header: fieldHeader,
			Type:   FieldType(fieldType),
			Name:   fieldName.String(),
			Index:  index,
		}

		Fields[field.Name] = field
		FieldIndex = append(FieldIndex, field)
		index++
	}

	for _, field := range customFields {
		Fields[field.Name] = field
		FieldIndex = append(FieldIndex, field)
	}

	return nil
}
