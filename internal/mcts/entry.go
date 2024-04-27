package mcts

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"unicode/utf8"

	"xiloe.fr/paserver/internal/utils"
)

type Row struct {
	EntryCount uint16            `json:"-"`
	Entries    map[string]*Entry `json:"entries,omitempty"`
}

type RowSet struct {
	RowCount uint32 `json:"-"`
	Rows     []Row  `json:"rows,omitempty"`
}

type Entry struct {
	Type     FieldType   `json:"type"`
	ByteSize int         `json:"-"`
	Value    interface{} `json:"value,omitempty"`
	DataSet  RowSet      `json:"dataset,omitempty"`
	UTF32    bool        `json:"is_utf32,omitempty"`
}

type EntryGroup struct {
	ByteSize int
	Entries  map[string]Entry
}

func (e *Entry) MarshalJSON() ([]byte, error) {
	type Alias Entry
	switch e.Type {
	case String:
		str, _ := e.ReadString()
		return json.Marshal(&struct {
			*Alias
			Type  string `json:"type,omitempty"`
			Value any    `json:"value,omitempty"`
		}{
			Alias: (*Alias)(e),
			Type:  e.Type.String(),
			Value: str,
		})
	case Guid:
		guid, _ := e.ReadGuid()
		return json.Marshal(&struct {
			*Alias
			Type  string `json:"type,omitempty"`
			Value any    `json:"value,omitempty"`
		}{
			Alias: (*Alias)(e),
			Type:  e.Type.String(),
			Value: guid,
		})
	case DateTime:
		datetime, _ := e.ReadDatetime()
		return json.Marshal(&struct {
			*Alias
			Type  string `json:"type,omitempty"`
			Value any    `json:"value,omitempty"`
		}{
			Alias: (*Alias)(e),
			Type:  e.Type.String(),
			Value: datetime,
		})
	default:
		return json.Marshal(&struct {
			*Alias
			Type string `json:"type,omitempty"`
		}{
			Alias: (*Alias)(e),
			Type:  e.Type.String(),
		})
	}
}

func (e *Entry) ReadString() (string, error) {
	if e.Type != String {
		return "", errors.New("entry is not a string")
	}
	if e.UTF32 {
		str, _ := utils.UTF32toUTF8(e.Value.([]byte))
		return str, nil
	}
	str, _ := utils.UTF16toUTF8(e.Value.([]byte))
	return str, nil
}

func (e *Entry) ReadDatetime() (string, error) {
	if e.Type != DateTime {
		return "", errors.New("entry is not a datetime")
	}
	data, ok := e.Value.(uint64)
	if !ok {
		return "", fmt.Errorf("invalid data type: expected uint64, got %T", e.Value)
	}

	low := uint32(data & 0xFFFFFFFF)
	high := uint32(data >> 32)
	return utils.FiletimeToTime(low, high).String(), nil
}

func (e *Entry) ReadGuid() (string, error) {
	if e.Type != Guid {
		return "", errors.New("entry is not a guid")
	}
	dataBytes, ok := e.Value.([]byte)
	if !ok {
		return "", fmt.Errorf("invalid data type: expected []byte, got %T", e.Value)
	}
	return fmt.Sprintf("%08X-%04X-%04X-%04X-%012X", dataBytes[0:4], dataBytes[4:6], dataBytes[6:8], dataBytes[8:10], dataBytes[10:]), nil
}

