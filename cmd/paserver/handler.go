package main

// import (
// 	"fmt"
// 	"net"
// 	"time"

// 	"xiloe.fr/paserver/internal/mcts"
// )

// var handlers = map[string]func(*mcts.Packet, *net.Conn) error{
// 	"PING":                  handlePing,
// 	"HELLO":                 handleHello,
// 	"PLAYER_SVC_USER_LOGIN": handlePlayerSVCUserLogin,
// }

// func handlePing(p *mcts.Packet, conn *net.Conn) error {
// 	packet := &mcts.Packet{
// 		Encrypted:    0x01,
// 		FunctionName: "PING",
// 		Entries: []mcts.Entry{
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Int,
// 					Name: "START_TIME",
// 				},
// 				Data: uint32(time.Now().Unix()),
// 			},
// 		},
// 	}

// 	data, err := packet.Marshal()
// 	if err != nil {
// 		return err
// 	}

// 	packet.Data = data
// 	packet.Send(*conn)

// 	fmt.Println("Sent PING packet back to the client")
// 	return nil
// }

// func handleHello(p *mcts.Packet, conn *net.Conn) error {
// 	packet := &mcts.Packet{
// 		Encrypted:    0x01,
// 		FunctionName: "HELLO",
// 		Entries: []mcts.Entry{
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Grouped,
// 				},
// 				GroupEntries: []mcts.Entry{
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Byte,
// 							Name: "OPERATION",
// 						},
// 						Data: uint8(1),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Byte,
// 							Name: "SUCCESS",
// 						},
// 						Data: uint8(1),
// 					},
// 				},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Long,
// 					Name: "GAME_VERSION_RAW",
// 				},
// 				Data: []byte{0x05, 0x00, 0xE6, 0x15, 0x02, 0x00, 0x07, 0x00},
// 			},
// 		},
// 	}

// 	data, err := packet.Marshal()
// 	if err != nil {
// 		return err
// 	}

// 	packet.Data = data
// 	packet.Send(*conn)
// 	return nil
// }

// func handlePlayerSVCUserLogin(p *mcts.Packet, conn *net.Conn) error {
// 	str, err := p.Entries[0].DataSet.Rows[0].Entries[0].ReadString()
// 	if err != nil {
// 		return err
// 	}
// 	fmt.Println("Received a login request for:", str)

// 	// TODO: skip for now
// 	// err = updateLoginStatus(*conn, 51918)
// 	// if err != nil {
// 	// 	return err
// 	// }
// 	// time.Sleep(1 * time.Second)
// 	// err = updateLoginStatus(*conn, 224516)
// 	// if err != nil {
// 	// 	return err
// 	// }
// 	// time.Sleep(1 * time.Second)
// 	// err = updateLoginStatus(*conn, 1000167209)
// 	// if err != nil {
// 	// 	return err
// 	// }
// 	// time.Sleep(1 * time.Second)

// 	err = playerSVCUserLoginResponse(*conn)
// 	if err != nil {
// 		return err
// 	}

// 	err = updateInventory(*conn)
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

// func updateLoginStatus(conn net.Conn, msgID int) error {
// 	packet := &mcts.Packet{
// 		Encrypted:    0x01,
// 		FunctionName: "PLAYER_SVC_USER_LOGIN_STATUS",
// 		Entries: []mcts.Entry{
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Grouped,
// 				},
// 				GroupEntries: []mcts.Entry{
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "MSG_ID",
// 						},
// 						Data: uint32(msgID),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "CONNECTION_HANDLE",
// 						},
// 						Data: []byte{0x00, 0x00, 0x00, 0x00},
// 					},
// 				},
// 			},
// 		},
// 	}

// 	data, err := packet.Marshal()
// 	if err != nil {
// 		fmt.Println("Error marshalling packet:", err)
// 		return err
// 	}

// 	packet.Data = data
// 	packet.Send(conn)
// 	return nil
// }

