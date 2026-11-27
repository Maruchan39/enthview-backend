package error

const (
	GroupGeneral  = 100
	GroupSignup   = 200
	GroupURL      = 300
	GroupOffer    = 400
	GroupOfferURL = 500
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

	MessageURLNotFound      = "url not found"
	MessageOfferURLNotFound = "offer url not found"
)
