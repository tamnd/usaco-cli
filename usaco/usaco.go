// Package usaco provides access to USACO competition problems.
package usaco

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Config holds client configuration.
type Config struct {
	BaseURL   string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
	UserAgent string
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://usaco.org",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
		UserAgent: "usaco-cli/0.1 (https://github.com/tamnd/usaco-cli)",
	}
}

// Client fetches data from usaco.org.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient creates a new Client.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// contestSeasons are all USACO contest season prefixes. Years 11-26.
var contestSeasons = func() []string {
	months := []string{"dec", "jan", "feb", "open"}
	var out []string
	for yr := 11; yr <= 26; yr++ {
		for _, m := range months {
			out = append(out, fmt.Sprintf("%s%02d", m, yr))
		}
	}
	return out
}()

// seasonToName maps short contest code to display name.
func seasonToName(code string) (season, year, name string) {
	monthMap := map[string]string{
		"dec":  "December",
		"jan":  "January",
		"feb":  "February",
		"open": "US Open",
	}
	for abbr, full := range monthMap {
		if strings.HasPrefix(code, abbr) {
			rest := code[len(abbr):]
			yr, err := strconv.Atoi(rest)
			if err != nil {
				continue
			}
			fullYear := 2000 + yr
			return full, strconv.Itoa(fullYear), fmt.Sprintf("USACO %d %s Contest", fullYear, full)
		}
	}
	return "", "", code
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	if c.cfg.Rate > 0 {
		if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	var body []byte
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		resp, err := c.http.Do(req)
		c.last = time.Now()
		if err != nil {
			if attempt < c.cfg.Retries {
				time.Sleep(time.Duration(attempt+1) * time.Second)
				continue
			}
			return nil, err
		}
		body, err = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			if attempt < c.cfg.Retries {
				time.Sleep(time.Duration(attempt+1) * time.Second)
				continue
			}
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("not found")
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		break
	}
	return body, nil
}

// cpidRe matches cpid=NNN in href attributes.
var cpidRe = regexp.MustCompile(`cpid=(\d+)`)

// problemNameRe matches <b>Problem Name</b> patterns.
var problemNameRe = regexp.MustCompile(`<b>([^<]+)</b>`)

// divisionRe matches division headers like "2023 December Contest, Gold".
var divisionRe = regexp.MustCompile(`USACO (\d+) (\w+) Contest,?\s*(\w+)`)

// parseContestPage extracts problems from a USACO contest result page HTML.
func parseContestPage(html, contestCode, baseURL string) []Problem {
	season, year, _ := seasonToName(contestCode)

	// Split on division headers
	parts := divisionRe.Split(html, -1)
	matches := divisionRe.FindAllStringSubmatch(html, -1)

	var problems []Problem
	for i, m := range matches {
		if i+1 >= len(parts) {
			break
		}
		div := m[3] // Bronze, Silver, Gold, Platinum

		section := parts[i+1]
		// Find all cpids in this section
		cpids := cpidRe.FindAllStringSubmatch(section, -1)
		// Find all problem names (<b>Name</b>)
		names := problemNameRe.FindAllStringSubmatch(section, -1)

		for j, cpidMatch := range cpids {
			cpid, err := strconv.Atoi(cpidMatch[1])
			if err != nil {
				continue
			}
			name := ""
			if j < len(names) {
				name = strings.TrimSpace(names[j][1])
			}
			problems = append(problems, Problem{
				ID:       cpid,
				Name:     name,
				Contest:  contestCode,
				Division: div,
				Year:     year,
				URL:      baseURL + "/index.php?page=viewproblem2&cpid=" + strconv.Itoa(cpid),
			})
			// Set season for display (using the season field via contest code context)
			_ = season
		}
	}
	return problems
}

// Contests returns all known USACO contests in reverse chronological order.
func (c *Client) Contests(ctx context.Context, limit int) ([]Contest, error) {
	if limit <= 0 {
		limit = 50
	}
	var out []Contest
	// Return in reverse order (newest first)
	for i := len(contestSeasons) - 1; i >= 0 && len(out) < limit; i-- {
		code := contestSeasons[i]
		season, year, name := seasonToName(code)
		out = append(out, Contest{
			Rank:   len(out) + 1,
			Code:   code,
			Name:   name,
			Year:   year,
			Season: season,
			URL:    c.cfg.BaseURL + "/index.php?page=" + code + "results",
		})
	}
	return out, nil
}

// ListContest fetches and returns problems from a specific contest.
func (c *Client) ListContest(ctx context.Context, contestCode, division string, limit int) ([]Problem, error) {
	if limit <= 0 {
		limit = 50
	}
	path := "/index.php?page=" + contestCode + "results"
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", contestCode, err)
	}

	problems := parseContestPage(string(data), contestCode, c.cfg.BaseURL)
	var out []Problem
	for _, p := range problems {
		if division != "" && !strings.EqualFold(p.Division, division) {
			continue
		}
		out = append(out, p)
		if len(out) >= limit {
			break
		}
	}
	for i := range out {
		out[i].Rank = i + 1
	}
	return out, nil
}
