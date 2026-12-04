package sys

import "unsafe"

// This file holds the pure-Go halves of the two cgo operations whose *decisions* used to sit
// inside the cgo wrapper: turning a started session into a token, and turning a pulled native
// frame into a Go byte slice. The cgo file now performs exactly one system call and forwards its
// raw result here, so every branch is unit-tested without a Screen Recording grant.

// sessionTokenFromStart builds the session token for a successfully started native session.
// code is the SCK_* result from sck_session_start; a non-zero code is an error and returns no token.
func sessionTokenFromStart(ptr unsafe.Pointer, code int, msg string) (nativeSession, int, string) {
	if code != 0 {
		return nil, code, msg
	}
	return sessionTokenOf(ptr), 0, msg
}

// sessionTokenOf wraps a raw native session pointer as a Go session token. A nil pointer still
// yields a non-nil token: the adapter treats a nil native pointer as BAD_ARG when the native call
// runs, which keeps the "started but unusable" case observable instead of panicking.
func sessionTokenOf(ptr unsafe.Pointer) nativeSession {
	return &cSession{ptr: ptr}
}

// frameFromNative maps one pulled sck_pixel_frame onto a nativeFrame. copyBytes is the native byte
// copy (C.GoBytes in production); tests pass a plain copy so the length/decision branches run
// without a live stream.
func frameFromNative(data unsafe.Pointer, length int, width, height, stride, status int,
	copyBytes func(unsafe.Pointer, int) []byte) nativeFrame {
	nf := nativeFrame{width: width, height: height, stride: stride, status: status}
	if length > 0 && copyBytes != nil {
		nf.data = copyBytes(data, length)
	}
	return nf
}
