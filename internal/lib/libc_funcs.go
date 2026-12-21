package lib

import "github.com/ebitengine/purego"

var (
	LibcFree func(ptr uintptr)
	// LibcVasprintf formats a message using a forwarded va_list (ap) and
	// allocates the buffer automatically. Used to bridge libalpm's log
	// callback, whose final argument is a va_list. Returns the number of
	// bytes written and sets strp to the allocated buffer.
	LibcVasprintf func(strp *uintptr, format uintptr, ap uintptr) int32
)

func registerLibcFuncs() {
	libc, err := purego.Dlopen("libc.so.6", purego.RTLD_NOW)
	if err != nil {
		libc, err = purego.Dlopen("libc.so", purego.RTLD_NOW)
		if err != nil {
			return
		}
	}
	tryRegister(&LibcFree, libc, "free")
	tryRegister(&LibcVasprintf, libc, "vasprintf")
}
