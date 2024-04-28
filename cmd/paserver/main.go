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

	testPacket := &mcts.Packet{
		FunctionName: "PLAYER_SVC_USER_LOGIN",
		Encrypted:    0x0001,
		Entries: map[string]*mcts.Entry{
			"ALLOW_CROSSPLAY_FLAG_CLIENT_TYPE": {
				Type:  mcts.Byte,
				Value: 2,
			},
			"ALLOW_CROSSPLAY_FLAG_INPUT_TYPE": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"ANTICHEAT_FLAG": {
				Type:  mcts.Int,
				Value: 1,
			},
			"CLIENT_TYPE": {
				Type:  mcts.Int,
				Value: 1,
			},
			"DATA_SET_AUTH": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"AUTH_BLOB": {
									Type:  mcts.Blob,
									Value: []byte{0x3A, 0xC6, 0xBF, 0x53, 0x6A, 0xD4, 0xA8, 0x13, 0x83, 0x66, 0x63, 0x53, 0x9A, 0x7F, 0x85, 0x01},
								},
								"PORTAL_ID": {
									Type:  mcts.Int,
									Value: 1,
								},
								"PORTAL_IDENTITY": {
									Type:  mcts.String,
									Value: "xixiloe",
								},
							},
						},
					},
				},
			},
			"EXE_32BIT_FLAG": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"GAME_VERSION": {
				Type:  mcts.String,
				Value: "7.2.5606.5",
			},
			"INPUT_TYPE": {
				Type:  mcts.Int,
				Value: 1,
			},
			"LOGIN_COUNT": {
				Type:  mcts.Int,
				Value: 0,
			},
		},
	}
	data, err := testPacket.Marshal()
	if err != nil {
		fmt.Println("Error marshalling packet:", err)
		return
	}
	testPacket.Data = data
	fmt.Printf("Marshalled packet: %s\n", hex.EncodeToString(testPacket.Data))

	// TODO: Unmarshal the packet
	testPacket2 := &mcts.Packet{
		Data: testPacket.Data,
	}
	err = testPacket2.Unmarshal()
	if err != nil {
		fmt.Println("Error unmarshalling packet:", err)
		return
	}
	jsonData, _ := json.Marshal(testPacket2)
	fmt.Printf("Unmarshalled packet: %s\n", jsonData)
	// err = os.WriteFile("packet.json", jsonData, 0644)

	// testPacket := mcts.Packet{}
	// testPacket.Data = []byte{0x00, 0x0F, 0xF3, 0xE2, 0x53, 0x02, 0x00, 0x01, 0x60, 0x3F, 0x01, 0x01, 0x00, 0x0D, 0x00, 0x09, 0x10, 0x86, 0x0C, 0x76, 0x0B, 0x90, 0x02, 0x54, 0x02, 0x90, 0x03, 0x75, 0x0B, 0x6D, 0x02, 0x8B, 0x03, 0x54, 0x03, 0x1B, 0x01, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x02, 0x20, 0x68, 0x02, 0x6E, 0x02, 0x50, 0x5A, 0x02, 0x2A, 0x02, 0x40, 0xA2, 0x00, 0xBF, 0x04, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xC8, 0x84, 0xF9, 0x08, 0x0B, 0x92, 0xDA, 0x01, 0x01, 0x40, 0x0B, 0x00, 0x9C, 0x8F, 0xCE, 0x2B, 0x09, 0x00, 0x00, 0x00}
	// testPacket.Unmarshal()
	// jsonData, _ := json.Marshal(testPacket)
	// fmt.Printf("Unmarshalled packet: \n%s\n", jsonData)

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

		fmt.Println("Received packet:", hex.EncodeToString(packet.Data))

		if packet.Encrypted == 0x0801 {
			continue
		}

		if packet.Encrypted == 0x0001 {
			packet.Decrypt()
		}

		c.processPacket(packet)
	}
}

func (c *Client) processPacket(packet *mcts.Packet) {
	// err := packet.Unmarshal()
	// if err != nil {
	// 	fmt.Println("Error unmarshalling packet:", err)
	// 	return
	// }

	// if packet.FunctionName == "HELLO" {
	// 	copy(mcts.Key[:], packet.Entries["KEY"].Value.([]byte))
	// 	copy(mcts.IV[:], packet.Entries["IV"].Value.([]byte))
	// 	mcts.Enc = salsa20.New(&mcts.Key, mcts.IV[:])
	// 	mcts.Dec = salsa20.New(&mcts.Key, mcts.IV[:])
	// 	fmt.Printf("Received HELLO packet, key: %s, iv: %s\n", hex.EncodeToString(mcts.Key[:]), hex.EncodeToString(mcts.IV[:]))
	// }

	// handler, ok := handlers[packet.FunctionName]
	// if !ok {
	// 	fmt.Println("No handler found for function", packet.FunctionName)
	// 	return
	// }

	// err = handler(packet, &c.conn)
	// if err != nil {
	// 	fmt.Println("Error handling packet:", err)
	// }
}
