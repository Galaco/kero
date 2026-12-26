package network

import (
	"fmt"
	"time"

	"github.com/galaco/kero/network/protocol"
	"github.com/galaco/kero/network/protocol/messages"
)

// Client represents a Source Engine network client
// Currently supports server queries (A2S_INFO, A2S_PLAYER, A2S_RULES)
// Future: Will support full client connection for multiplayer
type Client struct {
	connection *Connection
	timeout    time.Duration
	ping       time.Duration
}

// NewClient creates a new Source Engine network client
func NewClient() *Client {
	return &Client{
		timeout: 5 * time.Second, // Default 5 second timeout
	}
}

// SetTimeout sets the timeout for network operations
func (c *Client) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
	if c.connection != nil {
		c.connection.SetTimeout(timeout)
	}
}

// Connect establishes a connection to a server
// address should be in format "host:port" (e.g., "192.168.1.100:27015")
func (c *Client) Connect(address string) error {
	conn, err := NewConnection(address, c.timeout)
	if err != nil {
		return err
	}
	c.connection = conn
	return nil
}

// Disconnect closes the connection to the server
func (c *Client) Disconnect() error {
	if c.connection != nil {
		return c.connection.Close()
	}
	return nil
}

// IsConnected returns true if connected to a server
func (c *Client) IsConnected() bool {
	return c.connection != nil
}

// QueryServerInfo queries server information using A2S_INFO
// This returns the information you see in the server browser
func (c *Client) QueryServerInfo() (*messages.A2S_INFO_Response, error) {
	packet, err := c.queryWithChallenge(messages.A2S_INFO_Request(), messages.A2S_INFO_RequestWithChallenge)
	if err != nil {
		return nil, fmt.Errorf("failed to query server info: %w", err)
	}

	// Parse A2S_INFO response
	info, err := messages.ParseA2S_INFO_Response(packet)
	if err != nil {
		return nil, fmt.Errorf("failed to parse server info: %w", err)
	}

	return info, nil
}

// QueryPlayers queries the player list using A2S_PLAYER
// Note: This requires a challenge-response mechanism
func (c *Client) QueryPlayers() (*messages.A2S_PLAYER_Response, error) {
	packet, err := c.queryWithChallenge(messages.A2S_PLAYER_Request(-1), messages.A2S_PLAYER_Request)
	if err != nil {
		return nil, fmt.Errorf("failed to query players: %w", err)
	}

	// Parse player list
	players, err := messages.ParseA2S_PLAYER_Response(packet)
	if err != nil {
		return nil, fmt.Errorf("failed to parse player list: %w", err)
	}

	return players, nil
}

// QueryRules queries server rules/cvars using A2S_RULES
// Note: This requires a challenge-response mechanism
func (c *Client) QueryRules() (*messages.A2S_RULES_Response, error) {
	packet, err := c.queryWithChallenge(messages.A2S_RULES_Request(-1), messages.A2S_RULES_Request)
	if err != nil {
		return nil, fmt.Errorf("failed to query rules: %w", err)
	}

	// Parse rules
	rules, err := messages.ParseA2S_RULES_Response(packet)
	if err != nil {
		return nil, fmt.Errorf("failed to parse rules: %w", err)
	}

	return rules, nil
}

// queryWithChallenge sends a request, and returns the server's response. A server can answer with a challenge
// instead, to prove the request did not come from a spoofed address; the request is then sent again, made with the
// challenge.
func (c *Client) queryWithChallenge(request *protocol.ConnectionlessPacket, withChallenge func(challenge int32) *protocol.ConnectionlessPacket) (*protocol.ConnectionlessPacket, error) {
	if !c.IsConnected() {
		return nil, fmt.Errorf("not connected to a server")
	}

	packet, err := c.sendAndParse(request)
	if err != nil {
		return nil, err
	}
	if packet.Type != protocol.S2C_CHALLENGE {
		return packet, nil
	}

	challenge, err := messages.ParseS2C_CHALLENGE_Response(packet)
	if err != nil {
		return nil, fmt.Errorf("failed to parse challenge: %w", err)
	}
	packet, err = c.sendAndParse(withChallenge(challenge.Challenge))
	if err != nil {
		return nil, fmt.Errorf("after challenge: %w", err)
	}
	return packet, nil
}

// sendAndParse sends a request, and parses the connectionless packet the server responds with. A response split
// across several datagrams is reassembled. The time until the response's first datagram is the client's ping.
func (c *Client) sendAndParse(request *protocol.ConnectionlessPacket) (*protocol.ConnectionlessPacket, error) {
	sent := time.Now()
	if err := c.connection.Send(request.Serialize()); err != nil {
		return nil, err
	}
	deadline := sent.Add(c.timeout)

	var split protocol.SplitResponse
	for first := true; ; first = false {
		responseData, err := c.connection.ReceiveBefore(deadline)
		if err != nil {
			if split.Complete() || first {
				return nil, err
			}
			return nil, fmt.Errorf("split response incomplete: %w", err)
		}
		if first {
			c.ping = time.Since(sent)
		}

		if protocol.IsSplit(responseData) {
			complete, err := split.Add(responseData)
			if err != nil {
				return nil, fmt.Errorf("failed to parse response: %w", err)
			}
			if !complete {
				continue
			}
			if responseData, err = split.Payload(); err != nil {
				return nil, fmt.Errorf("failed to reassemble response: %w", err)
			}
		}

		packet, err := protocol.ParseConnectionless(responseData)
		if err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}
		return packet, nil
	}
}

// Ping returns the round trip time of the last query: how long the server took to start answering the request
// that gave the result. A challenge's round trip is not counted.
func (c *Client) Ping() time.Duration {
	return c.ping
}

// QuickQuery is a convenience method that connects, queries info, and disconnects
// Useful for server browser functionality
func QuickQueryServerInfo(address string) (*messages.A2S_INFO_Response, error) {
	client := NewClient()
	if err := client.Connect(address); err != nil {
		return nil, err
	}
	defer client.Disconnect()

	return client.QueryServerInfo()
}
