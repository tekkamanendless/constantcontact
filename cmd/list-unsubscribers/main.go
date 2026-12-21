// This command lists every contact who SHOULD be unsubscribed.
//
// It does this by going through every email campaign and keeping track of every
// unsubscribe action.
//
// This is useful if you accidentally resubscribed a bunch of contacts and want to unsubscribe them all again
// before they receive emails that they don't want.
package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"os"
	"slices"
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

	contactIDStatusMap := map[string]bool{}
	contactIDEmailAddressMap := map[string]string{}
	contactIDOptOutReasonMap := map[string]string{}
	contactIDOptOutDateMap := map[string]string{}

	getEmailsOutput, err := constantContactClient.GetEmails(ctx, constantcontact.GetEmailsInput{
		Limit: 500,
	})
	if err != nil {
		panic(fmt.Sprintf("Could not get Constant Contact emails: %v", err))
	}
	slices.SortFunc(getEmailsOutput.Campaigns, func(a, b constantcontact.GetEmailsOutputCampaign) int {
		return strings.Compare(a.CreatedAt, b.CreatedAt)
	})

	slog.InfoContext(ctx, fmt.Sprintf("Constant Contact emails: %d", len(getEmailsOutput.Campaigns)))

	for _, email := range getEmailsOutput.Campaigns {
		slog.InfoContext(ctx, fmt.Sprintf("Email: %s", email.Name))

		emailOutput, err := constantContactClient.GetEmailID(ctx, constantcontact.GetEmailIDInput{
			CampaignID: email.CampaignID,
		})
		if err != nil {
			panic(fmt.Sprintf("Could not get Constant Contact email: %v", err))
		}

		slog.InfoContext(ctx, fmt.Sprintf("Email activities: %d", len(emailOutput.CampaignActivities)))

		for _, activity := range emailOutput.CampaignActivities {
			slog.InfoContext(ctx, fmt.Sprintf("Activity: %s", activity.CampaignActivityID))

			{
				emailSendsReportOutput, err := constantContactClient.GetEmailSendsReport(ctx, constantcontact.GetEmailSendsReportInput{
					CampaignActivityID: activity.CampaignActivityID,
				})
				if err != nil {
					panic(fmt.Sprintf("Could not get Constant Contact email sends report: %v", err))
				}

				slog.InfoContext(ctx, fmt.Sprintf("Email sends: %d", len(emailSendsReportOutput.TrackingActivities)))

				for _, trackingActivity := range emailSendsReportOutput.TrackingActivities {
					contactIDStatusMap[trackingActivity.ContactID] = true
					contactIDEmailAddressMap[trackingActivity.ContactID] = trackingActivity.EmailAddress
					delete(contactIDOptOutReasonMap, trackingActivity.ContactID)
					delete(contactIDOptOutDateMap, trackingActivity.ContactID)
				}
			}

			{
				emailOptoutsReportOutput, err := constantContactClient.GetEmailOptoutsReport(ctx, constantcontact.GetEmailOptoutsReportInput{
					CampaignActivityID: activity.CampaignActivityID,
				})
				if err != nil {
					panic(fmt.Sprintf("Could not get Constant Contact email sends report: %v", err))
				}

				slog.InfoContext(ctx, fmt.Sprintf("Email unsubscribes: %d", len(emailOptoutsReportOutput.TrackingActivities)))

				for _, trackingActivity := range emailOptoutsReportOutput.TrackingActivities {
					contactIDStatusMap[trackingActivity.ContactID] = false
					contactIDEmailAddressMap[trackingActivity.ContactID] = trackingActivity.EmailAddress
					contactIDOptOutReasonMap[trackingActivity.ContactID] = trackingActivity.OptOutReason
					contactIDOptOutDateMap[trackingActivity.ContactID] = trackingActivity.CreatedTime
				}
			}
		}
	}

	contactIDsToUnsubscribe := []string{}
	for contactID, status := range contactIDStatusMap {
		slog.InfoContext(ctx, fmt.Sprintf("Email address: %s", contactIDEmailAddressMap[contactID]))
		if status {
			continue
		}

		if reason, ok := contactIDOptOutReasonMap[contactID]; ok {
			slog.InfoContext(ctx, fmt.Sprintf("Opt out reason: %s", reason))
		}
		contactIDsToUnsubscribe = append(contactIDsToUnsubscribe, contactID)
	}

	slog.InfoContext(ctx, fmt.Sprintf("Contact IDs to unsubscribe: %d", len(contactIDsToUnsubscribe)))

	rows := [][]string{}
	rows = append(rows, []string{"contact_id", "email_address", "opt_out_reason", "opt_out_date"})
	for _, contactID := range contactIDsToUnsubscribe {
		rows = append(rows, []string{contactID, contactIDEmailAddressMap[contactID], contactIDOptOutReasonMap[contactID], contactIDOptOutDateMap[contactID]})
	}

	csvWriter := csv.NewWriter(os.Stdout)
	csvWriter.WriteAll(rows)
	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil {
		panic(fmt.Sprintf("Could not write CSV: %v", err))
	}
}
