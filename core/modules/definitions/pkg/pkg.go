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
				registerWord := func(word translation.Phrase) (translation.Phrase, translation.PhraseKey) {
					s.RegisterPhrase(word)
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
				menu, menuKey := registerWord("menu")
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
						translation.NewTranslation(translation.TypeTWord[deploy.DeployEvent](), "zbuduj"),
						translation.NewTranslation(translation.TypeTWord[deploy.DestroyEvent](), "zniszcz się"),
						translation.NewTranslation(translation.TypeTWord[pathfind.FindPathEvent](), "znajdź ścieżkę"),
						translation.NewTranslation(translation.TypeTWord[attack.AttackEvent](), "zaatakuj"),
						translation.NewTranslation(play, "graj"),
						translation.NewTranslation(settings, "ustawienia"),
						translation.NewTranslation(credits, "twórcy gry"),
						translation.NewTranslation(exit, "wyjdź"),
						translation.NewTranslation(menu, "menu"),
						translation.NewTranslation(connect, "połącz"),
						translation.NewTranslation(generate, "generuj"),
						translation.NewTranslation(dragMe, "przeciągnij mnie"),
						translation.NewTranslation(returnToMenu, "wróć do menu"),
						translation.NewTranslation(open, "otwarte"),
						translation.NewTranslation(closed, "zamknięte"),
						translation.NewTranslation(rerollSeed, "losuj ziarno"),
						translation.NewTranslation(pasteSeed, "wklej ziarno"),
						translation.NewTranslation(awaitingHost, "oczekiwanie na hosta..."),
						translation.NewTranslation(you, "ty"),
						translation.NewTranslation(remove, "usuń"),
						translation.NewTranslation(connection, "połączenie"),
						translation.NewTranslation(loading, "ładowanie"),
						translation.NewTranslation(shot, "strzał"),
						translation.NewTranslation(pl, "polski"),
						translation.NewTranslation(eng, "angielski"),
					),
					LangEng: registerLang("ENG",
						translation.NewTranslation(translation.TypeTWord[deploy.DeployEvent](), "deploy"),
						translation.NewTranslation(translation.TypeTWord[deploy.DestroyEvent](), "self destruct"),
						translation.NewTranslation(translation.TypeTWord[pathfind.FindPathEvent](), "move"),
						translation.NewTranslation(translation.TypeTWord[attack.AttackEvent](), "attack"),
						translation.NewTranslation(play, "play"),
						translation.NewTranslation(settings, "settings"),
						translation.NewTranslation(credits, "credits"),
						translation.NewTranslation(exit, "exit"),
						translation.NewTranslation(menu, "menu"),
						translation.NewTranslation(connect, "connect"),
						translation.NewTranslation(generate, "generate"),
						translation.NewTranslation(dragMe, "drag me"),
						translation.NewTranslation(returnToMenu, "return to menu"),
						translation.NewTranslation(open, "open"),
						translation.NewTranslation(closed, "closed"),
						translation.NewTranslation(rerollSeed, "re-roll seed"),
						translation.NewTranslation(pasteSeed, "paste seed"),
						translation.NewTranslation(awaitingHost, "awaiting for the host..."),
						translation.NewTranslation(you, "you"),
						translation.NewTranslation(remove, "remove"),
						translation.NewTranslation(connection, "connection"),
						translation.NewTranslation(loading, "loading"),
						translation.NewTranslation(shot, "shot"),
						translation.NewTranslation(pl, "polish"),
						translation.NewTranslation(eng, "english"),
					),

					Play:         playKey,
					Settings:     settingsKey,
					Credits:      creditsKey,
					Exit:         exitKey,
					Menu:         menuKey,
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
		_ = service.Obstructions().Add(definitions.WaterObstruction)
		_ = service.Obstructions().Add(definitions.LowlandObstruction)
		_ = service.Obstructions().Add(definitions.TexHecObstruction)
		_ = service.Obstructions().Add(definitions.AirspaceObstruction)
	})
})
