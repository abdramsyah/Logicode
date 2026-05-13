package middleware

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/bytes"
	"io"
	"sync"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
)

type (
	limitedReader struct {
		limit   int64
		reader  io.ReadCloser
		read    int64
		context echo.Context
	}
)

// BodyLimit returns a BodyLimit middleware.
//
// BodyLimit middleware sets the maximum allowed size for a request body, if the
// size exceeds the configured limit, it sends "413 - Request Entity Too Large"
// response. The BodyLimit is determined based on both `Content-Length` request
// header and actual content read, which makes it super secure.
// Limit can be specified as `4x` or `4xB`, where x is one of the multiple from K, M,
// G, T or P.
func BodyLimit(limit string) echo.MiddlewareFunc {
	limitInt, err := bytes.Parse(limit)
	if err != nil {
		panic(fmt.Errorf("echo: invalid body-limit=%s", limit))
	}
	pool := limitedReaderPool(limitInt)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			// Based on content length
			if req.ContentLength > limitInt {
				data := dto.FailedHttpResponse(util.ErrRequestTooLarge(limit), nil)
				return c.JSON(data.HttpStatus, data)
			}

			// Based on content read
			r := pool.Get().(*limitedReader)
			r.Reset(req.Body, c)
			defer pool.Put(r)
			req.Body = r

			return next(c)
		}
	}
}

func (r *limitedReader) Read(b []byte) (n int, err error) {
	n, err = r.reader.Read(b)
	r.read += int64(n)
	if r.read > r.limit {
		return n, echo.ErrStatusRequestEntityTooLarge
	}
	return
}

func (r *limitedReader) Close() error {
	return r.reader.Close()
}

func (r *limitedReader) Reset(reader io.ReadCloser, context echo.Context) {
	r.reader = reader
	r.context = context
	r.read = 0
}

func limitedReaderPool(limit int64) sync.Pool {
	return sync.Pool{
		New: func() interface{} {
			return &limitedReader{
				limit: limit,
			}
		},
	}
}
