//go:build debug

package tcp

var alloc int

func noteAlloc(x int) {
	alloc = x
}
