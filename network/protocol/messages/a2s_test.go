package messages

import (
	"testing"

	"github.com/galaco/kero/network/protocol"
)

// infoResponse builds an S2A_INFO_SRC response as a server sends it
func infoResponse(extraData byte, extra func(w *protocol.PacketWriter)) *protocol.ConnectionlessPacket {
	w := protocol.NewPacketWriter()
	w.WriteByte(17)
	w.WriteString("Kero Test Server")
	w.WriteString("de_dust2")
	w.WriteString("cstrike")
	w.WriteString("Counter-Strike: Source")
	w.WriteUint16(240)
	w.WriteByte(5)   // players
	w.WriteByte(32)  // max players
	w.WriteByte(2)   // bots
	w.WriteByte('d') // dedicated
	w.WriteByte('l') // linux
	w.WriteByte(1)   // password
	w.WriteByte(1)   // VAC
	w.WriteString("1.0.0.71")
	if extra != nil {
		w.WriteByte(extraData)
		extra(w)
	}
	return protocol.NewConnectionlessPacket(protocol.S2A_INFO_SRC, w.Bytes())
}

func TestParseA2S_INFO_Response(t *testing.T) {
	info, err := ParseA2S_INFO_Response(infoResponse(0, nil))
	if err != nil {
		t.Fatal(err)
	}
	if info.Protocol != 17 || info.Name != "Kero Test Server" || info.Map != "de_dust2" || info.Folder != "cstrike" ||
		info.Game != "Counter-Strike: Source" || info.AppID != 240 || info.Players != 5 || info.MaxPlayers != 32 ||
		info.Bots != 2 || !info.Visibility || !info.VAC || info.Version != "1.0.0.71" {
		t.Errorf("parsed %+v", info)
	}
	if info.Environment != ServerEnvDedicated {
		t.Errorf("got environment %s, want Dedicated", info.Environment)
	}
	if info.ServerType.String() != "Linux" {
		t.Errorf("got server type %s, want Linux", info.ServerType)
	}
	if info.Port != nil || info.SteamID != nil || info.SourceTV != nil || info.Keywords != nil || info.GameID != nil {
		t.Error("expected no extra data")
	}
}

func TestParseA2S_INFO_ResponseExtraData(t *testing.T) {
	packet := infoResponse(EDF_PORT|EDF_STEAMID|EDF_SOURCETV|EDF_KEYWORDS|EDF_GAMEID, func(w *protocol.PacketWriter) {
		w.WriteUint16(27015)
		w.WriteUint32(0x01020304) // SteamID, low half
		w.WriteUint32(0x05060708) // SteamID, high half
		w.WriteUint16(27020)
		w.WriteString("SourceTV")
		w.WriteString("alltalk,increased_maxplayers")
		w.WriteUint32(240)
		w.WriteUint32(0)
	})
	info, err := ParseA2S_INFO_Response(packet)
	if err != nil {
		t.Fatal(err)
	}
	if info.Port == nil || *info.Port != 27015 {
		t.Errorf("got port %v", info.Port)
	}
	if info.SteamID == nil || *info.SteamID != 0x0506070801020304 {
		t.Errorf("got SteamID %v", info.SteamID)
	}
	if info.SourceTV == nil || info.SourceTV.Port != 27020 || info.SourceTV.Name != "SourceTV" {
		t.Errorf("got SourceTV %+v", info.SourceTV)
	}
	if info.Keywords == nil || *info.Keywords != "alltalk,increased_maxplayers" {
		t.Errorf("got keywords %v", info.Keywords)
	}
	if info.GameID == nil || *info.GameID != 240 {
		t.Errorf("got GameID %v", info.GameID)
	}
}

func TestParseA2S_INFO_ResponseTruncated(t *testing.T) {
	full := infoResponse(0, nil)
	for n := 0; n < len(full.Data); n++ {
		truncated := protocol.NewConnectionlessPacket(full.Type, full.Data[:n])
		if _, err := ParseA2S_INFO_Response(truncated); err == nil {
			t.Errorf("expected an error parsing the first %d bytes", n)
		}
	}
	if _, err := ParseA2S_INFO_Response(protocol.NewConnectionlessPacket(protocol.S2C_CHALLENGE, nil)); err == nil {
		t.Error("expected an error parsing a challenge as server info")
	}
}

func TestA2S_INFO_RequestWithChallenge(t *testing.T) {
	plain := A2S_INFO_Request().Serialize()
	challenged := A2S_INFO_RequestWithChallenge(0x11223344).Serialize()
	want := append(append([]byte{}, plain...), 0x44, 0x33, 0x22, 0x11)
	if string(challenged) != string(want) {
		t.Errorf("got % X, want % X", challenged, want)
	}
}

func TestParseA2S_PLAYER_Response(t *testing.T) {
	w := protocol.NewPacketWriter()
	w.WriteByte(2)
	w.WriteByte(0)
	w.WriteString("Alice")
	w.WriteInt32(12)
	w.WriteFloat32(305.5)
	w.WriteByte(1)
	w.WriteString("Bob")
	w.WriteInt32(-3)
	w.WriteFloat32(12.25)

	response, err := ParseA2S_PLAYER_Response(protocol.NewConnectionlessPacket(protocol.S2A_PLAYER, w.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	want := []PlayerInfo{{0, "Alice", 12, 305.5}, {1, "Bob", -3, 12.25}}
	if response.Count != 2 || len(response.Players) != 2 {
		t.Fatalf("got %+v", response)
	}
	for i := range want {
		if response.Players[i] != want[i] {
			t.Errorf("player %d: got %+v, want %+v", i, response.Players[i], want[i])
		}
	}

	// A count larger than the players sent is an error, not a panic
	if _, err := ParseA2S_PLAYER_Response(protocol.NewConnectionlessPacket(protocol.S2A_PLAYER, []byte{3})); err == nil {
		t.Error("expected an error for missing players")
	}
}

func TestParseA2S_RULES_Response(t *testing.T) {
	w := protocol.NewPacketWriter()
	w.WriteInt16(2)
	w.WriteString("mp_timelimit")
	w.WriteString("30")
	w.WriteString("sv_gravity")
	w.WriteString("800")

	response, err := ParseA2S_RULES_Response(protocol.NewConnectionlessPacket(protocol.S2A_RULES, w.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if response.Count != 2 || response.Rules["mp_timelimit"] != "30" || response.Rules["sv_gravity"] != "800" {
		t.Errorf("got %+v", response)
	}
}

func TestServerTypeAndEnvironmentStrings(t *testing.T) {
	cases := map[string]string{
		ServerTypeLinux.String():    "Linux",
		ServerTypeWindows.String():  "Windows",
		ServerTypeMac.String():      "Mac",
		ServerTypeMacOld.String():   "Mac",
		ServerEnvDedicated.String(): "Dedicated",
		ServerEnvLocal.String():     "Listen",
		ServerEnvSourceTV.String():  "SourceTV",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}
