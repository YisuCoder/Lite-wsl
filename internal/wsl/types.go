package wsl

type State string

const (
	Running    State = "running"
	Stopped    State = "stopped"
	Transition State = "transition"
	Unknown    State = "unknown"
)

type Distro struct {
	Name, ID, Path string
	State          State
	Version        int
	Default        bool
}
type Online struct{ Name, Description string }
type Resources struct{ Memory, Disk, Load string }
