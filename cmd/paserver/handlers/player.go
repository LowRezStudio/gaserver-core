package handlers

import (
	"net"
	"time"

	"xiloe.fr/paserver/internal/mcts"
)

// TODO: Make types for updateInventory, makeCharProfile, makeInventory, etc. to make it easier to read and understand
// Use a for loop to make the inventories instead of manually adding them all line by line

func setPlayerCurrencies(p *mcts.Packet) {
	rows := []mcts.Row{
		{
			Entries: map[string]*mcts.Entry{
				"CURRENCY_LEVEL": {
					Type:  mcts.Int,
					Value: 999999999,
				},
				"CURRENCY_TYPE_VALUE_ID": {
					Type:  mcts.Int,
					Value: 1605,
				},
				"CURRENCY_VALUE": {
					Type:  mcts.Int,
					Value: 999999999,
				},
			},
		},
		{
			Entries: map[string]*mcts.Entry{
				"CURRENCY_LEVEL": {
					Type:  mcts.Int,
					Value: 999999999,
				},
				"CURRENCY_TYPE_VALUE_ID": {
					Type:  mcts.Int,
					Value: 17755,
				},
				"CURRENCY_VALUE": {
					Type:  mcts.Int,
					Value: 999999999,
				},
			},
		},
		{
			Entries: map[string]*mcts.Entry{
				"CURRENCY_LEVEL": {
					Type:  mcts.Int,
					Value: 999999999,
				},
				"CURRENCY_TYPE_VALUE_ID": {
					Type:  mcts.Int,
					Value: 20284,
				},
				"CURRENCY_VALUE": {
					Type:  mcts.Int,
					Value: 999999999,
				},
			},
		},
	}

	p.Entries["DATA_SET_CURRENCY"] = &mcts.Entry{
		Type: mcts.DataSet,
		DataSet: mcts.RowSet{
			Rows: rows,
		},
	}
}

func setLoadouts(p *mcts.Packet, charid int, id int, sortorder int, typevalueid int) {
	rows := []mcts.Row{}
	rows = append(rows, makeLoadout(1, 15177, 14236517543, 17020))
	rows = append(rows, makeLoadout(1, 15868, 14236517544, 17022))

	p.Entries["DATA_SET_LOADOUTS"] = &mcts.Entry{
		Type: mcts.DataSet,
		DataSet: mcts.RowSet{
			Rows: []mcts.Row{
				{
					Entries: map[string]*mcts.Entry{
						"CHARACTER_ID": {
							Type:  mcts.CharacterId,
							Value: charid,
						},
						"LOADOUT_ID": {
							Type:  mcts.Int,
							Value: id,
						},
						"SORT_ORDER": {
							Type:  mcts.Int,
							Value: sortorder,
						},
						"TYPE_VALUE_ID": {
							Type:  mcts.Int,
							Value: typevalueid,
						},
						"DATA_SET_LOADOUT_ITEMS": {
							Type: mcts.DataSet,
							DataSet: mcts.RowSet{
								Rows: rows,
							},
						},
					},
				},
			},
		},
	}
}

func setCharProfiles(p *mcts.Packet) {
	rows, inventory := []mcts.Row{}, []mcts.Row{}

	inventory = append(inventory, makeInventory(1, 16026473534, 2362, 16531, 10230, 0, 0, 1))
	rows = append(rows, makeCharProfile(16026473534, 2362, "0", 0, 10147, 0, 0, 0, inventory))

	inventory = append(inventory, makeInventory(1, 16026473533, 2529, 24885, 10230, 0, 0, 1))
	rows = append(rows, makeCharProfile(16026473533, 2529, "0", 0, 10147, 0, 0, 0, inventory))

	inventory = append(inventory, makeInventory(1, 16026473532, 2285, 14173, 10230, 0, 0, 1))
	rows = append(rows, makeCharProfile(16026473532, 2285, "0", 0, 10147, 15177, 352307, 352307, inventory))

	inventory = append(inventory, makeInventory(1, 16026473531, 2491, 23301, 10230, 0, 0, 1))
	rows = append(rows, makeCharProfile(16026473531, 2491, "0", 0, 10147, 0, 0, 0, inventory))

	p.Entries["DATA_SET_CHAR_PROFILES"] = &mcts.Entry{
		Type: mcts.DataSet,
		DataSet: mcts.RowSet{
			Rows: rows,
		},
	}
}

