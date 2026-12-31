package adsbdb

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

func (c *Client) ensureLoadedLocked() {
	if c.loaded {
		return
	}
	c.loaded = true
	if c.mem == nil {
		c.mem = map[string]cacheEntry{}
	}
	if c.CachePath == "" {
		return
	}
	data, err := os.ReadFile(c.CachePath)
	if err != nil {
		return
	}
	var disk map[string]cacheEntry
	if err := json.Unmarshal(data, &disk); err != nil {
		return
	}
	now := time.Now()
	for k, v := range disk {
		if now.Before(v.ExpiresAt) {
			c.mem[k] = v
		}
	}
}

func (c *Client) persistLocked() error {
	if c.CachePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.CachePath), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c.mem, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.CachePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.CachePath)
}
