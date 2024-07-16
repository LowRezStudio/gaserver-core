package main

import (
	"fmt"
	"log"
	"time"

	"xiloe.fr/gaserver/internal/mcts"
)

var PacketHandlers = map[string]func(*mcts.Packet, *Client) error{
	"HELLO":                 handleHello,
	"PING":                  handlePing,
	"PLAYER_SVC_USER_LOGIN": handlePlayerLogin,
	"CHAT_MESSAGE":          handleChatMessage,
}

func handleHello(p *mcts.Packet, c *Client) error {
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
				Type:  mcts.Qword,
				Value: 360540948091897600, // TODO: Figure out what this is (in the LANG file?), is it even useful ? prob not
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

func handlePing(p *mcts.Packet, c *Client) error {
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
	err = packet.Send(c.conn)
	if err != nil {
		return err
	}

	return nil
}

func handlePlayerLogin(p *mcts.Packet, c *Client) error {
	str, err := p.Entries["DATA_SET_AUTH"].DataSet.Rows[0].Entries["PORTAL_IDENTITY"].ReadString()
	if err != nil {
		return err
	}
	fmt.Println("Received a login request for:", str)
	c.playerName = str

	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PLAYER_SVC_USER_LOGIN_RESPONSE",
		Entries: map[string]*mcts.Entry{
			"SUCCESS": {
				Type:  mcts.Byte,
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

	// TODO: figure out system messages?
	if err := chatMessageId(c, 0, 1000042183); err != nil {
		return err
	}

	if err := chatMessage(c, 0, "Joined the server"); err != nil {
		return err
	}

	return nil
}

func handleChatMessage(p *mcts.Packet, c *Client) error {
	chatType := p.Entries["CHAT_CH_TYPE"].Value
	message, err := p.Entries["MESSAGE"].ReadString()
	if err != nil {
		return err
	}

	if err := chatMessage(c, int(chatType.(uint8)), message); err != nil {
		return err
	}

	return nil
}

func chatMessageId(c *Client, channel int, msgid int) error {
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
	err = packet.Send(c.conn)
	if err != nil {
		return err
	}

	return nil
}

func chatMessage(c *Client, channel int, message string) error {
	// TODO: this is a test
	log.Printf("Sending message '%s' on channel '%d' to all clients (%d)\n", message, channel, len(GServer.clients))
	for _, client := range GServer.clients {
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
					Value: c.playerName + ": " + message,
					UTF32: true,
				},
			},
		}

		data, err := packet.Marshal()
		if err != nil {
			return err
		}

		packet.Data = data

		err = packet.Send(client.conn)
		if err != nil {
			return err
		}
	}

	return nil
}
