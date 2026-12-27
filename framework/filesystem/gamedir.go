package filesystem

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/galaco/filesystem/steam"
)

// ResolveGameDir returns the game directory, the one holding gameinfo.txt, that
// game names. game is either a path to that directory, or the directory name or
// Steam app ID of a game installed with Steam, such as "cstrike", "tf" or "240".
func ResolveGameDir(game string) (string, error) {
	return resolveGameDir(game, steam.Find)
}

func resolveGameDir(game string, findSteam func() (string, error)) (string, error) {
	if game == "" {
		return "", errors.New("no game given" + installedGamesHint(findSteam))
	}
	if info, err := os.Stat(game); err == nil && info.IsDir() {
		return game, nil
	}
	// A path that doesn't exist is reported as one, not looked up in Steam
	if strings.ContainsAny(game, `/\`) {
		return "", fmt.Errorf("game directory %q does not exist", game)
	}

	steamDir, err := findSteam()
	if err != nil {
		return "", fmt.Errorf("%q is not a directory, and it cannot be looked up as an installed game: %w", game, err)
	}
	found, err := steam.FindGame(steamDir, game)
	if err != nil {
		return "", fmt.Errorf("%q is not a directory or an installed game%s", game, installedGamesHint(func() (string, error) { return steamDir, nil }))
	}
	return found.Dir, nil
}

// installedGamesHint lists the games installed with Steam, to help choose one
func installedGamesHint(findSteam func() (string, error)) string {
	steamDir, err := findSteam()
	if err != nil {
		return ""
	}
	games, err := steam.AllGames(steamDir)
	if err != nil || len(games) == 0 {
		return ""
	}
	var names []string
	for _, game := range games {
		name := filepath.Base(game.Dir)
		if game.Name != "" {
			name += " (" + game.Name + ")"
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return ". Installed games: " + strings.Join(names, ", ")
}
