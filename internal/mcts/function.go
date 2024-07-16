package mcts

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

type Function struct {
	Header uint32
	Name   string
}

var (
	Functions     = []string{}
	FunctionIndex = map[string]uint16{}
)

func LoadFunctionsFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	Functions = []string{}
	FunctionIndex = map[string]uint16{}
	reader := io.Reader(file)

	index := uint16(0)
	for {
		var functionHeader uint32
		var functionName strings.Builder

		// Read function header
		if err := binary.Read(reader, binary.BigEndian, &functionHeader); err != nil {
			if err == io.EOF {
				break // End of file reached, stop reading
			}
			return fmt.Errorf("failed to read function header: %w", err)
		}

		// Read function name
		var char [1]byte
		for {
			if _, err := reader.Read(char[:]); err != nil {
				if err == io.EOF {
					break // End of file reached, stop reading
				}
				return fmt.Errorf("failed to read function name: %w", err)
			}
			if char[0] == 0 {
				break // Null terminator
			}
			functionName.WriteByte(char[0])
		}

		function := Function{
			Header: functionHeader,
			Name:   functionName.String(),
		}

		FunctionIndex[function.Name] = index
		Functions = append(Functions, function.Name)
		index++
	}

	return nil
}
