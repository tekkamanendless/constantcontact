package constantcontact

import (
	"context"
	"fmt"

	"github.com/tekkamanendless/constantcontact/wrap"
)

type GetEmailSendsReportInput struct {
	_ string `api:"httppath:/v3/reports/email_reports/{campaign_activity_id}/tracking/sends"`
	_ string `api:"httpmethod:GET"`

	CampaignActivityID string `api:"path:campaign_activity_id"`

	Limit int `api:"query:limit,omitempty"`
}

type GetEmailSendsReportOutput struct {
	HasLinks

	TrackingActivities []GetEmailSendsReportOutputTrackingActivity `json:"tracking_activities" constantcontact:"paginated"`
}

type GetEmailSendsReportOutputTrackingActivity struct {
	ContactID            string `json:"contact_id"`
	CampaignActivityID   string `json:"campaign_activity_id"`
	TrackingActivityType string `json:"tracking_activity_type"`
	EmailAddress         string `json:"email_address"`
	FirstName            string `json:"first_name"`
	LastName             string `json:"last_name"`
	CreatedTime          string `json:"created_time"` // TODO: time.Time
	DeletedAt            string `json:"deleted_at"`   // TODO: time.Time
}

func (c *Client) GetEmailSendsReport(ctx context.Context, input GetEmailSendsReportInput) (GetEmailSendsReportOutput, error) {
	var output GetEmailSendsReportOutput
	err := wrap.WrapRequest(ctx, c.restClient, input, &output)
	if err != nil {
		return output, fmt.Errorf("failed to get email sends report: %w", err)
	}

	err = HandlePagination(ctx, c.restClient, &output)
	if err != nil {
		return output, fmt.Errorf("failed to handle pagination: %w", err)
	}

	return output, nil
}

type GetEmailOptoutsReportInput struct {
	_ string `api:"httppath:/v3/reports/email_reports/{campaign_activity_id}/tracking/optouts"`
	_ string `api:"httpmethod:GET"`

	CampaignActivityID string `api:"path:campaign_activity_id"`

	Limit int `api:"query:limit,omitempty"`
}

type GetEmailOptoutsReportOutput struct {
	HasLinks

	TrackingActivities []GetEmailOptoutsReportOutputTrackingActivity `json:"tracking_activities" constantcontact:"paginated"`
}

type GetEmailOptoutsReportOutputTrackingActivity struct {
	ContactID            string `json:"contact_id"`
	CampaignActivityID   string `json:"campaign_activity_id"`
	TrackingActivityType string `json:"tracking_activity_type"`
	EmailAddress         string `json:"email_address"`
	FirstName            string `json:"first_name"`
	LastName             string `json:"last_name"`
	OptOutReason         string `json:"opt_out_reason"`
	CreatedTime          string `json:"created_time"` // TODO: time.Time
	DeletedAt            string `json:"deleted_at"`   // TODO: time.Time
}

func (c *Client) GetEmailOptoutsReport(ctx context.Context, input GetEmailOptoutsReportInput) (GetEmailOptoutsReportOutput, error) {
	var output GetEmailOptoutsReportOutput
	err := wrap.WrapRequest(ctx, c.restClient, input, &output)
	if err != nil {
		return output, fmt.Errorf("failed to get email optouts report: %w", err)
	}

	err = HandlePagination(ctx, c.restClient, &output)
	if err != nil {
		return output, fmt.Errorf("failed to handle pagination: %w", err)
	}

	return output, nil
}
