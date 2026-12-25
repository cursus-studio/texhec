package lobbypkg

import (
	"core/modules/lobby"
	"core/modules/lobby/internal"
	typeregistrypkg "engine/modules/typeregistry/pkg"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	pkgs := []ioc.Pkg{
		typeregistrypkg.PkgT[lobby.PlayersInitialsComponent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.GameCameraComponent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.LobbyComponent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.LobbyUIComponent](),

		typeregistrypkg.PkgT[lobby.SetSeedEvent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.AddPlayerEvent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.RemovePlayerEvent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.SetPlayerNameEvent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.SetPlayerColorEvent](typeregistrypkg.NetSyncFlag),

		typeregistrypkg.PkgT[lobby.SetPlayersWalletEvent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.AddPlayersUnitEvent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.RemovePlayersUnitEvent](typeregistrypkg.NetSyncFlag),
		typeregistrypkg.PkgT[lobby.SetPlayersConnectionEvent](typeregistrypkg.NetSyncFlag),

		typeregistrypkg.PkgT[lobby.GenerateEvent](typeregistrypkg.NetSyncFlag, typeregistrypkg.IgnoreSmoothFlag),
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, internal.NewService)
})
