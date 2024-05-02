package handlers

import (
	"fmt"
	"net"
	"strings"

	"xiloe.fr/paserver/internal/mcts"
)

func handleChatMessage(p *mcts.Packet, conn *net.Conn) error {
	channel := p.Entries["CHAT_CH_TYPE"].Value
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
					},
				}

				data, err := packet.Marshal()
				if err != nil {
					return err
				}

				packet.Data = data
				packet.Send(*conn)
				return nil // Don't broadcast the message
			}
		}
	}

	fmt.Printf("Received chat message: %s\n", message)
	broadcastChatMessageString(int(channel.(uint8)), message, conn)

	return nil
}

func sendChatConfig(conn *net.Conn) error {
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

func broadcastChatMessageId(channel int, msgid int, conn *net.Conn) error {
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

func broadcastChatMessageString(channel int, msg string, conn *net.Conn) error {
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
				Value: msg,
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
