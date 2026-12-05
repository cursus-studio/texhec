// responsible for accessing project file structure and project specific directories
package projectfs

type Env = string

const (
	Windows Env = "windows"
	Linux   Env = "linux"
)

type File struct {
	Name string
	Env  Env
}

func NewFile(name string, env Env) File { return File{name, env} }

//

type Service interface {
	AllProjects() ([]string, error)
	AllModules() ([]string, error)

	FilesModules(files []string) []string
	FilesProjects(files []string) []string

	ProjectModules(project string) []string
	ProjectServices(project string) []string

	PxoFiles() ([]string, error)

	Save(file, content string) error

	Compile() (files []File, cleanUp func(), err error)
}
