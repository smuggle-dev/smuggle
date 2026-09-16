package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/smuggle-dev/smuggle/internal/device"
	"github.com/smuggle-dev/smuggle/internal/devicelink"
	"github.com/smuggle-dev/smuggle/internal/session"
	"github.com/spf13/cobra"
)

func deviceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "device",
		Short: "Link a new device without typing your recovery key, and manage this device's identity",
	}
	cmd.AddCommand(deviceLinkCmd(), deviceApproveCmd(), deviceStatusCmd(), deviceRenameCmd())
	return cmd
}

func deviceStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show this machine's device id and name",
		Long: "Every workspace this machine syncs stamps changes with the same device id\n" +
			"and name, so \"last changed by\" attribution identifies a recognizable\n" +
			"machine rather than a random per-workspace value. Rename it with\n" +
			"`smuggle device rename`.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, err := device.Get()
			if err != nil {
				return err
			}
			cmd.Printf("Name: %s\nID:   %s\n", id.Name, id.ID)
			return nil
		},
	}
}

func deviceRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rename <name>",
		Short: "Rename this device (e.g. \"Jamie's MacBook Pro\")",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := device.SetName(args[0]); err != nil {
				return err
			}
			cmd.Printf("Renamed this device to %q.\n", args[0])
			return nil
		},
	}
}

func deviceLinkCmd() *cobra.Command {
	var remote string
	cmd := &cobra.Command{
		Use:   "link",
		Short: "Run on a new device (after `smuggle login`) to request the account key from an already-unlocked device",
		Long: "Generates a one-off key and asks an already-unlocked device to hand over\n" +
			"the account key, instead of typing your recovery key. Run `smuggle device\n" +
			"approve` on that other device once you see the verification code below.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			token, err := loadToken(remote)
			if err != nil {
				return err
			}
			req, err := devicelink.StartLink(ctx, remote, token)
			if err != nil {
				return err
			}
			cmd.Println("Verification code:", req.Fingerprint)
			cmd.Println("On an already-unlocked device, run `smuggle device approve` and confirm this exact code matches before approving.")
			cmd.Println("Waiting for approval…")
			accountKey, err := devicelink.PollLink(ctx, remote, token, req)
			if err != nil {
				return err
			}
			if err := session.CacheAccountKey(ctx, remote, token, accountKey); err != nil {
				return err
			}
			cmd.Println("Linked. This device can now decrypt your workspaces.")
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}

func deviceApproveCmd() *cobra.Command {
	var remote string
	cmd := &cobra.Command{
		Use:   "approve",
		Short: "Run on an already-unlocked device to approve a pending `smuggle device link` request",
		Long: "Lists pending link requests and, after you confirm the verification code\n" +
			"matches what the new device is showing, hands over the account key.\n" +
			"Never approve a code you have not independently confirmed matches.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			token, err := loadToken(remote)
			if err != nil {
				return err
			}
			accountKey, err := loadAccountKey(remote)
			if err != nil {
				return err
			}
			links, err := devicelink.ListPending(ctx, remote, token)
			if err != nil {
				return err
			}
			if len(links) == 0 {
				cmd.Println("No pending device-link requests. Run `smuggle device link` on the new device first.")
				return nil
			}
			link := links[0]
			if len(links) > 1 {
				cmd.Println("Multiple pending requests:")
				for i, l := range links {
					cmd.Printf("  [%d] %s\n", i+1, l.Fingerprint)
				}
				choice, err := readLine("Which one matches your new device? [1]: ", "")
				if err != nil {
					return err
				}
				idx := 1
				if choice != "" {
					if n, err := strconv.Atoi(choice); err == nil && n >= 1 && n <= len(links) {
						idx = n
					} else {
						return fmt.Errorf("invalid selection")
					}
				}
				link = links[idx-1]
			}
			cmd.Println("Verification code:", link.Fingerprint)
			confirm, err := readLine("Does this EXACTLY match the code shown by `smuggle device link` on the new device? [y/N]: ", "")
			if err != nil {
				return err
			}
			if confirm != "y" && confirm != "Y" && confirm != "yes" {
				cmd.Println("Not approved.")
				return nil
			}
			if err := devicelink.Approve(ctx, remote, token, link, accountKey); err != nil {
				return err
			}
			cmd.Println("Approved. The other device will finish linking shortly.")
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}
