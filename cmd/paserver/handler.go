package main

import (
	"fmt"
	"net"

	"xiloe.fr/paserver/internal/mcts"
)

func handleHello(p mcts.Packet, conn net.Conn) error {
	packet := mcts.Packet{
		Encrypted:    0x01,
		FunctionName: "HELLO",
		Entries: []mcts.Entry{
			{
				Field: mcts.Field{
					Type: mcts.Blob,
					Name: "KEY_BLOB",
				},
				Data: []byte{0x00, 0x00, 0x00, 0x00},
			},
			{
				Field: mcts.Field{
					Type: mcts.Guid,
					Name: "SESSION_GUID",
				},
				Data: []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			},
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
					Type: mcts.Grouped,
				},
				GroupEntries: []mcts.Entry{
					{
						Field: mcts.Field{
							Type: mcts.Long,
							Name: "GAME_VERSION_RAW",
						},
						Data: []byte{0x05, 0x00, 0xE6, 0x15, 0x02, 0x00, 0x07, 0x00},
					},
					{
						Field: mcts.Field{
							Type: mcts.Long,
							Name: "OWNER_ID",
						},
						Data: []byte{0x00, 0x00, 0x00, 0x00, 0x09, 0x00, 0x00, 0x00},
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
	packet.Send(conn)
	return nil
}

func handlePlayerSVCUserLogin(p mcts.Packet, conn net.Conn) error {
	fmt.Println("Received PLAYER_SVC_USER_LOGIN packet from:", p.Entries[0].RowSets[0].Rows[0].Entries[0].ReadData())

	err := updateLoginStatus(conn, 1000167209)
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
