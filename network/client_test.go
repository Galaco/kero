package network

import (
	"bytes"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/galaco/kero/network/protocol"
	"github.com/galaco/kero/network/protocol/messages"
)

// fakeServer answers each request it receives on a local UDP socket with respond, and records the requests
func fakeServer(t *testing.T, respond func(request []byte) []byte) (address string, requests chan []byte) {
	t.Helper()
	return fakeServerDatagrams(t, func(request []byte) [][]byte {
		if response := respond(request); response != nil {
			return [][]byte{response}
		}
		return nil
	})
}

// fakeServerDatagrams answers each request it receives on a local UDP socket with the datagrams respond returns,
// and records the requests
func fakeServerDatagrams(t *testing.T, respond func(request []byte) [][]byte) (address string, requests chan []byte) {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Skipf("cannot listen on a local UDP socket: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	requests = make(chan []byte, 16)
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			request := append([]byte(nil), buf[:n]...)
			requests <- request
			for _, datagram := range respond(request) {
				conn.WriteToUDP(datagram, from)
			}
		}
	}()
	return conn.LocalAddr().String(), requests
}

func challengePacket(challenge int32) []byte {
	w := protocol.NewPacketWriter()
	w.WriteInt32(challenge)
	return protocol.NewConnectionlessPacket(protocol.S2C_CHALLENGE, w.Bytes()).Serialize()
}

func infoPacket() []byte {
	w := protocol.NewPacketWriter()
	w.WriteByte(17)
	w.WriteString("Challenged Server")
	w.WriteString("cs_office")
	w.WriteString("cstrike")
	w.WriteString("Counter-Strike: Source")
	w.WriteUint16(240)
	w.WriteBytes([]byte{1, 24, 0, 'd', 'w', 0, 1})
	w.WriteString("1.0")
	return protocol.NewConnectionlessPacket(protocol.S2A_INFO_SRC, w.Bytes()).Serialize()
}

func newTestClient(t *testing.T, address string) *Client {
	t.Helper()
	client := NewClient()
	client.SetTimeout(2 * time.Second)
	if err := client.Connect(address); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Disconnect() })
	return client
}

func TestQueryServerInfoAnswersChallenge(t *testing.T) {
	const challenge = 0x0A0B0C0D
	plainRequest := messages.A2S_INFO_Request().Serialize()
	challengedRequest := messages.A2S_INFO_RequestWithChallenge(challenge).Serialize()

	address, requests := fakeServer(t, func(request []byte) []byte {
		if bytes.Equal(request, challengedRequest) {
			return infoPacket()
		}
		return challengePacket(challenge)
	})

	info, err := newTestClient(t, address).QueryServerInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != "Challenged Server" || info.Map != "cs_office" || info.Environment != messages.ServerEnvDedicated ||
		info.ServerType != messages.ServerTypeWindows {
		t.Errorf("got %+v", info)
	}
	if first := <-requests; !bytes.Equal(first, plainRequest) {
		t.Errorf("first request was % X, want % X", first, plainRequest)
	}
	if second := <-requests; !bytes.Equal(second, challengedRequest) {
		t.Errorf("second request was % X, want % X", second, challengedRequest)
	}
}

func TestQueryServerInfoWithoutChallenge(t *testing.T) {
	address, requests := fakeServer(t, func(request []byte) []byte {
		return infoPacket()
	})

	if _, err := newTestClient(t, address).QueryServerInfo(); err != nil {
		t.Fatal(err)
	}
	<-requests
	select {
	case request := <-requests:
		t.Errorf("sent a second request % X to a server that did not challenge", request)
	default:
	}
}

func TestQueryPlayersAnswersChallenge(t *testing.T) {
	const challenge = 42
	address, _ := fakeServer(t, func(request []byte) []byte {
		if !bytes.Equal(request, messages.A2S_PLAYER_Request(challenge).Serialize()) {
			return challengePacket(challenge)
		}
		w := protocol.NewPacketWriter()
		w.WriteByte(1)
		w.WriteByte(0)
		w.WriteString("Player")
		w.WriteInt32(7)
		w.WriteFloat32(60)
		return protocol.NewConnectionlessPacket(protocol.S2A_PLAYER, w.Bytes()).Serialize()
	})

	players, err := newTestClient(t, address).QueryPlayers()
	if err != nil {
		t.Fatal(err)
	}
	if len(players.Players) != 1 || players.Players[0].Name != "Player" || players.Players[0].Duration != 60 {
		t.Errorf("got %+v", players)
	}
}

