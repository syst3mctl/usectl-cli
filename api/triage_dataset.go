package api

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
)

// Triage training set (admin): masked facts of failed deploys, the model's
// label and the outcome.

type TriageDatasetCategory struct {
	Category   string `json:"category"`
	Rows       int    `json:"rows"`
	Fixed      int    `json:"fixed"`
	Unresolved int    `json:"unresolved"`
	Pending    int    `json:"pending"`
}

type TriageDatasetStats struct {
	Total      int                     `json:"total"`
	Categories []TriageDatasetCategory `json:"categories"`
}

func (c *Client) AdminTriageDatasetStats() (*TriageDatasetStats, error) {
	var s TriageDatasetStats
	if err := c.Get("/api/admin/triage/dataset/stats", &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// AdminExportTriageDataset writes every row created after `after` (RFC 3339,
// empty for all) to w as JSON Lines, fetching page by page. It returns the
// number of rows written.
func (c *Client) AdminExportTriageDataset(w io.Writer, after string) (int, error) {
	const pageSize = 1000
	total := 0
	for {
		q := url.Values{"limit": {fmt.Sprint(pageSize)}}
		if after != "" {
			q.Set("after", after)
		}
		resp, err := c.doRaw("GET", "/api/admin/triage/dataset?"+q.Encode())
		if err != nil {
			return total, err
		}
		n := 0
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
		for sc.Scan() {
			line := sc.Bytes()
			if len(line) == 0 {
				continue
			}
			var row struct {
				CreatedAt string `json:"created_at"`
			}
			if err := json.Unmarshal(line, &row); err != nil || row.CreatedAt == "" {
				resp.Body.Close()
				return total, fmt.Errorf("unexpected row in the export: %v", err)
			}
			if _, err := w.Write(append(append([]byte{}, line...), '\n')); err != nil {
				resp.Body.Close()
				return total, err
			}
			after = row.CreatedAt
			n++
		}
		err = sc.Err()
		resp.Body.Close()
		if err != nil {
			return total, err
		}
		total += n
		if n < pageSize {
			return total, nil
		}
	}
}
