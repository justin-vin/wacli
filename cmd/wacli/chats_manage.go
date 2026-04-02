package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/steipete/wacli/internal/out"
	"go.mau.fi/whatsmeow/appstate"
	waSyncAction "go.mau.fi/whatsmeow/proto/waSyncAction"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// newChatsArchiveCmd creates the `chats archive` subcommand.
func newChatsArchiveCmd(flags *rootFlags) *cobra.Command {
	var jidStr string
	var unarchive bool
	var batchFile string
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Archive (or unarchive) a chat",
		RunE: func(cmd *cobra.Command, args []string) error {
			jids, err := collectJIDs(jidStr, batchFile)
			if err != nil {
				return err
			}
			ctx, cancel := withTimeout(context.Background(), flags)
			defer cancel()

			a, lk, err := newApp(ctx, flags, true, false)
			if err != nil {
				return err
			}
			defer closeApp(a, lk)

			if err := a.EnsureAuthed(); err != nil {
				return err
			}
			if err := a.Connect(ctx, false, nil); err != nil {
				return err
			}

			archive := !unarchive
			var results []map[string]any
			for _, jid := range jids {
				patch := appstate.BuildArchive(jid, archive, time.Time{}, nil)
				err := a.WA().SendAppState(ctx, patch)
				if err != nil {
					if len(jids) == 1 {
						return fmt.Errorf("archive %s: %w", jid, err)
					}
					fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", jid, err)
					results = append(results, map[string]any{"jid": jid.String(), "ok": false, "error": err.Error()})
					continue
				}
				results = append(results, map[string]any{"jid": jid.String(), "ok": true, "archived": archive})
				if !flags.asJSON {
					action := "archived"
					if unarchive {
						action = "unarchived"
					}
					fmt.Fprintf(os.Stdout, "OK %s %s\n", action, jid)
				}
			}
			if flags.asJSON {
				return out.WriteJSON(os.Stdout, results)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&jidStr, "jid", "", "chat JID")
	cmd.Flags().BoolVar(&unarchive, "unarchive", false, "unarchive instead of archive")
	cmd.Flags().StringVar(&batchFile, "batch", "", "file with one JID per line")
	return cmd
}

// newChatsClearCmd creates the `chats clear` subcommand.
func newChatsClearCmd(flags *rootFlags) *cobra.Command {
	var jidStr string
	var batchFile string
	cmd := &cobra.Command{
		Use:   "clear",
		Short: "Clear all messages in a chat (for you only)",
		RunE: func(cmd *cobra.Command, args []string) error {
			jids, err := collectJIDs(jidStr, batchFile)
			if err != nil {
				return err
			}
			ctx, cancel := withTimeout(context.Background(), flags)
			defer cancel()

			a, lk, err := newApp(ctx, flags, true, false)
			if err != nil {
				return err
			}
			defer closeApp(a, lk)

			if err := a.EnsureAuthed(); err != nil {
				return err
			}
			if err := a.Connect(ctx, false, nil); err != nil {
				return err
			}

			var results []map[string]any
			for _, jid := range jids {
				patch := buildClearChat(jid)
				err := a.WA().SendAppState(ctx, patch)
				if err != nil {
					if len(jids) == 1 {
						return fmt.Errorf("clear %s: %w", jid, err)
					}
					fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", jid, err)
					results = append(results, map[string]any{"jid": jid.String(), "ok": false, "error": err.Error()})
					continue
				}
				results = append(results, map[string]any{"jid": jid.String(), "ok": true, "cleared": true})
				if !flags.asJSON {
					fmt.Fprintf(os.Stdout, "OK cleared %s\n", jid)
				}
			}
			if flags.asJSON {
				return out.WriteJSON(os.Stdout, results)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&jidStr, "jid", "", "chat JID")
	cmd.Flags().StringVar(&batchFile, "batch", "", "file with one JID per line")
	return cmd
}

// newChatsDeleteCmd creates the `chats delete` subcommand.
func newChatsDeleteCmd(flags *rootFlags) *cobra.Command {
	var jidStr string
	var deleteMedia bool
	var batchFile string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Remove a chat from the chat list",
		RunE: func(cmd *cobra.Command, args []string) error {
			jids, err := collectJIDs(jidStr, batchFile)
			if err != nil {
				return err
			}
			ctx, cancel := withTimeout(context.Background(), flags)
			defer cancel()

			a, lk, err := newApp(ctx, flags, true, false)
			if err != nil {
				return err
			}
			defer closeApp(a, lk)

			if err := a.EnsureAuthed(); err != nil {
				return err
			}
			if err := a.Connect(ctx, false, nil); err != nil {
				return err
			}

			var results []map[string]any
			for _, jid := range jids {
				patch := appstate.BuildDeleteChat(jid, time.Time{}, nil, deleteMedia)
				err := a.WA().SendAppState(ctx, patch)
				if err != nil {
					if len(jids) == 1 {
						return fmt.Errorf("delete %s: %w", jid, err)
					}
					fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", jid, err)
					results = append(results, map[string]any{"jid": jid.String(), "ok": false, "error": err.Error()})
					continue
				}
				results = append(results, map[string]any{"jid": jid.String(), "ok": true, "deleted": true})
				if !flags.asJSON {
					fmt.Fprintf(os.Stdout, "OK deleted %s\n", jid)
				}
			}
			if flags.asJSON {
				return out.WriteJSON(os.Stdout, results)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&jidStr, "jid", "", "chat JID")
	cmd.Flags().BoolVar(&deleteMedia, "delete-media", false, "also delete downloaded media")
	cmd.Flags().StringVar(&batchFile, "batch", "", "file with one JID per line")
	return cmd
}

// buildClearChat constructs a PatchInfo for clearing a chat.
// whatsmeow doesn't have a BuildClearChat helper, so we build it manually
// following the same pattern as BuildDeleteChat/BuildArchive.
func buildClearChat(target types.JID) appstate.PatchInfo {
	ts := time.Now().Unix()
	return appstate.PatchInfo{
		Type: appstate.WAPatchRegularHigh,
		Mutations: []appstate.MutationInfo{{
			Index:   []string{appstate.IndexClearChat, target.String()},
			Version: 7,
			Value: &waSyncAction.SyncActionValue{
				ClearChatAction: &waSyncAction.ClearChatAction{
					MessageRange: &waSyncAction.SyncActionMessageRange{
						LastMessageTimestamp: proto.Int64(ts),
					},
				},
			},
		}},
	}
}

// collectJIDs gathers JIDs from --jid flag and/or --batch file.
func collectJIDs(jidStr, batchFile string) ([]types.JID, error) {
	var jids []types.JID

	if jidStr != "" {
		j, err := types.ParseJID(jidStr)
		if err != nil {
			return nil, fmt.Errorf("parse JID %q: %w", jidStr, err)
		}
		jids = append(jids, j)
	}

	if batchFile != "" {
		f, err := os.Open(batchFile)
		if err != nil {
			return nil, fmt.Errorf("open batch file: %w", err)
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			j, err := types.ParseJID(line)
			if err != nil {
				return nil, fmt.Errorf("parse JID %q from batch: %w", line, err)
			}
			jids = append(jids, j)
		}
		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("read batch file: %w", err)
		}
	}

	if len(jids) == 0 {
		return nil, fmt.Errorf("--jid or --batch is required")
	}
	return jids, nil
}
