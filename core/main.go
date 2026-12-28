package main

import (
	"core/game"
	"core/modules/definitions"
	"engine/modules/ecs"
	"engine/modules/inputs"
	"engine/modules/loop"
	"engine/modules/scene"
	"engine/modules/translation"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
	"github.com/veandco/go-sdl2/sdl"
)

var IsRelease = false

func init() {
	runtime.LockOSThread()

	if !IsRelease { // go tool pprof -http=:8080 ignore.cpu.pprof
		name := ""
		if len(os.Args) > 1 {
			name = os.Args[1]
		}
		f, err := os.Create(filepath.Base(fmt.Sprintf("ignore.cpu.pprof%v", name)))
		if err != nil {
			panic(err)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			panic(err)
		}
		defer pprof.StopCPUProfile()
	}
}

// golangci-lint run --fix
func main() {
	if !IsRelease {
		print("started main\n")
	}

	c := getDic()
	world := ioc.Get[game.GameWorld](c)

	// before start
	events.GlobalErrHandler(world.EventsBuilder(), func(err error) {
		world.Logger().Log(err)
	})

	temporaryInlineSystems := ecs.NewSystemRegister(func() error {
		{
			entity, _, ok := world.Translation().Language().GetSingleton()
			if !ok {
				entity = world.World().NewEntity()
			}
			world.Translation().Language().Set(entity, translation.NewLanguage(world.Definitions().Translations().LangEng))
		}
		events.Listen(world.EventsBuilder(), func(e inputs.KeyboardEvent) {
			if e.Keysym.Sym == sdl.K_q {
				world.Logger().Info(errors.New("quiting program due to pressing 'Q'"))
				events.Emit(world.Events(), loop.NewStopEvent())
			}
			if e.Keysym.Sym == sdl.K_ESCAPE {
				world.Logger().Info(errors.New("quiting program due to pressing 'ESC'"))
				events.Emit(world.Events(), loop.NewStopEvent())
			}
			if e.State == sdl.PRESSED && e.Keysym.Sym == sdl.K_f {
				world.Logger().Info(errors.New("toggling screen size due to pressing 'F'"))
				flags := world.Window().Window().GetFlags()
				if flags&sdl.WINDOW_FULLSCREEN_DESKTOP == sdl.WINDOW_FULLSCREEN_DESKTOP {
					_ = world.Window().Window().SetFullscreen(0)
				} else {
					_ = world.Window().Window().SetFullscreen(sdl.WINDOW_FULLSCREEN_DESKTOP)
				}
			}
		})

		return nil
	})

	errs := ecs.RegisterSystems(
		world.Smooth().Start(),
		world.NetSync().Start(),
		// update {
		world.Loop(),
		world.Connection(),

		// inputs
		world.Inputs(),
		world.Audio(),

		// update
		world.Camera(),
		world.Delay(),
		world.Drag(),
		world.Transition(),
		temporaryInlineSystems,

		world.Lobby(),
		world.Generation(),
		world.Tile(),
		world.Obstruction(),
		world.Economy(),
		world.Attack(),
		world.Deploy(),
		world.Pathfind(),

		// ui update
		world.Ui(),
		world.Settings(),
		// world.Loading(),
		world.Batcher(),
		// } (update)

		world.NetSync().Stop(),
		world.Smooth().Stop(),

		// render
		world.Render(),
		world.Tile().Renderer(),
		world.Render().Renderer(),
		world.Text().Renderer(),
		world.FpsLogger(),
	)
	for _, err := range errs {
		world.Logger().Log(err)
	}

	loadSceneEvent := scene.NewChangeSceneEvent(definitions.MainMenuID)
	if len(os.Args) > 1 {
		arg := os.Args[1]
		switch arg {
		case definitions.MainMenuID.ID:
			fallthrough
		case definitions.PlayID.ID:
			fallthrough
		case definitions.PlayGenerateID.ID:
			fallthrough
		case definitions.PlayConnectID.ID:
			fallthrough
		case definitions.SettingsID.ID:
			fallthrough
		case definitions.CreditsID.ID:
			loadSceneEvent.ID.ID = arg
		default:
			panic("invalid scene argument")
		}
	}
	events.Emit(world.Events(), loadSceneEvent)

	world.Logger().Info(errors.New("initialized engine"))
	runtime.LockOSThread()
	world.Loop().Run(loop.NewConfigureEvent(60, 10))
}

// TODO

// bugs:
// when playing second game wallet isn't loaded properly from players initials
//
// when playing with desynchronized clocks:
// - client ignored the event
// - server received event and handled it
//
// application froze randomly when I've selected pathfind
//
// cannot attack buildings on texhec biome

// 1. winning condition
//    add animation or something on win/lose
// 2. render wallet in proper place
//    money isn't visible in buying menu
// 3. on deploy when object can move then behave like in attack module
// 4. tweak:
//    health
//    economy
// 5. fog of war
// 6. research
// 7. add tests to feature module for re-render
// 8. re-connect (on re-connect mid game cursor disappears and player doesn't get assigned, min 2 people game should be required)
// 9. add AI

// 1. reactivity like in solid
// think about signals like in solid.
// potential use cases:
// - change of language
// - removal of connections/players
// - player connection removal or connection removal
// 2. JSON for game objects -> tranlsation for each game object
