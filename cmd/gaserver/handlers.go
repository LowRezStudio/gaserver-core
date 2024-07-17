package main

import (
	"fmt"

	"xiloe.fr/gaserver/internal/mcts"
)

var PacketHandlers = map[string]func(*mcts.Packet, *Client) error{
	"RELAY_LOG":          handleRelayLog,
	"GSC_USER_LOGIN":     handleLogin,
	"GSC_CHARACTER_LIST": handleCharacterList,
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

func handleCharacterList(p *mcts.Packet, c *Client) error {
	// Ignore packet for now
	_ = p

	packet := &mcts.Packet{
		FunctionName: "GSC_CHARACTER_LIST",
		Entries: map[string]*mcts.Entry{
			"PLAYER_NAME": {
				Type:  mcts.String,
				Value: "Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe Xiloe ",
			},
			"DATA_SET": {
				Type:    mcts.DataSet,
				DataSet: mcts.RowSet{},
			},
			"DATA_SET_CHAR_MORPH_SETTINGS": {
				Type:    mcts.DataSet,
				DataSet: mcts.RowSet{},
			},
			"DATA_SET_PLAYER_INVENTORY": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"SUCCESS": {
									Type:  mcts.Byte,
									Value: 1,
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

	fmt.Println("Login response size:", len(data))

	packet.Data = data
	err = packet.Send(c.conn)
	if err != nil {
		return err
	}

	return nil
}
