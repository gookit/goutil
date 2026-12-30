package httpreq

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gookit/goutil/netutil/httpctype"
)

// Resp alias of RespX
type Resp = RespX

// RespX wrap http.Response and add some useful methods.
type RespX struct {
	*http.Response
	// CostTime for a request-response
	CostTime int64
	// body data buffer
	bodyBuf *bytes.Buffer
	// error retained with the cached response bytes
	bodyErr error
}

// WrapResp wrap http.Response to RespX
func WrapResp(hr *http.Response, err error) (*RespX, error) {
	if err != nil {
		return nil, err
	}
	return &RespX{Response: hr}, nil
}

// NewResp instance
func NewResp(hr *http.Response) *RespX { return &RespX{Response: hr} }

// IsFail check status code is not equals to 200
func (r *RespX) IsFail() bool { return r.StatusCode != http.StatusOK }

// IsOk check status code is equals to 200
func (r *RespX) IsOk() bool { return r.StatusCode == http.StatusOK }

// IsSuccessful check status code is in 200-300
func (r *RespX) IsSuccessful() bool { return IsSuccessful(r.StatusCode) }

// IsEmptyBody reports whether the response is known to have an empty body.
func (r *RespX) IsEmptyBody() bool {
	if r.Request != nil && r.Request.Method == http.MethodHead {
		return true
	}
	return r.ContentLength == 0 || r.Body == http.NoBody
}

// ContentType get response content type
func (r *RespX) ContentType() string { return r.Header.Get(httpctype.Key) }

// String formats the response without consuming the cached body.
func (r *RespX) String() string {
	if r.Response == nil || r.Body == nil {
		return ResponseToString(r.Response)
	}

	// Grow as we read, even for a HEAD response with a large Content-Length.
	// Format any partial body and leave the read error cached for later callers.
	_ = r.readBody(0)
	resp := *r.Response
	resp.Body = io.NopCloser(bytes.NewReader(r.bodyBuf.Bytes()))
	return ResponseToString(&resp)
}

//
// ------------------------ read body ------------------------
//

// ReadBody read body to buffer. allow reading body multiple times.
//
// NOTE: will close the response.Body
func (r *RespX) ReadBody() error {
	return r.readBody(r.ContentLength)
}

func (r *RespX) readBody(size int64) error {
	if r.bodyBuf != nil {
		return r.bodyErr
	}

	// prof: assign memory before read
	if size < bytes.MinRead {
		size = bytes.MinRead
	}
	r.bodyBuf = bytes.NewBuffer(make([]byte, 0, size))

	// NOTICE: must close resp body.
	defer r.SafeCloseBody()
	_, r.bodyErr = r.bodyBuf.ReadFrom(r.Body)
	return r.bodyErr
}

// BodyBuffer read body to buffer. NOTE: will close the response.Body
func (r *RespX) BodyBuffer() *bytes.Buffer {
	if err := r.ReadBody(); err != nil {
		panic(err)
	}
	return r.bodyBuf
}

// BodyString get body as string.
func (r *RespX) BodyString() string { return r.BodyBuffer().String() }

// BindJSONOnOk body data on response status is in 200-300.
// If ptr is nil, will do nothing.
func (r *RespX) BindJSONOnOk(ptr any) error { return r.bindJSON(ptr, true) }

// BindJSON body data to a ptr, will don't check status code.
// If ptr is nil, will do nothing.
func (r *RespX) BindJSON(ptr any) error { return r.bindJSON(ptr, false) }

func (r *RespX) bindJSON(ptr any, checkStatus bool) error {
	if checkStatus && !r.IsSuccessful() {
		return errors.New("response status is not equals to 200")
	}

	if err := r.ReadBody(); err != nil {
		return err
	}

	if ptr == nil {
		return nil
	}
	return json.NewDecoder(bytes.NewReader(r.bodyBuf.Bytes())).Decode(ptr)
}

// CloseBuffer close body buffer
func (r *RespX) CloseBuffer() {
	if r.bodyBuf != nil {
		r.bodyBuf.Reset()
		r.bodyBuf = nil
		r.bodyErr = nil
	}
}

// CloseBody close resp body
func (r *RespX) CloseBody() error { return r.Body.Close() }

// SafeCloseBody close resp body, ignore error
func (r *RespX) SafeCloseBody() {
	if r.Body != nil {
		_ = r.Body.Close()
	}
}
