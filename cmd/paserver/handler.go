package main

import (
	"encoding/hex"
	"fmt"
	"net"
	"strings"
	"time"

	"xiloe.fr/paserver/internal/mcts"
	"xiloe.fr/paserver/internal/salsa20"
)

var handlers = map[string]func(*mcts.Packet, *net.Conn) error{
	"PING":                  handlePing,
	"HELLO":                 handleHello,
	"PLAYER_SVC_USER_LOGIN": handlePlayerSVCUserLogin,
	"CHAT_MESSAGE":          handleChatMessage,
}

func handlePing(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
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

	//fmt.Println("Sent PING packet back to the client")
	return nil
}

func handlePlayerLogoff(p *mcts.Packet, conn *net.Conn) error {
	mcts.Enc = nil
	mcts.Dec = nil
	fmt.Println("Player logged off, clearing encryption keys")

	if conn != nil {
		if err := (*conn).Close(); err != nil {
			fmt.Println("Error closing connection:", err)
			return err
		}
	}

	return nil
}

func handleChatMessage(p *mcts.Packet, conn *net.Conn) error {
	chatType := p.Entries["CHAT_CH_TYPE"].Value
	message, err := p.Entries["MESSAGE"].ReadString()
	if err != nil {
		return err
	}

	if strings.HasPrefix(message, "/") {
		parts := strings.SplitN(message[1:], " ", 2)
		if len(parts) > 1 {
			if parts[0] == "test" {
				packet := &mcts.Packet{
					Encrypted:    0x1,
					FunctionName: "SHOW_MESSAGE",
					Entries: map[string]*mcts.Entry{
						"MESSAGE": {
							Type:  mcts.String,
							Value: parts[1],
							UTF32: true,
						},
						"TITLE": {
							Type:  mcts.String,
							Value: "224516",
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
			}
		}
	}

	fmt.Printf("Received chat message: %s\n", message)
	chatMessage(int(chatType.(uint8)), message, p, conn)

	return nil
}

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
	// str, err := p.Entries["DATA_SET_AUTH"].DataSet.Rows[0].Entries["PORTAL_IDENTITY"].ReadString()
	// if err != nil {
	// 	return err
	// }
	//fmt.Println("Received a login request for:", str)

	err := updateLoginStatus(*conn, 224516)
	if err != nil {
		return err
	}
	time.Sleep(1 * time.Second)
	err = updateLoginStatus(*conn, 51918)
	if err != nil {
		return err
	}
	time.Sleep(1 * time.Second)

	err = playerSVCUserLoginResponse(*conn)
	if err != nil {
		return err
	}
	return nil
}

func updateLoginStatus(conn net.Conn, msgID int) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PLAYER_SVC_USER_LOGIN_STATUS",
		Entries: map[string]*mcts.Entry{
			"MSG_ID": {
				Type:  mcts.Int,
				Value: msgID,
			},
			"CONNECTION_HANDLE": {
				Type:  mcts.Int,
				Value: 690000,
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
				Value: "3a8b9cc13e7d4fb7aeef059ea572fcb1",
				UTF32: true,
			},
			"ACCOUNT_CREATED_DATETIME": {
				Type:  mcts.DateTime,
				Value: time.Now().UnixNano() - 86400000000000, // TODO: Change this to whatever the account creation date is
			},
			"ACCOUNT_ID": {
				Type:  mcts.AccountId,
				Value: 1000000001, // Starts at 1000000000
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
				Value: 690000,
			},
			"CREDIT_VALUE": {
				Type:  mcts.Int,
				Value: 69420,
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
				Value: "xiloe@hirez.net",
				UTF32: true,
			},
			"EVENT_POINTS": {
				Type:  mcts.Int,
				Value: 69420,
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
				Value: 17201177612,
			},
			"GOODWILL_POINTS": {
				Type:  mcts.Unsigned,
				Value: 69420,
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
				Value: 549755813888,
			},
			"ONLINE_SECS": {
				Type:  mcts.Int,
				Value: 4259,
			},
			"PLAYER_ID": {
				Type:  mcts.PlayerId,
				Value: 10000000001, // Starts at 10000000000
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
			// "PUNISH_POINTS": {
			// 	Type:  mcts.Float,
			// 	Value: 0.0,
			// },
			"PUNISH_STATE_VALUE_ID": {
				Type:  mcts.Int,
				Value: 11226,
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
				Value: 69420,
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
					},
				},
			},
			"DATA_SET_EXPERIMENTS": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"KEY_NAME_TEXT": {
									Type:  mcts.String,
									Value: "DEV_MODE",
									UTF32: true,
								},
								"TEXT_VALUE": {
									Type:  mcts.String,
									Value: "true",
									UTF32: true,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"KEY_NAME_TEXT": {
									Type:  mcts.String,
									Value: "ENABLE_2023_STORE_LANDING_UI",
									UTF32: true,
								},
								"TEXT_VALUE": {
									Type:  mcts.String,
									Value: "false",
									UTF32: true,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"KEY_NAME_TEXT": {
									Type:  mcts.String,
									Value: "ENABLE_BOUNTY_STORE",
									UTF32: true,
								},
								"TEXT_VALUE": {
									Type:  mcts.String,
									Value: "true",
									UTF32: true,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"KEY_NAME_TEXT": {
									Type:  mcts.String,
									Value: "DISABLE_MIXER_STORE",
									UTF32: true,
								},
								"TEXT_VALUE": {
									Type:  mcts.String,
									Value: "false",
									UTF32: true,
								},
							},
						},
					},
				},
			},
			"DATA_SET_CURRENCY": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 69420,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 1605,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 69420,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 69420,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 17755,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 69420,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 69420,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 20284,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 69420,
								},
							},
						},
					},
				},
			},
		},
	}
	setCharProfiles(packet)

	data, err := packet.Marshal()
	if err != nil {
		fmt.Println("Error marshalling packet:", err)
		return err
	}

	packet.Data = data
	packet.Send(conn)

	sendCharList(packet, &conn)
	sendQueues(packet, &conn)
	sendProfileClasses(packet, &conn)
	updateInventory(packet, &conn)
	chatConfig(packet, &conn)
	chatMessageId(9, 1000042183, packet, &conn)
	chatMessage(15, "Test message from the server !", packet, &conn)
	for i := 0; i < 25; i++ {
		chatMessage(i, fmt.Sprintf("Test message from the server ! channel:%d", i), packet, &conn)
	}
	updatePlayer(packet, &conn)

	return nil
}

