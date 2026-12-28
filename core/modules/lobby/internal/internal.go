package internal

import (
	"core/game"
	"core/modules/economy"
	"core/modules/lobby"
	"core/modules/tile"
	"core/modules/ui"
	"engine/modules/batcher"
	"engine/modules/ecs"
	"engine/modules/grid"
	"engine/modules/render"
	"engine/modules/uuid"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

type InputEvent[Wrapped any] struct {
	Entity  ecs.EntityID
	Wrapped Wrapped
}
type InputComponent[Wrapped any] struct{}

type SetPlayerNameInput struct{ Player uuid.UUID }
type SetPlayerColorInput struct {
	Player uuid.UUID
	Swatch ecs.EntityID
}

type service struct {
	game.GameWorld  `inject:""`
	playersInitials ecs.ComponentArray[lobby.PlayersInitialsComponent]
	gameCamera      ecs.ComponentArray[lobby.GameCameraComponent]
	lobby           ecs.ComponentArray[lobby.LobbyComponent]
	lobbyUI         ecs.ComponentArray[lobby.LobbyUIComponent]

	newName  func(parent ecs.EntityID, initial string, input SetPlayerNameInput) ecs.EntityID
	newColor func(parent ecs.EntityID, initial string, input SetPlayerColorInput) ecs.EntityID
}

func wrapCall[Wrapped any](call func(), wrap func(Wrapped)) func(Wrapped) {
	return func(w Wrapped) {
		wrap(w)
		call()
	}
}

func NewService(c ioc.Dic) lobby.Service {
	s := ioc.GetServices[*service](c)
	s.playersInitials = ecs.GetComponentArray[lobby.PlayersInitialsComponent](s.World())
	s.gameCamera = ecs.GetComponentArray[lobby.GameCameraComponent](s.World())
	s.lobby = ecs.GetComponentArray[lobby.LobbyComponent](s.World())
	s.lobbyUI = ecs.GetComponentArray[lobby.LobbyUIComponent](s.World())

	s.newName = newLobbyInput(s, func(raw string, input SetPlayerNameInput) {
		newName := strings.TrimSpace(raw)
		if newName == "" {
			return
		}
		events.Emit(s.Events(), lobby.NewSetPlayerNameEvent(input.Player, newName))
	})
	s.newColor = newLobbyInput(s, func(raw string, input SetPlayerColorInput) {
		color, err := parseColor(raw)
		if err != nil {
			return
		}
		s.Render().Color().Set(input.Swatch, render.NewColor(color.Vec4(1)))
		events.Emit(s.Events(), lobby.NewSetPlayerColorEvent(input.Player, color))
	})

	s.Lobby().OnUpsert(func(ecs.EntityID) { s.onLobbyUpsert() })
	s.Seed().Seed().OnUpsert(s.Scene().MakeSceneChild)
	s.Lobby().OnUpsert(s.Scene().MakeSceneChild)

	s.Player().ActingConnection().OnRemove(s.OnActingConnectionRemoved)
	return s
}

func (s *service) Register() error {
	events.Listen(s.EventsBuilder(), s.OnReRollSeed)
	events.Listen(s.EventsBuilder(), s.OnPasteSeed)
	events.Listen(s.EventsBuilder(), wrapCall(s.onLobbyUpsert, s.OnSetSeed))

	events.Listen(s.EventsBuilder(), wrapCall(s.onLobbyUpsert, s.OnReloadLobby))
	events.Listen(s.EventsBuilder(), s.OnInputAddPlayer)
	events.Listen(s.EventsBuilder(), wrapCall(s.onLobbyUpsert, s.OnAddPlayer))
	events.Listen(s.EventsBuilder(), wrapCall(s.onLobbyUpsert, s.OnRemovePlayer))

	events.Listen(s.EventsBuilder(), s.OnSetPlayerName)
	events.Listen(s.EventsBuilder(), s.OnSetPlayerColor)
	events.Listen(s.EventsBuilder(), wrapCall(s.onLobbyUpsert, s.OnSetPlayersWallet))
	events.Listen(s.EventsBuilder(), wrapCall(s.onLobbyUpsert, s.OnAddPlayersUnitEvent))
	events.Listen(s.EventsBuilder(), wrapCall(s.onLobbyUpsert, s.OnRemovePlayersUnitEvent))
	events.Listen(s.EventsBuilder(), wrapCall(s.onLobbyUpsert, s.OnSetPlayersConnection))

	events.Listen(s.EventsBuilder(), s.onGenerate)
	return nil
}

func (s *service) PlayersInitials() ecs.ComponentArray[lobby.PlayersInitialsComponent] {
	return s.playersInitials
}
func (s *service) GameCamera() ecs.ComponentArray[lobby.GameCameraComponent] {
	return s.gameCamera
}
func (s *service) Lobby() ecs.ComponentArray[lobby.LobbyComponent] {
	return s.lobby
}
func (s *service) LobbyUI() ecs.ComponentArray[lobby.LobbyUIComponent] {
	return s.lobbyUI
}

//

func (s *service) onLobbyUpsert() {
	if len(s.Lobby().GetEntities()) == 0 {
		return
	}
	isServer := len(s.NetSync().Server().GetEntities()) == 0

	if isServer {
		s.setupServerLobbyVariables()
	} else {
		s.setupClientLobbyVariables()
	}

	for _, entity := range s.LobbyUI().GetEntities() {
		s.World().RemoveEntity(entity)
	}

	if isServer {
		s.renderServerLobby()
	} else {
		s.renderClientLobby()
	}
}
func (s *service) onGenerate(lobby.GenerateEvent) {
	for _, lobby := range s.Lobby().GetEntities() {
		s.Lobby().Remove(lobby)
	}

	scene := s.Scene().Scene()
	gameCameraEntity := s.GameCamera().GetEntities()[0]
	gameCameraComp, _ := s.GameCamera().Get(gameCameraEntity)
	playersInitials, _ := s.PlayersInitials().Get(gameCameraEntity)

	uiGameCameraEntity := s.World().NewEntity()
	s.Hierarchy().SetParent(uiGameCameraEntity, scene)

	for _, entity := range s.LobbyUI().GetEntities() {
		s.World().RemoveEntity(entity)
	}

	s.Ui().AddUICamera(scene)
	s.Ui().AddBgCamera(scene)
	s.Ui().GameCamera().Set(uiGameCameraEntity, ui.NewGameCamera(gameCameraComp.MaxChunksZoomOut))

	for x := range grid.Coord(gameCameraComp.MaxChunksZoomOut) {
		for y := range grid.Coord(gameCameraComp.MaxChunksZoomOut) {
			events.Emit(s.Events(), tile.NewMissingChunkEvent(grid.NewChunkCoords(x, y)))
		}
	}

	//

	units := make([]ecs.EntityID, 0, len(playersInitials.Units))
	for _, unit := range playersInitials.Units {
		entity, ok := s.UUID().Entity(unit)
		if ok {
			units = append(units, entity)
		}
	}

	unitsBatch := batcher.NewBatch(1, func(i int) {
		radiansGetter := func(angleNormalized float64) float64 { return angleNormalized * 2 * math.Pi }
		getCoords := func(coord grid.Coord, angleRad float64, dist float64) grid.Coords {
			// we take a center
			// we create an angle using i and maxIndex
			// and take 2/3 of distance from center in this angle and return a point
			// caller later will take coords closer to these coords
			return grid.NewCoords(
				coord+grid.Coord(dist*math.Cos(angleRad)),
				coord+grid.Coord(dist*math.Sin(angleRad)))
		}

		size := grid.Coord(gameCameraComp.MaxChunksZoomOut) * s.Grid().ChunkSize()
		center := size / 2
		dist := float64(size) / 3
		players := s.Player().Name().GetEntities()
		for i, playerEntity := range players {
			s.Economy().Wallet().Set(playerEntity, playersInitials.Wallet)

			units := slices.Clone(units)

			normalizedAngle := float64(i) / float64(len(players))
			pointAngle := radiansGetter(normalizedAngle)
			coords := getCoords(center, pointAngle, dist)
			if _, ok := s.Player().ActingPlayer().Get(playerEntity); ok {
				originalPos, _ := s.Transform().Pos().Get(uiGameCameraEntity)
				pos := s.Tile().GetPos(coords)
				originalPos.Pos[0], originalPos.Pos[1] = pos.Pos[0], pos.Pos[1]
				s.Transform().Pos().Set(uiGameCameraEntity, pos)
			}
			for i := grid.Coord(0); i < size*size; i++ {
				neighbor := s.Tile().GetNthNeighbor(i)
				coords := grid.NewCoords(coords.X+neighbor.X, coords.Y+neighbor.Y)
				deployed := units[0]
				if _, err := s.Deploy().Place(deployed, playerEntity, coords); err == nil {
					units = units[1:]
				}
				if len(units) == 0 {
					break
				}
			}
		}
	})

	// task
	task := s.Batcher().NewTask()
	task.AddOrderedBatch(unitsBatch)
	s.Batcher().Queue(task.Build())

	for _, task := range s.Batcher().Tasks() {
		task.Perform()
	}
}

func (s *service) NewPlayersInitials(wallet economy.WalletComponent, units []ecs.EntityID) lobby.PlayersInitialsComponent {
	uuids := make([]uuid.UUID, 0, len(units))
	for _, entity := range units {
		uuid, ok := s.UUID().UUID().Get(entity)
		if !ok {
			s.Logger().Warn(fmt.Errorf("entity is missing uuid"))
			continue
		}
		uuids = append(uuids, uuid.ID)
	}
	return lobby.NewPlayersInitials(wallet, uuids)
}

// add getters for:
// - seed
// - game camera
// - netsync

// render:
// - run btn
// - re-roll seed btn
// - change max zoom btn
// - max entities zoom out

// render menu where:
// - I can set seed
// - Map size
// - Players
// - Who controls players
// - Players starting tools
// create a form to generate this along with lobby