// func playerSVCUserLoginResponse(conn net.Conn) error {
// 	packet := &mcts.Packet{
// 		Encrypted:    0x01,
// 		FunctionName: "PLAYER_SVC_USER_LOGIN_RESPONSE",
// 		Entries: []mcts.Entry{
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Byte,
// 					Name: "SUCCESS",
// 				},
// 				Data: uint8(1),
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "PORTAL_IDENTITY",
// 				},
// 				Data: "",
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "PLAYER_NAME",
// 				},
// 				Data:  "Xiloe", // TODO: change this to the actual player name
// 				UTF32: true,
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "CLAN_NAME",
// 				},
// 				Data: "",
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "TAG_NAME",
// 				},
// 				Data: "",
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "CURRENCY_CODE",
// 				},
// 				Data:  "EUR",
// 				UTF32: true,
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_LINKED_PORTAL_IDS",
// 				},
// 				DataSet: mcts.RowSet{
// 					Rows: []mcts.Row{
// 						{
// 							Entries: []mcts.Entry{
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PORTAL_ID",
// 									},
// 									Data: uint32(1),
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "CURRENCY_CODE",
// 				},
// 				Data:  "EUR",
// 				UTF32: true,
// 			},
// 			// {
// 			// 	Field: mcts.Field{
// 			// 		Type: mcts.DataSet,
// 			// 		Name: "DATA_SET_CURRENCY",
// 			// 	},
// 			// 	DataSet: mcts.RowSet{},
// 			// },
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "STATUS",
// 				},
// 				Data: "",
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_LOADOUTS",
// 				},
// 				DataSet: mcts.RowSet{
// 					Rows: []mcts.Row{
// 						{
// 							Entries: []mcts.Entry{
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.DataSet,
// 										Name: "DATA_SET_LOADOUT_ITEMS",
// 									},
// 									DataSet: mcts.RowSet{
// 										Rows: []mcts.Row{
// 											{
// 												Entries: []mcts.Entry{
// 													{
// 														Field: mcts.Field{
// 															Type: mcts.Int,
// 															Name: "COUNT",
// 														},
// 														Data: uint32(1),
// 													},
// 													{
// 														Field: mcts.Field{
// 															Type: mcts.Int,
// 															Name: "ITEM_ID",
// 														},
// 														Data: uint32(24670),
// 													},
// 													{
// 														Field: mcts.Field{
// 															Type: mcts.Int,
// 															Name: "LOADOUT_ITEM_VALUE_ID",
// 														},
// 														Data: uint32(17074),
// 													},
// 													{
// 														Field: mcts.Field{
// 															Type: mcts.Long,
// 															Name: "LOADOUT_ITEM_ID",
// 														},
// 														Data: uint64(14236517543),
// 													},
// 													{
// 														Field: mcts.Field{
// 															Type: mcts.Int,
// 															Name: "COUNT",
// 														},
// 														Data: uint32(1),
// 													},
// 												},
// 											},
// 										},
// 									},
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "SORT_ORDER",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "TYPE_VALUE_ID",
// 									},
// 									Data: uint32(17006),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "LOADOUT_ID",
// 									},
// 									Data: uint32(1132675328),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Long,
// 										Name: "CHARACTER_ID",
// 									},
// 									Data: uint64(16026473532),
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_PLAYER_INVENTORY",
// 				},
// 				DataSet: mcts.RowSet{
// 					Rows: []mcts.Row{
// 						{
// 							Entries: []mcts.Entry{
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PLAYER_SESSION_INVENTORY_ID",
// 									},
// 									Data: uint32(19),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Byte,
// 										Name: "IS_OWNED",
// 									},
// 									Data: uint8(1),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "LEVEL",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "INSTANCE_COUNT",
// 									},
// 									Data: uint32(1),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "REMAINING_SECONDS",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Byte,
// 										Name: "IS_TRANSIENT",
// 									},
// 									Data: uint8(1),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "ITEM_SUBTYPE_VALUE_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "REF_BOT_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PRODUCTION_COST",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "ITEM_ID",
// 									},
// 									Data: uint32(23120),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "ITEM_TYPE_VALUE_ID",
// 									},
// 									Data: uint32(10754),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Byte,
// 										Name: "CHARACTER_ID",
// 									},
// 									Data: uint8(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.DateTime,
// 										Name: "ACQUIRE_DATETIME",
// 									},
// 									Data: []byte{0xC8, 0x84, 0xF9, 0x08, 0x0B, 0x92, 0xDA, 0x01},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_GOALS",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_CONFIG",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_TIME_FRAMES",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_EPISODES",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_CHAR_PROFILES",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_ITEM_BUILDS",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_SKILL_BUILDS",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_EXPERIMENTS",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "VIVOX_SERVER_URI",
// 				},
// 				Data:  "https://hrpp.www.vivox.com/api2/",
// 				UTF32: true,
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "TEXT_VALUE",
// 				},
// 				Data:  "insert",
// 				UTF32: true,
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "EMAIL",
// 				},
// 				Data:  "xiloe@hirezstudios.com",
// 				UTF32: true,
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_PROMOTIONS",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_MAP_GAMES",
// 				},
// 				DataSet: mcts.RowSet{
// 					Rows: []mcts.Row{
// 						{
// 							Entries: []mcts.Entry{
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "MAP_FILENAME",
// 									},
// 									Data:  "Shootingrange_P",
// 									UTF32: true,
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "GAME_CLASS_NAME",
// 									},
// 									UTF32: true,
// 									Data:  "TgGame.TgGame_Paladins_ShootingRange",
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "PARAMETERS",
// 									},
// 									Data: "",
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "CLOSE_ON_EMPTY_FLAG",
// 									},
// 									UTF32: true,
// 									Data:  "y",
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "TEAM_REQUIRED_FLAG",
// 									},
// 									UTF32: true,
// 									Data:  "n",
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Byte,
// 										Name: "NON_COMBAT",
// 									},
// 									Data: uint8(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "TEAM_COUNT_MIN",
// 									},
// 									Data: uint32(1),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "TEAM_COUNT_MAX",
// 									},
// 									Data: uint32(5),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "SEASON_VALUE_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "DESC_MSG_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PLAYER_CAP_HARD",
// 									},
// 									Data: uint32(5),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PLAYER_CAP_SOFT",
// 									},
// 									Data: uint32(5),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "MAX_PLAYERS_PER_TEAM",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "MAP_TYPE",
// 									},
// 									Data: uint32(847),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "MAP_GAME_ID",
// 									},
// 									Data: uint32(1644),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "NAME_MSG_ID",
// 									},
// 									Data: uint32(185327),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "FRIENDLY_NAME_MSG_ID",
// 									},
// 									Data: uint32(185326),
// 								},
// 							},
// 						},
// 						{
// 							Entries: []mcts.Entry{
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "MAP_FILENAME",
// 									},
// 									Data:  "Shootingrange_P",
// 									UTF32: true,
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "GAME_CLASS_NAME",
// 									},
// 									UTF32: true,
// 									Data:  "TgGame.TgGame_Paladins_ShootingRange",
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "PARAMETERS",
// 									},
// 									Data: "",
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "CLOSE_ON_EMPTY_FLAG",
// 									},
// 									UTF32: true,
// 									Data:  "y",
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "TEAM_REQUIRED_FLAG",
// 									},
// 									UTF32: true,
// 									Data:  "n",
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Byte,
// 										Name: "NON_COMBAT",
// 									},
// 									Data: uint8(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "TEAM_COUNT_MIN",
// 									},
// 									Data: uint32(1),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "TEAM_COUNT_MAX",
// 									},
// 									Data: uint32(5),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "SEASON_VALUE_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "DESC_MSG_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PLAYER_CAP_HARD",
// 									},
// 									Data: uint32(150),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PLAYER_CAP_SOFT",
// 									},
// 									Data: uint32(140),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "MAX_PLAYERS_PER_TEAM",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "MAP_TYPE",
// 									},
// 									Data: uint32(10100),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "MAP_GAME_ID",
// 									},
// 									Data: uint32(1615),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "NAME_MSG_ID",
// 									},
// 									Data: uint32(185329),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "FRIENDLY_NAME_MSG_ID",
// 									},
// 									Data: uint32(185328),
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_APP_SETTINGS",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_GAME_CONFIG",
// 				},
// 				DataSet: mcts.RowSet{},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "JSON_CONFIG_URL",
// 				},
// 				Data: "",
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_JSON",
// 				},
// 				DataSet: mcts.RowSet{
// 					Rows: []mcts.Row{
// 						{
// 							Entries: []mcts.Entry{
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "NAME",
// 									},
// 									Data:  "landingpanel",
// 									UTF32: true,
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.String,
// 										Name: "NAME",
// 									},
// 									UTF32: true,
// 									Data:  "seasonticket",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.String,
// 					Name: "ACCESS_TOKEN",
// 				},
// 				Data:  "3a8b9cc13e7d4fb7aeef059ea572fcb1",
// 				UTF32: true,
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Grouped,
// 				},
// 				GroupEntries: []mcts.Entry{
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "PORTAL_ID",
// 						},
// 						Data: uint32(1),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "LEVEL",
// 						},
// 						Data: uint32(420),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "SYS_SITE_ID",
// 						},
// 						Data: uint32(2),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "BOOST_REMAINING_SECS",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "GAG_TIMEOUT_SECS",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "GAG_TYPE_VALUE_ID",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "EARNING_ADJUSTMENT",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "AVATAR_ITEM_ID",
// 						},
// 						Data: uint32(23553),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "CREDIT_VALUE",
// 						},
// 						Data: uint32(69420),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "EVENT_POINTS",
// 						},
// 						Data: uint32(69420),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "LOCKOUT_MINUTES",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "RECOMMENDED_LOOT_ITEM_1",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "RECOMMENDED_LOOT_ITEM_2",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "RECOMMENDED_LOOT_ITEM_3",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "RECOMMENDED_LOOT_ITEM_4",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "MAP_TYPE",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "AFK_TIMEOUT_SEC",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "TREASURE_ROLL_DELAY",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "LOG_CLIENT_TICK_STATS",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "LANG_ID",
// 						},
// 						Data: uint32(1),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "DISCONNECT_ON_PING_TIMEOUT_SECS",
// 						},
// 						Data: uint32(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "AVAILABLE_LOGIN_BONUS_CLAIMS",
// 						},
// 						Data: uint32(1),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "LOGIN_BONUS_DAY",
// 						},
// 						Data: uint32(1),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "AB_GROUP",
// 						},
// 						Data: uint32(2),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "AUTHENTICATION_TYPE",
// 						},
// 						Data: uint32(1),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "LOGIN_PROCESS",
// 						},
// 						Data: uint32(11),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "PUNISH_STATE_VALUE_ID",
// 						},
// 						Data: uint32(11226),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "ONLINE_SECS",
// 						},
// 						Data: uint32(69420),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "TOKEN_VALUE",
// 						},
// 						Data: uint32(69420),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "XP_LEVEL",
// 						},
// 						Data: uint32(69420),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "XP_VALUE",
// 						},
// 						Data: uint32(69420),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Int,
// 							Name: "DURATION",
// 						},
// 						Data: uint32(86400),
// 					},
// 					// hangs the game
// 					// {
// 					// 	Field: mcts.Field{
// 					// 		Type: mcts.Int,
// 					// 		Name: "CONNECTION_HANDLE",
// 					// 	},
// 					// 	Data: uint32(4294967295),
// 					// },
// 				},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Long,
// 					Name: "NET_ACCESS_FLAGS",
// 				},
// 				Data: uint64(549755813888),
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Long,
// 					Name: "GAME_BITS",
// 				},
// 				Data: uint64(17201177612),
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Short,
// 					Name: "PLAYER_ID",
// 				},
// 				Data: uint16(420),
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Byte,
// 					Name: "CHARACTER_ID",
// 				},
// 				Data: uint8(0),
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Byte,
// 					Name: "CLAN_ID",
// 				},
// 				Data: uint8(0),
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Short,
// 					Name: "ACCOUNT_ID",
// 				},
// 				Data: uint16(69),
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.Grouped,
// 				},
// 				GroupEntries: []mcts.Entry{
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Byte,
// 							Name: "DEFAULT_SITE_FLAG",
// 						},
// 						Data: uint8(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Byte,
// 							Name: "USE_CLAN_AVATAR_FLAG",
// 						},
// 						Data: uint8(0),
// 					},
// 					{
// 						Field: mcts.Field{
// 							Type: mcts.Byte,
// 							Name: "PRIVACY_FLAG",
// 						},
// 						Data: uint8(0),
// 					},
// 				},
// 			},
// 			// {
// 			// 	Field: mcts.Field{
// 			// 		Type: mcts.Grouped,
// 			// 	},
// 			// 	GroupEntries: []mcts.Entry{
// 			// 		{
// 			// 			Field: mcts.Field{
// 			// 				Type: mcts.Unsigned,
// 			// 				Name: "GOODWILL_POINTS",
// 			// 			},
// 			// 			Data: uint32(0),
// 			// 		},
// 			// 	},
// 			// },
// 			// {
// 			// 	Field: mcts.Field{
// 			// 		Type: mcts.Grouped,
// 			// 	},
// 			// 	GroupEntries: []mcts.Entry{
// 			// 		{
// 			// 			Field: mcts.Field{
// 			// 				Type: mcts.Float,
// 			// 				Name: "PUNISH_POINTS",
// 			// 			},
// 			// 			Data: uint32(0),
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}

