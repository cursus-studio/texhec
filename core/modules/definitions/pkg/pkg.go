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
				return definitions.Translations{
					PL: registerLang("PL",
						translation.Newtranslation(translation.TypeTWord[deploy.DeployEvent](), "zbuduj"),
						translation.Newtranslation(translation.TypeTWord[deploy.DestroyEvent](), "zniszcz się"),
						translation.Newtranslation(translation.TypeTWord[pathfind.FindPathEvent](), "znajdź ścieżkę"),
						translation.Newtranslation(translation.TypeTWord[attack.AttackEvent](), "zaatakuj"),
					),
					ENG: registerLang("ENG",
						translation.Newtranslation(translation.TypeTWord[deploy.DeployEvent](), "deploy"),
						translation.Newtranslation(translation.TypeTWord[deploy.DestroyEvent](), "self destruct"),
						translation.Newtranslation(translation.TypeTWord[pathfind.FindPathEvent](), "move"),
						translation.Newtranslation(translation.TypeTWord[attack.AttackEvent](), "attack"),
					),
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
