package main

import (
	"fmt"
	"net"
	"time"

	"xiloe.fr/paserver/internal/mcts"
)

func handlePing(p mcts.Packet, conn net.Conn) error {
	packet := mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "PING",
		Entries: []mcts.Entry{
			{
				Field: mcts.Field{
					Type: mcts.Int,
					Name: "START_TIME",
				},
				Data: uint32(time.Now().Unix()),
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	packet.Send(conn)

	fmt.Println("Sent PING packet to the client")
	return nil
}

func handleHello(p mcts.Packet, conn net.Conn) error {
	packet := mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "HELLO",
		Entries: []mcts.Entry{
			{
				Field: mcts.Field{
					Type: mcts.Grouped,
				},
				GroupEntries: []mcts.Entry{
					{
						Field: mcts.Field{
							Type: mcts.Byte,
							Name: "OPERATION",
						},
						Data: uint8(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Byte,
							Name: "SUCCESS",
						},
						Data: uint8(1),
					},
				},
			},
			{
				Field: mcts.Field{
					Type: mcts.Long,
					Name: "GAME_VERSION_RAW",
				},
				Data: []byte{0x05, 0x00, 0xE6, 0x15, 0x02, 0x00, 0x07, 0x00},
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	packet.Send(conn)
	return nil
}

func handlePlayerSVCUserLogin(p mcts.Packet, conn net.Conn) error {
	str, err := p.Entries[0].RowSet.Rows[0].Entries[0].ReadString()
	if err != nil {
		return err
	}
	fmt.Println("Received PLAYER_SVC_USER_LOGIN packet from:", str)

	err = updateLoginStatus(conn, 1000167209)
	if err != nil {
		return err
	}

	time.Sleep(1 * time.Second)

	err = playerSVCUserLoginResponse(conn)
	if err != nil {
		return err
	}

	return nil
}

func updateLoginStatus(conn net.Conn, msgID int) error {
	packet := mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "PLAYER_SVC_USER_LOGIN_STATUS",
		Entries: []mcts.Entry{
			{
				Field: mcts.Field{
					Type: mcts.Grouped,
				},
				GroupEntries: []mcts.Entry{
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "MSG_ID",
						},
						Data: uint32(msgID),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "CONNECTION_HANDLE",
						},
						Data: []byte{0x00, 0x00, 0x00, 0x00},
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

func playerSVCUserLoginResponse(conn net.Conn) error {
	packet := mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "PLAYER_SVC_USER_LOGIN_RESPONSE",
		// Entries: []mcts.Entry{
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "PORTAL_IDENTITY",
		// 		},
		// 		Data: []byte{0x00, 0x00},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "PLAYER_NAME",
		// 		},
		// 		Data:  "Xiloe", // TODO: change this to the actual player name
		// 		UTF32: true,
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "CLAN_NAME",
		// 		},
		// 		Data: []byte{0x00, 0x00},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "TAG_NAME",
		// 		},
		// 		Data: []byte{0x00, 0x00},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "CURRENCY_CODE",
		// 		},
		// 		Data:  "EUR",
		// 		UTF32: true,
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_LINKED_PORTAL_IDS",
		// 		},
		// 		RowSets: []mcts.RowSet{
		// 			{
		// 				Rows: []mcts.Row{
		// 					{
		// 						Entries: []mcts.Entry{
		// 							{
		// 								Field: mcts.Field{
		// 									Type: mcts.Int,
		// 									Name: "PORTAL_ID",
		// 								},
		// 								Data: uint32(1),
		// 							},
		// 						},
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "CURRENCY_CODE",
		// 		},
		// 		Data:  "EUR",
		// 		UTF32: true,
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_CURRENCY",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "STATUS",
		// 		},
		// 		Data: []byte{0x00, 0x00},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_PLAYER_INVENTORY",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_GOALS",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_CONFIG",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_TIME_FRAMES",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_EPISODES",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_CHAR_PROFILES",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_ITEM_BUILDS",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_SKILL_BUILDS",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_EXPERIMENTS",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "VIVOX_SERVER_URI",
		// 		},
		// 		Data:  "https://hrpp.www.vivox.com/api2/",
		// 		UTF32: true,
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "TEXT_VALUE",
		// 		},
		// 		Data:  "insert",
		// 		UTF32: true,
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "EMAIL",
		// 		},
		// 		Data:  "xiloe@hirezstudios.com",
		// 		UTF32: true,
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_PROMOTIONS",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_MAP_GAMES",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_APP_SETTINGS",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_GAME_CONFIG",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "JSON_CONFIG_URL",
		// 		},
		// 		Data: []byte{0x00, 0x00},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.DataSet,
		// 			Name: "DATA_SET_JSON",
		// 		},
		// 		RowSets: []mcts.RowSet{},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.String,
		// 			Name: "ACCESS_TOKEN",
		// 		},
		// 		Data:  "3a8b9cc13e7d4fb7aeef059ea572fcb1",
		// 		UTF32: true,
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "PORTAL_ID",
		// 				},
		// 				Data: uint32(1),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "LEVEL",
		// 				},
		// 				Data: uint32(420),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "SYS_SITE_ID",
		// 				},
		// 				Data: uint32(2),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "BOOST_REMAINING_SECS",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "GAG_TIMEOUT_SECS",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "GAG_TYPE_VALUE_ID",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "EARNING_ADJUSTMENT",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "AVATAR_ITEM_ID",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "CREDIT_VALUE",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "EVENT_POINTS",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "LOCKOUT_MINUTES",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "RECOMMENDED_LOOT_ITEM_1",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "RECOMMENDED_LOOT_ITEM_2",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "RECOMMENDED_LOOT_ITEM_3",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "RECOMMENDED_LOOT_ITEM_4",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "MAP_TYPE",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "AFK_TIMEOUT_SEC",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "TREASURE_ROLL_DELAY",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "LOG_CLIENT_TICK_STATS",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "LANG_ID",
		// 				},
		// 				Data: uint32(1),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "DISCONNECT_ON_PING_TIMEOUT_SECS",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "AVAILABLE_LOGIN_BONUS_CLAIMS",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "LOGIN_BONUS_DAY",
		// 				},
		// 				Data: uint32(1),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "AB_GROUP",
		// 				},
		// 				Data: uint32(2),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "AUTHENTICATION_TYPE",
		// 				},
		// 				Data: uint32(1),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "LOGIN_PROCESS",
		// 				},
		// 				Data: uint32(11),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "PUNISH_STATE_VALUE_ID",
		// 				},
		// 				Data: uint32(11226),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "ONLINE_SECS",
		// 				},
		// 				Data: uint32(4259),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "TOKEN_VALUE",
		// 				},
		// 				Data: uint32(26920),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "XP_LEVEL",
		// 				},
		// 				Data: uint32(379257),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "XP_VALUE",
		// 				},
		// 				Data: uint32(379257),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "DURATION",
		// 				},
		// 				Data: uint32(86400),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Int,
		// 					Name: "CONNECTION_HANDLE",
		// 				},
		// 				Data: uint32(759058),
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Byte,
		// 					Name: "DEFAULT_SITE_FLAG",
		// 				},
		// 				Data: uint8(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Byte,
		// 					Name: "USE_CLAN_AVATAR_FLAG",
		// 				},
		// 				Data: uint8(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Byte,
		// 					Name: "PRIVACY_FLAG",
		// 				},
		// 				Data: uint8(0),
		// 			},
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Byte,
		// 					Name: "SUCCESS",
		// 				},
		// 				Data: uint8(1),
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Unsigned,
		// 					Name: "GOODWILL_POINTS",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.Float,
		// 					Name: "PUNISH_POINTS",
		// 				},
		// 				Data: uint32(0),
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.PlayerId,
		// 					Name: "PLAYER_ID",
		// 				},
		// 				Data: uint64(39389663132),
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.CharacterId,
		// 					Name: "CHARACTER_ID",
		// 				},
		// 				Data: uint64(0),
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.ClanId,
		// 					Name: "CLAN_ID",
		// 				},
		// 				Data: uint64(0),
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
		// 			{
		// 				Field: mcts.Field{
		// 					Type: mcts.AccountId,
		// 					Name: "ACCOUNT_ID",
		// 				},
		// 				Data: uint64(9762650766),
		// 			},
		// 		},
		// 	},
		// 	{
		// 		Field: mcts.Field{
		// 			Type: mcts.Grouped,
		// 		},
		// 		GroupEntries: []mcts.Entry{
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
		// 		},
		// 	},
		Entries: []mcts.Entry{
			{
				Field: mcts.Field{
					Type: mcts.String,
					Name: "PLAYER_NAME",
				},
				Data:  "Xiloe test !",
				UTF32: true,
			},
			{
				Field: mcts.Field{
					Type: mcts.Grouped,
				},
				GroupEntries: []mcts.Entry{
					{
						Field: mcts.Field{
							Type: mcts.Byte,
							Name: "SUCCESS",
						},
						Data: uint8(1),
					},
				},
			},
			{
				Field: mcts.Field{
					Type: mcts.Grouped,
				},
				GroupEntries: []mcts.Entry{
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "PORTAL_ID",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "LEVEL",
						},
						Data: uint32(420),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "LANG_ID",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "AVAILABLE_LOGIN_BONUS_CLAIMS",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "LOGIN_BONUS_DAY",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "AUTHENTICATION_TYPE",
						},
						Data: uint32(1),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "LOGIN_PROCESS",
						},
						Data: uint32(11),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "TOKEN_VALUE",
						},
						Data: uint32(69420),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "XP_LEVEL",
						},
						Data: uint32(500),
					},
					{
						Field: mcts.Field{
							Type: mcts.Int,
							Name: "XP_VALUE",
						},
						Data: uint32(500),
					},
				},
			},
		},
	}

	// Add the currencies dataset
	// currencies := datasetCurrencies()
	// packet.Entries = append(packet.Entries, currencies...)

	data, err := packet.Marshal()
	if err != nil {
		fmt.Println("Error marshalling packet:", err)
		return err
	}

	packet.Data = data
	packet.Send(conn)
	return nil
}

// func datasetCurrencies() []mcts.Entry {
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

// 	entry := []mcts.Entry{
// 		{
// 			Field: mcts.Field{
// 				Type: mcts.DataSet,
// 				Name: "DATA_SET_CURRENCY",
// 			},
// 			RowSets: []mcts.RowSet{
// 				{
// 					Rows: []mcts.Row{
// 						{
// 							Entries: []mcts.Entry{},
// 						},
// 					},
// 				},
// 			},
// 		},
// 	}

// 	for _, currency := range currencies {
// 		entry[0].RowSets[0].Rows[0].Entries = append(entry[0].RowSets[0].Rows[0].Entries, mcts.Entry{
// 			Field: mcts.Field{
// 				Type: mcts.Grouped,
// 			},
// 			GroupEntries: []mcts.Entry{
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
