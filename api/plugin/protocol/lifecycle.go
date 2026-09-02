package protocol

// MethodInitialize is the method name for the initialize request.
//
// The initialize request is sent as the first request from the host to the plugin.
// If the plugin receives a request or notification before the initialize request, it should act as follows:
// - For a request the response should be an error with code -32002.
// - Notifications should be dropped, except for the exit notification which must be handled normally.
//
// Until the plugin has responded to the initialize request with an InitializeResult, the host must not send any
// additional requests or notifications to the plugin. In addition the plugin is not allowed to send any requests
// or notifications to the host until it has responded with an InitializeResult, with the exception that during
// the initialization the plugin is allowed to send notification `console/showMessage`, `console/logMessage` and
// `telemetry/event` to the host.
//
// The `initialize` request may only be sent once.
const MethodInitialize string = "initialize"

type InitializeParams struct {
	// ProcessID is the process id of the host process that started the plugin.
	// Is should used by the plugin to detect if the parent process has exited and if so, exit itself.
	ProcessID *int `json:"processId,omitempty"`
	// HostInfo contains information about the client (host) that started the plugin.
	HostInfo *ClientInfo `json:"hostInfo,omitempty"`
	// WorkspacePath is the root of the workspace that gossip is executed in.
	WorkspacePath string `json:"workspacePath,omitempty"`
	// Config contains the configuration values for this plugin from the global configuration.
	Config any `json:"config,omitempty"`
	// Trace contains the initial trace setting.
	// If omitted, the plugin should assume that tracing is disabled.
	Trace *TraceValue `json:"trace,omitempty"`
}

type ClientInfo struct {
	// Name is the name of the client (host) that started the plugin.
	Name string `json:"name"`
	// Version is the version of the client (host) that started the plugin.
	Version *string `json:"version"`
}

type InitializeResult struct {
	// Capabilities contains the capabilities the plugin provides.
	Capabilities PluginCapabilities `json:"capabilities"`
	// PluginInfo contains information about the plugin.
	PluginInfo *PluginInfo `json:"pluginInfo,omitempty"`
}

type PluginCapabilities struct {
	// BuildProvider indicates that the plugin can provide capabilities to compile source code into binary artifacts.
	BuildProvider bool `json:"buildProvider,omitempty"`
}

type PluginInfo struct {
	// Name is the name of the plugin.
	Name string `json:"name"`
	// Version is the version of the plugin.
	Version *string `json:"version"`
}
