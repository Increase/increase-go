// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package increase

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/Increase/increase-go/internal/apijson"
	"github.com/Increase/increase-go/internal/param"
	"github.com/Increase/increase-go/internal/requestconfig"
	"github.com/Increase/increase-go/option"
)

// RealTimeDecisionService contains methods and other services that help with
// interacting with the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRealTimeDecisionService] method instead.
type RealTimeDecisionService struct {
	Options []option.RequestOption
}

// NewRealTimeDecisionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewRealTimeDecisionService(opts ...option.RequestOption) (r *RealTimeDecisionService) {
	r = &RealTimeDecisionService{}
	r.Options = opts
	return
}

// Retrieve a Real-Time Decision
func (r *RealTimeDecisionService) Get(ctx context.Context, realTimeDecisionID string, opts ...option.RequestOption) (res *RealTimeDecision, err error) {
	opts = slices.Concat(r.Options, opts)
	if realTimeDecisionID == "" {
		err = errors.New("missing required real_time_decision_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("real_time_decisions/%s", realTimeDecisionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Action a Real-Time Decision
func (r *RealTimeDecisionService) Action(ctx context.Context, realTimeDecisionID string, body RealTimeDecisionActionParams, opts ...option.RequestOption) (res *RealTimeDecision, err error) {
	opts = slices.Concat(r.Options, opts)
	if realTimeDecisionID == "" {
		err = errors.New("missing required real_time_decision_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("real_time_decisions/%s/action", realTimeDecisionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Real Time Decisions are created when your application needs to take action in
// real-time to some event such as a card authorization. For more information, see
// our
// [Real-Time Decisions guide](https://increase.com/documentation/real-time-decisions).
type RealTimeDecision struct {
	// The Real-Time Decision identifier.
	ID string `json:"id" api:"required"`
	// Fields related to a 3DS authentication attempt.
	CardAuthentication RealTimeDecisionCardAuthentication `json:"card_authentication" api:"required,nullable"`
	// Fields related to a 3DS authentication challenge.
	CardAuthenticationChallenge RealTimeDecisionCardAuthenticationChallenge `json:"card_authentication_challenge" api:"required,nullable"`
	// Fields related to a card authorization.
	CardAuthorization RealTimeDecisionCardAuthorization `json:"card_authorization" api:"required,nullable"`
	// Fields related to a card balance inquiry.
	CardBalanceInquiry RealTimeDecisionCardBalanceInquiry `json:"card_balance_inquiry" api:"required,nullable"`
	// The category of the Real-Time Decision.
	Category RealTimeDecisionCategory `json:"category" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Real-Time Decision was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Fields related to a digital wallet authentication attempt.
	DigitalWalletAuthentication RealTimeDecisionDigitalWalletAuthentication `json:"digital_wallet_authentication" api:"required,nullable"`
	// Fields related to a digital wallet token provisioning attempt.
	DigitalWalletToken RealTimeDecisionDigitalWalletToken `json:"digital_wallet_token" api:"required,nullable"`
	// The status of the Real-Time Decision.
	Status RealTimeDecisionStatus `json:"status" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// your application can no longer respond to the Real-Time Decision.
	TimeoutAt time.Time `json:"timeout_at" api:"required" format:"date-time"`
	// A constant representing the object's type. For this resource it will always be
	// `real_time_decision`.
	Type        RealTimeDecisionType   `json:"type" api:"required"`
	ExtraFields map[string]interface{} `json:"-" api:"extrafields"`
	JSON        realTimeDecisionJSON   `json:"-"`
}

// realTimeDecisionJSON contains the JSON metadata for the struct
// [RealTimeDecision]
type realTimeDecisionJSON struct {
	ID                          apijson.Field
	CardAuthentication          apijson.Field
	CardAuthenticationChallenge apijson.Field
	CardAuthorization           apijson.Field
	CardBalanceInquiry          apijson.Field
	Category                    apijson.Field
	CreatedAt                   apijson.Field
	DigitalWalletAuthentication apijson.Field
	DigitalWalletToken          apijson.Field
	Status                      apijson.Field
	TimeoutAt                   apijson.Field
	Type                        apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *RealTimeDecision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionJSON) RawJSON() string {
	return r.raw
}

// Fields related to a 3DS authentication attempt.
type RealTimeDecisionCardAuthentication struct {
	// A unique identifier assigned by the Access Control Server (us) for this
	// transaction.
	AccessControlServerTransactionIdentifier string `json:"access_control_server_transaction_identifier" api:"required"`
	// The identifier of the Account the card belongs to.
	AccountID string `json:"account_id" api:"required"`
	// The city of the cardholder billing address associated with the card used for
	// this purchase.
	BillingAddressCity string `json:"billing_address_city" api:"required,nullable"`
	// The country of the cardholder billing address associated with the card used for
	// this purchase.
	BillingAddressCountry string `json:"billing_address_country" api:"required,nullable"`
	// The first line of the cardholder billing address associated with the card used
	// for this purchase.
	BillingAddressLine1 string `json:"billing_address_line1" api:"required,nullable"`
	// The second line of the cardholder billing address associated with the card used
	// for this purchase.
	BillingAddressLine2 string `json:"billing_address_line2" api:"required,nullable"`
	// The third line of the cardholder billing address associated with the card used
	// for this purchase.
	BillingAddressLine3 string `json:"billing_address_line3" api:"required,nullable"`
	// The postal code of the cardholder billing address associated with the card used
	// for this purchase.
	BillingAddressPostalCode string `json:"billing_address_postal_code" api:"required,nullable"`
	// The US state of the cardholder billing address associated with the card used for
	// this purchase.
	BillingAddressState string `json:"billing_address_state" api:"required,nullable"`
	// The identifier of the Card.
	CardID string `json:"card_id" api:"required"`
	// The email address of the cardholder.
	CardholderEmail string `json:"cardholder_email" api:"required,nullable"`
	// The name of the cardholder.
	CardholderName string `json:"cardholder_name" api:"required,nullable"`
	// Whether or not the authentication attempt was approved.
	Decision RealTimeDecisionCardAuthenticationDecision `json:"decision" api:"required,nullable"`
	// The device channel of the card authentication attempt.
	DeviceChannel RealTimeDecisionCardAuthenticationDeviceChannel `json:"device_channel" api:"required"`
	// A unique identifier assigned by the Directory Server (the card network) for this
	// transaction.
	DirectoryServerTransactionIdentifier string `json:"directory_server_transaction_identifier" api:"required"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id" api:"required,nullable"`
	// The Merchant Category Code (commonly abbreviated as MCC) of the merchant the
	// card is transacting with.
	MerchantCategoryCode string `json:"merchant_category_code" api:"required,nullable"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country" api:"required,nullable"`
	// The name of the merchant.
	MerchantName string `json:"merchant_name" api:"required,nullable"`
	// The message category of the card authentication attempt.
	MessageCategory RealTimeDecisionCardAuthenticationMessageCategory `json:"message_category" api:"required"`
	// The ID of a prior Card Authentication that the requestor used to authenticate
	// this cardholder for a previous transaction.
	PriorAuthenticatedCardPaymentID string `json:"prior_authenticated_card_payment_id" api:"required,nullable"`
	// The 3DS requestor authentication indicator describes why the authentication
	// attempt is performed, such as for a recurring transaction.
	RequestorAuthenticationIndicator RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator `json:"requestor_authentication_indicator" api:"required,nullable"`
	// Indicates whether a challenge is requested for this transaction.
	RequestorChallengeIndicator RealTimeDecisionCardAuthenticationRequestorChallengeIndicator `json:"requestor_challenge_indicator" api:"required,nullable"`
	// The name of the 3DS requestor.
	RequestorName string `json:"requestor_name" api:"required"`
	// The URL of the 3DS requestor.
	RequestorURL string `json:"requestor_url" api:"required"`
	// The city of the shipping address associated with this purchase.
	ShippingAddressCity string `json:"shipping_address_city" api:"required,nullable"`
	// The country of the shipping address associated with this purchase.
	ShippingAddressCountry string `json:"shipping_address_country" api:"required,nullable"`
	// The first line of the shipping address associated with this purchase.
	ShippingAddressLine1 string `json:"shipping_address_line1" api:"required,nullable"`
	// The second line of the shipping address associated with this purchase.
	ShippingAddressLine2 string `json:"shipping_address_line2" api:"required,nullable"`
	// The third line of the shipping address associated with this purchase.
	ShippingAddressLine3 string `json:"shipping_address_line3" api:"required,nullable"`
	// The postal code of the shipping address associated with this purchase.
	ShippingAddressPostalCode string `json:"shipping_address_postal_code" api:"required,nullable"`
	// The US state of the shipping address associated with this purchase.
	ShippingAddressState string `json:"shipping_address_state" api:"required,nullable"`
	// A unique identifier assigned by the 3DS Server initiating the authentication
	// attempt for this transaction.
	ThreeDSecureServerTransactionIdentifier string `json:"three_d_secure_server_transaction_identifier" api:"required"`
	// The identifier of the Card Payment this authentication attempt will belong to.
	// Available in the API once the card authentication has completed.
	UpcomingCardPaymentID string                                 `json:"upcoming_card_payment_id" api:"required"`
	JSON                  realTimeDecisionCardAuthenticationJSON `json:"-"`
}

// realTimeDecisionCardAuthenticationJSON contains the JSON metadata for the struct
// [RealTimeDecisionCardAuthentication]
type realTimeDecisionCardAuthenticationJSON struct {
	AccessControlServerTransactionIdentifier apijson.Field
	AccountID                                apijson.Field
	BillingAddressCity                       apijson.Field
	BillingAddressCountry                    apijson.Field
	BillingAddressLine1                      apijson.Field
	BillingAddressLine2                      apijson.Field
	BillingAddressLine3                      apijson.Field
	BillingAddressPostalCode                 apijson.Field
	BillingAddressState                      apijson.Field
	CardID                                   apijson.Field
	CardholderEmail                          apijson.Field
	CardholderName                           apijson.Field
	Decision                                 apijson.Field
	DeviceChannel                            apijson.Field
	DirectoryServerTransactionIdentifier     apijson.Field
	MerchantAcceptorID                       apijson.Field
	MerchantCategoryCode                     apijson.Field
	MerchantCountry                          apijson.Field
	MerchantName                             apijson.Field
	MessageCategory                          apijson.Field
	PriorAuthenticatedCardPaymentID          apijson.Field
	RequestorAuthenticationIndicator         apijson.Field
	RequestorChallengeIndicator              apijson.Field
	RequestorName                            apijson.Field
	RequestorURL                             apijson.Field
	ShippingAddressCity                      apijson.Field
	ShippingAddressCountry                   apijson.Field
	ShippingAddressLine1                     apijson.Field
	ShippingAddressLine2                     apijson.Field
	ShippingAddressLine3                     apijson.Field
	ShippingAddressPostalCode                apijson.Field
	ShippingAddressState                     apijson.Field
	ThreeDSecureServerTransactionIdentifier  apijson.Field
	UpcomingCardPaymentID                    apijson.Field
	raw                                      string
	ExtraFields                              map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthentication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthenticationJSON) RawJSON() string {
	return r.raw
}

// Whether or not the authentication attempt was approved.
type RealTimeDecisionCardAuthenticationDecision string

const (
	RealTimeDecisionCardAuthenticationDecisionApprove   RealTimeDecisionCardAuthenticationDecision = "approve"
	RealTimeDecisionCardAuthenticationDecisionChallenge RealTimeDecisionCardAuthenticationDecision = "challenge"
	RealTimeDecisionCardAuthenticationDecisionDeny      RealTimeDecisionCardAuthenticationDecision = "deny"
)

func (r RealTimeDecisionCardAuthenticationDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationDecisionApprove, RealTimeDecisionCardAuthenticationDecisionChallenge, RealTimeDecisionCardAuthenticationDecisionDeny:
		return true
	}
	return false
}

// The device channel of the card authentication attempt.
type RealTimeDecisionCardAuthenticationDeviceChannel struct {
	// Fields specific to the browser device channel.
	Browser RealTimeDecisionCardAuthenticationDeviceChannelBrowser `json:"browser" api:"required,nullable"`
	// The category of the device channel.
	Category RealTimeDecisionCardAuthenticationDeviceChannelCategory `json:"category" api:"required"`
	// Fields specific to merchant initiated transactions.
	MerchantInitiated RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiated `json:"merchant_initiated" api:"required,nullable"`
	JSON              realTimeDecisionCardAuthenticationDeviceChannelJSON              `json:"-"`
}

// realTimeDecisionCardAuthenticationDeviceChannelJSON contains the JSON metadata
// for the struct [RealTimeDecisionCardAuthenticationDeviceChannel]
type realTimeDecisionCardAuthenticationDeviceChannelJSON struct {
	Browser           apijson.Field
	Category          apijson.Field
	MerchantInitiated apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthenticationDeviceChannel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthenticationDeviceChannelJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the browser device channel.
type RealTimeDecisionCardAuthenticationDeviceChannelBrowser struct {
	// The accept header from the cardholder's browser.
	AcceptHeader string `json:"accept_header" api:"required,nullable"`
	// The IP address of the cardholder's browser.
	IPAddress string `json:"ip_address" api:"required,nullable"`
	// Whether JavaScript is enabled in the cardholder's browser.
	JavascriptEnabled RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled `json:"javascript_enabled" api:"required,nullable"`
	// The language of the cardholder's browser.
	Language string `json:"language" api:"required,nullable"`
	// The user agent of the cardholder's browser.
	UserAgent string                                                     `json:"user_agent" api:"required,nullable"`
	JSON      realTimeDecisionCardAuthenticationDeviceChannelBrowserJSON `json:"-"`
}

// realTimeDecisionCardAuthenticationDeviceChannelBrowserJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardAuthenticationDeviceChannelBrowser]
type realTimeDecisionCardAuthenticationDeviceChannelBrowserJSON struct {
	AcceptHeader      apijson.Field
	IPAddress         apijson.Field
	JavascriptEnabled apijson.Field
	Language          apijson.Field
	UserAgent         apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthenticationDeviceChannelBrowser) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthenticationDeviceChannelBrowserJSON) RawJSON() string {
	return r.raw
}

// Whether JavaScript is enabled in the cardholder's browser.
type RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled string

const (
	RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabledEnabled  RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled = "enabled"
	RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabledDisabled RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled = "disabled"
)

func (r RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabledEnabled, RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabledDisabled:
		return true
	}
	return false
}

// The category of the device channel.
type RealTimeDecisionCardAuthenticationDeviceChannelCategory string

const (
	RealTimeDecisionCardAuthenticationDeviceChannelCategoryApp                       RealTimeDecisionCardAuthenticationDeviceChannelCategory = "app"
	RealTimeDecisionCardAuthenticationDeviceChannelCategoryBrowser                   RealTimeDecisionCardAuthenticationDeviceChannelCategory = "browser"
	RealTimeDecisionCardAuthenticationDeviceChannelCategoryThreeDSRequestorInitiated RealTimeDecisionCardAuthenticationDeviceChannelCategory = "three_ds_requestor_initiated"
)

func (r RealTimeDecisionCardAuthenticationDeviceChannelCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationDeviceChannelCategoryApp, RealTimeDecisionCardAuthenticationDeviceChannelCategoryBrowser, RealTimeDecisionCardAuthenticationDeviceChannelCategoryThreeDSRequestorInitiated:
		return true
	}
	return false
}

// Fields specific to merchant initiated transactions.
type RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiated struct {
	// The merchant initiated indicator for the transaction.
	Indicator RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator `json:"indicator" api:"required"`
	JSON      realTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedJSON      `json:"-"`
}

// realTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedJSON contains
// the JSON metadata for the struct
// [RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiated]
type realTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedJSON struct {
	Indicator   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiated) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedJSON) RawJSON() string {
	return r.raw
}

// The merchant initiated indicator for the transaction.
type RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator string

const (
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorRecurringTransaction            RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "recurring_transaction"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorInstallmentTransaction          RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "installment_transaction"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAddCard                         RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "add_card"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMaintainCardInformation         RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "maintain_card_information"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAccountVerification             RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "account_verification"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitDelayedShipment            RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "split_delayed_shipment"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTopUp                           RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "top_up"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMailOrder                       RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "mail_order"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTelephoneOrder                  RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "telephone_order"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorWhitelistStatusCheck            RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "whitelist_status_check"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorOtherPayment                    RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "other_payment"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorBillingAgreement                RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "billing_agreement"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDeviceBindingStatusCheck        RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "device_binding_status_check"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorCardSecurityCodeStatusCheck     RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "card_security_code_status_check"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDelayedShipment                 RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "delayed_shipment"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitPayment                    RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "split_payment"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialDeletion          RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "fido_credential_deletion"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialRegistration      RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "fido_credential_registration"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDecoupledAuthenticationFallback RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "decoupled_authentication_fallback"
)

func (r RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorRecurringTransaction, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorInstallmentTransaction, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAddCard, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMaintainCardInformation, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAccountVerification, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitDelayedShipment, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTopUp, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMailOrder, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTelephoneOrder, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorWhitelistStatusCheck, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorOtherPayment, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorBillingAgreement, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDeviceBindingStatusCheck, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorCardSecurityCodeStatusCheck, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDelayedShipment, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitPayment, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialDeletion, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialRegistration, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDecoupledAuthenticationFallback:
		return true
	}
	return false
}

// The message category of the card authentication attempt.
type RealTimeDecisionCardAuthenticationMessageCategory struct {
	// The category of the card authentication attempt.
	Category RealTimeDecisionCardAuthenticationMessageCategoryCategory `json:"category" api:"required"`
	// Fields specific to non-payment authentication attempts.
	NonPayment RealTimeDecisionCardAuthenticationMessageCategoryNonPayment `json:"non_payment" api:"required,nullable"`
	// Fields specific to payment authentication attempts.
	Payment RealTimeDecisionCardAuthenticationMessageCategoryPayment `json:"payment" api:"required,nullable"`
	JSON    realTimeDecisionCardAuthenticationMessageCategoryJSON    `json:"-"`
}

// realTimeDecisionCardAuthenticationMessageCategoryJSON contains the JSON metadata
// for the struct [RealTimeDecisionCardAuthenticationMessageCategory]
type realTimeDecisionCardAuthenticationMessageCategoryJSON struct {
	Category    apijson.Field
	NonPayment  apijson.Field
	Payment     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthenticationMessageCategory) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthenticationMessageCategoryJSON) RawJSON() string {
	return r.raw
}

