package jsonhttp

type Reply struct {
	Code int
	Body []byte
}

func NewReply(code int, body []byte) *Reply {
	return &Reply{Code: code, Body: body}
}
