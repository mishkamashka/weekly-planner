// Package sheets writes to the "weekly check-ins" Google Sheet through its
// Apps Script Web App (see apps-script/Code.gs).
package sheets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/mishkamashka/weekly-planner/internal/week"
)

type Client struct {
	url   string
	token string
	http  *http.Client
}

func NewClient(url, token string) *Client {
	return &Client{url: url, token: token, http: &http.Client{Timeout: 30 * time.Second}}
}

type energyRequest struct {
	Type     string `json:"type"`
	Token    string `json:"token"`
	Week     string `json:"week"`
	Day      int    `json:"day"` // 0 = Monday
	Mental   string `json:"mental"`
	Physical string `json:"physical"`
}

// WriteEnergy colors the cells for the given date. Writing a date again
// overwrites it.
func (c *Client) WriteEnergy(ctx context.Context, date time.Time, mental, physical string) error {
	body, err := json.Marshal(energyRequest{
		Type:     "energy",
		Token:    c.token,
		Week:     week.Label(date),
		Day:      week.DayIndex(date),
		Mental:   mental,
		Physical: physical,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid sheet URL")
	}
	req.Header.Set("Content-Type", "application/json")

	// Apps Script runs doPost, then redirects to a page holding its response.
	resp, err := c.http.Do(req)
	if err != nil {
		// Keep the Web App URL out of the logs.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("call sheet script: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sheet script returned status %d", resp.StatusCode)
	}
	var result struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("sheet script returned an unexpected response: %w", err)
	}
	if !result.OK {
		return fmt.Errorf("sheet script error: %s", result.Error)
	}
	return nil
}
