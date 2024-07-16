package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"

	"xiloe.fr/gaserver/internal/mcts"
)

var GServer *Server

type Server struct {
	address  string
	listener net.Listener
	clients  []*Client
	mu       sync.Mutex
}

func NewServer(address string) *Server {
	return &Server{
		address: address,
		clients: make([]*Client, 0),
	}
}

func (s *Server) start() error {
	var err error
	s.listener, err = net.Listen("tcp", s.address)
	if err != nil {
		return err
	}
	log.Println("TCP server started on:", s.address)

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}
		client := NewClient(conn, len(s.clients))
		s.mu.Lock()
		s.clients = append(s.clients, client)
		s.mu.Unlock()

		log.Printf("New connection from: %s, total clients: %d\n", conn.RemoteAddr(), len(s.clients))

		go client.handleConnection()
		go client.processPacket()
	}
}

type Client struct {
	conn       net.Conn
	index      int
	packets    chan *mcts.Packet
	playerName string
}

func NewClient(conn net.Conn, idx int) *Client {
	// TODO: make the channel size configurable
	return &Client{conn: conn,
		packets: make(chan *mcts.Packet, 100),
		index:   idx,
	}
}

// TODO: Fix this for Global Agenda
func (c *Client) handleConnection() {
	defer func() {
		c.conn.Close()
		close(c.packets)
		GServer.mu.Lock()
		defer GServer.mu.Unlock()
		GServer.clients = append(GServer.clients[:c.index], GServer.clients[c.index+1:]...)
		for i := c.index; i < len(GServer.clients); i++ {
			GServer.clients[i].index--
		}

		log.Printf("Client disconnected: %s, total clients: %d\n", c.conn.RemoteAddr(), len(GServer.clients))
	}()

	reader := bufio.NewReaderSize(c.conn, 0x802)
	for {
		packet := &mcts.Packet{}
		header := make([]byte, 4)
		_, err := reader.Read(header)
		if err != nil {
			return
		}

		size := binary.LittleEndian.Uint16(header[0:2])
		packetType := binary.BigEndian.Uint16(header[2:4])

		switch packetType {
		case 0x0000, 0x0001, 0x0801:
			// ok
		// TODO: send ack for 0x0801
		default:
			// Unknown packet, ignore
			continue
		}

		var data []byte
		if size == 0 && (packetType == 0x0000 || packetType == 0x0001 || packetType == 0x0801) {
			log.Printf("Received big packet: size:%d type:%d\n", size, packetType)
			var nextSize uint16
			for {
				// Read 0x7FE chunks until we reach a non-zero chunk and read it
				chunk := make([]byte, 0x7FE)
				_, err = reader.Read(chunk)
				if err != nil {
					return
				}

				size += 0x7FE
				data = append(data, chunk...)

				// Read the next header
				nextHeader := make([]byte, 4)
				_, err = reader.Read(nextHeader)
				if err != nil {
					return
				}

				nextSize = binary.LittleEndian.Uint16(nextHeader[0:2])
				_ = binary.BigEndian.Uint16(nextHeader[2:4])

				if nextSize > 0 {
					// Non-zero chunk, read it and break
					chunk = make([]byte, nextSize)
					_, err = reader.Read(chunk)
					if err != nil {
						return
					}
					size += nextSize
					data = append(data, chunk...)

					log.Printf("Received big packet: size:%d type:%d\n", len(data), packetType)
					break
				}
			}
		} else {
			data = make([]byte, size)
			_, err = reader.Read(data)
			if err != nil {
				return
			}
		}

		packet.Size = size
		packet.Encrypted = packetType
		packet.Data = data

		c.packets <- packet // enqueue packet
	}
}

func (c *Client) processPacket() {
	for packet := range c.packets {
		err := packet.Unmarshal()
		if err != nil {
			log.Println("Error unmarshalling packet:", err)
			continue
		}

		handler, ok := PacketHandlers[packet.FunctionName]
		if !ok {
			log.Printf("[%s] No handler found for function: %s", c.conn.RemoteAddr(), packet.FunctionName)
			continue
		}

		err = handler(packet, c)
		if err != nil {
			log.Println("Error handling packet:", err)
			continue
		}
	}
}

