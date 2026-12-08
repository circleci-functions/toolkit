package sdk

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrOutputsUnavailable is returned by SetOutput when the step running the
// function can't set outputs. No later step can read the output, so a function
// usually carries on without it.
var ErrOutputsUnavailable = errors.New("sdk: this step cannot set outputs")

type setOutputRequest struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// SetOutput sets the output called name, for later steps in the job to read.
// The function declares its outputs in function.yaml, and value must be the
// Go type of the declared type: a string, bool, int or []string (a list).
// Setting a name again replaces its value.
//
// It returns ErrNoServer if the function isn't running inside a CircleCI job,
// and ErrOutputsUnavailable if it is but the step can't set outputs.
func (c *Client) SetOutput(ctx context.Context, name string, value any) error {
	switch v := value.(type) {
	case string, bool, int:
	case []string:
		if v == nil {
			value = []string{}
		}
	default:
		return fmt.Errorf("sdk: output %q is a %T, must be a string, bool, int or []string", name, value)
	}
	_, err := c.do(ctx, "/step/output/set", setOutputRequest{Name: name, Value: value})
	if outputsUnavailable(err) {
		return ErrOutputsUnavailable
	}
	return err
}

// outputsUnavailable reports whether the job refused an output because the
// step can't set any. The job says so only in the message.
func outputsUnavailable(err error) bool {
	var se *ServerError
	return errors.As(err, &se) && strings.Contains(se.Msg, "this step cannot set outputs")
}
