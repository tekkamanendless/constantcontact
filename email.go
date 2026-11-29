package constantcontact

import (
	"context"
	"fmt"
	"time"

	"github.com/tekkamanendless/constantcontact/wrap"
)

type GetEmailsInput struct {
	_ string `api:"httppath:/v3/emails"`
	_ string `api:"httpmethod:GET"`

	Limit      int       `api:"query:limit,omitempty"`
	BeforeDate time.Time `api:"query:before_date,omitempty"`
	AfterDate  time.Time `api:"query:after_date,omitempty"`
}

type GetEmailsOutput struct {
	HasLinks

	Campaigns []GetEmailsOutputCampaign `json:"campaigns" constantcontact:"paginated"`
}

type GetEmailsOutputCampaign struct {
	CampaignID    string `json:"campaign_id"`
	CreatedAt     string `json:"created_at"` // TODO: time.Time
	CurrentStatus string `json:"current_status"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	TypeCode      int    `json:"type_code"`
	UpdatedAt     string `json:"updated_at"` // TODO: time.Time
}

func (c *Client) GetEmails(ctx context.Context, input GetEmailsInput) (GetEmailsOutput, error) {
	var output GetEmailsOutput
	err := wrap.WrapRequest(ctx, c.restClient, input, &output)
	if err != nil {
		return output, err
	}

	err = HandlePagination(ctx, c.restClient, &output)
	if err != nil {
		return output, fmt.Errorf("failed to handle pagination: %w", err)
	}

	return output, nil
}