func main() {
	err := mcts.LoadFieldsFromFile("./data/fields.dat")
	if err != nil {
		panic(err)
	}
	err = mcts.LoadFunctionsFromFile("./data/functions.dat")
	if err != nil {
		panic(err)
	}
	log.Printf("Loaded %d fields and %d functions\n", len(mcts.Fields), len(mcts.Functions))

	fmt.Printf("Fields: %v\n\n", mcts.FieldIndex)
	fmt.Printf("Functions: %v\n", mcts.Functions)

	testPacket := &mcts.Packet{
		Data: []byte{0x84, 0x01, 0x03, 0x00, 0xB1, 0x02, 0x1F, 0x00, 0x68, 0x74, 0x74, 0x70, 0x73, 0x3A, 0x2F, 0x2F, 0x77, 0x77, 0x77, 0x2E, 0x67, 0x61, 0x70, 0x2E, 0x76, 0x69, 0x76, 0x6F, 0x78, 0x2E, 0x63, 0x6F, 0x6D, 0x2F, 0x61, 0x70, 0x69, 0x32, 0x2F, 0x2D, 0x05, 0x06, 0x00, 0x61, 0x61, 0x75, 0x73, 0x65, 0x72, 0xA8, 0x03, 0x00, 0x00},
	}

	err = testPacket.Unmarshal()
	if err != nil {
		log.Println("Error unmarshalling packet:", err)
	}

	jsonData, err := json.Marshal(testPacket)
	if err != nil {
		log.Println("Error marshalling packet:", err)
	}

	fmt.Println(string(jsonData))

	testPacket = &mcts.Packet{
		Data: []byte{0x3B, 0x00, 0x06, 0x00, 0x36, 0x05, 0x01, 0x00, 0x05, 0x01, 0x73, 0x04, 0x66, 0xC6, 0x6B, 0xEB, 0x0C, 0x8A, 0x3D, 0x4A, 0x8C, 0x39, 0xC4, 0x4B, 0xAB, 0x06, 0xC4, 0x29, 0x2D, 0x05, 0x06, 0x00, 0x61, 0x61, 0x75, 0x73, 0x65, 0x72, 0x71, 0x00, 0x54, 0x00, 0x00, 0x00, 0x0D, 0x66, 0xF3, 0x45, 0xF5, 0x97, 0xA6, 0x75, 0x0A, 0x92, 0x1D, 0x99, 0x25, 0xC2, 0xA9, 0x3E, 0x3D, 0x76, 0xBD, 0x01, 0xAA, 0x45, 0x77, 0x3B, 0x1D, 0x41, 0x5F, 0x83, 0x6D, 0xF0, 0xF4, 0xD9, 0x7C, 0xF9, 0x9D, 0xE4, 0x86, 0xBA, 0xE0, 0xBE, 0xAE, 0x94, 0x16, 0x35, 0x47, 0xE8, 0x1B, 0x16, 0xC4, 0x31, 0xD8, 0xF8, 0xD5, 0x60, 0x7C, 0x0A, 0xBB, 0xA2, 0xB8, 0xEF, 0x3D, 0x28, 0x0A, 0x04, 0xB0, 0xA3, 0xDD, 0x1F, 0x62, 0x0B, 0x92, 0xDA, 0x0C, 0x6C, 0xC7, 0x22, 0x3F, 0xBD, 0xBD, 0x04, 0x34, 0x1F, 0x4D, 0xFB, 0xDA, 0x04, 0x00, 0x00, 0x00, 0x00, 0xC5, 0x04, 0xC7, 0x8A, 0x1B, 0x05, 0x01, 0x00, 0x10, 0x01},
	}

	err = testPacket.Unmarshal()
	if err != nil {
		log.Println("Error unmarshalling packet:", err)
	}

	jsonData, err = json.Marshal(testPacket)
	if err != nil {
		log.Println("Error marshalling packet:", err)
	}

	fmt.Println(string(jsonData))

	// GServer = NewServer("127.0.0.1:9000")
	// err = GServer.start()
	// if err != nil {
	// 	log.Fatal("Error starting server:", err)
	// }
}
