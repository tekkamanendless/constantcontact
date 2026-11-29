package constantcontact

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/tekkamanendless/constantcontact/wrap"
)

type GetContactsInput struct {
	_ string `api:"httppath:/v3/contacts"`
	_ string `api:"httpmethod:GET"`

	CreatedAfter  time.Time          `api:"query:created_after,omitempty"`
	CreatedBefore time.Time          `api:"query:created_before,omitempty"`
	Email         string             `api:"query:email,omitempty"`
	Include       []ContactFieldName `api:"query:include,comma,omitempty"` // Comma-separated list of fields to include.
	IncludeCount  bool               `api:"query:include_count,omitempty"`
	Limit         int                `api:"query:limit,omitempty"`
	Lists         []string           `api:"query:lists,comma,omitempty"` // Comma-separated list of list IDs.
	OptoutBefore  time.Time          `api:"query:optout_before,omitempty"`
	SegmentID     string             `api:"query:segment_id,omitempty"`
	SMSStatus     []string           `api:"query:sms_status,comma,omitempty"` // Comma-separated list of SMS statuses.
	Status        ContactStatus      `api:"query:status,omitempty"`
	Tags          []string           `api:"query:tags,comma,omitempty"` // Comma-separated list of tag IDs.
	UpdatedAfter  time.Time          `api:"query:updated_after,omitempty"`
	UpdatedBefore time.Time          `api:"query:updated_before,omitempty"`
}

type GetContactInput struct {
	_ string `api:"httppath:/v3/contacts/{contact_id}"`
	_ string `api:"httpmethod:GET"`

	ContactID string `api:"path:contact_id"`

	Include []ContactFieldName `api:"query:include,comma,omitempty"` // Comma-separated list of fields to include.
}

type PutContactInput struct {
	_ string `api:"httppath:/v3/contacts/{contact_id}"`
	_ string `api:"httpmethod:PUT"`
	_ string `api:"header:Content-Type:application/json"`

	ContactID string `api:"path:contact_id"`

	Body Contact `api:"body"`
}

type ContactFieldName string

const (
	ContactFieldNameCustomFields    ContactFieldName = "custom_fields"
	ContactFieldNameListMemberships ContactFieldName = "list_memberships"
	ContactFieldNamePhoneNumbers    ContactFieldName = "phone_numbers"
	ContactFieldNameStreetAddresses ContactFieldName = "street_addresses"
	ContactFieldNameTaggings        ContactFieldName = "taggings"
	ContactFieldNameNotes           ContactFieldName = "notes"
)

type ContactStatus string

const (
	ContactStatusAll                 ContactStatus = "all"
	ContactStatusActive              ContactStatus = "active"
	ContactStatusDeleted             ContactStatus = "deleted"
	ContactStatusNotSet              ContactStatus = "not_set"
	ContactStatusPendingConfirmation ContactStatus = "pending_confirmation"
	ContactStatusTempHold            ContactStatus = "temp_hold"
	ContactStatusUnsubscribed        ContactStatus = "unsubscribed"
)

type GetContactsOutput struct {
	HasLinks

	Contacts      []Contact `json:"contacts"`
	ContactsCount int       `json:"contacts_count"`
	Status        string    `json:"status"`
}

type GetContactOutput Contact

type PutContactOutput Contact

