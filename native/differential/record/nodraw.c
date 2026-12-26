/* Loaded with LD_PRELOAD in the recorder's container: the OpenGL calls that
 * draw do nothing. Under Mesa's software OpenGL a frame of 1280x720 takes
 * longer than a 60th of a second, and Ikemen GO then skips frames, which holds
 * the animations of the projectiles back (docs/differential.md, "No frame
 * skipped"). The program itself is the published one, unchanged. */
#define _GNU_SOURCE
#include <dlfcn.h>
#include <string.h>

typedef void (*proc)(void);

static void nothing(void) {}

static int draws(const char *name) {
	if (strcmp(name, "glDrawBuffer") == 0 || strcmp(name, "glDrawBuffers") == 0)
		return 0;
	return strncmp(name, "glDraw", 6) == 0 || strcmp(name, "glClear") == 0 || strcmp(name, "glBlitFramebuffer") == 0;
}

proc glXGetProcAddress(const unsigned char *name) {
	proc (*real)(const unsigned char *) = (proc (*)(const unsigned char *))dlsym(RTLD_NEXT, "glXGetProcAddress");
	if (draws((const char *)name))
		return nothing;
	if (real == 0)
		return 0;
	return real(name);
}
