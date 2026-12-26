package featurepkg

import (
	codecpkg "engine/modules/codec/pkg"
	"engine/modules/ecs"
	"engine/modules/feature"
	"engine/modules/feature/internal"

	"github.com/ogiusek/ioc/v2"
)

func FieldPkg[FieldType any](b ioc.Builder) {
	pkgs := []ioc.Pkg{
		codecpkg.PkgT[feature.FieldRenderComponent[FieldType]],
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, internal.NewFieldService[FieldType])
}

func FieldCachePkg[FieldType, FieldCacheType any](b ioc.Builder) {
	pkgs := []ioc.Pkg{
		codecpkg.PkgT[feature.FieldRenderComponent[FieldType]],
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, internal.NewFieldService[FieldType])
}

func RulePkg[RuleType feature.Rule](
	applies func(c ioc.Dic) func(RuleType, feature.AllFields) error,
	err error,
) ioc.Pkg {
	return ioc.NewPkg(func(b ioc.Builder) {
		pkgs := []ioc.Pkg{
			codecpkg.PkgT[feature.RuleRenderComponent[RuleType]],
		}
		for _, pkg := range pkgs {
			pkg(b)
		}
		ioc.Register(b, func(c ioc.Dic) feature.RuleService[RuleType] {
			return internal.NewRuleService(c, applies(c), err)
		})
	})
}

func FeatureComponentPkg[FeatureComponent any](b ioc.Builder) {
	ioc.Wrap(b, func(c ioc.Dic, service internal.Service) {
		service.RegisterFeatureArray(func(w ecs.World) ecs.AnyComponentArray {
			return ecs.GetComponentArray[FeatureComponent](w)
		})
	})
}

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	pkgs := []ioc.Pkg{
		codecpkg.PkgT[feature.RenderComponent],
		codecpkg.PkgT[feature.InteractionsComponent],
		codecpkg.PkgT[feature.FeatureComponent],
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, internal.NewConfig)
	ioc.Register(b, internal.NewService)
	ioc.Register(b, func(c ioc.Dic) feature.Service {
		return ioc.Get[internal.Service](c)
	})
})
