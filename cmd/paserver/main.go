package main

import (
	"bufio"
	"context"
	"crypto/cipher"
	"encoding/binary"
	"log"
	"net"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"xiloe.fr/paserver/internal/mcts"
)

type Server struct {
	address     string
	listener    net.Listener
	clients     []*Client
	mongoClient *mongo.Client
}

func newServer(address string, c *mongo.Client) *Server {
	return &Server{address: address, mongoClient: c}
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
		client := newClient(conn)
		s.clients = append(s.clients, client)

		// Handle the incomming packets
		go client.handleConnection()
		// Processes the client's packets
		go s.processPacket(client)
	}
}

func (s *Server) processPacket(client *Client) {
	for packet := range client.packets {
		if (packet.Encrypted == 0x0001 || packet.Encrypted == 0x0801) && len(packet.Data) >= 5 {
			// TODO: Figure out 0x0801 encrypted packets
			if packet.Encrypted == 0x0801 && len(packet.Data) >= 15 {
				packet.Size -= 8
				packet.Data = packet.Data[:len(packet.Data)-8]
			}
			packet.Decrypt(client.dec)
		}

		err := packet.Unmarshal()
		if err != nil {
			log.Println("Error unmarshalling packet:", err)
			continue
		}

		handler, ok := PacketHandlers[packet.FunctionName]
		if !ok {
			log.Printf("[%s] No handler found for function: %s", client.conn.RemoteAddr(), packet.FunctionName)
			continue
		}

		err = handler(packet, client)
		if err != nil {
			log.Println("Error handling packet:", err)
			continue
		}
	}
}

type Client struct {
	conn    net.Conn
	packets chan *mcts.Packet
	enc     cipher.Stream
	dec     cipher.Stream
}

func newClient(conn net.Conn) *Client {
	// TODO: make the channel size configurable
	return &Client{conn: conn, packets: make(chan *mcts.Packet, 100)}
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
	}
}

func main() {
	mongoClient, err := mongo.Connect(context.TODO(), options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		panic(err)
	}
	log.Println("Connected to MongoDB!")

	err = mcts.LoadFieldsFromFile("./data/fields.dat")
	if err != nil {
		panic(err)
	}
	err = mcts.LoadFunctionsFromFile("./data/functions.dat")
	if err != nil {
		panic(err)
	}
	log.Printf("Loaded %d fields and %d functions\n", len(mcts.Fields), len(mcts.Functions))

	server := newServer(":9000", mongoClient)
	err = server.start()
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
}
