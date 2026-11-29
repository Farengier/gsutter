package gsutter

import (
	"fmt"
	"sync"

	"github.com/Farengier/gsutter/internal"
)

var (
	ErrInvalidArgument = fmt.Errorf("invalid argument")
	ErrNotFound        = fmt.Errorf("node not found")
)

type Name = internal.Name

const (
	ROOT = Name("root")
)

var CloseKiller = internal.NewCloseKiller

type Manager struct {
	treeRoot *internal.Node
	lst      map[Name]*internal.Node
	l        internal.Logger

	onceStop *sync.Once
	stopCh   chan struct{}
}

func Manage() Manager {
	root := internal.NewNode(ROOT, nil, internal.DefaultLogger)
	return Manager{
		treeRoot: root,
		lst:      map[Name]*internal.Node{ROOT: root},
		stopCh:   make(chan struct{}),
		onceStop: &sync.Once{},
		l:        internal.DefaultLogger,
	}
}

func (m Manager) Add(n Name, dependsOn []Name, ck internal.CloseKill, opts ...internal.Opt) error {
	if len(dependsOn) == 0 {
		return fmt.Errorf("%w: dependencies list is empty", ErrInvalidArgument)
	}
	_, ok := m.lst[n]
	if ok {
		return fmt.Errorf("%w: name %s already registered", ErrInvalidArgument, n)
	}

	nNode := internal.NewNode(n, ck, m.l, opts...)
	parents := make([]*internal.Node, 0, len(dependsOn))
	for _, pnn := range dependsOn {
		pn, ok := m.lst[pnn]
		if !ok {
			return fmt.Errorf("parent %s: %w", pnn, ErrNotFound)
		}
		parents = append(parents, pn)
	}

	for _, pn := range parents {
		pn.AppendDependency(nNode)
	}
	m.lst[n] = nNode
	return nil
}

func (m Manager) Stop() {
	m.onceStop.Do(func() { close(m.stopCh) })
}

func (m Manager) WaitForGracefulShutdown() {
	<-m.stopCh
	m.treeRoot.Shutdown()
}
