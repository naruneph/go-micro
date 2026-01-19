package events

// Exchange names
const (
	ExchangeEvents = "events"
	ExchangeDLX    = "events.dlx"
)

// Queue names
const (
	QueueLogsAll           = "logs.all"
	QueueMailNotifications = "mail.notifications"
	QueueDLQ               = "events.dlq"
)

// Routing keys - format: <service>.<entity>.<action>
const (
	// Auth service routes
	RouteAuthUserRegistered    = "auth.user.registered"
	RouteAuthUserAuthenticated = "auth.user.authenticated"
	RouteAuthUserUpdated       = "auth.user.updated"
	RouteAuthUserDeleted       = "auth.user.deleted"

	// Gateway service routes
	RouteGatewayLogCreated     = "gateway.log.created"
	RouteGatewayEmailRequested = "gateway.email.requested"
	RouteGatewayAuthForwarded  = "gateway.auth.forwarded"
	RouteGatewayEmailQueued    = "gateway.email.queued"
	RouteGatewayServiceError   = "gateway.service.error"

	// Mail service routes
	RouteMailEmailSent   = "mail.email.sent"
	RouteMailEmailFailed = "mail.email.failed"
)

// Binding patterns for topic exchange
const (
	BindingAll            = "#"
	BindingAuthUser       = "auth.user.*"
	BindingEmailRequested = "*.email.requested"
	BindingMailEmail      = "mail.email.*"
)