// 	// Add the currencies dataset
// 	currencies := datasetCurrencies()
// 	packet.Entries = append(packet.Entries, currencies)

// 	data, err := packet.Marshal()
// 	if err != nil {
// 		fmt.Println("Error marshalling packet:", err)
// 		return err
// 	}

// 	packet.Data = data

// 	//fmt.Println("SVC User Login Response packet:", len(packet.Data))

// 	packet.Send(conn)
// 	return nil
// }

// func updateInventory(conn net.Conn) error {
// 	packet := &mcts.Packet{
// 		Encrypted:    0x01,
// 		FunctionName: "UPDATE_INVENTORY",
// 		Entries: []mcts.Entry{
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.DataSet,
// 					Name: "DATA_SET_PLAYER_INVENTORY",
// 				},
// 				DataSet: mcts.RowSet{
// 					Rows: []mcts.Row{
// 						{
// 							Entries: []mcts.Entry{
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PLAYER_SESSION_INVENTORY_ID",
// 									},
// 									Data: uint32(27),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Byte,
// 										Name: "IS_OWNED",
// 									},
// 									Data: uint8(1),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "LEVEL",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "INSTANCE_COUNT",
// 									},
// 									Data: uint32(1),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "REMAINING_SECONDS",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Byte,
// 										Name: "IS_TRANSIENT",
// 									},
// 									Data: uint8(1),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "ITEM_SUBTYPE_VALUE_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "REF_BOT_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "PRODUCTION_COST",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "ITEM_ID",
// 									},
// 									Data: uint32(23120),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.Int,
// 										Name: "ITEM_TYPE_VALUE_ID",
// 									},
// 									Data: uint32(10754),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.CharacterId,
// 										Name: "CHARACTER_ID",
// 									},
// 									Data: uint32(0),
// 								},
// 								{
// 									Field: mcts.Field{
// 										Type: mcts.DateTime,
// 										Name: "ACQUIRE_DATETIME",
// 									},
// 									Data: []byte{0xC8, 0x84, 0xF9, 0x08, 0x0B, 0x92, 0xDA, 0x01},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			{
// 				Field: mcts.Field{
// 					Type: mcts.PlayerId,
// 					Name: "PLAYER_ID",
// 				},
// 				Data: uint64(420),
// 			},
// 		},
// 	}

