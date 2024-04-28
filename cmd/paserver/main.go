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
	"time"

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

	packet := &mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "PLAYER_SVC_USER_LOGIN_RESPONSE",
		Entries: map[string]*mcts.Entry{
			"SUCCESS": {
				Type:  mcts.Byte,
				Value: uint8(1),
			},
			"AB_GROUP": {
				Type:  mcts.Int,
				Value: uint32(2),
			},
			"ACCESS_TOKEN": {
				Type:  mcts.String,
				Value: "3a8b9cc13e7d4fb7aeef059ea572fcb1",
				UTF32: true,
			},
			"ACCOUNT_CREATED_DATETIME": {
				Type:  mcts.DateTime,
				Value: time.Now().UnixNano() - 86400000000000, // TODO: Change this to whatever the account creation date is
			},
			"ACCOUNT_ID": {
				Type:  mcts.AccountId,
				Value: uint64(1000000001), // Starts at 1000000000
			},
			"AFK_TIMEOUT_SEC": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"AUTHENTICATION_TYPE": {
				Type:  mcts.Int,
				Value: uint32(1),
			},
			"AVAILABLE_LOGIN_BONUS_CLAIMS": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"AVATAR_ITEM_ID": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"BOOST_REMAINING_SECS": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"CHARACTER_ID": {
				Type:  mcts.CharacterId,
				Value: uint64(0),
			},
			"CLAN_ID": {
				Type:  mcts.ClanId,
				Value: uint64(0),
			},
			"CLAN_NAME": {
				Type:  mcts.String,
				Value: "",
			},
			"CONNECTION_HANDLE": {
				Type:  mcts.Int,
				Value: uint32(759058),
			},
			"CREDIT_VALUE": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"CURRENCY_CODE": {
				Type:  mcts.String,
				Value: "EUR",
				UTF32: true,
			},
			"DEFAULT_SITE_FLAG": {
				Type:  mcts.Byte,
				Value: uint8(0),
			},
			"DISCONNECT_ON_PING_TIMEOUT_SECS": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"DURATION": {
				Type:  mcts.Int,
				Value: uint32(86400),
			},
			"EARNING_ADJUSTMENT": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"EMAIL": {
				Type:  mcts.String,
				Value: "xiloe@hirez.net",
				UTF32: true,
			},
			"EVENT_POINTS": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			// Hangs the client
			// "EXPIRATION_DATETIME": {
			// 	Type:  mcts.DateTime,
			// 	Value: time.Now().UnixNano() + 86400000000000, // 1 day
			// },
			"GAG_TIMEOUT_SECS": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"GAG_TYPE_VALUE_ID": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"GAME_BITS": {
				Type:  mcts.Long,
				Value: uint64(17201177612),
			},
			"GOODWILL_POINTS": {
				Type:  mcts.Unsigned,
				Value: uint32(0),
			},
			"JSON_CONFIG_URL": {
				Type:  mcts.String,
				Value: "",
			},
			"LANG_ID": {
				Type:  mcts.Int,
				Value: uint32(1),
			},
			"LEVEL": {
				Type:  mcts.Int,
				Value: uint32(5),
			},
			"LOCKOUT_MINUTES": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"LOGIN_BONUS_DAY": {
				Type:  mcts.Int,
				Value: uint32(1),
			},
			// "LOGIN_BONUS_RECEIVED_DATETIME": {
			// 	Type:  mcts.DateTime,
			// 	Value: time.Now().UnixNano() - 86400, // 1 day ago
			// },
			// "LOGIN_PROCESS": {
			// 	Type:  mcts.Int,
			// 	Value: 11,
			// },
			// "LOG_CLIENT_TICK_STATS": {
			// 	Type:  mcts.Int,
			// 	Value: 0,
			// },
			// "MAP_TYPE": {
			// 	Type:  mcts.Int,
			// 	Value: uint32(0),
			// },
			// "NET_ACCESS_FLAGS": {
			// 	Type:  mcts.Long,
			// 	Value: uint64(549755813888),
			// },
			// "ONLINE_SECS": {
			// 	Type:  mcts.Int,
			// 	Value: 4259,
			// },
			"PLAYER_ID": {
				Type:  mcts.PlayerId,
				Value: uint64(10000000001), // Starts at 10000000000
			},
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "Xiloe",
				UTF32: true,
			},
			"PORTAL_ID": {
				Type:  mcts.Int,
				Value: uint32(1),
			},
			"PORTAL_IDENTITY": {
				Type:  mcts.String,
				Value: "",
			},
			// "PRIVACY_FLAG": {
			// 	Type:  mcts.Byte,
			// 	Value: 0,
			// },
			// // "PUNISH_POINTS": {
			// // 	Type:  mcts.Float,
			// // 	Value: 0.0,
			// // },
			// "PUNISH_STATE_VALUE_ID": {
			// 	Type:  mcts.Int,
			// 	Value: 11226,
			// },
			// "RECOMMENDED_LOOT_ITEM_1": {
			// 	Type:  mcts.Int,
			// 	Value: 0,
			// },
			// "RECOMMENDED_LOOT_ITEM_2": {
			// 	Type:  mcts.Int,
			// 	Value: 0,
			// },
			// "RECOMMENDED_LOOT_ITEM_3": {
			// 	Type:  mcts.Int,
			// 	Value: 0,
			// },
			// "RECOMMENDED_LOOT_ITEM_4": {
			// 	Type:  mcts.Int,
			// 	Value: 0,
			// },
			// // "SESSION_GUID": {
			// // 	Type:  mcts.Guid,
			// // 	Value: []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			// // },
			// // "START_OF_DAY": {
			// // 	Type:  mcts.DateTime,
			// // 	Value: time.Now().UnixNano() - 3600,
			// // },
			// "STATUS": {
			// 	Type:  mcts.String,
			// 	Value: "",
			// },
			// "SYS_SITE_ID": {
			// 	Type:  mcts.Int,
			// 	Value: 2,
			// },
			// "TAG_NAME": {
			// 	Type:  mcts.String,
			// 	Value: "",
			// },
			// "TEXT_VALUE": {
			// 	Type:  mcts.String,
			// 	Value: "insert",
			// 	UTF32: true,
			// },
			// "TIMESTAMP_DATETIME": {
			// 	Type:  mcts.DateTime,
			// 	Value: time.Now().UnixNano(),
			// },
			"TOKEN_VALUE": {
				Type:  mcts.Int,
				Value: uint32(26920),
			},
			// "TREASURE_ROLL_DELAY": {
			// 	Type:  mcts.Int,
			// 	Value: 0,
			// },
			// "USE_CLAN_AVATAR_FLAG": {
			// 	Type:  mcts.Byte,
			// 	Value: 0,
			// },
			// "VIVOX_SERVER_URI": {
			// 	Type:  mcts.String,
			// 	Value: "https://hrpp.www.vivox.com/api2/",
			// 	UTF32: true,
			// },
			"XP_LEVEL": {
				Type:  mcts.Int,
				Value: uint32(379257),
			},
			"XP_VALUE": {
				Type:  mcts.Int,
				Value: uint32(379257),
			},
			"DATA_SET_JSON": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "landingpanel",
									UTF32: true,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
									UTF32: true,
								},
							},
						},
					},
				},
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		fmt.Println("Error marshalling packet:", err)
		return
	}

	packet.Data = data
	fmt.Println("Marshalled packet:", hex.EncodeToString(packet.Data))
	testPacket := &mcts.Packet{
		Data: packet.Data,
	}
	err = testPacket.Unmarshal()
	if err != nil {
		fmt.Println("Error unmarshalling packet:", err)
		return
	}
	jsonData, _ := json.Marshal(testPacket)
	fmt.Printf("Unmarshalled packet: %s\n", jsonData)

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

		if packet.Encrypted == 0x0801 {
			continue
		}

		if packet.Encrypted != 0x0001 && packet.Encrypted != 0x0000 {
			continue
		}

		if packet.Encrypted == 0x0001 {
			packet.Decrypt()
		}

		fmt.Println("Received packet:", hex.EncodeToString(packet.Data))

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
