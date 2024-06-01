package main

import (
	"encoding/hex"
	"fmt"
	"time"

	"xiloe.fr/paserver/internal/mcts"
	"xiloe.fr/paserver/internal/salsa20"
)

var PacketHandlers = map[string]func(*mcts.Packet, *Client) error{
	"HELLO":                 handleHello,
	"PING":                  handlePing,
	"PLAYER_SVC_USER_LOGIN": handlePlayerLogin,
}

func handleHello(p *mcts.Packet, c *Client) error {
	// TODO: Check for packet to avoid crashes if we don't receive the custom format
	copy(mcts.Key[:], p.Entries["KEY"].Value.([]byte))
	copy(mcts.IV[:], p.Entries["IV"].Value.([]byte))
	c.enc = salsa20.New(&mcts.Key, mcts.IV[:])
	c.dec = salsa20.New(&mcts.Key, mcts.IV[:])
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
				Value: 360540948091897600, // TODO: Figure out what this is (in the LANG file?), is it even useful ? prob not
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn, c.enc)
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
	err = packet.Send(c.conn, c.enc)
	if err != nil {
		return err
	}

	return nil
}

func handlePlayerLogin(p *mcts.Packet, c *Client) error {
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
	err = packet.Send(c.conn, c.enc)
	if err != nil {
		return err
	}

	return nil
}
