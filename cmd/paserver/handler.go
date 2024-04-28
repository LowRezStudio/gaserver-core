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
	time.Sleep(1 * time.Second)
	err = updateLoginStatus(*conn, 224516)
	if err != nil {
		return err
	}
	time.Sleep(1 * time.Second)
	err = updateLoginStatus(*conn, 1000167209)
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
		Encrypted:    0x01,
		FunctionName: "PLAYER_SVC_USER_LOGIN_STATUS",
		Entries: map[string]*mcts.Entry{
			"MSG_ID": {
				Type:  mcts.Int,
				Value: msgID,
			},
			"CONNECTION_HANDLE": {
				Type:  mcts.Int,
				Value: 0,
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
			"AB_GROUP": {
				Type:  mcts.Int,
				Value: 2,
			},
			"ACCESS_TOKEN": {
				Type:  mcts.String,
				Value: "3a8b9cc13e7d4fb7aeef059ea572fcb1",
				UTF32: true,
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
