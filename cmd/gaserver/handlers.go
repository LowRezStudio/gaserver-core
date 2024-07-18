package main

import (
	"fmt"

	"xiloe.fr/gaserver/internal/mcts"
)

var PacketHandlers = map[string]func(*mcts.Packet, *Client) error{
	"RELAY_LOG":            handleRelayLog,
	"GSC_USER_LOGIN":       handleLogin,
	"GSC_CHARACTER_LIST":   handleCharacterList,
	"GSC_SELECT_CHARACTER": handleSelectCharacter,
}

func handleRelayLog(p *mcts.Packet, c *Client) error {
	// _, err := c.conn.Write([]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
	// if err != nil {
	// 	return err
	// }

	return nil
}

func handleLogin(p *mcts.Packet, c *Client) error {
	clientVersion := p.Entries["VERSION"].Value.(uint32)
	fmt.Printf("Client version: %d\n", clientVersion)

	// TODO: Check versions
	serverVersion := uint32(0x01050001)
	if clientVersion != serverVersion {
		return fmt.Errorf("Client version mismatch: %d != %d", clientVersion, serverVersion)
	}

	packet := &mcts.Packet{
		FunctionName: "GSC_USER_LOGIN",
		Entries: map[string]*mcts.Entry{
			"VERSION": {
				Type:  mcts.Int,
				Value: serverVersion,
			},
			"SESSION_GUID": {
				Type:  mcts.Guid,
				Value: []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF},
			},
		},
	}

	if p.Entries["USER_NAME"] != nil {
		// TODO: Send VOIP before login response

		// Send the login response packet
		handleLoginResponse(p, c)
		return nil
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn)
	if err != nil {
		return err
	}

	return nil
}

