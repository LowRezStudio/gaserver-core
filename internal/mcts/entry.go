package mcts

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"unicode/utf8"

	"xiloe.fr/paserver/internal/utils"
)

type Entry struct {
	Header       uint16  `json:"-"`
	Field        Field   `json:"field,omitempty"`
	UTF32        bool    `json:"utf32,omitempty"`
	Data         any     `json:"data,omitempty"`
	GroupEntries []Entry `json:"group_data,omitempty"`
	DataSet      RowSet  `json:"dataset,omitempty"`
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
	type Alias Entry
	switch e.Field.Type {
	case String:
		str, _ := e.ReadString()
		return json.Marshal(&struct {
			*Alias
			Data any `json:"data,omitempty"`
		}{
			Alias: (*Alias)(e),
			Data:  str,
		})
	case Guid:
		guid, _ := e.ReadGuid()
		return json.Marshal(&struct {
			*Alias
			Data any `json:"data,omitempty"`
		}{
			Alias: (*Alias)(e),
			Data:  guid,
		})
	case DateTime:
		datetime, _ := e.ReadDatetime()
		return json.Marshal(&struct {
			*Alias
			Data any `json:"data,omitempty"`
		}{
			Alias: (*Alias)(e),
			Data:  datetime,
		})
	default:
		return json.Marshal(&struct {
			*Alias
		}{
			Alias: (*Alias)(e),
		})
	}
}

func (e *Entry) ReadString() (string, error) {
	if e.Field.Type != String {
		return "", errors.New("field is not a string")
	}
	if e.UTF32 {
		str, _ := utils.UTF32toUTF8(e.Data.([]byte))
		return str, nil
	}
	str, _ := utils.UTF16toUTF8(e.Data.([]byte))
	return str, nil
}

func (e *Entry) ReadDatetime() (string, error) {
	if e.Field.Type != DateTime {
		return "", errors.New("field is not a datetime")
	}
	data, ok := e.Data.(uint64)
	if !ok {
		return "", fmt.Errorf("invalid data type: expected uint64, got %T", e.Data)
	}

	low := uint32(data & 0xFFFFFFFF)
	high := uint32(data >> 32)
	return utils.FiletimeToTime(low, high).String(), nil
}

func (e *Entry) ReadGuid() (string, error) {
	if e.Field.Type != Guid {
		return "", errors.New("field is not a GUID")
	}
	dataBytes, ok := e.Data.([]byte)
	if !ok {
		return "", fmt.Errorf("invalid data type: expected []byte, got %T", e.Data)
	}
	return fmt.Sprintf("%08X-%04X-%04X-%04X-%012X", dataBytes[0:4], dataBytes[4:6], dataBytes[6:8], dataBytes[8:10], dataBytes[10:]), nil
}

