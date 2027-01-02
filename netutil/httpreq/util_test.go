package httpreq_test

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/netutil/httpctype"
	"github.com/gookit/goutil/netutil/httpreq"
	"github.com/gookit/goutil/x/assert"
)

func TestBuildBasicAuth(t *testing.T) {
	val := httpreq.BuildBasicAuth("inhere", "abcd&123")

	assert.Eq(t, "Basic aW5oZXJlOmFiY2QmMTIz", val)
	assert.Contains(t, val, "Basic ")
}

func TestBasicAuthConf_Value(t *testing.T) {
	bac := httpreq.BasicAuthConf{
		Username: "user",
		Password: "pass",
	}
	assert.Eq(t, "user:pass", bac.String())
	assert.Eq(t, "Basic dXNlcjpwYXNz", bac.Value())
	assert.True(t, bac.IsValid())
}

func TestIsRedirect(t *testing.T) {
	assert.True(t, httpreq.IsRedirect(http.StatusPermanentRedirect))
}

func TestAddHeaders(t *testing.T) {
	req, err := http.NewRequest("GET", "inhere.xyz", nil)
	assert.NoErr(t, err)

	httpreq.AddHeaders(req, http.Header{
		"key0": []string{"val0"},
	})
	assert.Eq(t, "val0", req.Header.Get("key0"))

	httpreq.AddHeaderMap(req, map[string]string{
		"key1": "val1",
	})
	assert.Eq(t, "val1", req.Header.Get("key1"))

	// IsValidMethod
	assert.NotEmpty(t, httpreq.ValidMethods)
	assert.True(t, httpreq.IsValidMethod("get"))
	assert.True(t, httpreq.IsValidMethod("GET"))
	assert.False(t, httpreq.IsValidMethod("get1"))
}

func TestHeaderToStringMap(t *testing.T) {
	assert.Nil(t, httpreq.HeaderToStringMap(nil))
	assert.Nil(t, httpreq.HeaderToStringMap(http.Header{}))

	want := map[string]string{"key": "value; more"}
	assert.Eq(t, want, httpreq.HeaderToStringMap(http.Header{
		"key": {"value", "more"},
	}))
}

func TestToQueryValues(t *testing.T) {
	vs := httpreq.ToQueryValues(map[string]string{"field1": "value1", "field2": "value2"})
	assert.StrContains(t, vs.Encode(), "field1=value1")

	vs = httpreq.ToQueryValues(map[string]any{"field1": 234, "field2": "value2"})
	assert.StrContains(t, vs.Encode(), "field1=234")
	assert.Eq(t, "field1=234&field2=value2", vs.Encode())
	assert.StrContains(t, "abc.com?field1=234&field2=value2", httpreq.AppendQueryToURLString("abc.com", vs))

	vs = httpreq.ToQueryValues(vs)
	assert.Eq(t, "field1=234&field2=value2", vs.Encode())

	vs = httpreq.MakeQuery(map[string][]string{
		"field1": {"234"},
		"field2": {"value2"},
	})
	assert.StrContains(t, vs.Encode(), "field1=234")

	reqURL, err := url.Parse("abc.dev")
	assert.NoErr(t, err)
	err = httpreq.AppendQueryToURL(reqURL, vs)
	assert.NoErr(t, err)
	assert.Eq(t, "field1=234&field2=value2", reqURL.RawQuery)
}

func TestQueryValues_anyMap(t *testing.T) {
	data := map[string]any{
		"num":  234,
		"flag": true,
		"text": "a b",
		"raw":  []byte("bin"),
		"ids":  []int{1, 2},
		"tags": []string{"x", "y"},
		"mix":  []any{"z", 3},
	}
	want := "flag=true&ids=1&ids=2&mix=z&mix=3&num=234&raw=bin&tags=x&tags=y&text=a+b"

	assert.Eq(t, want, httpreq.ToQueryValues(data).Encode())
	assert.Eq(t, want, httpreq.MergeURLValues(nil, data).Encode())
	// overwrite
	uv := httpreq.MergeURLValues(url.Values{"num": {"1"}}, map[string]any{"num": 2})
	assert.Eq(t, "num=2", uv.Encode())
}

func TestToRequestBody_anyMap(t *testing.T) {
	data := map[string]any{"name": "inhere", "age": 18, "ids": []int{1, 2}}

	opt := httpreq.NewOpt().FormBody(data)
	assert.Eq(t, httpctype.Form, opt.ContentType)
	bs, err := io.ReadAll(opt.Body)
	assert.NoErr(t, err)
	assert.Eq(t, "age=18&ids=1&ids=2&name=inhere", string(bs))

	// still encode to JSON on JSON content type
	bs, err = io.ReadAll(httpreq.ToRequestBody(data, httpctype.JSON))
	assert.NoErr(t, err)
	assert.Eq(t, `{"age":18,"ids":[1,2],"name":"inhere"}`, strings.TrimSpace(string(bs)))
}

func TestRequestToString(t *testing.T) {
	req, err := http.NewRequest("GET", "inhere.xyz", nil)
	assert.NoErr(t, err)

	httpreq.AddHeaders(req, http.Header{
		"custom-key0": []string{"val0"},
	})

	vs := httpreq.ToQueryValues(map[string]string{
		"field1": "value1", "field2": "value2",
	})

	req.Body = io.NopCloser(strings.NewReader(vs.Encode()))
	str := httpreq.RequestToString(req)
	dump.P(str)

	assert.StrContains(t, str, "GET inhere.xyz")
	assert.StrContains(t, str, "Custom-Key0: val0")
	assert.StrContains(t, str, "field1=value1")
}

func TestResponseToString(t *testing.T) {
	res := &http.Response{
		Status:        "200 OK",
		StatusCode:    200,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		ContentLength: 50,
		Header: http.Header{
			"Foo": []string{"Bar"},
		},
		Body: io.NopCloser(strings.NewReader("foo...bar")),
	}

	str := httpreq.ResponseToString(res)
	dump.P(str)

	assert.StrContains(t, str, "HTTP/1.1 200 OK")
	assert.StrContains(t, str, "Foo: Bar")
	assert.StrContains(t, str, "foo...bar")
}

func TestMergeURLValues(t *testing.T) {
	uv := url.Values{"key1": []string{"val1"}}
	uv = httpreq.MergeURLValues(uv, url.Values{"key2": []string{"val2"}}, map[string]string{"key3": "val3"}, map[string][]string{
		"key4": {"val4"},
	})

	assert.Eq(t, "val1", uv.Get("key1"))
	assert.Eq(t, "val2", uv.Get("key2"))
	assert.Eq(t, "val3", uv.Get("key3"))
	assert.Eq(t, "val4", uv.Get("key4"))

	uv = httpreq.MergeURLValues(nil, url.Values{"key2": []string{"val2"}})
	assert.Eq(t, "val2", uv.Get("key2"))
}

func TestParseAccept(t *testing.T) {
	// parseAccept
	ss := httpreq.ParseAccept("")
	assert.Len(t, ss, 0)

	ss = httpreq.ParseAccept(",")
	assert.Len(t, ss, 0)

	ss = httpreq.ParseAccept("application/json")
	assert.Len(t, ss, 1)
	assert.Eq(t, []string{"application/json"}, ss)
}
