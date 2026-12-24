package typeregistrypkg

import (
	codecpkg "engine/modules/codec/pkg"
	featurepkg "engine/modules/feature/pkg"
	netsyncpkg "engine/modules/netsync/pkg"
	prototypepkg "engine/modules/prototype/pkg"
	smoothpkg "engine/modules/smooth/pkg"
	transitionpkg "engine/modules/transition/pkg"
	"reflect"
	"strings"

	"github.com/ogiusek/ioc/v2"
)

func isComponent[T any]() bool {
	t := reflect.TypeFor[T]()
	typeName := t.String()
	return strings.HasSuffix(typeName, "Component") || strings.Contains(typeName, "Component[")
}

func isComparable[T any]() bool {
	return reflect.TypeFor[T]().Comparable()
}

type Flags uint8

const (
	NotAPrototypeFlag Flags = 1 << iota
	TransitionFlag
	SmoothFlag
	IgnoreSmoothFlag
	NetSyncFlag
	FeatureFlag
)

func PkgT[T any](flags ...Flags) ioc.Pkg {
	return ioc.NewPkg(func(b ioc.Builder) {
		var flag Flags
		for _, f := range flags {
			flag |= f
		}

		pkgs := []ioc.Pkg{
			codecpkg.PkgT[T],
		}

		if isComponent[T]() {
			if flag&NotAPrototypeFlag == 0 && isComparable[T]() {
				pkgs = append(pkgs, prototypepkg.PkgT[T])
			}
			if flag&(TransitionFlag|SmoothFlag) != 0 {
				pkgs = append(pkgs, transitionpkg.PkgT[T])
			}
			if flag&SmoothFlag != 0 {
				pkgs = append(pkgs, smoothpkg.PkgT[T])
			}
			if flag&NetSyncFlag != 0 {
				pkgs = append(pkgs, netsyncpkg.ComponentPkg[T])
			}
			if flag&FeatureFlag != 0 {
				pkgs = append(pkgs, featurepkg.FeatureComponentPkg[T])
			}
		} else {
			if flag&NetSyncFlag != 0 {
				pkgs = append(pkgs, netsyncpkg.EventPkg[T])
			}
			if flag&IgnoreSmoothFlag != 0 {
				pkgs = append(pkgs, smoothpkg.IgnorePkgT[T])
			}
		}

		for _, pkg := range pkgs {
			pkg(b)
		}
	})
}
