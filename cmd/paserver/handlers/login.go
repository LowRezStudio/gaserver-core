package handlers

import (
	"encoding/hex"
	"fmt"
	"net"
	"time"

	"xiloe.fr/paserver/internal/mcts"
	"xiloe.fr/paserver/internal/salsa20"
)

func handleHello(p *mcts.Packet, conn *net.Conn) error {
	copy(mcts.Key[:], p.Entries["KEY"].Value.([]byte))
	copy(mcts.IV[:], p.Entries["IV"].Value.([]byte))
	mcts.Enc = salsa20.New(&mcts.Key, mcts.IV[:])
	mcts.Dec = salsa20.New(&mcts.Key, mcts.IV[:])
	fmt.Printf("Received HELLO packet, key: %s, iv: %s\n", hex.EncodeToString(mcts.Key[:]), hex.EncodeToString(mcts.IV[:]))

	packet := &mcts.Packet{
		Encrypted:    1,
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
				Value: 360540948091897600, // TODO: Figure out what this is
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

func handlePlayerLogin(p *mcts.Packet, conn *net.Conn) error {
	str, err := p.Entries["DATA_SET_AUTH"].DataSet.Rows[0].Entries["PORTAL_IDENTITY"].ReadString()
	if err != nil {
		return err
	}
	fmt.Println("Received a login request for:", str)

	// TODO: Actually do stuff here instead of faking a loading screen
	err = updateLoginStatus(conn, 224516, 690000)
	if err != nil {
		return err
	}
	time.Sleep(1 * time.Second)
	err = updateLoginStatus(conn, 51918, 690000)
	if err != nil {
		return err
	}
	time.Sleep(1 * time.Second)

	err = playerLoginResponse(conn)
	if err != nil {
		return err
	}
	return nil
}

func playerLoginResponse(conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PLAYER_SVC_USER_LOGIN_RESPONSE",
		Entries: map[string]*mcts.Entry{
			"SUCCESS": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"AB_GROUP": {
				Type:  mcts.Int,
				Value: 2,
			},
			"ACCESS_TOKEN": {
				Type:  mcts.String,
				Value: "3a8b9cc13e7d4fb7aeef059ea572fcb1", // TODO: Change this to the actual access token
				UTF32: true,
			},
			"ACCOUNT_CREATED_DATETIME": {
				Type:  mcts.DateTime,
				Value: time.Now().UnixNano() - 86400000000000, // TODO: Change this to whatever the account creation date is
			},
			"ACCOUNT_ID": {
				Type:  mcts.AccountId,
				Value: 1000000001, // Starts at 1000000000, TODO: Change this to the actual account ID
			},
			"AFK_TIMEOUT_SEC": {
				Type:  mcts.Int,
				Value: 0,
			},
			"AUTHENTICATION_TYPE": {
				Type:  mcts.Int,
				Value: 1,
			},
			"AVAILABLE_LOGIN_BONUS_CLAIMS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"AVATAR_ITEM_ID": {
				Type:  mcts.Int,
				Value: 0,
			},
			"BOOST_REMAINING_SECS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"CHARACTER_ID": {
				Type:  mcts.CharacterId,
				Value: 0,
			},
			"CLAN_ID": {
				Type:  mcts.ClanId,
				Value: 0,
			},
			"CLAN_NAME": {
				Type:  mcts.String,
				Value: "",
			},
			"CONNECTION_HANDLE": {
				Type:  mcts.Int,
				Value: 690000, // TODO: Change this to the actual connection handle
			},
			"CREDIT_VALUE": {
				Type:  mcts.Int,
				Value: 999999999,
			},
			"CURRENCY_CODE": {
				Type:  mcts.String,
				Value: "EUR",
				UTF32: true,
			},
			"DEFAULT_SITE_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"DISCONNECT_ON_PING_TIMEOUT_SECS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"DURATION": {
				Type:  mcts.Int,
				Value: 86400,
			},
			"EARNING_ADJUSTMENT": {
				Type:  mcts.Int,
				Value: 0,
			},
			"EMAIL": {
				Type:  mcts.String,
				Value: "player@xiloe.fr",
				UTF32: true,
			},
			"EVENT_POINTS": {
				Type:  mcts.Int,
				Value: 0,
			},
			//Hangs the client
			// "EXPIRATION_DATETIME": {
			// 	Type:  mcts.DateTime,
			// 	Value: time.Now().UnixNano() + 86400000000000, // 1 day
			// },
			"GAG_TIMEOUT_SECS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"GAG_TYPE_VALUE_ID": {
				Type:  mcts.Int,
				Value: uint32(0),
			},
			"GAME_BITS": {
				Type:  mcts.Long,
				Value: 17201177612, // TODO: Figure out what this is
			},
			"GOODWILL_POINTS": {
				Type:  mcts.Unsigned,
				Value: 0,
			},
			"JSON_CONFIG_URL": {
				Type:  mcts.String,
				Value: "",
			},
			"LANG_ID": {
				Type:  mcts.Int,
				Value: 1,
			},
			"LEVEL": {
				Type:  mcts.Int,
				Value: 420,
			},
			"LOCKOUT_MINUTES": {
				Type:  mcts.Int,
				Value: 0,
			},
			"LOGIN_BONUS_DAY": {
				Type:  mcts.Int,
				Value: 1,
			},
			// Hangs the client lol
			// "LOGIN_BONUS_RECEIVED_DATETIME": {
			// 	Type:  mcts.DateTime,
			// 	Value: time.Now().UnixNano() - 86400, // 1 day ago
			// },
			"LOGIN_PROCESS": {
				Type:  mcts.Int,
				Value: 11,
			},
			"LOG_CLIENT_TICK_STATS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"MAP_TYPE": {
				Type:  mcts.Int,
				Value: 0,
			},
			"NET_ACCESS_FLAGS": {
				Type:  mcts.Long,
				Value: 549755813888, // TODO: Figure out what this is
			},
			"ONLINE_SECS": {
				Type:  mcts.Int,
				Value: 69420,
			},
			"PLAYER_ID": {
				Type:  mcts.PlayerId,
				Value: 10000000001, // Starts at 10000000000, TODO: Change this to the actual player ID
			},
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "\u003Ci\u003E\u003Cu\u003E\u003Cfont color=\u0022#176CFF\u0022\u003Epas\u003C/font\u003Eer\u003Cfont color=\u0022#FF1717\u0022\u003Ever\u003C/font\u003E\u003C/u\u003E\u003C/i\u003E",
				UTF32: true,
			},
			"PORTAL_ID": {
				Type:  mcts.Int,
				Value: 1,
			},
			"PORTAL_IDENTITY": {
				Type:  mcts.String,
				Value: "",
			},
			"PRIVACY_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			// TODO: Fix floats marshalling lol
			// "PUNISH_POINTS": {
			// 	Type:  mcts.Float,
			// 	Value: 0.0,
			// },
			"PUNISH_STATE_VALUE_ID": {
				Type:  mcts.Int,
				Value: 11226, // State normal (assembly)
			},
			"RECOMMENDED_LOOT_ITEM_1": {
				Type:  mcts.Int,
				Value: 0,
			},
			"RECOMMENDED_LOOT_ITEM_2": {
				Type:  mcts.Int,
				Value: 0,
			},
			"RECOMMENDED_LOOT_ITEM_3": {
				Type:  mcts.Int,
				Value: 0,
			},
			"RECOMMENDED_LOOT_ITEM_4": {
				Type:  mcts.Int,
				Value: 0,
			},
			// "SESSION_GUID": {
			// 	Type:  mcts.Guid,
			// 	Value: []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			// },
			// "START_OF_DAY": {
			// 	Type:  mcts.DateTime,
			// 	Value: time.Now().UnixNano() - 3600,
			// },
			"STATUS": {
				Type:  mcts.String,
				Value: "",
			},
			"SYS_SITE_ID": {
				Type:  mcts.Int,
				Value: 2,
			},
			"TAG_NAME": {
				Type:  mcts.String,
				Value: "",
			},
			"TEXT_VALUE": {
				Type:  mcts.String,
				Value: "insert",
				UTF32: true,
			},
			// "TIMESTAMP_DATETIME": {
			// 	Type:  mcts.DateTime,
			// 	Value: time.Now().UnixNano(),
			// },
			"TOKEN_VALUE": {
				Type:  mcts.Int,
				Value: 999999999,
			},
			"TREASURE_ROLL_DELAY": {
				Type:  mcts.Int,
				Value: 0,
			},
			// Hangs the client
			// "USE_CLAN_AVATAR_FLAG": {
			// 	Type:  mcts.Byte,
			// 	Value: 0,
			// },
			"VIVOX_SERVER_URI": {
				Type:  mcts.String,
				Value: "https://hrpp.www.vivox.com/api2/",
				UTF32: true,
			},
			"XP_LEVEL": {
				Type:  mcts.Int,
				Value: 379257,
			},
			"XP_VALUE": {
				Type:  mcts.Int,
				Value: 379257,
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "seasonticket",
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

	//setCharProfiles(packet)
	setServerExperiments(packet)
	setPlayerCurrencies(packet)

	data, err := packet.Marshal()
	if err != nil {
		return err
	}
	packet.Data = data
	println("Packet size: ", len(data))
	packet.Send(*conn)

	sendChatConfig(conn)
	sendWelcomeMessage(conn)
	return nil
}

func updateLoginStatus(conn *net.Conn, msgid int, connHandle int) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PLAYER_SVC_USER_LOGIN_STATUS",
		Entries: map[string]*mcts.Entry{
			"MSG_ID": {
				Type:  mcts.Int,
				Value: msgid,
			},
			"CONNECTION_HANDLE": {
				Type:  mcts.Int,
				Value: connHandle,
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

func sendWelcomeMessage(conn *net.Conn) error {
	welcomeString := fmt.Sprintf("Welcome to Paserver !\nVersion: %s", ServerVersion)
	broadcastChatMessageString(9, welcomeString, conn)
	//broadcastChatMessageId(9, 1000042183, conn) // Welcome to Paladins !
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "SHOW_MESSAGE",
		Entries: map[string]*mcts.Entry{
			"MESSAGE": {
				Type:  mcts.String,
				Value: welcomeString,
				UTF32: true,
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
