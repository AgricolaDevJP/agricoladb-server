package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/AgricolaDevJP/agricoladb-server/internal/initdb"
	"github.com/AgricolaDevJP/agricoladb-server/internal/oauthgoogle"
	"github.com/alecthomas/kong"
	"golang.org/x/oauth2/google"
)

func main() {
	var cli CLI
	kctx := kong.Parse(
		&cli,
		kong.Name("masterdata-importer"),
		kong.Description("Import masterdata CSV files from Google Spreadsheets."),
		kong.UsageOnError(),
	)
	if err := kctx.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

type CLI struct {
	Auth   AuthCmd   `cmd:"" help:"Manage Google authentication."`
	Import ImportCmd `cmd:"" help:"Import CSV files from Google Spreadsheet"`
}

type AuthCmd struct {
	Login  LoginCmd  `cmd:"" help:"Authenticate with Google."`
	Logout LogoutCmd `cmd:"" help:"Remove stored credentials."`
	Status StatusCmd `cmd:"" help:"Show authentication status."`
}

type LoginCmd struct {
	Credentials string `name:"credentials" short:"c" type:"existingfile" default:"credentials.json" help:"Path to Google OAuth credentials JSON"`
}

func (cmd *LoginCmd) Run(cli *CLI) error {
	ctx := context.Background()
	manager, err := newOAuthManager(cmd.Credentials)
	if err != nil {
		return err
	}
	return manager.Login(ctx)
}

func newOAuthManager(credentialsPath string) (*oauthgoogle.Manager, error) {
	data, err := os.ReadFile(credentialsPath)
	if err != nil {
		return nil, err
	}
	config, err := google.ConfigFromJSON(
		data,
		"https://www.googleapis.com/auth/spreadsheets.readonly",
	)
	if err != nil {
		return nil, err
	}

	tokenStore, err := oauthgoogle.NewKeyringStore()
	if err != nil {
		return nil, err
	}

	return oauthgoogle.NewManager(config, tokenStore), nil
}

type LogoutCmd struct{}

func (cmd *LogoutCmd) Run() error {
	tokenStore, err := oauthgoogle.NewKeyringStore()
	if err != nil {
		return err
	}
	if err := tokenStore.Delete(); err != nil {
		return err
	}
	fmt.Println("Logged out.")
	return nil
}

type StatusCmd struct{}

func (cmd *StatusCmd) Run() error {
	store, err := oauthgoogle.NewKeyringStore()
	if err != nil {
		return err
	}

	token, err := store.Load()
	if err != nil {
		fmt.Println("Not authenticated.")
		return nil
	}

	fmt.Println("Authenticated.")

	if token.Expiry.IsZero() {
		fmt.Println("Token expiry: unknown")
	} else {
		fmt.Printf("Token expiry: %s\n", token.Expiry.Local().Format(time.RFC3339))
		if time.Now().After(token.Expiry) {
			fmt.Println("Token status: expired")
		} else {
			fmt.Println("Token status: valid")
		}
	}

	fmt.Printf("Refresh token: %t\n", token.RefreshToken != "")

	return nil
}

type ImportCmd struct {
	Credentials string `name:"credentials" short:"c" type:"existingfile" default:"credentials.json" help:"Path to Google OAuth credentials JSON"`
}

func (c *ImportCmd) Run() error {
	ctx := context.Background()
	manager, err := newOAuthManager(c.Credentials)
	if err != nil {
		return err
	}
	importer, err := initdb.NewMasterdataImporter(ctx, manager)
	if err != nil {
		return err
	}
	return importer.Import(ctx)
}
