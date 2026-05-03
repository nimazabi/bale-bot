package payloadcms

import (
	"encoding/json"
	"io"

	httpclient "github.com/nimazabi/bale-bot/internal/app/integrations/httpclient"
)

type Client struct {
	http *httpclient.Client
}

func NewClient(http *httpclient.Client) *Client {
	return &Client{
		http: http,
	}
}

type Post struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type GetPostsResponse struct {
	Docs []Post `json:"docs"`
}

func (c *Client) GetIntegrations() ([]map[string]interface{}, error) {
	resp, err := c.http.Do(
		"GET",
		"/api/integrations",
		nil,
		nil,
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Docs []map[string]interface{} `json:"docs"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Docs, nil
}

func (c *Client) GetMedia() ([]Media, error) {

	resp, err := c.http.Do(
		"GET",
		"/api/media",
		nil,
		nil,
	)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var result struct {
		Docs []Media `json:"docs"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Docs, nil
}

func (c *Client) GetPosts() ([]Post, error) {

	resp, err := c.http.Do(
		"GET",
		"/api/posts",
		nil,
		nil,
	)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result GetPostsResponse

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result.Docs, nil
}
