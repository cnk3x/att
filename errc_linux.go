package main

import (
	"io"
	"syscall"
)

func eIsNil(err error) bool {
	return err == nil || err == syscall.EINTR || err == io.EOF || err == io.ErrUnexpectedEOF
}

var defPort = "/dev/ttyUSB2"
