package protocol

// ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
// ┃                       INITIALIZE                        ┃
// ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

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
// the initialization the plugin is allowed to send notification `console/log` and `telemetry/event` to the host.
//
// The `initialize` request may only be sent once.
const MethodInitialize string = "initialize"

// InitializeParams contains the parameters for the initialize request.
type InitializeParams struct {
	// ProcessID is the process id of the host process that started the plugin.
	// It should be used by the plugin to detect if the parent process has exited and if so, exit itself.
	ProcessID *int `json:"processId,omitempty"`
	// HostInfo contains information about the client (host) that started the plugin.
	HostInfo *HostInfo `json:"hostInfo,omitempty"`
	// WorkspacePath is the root of the workspace that goship is executed in.
	WorkspacePath string `json:"workspacePath,omitempty"`
	// Project is the name of the project that goship is building.
	Project string `json:"project,omitempty"`
	// Config contains the configuration values for this plugin from the global configuration.
	Config any `json:"config,omitempty"`
	// Verbose indicates that the host is running in verbose mode.
	// If omitted, the plugin should assume verbose mode is disabled.
	Verbose bool `json:"verbose,omitempty"`
}

// HostInfo contains information about the host that started the plugin.
type HostInfo struct {
	// Name is the name of the client (host) that started the plugin.
	Name string `json:"name"`
	// Version is the version of the client (host) that started the plugin.
	Version *string `json:"version"`
}

// InitializeResult contains the result of the initialize request.
type InitializeResult struct {
	// PluginInfo contains information about the plugin.
	PluginInfo *PluginInfo `json:"pluginInfo,omitempty"`
	// Capabilities contains the capabilities the plugin provides.
	Capabilities PluginCapabilities `json:"capabilities"`
}

// PluginCapabilities describes the capabilities the plugin provides to the host.
type PluginCapabilities struct {
	// VersionProvider indicates wether the plugin can collect version and version control information from the workspace.
	VersionProvider *VersionProvider `json:"versionProvider,omitempty"`
	// BuildProvider indicates wether the plugin can provide capabilities to compile source code into binary artifacts.
	BuildProvider bool `json:"buildProvider,omitempty"`
}

// PluginInfo contains the name and version of the plugin.
type PluginInfo struct {
	// Name is the name of the plugin.
	Name string `json:"name"`
	// Version is the version of the plugin.
	Version string `json:"version"`
}

// ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
// ┃                        SHUTDOWN                         ┃
// ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

// MethodShutdown is the method name for the shutdown request.
//
// The `shutdown` request is sent from the host to the plugin.
// It asks the plugin to shutdown, but not exit (otherwise the response might not be delivered).
//
// There is a separate `exit` notification that is sent after the shutdown request to actually exit the plugin process.
// The host must not send any requests or notifications other than `exit` to plugins to which it has sent a `shutdown`
// request. The host should also wait with sending the `exit` notification until it has received a response from the
// plugin to the `shutdown` request.
//
// If a plugin receives requests after a `shutdown` request those requests should error with `InvalidRequest`.
const MethodShutdown string = "shutdown"

// ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
// ┃                          EXIT                           ┃
// ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

// MethodExit is the method name for the exit notification.
//
// The `exit` notification is sent from the host to the plugin in order to ask it to exit its process.
const MethodExit string = "exit"

// ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
// ┃                           LOG                            ┃
// ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

// MethodLog is the method name for the log notification.
//
// The `log` notification is sent from the plugin to the host to forward log output to the host's logging.
// It may be sent before the `initialize` response has been received and the host must not block on it.
const MethodLog string = "console/log"

// LogLevel represents the severity level of a [MethodLog] notification.
type LogLevel string

// Known log levels.
const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// LogParams contains the parameters for the log notification.
type LogParams struct {
	// Level is the severity of the log message.
	// If omitted, the host should assume the info level.
	Level LogLevel `json:"level,omitempty"`
	// Message is the human-readable log message.
	Message string `json:"message"`
	// Attrs contains structured attributes to attach to the log entry.
	Attrs map[string]any `json:"attrs,omitempty"`
}