// The category of the card authentication attempt.
type RealTimeDecisionCardAuthenticationMessageCategoryCategory string

const (
	RealTimeDecisionCardAuthenticationMessageCategoryCategoryPaymentAuthentication    RealTimeDecisionCardAuthenticationMessageCategoryCategory = "payment_authentication"
	RealTimeDecisionCardAuthenticationMessageCategoryCategoryNonPaymentAuthentication RealTimeDecisionCardAuthenticationMessageCategoryCategory = "non_payment_authentication"
)

func (r RealTimeDecisionCardAuthenticationMessageCategoryCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationMessageCategoryCategoryPaymentAuthentication, RealTimeDecisionCardAuthenticationMessageCategoryCategoryNonPaymentAuthentication:
		return true
	}
	return false
}

// Fields specific to non-payment authentication attempts.
type RealTimeDecisionCardAuthenticationMessageCategoryNonPayment struct {
	JSON realTimeDecisionCardAuthenticationMessageCategoryNonPaymentJSON `json:"-"`
}

// realTimeDecisionCardAuthenticationMessageCategoryNonPaymentJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardAuthenticationMessageCategoryNonPayment]
type realTimeDecisionCardAuthenticationMessageCategoryNonPaymentJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthenticationMessageCategoryNonPayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthenticationMessageCategoryNonPaymentJSON) RawJSON() string {
	return r.raw
}

// Fields specific to payment authentication attempts.
type RealTimeDecisionCardAuthenticationMessageCategoryPayment struct {
	// The purchase amount in minor units.
	PurchaseAmount int64 `json:"purchase_amount" api:"required"`
	// The purchase amount in the cardholder's currency (i.e., USD) estimated using
	// daily conversion rates from the card network.
	PurchaseAmountCardholderEstimated int64 `json:"purchase_amount_cardholder_estimated" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// authentication attempt's purchase currency.
	PurchaseCurrency string `json:"purchase_currency" api:"required"`
	// The type of transaction being authenticated.
	TransactionType RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType `json:"transaction_type" api:"required,nullable"`
	JSON            realTimeDecisionCardAuthenticationMessageCategoryPaymentJSON            `json:"-"`
}

// realTimeDecisionCardAuthenticationMessageCategoryPaymentJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardAuthenticationMessageCategoryPayment]
type realTimeDecisionCardAuthenticationMessageCategoryPaymentJSON struct {
	PurchaseAmount                    apijson.Field
	PurchaseAmountCardholderEstimated apijson.Field
	PurchaseCurrency                  apijson.Field
	TransactionType                   apijson.Field
	raw                               string
	ExtraFields                       map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthenticationMessageCategoryPayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthenticationMessageCategoryPaymentJSON) RawJSON() string {
	return r.raw
}

// The type of transaction being authenticated.
type RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType string

const (
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeGoodsServicePurchase     RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "goods_service_purchase"
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeCheckAcceptance          RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "check_acceptance"
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeAccountFunding           RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "account_funding"
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeQuasiCashTransaction     RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "quasi_cash_transaction"
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypePrepaidActivationAndLoad RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "prepaid_activation_and_load"
)

func (r RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeGoodsServicePurchase, RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeCheckAcceptance, RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeAccountFunding, RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeQuasiCashTransaction, RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypePrepaidActivationAndLoad:
		return true
	}
	return false
}

// The 3DS requestor authentication indicator describes why the authentication
// attempt is performed, such as for a recurring transaction.
type RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator string

const (
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorPaymentTransaction             RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "payment_transaction"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorRecurringTransaction           RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "recurring_transaction"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorInstallmentTransaction         RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "installment_transaction"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorAddCard                        RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "add_card"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorMaintainCard                   RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "maintain_card"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorEmvTokenCardholderVerification RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "emv_token_cardholder_verification"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorBillingAgreement               RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "billing_agreement"
)

func (r RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorPaymentTransaction, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorRecurringTransaction, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorInstallmentTransaction, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorAddCard, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorMaintainCard, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorEmvTokenCardholderVerification, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorBillingAgreement:
		return true
	}
	return false
}

// Indicates whether a challenge is requested for this transaction.
type RealTimeDecisionCardAuthenticationRequestorChallengeIndicator string

const (
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoPreference                                                       RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_preference"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequested                                               RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequested3DSRequestorPreference                           RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "challenge_requested_3ds_requestor_preference"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequestedMandate                                          RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "challenge_requested_mandate"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedTransactionalRiskAnalysisAlreadyPerformed      RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_transactional_risk_analysis_already_performed"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedDataShareOnly                                  RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_data_share_only"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedStrongConsumerAuthenticationAlreadyPerformed   RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_strong_consumer_authentication_already_performed"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedUtilizeWhitelistExemptionIfNoChallengeRequired RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_utilize_whitelist_exemption_if_no_challenge_required"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequestedWhitelistPromptRequestedIfChallengeRequired      RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "challenge_requested_whitelist_prompt_requested_if_challenge_required"
)

func (r RealTimeDecisionCardAuthenticationRequestorChallengeIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoPreference, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequested, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequested3DSRequestorPreference, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequestedMandate, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedTransactionalRiskAnalysisAlreadyPerformed, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedDataShareOnly, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedStrongConsumerAuthenticationAlreadyPerformed, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedUtilizeWhitelistExemptionIfNoChallengeRequired, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequestedWhitelistPromptRequestedIfChallengeRequired:
		return true
	}
	return false
}

// Fields related to a 3DS authentication challenge.
type RealTimeDecisionCardAuthenticationChallenge struct {
	// The identifier of the Account the card belongs to.
	AccountID string `json:"account_id" api:"required"`
	// The identifier of the Card that is being authenticated.
	CardID string `json:"card_id" api:"required"`
	// The identifier of the Card Payment this authentication challenge attempt belongs
	// to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The one-time code delivered to the cardholder.
	OneTimeCode string `json:"one_time_code" api:"required"`
	// Whether or not the challenge was delivered to the cardholder.
	Result RealTimeDecisionCardAuthenticationChallengeResult `json:"result" api:"required,nullable"`
	JSON   realTimeDecisionCardAuthenticationChallengeJSON   `json:"-"`
}

// realTimeDecisionCardAuthenticationChallengeJSON contains the JSON metadata for
// the struct [RealTimeDecisionCardAuthenticationChallenge]
type realTimeDecisionCardAuthenticationChallengeJSON struct {
	AccountID     apijson.Field
	CardID        apijson.Field
	CardPaymentID apijson.Field
	OneTimeCode   apijson.Field
	Result        apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthenticationChallenge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthenticationChallengeJSON) RawJSON() string {
	return r.raw
}

// Whether or not the challenge was delivered to the cardholder.
type RealTimeDecisionCardAuthenticationChallengeResult string

const (
	RealTimeDecisionCardAuthenticationChallengeResultSuccess RealTimeDecisionCardAuthenticationChallengeResult = "success"
	RealTimeDecisionCardAuthenticationChallengeResultFailure RealTimeDecisionCardAuthenticationChallengeResult = "failure"
)

func (r RealTimeDecisionCardAuthenticationChallengeResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationChallengeResultSuccess, RealTimeDecisionCardAuthenticationChallengeResultFailure:
		return true
	}
	return false
}

// Fields related to a card authorization.
type RealTimeDecisionCardAuthorization struct {
	// The identifier of the Account the authorization will debit.
	AccountID string `json:"account_id" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts RealTimeDecisionCardAuthorizationAdditionalAmounts `json:"additional_amounts" api:"required"`
	// Present if and only if `decision` is `approve`. Contains information related to
	// the approval of the authorization.
	Approval RealTimeDecisionCardAuthorizationApproval `json:"approval" api:"required,nullable"`
	// The identifier of the Card that is being authorized.
	CardID string `json:"card_id" api:"required"`
	// Whether or not the authorization was approved.
	Decision RealTimeDecisionCardAuthorizationDecision `json:"decision" api:"required,nullable"`
	// Present if and only if `decision` is `decline`. Contains information related to
	// the reason the authorization was declined.
	Decline RealTimeDecisionCardAuthorizationDecline `json:"decline" api:"required,nullable"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID string `json:"digital_wallet_token_id" api:"required,nullable"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction RealTimeDecisionCardAuthorizationDirection `json:"direction" api:"required"`
	// The healthcare-related fields for this authorization. Only present for specific
	// programs.
	Healthcare RealTimeDecisionCardAuthorizationHealthcare `json:"healthcare" api:"required,nullable"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id" api:"required"`
	// The Merchant Category Code (commonly abbreviated as MCC) of the merchant the
	// card is transacting with.
	MerchantCategoryCode string `json:"merchant_category_code" api:"required"`
	// The city the merchant resides in.
	MerchantCity string `json:"merchant_city" api:"required,nullable"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country" api:"required"`
	// The merchant descriptor of the merchant the card is transacting with.
	MerchantDescriptor string `json:"merchant_descriptor" api:"required"`
	// The merchant's postal code. For US merchants this is either a 5-digit or 9-digit
	// ZIP code, where the first 5 and last 4 are separated by a dash.
	MerchantPostalCode string `json:"merchant_postal_code" api:"required,nullable"`
	// The state the merchant resides in.
	MerchantState string `json:"merchant_state" api:"required,nullable"`
	// Fields specific to the `network`.
	NetworkDetails RealTimeDecisionCardAuthorizationNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers RealTimeDecisionCardAuthorizationNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// The identifier of the Card Payment containing the original authorization or card
	// validation this transaction references. For a merchant-initiated transaction,
	// this is the Card Payment from when the card was first stored, which is typically
	// where the CVV2 was verified. The reference this is derived from is supplied by
	// the merchant or their acquirer, so it is not guaranteed to be present.
	OriginalCardPaymentID string `json:"original_card_payment_id" api:"required,nullable"`
	// Whether or not the authorization supports partial approvals.
	PartialApprovalCapability RealTimeDecisionCardAuthorizationPartialApprovalCapability `json:"partial_approval_capability" api:"required"`
	// If the authorization was made in-person with a physical card, the Physical Card
	// that was used.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The amount of the attempted authorization in the currency the card user sees at
	// the time of purchase, in the minor unit of that currency. For dollars, for
	// example, this is cents.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the currency the
	// user sees at the time of purchase.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// The processing category describes the intent behind the authorization, such as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory RealTimeDecisionCardAuthorizationProcessingCategory `json:"processing_category" api:"required"`
	// Fields specific to the type of request, such as an incremental authorization.
	RequestDetails RealTimeDecisionCardAuthorizationRequestDetails `json:"request_details" api:"required"`
	// The amount of the attempted authorization in the currency it will be settled in.
	// This currency is the same as that of the Account the card belongs to.
	SettlementAmount int64 `json:"settlement_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the currency the
	// transaction will be settled in.
	SettlementCurrency string `json:"settlement_currency" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// The identifier of the Card Payment this authorization will belong to. Available
	// in the API once the card authorization has completed.
	UpcomingCardPaymentID string `json:"upcoming_card_payment_id" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification RealTimeDecisionCardAuthorizationVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                        `json:"-" api:"extrafields"`
	JSON         realTimeDecisionCardAuthorizationJSON         `json:"-"`
}

// realTimeDecisionCardAuthorizationJSON contains the JSON metadata for the struct
// [RealTimeDecisionCardAuthorization]
type realTimeDecisionCardAuthorizationJSON struct {
	AccountID                 apijson.Field
	AdditionalAmounts         apijson.Field
	Approval                  apijson.Field
	CardID                    apijson.Field
	Decision                  apijson.Field
	Decline                   apijson.Field
	DigitalWalletTokenID      apijson.Field
	Direction                 apijson.Field
	Healthcare                apijson.Field
	MerchantAcceptorID        apijson.Field
	MerchantCategoryCode      apijson.Field
	MerchantCity              apijson.Field
	MerchantCountry           apijson.Field
	MerchantDescriptor        apijson.Field
	MerchantPostalCode        apijson.Field
	MerchantState             apijson.Field
	NetworkDetails            apijson.Field
	NetworkIdentifiers        apijson.Field
	NetworkRiskScore          apijson.Field
	OriginalCardPaymentID     apijson.Field
	PartialApprovalCapability apijson.Field
	PhysicalCardID            apijson.Field
	PresentmentAmount         apijson.Field
	PresentmentCurrency       apijson.Field
	ProcessingCategory        apijson.Field
	RequestDetails            apijson.Field
	SettlementAmount          apijson.Field
	SettlementCurrency        apijson.Field
	TerminalID                apijson.Field
	UpcomingCardPaymentID     apijson.Field
	Verification              apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorization) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationJSON) RawJSON() string {
	return r.raw
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type RealTimeDecisionCardAuthorizationAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic RealTimeDecisionCardAuthorizationAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental RealTimeDecisionCardAuthorizationAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original RealTimeDecisionCardAuthorizationAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription RealTimeDecisionCardAuthorizationAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge RealTimeDecisionCardAuthorizationAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative RealTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare RealTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit RealTimeDecisionCardAuthorizationAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown RealTimeDecisionCardAuthorizationAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision RealTimeDecisionCardAuthorizationAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   realTimeDecisionCardAuthorizationAdditionalAmountsJSON   `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardAuthorizationAdditionalAmounts]
type realTimeDecisionCardAuthorizationAdditionalAmountsJSON struct {
	Clinic          apijson.Field
	Dental          apijson.Field
	Original        apijson.Field
	Prescription    apijson.Field
	Surcharge       apijson.Field
	TotalCumulative apijson.Field
	TotalHealthcare apijson.Field
	Transit         apijson.Field
	Unknown         apijson.Field
	Vision          apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type RealTimeDecisionCardAuthorizationAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsClinicJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsClinicJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsClinic]
type realTimeDecisionCardAuthorizationAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type RealTimeDecisionCardAuthorizationAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsDentalJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsDentalJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsDental]
type realTimeDecisionCardAuthorizationAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type RealTimeDecisionCardAuthorizationAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                         `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsOriginalJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsOriginalJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsOriginal]
type realTimeDecisionCardAuthorizationAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type RealTimeDecisionCardAuthorizationAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                             `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsPrescriptionJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsPrescriptionJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsPrescription]
type realTimeDecisionCardAuthorizationAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type RealTimeDecisionCardAuthorizationAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                          `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsSurchargeJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsSurchargeJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsSurcharge]
type realTimeDecisionCardAuthorizationAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type RealTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulativeJSON contains
// the JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulative]
type realTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type RealTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcareJSON contains
// the JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcare]
type realTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type RealTimeDecisionCardAuthorizationAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsTransitJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsTransitJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsTransit]
type realTimeDecisionCardAuthorizationAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type RealTimeDecisionCardAuthorizationAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsUnknownJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsUnknownJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsUnknown]
type realTimeDecisionCardAuthorizationAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type RealTimeDecisionCardAuthorizationAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     realTimeDecisionCardAuthorizationAdditionalAmountsVisionJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationAdditionalAmountsVisionJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardAuthorizationAdditionalAmountsVision]
type realTimeDecisionCardAuthorizationAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// Present if and only if `decision` is `approve`. Contains information related to
// the approval of the authorization.
type RealTimeDecisionCardAuthorizationApproval struct {
	// If the authorization was partially approved, this field contains the approved
	// amount in the minor unit of the settlement currency.
	PartialAmount int64                                         `json:"partial_amount" api:"required,nullable"`
	JSON          realTimeDecisionCardAuthorizationApprovalJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationApprovalJSON contains the JSON metadata for the
// struct [RealTimeDecisionCardAuthorizationApproval]
type realTimeDecisionCardAuthorizationApprovalJSON struct {
	PartialAmount apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationApproval) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationApprovalJSON) RawJSON() string {
	return r.raw
}

// Whether or not the authorization was approved.
type RealTimeDecisionCardAuthorizationDecision string

const (
	RealTimeDecisionCardAuthorizationDecisionApprove RealTimeDecisionCardAuthorizationDecision = "approve"
	RealTimeDecisionCardAuthorizationDecisionDecline RealTimeDecisionCardAuthorizationDecision = "decline"
)

func (r RealTimeDecisionCardAuthorizationDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationDecisionApprove, RealTimeDecisionCardAuthorizationDecisionDecline:
		return true
	}
	return false
}

// Present if and only if `decision` is `decline`. Contains information related to
// the reason the authorization was declined.
type RealTimeDecisionCardAuthorizationDecline struct {
	// The reason the authorization was declined.
	Reason RealTimeDecisionCardAuthorizationDeclineReason `json:"reason" api:"required"`
	JSON   realTimeDecisionCardAuthorizationDeclineJSON   `json:"-"`
}

// realTimeDecisionCardAuthorizationDeclineJSON contains the JSON metadata for the
// struct [RealTimeDecisionCardAuthorizationDecline]
type realTimeDecisionCardAuthorizationDeclineJSON struct {
	Reason      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationDecline) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationDeclineJSON) RawJSON() string {
	return r.raw
}

// The reason the authorization was declined.
type RealTimeDecisionCardAuthorizationDeclineReason string

const (
	RealTimeDecisionCardAuthorizationDeclineReasonInsufficientFunds                        RealTimeDecisionCardAuthorizationDeclineReason = "insufficient_funds"
	RealTimeDecisionCardAuthorizationDeclineReasonTransactionNeverAllowed                  RealTimeDecisionCardAuthorizationDeclineReason = "transaction_never_allowed"
	RealTimeDecisionCardAuthorizationDeclineReasonExceedsApprovalLimit                     RealTimeDecisionCardAuthorizationDeclineReason = "exceeds_approval_limit"
	RealTimeDecisionCardAuthorizationDeclineReasonCardTemporarilyDisabled                  RealTimeDecisionCardAuthorizationDeclineReason = "card_temporarily_disabled"
	RealTimeDecisionCardAuthorizationDeclineReasonSuspectedFraud                           RealTimeDecisionCardAuthorizationDeclineReason = "suspected_fraud"
	RealTimeDecisionCardAuthorizationDeclineReasonAdditionalCustomerAuthenticationRequired RealTimeDecisionCardAuthorizationDeclineReason = "additional_customer_authentication_required"
	RealTimeDecisionCardAuthorizationDeclineReasonOther                                    RealTimeDecisionCardAuthorizationDeclineReason = "other"
)

func (r RealTimeDecisionCardAuthorizationDeclineReason) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationDeclineReasonInsufficientFunds, RealTimeDecisionCardAuthorizationDeclineReasonTransactionNeverAllowed, RealTimeDecisionCardAuthorizationDeclineReasonExceedsApprovalLimit, RealTimeDecisionCardAuthorizationDeclineReasonCardTemporarilyDisabled, RealTimeDecisionCardAuthorizationDeclineReasonSuspectedFraud, RealTimeDecisionCardAuthorizationDeclineReasonAdditionalCustomerAuthenticationRequired, RealTimeDecisionCardAuthorizationDeclineReasonOther:
		return true
	}
	return false
}

// The direction describes the direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type RealTimeDecisionCardAuthorizationDirection string

const (
	RealTimeDecisionCardAuthorizationDirectionSettlement RealTimeDecisionCardAuthorizationDirection = "settlement"
	RealTimeDecisionCardAuthorizationDirectionRefund     RealTimeDecisionCardAuthorizationDirection = "refund"
)

func (r RealTimeDecisionCardAuthorizationDirection) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationDirectionSettlement, RealTimeDecisionCardAuthorizationDirectionRefund:
		return true
	}
	return false
}

// The healthcare-related fields for this authorization. Only present for specific
// programs.
type RealTimeDecisionCardAuthorizationHealthcare struct {
	// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
	// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
	// products. The eligibility is determined based on the list of merchants
	// maintained by the Special Interest Group for IIAS Standards (SIGIS).
	MerchantNinetyPercentEligibility RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility `json:"merchant_ninety_percent_eligibility" api:"required"`
	JSON                             realTimeDecisionCardAuthorizationHealthcareJSON                             `json:"-"`
}

// realTimeDecisionCardAuthorizationHealthcareJSON contains the JSON metadata for
// the struct [RealTimeDecisionCardAuthorizationHealthcare]
type realTimeDecisionCardAuthorizationHealthcareJSON struct {
	MerchantNinetyPercentEligibility apijson.Field
	raw                              string
	ExtraFields                      map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationHealthcareJSON) RawJSON() string {
	return r.raw
}

// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
// products. The eligibility is determined based on the list of merchants
// maintained by the Special Interest Group for IIAS Standards (SIGIS).
type RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility string

const (
	RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible    RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "eligible"
	RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "not_eligible"
)

func (r RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible, RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible:
		return true
	}
	return false
}

// Fields specific to the `network`.
type RealTimeDecisionCardAuthorizationNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category RealTimeDecisionCardAuthorizationNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse RealTimeDecisionCardAuthorizationNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa RealTimeDecisionCardAuthorizationNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON realTimeDecisionCardAuthorizationNetworkDetailsJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationNetworkDetailsJSON contains the JSON metadata
// for the struct [RealTimeDecisionCardAuthorizationNetworkDetails]
type realTimeDecisionCardAuthorizationNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type RealTimeDecisionCardAuthorizationNetworkDetailsCategory string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsCategoryVisa  RealTimeDecisionCardAuthorizationNetworkDetailsCategory = "visa"
	RealTimeDecisionCardAuthorizationNetworkDetailsCategoryPulse RealTimeDecisionCardAuthorizationNetworkDetailsCategory = "pulse"
)

func (r RealTimeDecisionCardAuthorizationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsCategoryVisa, RealTimeDecisionCardAuthorizationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type RealTimeDecisionCardAuthorizationNetworkDetailsPulse struct {
	JSON realTimeDecisionCardAuthorizationNetworkDetailsPulseJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationNetworkDetailsPulseJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardAuthorizationNetworkDetailsPulse]
type realTimeDecisionCardAuthorizationNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    realTimeDecisionCardAuthorizationNetworkDetailsVisaJSON                    `json:"-"`
}

// realTimeDecisionCardAuthorizationNetworkDetailsVisaJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardAuthorizationNetworkDetailsVisa]
type realTimeDecisionCardAuthorizationNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The non-fuel products and services in the purchase, as reported by the merchant.
	NonFuelProductCodes []RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode `json:"non_fuel_product_codes" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                        `json:"odometer_reading" api:"required,nullable"`
	JSON            realTimeDecisionCardAuthorizationNetworkDetailsVisaFleetJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationNetworkDetailsVisaFleetJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleet]
type realTimeDecisionCardAuthorizationNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	NonFuelProductCodes       apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

type RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMotorOil                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "motor_oil"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOilChange                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "oil_change"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeEngineService                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "engine_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTransmissionService                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "transmission_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBrakeService                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "brake_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRepairs                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "repairs"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTiresBatteriesAndAccessories                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tires_batteries_and_accessories"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTires                                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tires"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBatteries                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "batteries"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleAccessories                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_accessories"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleGlass                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_glass"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCarWash                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "car_wash"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeIcing                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "de_icing"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "auxiliary_power_unit_or_aircraft_jump_seat"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHangarFee                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "hangar_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLandingFee                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "landing_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRampFees                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "ramp_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCallOutFee                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "call_out_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftRental                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_rental"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeInstructionFee                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "instruction_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationProductsServices                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_aviation_products_services"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlightPlanningFees                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "flight_planning_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWeatherFees                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "weather_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCharterFee                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "charter_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundHauling                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_ground_hauling"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCommunicationFee                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "communication_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftCleaning                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_cleaning"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCargoHandling                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cargo_handling"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftAccessories                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_accessories"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAvionics                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "avionics"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftMaintenance                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_maintenance"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftFuelAdditive                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_fuel_additive"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCatering                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "catering"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralHealthBeautyCare                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_health_beauty_care"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralGrocery                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_grocery"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSoda                                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "soda"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBeerAlcoholic                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "beer_alcoholic"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDairy                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_dairy"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneous                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSalesTax                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "sales_tax"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeStorage                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "storage"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundPowerUnit                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_ground_power_unit"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftLabor                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_labor"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftWorkOrder                                              RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_work_order"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftService                                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTransportation                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "transportation"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlightPlansWeatherBrief                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "flight_plans_weather_brief"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePilotSupplies                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "pilot_supplies"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftParkingFees                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_parking_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftTieDownFees                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_tie_down_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftSanitationFees                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_sanitation_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftParts                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_parts"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOxygen                                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "oxygen"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeFuel                                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "de_fuel"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeReService                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "re_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeStaticDissipaterAdditive                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "static_dissipater_additive"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCorrosionInhibitor                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "corrosion_inhibitor"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirportFees                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "airport_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOvertimeFees                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "overtime_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeItBladder                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "it_bladder"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroundEquipmentServiceFees                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "ground_equipment_service_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSecureFees                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "secure_fees"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlowFee                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "flow_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralAutomotiveMerchandise                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_automotive_merchandise"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOilFilter                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "oil_filter"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWorkOrder                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "work_order"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAntiFreeze                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "anti_freeze"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWasherFluid                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "washer_fluid"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBrakeFluid                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "brake_fluid"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFederalExciseTaxTires                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "federal_excise_tax_tires"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRotation                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tire_rotation"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLube                                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lube"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeInspection                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "inspection"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLabor                                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "labor"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTowing                                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "towing"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRoadService                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "road_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleParts                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_parts"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePreventativeMaintenance                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "preventative_maintenance"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirConditioningService                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "air_conditioning_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeExhaustService                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "exhaust_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBodyWork                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "body_work"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSyntheticOil                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "synthetic_oil"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLamps                                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lamps"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWipers                                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "wipers"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHoses                                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "hoses"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tire_related_wheel_balance_valve_stem"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeServicePackage                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "service_package"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleParking                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_parking"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTruckTankCleaning                                              RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "truck_tank_cleaning"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherLubricants                                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "other_lubricants"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_fuel_additives_treatment_injected"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleRental                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_rental"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirFilter                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "air_filter"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehiclePreparation                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_preparation"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFuelSystem                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "fuel_system"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousVehicleProductsServices                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_vehicle_products_services"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDispensedBeverage                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_dispensed_beverage"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHotDispensedBeverages                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "hot_dispensed_beverages"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeColdDispensedBeverages                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cold_dispensed_beverages"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFrozenDispensedBeverages                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "frozen_dispensed_beverages"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherDispensedBeverages                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "other_dispensed_beverages"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralSnacks                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_snacks"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSaltySnacks                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "salty_snacks"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAlternativeSnacks                                              RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "alternative_snacks"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSweetSnacksPackaged                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "sweet_snacks_packaged"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralCandy                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_candy"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFluidMilkProducts                                              RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "fluid_milk_products"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedIceCreamNovelties                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_ice_cream_novelties"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherDairy                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "other_dairy"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesEdible                                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "groceries_edible"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesNonEdible                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "groceries_non_edible"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesPerishable                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "groceries_perishable"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBreadPackaged                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "bread_packaged"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFrozenFoods                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "frozen_foods"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralAlcohol                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_alcohol"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBeerNonAlcoholic                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "beer_non_alcoholic"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWine                                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "wine"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLiquor                                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "liquor"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDeli                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_deli"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedSandwichesDeliProducts                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_sandwiches_deli_products"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePreparedFoods                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "prepared_foods"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeliItems                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "deli_items"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralFoodservice                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_foodservice"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralLottery                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_lottery"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryInstant                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_instant"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryOnline                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_online"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryOther                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_other"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralMoneyOrder                                              RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_money_order"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderVendorPayment                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_vendor_payment"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderPayrollCheck                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_payroll_check"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderGiftCertificate                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_gift_certificate"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRefundCheck                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_refund_check"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderOfficialCheck                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_official_check"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRebateCheck                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_rebate_check"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderDividendCheck                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_dividend_check"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderUtilityCheck                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_utility_check"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralStoreService                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_store_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHomeDelivery                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "home_delivery"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsPurchase                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "prepaid_cards_purchase"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsActivationRecharge                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "prepaid_cards_activation_recharge"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMembershipLoyalty                                              RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "membership_loyalty"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPublications                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_publications"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePinActivatePrepaidCard                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "pin_activate_prepaid_card"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePinReturnPrepaidCard                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "pin_return_prepaid_card"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeEnableDeviceHandsetUnlock                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "enable_device_handset_unlock"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDisableDeviceHandsetLock                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "disable_device_handset_lock"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardActivate                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "third_party_prepaid_card_activate"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardReload                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "third_party_prepaid_card_reload"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardActivate                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "financial_prepaid_card_activate"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardReload                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "financial_prepaid_card_reload"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardActivate                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "proprietary_prepaid_card_activate"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardReload                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "proprietary_prepaid_card_reload"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeActivate                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_purpose_activate"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeReload                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_purpose_reload"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRealTimeRecharge                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "real_time_recharge"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWirelessRealTimeRecharge                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "wireless_real_time_recharge"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSinglePayeeBillPay                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "single_payee_bill_pay"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMultiplePayeeBillPay                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "multiple_payee_bill_pay"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedDieselExhaustFluid                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_diesel_exhaust_fluid"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedB99                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_b99"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedB100                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_b100"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedAdditive                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_additive"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedKerosene                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_kerosene"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedPropane                                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_propane"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousPackagedFuels                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_packaged_fuels"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineService                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "marine_service"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineLabor                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "marine_labor"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineWorkOrder                                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "marine_work_order"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLaunchFee                                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "launch_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSlipRental                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "slip_rental"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousMarineProductsServices                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_marine_products_services"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeScales                                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "scales"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeShower                                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "shower"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRepair                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tire_repair"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLodging                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lodging"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWashOut                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "wash_out"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTrailerWash                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "trailer_wash"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRecreationalVehicleDumpFee                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "recreational_vehicle_dump_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleChargingFee                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "electric_vehicle_charging_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleBatteryExchanges                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "electric_vehicle_battery_exchanges"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTollPayments                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "toll_payments"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSelfServiceCarWash                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "self_service_car_wash"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCarCareDetailing                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "car_care_detailing"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCannabidiol                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cannabidiol"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDiscount                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "discount"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCoupon                                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "coupon"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutInstant                                           RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_instant"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOnline                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_online"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOther                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_other"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSplitTender                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "split_tender"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTaxDiscountForgiven                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tax_discount_forgiven"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLocalDiscount                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "local_discount"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "point_of_sale_loyalty_reserved_discount"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBottleDepositRefund                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "bottle_deposit_refund"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousNegativeAdministrative                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_negative_administrative"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTax                                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tax"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCashBack                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cash_back"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCashBackFee                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cash_back_fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFee                                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "fee"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationTax                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_aviation_tax"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "canadian_goods_and_services_tax_or_harmonized_sales_tax_or_value_added_tax"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax      RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "canadian_provincial_sales_tax_or_quebec_sales_tax_or_value_added_tax"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSwtRateCanadian                                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "swt_rate_canadian"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeJetFederalExciseTax                                            RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "jet_federal_excise_tax"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAviationGasolineFederalExciseTax                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aviation_gasoline_federal_excise_tax"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCharity                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "charity"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGratuity                                                       RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "gratuity"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBottleDeposit                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "bottle_deposit"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAdministrative                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_administrative"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralMerchandise                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_merchandise"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralIce                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_ice"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralTobacco                                                 RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_tobacco"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCigarettes                                                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cigarettes"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTobaccoOther                                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tobacco_other"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPackagedBeverage                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_packaged_beverage"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedBeveragesNonAlcoholic                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_beverages_non_alcoholic"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedJuice                                                  RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_juice"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherPackagedBeverages                                         RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "other_packaged_beverages"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeUnknown                                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "unknown"
)

