//go:build !(linux || darwin || freebsd || openbsd || netbsd)

package transporte

// cpuMs devolve 0 em plataformas sem syscall.Getrusage.
func cpuMs() float64 {
	return 0
}
