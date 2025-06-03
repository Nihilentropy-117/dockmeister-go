package stack

import "time"

type ContainerStatus int

const (
	StatusRunning ContainerStatus = iota
	StatusStopped
	StatusUnhealthy
	StatusRestarting
	StatusPaused
	StatusCreated
	StatusDead
)

type StackStatus int

const (
	StackRunning StackStatus = iota
	StackPartial
	StackStopped
	StackUnknown
)

type PortMapping struct {
	HostIP   string
	HostPort uint16
	ContPort uint16
	Proto    string
}

type Container struct {
	ID        string
	Name      string
	Image     string
	Status    ContainerStatus
	Health    string
	State     string
	CreatedAt time.Time
	Ports     []PortMapping

	// Stats (populated by stats poller)
	CPUPercent float64
	MemUsage   uint64
	MemLimit   uint64
	NetRx      uint64
	NetTx      uint64
}

type Stack struct {
	Name        string
	Dir         string
	ComposeFile string
	Containers  []Container
	Status      StackStatus
	Enabled     bool
	Favorite    bool
	UpdateAvail bool
	LastAction  string
	LastActionAt time.Time
}

func (s *Stack) ComputeStatus() {
	if len(s.Containers) == 0 {
		s.Status = StackStopped
		return
	}

	running := 0
	for _, c := range s.Containers {
		if c.Status == StatusRunning {
			running++
		}
	}

	switch {
	case running == len(s.Containers):
		s.Status = StackRunning
	case running > 0:
		s.Status = StackPartial
	default:
		s.Status = StackStopped
	}
}

func (s *Stack) RunningCount() int {
	n := 0
	for _, c := range s.Containers {
		if c.Status == StatusRunning {
			n++
		}
	}
	return n
}

func (s *Stack) HasUnhealthy() bool {
	for _, c := range s.Containers {
		if c.Status == StatusUnhealthy || c.Health == "unhealthy" {
			return true
		}
	}
	return false
}
