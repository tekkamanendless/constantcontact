package constantcontact

import (
	"context"
	"fmt"

	"github.com/tekkamanendless/constantcontact/wrap"
)

type GetListsInput struct {
	_ string `api:"httppath:/v3/contact_lists"`
	_ string `api:"httpmethod:GET"`

	ChannelType               string `api:"query:channel_type,omitempty"`
	IncludeCount              bool   `api:"query:include_count,omitempty"`
	IncludeMembershipCount    bool   `api:"query:include_membership_count,omitempty"`
	IncludeSMSMembershipCount bool   `api:"query:include_sms_membership_count,omitempty"`
	Limit                     int    `api:"query:limit,omitempty"`
	Name                      string `api:"query:name,omitempty"`
	Status                    string `api:"query:status,omitempty"`
}

type GetListsOutput struct {
	HasLinks

	Lists      []GetListsOutputList `json:"lists" constantcontact:"paginated"`
	ListsCount int                  `json:"lists_count"`
}

type GetListsOutputList struct {
	ListID          string `json:"list_id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	Favorite        bool   `json:"favorite"`
	CreatedAt       string `json:"created_at"` // TODO: time.Time
	UpdatedAt       string `json:"updated_at"` // TODO: time.Time
	DeletedAt       string `json:"deleted_at"` // TODO: time.Time
	MembershipCount int    `json:"membership_count"`
}

func (c *Client) GetLists(ctx context.Context, input GetListsInput) (GetListsOutput, error) {
	var output GetListsOutput
	err := wrap.WrapRequest(ctx, c.restClient, input, &output)
	if err != nil {
		return output, fmt.Errorf("failed to get lists: %w", err)
	}

	err = HandlePagination(ctx, c.restClient, &output)
	if err != nil {
		return output, fmt.Errorf("failed to handle pagination: %w", err)
	}

	return output, nil
}
