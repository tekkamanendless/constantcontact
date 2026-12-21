// This command gets contacts.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/alexflint/go-arg"
	"github.com/joho/godotenv"
	"github.com/tekkamanendless/constantcontact"
	"go.yaml.in/yaml/v3"
)

type Args struct {
	Verbose bool     `arg:"--verbose,env:VERBOSE" help:"Enable verbose mode"`
	Limit   int      `arg:"--limit,env:LIMIT" help:"Limit the number of contacts to get"`
	Email   string   `arg:"--email,env:EMAIL" help:"Email address to get contacts for"`
	Lists   []string `arg:"--list,env:LISTS" help:"Lists to get contacts for"`
}

func main() {
	ctx := context.Background()

	godotenv.Load(".env")

	var args Args
	arg.Parse(&args)
	if args.Verbose {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})))
	}

	constantContactClient := constantcontact.NewClient()

	oauth2Input := constantcontact.PostOauth2TokenInput{
		ClientID:     os.Getenv("CONSTANT_CONTACT_CLIENT_ID"),
		RefreshToken: os.Getenv("CONSTANT_CONTACT_REFRESH_TOKEN"),
		GrantType:    constantcontact.GrantTypeRefreshToken,
		Scope:        "contact_data campaign_data offline_access",
	}
	err := constantContactClient.AuthenticateWithOauth2(ctx, oauth2Input)
	if err != nil {
		panic(fmt.Sprintf("Could not refresh Constant Contact OAuth2 token: %v", err))
	}

	getContactsInput := constantcontact.GetContactsInput{
		Limit: args.Limit,
		Email: args.Email,
		Lists: args.Lists,
	}
	getContactsOutput, err := constantContactClient.GetContacts(ctx, getContactsInput)
	if err != nil {
		panic(fmt.Sprintf("Could not get Constant Contact contacts: %v", err))
	}

	yamlBytes, err := yaml.Marshal(getContactsOutput.Contacts)
	if err != nil {
		panic(fmt.Sprintf("Could not marshal contact to YAML: %v", err))
	}
	fmt.Printf("%s\n", string(yamlBytes))
}
