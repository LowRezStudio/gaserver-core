package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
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

type Client struct {
	conn   net.Conn
	server *Server
}

type Server struct {
	clients  []*Client
	lock     sync.Mutex
	listener net.Listener
}

func (s *Server) addClient(client *Client) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.clients = append(s.clients, client)
}

func main() {
	err := mcts.LoadFieldsFromFile("./fields.dat")
	if err != nil {
		panic(err)
	}
	err = mcts.LoadFunctionsFromFile("./functions.dat")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Loaded %d fields and %d function\n", len(mcts.Fields), len(mcts.Functions))

	// data := []byte{0x00, 0x9b, 0xf9, 0xb3, 0x08, 0x03, 0x00, 0x04, 0xa0, 0xdf, 0x02, 0x07, 0x00, 0x68, 0x00, 0x65, 0x00, 0x6c, 0x00, 0x6c, 0x00, 0x6f, 0x00, 0x20, 0x00, 0x21, 0x00, 02, 0x10, 0xaa, 0x00, 0x8a, 0x02, 0x0f, 0x01}

	// testPacket := &mcts.Packet{
	// 	Data: data,
	// }
	// err = testPacket.Unmarshal()
	// if err != nil {
	// 	fmt.Println("Error unmarshalling packet:", err)
	// 	return
	// }
	// jsonData, _ := json.Marshal(testPacket)
	// fmt.Printf("Unmarshalled packet: %s\n", jsonData)

	server := &Server{}
	err = server.startServer(ServerAddress)
	if err != nil {
		fmt.Println("Error starting server:", err)
		os.Exit(1)
	}
}

func (s *Server) startServer(address string) error {
	var err error
	s.listener, err = net.Listen("tcp", address)
	if err != nil {
		return err
	}
	fmt.Println("Server listening on", address)

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			fmt.Println("Failed to accept connection:", err)
			continue
		}
		client := &Client{conn: conn, server: s}
		s.addClient(client)
		go client.handleConnection()
	}
}

func (c *Client) handleConnection() {
	defer c.conn.Close()
	for {
		packet := &mcts.Packet{}
		reader := bufio.NewReader(c.conn)

		header := make([]byte, 4)
		_, err := reader.Read(header)
		if err != nil {
			return
		}

		size := binary.LittleEndian.Uint16(header[0:2])
		packetType := binary.BigEndian.Uint16(header[2:4])

		data := make([]byte, size)
		_, err = reader.Read(data)
		if err != nil {
			return
		}

		packet.Size = size
		packet.Encrypted = packetType
		packet.Data = data

		if packet.Encrypted != 0x0001 && packet.Encrypted != 0x0000 && packet.Encrypted != 0x0801 {
			continue
		}

		if packet.Encrypted == 0x0001 {
			packet.Decrypt()
		}

		if packet.Encrypted == 0x0801 {
			// remove the last 8 bytes (what are those?)
			//fmt.Println("full packet:", hex.EncodeToString(packet.Data))
			packet.Data = packet.Data[:len(packet.Data)-8]
			//fmt.Println("lobotomized packet:", hex.EncodeToString(packet.Data))

			packet.Decrypt()
		}

		//fmt.Println("Received packet:", hex.EncodeToString(packet.Data))

		c.processPacket(packet)
	}
}

func (c *Client) processPacket(packet *mcts.Packet) {
	err := packet.Unmarshal()
	if err != nil {
		fmt.Println("Error unmarshalling packet:", err)
		return
	}

	if packet.FunctionName == "HELLO" {
		copy(mcts.Key[:], packet.Entries["KEY"].Value.([]byte))
		copy(mcts.IV[:], packet.Entries["IV"].Value.([]byte))
		mcts.Enc = salsa20.New(&mcts.Key, mcts.IV[:])
		mcts.Dec = salsa20.New(&mcts.Key, mcts.IV[:])
		fmt.Printf("Received HELLO packet, key: %s, iv: %s\n", hex.EncodeToString(mcts.Key[:]), hex.EncodeToString(mcts.IV[:]))
	}

	handler, ok := handlers[packet.FunctionName]
	if !ok {
		fmt.Println("No handler found for function", packet.FunctionName)
		return
	}

	err = handler(packet, &c.conn)
	if err != nil {
		fmt.Println("Error handling packet:", err)
	}
}