func TestQueryWithoutConnection(t *testing.T) {
	if _, err := NewClient().QueryServerInfo(); err == nil {
		t.Error("expected an error querying without a connection")
	}
}

// splitDatagrams splits a response into datagrams of at most size bytes of payload, in the Source engine's format
func splitDatagrams(id int32, response []byte, size int) [][]byte {
	total := (len(response) + size - 1) / size
	var datagrams [][]byte
	for number := 0; number < total; number++ {
		w := protocol.NewPacketWriter()
		w.WriteBytes(protocol.SplitHeader)
		w.WriteInt32(id)
		w.WriteByte(byte(total))
		w.WriteByte(byte(number))
		w.WriteUint16(uint16(size))
		w.WriteBytes(response[number*size : min((number+1)*size, len(response))])
		datagrams = append(datagrams, w.Bytes())
	}
	return datagrams
}

// manyRules is an A2S_RULES response too large for one datagram
func manyRules() []byte {
	w := protocol.NewPacketWriter()
	w.WriteUint16(200)
	for i := 0; i < 200; i++ {
		w.WriteString(fmt.Sprintf("rule_number_%03d", i))
		w.WriteString(fmt.Sprintf("value %d", i))
	}
	return protocol.NewConnectionlessPacket(protocol.S2A_RULES, w.Bytes()).Serialize()
}

// Servers split large responses, common for the rules and players of busy servers, across datagrams
func TestQueryRulesReassemblesSplitResponse(t *testing.T) {
	const challenge = 99
	response := manyRules()
	datagrams := splitDatagrams(5, response, 1248)
	if len(datagrams) < 3 {
		t.Fatalf("the response is only %d datagrams", len(datagrams))
	}
	// Datagrams may arrive in any order
	datagrams[0], datagrams[1] = datagrams[1], datagrams[0]

	address, _ := fakeServerDatagrams(t, func(request []byte) [][]byte {
		if !bytes.Equal(request, messages.A2S_RULES_Request(challenge).Serialize()) {
			return [][]byte{challengePacket(challenge)}
		}
		return datagrams
	})

	rules, err := newTestClient(t, address).QueryRules()
	if err != nil {
		t.Fatal(err)
	}
	if len(rules.Rules) != 200 || rules.Rules["rule_number_000"] != "value 0" || rules.Rules["rule_number_199"] != "value 199" {
		t.Errorf("got %d rules: %v", len(rules.Rules), rules.Rules)
	}
}

func TestSplitResponseMissingDatagramTimesOut(t *testing.T) {
	datagrams := splitDatagrams(5, manyRules(), 1248)
	address, _ := fakeServerDatagrams(t, func(request []byte) [][]byte {
		return datagrams[1:]
	})
	client := newTestClient(t, address)
	client.SetTimeout(200 * time.Millisecond)

	if _, err := client.QueryRules(); err == nil || !strings.Contains(err.Error(), "split response incomplete") {
		t.Errorf("got %v, want the split response reported incomplete", err)
	}
}

// The ping is the round trip of the request that was answered, not of the challenge before it
func TestPingExcludesChallenge(t *testing.T) {
	const challenge = 7
	const challengeDelay = 400 * time.Millisecond
	challengedRequest := messages.A2S_INFO_RequestWithChallenge(challenge).Serialize()
	address, _ := fakeServer(t, func(request []byte) []byte {
		if bytes.Equal(request, challengedRequest) {
			return infoPacket()
		}
		time.Sleep(challengeDelay)
		return challengePacket(challenge)
	})

	client := newTestClient(t, address)
	if _, err := client.QueryServerInfo(); err != nil {
		t.Fatal(err)
	}
	if ping := client.Ping(); ping <= 0 || ping >= challengeDelay {
		t.Errorf("got ping %v, want less than the challenge's %v", ping, challengeDelay)
	}
}