func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMotorOil, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOilChange, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeEngineService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTransmissionService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBrakeService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRepairs, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTiresBatteriesAndAccessories, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTires, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBatteries, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleAccessories, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleGlass, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCarWash, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeIcing, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHangarFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLandingFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRampFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCallOutFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftRental, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeInstructionFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationProductsServices, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlightPlanningFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWeatherFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCharterFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundHauling, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCommunicationFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftCleaning, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCargoHandling, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftAccessories, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAvionics, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftMaintenance, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftFuelAdditive, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCatering, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralHealthBeautyCare, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralGrocery, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSoda, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBeerAlcoholic, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDairy, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneous, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSalesTax, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeStorage, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundPowerUnit, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftLabor, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftWorkOrder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTransportation, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlightPlansWeatherBrief, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePilotSupplies, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftParkingFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftTieDownFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftSanitationFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftParts, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOxygen, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeFuel, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeReService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeStaticDissipaterAdditive, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCorrosionInhibitor, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirportFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOvertimeFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeItBladder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroundEquipmentServiceFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSecureFees, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlowFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralAutomotiveMerchandise, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOilFilter, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWorkOrder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAntiFreeze, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWasherFluid, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBrakeFluid, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFederalExciseTaxTires, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRotation, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLube, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeInspection, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLabor, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTowing, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRoadService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleParts, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePreventativeMaintenance, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirConditioningService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeExhaustService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBodyWork, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSyntheticOil, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLamps, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWipers, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHoses, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeServicePackage, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleParking, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTruckTankCleaning, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherLubricants, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleRental, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirFilter, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehiclePreparation, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFuelSystem, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousVehicleProductsServices, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDispensedBeverage, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHotDispensedBeverages, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeColdDispensedBeverages, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFrozenDispensedBeverages, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherDispensedBeverages, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralSnacks, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSaltySnacks, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAlternativeSnacks, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSweetSnacksPackaged, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralCandy, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFluidMilkProducts, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedIceCreamNovelties, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherDairy, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesEdible, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesNonEdible, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesPerishable, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBreadPackaged, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFrozenFoods, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralAlcohol, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBeerNonAlcoholic, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWine, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLiquor, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDeli, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedSandwichesDeliProducts, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePreparedFoods, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeliItems, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralFoodservice, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralLottery, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryInstant, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryOnline, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryOther, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralMoneyOrder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderVendorPayment, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderPayrollCheck, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderGiftCertificate, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRefundCheck, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderOfficialCheck, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRebateCheck, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderDividendCheck, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderUtilityCheck, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralStoreService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHomeDelivery, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsPurchase, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsActivationRecharge, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMembershipLoyalty, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPublications, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePinActivatePrepaidCard, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePinReturnPrepaidCard, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeEnableDeviceHandsetUnlock, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDisableDeviceHandsetLock, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardActivate, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardReload, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardActivate, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardReload, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardActivate, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardReload, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeActivate, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeReload, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRealTimeRecharge, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWirelessRealTimeRecharge, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSinglePayeeBillPay, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMultiplePayeeBillPay, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedDieselExhaustFluid, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedB99, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedB100, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedAdditive, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedKerosene, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedPropane, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousPackagedFuels, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineService, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineLabor, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineWorkOrder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLaunchFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSlipRental, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousMarineProductsServices, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeScales, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeShower, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRepair, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLodging, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWashOut, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTrailerWash, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRecreationalVehicleDumpFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleChargingFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleBatteryExchanges, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTollPayments, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSelfServiceCarWash, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCarCareDetailing, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCannabidiol, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDiscount, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCoupon, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutInstant, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOnline, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOther, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSplitTender, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTaxDiscountForgiven, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLocalDiscount, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBottleDepositRefund, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousNegativeAdministrative, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTax, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCashBack, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCashBackFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFee, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationTax, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSwtRateCanadian, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeJetFederalExciseTax, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAviationGasolineFederalExciseTax, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCharity, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGratuity, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBottleDeposit, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAdministrative, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralMerchandise, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralIce, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralTobacco, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCigarettes, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTobaccoOther, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPackagedBeverage, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedBeveragesNonAlcoholic, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedJuice, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherPackagedBeverages, RealTimeDecisionCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeUnknown:
		return true
	}
	return false
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless                RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError                                              RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "unknown"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "barcode"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability                RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type RealTimeDecisionCardAuthorizationNetworkIdentifiers struct {
	// The randomly generated 6-character Authorization Identification Response code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse string `json:"authorization_identification_response" api:"required,nullable"`
	// A life-cycle identifier used across e.g., an authorization and a reversal.
	// Expected to be unique per acquirer within a window of time. For some card
	// networks the retrieval reference number includes the trace counter.
	RetrievalReferenceNumber string `json:"retrieval_reference_number" api:"required,nullable"`
	// A counter used to verify an individual authorization. Expected to be unique per
	// acquirer within a window of time.
	TraceNumber string `json:"trace_number" api:"required,nullable"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID string                                                  `json:"transaction_id" api:"required,nullable"`
	JSON          realTimeDecisionCardAuthorizationNetworkIdentifiersJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationNetworkIdentifiersJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardAuthorizationNetworkIdentifiers]
type realTimeDecisionCardAuthorizationNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// Whether or not the authorization supports partial approvals.
type RealTimeDecisionCardAuthorizationPartialApprovalCapability string

const (
	RealTimeDecisionCardAuthorizationPartialApprovalCapabilitySupported    RealTimeDecisionCardAuthorizationPartialApprovalCapability = "supported"
	RealTimeDecisionCardAuthorizationPartialApprovalCapabilityNotSupported RealTimeDecisionCardAuthorizationPartialApprovalCapability = "not_supported"
)

func (r RealTimeDecisionCardAuthorizationPartialApprovalCapability) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationPartialApprovalCapabilitySupported, RealTimeDecisionCardAuthorizationPartialApprovalCapabilityNotSupported:
		return true
	}
	return false
}

// The processing category describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type RealTimeDecisionCardAuthorizationProcessingCategory string

const (
	RealTimeDecisionCardAuthorizationProcessingCategoryAccountFunding         RealTimeDecisionCardAuthorizationProcessingCategory = "account_funding"
	RealTimeDecisionCardAuthorizationProcessingCategoryAutomaticFuelDispenser RealTimeDecisionCardAuthorizationProcessingCategory = "automatic_fuel_dispenser"
	RealTimeDecisionCardAuthorizationProcessingCategoryBillPayment            RealTimeDecisionCardAuthorizationProcessingCategory = "bill_payment"
	RealTimeDecisionCardAuthorizationProcessingCategoryOriginalCredit         RealTimeDecisionCardAuthorizationProcessingCategory = "original_credit"
	RealTimeDecisionCardAuthorizationProcessingCategoryPurchase               RealTimeDecisionCardAuthorizationProcessingCategory = "purchase"
	RealTimeDecisionCardAuthorizationProcessingCategoryQuasiCash              RealTimeDecisionCardAuthorizationProcessingCategory = "quasi_cash"
	RealTimeDecisionCardAuthorizationProcessingCategoryRefund                 RealTimeDecisionCardAuthorizationProcessingCategory = "refund"
	RealTimeDecisionCardAuthorizationProcessingCategoryCashDisbursement       RealTimeDecisionCardAuthorizationProcessingCategory = "cash_disbursement"
	RealTimeDecisionCardAuthorizationProcessingCategoryCashDeposit            RealTimeDecisionCardAuthorizationProcessingCategory = "cash_deposit"
	RealTimeDecisionCardAuthorizationProcessingCategoryBalanceInquiry         RealTimeDecisionCardAuthorizationProcessingCategory = "balance_inquiry"
	RealTimeDecisionCardAuthorizationProcessingCategoryUnknown                RealTimeDecisionCardAuthorizationProcessingCategory = "unknown"
)

func (r RealTimeDecisionCardAuthorizationProcessingCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationProcessingCategoryAccountFunding, RealTimeDecisionCardAuthorizationProcessingCategoryAutomaticFuelDispenser, RealTimeDecisionCardAuthorizationProcessingCategoryBillPayment, RealTimeDecisionCardAuthorizationProcessingCategoryOriginalCredit, RealTimeDecisionCardAuthorizationProcessingCategoryPurchase, RealTimeDecisionCardAuthorizationProcessingCategoryQuasiCash, RealTimeDecisionCardAuthorizationProcessingCategoryRefund, RealTimeDecisionCardAuthorizationProcessingCategoryCashDisbursement, RealTimeDecisionCardAuthorizationProcessingCategoryCashDeposit, RealTimeDecisionCardAuthorizationProcessingCategoryBalanceInquiry, RealTimeDecisionCardAuthorizationProcessingCategoryUnknown:
		return true
	}
	return false
}

// Fields specific to the type of request, such as an incremental authorization.
type RealTimeDecisionCardAuthorizationRequestDetails struct {
	// The type of this request (e.g., an initial authorization or an incremental
	// authorization).
	Category RealTimeDecisionCardAuthorizationRequestDetailsCategory `json:"category" api:"required"`
	// Fields specific to the category `incremental_authorization`.
	IncrementalAuthorization RealTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorization `json:"incremental_authorization" api:"required,nullable"`
	// Fields specific to the category `initial_authorization`.
	InitialAuthorization RealTimeDecisionCardAuthorizationRequestDetailsInitialAuthorization `json:"initial_authorization" api:"required,nullable"`
	JSON                 realTimeDecisionCardAuthorizationRequestDetailsJSON                 `json:"-"`
}

// realTimeDecisionCardAuthorizationRequestDetailsJSON contains the JSON metadata
// for the struct [RealTimeDecisionCardAuthorizationRequestDetails]
type realTimeDecisionCardAuthorizationRequestDetailsJSON struct {
	Category                 apijson.Field
	IncrementalAuthorization apijson.Field
	InitialAuthorization     apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationRequestDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationRequestDetailsJSON) RawJSON() string {
	return r.raw
}

// The type of this request (e.g., an initial authorization or an incremental
// authorization).
type RealTimeDecisionCardAuthorizationRequestDetailsCategory string

const (
	RealTimeDecisionCardAuthorizationRequestDetailsCategoryInitialAuthorization     RealTimeDecisionCardAuthorizationRequestDetailsCategory = "initial_authorization"
	RealTimeDecisionCardAuthorizationRequestDetailsCategoryIncrementalAuthorization RealTimeDecisionCardAuthorizationRequestDetailsCategory = "incremental_authorization"
)

func (r RealTimeDecisionCardAuthorizationRequestDetailsCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationRequestDetailsCategoryInitialAuthorization, RealTimeDecisionCardAuthorizationRequestDetailsCategoryIncrementalAuthorization:
		return true
	}
	return false
}

// Fields specific to the category `incremental_authorization`.
type RealTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorization struct {
	// The card payment for this authorization and increment.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The identifier of the card authorization this request is attempting to
	// increment.
	OriginalCardAuthorizationID string                                                                      `json:"original_card_authorization_id" api:"required"`
	JSON                        realTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorizationJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorizationJSON
// contains the JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorization]
type realTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorizationJSON struct {
	CardPaymentID               apijson.Field
	OriginalCardAuthorizationID apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorization) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorizationJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the category `initial_authorization`.
type RealTimeDecisionCardAuthorizationRequestDetailsInitialAuthorization struct {
	JSON realTimeDecisionCardAuthorizationRequestDetailsInitialAuthorizationJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationRequestDetailsInitialAuthorizationJSON contains
// the JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationRequestDetailsInitialAuthorization]
type realTimeDecisionCardAuthorizationRequestDetailsInitialAuthorizationJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationRequestDetailsInitialAuthorization) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationRequestDetailsInitialAuthorizationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of cardholder-provided values.
type RealTimeDecisionCardAuthorizationVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode RealTimeDecisionCardAuthorizationVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress RealTimeDecisionCardAuthorizationVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName RealTimeDecisionCardAuthorizationVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           realTimeDecisionCardAuthorizationVerificationJSON           `json:"-"`
}

// realTimeDecisionCardAuthorizationVerificationJSON contains the JSON metadata for
// the struct [RealTimeDecisionCardAuthorizationVerification]
type realTimeDecisionCardAuthorizationVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type RealTimeDecisionCardAuthorizationVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   realTimeDecisionCardAuthorizationVerificationCardVerificationCodeJSON   `json:"-"`
}

// realTimeDecisionCardAuthorizationVerificationCardVerificationCodeJSON contains
// the JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationVerificationCardVerificationCode]
type realTimeDecisionCardAuthorizationVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult string

const (
	RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultNotChecked RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult = "not_checked"
	RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultMatch      RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult = "match"
	RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultNoMatch    RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult = "no_match"
)

func (r RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultNotChecked, RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultMatch, RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type RealTimeDecisionCardAuthorizationVerificationCardholderAddress struct {
	// Line 1 of the address on file for the cardholder.
	ActualLine1 string `json:"actual_line1" api:"required,nullable"`
	// The postal code of the address on file for the cardholder.
	ActualPostalCode string `json:"actual_postal_code" api:"required,nullable"`
	// The cardholder address line 1 provided for verification in the authorization
	// request.
	ProvidedLine1 string `json:"provided_line1" api:"required,nullable"`
	// The postal code provided for verification in the authorization request.
	ProvidedPostalCode string `json:"provided_postal_code" api:"required,nullable"`
	// The address verification result returned to the card network.
	Result RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   realTimeDecisionCardAuthorizationVerificationCardholderAddressJSON   `json:"-"`
}

// realTimeDecisionCardAuthorizationVerificationCardholderAddressJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationVerificationCardholderAddress]
type realTimeDecisionCardAuthorizationVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult string

const (
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultNotChecked                       RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "not_checked"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultMatch                            RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "match"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultNoMatch                          RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "no_match"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultNotChecked, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultMatch, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultNoMatch, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type RealTimeDecisionCardAuthorizationVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                          `json:"provided_middle_name" api:"required,nullable"`
	JSON               realTimeDecisionCardAuthorizationVerificationCardholderNameJSON `json:"-"`
}

// realTimeDecisionCardAuthorizationVerificationCardholderNameJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardAuthorizationVerificationCardholderName]
type realTimeDecisionCardAuthorizationVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *RealTimeDecisionCardAuthorizationVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardAuthorizationVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// Fields related to a card balance inquiry.
type RealTimeDecisionCardBalanceInquiry struct {
	// The identifier of the Account the card belongs to.
	AccountID string `json:"account_id" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts RealTimeDecisionCardBalanceInquiryAdditionalAmounts `json:"additional_amounts" api:"required"`
	// Present if and only if `decision` is `approve`. Contains information related to
	// the approval of the balance inquiry.
	Approval RealTimeDecisionCardBalanceInquiryApproval `json:"approval" api:"required,nullable"`
	// The identifier of the Card whose balance is being inquired.
	CardID string `json:"card_id" api:"required"`
	// Whether or not the balance inquiry was approved.
	Decision RealTimeDecisionCardBalanceInquiryDecision `json:"decision" api:"required,nullable"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID string `json:"digital_wallet_token_id" api:"required,nullable"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id" api:"required"`
	// The Merchant Category Code (commonly abbreviated as MCC) of the merchant the
	// card is transacting with.
	MerchantCategoryCode string `json:"merchant_category_code" api:"required"`
	// The city the merchant resides in.
	MerchantCity string `json:"merchant_city" api:"required,nullable"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country" api:"required"`
	// The merchant descriptor of the merchant the card is transacting with.
	MerchantDescriptor string `json:"merchant_descriptor" api:"required"`
	// The merchant's postal code. For US merchants this is either a 5-digit or 9-digit
	// ZIP code, where the first 5 and last 4 are separated by a dash.
	MerchantPostalCode string `json:"merchant_postal_code" api:"required,nullable"`
	// The state the merchant resides in.
	MerchantState string `json:"merchant_state" api:"required,nullable"`
	// Fields specific to the `network`.
	NetworkDetails RealTimeDecisionCardBalanceInquiryNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers RealTimeDecisionCardBalanceInquiryNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// If the authorization was made in-person with a physical card, the Physical Card
	// that was used.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// The identifier of the Card Payment this balance inquiry will belong to.
	// Available in the API once the balance inquiry has completed.
	UpcomingCardPaymentID string `json:"upcoming_card_payment_id" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification RealTimeDecisionCardBalanceInquiryVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                         `json:"-" api:"extrafields"`
	JSON         realTimeDecisionCardBalanceInquiryJSON         `json:"-"`
}

// realTimeDecisionCardBalanceInquiryJSON contains the JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiry]
type realTimeDecisionCardBalanceInquiryJSON struct {
	AccountID             apijson.Field
	AdditionalAmounts     apijson.Field
	Approval              apijson.Field
	CardID                apijson.Field
	Decision              apijson.Field
	DigitalWalletTokenID  apijson.Field
	MerchantAcceptorID    apijson.Field
	MerchantCategoryCode  apijson.Field
	MerchantCity          apijson.Field
	MerchantCountry       apijson.Field
	MerchantDescriptor    apijson.Field
	MerchantPostalCode    apijson.Field
	MerchantState         apijson.Field
	NetworkDetails        apijson.Field
	NetworkIdentifiers    apijson.Field
	NetworkRiskScore      apijson.Field
	PhysicalCardID        apijson.Field
	TerminalID            apijson.Field
	UpcomingCardPaymentID apijson.Field
	Verification          apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryJSON) RawJSON() string {
	return r.raw
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type RealTimeDecisionCardBalanceInquiryAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic RealTimeDecisionCardBalanceInquiryAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental RealTimeDecisionCardBalanceInquiryAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original RealTimeDecisionCardBalanceInquiryAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription RealTimeDecisionCardBalanceInquiryAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge RealTimeDecisionCardBalanceInquiryAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit RealTimeDecisionCardBalanceInquiryAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown RealTimeDecisionCardBalanceInquiryAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision RealTimeDecisionCardBalanceInquiryAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   realTimeDecisionCardBalanceInquiryAdditionalAmountsJSON   `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardBalanceInquiryAdditionalAmounts]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsJSON struct {
	Clinic          apijson.Field
	Dental          apijson.Field
	Original        apijson.Field
	Prescription    apijson.Field
	Surcharge       apijson.Field
	TotalCumulative apijson.Field
	TotalHealthcare apijson.Field
	Transit         apijson.Field
	Unknown         apijson.Field
	Vision          apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsClinicJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsClinicJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsClinic]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsDentalJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsDentalJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsDental]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                          `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsOriginalJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsOriginalJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsOriginal]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                              `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsPrescriptionJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsPrescriptionJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsPrescription]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                           `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsSurchargeJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsSurchargeJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsSurcharge]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                 `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulativeJSON contains