type Contact struct {
	ContactID       string               `json:"contact_id"`
	EmailAddress    ContactEmailAddress  `json:"email_address"`
	FirstName       string               `json:"first_name,omitempty"`
	LastName        string               `json:"last_name,omitempty"`
	JobTitle        string               `json:"job_title,omitempty"`
	CompanyName     string               `json:"company_name,omitempty"`
	BirthdayMonth   int                  `json:"birthday_month,omitempty"`
	BirthdayDay     int                  `json:"birthday_day,omitempty"`
	Anniversary     string               `json:"anniversary,omitempty"` // TODO: time.Time Just a date?
	UpdateSource    string               `json:"update_source,omitempty"`
	CreateSource    string               `json:"create_source,omitempty"`
	CreatedAt       string               `json:"created_at,omitempty"` // TODO: time.Time
	UpdatedAt       string               `json:"updated_at,omitempty"` // TODO: time.Time
	DeletedAt       string               `json:"deleted_at,omitempty"` // TODO: time.Time Just a date?
	CustomFields    []ContactCustomField `json:"custom_fields,omitempty"`
	PhoneNumbers    []ContactPhoneNumber `json:"phone_numbers,omitempty"`
	StreetAddresses []any                `json:"street_addresses,omitempty"` // TODO: THIS
	ListMemberships []string             `json:"list_memberships,omitempty"`
	Taggings        []string             `json:"taggings,omitempty"`
	Notes           []struct {
		NoteID    string `json:"note_id"`
		CreatedAt string `json:"created_at"` // TODO: time.Time
		Content   string `json:"content"`
	} `json:"notes,omitempty"`
	SMSChannel any `json:"sms_channel"` // TODO: THIS
}

type ContactEmailAddress struct {
	Address          string `json:"address"`
	PermissionToSend string `json:"permission_to_send"`
	CreatedAt        string `json:"created_at"` // TODO: time.Time
	UpdatedAt        string `json:"updated_at"` // TODO: time.Time
	OptInSource      string `json:"opt_in_source,omitempty"`
	OptInDate        string `json:"opt_in_date,omitempty"` // TODO: time.Time
	OptOutSource     string `json:"opt_out_source,omitempty"`
	OptOutDate       string `json:"opt_out_date,omitempty"` // TODO: time.Time
	OptOutReason     string `json:"opt_out_reason,omitempty"`
	ConfirmStatus    string `json:"confirm_status,omitempty"`
}

type ContactCustomField struct {
	CustomFieldID string   `json:"custom_field_id"`
	Value         string   `json:"value"`
	ChoiceIDs     []string `json:"choice_ids"`
}

type ContactPhoneNumber struct {
	PhoneNumberID string `json:"phone_number_id"`
	PhoneNumber   string `json:"phone_number"`
	Kind          string `json:"kind"`
	CreatedAt     string `json:"created_at"` // TODO: time.Time
	UpdatedAt     string `json:"updated_at"` // TODO: time.Time
	UpdateSource  string `json:"update_source"`
	CreateSource  string `json:"create_source"`
}

func (c *Client) GetContacts(ctx context.Context, input GetContactsInput) (GetContactsOutput, error) {
	var output GetContactsOutput

	err := wrap.WrapRequest(ctx, c.restClient, input, &output)
	if err != nil {
		return output, fmt.Errorf("failed to get contacts: %w", err)
	}

	// Handle pagination.
	if output.Links != nil && output.Links["next"].Href != "" {
		link := output.Links["next"].Href
		for link != "" {
			var pageOutput GetContactsOutput
			err := c.restClient.Do(ctx, http.MethodGet, link, nil, &pageOutput)
			if err != nil {
				return pageOutput, fmt.Errorf("failed to get page: %w", err)
			}

			output.Contacts = append(output.Contacts, pageOutput.Contacts...)

			link = ""
			if pageOutput.Links != nil && pageOutput.Links["next"].Href != "" {
				link = pageOutput.Links["next"].Href
			}
		}
	}

	return output, nil
}

func (c *Client) GetContact(ctx context.Context, input GetContactInput) (GetContactOutput, error) {
	var output GetContactOutput

	err := wrap.WrapRequest(ctx, c.restClient, input, &output)
	if err != nil {
		return output, fmt.Errorf("failed to get contact: %w", err)
	}

	return output, nil
}

func (c *Client) PutContact(ctx context.Context, input PutContactInput) (PutContactOutput, error) {
	var output PutContactOutput

	err := wrap.WrapRequest(ctx, c.restClient, input, &output)
	if err != nil {
		return output, fmt.Errorf("failed to put contact: %w", err)
	}

	return output, nil
}
