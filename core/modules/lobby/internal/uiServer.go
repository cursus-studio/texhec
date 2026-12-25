package internal

import (
	"core/modules/definitions"
	"core/modules/economy"
	"core/modules/generation"
	"core/modules/lobby"
	"core/modules/player"
	"core/modules/ui"
	"engine/modules/camera"
	"engine/modules/ecs"
	"engine/modules/groups"
	"engine/modules/inputs"
	"engine/modules/layout"
	"engine/modules/netsync"
	"engine/modules/seed"
	"engine/modules/text"
	"engine/modules/transform"
	"engine/modules/translation"
	"fmt"
	"strings"

	"github.com/ogiusek/events"
)

func (s *service) setupServerLobbyVariables() {
	if len(s.NetSync().Clients().GetEntities()) != 0 {
		return
	}

	hostEntity := s.World().NewEntity()
	s.Hierarchy().SetParent(hostEntity, s.Scene().Scene())
	s.Player().PlayersConnection().Set(hostEntity, player.NewPlayersConnection(true))
	s.NetSync().Clients().Set(hostEntity, netsync.ClientsComponent{})
	s.Seed().Seed().Set(hostEntity, seed.NewSeed(seed.New(21377137))) // seed.NewSeed(seed.New(s.Clock().Now().UnixNano()))
	s.PlayersInitials().Set(hostEntity, s.NewPlayersInitials(economy.NewWallet(4000), []ecs.EntityID{
		s.Definitions().Objects().Brain,
		s.Definitions().Objects().Builder,
	}))
	s.Generation().Generator().Set(hostEntity, generation.NewGenerator(definitions.CenterChunkGenerator))
	s.GameCamera().Set(hostEntity, lobby.NewGameCamera(3))

	events.Emit(s.Events(), lobby.NewInputAddPlayerEvent())
	players := s.Player().Name().GetEntities()
	if len(players) == 0 {
		s.Logger().Warn(fmt.Errorf("lobby: host player was not created"))
		return
	}
	s.Player().ActingPlayer().Set(players[0], player.NewActingPlayer())

	if err := s.Connection().Host(hostEntity, ":8080"); err != nil {
		s.Logger().Warn(err)
		return
	}
}

func (s *service) renderServerLobby() {
	cameraEntity := s.World().NewEntity()
	s.Hierarchy().SetParent(cameraEntity, s.Scene().Scene())
	s.LobbyUI().Set(cameraEntity, lobby.NewLobbyUI())
	s.Groups().Groups().Set(cameraEntity, groups.DefaultGroups())
	s.Camera().Ortho().Set(cameraEntity, camera.NewOrtho(-1000, 1000))
	s.Ui().CursorCamera().Set(cameraEntity, ui.CursorCameraComponent{})

	s.Ui().AddBgCamera(cameraEntity)

	buttonArea := s.World().NewEntity()
	s.Hierarchy().SetParent(buttonArea, cameraEntity)
	s.Groups().InheritGroups(buttonArea)
	s.Transform().Pos().Set(buttonArea, transform.NewPos(0, 0, 1))
	s.Transform().Inherit().Set(buttonArea, transform.NewInherit(transform.RelativePos|transform.RelativeSizeX))

	s.Layout().Order().Set(buttonArea, layout.NewOrder(layout.OrderVectical))
	s.Layout().Align().Set(buttonArea, layout.NewAlign(.5, .5))
	s.Layout().Gap().Set(buttonArea, layout.NewGap(10))

	type Button struct {
		Word    translation.PhraseKey
		OnClick any
	}

	buttons := []Button{}
	if _, comp, _ := s.Player().PlayersConnection().GetSingleton(); comp.AcceptNewConnections {
		buttons = append(buttons, Button{s.Definitions().Translations().Open, lobby.NewSetPlayersConnectionEvent(false)})
	} else {
		buttons = append(buttons, Button{s.Definitions().Translations().Closed, lobby.NewSetPlayersConnectionEvent(true)})
	}
	buttons = append(buttons,
		// add here add AI player btn
		Button{s.Definitions().Translations().RerollSeed, lobby.NewReRollSeed()},
		Button{s.Definitions().Translations().PasteSeed, lobby.NewPasteSeed()},
		Button{s.Definitions().Translations().Generate, lobby.NewGenerateEvent()})

	for _, button := range buttons {
		btn := s.Prototype().Clone(s.Definitions().Hud().Btn)

		s.Hierarchy().SetParent(btn, buttonArea)
		s.Inputs().LeftClick().Set(btn, inputs.NewLeftClick(button.OnClick))
		msg := s.Translation().GetTranslation(button.Word)
		s.Text().Content().Set(btn, text.NewText(strings.ToUpper(msg)))
	}
	s.renderPlayerCards(buttonArea)
}