// the JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulative]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                 `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcareJSON contains
// the JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcare]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                         `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsTransitJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsTransitJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsTransit]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                         `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsUnknownJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsUnknownJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsUnknown]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     realTimeDecisionCardBalanceInquiryAdditionalAmountsVisionJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryAdditionalAmountsVisionJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardBalanceInquiryAdditionalAmountsVision]
type realTimeDecisionCardBalanceInquiryAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// Present if and only if `decision` is `approve`. Contains information related to
// the approval of the balance inquiry.
type RealTimeDecisionCardBalanceInquiryApproval struct {
	// If the balance inquiry was approved, this field contains the balance in the
	// minor unit of the settlement currency.
	Balance int64                                          `json:"balance" api:"required"`
	JSON    realTimeDecisionCardBalanceInquiryApprovalJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryApprovalJSON contains the JSON metadata for
// the struct [RealTimeDecisionCardBalanceInquiryApproval]
type realTimeDecisionCardBalanceInquiryApprovalJSON struct {
	Balance     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryApproval) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryApprovalJSON) RawJSON() string {
	return r.raw
}

// Whether or not the balance inquiry was approved.
type RealTimeDecisionCardBalanceInquiryDecision string

const (
	RealTimeDecisionCardBalanceInquiryDecisionApprove RealTimeDecisionCardBalanceInquiryDecision = "approve"
	RealTimeDecisionCardBalanceInquiryDecisionDecline RealTimeDecisionCardBalanceInquiryDecision = "decline"
)

func (r RealTimeDecisionCardBalanceInquiryDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryDecisionApprove, RealTimeDecisionCardBalanceInquiryDecisionDecline:
		return true
	}
	return false
}

// Fields specific to the `network`.
type RealTimeDecisionCardBalanceInquiryNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse RealTimeDecisionCardBalanceInquiryNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa RealTimeDecisionCardBalanceInquiryNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON realTimeDecisionCardBalanceInquiryNetworkDetailsJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryNetworkDetailsJSON contains the JSON metadata
// for the struct [RealTimeDecisionCardBalanceInquiryNetworkDetails]
type realTimeDecisionCardBalanceInquiryNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsCategoryVisa  RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory = "visa"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsCategoryPulse RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory = "pulse"
)

func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsCategoryVisa, RealTimeDecisionCardBalanceInquiryNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsPulse struct {
	JSON realTimeDecisionCardBalanceInquiryNetworkDetailsPulseJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryNetworkDetailsPulseJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardBalanceInquiryNetworkDetailsPulse]
type realTimeDecisionCardBalanceInquiryNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    realTimeDecisionCardBalanceInquiryNetworkDetailsVisaJSON                    `json:"-"`
}

