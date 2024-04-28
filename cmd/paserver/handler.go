package main

import (
	"fmt"
	"net"
	"time"

	"xiloe.fr/paserver/internal/mcts"
)

var handlers = map[string]func(*mcts.Packet, *net.Conn) error{
	"PING":                  handlePing,
	"HELLO":                 handleHello,
	"PLAYER_SVC_USER_LOGIN": handlePlayerSVCUserLogin,
}

func handlePing(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "PING",
		Entries: map[string]*mcts.Entry{
			"START_TIME": {
				Type:  mcts.Int,
				Value: uint32(time.Now().Unix()),
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	packet.Send(*conn)

	fmt.Println("Sent PING packet back to the client")
	return nil
}

func handleHello(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "HELLO",
		Entries: map[string]*mcts.Entry{
			"OPERATION": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"SUCCESS": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"GAME_VERSION_RAW": {
				Type:  mcts.Long,
				Value: 360540948091897600,
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	packet.Send(*conn)
	return nil
}

func handlePlayerSVCUserLogin(p *mcts.Packet, conn *net.Conn) error {
	str, err := p.Entries["DATA_SET_AUTH"].DataSet.Rows[0].Entries["PORTAL_IDENTITY"].ReadString()
	if err != nil {
		return err
	}
	fmt.Println("Received a login request for:", str)

	err = updateLoginStatus(*conn, 51918)
	if err != nil {
		return err
	}
	// time.Sleep(1 * time.Second)
	// err = updateLoginStatus(*conn, 224516)
	// if err != nil {
	// 	return err
	// }
	// time.Sleep(1 * time.Second)
	// err = updateLoginStatus(*conn, 1000167209)
	// if err != nil {
	// 	return err
	// }
	// time.Sleep(1 * time.Second)

	err = playerSVCUserLoginResponse(*conn)
	if err != nil {
		return err
	}

	return nil
}

func updateLoginStatus(conn net.Conn, msgID int) error {
	packet := &mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "PLAYER_SVC_USER_LOGIN_STATUS",
		Entries: map[string]*mcts.Entry{
			"MSG_ID": {
				Type:  mcts.Int,
				Value: msgID,
			},
			"CONNECTION_HANDLE": {
				Type:  mcts.Int,
				Value: 759058,
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		fmt.Println("Error marshalling packet:", err)
		return err
	}

	packet.Data = data
	packet.Send(conn)
	return nil
}

func playerSVCUserLoginResponse(conn net.Conn) error {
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
		return err
	}

	packet.Data = data
	packet.Send(conn)
	return nil
}
