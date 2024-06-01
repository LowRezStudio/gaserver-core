package main

import (
	"bufio"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"log"
	"net"
	"os"
	"sync"

	"xiloe.fr/paserver/internal/mcts"
)

const (
	ServerAddress = "127.0.0.1:9000"
)

type Client struct {
	conn     net.Conn
	server   *Server
	packets  chan *mcts.Packet
	pktCount int
	enc      *cipher.Stream
	dec      *cipher.Stream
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
	err := mcts.LoadFieldsFromFile("./data/fields.dat")
	if err != nil {
		panic(err)
	}
	err = mcts.LoadFunctionsFromFile("./data/functions.dat")
	if err != nil {
		panic(err)
	}
	log.Printf("Loaded %d fields and %d function\n", len(mcts.Fields), len(mcts.Functions))

	server := &Server{}
	err = server.startServer(ServerAddress)
	if err != nil {
		log.Println("Error starting server:", err)
		os.Exit(1)
	}
}

func (s *Server) startServer(address string) error {
	var err error
	s.listener, err = net.Listen("tcp", address)
	if err != nil {
		return err
	}
	log.Println("Server listening on", address)

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}
		client := &Client{conn: conn, server: s, packets: make(chan *mcts.Packet, 100)}
		s.addClient(client)
		go client.handleConnection()
		go s.processPacket(client)
	}
}

func (c *Client) handleConnection() {
	defer c.conn.Close()
	defer close(c.packets)

	reader := bufio.NewReader(c.conn)
	for {
		packet := &mcts.Packet{}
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

		switch packet.Encrypted {
		case 0x0000, 0x0001, 0x0801:
			// ok
		default:
			// Unknown packet, ignore
			continue
		}

		c.packets <- packet // enqueue packet
		c.pktCount++
	}
}

func (s *Server) processPacket(client *Client) {
	for packet := range client.packets {
		s.handlePacket(client, packet)
		client.pktCount--
	}
}

func (s *Server) handlePacket(client *Client, packet *mcts.Packet) {
	if (packet.Encrypted == 0x0001 || packet.Encrypted == 0x0801) && len(packet.Data) >= 5 {
		// Encrypted
		// TODO: for 0x0801, keep the last 8bytes and next 0801 response will include it += 1 (or something like that)
		if packet.Encrypted == 0x0801 && len(packet.Data) >= 15 {
			packet.Size -= 8
			packet.Data = packet.Data[:len(packet.Data)-8]
		}
		packet.Decrypt()
	}

	log.Println("[DEBUG] Raw packet:", packet.Size, packet.Encrypted, hex.EncodeToString(packet.Data))

	err := packet.Unmarshal()
	if err != nil {
		log.Println("Error unmarshalling packet:", err)
		return
	}

	// TODO: re implement this
	// handler, ok := handlers.Handlers[packet.FunctionName]
	// if !ok {
	// 	log.Println("No handler found for function", packet.FunctionName)
	// 	return
	// }

	// err = handler(packet, &client.conn)
	// if err != nil {
	// 	log.Println("Error handling packet:", err)
	// }
}
