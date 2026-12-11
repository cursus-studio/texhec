package itchiopkg

import (
	itchio "cicd/modules/itch.io"
	"cicd/modules/itch.io/internal"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkgT(func(b ioc.Builder, project string) {
	ioc.Register(b, func(c ioc.Dic) itchio.Service {
		return internal.NewService(c, project)
	})
})
