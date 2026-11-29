package internal

type Logger interface {
	Infof(f string, args ...any)
	Debugf(f string, args ...any)
}

type logger struct {
}

var DefaultLogger = logger{}

func (l logger) Infof(f string, args ...any) {
}

func (l logger) Debugf(f string, args ...any) {
}
