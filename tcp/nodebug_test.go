//go:build !debug

package tcp

func Alloc() int {
	return 0
}

func Debugf(name, f string, a ...any) {
	// do nothing
}
