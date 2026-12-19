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

var levelName = map[LogLevel]string{
	LogLevelTrace: "TRACE",
	LogLevelDebug: "DEBUG",
	LogLevelInfo:  "INFO",
	LogLevelWarn:  "WARN",
	LogLevelError: "ERROR",
}

func (l LogLevel) String() string {

	if name, ok := levelName[l]; ok {
		return name
	}
	return "UNKNOWN"
}

func printLogName(level LogLevel) {
	fmt.Printf("Log Level: %d %s\n", level, level.String())
}
