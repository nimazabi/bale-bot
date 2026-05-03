package httpclient

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) Do(method string, path string, body interface{}, headers map[string]string) (*http.Response, error) {

	var reqBody *bytes.Buffer

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonBody)
	} else {
		reqBody = &bytes.Buffer{}
	}

	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, err
	}

	// Content type
	req.Header.Set("Content-Type", "application/json")

	// 🔥 ADD THIS: PayloadCMS Auth header
	req.Header.Set("Authorization", "integrations API-Key "+c.apiKey)

	// Optional extra headers (not overriding Authorization)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return c.client.Do(req)
}
