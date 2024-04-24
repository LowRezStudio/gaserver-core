package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"sync"

	"github.com/davidlazar/go-crypto/salsa20"
	"xiloe.fr/paserver/internal/mcts"
)

const (
	MaxPacketSize = 0x7FE
	ServerAddress = "127.0.0.1:9000"
)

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
	printTestPacket()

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

	//var buffer []byte
	reader := bufio.NewReader(conn)
	var wg sync.WaitGroup
	for {
		packet, err := readPacket(reader)
		if err != nil {
			fmt.Println("Error reading packet:", err)
			break
		}

		// TODO: 0x7FE packets are split into multiple packets, need to handle this

		fmt.Printf("Received packet, size: %d, encrypted: %d\n", packet.Size, packet.Encrypted)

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

var handlers = map[string]func(mcts.Packet, net.Conn) error{
	"HELLO":                 handleHello,
	"PLAYER_SVC_USER_LOGIN": handlePlayerSVCUserLogin,
}

func processPacket(packet *mcts.Packet, wg *sync.WaitGroup, conn net.Conn) {
	defer wg.Done()

	if packet.Encrypted == 0 {
		// Process unencrypted data
		fmt.Printf("Received unencrypted data:\n%s\n", hex.Dump(packet.Data))

		// Unmarshal packet data
		err := packet.Unmarshal()
		if err != nil {
			fmt.Println("Error unmarshalling packet:", err)
			return
		}

		if packet.FunctionName == "HELLO" {
			copy(mcts.Key[:], packet.Entries[0].Data.([]byte))
			copy(mcts.IV[:], packet.Entries[1].Data.([]byte))
			mcts.Enc = salsa20.New(&mcts.Key, mcts.IV[:])
			mcts.Dec = salsa20.New(&mcts.Key, mcts.IV[:])

			fmt.Printf("Received HELLO packet, key: %s, iv: %s\n\n", hex.EncodeToString(mcts.Key[:]), hex.EncodeToString(mcts.IV[:]))

			err := handleHello(*packet, conn)
			if err != nil {
				fmt.Println("Error handling HELLO packet:", err)
				return
			}
		}

		err = handlers[packet.FunctionName](*packet, conn)
		if err != nil {
			fmt.Println("Error handling packet:", err)
			return
		}
	} else if packet.Encrypted == 1 {
		// Process encrypted data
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

		fmt.Printf("Received encrypted data:\n%s\n", hex.Dump(packet.Data))
	}
}

func printTestPacket() {
	testPacket := mcts.Packet{}
	testPacket.Data = []byte{0x00, 0xE6, 0x78, 0xBC, 0x5E, 0x03, 0x00, 0x01, 0x60, 0xBE, 0x06, 0x02, 0x00, 0x0D, 0x00, 0x0B, 0x10, 0xBD, 0x06, 0x41, 0x07, 0x7D, 0x06, 0x7E, 0x06, 0x7F, 0x06, 0x2E, 0x0A, 0x9E, 0x0A, 0x9A, 0x0A, 0x9C, 0x0A, 0x9B, 0x0A, 0x72, 0x06, 0x01, 0x00, 0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0x30, 0x43, 0x03, 0x41, 0x03, 0x00, 0x00, 0xA0, 0x41, 0x00, 0x00, 0x70, 0x42, 0x0D, 0x00, 0x0B, 0x10, 0xBD, 0x06, 0x41, 0x07, 0x7D, 0x06, 0x7E, 0x06, 0x7F, 0x06, 0x2E, 0x0A, 0x9E, 0x0A, 0x9A, 0x0A, 0x9C, 0x0A, 0x9B, 0x0A, 0x72, 0x06, 0x05, 0x00, 0x01, 0x02, 0x00, 0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0x30, 0x43, 0x03, 0x41, 0x03, 0xAD, 0xFA, 0x94, 0x41, 0xCD, 0xC7, 0x7A, 0x42, 0x01, 0x60, 0x91, 0x07, 0x02, 0x00, 0x0E, 0x00, 0x0B, 0x10, 0xBD, 0x06, 0x43, 0x07, 0x7D, 0x06, 0x7E, 0x06, 0x7F, 0x06, 0x2E, 0x0A, 0x9E, 0x0A, 0x9A, 0x0A, 0x9C, 0x0A, 0x9B, 0x0A, 0x72, 0x06, 0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0x30, 0x40, 0x07, 0x3F, 0x07, 0xE5, 0xFB, 0x9E, 0x41, 0x22, 0x8F, 0x6E, 0x42, 0x01, 0x40, 0xA2, 0x00, 0x0E, 0x94, 0x40, 0xBB, 0x03, 0x00, 0x00, 0x00, 0x0E, 0x00, 0x0B, 0x10, 0xBD, 0x06, 0x43, 0x07, 0x7D, 0x06, 0x7E, 0x06, 0x7F, 0x06, 0x2E, 0x0A, 0x9E, 0x0A, 0x9A, 0x0A, 0x9C, 0x0A, 0x9B, 0x0A, 0x72, 0x06, 0x05, 0x00, 0x01, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0x30, 0x40, 0x07, 0x3F, 0x07, 0x04, 0xB3, 0x9B, 0x41, 0xB5, 0x3F, 0x73, 0x42, 0x01, 0x40, 0xA2, 0x00, 0x3C, 0x94, 0x40, 0xBB, 0x03, 0x00, 0x00, 0x00, 0x01, 0x40, 0x53, 0x07, 0x00, 0xDD, 0x1F, 0x66, 0x00, 0x00, 0x00, 0x00}

	err := testPacket.Unmarshal()
	if err != nil {
		panic(err)
	}
	jsonData, _ := json.Marshal(testPacket)
	fmt.Printf("Unmarshalled packet: \n%s\n", jsonData)
}
