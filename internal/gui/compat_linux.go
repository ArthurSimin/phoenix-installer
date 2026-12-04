//go:build linux && cgo

package gui

// cimgui-go's prebuilt Linux archive was compiled against glibc 2.38 and
// references __isoc23_sscanf. Older glibc (Ubuntu 22.04 ships 2.35) does not
// export it, so forward to the classic vsscanf. The numeric formats ImGui
// parses are identical between the two.

/*
#include <stdarg.h>

// Declared by hand: including <stdio.h> under glibc 2.38+ with C23 would
// redirect vsscanf to __isoc23_vsscanf, which is the symbol we are replacing.
extern int vsscanf(const char *s, const char *format, va_list arg);

int __isoc23_sscanf(const char *s, const char *format, ...) {
	va_list args;
	va_start(args, format);
	int n = vsscanf(s, format, args);
	va_end(args);
	return n;
}
*/
import "C"
