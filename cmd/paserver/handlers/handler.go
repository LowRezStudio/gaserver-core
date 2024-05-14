package handlers

import (
	"net"
	"time"

	"xiloe.fr/paserver/internal/mcts"
)

const ServerVersion = "0.0.1-dev"

var Handlers = map[string]func(*mcts.Packet, *net.Conn) error{
	"PING":                      handlePing,
	"HELLO":                     handleHello,
	"CHAT_MESSAGE":              handleChatMessage,
	"PLAYER_SVC_USER_LOGIN":     handlePlayerLogin,
	"PLAYER_SVC_CHARACTER_LIST": sendCharList,
	"GET_TICKET_INFO":           sendTicketInfo,
}

func handlePing(p *mcts.Packet, conn *net.Conn) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PING",
		Entries: map[string]*mcts.Entry{
			"START_TIME": {
				Type:  mcts.Int,
				Value: time.Now().Unix(),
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
