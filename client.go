package constantcontact

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/cenkalti/backoff/v5"
	"github.com/tekkamanendless/httperror"
	"github.com/tekkamanendless/restapiclient"
)

type Client struct {
	config     Config
	restClient restapiclient.Client
}

type Config struct {
	BaseURL        string
	AccessToken    string
	RefreshToken   string
	BackOffOptions []backoff.RetryOption
}

type Option func(*Config)

func WithAccessToken(accessToken string) Option {
	return func(c *Config) {
		c.AccessToken = accessToken
	}
}

func WithBackOffOptions(backOffOptions ...backoff.RetryOption) Option {
	return func(c *Config) {
		c.BackOffOptions = append(c.BackOffOptions, backOffOptions...)
	}
}

func WithBaseURL(baseURL string) Option {
	return func(c *Config) {
		c.BaseURL = baseURL
	}
}

func WithRefreshToken(refreshToken string) Option {
	return func(c *Config) {
		c.RefreshToken = refreshToken
	}
}

func NewClient(opts ...Option) *Client {
	config := Config{
		BaseURL: "https://api.cc.email",
	}
	for _, opt := range opts {
		opt(&config)
	}

	restClientOptions := []restapiclient.Option{
		restapiclient.OptionBaseURL(config.BaseURL),
		restapiclient.OptionHeader("Accept", "application/json"),
		restapiclient.OptionErrorHandler(func(response *http.Response) error {
			httpErr := httperror.ErrorFromStatus(response.StatusCode)

			body, err := io.ReadAll(response.Body)
			if err != nil {
				return nil // Use the original error.
			}

			var errs []error
			// Try the standard error output first.
			if len(errs) == 0 {
				func() {
					var errorOutput ErrorOutput
					err = json.Unmarshal(body, &errorOutput)
					if err != nil {
						return
					}
					for _, e := range errorOutput {
						errs = append(errs, fmt.Errorf("%s: %s", e.ErrorKey, e.ErrorMessage))
					}
				}()
			}
			// Try the auth error output next.
			if len(errs) == 0 {
				func() {
					var authError AuthError
					err = json.Unmarshal(body, &authError)
					if err != nil {
						return
					}
					errs = append(errs, fmt.Errorf("%s: %s", authError.Error, authError.ErrorDescription))
				}()
			}

			if len(errs) == 0 {
				return nil // Use the original error.
			}

			return fmt.Errorf("%w: %w", httpErr, errors.Join(errs...))
		}),
		restapiclient.OptionBackOffIsPermanentErrorFunction(restapiclient.DefaultBackOffIsPermanentErrorFunction),
		restapiclient.OptionBackOffOptions(config.BackOffOptions...),
	}
	if config.AccessToken != "" {
		restClientOptions = append(restClientOptions, restapiclient.OptionHeader("Authorization", "Bearer "+config.AccessToken))
	}

	return &Client{
		config:     config,
		restClient: restapiclient.New(restClientOptions...),
	}
}

// Do performs a REST API call to the Constant Contact API.
func (c *Client) Do(ctx context.Context, method string, targetURL string, input any, output any, options ...restapiclient.Option) error {
	return c.restClient.Do(ctx, method, targetURL, input, output, options...)
}
