package snowlog

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

type Logger struct {
	*log.Logger
	name string
}

func NewLogger(name string) *Logger {
	l := &Logger{
		log.Default(),
		name,
	}

	l.SetFlags(log.LstdFlags | log.Lmsgprefix)
	pid := strconv.Itoa(os.Getpid())

	prefix := fmt.Sprintf(" \x1B[1;38;5;118mPID %-6s\x1B[0m \x1B[1;38;5;200m[%s]\x1B[0m: ", pid, name)
	l.SetPrefix(prefix)

	return l
}
