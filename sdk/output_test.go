package sdk

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"gotest.tools/v3/assert"

	"github.com/circleci-functions/toolkit/sdk/internal/testing/fakepluginserver"
)

func TestSetOutput_Success(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "string", value: "sha256:abc", want: `{"name":"out","value":"sha256:abc"}`},
		{name: "bool", value: true, want: `{"name":"out","value":true}`},
		{name: "int", value: 3, want: `{"name":"out","value":3}`},
		{name: "list", value: []string{"api:1.2.3", "api:latest"}, want: `{"name":"out","value":["api:1.2.3","api:latest"]}`},
		{name: "nil list is sent as an empty list", value: []string(nil), want: `{"name":"out","value":[]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			srv := fakepluginserver.New(t)
			srv.SetOutput(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var err error
				body, err = io.ReadAll(r.Body)
				assert.NilError(t, err)
				w.WriteHeader(http.StatusOK)
			}))
			client := newWithSocketPath(fakepluginserver.SocketPath(srv.Dir))

			err := client.SetOutput(context.Background(), "out", tt.value)
			assert.NilError(t, err)
			assert.Equal(t, string(body), tt.want)
		})
	}
}

func TestSetOutput_RejectsUnsupportedType(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{name: "nil", value: nil},
		{name: "float", value: 1.5},
		{name: "int64", value: int64(1)},
		{name: "list of ints", value: []int{1}},
		{name: "list of any", value: []any{"a"}},
		{name: "map", value: map[string]string{"a": "b"}},
		{name: "pointer to string", value: new(string)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := fakepluginserver.New(t)
			srv.SetOutput(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Error("an unsupported value must not be sent")
			}))
			client := newWithSocketPath(fakepluginserver.SocketPath(srv.Dir))

			err := client.SetOutput(context.Background(), "out", tt.value)
			assert.ErrorContains(t, err, `output "out" is a`)
			assert.ErrorContains(t, err, "must be a string, bool, int or []string")
		})
	}
}

func TestSetOutput_ServerError(t *testing.T) {
	tests := []struct {
		name   string
		status int
		msg    string
	}{
		{name: "refused", status: http.StatusBadRequest, msg: "'digset' is not an output of aws-ecr@v1.0.0"},
		{name: "secret could not be masked", status: http.StatusInternalServerError, msg: "could not mask a secret output 'token': boom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := fakepluginserver.New(t)
			srv.SetOutput(fakepluginserver.JSONHandler(t, tt.status, map[string]string{"error": tt.msg}))
			client := newWithSocketPath(fakepluginserver.SocketPath(srv.Dir))

			err := client.SetOutput(context.Background(), "out", "sha256:abc")

			var svrErr *ServerError
			assert.Assert(t, errors.As(err, &svrErr))
			assert.Equal(t, svrErr.Msg, tt.msg)
		})
	}
}

func TestSetOutput_ServerErrorWithoutJSON(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		msg     string
	}{
		{
			name:    "no body",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
			msg:     "500 Internal Server Error",
		},
		{
			name:    "plain text body",
			handler: http.NotFound,
			msg:     "404 Not Found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := fakepluginserver.New(t)
			srv.SetOutput(tt.handler)
			client := newWithSocketPath(fakepluginserver.SocketPath(srv.Dir))

			err := client.SetOutput(context.Background(), "out", "sha256:abc")

			var svrErr *ServerError
			assert.Assert(t, errors.As(err, &svrErr), "got %v", err)
			assert.Equal(t, svrErr.Msg, tt.msg)
		})
	}
}

func TestSetOutput_SuccessWithInvalidBody(t *testing.T) {
	srv := fakepluginserver.New(t)
	srv.SetOutput(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	client := newWithSocketPath(fakepluginserver.SocketPath(srv.Dir))

	err := client.SetOutput(context.Background(), "out", "sha256:abc")
	assert.ErrorContains(t, err, "sdk: decode response")
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := fakepluginserver.New(t)
	srv.SetOutput(fakepluginserver.JSONHandler(t, http.StatusBadRequest, map[string]string{"error": "this step cannot set outputs"}))
	client := newWithSocketPath(fakepluginserver.SocketPath(srv.Dir))

	err := client.SetOutput(context.Background(), "out", "sha256:abc")
	assert.Assert(t, errors.Is(err, ErrOutputsUnavailable), "got %v", err)
}

func TestSetOutput_NoServer(t *testing.T) {
	client := newWithSocketPath(fakepluginserver.SocketPath(fakepluginserver.Dir(t)))

	err := client.SetOutput(context.Background(), "out", "value")
	assert.Assert(t, errors.Is(err, ErrNoServer))
}
