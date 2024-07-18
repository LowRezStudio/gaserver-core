package mcts

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"unicode/utf8"

	"xiloe.fr/gaserver/internal/utils"
)

type Row struct {
	EntryCount uint16            `json:"-"`
	Entries    map[string]*Entry `json:"entries,omitempty"`
}

type RowSet struct {
	RowCount uint16 `json:"-"`
	Rows     []Row  `json:"rows,omitempty"`
}

type Entry struct {
	Type    FieldType   `json:"type"`
	Value   interface{} `json:"value,omitempty"`
	DataSet RowSet      `json:"dataset,omitempty"`
	UTF16   bool        `json:"utf16,omitempty"`
}

type IndexedEntry struct {
	Key   string
	Entry *Entry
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

	byteArray, ok := e.Value.([]byte)
	if !ok {
		return "", errors.New("entry value is not a byte array")
	}

	if e.UTF16 {
		str, err := utils.UTF16toUTF8(byteArray)
		if err != nil {
			return "", err
		}
		return str, nil
	} else {

		str := string(byteArray)
		return str, nil
	}
}

// TODO: Date parsing
func (e *Entry) ReadDatetime() (string, error) {
	if e.Type != DateTime {
		return "", errors.New("entry is not a datetime")
	}
	// data, ok := e.Value.(uint64)
	// if !ok {
	// 	return "", fmt.Errorf("invalid data type: expected uint64, got %T", e.Value)
	// }

	// low := uint32(data & 0xFFFFFFFF)
	// high := uint32(data >> 32)
	// return utils.FiletimeToTime(low, high).String(), nil
	return "todo: date parsing", nil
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
	// Write the field index
	if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
		return fmt.Errorf("failed to write field index: %w", err)
	}

	// this is kinda goofy
	switch e.Value.(type) {
	case int:
		e.Value = uint64(e.Value.(int))
	case int8:
		e.Value = uint64(e.Value.(int8))
	case int16:
		e.Value = uint64(e.Value.(int16))
	case int32:
		e.Value = uint64(e.Value.(int32))
	case int64:
		e.Value = uint64(e.Value.(int64))
	case uint:
		e.Value = uint64(e.Value.(uint))
	case uint8:
		e.Value = uint64(e.Value.(uint8))
	case uint16:
		e.Value = uint64(e.Value.(uint16))
	case uint32:
		e.Value = uint64(e.Value.(uint32))
	case uint64:
		e.Value = uint64(e.Value.(uint64))
	case float32:
		e.Value = float32(e.Value.(float32))
	case float64:
		e.Value = float64(e.Value.(float64))
	}

	switch e.Type {
	// TODO: prettier maybe?
	case Byte:
		if err := binary.Write(buf, binary.LittleEndian, uint8(e.Value.(uint64))); err != nil {
			return fmt.Errorf("failed to write entry data: %w", err)
		}
		return nil
	case Word:
		if err := binary.Write(buf, binary.LittleEndian, uint16(e.Value.(uint64))); err != nil {
			return fmt.Errorf("failed to write entry data: %w", err)
		}
		return nil
	case Int, Dword:
		if err := binary.Write(buf, binary.LittleEndian, uint32(e.Value.(uint64))); err != nil {
			return fmt.Errorf("failed to write entry data: %w", err)
		}
		return nil
		// TODO: Support floats
	case Qword, Float:
		if err := binary.Write(buf, binary.LittleEndian, e.Value.(uint64)); err != nil {
			return fmt.Errorf("failed to write entry data: %w", err)
		}
		return nil
	case DateTime:
		// TODO: DateTime
		if err := binary.Write(buf, binary.LittleEndian, uint64(0)); err != nil {
			return fmt.Errorf("failed to write entry data: %w", err)
		}
		return nil
	case Guid:
		if err := binary.Write(buf, binary.LittleEndian, e.Value.([]byte)); err != nil {
			return fmt.Errorf("failed to write entry data: %w", err)
		}
		return nil
	case Blob:
		// Write the size
		if err := binary.Write(buf, binary.LittleEndian, uint32(len(e.Value.([]byte)))); err != nil {
			return fmt.Errorf("failed to write blob length: %w", err)
		}
		// Write the data
		if err := binary.Write(buf, binary.LittleEndian, e.Value.([]byte)); err != nil {
			return fmt.Errorf("failed to write entry data: %w", err)
		}
		return nil
	case String:
		var strLen uint16

		switch e.Value.(type) {
		case string:
			strLen = uint16(utf8.RuneCountInString(e.Value.(string)))
		case []byte:
			// TODO: Check this
			// TODO: Add UTF16 support
			strLen = uint16(len(e.Value.([]byte)) / 2)
		default:
			return errors.New("invalid string data type")
		}

		// Write the length
		if err := binary.Write(buf, binary.LittleEndian, strLen); err != nil {
			return fmt.Errorf("failed to write string length: %w", err)
		}

		if strLen == 0 {
			return nil
		}

		switch e.Value.(type) {
		case string:
			// UTF8
			if err := binary.Write(buf, binary.LittleEndian, []byte(e.Value.(string))); err != nil {
				return fmt.Errorf("failed to write UTF-8 string: %w", err)
			}
		case []byte:
			if err := binary.Write(buf, binary.LittleEndian, e.Value); err != nil {
				return fmt.Errorf("failed to write string data: %w", err)
			}
		default:
			return errors.New("invalid string data type")
		}
		return nil
	case DataSet:
		e.DataSet.RowCount = uint16(len(e.DataSet.Rows))
		if e.DataSet.RowCount == 0 {
			if err := binary.Write(buf, binary.LittleEndian, uint16(0)); err == nil {
				return nil
			}
		} else {
			if err := binary.Write(buf, binary.LittleEndian, uint16(e.DataSet.RowCount)); err != nil {
				return fmt.Errorf("failed to write dataset row count: %w", err)
			}
		}

		// TODO: Check if this is a thing in GA

		// if e.DataSet.RowCount > math.MaxUint16 {
		// 	if err := binary.Write(buf, binary.LittleEndian, uint16(math.MaxUint16)); err != nil {
		// 		return fmt.Errorf("failed to write dataset row count: %w", err)
		// 	}
		// 	if err := binary.Write(buf, binary.LittleEndian, e.DataSet.RowCount); err != nil {
		// 		return fmt.Errorf("failed to write dataset row count: %w", err)
		// 	}
		// }

		for i, row := range e.DataSet.Rows {
			e.DataSet.Rows[i].EntryCount = uint16(len(row.Entries))
			if err := binary.Write(buf, binary.LittleEndian, e.DataSet.Rows[i].EntryCount); err != nil {
				return fmt.Errorf("failed to write dataset row entry count: %w", err)
			}

			var keys []string
			for k := range row.Entries {
				keys = append(keys, k)
			}
			sort.Strings(keys)

			for _, k := range keys {
				entry := row.Entries[k]
				if err := entry.Marshal(k, buf); err != nil {
					return err
				}
			}
		}
		return nil
	}

	// if err := binary.Write(buf, binary.LittleEndian, e.Value); err != nil {
	// 	return fmt.Errorf("failed to write entry data: %w", err)
	// }

	return nil
}