func setPlayerInventory(p *mcts.Packet) {
	rows := []mcts.Row{}
	rows = append(rows, makeInventory(1, 0, 0, 27365, 15289, 17228, 0, 1))   // Spray
	rows = append(rows, makeInventory(2, 0, 0, 27788, 1266, 0, 0, 1))        // Receipt
	rows = append(rows, makeInventory(3, 0, 0, 33337, 1266, 0, 0, 1))        // Receipt
	rows = append(rows, makeInventory(4, 0, 0, 30910, 1266, 0, 0, 1))        // Receipt
	rows = append(rows, makeInventory(5, 0, 0, 32827, 15494, 0, 0, 1))       // Title
	rows = append(rows, makeInventory(6, 0, 0, 32805, 1266, 0, 0, 1))        // Receipt
	rows = append(rows, makeInventory(7, 0, 0, 31225, 1266, 0, 0, 1))        // Receipt
	rows = append(rows, makeInventory(8, 0, 0, 28021, 1266, 0, 0, 1))        // Receipt
	rows = append(rows, makeInventory(9, 0, 0, 30755, 1266, 0, 0, 1))        // Receipt
	rows = append(rows, makeInventory(10, 0, 0, 30488, 1266, 0, 0, 22))      // Receipt
	rows = append(rows, makeInventory(11, 0, 0, 31067, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(12, 0, 0, 31548, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(13, 0, 0, 31675, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(14, 0, 0, 32213, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(15, 0, 0, 32688, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(16, 0, 0, 32696, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(17, 0, 0, 32909, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(18, 0, 0, 32994, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(19, 0, 2285, 16429, 217, 16846, 0, 1)) // Device
	rows = append(rows, makeInventory(20, 0, 0, 23849, 15318, 16687, 0, 99)) // Team Booster
	rows = append(rows, makeInventory(21, 0, 0, 33404, 1266, 0, 0, 1))       // Receipt
	rows = append(rows, makeInventory(22, 0, 0, 33247, 15494, 0, 0, 1))      // Title
	rows = append(rows, makeInventory(23, 0, 0, 27883, 10913, 0, 0, 1))      // Announcer
	rows = append(rows, makeInventory(24, 0, 0, 18839, 11403, 0, 0, 1))      // Entitlement
	rows = append(rows, makeInventory(25, 0, 0, 27301, 15494, 0, 0, 1))      // Title
	rows = append(rows, makeInventory(26, 0, 0, 33169, 1266, 0, 0, 1))       // Receipt

	p.Entries["DATA_SET_PLAYER_INVENTORY"] = &mcts.Entry{
		Type: mcts.DataSet,
		DataSet: mcts.RowSet{
			Rows: rows,
		},
	}
}

func updateInventory(conn *net.Conn, playerid int, sessioninventory int, charId int, refbotid int, itemid int, itemtypeid int, itemsubtypeid int, transient int, count int) error {
	rows := []mcts.Row{}
	rows = append(rows, makeInventory(sessioninventory, charId, refbotid, itemid, itemtypeid, itemsubtypeid, transient, count))

	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "UPDATE_INVENTORY",
		Entries: map[string]*mcts.Entry{
			"DATA_SET_PLAYER_INVENTORY": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: rows,
				},
			},
			"PLAYER_ID": {
				Type:  mcts.PlayerId,
				Value: playerid,
			},
		},
	}

	setPlayerInventory(packet)

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	packet.Send(*conn)
	return nil
}

func makeLoadout(count int, itemid int, loadoutitemid int, loadoutitemvalueid int) mcts.Row {
	row := mcts.Row{
		Entries: map[string]*mcts.Entry{
			"COUNT": {
				Type:  mcts.Int,
				Value: count,
			},
			"ITEM_ID": {
				Type:  mcts.Int,
				Value: itemid,
			},
			"LOADOUT_ITEM_ID": {
				Type:  mcts.Long,
				Value: loadoutitemid,
			},
			"LOADOUT_ITEM_VALUE_ID": {
				Type:  mcts.Int,
				Value: loadoutitemvalueid,
			},
		},
	}
	return row
}

func makeCharProfile(charId int, refbotid int, classid string, creditvalue int, ownershipid int, skinid int, xplevel int, xpvalue int, playerinventory []mcts.Row) mcts.Row {
	row := mcts.Row{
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
				Value: charId,
			},
			"CLASS_MSG_ID": {
				Type:  mcts.String,
				Value: classid,
				UTF32: true,
			},
			"CREDIT_VALUE": {
				Type:  mcts.Int,
				Value: creditvalue,
			},
			"OWNERSHIP_VALUE_ID": {
				Type:  mcts.Int,
				Value: ownershipid,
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
				Value: refbotid,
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
				Value: skinid,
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
				Value: xplevel,
			},
			"XP_VALUE": {
				Type:  mcts.Int,
				Value: xpvalue,
			},
		},
	}

	row.Entries["DATA_SET_PLAYER_INVENTORY"] = &mcts.Entry{
		Type: mcts.DataSet,
		DataSet: mcts.RowSet{
			Rows: playerinventory,
		},
	}

	return row
}

// TODO: make this better
func makeSvcCharProfile(charId int, refbotid int, classid string, creditvalue int, ownershipid int, skinid int, xplevel int, xpvalue int, sessioninventory int, itemid int, transient int, count int) mcts.Row {
	row := mcts.Row{
		Entries: map[string]*mcts.Entry{
			"CHARACTER_ID": {
				Type:  mcts.CharacterId,
				Value: charId,
			},
			"CLASS_MSG_ID": {
				Type:  mcts.String,
				Value: classid,
				UTF32: true,
			},
			"CREDIT_VALUE": {
				Type:  mcts.Int,
				Value: creditvalue,
			},
			"OWNERSHIP_VALUE_ID": {
				Type:  mcts.Int,
				Value: ownershipid,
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
				Value: refbotid,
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
				Value: skinid,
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
				Value: xplevel,
			},
			"XP_VALUE": {
				Type:  mcts.Int,
				Value: xpvalue,
			},
			// TODO: Do this outside of this function so we can add other skins etc in the inventory!!
			"DATA_SET_PLAYER_INVENTORY": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"CHARACTER_ID": {
									Type:  mcts.CharacterId,
									Value: charId,
								},
								"INSTANCE_COUNT": {
									Type:  mcts.Int,
									Value: count,
								},
								"IS_OWNED": {
									Type:  mcts.Byte,
									Value: 1,
								},
								"IS_TRANSIENT": {
									Type:  mcts.Byte,
									Value: transient,
								},
								"ITEM_ID": {
									Type:  mcts.Int,
									Value: itemid,
								},
								"LEVEL": {
									Type:  mcts.Int,
									Value: 0,
								},
								"PLAYER_SESSION_INVENTORY_ID": {
									Type:  mcts.Int,
									Value: sessioninventory,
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

	return row
}

func makeInventory(sessioninventory int, charId int, refbotid int, itemid int, itemtypeid int, itemsubtypeid int, transient int, count int) mcts.Row {
	row := mcts.Row{
		Entries: map[string]*mcts.Entry{
			"ACQUIRE_DATETIME": {
				Type:  mcts.Long,
				Value: time.Now().UnixNano() - 86400000000000, // 1 day ago
			},
			"CHARACTER_ID": {
				Type:  mcts.CharacterId,
				Value: charId,
			},
			"INSTANCE_COUNT": {
				Type:  mcts.Int,
				Value: count,
			},
			"IS_OWNED": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"IS_TRANSIENT": {
				Type:  mcts.Byte,
				Value: transient,
			},
			"ITEM_ID": {
				Type:  mcts.Int,
				Value: itemid,
			},
			"ITEM_SUBTYPE_VALUE_ID": {
				Type:  mcts.Int,
				Value: itemsubtypeid,
			},
			"ITEM_TYPE_VALUE_ID": {
				Type:  mcts.Int,
				Value: itemtypeid,
			},
			"LEVEL": {
				Type:  mcts.Int,
				Value: 0,
			},
			"PLAYER_SESSION_INVENTORY_ID": {
				Type:  mcts.Int,
				Value: sessioninventory,
			},
			"PRODUCTION_COST": {
				Type:  mcts.Int,
				Value: 0,
			},
			"REF_BOT_ID": {
				Type:  mcts.Int,
				Value: refbotid,
			},
			"REMAINING_SECONDS": {
				Type:  mcts.Int,
				Value: 0,
			},
		},
	}
	return row
}

func sendCharList(p *mcts.Packet, conn *net.Conn) error {
	rows := []mcts.Row{}
	rows = append(rows, makeSvcCharProfile(16026473534, 2362, "0", 0, 10147, 0, 0, 0, 1, 16531, 0, 1))
	// rows = append(rows, makeSvcCharProfile(16026473534, 2362, "0", 0, 10147, 0, 0, 0, 1, 16531, 0, 1))
	// rows = append(rows, makeSvcCharProfile(16026473534, 2362, "0", 0, 10147, 0, 0, 0, 1, 16531, 0, 1))
	// rows = append(rows, makeSvcCharProfile(16026473534, 2362, "0", 0, 10147, 0, 0, 0, 1, 16531, 0, 1))

	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PLAYER_SVC_CHARACTER_LIST",
		Entries: map[string]*mcts.Entry{
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "\u003Ci\u003E\u003Cu\u003E\u003Cfont color=\u0022#176CFF\u0022\u003Epas\u003C/font\u003Eer\u003Cfont color=\u0022#FF1717\u0022\u003Ever\u003C/font\u003E\u003C/u\u003E\u003C/i\u003E",
				UTF32: true,
			},
			"DATA_SET_CHAR_PROFILES": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: rows,
				},
			},
		},
	}
	//setCharProfiles(packet)

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	packet.Send(*conn)
	return nil
}

func updatePlayer(conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "UPDATE_PLAYER",
		Entries: map[string]*mcts.Entry{
			"CREDIT_VALUE": {
				Type:  mcts.Int,
				Value: 999999999,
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
									Value: 999999999,
								},
								"XP_LEVEL": {
									Type:  mcts.Int,
									Value: 974480000,
								},
								"XP_VALUE": {
									Type:  mcts.Int,
									Value: 100000000,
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
									Value: 999999999,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 1605,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 999999999,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 999999999,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 17755,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 999999999,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 999999999,
								},
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 20284,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 999999999,
								},
							},
						},
					},
				},
			},
			"EVENT_POINTS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"GOODWILL_POINTS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"LEVEL": {
				Type:  mcts.Int,
				Value: 999,
			},
			"PLAYER_ID": {
				Type:  mcts.Int,
				Value: 10000000001,
			},
			"TOKEN_VALUE": {
				Type:  mcts.Int,
				Value: 999999999,
			},
			"XP_LEVEL": {
				Type:  mcts.Int,
				Value: 974480000,
			},
			"XP_VALUE": {
				Type:  mcts.Int,
				Value: 100000000,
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

func sendProfileClasses(conn *net.Conn) error {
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

func sendTest(conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionHash: 0xB7CCC14A,
		Entries: map[string]*mcts.Entry{
			"ACCOUNT_ID": {
				Type:  mcts.Int,
				Value: 1000000001,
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
			"ALLOW_CROSSPLAY_FLAG_CLIENT_TYPE": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"ALLOW_CROSSPLAY_FLAG_INPUT_TYPE": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"APPEAR_OFFLINE_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"AVATAR_ITEM_ID": {
				Type:  mcts.Int,
				Value: 0,
			},
			"BATTLE_PASS_XP": {
				Type:  mcts.Int,
				Value: 0,
			},
			"BLOCK_NON_FRIEND_CHAT": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"BOOST_REMAINING_SECS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"CHARACTER_ID": {
				Type:  mcts.Int,
				Value: 0,
			},
			"CLAN_ID": {
				Type:  mcts.Int,
				Value: 0,
			},
			"CLIENT_TYPE": {
				Type:  mcts.Int,
				Value: 1,
			},
			"DND_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"EXE_32BIT_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"GAG_TIMEOUT_SECS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"GAG_TYPE_VALUE_ID": {
				Type:  mcts.Int,
				Value: 0,
			},
			"GAME_VERSION": {
				Type:  mcts.String,
				Value: "7.2.5606.5",
				UTF32: true,
			},
			"LEVEL": {
				Type:  mcts.Int,
				Value: 999,
			},
			"INPUT_TYPE": {
				Type:  mcts.Int,
				Value: 1,
			},
			"MAP_GAME_ID": {
				Type:  mcts.Int,
				Value: 0,
			},
			"MAP_INSTANCE_ID": {
				Type:  mcts.InstanceId,
				Value: 0,
			},
			"MAP_NAME_MSG_ID": {
				Type:  mcts.Int,
				Value: 0,
			},
			"MAP_SERVER_ID": {
				Type:  mcts.ServerId,
				Value: 0,
			},
			"MAP_TYPE": {
				Type:  mcts.Int,
				Value: 0,
			},
			"MATCH_ID": {
				Type:  mcts.Int,
				Value: 0,
			},
			"MISSION_FLAG": {
				Type:  mcts.String,
				Value: "n",
				UTF32: true,
			},
			"MISSION_TIMER_SECONDS": {
				Type:  mcts.Int,
				Value: 0,
			},
			"NET_ACCESS_FLAGS": {
				Type:  mcts.Long,
				Value: 549755813888,
			},
			"OFFLINE_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"PENDING_MAP_GAME_ID": {
				Type:  mcts.Int,
				Value: 0,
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
			"SERVER_ID": {
				Type:  mcts.ServerId,
				Value: 47244655172,
			},
			"SPECTATING_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"STATUS": {
				Type:  mcts.String,
				Value: "",
			},
			"STATUS_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"SYS_SITE_ID": {
				Type:  mcts.Int,
				Value: 2,
			},
			"TAG_NAME": {
				Type:  mcts.String,
				Value: "",
			},
			"TEAM_ID": {
				Type:  mcts.TeamId,
				Value: 51539607552,
			},
			"XP_LEVEL": {
				Type:  mcts.Int,
				Value: 974480000,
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

func setGameMaps(p *mcts.Packet) {
	// maps, err := database.GetMaps(MongoClient)
	// if err != nil {
	// 	fmt.Println("Error getting maps:", err)
	// 	return
	// }

	// for _, m := range maps {
	// 	fmt.Printf("Map: %s\n", m.MAP_FILENAME)
	// }
}
