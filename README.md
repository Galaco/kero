[![Go Reference](https://pkg.go.dev/badge/github.com/galaco/kero.svg)](https://pkg.go.dev/github.com/galaco/kero)
[![Go report card](https://goreportcard.com/badge/github.com/galaco/kero)](https://goreportcard.com/report/github.com/galaco/kero)
[![CI](https://github.com/galaco/kero/actions/workflows/ci.yml/badge.svg?branch=dev)](https://github.com/galaco/kero/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/Galaco/kero/branch/dev/graph/badge.svg)](https://codecov.io/gh/Galaco/kero)

# Kero

> Kero is a Source Engine game client implementation written in Go.

## Current Features

* BSP rendering with visdata support
* Displacement rendering, including blended (WorldVertexTransition) materials
* Skybox rendering
* Lightmap support (incomplete, BSP geometry only), with bump mapped surfaces lit from their normal maps
* Translucent, alpha tested and double sided ($nocull) materials
* Staticprop rendering
* Prop entity rendering (incomplete, models with bones unsupported)
* Bullet physics for brush:physics entity collisions
* Server queries (A2S_INFO, A2S_PLAYER, A2S_RULES) and a basic server browser

###### Build Kero, run it by pointing it to a Source Engine game installation, and it *should* just work!


<p align="center">
  <img width="100%" height="auto" src="https://raw.githubusercontent.com/Galaco/kero/dev/.github/readme/de_dust2.gif">
</p>

## Building

### Prerequisites
Go 1.25 or later is required. CGo is required for Imgui, GLFW and Bullet, so you will also need a C/C++ compiler.
`Bullet` is found with `pkg-config`;
* On Mac OS it can be installed with `brew install bullet pkg-config`.
* On Debian/Ubuntu, install `libbullet-dev` along with the OpenGL and X11 headers GLFW needs:
`sudo apt-get install libbullet-dev libgl1-mesa-dev libgtk-3-dev libxi-dev libxcursor-dev libxrandr-dev libxinerama-dev libxxf86vm-dev`
* See Bullet documentation for other platforms

### Build
To build the project on Windows, Mac OS or Linux, run this in the directory `example/demo`:
`go build .`

The demo targets Counterstrike: Source entities. To target a different game, you will need to update `example/demo/gameDef.go`.

### Test
`go test ./...` from the repository root runs the tests. They need the same CGo dependencies as the build, but not a
game installation or a display.

## Running
First, you will need to have a source engine game installed, unless you are loading a map that has all its content
bspzipped.

* Run the built executable with the `-game` flag, naming a game installed with Steam by its content directory or
Steam app ID, e.g. `-game=cstrike`, `-game=tf` or `-game=240`. Kero finds it in your Steam libraries. Run without
`-game` to list the games it finds.
* Or give the path of the content directory, the one holding `gameinfo.txt`:
`-game="<GameDir>/<ContentDir>"`, where `<GameDir>` is the root directory of the game, and `<ContentDir>` is the
sub-folder where the game content is located (e.g. `cstrike`, `hl2`, `csgo` etc). For example, a default
Counterstrike: Source installation would be specified like this:
`-game="C:\Program Files (x86)\Steam\Steamapps\common\Counterstrike Source\cstrike"`. Use a path for games
installed outside Steam's default folders: Steam is looked for there, not in the Windows registry.
* Load a map with the menu's `Open map` button, or with the `map <mapname>` console command (e.g. `map de_dust2`).
* Press `Esc` to switch between controlling the player and using the menus.

## What's the end goal?

* An accurate-as-possible renderer compared to the original source engine
* A physics environment for client-side simulation (Bullet will perform as "close enough")
* Sound/audio playback
* Expose an interface for controlling/passing game state in/out (e.g. demo files, netcode, etc)
* Expose an interface for game specific implementations to be built on top
* Headless mode. Be able to run this without a renderer or audio output
* Interface for querying game data at runtime (e.g. LoS calculations between entities)
* As little reliance on CGo as possible
* 0 reliance on any valve code or libraries

## Contributing
1. Fork it (<https://github.com/galaco/kero/fork>)
2. Create your feature branch (`git checkout -b feature/fooBar`)
3. Commit your changes (`git commit -am 'Add some fooBar'`)
4. Push to the branch (`git push origin feature/fooBar`)
5. Create a new Pull Request