func UnmarshalEntry(reader *bytes.Reader) (map[string]*Entry, error) {
	entries := make(map[string]*Entry)

	var fieldIndex uint16
	if err := binary.Read(reader, binary.LittleEndian, &fieldIndex); err != nil {
		offset := reader.Size() - int64(reader.Len())
		return nil, fmt.Errorf("failed to read field index: %w, offset: %d", err, offset)
	}

	field := FieldIndex[fieldIndex]
	// fmt.Printf("Parsing field %s of type %s at offset %X\n", field.Name, field.Type.String(), reader.Size()-int64(reader.Len()))

	switch field.Type {
	case String:
		var length uint16
		if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
			// TODO: Make a function to get the offset
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read string length: %w, offset: %d", err, offset)
		}

		// This should only be a thing on lang/assembly files
		isUTF16 := (length & 0x8000) != 0
		if isUTF16 {
			length &= 0x0FFF

			if length == 0 {
				entries[field.Name] = &Entry{Type: String, Value: ""}
				return entries, nil
			}

			str := make([]byte, length*2)
			if err := binary.Read(reader, binary.LittleEndian, &str); err != nil {
				offset := reader.Size() - int64(reader.Len())
				return nil, fmt.Errorf("failed to read UTF16 string data: %w, offset: %d", err, offset)
			}

			entries[field.Name] = &Entry{Type: String, Value: str, UTF16: true}
			return entries, nil
		}

		if length == 0 {
			// TODO: Check this
			//reader.Seek(2, 1)
			entries[field.Name] = &Entry{Type: String, Value: ""}
			return entries, nil
		}

		str := make([]byte, length)
		if err := binary.Read(reader, binary.LittleEndian, &str); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read string data: %w, offset: %d", err, offset)
		}

		entries[field.Name] = &Entry{Type: String, Value: str}
		return entries, nil

	case Byte:
		var data uint8
		if err := binary.Read(reader, binary.LittleEndian, &data); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read entry data: %w, offset: %d", err, offset)
		}
		entries[field.Name] = &Entry{Type: Byte, Value: data}
		return entries, nil

	case Word:
		var data uint16
		if err := binary.Read(reader, binary.LittleEndian, &data); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read entry data: %w, offset: %d", err, offset)
		}
		entries[field.Name] = &Entry{Type: Word, Value: data}
		return entries, nil

	case Int, Dword, Float:
		fieldType := field.Type

		var data uint32
		if err := binary.Read(reader, binary.LittleEndian, &data); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read entry data: %w, offset: %d", err, offset)
		}
		entries[field.Name] = &Entry{Type: fieldType, Value: data}
		return entries, nil

	case Qword, DateTime:
		fieldType := field.Type

		var data uint64
		if err := binary.Read(reader, binary.LittleEndian, &data); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read entry data: %w, offset: %d", err, offset)
		}
		entries[field.Name] = &Entry{Type: fieldType, Value: data}
		return entries, nil

	case DataSet:
		entries[field.Name] = &Entry{Type: DataSet}

		var rowCount uint16
		if err := binary.Read(reader, binary.LittleEndian, &rowCount); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read row count: %w, offset: %d", err, offset)
		}

		rows := []Row{}
		for len(rows) < int(rowCount) {
			var entryCount uint16
			if err := binary.Read(reader, binary.LittleEndian, &entryCount); err != nil {
				offset := reader.Size() - int64(reader.Len())
				return nil, fmt.Errorf("failed to read entry count: %w, offset: %d", err, offset)
			}

			rowEntries := make(map[string]*Entry)
			i := 0
			for i < int(entryCount) {
				_rowEntries, err := UnmarshalEntry(reader)
				if err != nil {
					return nil, err
				}

				i += len(_rowEntries)
				for key, entry := range _rowEntries {
					rowEntries[key] = entry
				}
			}

			rows = append(rows, Row{
				EntryCount: entryCount,
				Entries:    rowEntries,
			})
		}

		entries[field.Name].DataSet = RowSet{
			RowCount: rowCount,
			Rows:     rows,
		}
		return entries, nil

	case Guid:
		entries[field.Name] = &Entry{Type: Guid}
		entries[field.Name].Value = make([]byte, 16)
		dataBytes, ok := entries[field.Name].Value.([]byte)
		if !ok {
			return nil, errors.New("invalid data type")
		}
		if err := binary.Read(reader, binary.LittleEndian, &dataBytes); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read guid data: %w, offset: %d", err, offset)
		}
		return entries, nil

	case Blob:
		entries[field.Name] = &Entry{Type: Blob}

		var length uint32
		if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read blob length: %w, offset: %d", err, offset)
		}

		if length == 0 {
			return nil, errors.New("blob length is zero")
		}

		entries[field.Name].Value = make([]byte, length)
		dataBytes, ok := entries[field.Name].Value.([]byte)
		if !ok {
			return nil, errors.New("invalid data type")
		}
		if err := binary.Read(reader, binary.LittleEndian, &dataBytes); err != nil {
			offset := reader.Size() - int64(reader.Len())
			return nil, fmt.Errorf("failed to read blob data: %w, offset: %d", err, offset)
		}
		return entries, nil

	default:
		return nil, fmt.Errorf("invalid field type: %d", field.Type)
	}
}