func setCharProfiles(p *mcts.Packet) {
	rows := []mcts.Row{
		{
			Entries: map[string]*mcts.Entry{
				"ACQUISITION_ID": {
					Type:  mcts.Long,
					Value: 0,
				},
				"AVAILABLE_UNTIL_DATETIME": {
					Type:  mcts.DateTime,
					Value: time.Now().UnixNano() + 86400000000000, // 1 day
				},
				"CHARACTER_ID": {
					Type:  mcts.CharacterId,
					Value: 16026473534,
				},
				"CLASS_MSG_ID": {
					Type:  mcts.String,
					Value: "0",
					UTF32: true,
				},
				"CREDIT_VALUE": {
					Type:  mcts.Int,
					Value: 0,
				},
				"DATA_SET_PLAYER_INVENTORY": {
					Type: mcts.DataSet,
					DataSet: mcts.RowSet{
						Rows: []mcts.Row{
							{
								Entries: map[string]*mcts.Entry{
									"ACQUIRE_DATETIME": {
										Type:  mcts.Long,
										Value: time.Now().UnixNano() - 86400000000000, // 1 day ago
									},
									"CHARACTER_ID": {
										Type:  mcts.CharacterId,
										Value: 16026473534,
									},
									"INSTANCE_COUNT": {
										Type:  mcts.Int,
										Value: 1,
									},
									"IS_OWNED": {
										Type:  mcts.Byte,
										Value: 1,
									},
									"IS_TRANSIENT": {
										Type:  mcts.Byte,
										Value: 0,
									},
									"ITEM_ID": {
										Type:  mcts.Int,
										Value: 16531,
									},
									"ITEM_SUBTYPE_VALUE_ID": {
										Type:  mcts.Int,
										Value: 0,
									},
									"ITEM_TYPE_VALUE_ID": {
										Type:  mcts.Int,
										Value: 10230,
									},
									"LEVEL": {
										Type:  mcts.Int,
										Value: 0,
									},
									"PLAYER_SESSION_INVENTORY_ID": {
										Type:  mcts.Int,
										Value: 1,
									},
									"PRODUCTION_COST": {
										Type:  mcts.Int,
										Value: 0,
									},
									"REF_BOT_ID": {
										Type:  mcts.Int,
										Value: 2362,
									},
									"REMAINING_SECONDS": {
										Type:  mcts.Int,
										Value: 0,
									},
								},
							},
						},
					},
				},
				"OWNERSHIP_VALUE_ID": {
					Type:  mcts.Int,
					Value: 10147,
				},
				"PERK_ONE": {
					Type:  mcts.Int,
					Value: 0,
				},
				"PERK_THREE": {
					Type:  mcts.Int,
					Value: 0,
				},
				"PERK_TWO": {
					Type:  mcts.Int,
					Value: 0,
				},
				"PROFILE_ID": {
					Type:  mcts.Int,
					Value: 2362,
				},
				"REMAINING_SECONDS": {
					Type:  mcts.Int,
					Value: 0,
				},
				"SELECTION_ORDER": {
					Type:  mcts.Int,
					Value: 0,
				},
				"SKIN_ITEM_ID": {
					Type:  mcts.Int,
					Value: 0,
				},
				"TIME_PLAYED_SECS": {
					Type:  mcts.Int,
					Value: 0,
				},
				"VOICE_PACK_VALUE_ID": {
					Type:  mcts.Int,
					Value: 0,
				},
				"XP_LEVEL": {
					Type:  mcts.Int,
					Value: 0,
				},
				"XP_VALUE": {
					Type:  mcts.Int,
					Value: 0,
				},
			},
		},
	}

	p.Entries["DATA_SET_CHAR_PROFILES"] = &mcts.Entry{
		Type: mcts.DataSet,
		DataSet: mcts.RowSet{
			Rows: rows,
		},
	}
}

