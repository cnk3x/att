package main

import (
	"io"
	"syscall"
)

func eIsNil(err error) bool {
	return err == nil || err == syscall.ERROR_OPERATION_ABORTED || err == syscall.EINTR || err == io.EOF || err == io.ErrUnexpectedEOF
}

var defPort = "COM3"
