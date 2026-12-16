// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package increase

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/Increase/increase-go/internal/apijson"
	"github.com/Increase/increase-go/internal/apiquery"
	"github.com/Increase/increase-go/internal/param"
	"github.com/Increase/increase-go/internal/requestconfig"
	"github.com/Increase/increase-go/option"
	"github.com/Increase/increase-go/packages/pagination"
)

// CheckTransferService contains methods and other services that help with
// interacting with the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCheckTransferService] method instead.
type CheckTransferService struct {
	Options []option.RequestOption
}

// NewCheckTransferService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCheckTransferService(opts ...option.RequestOption) (r *CheckTransferService) {
	r = &CheckTransferService{}
	r.Options = opts
	return
}

// Create a Check Transfer
func (r *CheckTransferService) New(ctx context.Context, body CheckTransferNewParams, opts ...option.RequestOption) (res *CheckTransfer, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "check_transfers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a Check Transfer
func (r *CheckTransferService) Get(ctx context.Context, checkTransferID string, opts ...option.RequestOption) (res *CheckTransfer, err error) {
	opts = slices.Concat(r.Options, opts)
	if checkTransferID == "" {
		err = errors.New("missing required check_transfer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("check_transfers/%s", checkTransferID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List Check Transfers
func (r *CheckTransferService) List(ctx context.Context, query CheckTransferListParams, opts ...option.RequestOption) (res *pagination.Page[CheckTransfer], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "check_transfers"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List Check Transfers
func (r *CheckTransferService) ListAutoPaging(ctx context.Context, query CheckTransferListParams, opts ...option.RequestOption) *pagination.PageAutoPager[CheckTransfer] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Approve a Check Transfer
func (r *CheckTransferService) Approve(ctx context.Context, checkTransferID string, opts ...option.RequestOption) (res *CheckTransfer, err error) {
	opts = slices.Concat(r.Options, opts)
	if checkTransferID == "" {
		err = errors.New("missing required check_transfer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("check_transfers/%s/approve", checkTransferID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Cancel a Check Transfer with the `pending_approval` status. See
// [Transfer Approvals](/documentation/transfer-approvals) for more information.
func (r *CheckTransferService) Cancel(ctx context.Context, checkTransferID string, opts ...option.RequestOption) (res *CheckTransfer, err error) {
	opts = slices.Concat(r.Options, opts)
	if checkTransferID == "" {
		err = errors.New("missing required check_transfer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("check_transfers/%s/cancel", checkTransferID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Request a stop payment on a Check Transfer. This can be done any time before the
// check is deposited. A stopped check cannot be deposited and the funds held by
// the transfer's Pending Transaction are released back to the account's available
// balance.
func (r *CheckTransferService) StopPayment(ctx context.Context, checkTransferID string, body CheckTransferStopPaymentParams, opts ...option.RequestOption) (res *CheckTransfer, err error) {
	opts = slices.Concat(r.Options, opts)
	if checkTransferID == "" {
		err = errors.New("missing required check_transfer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("check_transfers/%s/stop_payment", checkTransferID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Check Transfers move funds from your Increase account by mailing a physical
// check.
type CheckTransfer struct {
	// The Check transfer's identifier.
	ID string `json:"id" api:"required"`
	// The identifier of the Account from which funds will be transferred.
	AccountID string `json:"account_id" api:"required"`
	// The account number printed on the check.
	AccountNumber string `json:"account_number" api:"required"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// If your account requires approvals for transfers and the transfer was approved,
	// this will contain details of the approval.
	Approval CheckTransferApproval `json:"approval" api:"required,nullable"`
	// If the Check Transfer was successfully deposited, this will contain the
	// identifier of the Inbound Check Deposit object with details of the deposit. The
	// Inbound Check Deposit object will have information about any associated
	// Transactions for this Check Transfer.
	ApprovedInboundCheckDepositID string `json:"approved_inbound_check_deposit_id" api:"required,nullable"`
	// How the account's available balance should be checked.
	BalanceCheck CheckTransferBalanceCheck `json:"balance_check" api:"required,nullable"`
	// If your account requires approvals for transfers and the transfer was not
	// approved, this will contain details of the cancellation.
	Cancellation CheckTransferCancellation `json:"cancellation" api:"required,nullable"`
	// The check number printed on the check.
	CheckNumber string `json:"check_number" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy CheckTransferCreatedBy `json:"created_by" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
	// currency.
	Currency CheckTransferCurrency `json:"currency" api:"required"`
	// Whether Increase will print and mail the check or if you will do it yourself.
	FulfillmentMethod CheckTransferFulfillmentMethod `json:"fulfillment_method" api:"required"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey string `json:"idempotency_key" api:"required,nullable"`
	// Once the check has been mailed, this will contain details about the shipment.
	// Only available when `fulfillment_method` is equal to `physical_check`.
	Mailing CheckTransferMailing `json:"mailing" api:"required,nullable"`
	// The ID for the pending transaction representing the transfer. A pending
	// transaction is created when the transfer
	// [requires approval](https://increase.com/documentation/transfer-approvals#transfer-approvals)
	// by someone else in your organization.
	PendingTransactionID string `json:"pending_transaction_id" api:"required,nullable"`
	// Details relating to the physical check that Increase will print and mail. Will
	// be present if and only if `fulfillment_method` is equal to `physical_check`.
	PhysicalCheck CheckTransferPhysicalCheck `json:"physical_check" api:"required,nullable"`
	// If the check cannot be delivered and is returned to an Increase-managed return
	// address, this will contain additional details.
	ReturnedToSender CheckTransferReturnedToSender `json:"returned_to_sender" api:"required,nullable"`
	// The routing number printed on the check.
	RoutingNumber string `json:"routing_number" api:"required"`
	// The identifier of the Account Number from which to send the transfer and print
	// on the check.
	SourceAccountNumberID string `json:"source_account_number_id" api:"required,nullable"`
	// The lifecycle status of the transfer.
	Status CheckTransferStatus `json:"status" api:"required"`
	// After a stop-payment is requested on the check, this will contain supplemental
	// details.
	StopPaymentRequest CheckTransferStopPaymentRequest `json:"stop_payment_request" api:"required,nullable"`
	// Once the check has been submitted to our printer, this will contain details
	// about the submission. Only available when `fulfillment_method` is equal to
	// `physical_check`.
	Submission CheckTransferSubmission `json:"submission" api:"required,nullable"`
	// Details relating to the custom fulfillment you will perform. Will be present if
	// and only if `fulfillment_method` is equal to `third_party`.
	ThirdParty CheckTransferThirdParty `json:"third_party" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `check_transfer`.
	Type CheckTransferType `json:"type" api:"required"`
	// If set, the check will be valid on or before this date. After this date, the
	// check transfer will be automatically stopped and deposits will not be accepted.
	// For checks printed by Increase, this date is included on the check as its
	// expiration.
	ValidUntilDate time.Time              `json:"valid_until_date" api:"required,nullable" format:"date"`
	ExtraFields    map[string]interface{} `json:"-" api:"extrafields"`
	JSON           checkTransferJSON      `json:"-"`
}

// checkTransferJSON contains the JSON metadata for the struct [CheckTransfer]
type checkTransferJSON struct {
	ID                            apijson.Field
	AccountID                     apijson.Field
	AccountNumber                 apijson.Field
	Amount                        apijson.Field
	Approval                      apijson.Field
	ApprovedInboundCheckDepositID apijson.Field
	BalanceCheck                  apijson.Field
	Cancellation                  apijson.Field
	CheckNumber                   apijson.Field
	CreatedAt                     apijson.Field
	CreatedBy                     apijson.Field
	Currency                      apijson.Field
	FulfillmentMethod             apijson.Field
	IdempotencyKey                apijson.Field
	Mailing                       apijson.Field
	PendingTransactionID          apijson.Field
	PhysicalCheck                 apijson.Field
	ReturnedToSender              apijson.Field
	RoutingNumber                 apijson.Field
	SourceAccountNumberID         apijson.Field
	Status                        apijson.Field
	StopPaymentRequest            apijson.Field
	Submission                    apijson.Field
	ThirdParty                    apijson.Field
	Type                          apijson.Field
	ValidUntilDate                apijson.Field
	raw                           string
	ExtraFields                   map[string]apijson.Field
}

func (r *CheckTransfer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferJSON) RawJSON() string {
	return r.raw
}

// If your account requires approvals for transfers and the transfer was approved,
// this will contain details of the approval.
type CheckTransferApproval struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the transfer was approved.
	ApprovedAt time.Time `json:"approved_at" api:"required" format:"date-time"`
	// If the Transfer was approved by a user in the dashboard, the email address of
	// that user.
	ApprovedBy string                    `json:"approved_by" api:"required,nullable"`
	JSON       checkTransferApprovalJSON `json:"-"`
}

// checkTransferApprovalJSON contains the JSON metadata for the struct
// [CheckTransferApproval]
type checkTransferApprovalJSON struct {
	ApprovedAt  apijson.Field
	ApprovedBy  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferApproval) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferApprovalJSON) RawJSON() string {
	return r.raw
}

// How the account's available balance should be checked.
type CheckTransferBalanceCheck string

const (
	CheckTransferBalanceCheckFull CheckTransferBalanceCheck = "full"
	CheckTransferBalanceCheckNone CheckTransferBalanceCheck = "none"
)

func (r CheckTransferBalanceCheck) IsKnown() bool {
	switch r {
	case CheckTransferBalanceCheckFull, CheckTransferBalanceCheckNone:
		return true
	}
	return false
}

// If your account requires approvals for transfers and the transfer was not
// approved, this will contain details of the cancellation.
type CheckTransferCancellation struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Transfer was canceled.
	CanceledAt time.Time `json:"canceled_at" api:"required" format:"date-time"`
	// If the Transfer was canceled by a user in the dashboard, the email address of
	// that user.
	CanceledBy string                        `json:"canceled_by" api:"required,nullable"`
	JSON       checkTransferCancellationJSON `json:"-"`
}

// checkTransferCancellationJSON contains the JSON metadata for the struct
// [CheckTransferCancellation]
type checkTransferCancellationJSON struct {
	CanceledAt  apijson.Field
	CanceledBy  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferCancellation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferCancellationJSON) RawJSON() string {
	return r.raw
}

// What object created the transfer, either via the API or the dashboard.
type CheckTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category CheckTransferCreatedByCategory `json:"category" api:"required"`
	// If present, details about the API key that created the transfer.
	APIKey CheckTransferCreatedByAPIKey `json:"api_key" api:"nullable"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication CheckTransferCreatedByOAuthApplication `json:"oauth_application" api:"nullable"`
	// If present, details about the User that created the transfer.
	User CheckTransferCreatedByUser `json:"user" api:"nullable"`
	JSON checkTransferCreatedByJSON `json:"-"`
}

// checkTransferCreatedByJSON contains the JSON metadata for the struct
// [CheckTransferCreatedBy]
type checkTransferCreatedByJSON struct {
	Category         apijson.Field
	APIKey           apijson.Field
	OAuthApplication apijson.Field
	User             apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CheckTransferCreatedBy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferCreatedByJSON) RawJSON() string {
	return r.raw
}

// The type of object that created this transfer.
type CheckTransferCreatedByCategory string

const (
	CheckTransferCreatedByCategoryAPIKey           CheckTransferCreatedByCategory = "api_key"
	CheckTransferCreatedByCategoryOAuthApplication CheckTransferCreatedByCategory = "oauth_application"
	CheckTransferCreatedByCategoryUser             CheckTransferCreatedByCategory = "user"
)

func (r CheckTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case CheckTransferCreatedByCategoryAPIKey, CheckTransferCreatedByCategoryOAuthApplication, CheckTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// If present, details about the API key that created the transfer.
type CheckTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description string                           `json:"description" api:"required,nullable"`
	JSON        checkTransferCreatedByAPIKeyJSON `json:"-"`
}

// checkTransferCreatedByAPIKeyJSON contains the JSON metadata for the struct
// [CheckTransferCreatedByAPIKey]
type checkTransferCreatedByAPIKeyJSON struct {
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferCreatedByAPIKey) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferCreatedByAPIKeyJSON) RawJSON() string {
	return r.raw
}

// If present, details about the OAuth Application that created the transfer.
type CheckTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string                                     `json:"name" api:"required"`
	JSON checkTransferCreatedByOAuthApplicationJSON `json:"-"`
}

// checkTransferCreatedByOAuthApplicationJSON contains the JSON metadata for the
// struct [CheckTransferCreatedByOAuthApplication]
type checkTransferCreatedByOAuthApplicationJSON struct {
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferCreatedByOAuthApplication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferCreatedByOAuthApplicationJSON) RawJSON() string {
	return r.raw
}

// If present, details about the User that created the transfer.
type CheckTransferCreatedByUser struct {
	// The email address of the User.
	Email string                         `json:"email" api:"required"`
	JSON  checkTransferCreatedByUserJSON `json:"-"`
}

// checkTransferCreatedByUserJSON contains the JSON metadata for the struct
// [CheckTransferCreatedByUser]
type checkTransferCreatedByUserJSON struct {
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferCreatedByUser) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferCreatedByUserJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
// currency.
type CheckTransferCurrency string

const (
	CheckTransferCurrencyUsd CheckTransferCurrency = "USD"
)

func (r CheckTransferCurrency) IsKnown() bool {
	switch r {
	case CheckTransferCurrencyUsd:
		return true
	}
	return false
}

// Whether Increase will print and mail the check or if you will do it yourself.
type CheckTransferFulfillmentMethod string

const (
	CheckTransferFulfillmentMethodPhysicalCheck CheckTransferFulfillmentMethod = "physical_check"
	CheckTransferFulfillmentMethodThirdParty    CheckTransferFulfillmentMethod = "third_party"
)

func (r CheckTransferFulfillmentMethod) IsKnown() bool {
	switch r {
	case CheckTransferFulfillmentMethodPhysicalCheck, CheckTransferFulfillmentMethodThirdParty:
		return true
	}
	return false
}

// Once the check has been mailed, this will contain details about the shipment.
// Only available when `fulfillment_method` is equal to `physical_check`.
type CheckTransferMailing struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the check was mailed.
	MailedAt    time.Time                `json:"mailed_at" api:"required" format:"date-time"`
	ExtraFields map[string]interface{}   `json:"-" api:"extrafields"`
	JSON        checkTransferMailingJSON `json:"-"`
}

// checkTransferMailingJSON contains the JSON metadata for the struct
// [CheckTransferMailing]
type checkTransferMailingJSON struct {
	MailedAt    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferMailing) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferMailingJSON) RawJSON() string {
	return r.raw
}

// Details relating to the physical check that Increase will print and mail. Will
// be present if and only if `fulfillment_method` is equal to `physical_check`.
type CheckTransferPhysicalCheck struct {
	// The ID of the file for the check attachment.
	AttachmentFileID string `json:"attachment_file_id" api:"required,nullable"`
	// The ID of the file for the check voucher image.
	CheckVoucherImageFileID string `json:"check_voucher_image_file_id" api:"required,nullable"`
	// Details for where Increase will mail the check.
	MailingAddress CheckTransferPhysicalCheckMailingAddress `json:"mailing_address" api:"required"`
	// The descriptor that will be printed on the memo field on the check.
	Memo string `json:"memo" api:"required,nullable"`
	// The descriptor that will be printed on the letter included with the check.
	Note string `json:"note" api:"required,nullable"`
	// Identifies who the check is payable to. Each element represents a line. The
	// lines are printed in the Pay to the Order Of section of the check.
	Payee []CheckTransferPhysicalCheckPayee `json:"payee" api:"required"`
	// Identifies who is paying the check. Each element represents a line. The lines
	// are printed in the top-left corner of the check.
	Payer []CheckTransferPhysicalCheckPayer `json:"payer" api:"required"`
	// The identifier of the Physical Check Batch that this check is a part of.
	PhysicalCheckBatchID string `json:"physical_check_batch_id" api:"required,nullable"`
	// The return address to be printed on the check.
	ReturnAddress CheckTransferPhysicalCheckReturnAddress `json:"return_address" api:"required"`
	// A custom name printed above the Increase-managed return address.
	ReturnAddressName string `json:"return_address_name" api:"required,nullable"`
	// The shipping method for the check.
	ShippingMethod CheckTransferPhysicalCheckShippingMethod `json:"shipping_method" api:"required"`
	// The signature that will appear on the check.
	Signature CheckTransferPhysicalCheckSignature `json:"signature" api:"required"`
	// Tracking updates relating to the physical check's delivery. Sorted by
	// `created_at` in ascending order.
	TrackingUpdates []CheckTransferPhysicalCheckTrackingUpdate `json:"tracking_updates" api:"required"`
	ExtraFields     map[string]interface{}                     `json:"-" api:"extrafields"`
	JSON            checkTransferPhysicalCheckJSON             `json:"-"`
}

// checkTransferPhysicalCheckJSON contains the JSON metadata for the struct
// [CheckTransferPhysicalCheck]
type checkTransferPhysicalCheckJSON struct {
	AttachmentFileID        apijson.Field
	CheckVoucherImageFileID apijson.Field
	MailingAddress          apijson.Field
	Memo                    apijson.Field
	Note                    apijson.Field
	Payee                   apijson.Field
	Payer                   apijson.Field
	PhysicalCheckBatchID    apijson.Field
	ReturnAddress           apijson.Field
	ReturnAddressName       apijson.Field
	ShippingMethod          apijson.Field
	Signature               apijson.Field
	TrackingUpdates         apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *CheckTransferPhysicalCheck) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferPhysicalCheckJSON) RawJSON() string {
	return r.raw
}

// Details for where Increase will mail the check.
type CheckTransferPhysicalCheckMailingAddress struct {
	// The city of the check's destination.
	City string `json:"city" api:"required"`
	// The street address of the check's destination.
	Line1 string `json:"line1" api:"required"`
	// The second line of the address of the check's destination.
	Line2 string `json:"line2" api:"required,nullable"`
	// The name component of the check's mailing address.
	Name string `json:"name" api:"required"`
	// The phone number to be used in case of delivery issues at the check's mailing
	// address. Only used for FedEx overnight shipping.
	Phone string `json:"phone" api:"required,nullable"`
	// The postal code of the check's destination.
	PostalCode string `json:"postal_code" api:"required"`
	// The state of the check's destination.
	State string                                       `json:"state" api:"required"`
	JSON  checkTransferPhysicalCheckMailingAddressJSON `json:"-"`
}

// checkTransferPhysicalCheckMailingAddressJSON contains the JSON metadata for the
// struct [CheckTransferPhysicalCheckMailingAddress]
type checkTransferPhysicalCheckMailingAddressJSON struct {
	City        apijson.Field
	Line1       apijson.Field
	Line2       apijson.Field
	Name        apijson.Field
	Phone       apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferPhysicalCheckMailingAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferPhysicalCheckMailingAddressJSON) RawJSON() string {
	return r.raw
}

type CheckTransferPhysicalCheckPayee struct {
	// The contents of the line.
	Contents string                              `json:"contents" api:"required"`
	JSON     checkTransferPhysicalCheckPayeeJSON `json:"-"`
}

// checkTransferPhysicalCheckPayeeJSON contains the JSON metadata for the struct
// [CheckTransferPhysicalCheckPayee]
type checkTransferPhysicalCheckPayeeJSON struct {
	Contents    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferPhysicalCheckPayee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferPhysicalCheckPayeeJSON) RawJSON() string {
	return r.raw
}

type CheckTransferPhysicalCheckPayer struct {
	// The contents of the line.
	Contents string                              `json:"contents" api:"required"`
	JSON     checkTransferPhysicalCheckPayerJSON `json:"-"`
}

// checkTransferPhysicalCheckPayerJSON contains the JSON metadata for the struct
// [CheckTransferPhysicalCheckPayer]
type checkTransferPhysicalCheckPayerJSON struct {
	Contents    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferPhysicalCheckPayer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferPhysicalCheckPayerJSON) RawJSON() string {
	return r.raw
}

// The return address to be printed on the check.
type CheckTransferPhysicalCheckReturnAddress struct {
	// The city of the return address.
	City string `json:"city" api:"required"`
	// The first line of the return address.
	Line1 string `json:"line1" api:"required"`
	// The second line of the return address.
	Line2 string `json:"line2" api:"required,nullable"`
	// The name component of the check's return address.
	Name string `json:"name" api:"required"`
	// The shipper's phone number to be used in case of delivery issues. Only used for
	// FedEx overnight shipping.
	Phone string `json:"phone" api:"required,nullable"`
	// The postal code of the return address.
	PostalCode string `json:"postal_code" api:"required"`
	// The state of the return address.
	State string                                      `json:"state" api:"required"`
	JSON  checkTransferPhysicalCheckReturnAddressJSON `json:"-"`
}

// checkTransferPhysicalCheckReturnAddressJSON contains the JSON metadata for the
// struct [CheckTransferPhysicalCheckReturnAddress]
type checkTransferPhysicalCheckReturnAddressJSON struct {
	City        apijson.Field
	Line1       apijson.Field
	Line2       apijson.Field
	Name        apijson.Field
	Phone       apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferPhysicalCheckReturnAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferPhysicalCheckReturnAddressJSON) RawJSON() string {
	return r.raw
}

// The shipping method for the check.
type CheckTransferPhysicalCheckShippingMethod string

const (
	CheckTransferPhysicalCheckShippingMethodUspsFirstClass CheckTransferPhysicalCheckShippingMethod = "usps_first_class"
	CheckTransferPhysicalCheckShippingMethodFedexOvernight CheckTransferPhysicalCheckShippingMethod = "fedex_overnight"
)

func (r CheckTransferPhysicalCheckShippingMethod) IsKnown() bool {
	switch r {
	case CheckTransferPhysicalCheckShippingMethodUspsFirstClass, CheckTransferPhysicalCheckShippingMethodFedexOvernight:
		return true
	}
	return false
}

// The signature that will appear on the check.
type CheckTransferPhysicalCheckSignature struct {
	// The ID of a File containing a PNG of the signature.
	ImageFileID string `json:"image_file_id" api:"required,nullable"`
	// The text that will appear as the signature on the check in cursive font.
	Text string                                  `json:"text" api:"required,nullable"`
	JSON checkTransferPhysicalCheckSignatureJSON `json:"-"`
}

// checkTransferPhysicalCheckSignatureJSON contains the JSON metadata for the
// struct [CheckTransferPhysicalCheckSignature]
type checkTransferPhysicalCheckSignatureJSON struct {
	ImageFileID apijson.Field
	Text        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferPhysicalCheckSignature) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferPhysicalCheckSignatureJSON) RawJSON() string {
	return r.raw
}

type CheckTransferPhysicalCheckTrackingUpdate struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time when the
	// carrier expects the check to be delivered.
	CarrierEstimatedDeliveryAt time.Time `json:"carrier_estimated_delivery_at" api:"required,nullable" format:"date-time"`
	// The type of tracking event.
	Category CheckTransferPhysicalCheckTrackingUpdatesCategory `json:"category" api:"required"`
	// The ISO 3166-1 alpha-2 country code for the country where the event took place.
	Country string `json:"country" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the tracking event took place.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The postal code where the event took place.
	PostalCode string                                       `json:"postal_code" api:"required"`
	JSON       checkTransferPhysicalCheckTrackingUpdateJSON `json:"-"`
}

// checkTransferPhysicalCheckTrackingUpdateJSON contains the JSON metadata for the
// struct [CheckTransferPhysicalCheckTrackingUpdate]
type checkTransferPhysicalCheckTrackingUpdateJSON struct {
	CarrierEstimatedDeliveryAt apijson.Field
	Category                   apijson.Field
	Country                    apijson.Field
	CreatedAt                  apijson.Field
	PostalCode                 apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CheckTransferPhysicalCheckTrackingUpdate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferPhysicalCheckTrackingUpdateJSON) RawJSON() string {
	return r.raw
}

// The type of tracking event.
type CheckTransferPhysicalCheckTrackingUpdatesCategory string

const (
	CheckTransferPhysicalCheckTrackingUpdatesCategoryInTransit            CheckTransferPhysicalCheckTrackingUpdatesCategory = "in_transit"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryProcessedForDelivery CheckTransferPhysicalCheckTrackingUpdatesCategory = "processed_for_delivery"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryDelivered            CheckTransferPhysicalCheckTrackingUpdatesCategory = "delivered"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryDeliveryIssue        CheckTransferPhysicalCheckTrackingUpdatesCategory = "delivery_issue"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryReturningToSender    CheckTransferPhysicalCheckTrackingUpdatesCategory = "returning_to_sender"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryReturnedToSender     CheckTransferPhysicalCheckTrackingUpdatesCategory = "returned_to_sender"
)

func (r CheckTransferPhysicalCheckTrackingUpdatesCategory) IsKnown() bool {
	switch r {
	case CheckTransferPhysicalCheckTrackingUpdatesCategoryInTransit, CheckTransferPhysicalCheckTrackingUpdatesCategoryProcessedForDelivery, CheckTransferPhysicalCheckTrackingUpdatesCategoryDelivered, CheckTransferPhysicalCheckTrackingUpdatesCategoryDeliveryIssue, CheckTransferPhysicalCheckTrackingUpdatesCategoryReturningToSender, CheckTransferPhysicalCheckTrackingUpdatesCategoryReturnedToSender:
		return true
	}
	return false
}

// If the check cannot be delivered and is returned to an Increase-managed return
// address, this will contain additional details.
type CheckTransferReturnedToSender struct {
	// A scan of the returned check and its envelope. Occasionally, this will include
	// information related to a forwarding address or alternate instructions to process
	// the payment.
	ScanFileID string                            `json:"scan_file_id" api:"required"`
	JSON       checkTransferReturnedToSenderJSON `json:"-"`
}

// checkTransferReturnedToSenderJSON contains the JSON metadata for the struct
// [CheckTransferReturnedToSender]
type checkTransferReturnedToSenderJSON struct {
	ScanFileID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferReturnedToSender) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferReturnedToSenderJSON) RawJSON() string {
	return r.raw
}

// The lifecycle status of the transfer.
type CheckTransferStatus string

const (
	CheckTransferStatusPendingApproval        CheckTransferStatus = "pending_approval"
	CheckTransferStatusCanceled               CheckTransferStatus = "canceled"
	CheckTransferStatusPendingBatchCompleting CheckTransferStatus = "pending_batch_completing"
	CheckTransferStatusPendingSubmission      CheckTransferStatus = "pending_submission"
	CheckTransferStatusPendingReviewing       CheckTransferStatus = "pending_reviewing"
	CheckTransferStatusRequiresAttention      CheckTransferStatus = "requires_attention"
	CheckTransferStatusRejected               CheckTransferStatus = "rejected"
	CheckTransferStatusPendingMailing         CheckTransferStatus = "pending_mailing"
	CheckTransferStatusMailed                 CheckTransferStatus = "mailed"
	CheckTransferStatusDeposited              CheckTransferStatus = "deposited"
	CheckTransferStatusStopped                CheckTransferStatus = "stopped"
	CheckTransferStatusReturned               CheckTransferStatus = "returned"
)

func (r CheckTransferStatus) IsKnown() bool {
	switch r {
	case CheckTransferStatusPendingApproval, CheckTransferStatusCanceled, CheckTransferStatusPendingBatchCompleting, CheckTransferStatusPendingSubmission, CheckTransferStatusPendingReviewing, CheckTransferStatusRequiresAttention, CheckTransferStatusRejected, CheckTransferStatusPendingMailing, CheckTransferStatusMailed, CheckTransferStatusDeposited, CheckTransferStatusStopped, CheckTransferStatusReturned:
		return true
	}
	return false
}

// After a stop-payment is requested on the check, this will contain supplemental
// details.
type CheckTransferStopPaymentRequest struct {
	// The reason why this transfer was stopped.
	Reason CheckTransferStopPaymentRequestReason `json:"reason" api:"required"`
	// The time the stop-payment was requested.
	RequestedAt time.Time `json:"requested_at" api:"required" format:"date-time"`
	// The ID of the check transfer that was stopped.
	TransferID string `json:"transfer_id" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `check_transfer_stop_payment_request`.
	Type        CheckTransferStopPaymentRequestType `json:"type" api:"required"`
	ExtraFields map[string]interface{}              `json:"-" api:"extrafields"`
	JSON        checkTransferStopPaymentRequestJSON `json:"-"`
}

// checkTransferStopPaymentRequestJSON contains the JSON metadata for the struct
// [CheckTransferStopPaymentRequest]
type checkTransferStopPaymentRequestJSON struct {
	Reason      apijson.Field
	RequestedAt apijson.Field
	TransferID  apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CheckTransferStopPaymentRequest) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferStopPaymentRequestJSON) RawJSON() string {
	return r.raw
}

// The reason why this transfer was stopped.
type CheckTransferStopPaymentRequestReason string

const (
	CheckTransferStopPaymentRequestReasonMailDeliveryFailed   CheckTransferStopPaymentRequestReason = "mail_delivery_failed"
	CheckTransferStopPaymentRequestReasonRejectedByIncrease   CheckTransferStopPaymentRequestReason = "rejected_by_increase"
	CheckTransferStopPaymentRequestReasonNotAuthorized        CheckTransferStopPaymentRequestReason = "not_authorized"
	CheckTransferStopPaymentRequestReasonValidUntilDatePassed CheckTransferStopPaymentRequestReason = "valid_until_date_passed"
	CheckTransferStopPaymentRequestReasonUnknown              CheckTransferStopPaymentRequestReason = "unknown"
)

func (r CheckTransferStopPaymentRequestReason) IsKnown() bool {
	switch r {
	case CheckTransferStopPaymentRequestReasonMailDeliveryFailed, CheckTransferStopPaymentRequestReasonRejectedByIncrease, CheckTransferStopPaymentRequestReasonNotAuthorized, CheckTransferStopPaymentRequestReasonValidUntilDatePassed, CheckTransferStopPaymentRequestReasonUnknown:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `check_transfer_stop_payment_request`.
type CheckTransferStopPaymentRequestType string

const (
	CheckTransferStopPaymentRequestTypeCheckTransferStopPaymentRequest CheckTransferStopPaymentRequestType = "check_transfer_stop_payment_request"
)

func (r CheckTransferStopPaymentRequestType) IsKnown() bool {
	switch r {
	case CheckTransferStopPaymentRequestTypeCheckTransferStopPaymentRequest:
		return true
	}
	return false
}

// Once the check has been submitted to our printer, this will contain details
// about the submission. Only available when `fulfillment_method` is equal to
// `physical_check`.
type CheckTransferSubmission struct {
	// The ID of the file corresponding to an image of the check that was mailed, if
	// available.
	PreviewFileID string `json:"preview_file_id" api:"required,nullable"`
	// The address we submitted to the printer. This is what is physically printed on
	// the check.
	SubmittedAddress CheckTransferSubmissionSubmittedAddress `json:"submitted_address" api:"required"`
	// When this check was submitted to our check printer.
	SubmittedAt time.Time `json:"submitted_at" api:"required" format:"date-time"`
	// The tracking number for the check shipment.
	TrackingNumber string                      `json:"tracking_number" api:"required,nullable"`
	ExtraFields    map[string]interface{}      `json:"-" api:"extrafields"`
	JSON           checkTransferSubmissionJSON `json:"-"`
}

// checkTransferSubmissionJSON contains the JSON metadata for the struct
// [CheckTransferSubmission]
type checkTransferSubmissionJSON struct {
	PreviewFileID    apijson.Field
	SubmittedAddress apijson.Field
	SubmittedAt      apijson.Field
	TrackingNumber   apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CheckTransferSubmission) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferSubmissionJSON) RawJSON() string {
	return r.raw
}

// The address we submitted to the printer. This is what is physically printed on
// the check.
type CheckTransferSubmissionSubmittedAddress struct {
	// The submitted address city.
	City string `json:"city" api:"required"`
	// The submitted address line 1.
	Line1 string `json:"line1" api:"required"`
	// The submitted address line 2.
	Line2 string `json:"line2" api:"required,nullable"`
	// The submitted recipient name.
	RecipientName string `json:"recipient_name" api:"required"`
	// The submitted address state.
	State string `json:"state" api:"required"`
	// The submitted address zip.
	Zip  string                                      `json:"zip" api:"required"`
	JSON checkTransferSubmissionSubmittedAddressJSON `json:"-"`
}

// checkTransferSubmissionSubmittedAddressJSON contains the JSON metadata for the
// struct [CheckTransferSubmissionSubmittedAddress]
type checkTransferSubmissionSubmittedAddressJSON struct {
	City          apijson.Field
	Line1         apijson.Field
	Line2         apijson.Field
	RecipientName apijson.Field
	State         apijson.Field
	Zip           apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *CheckTransferSubmissionSubmittedAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferSubmissionSubmittedAddressJSON) RawJSON() string {
	return r.raw
}

// Details relating to the custom fulfillment you will perform. Will be present if
// and only if `fulfillment_method` is equal to `third_party`.
type CheckTransferThirdParty struct {
	// The name that you will print on the check.
	RecipientName string                      `json:"recipient_name" api:"required,nullable"`
	ExtraFields   map[string]interface{}      `json:"-" api:"extrafields"`
	JSON          checkTransferThirdPartyJSON `json:"-"`
}

// checkTransferThirdPartyJSON contains the JSON metadata for the struct
// [CheckTransferThirdParty]
type checkTransferThirdPartyJSON struct {
	RecipientName apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *CheckTransferThirdParty) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r checkTransferThirdPartyJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `check_transfer`.
type CheckTransferType string

const (
	CheckTransferTypeCheckTransfer CheckTransferType = "check_transfer"
)

func (r CheckTransferType) IsKnown() bool {
	switch r {
	case CheckTransferTypeCheckTransfer:
		return true
	}
	return false
}

type CheckTransferNewParams struct {
	// The identifier for the account that will send the transfer.
	AccountID param.Field[string] `json:"account_id" api:"required"`
	// The transfer amount in USD cents.
	Amount param.Field[int64] `json:"amount" api:"required"`
	// Whether Increase will print and mail the check or if you will do it yourself.
	FulfillmentMethod param.Field[CheckTransferNewParamsFulfillmentMethod] `json:"fulfillment_method" api:"required"`
	// The identifier of the Account Number from which to send the transfer and print
	// on the check.
	SourceAccountNumberID param.Field[string] `json:"source_account_number_id" api:"required"`
	// How the account's available balance should be checked. If omitted, the default
	// behavior is `balance_check: full`.
	BalanceCheck param.Field[CheckTransferNewParamsBalanceCheck] `json:"balance_check"`
	// The check number Increase should use for the check. This should not contain
	// leading zeroes and must be unique across the `source_account_number`. If this is
	// omitted, Increase will generate a check number for you.
	CheckNumber param.Field[string] `json:"check_number"`
	// Details relating to the physical check that Increase will print and mail. This
	// is required if `fulfillment_method` is equal to `physical_check`. It must not be
	// included if any other `fulfillment_method` is provided.
	PhysicalCheck param.Field[CheckTransferNewParamsPhysicalCheck] `json:"physical_check"`
	// Whether the transfer requires explicit approval via the dashboard or API.
	RequireApproval param.Field[bool] `json:"require_approval"`
	// Details relating to the custom fulfillment you will perform. This is required if
	// `fulfillment_method` is equal to `third_party`. It must not be included if any
	// other `fulfillment_method` is provided.
	ThirdParty param.Field[CheckTransferNewParamsThirdParty] `json:"third_party"`
	// If provided, the check will be valid on or before this date. After this date,
	// the check transfer will be automatically stopped and deposits will not be
	// accepted. For checks printed by Increase, this date is included on the check as
	// its expiration.
	ValidUntilDate param.Field[time.Time] `json:"valid_until_date" format:"date"`
}

func (r CheckTransferNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether Increase will print and mail the check or if you will do it yourself.
type CheckTransferNewParamsFulfillmentMethod string

const (
	CheckTransferNewParamsFulfillmentMethodPhysicalCheck CheckTransferNewParamsFulfillmentMethod = "physical_check"
	CheckTransferNewParamsFulfillmentMethodThirdParty    CheckTransferNewParamsFulfillmentMethod = "third_party"
)

func (r CheckTransferNewParamsFulfillmentMethod) IsKnown() bool {
	switch r {
	case CheckTransferNewParamsFulfillmentMethodPhysicalCheck, CheckTransferNewParamsFulfillmentMethodThirdParty:
		return true
	}
	return false
}

// How the account's available balance should be checked. If omitted, the default
// behavior is `balance_check: full`.
type CheckTransferNewParamsBalanceCheck string

const (
	CheckTransferNewParamsBalanceCheckFull CheckTransferNewParamsBalanceCheck = "full"
	CheckTransferNewParamsBalanceCheckNone CheckTransferNewParamsBalanceCheck = "none"
)

func (r CheckTransferNewParamsBalanceCheck) IsKnown() bool {
	switch r {
	case CheckTransferNewParamsBalanceCheckFull, CheckTransferNewParamsBalanceCheckNone:
		return true
	}
	return false
}

// Details relating to the physical check that Increase will print and mail. This
// is required if `fulfillment_method` is equal to `physical_check`. It must not be
// included if any other `fulfillment_method` is provided.
type CheckTransferNewParamsPhysicalCheck struct {
	// Details for where Increase will mail the check. When `physical_check_batch_id`
	// is set, the address must match the Physical Check Batch.
	MailingAddress param.Field[CheckTransferNewParamsPhysicalCheckMailingAddress] `json:"mailing_address" api:"required"`
	// The descriptor that will be printed on the memo field on the check.
	Memo param.Field[string] `json:"memo" api:"required"`
	// Identifies who the check is payable to. Each element represents a line. The
	// lines are printed in the Pay to the Order Of section of the check. Up to 4 lines
	// can be provided.
	Payee param.Field[[]CheckTransferNewParamsPhysicalCheckPayee] `json:"payee" api:"required"`
	// Identifies who is paying the check. Each element represents a line. The lines
	// are printed in the top-left corner of the check. Up to 4 lines can be provided.
	Payer param.Field[[]CheckTransferNewParamsPhysicalCheckPayer] `json:"payer" api:"required"`
	// The ID of a File to be attached to the check. This must have
	// `purpose: check_attachment`. For details on pricing and restrictions, see
	// https://increase.com/documentation/originating-checks#printing-checks .
	AttachmentFileID param.Field[string] `json:"attachment_file_id"`
	// The ID of a File to be used as the check voucher image. This must have
	// `purpose: check_voucher_image`. For details on pricing and restrictions, see
	// https://increase.com/documentation/originating-checks#printing-checks .
	CheckVoucherImageFileID param.Field[string] `json:"check_voucher_image_file_id"`
	// A few paragraphs of text printed on the letter included with the check. It can
	// contain at most 22 lines. Paragraphs will wrap at about 120 characters, but
	// depending on your exact message, it might be slightly more or slightly less.
	Note param.Field[string] `json:"note"`
	// The identifier of the Physical Check Batch to mail this check as a part of.
	PhysicalCheckBatchID param.Field[string] `json:"physical_check_batch_id"`
	// Details for where the courier will return the check to if it is unable to be
	// delivered. Defaults to an Increase-owned address that will mark checks as
	// delivery failed and shred them.
	ReturnAddress param.Field[CheckTransferNewParamsPhysicalCheckReturnAddress] `json:"return_address"`
	// A custom name to print above the default return address. Cannot be provided
	// together with `return_address`.
	ReturnAddressName param.Field[string] `json:"return_address_name"`
	// How to ship the check. For details on pricing, timing, and restrictions, see
	// https://increase.com/documentation/originating-checks#printing-checks .
	ShippingMethod param.Field[CheckTransferNewParamsPhysicalCheckShippingMethod] `json:"shipping_method"`
	// The signature that will appear on the check. If not provided, the check will be
	// printed with 'No Signature Required'. At most one of `text` and `image_file_id`
	// may be provided.
	Signature   param.Field[CheckTransferNewParamsPhysicalCheckSignature] `json:"signature"`
	ExtraFields map[string]interface{}                                    `json:"-,extras"`
}

func (r CheckTransferNewParamsPhysicalCheck) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Details for where Increase will mail the check. When `physical_check_batch_id`
// is set, the address must match the Physical Check Batch.
type CheckTransferNewParamsPhysicalCheckMailingAddress struct {
	// The city component of the check's destination address.
	City param.Field[string] `json:"city" api:"required"`
	// The first line of the address component of the check's destination address.
	Line1 param.Field[string] `json:"line1" api:"required"`
	// The name component of the check's destination address.
	Name param.Field[string] `json:"name" api:"required"`
	// The postal code component of the check's destination address.
	PostalCode param.Field[string] `json:"postal_code" api:"required"`
	// The US state component of the check's destination address.
	State param.Field[string] `json:"state" api:"required"`
	// The second line of the address component of the check's destination address.
	Line2 param.Field[string] `json:"line2"`
	// The phone number to associate with the check's destination address. The phone
	// number is only used when `shipping_method` is `fedex_overnight` and will be
	// supplied to FedEx to be used in case of delivery issues.
	Phone param.Field[string] `json:"phone"`
}

func (r CheckTransferNewParamsPhysicalCheckMailingAddress) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CheckTransferNewParamsPhysicalCheckPayee struct {
	// The contents of the line. The content will not wrap.
	Contents param.Field[string] `json:"contents" api:"required"`
}

func (r CheckTransferNewParamsPhysicalCheckPayee) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CheckTransferNewParamsPhysicalCheckPayer struct {
	// The contents of the line. The content will not wrap.
	Contents param.Field[string] `json:"contents" api:"required"`
}

func (r CheckTransferNewParamsPhysicalCheckPayer) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Details for where the courier will return the check to if it is unable to be
// delivered. Defaults to an Increase-owned address that will mark checks as
// delivery failed and shred them.
type CheckTransferNewParamsPhysicalCheckReturnAddress struct {
	// The city of the return address.
	City param.Field[string] `json:"city" api:"required"`
	// The first line of the return address.
	Line1 param.Field[string] `json:"line1" api:"required"`
	// The name of the return address.
	Name param.Field[string] `json:"name" api:"required"`
	// The postal code of the return address.
	PostalCode param.Field[string] `json:"postal_code" api:"required"`
	// The US state of the return address.
	State param.Field[string] `json:"state" api:"required"`
	// The second line of the return address.
	Line2 param.Field[string] `json:"line2"`
	// The phone number to associate with the shipper. The phone number is only used
	// when `shipping_method` is `fedex_overnight` and will be supplied to FedEx to be
	// used in case of delivery issues.
	Phone param.Field[string] `json:"phone"`
}

func (r CheckTransferNewParamsPhysicalCheckReturnAddress) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// How to ship the check. For details on pricing, timing, and restrictions, see
// https://increase.com/documentation/originating-checks#printing-checks .
type CheckTransferNewParamsPhysicalCheckShippingMethod string

const (
	CheckTransferNewParamsPhysicalCheckShippingMethodUspsFirstClass CheckTransferNewParamsPhysicalCheckShippingMethod = "usps_first_class"
	CheckTransferNewParamsPhysicalCheckShippingMethodFedexOvernight CheckTransferNewParamsPhysicalCheckShippingMethod = "fedex_overnight"
)

func (r CheckTransferNewParamsPhysicalCheckShippingMethod) IsKnown() bool {
	switch r {
	case CheckTransferNewParamsPhysicalCheckShippingMethodUspsFirstClass, CheckTransferNewParamsPhysicalCheckShippingMethodFedexOvernight:
		return true
	}
	return false
}

// The signature that will appear on the check. If not provided, the check will be
// printed with 'No Signature Required'. At most one of `text` and `image_file_id`
// may be provided.
type CheckTransferNewParamsPhysicalCheckSignature struct {
	// The ID of a File containing a PNG of the signature. This must have
	// `purpose: check_signature` and be a 1320x120 pixel PNG.
	ImageFileID param.Field[string] `json:"image_file_id"`
	// The text that will appear as the signature on the check in cursive font.
	Text param.Field[string] `json:"text"`
}

func (r CheckTransferNewParamsPhysicalCheckSignature) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Details relating to the custom fulfillment you will perform. This is required if
// `fulfillment_method` is equal to `third_party`. It must not be included if any
// other `fulfillment_method` is provided.
type CheckTransferNewParamsThirdParty struct {
	// The pay-to name you will print on the check. If provided, this is used for
	// [Positive Pay](/documentation/positive-pay). If this is omitted, Increase will
	// be unable to validate the payee name when the check is deposited.
	RecipientName param.Field[string]    `json:"recipient_name"`
	ExtraFields   map[string]interface{} `json:"-,extras"`
}

func (r CheckTransferNewParamsThirdParty) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CheckTransferListParams struct {
	// Filter Check Transfers to those that originated from the specified Account.
	AccountID param.Field[string]                           `query:"account_id"`
	CreatedAt param.Field[CheckTransferListParamsCreatedAt] `query:"created_at"`
	// Return the page of entries after this one.
	Cursor param.Field[string] `query:"cursor"`
	// Filter records to the one with the specified `idempotency_key` you chose for
	// that object. This value is unique across Increase and is used to ensure that a
	// request is only processed once. Learn more about
	// [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey param.Field[string] `query:"idempotency_key"`
	// Limit the size of the list that is returned. The default (and maximum) is 100
	// objects.
	//
	// Defaults to `100`.
	Limit  param.Field[int64]                         `query:"limit"`
	Status param.Field[CheckTransferListParamsStatus] `query:"status"`
}

// URLQuery serializes [CheckTransferListParams]'s query parameters as
// `url.Values`.
func (r CheckTransferListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type CheckTransferListParamsCreatedAt struct {
	// Return results after this [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	After param.Field[time.Time] `query:"after" format:"date-time"`
	// Return results before this [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	Before param.Field[time.Time] `query:"before" format:"date-time"`
	// Return results on or after this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrAfter param.Field[time.Time] `query:"on_or_after" format:"date-time"`
	// Return results on or before this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrBefore param.Field[time.Time] `query:"on_or_before" format:"date-time"`
}

// URLQuery serializes [CheckTransferListParamsCreatedAt]'s query parameters as
// `url.Values`.
func (r CheckTransferListParamsCreatedAt) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type CheckTransferListParamsStatus struct {
	// Filter Check Transfers to those that have the specified status. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In param.Field[[]CheckTransferListParamsStatusIn] `query:"in"`
}

// URLQuery serializes [CheckTransferListParamsStatus]'s query parameters as
// `url.Values`.
func (r CheckTransferListParamsStatus) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type CheckTransferListParamsStatusIn string

const (
	CheckTransferListParamsStatusInPendingApproval   CheckTransferListParamsStatusIn = "pending_approval"
	CheckTransferListParamsStatusInCanceled          CheckTransferListParamsStatusIn = "canceled"
	CheckTransferListParamsStatusInPendingSubmission CheckTransferListParamsStatusIn = "pending_submission"
	CheckTransferListParamsStatusInPendingReviewing  CheckTransferListParamsStatusIn = "pending_reviewing"
	CheckTransferListParamsStatusInRequiresAttention CheckTransferListParamsStatusIn = "requires_attention"
	CheckTransferListParamsStatusInRejected          CheckTransferListParamsStatusIn = "rejected"
	CheckTransferListParamsStatusInPendingMailing    CheckTransferListParamsStatusIn = "pending_mailing"
	CheckTransferListParamsStatusInMailed            CheckTransferListParamsStatusIn = "mailed"
	CheckTransferListParamsStatusInDeposited         CheckTransferListParamsStatusIn = "deposited"
	CheckTransferListParamsStatusInStopped           CheckTransferListParamsStatusIn = "stopped"
	CheckTransferListParamsStatusInReturned          CheckTransferListParamsStatusIn = "returned"
)

func (r CheckTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case CheckTransferListParamsStatusInPendingApproval, CheckTransferListParamsStatusInCanceled, CheckTransferListParamsStatusInPendingSubmission, CheckTransferListParamsStatusInPendingReviewing, CheckTransferListParamsStatusInRequiresAttention, CheckTransferListParamsStatusInRejected, CheckTransferListParamsStatusInPendingMailing, CheckTransferListParamsStatusInMailed, CheckTransferListParamsStatusInDeposited, CheckTransferListParamsStatusInStopped, CheckTransferListParamsStatusInReturned:
		return true
	}
	return false
}

type CheckTransferStopPaymentParams struct {
	// The reason why this transfer should be stopped.
	Reason param.Field[CheckTransferStopPaymentParamsReason] `json:"reason"`
}

func (r CheckTransferStopPaymentParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The reason why this transfer should be stopped.
type CheckTransferStopPaymentParamsReason string

const (
	CheckTransferStopPaymentParamsReasonMailDeliveryFailed   CheckTransferStopPaymentParamsReason = "mail_delivery_failed"
	CheckTransferStopPaymentParamsReasonNotAuthorized        CheckTransferStopPaymentParamsReason = "not_authorized"
	CheckTransferStopPaymentParamsReasonValidUntilDatePassed CheckTransferStopPaymentParamsReason = "valid_until_date_passed"
	CheckTransferStopPaymentParamsReasonUnknown              CheckTransferStopPaymentParamsReason = "unknown"
)

func (r CheckTransferStopPaymentParamsReason) IsKnown() bool {
	switch r {
	case CheckTransferStopPaymentParamsReasonMailDeliveryFailed, CheckTransferStopPaymentParamsReasonNotAuthorized, CheckTransferStopPaymentParamsReasonValidUntilDatePassed, CheckTransferStopPaymentParamsReasonUnknown:
		return true
	}
	return false
}
