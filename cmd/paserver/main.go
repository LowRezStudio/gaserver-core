package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"xiloe.fr/paserver/cmd/paserver/handlers"
	"xiloe.fr/paserver/internal/mcts"
)

const (
	MaxPacketSize = 0x7FE
	ServerAddress = "127.0.0.1:9000"
)

type Client struct {
	conn     net.Conn
	server   *Server
	packets  chan *mcts.Packet
	pktCount int
	// enc     *cipher.Stream
	// dec     *cipher.Stream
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

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		panic(err)
	}
	fmt.Println("Connected to MongoDB")

	cur, err := client.Database("paserver").Collection("maps").Find(context.Background(), bson.D{})
	if err != nil {
		panic(err)
	}
	defer cur.Close(context.Background())
	for cur.Next(context.Background()) {
		var result bson.M
		err := cur.Decode(&result)
		if err != nil {
			panic(err)
		}
		fmt.Println(result)
	}
	if err := cur.Err(); err != nil {
		panic(err)
	}

	// data := []byte{0x00, 0x0F, 0xF3, 0xE2, 0x53, 0x02, 0x00, 0x01, 0x60, 0x3F, 0x01, 0x01, 0x00, 0x0D, 0x00, 0x08, 0x10, 0x76, 0x0B, 0x90, 0x02, 0x54, 0x02, 0x90, 0x03, 0x75, 0x0B, 0x6D, 0x02, 0x8B, 0x03, 0x54, 0x03, 0x01, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x03, 0x20, 0x86, 0x0C, 0x68, 0x02, 0x6E, 0x02, 0x48, 0x01, 0x50, 0x5A, 0x02, 0x2A, 0x02, 0x40, 0xA2, 0x00, 0xBF, 0x04, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xDA, 0x34, 0x92, 0xFF, 0x25, 0x94, 0xDA, 0x01, 0x01, 0x40, 0x0B, 0x00, 0x32, 0xCF, 0x03, 0x00, 0x09, 0x00, 0x00, 0x00}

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
		if packet.Encrypted == 0x0801 && len(packet.Data) >= 15 {
			packet.Size -= 8
			packet.Data = packet.Data[:len(packet.Data)-8]
		}
		packet.Decrypt()
	}

	err := packet.Unmarshal()
	if err != nil {
		fmt.Println("Error unmarshalling packet:", err)
		return
	}

	handler, ok := handlers.Handlers[packet.FunctionName]
	if !ok {
		fmt.Println("No handler found for function", packet.FunctionName)
		return
	}

	err = handler(packet, &client.conn)
	if err != nil {
		fmt.Println("Error handling packet:", err)
	}
}
