// Package omnidesk implements a framework-free client for the OmniDesk REST API.
package omnidesk

// Config is the client's own configuration. config.Module maps it from the
// application config; consumers resolve the values once when building a client.
type Config struct {
	Domain     string
	StaffEmail string
	APIKey     string
}