// realTimeDecisionCardBalanceInquiryNetworkDetailsVisaJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardBalanceInquiryNetworkDetailsVisa]
type realTimeDecisionCardBalanceInquiryNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorRecurring, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorInstallment, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The non-fuel products and services in the purchase, as reported by the merchant.
	NonFuelProductCodes []RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode `json:"non_fuel_product_codes" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                         `json:"odometer_reading" api:"required,nullable"`
	JSON            realTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleet]
type realTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	NonFuelProductCodes       apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMotorOil                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "motor_oil"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOilChange                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "oil_change"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeEngineService                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "engine_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTransmissionService                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "transmission_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBrakeService                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "brake_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRepairs                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "repairs"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTiresBatteriesAndAccessories                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "tires_batteries_and_accessories"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTires                                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "tires"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBatteries                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "batteries"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleAccessories                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_accessories"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleGlass                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_glass"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCarWash                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "car_wash"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDeIcing                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "de_icing"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "auxiliary_power_unit_or_aircraft_jump_seat"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeHangarFee                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "hangar_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLandingFee                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "landing_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRampFees                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "ramp_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCallOutFee                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "call_out_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftRental                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_rental"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeInstructionFee                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "instruction_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationProductsServices                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_aviation_products_services"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFlightPlanningFees                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "flight_planning_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWeatherFees                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "weather_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCharterFee                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "charter_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundHauling                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_ground_hauling"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCommunicationFee                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "communication_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftCleaning                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_cleaning"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCargoHandling                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "cargo_handling"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftAccessories                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_accessories"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAvionics                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "avionics"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftMaintenance                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_maintenance"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftFuelAdditive                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_fuel_additive"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCatering                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "catering"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralHealthBeautyCare                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_health_beauty_care"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralGrocery                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_grocery"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSoda                                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "soda"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBeerAlcoholic                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "beer_alcoholic"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralDairy                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_dairy"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneous                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSalesTax                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "sales_tax"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeStorage                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "storage"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundPowerUnit                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_ground_power_unit"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftLabor                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_labor"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftWorkOrder                                              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_work_order"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftService                                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTransportation                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "transportation"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFlightPlansWeatherBrief                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "flight_plans_weather_brief"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePilotSupplies                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "pilot_supplies"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftParkingFees                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_parking_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftTieDownFees                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_tie_down_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftSanitationFees                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_sanitation_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftParts                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_parts"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOxygen                                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "oxygen"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDeFuel                                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "de_fuel"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeReService                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "re_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeStaticDissipaterAdditive                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "static_dissipater_additive"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCorrosionInhibitor                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "corrosion_inhibitor"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAirportFees                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "airport_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOvertimeFees                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "overtime_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeItBladder                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "it_bladder"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGroundEquipmentServiceFees                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "ground_equipment_service_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSecureFees                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "secure_fees"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFlowFee                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "flow_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralAutomotiveMerchandise                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_automotive_merchandise"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOilFilter                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "oil_filter"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWorkOrder                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "work_order"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAntiFreeze                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "anti_freeze"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWasherFluid                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "washer_fluid"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBrakeFluid                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "brake_fluid"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFederalExciseTaxTires                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "federal_excise_tax_tires"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTireRotation                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "tire_rotation"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLube                                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lube"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeInspection                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "inspection"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLabor                                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "labor"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTowing                                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "towing"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRoadService                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "road_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleParts                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_parts"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePreventativeMaintenance                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "preventative_maintenance"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAirConditioningService                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "air_conditioning_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeExhaustService                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "exhaust_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBodyWork                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "body_work"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSyntheticOil                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "synthetic_oil"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLamps                                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lamps"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWipers                                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "wipers"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeHoses                                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "hoses"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "tire_related_wheel_balance_valve_stem"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeServicePackage                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "service_package"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleParking                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_parking"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTruckTankCleaning                                              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "truck_tank_cleaning"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOtherLubricants                                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "other_lubricants"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_fuel_additives_treatment_injected"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleRental                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_rental"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAirFilter                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "air_filter"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehiclePreparation                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_preparation"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFuelSystem                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "fuel_system"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousVehicleProductsServices                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_vehicle_products_services"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralDispensedBeverage                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_dispensed_beverage"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeHotDispensedBeverages                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "hot_dispensed_beverages"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeColdDispensedBeverages                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "cold_dispensed_beverages"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFrozenDispensedBeverages                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "frozen_dispensed_beverages"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOtherDispensedBeverages                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "other_dispensed_beverages"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralSnacks                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_snacks"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSaltySnacks                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "salty_snacks"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAlternativeSnacks                                              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "alternative_snacks"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSweetSnacksPackaged                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "sweet_snacks_packaged"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralCandy                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_candy"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFluidMilkProducts                                              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "fluid_milk_products"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedIceCreamNovelties                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_ice_cream_novelties"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOtherDairy                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "other_dairy"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGroceriesEdible                                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "groceries_edible"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGroceriesNonEdible                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "groceries_non_edible"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGroceriesPerishable                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "groceries_perishable"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBreadPackaged                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "bread_packaged"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFrozenFoods                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "frozen_foods"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralAlcohol                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_alcohol"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBeerNonAlcoholic                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "beer_non_alcoholic"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWine                                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "wine"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLiquor                                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "liquor"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralDeli                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_deli"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedSandwichesDeliProducts                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_sandwiches_deli_products"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePreparedFoods                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "prepared_foods"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDeliItems                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "deli_items"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralFoodservice                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_foodservice"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralLottery                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_lottery"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryInstant                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lottery_instant"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryOnline                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lottery_online"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryOther                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lottery_other"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralMoneyOrder                                              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_money_order"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderVendorPayment                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "money_order_vendor_payment"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderPayrollCheck                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "money_order_payroll_check"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderGiftCertificate                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "money_order_gift_certificate"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRefundCheck                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "money_order_refund_check"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderOfficialCheck                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "money_order_official_check"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRebateCheck                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "money_order_rebate_check"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderDividendCheck                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "money_order_dividend_check"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderUtilityCheck                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "money_order_utility_check"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralStoreService                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_store_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeHomeDelivery                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "home_delivery"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsPurchase                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "prepaid_cards_purchase"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsActivationRecharge                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "prepaid_cards_activation_recharge"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMembershipLoyalty                                              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "membership_loyalty"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralPublications                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_publications"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePinActivatePrepaidCard                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "pin_activate_prepaid_card"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePinReturnPrepaidCard                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "pin_return_prepaid_card"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeEnableDeviceHandsetUnlock                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "enable_device_handset_unlock"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDisableDeviceHandsetLock                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "disable_device_handset_lock"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardActivate                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "third_party_prepaid_card_activate"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardReload                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "third_party_prepaid_card_reload"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardActivate                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "financial_prepaid_card_activate"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardReload                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "financial_prepaid_card_reload"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardActivate                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "proprietary_prepaid_card_activate"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardReload                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "proprietary_prepaid_card_reload"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeActivate                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_purpose_activate"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeReload                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_purpose_reload"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRealTimeRecharge                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "real_time_recharge"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWirelessRealTimeRecharge                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "wireless_real_time_recharge"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSinglePayeeBillPay                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "single_payee_bill_pay"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMultiplePayeeBillPay                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "multiple_payee_bill_pay"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedDieselExhaustFluid                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_diesel_exhaust_fluid"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedB99                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_b99"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedB100                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_b100"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedAdditive                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_additive"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedKerosene                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_kerosene"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedPropane                                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_propane"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousPackagedFuels                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_packaged_fuels"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMarineService                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "marine_service"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMarineLabor                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "marine_labor"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMarineWorkOrder                                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "marine_work_order"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLaunchFee                                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "launch_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSlipRental                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "slip_rental"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousMarineProductsServices                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_marine_products_services"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeScales                                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "scales"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeShower                                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "shower"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTireRepair                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "tire_repair"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLodging                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lodging"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWashOut                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "wash_out"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTrailerWash                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "trailer_wash"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRecreationalVehicleDumpFee                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "recreational_vehicle_dump_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleChargingFee                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "electric_vehicle_charging_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleBatteryExchanges                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "electric_vehicle_battery_exchanges"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTollPayments                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "toll_payments"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSelfServiceCarWash                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "self_service_car_wash"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCarCareDetailing                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "car_care_detailing"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCannabidiol                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "cannabidiol"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDiscount                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "discount"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCoupon                                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "coupon"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutInstant                                           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_instant"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOnline                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_online"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOther                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_other"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSplitTender                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "split_tender"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTaxDiscountForgiven                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "tax_discount_forgiven"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLocalDiscount                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "local_discount"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "point_of_sale_loyalty_reserved_discount"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBottleDepositRefund                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "bottle_deposit_refund"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousNegativeAdministrative                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_negative_administrative"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTax                                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "tax"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCashBack                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "cash_back"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCashBackFee                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "cash_back_fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFee                                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "fee"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationTax                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_aviation_tax"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "canadian_goods_and_services_tax_or_harmonized_sales_tax_or_value_added_tax"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "canadian_provincial_sales_tax_or_quebec_sales_tax_or_value_added_tax"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSwtRateCanadian                                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "swt_rate_canadian"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeJetFederalExciseTax                                            RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "jet_federal_excise_tax"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAviationGasolineFederalExciseTax                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "aviation_gasoline_federal_excise_tax"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCharity                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "charity"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGratuity                                                       RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "gratuity"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBottleDeposit                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "bottle_deposit"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAdministrative                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_administrative"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralMerchandise                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_merchandise"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralIce                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_ice"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralTobacco                                                 RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_tobacco"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCigarettes                                                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "cigarettes"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTobaccoOther                                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "tobacco_other"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralPackagedBeverage                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "general_packaged_beverage"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedBeveragesNonAlcoholic                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_beverages_non_alcoholic"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedJuice                                                  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "packaged_juice"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOtherPackagedBeverages                                         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "other_packaged_beverages"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeUnknown                                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode = "unknown"
)

func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCode) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMotorOil, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOilChange, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeEngineService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTransmissionService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBrakeService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRepairs, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTiresBatteriesAndAccessories, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTires, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBatteries, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleAccessories, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleGlass, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCarWash, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDeIcing, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeHangarFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLandingFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRampFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCallOutFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftRental, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeInstructionFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationProductsServices, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFlightPlanningFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWeatherFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCharterFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundHauling, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCommunicationFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftCleaning, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCargoHandling, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftAccessories, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAvionics, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftMaintenance, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftFuelAdditive, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCatering, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralHealthBeautyCare, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralGrocery, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSoda, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBeerAlcoholic, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralDairy, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneous, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSalesTax, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeStorage, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundPowerUnit, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftLabor, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftWorkOrder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTransportation, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFlightPlansWeatherBrief, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePilotSupplies, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftParkingFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftTieDownFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftSanitationFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAircraftParts, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOxygen, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDeFuel, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeReService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeStaticDissipaterAdditive, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCorrosionInhibitor, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAirportFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOvertimeFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeItBladder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGroundEquipmentServiceFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSecureFees, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFlowFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralAutomotiveMerchandise, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOilFilter, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWorkOrder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAntiFreeze, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWasherFluid, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBrakeFluid, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFederalExciseTaxTires, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTireRotation, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLube, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeInspection, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLabor, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTowing, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRoadService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleParts, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePreventativeMaintenance, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAirConditioningService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeExhaustService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBodyWork, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSyntheticOil, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLamps, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWipers, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeHoses, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeServicePackage, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleParking, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTruckTankCleaning, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOtherLubricants, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehicleRental, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAirFilter, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeVehiclePreparation, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFuelSystem, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousVehicleProductsServices, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralDispensedBeverage, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeHotDispensedBeverages, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeColdDispensedBeverages, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFrozenDispensedBeverages, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOtherDispensedBeverages, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralSnacks, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSaltySnacks, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAlternativeSnacks, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSweetSnacksPackaged, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralCandy, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFluidMilkProducts, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedIceCreamNovelties, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOtherDairy, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGroceriesEdible, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGroceriesNonEdible, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGroceriesPerishable, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBreadPackaged, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFrozenFoods, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralAlcohol, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBeerNonAlcoholic, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWine, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLiquor, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralDeli, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedSandwichesDeliProducts, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePreparedFoods, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDeliItems, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralFoodservice, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralLottery, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryInstant, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryOnline, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryOther, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralMoneyOrder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderVendorPayment, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderPayrollCheck, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderGiftCertificate, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRefundCheck, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderOfficialCheck, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRebateCheck, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderDividendCheck, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderUtilityCheck, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralStoreService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeHomeDelivery, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsPurchase, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsActivationRecharge, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMembershipLoyalty, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralPublications, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePinActivatePrepaidCard, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePinReturnPrepaidCard, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeEnableDeviceHandsetUnlock, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDisableDeviceHandsetLock, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardActivate, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardReload, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardActivate, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardReload, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardActivate, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardReload, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeActivate, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeReload, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRealTimeRecharge, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWirelessRealTimeRecharge, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSinglePayeeBillPay, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMultiplePayeeBillPay, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedDieselExhaustFluid, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedB99, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedB100, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedAdditive, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedKerosene, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedPropane, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousPackagedFuels, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMarineService, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMarineLabor, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMarineWorkOrder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLaunchFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSlipRental, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousMarineProductsServices, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeScales, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeShower, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTireRepair, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLodging, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeWashOut, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTrailerWash, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeRecreationalVehicleDumpFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleChargingFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleBatteryExchanges, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTollPayments, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSelfServiceCarWash, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCarCareDetailing, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCannabidiol, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeDiscount, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCoupon, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutInstant, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOnline, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOther, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSplitTender, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTaxDiscountForgiven, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeLocalDiscount, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBottleDepositRefund, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousNegativeAdministrative, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTax, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCashBack, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCashBackFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeFee, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationTax, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeSwtRateCanadian, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeJetFederalExciseTax, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeAviationGasolineFederalExciseTax, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCharity, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGratuity, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeBottleDeposit, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAdministrative, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralMerchandise, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralIce, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralTobacco, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeCigarettes, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeTobaccoOther, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeGeneralPackagedBeverage, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedBeveragesNonAlcoholic, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodePackagedJuice, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeOtherPackagedBeverages, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaFleetNonFuelProductCodeUnknown:
		return true
	}
	return false
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeUnknown                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeManual                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactless                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeUnknown, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeManual, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactless, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonIssuerError                                              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonOther                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonIssuerError, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInternalVisaError, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityUnknown                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "unknown"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityBarcode                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "barcode"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityNoCapability                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityUnknown, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityBarcode, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type RealTimeDecisionCardBalanceInquiryNetworkIdentifiers struct {
	// The randomly generated 6-character Authorization Identification Response code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse string `json:"authorization_identification_response" api:"required,nullable"`
	// A life-cycle identifier used across e.g., an authorization and a reversal.
	// Expected to be unique per acquirer within a window of time. For some card
	// networks the retrieval reference number includes the trace counter.
	RetrievalReferenceNumber string `json:"retrieval_reference_number" api:"required,nullable"`
	// A counter used to verify an individual authorization. Expected to be unique per
	// acquirer within a window of time.
	TraceNumber string `json:"trace_number" api:"required,nullable"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID string                                                   `json:"transaction_id" api:"required,nullable"`
	JSON          realTimeDecisionCardBalanceInquiryNetworkIdentifiersJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryNetworkIdentifiersJSON contains the JSON
// metadata for the struct [RealTimeDecisionCardBalanceInquiryNetworkIdentifiers]
type realTimeDecisionCardBalanceInquiryNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of cardholder-provided values.
type RealTimeDecisionCardBalanceInquiryVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress RealTimeDecisionCardBalanceInquiryVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName RealTimeDecisionCardBalanceInquiryVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           realTimeDecisionCardBalanceInquiryVerificationJSON           `json:"-"`
}

// realTimeDecisionCardBalanceInquiryVerificationJSON contains the JSON metadata
// for the struct [RealTimeDecisionCardBalanceInquiryVerification]
type realTimeDecisionCardBalanceInquiryVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   realTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeJSON   `json:"-"`
}

// realTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeJSON contains
// the JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCode]
type realTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult string

const (
	RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultNotChecked RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult = "not_checked"
	RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultMatch      RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult = "match"
	RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultNoMatch    RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult = "no_match"
)

func (r RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultNotChecked, RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultMatch, RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type RealTimeDecisionCardBalanceInquiryVerificationCardholderAddress struct {
	// Line 1 of the address on file for the cardholder.
	ActualLine1 string `json:"actual_line1" api:"required,nullable"`
	// The postal code of the address on file for the cardholder.
	ActualPostalCode string `json:"actual_postal_code" api:"required,nullable"`
	// The cardholder address line 1 provided for verification in the authorization
	// request.
	ProvidedLine1 string `json:"provided_line1" api:"required,nullable"`
	// The postal code provided for verification in the authorization request.
	ProvidedPostalCode string `json:"provided_postal_code" api:"required,nullable"`
	// The address verification result returned to the card network.
	Result RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   realTimeDecisionCardBalanceInquiryVerificationCardholderAddressJSON   `json:"-"`
}

// realTimeDecisionCardBalanceInquiryVerificationCardholderAddressJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiryVerificationCardholderAddress]
type realTimeDecisionCardBalanceInquiryVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult string

const (
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultNotChecked                       RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "not_checked"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultMatch                            RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "match"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultNoMatch                          RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "no_match"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultNotChecked, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultMatch, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultNoMatch, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type RealTimeDecisionCardBalanceInquiryVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                           `json:"provided_middle_name" api:"required,nullable"`
	JSON               realTimeDecisionCardBalanceInquiryVerificationCardholderNameJSON `json:"-"`
}

// realTimeDecisionCardBalanceInquiryVerificationCardholderNameJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionCardBalanceInquiryVerificationCardholderName]
type realTimeDecisionCardBalanceInquiryVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *RealTimeDecisionCardBalanceInquiryVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionCardBalanceInquiryVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// The category of the Real-Time Decision.
type RealTimeDecisionCategory string

const (
	RealTimeDecisionCategoryCardAuthorizationRequested           RealTimeDecisionCategory = "card_authorization_requested"
	RealTimeDecisionCategoryCardBalanceInquiryRequested          RealTimeDecisionCategory = "card_balance_inquiry_requested"
	RealTimeDecisionCategoryCardAuthenticationRequested          RealTimeDecisionCategory = "card_authentication_requested"
	RealTimeDecisionCategoryCardAuthenticationChallengeRequested RealTimeDecisionCategory = "card_authentication_challenge_requested"
	RealTimeDecisionCategoryDigitalWalletTokenRequested          RealTimeDecisionCategory = "digital_wallet_token_requested"
	RealTimeDecisionCategoryDigitalWalletAuthenticationRequested RealTimeDecisionCategory = "digital_wallet_authentication_requested"
)

func (r RealTimeDecisionCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCategoryCardAuthorizationRequested, RealTimeDecisionCategoryCardBalanceInquiryRequested, RealTimeDecisionCategoryCardAuthenticationRequested, RealTimeDecisionCategoryCardAuthenticationChallengeRequested, RealTimeDecisionCategoryDigitalWalletTokenRequested, RealTimeDecisionCategoryDigitalWalletAuthenticationRequested:
		return true
	}
	return false
}

// Fields related to a digital wallet authentication attempt.
type RealTimeDecisionDigitalWalletAuthentication struct {
	// The identifier of the Card that is being tokenized.
	CardID string `json:"card_id" api:"required"`
	// The channel to send the card user their one-time passcode.
	Channel RealTimeDecisionDigitalWalletAuthenticationChannel `json:"channel" api:"required"`
	// The digital wallet app being used.
	DigitalWallet RealTimeDecisionDigitalWalletAuthenticationDigitalWallet `json:"digital_wallet" api:"required"`
	// The email to send the one-time passcode to if `channel` is equal to `email`.
	Email string `json:"email" api:"required,nullable"`
	// The one-time passcode to send the card user.
	OneTimePasscode string `json:"one_time_passcode" api:"required"`
	// The phone number to send the one-time passcode to if `channel` is equal to
	// `sms`.
	Phone string `json:"phone" api:"required,nullable"`
	// Whether your application successfully delivered the one-time passcode.
	Result RealTimeDecisionDigitalWalletAuthenticationResult `json:"result" api:"required,nullable"`
	JSON   realTimeDecisionDigitalWalletAuthenticationJSON   `json:"-"`
}

// realTimeDecisionDigitalWalletAuthenticationJSON contains the JSON metadata for
// the struct [RealTimeDecisionDigitalWalletAuthentication]
type realTimeDecisionDigitalWalletAuthenticationJSON struct {
	CardID          apijson.Field
	Channel         apijson.Field
	DigitalWallet   apijson.Field
	Email           apijson.Field
	OneTimePasscode apijson.Field
	Phone           apijson.Field
	Result          apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletAuthentication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletAuthenticationJSON) RawJSON() string {
	return r.raw
}

// The channel to send the card user their one-time passcode.
type RealTimeDecisionDigitalWalletAuthenticationChannel string

const (
	RealTimeDecisionDigitalWalletAuthenticationChannelSMS   RealTimeDecisionDigitalWalletAuthenticationChannel = "sms"
	RealTimeDecisionDigitalWalletAuthenticationChannelEmail RealTimeDecisionDigitalWalletAuthenticationChannel = "email"
)

