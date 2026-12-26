// contains all game specific objects
package definitions

import (
	"core/modules/generation"
	"core/modules/obstruction"
	"core/modules/tile"
	"engine/modules/audio"
	"engine/modules/ecs"
	"engine/modules/groups"
	"engine/modules/scene"
	"engine/modules/translation"
)

// In DI container
// Definitions have more dependencies
type Service interface {
	Load()

	Assets() Assets
	Hud() Hud
	Tiles() Tiles
	Objects() Objects
	Transitions() Transitions
	Translations() Translations
}

const (
	_ generation.ChunkGenerator = iota
	CenterChunkGenerator
	RandomChunkGenerator
)

type CenterChunkGenerateService generation.ChunkGenerateService
type ChaoticGenerateService generation.ChunkGenerateService

var (
	MainMenuID = scene.NewSceneId("main-menu")
	PlayID     = scene.NewSceneId("play")
	SettingsID = scene.NewSceneId("settings")
	CreditsID  = scene.NewSceneId("credits")

	PlayConnectID  = scene.NewSceneId("play-connect")
	PlayGenerateID = scene.NewSceneId("play-generate")
	// PlayLoadID     = scene.NewSceneId("play-load")
)

const (
	EffectChannel audio.Channel = iota
	MusicChannel
)

const (
	UiGroup groups.Group = iota + 1
	GameGroup
	BgGroup
)

const (
	TileLayer tile.Coord = iota + 1
	ObjectLayer
	// PathLayer
	TilePlaceholderLayer
	RangePlaceholderLayer
	ObjectSelectionPlaceholderLayer
	ObjectPlaceholderLayer
)

const (
	WaterObstruction    obstruction.Obstruction = 1 << iota // obstructed by non-water tiles and ships
	LowlandObstruction                                      // obstructed by buildings and tanks
	TexHecObstruction                                       // obstructed by non-texhec tiles
	AirspaceObstruction                                     // obstructed by mountains and planes
)

// In DI container
// Assets have fewer dependencies
type Assets struct {
	ExampleAudio ecs.EntityID `path:"audio.wav"`

	Blank          ecs.EntityID
	Border         ecs.EntityID
	SquareMesh     ecs.EntityID
	SquareCollider ecs.EntityID
	FontAsset      ecs.EntityID `path:"font1.ttf"`
}

type Hud struct {
	Btn         ecs.EntityID `path:"hud/btn.png-trim"`
	Confetti    ecs.EntityID `path:"*hud/confetti.gif"`
	Text        ecs.EntityID
	Input       ecs.EntityID
	Cursor      ecs.EntityID `path:"hud/cursor.png-trim"`
	Settings    ecs.EntityID `path:"hud/settings.png-trim"`
	Background1 ecs.EntityID `path:"hud/bg1.gif-trim"`
	Background2 ecs.EntityID `path:"hud/bg2.gif-trim"`

	Selected ecs.EntityID `path:"hud/can.png-trim"`
	Target   ecs.EntityID `path:"hud/can.png-trim"`
	Can      ecs.EntityID `path:"hud/can.png-trim"`
	Cannot   ecs.EntityID `path:"hud/cannot.png-trim"`
}

type Transitions struct {
	Linear         ecs.EntityID
	MyEasing       ecs.EntityID
	EaseOutElastic ecs.EntityID
}

type Translations struct {
	LangPl,
	LangEng translation.LanguageKey

	Play,
	Settings,
	Credits,
	Exit,
	Menu,
	Connect,
	Generate,
	DragMe,
	ReturnToMenu,
	Open,
	Closed,
	RerollSeed,
	PasteSeed,
	AwaitingHost,
	You,
	Remove,
	Connection,
	Loading,
	Shot,
	Pl,
	Eng translation.PhraseKey
}

// domain objects

// generation configs should be in registry or in destined path and dispatched instantly on initialization
type Tiles struct {
	Water    ecs.EntityID `path:"tiles/water.biome" tile:"" generate:"35" tile_obstruction:"lowland"`
	Sand     ecs.EntityID `path:"tiles/sand.biome" tile:"" generate:"15" tile_obstruction:"water"`
	Texhec   ecs.EntityID `path:"tiles/texhec.biome" tile:"" chunk_generate:"" tile_obstruction:"water texhec"`
	Grass    ecs.EntityID `path:"tiles/grass.biome" tile:"" generate:"40" tile_obstruction:"water"`
	Mountain ecs.EntityID `path:"tiles/mountain.biome" tile:"" generate:"5" tile_obstruction:"water lowland"`
}

// cannot attack on different obstructions/regions
type Objects struct {
	Brain           ecs.EntityID `path:"objects/brain.png" name:"brain" obj_obstruction:"lowland" size:"4x4" deployReach:"3" health:"4000" factory:"100" brain:"" damage:"60" attackReach:"10"`
	TexHecFactoryT1 ecs.EntityID `path:"objects/texhecT1.png" name:"texhec factory T1" obj_obstruction:"lowland texhec" size:"3x3" cost:"700" health:"800" factory:"8"`
	TexHecFactoryT3 ecs.EntityID `path:"objects/texhecT3.png" name:"texhec factory T3" obj_obstruction:"lowland texhec" size:"3x3" cost:"4000" health:"2000" factory:"20"`
	FabricatorT1    ecs.EntityID `path:"objects/fabricatorT1.png" name:"fabricator T1" obj_obstruction:"lowland" size:"3x3" cost:"2200" health:"500" factory:"2"`
	FabricatorT3    ecs.EntityID `path:"objects/fabricatorT3.png" name:"fabricator T3" obj_obstruction:"lowland" size:"3x3" cost:"14100" health:"2200" factory:"14"`

	Builder        ecs.EntityID `path:"objects/builder.png" name:"builder" obj_obstruction:"lowland" speed:"0.5s" deployReach:"4" cost:"500" health:"1000"`
	Scout          ecs.EntityID `path:"objects/scout.png" name:"scout" obj_obstruction:"lowland" speed:"0.5s" cost:"700" health:"350" damage:"20" attackReach:"4"`
	HeavyArtillery ecs.EntityID `path:"objects/heavy_artillery.png" name:"heavy artillery" obj_obstruction:"lowland" size:"1x1" speed:"0.8333s" cost:"3100" health:"600" damage:"44" attackReach:"12"`
	Amphibia       ecs.EntityID `path:"objects/amphibia.png" name:"amphibia" obj_obstruction:"air" speed:"0.3125s" cost:"2000" health:"530" damage:"40" attackReach:"6"`
}
