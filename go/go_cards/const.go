package main

import "fmt"

const HOST string = "localhost"

const (
	sunday = iota + 1
	monday
	tuesday
	wednesday
	thursday
	friday
	saturday
)

type LogLevel int

const (
	LogLevelTrace LogLevel = iota
	LogLevelDebug
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

var levelName = []string{
	"TRACE",
	"DEBUG",
	"INFO",
	"WARN",
	"ERROR",
}

func (l LogLevel) String() string {

	if l < LogLevelTrace || l > LogLevelError {
		return "UNKNOWN"
	}
	return levelName[l]
}

func printLogName(level LogLevel) {
	fmt.Printf("Log Level: %d %s\n", level, level.String())
}