func (e *Entry) Marshal(key string, buf *bytes.Buffer) error {
	if !isGroupable(e.Type) {
		switch e.Type {
		case Guid:
			if err := writeFieldHeader(7, 1, buf); err != nil {
				return err
			}
			if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
				return fmt.Errorf("failed to write guid field index: %w", err)
			}
		case Blob:
			if err := writeFieldHeader(8, 1, buf); err != nil {
				return err
			}
			if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
				return fmt.Errorf("failed to write blob field index: %w", err)
			}
		case String:
			fieldParam := uint16(4)
			var strLen uint16

			if e.UTF32 {
				fieldParam = 3
			}

			switch e.Value.(type) {
			case string:
				strLen = uint16(utf8.RuneCountInString(e.Value.(string)))
			case []byte:
				strLen = uint16(len(e.Value.([]byte)) / 2)
				if e.UTF32 {
					strLen = uint16(len(e.Value.([]byte)) / 4)
				}
			default:
				return errors.New("invalid string data type")
			}

			if err := writeFieldHeader(10, fieldParam, buf); err != nil {
				return err
			}
			if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
				return fmt.Errorf("failed to write string field index: %w", err)
			}
			if err := binary.Write(buf, binary.LittleEndian, strLen); err != nil {
				return fmt.Errorf("failed to write string length: %w", err)
			}
		case DataSet:
			if err := writeFieldHeader(6, 1, buf); err != nil {
				return err
			}

			if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
				return fmt.Errorf("failed to write dataset field index: %w", err)
			}

			e.DataSet.RowCount = uint32(len(e.DataSet.Rows))
			if e.DataSet.RowCount == 0 {
				if err := binary.Write(buf, binary.LittleEndian, uint16(0)); err == nil {
					return nil
				}
			}

			if e.DataSet.RowCount > math.MaxUint16 {
				if err := binary.Write(buf, binary.LittleEndian, uint16(math.MaxUint16)); err != nil {
					return fmt.Errorf("failed to write dataset row count: %w", err)
				}
				if err := binary.Write(buf, binary.LittleEndian, e.DataSet.RowCount); err != nil {
					return fmt.Errorf("failed to write dataset row count: %w", err)
				}
			} else {
				if err := binary.Write(buf, binary.LittleEndian, uint16(e.DataSet.RowCount)); err != nil {
					return fmt.Errorf("failed to write dataset row count: %w", err)
				}
			}

			for _, row := range e.DataSet.Rows {
				row.EntryCount = uint16(len(row.Entries))
				if err := binary.Write(buf, binary.LittleEndian, row.EntryCount); err != nil {
					return fmt.Errorf("failed to write dataset row entry count: %w", err)
				}

				for key, entry := range row.Entries {
					if err := entry.Marshal(key, buf); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	// else ?
	return nil
}

func (g *EntryGroup) Marshal(buf *bytes.Buffer) error {
	groupSize := uint16(len(g.Entries))
	groupByteSize := uint16(g.ByteSize)
	switch groupByteSize {
	case 1:
		groupByteSize = 1
	case 2:
		groupByteSize = 2
	case 4:
		groupByteSize = 3
	case 8:
		groupByteSize = 4
	default:
		return fmt.Errorf("invalid byte size: %d", groupByteSize)
	}

	if err := writeFieldHeader(groupByteSize, groupSize, buf); err != nil {
		return err
	}

	for key := range g.Entries {
		if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
			return fmt.Errorf("failed to write entry index: %w", err)
		}
	}
	for _, entry := range g.Entries {
		switch entry.Value.(type) {
		case int:
			entry.Value = uint64(entry.Value.(int))
		case int8:
			entry.Value = uint64(entry.Value.(int8))
		case int16:
			entry.Value = uint64(entry.Value.(int16))
		case int32:
			entry.Value = uint64(entry.Value.(int32))
		case int64:
			entry.Value = uint64(entry.Value.(int64))
		case uint:
			entry.Value = uint64(entry.Value.(uint))
		case uint8:
			entry.Value = uint64(entry.Value.(uint8))
		case uint16:
			entry.Value = uint64(entry.Value.(uint16))
		case uint32:
			entry.Value = uint64(entry.Value.(uint32))
		case uint64:
			entry.Value = uint64(entry.Value.(uint64))
		}

		switch entry.ByteSize {
		case 1:
			if err := binary.Write(buf, binary.LittleEndian, uint8(entry.Value.(uint64))); err != nil {
				return fmt.Errorf("failed to write entry data: %w", err)
			}
		case 2:
			if err := binary.Write(buf, binary.LittleEndian, uint16(entry.Value.(uint64))); err != nil {
				return fmt.Errorf("failed to write entry data: %w", err)
			}
		case 4:
			if err := binary.Write(buf, binary.LittleEndian, uint32(entry.Value.(uint64))); err != nil {
				return fmt.Errorf("failed to write entry data: %w", err)
			}
		case 8:
			if err := binary.Write(buf, binary.LittleEndian, uint64(entry.Value.(uint64))); err != nil {
				return fmt.Errorf("failed to write entry data: %w", err)
			}
		default:
			return fmt.Errorf("invalid byte size: %d", entry.ByteSize)
		}
	}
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

		for _, entry := range _entries {
			var err error
			switch headerType {
			case 1:
				var data uint8
				if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
					entry.Data = data
				}
			case 2:
				var data uint16
				if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
					entry.Data = data
				}
			case 3:
				switch entry.Field.Type {
				case Float, Double:
					var data float32
					if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
						entry.Data = data
					}
				default:
					var data uint32
					if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
						entry.Data = data
					}
				}
			case 4:
				switch entry.Field.Type {
				case Float, Double:
					var data float64
					if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
						entry.Data = data
					}
				default:
					var data uint64
					if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
						entry.Data = data
					}
				}
			default:
				err = fmt.Errorf("unsupported data size %d", headerType)
			}
			if err != nil {
				return nil, fmt.Errorf("failed to read entry data: %w", err)
			}
			entries = append(entries, entry)
		}
		return entries, nil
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

		var rowCount uint32
		var rowCount16 uint16
		var rowCount32 uint32
		if err := binary.Read(reader, binary.LittleEndian, &rowCount16); err != nil {
			return nil, fmt.Errorf("failed to read row count: %w", err)
		}

		if rowCount16 == 0xFFFF {
			if err := binary.Read(reader, binary.LittleEndian, &rowCount32); err != nil {
				return nil, fmt.Errorf("failed to read row count: %w", err)
			}

			rowCount = rowCount32
		} else {
			rowCount = uint32(rowCount16)
		}

		rows := []Row{}
		for len(rows) < int(rowCount) {
			var entryCount uint16
			if err := binary.Read(reader, binary.LittleEndian, &entryCount); err != nil {
				return nil, fmt.Errorf("failed to read row count: %w", err)
			}

			rowEntries := []Entry{}

			i := 0
			for i < int(entryCount) {
				_rowEntries, err := UnmarshalEntry(reader)
				if err != nil {
					return nil, err
				}

				i += len(_rowEntries)

				rowEntries = append(rowEntries, _rowEntries...)
			}

			rows = append(rows, Row{
				EntryCount: entryCount,
				Entries:    rowEntries,
			})
		}

		entry.DataSet = RowSet{
			RowCount: rowCount,
			Rows:     rows,
		}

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
		dataBytes, ok := entry.Data.([]byte)
		if !ok {
			return nil, errors.New("failed to convert entry data to byte slice")
		}
		if err := binary.Read(reader, binary.LittleEndian, &dataBytes); err != nil {
			return nil, fmt.Errorf("failed to read GUID data: %w", err)
		}
		entry.Data = dataBytes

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
		dataBytes, ok := entry.Data.([]byte)
		if !ok {
			return nil, errors.New("failed to convert entry data to byte slice")
		}
		if err := binary.Read(reader, binary.LittleEndian, &dataBytes); err != nil {
			return nil, fmt.Errorf("failed to read BLOB data: %w", err)
		}
		entry.Data = dataBytes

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
	default:
		return nil, fmt.Errorf("unknown entry type %d", headerType)
	}
}

