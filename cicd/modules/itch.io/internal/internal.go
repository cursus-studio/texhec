package internal

import (
	itchio "cicd/modules/itch.io"
	"cicd/modules/projectfs"
	"cicd/world"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ogiusek/ioc/v2"
)

//go:embed butler
var butlerBytes []byte

type service struct {
	world.CICDWorld `inject:""`
	project         string
	launched        bool
	executable      string
}

func NewService(c ioc.Dic, project string) itchio.Service {
	s := ioc.GetServices[*service](c)
	s.project = project
	return s
}

func (s *service) EnsureLaunched() error {
	if s.launched {
		return nil
	}

	{ // executable
		pattern := "butler-*"

		f, err := os.CreateTemp("", pattern)
		if err != nil {
			return fmt.Errorf("create temp butler binary: %w", err)
		}
		tmpName := f.Name()

		if _, err := f.Write(butlerBytes); err != nil {
			_ = f.Close()
			_ = os.Remove(tmpName)
			return fmt.Errorf("write butler binary: %w", err)
		}

		if err := f.Close(); err != nil {
			_ = os.Remove(tmpName)
			return fmt.Errorf("close butler binary: %w", err)
		}

		// #nosec G302
		if err := os.Chmod(tmpName, 0o755); err != nil {
			_ = os.Remove(tmpName)
			return fmt.Errorf("chmod butler binary: %w", err)
		}

		s.executable = filepath.Clean(tmpName)
	}

	{ // login
		// #nosec G204
		cmd := exec.Command(s.executable, "-v", "login")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s", out)
		}
		s.launched = true
	}
	return nil
}

func (s *service) Push(file string, env projectfs.Env) error {
	if err := s.EnsureLaunched(); err != nil {
		return err
	}
	dest := fmt.Sprintf("%s:%s", s.project, env)
	// #nosec G204
	cmd := exec.Command(s.executable, "push", file, dest)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", out)
	}
	return nil
}