func (e *Entry) Marshal(buf *bytes.Buffer) error {
	switch e.Field.Type {
	case DataSet:
		err := writeFieldHeader(6, 1, buf)
		if err != nil {
			return err
		}

		if err := binary.Write(buf, binary.LittleEndian, Fields[e.Field.Name].Index); err != nil {
			return fmt.Errorf("failed to write field id: %w", err)
		}

		// TODO: Get the total row count
		e.DataSet.RowCount = uint32(len(e.DataSet.Rows))

		if e.DataSet.RowCount == 0 {
			if err := binary.Write(buf, binary.LittleEndian, uint16(0)); err == nil {
				return nil
			}
		}

		if e.DataSet.RowCount > math.MaxUint16 {
			if err := binary.Write(buf, binary.LittleEndian, uint16(0xFFFF)); err != nil {
				return fmt.Errorf("failed to write row count: %w", err)
			}

			if err := binary.Write(buf, binary.LittleEndian, e.DataSet.RowCount); err != nil {
				return fmt.Errorf("failed to write row count: %w", err)
			}
		} else {
			if err := binary.Write(buf, binary.LittleEndian, uint16(e.DataSet.RowCount)); err != nil {
				return fmt.Errorf("failed to write row count: %w", err)
			}
		}

		for _, row := range e.DataSet.Rows {
			row.EntryCount = uint16(len(row.Entries))
			if err := binary.Write(buf, binary.LittleEndian, row.EntryCount); err != nil {
				return fmt.Errorf("failed to write entry count: %w", err)
			}

			for _, entry := range row.Entries {
				if err := entry.Marshal(buf); err != nil {
					return err
				}
			}
		}
		return nil
	case Guid:
		err := writeFieldHeader(7, 1, buf)
		if err != nil {
			return err
		}

		if err := binary.Write(buf, binary.LittleEndian, Fields[e.Field.Name].Index); err != nil {
			return fmt.Errorf("failed to write field id: %w", err)
		}
	case Blob:
		err := writeFieldHeader(8, 1, buf)
		if err != nil {
			return err
		}

		if err := binary.Write(buf, binary.LittleEndian, Fields[e.Field.Name].Index); err != nil {
			return fmt.Errorf("failed to write field id: %w", err)
		}

		if err := binary.Write(buf, binary.LittleEndian, int16(len(e.Data.([]byte)))); err != nil {
			return fmt.Errorf("failed to write BLOB length: %w", err)
		}
	case String:
		fieldParam := uint16(4)
		var strLength uint16

		if e.UTF32 {
			fieldParam = 3
		}

		switch e.Data.(type) {
		case string:
			strLength = uint16(utf8.RuneCountInString(e.Data.(string)))
		default:
			strLength = uint16(len(e.Data.([]byte)) / 2)
			if e.UTF32 {
				strLength = uint16(len(e.Data.([]byte)) / 4)
			}
		}

		err := writeFieldHeader(10, fieldParam, buf)
		if err != nil {
			return err
		}

		if err := binary.Write(buf, binary.LittleEndian, Fields[e.Field.Name].Index); err != nil {
			return fmt.Errorf("failed to write field id: %w", err)
		}

		if err := binary.Write(buf, binary.LittleEndian, strLength); err != nil {
			return fmt.Errorf("failed to write string length: %w", err)
		}

		switch e.Data.(type) {
		case string:
			if e.UTF32 {
				utf32 := utils.UTF8toUTF32(e.Data.(string))
				if err := binary.Write(buf, binary.LittleEndian, utf32); err != nil {
					return fmt.Errorf("failed to write UTF-32 string: %w", err)
				}
			} else {
				utf16, _ := utils.UTF8toUTF16(e.Data.(string))
				if err := binary.Write(buf, binary.LittleEndian, utf16); err != nil {
					return fmt.Errorf("failed to write UTF-16 string: %w", err)
				}
			}
		default:
			if err := binary.Write(buf, binary.LittleEndian, e.Data); err != nil {
				return fmt.Errorf("failed to write UTF-32 string: %w", err)
			}
		}
		return nil
	default:
		if e.Field.Type == Grouped {
			groupSize := uint16(len(e.GroupEntries))
			firstFieldType := uint16(e.GroupEntries[0].Field.Type)

			switch FieldType(firstFieldType) {
			case Byte:
				firstFieldType = 1
			case Short:
				firstFieldType = 2
			case Int: // TODO: Check if this is correct
				firstFieldType = 3
			case Unsigned, Long, Double, Float, DateTime: // TODO: Check if this is correct
				firstFieldType = 4
			default:
				firstFieldType = 4
			}

			err := writeFieldHeader(firstFieldType, groupSize, buf)
			if err != nil {
				return err
			}

			for _, entry := range e.GroupEntries {
				if err := binary.Write(buf, binary.LittleEndian, Fields[entry.Field.Name].Index); err != nil {
					return fmt.Errorf("failed to write field id: %w", err)
				}
			}

			for _, entry := range e.GroupEntries {
				if err := binary.Write(buf, binary.LittleEndian, entry.Data); err != nil {
					return fmt.Errorf("failed to write entry data: %w", err)
				}
			}

			return nil
		}

		var fieldSize uint16
		switch FieldType(e.Field.Type) {
		case Byte:
			fieldSize = 1
		case Short:
			fieldSize = 2
		case Int: // TODO: Check if this is correct
			fieldSize = 3
		case Unsigned, Long, Double, Float, DateTime: // TODO: Check if this is correct
			fieldSize = 4
		default:
			fieldSize = 4
		}

		err := writeFieldHeader(fieldSize, 1, buf)
		if err != nil {
			return err
		}
		if err := binary.Write(buf, binary.LittleEndian, Fields[e.Field.Name].Index); err != nil {
			return fmt.Errorf("failed to write field id: %w", err)
		}
		if err := binary.Write(buf, binary.LittleEndian, e.Data); err != nil {
			return fmt.Errorf("failed to write entry data: %w", err)
		}
		return nil
	}

	if err := binary.Write(buf, binary.LittleEndian, e.Data); err != nil {
		return fmt.Errorf("failed to write entry data: %w", err)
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
