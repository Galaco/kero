package main

import (
	"flag"
	"log"
	"runtime"

	"github.com/galaco/kero"
	"github.com/galaco/kero/framework/console"
	"github.com/galaco/kero/framework/debug"
	"github.com/galaco/kero/framework/filesystem"
	"github.com/galaco/kero/framework/graphics/adapter"
	"github.com/galaco/kero/framework/input"
	"github.com/galaco/kero/framework/window"
)

func main() {
	gameFlag := flag.String("game", "", "The game to run: the path of its game directory (the one holding gameinfo.txt), "+
		"or the directory name or Steam app ID of a game installed with Steam, such as cstrike, tf or 240")
	flag.Parse()
	gameDirectory, err := filesystem.ResolveGameDir(*gameFlag)
	if err != nil {
		log.Fatalf("-game: %v", err)
	}

	runtime.LockOSThread()
	defer func() {
		if e := recover(); e != nil {
			panic(e)
		}
	}()

	console.AddOutputPipe(func(level console.LogLevel, data interface{}) {
		log.Println(data)
	})
	debug.StartProfiler()

	// Framework
	if err := initFramework(); err != nil {
		panic(err)
	}

	// Game config
	game := NewGameDefinition()

	// Start (filesystem init happens inside Start now)
	keroImpl := kero.NewKero()
	keroImpl.RegisterGameDefinitions(game)
	if err := keroImpl.Start(gameDirectory); err != nil {
		panic(err)
	}
}

func initFramework() error {
	win, err := window.CreateWindow(1440, 800, "Kero: A Source Engine Implementation")
	if err != nil {
		return err
	}

	win.SetActive()
	input.SetBoundWindow(win)
	win.Handle().Handle().Focus()
	return adapter.Init()
}