func sendCharList(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PLAYER_SVC_CHARACTER_LIST",
		Entries: map[string]*mcts.Entry{
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "\u003Ci\u003E\u003Cu\u003E\u003Cfont color=\u0022#176CFF\u0022\u003Epas\u003C/font\u003Eer\u003Cfont color=\u0022#FF1717\u0022\u003Ever\u003C/font\u003E\u003C/u\u003E\u003C/i\u003E",
				UTF32: true,
			},
		},
	}
	setCharProfiles(packet)

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	packet.Send(*conn)
	return nil
}

func sendQueues(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "GET_TICKET_INFO",
		Entries: map[string]*mcts.Entry{
			"DATA_SET": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"ACCESS_FLAGS": {
									Type:  mcts.Long,
									Value: 0,
								},
								"ACTIVE_FLAG": {
									Type:  mcts.String,
									Value: "y",
									UTF32: true,
								},
								"ALLOW_LIVE_SPECTATE": {
									Type:  mcts.Byte,
									Value: 0,
								},
								"ALLOW_THIRD_PERSON_TOGGLE": {
									Type:  mcts.Byte,
									Value: 1,
								},
								"ALL_CLASSES_AVAIL_FLAG": {
									Type:  mcts.Byte,
									Value: 0,
								},
								"BOT_SPAWN_TABLE_ID": {
									Type:  mcts.Int,
									Value: 387,
								},
								"CLOSE_FLAG": {
									Type:  mcts.String,
									Value: "n",
									UTF32: true,
								},
								"CUSTOM_MAX_PLAYERS_PER_SIDE": {
									Type:  mcts.Int,
									Value: 0,
								},
								"CUSTOM_MIN_PLAYERS_PER_SIDE": {
									Type:  mcts.Int,
									Value: 0,
								},
								"DATA_SET_BANNED_ITEMS": {
									Type: mcts.DataSet,
								},
								"DATA_SET_KEY_VALUES": {
									Type: mcts.DataSet,
									DataSet: mcts.RowSet{
										Rows: []mcts.Row{
											{
												Entries: map[string]*mcts.Entry{
													"KEY_NAME_TEXT": {
														Type:  mcts.String,
														Value: "AllowRemounting",
														UTF32: true,
													},
													"STRING_VALUE": {
														Type:  mcts.String,
														Value: "false",
														UTF32: true,
													},
												},
											},
										},
									},
								},
								"DATA_SET_QPARTITION_SYSTEM": {
									Type: mcts.DataSet,
								},
								"DATA_SET_ROTATION_LIST": {
									Type: mcts.DataSet,
									DataSet: mcts.RowSet{
										Rows: []mcts.Row{
											{
												Entries: map[string]*mcts.Entry{
													"DATA_SET": {
														Type: mcts.DataSet,
														DataSet: mcts.RowSet{
															Rows: []mcts.Row{
																{
																	Entries: map[string]*mcts.Entry{
																		"MAP_SELECTION_LIST_ID": {
																			Type:  mcts.Int,
																			Value: 669,
																		},
																		"NAME": {
																			Type:  mcts.String,
																			Value: "LIVE Shooting Range",
																			UTF32: true,
																		},
																	},
																},
															},
														},
													},
													"DATA_SET_SELECTION_ITEMS": {
														Type: mcts.DataSet,
														DataSet: mcts.RowSet{
															Rows: []mcts.Row{
																{
																	Entries: map[string]*mcts.Entry{
																		"MAP_GAME_ID": {
																			Type:  mcts.Int,
																			Value: 1615,
																		},
																		"MAP_NAME": {
																			Type:  mcts.String,
																			Value: "LIVE Shooting Range Local",
																			UTF32: true,
																		},
																		"NAME_MSG_ID": {
																			Type:  mcts.Int,
																			Value: 185329,
																		},
																		"SELECTION_CHANCE": {
																			Type:  mcts.Float,
																			Value: 0,
																		},
																		"TYPE_VALUE_ID": {
																			Type:  mcts.Int,
																			Value: 10100,
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
								"DESERTER_FLAG": {
									Type:  mcts.String,
									Value: "n",
									UTF32: true,
								},
								"FORCEPVE_MIN_LEVEL": {
									Type:  mcts.Int,
									Value: 0,
								},
								"FORCEPVE_UNTIL_MATCHES": {
									Type:  mcts.Int,
									Value: 0,
								},
								"FORCEPVE_UNTIL_WINS": {
									Type:  mcts.Int,
									Value: 0,
								},
								"FRIEND_SLOTS": {
									Type:  mcts.Int,
									Value: 0,
								},
								"GAME_MODE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 0,
								},
								"GAME_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 11402,
								},
								"GOD_LEVEL_REQUIRED": {
									Type:  mcts.Int,
									Value: 0,
								},
								"GOD_LEVEL_REQUIRED_COUNT": {
									Type:  mcts.Int,
									Value: 0,
								},
								"INSTANCE_COUNT": {
									Type:  mcts.Int,
									Value: 0,
								},
								"IN_SAFEMODE": {
									Type:  mcts.Byte,
									Value: 0,
								},
								"IS_DRAFT_MODE_FLAG": {
									Type:  mcts.Byte,
									Value: 0,
								},
								"LEVEL_MAX": {
									Type:  mcts.Int,
									Value: 65535,
								},
								"LEVEL_MIN": {
									Type:  mcts.Int,
									Value: 0,
								},
								"LEVEL_VARIANCE": {
									Type:  mcts.Int,
									Value: 100,
								},
								"LOBBY_BONUS_TIME": {
									Type:  mcts.Int,
									Value: 60,
								},
								"LOBBY_DRAFT_TRADE_IN_SECS": {
									Type:  mcts.Int,
									Value: 30,
								},
								"MAP_ACTIVE_FLAG": {
									Type:  mcts.String,
									Value: "y",
									UTF32: true,
								},
								"MAP_GAME_ID": {
									Type:  mcts.Int,
									Value: 1897,
								},
								"MATCH_QUEUE_ID": {
									Type:  mcts.QueueId,
									Value: 42949673383,
								},
								"MAX_PLAYERS_PER_SIDE": {
									Type:  mcts.Int,
									Value: 5,
								},
								"MAX_PLAYERS_PER_TEAM": {
									Type:  mcts.Int,
									Value: 5,
								},
								"MAX_PLAYER_COUNT": {
									Type:  mcts.Int,
									Value: 10,
								},
								"MAX_SIDE_DELTA": {
									Type:  mcts.Int,
									Value: 0,
								},
								"MIN_PLAYERS_PER_SIDE": {
									Type:  mcts.Int,
									Value: 1,
								},
								"MIN_PLAYERS_PER_TEAM": {
									Type:  mcts.Int,
									Value: 0,
								},
								"NO_SPECTATING_FLAG": {
									Type:  mcts.Byte,
									Value: 0,
								},
								"OFFICIAL_FLAG": {
									Type:  mcts.Byte,
									Value: 1,
								},
								"PASSWORD_FLAG": {
									Type:  mcts.Byte,
									Value: 0,
								},
							},
						},
					},
				},
			},
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "\u003Ci\u003E\u003Cu\u003E\u003Cfont color=\u0022#176CFF\u0022\u003Epas\u003C/font\u003Eer\u003Cfont color=\u0022#FF1717\u0022\u003Ever\u003C/font\u003E\u003C/u\u003E\u003C/i\u003E",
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

func sendProfileClasses(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "GET_PROFILE_CLASSES",
		Entries: map[string]*mcts.Entry{
			"DATA_SET": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"BOT_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 10849,
								},
								"CLASS_MSG_ID": {
									Type:  mcts.String,
									Value: "178458",
									UTF32: true,
								},
								"CLASS_NAME": {
									Type:  mcts.String,
									Value: "TgGame.TgPawn_Lex",
									UTF32: true,
								},
								"CONTROLLER_CLASS_RES_ID": {
									Type:  mcts.Int,
									Value: 0,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 200,
								},
								"DESC_MSG_ID": {
									Type:  mcts.Int,
									Value: 178459,
								},
								"LOOT_TABLE_ITEM_ID": {
									Type:  mcts.Int,
									Value: 23219,
								},
								"PAWN_CLASS_RES_ID": {
									Type:  mcts.Int,
									Value: 27672,
								},
								"PROFILE_ID": {
									Type:  mcts.Int,
									Value: 2362,
								},
							},
						},
					},
				},
			},
			"LOOT_TABLE_ID": {
				Type:  mcts.Int,
				Value: 475,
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

func updateInventory(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "UPDATE_INVENTORY",
		Entries: map[string]*mcts.Entry{
			"DATA_SET_PLAYER_INVENTORY": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"ACQUIRE_DATETIME": {
									Type:  mcts.DateTime,
									Value: time.Now().UnixNano() - 86400000000000, // 1 day ago
								},
								"CHARACTER_ID": {
									Type:  mcts.CharacterId,
									Value: 0,
								},
								"INSTANCE_COUNT": {
									Type:  mcts.Int,
									Value: 1,
								},
								"IS_OWNED": {
									Type:  mcts.Byte,
									Value: 1,
								},
								"IS_TRANSIENT": {
									Type:  mcts.Byte,
									Value: 1,
								},
								"ITEM_ID": {
									Type:  mcts.Int,
									Value: 23120,
								},
								"ITEM_SUBTYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 0,
								},
								"ITEM_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 10754,
								},
								"LEVEL": {
									Type:  mcts.Int,
									Value: 0,
								},
								"PLAYER_SESSION_INVENTORY_ID": {
									Type:  mcts.Int,
									Value: 27,
								},
								"PRODUCTION_COST": {
									Type:  mcts.Int,
									Value: 0,
								},
								"REF_BOT_ID": {
									Type:  mcts.Int,
									Value: 0,
								},
								"REMAINING_SECONDS": {
									Type:  mcts.Int,
									Value: 0,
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
		return err
	}

	packet.Data = data
	packet.Send(*conn)
	return nil
}

func chatConfig(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "CHAT_CONFIG",
		Entries: map[string]*mcts.Entry{
			"DATA_SET": {
				Type: mcts.DataSet,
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

func chatMessageId(channel int, msgid int, p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "CHAT_MESSAGE",
		Entries: map[string]*mcts.Entry{
			"CHAT_CH_TYPE": {
				Type:  mcts.Int,
				Value: channel,
			},
			"MSG_ID": {
				Type:  mcts.Int,
				Value: msgid,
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

func chatMessage(channel int, message string, p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "CHAT_MESSAGE",
		Entries: map[string]*mcts.Entry{
			"CHAT_CH_TYPE": {
				Type:  mcts.Int,
				Value: channel,
			},
			"MESSAGE": {
				Type:  mcts.String,
				Value: message,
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

func updatePlayer(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "UPDATE_PLAYER",
		Entries: map[string]*mcts.Entry{
			"CREDIT_VALUE": {
				Type:  mcts.Int,
				Value: 69420,
			},
			"DATA_SET": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"PLAYER_ID": {
									Type:  mcts.PlayerId,
									Value: 10000000001,
								},
								"TOKEN_VALUE": {
									Type:  mcts.Int,
									Value: 69420,
								},
								"XP_LEVEL": {
									Type:  mcts.Int,
									Value: 379257,
								},
								"XP_VALUE": {
									Type:  mcts.Int,
									Value: 379257,
								},
							},
						},
					},
				},
			},
			"DATA_SET_CHAR_PROFILES": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"CHARACTER_ID": {
									Type:  mcts.CharacterId,
									Value: 16026473534,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CHARACTER_ID": {
									Type:  mcts.CharacterId,
									Value: 16026473504,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CHARACTER_ID": {
									Type:  mcts.CharacterId,
									Value: 16026473503,
								},
							},
						},
					},
				},
			},
			"DATA_SET_CURRENCY": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 69420,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 1605,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 69420,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 69420,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 17755,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 69420,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 69420,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 20284,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 69420,
								},
							},
						},
					},
				},
			},
			"EVENT_POINTS": {
				Type:  mcts.Int,
				Value: 69420,
			},
			"GOODWILL_POINTS": {
				Type:  mcts.Int,
				Value: 69420,
			},
			"LEVEL": {
				Type:  mcts.Int,
				Value: 420,
			},
			"PLAYER_ID": {
				Type:  mcts.Int,
				Value: 10000000001,
			},
			"TOKEN_VALUE": {
				Type:  mcts.Int,
				Value: 69420,
			},
			"XP_LEVEL": {
				Type:  mcts.Int,
				Value: 379257,
			},
			"XP_VALUE": {
				Type:  mcts.Int,
				Value: 379257,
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

func updatePlayer2(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionHash: 0xB7CCC14A,
		Entries: map[string]*mcts.Entry{
			"ACCOUNT_ID": {
				Type:  mcts.Int,
				Value: 10000000001,
			},
			"DATA_SET_CHAR_PROFILES": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"ACQUISITION_ID": {
									Type:  mcts.Long,
									Value: 0,
								},
								"AVAILABLE_UNTIL_DATETIME": {
									Type:  mcts.DateTime,
									Value: time.Now().UnixNano() + 86400000000000, // 1 day
								},
								"CHARACTER_ID": {
									Type:  mcts.CharacterId,
									Value: 16026473534,
								},
								"CLASS_MSG_ID": {
									Type:  mcts.String,
									Value: "0",
									UTF32: true,
								},
								"CREDIT_VALUE": {
									Type:  mcts.Int,
									Value: 0,
								},
								"DATA_SET_PLAYER_INVENTORY": {
									Type: mcts.DataSet,
									DataSet: mcts.RowSet{
										Rows: []mcts.Row{
											{
												Entries: map[string]*mcts.Entry{
													"ACQUIRE_DATETIME": {
														Type:  mcts.Long,
														Value: time.Now().UnixNano() - 86400000000000, // 1 day ago
													},
													"CHARACTER_ID": {
														Type:  mcts.CharacterId,
														Value: 16026473534,
													},
													"INSTANCE_COUNT": {
														Type:  mcts.Int,
														Value: 1,
													},
													"IS_OWNED": {
														Type:  mcts.Byte,
														Value: 1,
													},
													"IS_TRANSIENT": {
														Type:  mcts.Byte,
														Value: 0,
													},
													"ITEM_ID": {
														Type:  mcts.Int,
														Value: 16531,
													},
													"ITEM_SUBTYPE_VALUE_ID": {
														Type:  mcts.Int,
														Value: 0,
													},
													"ITEM_TYPE_VALUE_ID": {
														Type:  mcts.Int,
														Value: 10230,
													},
													"LEVEL": {
														Type:  mcts.Int,
														Value: 0,
													},
													"PLAYER_SESSION_INVENTORY_ID": {
														Type:  mcts.Int,
														Value: 1,
													},
													"PRODUCTION_COST": {
														Type:  mcts.Int,
														Value: 0,
													},
													"REF_BOT_ID": {
														Type:  mcts.Int,
														Value: 2362,
													},
													"REMAINING_SECONDS": {
														Type:  mcts.Int,
														Value: 0,
													},
												},
											},
										},
									},
								},
								"OWNERSHIP_VALUE_ID": {
									Type:  mcts.Int,
									Value: 10145,
								},
								"PERK_ONE": {
									Type:  mcts.Int,
									Value: 0,
								},
								"PERK_THREE": {
									Type:  mcts.Int,
									Value: 0,
								},
								"PERK_TWO": {
									Type:  mcts.Int,
									Value: 0,
								},
								"PROFILE_ID": {
									Type:  mcts.Int,
									Value: 2362,
								},
								"REMAINING_SECONDS": {
									Type:  mcts.Int,
									Value: 0,
								},
								"SELECTION_ORDER": {
									Type:  mcts.Int,
									Value: 0,
								},
								"SKIN_ITEM_ID": {
									Type:  mcts.Int,
									Value: 0,
								},
								"TIME_PLAYED_SECS": {
									Type:  mcts.Int,
									Value: 0,
								},
								"VOICE_PACK_VALUE_ID": {
									Type:  mcts.Int,
									Value: 0,
								},
								"XP_LEVEL": {
									Type:  mcts.Int,
									Value: 0,
								},
								"XP_VALUE": {
									Type:  mcts.Int,
									Value: 0,
								},
								"TOKEN_VALUE": {
									Type:  mcts.Int,
									Value: 0,
								},
							},
						},
					},
				},
			},
			"DATA_SET_PLAYER_INVENTORY": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"ACQUIRE_DATETIME": {
									Type:  mcts.DateTime,
									Value: time.Now().UnixNano() - 86400000000000, // 1 day ago
								},
								"CHARACTER_ID": {
									Type:  mcts.CharacterId,
									Value: 0,
								},
								"INSTANCE_COUNT": {
									Type:  mcts.Int,
									Value: 1,
								},
								"IS_OWNED": {
									Type:  mcts.Byte,
									Value: 1,
								},
								"IS_TRANSIENT": {
									Type:  mcts.Byte,
									Value: 0,
								},
								"ITEM_ID": {
									Type:  mcts.Int,
									Value: 16429,
								},
								"ITEM_SUBTYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 16846,
								},
								"ITEM_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 217,
								},
								"LEVEL": {
									Type:  mcts.Int,
									Value: 0,
								},
								"PLAYER_SESSION_INVENTORY_ID": {
									Type:  mcts.Int,
									Value: 19,
								},
								"PRODUCTION_COST": {
									Type:  mcts.Int,
									Value: 0,
								},
								"REF_BOT_ID": {
									Type:  mcts.Int,
									Value: 2285,
								},
								"REMAINING_SECONDS": {
									Type:  mcts.Int,
									Value: 0,
								},
							},
						},
					},
				},
			},
			"ERROR_CODE": {
				Type:  mcts.Int,
				Value: 4,
			},
			"PLAYER_ID": {
				Type:  mcts.Int,
				Value: 10000000001,
			},
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "\u003Ci\u003E\u003Cu\u003E\u003Cfont color=\u0022#176CFF\u0022\u003Epas\u003C/font\u003Eer\u003Cfont color=\u0022#FF1717\u0022\u003Ever\u003C/font\u003E\u003C/u\u003E\u003C/i\u003E",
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
