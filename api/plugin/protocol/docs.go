// Package protocol defines the wire protocol between gossip and external
// plugins.
//
// A plugin is a separate process that gossip starts and talks to over
// stdin/stdout. Messages are JSON-RPC 2.0 objects framed with LSP-style
// headers:
//
//	Content-Length: <n>\r\n
//	\r\n
//	<n bytes of JSON>
//
// The handshake mirrors the LSP model: gossip sends an `initialize`
// request, and the plugin answers with the lifecycle stages it hooks into
// (capability advertisement).
package protocol
