package jsonhttp

import (
	"encoding/json"
	"fmt"
	"strings"

	echo "github.com/labstack/echo/v4"
	"github.com/pkg/errors"
)

type Context struct {
	echo.Context

	Reply *Reply
}

func NewContext(echoContext echo.Context) *Context {
	return &Context{echoContext, nil}
}

func (c *Context) JSON(code int, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return errors.WithStack(err)
	}

	c.Reply = NewReply(code, data)

	response := c.Response()
	response.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
	response.WriteHeader(code)

	n, err := response.Write(data)
	if err != nil {
		if c.Request() == nil || c.Request().URL == nil {
			return errors.WithStack(err)
		}
		var fragments []string

		fragments = append(fragments, fmt.Sprintf("Method: %q", c.Request().Method))
		fragments = append(fragments, fmt.Sprintf("URL: %q", c.Request().URL.String()))
		fragments = append(fragments, fmt.Sprintf("Data Len: %d", len(data)))
		fragments = append(fragments, fmt.Sprintf("Data Written: %d", n))

		var headers []string
		for k, v := range c.Request().Header {
			headers = append(headers, fmt.Sprintf("%s:%s", k, strings.Join(v, ",")))
		}

		fragments = append(fragments, strings.Join(headers, ","))

		return errors.WithStack(errors.Wrap(err, strings.Join(fragments, ", ")))
	}

	return nil
}

func (c *Context) String(code int, s string) error {
	return c.Blob(code, echo.MIMETextPlainCharsetUTF8, []byte(s))
}

func (c *Context) Blob(code int, contentType string, b []byte) error {
	c.Reply = NewReply(code, b)

	return c.Context.Blob(code, contentType, b)
}
