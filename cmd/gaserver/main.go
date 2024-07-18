package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"flag"
	"log"
	"net"
	"os"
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

	// Max packet size including header
	reader := bufio.NewReaderSize(c.conn, 0x564)
	for {
		packet := &mcts.Packet{}
		header := make([]byte, 2)
		_, err := reader.Read(header)
		if err != nil {
			return
		}

		size := binary.LittleEndian.Uint16(header)

		var data []byte
		// TODO: Fix this for Global Agenda
		if size == 0 {
			log.Printf("Received big packet: size:%d\n", size)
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

					log.Printf("Received big packet: size:%d\n", len(data))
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
	// Process dump mode flags
	flag_dump := flag.Bool("D", false, "Dump a CPackage")
	flag_input := flag.String("i", "", "Path to input package file")
	flag_encrypted := flag.Bool("e", false, "Is encrypted")
	flag_fields := flag.String("fields", "./data/fields.dat", "Path to fields.dat")
	flag_functions := flag.String("functions", "./data/functions.dat", "Path to functions.dat")
	// Server mode flags
	flag_host := flag.String("host", "127.0.0.1:9000", "Server TCP address")
	flag.Parse()

	err := mcts.LoadFieldsFromFile(*flag_fields)
	if err != nil {
		panic(err)
	}
	err = mcts.LoadFunctionsFromFile(*flag_functions)
	if err != nil {
		panic(err)
	}
	log.Printf("Loaded %d fields and %d functions\n", len(mcts.Fields), len(mcts.Functions))

	if *flag_dump {
		if *flag_input == "" {
			log.Fatal("No package file specified")
		}

		log.Println("Dump flags:")
		log.Printf("Package   : %s\n", *flag_input)
		log.Printf("Encrypted : %t\n", *flag_encrypted)
		log.Printf("Fields    : %s\n", *flag_fields)
		log.Printf("Functions : %s\n", *flag_functions)

		if *flag_encrypted {
			log.Println("Encrypted packages are not supported yet")
			os.Exit(1)
		}

		// Read the file as a byte array
		data, err := os.ReadFile(*flag_input)
		if err != nil {
			log.Fatal(err)
		}

		// Create a new packet
		packet := &mcts.Packet{
			Data: data,
		}

		// Unmarshal the packet
		err = packet.Unmarshal()
		if err != nil {
			log.Fatal(err)
		}

		// Dump the json data
		jsonData, err := json.MarshalIndent(packet, "", "  ")
		if err != nil {
			log.Fatal(err)
		}

		err = os.WriteFile(*flag_input+".json", jsonData, 0644)
		if err != nil {
			log.Fatal(err)
		}

		os.Exit(0)
	}

	// Flags
	log.Println("Server flags:")
	log.Printf("Host      : %s\n", *flag_host)
	log.Printf("Fields    : %s\n", *flag_fields)
	log.Printf("Functions : %s\n", *flag_functions)

	// testPacket := &mcts.Packet{
	// 	Data: []byte{0x39, 0x00, 0x0F, 0x00, 0x41, 0x02, 0x00, 0x00, 0x00, 0x00, 0xA9, 0x02,
	// 		0x6E, 0x05, 0x00, 0x00, 0xB5, 0x00, 0x50, 0xC9, 0x2A, 0x00, 0xC5, 0x03,
	// 		0x0B, 0x00, 0x72, 0x65, 0x61, 0x6C, 0x6C, 0x79, 0x6C, 0x6F, 0x6E, 0x67,
	// 		0x6E, 0x27, 0x03, 0x00, 0x00, 0x00, 0x00, 0xDF, 0x03, 0x37, 0x02, 0x00,
	// 		0x00, 0xC2, 0x00, 0x05, 0x00, 0x32, 0x32, 0x39, 0x37, 0x36, 0x03, 0x03,
	// 		0x0F, 0x00, 0x00, 0x00, 0x85, 0x04, 0x00, 0x00, 0x00, 0x00, 0x1F, 0x00,
	// 		0x6C, 0x40, 0x01, 0x00, 0x29, 0x00, 0x86, 0x70, 0x00, 0x00, 0x88, 0x03,
	// 		0x00, 0x24, 0x00, 0x09, 0x00, 0x43, 0x79, 0x62, 0x65, 0x72, 0x50, 0x75,
	// 		0x6E, 0x6B, 0x2C, 0x00, 0x05, 0x00, 0x42, 0x6F, 0x75, 0x6E, 0x64, 0xBF,
	// 		0x00, 0x02, 0x00, 0x23, 0x29, 0x6B, 0x96, 0x82, 0x4D},
	// }
	//
	// err = testPacket.Unmarshal()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	//
	// jsonData, err := json.Marshal(testPacket)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	//
	// log.Println(string(jsonData))

	GServer = NewServer(*flag_host)
	err = GServer.start()
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
}
