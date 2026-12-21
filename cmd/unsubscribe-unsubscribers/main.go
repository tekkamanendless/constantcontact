// This command acts on the output of the list-unsubscribers command and actually unsubscribes the contacts.
//
// It expects to read a CSV of contacts from stdin with the following columns:
//
//   - contact_id
//   - email_address
//   - opt_out_reason
//   - opt_out_date
package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/alexflint/go-arg"
	"github.com/joho/godotenv"
	"github.com/tekkamanendless/constantcontact"
)

type Args struct {
	Verbose bool `arg:"--verbose,env:VERBOSE" help:"Enable verbose mode"`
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

	stdinContents, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(fmt.Sprintf("Could not read stdin: %v", err))
	}

	contactIDStatusMap := map[string]bool{}
	contactIDEmailAddressMap := map[string]string{}
	contactIDOptOutReasonMap := map[string]string{}
	contactIDOptOutDateMap := map[string]string{}

	csvReader := csv.NewReader(strings.NewReader(string(stdinContents)))
	rows, err := csvReader.ReadAll()
	if err != nil {
		panic(fmt.Sprintf("Could not read CSV: %v", err))
	}
	if len(rows) == 0 {
		panic("No rows provided")
	}

	header := rows[0]
	rows = rows[1:]

	headerMap := map[string]int{}
	for i, column := range header {
		headerMap[column] = i
	}

	if _, ok := headerMap["email_address"]; !ok {
		panic("No email address column provided")
	}
	if _, ok := headerMap["contact_id"]; !ok {
		panic("No contact ID column provided")
	}

	for _, row := range rows {
		contactID := row[headerMap["contact_id"]]
		emailAddress := row[headerMap["email_address"]]
		contactIDStatusMap[contactID] = false
		contactIDEmailAddressMap[contactID] = emailAddress
		contactIDOptOutReasonMap[contactID] = row[headerMap["opt_out_reason"]]
		contactIDOptOutDateMap[contactID] = row[headerMap["opt_out_date"]]
	}

	contactIDsToUnsubscribe := []string{}
	for contactID, status := range contactIDStatusMap {
		fmt.Printf("Email address: %s\n", contactIDEmailAddressMap[contactID])
		if status {
			continue
		}

		if reason, ok := contactIDOptOutReasonMap[contactID]; ok {
			fmt.Printf("Opt out reason: %s\n", reason)
		}
		contactIDsToUnsubscribe = append(contactIDsToUnsubscribe, contactID)
	}

	fmt.Printf("Contact IDs to unsubscribe: %d\n", len(contactIDsToUnsubscribe))

	for _, contactID := range contactIDsToUnsubscribe {
		fmt.Printf("Contact ID: %s\n", contactID)
		fmt.Printf("Email address: %s\n", contactIDEmailAddressMap[contactID])
		fmt.Printf("Opt out reason: %s\n", contactIDOptOutReasonMap[contactID])
		fmt.Printf("Opt out date: %s\n", contactIDOptOutDateMap[contactID])

		contact, err := constantContactClient.GetContact(ctx, constantcontact.GetContactInput{
			ContactID: contactID,
		})
		if err != nil {
			panic(fmt.Sprintf("Could not get Constant Contact contact: %v", err))
		}
		fmt.Printf("Constant Contact contact: %+v\n", contact)

		if contact.EmailAddress.PermissionToSend == "unsubscribed" {
			fmt.Printf("Contact already unsubscribed: %s\n", contact.EmailAddress.OptOutReason)
			continue
		}

		contact.EmailAddress.PermissionToSend = "unsubscribed"
		contact.EmailAddress.OptOutReason = contactIDOptOutReasonMap[contactID]
		contact.UpdateSource = "Contact"

		_, err = constantContactClient.PutContact(ctx, constantcontact.PutContactInput{
			ContactID: contactID,
			Body:      constantcontact.Contact(contact),
		})
		if err != nil {
			panic(fmt.Sprintf("Could not put Constant Contact contact: %v", err))
		}
	}
}
