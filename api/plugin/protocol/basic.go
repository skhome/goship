package protocol

type TraceValue string

const (
	TraceValueOff     TraceValue = "off"
	TraceValueMessage TraceValue = "messages"
	TraceValueVerbose TraceValue = "verbose"
)
