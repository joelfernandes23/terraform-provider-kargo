package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	servicePath = "/v1beta1"

	envAPIURL                = "KARGO_API_URL"
	envBearerToken           = "KARGO_BEARER_TOKEN" //nolint:gosec // env var name, not a credential
	envAdminPassword         = "KARGO_ADMIN_PASSWORD"
	envInsecureSkipTLSVerify = "KARGO_INSECURE_SKIP_TLS_VERIFY"

	defaultTimeout = 30 * time.Second
)

type Config struct {
	APIURL                string
	BearerToken           string
	AdminPassword         string
	InsecureSkipTLSVerify bool
	Timeout               time.Duration
}

// KargoClient defines the Kargo API operations available to Terraform resources.
type KargoClient interface {
	GetPromotionTask(ctx context.Context, project, name string) (*PromotionTask, error)
	CreatePromotionTask(ctx context.Context, project, name string, spec json.RawMessage) error
	UpdatePromotionTask(ctx context.Context, project, name string, spec json.RawMessage) error
	DeletePromotionTask(ctx context.Context, project, name string) error
	CreateProject(ctx context.Context, name string) (*Project, error)
	GetProject(ctx context.Context, name string) (*Project, error)
	DeleteProject(ctx context.Context, name string) error
	CreateWarehouse(ctx context.Context, project, name string, spec WarehouseSpec) (*Warehouse, error)
	GetWarehouse(ctx context.Context, project, name string) (*Warehouse, error)
	ListWarehouseFreight(ctx context.Context, project, warehouse string) ([]Freight, error)
	UpdateWarehouse(ctx context.Context, project, name string, spec WarehouseSpec) (*Warehouse, error)
	DeleteWarehouse(ctx context.Context, project, name string) error
	CreateStage(ctx context.Context, project, name string, spec StageSpec) (*Stage, error)
	GetStage(ctx context.Context, project, name string) (*Stage, error)
	UpdateStage(ctx context.Context, project, name string, spec StageSpec) (*Stage, error)
	DeleteStage(ctx context.Context, project, name string) error
	CreateProjectConfig(ctx context.Context, project string, spec ProjectConfigSpec) (*ProjectConfig, error)
	GetProjectConfig(ctx context.Context, project string) (*ProjectConfig, error)
	UpdateProjectConfig(ctx context.Context, project string, spec ProjectConfigSpec) (*ProjectConfig, error)
	DeleteProjectConfig(ctx context.Context, project string) error
}

var _ KargoClient = (*Client)(nil)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

func (c *Config) resolveEnvDefaults() {
	if c.APIURL == "" {
		c.APIURL = os.Getenv(envAPIURL)
	}
	if c.BearerToken == "" {
		c.BearerToken = os.Getenv(envBearerToken)
	}
	if c.AdminPassword == "" {
		c.AdminPassword = os.Getenv(envAdminPassword)
	}
	if !c.InsecureSkipTLSVerify {
		c.InsecureSkipTLSVerify = strings.EqualFold(os.Getenv(envInsecureSkipTLSVerify), "true")
	}
}

func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	cfg.resolveEnvDefaults()

	if cfg.APIURL == "" {
		return nil, fmt.Errorf("api_url is required (set via provider config or %s)", envAPIURL)
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}

	httpClient := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: cfg.InsecureSkipTLSVerify, //nolint:gosec // user-configured for self-signed certs in dev
			},
		},
	}

	c := &Client{
		baseURL:    strings.TrimRight(cfg.APIURL, "/"),
		httpClient: httpClient,
	}

	switch {
	case cfg.BearerToken != "":
		c.token = cfg.BearerToken
	case cfg.AdminPassword != "":
		token, err := c.adminLogin(ctx, cfg.AdminPassword)
		if err != nil {
			return nil, fmt.Errorf("admin login failed: %w", err)
		}
		c.token = token
	default:
		return nil, fmt.Errorf(
			"authentication required: set bearer_token or admin_password (via provider config or %s / %s)",
			envBearerToken, envAdminPassword,
		)
	}

	return c, nil
}

type adminLoginResponse struct {
	IDToken string `json:"idToken"`
}

func (c *Client) adminLogin(ctx context.Context, password string) (string, error) {
	var login adminLoginResponse
	if err := c.request(ctx, http.MethodPost, "/login", nil, password, &login); err != nil {
		return "", err
	}
	if login.IDToken == "" {
		return "", fmt.Errorf("login response contained no token")
	}
	return login.IDToken, nil
}

func projectPath(project string) string { return "/projects/" + url.PathEscape(project) }

func (c *Client) request(ctx context.Context, method, path string, body []byte, token string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+servicePath+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "text/plain")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var detail struct {
			Message string `json:"message"`
			Error   string `json:"error"`
		}
		_ = json.Unmarshal(raw, &detail)
		message := detail.Message
		if message == "" {
			message = detail.Error
		}
		if message == "" {
			message = strings.TrimSpace(string(raw))
		}
		return &APIError{HTTPStatus: resp.StatusCode, Method: method + " " + path, Code: errorCode(method, resp.StatusCode), Message: message}
	}
	if dest != nil {
		if err := json.Unmarshal(raw, dest); err != nil {
			return fmt.Errorf("decoding response for %s %s: %w", method, path, err)
		}
	}
	return nil
}

// writeManifest decodes the object Kargo stored into out when out is not nil.
// Kargo answers GET requests from a cache, so a GET sent right after a write
// can return 404 or the previous object.
func (c *Client) writeManifest(ctx context.Context, method string, manifest []byte, out any) error {
	var result resourceResultResponse
	if err := c.request(ctx, method, "/resources", manifest, c.token, &result); err != nil {
		return err
	}
	if err := checkResourceResult(result); err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	// A PUT creates the object when it does not exist.
	stored := result.Results[0].UpdatedResourceManifest
	if len(stored) == 0 || string(stored) == "null" {
		stored = result.Results[0].CreatedResourceManifest
	}
	if len(stored) == 0 || string(stored) == "null" {
		return errors.New("no resource manifest returned")
	}
	if err := json.Unmarshal(stored, out); err != nil {
		return fmt.Errorf("decoding resource manifest: %w", err)
	}
	return nil
}
