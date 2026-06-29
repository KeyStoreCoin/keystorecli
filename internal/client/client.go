package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"keystore_cli/internal/config"
)

type Client struct {
	cfg   *config.Config
	http  *http.Client
	Debug bool
}

func New(cfg *config.Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) setAuth(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	if c.cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	}
	if c.cfg.APIKey != "" {
		req.Header.Set("X-Api-Key", c.cfg.APIKey)
	}
}

func (c *Client) debugLog(format string, args ...any) {
	if c.Debug {
		fmt.Fprintf(os.Stderr, "[DEBUG] "+format+"\n", args...)
	}
}

func (c *Client) do(req *http.Request) ([]byte, error) {
	c.setAuth(req)

	c.debugLog("→ %s %s", req.Method, req.URL.String())
	if c.Debug {
		for k, v := range req.Header {
			if k == "X-Api-Key" || k == "Authorization" {
				c.debugLog("  Header: %s: %s...%s", k, v[0][:6], v[0][len(v[0])-4:])
			} else {
				c.debugLog("  Header: %s: %s", k, strings.Join(v, ", "))
			}
		}
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	elapsed := time.Since(start)

	if err != nil {
		c.debugLog("✗ ERROR after %dms: %v", elapsed.Milliseconds(), err)
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.debugLog("✗ READ ERROR after %dms: %v", elapsed.Milliseconds(), err)
		return nil, err
	}

	c.debugLog("← %d %s (%dms, %d bytes)", resp.StatusCode, resp.Status, elapsed.Milliseconds(), len(data))

	if resp.StatusCode == 401 {
		errMsg := string(data)
		if strings.Contains(errMsg, "missing authorization") || strings.Contains(errMsg, "invalid or expired token") {
			if c.cfg.Token == "" {
				return data, fmt.Errorf("未登录，请先运行: keystore login")
			}
			return data, fmt.Errorf("Token 已过期，请重新运行: keystore login")
		}
		return data, fmt.Errorf("HTTP 401: %s", errMsg)
	}
	if resp.StatusCode >= 400 {
		return data, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

func (c *Client) request(method, path string, body any) ([]byte, error) {
	url := c.cfg.BaseURL + path

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		c.debugLog("  Body: %s", string(data))
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	return c.do(req)
}

func (c *Client) Get(path string) ([]byte, error) {
	return c.request("GET", path, nil)
}

func (c *Client) Post(path string, body any) ([]byte, error) {
	return c.request("POST", path, body)
}

func (c *Client) Put(path string, body any) ([]byte, error) {
	return c.request("PUT", path, body)
}

func (c *Client) Delete(path string) ([]byte, error) {
	return c.request("DELETE", path, nil)
}

func (c *Client) GetRaw(fullURL string, params map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	req.URL.RawQuery = q.Encode()
	return c.do(req)
}
