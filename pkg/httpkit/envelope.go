// Package httpkit provides shared HTTP response types used across the
// white-label backend. Imports only stdlib so it can be promoted to its own
// module if/when a second service reuses it.
package httpkit

// Response is the standard API response envelope: { message, data?, error? }.
type Response struct {
	Message string     `json:"message"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
}

// ErrorBody is the structured error payload inside the envelope.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// OK returns a success response carrying data.
func OK(data any) Response {
	return Response{Message: "success", Data: data}
}

// Err returns an error response. message is the short status line, code is a
// machine-readable identifier, detail is the human-readable explanation.
func Err(message, code, detail string) Response {
	return Response{Message: message, Error: &ErrorBody{Code: code, Message: detail}}
}