// 	data, err := packet.Marshal()
// 	if err != nil {
// 		fmt.Println("Error marshalling packet:", err)
// 		return err
// 	}

// 	packet.Data = data
// 	packet.Send(conn)
// 	return nil
// }

// func datasetCurrencies() mcts.Entry {
// 	currencies := []struct {
// 		CURRENCY_VALUE         uint32
// 		CURRENCY_LEVEL         uint32
// 		CURRENCY_TYPE_VALUE_ID uint32
// 	}{
// 		{
// 			CURRENCY_VALUE:         0,
// 			CURRENCY_LEVEL:         0,
// 			CURRENCY_TYPE_VALUE_ID: 1605,
// 		},
// 		{
// 			CURRENCY_VALUE:         2,
// 			CURRENCY_LEVEL:         3,
// 			CURRENCY_TYPE_VALUE_ID: 18059,
// 		},
// 		{
// 			CURRENCY_VALUE:         979257,
// 			CURRENCY_LEVEL:         979257,
// 			CURRENCY_TYPE_VALUE_ID: 20517,
// 		},
// 		{
// 			CURRENCY_VALUE:         1,
// 			CURRENCY_LEVEL:         1,
// 			CURRENCY_TYPE_VALUE_ID: 20526,
// 		},
// 	}

// 	entry := mcts.Entry{
// 		Field: mcts.Field{
// 			Type: mcts.DataSet,
// 			Name: "DATA_SET_CURRENCY",
// 		},
// 		DataSet: mcts.RowSet{
// 			Rows: []mcts.Row{},
// 		},
// 	}

// 	for _, currency := range currencies {
// 		entry.DataSet.Rows = append(entry.DataSet.Rows, mcts.Row{
// 			Entries: []mcts.Entry{
// 				{
// 					Field: mcts.Field{
// 						Type: mcts.Int,
// 						Name: "CURRENCY_VALUE",
// 					},
// 					Data: currency.CURRENCY_VALUE,
// 				},
// 				{
// 					Field: mcts.Field{
// 						Type: mcts.Int,
// 						Name: "CURRENCY_LEVEL",
// 					},
// 					Data: currency.CURRENCY_LEVEL,
// 				},
// 				{
// 					Field: mcts.Field{
// 						Type: mcts.Int,
// 						Name: "CURRENCY_TYPE_VALUE_ID",
// 					},
// 					Data: currency.CURRENCY_TYPE_VALUE_ID,
// 				},
// 			},
// 		})
// 	}

// 	return entry
// }
