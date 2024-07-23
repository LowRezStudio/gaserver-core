package main

import (
	"fmt"

	"xiloe.fr/gaserver/internal/mcts"
)

var PacketIntercepters = map[string]func(*mcts.Packet, *Client) error{
	"GSC_USER_LOGIN": handleLogin,
}

func handleLogin(p *mcts.Packet, c *Client) error {
	clientVersion := p.Entries["VERSION"].Value.(uint32)
	fmt.Printf("Client version: %d\n", clientVersion)

	return nil
}
