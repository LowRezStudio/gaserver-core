package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"sync"

	"xiloe.fr/paserver/internal/mcts"
	"xiloe.fr/paserver/internal/salsa20"
)

const (
	MaxPacketSize = 0x7FE
	ServerAddress = "127.0.0.1:9000"
)

var handlers = map[string]func(mcts.Packet, net.Conn) error{
	"PING":                  handlePing,
	"HELLO":                 handleHello,
	"PLAYER_SVC_USER_LOGIN": handlePlayerSVCUserLogin,
}

func main() {
	err := mcts.LoadFieldsFromFile("C:\\Program Files (x86)\\Steam\\steamapps\\common\\Paladins\\Binaries\\Win64\\fields.dat")
	if err != nil {
		panic(err)
	}
	err = mcts.LoadFunctionsFromFile("C:\\Program Files (x86)\\Steam\\steamapps\\common\\Paladins\\Binaries\\Win64\\functions.dat")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Loaded %d fields and %d function\n", len(mcts.Fields), len(mcts.Functions))

	// TODO: Remove this
	//printTestPacket(false)
	// packet, err := printTestMarshalledPacked()
	// if err != nil {
	// 	fmt.Println("Error marshalling packet:", err)
	// 	return
	// }
	// fmt.Printf("Marshalled packet:\n%s\n", hex.EncodeToString(packet))

	listener, err := net.Listen("tcp", ServerAddress)
	if err != nil {
		fmt.Println("Error listening:", err.Error())
		return
	}
	defer listener.Close()
	fmt.Println("Listening on " + ServerAddress)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting: ", err.Error())
			return
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	var wg sync.WaitGroup
	for {
		packet, err := readPacket(reader)
		if err != nil {
			fmt.Println("Error reading packet:", err)
			break
		}

		// TODO: 0x7FE packets are split into multiple packets, need to handle this
		// probably not on the client side, but on the server side

		//skip it for now (but fr wtf are those??)
		if packet.Encrypted == 0x0801 {
			//fmt.Printf("Received packet, size: %d, encrypted: %04X (wtf is this packet??)\n", packet.Size, packet.Encrypted)
			continue
		}

		fmt.Printf("Received packet, size: %d, encrypted: %04X\n", packet.Size, packet.Encrypted)

		wg.Add(1)
		go processPacket(packet, &wg, conn)
	}
	wg.Wait()
}

func readPacket(reader *bufio.Reader) (*mcts.Packet, error) {
	header := make([]byte, 4)
	_, err := reader.Read(header)
	if err != nil {
		return nil, err
	}

	size := binary.LittleEndian.Uint16(header[0:2])
	packetType := binary.BigEndian.Uint16(header[2:4])

	data := make([]byte, size)
	_, err = reader.Read(data)
	if err != nil {
		return nil, err
	}

	return &mcts.Packet{
		Size:      size,
		Encrypted: packetType,
		Data:      data,
	}, nil
}

func processPacket(packet *mcts.Packet, wg *sync.WaitGroup, conn net.Conn) {
	defer wg.Done()

	if packet.Encrypted == 0x0000 {
		err := packet.Unmarshal()
		if err != nil {
			fmt.Println("Error unmarshalling packet:", err)
			return
		}

		if packet.FunctionName == "HELLO" {
			keyBytes, ok := packet.Entries[0].Data.([]byte)
			if !ok {
				fmt.Printf("invalid data type: expected []byte, got %T\n", keyBytes)
				return
			}
			ivBytes, ok := packet.Entries[1].Data.([]byte)
			if !ok {
				fmt.Printf("invalid data type: expected []byte, got %T\n", ivBytes)
				return
			}
			copy(mcts.Key[:], keyBytes)
			copy(mcts.IV[:], ivBytes)
			copy(mcts.DecKey[:], keyBytes)
			copy(mcts.DecIV[:], ivBytes)
			mcts.Enc = salsa20.New(&mcts.Key, mcts.IV[:], "Enc")
			mcts.Dec = salsa20.New(&mcts.DecKey, mcts.DecIV[:], "Dec")

			fmt.Printf("Received HELLO packet, key: %s, iv: %s\n\n", hex.EncodeToString(mcts.Key[:]), hex.EncodeToString(mcts.IV[:]))
		}

		err = handlers[packet.FunctionName](*packet, conn)
		if err != nil {
			fmt.Println("Error handling packet:", err)
			return
		}
	} else if packet.Encrypted == 0x0001 {
		packet.Decrypt()
		err := packet.Unmarshal()
		if err != nil {
			fmt.Println("Error unmarshalling packet:", err)
			return
		}

		err = handlers[packet.FunctionName](*packet, conn)
		if err != nil {
			fmt.Println("Error handling packet:", err)
			return
		}
	}
	// TODO: figure out what the fuck packet.Encrypted == 0x0801 is ??
}

func printTestPacket(file bool) {
	testPacket := mcts.Packet{}
	testPacket.Data = []byte{0x00, 0xF1, 0x36, 0x22, 0xF6, 0x01, 0x00, 0x01, 0x30, 0xDB, 0x04, 0x11, 0xB3, 0x18, 0x01}

	err := testPacket.Unmarshal()
	if err != nil {
		panic(err)
	}
	jsonData, _ := json.Marshal(testPacket)

	// save to testPacket.json
	if file {
		err = os.WriteFile("testPacket.json", jsonData, 0644)
		if err != nil {
			panic(err)
		}
	} else {
		fmt.Printf("Unmarshalled packet: \n%s\n", jsonData)
	}
}

func printTestMarshalledPacked() ([]byte, error) {
	packet := mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "PLAYER_SVC_USER_LOGIN_RESPONSE",
		Entries: []mcts.Entry{
			{
				Field: mcts.Field{
					Type: mcts.String,
					Name: "PLAYER_NAME",
				},
				Data:  "Xiloe test !",
				UTF32: true,
			},
			{
				Field: mcts.Field{
					Type: mcts.Grouped,
				},
				GroupEntries: []mcts.Entry{
					{
						Field: mcts.Field{
							Type: mcts.Byte,
							Name: "SUCCESS",
						},
						Data: uint8(1),
					},
				},
			},
			{
				Field: mcts.Field{
					Type: mcts.Grouped,
				},
				GroupEntries: []mcts.Entry{
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "PORTAL_ID",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "LEVEL",
						},
						Data: uint32(420),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "LANG_ID",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "AVAILABLE_LOGIN_BONUS_CLAIMS",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "LOGIN_BONUS_DAY",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "AUTHENTICATION_TYPE",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "LOGIN_PROCESS",
						},
						Data: uint32(11),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "TOKEN_VALUE",
						},
						Data: uint32(69420),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "XP_LEVEL",
						},
						Data: uint32(500),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "XP_VALUE",
						},
						Data: uint32(500),
					},
				},
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		fmt.Println("Error marshalling packet:", err)
		return net.IPv4allrouter, err
	}

	return data, nil
}
