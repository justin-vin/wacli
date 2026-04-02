package wa

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow/appstate"
)

// SendAppState sends an app state patch (archive, delete, clear, pin, mute, etc.)
// via the DangerousInternals API.
func (c *Client) SendAppState(ctx context.Context, patch appstate.PatchInfo) error {
	c.mu.Lock()
	cli := c.client
	c.mu.Unlock()
	if cli == nil || !cli.IsConnected() {
		return fmt.Errorf("not connected")
	}
	return cli.DangerousInternals().SendAppState(ctx, patch, true)
}
