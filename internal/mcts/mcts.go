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
	Header       uint16
	Field        Field
	UTF32        bool
	Data         any
	GroupEntries []Entry
	RowSets      []RowSet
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
		Header       uint16   `json:"-"`
		Field        Field    `json:"field,omitempty"`
		UTF32        bool     `json:"utf32,omitempty"`
		Data         any      `json:"data,omitempty"`
		GroupEntries []Entry  `json:"group_data,omitempty"`
		RowSets      []RowSet `json:"rowsets,omitempty"`
	}{
		Header:       e.Header,
		Field:        e.Field,
		UTF32:        e.UTF32,
		Data:         e.ReadData(),
		GroupEntries: e.GroupEntries,
		RowSets:      e.RowSets,
	})
}

// TODO: Remove because of the any type
func (e *Entry) ReadData() any {
	switch e.Field.Type {
	case Double, Float:
		if len(e.Data.([]byte)) < 4 { // Not sure if this is correct
			return 0
		}
		if len(e.Data.([]byte)) == 4 {
			return math.Float32frombits(binary.LittleEndian.Uint32(e.Data.([]byte)))
		}
		return math.Float64frombits(binary.LittleEndian.Uint64(e.Data.([]byte)))
	case DateTime:
		var low, high uint32
		low = binary.LittleEndian.Uint32(e.Data.([]byte)[:4])
		high = binary.LittleEndian.Uint32(e.Data.([]byte)[4:])
		return utils.FiletimeToTime(low, high).String()
	case Guid:
		return fmt.Sprintf("%08X-%04X-%04X-%04X-%012X", e.Data.([]byte)[0:4], e.Data.([]byte)[4:6], e.Data.([]byte)[6:8], e.Data.([]byte)[8:10], e.Data.([]byte)[10:])
	case String: // TODO: Handle UTF-32 and UTF-16
		if e.UTF32 {
			str, _ := utils.UTF32toUTF8(e.Data.([]byte))
			return str
		}
		str, _ := utils.UTF16toUTF8(e.Data.([]byte))
		return str
	case Byte, Unsigned, Short, Int, Long, Id, AccountId, CharacterId, ClanId, InstanceId, MatchId, PlayerId, QueueId, ServerId, TeamId:
		switch len(e.Data.([]byte)) {
		case 1:
			return uint8(e.Data.([]byte)[0])
		case 2:
			return binary.LittleEndian.Uint16(e.Data.([]byte))
		case 4:
			return binary.LittleEndian.Uint32(e.Data.([]byte))
		case 8:
			return binary.LittleEndian.Uint64(e.Data.([]byte))
		}
	default:
		return e.Data
	}
	return nil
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
		var rowCount uint32
		for _, rowSet := range e.RowSets {
			rowCount += rowSet.RowCount
		}

		if rowCount > math.MaxUint16 {
			if err := binary.Write(buf, binary.LittleEndian, uint16(0xFFFF)); err != nil {
				return fmt.Errorf("failed to write row count: %w", err)
			}

			if err := binary.Write(buf, binary.LittleEndian, rowCount); err != nil {
				return fmt.Errorf("failed to write row count: %w", err)
			}
		} else {
			if err := binary.Write(buf, binary.LittleEndian, uint16(rowCount)); err != nil {
				return fmt.Errorf("failed to write row count: %w", err)
			}
		}

		for _, rowSet := range e.RowSets {
			for _, row := range rowSet.Rows {
				if err := binary.Write(buf, binary.LittleEndian, row.EntryCount); err != nil {
					return fmt.Errorf("failed to write entry count: %w", err)
				}

				for _, entry := range row.Entries {
					if err := entry.Marshal(buf); err != nil {
						return err
					}
				}
			}
		}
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
		switch e.Data.(type) {
		case string:
			strLength = uint16(utf8.RuneCountInString(e.Data.(string)))
			if e.UTF32 {
				fieldParam = 3
			}
		default:
			strLength = uint16(len(e.Data.([]byte)) / 2)
			if e.UTF32 {
				fieldParam = 3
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

		if e.UTF32 {
			switch e.Data.(type) {
			case string:
				utf32 := utils.UTF8toUTF32(e.Data.(string))
				if err := binary.Write(buf, binary.LittleEndian, utf32); err != nil {
					return fmt.Errorf("failed to write UTF-32 string: %w", err)
				}
			default:
				if err := binary.Write(buf, binary.LittleEndian, e.Data); err != nil {
					return fmt.Errorf("failed to write UTF-32 string: %w", err)
				}
			}

		} else {
			switch e.Data.(type) {
			case string:
				utf16, _ := utils.UTF8toUTF16(e.Data.(string))
				if err := binary.Write(buf, binary.LittleEndian, utf16); err != nil {
					return fmt.Errorf("failed to write UTF-16 string: %w", err)
				}
			default:
				if err := binary.Write(buf, binary.LittleEndian, e.Data); err != nil {
					return fmt.Errorf("failed to write UTF-32 string: %w", err)
				}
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
			case Int, Float: // TODO: Check if this is correct
				firstFieldType = 3
			case Unsigned, Long, Double, DateTime: // TOFIX: Unsigned not sure ?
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

		// TODO: use the any type for data
		for _, entry := range _entries {
			entry.Data = make([]byte, readSize[headerType])
			dataBytes, ok := entry.Data.([]byte)
			if !ok {
				return nil, errors.New("failed to convert entry data to byte slice")
			}
			if err := binary.Read(reader, binary.LittleEndian, &dataBytes); err != nil {
				return nil, fmt.Errorf("failed to read entry data: %w", err)
			}
			entry.Data = dataBytes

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

		entry.RowSets = append(entry.RowSets, RowSet{
			RowCount: rowCount,
			Rows:     rows,
		})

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
