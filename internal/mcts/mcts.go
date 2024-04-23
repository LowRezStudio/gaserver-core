package mcts

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"xiloe.fr/paserver/internal/utils"
)

type Entry struct {
	Header    uint16
	Field     Field
	UTF32     bool
	Data      []byte
	GroupData []byte
	RowData   []RowSet
}

type RowSet struct {
	RowCount uint32 `json:"-"`
	Rows     []Row  `json:"rows,omitempty"`
}

type Row struct {
	EntryCount uint16  `json:"-"`
	Entries    []Entry `json:"entries,omitempty"`
}

func (e *Entry) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Header    uint16   `json:"-"`
		Field     Field    `json:"field,omitempty"`
		UTF32     bool     `json:"utf32,omitempty"`
		Data      any      `json:"data,omitempty"`
		GroupData []byte   `json:"group_data,omitempty"`
		RowData   []RowSet `json:"row_data,omitempty"`
	}{
		Header:    e.Header,
		Field:     e.Field,
		UTF32:     e.UTF32,
		Data:      e.ReadData(),
		GroupData: e.GroupData,
		RowData:   e.RowData,
	})
}

func (e *Entry) ReadData() any {
	switch e.Field.Type {
	case Double, Float:
		if len(e.Data) < 4 { // Not sure if this is correct
			return 0
		}
		if len(e.Data) == 4 {
			return math.Float32frombits(binary.LittleEndian.Uint32(e.Data))
		}
		return math.Float64frombits(binary.LittleEndian.Uint64(e.Data))
	case DateTime:
		var low, high uint32
		low = binary.LittleEndian.Uint32(e.Data[:4])
		high = binary.LittleEndian.Uint32(e.Data[4:])
		return utils.FiletimeToTime(low, high).String()
	case Guid:
		return fmt.Sprintf("%08X-%04X-%04X-%04X-%012X", e.Data[0:4], e.Data[4:6], e.Data[6:8], e.Data[8:10], e.Data[10:])
	case String: // TODO: Handle UTF-32 and UTF-16
		if e.UTF32 {
			str, _ := utils.UTF32toUTF8(e.Data)
			return str
		}
		str, _ := utils.UTF16toUTF8(e.Data)
		return str
	case Byte, Unsigned, Short, Int, Long, Id, AccountId, CharacterId, PlayerId, QueueId:
		switch len(e.Data) {
		case 1:
			return uint8(e.Data[0])
		case 2:
			return binary.LittleEndian.Uint16(e.Data)
		case 4:
			return binary.LittleEndian.Uint32(e.Data)
		case 8:
			return binary.LittleEndian.Uint64(e.Data)
		}
	default:
		return e.Data
	}
	return nil
}

func (e *Entry) Unmarshal() error {
	return nil
}