func (r RealTimeDecisionDigitalWalletAuthenticationChannel) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletAuthenticationChannelSMS, RealTimeDecisionDigitalWalletAuthenticationChannelEmail:
		return true
	}
	return false
}

// The digital wallet app being used.
type RealTimeDecisionDigitalWalletAuthenticationDigitalWallet string

const (
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletApplePay   RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "apple_pay"
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletGooglePay  RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "google_pay"
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletSamsungPay RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "samsung_pay"
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletGarminPay  RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "garmin_pay"
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletUnknown    RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "unknown"
)

func (r RealTimeDecisionDigitalWalletAuthenticationDigitalWallet) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletAuthenticationDigitalWalletApplePay, RealTimeDecisionDigitalWalletAuthenticationDigitalWalletGooglePay, RealTimeDecisionDigitalWalletAuthenticationDigitalWalletSamsungPay, RealTimeDecisionDigitalWalletAuthenticationDigitalWalletGarminPay, RealTimeDecisionDigitalWalletAuthenticationDigitalWalletUnknown:
		return true
	}
	return false
}

// Whether your application successfully delivered the one-time passcode.
type RealTimeDecisionDigitalWalletAuthenticationResult string

const (
	RealTimeDecisionDigitalWalletAuthenticationResultSuccess RealTimeDecisionDigitalWalletAuthenticationResult = "success"
	RealTimeDecisionDigitalWalletAuthenticationResultFailure RealTimeDecisionDigitalWalletAuthenticationResult = "failure"
)

func (r RealTimeDecisionDigitalWalletAuthenticationResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletAuthenticationResultSuccess, RealTimeDecisionDigitalWalletAuthenticationResultFailure:
		return true
	}
	return false
}

