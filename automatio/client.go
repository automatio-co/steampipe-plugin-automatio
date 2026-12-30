package automatio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

const (
	baseURL = "https://automatio.ai/api/v1"
	keysURL = "https://automatio.ai/integrations?tab=api-keys"

	// Tries of one call after the first, and the longest wait between two of them.
	retries     = 3
	longestWait = 30 * time.Second
)

// apiError is an answer other than success. The API's message says what to do about it.
type apiError struct {
	Status  int
	Message string
	wait    time.Duration // what the API asked for with Retry-After
}

func (e *apiError) Error() string {
	return fmt.Sprintf("%s (HTTP %d)", e.Message, e.Status)
}

type client struct {
	base  string
	key   string
	http  *http.Client
	pause time.Duration // before the first repeat, doubled each time
}

func connect(d *plugin.QueryData) (*client, error) {
	key := os.Getenv("AUTOMATIO_API_KEY")
	if config := getConfig(d.Connection); config.APIKey != nil {
		key = *config.APIKey
	}
	if key == "" {
		return nil, errors.New("api_key must be set in ~/.steampipe/config/automatio.spc or in the environment variable AUTOMATIO_API_KEY. Make a key at " + keysURL)
	}
	return &client{base: baseURL, key: key, http: &http.Client{Timeout: 2 * time.Minute}, pause: time.Second}, nil
}

// call sends a request and tries it again when the API asks to wait or is out for a moment.
// The plugin's own retry of the SDK stays off, so one query never multiplies the tries.
func (c *client) call(ctx context.Context, method, path string, body, out interface{}) error {
	for try := 0; ; try++ {
		err := c.send(ctx, method, path, body, out)
		var refused *apiError
		if try == retries || !errors.As(err, &refused) || !refused.passes() {
			return err
		}
		wait := refused.wait
		if wait == 0 {
			wait = c.pause << try
		}
		if wait > longestWait {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

// passes says whether the same call may work a moment later.
func (e *apiError) passes() bool {
	switch e.Status {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func (c *client) send(ctx context.Context, method, path string, body, out interface{}) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+c.key)
	request.Header.Set("User-Agent", "steampipe-plugin-automatio")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode >= 300 {
		seconds, _ := strconv.Atoi(response.Header.Get("Retry-After"))
		return &apiError{Status: response.StatusCode, Message: message(raw), wait: time.Duration(seconds) * time.Second}
	}
	return json.Unmarshal(raw, out)
}

// message finds the text of an error, which is a string or an object with a message.
func message(raw []byte) string {
	var answer struct {
		Error json.RawMessage `json:"error"`
	}
	var text string
	var object struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &answer) == nil {
		if json.Unmarshal(answer.Error, &text) == nil && text != "" {
			return text
		}
		if json.Unmarshal(answer.Error, &object) == nil && object.Message != "" {
			return object.Message
		}
	}
	return "the call was refused"
}