func handleSelectCharacter(p *mcts.Packet, c *Client) error {
	// Ignore packet for now
	_ = p

	packet := &mcts.Packet{
		FunctionName: "GSC_SELECT_CHARACTER",
		Entries: map[string]*mcts.Entry{
			"AGENCY_ID": {
				Type:  mcts.Dword,
				Value: 10000,
			},
			"AGENCY_NAME": {
				Type:  mcts.String,
				Value: "GASA",
			},
			"ALLIANCE_ID": {
				Type:  mcts.Dword,
				Value: 10000,
			},
			"CHARACTER_ID": {
				Type:  mcts.Dword,
				Value: 1000000,
			},
			"CHAT_NET_ADDR": {
				Type:  mcts.Qword,
				Value: 5585191874888663000,
			},
			"CLASS_MSG_ID": {
				Type:  mcts.Dword,
				Value: 22976,
			},
			"HOME_MAP_GAME_ID": {
				Type:  mcts.Dword,
				Value: 1390,
			},
			"LEVEL": {
				Type:  mcts.Dword,
				Value: 999,
			},
			"MAP_NAME_MSG_ID": {
				Type:  mcts.Dword,
				Value: 0,
			},
			"OFFLINE_FLAG": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "GAServer Player",
			},
			"PROFILE_ID": {
				Type:  mcts.Dword,
				Value: 597,
			},
			"SKILL_RATING": {
				Type:  mcts.Dword, // TODO: This is a float, but we don't support them yet
				Value: 0,
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn)
	if err != nil {
		return err
	}

	// Send player to the server
	handleGoPlay(c, p)

	return nil
}

func handleGoPlay(c *Client, p *mcts.Packet) error {
	// Ignore packet for now
	_ = p

	packet := &mcts.Packet{
		FunctionName: "GSC_GO_PLAY",
		Entries: map[string]*mcts.Entry{
			"CHARACTER_ID": {
				Type:  mcts.Dword,
				Value: 1000000,
			},
			"DESC_MSG_ID": {
				Type:  mcts.Dword,
				Value: 0,
			},
			"ENTRY_BACKGROUND_IMAGE_RES_ID": {
				Type:  mcts.Dword,
				Value: 6848,
			},
			"FRIENDLY_NAME_MSG_ID": {
				Type:  mcts.Dword,
				Value: 51918,
			},
			"HOST_NET_ADDR": {
				Type:  mcts.Qword,
				Value: 5585191876583162000,
			},
			"MAP_FILENAME": {
				Type:  mcts.String,
				Value: "SD_Zone_P.ut3",
			},
			"MAP_GAME_ID": {
				Type:  mcts.Dword,
				Value: 1390,
			},
			"MAP_INSTANCE_ID": {
				Type:  mcts.Dword,
				Value: 21916154,
			},
			"MAP_TYPE": {
				Type:  mcts.Dword,
				Value: 1362,
			},
			"MAX_PLAYERS_PER_TEAM": {
				Type:  mcts.Dword,
				Value: 10,
			},
			"NAME_MSG_ID": {
				Type:  mcts.Dword,
				Value: 51918,
			},
			"NON_COMBAT": {
				Type:  mcts.Byte,
				Value: 0,
			},
			"PARAMETERS": {
				Type:  mcts.String,
				Value: "",
			},
			"PLAYER_CAP_HARD": {
				Type:  mcts.Dword,
				Value: 25,
			},
			"PLAYER_CAP_SOFT": {
				Type:  mcts.Dword,
				Value: 20,
			},
			"PLAYER_COUNT": {
				Type:  mcts.Dword,
				Value: 3,
			},
			"SEQUENCE_NUMBER": {
				Type:  mcts.Dword,
				Value: 1,
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn)
	if err != nil {
		return err
	}

	return nil
}

func handleCharacterList(p *mcts.Packet, c *Client) error {
	// Ignore packet for now
	_ = p

	packet := &mcts.Packet{
		FunctionName: "GSC_CHARACTER_LIST",
		Entries: map[string]*mcts.Entry{
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "Hello from gaserver!",
			},
			"DATA_SET": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"CHARACTER_ID": {
									Type:  mcts.Dword,
									Value: 1000000,
								},
								"GENDER_TYPE_VALUE_ID": {
									Type:  mcts.Dword,
									Value: 852,
								},
								"HAIR_ASM_ID": {
									Type:  mcts.Dword,
									Value: 1975,
								},
								"HEAD_ASM_ID": {
									Type:  mcts.Dword,
									Value: 1593,
								},
								"MAP_NAME": {
									Type:  mcts.String,
									Value: "GAServer",
								},
								"PROFILE_ID": {
									Type:  mcts.Dword,
									Value: 1318,
								},
								"SKILL_GROUP_SET_ID": {
									Type:  mcts.Dword,
									Value: 17,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CHARACTER_ID": {
									Type:  mcts.Dword,
									Value: 1000000,
								},
								"GENDER_TYPE_VALUE_ID": {
									Type:  mcts.Dword,
									Value: 852,
								},
								"HAIR_ASM_ID": {
									Type:  mcts.Dword,
									Value: 1975,
								},
								"HEAD_ASM_ID": {
									Type:  mcts.Dword,
									Value: 1593,
								},
								"MAP_NAME": {
									Type:  mcts.String,
									Value: "GAServer",
								},
								"PROFILE_ID": {
									Type:  mcts.Dword,
									Value: 1326,
								},
								"SKILL_GROUP_SET_ID": {
									Type:  mcts.Dword,
									Value: 17,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CHARACTER_ID": {
									Type:  mcts.Dword,
									Value: 1000003,
								},
								"GENDER_TYPE_VALUE_ID": {
									Type:  mcts.Dword,
									Value: 849,
								},
								"HAIR_ASM_ID": {
									Type:  mcts.Dword,
									Value: 1975,
								},
								"HEAD_ASM_ID": {
									Type:  mcts.Dword,
									Value: 1593,
								},
								"MAP_NAME": {
									Type:  mcts.String,
									Value: "GAServer",
								},
								"PROFILE_ID": {
									Type:  mcts.Dword,
									Value: 681,
								},
								"SKILL_GROUP_SET_ID": {
									Type:  mcts.Dword,
									Value: 17,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"CHARACTER_ID": {
									Type:  mcts.Dword,
									Value: 1000002,
								},
								"GENDER_TYPE_VALUE_ID": {
									Type:  mcts.Dword,
									Value: 853,
								},
								"HAIR_ASM_ID": {
									Type:  mcts.Dword,
									Value: 1975,
								},
								"HEAD_ASM_ID": {
									Type:  mcts.Dword,
									Value: 1580,
								},
								"MAP_NAME": {
									Type:  mcts.String,
									Value: "GAServer 123 123 123",
								},
								"PROFILE_ID": {
									Type:  mcts.Dword,
									Value: 567,
								},
								"SKILL_GROUP_SET_ID": {
									Type:  mcts.Dword,
									Value: 11,
								},
							},
						},
					},
				},
			},
			"DATA_SET_CHAR_MORPH_SETTINGS": {
				Type:    mcts.DataSet,
				DataSet: mcts.RowSet{},
			},
			"DATA_SET_PLAYER_INVENTORY": {
				Type:    mcts.DataSet,
				DataSet: mcts.RowSet{},
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn)
	if err != nil {
		return err
	}

	return nil
}

func handleLoginResponse(p *mcts.Packet, c *Client) error {
	// Ignore packet for now
	_ = p

	packet := &mcts.Packet{
		FunctionName: "GSC_USER_LOGIN_RESPONSE",
		Entries: map[string]*mcts.Entry{
			"SUCCESS": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"SESSION_GUID": {
				Type:  mcts.Guid,
				Value: []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF},
			},
			"AFK_TIMEOUT_SEC": {
				Type:  mcts.Int,
				Value: 900,
			},
			"BANNED_UNTIL_DATETIME": {
				Type:  mcts.Qword,
				Value: 0,
			},
			"CONNECTION_HANDLE": {
				Type:  mcts.Int,
				Value: 317,
			},
			"DISPLAY_EULA_FLAG": {
				Type:  mcts.String,
				Value: "n",
			},
			"GAME_BITS": {
				Type:  mcts.Int,
				Value: 15,
			},
			"MSG_ID": {
				Type:  mcts.Int,
				Value: 18761, // Login is valid
			},
			"NET_ACCESS_FLAGS": {
				Type:  mcts.Qword,
				Value: 33551352,
			},
			"PLAYER_ID": {
				Type:  mcts.Int,
				Value: 1521365,
			},
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "Hello from gaserver",
			},
			"TEXT_VALUE": {
				Type:  mcts.String,
				Value: "pause",
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn)
	if err != nil {
		return err
	}

	return nil
}
