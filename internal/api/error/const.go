package error

const (
	GroupGeneral = 100
	GroupUser    = 200
)

const (
	CodeBindError       = 100
	CodeValidationError = 101
	CodeNotFound        = 102
	CodeInternalError   = 103
	CodeEchoHTTPError   = 104
	CodeUnauthorized    = 105
	CodeRouteNotFound   = 106
)

const (
	MessageUnexpectedError = "an unexpected error has occurred"
	MessageValidationError = "validation error"

	MessageUserNotFound = "user not found"
)