func writeFieldHeader(headerType, headerParam uint16, buf *bytes.Buffer) error {
	fieldHeader := (headerType << 12) | headerParam
	if err := binary.Write(buf, binary.LittleEndian, fieldHeader); err != nil {
		return fmt.Errorf("failed to write field header: %w", err)
	}
	return nil
}

func GroupByByteSize(entries map[string]*Entry) map[int]EntryGroup {
	groups := make(map[int]EntryGroup)
	for key, entry := range entries {
		if isGroupable(entry.Type) {
			if _, ok := groups[entry.ByteSize]; !ok {
				groups[entry.ByteSize] = EntryGroup{
					ByteSize: entry.ByteSize,
					Entries:  make(map[string]Entry),
				}
			}
			groups[entry.ByteSize].Entries[key] = *entry
		}
	}
	return groups

}

func isGroupable(t FieldType) bool {
	switch t {
	case DataSet, DateTime, String, Blob, Guid:
		return false
	default:
		return true
	}
}

func alignBytes(minBytes int) int {
	switch {
	case minBytes <= 1:
		return 1
	case minBytes <= 2:
		return 2
	case minBytes <= 4:
		return 4
	default:
		return 8
	}
}

// goofy
func calculateByteSize(value interface{}) int {
	var bitLength int

	switch v := value.(type) {
	case uint8:
		bitLength = bits.Len8(v)
	case uint16:
		bitLength = bits.Len16(v)
	case uint32:
		bitLength = bits.Len32(v)
	case uint64:
		bitLength = bits.Len64(v)
	case int8:
		bitLength = bits.Len8(uint8(v))
	case int16:
		bitLength = bits.Len16(uint16(v))
	case int32:
		bitLength = bits.Len32(uint32(v))
	case int64:
		bitLength = bits.Len64(uint64(v))
	case int: // assuming int is either 32 or 64 bits
		bitLength = bits.Len(uint(v))
	default:
		fmt.Printf("Unsupported type %T\n", v)
		return 0
	}

	minBytes := (bitLength + 7) / 8 // Calculate byte size, rounding up.
	return alignBytes(minBytes)
}
