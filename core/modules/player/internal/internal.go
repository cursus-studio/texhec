package internal

import (
	"core/game"
	"core/modules/actions"
	"core/modules/economy"
	"core/modules/lobby"
	"core/modules/player"
	"engine/modules/ecs"
	"engine/modules/relation"
	"engine/modules/uuid"
	"fmt"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

type service struct {
	game.GameWorld `inject:""`
	Relation       relation.Service[player.NameComponent] `inject:""`
	OwnerLink      uuid.LinkService[player.OwnerLink]     `inject:""`

	name              ecs.ComponentArray[player.NameComponent]
	color             ecs.ComponentArray[player.ColorComponent]
	playerUUID        ecs.ComponentArray[player.PlayerUUIDComponent]
	actingPlayer      ecs.ComponentArray[player.ActingPlayerComponent]
	actingConnection  ecs.ComponentArray[player.ActingConnectionComponent]
	playersConnection ecs.ComponentArray[player.PlayersConnectionComponent]
	playerConnection  ecs.ComponentArray[player.PlayerConnectionComponent]
}

func NewService(c ioc.Dic) player.Service {
	s := ioc.GetServices[*service](c)
	s.name = ecs.GetComponentArray[player.NameComponent](s.World())
	s.color = ecs.GetComponentArray[player.ColorComponent](s.World())
	s.playerUUID = ecs.GetComponentArray[player.PlayerUUIDComponent](s.World())
	s.actingPlayer = ecs.GetComponentArray[player.ActingPlayerComponent](s.World())
	s.actingConnection = ecs.GetComponentArray[player.ActingConnectionComponent](s.World())
	s.playersConnection = ecs.GetComponentArray[player.PlayersConnectionComponent](s.World())
	s.playerConnection = ecs.GetComponentArray[player.PlayerConnectionComponent](s.World())

	s.Name().OnUpsert(s.OnPlayerUpsert)
	s.PlayerUUID().OnUpsert(s.OnPlayerUUIDUpsert)
	s.PlayerUUID().OnUpsert(s.OnPlayerUUIDUpsert)
	s.ActingConnection().OnUpsert(s.OnActingConnectionUpsert)
	s.PlayerConnection().OnRemove(s.OnPlayerConnectionRemove)

	events.Listen(s.EventsBuilder(), s.OnAssignPlayerActingConnection)

	return s
}

func (s *service) NameRelation() relation.Service[player.NameComponent]       { return s.Relation }
func (s *service) Name() ecs.ComponentArray[player.NameComponent]             { return s.name }
func (s *service) Color() ecs.ComponentArray[player.ColorComponent]           { return s.color }
func (s *service) PlayerUUID() ecs.ComponentArray[player.PlayerUUIDComponent] { return s.playerUUID }
func (s *service) ActingPlayer() ecs.ComponentArray[player.ActingPlayerComponent] {
	return s.actingPlayer
}
func (s *service) ActingConnection() ecs.ComponentArray[player.ActingConnectionComponent] {
	return s.actingConnection
}
func (s *service) PlayersConnection() ecs.ComponentArray[player.PlayersConnectionComponent] {
	return s.playersConnection
}
func (s *service) PlayerConnection() ecs.ComponentArray[player.PlayerConnectionComponent] {
	return s.playerConnection
}
func (s *service) Owner() uuid.LinkService[player.OwnerLink] {
	return s.OwnerLink
}

//

func (s *service) Own(ctx actions.PlayerContext, entityUUID actions.Entity) error {
	entity, ok := s.UUID().Entity(uuid.UUID(entityUUID))
	if !ok {
		return s.Actions().Own().Error()
	}
	owner, ok := s.Owner().Get(entity)
	if !ok {
		return s.Actions().Own().Error()
	}
	ownerUUID, ok := s.UUID().UUID().Get(owner)
	if !ok || ownerUUID.ID != uuid.UUID(ctx) {
		return s.Actions().Own().Error()
	}
	return nil
}
func (s *service) IsEnemy(ctx actions.PlayerContext, entityUUID actions.Entity) error {
	entity, ok := s.UUID().Entity(uuid.UUID(entityUUID))
	if !ok {
		return s.Actions().IsEnemy().Error()
	}
	owner, ok := s.Owner().Get(entity)
	if !ok {
		return nil
	}
	ownerUUID, _ := s.UUID().UUID().Get(owner)
	if ownerUUID.ID == uuid.UUID(ctx) {
		return s.Actions().IsEnemy().Error()
	}
	return nil
}

//

func (s *service) OnPlayerUpsert(playerEntity ecs.EntityID) {
	worldGenerationEntity, _, ok := s.Seed().Seed().GetSingleton()
	if !ok {
		return
	}
	s.Hierarchy().SetParent(playerEntity, worldGenerationEntity)
	if _, ok := s.Economy().Wallet().Get(playerEntity); !ok {
		s.Economy().Wallet().Set(playerEntity, economy.NewWallet(0))
	}
}

func (s *service) OnPlayerUUIDUpsert(playerEntity ecs.EntityID) {
	playerUUID, ok := s.PlayerUUID().Get(playerEntity)
	if !ok {
		return
	}
	s.UUID().UUID().Set(playerEntity, uuid.NewUUID(playerUUID.UUID))
}

func (s *service) OnAssignPlayerActingConnection(event player.AssignPlayerActingConnectionEvent) {
	playerEntity, ok := s.UUID().Entity(event.Player)
	if !ok {
		s.Logger().Warn(fmt.Errorf("player:AssignPlayerActingConnection passed invalid uuid"))
		return
	}
	s.Player().ActingConnection().Set(playerEntity, player.NewActiongConnection(event.Connection))
}

func (s *service) OnPlayerConnectionRemove(connectionEntity ecs.EntityID) {
	var playersToDisconnect []ecs.EntityID
	for _, playerEntity := range s.ActingConnection().GetEntities() {
		actingConnection, ok := s.ActingConnection().Get(playerEntity)
		if !ok {
			continue
		}
		connection, ok := s.UUID().Entity(actingConnection.Connection)
		if ok && connection != connectionEntity {
			continue
		}
		playersToDisconnect = append(playersToDisconnect, playerEntity)
	}
	for _, playerEntity := range playersToDisconnect {
		s.ActingConnection().Remove(playerEntity)
	}
}

func (s *service) OnActingConnectionUpsert(actingConnectionPlayer ecs.EntityID) {
	actingConnection, ok := s.ActingConnection().Get(actingConnectionPlayer)
	if !ok {
		return
	}
	connection, ok := s.UUID().Entity(actingConnection.Connection)
	if !ok {
		return
	}
	if _, ok := s.NetSync().Server().Get(connection); !ok {
		return
	}
	s.ActingPlayer().Set(actingConnectionPlayer, player.NewActingPlayer())
	events.Emit(s.Events(), lobby.NewReloadLobbyEvent())
}

func (s *service) GetContext() actions.PlayerContext {
	entities := s.ActingPlayer().GetEntities()
	if len(entities) != 1 {
		return actions.PlayerContext{}
	}
	entity := entities[0]
	uuid, ok := s.UUID().UUID().Get(entity)
	if !ok {
		return actions.PlayerContext{}
	}
	return actions.PlayerContext(uuid.ID)
}
