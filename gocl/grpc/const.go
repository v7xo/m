package grpc

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/ioext"
)

const (
	ServerConfFlenvSelfFlagPrefix = "grpc"
	ClientConfFlenvSelfFlagPrefix = "grpc-client"

	DefaultConnectToHost             = "127.0.0.1"
	DefaultListenHost                = "0.0.0.0"
	DefaultListenPort                = 8081
	DefaultMaxRecvMsgSize            = ioext.DefaultBufSize
	DefaultNoAccessLog               = false
	DefaultNoBodyInAccessLog         = false
	DefaultNoMetrics                 = false
	DefaultPreventErrDetailedMessage = true

	GRPCAPICallStyle = "grpc"
	StreamCallType   = "stream"
	UnaryCallType    = "unary"
)

type LogVerbosityLevel int // 1-99

const MaxLogVerbosityLevel = LogVerbosityLevel(99)

type LogSeverityLevel string // info, warning, error

const (
	InfoLogSeverityLevel    = LogSeverityLevel("info")
	WarningLogSeverityLevel = LogSeverityLevel("warning")
	ErrorLogSeverityLevel   = LogSeverityLevel("error")
)
