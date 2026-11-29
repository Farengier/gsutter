package internal

import (
	"sync"
	"sync/atomic"
	"time"
)

type cfg struct {
	shutdownTimeout time.Duration
	closeTimeout    time.Duration
	killTimeout     time.Duration
}

type Opt func(c *cfg)

// Full node shutdown timeout including calls to dependencies
func WithShutdownTimeout(t time.Duration) Opt {
	return func(c *cfg) { c.shutdownTimeout = t }
}

// Single node close timeout: only this Close() error call
func WithCloseTimeout(t time.Duration) Opt {
	return func(c *cfg) { c.closeTimeout = t }
}

// Single node kill timeout: only this Kill() call
func WithKillTimeout(t time.Duration) Opt {
	return func(c *cfg) { c.killTimeout = t }
}

type Node struct {
	name         Name
	dependencies []*Node
	closeKiller  CloseKill
	cfg          cfg
	l            Logger

	onceShutdown *sync.Once
	shutdownCh   chan struct{}

	onceClose    *sync.Once
	closeCh      chan struct{}
	closeSucceed atomic.Bool

	onceKill *sync.Once
	killCh   chan struct{}
}

func NewNode(n Name, ck CloseKill, l Logger, opts ...Opt) *Node {
	c := cfg{
		shutdownTimeout: time.Second * 30,
		closeTimeout:    time.Second * 10,
		killTimeout:     time.Second * 5,
	}
	for _, opt := range opts {
		opt(&c)
	}
	return &Node{
		name:         n,
		closeKiller:  ck,
		cfg:          c,
		l:            l,
		onceShutdown: &sync.Once{},
		shutdownCh:   make(chan struct{}),
		onceClose:    &sync.Once{},
		closeCh:      make(chan struct{}),
		onceKill:     &sync.Once{},
		killCh:       make(chan struct{}),
	}
}

func (n *Node) AppendDependency(dn *Node) {
	n.dependencies = append(n.dependencies, dn)
}

func (n *Node) Shutdown() {
	n.onceShutdown.Do(func() {
		defer close(n.shutdownCh)
		fnWithTimeout(
			n,
			func() struct{} {
				wg := sync.WaitGroup{}
				wg.Add(len(n.dependencies))

				for _, d := range n.dependencies {
					go func() {
						defer wg.Done()
						d.Shutdown()
					}()
				}
				wg.Wait()

				n.l.Debugf("%s all deps done, closing\n", n.name)
				n.closekill()
				return struct{}{}
			},
			n.cfg.shutdownTimeout,
		)
	})
	<-n.shutdownCh
}

func (n *Node) closekill() {
	n.onceClose.Do(func() {
		defer close(n.closeCh)
		fnWithTimeout(
			n,
			func() bool {
				if n.closeKiller == nil {
					return true
				}
				err := n.closeKiller.Close()
				return err == nil
			},
			n.cfg.closeTimeout,
		)
	})
	<-n.closeCh

	if n.closeSucceed.Load() {
		return
	}
	n.onceKill.Do(func() {
		n.l.Debugf("%s kill once start\n", n.name)
		defer close(n.killCh)
		fnWithTimeout(
			n,
			func() struct{} {
				if n.closeKiller == nil {
					return struct{}{}
				}
				n.closeKiller.Kill()
				return struct{}{}
			},
			n.cfg.killTimeout,
		)
	})
	<-n.killCh
}

func fnWithTimeout[T any](n *Node, fn func() T, to time.Duration) {
	t := time.NewTimer(to)
	doneCh := make(chan T)
	go func() {
		defer close(doneCh)
		doneCh <- fn()
	}()
	select {
	case <-t.C:
	case <-doneCh:
	}
}
