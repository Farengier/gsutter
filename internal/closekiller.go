package internal

type CloseKill interface {
	Close() error
	Kill()
}

type closeKiller struct {
	closeFn func() error
	killFn  func()
}

func NewCloseKiller(c func() error, k func()) CloseKill {
	return closeKiller{
		closeFn: c,
		killFn:  k,
	}
}

func (ck closeKiller) Close() error {
	return ck.closeFn()
}

func (ck closeKiller) Kill() {
	ck.killFn()
}
