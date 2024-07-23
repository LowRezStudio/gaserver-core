package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"flag"
	"log"
	"net"
	"os"
	"sync"

	"xiloe.fr/gaserver/internal/mcts"
)

var GProxy *Proxy

type Proxy struct {
	localAddress  string
	remoteAddress string
	listener      net.Listener
	clients       []*Client
	mu            sync.Mutex
}

func NewProxy(localAddress string, remoteAddress string) *Proxy {
	return &Proxy{
		localAddress:  localAddress,
		remoteAddress: remoteAddress,
		clients:       make([]*Client, 0),
	}
}

func (s *Proxy) start() error {
	var err error
	s.listener, err = net.Listen("tcp", s.localAddress)
	if err != nil {
		return err
	}
	log.Println("TCP proxy started on:", s.localAddress)

	for {
		localConn, err := s.listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}
		client := NewClient(localConn, len(s.clients))
		s.mu.Lock()
		s.clients = append(s.clients, client)
		s.mu.Unlock()

		log.Printf("New connection from: %s, total clients: %d\n", localConn.RemoteAddr(), len(s.clients))

		go client.handleConnection()
		go client.processPacket()
	}
}

type Client struct {
	localConn  net.Conn
	remoteConn net.Conn
	index      int
	packets    chan *mcts.Packet
}

func NewClient(localConn net.Conn, idx int) *Client {
	// TODO: make the channel size configurable
	return &Client{localConn: localConn,
		packets: make(chan *mcts.Packet, 100),
		index:   idx,
	}
}

func (c *Client) handleConnection() {
	defer func() {
		c.localConn.Close()
		close(c.packets)
		GProxy.mu.Lock()
		defer GProxy.mu.Unlock()
		GProxy.clients = append(GProxy.clients[:c.index], GProxy.clients[c.index+1:]...)
		for i := c.index; i < len(GProxy.clients); i++ {
			GProxy.clients[i].index--
		}

		log.Printf("Client disconnected: %s, total clients: %d\n", c.localConn.RemoteAddr(), len(GProxy.clients))
	}()

	// Max packet size including header
	reader := bufio.NewReaderSize(c.localConn, 0x564)
	for {
		packet := &mcts.Packet{}
		header := make([]byte, 2)
		_, err := reader.Read(header)
		if err != nil {
			return
		}

		size := binary.LittleEndian.Uint16(header)

		var data []byte
		// TODO: Fix this for Global Agenda
		if size == 0 {
			log.Printf("Received big packet: size:%d\n", size)
			var nextSize uint16
			for {
				// Read 0x7FE chunks until we reach a non-zero chunk and read it
				chunk := make([]byte, 0x7FE)
				_, err = reader.Read(chunk)
				if err != nil {
					return
				}

				size += 0x7FE
				data = append(data, chunk...)

				// Read the next header
				nextHeader := make([]byte, 4)
				_, err = reader.Read(nextHeader)
				if err != nil {
					return
				}

				nextSize = binary.LittleEndian.Uint16(nextHeader[0:2])
				_ = binary.BigEndian.Uint16(nextHeader[2:4])

				if nextSize > 0 {
					// Non-zero chunk, read it and break
					chunk = make([]byte, nextSize)
					_, err = reader.Read(chunk)
					if err != nil {
						return
					}
					size += nextSize
					data = append(data, chunk...)

					log.Printf("Received big packet: size:%d\n", len(data))
					break
				}
			}
		} else {
			data = make([]byte, size)
			_, err = reader.Read(data)
			if err != nil {
				return
			}
		}

		packet.Size = size
		packet.Data = data

		c.packets <- packet // enqueue packet
	}
}

func (c *Client) processPacket() {
	for packet := range c.packets {
		err := packet.Unmarshal()
		if err != nil {
			log.Println("Error unmarshalling packet:", err)
			continue
		}

		intercerptor, ok := PacketIntercepters[packet.FunctionName]
		if !ok {
			log.Printf("[%s] No intercerptor found for function: %s", c.localConn.RemoteAddr(), packet.FunctionName)
			continue
		}

		err = intercerptor(packet, c)
		if err != nil {
			log.Println("Error intercepting packet:", err)
			continue
		}
	}
}

func main() {
	// Process dump mode flags
	flag_dump := flag.Bool("D", false, "Dump a CPackage")
	flag_input := flag.String("i", "", "Path to input package file")
	flag_encrypted := flag.Bool("e", false, "Is encrypted")
	flag_fields := flag.String("fields", "./data/fields.dat", "Path to fields.dat")
	flag_functions := flag.String("functions", "./data/functions.dat", "Path to functions.dat")
	// Proxy mode flags
	flag_local := flag.String("local", "127.0.0.1:9000", "Proxy local address")
	flag_remote := flag.String("remote", "127.0.0.1:9000", "Proxy remote address")
	flag.Parse()

	err := mcts.LoadFieldsFromFile(*flag_fields)
	if err != nil {
		panic(err)
	}
	err = mcts.LoadFunctionsFromFile(*flag_functions)
	if err != nil {
		panic(err)
	}
	log.Printf("Loaded %d fields and %d functions\n", len(mcts.Fields), len(mcts.Functions))

	if *flag_dump {
		if *flag_input == "" {
			log.Fatal("No package file specified")
		}

		log.Println("Dump flags:")
		log.Printf("Package   : %s\n", *flag_input)
		log.Printf("Encrypted : %t\n", *flag_encrypted)
		log.Printf("Fields    : %s\n", *flag_fields)
		log.Printf("Functions : %s\n", *flag_functions)

		if *flag_encrypted {
			log.Println("Encrypted packages are not supported yet")
			os.Exit(1)
		}

		// Read the file as a byte array
		data, err := os.ReadFile(*flag_input)
		if err != nil {
			log.Fatal(err)
		}

		// Create a new packet
		packet := &mcts.Packet{
			Data: data,
		}

		// Unmarshal the packet
		err = packet.Unmarshal()
		if err != nil {
			log.Fatal(err)
		}

		// Dump the json data
		jsonData, err := json.MarshalIndent(packet, "", "  ")
		if err != nil {
			log.Fatal(err)
		}

		err = os.WriteFile(*flag_input+".json", jsonData, 0644)
		if err != nil {
			log.Fatal(err)
		}

		os.Exit(0)
	}

	// Flags
	log.Println("Proxy flags:")
	log.Printf("Local     : %s\n", *flag_local)
	log.Printf("Remote    : %s\n", *flag_remote)
	log.Printf("Fields    : %s\n", *flag_fields)
	log.Printf("Functions : %s\n", *flag_functions)

	GProxy = NewProxy(*flag_local, *flag_remote)
	err = GProxy.start()
	if err != nil {
		log.Fatal("Error starting proxy:", err)
	}
}