func UnmarshalEntry(reader *bytes.Reader) ([]Entry, error) {
	var entryHeader, headerType, headerParam uint16
	entries := []Entry{}

	if err := binary.Read(reader, binary.LittleEndian, &entryHeader); err != nil {
		return nil, fmt.Errorf("failed to read entry header: %w", err)
	}
	headerType = entryHeader >> 12
	headerParam = entryHeader & 0x3F

	readSize := map[uint16]int{
		1: 1,
		2: 2,
		3: 4,
		4: 8,
	}

	switch headerType {
	case 1, 2, 3, 4: // "Grouped" types
		_entries := []Entry{}
		for i := 0; i < int(headerParam); i++ {
			fieldId := uint16(0)
			if err := binary.Read(reader, binary.LittleEndian, &fieldId); err != nil {
				return nil, fmt.Errorf("failed to read field id: %w", err)
			}
			field := FieldIndex[fieldId]

			_entries = append(_entries, Entry{Header: entryHeader, Field: field})
		}

		// TODO: Maybe use "any" type instead of byte slice
		for _, entry := range _entries {
			entry.Data = make([]byte, readSize[headerType])
			if err := binary.Read(reader, binary.LittleEndian, &entry.Data); err != nil {
				return nil, fmt.Errorf("failed to read float data: %w", err)
			}

			entries = append(entries, entry)
		}
		return entries, nil
	// TODO: WTF? fix this dataset bs
	case 6: // DataSet type
		fieldId := uint16(0)
		if err := binary.Read(reader, binary.LittleEndian, &fieldId); err != nil {
			return nil, fmt.Errorf("failed to read field id: %w", err)
		}
		field := FieldIndex[fieldId]
		entry := Entry{
			Header: entryHeader,
			Field:  field,
		}

		var rowSetCount uint32
		var rowSetCount16 uint16
		var rowSetCount32 uint32
		if err := binary.Read(reader, binary.LittleEndian, &rowSetCount16); err != nil {
			return nil, fmt.Errorf("failed to read row count: %w", err)
		}

		if rowSetCount16 == 0xFFFF {
			if err := binary.Read(reader, binary.LittleEndian, &rowSetCount32); err != nil {
				return nil, fmt.Errorf("failed to read row count: %w", err)
			}

			rowSetCount = rowSetCount32
		} else {
			rowSetCount = uint32(rowSetCount16)
		}

		rowSets := []RowSet{}
		for len(rowSets) < int(rowSetCount) {
			var entryCount uint16
			if err := binary.Read(reader, binary.LittleEndian, &entryCount); err != nil {
				return nil, fmt.Errorf("failed to read row count: %w", err)
			}

			_entries := []Entry{}

			i := 0
			for i < int(entryCount) {
				__entries, err := UnmarshalEntry(reader)
				if err != nil {
					return nil, err
				}

				i += len(__entries)

				_entries = append(_entries, __entries...)
			}

			rowSets = append(rowSets, RowSet{RowCount: uint32(rowSetCount), Rows: []Row{{EntryCount: entryCount, Entries: _entries}}})
		}

		entry.RowData = rowSets
		entries = append(entries, entry)
		return entries, nil
	case 7: // GUID Type
		fieldId := uint16(0)
		if err := binary.Read(reader, binary.LittleEndian, &fieldId); err != nil {
			return nil, fmt.Errorf("failed to read field id: %w", err)
		}
		field := FieldIndex[fieldId]
		entry := Entry{
			Header: entryHeader,
			Field:  field,
		}

		if headerParam != 1 {
			var length uint16
			if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
				return nil, fmt.Errorf("failed to read GUID length: %w", err)
			}

			if length == 0 {
				return nil, errors.New("GUID length is 0")
			}
		}

		entry.Data = make([]byte, 16)
		if err := binary.Read(reader, binary.LittleEndian, &entry.Data); err != nil {
			return nil, fmt.Errorf("failed to read GUID data: %w", err)
		}

		entries = append(entries, entry)
		return entries, nil
	case 8: // BLOB Type
		fieldId := uint16(0)
		if err := binary.Read(reader, binary.LittleEndian, &fieldId); err != nil {
			return nil, fmt.Errorf("failed to read field id: %w", err)
		}
		field := FieldIndex[fieldId]
		entry := Entry{
			Header: entryHeader,
			Field:  field,
		}

		var length int16
		if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
			return nil, fmt.Errorf("failed to read BLOB length: %w", err)
		}

		if length < 0 {
			return nil, errors.New("BLOB length is < 0")
		}

		entry.Data = make([]byte, length)
		if err := binary.Read(reader, binary.LittleEndian, &entry.Data); err != nil {
			return nil, fmt.Errorf("failed to read BLOB data: %w", err)
		}

		entries = append(entries, entry)
		return entries, nil
	case 9: // Unsupported (for now)
		return nil, errors.New("field type not yet implemented")
	case 10: // String Type
		fieldId := uint16(0)
		if err := binary.Read(reader, binary.LittleEndian, &fieldId); err != nil {
			return nil, fmt.Errorf("failed to read field id: %w", err)
		}
		field := FieldIndex[fieldId]
		entry := Entry{
			Header: entryHeader,
			Field:  field,
		}

		var length uint16
		var str []byte
		if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
			return nil, fmt.Errorf("failed to read string length: %w", err)
		}

		if length == 0 {
			str = []byte{}
			entry.Data = str
			entries = append(entries, entry)
			return entries, nil
		}

		switch headerParam {
		case 3: // UTF-32
			entry.UTF32 = true
			str = make([]byte, length*4)
			if err := binary.Read(reader, binary.LittleEndian, &str); err != nil {
				return nil, fmt.Errorf("failed to read UTF-32 string: %w", err)
			}
		default: // UTF-16
			str = make([]byte, length*2)
			if err := binary.Read(reader, binary.LittleEndian, &str); err != nil {
				return nil, fmt.Errorf("failed to read UTF-16 string: %w", err)
			}
		}

		entry.Data = str
		entries = append(entries, entry)
		return entries, nil
	}

	return entries, nil
}

// func readField(reader *bytes.Reader) (Field, error) {
// 	var fieldId uint16
// 	if err := binary.Read(reader, binary.LittleEndian, &fieldId); err != nil {
// 		return Field{}, fmt.Errorf("failed to read field id: %w", err)
// 	}
// 	return FieldIndex[fieldId], nil
// }
