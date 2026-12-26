package middleware

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/galaco/kero/framework/console"
	"github.com/galaco/kero/network"
)

// AddNetworkCommands registers network-related console commands
func AddNetworkCommands() {
	// net_query command - Query a server for information
	console.AddCommand("net_query", "Query a Source Engine server for information", "net_query <address:port>", func(options string) error {
		if options == "" {
			console.PrintString(console.LevelWarning, "Usage: net_query <address:port>")
			console.PrintString(console.LevelInfo, "Example: net_query 192.168.1.100:27015")
			return nil
		}

		address := strings.TrimSpace(options)

		console.PrintString(console.LevelInfo, fmt.Sprintf("Querying server: %s", address))

		go runQuery(address, printServerInfo)
		return nil
	})

	// net_query_players command - Query player list
	console.AddCommand("net_query_players", "Query server for player list", "net_query_players <address:port>", func(options string) error {
		if options == "" {
			console.PrintString(console.LevelWarning, "Usage: net_query_players <address:port>")
			console.PrintString(console.LevelInfo, "Example: net_query_players 192.168.1.100:27015")
			return nil
		}

		address := strings.TrimSpace(options)

		console.PrintString(console.LevelInfo, fmt.Sprintf("Querying players on: %s", address))

		go runQuery(address, printPlayers)
		return nil
	})

	// net_query_rules command - Query server rules/cvars
	console.AddCommand("net_query_rules", "Query server for rules/cvars", "net_query_rules <address:port>", func(options string) error {
		if options == "" {
			console.PrintString(console.LevelWarning, "Usage: net_query_rules <address:port>")
			console.PrintString(console.LevelInfo, "Example: net_query_rules 192.168.1.100:27015")
			return nil
		}

		address := strings.TrimSpace(options)

		console.PrintString(console.LevelInfo, fmt.Sprintf("Querying rules on: %s", address))

		go runQuery(address, printRules)
		return nil
	})

	// Add network timeout convar
	console.AddConvarFloat("net_timeout", "Network operation timeout in seconds", 5.0)
}

// runQuery connects to a server and runs a query against it. Queries wait for the server for up to net_timeout
// seconds, so the commands run them on their own goroutine, rather than freezing the game while they wait.
func runQuery(address string, query func(client *network.Client) error) {
	client := network.NewClient()
	client.SetTimeout(netTimeout())
	if err := client.Connect(address); err != nil {
		console.PrintString(console.LevelError, fmt.Sprintf("Failed to connect to %s: %v", address, err))
		return
	}
	defer client.Disconnect()

	if err := query(client); err != nil {
		console.PrintString(console.LevelError, fmt.Sprintf("Failed to query %s: %v", address, err))
	}
}

// netTimeout is how long to wait for a server to respond, from the net_timeout convar
func netTimeout() time.Duration {
	seconds := console.GetConvarFloat("net_timeout")
	if seconds <= 0 {
		seconds = 5
	}
	return time.Duration(float64(seconds) * float64(time.Second))
}

// printServerInfo queries a server's information, and prints it
func printServerInfo(client *network.Client) error {
	info, err := client.QueryServerInfo()
	if err != nil {
		return err
	}

	// Display server information
	console.PrintString(console.LevelSuccess, "Server Information:")
	console.PrintString(console.LevelInfo, fmt.Sprintf("  Name: %s", info.Name))
	console.PrintString(console.LevelInfo, fmt.Sprintf("  Map: %s", info.Map))
	console.PrintString(console.LevelInfo, fmt.Sprintf("  Game: %s (%s)", info.Game, info.Folder))
	console.PrintString(console.LevelInfo, fmt.Sprintf("  Players: %d/%d (%d bots)", info.Players, info.MaxPlayers, info.Bots))
	console.PrintString(console.LevelInfo, fmt.Sprintf("  Server Type: %s on %s", info.Environment, info.ServerType))
	console.PrintString(console.LevelInfo, fmt.Sprintf("  Password: %v | VAC: %v", info.Visibility, info.VAC))
	console.PrintString(console.LevelInfo, fmt.Sprintf("  Version: %s | AppID: %d | Protocol: %d", info.Version, info.AppID, info.Protocol))

	if info.Port != nil {
		console.PrintString(console.LevelInfo, fmt.Sprintf("  Port: %d", *info.Port))
	}
	if info.SteamID != nil {
		console.PrintString(console.LevelInfo, fmt.Sprintf("  SteamID: %d", *info.SteamID))
	}
	if info.SourceTV != nil {
		console.PrintString(console.LevelInfo, fmt.Sprintf("  SourceTV: %s:%d", info.SourceTV.Name, info.SourceTV.Port))
	}
	if info.Keywords != nil && *info.Keywords != "" {
		console.PrintString(console.LevelInfo, fmt.Sprintf("  Tags: %s", *info.Keywords))
	}

	return nil
}

// printPlayers queries a server's players, and prints them
func printPlayers(client *network.Client) error {
	players, err := client.QueryPlayers()
	if err != nil {
		return err
	}

	// Display player list
	console.PrintString(console.LevelSuccess, fmt.Sprintf("Player List (%d players):", players.Count))
	if players.Count == 0 {
		console.PrintString(console.LevelInfo, "  (No players)")
	} else {
		for _, player := range players.Players {
			duration := time.Duration(player.Duration * float32(time.Second))
			console.PrintString(console.LevelInfo, fmt.Sprintf("  [%d] %s - Score: %d - Time: %v",
				player.Index, player.Name, player.Score, duration.Round(time.Second)))
		}
	}

	return nil
}

// printRules queries a server's rules, and prints them sorted by name
func printRules(client *network.Client) error {
	rules, err := client.QueryRules()
	if err != nil {
		return err
	}

	console.PrintString(console.LevelSuccess, fmt.Sprintf("Server Rules (%d rules):", rules.Count))
	if len(rules.Rules) == 0 {
		console.PrintString(console.LevelInfo, "  (No rules)")
		return nil
	}
	names := make([]string, 0, len(rules.Rules))
	for name := range rules.Rules {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		console.PrintString(console.LevelInfo, fmt.Sprintf("  %s = %s", name, rules.Rules[name]))
	}
	return nil
}