// Fields related to a digital wallet token provisioning attempt.
type RealTimeDecisionDigitalWalletToken struct {
	// The identifier of the Card that is being tokenized.
	CardID string `json:"card_id" api:"required"`
	// The cardholder adding the card to the digital wallet.
	Cardholder RealTimeDecisionDigitalWalletTokenCardholder `json:"cardholder" api:"required"`
	// Whether or not the provisioning request was approved. This will be null until
	// the real time decision is responded to.
	Decision RealTimeDecisionDigitalWalletTokenDecision `json:"decision" api:"required,nullable"`
	// Device that is being used to provision the digital wallet token.
	Device RealTimeDecisionDigitalWalletTokenDevice `json:"device" api:"required"`
	// The digital wallet app being used.
	DigitalWallet RealTimeDecisionDigitalWalletTokenDigitalWallet `json:"digital_wallet" api:"required"`
	// The card network the token is being provisioned on.
	Network RealTimeDecisionDigitalWalletTokenNetwork `json:"network" api:"required"`
	// How the card number was provided to the digital wallet.
	PrimaryAccountNumberSource RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource `json:"primary_account_number_source" api:"required,nullable"`
	// The digital wallet or merchant that requested the token.
	TokenRequestorDetails RealTimeDecisionDigitalWalletTokenTokenRequestorDetails `json:"token_requestor_details" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification RealTimeDecisionDigitalWalletTokenVerification `json:"verification" api:"required"`
	// Risk scores provided by Visa for the provisioning request. This field will be
	// present in the JSON response if and only if `network` is equal to `visa`.
	Visa RealTimeDecisionDigitalWalletTokenVisa `json:"visa" api:"required,nullable"`
	// Details about the digital wallet.
	Wallet RealTimeDecisionDigitalWalletTokenWallet `json:"wallet" api:"required"`
	JSON   realTimeDecisionDigitalWalletTokenJSON   `json:"-"`
}

// realTimeDecisionDigitalWalletTokenJSON contains the JSON metadata for the struct
// [RealTimeDecisionDigitalWalletToken]
type realTimeDecisionDigitalWalletTokenJSON struct {
	CardID                     apijson.Field
	Cardholder                 apijson.Field
	Decision                   apijson.Field
	Device                     apijson.Field
	DigitalWallet              apijson.Field
	Network                    apijson.Field
	PrimaryAccountNumberSource apijson.Field
	TokenRequestorDetails      apijson.Field
	Verification               apijson.Field
	Visa                       apijson.Field
	Wallet                     apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletToken) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletTokenJSON) RawJSON() string {
	return r.raw
}

// The cardholder adding the card to the digital wallet.
type RealTimeDecisionDigitalWalletTokenCardholder struct {
	// The cardholder's name, as entered in the digital wallet.
	Name string                                           `json:"name" api:"required,nullable"`
	JSON realTimeDecisionDigitalWalletTokenCardholderJSON `json:"-"`
}

// realTimeDecisionDigitalWalletTokenCardholderJSON contains the JSON metadata for
// the struct [RealTimeDecisionDigitalWalletTokenCardholder]
type realTimeDecisionDigitalWalletTokenCardholderJSON struct {
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletTokenCardholder) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletTokenCardholderJSON) RawJSON() string {
	return r.raw
}

// Whether or not the provisioning request was approved. This will be null until
// the real time decision is responded to.
type RealTimeDecisionDigitalWalletTokenDecision string

const (
	RealTimeDecisionDigitalWalletTokenDecisionApprove RealTimeDecisionDigitalWalletTokenDecision = "approve"
	RealTimeDecisionDigitalWalletTokenDecisionDecline RealTimeDecisionDigitalWalletTokenDecision = "decline"
)

func (r RealTimeDecisionDigitalWalletTokenDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletTokenDecisionApprove, RealTimeDecisionDigitalWalletTokenDecisionDecline:
		return true
	}
	return false
}

// Device that is being used to provision the digital wallet token.
type RealTimeDecisionDigitalWalletTokenDevice struct {
	// Device type.
	DeviceType RealTimeDecisionDigitalWalletTokenDeviceDeviceType `json:"device_type" api:"required,nullable"`
	// ID assigned to the device by the digital wallet provider.
	Identifier string `json:"identifier" api:"required,nullable"`
	// IP address of the device.
	IPAddress string `json:"ip_address" api:"required,nullable"`
	// Name of the device, for example "My Work Phone".
	Name string                                       `json:"name" api:"required,nullable"`
	JSON realTimeDecisionDigitalWalletTokenDeviceJSON `json:"-"`
}

// realTimeDecisionDigitalWalletTokenDeviceJSON contains the JSON metadata for the
// struct [RealTimeDecisionDigitalWalletTokenDevice]
type realTimeDecisionDigitalWalletTokenDeviceJSON struct {
	DeviceType  apijson.Field
	Identifier  apijson.Field
	IPAddress   apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletTokenDevice) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletTokenDeviceJSON) RawJSON() string {
	return r.raw
}

// Device type.
type RealTimeDecisionDigitalWalletTokenDeviceDeviceType string

const (
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeUnknown             RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "unknown"
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeMobilePhone         RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "mobile_phone"
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeTablet              RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "tablet"
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeWatch               RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "watch"
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeMobilephoneOrTablet RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "mobilephone_or_tablet"
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypePc                  RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "pc"
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeHouseholdDevice     RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "household_device"
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeWearableDevice      RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "wearable_device"
	RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeAutomobileDevice    RealTimeDecisionDigitalWalletTokenDeviceDeviceType = "automobile_device"
)

func (r RealTimeDecisionDigitalWalletTokenDeviceDeviceType) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeUnknown, RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeMobilePhone, RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeTablet, RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeWatch, RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeMobilephoneOrTablet, RealTimeDecisionDigitalWalletTokenDeviceDeviceTypePc, RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeHouseholdDevice, RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeWearableDevice, RealTimeDecisionDigitalWalletTokenDeviceDeviceTypeAutomobileDevice:
		return true
	}
	return false
}

// The digital wallet app being used.
type RealTimeDecisionDigitalWalletTokenDigitalWallet string

const (
	RealTimeDecisionDigitalWalletTokenDigitalWalletApplePay   RealTimeDecisionDigitalWalletTokenDigitalWallet = "apple_pay"
	RealTimeDecisionDigitalWalletTokenDigitalWalletGooglePay  RealTimeDecisionDigitalWalletTokenDigitalWallet = "google_pay"
	RealTimeDecisionDigitalWalletTokenDigitalWalletSamsungPay RealTimeDecisionDigitalWalletTokenDigitalWallet = "samsung_pay"
	RealTimeDecisionDigitalWalletTokenDigitalWalletGarminPay  RealTimeDecisionDigitalWalletTokenDigitalWallet = "garmin_pay"
	RealTimeDecisionDigitalWalletTokenDigitalWalletUnknown    RealTimeDecisionDigitalWalletTokenDigitalWallet = "unknown"
)

func (r RealTimeDecisionDigitalWalletTokenDigitalWallet) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletTokenDigitalWalletApplePay, RealTimeDecisionDigitalWalletTokenDigitalWalletGooglePay, RealTimeDecisionDigitalWalletTokenDigitalWalletSamsungPay, RealTimeDecisionDigitalWalletTokenDigitalWalletGarminPay, RealTimeDecisionDigitalWalletTokenDigitalWalletUnknown:
		return true
	}
	return false
}

// The card network the token is being provisioned on.
type RealTimeDecisionDigitalWalletTokenNetwork string

const (
	RealTimeDecisionDigitalWalletTokenNetworkVisa RealTimeDecisionDigitalWalletTokenNetwork = "visa"
)

func (r RealTimeDecisionDigitalWalletTokenNetwork) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletTokenNetworkVisa:
		return true
	}
	return false
}

// How the card number was provided to the digital wallet.
type RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource string

const (
	RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceKeyEntered     RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource = "key_entered"
	RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceOnFile         RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource = "on_file"
	RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceMobileApp      RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource = "mobile_app"
	RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceToken          RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource = "token"
	RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceChipDip        RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource = "chip_dip"
	RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceContactlessTap RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource = "contactless_tap"
)

func (r RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSource) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceKeyEntered, RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceOnFile, RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceMobileApp, RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceToken, RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceChipDip, RealTimeDecisionDigitalWalletTokenPrimaryAccountNumberSourceContactlessTap:
		return true
	}
	return false
}

// The digital wallet or merchant that requested the token.
type RealTimeDecisionDigitalWalletTokenTokenRequestorDetails struct {
	// The identifier assigned to the token requestor by the card network.
	Identifier string `json:"identifier" api:"required"`
	// The name of the token requestor, for example "Apple Inc.".
	Name string                                                      `json:"name" api:"required,nullable"`
	JSON realTimeDecisionDigitalWalletTokenTokenRequestorDetailsJSON `json:"-"`
}

// realTimeDecisionDigitalWalletTokenTokenRequestorDetailsJSON contains the JSON
// metadata for the struct
// [RealTimeDecisionDigitalWalletTokenTokenRequestorDetails]
type realTimeDecisionDigitalWalletTokenTokenRequestorDetailsJSON struct {
	Identifier  apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletTokenTokenRequestorDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletTokenTokenRequestorDetailsJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of cardholder-provided values.
type RealTimeDecisionDigitalWalletTokenVerification struct {
	// Cardholder address provided in the provisioning request and the address on file
	// we verified it against.
	CardholderAddress RealTimeDecisionDigitalWalletTokenVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	JSON              realTimeDecisionDigitalWalletTokenVerificationJSON              `json:"-"`
}

// realTimeDecisionDigitalWalletTokenVerificationJSON contains the JSON metadata
// for the struct [RealTimeDecisionDigitalWalletTokenVerification]
type realTimeDecisionDigitalWalletTokenVerificationJSON struct {
	CardholderAddress apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletTokenVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletTokenVerificationJSON) RawJSON() string {
	return r.raw
}

// Cardholder address provided in the provisioning request and the address on file
// we verified it against.
type RealTimeDecisionDigitalWalletTokenVerificationCardholderAddress struct {
	// Line 1 of the address on file for the cardholder.
	ActualLine1 string `json:"actual_line1" api:"required,nullable"`
	// The postal code of the address on file for the cardholder.
	ActualPostalCode string `json:"actual_postal_code" api:"required,nullable"`
	// The cardholder address line 1 provided for verification in the provisioning
	// request.
	ProvidedLine1 string `json:"provided_line1" api:"required,nullable"`
	// The postal code provided for verification in the provisioning request.
	ProvidedPostalCode string `json:"provided_postal_code" api:"required,nullable"`
	// The address verification result.
	Result RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   realTimeDecisionDigitalWalletTokenVerificationCardholderAddressJSON   `json:"-"`
}

// realTimeDecisionDigitalWalletTokenVerificationCardholderAddressJSON contains the
// JSON metadata for the struct
// [RealTimeDecisionDigitalWalletTokenVerificationCardholderAddress]
type realTimeDecisionDigitalWalletTokenVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletTokenVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletTokenVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result.
type RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult string

const (
	RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultNotChecked                       RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult = "not_checked"
	RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultMatch                            RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult = "match"
	RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultNoMatch                          RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult = "no_match"
	RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultNotChecked, RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultMatch, RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultNoMatch, RealTimeDecisionDigitalWalletTokenVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Risk scores provided by Visa for the provisioning request. This field will be
// present in the JSON response if and only if `network` is equal to `visa`.
type RealTimeDecisionDigitalWalletTokenVisa struct {
	// Visa's risk score for the card, based on its transaction history, from 0 to 99.
	// A higher score indicates a higher risk.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// Visa's risk score for the provisioning request, from 1 to 99. A higher score
	// indicates a higher risk.
	ProvisioningRiskScore int64                                      `json:"provisioning_risk_score" api:"required,nullable"`
	JSON                  realTimeDecisionDigitalWalletTokenVisaJSON `json:"-"`
}

// realTimeDecisionDigitalWalletTokenVisaJSON contains the JSON metadata for the
// struct [RealTimeDecisionDigitalWalletTokenVisa]
type realTimeDecisionDigitalWalletTokenVisaJSON struct {
	NetworkRiskScore      apijson.Field
	ProvisioningRiskScore apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletTokenVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletTokenVisaJSON) RawJSON() string {
	return r.raw
}

// Details about the digital wallet.
type RealTimeDecisionDigitalWalletTokenWallet struct {
	// The number of days since the email address was added to the cardholder's digital
	// wallet account, up to 999.
	AccountEmailAgeDays int64 `json:"account_email_age_days" api:"required,nullable"`
	// An identifier for the cardholder's account with the digital wallet.
	AccountIdentifier string `json:"account_identifier" api:"required,nullable"`
	// How much the digital wallet trusts the cardholder's account, from 1 to 5. A
	// higher score indicates more trust.
	AccountScore int64 `json:"account_score" api:"required,nullable"`
	// How much the digital wallet trusts the device the card is being added to, from 1
	// to 5. A higher score indicates more trust.
	DeviceScore int64 `json:"device_score" api:"required,nullable"`
	// A hash of the email address on the cardholder's digital wallet account.
	EmailHash string                                       `json:"email_hash" api:"required,nullable"`
	JSON      realTimeDecisionDigitalWalletTokenWalletJSON `json:"-"`
}

// realTimeDecisionDigitalWalletTokenWalletJSON contains the JSON metadata for the
// struct [RealTimeDecisionDigitalWalletTokenWallet]
type realTimeDecisionDigitalWalletTokenWalletJSON struct {
	AccountEmailAgeDays apijson.Field
	AccountIdentifier   apijson.Field
	AccountScore        apijson.Field
	DeviceScore         apijson.Field
	EmailHash           apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *RealTimeDecisionDigitalWalletTokenWallet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r realTimeDecisionDigitalWalletTokenWalletJSON) RawJSON() string {
	return r.raw
}

// The status of the Real-Time Decision.
type RealTimeDecisionStatus string

const (
	RealTimeDecisionStatusPending   RealTimeDecisionStatus = "pending"
	RealTimeDecisionStatusResponded RealTimeDecisionStatus = "responded"
	RealTimeDecisionStatusTimedOut  RealTimeDecisionStatus = "timed_out"
)

func (r RealTimeDecisionStatus) IsKnown() bool {
	switch r {
	case RealTimeDecisionStatusPending, RealTimeDecisionStatusResponded, RealTimeDecisionStatusTimedOut:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `real_time_decision`.
type RealTimeDecisionType string

const (
	RealTimeDecisionTypeRealTimeDecision RealTimeDecisionType = "real_time_decision"
)

func (r RealTimeDecisionType) IsKnown() bool {
	switch r {
	case RealTimeDecisionTypeRealTimeDecision:
		return true
	}
	return false
}

type RealTimeDecisionActionParams struct {
	// If the Real-Time Decision relates to a 3DS card authentication attempt, this
	// object contains your response to the authentication.
	CardAuthentication param.Field[RealTimeDecisionActionParamsCardAuthentication] `json:"card_authentication"`
	// If the Real-Time Decision relates to 3DS card authentication challenge delivery,
	// this object contains your response.
	CardAuthenticationChallenge param.Field[RealTimeDecisionActionParamsCardAuthenticationChallenge] `json:"card_authentication_challenge"`
	// If the Real-Time Decision relates to a card authorization attempt, this object
	// contains your response to the authorization.
	CardAuthorization param.Field[RealTimeDecisionActionParamsCardAuthorization] `json:"card_authorization"`
	// If the Real-Time Decision relates to a card balance inquiry attempt, this object
	// contains your response to the inquiry.
	CardBalanceInquiry param.Field[RealTimeDecisionActionParamsCardBalanceInquiry] `json:"card_balance_inquiry"`
	// If the Real-Time Decision relates to a digital wallet authentication attempt,
	// this object contains your response to the authentication.
	DigitalWalletAuthentication param.Field[RealTimeDecisionActionParamsDigitalWalletAuthentication] `json:"digital_wallet_authentication"`
	// If the Real-Time Decision relates to a digital wallet token provisioning
	// attempt, this object contains your response to the attempt.
	DigitalWalletToken param.Field[RealTimeDecisionActionParamsDigitalWalletToken] `json:"digital_wallet_token"`
}

func (r RealTimeDecisionActionParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// If the Real-Time Decision relates to a 3DS card authentication attempt, this
// object contains your response to the authentication.
type RealTimeDecisionActionParamsCardAuthentication struct {
	// Whether the card authentication attempt should be approved or declined.
	Decision param.Field[RealTimeDecisionActionParamsCardAuthenticationDecision] `json:"decision" api:"required"`
}

func (r RealTimeDecisionActionParamsCardAuthentication) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether the card authentication attempt should be approved or declined.
type RealTimeDecisionActionParamsCardAuthenticationDecision string

const (
	RealTimeDecisionActionParamsCardAuthenticationDecisionApprove   RealTimeDecisionActionParamsCardAuthenticationDecision = "approve"
	RealTimeDecisionActionParamsCardAuthenticationDecisionChallenge RealTimeDecisionActionParamsCardAuthenticationDecision = "challenge"
	RealTimeDecisionActionParamsCardAuthenticationDecisionDeny      RealTimeDecisionActionParamsCardAuthenticationDecision = "deny"
)

func (r RealTimeDecisionActionParamsCardAuthenticationDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthenticationDecisionApprove, RealTimeDecisionActionParamsCardAuthenticationDecisionChallenge, RealTimeDecisionActionParamsCardAuthenticationDecisionDeny:
		return true
	}
	return false
}

// If the Real-Time Decision relates to 3DS card authentication challenge delivery,
// this object contains your response.
type RealTimeDecisionActionParamsCardAuthenticationChallenge struct {
	// Whether the card authentication challenge was successfully delivered to the
	// cardholder.
	Result param.Field[RealTimeDecisionActionParamsCardAuthenticationChallengeResult] `json:"result" api:"required"`
	// If your application was able to deliver the one-time code, this contains
	// metadata about the delivery.
	Success param.Field[RealTimeDecisionActionParamsCardAuthenticationChallengeSuccess] `json:"success"`
}

func (r RealTimeDecisionActionParamsCardAuthenticationChallenge) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether the card authentication challenge was successfully delivered to the
// cardholder.
type RealTimeDecisionActionParamsCardAuthenticationChallengeResult string

const (
	RealTimeDecisionActionParamsCardAuthenticationChallengeResultSuccess RealTimeDecisionActionParamsCardAuthenticationChallengeResult = "success"
	RealTimeDecisionActionParamsCardAuthenticationChallengeResultFailure RealTimeDecisionActionParamsCardAuthenticationChallengeResult = "failure"
)

func (r RealTimeDecisionActionParamsCardAuthenticationChallengeResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthenticationChallengeResultSuccess, RealTimeDecisionActionParamsCardAuthenticationChallengeResultFailure:
		return true
	}
	return false
}

// If your application was able to deliver the one-time code, this contains
// metadata about the delivery.
type RealTimeDecisionActionParamsCardAuthenticationChallengeSuccess struct {
	// The email address that was used to deliver the one-time code to the cardholder.
	Email param.Field[string] `json:"email" format:"email"`
	// The phone number that was used to deliver the one-time code to the cardholder
	// via SMS.
	Phone param.Field[string] `json:"phone"`
}

func (r RealTimeDecisionActionParamsCardAuthenticationChallengeSuccess) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// If the Real-Time Decision relates to a card authorization attempt, this object
// contains your response to the authorization.
type RealTimeDecisionActionParamsCardAuthorization struct {
	// Whether the card authorization should be approved or declined.
	Decision param.Field[RealTimeDecisionActionParamsCardAuthorizationDecision] `json:"decision" api:"required"`
	// If your application approves the authorization, this contains metadata about
	// your decision to approve. Your response here is advisory to the acquiring bank.
	// The bank may choose to reverse the authorization if you approve the transaction
	// but indicate the address does not match.
	Approval param.Field[RealTimeDecisionActionParamsCardAuthorizationApproval] `json:"approval"`
	// If your application declines the authorization, this contains details about the
	// decline.
	Decline     param.Field[RealTimeDecisionActionParamsCardAuthorizationDecline] `json:"decline"`
	ExtraFields map[string]interface{}                                            `json:"-,extras"`
}

func (r RealTimeDecisionActionParamsCardAuthorization) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether the card authorization should be approved or declined.
type RealTimeDecisionActionParamsCardAuthorizationDecision string

const (
	RealTimeDecisionActionParamsCardAuthorizationDecisionApprove RealTimeDecisionActionParamsCardAuthorizationDecision = "approve"
	RealTimeDecisionActionParamsCardAuthorizationDecisionDecline RealTimeDecisionActionParamsCardAuthorizationDecision = "decline"
)

func (r RealTimeDecisionActionParamsCardAuthorizationDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthorizationDecisionApprove, RealTimeDecisionActionParamsCardAuthorizationDecisionDecline:
		return true
	}
	return false
}

// If your application approves the authorization, this contains metadata about
// your decision to approve. Your response here is advisory to the acquiring bank.
// The bank may choose to reverse the authorization if you approve the transaction
// but indicate the address does not match.
type RealTimeDecisionActionParamsCardAuthorizationApproval struct {
	// Your decisions on whether or not each provided address component is a match.
	// Your response here is evaluated against the customer's provided `postal_code`
	// and `line1`, and an appropriate network response is generated. For more
	// information, see our
	// [Address Verification System Codes and Overrides](https://increase.com/documentation/address-verification-system-codes-and-overrides)
	// guide.
	CardholderAddressVerificationResult param.Field[RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResult] `json:"cardholder_address_verification_result"`
	// If the transaction supports partial approvals
	// (`partial_approval_capability: supported`) the `partial_amount` can be provided
	// in the transaction's settlement currency to approve a lower amount than was
	// requested.
	PartialAmount param.Field[int64] `json:"partial_amount"`
}

func (r RealTimeDecisionActionParamsCardAuthorizationApproval) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Your decisions on whether or not each provided address component is a match.
// Your response here is evaluated against the customer's provided `postal_code`
// and `line1`, and an appropriate network response is generated. For more
// information, see our
// [Address Verification System Codes and Overrides](https://increase.com/documentation/address-verification-system-codes-and-overrides)
// guide.
type RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResult struct {
	// Your decision on the address line of the provided address.
	Line1 param.Field[RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1] `json:"line1" api:"required"`
	// Your decision on the postal code of the provided address.
	PostalCode param.Field[RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode] `json:"postal_code" api:"required"`
}

func (r RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResult) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Your decision on the address line of the provided address.
type RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 string

const (
	RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1Match   RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 = "match"
	RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1NoMatch RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 = "no_match"
)

func (r RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1Match, RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1NoMatch:
		return true
	}
	return false
}

// Your decision on the postal code of the provided address.
type RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode string

const (
	RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCodeMatch   RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode = "match"
	RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCodeNoMatch RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode = "no_match"
)

func (r RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCodeMatch, RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCodeNoMatch:
		return true
	}
	return false
}

// If your application declines the authorization, this contains details about the
// decline.
type RealTimeDecisionActionParamsCardAuthorizationDecline struct {
	// The reason the card authorization was declined. This translates to a specific
	// decline code that is sent to the card network.
	Reason param.Field[RealTimeDecisionActionParamsCardAuthorizationDeclineReason] `json:"reason" api:"required"`
}

func (r RealTimeDecisionActionParamsCardAuthorizationDecline) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The reason the card authorization was declined. This translates to a specific
// decline code that is sent to the card network.
type RealTimeDecisionActionParamsCardAuthorizationDeclineReason string

const (
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonInsufficientFunds                        RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "insufficient_funds"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonTransactionNeverAllowed                  RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "transaction_never_allowed"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonExceedsApprovalLimit                     RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "exceeds_approval_limit"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonCardTemporarilyDisabled                  RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "card_temporarily_disabled"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonSuspectedFraud                           RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "suspected_fraud"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonAdditionalCustomerAuthenticationRequired RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "additional_customer_authentication_required"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonOther                                    RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "other"
)

func (r RealTimeDecisionActionParamsCardAuthorizationDeclineReason) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthorizationDeclineReasonInsufficientFunds, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonTransactionNeverAllowed, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonExceedsApprovalLimit, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonCardTemporarilyDisabled, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonSuspectedFraud, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonAdditionalCustomerAuthenticationRequired, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonOther:
		return true
	}
	return false
}

// If the Real-Time Decision relates to a card balance inquiry attempt, this object
// contains your response to the inquiry.
type RealTimeDecisionActionParamsCardBalanceInquiry struct {
	// Whether the card balance inquiry should be approved or declined.
	Decision param.Field[RealTimeDecisionActionParamsCardBalanceInquiryDecision] `json:"decision" api:"required"`
	// If your application approves the balance inquiry, this contains metadata about
	// your decision to approve.
	Approval param.Field[RealTimeDecisionActionParamsCardBalanceInquiryApproval] `json:"approval"`
}

func (r RealTimeDecisionActionParamsCardBalanceInquiry) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether the card balance inquiry should be approved or declined.
type RealTimeDecisionActionParamsCardBalanceInquiryDecision string

const (
	RealTimeDecisionActionParamsCardBalanceInquiryDecisionApprove RealTimeDecisionActionParamsCardBalanceInquiryDecision = "approve"
	RealTimeDecisionActionParamsCardBalanceInquiryDecisionDecline RealTimeDecisionActionParamsCardBalanceInquiryDecision = "decline"
)

func (r RealTimeDecisionActionParamsCardBalanceInquiryDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardBalanceInquiryDecisionApprove, RealTimeDecisionActionParamsCardBalanceInquiryDecisionDecline:
		return true
	}
	return false
}

// If your application approves the balance inquiry, this contains metadata about
// your decision to approve.
type RealTimeDecisionActionParamsCardBalanceInquiryApproval struct {
	// The balance on the card in the settlement currency of the transaction.
	Balance param.Field[int64] `json:"balance" api:"required"`
}

func (r RealTimeDecisionActionParamsCardBalanceInquiryApproval) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// If the Real-Time Decision relates to a digital wallet authentication attempt,
// this object contains your response to the authentication.
type RealTimeDecisionActionParamsDigitalWalletAuthentication struct {
	// Whether your application was able to deliver the one-time passcode.
	Result param.Field[RealTimeDecisionActionParamsDigitalWalletAuthenticationResult] `json:"result" api:"required"`
	// If your application was able to deliver the one-time passcode, this contains
	// metadata about the delivery. Exactly one of `phone` or `email` must be provided.
	Success param.Field[RealTimeDecisionActionParamsDigitalWalletAuthenticationSuccess] `json:"success"`
}

func (r RealTimeDecisionActionParamsDigitalWalletAuthentication) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether your application was able to deliver the one-time passcode.
type RealTimeDecisionActionParamsDigitalWalletAuthenticationResult string

const (
	RealTimeDecisionActionParamsDigitalWalletAuthenticationResultSuccess RealTimeDecisionActionParamsDigitalWalletAuthenticationResult = "success"
	RealTimeDecisionActionParamsDigitalWalletAuthenticationResultFailure RealTimeDecisionActionParamsDigitalWalletAuthenticationResult = "failure"
)

func (r RealTimeDecisionActionParamsDigitalWalletAuthenticationResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsDigitalWalletAuthenticationResultSuccess, RealTimeDecisionActionParamsDigitalWalletAuthenticationResultFailure:
		return true
	}
	return false
}

// If your application was able to deliver the one-time passcode, this contains
// metadata about the delivery. Exactly one of `phone` or `email` must be provided.
type RealTimeDecisionActionParamsDigitalWalletAuthenticationSuccess struct {
	// The email address that was used to verify the cardholder via one-time passcode.
	Email param.Field[string] `json:"email" format:"email"`
	// The phone number that was used to verify the cardholder via one-time passcode
	// over SMS.
	Phone param.Field[string] `json:"phone"`
}

func (r RealTimeDecisionActionParamsDigitalWalletAuthenticationSuccess) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// If the Real-Time Decision relates to a digital wallet token provisioning
// attempt, this object contains your response to the attempt.
type RealTimeDecisionActionParamsDigitalWalletToken struct {
	// If your application approves the provisioning attempt, this contains metadata
	// about the digital wallet token that will be generated.
	Approval param.Field[RealTimeDecisionActionParamsDigitalWalletTokenApproval] `json:"approval"`
	// If your application declines the provisioning attempt, this contains details
	// about the decline.
	Decline param.Field[RealTimeDecisionActionParamsDigitalWalletTokenDecline] `json:"decline"`
}

func (r RealTimeDecisionActionParamsDigitalWalletToken) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// If your application approves the provisioning attempt, this contains metadata
// about the digital wallet token that will be generated.
type RealTimeDecisionActionParamsDigitalWalletTokenApproval struct {
	// An email address that can be used to verify the cardholder via one-time
	// passcode.
	Email param.Field[string] `json:"email" format:"email"`
	// A phone number that can be used to verify the cardholder via one-time passcode
	// over SMS.
	Phone param.Field[string] `json:"phone"`
}

func (r RealTimeDecisionActionParamsDigitalWalletTokenApproval) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// If your application declines the provisioning attempt, this contains details
// about the decline.
type RealTimeDecisionActionParamsDigitalWalletTokenDecline struct {
	// Why the tokenization attempt was declined. This is for logging purposes only and
	// is not displayed to the end-user.
	Reason param.Field[string] `json:"reason"`
}

func (r RealTimeDecisionActionParamsDigitalWalletTokenDecline) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
