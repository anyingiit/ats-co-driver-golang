/* P4-W7c: Windows named-pipe client for the C++ shim (source-only; Windows CI builds).
 * Mirrors Go sidecar winio.ListenPipe server: IPC v1 framing over a message-mode pipe.
 * This header is included only when _WIN32 is defined; POSIX builds ignore it. */
#ifndef PLUGIN_SHIM_IPC_WINDOWS_H
#define PLUGIN_SHIM_IPC_WINDOWS_H
#ifdef _WIN32
#include <windows.h>
#include <stdio.h>
#include <string.h>
static HANDLE g_pipe = INVALID_HANDLE_VALUE;
static void win_pipe_close(void) {
  if (g_pipe != INVALID_HANDLE_VALUE) { CloseHandle(g_pipe); g_pipe = INVALID_HANDLE_VALUE; }
}
static int win_pipe_open(const char *name) {
  char path[512];
  if (strncmp(name, "pipe:", 5) == 0) snprintf(path, sizeof path, "%s", name + 5);
  else snprintf(path, sizeof path, "\\.\pipe\%s", name);
  g_pipe = CreateFileA(path, GENERIC_READ | GENERIC_WRITE, 0, NULL, OPEN_EXISTING, 0, NULL);
  return g_pipe == INVALID_HANDLE_VALUE ? -1 : 0;
}
static int win_pipe_write(const void *buf, unsigned len) {
  DWORD written = 0;
  if (g_pipe == INVALID_HANDLE_VALUE) return -1;
  if (!WriteFile(g_pipe, buf, len, &written, NULL) || written != len) return -1;
  return 0;
}
static int win_pipe_read(void *buf, unsigned len) {
  DWORD got = 0;
  if (g_pipe == INVALID_HANDLE_VALUE) return -1;
  if (!ReadFile(g_pipe, buf, len, &got, NULL)) return -1;
  return (int)got;
}
#endif
#endif
