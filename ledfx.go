package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	BaseURL string
	http    *http.Client
}

type Scene struct {
	ID   string
	Name string
}

func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		http: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *Client) ListScenes() ([]Scene, error) {
	resp, err := c.http.Get(c.BaseURL + "/api/scenes")
	if err != nil {
		return nil, fmt.Errorf("failed to get scenes: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	// LedFx returns {"scenes": {"id1": {...}, "id2": {...}}}
	var result struct {
		Scenes map[string]struct {
			Name string `json:"name"`
		} `json:"scenes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode scenes: %w", err)
	}

	scenes := make([]Scene, 0, len(result.Scenes))
	for id, data := range result.Scenes {
		scenes = append(scenes, Scene{
			ID:   id,
			Name: data.Name,
		})
	}
	return scenes, nil
}

func (c *Client) ActivateScene(id string) error {
	body, err := json.Marshal(map[string]string{"id": id, "action": "activate"})
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, c.BaseURL+"/api/scenes", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("failed to activate scene: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return nil
}
