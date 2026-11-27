package tuios

import (
	"context"
	"fmt"
)

// SetCell sets the text of the plugin's dock cell, which runs action when it is clicked, over a
// connection of its own at path. tuios refuses it with a *Error unless the caller is a process of the
// plugin with the ui grant, and it limits a plugin to 8 changes a second.
func SetCell(ctx context.Context, path, cell, text, action string) error {
	c, err := dialWithin(ctx, path)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	ctx, cancel := context.WithTimeout(ctx, callWait)
	defer cancel()
	params := map[string]any{"action": action, "id": cell, "text": text}
	if err := c.Call(ctx, "plugin-cell", params, nil); err != nil {
		return fmt.Errorf("setting the cell %s: %w", cell, err)
	}
	return nil
}

// ClearCell takes the plugin's dock cell away, over a connection of its own at path, as SetCell
// sets it.
func ClearCell(ctx context.Context, path, cell string) error {
	c, err := dialWithin(ctx, path)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	ctx, cancel := context.WithTimeout(ctx, callWait)
	defer cancel()
	if err := c.Call(ctx, "plugin-cell", map[string]any{"clear": true, "id": cell}, nil); err != nil {
		return fmt.Errorf("clearing the cell %s: %w", cell, err)
	}
	return nil
}
