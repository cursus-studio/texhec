package definitionspkg

import (
	"core/game"
	"core/modules/attack"
	"core/modules/definitions"
	"core/modules/definitions/internal"
	"core/modules/deploy"
	generationpkg "core/modules/generation/pkg"
	"core/modules/obstruction"
	"core/modules/pathfind"
	"engine/modules/grid"
	"engine/modules/seed"
	"engine/modules/translation"
	_ "image/png"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	pkgs := []ioc.Pkg{
		generationpkg.GeneratorPkg(definitions.CenterChunkGenerator, func(c ioc.Dic) func(grid.ChunkCoordsComponent) bool {
			world := ioc.Get[game.GameWorld](c)
			return func(g grid.ChunkCoordsComponent) bool {
				_, camera, _ := world.Lobby().GameCamera().GetSingleton()
				return g.X == g.Y && grid.Coord(camera.MaxChunksZoomOut/2) == g.X
			}
		}),
		generationpkg.GeneratorPkg(definitions.RandomChunkGenerator, func(c ioc.Dic) func(grid.ChunkCoordsComponent) bool {
			world := ioc.Get[game.GameWorld](c)
			return func(g grid.ChunkCoordsComponent) bool {
				_, s, _ := world.Seed().Seed().GetSingleton()
				// 1:100 chunks is special
				return (s.Seed*seed.Seed(g.X)*seed.Seed(g.Y))%100 == 0
			}
		}),
		func(b ioc.Builder) {
			ioc.Register(b, func(c ioc.Dic) definitions.Translations {
				s := ioc.Get[translation.Service](c)
				registerLang := func(lang translation.Language, translations ...translation.Translation) translation.LanguageKey {
					s.RegisterLanguage(lang, translations)
					key, ok := s.GetLanguageKey(lang)
					if !ok {
						panic("missing language")
					}
					return key
				}
				registerWord := func(word translation.Word) (translation.Word, translation.WordKey) {
					s.RegisterWord(word)
					key, ok := s.GetWordKey(word)
					if !ok {
						panic("missing word")
					}
					return word, key
				}

				play, playKey := registerWord("play")
				settings, settingsKey := registerWord("settings")
				credits, creditsKey := registerWord("credits")
				exit, exitKey := registerWord("exit")
				mainMenu, mainMenuKey := registerWord("main menu")
				connect, connectKey := registerWord("connect")
				generate, generateKey := registerWord("generate")
				dragMe, dragMeKey := registerWord("drag me")
				returnToMenu, returnToMenuKey := registerWord("return to menu")
				open, openKey := registerWord("open")
				closed, closedKey := registerWord("closed")
				rerollSeed, rerollSeedKey := registerWord("re-roll seed")
				pasteSeed, pasteSeedKey := registerWord("paste seed")
				awaitingHost, awaitingHostKey := registerWord("awaiting for the host...")
				you, youKey := registerWord("you")
				remove, removeKey := registerWord("remove")
				connection, connectionKey := registerWord("connection")
				loading, loadingKey := registerWord("loading")
				shot, shotKey := registerWord("shot")
				pl, plKey := registerWord("pl")
				eng, engKey := registerWord("eng")

				return definitions.Translations{
					LangPl: registerLang("PL",
						translation.Newtranslation(translation.TypeTWord[deploy.DeployEvent](), "zbuduj"),
						translation.Newtranslation(translation.TypeTWord[deploy.DestroyEvent](), "zniszcz się"),
						translation.Newtranslation(translation.TypeTWord[pathfind.FindPathEvent](), "znajdź ścieżkę"),
						translation.Newtranslation(translation.TypeTWord[attack.AttackEvent](), "zaatakuj"),
						translation.Newtranslation(play, "graj"),
						translation.Newtranslation(settings, "ustawienia"),
						translation.Newtranslation(credits, "twórcy gry"),
						translation.Newtranslation(exit, "wyjdź"),
						translation.Newtranslation(mainMenu, "menu główne"),
						translation.Newtranslation(connect, "połącz"),
						translation.Newtranslation(generate, "generuj"),
						translation.Newtranslation(dragMe, "przeciągnij mnie"),
						translation.Newtranslation(returnToMenu, "wróć do menu"),
						translation.Newtranslation(open, "otwarte"),
						translation.Newtranslation(closed, "zamknięte"),
						translation.Newtranslation(rerollSeed, "losuj ziarno"),
						translation.Newtranslation(pasteSeed, "wklej ziarno"),
						translation.Newtranslation(awaitingHost, "oczekiwanie na hosta..."),
						translation.Newtranslation(you, "ty"),
						translation.Newtranslation(remove, "usuń"),
						translation.Newtranslation(connection, "połączenie"),
						translation.Newtranslation(loading, "ładowanie"),
						translation.Newtranslation(shot, "strzał"),
						translation.Newtranslation(pl, "polski"),
						translation.Newtranslation(eng, "angielski"),
					),
					LangEng: registerLang("ENG",
						translation.Newtranslation(translation.TypeTWord[deploy.DeployEvent](), "deploy"),
						translation.Newtranslation(translation.TypeTWord[deploy.DestroyEvent](), "self destruct"),
						translation.Newtranslation(translation.TypeTWord[pathfind.FindPathEvent](), "move"),
						translation.Newtranslation(translation.TypeTWord[attack.AttackEvent](), "attack"),
						translation.Newtranslation(play, "play"),
						translation.Newtranslation(settings, "settings"),
						translation.Newtranslation(credits, "credits"),
						translation.Newtranslation(exit, "exit"),
						translation.Newtranslation(mainMenu, "main menu"),
						translation.Newtranslation(connect, "connect"),
						translation.Newtranslation(generate, "generate"),
						translation.Newtranslation(dragMe, "drag me"),
						translation.Newtranslation(returnToMenu, "return to menu"),
						translation.Newtranslation(open, "open"),
						translation.Newtranslation(closed, "closed"),
						translation.Newtranslation(rerollSeed, "re-roll seed"),
						translation.Newtranslation(pasteSeed, "paste seed"),
						translation.Newtranslation(awaitingHost, "awaiting for the host..."),
						translation.Newtranslation(you, "you"),
						translation.Newtranslation(remove, "remove"),
						translation.Newtranslation(connection, "connection"),
						translation.Newtranslation(loading, "loading"),
						translation.Newtranslation(shot, "shot"),
						translation.Newtranslation(pl, "polish"),
						translation.Newtranslation(eng, "english"),
					),

					Play:         playKey,
					Settings:     settingsKey,
					Credits:      creditsKey,
					Exit:         exitKey,
					MainMenu:     mainMenuKey,
					Connect:      connectKey,
					Generate:     generateKey,
					DragMe:       dragMeKey,
					ReturnToMenu: returnToMenuKey,
					Open:         openKey,
					Closed:       closedKey,
					RerollSeed:   rerollSeedKey,
					PasteSeed:    pasteSeedKey,
					AwaitingHost: awaitingHostKey,
					You:          youKey,
					Remove:       removeKey,
					Connection:   connectionKey,
					Loading:      loadingKey,
					Shot:         shotKey,
					Pl:           plKey,
					Eng:          engKey,
				}
			})
		},
	}
	for _, pkg := range pkgs {
		pkg(b)
	}

	ioc.Register(b, func(c ioc.Dic) definitions.Service {
		return internal.NewService(c)
	})
	ioc.Wrap(b, func(c ioc.Dic, service obstruction.Service) {
		_ = service.Obstructions().Add(definitions.AirspaceObstruction)
		_ = service.Obstructions().Add(definitions.WaterObstruction)
		_ = service.Obstructions().Add(definitions.LowlandObstruction)
	})
})
