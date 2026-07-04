package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/jordih/domino/internal/auth"
	"github.com/jordih/domino/internal/authserver"
	"github.com/spf13/cobra"
)

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage Claude/Codex subscription OAuth",
	}
	cmd.AddCommand(newAuthLoginCmd(), newAuthStatusCmd(), newAuthLogoutCmd(), newAuthServeCmd())
	return cmd
}

func newAuthLoginCmd() *cobra.Command {
	var server string
	cmd := &cobra.Command{
		Use:   "login claude|codex",
		Short: "Link subscription via OAuth",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			provider := strings.ToLower(args[0])
			if provider != "claude" && provider != "codex" {
				exitErr(fmt.Errorf("provider must be claude or codex"))
			}
			ctx := context.Background()
			if err := auth.Login(ctx, server, provider); err != nil {
				exitErr(err)
			}
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "auth server URL (default: embedded on 127.0.0.1:8787)")
	return cmd
}

func newAuthStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show linked Claude/Codex accounts",
		Run: func(cmd *cobra.Command, args []string) {
			for _, provider := range []string{"claude", "codex"} {
				if auth.Has(provider) {
					fmt.Printf("%s: linked\n", provider)
				} else {
					fmt.Printf("%s: not linked\n", provider)
				}
			}
			linked := auth.LinkedProviders()
			if len(linked) == 0 {
				fmt.Fprintln(os.Stderr, "run: domino auth login claude|codex")
			}
		},
	}
}

func newAuthLogoutCmd() *cobra.Command {
	var server string
	cmd := &cobra.Command{
		Use:   "logout claude|codex",
		Short: "Unlink subscription",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			provider := strings.ToLower(args[0])
			if err := auth.LogoutProvider(context.Background(), server, provider); err != nil {
				exitErr(err)
			}
			fmt.Fprintf(os.Stderr, "%s desvinculado\n", provider)
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "auth server URL")
	return cmd
}

func newAuthServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run auth server in foreground (optional daemon mode)",
		Run: func(cmd *cobra.Command, args []string) {
			cfg := authserver.DefaultConfig()
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
			defer stop()
			if err := authserver.Serve(ctx, cfg); err != nil {
				exitErr(err)
			}
		},
	}
}
