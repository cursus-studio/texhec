// exposes interface to post new versions on itch.io
package itchio

import "cicd/modules/projectfs"

type Service interface {
	Push(file string, env projectfs.Env) error
}
