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

// CardPaymentService contains methods and other services that help with
// interacting with the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCardPaymentService] method instead.
type CardPaymentService struct {
	Options []option.RequestOption
}

// NewCardPaymentService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCardPaymentService(opts ...option.RequestOption) (r *CardPaymentService) {
	r = &CardPaymentService{}
	r.Options = opts
	return
}

// Retrieve a Card Payment
func (r *CardPaymentService) Get(ctx context.Context, cardPaymentID string, opts ...option.RequestOption) (res *CardPayment, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardPaymentID == "" {
		err = errors.New("missing required card_payment_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("card_payments/%s", cardPaymentID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List Card Payments
func (r *CardPaymentService) List(ctx context.Context, query CardPaymentListParams, opts ...option.RequestOption) (res *pagination.Page[CardPayment], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "card_payments"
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

// List Card Payments
func (r *CardPaymentService) ListAutoPaging(ctx context.Context, query CardPaymentListParams, opts ...option.RequestOption) *pagination.PageAutoPager[CardPayment] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Card Payments group together interactions related to a single card payment, such
// as an authorization and its corresponding settlement. For more information, see
// our guide on the
// [Card Payment lifecycle](https://increase.com/documentation/card-payment-lifecycle).
type CardPayment struct {
	// The Card Payment identifier.
	ID string `json:"id" api:"required"`
	// The identifier for the Account the Transaction belongs to.
	AccountID string `json:"account_id" api:"required"`
	// The Card identifier for this payment.
	CardID string `json:"card_id" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the Card
	// Payment was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The Digital Wallet Token identifier for this payment.
	DigitalWalletTokenID string `json:"digital_wallet_token_id" api:"required,nullable"`
	// The interactions related to this card payment.
	Elements []CardPaymentElement `json:"elements" api:"required"`
	// The Physical Card identifier for this payment.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The summarized state of this card payment.
	State CardPaymentState `json:"state" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_payment`.
	Type CardPaymentType `json:"type" api:"required"`
	JSON cardPaymentJSON `json:"-"`
}

// cardPaymentJSON contains the JSON metadata for the struct [CardPayment]
type cardPaymentJSON struct {
	ID                   apijson.Field
	AccountID            apijson.Field
	CardID               apijson.Field
	CreatedAt            apijson.Field
	DigitalWalletTokenID apijson.Field
	Elements             apijson.Field
	PhysicalCardID       apijson.Field
	State                apijson.Field
	Type                 apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentJSON) RawJSON() string {
	return r.raw
}

type CardPaymentElement struct {
	// The type of the resource. We may add additional possible values for this enum
	// over time; your application should be able to handle such additions gracefully.
	Category CardPaymentElementsCategory `json:"category" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the card payment element was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A Card Authentication object. This field will be present in the JSON response if
	// and only if `category` is equal to `card_authentication`. Card Authentications
	// are attempts to authenticate a transaction or a card with 3DS.
	CardAuthentication CardPaymentElementsCardAuthentication `json:"card_authentication" api:"nullable"`
	// A Card Authorization object. This field will be present in the JSON response if
	// and only if `category` is equal to `card_authorization`. Card Authorizations are
	// temporary holds placed on a customer's funds with the intent to later clear a
	// transaction.
	CardAuthorization CardPaymentElementsCardAuthorization `json:"card_authorization" api:"nullable"`
	// A Card Authorization Expiration object. This field will be present in the JSON
	// response if and only if `category` is equal to `card_authorization_expiration`.
	// Card Authorization Expirations are cancellations of authorizations that were
	// never settled by the acquirer.
	CardAuthorizationExpiration CardPaymentElementsCardAuthorizationExpiration `json:"card_authorization_expiration" api:"nullable"`
	// A Card Balance Inquiry object. This field will be present in the JSON response
	// if and only if `category` is equal to `card_balance_inquiry`. Card Balance
	// Inquiries are transactions that allow merchants to check the available balance
	// on a card without placing a hold on funds, commonly used when a customer
	// requests their balance at an ATM.
	CardBalanceInquiry CardPaymentElementsCardBalanceInquiry `json:"card_balance_inquiry" api:"nullable"`
	// A Card Decline object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_decline`.
	CardDecline CardPaymentElementsCardDecline `json:"card_decline" api:"nullable"`
	// A Card Financial object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_financial`. Card Financials are card
	// transactions that have cleared and settled. Unlike a Card Settlement, which
	// clears a previous authorization, a Card Financial is usually authorized and
	// cleared in a single message. On single-message networks, an acquirer can instead
	// send an authorization followed by a non-declinable advice to complete it. In
	// that case, the Card Financial has an `actioner` of `network` and completes the
	// earlier Card Authorization on the same Card Payment.
	CardFinancial CardPaymentElementsCardFinancial `json:"card_financial" api:"nullable"`
	// A Card Fuel Confirmation object. This field will be present in the JSON response
	// if and only if `category` is equal to `card_fuel_confirmation`. Card Fuel
	// Confirmations update the amount of a Card Authorization after a fuel pump
	// transaction is completed.
	CardFuelConfirmation CardPaymentElementsCardFuelConfirmation `json:"card_fuel_confirmation" api:"nullable"`
	// A Card Increment object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_increment`. Card Increments increase the
	// pending amount of an authorized transaction.
	CardIncrement CardPaymentElementsCardIncrement `json:"card_increment" api:"nullable"`
	// A Card Refund object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_refund`. Card Refunds move money back to
	// the cardholder. While they are usually connected to a Card Settlement, an
	// acquirer can also refund money directly to a card without relation to a
	// transaction.
	CardRefund CardPaymentElementsCardRefund `json:"card_refund" api:"nullable"`
	// A Card Reversal object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_reversal`. Card Reversals cancel parts of
	// or the entirety of an existing Card Authorization.
	CardReversal CardPaymentElementsCardReversal `json:"card_reversal" api:"nullable"`
	// A Card Settlement object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_settlement`. Card Settlements are card
	// transactions that have cleared and settled. While a settlement is usually
	// preceded by an authorization, an acquirer can also directly clear a transaction
	// without first authorizing it.
	CardSettlement CardPaymentElementsCardSettlement `json:"card_settlement" api:"nullable"`
	// An Inbound Card Validation object. This field will be present in the JSON
	// response if and only if `category` is equal to `card_validation`. Inbound Card
	// Validations are requests from a merchant to verify that a card number and
	// optionally its address and/or Card Verification Value are valid.
	CardValidation CardPaymentElementsCardValidation `json:"card_validation" api:"nullable"`
	// If the category of this Transaction source is equal to `other`, this field will
	// contain an empty object, otherwise it will contain null.
	Other CardPaymentElementsOther `json:"other" api:"nullable"`
	JSON  cardPaymentElementJSON   `json:"-"`
}

// cardPaymentElementJSON contains the JSON metadata for the struct
// [CardPaymentElement]
type cardPaymentElementJSON struct {
	Category                    apijson.Field
	CreatedAt                   apijson.Field
	CardAuthentication          apijson.Field
	CardAuthorization           apijson.Field
	CardAuthorizationExpiration apijson.Field
	CardBalanceInquiry          apijson.Field
	CardDecline                 apijson.Field
	CardFinancial               apijson.Field
	CardFuelConfirmation        apijson.Field
	CardIncrement               apijson.Field
	CardRefund                  apijson.Field
	CardReversal                apijson.Field
	CardSettlement              apijson.Field
	CardValidation              apijson.Field
	Other                       apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementJSON) RawJSON() string {
	return r.raw
}

// The type of the resource. We may add additional possible values for this enum
// over time; your application should be able to handle such additions gracefully.
type CardPaymentElementsCategory string

const (
	CardPaymentElementsCategoryCardAuthorization           CardPaymentElementsCategory = "card_authorization"
	CardPaymentElementsCategoryCardAuthentication          CardPaymentElementsCategory = "card_authentication"
	CardPaymentElementsCategoryCardBalanceInquiry          CardPaymentElementsCategory = "card_balance_inquiry"
	CardPaymentElementsCategoryCardValidation              CardPaymentElementsCategory = "card_validation"
	CardPaymentElementsCategoryCardDecline                 CardPaymentElementsCategory = "card_decline"
	CardPaymentElementsCategoryCardReversal                CardPaymentElementsCategory = "card_reversal"
	CardPaymentElementsCategoryCardAuthorizationExpiration CardPaymentElementsCategory = "card_authorization_expiration"
	CardPaymentElementsCategoryCardIncrement               CardPaymentElementsCategory = "card_increment"
	CardPaymentElementsCategoryCardSettlement              CardPaymentElementsCategory = "card_settlement"
	CardPaymentElementsCategoryCardRefund                  CardPaymentElementsCategory = "card_refund"
	CardPaymentElementsCategoryCardFuelConfirmation        CardPaymentElementsCategory = "card_fuel_confirmation"
	CardPaymentElementsCategoryCardFinancial               CardPaymentElementsCategory = "card_financial"
	CardPaymentElementsCategoryOther                       CardPaymentElementsCategory = "other"
)

func (r CardPaymentElementsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCategoryCardAuthorization, CardPaymentElementsCategoryCardAuthentication, CardPaymentElementsCategoryCardBalanceInquiry, CardPaymentElementsCategoryCardValidation, CardPaymentElementsCategoryCardDecline, CardPaymentElementsCategoryCardReversal, CardPaymentElementsCategoryCardAuthorizationExpiration, CardPaymentElementsCategoryCardIncrement, CardPaymentElementsCategoryCardSettlement, CardPaymentElementsCategoryCardRefund, CardPaymentElementsCategoryCardFuelConfirmation, CardPaymentElementsCategoryCardFinancial, CardPaymentElementsCategoryOther:
		return true
	}
	return false
}

// A Card Authentication object. This field will be present in the JSON response if
// and only if `category` is equal to `card_authentication`. Card Authentications
// are attempts to authenticate a transaction or a card with 3DS.
type CardPaymentElementsCardAuthentication struct {
	// The Card Authentication identifier.
	ID string `json:"id" api:"required"`
	// A unique identifier assigned by the Access Control Server (us) for this
	// transaction.
	AccessControlServerTransactionIdentifier string `json:"access_control_server_transaction_identifier" api:"required"`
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
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The email address of the cardholder.
	CardholderEmail string `json:"cardholder_email" api:"required,nullable"`
	// The name of the cardholder.
	CardholderName string `json:"cardholder_name" api:"required,nullable"`
	// Details about the challenge, if one was requested.
	Challenge CardPaymentElementsCardAuthenticationChallenge `json:"challenge" api:"required,nullable"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the Card
	// Authentication was attempted.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The reason why this authentication attempt was denied, if it was.
	DenyReason CardPaymentElementsCardAuthenticationDenyReason `json:"deny_reason" api:"required,nullable"`
	// The device channel of the card authentication attempt.
	DeviceChannel CardPaymentElementsCardAuthenticationDeviceChannel `json:"device_channel" api:"required"`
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
	MessageCategory CardPaymentElementsCardAuthenticationMessageCategory `json:"message_category" api:"required"`
	// The ID of a prior Card Authentication that the requestor used to authenticate
	// this cardholder for a previous transaction.
	PriorAuthenticatedCardPaymentID string `json:"prior_authenticated_card_payment_id" api:"required,nullable"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// authentication attempt.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The 3DS requestor authentication indicator describes why the authentication
	// attempt is performed, such as for a recurring transaction.
	RequestorAuthenticationIndicator CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator `json:"requestor_authentication_indicator" api:"required,nullable"`
	// Indicates whether a challenge is requested for this transaction.
	RequestorChallengeIndicator CardPaymentElementsCardAuthenticationRequestorChallengeIndicator `json:"requestor_challenge_indicator" api:"required,nullable"`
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
	// The status of the card authentication.
	Status CardPaymentElementsCardAuthenticationStatus `json:"status" api:"required"`
	// A unique identifier assigned by the 3DS Server initiating the authentication
	// attempt for this transaction.
	ThreeDSecureServerTransactionIdentifier string `json:"three_d_secure_server_transaction_identifier" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_authentication`.
	Type        CardPaymentElementsCardAuthenticationType `json:"type" api:"required"`
	ExtraFields map[string]interface{}                    `json:"-" api:"extrafields"`
	JSON        cardPaymentElementsCardAuthenticationJSON `json:"-"`
}

// cardPaymentElementsCardAuthenticationJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardAuthentication]
type cardPaymentElementsCardAuthenticationJSON struct {
	ID                                       apijson.Field
	AccessControlServerTransactionIdentifier apijson.Field
	BillingAddressCity                       apijson.Field
	BillingAddressCountry                    apijson.Field
	BillingAddressLine1                      apijson.Field
	BillingAddressLine2                      apijson.Field
	BillingAddressLine3                      apijson.Field
	BillingAddressPostalCode                 apijson.Field
	BillingAddressState                      apijson.Field
	CardID                                   apijson.Field
	CardPaymentID                            apijson.Field
	CardholderEmail                          apijson.Field
	CardholderName                           apijson.Field
	Challenge                                apijson.Field
	CreatedAt                                apijson.Field
	DenyReason                               apijson.Field
	DeviceChannel                            apijson.Field
	DirectoryServerTransactionIdentifier     apijson.Field
	MerchantAcceptorID                       apijson.Field
	MerchantCategoryCode                     apijson.Field
	MerchantCountry                          apijson.Field
	MerchantName                             apijson.Field
	MessageCategory                          apijson.Field
	PriorAuthenticatedCardPaymentID          apijson.Field
	RealTimeDecisionID                       apijson.Field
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
	Status                                   apijson.Field
	ThreeDSecureServerTransactionIdentifier  apijson.Field
	Type                                     apijson.Field
	raw                                      string
	ExtraFields                              map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthentication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationJSON) RawJSON() string {
	return r.raw
}

// Details about the challenge, if one was requested.
type CardPaymentElementsCardAuthenticationChallenge struct {
	// Details about the challenge verification attempts, if any happened.
	Attempts []CardPaymentElementsCardAuthenticationChallengeAttempt `json:"attempts" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the Card
	// Authentication Challenge was started.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The one-time code used for the Card Authentication Challenge.
	OneTimeCode string `json:"one_time_code" api:"required"`
	// The identifier of the Real-Time Decision used to deliver this challenge.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The method used to verify the Card Authentication Challenge.
	VerificationMethod CardPaymentElementsCardAuthenticationChallengeVerificationMethod `json:"verification_method" api:"required"`
	// E.g., the email address or phone number used for the Card Authentication
	// Challenge.
	VerificationValue string                                             `json:"verification_value" api:"required,nullable"`
	JSON              cardPaymentElementsCardAuthenticationChallengeJSON `json:"-"`
}

// cardPaymentElementsCardAuthenticationChallengeJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardAuthenticationChallenge]
type cardPaymentElementsCardAuthenticationChallengeJSON struct {
	Attempts           apijson.Field
	CreatedAt          apijson.Field
	OneTimeCode        apijson.Field
	RealTimeDecisionID apijson.Field
	VerificationMethod apijson.Field
	VerificationValue  apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthenticationChallenge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationChallengeJSON) RawJSON() string {
	return r.raw
}

type CardPaymentElementsCardAuthenticationChallengeAttempt struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the Card
	// Authentication Challenge Attempt.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The outcome of the Card Authentication Challenge Attempt.
	Outcome CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome `json:"outcome" api:"required"`
	JSON    cardPaymentElementsCardAuthenticationChallengeAttemptJSON     `json:"-"`
}

// cardPaymentElementsCardAuthenticationChallengeAttemptJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardAuthenticationChallengeAttempt]
type cardPaymentElementsCardAuthenticationChallengeAttemptJSON struct {
	CreatedAt   apijson.Field
	Outcome     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthenticationChallengeAttempt) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationChallengeAttemptJSON) RawJSON() string {
	return r.raw
}

// The outcome of the Card Authentication Challenge Attempt.
type CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome string

const (
	CardPaymentElementsCardAuthenticationChallengeAttemptsOutcomeSuccessful CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome = "successful"
	CardPaymentElementsCardAuthenticationChallengeAttemptsOutcomeFailed     CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome = "failed"
)

func (r CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationChallengeAttemptsOutcomeSuccessful, CardPaymentElementsCardAuthenticationChallengeAttemptsOutcomeFailed:
		return true
	}
	return false
}

// The method used to verify the Card Authentication Challenge.
type CardPaymentElementsCardAuthenticationChallengeVerificationMethod string

const (
	CardPaymentElementsCardAuthenticationChallengeVerificationMethodTextMessage   CardPaymentElementsCardAuthenticationChallengeVerificationMethod = "text_message"
	CardPaymentElementsCardAuthenticationChallengeVerificationMethodEmail         CardPaymentElementsCardAuthenticationChallengeVerificationMethod = "email"
	CardPaymentElementsCardAuthenticationChallengeVerificationMethodNoneAvailable CardPaymentElementsCardAuthenticationChallengeVerificationMethod = "none_available"
)

func (r CardPaymentElementsCardAuthenticationChallengeVerificationMethod) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationChallengeVerificationMethodTextMessage, CardPaymentElementsCardAuthenticationChallengeVerificationMethodEmail, CardPaymentElementsCardAuthenticationChallengeVerificationMethodNoneAvailable:
		return true
	}
	return false
}

// The reason why this authentication attempt was denied, if it was.
type CardPaymentElementsCardAuthenticationDenyReason string

const (
	CardPaymentElementsCardAuthenticationDenyReasonGroupLocked           CardPaymentElementsCardAuthenticationDenyReason = "group_locked"
	CardPaymentElementsCardAuthenticationDenyReasonCardNotActive         CardPaymentElementsCardAuthenticationDenyReason = "card_not_active"
	CardPaymentElementsCardAuthenticationDenyReasonEntityNotActive       CardPaymentElementsCardAuthenticationDenyReason = "entity_not_active"
	CardPaymentElementsCardAuthenticationDenyReasonTransactionNotAllowed CardPaymentElementsCardAuthenticationDenyReason = "transaction_not_allowed"
	CardPaymentElementsCardAuthenticationDenyReasonWebhookDenied         CardPaymentElementsCardAuthenticationDenyReason = "webhook_denied"
	CardPaymentElementsCardAuthenticationDenyReasonWebhookTimedOut       CardPaymentElementsCardAuthenticationDenyReason = "webhook_timed_out"
)

func (r CardPaymentElementsCardAuthenticationDenyReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationDenyReasonGroupLocked, CardPaymentElementsCardAuthenticationDenyReasonCardNotActive, CardPaymentElementsCardAuthenticationDenyReasonEntityNotActive, CardPaymentElementsCardAuthenticationDenyReasonTransactionNotAllowed, CardPaymentElementsCardAuthenticationDenyReasonWebhookDenied, CardPaymentElementsCardAuthenticationDenyReasonWebhookTimedOut:
		return true
	}
	return false
}

// The device channel of the card authentication attempt.
type CardPaymentElementsCardAuthenticationDeviceChannel struct {
	// Fields specific to the browser device channel.
	Browser CardPaymentElementsCardAuthenticationDeviceChannelBrowser `json:"browser" api:"required,nullable"`
	// The category of the device channel.
	Category CardPaymentElementsCardAuthenticationDeviceChannelCategory `json:"category" api:"required"`
	// Fields specific to merchant initiated transactions.
	MerchantInitiated CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiated `json:"merchant_initiated" api:"required,nullable"`
	JSON              cardPaymentElementsCardAuthenticationDeviceChannelJSON              `json:"-"`
}

// cardPaymentElementsCardAuthenticationDeviceChannelJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardAuthenticationDeviceChannel]
type cardPaymentElementsCardAuthenticationDeviceChannelJSON struct {
	Browser           apijson.Field
	Category          apijson.Field
	MerchantInitiated apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthenticationDeviceChannel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationDeviceChannelJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the browser device channel.
type CardPaymentElementsCardAuthenticationDeviceChannelBrowser struct {
	// The accept header from the cardholder's browser.
	AcceptHeader string `json:"accept_header" api:"required,nullable"`
	// The IP address of the cardholder's browser.
	IPAddress string `json:"ip_address" api:"required,nullable"`
	// Whether JavaScript is enabled in the cardholder's browser.
	JavascriptEnabled CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled `json:"javascript_enabled" api:"required,nullable"`
	// The language of the cardholder's browser.
	Language string `json:"language" api:"required,nullable"`
	// The user agent of the cardholder's browser.
	UserAgent string                                                        `json:"user_agent" api:"required,nullable"`
	JSON      cardPaymentElementsCardAuthenticationDeviceChannelBrowserJSON `json:"-"`
}

// cardPaymentElementsCardAuthenticationDeviceChannelBrowserJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardAuthenticationDeviceChannelBrowser]
type cardPaymentElementsCardAuthenticationDeviceChannelBrowserJSON struct {
	AcceptHeader      apijson.Field
	IPAddress         apijson.Field
	JavascriptEnabled apijson.Field
	Language          apijson.Field
	UserAgent         apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthenticationDeviceChannelBrowser) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationDeviceChannelBrowserJSON) RawJSON() string {
	return r.raw
}

// Whether JavaScript is enabled in the cardholder's browser.
type CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled string

const (
	CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabledEnabled  CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled = "enabled"
	CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabledDisabled CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled = "disabled"
)

func (r CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabledEnabled, CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabledDisabled:
		return true
	}
	return false
}

// The category of the device channel.
type CardPaymentElementsCardAuthenticationDeviceChannelCategory string

const (
	CardPaymentElementsCardAuthenticationDeviceChannelCategoryApp                       CardPaymentElementsCardAuthenticationDeviceChannelCategory = "app"
	CardPaymentElementsCardAuthenticationDeviceChannelCategoryBrowser                   CardPaymentElementsCardAuthenticationDeviceChannelCategory = "browser"
	CardPaymentElementsCardAuthenticationDeviceChannelCategoryThreeDSRequestorInitiated CardPaymentElementsCardAuthenticationDeviceChannelCategory = "three_ds_requestor_initiated"
)

func (r CardPaymentElementsCardAuthenticationDeviceChannelCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationDeviceChannelCategoryApp, CardPaymentElementsCardAuthenticationDeviceChannelCategoryBrowser, CardPaymentElementsCardAuthenticationDeviceChannelCategoryThreeDSRequestorInitiated:
		return true
	}
	return false
}

// Fields specific to merchant initiated transactions.
type CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiated struct {
	// The merchant initiated indicator for the transaction.
	Indicator CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator `json:"indicator" api:"required"`
	JSON      cardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedJSON      `json:"-"`
}

// cardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiated]
type cardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedJSON struct {
	Indicator   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiated) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedJSON) RawJSON() string {
	return r.raw
}

// The merchant initiated indicator for the transaction.
type CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator string

const (
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorRecurringTransaction            CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "recurring_transaction"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorInstallmentTransaction          CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "installment_transaction"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAddCard                         CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "add_card"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMaintainCardInformation         CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "maintain_card_information"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAccountVerification             CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "account_verification"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitDelayedShipment            CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "split_delayed_shipment"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTopUp                           CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "top_up"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMailOrder                       CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "mail_order"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTelephoneOrder                  CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "telephone_order"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorWhitelistStatusCheck            CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "whitelist_status_check"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorOtherPayment                    CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "other_payment"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorBillingAgreement                CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "billing_agreement"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDeviceBindingStatusCheck        CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "device_binding_status_check"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorCardSecurityCodeStatusCheck     CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "card_security_code_status_check"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDelayedShipment                 CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "delayed_shipment"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitPayment                    CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "split_payment"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialDeletion          CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "fido_credential_deletion"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialRegistration      CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "fido_credential_registration"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDecoupledAuthenticationFallback CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "decoupled_authentication_fallback"
)

func (r CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorRecurringTransaction, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorInstallmentTransaction, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAddCard, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMaintainCardInformation, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAccountVerification, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitDelayedShipment, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTopUp, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMailOrder, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTelephoneOrder, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorWhitelistStatusCheck, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorOtherPayment, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorBillingAgreement, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDeviceBindingStatusCheck, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorCardSecurityCodeStatusCheck, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDelayedShipment, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitPayment, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialDeletion, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialRegistration, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDecoupledAuthenticationFallback:
		return true
	}
	return false
}

// The message category of the card authentication attempt.
type CardPaymentElementsCardAuthenticationMessageCategory struct {
	// The category of the card authentication attempt.
	Category CardPaymentElementsCardAuthenticationMessageCategoryCategory `json:"category" api:"required"`
	// Fields specific to non-payment authentication attempts.
	NonPayment CardPaymentElementsCardAuthenticationMessageCategoryNonPayment `json:"non_payment" api:"required,nullable"`
	// Fields specific to payment authentication attempts.
	Payment CardPaymentElementsCardAuthenticationMessageCategoryPayment `json:"payment" api:"required,nullable"`
	JSON    cardPaymentElementsCardAuthenticationMessageCategoryJSON    `json:"-"`
}

// cardPaymentElementsCardAuthenticationMessageCategoryJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardAuthenticationMessageCategory]
type cardPaymentElementsCardAuthenticationMessageCategoryJSON struct {
	Category    apijson.Field
	NonPayment  apijson.Field
	Payment     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthenticationMessageCategory) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationMessageCategoryJSON) RawJSON() string {
	return r.raw
}

// The category of the card authentication attempt.
type CardPaymentElementsCardAuthenticationMessageCategoryCategory string

const (
	CardPaymentElementsCardAuthenticationMessageCategoryCategoryPaymentAuthentication    CardPaymentElementsCardAuthenticationMessageCategoryCategory = "payment_authentication"
	CardPaymentElementsCardAuthenticationMessageCategoryCategoryNonPaymentAuthentication CardPaymentElementsCardAuthenticationMessageCategoryCategory = "non_payment_authentication"
)

func (r CardPaymentElementsCardAuthenticationMessageCategoryCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationMessageCategoryCategoryPaymentAuthentication, CardPaymentElementsCardAuthenticationMessageCategoryCategoryNonPaymentAuthentication:
		return true
	}
	return false
}

// Fields specific to non-payment authentication attempts.
type CardPaymentElementsCardAuthenticationMessageCategoryNonPayment struct {
	JSON cardPaymentElementsCardAuthenticationMessageCategoryNonPaymentJSON `json:"-"`
}

// cardPaymentElementsCardAuthenticationMessageCategoryNonPaymentJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthenticationMessageCategoryNonPayment]
type cardPaymentElementsCardAuthenticationMessageCategoryNonPaymentJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthenticationMessageCategoryNonPayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationMessageCategoryNonPaymentJSON) RawJSON() string {
	return r.raw
}

// Fields specific to payment authentication attempts.
type CardPaymentElementsCardAuthenticationMessageCategoryPayment struct {
	// The purchase amount in minor units.
	PurchaseAmount int64 `json:"purchase_amount" api:"required"`
	// The purchase amount in the cardholder's currency (i.e., USD) estimated using
	// daily conversion rates from the card network.
	PurchaseAmountCardholderEstimated int64 `json:"purchase_amount_cardholder_estimated" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// authentication attempt's purchase currency.
	PurchaseCurrency string `json:"purchase_currency" api:"required"`
	// The type of transaction being authenticated.
	TransactionType CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType `json:"transaction_type" api:"required,nullable"`
	JSON            cardPaymentElementsCardAuthenticationMessageCategoryPaymentJSON            `json:"-"`
}

// cardPaymentElementsCardAuthenticationMessageCategoryPaymentJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthenticationMessageCategoryPayment]
type cardPaymentElementsCardAuthenticationMessageCategoryPaymentJSON struct {
	PurchaseAmount                    apijson.Field
	PurchaseAmountCardholderEstimated apijson.Field
	PurchaseCurrency                  apijson.Field
	TransactionType                   apijson.Field
	raw                               string
	ExtraFields                       map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthenticationMessageCategoryPayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthenticationMessageCategoryPaymentJSON) RawJSON() string {
	return r.raw
}

// The type of transaction being authenticated.
type CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType string

const (
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeGoodsServicePurchase     CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "goods_service_purchase"
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeCheckAcceptance          CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "check_acceptance"
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeAccountFunding           CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "account_funding"
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeQuasiCashTransaction     CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "quasi_cash_transaction"
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypePrepaidActivationAndLoad CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "prepaid_activation_and_load"
)

func (r CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeGoodsServicePurchase, CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeCheckAcceptance, CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeAccountFunding, CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeQuasiCashTransaction, CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypePrepaidActivationAndLoad:
		return true
	}
	return false
}

// The 3DS requestor authentication indicator describes why the authentication
// attempt is performed, such as for a recurring transaction.
type CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator string

const (
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorPaymentTransaction             CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "payment_transaction"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorRecurringTransaction           CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "recurring_transaction"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorInstallmentTransaction         CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "installment_transaction"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorAddCard                        CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "add_card"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorMaintainCard                   CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "maintain_card"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorEmvTokenCardholderVerification CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "emv_token_cardholder_verification"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorBillingAgreement               CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "billing_agreement"
)

func (r CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorPaymentTransaction, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorRecurringTransaction, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorInstallmentTransaction, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorAddCard, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorMaintainCard, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorEmvTokenCardholderVerification, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorBillingAgreement:
		return true
	}
	return false
}

// Indicates whether a challenge is requested for this transaction.
type CardPaymentElementsCardAuthenticationRequestorChallengeIndicator string

const (
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoPreference                                                       CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_preference"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequested                                               CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequested3DSRequestorPreference                           CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "challenge_requested_3ds_requestor_preference"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequestedMandate                                          CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "challenge_requested_mandate"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedTransactionalRiskAnalysisAlreadyPerformed      CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_transactional_risk_analysis_already_performed"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedDataShareOnly                                  CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_data_share_only"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedStrongConsumerAuthenticationAlreadyPerformed   CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_strong_consumer_authentication_already_performed"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedUtilizeWhitelistExemptionIfNoChallengeRequired CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_utilize_whitelist_exemption_if_no_challenge_required"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequestedWhitelistPromptRequestedIfChallengeRequired      CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "challenge_requested_whitelist_prompt_requested_if_challenge_required"
)

func (r CardPaymentElementsCardAuthenticationRequestorChallengeIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoPreference, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequested, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequested3DSRequestorPreference, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequestedMandate, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedTransactionalRiskAnalysisAlreadyPerformed, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedDataShareOnly, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedStrongConsumerAuthenticationAlreadyPerformed, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedUtilizeWhitelistExemptionIfNoChallengeRequired, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequestedWhitelistPromptRequestedIfChallengeRequired:
		return true
	}
	return false
}

// The status of the card authentication.
type CardPaymentElementsCardAuthenticationStatus string

const (
	CardPaymentElementsCardAuthenticationStatusDenied                        CardPaymentElementsCardAuthenticationStatus = "denied"
	CardPaymentElementsCardAuthenticationStatusAuthenticatedWithChallenge    CardPaymentElementsCardAuthenticationStatus = "authenticated_with_challenge"
	CardPaymentElementsCardAuthenticationStatusAuthenticatedWithoutChallenge CardPaymentElementsCardAuthenticationStatus = "authenticated_without_challenge"
	CardPaymentElementsCardAuthenticationStatusAwaitingChallenge             CardPaymentElementsCardAuthenticationStatus = "awaiting_challenge"
	CardPaymentElementsCardAuthenticationStatusValidatingChallenge           CardPaymentElementsCardAuthenticationStatus = "validating_challenge"
	CardPaymentElementsCardAuthenticationStatusCanceled                      CardPaymentElementsCardAuthenticationStatus = "canceled"
	CardPaymentElementsCardAuthenticationStatusTimedOutAwaitingChallenge     CardPaymentElementsCardAuthenticationStatus = "timed_out_awaiting_challenge"
	CardPaymentElementsCardAuthenticationStatusErrored                       CardPaymentElementsCardAuthenticationStatus = "errored"
	CardPaymentElementsCardAuthenticationStatusExceededAttemptThreshold      CardPaymentElementsCardAuthenticationStatus = "exceeded_attempt_threshold"
)

func (r CardPaymentElementsCardAuthenticationStatus) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationStatusDenied, CardPaymentElementsCardAuthenticationStatusAuthenticatedWithChallenge, CardPaymentElementsCardAuthenticationStatusAuthenticatedWithoutChallenge, CardPaymentElementsCardAuthenticationStatusAwaitingChallenge, CardPaymentElementsCardAuthenticationStatusValidatingChallenge, CardPaymentElementsCardAuthenticationStatusCanceled, CardPaymentElementsCardAuthenticationStatusTimedOutAwaitingChallenge, CardPaymentElementsCardAuthenticationStatusErrored, CardPaymentElementsCardAuthenticationStatusExceededAttemptThreshold:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_authentication`.
type CardPaymentElementsCardAuthenticationType string

const (
	CardPaymentElementsCardAuthenticationTypeCardAuthentication CardPaymentElementsCardAuthenticationType = "card_authentication"
)

func (r CardPaymentElementsCardAuthenticationType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationTypeCardAuthentication:
		return true
	}
	return false
}

// A Card Authorization object. This field will be present in the JSON response if
// and only if `category` is equal to `card_authorization`. Card Authorizations are
// temporary holds placed on a customer's funds with the intent to later clear a
// transaction.
type CardPaymentElementsCardAuthorization struct {
	// The Card Authorization identifier.
	ID string `json:"id" api:"required"`
	// Whether this authorization was approved by Increase, the card network through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardAuthorizationActioner `json:"actioner" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardAuthorizationAdditionalAmounts `json:"additional_amounts" api:"required"`
	// The pending amount in the minor unit of the transaction's currency. For dollars,
	// for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency CardPaymentElementsCardAuthorizationCurrency `json:"currency" api:"required"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID string `json:"digital_wallet_token_id" api:"required,nullable"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction CardPaymentElementsCardAuthorizationDirection `json:"direction" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which this
	// authorization will expire and the pending transaction will be released.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// The healthcare-related fields for this authorization. Only present for specific
	// programs.
	Healthcare CardPaymentElementsCardAuthorizationHealthcare `json:"healthcare" api:"required,nullable"`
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
	NetworkDetails CardPaymentElementsCardAuthorizationNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardAuthorizationNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// The ID of the Card Payment containing the original authorization or card
	// validation this transaction references. For a merchant-initiated transaction,
	// this is the Card Payment from when the card was first stored, which is typically
	// where the CVV2 was verified. The reference this is derived from is supplied by
	// the merchant or their acquirer, so it is not guaranteed to be present.
	OriginalCardPaymentID string `json:"original_card_payment_id" api:"required,nullable"`
	// The identifier of the Pending Transaction associated with this Transaction.
	PendingTransactionID string `json:"pending_transaction_id" api:"required,nullable"`
	// If the authorization was made in-person with a physical card, the Physical Card
	// that was used.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The pending amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// The processing category describes the intent behind the authorization, such as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory CardPaymentElementsCardAuthorizationProcessingCategory `json:"processing_category" api:"required"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The scheme fees associated with this card authorization.
	SchemeFees []CardPaymentElementsCardAuthorizationSchemeFee `json:"scheme_fees" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `card_authorization`.
	Type CardPaymentElementsCardAuthorizationType `json:"type" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardAuthorizationVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                           `json:"-" api:"extrafields"`
	JSON         cardPaymentElementsCardAuthorizationJSON         `json:"-"`
}

// cardPaymentElementsCardAuthorizationJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardAuthorization]
type cardPaymentElementsCardAuthorizationJSON struct {
	ID                    apijson.Field
	Actioner              apijson.Field
	AdditionalAmounts     apijson.Field
	Amount                apijson.Field
	CardPaymentID         apijson.Field
	Currency              apijson.Field
	DigitalWalletTokenID  apijson.Field
	Direction             apijson.Field
	ExpiresAt             apijson.Field
	Healthcare            apijson.Field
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
	OriginalCardPaymentID apijson.Field
	PendingTransactionID  apijson.Field
	PhysicalCardID        apijson.Field
	PresentmentAmount     apijson.Field
	PresentmentCurrency   apijson.Field
	ProcessingCategory    apijson.Field
	RealTimeDecisionID    apijson.Field
	SchemeFees            apijson.Field
	TerminalID            apijson.Field
	Type                  apijson.Field
	Verification          apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorization) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationJSON) RawJSON() string {
	return r.raw
}

// Whether this authorization was approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardAuthorizationActioner string

const (
	CardPaymentElementsCardAuthorizationActionerUser     CardPaymentElementsCardAuthorizationActioner = "user"
	CardPaymentElementsCardAuthorizationActionerIncrease CardPaymentElementsCardAuthorizationActioner = "increase"
	CardPaymentElementsCardAuthorizationActionerNetwork  CardPaymentElementsCardAuthorizationActioner = "network"
)

func (r CardPaymentElementsCardAuthorizationActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationActionerUser, CardPaymentElementsCardAuthorizationActionerIncrease, CardPaymentElementsCardAuthorizationActionerNetwork:
		return true
	}
	return false
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type CardPaymentElementsCardAuthorizationAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic CardPaymentElementsCardAuthorizationAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental CardPaymentElementsCardAuthorizationAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original CardPaymentElementsCardAuthorizationAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription CardPaymentElementsCardAuthorizationAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge CardPaymentElementsCardAuthorizationAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative CardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare CardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit CardPaymentElementsCardAuthorizationAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown CardPaymentElementsCardAuthorizationAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision CardPaymentElementsCardAuthorizationAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   cardPaymentElementsCardAuthorizationAdditionalAmountsJSON   `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardAuthorizationAdditionalAmounts]
type cardPaymentElementsCardAuthorizationAdditionalAmountsJSON struct {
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

func (r *CardPaymentElementsCardAuthorizationAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type CardPaymentElementsCardAuthorizationAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                          `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsClinicJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsClinicJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsClinic]
type cardPaymentElementsCardAuthorizationAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type CardPaymentElementsCardAuthorizationAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                          `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsDentalJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsDentalJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsDental]
type cardPaymentElementsCardAuthorizationAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type CardPaymentElementsCardAuthorizationAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                            `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsOriginalJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsOriginalJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsOriginal]
type cardPaymentElementsCardAuthorizationAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardAuthorizationAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsPrescriptionJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsPrescriptionJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsPrescription]
type cardPaymentElementsCardAuthorizationAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type CardPaymentElementsCardAuthorizationAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                             `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsSurchargeJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsSurchargeJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsSurcharge]
type cardPaymentElementsCardAuthorizationAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                   `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulativeJSON
// contains the JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulative]
type cardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type CardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                   `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcareJSON
// contains the JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcare]
type cardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type CardPaymentElementsCardAuthorizationAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                           `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsTransitJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsTransitJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsTransit]
type cardPaymentElementsCardAuthorizationAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type CardPaymentElementsCardAuthorizationAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                           `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsUnknownJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsUnknownJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsUnknown]
type cardPaymentElementsCardAuthorizationAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type CardPaymentElementsCardAuthorizationAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                          `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardAuthorizationAdditionalAmountsVisionJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationAdditionalAmountsVisionJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationAdditionalAmountsVision]
type cardPaymentElementsCardAuthorizationAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type CardPaymentElementsCardAuthorizationCurrency string

const (
	CardPaymentElementsCardAuthorizationCurrencyUsd CardPaymentElementsCardAuthorizationCurrency = "USD"
)

func (r CardPaymentElementsCardAuthorizationCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationCurrencyUsd:
		return true
	}
	return false
}

// The direction describes the direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type CardPaymentElementsCardAuthorizationDirection string

const (
	CardPaymentElementsCardAuthorizationDirectionSettlement CardPaymentElementsCardAuthorizationDirection = "settlement"
	CardPaymentElementsCardAuthorizationDirectionRefund     CardPaymentElementsCardAuthorizationDirection = "refund"
)

func (r CardPaymentElementsCardAuthorizationDirection) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationDirectionSettlement, CardPaymentElementsCardAuthorizationDirectionRefund:
		return true
	}
	return false
}

// The healthcare-related fields for this authorization. Only present for specific
// programs.
type CardPaymentElementsCardAuthorizationHealthcare struct {
	// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
	// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
	// products. The eligibility is determined based on the list of merchants
	// maintained by the Special Interest Group for IIAS Standards (SIGIS).
	MerchantNinetyPercentEligibility CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility `json:"merchant_ninety_percent_eligibility" api:"required"`
	JSON                             cardPaymentElementsCardAuthorizationHealthcareJSON                             `json:"-"`
}

// cardPaymentElementsCardAuthorizationHealthcareJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardAuthorizationHealthcare]
type cardPaymentElementsCardAuthorizationHealthcareJSON struct {
	MerchantNinetyPercentEligibility apijson.Field
	raw                              string
	ExtraFields                      map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationHealthcareJSON) RawJSON() string {
	return r.raw
}

// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
// products. The eligibility is determined based on the list of merchants
// maintained by the Special Interest Group for IIAS Standards (SIGIS).
type CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility string

const (
	CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible    CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "eligible"
	CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "not_eligible"
)

func (r CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible, CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible:
		return true
	}
	return false
}

// Fields specific to the `network`.
type CardPaymentElementsCardAuthorizationNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardAuthorizationNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse CardPaymentElementsCardAuthorizationNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa CardPaymentElementsCardAuthorizationNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON cardPaymentElementsCardAuthorizationNetworkDetailsJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationNetworkDetailsJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardAuthorizationNetworkDetails]
type cardPaymentElementsCardAuthorizationNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type CardPaymentElementsCardAuthorizationNetworkDetailsCategory string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsCategoryVisa  CardPaymentElementsCardAuthorizationNetworkDetailsCategory = "visa"
	CardPaymentElementsCardAuthorizationNetworkDetailsCategoryPulse CardPaymentElementsCardAuthorizationNetworkDetailsCategory = "pulse"
)

func (r CardPaymentElementsCardAuthorizationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsCategoryVisa, CardPaymentElementsCardAuthorizationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type CardPaymentElementsCardAuthorizationNetworkDetailsPulse struct {
	JSON cardPaymentElementsCardAuthorizationNetworkDetailsPulseJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationNetworkDetailsPulseJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardAuthorizationNetworkDetailsPulse]
type cardPaymentElementsCardAuthorizationNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet CardPaymentElementsCardAuthorizationNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    cardPaymentElementsCardAuthorizationNetworkDetailsVisaJSON                    `json:"-"`
}

// cardPaymentElementsCardAuthorizationNetworkDetailsVisaJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardAuthorizationNetworkDetailsVisa]
type cardPaymentElementsCardAuthorizationNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                           `json:"odometer_reading" api:"required,nullable"`
	JSON            cardPaymentElementsCardAuthorizationNetworkDetailsVisaFleetJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationNetworkDetailsVisaFleetJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationNetworkDetailsVisaFleet]
type cardPaymentElementsCardAuthorizationNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type CardPaymentElementsCardAuthorizationNetworkIdentifiers struct {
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
	TransactionID string                                                     `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardAuthorizationNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationNetworkIdentifiersJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardAuthorizationNetworkIdentifiers]
type cardPaymentElementsCardAuthorizationNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// The processing category describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type CardPaymentElementsCardAuthorizationProcessingCategory string

const (
	CardPaymentElementsCardAuthorizationProcessingCategoryAccountFunding         CardPaymentElementsCardAuthorizationProcessingCategory = "account_funding"
	CardPaymentElementsCardAuthorizationProcessingCategoryAutomaticFuelDispenser CardPaymentElementsCardAuthorizationProcessingCategory = "automatic_fuel_dispenser"
	CardPaymentElementsCardAuthorizationProcessingCategoryBillPayment            CardPaymentElementsCardAuthorizationProcessingCategory = "bill_payment"
	CardPaymentElementsCardAuthorizationProcessingCategoryOriginalCredit         CardPaymentElementsCardAuthorizationProcessingCategory = "original_credit"
	CardPaymentElementsCardAuthorizationProcessingCategoryPurchase               CardPaymentElementsCardAuthorizationProcessingCategory = "purchase"
	CardPaymentElementsCardAuthorizationProcessingCategoryQuasiCash              CardPaymentElementsCardAuthorizationProcessingCategory = "quasi_cash"
	CardPaymentElementsCardAuthorizationProcessingCategoryRefund                 CardPaymentElementsCardAuthorizationProcessingCategory = "refund"
	CardPaymentElementsCardAuthorizationProcessingCategoryCashDisbursement       CardPaymentElementsCardAuthorizationProcessingCategory = "cash_disbursement"
	CardPaymentElementsCardAuthorizationProcessingCategoryCashDeposit            CardPaymentElementsCardAuthorizationProcessingCategory = "cash_deposit"
	CardPaymentElementsCardAuthorizationProcessingCategoryBalanceInquiry         CardPaymentElementsCardAuthorizationProcessingCategory = "balance_inquiry"
	CardPaymentElementsCardAuthorizationProcessingCategoryUnknown                CardPaymentElementsCardAuthorizationProcessingCategory = "unknown"
)

func (r CardPaymentElementsCardAuthorizationProcessingCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationProcessingCategoryAccountFunding, CardPaymentElementsCardAuthorizationProcessingCategoryAutomaticFuelDispenser, CardPaymentElementsCardAuthorizationProcessingCategoryBillPayment, CardPaymentElementsCardAuthorizationProcessingCategoryOriginalCredit, CardPaymentElementsCardAuthorizationProcessingCategoryPurchase, CardPaymentElementsCardAuthorizationProcessingCategoryQuasiCash, CardPaymentElementsCardAuthorizationProcessingCategoryRefund, CardPaymentElementsCardAuthorizationProcessingCategoryCashDisbursement, CardPaymentElementsCardAuthorizationProcessingCategoryCashDeposit, CardPaymentElementsCardAuthorizationProcessingCategoryBalanceInquiry, CardPaymentElementsCardAuthorizationProcessingCategoryUnknown:
		return true
	}
	return false
}

type CardPaymentElementsCardAuthorizationSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardAuthorizationSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardAuthorizationSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                            `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardAuthorizationSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationSchemeFeeJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardAuthorizationSchemeFee]
type cardPaymentElementsCardAuthorizationSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardAuthorizationSchemeFeesCurrency string

const (
	CardPaymentElementsCardAuthorizationSchemeFeesCurrencyUsd CardPaymentElementsCardAuthorizationSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardAuthorizationSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardAuthorizationSchemeFeesFeeType string

const (
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardAuthorizationSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_authorization`.
type CardPaymentElementsCardAuthorizationType string

const (
	CardPaymentElementsCardAuthorizationTypeCardAuthorization CardPaymentElementsCardAuthorizationType = "card_authorization"
)

func (r CardPaymentElementsCardAuthorizationType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationTypeCardAuthorization:
		return true
	}
	return false
}

// Fields related to verification of cardholder-provided values.
type CardPaymentElementsCardAuthorizationVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardAuthorizationVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardAuthorizationVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName CardPaymentElementsCardAuthorizationVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           cardPaymentElementsCardAuthorizationVerificationJSON           `json:"-"`
}

// cardPaymentElementsCardAuthorizationVerificationJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardAuthorizationVerification]
type cardPaymentElementsCardAuthorizationVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardAuthorizationVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardAuthorizationVerificationCardVerificationCodeJSON   `json:"-"`
}

// cardPaymentElementsCardAuthorizationVerificationCardVerificationCodeJSON
// contains the JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationVerificationCardVerificationCode]
type cardPaymentElementsCardAuthorizationVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult = "no_match"
)

func (r CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardAuthorizationVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardAuthorizationVerificationCardholderAddressJSON   `json:"-"`
}

// cardPaymentElementsCardAuthorizationVerificationCardholderAddressJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationVerificationCardholderAddress]
type cardPaymentElementsCardAuthorizationVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultMatch                            CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultMatch, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type CardPaymentElementsCardAuthorizationVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                             `json:"provided_middle_name" api:"required,nullable"`
	JSON               cardPaymentElementsCardAuthorizationVerificationCardholderNameJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationVerificationCardholderNameJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardAuthorizationVerificationCardholderName]
type cardPaymentElementsCardAuthorizationVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// A Card Authorization Expiration object. This field will be present in the JSON
// response if and only if `category` is equal to `card_authorization_expiration`.
// Card Authorization Expirations are cancellations of authorizations that were
// never settled by the acquirer.
type CardPaymentElementsCardAuthorizationExpiration struct {
	// The Card Authorization Expiration identifier.
	ID string `json:"id" api:"required"`
	// The identifier for the Card Authorization this reverses.
	CardAuthorizationID string `json:"card_authorization_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the reversal's
	// currency.
	Currency CardPaymentElementsCardAuthorizationExpirationCurrency `json:"currency" api:"required"`
	// The amount of this authorization expiration in the minor unit of the
	// transaction's currency. For dollars, for example, this is cents.
	ExpiredAmount int64 `json:"expired_amount" api:"required"`
	// The card network used to process this card authorization.
	Network CardPaymentElementsCardAuthorizationExpirationNetwork `json:"network" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_authorization_expiration`.
	Type        CardPaymentElementsCardAuthorizationExpirationType `json:"type" api:"required"`
	ExtraFields map[string]interface{}                             `json:"-" api:"extrafields"`
	JSON        cardPaymentElementsCardAuthorizationExpirationJSON `json:"-"`
}

// cardPaymentElementsCardAuthorizationExpirationJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardAuthorizationExpiration]
type cardPaymentElementsCardAuthorizationExpirationJSON struct {
	ID                  apijson.Field
	CardAuthorizationID apijson.Field
	Currency            apijson.Field
	ExpiredAmount       apijson.Field
	Network             apijson.Field
	Type                apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *CardPaymentElementsCardAuthorizationExpiration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardAuthorizationExpirationJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the reversal's
// currency.
type CardPaymentElementsCardAuthorizationExpirationCurrency string

const (
	CardPaymentElementsCardAuthorizationExpirationCurrencyUsd CardPaymentElementsCardAuthorizationExpirationCurrency = "USD"
)

func (r CardPaymentElementsCardAuthorizationExpirationCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationExpirationCurrencyUsd:
		return true
	}
	return false
}

// The card network used to process this card authorization.
type CardPaymentElementsCardAuthorizationExpirationNetwork string

const (
	CardPaymentElementsCardAuthorizationExpirationNetworkVisa  CardPaymentElementsCardAuthorizationExpirationNetwork = "visa"
	CardPaymentElementsCardAuthorizationExpirationNetworkPulse CardPaymentElementsCardAuthorizationExpirationNetwork = "pulse"
)

func (r CardPaymentElementsCardAuthorizationExpirationNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationExpirationNetworkVisa, CardPaymentElementsCardAuthorizationExpirationNetworkPulse:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_authorization_expiration`.
type CardPaymentElementsCardAuthorizationExpirationType string

const (
	CardPaymentElementsCardAuthorizationExpirationTypeCardAuthorizationExpiration CardPaymentElementsCardAuthorizationExpirationType = "card_authorization_expiration"
)

func (r CardPaymentElementsCardAuthorizationExpirationType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationExpirationTypeCardAuthorizationExpiration:
		return true
	}
	return false
}

// A Card Balance Inquiry object. This field will be present in the JSON response
// if and only if `category` is equal to `card_balance_inquiry`. Card Balance
// Inquiries are transactions that allow merchants to check the available balance
// on a card without placing a hold on funds, commonly used when a customer
// requests their balance at an ATM.
type CardPaymentElementsCardBalanceInquiry struct {
	// The Card Balance Inquiry identifier.
	ID string `json:"id" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardBalanceInquiryAdditionalAmounts `json:"additional_amounts" api:"required"`
	// The balance amount in the minor unit of the account's currency. For dollars, for
	// example, this is cents.
	Balance int64 `json:"balance" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the account's
	// currency.
	Currency CardPaymentElementsCardBalanceInquiryCurrency `json:"currency" api:"required"`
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
	NetworkDetails CardPaymentElementsCardBalanceInquiryNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardBalanceInquiryNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// If the authorization was made in-person with a physical card, the Physical Card
	// that was used.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The scheme fees associated with this card balance inquiry.
	SchemeFees []CardPaymentElementsCardBalanceInquirySchemeFee `json:"scheme_fees" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `card_balance_inquiry`.
	Type CardPaymentElementsCardBalanceInquiryType `json:"type" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardBalanceInquiryVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                            `json:"-" api:"extrafields"`
	JSON         cardPaymentElementsCardBalanceInquiryJSON         `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardBalanceInquiry]
type cardPaymentElementsCardBalanceInquiryJSON struct {
	ID                   apijson.Field
	AdditionalAmounts    apijson.Field
	Balance              apijson.Field
	CardPaymentID        apijson.Field
	Currency             apijson.Field
	DigitalWalletTokenID apijson.Field
	MerchantAcceptorID   apijson.Field
	MerchantCategoryCode apijson.Field
	MerchantCity         apijson.Field
	MerchantCountry      apijson.Field
	MerchantDescriptor   apijson.Field
	MerchantPostalCode   apijson.Field
	MerchantState        apijson.Field
	NetworkDetails       apijson.Field
	NetworkIdentifiers   apijson.Field
	NetworkRiskScore     apijson.Field
	PhysicalCardID       apijson.Field
	RealTimeDecisionID   apijson.Field
	SchemeFees           apijson.Field
	TerminalID           apijson.Field
	Type                 apijson.Field
	Verification         apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryJSON) RawJSON() string {
	return r.raw
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type CardPaymentElementsCardBalanceInquiryAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic CardPaymentElementsCardBalanceInquiryAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental CardPaymentElementsCardBalanceInquiryAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original CardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription CardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge CardPaymentElementsCardBalanceInquiryAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit CardPaymentElementsCardBalanceInquiryAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown CardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision CardPaymentElementsCardBalanceInquiryAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   cardPaymentElementsCardBalanceInquiryAdditionalAmountsJSON   `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardBalanceInquiryAdditionalAmounts]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsJSON struct {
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

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                           `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsClinicJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsClinicJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsClinic]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                           `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsDentalJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsDentalJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsDental]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                             `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginalJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginalJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginal]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                 `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescriptionJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescriptionJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescription]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                              `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsSurchargeJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsSurchargeJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsSurcharge]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                    `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulativeJSON
// contains the JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulative]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                    `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcareJSON
// contains the JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcare]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                            `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsTransitJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsTransitJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsTransit]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                            `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknownJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknownJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknown]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                           `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardBalanceInquiryAdditionalAmountsVisionJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryAdditionalAmountsVisionJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryAdditionalAmountsVision]
type cardPaymentElementsCardBalanceInquiryAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the account's
// currency.
type CardPaymentElementsCardBalanceInquiryCurrency string

const (
	CardPaymentElementsCardBalanceInquiryCurrencyUsd CardPaymentElementsCardBalanceInquiryCurrency = "USD"
)

func (r CardPaymentElementsCardBalanceInquiryCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryCurrencyUsd:
		return true
	}
	return false
}

// Fields specific to the `network`.
type CardPaymentElementsCardBalanceInquiryNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse CardPaymentElementsCardBalanceInquiryNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa CardPaymentElementsCardBalanceInquiryNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON cardPaymentElementsCardBalanceInquiryNetworkDetailsJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryNetworkDetailsJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardBalanceInquiryNetworkDetails]
type cardPaymentElementsCardBalanceInquiryNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsCategoryVisa  CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory = "visa"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsCategoryPulse CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory = "pulse"
)

func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsCategoryVisa, CardPaymentElementsCardBalanceInquiryNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsPulse struct {
	JSON cardPaymentElementsCardBalanceInquiryNetworkDetailsPulseJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryNetworkDetailsPulseJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardBalanceInquiryNetworkDetailsPulse]
type cardPaymentElementsCardBalanceInquiryNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    cardPaymentElementsCardBalanceInquiryNetworkDetailsVisaJSON                    `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryNetworkDetailsVisaJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardBalanceInquiryNetworkDetailsVisa]
type cardPaymentElementsCardBalanceInquiryNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                            `json:"odometer_reading" api:"required,nullable"`
	JSON            cardPaymentElementsCardBalanceInquiryNetworkDetailsVisaFleetJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryNetworkDetailsVisaFleetJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaFleet]
type cardPaymentElementsCardBalanceInquiryNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type CardPaymentElementsCardBalanceInquiryNetworkIdentifiers struct {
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
	TransactionID string                                                      `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardBalanceInquiryNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryNetworkIdentifiersJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardBalanceInquiryNetworkIdentifiers]
type cardPaymentElementsCardBalanceInquiryNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

type CardPaymentElementsCardBalanceInquirySchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardBalanceInquirySchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardBalanceInquirySchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                             `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardBalanceInquirySchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquirySchemeFeeJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardBalanceInquirySchemeFee]
type cardPaymentElementsCardBalanceInquirySchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquirySchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquirySchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardBalanceInquirySchemeFeesCurrency string

const (
	CardPaymentElementsCardBalanceInquirySchemeFeesCurrencyUsd CardPaymentElementsCardBalanceInquirySchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardBalanceInquirySchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquirySchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardBalanceInquirySchemeFeesFeeType string

const (
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardBalanceInquirySchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_balance_inquiry`.
type CardPaymentElementsCardBalanceInquiryType string

const (
	CardPaymentElementsCardBalanceInquiryTypeCardBalanceInquiry CardPaymentElementsCardBalanceInquiryType = "card_balance_inquiry"
)

func (r CardPaymentElementsCardBalanceInquiryType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryTypeCardBalanceInquiry:
		return true
	}
	return false
}

// Fields related to verification of cardholder-provided values.
type CardPaymentElementsCardBalanceInquiryVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardBalanceInquiryVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName CardPaymentElementsCardBalanceInquiryVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           cardPaymentElementsCardBalanceInquiryVerificationJSON           `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryVerificationJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardBalanceInquiryVerification]
type cardPaymentElementsCardBalanceInquiryVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeJSON   `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeJSON
// contains the JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCode]
type cardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult = "no_match"
)

func (r CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardBalanceInquiryVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardBalanceInquiryVerificationCardholderAddressJSON   `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryVerificationCardholderAddressJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryVerificationCardholderAddress]
type cardPaymentElementsCardBalanceInquiryVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultMatch                            CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultMatch, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type CardPaymentElementsCardBalanceInquiryVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                              `json:"provided_middle_name" api:"required,nullable"`
	JSON               cardPaymentElementsCardBalanceInquiryVerificationCardholderNameJSON `json:"-"`
}

// cardPaymentElementsCardBalanceInquiryVerificationCardholderNameJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardBalanceInquiryVerificationCardholderName]
type cardPaymentElementsCardBalanceInquiryVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardBalanceInquiryVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardBalanceInquiryVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// A Card Decline object. This field will be present in the JSON response if and
// only if `category` is equal to `card_decline`.
type CardPaymentElementsCardDecline struct {
	// The Card Decline identifier.
	ID string `json:"id" api:"required"`
	// Whether this authorization was approved by Increase, the card network through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardDeclineActioner `json:"actioner" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardDeclineAdditionalAmounts `json:"additional_amounts" api:"required"`
	// The declined amount in the minor unit of the destination account currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
	// account currency.
	Currency CardPaymentElementsCardDeclineCurrency `json:"currency" api:"required"`
	// The identifier of the declined transaction created for this Card Decline.
	DeclinedTransactionID string `json:"declined_transaction_id" api:"required"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID string `json:"digital_wallet_token_id" api:"required,nullable"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction CardPaymentElementsCardDeclineDirection `json:"direction" api:"required"`
	// The identifier of the card authorization this request attempted to incrementally
	// authorize.
	IncrementedCardAuthorizationID string `json:"incremented_card_authorization_id" api:"required,nullable"`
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
	NetworkDetails CardPaymentElementsCardDeclineNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardDeclineNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// If the authorization was made in-person with a physical card, the Physical Card
	// that was used.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The declined amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// The processing category describes the intent behind the authorization, such as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory CardPaymentElementsCardDeclineProcessingCategory `json:"processing_category" api:"required"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// This is present if a specific decline reason was given in the real-time
	// decision.
	RealTimeDecisionReason CardPaymentElementsCardDeclineRealTimeDecisionReason `json:"real_time_decision_reason" api:"required,nullable"`
	// Why the transaction was declined.
	Reason CardPaymentElementsCardDeclineReason `json:"reason" api:"required"`
	// The scheme fees associated with this card decline.
	SchemeFees []CardPaymentElementsCardDeclineSchemeFee `json:"scheme_fees" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardDeclineVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                     `json:"-" api:"extrafields"`
	JSON         cardPaymentElementsCardDeclineJSON         `json:"-"`
}

// cardPaymentElementsCardDeclineJSON contains the JSON metadata for the struct
// [CardPaymentElementsCardDecline]
type cardPaymentElementsCardDeclineJSON struct {
	ID                             apijson.Field
	Actioner                       apijson.Field
	AdditionalAmounts              apijson.Field
	Amount                         apijson.Field
	CardPaymentID                  apijson.Field
	Currency                       apijson.Field
	DeclinedTransactionID          apijson.Field
	DigitalWalletTokenID           apijson.Field
	Direction                      apijson.Field
	IncrementedCardAuthorizationID apijson.Field
	MerchantAcceptorID             apijson.Field
	MerchantCategoryCode           apijson.Field
	MerchantCity                   apijson.Field
	MerchantCountry                apijson.Field
	MerchantDescriptor             apijson.Field
	MerchantPostalCode             apijson.Field
	MerchantState                  apijson.Field
	NetworkDetails                 apijson.Field
	NetworkIdentifiers             apijson.Field
	NetworkRiskScore               apijson.Field
	PhysicalCardID                 apijson.Field
	PresentmentAmount              apijson.Field
	PresentmentCurrency            apijson.Field
	ProcessingCategory             apijson.Field
	RealTimeDecisionID             apijson.Field
	RealTimeDecisionReason         apijson.Field
	Reason                         apijson.Field
	SchemeFees                     apijson.Field
	TerminalID                     apijson.Field
	Verification                   apijson.Field
	raw                            string
	ExtraFields                    map[string]apijson.Field
}

func (r *CardPaymentElementsCardDecline) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineJSON) RawJSON() string {
	return r.raw
}

// Whether this authorization was approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardDeclineActioner string

const (
	CardPaymentElementsCardDeclineActionerUser     CardPaymentElementsCardDeclineActioner = "user"
	CardPaymentElementsCardDeclineActionerIncrease CardPaymentElementsCardDeclineActioner = "increase"
	CardPaymentElementsCardDeclineActionerNetwork  CardPaymentElementsCardDeclineActioner = "network"
)

func (r CardPaymentElementsCardDeclineActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineActionerUser, CardPaymentElementsCardDeclineActionerIncrease, CardPaymentElementsCardDeclineActionerNetwork:
		return true
	}
	return false
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type CardPaymentElementsCardDeclineAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic CardPaymentElementsCardDeclineAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental CardPaymentElementsCardDeclineAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original CardPaymentElementsCardDeclineAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription CardPaymentElementsCardDeclineAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge CardPaymentElementsCardDeclineAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative CardPaymentElementsCardDeclineAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare CardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit CardPaymentElementsCardDeclineAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown CardPaymentElementsCardDeclineAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision CardPaymentElementsCardDeclineAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   cardPaymentElementsCardDeclineAdditionalAmountsJSON   `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardDeclineAdditionalAmounts]
type cardPaymentElementsCardDeclineAdditionalAmountsJSON struct {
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

func (r *CardPaymentElementsCardDeclineAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type CardPaymentElementsCardDeclineAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                    `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsClinicJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsClinicJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardDeclineAdditionalAmountsClinic]
type cardPaymentElementsCardDeclineAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type CardPaymentElementsCardDeclineAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                    `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsDentalJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsDentalJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardDeclineAdditionalAmountsDental]
type cardPaymentElementsCardDeclineAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type CardPaymentElementsCardDeclineAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                      `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsOriginalJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsOriginalJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardDeclineAdditionalAmountsOriginal]
type cardPaymentElementsCardDeclineAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardDeclineAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                          `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsPrescriptionJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsPrescriptionJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardDeclineAdditionalAmountsPrescription]
type cardPaymentElementsCardDeclineAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type CardPaymentElementsCardDeclineAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsSurchargeJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsSurchargeJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardDeclineAdditionalAmountsSurcharge]
type cardPaymentElementsCardDeclineAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardDeclineAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                             `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsTotalCumulativeJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardDeclineAdditionalAmountsTotalCumulative]
type cardPaymentElementsCardDeclineAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type CardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                             `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcareJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcare]
type cardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type CardPaymentElementsCardDeclineAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                     `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsTransitJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsTransitJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardDeclineAdditionalAmountsTransit]
type cardPaymentElementsCardDeclineAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type CardPaymentElementsCardDeclineAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                     `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsUnknownJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsUnknownJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardDeclineAdditionalAmountsUnknown]
type cardPaymentElementsCardDeclineAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type CardPaymentElementsCardDeclineAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                    `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardDeclineAdditionalAmountsVisionJSON `json:"-"`
}

// cardPaymentElementsCardDeclineAdditionalAmountsVisionJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardDeclineAdditionalAmountsVision]
type cardPaymentElementsCardDeclineAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
// account currency.
type CardPaymentElementsCardDeclineCurrency string

const (
	CardPaymentElementsCardDeclineCurrencyUsd CardPaymentElementsCardDeclineCurrency = "USD"
)

func (r CardPaymentElementsCardDeclineCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineCurrencyUsd:
		return true
	}
	return false
}

// The direction describes the direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type CardPaymentElementsCardDeclineDirection string

const (
	CardPaymentElementsCardDeclineDirectionSettlement CardPaymentElementsCardDeclineDirection = "settlement"
	CardPaymentElementsCardDeclineDirectionRefund     CardPaymentElementsCardDeclineDirection = "refund"
)

func (r CardPaymentElementsCardDeclineDirection) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineDirectionSettlement, CardPaymentElementsCardDeclineDirectionRefund:
		return true
	}
	return false
}

// Fields specific to the `network`.
type CardPaymentElementsCardDeclineNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardDeclineNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse CardPaymentElementsCardDeclineNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa CardPaymentElementsCardDeclineNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON cardPaymentElementsCardDeclineNetworkDetailsJSON `json:"-"`
}

// cardPaymentElementsCardDeclineNetworkDetailsJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardDeclineNetworkDetails]
type cardPaymentElementsCardDeclineNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type CardPaymentElementsCardDeclineNetworkDetailsCategory string

const (
	CardPaymentElementsCardDeclineNetworkDetailsCategoryVisa  CardPaymentElementsCardDeclineNetworkDetailsCategory = "visa"
	CardPaymentElementsCardDeclineNetworkDetailsCategoryPulse CardPaymentElementsCardDeclineNetworkDetailsCategory = "pulse"
)

func (r CardPaymentElementsCardDeclineNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsCategoryVisa, CardPaymentElementsCardDeclineNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type CardPaymentElementsCardDeclineNetworkDetailsPulse struct {
	JSON cardPaymentElementsCardDeclineNetworkDetailsPulseJSON `json:"-"`
}

// cardPaymentElementsCardDeclineNetworkDetailsPulseJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardDeclineNetworkDetailsPulse]
type cardPaymentElementsCardDeclineNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type CardPaymentElementsCardDeclineNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet CardPaymentElementsCardDeclineNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    cardPaymentElementsCardDeclineNetworkDetailsVisaJSON                    `json:"-"`
}

// cardPaymentElementsCardDeclineNetworkDetailsVisaJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardDeclineNetworkDetailsVisa]
type cardPaymentElementsCardDeclineNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type CardPaymentElementsCardDeclineNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                     `json:"odometer_reading" api:"required,nullable"`
	JSON            cardPaymentElementsCardDeclineNetworkDetailsVisaFleetJSON `json:"-"`
}

// cardPaymentElementsCardDeclineNetworkDetailsVisaFleetJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardDeclineNetworkDetailsVisaFleet]
type cardPaymentElementsCardDeclineNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type CardPaymentElementsCardDeclineNetworkIdentifiers struct {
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
	TransactionID string                                               `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardDeclineNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardDeclineNetworkIdentifiersJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardDeclineNetworkIdentifiers]
type cardPaymentElementsCardDeclineNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// The processing category describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type CardPaymentElementsCardDeclineProcessingCategory string

const (
	CardPaymentElementsCardDeclineProcessingCategoryAccountFunding         CardPaymentElementsCardDeclineProcessingCategory = "account_funding"
	CardPaymentElementsCardDeclineProcessingCategoryAutomaticFuelDispenser CardPaymentElementsCardDeclineProcessingCategory = "automatic_fuel_dispenser"
	CardPaymentElementsCardDeclineProcessingCategoryBillPayment            CardPaymentElementsCardDeclineProcessingCategory = "bill_payment"
	CardPaymentElementsCardDeclineProcessingCategoryOriginalCredit         CardPaymentElementsCardDeclineProcessingCategory = "original_credit"
	CardPaymentElementsCardDeclineProcessingCategoryPurchase               CardPaymentElementsCardDeclineProcessingCategory = "purchase"
	CardPaymentElementsCardDeclineProcessingCategoryQuasiCash              CardPaymentElementsCardDeclineProcessingCategory = "quasi_cash"
	CardPaymentElementsCardDeclineProcessingCategoryRefund                 CardPaymentElementsCardDeclineProcessingCategory = "refund"
	CardPaymentElementsCardDeclineProcessingCategoryCashDisbursement       CardPaymentElementsCardDeclineProcessingCategory = "cash_disbursement"
	CardPaymentElementsCardDeclineProcessingCategoryCashDeposit            CardPaymentElementsCardDeclineProcessingCategory = "cash_deposit"
	CardPaymentElementsCardDeclineProcessingCategoryBalanceInquiry         CardPaymentElementsCardDeclineProcessingCategory = "balance_inquiry"
	CardPaymentElementsCardDeclineProcessingCategoryUnknown                CardPaymentElementsCardDeclineProcessingCategory = "unknown"
)

func (r CardPaymentElementsCardDeclineProcessingCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineProcessingCategoryAccountFunding, CardPaymentElementsCardDeclineProcessingCategoryAutomaticFuelDispenser, CardPaymentElementsCardDeclineProcessingCategoryBillPayment, CardPaymentElementsCardDeclineProcessingCategoryOriginalCredit, CardPaymentElementsCardDeclineProcessingCategoryPurchase, CardPaymentElementsCardDeclineProcessingCategoryQuasiCash, CardPaymentElementsCardDeclineProcessingCategoryRefund, CardPaymentElementsCardDeclineProcessingCategoryCashDisbursement, CardPaymentElementsCardDeclineProcessingCategoryCashDeposit, CardPaymentElementsCardDeclineProcessingCategoryBalanceInquiry, CardPaymentElementsCardDeclineProcessingCategoryUnknown:
		return true
	}
	return false
}

// This is present if a specific decline reason was given in the real-time
// decision.
type CardPaymentElementsCardDeclineRealTimeDecisionReason string

const (
	CardPaymentElementsCardDeclineRealTimeDecisionReasonInsufficientFunds                        CardPaymentElementsCardDeclineRealTimeDecisionReason = "insufficient_funds"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonTransactionNeverAllowed                  CardPaymentElementsCardDeclineRealTimeDecisionReason = "transaction_never_allowed"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonExceedsApprovalLimit                     CardPaymentElementsCardDeclineRealTimeDecisionReason = "exceeds_approval_limit"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonCardTemporarilyDisabled                  CardPaymentElementsCardDeclineRealTimeDecisionReason = "card_temporarily_disabled"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonSuspectedFraud                           CardPaymentElementsCardDeclineRealTimeDecisionReason = "suspected_fraud"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonAdditionalCustomerAuthenticationRequired CardPaymentElementsCardDeclineRealTimeDecisionReason = "additional_customer_authentication_required"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonOther                                    CardPaymentElementsCardDeclineRealTimeDecisionReason = "other"
)

func (r CardPaymentElementsCardDeclineRealTimeDecisionReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineRealTimeDecisionReasonInsufficientFunds, CardPaymentElementsCardDeclineRealTimeDecisionReasonTransactionNeverAllowed, CardPaymentElementsCardDeclineRealTimeDecisionReasonExceedsApprovalLimit, CardPaymentElementsCardDeclineRealTimeDecisionReasonCardTemporarilyDisabled, CardPaymentElementsCardDeclineRealTimeDecisionReasonSuspectedFraud, CardPaymentElementsCardDeclineRealTimeDecisionReasonAdditionalCustomerAuthenticationRequired, CardPaymentElementsCardDeclineRealTimeDecisionReasonOther:
		return true
	}
	return false
}

// Why the transaction was declined.
type CardPaymentElementsCardDeclineReason string

const (
	CardPaymentElementsCardDeclineReasonAccountClosed                CardPaymentElementsCardDeclineReason = "account_closed"
	CardPaymentElementsCardDeclineReasonCardNotActive                CardPaymentElementsCardDeclineReason = "card_not_active"
	CardPaymentElementsCardDeclineReasonCardCanceled                 CardPaymentElementsCardDeclineReason = "card_canceled"
	CardPaymentElementsCardDeclineReasonPhysicalCardNotActive        CardPaymentElementsCardDeclineReason = "physical_card_not_active"
	CardPaymentElementsCardDeclineReasonEntityNotActive              CardPaymentElementsCardDeclineReason = "entity_not_active"
	CardPaymentElementsCardDeclineReasonGroupLocked                  CardPaymentElementsCardDeclineReason = "group_locked"
	CardPaymentElementsCardDeclineReasonInsufficientFunds            CardPaymentElementsCardDeclineReason = "insufficient_funds"
	CardPaymentElementsCardDeclineReasonCvv2Mismatch                 CardPaymentElementsCardDeclineReason = "cvv2_mismatch"
	CardPaymentElementsCardDeclineReasonPinMismatch                  CardPaymentElementsCardDeclineReason = "pin_mismatch"
	CardPaymentElementsCardDeclineReasonCardExpirationMismatch       CardPaymentElementsCardDeclineReason = "card_expiration_mismatch"
	CardPaymentElementsCardDeclineReasonTransactionNotAllowed        CardPaymentElementsCardDeclineReason = "transaction_not_allowed"
	CardPaymentElementsCardDeclineReasonBreachesLimit                CardPaymentElementsCardDeclineReason = "breaches_limit"
	CardPaymentElementsCardDeclineReasonWebhookDeclined              CardPaymentElementsCardDeclineReason = "webhook_declined"
	CardPaymentElementsCardDeclineReasonWebhookTimedOut              CardPaymentElementsCardDeclineReason = "webhook_timed_out"
	CardPaymentElementsCardDeclineReasonDeclinedByStandInProcessing  CardPaymentElementsCardDeclineReason = "declined_by_stand_in_processing"
	CardPaymentElementsCardDeclineReasonInvalidPhysicalCard          CardPaymentElementsCardDeclineReason = "invalid_physical_card"
	CardPaymentElementsCardDeclineReasonMissingOriginalAuthorization CardPaymentElementsCardDeclineReason = "missing_original_authorization"
	CardPaymentElementsCardDeclineReasonInvalidCryptogram            CardPaymentElementsCardDeclineReason = "invalid_cryptogram"
	CardPaymentElementsCardDeclineReasonFailed3DSAuthentication      CardPaymentElementsCardDeclineReason = "failed_3ds_authentication"
	CardPaymentElementsCardDeclineReasonSuspectedCardTesting         CardPaymentElementsCardDeclineReason = "suspected_card_testing"
	CardPaymentElementsCardDeclineReasonSuspectedFraud               CardPaymentElementsCardDeclineReason = "suspected_fraud"
)

func (r CardPaymentElementsCardDeclineReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineReasonAccountClosed, CardPaymentElementsCardDeclineReasonCardNotActive, CardPaymentElementsCardDeclineReasonCardCanceled, CardPaymentElementsCardDeclineReasonPhysicalCardNotActive, CardPaymentElementsCardDeclineReasonEntityNotActive, CardPaymentElementsCardDeclineReasonGroupLocked, CardPaymentElementsCardDeclineReasonInsufficientFunds, CardPaymentElementsCardDeclineReasonCvv2Mismatch, CardPaymentElementsCardDeclineReasonPinMismatch, CardPaymentElementsCardDeclineReasonCardExpirationMismatch, CardPaymentElementsCardDeclineReasonTransactionNotAllowed, CardPaymentElementsCardDeclineReasonBreachesLimit, CardPaymentElementsCardDeclineReasonWebhookDeclined, CardPaymentElementsCardDeclineReasonWebhookTimedOut, CardPaymentElementsCardDeclineReasonDeclinedByStandInProcessing, CardPaymentElementsCardDeclineReasonInvalidPhysicalCard, CardPaymentElementsCardDeclineReasonMissingOriginalAuthorization, CardPaymentElementsCardDeclineReasonInvalidCryptogram, CardPaymentElementsCardDeclineReasonFailed3DSAuthentication, CardPaymentElementsCardDeclineReasonSuspectedCardTesting, CardPaymentElementsCardDeclineReasonSuspectedFraud:
		return true
	}
	return false
}

type CardPaymentElementsCardDeclineSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardDeclineSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardDeclineSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                      `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardDeclineSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardDeclineSchemeFeeJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardDeclineSchemeFee]
type cardPaymentElementsCardDeclineSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardDeclineSchemeFeesCurrency string

const (
	CardPaymentElementsCardDeclineSchemeFeesCurrencyUsd CardPaymentElementsCardDeclineSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardDeclineSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardDeclineSchemeFeesFeeType string

const (
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardDeclineSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardDeclineSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardDeclineSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardDeclineSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardDeclineSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardDeclineSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// Fields related to verification of cardholder-provided values.
type CardPaymentElementsCardDeclineVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardDeclineVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardDeclineVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName CardPaymentElementsCardDeclineVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           cardPaymentElementsCardDeclineVerificationJSON           `json:"-"`
}

// cardPaymentElementsCardDeclineVerificationJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardDeclineVerification]
type cardPaymentElementsCardDeclineVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardDeclineVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardDeclineVerificationCardVerificationCodeJSON   `json:"-"`
}

// cardPaymentElementsCardDeclineVerificationCardVerificationCodeJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardDeclineVerificationCardVerificationCode]
type cardPaymentElementsCardDeclineVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult = "no_match"
)

func (r CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardDeclineVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardDeclineVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardDeclineVerificationCardholderAddressJSON   `json:"-"`
}

// cardPaymentElementsCardDeclineVerificationCardholderAddressJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardDeclineVerificationCardholderAddress]
type cardPaymentElementsCardDeclineVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type CardPaymentElementsCardDeclineVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultMatch                            CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r CardPaymentElementsCardDeclineVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardDeclineVerificationCardholderAddressResultMatch, CardPaymentElementsCardDeclineVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type CardPaymentElementsCardDeclineVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                       `json:"provided_middle_name" api:"required,nullable"`
	JSON               cardPaymentElementsCardDeclineVerificationCardholderNameJSON `json:"-"`
}

// cardPaymentElementsCardDeclineVerificationCardholderNameJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardDeclineVerificationCardholderName]
type cardPaymentElementsCardDeclineVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardDeclineVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardDeclineVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// A Card Financial object. This field will be present in the JSON response if and
// only if `category` is equal to `card_financial`. Card Financials are card
// transactions that have cleared and settled. Unlike a Card Settlement, which
// clears a previous authorization, a Card Financial is usually authorized and
// cleared in a single message. On single-message networks, an acquirer can instead
// send an authorization followed by a non-declinable advice to complete it. In
// that case, the Card Financial has an `actioner` of `network` and completes the
// earlier Card Authorization on the same Card Payment.
type CardPaymentElementsCardFinancial struct {
	// The Card Financial identifier.
	ID string `json:"id" api:"required"`
	// Whether this financial was approved by Increase, the card network through a
	// completion advice or through stand-in processing, or the user through a
	// real-time decision.
	Actioner CardPaymentElementsCardFinancialActioner `json:"actioner" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardFinancialAdditionalAmounts `json:"additional_amounts" api:"required"`
	// The pending amount in the minor unit of the transaction's currency. For dollars,
	// for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency CardPaymentElementsCardFinancialCurrency `json:"currency" api:"required"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID string `json:"digital_wallet_token_id" api:"required,nullable"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction CardPaymentElementsCardFinancialDirection `json:"direction" api:"required"`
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
	NetworkDetails CardPaymentElementsCardFinancialNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardFinancialNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// If the authorization was made in-person with a physical card, the Physical Card
	// that was used.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The pending amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// The processing category describes the intent behind the financial, such as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory CardPaymentElementsCardFinancialProcessingCategory `json:"processing_category" api:"required"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The scheme fees associated with this card financial.
	SchemeFees []CardPaymentElementsCardFinancialSchemeFee `json:"scheme_fees" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_financial`.
	Type CardPaymentElementsCardFinancialType `json:"type" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardFinancialVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                       `json:"-" api:"extrafields"`
	JSON         cardPaymentElementsCardFinancialJSON         `json:"-"`
}

// cardPaymentElementsCardFinancialJSON contains the JSON metadata for the struct
// [CardPaymentElementsCardFinancial]
type cardPaymentElementsCardFinancialJSON struct {
	ID                   apijson.Field
	Actioner             apijson.Field
	AdditionalAmounts    apijson.Field
	Amount               apijson.Field
	CardPaymentID        apijson.Field
	Currency             apijson.Field
	DigitalWalletTokenID apijson.Field
	Direction            apijson.Field
	MerchantAcceptorID   apijson.Field
	MerchantCategoryCode apijson.Field
	MerchantCity         apijson.Field
	MerchantCountry      apijson.Field
	MerchantDescriptor   apijson.Field
	MerchantPostalCode   apijson.Field
	MerchantState        apijson.Field
	NetworkDetails       apijson.Field
	NetworkIdentifiers   apijson.Field
	NetworkRiskScore     apijson.Field
	PhysicalCardID       apijson.Field
	PresentmentAmount    apijson.Field
	PresentmentCurrency  apijson.Field
	ProcessingCategory   apijson.Field
	RealTimeDecisionID   apijson.Field
	SchemeFees           apijson.Field
	TerminalID           apijson.Field
	TransactionID        apijson.Field
	Type                 apijson.Field
	Verification         apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancial) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialJSON) RawJSON() string {
	return r.raw
}

// Whether this financial was approved by Increase, the card network through a
// completion advice or through stand-in processing, or the user through a
// real-time decision.
type CardPaymentElementsCardFinancialActioner string

const (
	CardPaymentElementsCardFinancialActionerUser     CardPaymentElementsCardFinancialActioner = "user"
	CardPaymentElementsCardFinancialActionerIncrease CardPaymentElementsCardFinancialActioner = "increase"
	CardPaymentElementsCardFinancialActionerNetwork  CardPaymentElementsCardFinancialActioner = "network"
)

func (r CardPaymentElementsCardFinancialActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialActionerUser, CardPaymentElementsCardFinancialActionerIncrease, CardPaymentElementsCardFinancialActionerNetwork:
		return true
	}
	return false
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type CardPaymentElementsCardFinancialAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic CardPaymentElementsCardFinancialAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental CardPaymentElementsCardFinancialAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original CardPaymentElementsCardFinancialAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription CardPaymentElementsCardFinancialAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge CardPaymentElementsCardFinancialAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative CardPaymentElementsCardFinancialAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare CardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit CardPaymentElementsCardFinancialAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown CardPaymentElementsCardFinancialAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision CardPaymentElementsCardFinancialAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   cardPaymentElementsCardFinancialAdditionalAmountsJSON   `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardFinancialAdditionalAmounts]
type cardPaymentElementsCardFinancialAdditionalAmountsJSON struct {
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

func (r *CardPaymentElementsCardFinancialAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type CardPaymentElementsCardFinancialAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                      `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsClinicJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsClinicJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsClinic]
type cardPaymentElementsCardFinancialAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type CardPaymentElementsCardFinancialAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                      `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsDentalJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsDentalJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsDental]
type cardPaymentElementsCardFinancialAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type CardPaymentElementsCardFinancialAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsOriginalJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsOriginalJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsOriginal]
type cardPaymentElementsCardFinancialAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardFinancialAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                            `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsPrescriptionJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsPrescriptionJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsPrescription]
type cardPaymentElementsCardFinancialAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type CardPaymentElementsCardFinancialAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                         `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsSurchargeJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsSurchargeJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsSurcharge]
type cardPaymentElementsCardFinancialAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardFinancialAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                               `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsTotalCumulativeJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsTotalCumulative]
type cardPaymentElementsCardFinancialAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type CardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                               `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcareJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcare]
type cardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type CardPaymentElementsCardFinancialAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsTransitJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsTransitJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsTransit]
type cardPaymentElementsCardFinancialAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type CardPaymentElementsCardFinancialAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsUnknownJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsUnknownJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsUnknown]
type cardPaymentElementsCardFinancialAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type CardPaymentElementsCardFinancialAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                      `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardFinancialAdditionalAmountsVisionJSON `json:"-"`
}

// cardPaymentElementsCardFinancialAdditionalAmountsVisionJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialAdditionalAmountsVision]
type cardPaymentElementsCardFinancialAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type CardPaymentElementsCardFinancialCurrency string

const (
	CardPaymentElementsCardFinancialCurrencyUsd CardPaymentElementsCardFinancialCurrency = "USD"
)

func (r CardPaymentElementsCardFinancialCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialCurrencyUsd:
		return true
	}
	return false
}

// The direction describes the direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type CardPaymentElementsCardFinancialDirection string

const (
	CardPaymentElementsCardFinancialDirectionSettlement CardPaymentElementsCardFinancialDirection = "settlement"
	CardPaymentElementsCardFinancialDirectionRefund     CardPaymentElementsCardFinancialDirection = "refund"
)

func (r CardPaymentElementsCardFinancialDirection) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialDirectionSettlement, CardPaymentElementsCardFinancialDirectionRefund:
		return true
	}
	return false
}

// Fields specific to the `network`.
type CardPaymentElementsCardFinancialNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardFinancialNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse CardPaymentElementsCardFinancialNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa CardPaymentElementsCardFinancialNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON cardPaymentElementsCardFinancialNetworkDetailsJSON `json:"-"`
}

// cardPaymentElementsCardFinancialNetworkDetailsJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardFinancialNetworkDetails]
type cardPaymentElementsCardFinancialNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type CardPaymentElementsCardFinancialNetworkDetailsCategory string

const (
	CardPaymentElementsCardFinancialNetworkDetailsCategoryVisa  CardPaymentElementsCardFinancialNetworkDetailsCategory = "visa"
	CardPaymentElementsCardFinancialNetworkDetailsCategoryPulse CardPaymentElementsCardFinancialNetworkDetailsCategory = "pulse"
)

func (r CardPaymentElementsCardFinancialNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsCategoryVisa, CardPaymentElementsCardFinancialNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type CardPaymentElementsCardFinancialNetworkDetailsPulse struct {
	JSON cardPaymentElementsCardFinancialNetworkDetailsPulseJSON `json:"-"`
}

// cardPaymentElementsCardFinancialNetworkDetailsPulseJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardFinancialNetworkDetailsPulse]
type cardPaymentElementsCardFinancialNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type CardPaymentElementsCardFinancialNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet CardPaymentElementsCardFinancialNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    cardPaymentElementsCardFinancialNetworkDetailsVisaJSON                    `json:"-"`
}

// cardPaymentElementsCardFinancialNetworkDetailsVisaJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardFinancialNetworkDetailsVisa]
type cardPaymentElementsCardFinancialNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type CardPaymentElementsCardFinancialNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                       `json:"odometer_reading" api:"required,nullable"`
	JSON            cardPaymentElementsCardFinancialNetworkDetailsVisaFleetJSON `json:"-"`
}

// cardPaymentElementsCardFinancialNetworkDetailsVisaFleetJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialNetworkDetailsVisaFleet]
type cardPaymentElementsCardFinancialNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type CardPaymentElementsCardFinancialNetworkIdentifiers struct {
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
	TransactionID string                                                 `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardFinancialNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardFinancialNetworkIdentifiersJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardFinancialNetworkIdentifiers]
type cardPaymentElementsCardFinancialNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// The processing category describes the intent behind the financial, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type CardPaymentElementsCardFinancialProcessingCategory string

const (
	CardPaymentElementsCardFinancialProcessingCategoryAccountFunding         CardPaymentElementsCardFinancialProcessingCategory = "account_funding"
	CardPaymentElementsCardFinancialProcessingCategoryAutomaticFuelDispenser CardPaymentElementsCardFinancialProcessingCategory = "automatic_fuel_dispenser"
	CardPaymentElementsCardFinancialProcessingCategoryBillPayment            CardPaymentElementsCardFinancialProcessingCategory = "bill_payment"
	CardPaymentElementsCardFinancialProcessingCategoryOriginalCredit         CardPaymentElementsCardFinancialProcessingCategory = "original_credit"
	CardPaymentElementsCardFinancialProcessingCategoryPurchase               CardPaymentElementsCardFinancialProcessingCategory = "purchase"
	CardPaymentElementsCardFinancialProcessingCategoryQuasiCash              CardPaymentElementsCardFinancialProcessingCategory = "quasi_cash"
	CardPaymentElementsCardFinancialProcessingCategoryRefund                 CardPaymentElementsCardFinancialProcessingCategory = "refund"
	CardPaymentElementsCardFinancialProcessingCategoryCashDisbursement       CardPaymentElementsCardFinancialProcessingCategory = "cash_disbursement"
	CardPaymentElementsCardFinancialProcessingCategoryCashDeposit            CardPaymentElementsCardFinancialProcessingCategory = "cash_deposit"
	CardPaymentElementsCardFinancialProcessingCategoryBalanceInquiry         CardPaymentElementsCardFinancialProcessingCategory = "balance_inquiry"
	CardPaymentElementsCardFinancialProcessingCategoryUnknown                CardPaymentElementsCardFinancialProcessingCategory = "unknown"
)

func (r CardPaymentElementsCardFinancialProcessingCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialProcessingCategoryAccountFunding, CardPaymentElementsCardFinancialProcessingCategoryAutomaticFuelDispenser, CardPaymentElementsCardFinancialProcessingCategoryBillPayment, CardPaymentElementsCardFinancialProcessingCategoryOriginalCredit, CardPaymentElementsCardFinancialProcessingCategoryPurchase, CardPaymentElementsCardFinancialProcessingCategoryQuasiCash, CardPaymentElementsCardFinancialProcessingCategoryRefund, CardPaymentElementsCardFinancialProcessingCategoryCashDisbursement, CardPaymentElementsCardFinancialProcessingCategoryCashDeposit, CardPaymentElementsCardFinancialProcessingCategoryBalanceInquiry, CardPaymentElementsCardFinancialProcessingCategoryUnknown:
		return true
	}
	return false
}

type CardPaymentElementsCardFinancialSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardFinancialSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardFinancialSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                        `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardFinancialSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardFinancialSchemeFeeJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardFinancialSchemeFee]
type cardPaymentElementsCardFinancialSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardFinancialSchemeFeesCurrency string

const (
	CardPaymentElementsCardFinancialSchemeFeesCurrencyUsd CardPaymentElementsCardFinancialSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardFinancialSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardFinancialSchemeFeesFeeType string

const (
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardFinancialSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardFinancialSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardFinancialSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardFinancialSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardFinancialSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardFinancialSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_financial`.
type CardPaymentElementsCardFinancialType string

const (
	CardPaymentElementsCardFinancialTypeCardFinancial CardPaymentElementsCardFinancialType = "card_financial"
)

func (r CardPaymentElementsCardFinancialType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialTypeCardFinancial:
		return true
	}
	return false
}

// Fields related to verification of cardholder-provided values.
type CardPaymentElementsCardFinancialVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardFinancialVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardFinancialVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName CardPaymentElementsCardFinancialVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           cardPaymentElementsCardFinancialVerificationJSON           `json:"-"`
}

// cardPaymentElementsCardFinancialVerificationJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardFinancialVerification]
type cardPaymentElementsCardFinancialVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardFinancialVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardFinancialVerificationCardVerificationCodeJSON   `json:"-"`
}

// cardPaymentElementsCardFinancialVerificationCardVerificationCodeJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardFinancialVerificationCardVerificationCode]
type cardPaymentElementsCardFinancialVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult = "no_match"
)

func (r CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardFinancialVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardFinancialVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardFinancialVerificationCardholderAddressJSON   `json:"-"`
}

// cardPaymentElementsCardFinancialVerificationCardholderAddressJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardFinancialVerificationCardholderAddress]
type cardPaymentElementsCardFinancialVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type CardPaymentElementsCardFinancialVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultMatch                            CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r CardPaymentElementsCardFinancialVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardFinancialVerificationCardholderAddressResultMatch, CardPaymentElementsCardFinancialVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type CardPaymentElementsCardFinancialVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                         `json:"provided_middle_name" api:"required,nullable"`
	JSON               cardPaymentElementsCardFinancialVerificationCardholderNameJSON `json:"-"`
}

// cardPaymentElementsCardFinancialVerificationCardholderNameJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFinancialVerificationCardholderName]
type cardPaymentElementsCardFinancialVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardFinancialVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFinancialVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// A Card Fuel Confirmation object. This field will be present in the JSON response
// if and only if `category` is equal to `card_fuel_confirmation`. Card Fuel
// Confirmations update the amount of a Card Authorization after a fuel pump
// transaction is completed.
type CardPaymentElementsCardFuelConfirmation struct {
	// The Card Fuel Confirmation identifier.
	ID string `json:"id" api:"required"`
	// The identifier for the Card Authorization this updates.
	CardAuthorizationID string `json:"card_authorization_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the increment's
	// currency.
	Currency CardPaymentElementsCardFuelConfirmationCurrency `json:"currency" api:"required"`
	// The card network used to process this card authorization.
	Network CardPaymentElementsCardFuelConfirmationNetwork `json:"network" api:"required"`
	// Fields specific to the `network`.
	NetworkDetails CardPaymentElementsCardFuelConfirmationNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardFuelConfirmationNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The identifier of the Pending Transaction associated with this Card Fuel
	// Confirmation.
	PendingTransactionID string `json:"pending_transaction_id" api:"required,nullable"`
	// The scheme fees associated with this card fuel confirmation.
	SchemeFees []CardPaymentElementsCardFuelConfirmationSchemeFee `json:"scheme_fees" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_fuel_confirmation`.
	Type CardPaymentElementsCardFuelConfirmationType `json:"type" api:"required"`
	// The updated authorization amount after this fuel confirmation, in the minor unit
	// of the transaction's currency. For dollars, for example, this is cents.
	UpdatedAuthorizationAmount int64                                       `json:"updated_authorization_amount" api:"required"`
	ExtraFields                map[string]interface{}                      `json:"-" api:"extrafields"`
	JSON                       cardPaymentElementsCardFuelConfirmationJSON `json:"-"`
}

// cardPaymentElementsCardFuelConfirmationJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardFuelConfirmation]
type cardPaymentElementsCardFuelConfirmationJSON struct {
	ID                         apijson.Field
	CardAuthorizationID        apijson.Field
	Currency                   apijson.Field
	Network                    apijson.Field
	NetworkDetails             apijson.Field
	NetworkIdentifiers         apijson.Field
	PendingTransactionID       apijson.Field
	SchemeFees                 apijson.Field
	Type                       apijson.Field
	UpdatedAuthorizationAmount apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CardPaymentElementsCardFuelConfirmation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFuelConfirmationJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the increment's
// currency.
type CardPaymentElementsCardFuelConfirmationCurrency string

const (
	CardPaymentElementsCardFuelConfirmationCurrencyUsd CardPaymentElementsCardFuelConfirmationCurrency = "USD"
)

func (r CardPaymentElementsCardFuelConfirmationCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationCurrencyUsd:
		return true
	}
	return false
}

// The card network used to process this card authorization.
type CardPaymentElementsCardFuelConfirmationNetwork string

const (
	CardPaymentElementsCardFuelConfirmationNetworkVisa  CardPaymentElementsCardFuelConfirmationNetwork = "visa"
	CardPaymentElementsCardFuelConfirmationNetworkPulse CardPaymentElementsCardFuelConfirmationNetwork = "pulse"
)

func (r CardPaymentElementsCardFuelConfirmationNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationNetworkVisa, CardPaymentElementsCardFuelConfirmationNetworkPulse:
		return true
	}
	return false
}

// Fields specific to the `network`.
type CardPaymentElementsCardFuelConfirmationNetworkDetails struct {
	// The payment network used to process this card fuel confirmation.
	Category CardPaymentElementsCardFuelConfirmationNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse CardPaymentElementsCardFuelConfirmationNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa CardPaymentElementsCardFuelConfirmationNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON cardPaymentElementsCardFuelConfirmationNetworkDetailsJSON `json:"-"`
}

// cardPaymentElementsCardFuelConfirmationNetworkDetailsJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardFuelConfirmationNetworkDetails]
type cardPaymentElementsCardFuelConfirmationNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFuelConfirmationNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFuelConfirmationNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card fuel confirmation.
type CardPaymentElementsCardFuelConfirmationNetworkDetailsCategory string

const (
	CardPaymentElementsCardFuelConfirmationNetworkDetailsCategoryVisa  CardPaymentElementsCardFuelConfirmationNetworkDetailsCategory = "visa"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsCategoryPulse CardPaymentElementsCardFuelConfirmationNetworkDetailsCategory = "pulse"
)

func (r CardPaymentElementsCardFuelConfirmationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationNetworkDetailsCategoryVisa, CardPaymentElementsCardFuelConfirmationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type CardPaymentElementsCardFuelConfirmationNetworkDetailsPulse struct {
	JSON cardPaymentElementsCardFuelConfirmationNetworkDetailsPulseJSON `json:"-"`
}

// cardPaymentElementsCardFuelConfirmationNetworkDetailsPulseJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFuelConfirmationNetworkDetailsPulse]
type cardPaymentElementsCardFuelConfirmationNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFuelConfirmationNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFuelConfirmationNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type CardPaymentElementsCardFuelConfirmationNetworkDetailsVisa struct {
	// Fleet and fuel details reported by the merchant once fueling completed, such as
	// the quantity and type of fuel dispensed.
	Fleet CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	JSON  cardPaymentElementsCardFuelConfirmationNetworkDetailsVisaJSON  `json:"-"`
}

// cardPaymentElementsCardFuelConfirmationNetworkDetailsVisaJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFuelConfirmationNetworkDetailsVisa]
type cardPaymentElementsCardFuelConfirmationNetworkDetailsVisaJSON struct {
	Fleet       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardFuelConfirmationNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFuelConfirmationNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// Fleet and fuel details reported by the merchant once fueling completed, such as
// the quantity and type of fuel dispensed.
type CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The quantity of fuel purchased, given as a string containing a decimal number in
	// the indicated unit of measure.
	FuelQuantity string `json:"fuel_quantity" api:"required,nullable"`
	// The type of fuel purchased.
	FuelType CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType `json:"fuel_type" api:"required,nullable"`
	// The cost per unit of fuel in minor units.
	FuelUnitCostAmount int64 `json:"fuel_unit_cost_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel unit
	// cost.
	FuelUnitCostCurrency string `json:"fuel_unit_cost_currency" api:"required,nullable"`
	// The unit of measure for the fuel quantity.
	FuelUnitOfMeasure CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure `json:"fuel_unit_of_measure" api:"required,nullable"`
	// The gross fuel price in minor units.
	GrossFuelPriceAmount int64 `json:"gross_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the gross fuel
	// price.
	GrossFuelPriceCurrency string `json:"gross_fuel_price_currency" api:"required,nullable"`
	// The gross non-fuel price in minor units.
	GrossNonFuelPriceAmount int64 `json:"gross_non_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the gross
	// non-fuel price.
	GrossNonFuelPriceCurrency string `json:"gross_non_fuel_price_currency" api:"required,nullable"`
	// The net non-fuel price in minor units.
	NetNonFuelPriceAmount int64 `json:"net_non_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the net non-fuel
	// price.
	NetNonFuelPriceCurrency string `json:"net_non_fuel_price_currency" api:"required,nullable"`
	// The odometer reading reported by the merchant.
	OdometerReading int64 `json:"odometer_reading" api:"required,nullable"`
	// The type of fleet purchase.
	PurchaseType CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseType `json:"purchase_type" api:"required,nullable"`
	// The type of service provided.
	ServiceType CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceType `json:"service_type" api:"required,nullable"`
	JSON        cardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetJSON        `json:"-"`
}

// cardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleet]
type cardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	FuelQuantity              apijson.Field
	FuelType                  apijson.Field
	FuelUnitCostAmount        apijson.Field
	FuelUnitCostCurrency      apijson.Field
	FuelUnitOfMeasure         apijson.Field
	GrossFuelPriceAmount      apijson.Field
	GrossFuelPriceCurrency    apijson.Field
	GrossNonFuelPriceAmount   apijson.Field
	GrossNonFuelPriceCurrency apijson.Field
	NetNonFuelPriceAmount     apijson.Field
	NetNonFuelPriceCurrency   apijson.Field
	OdometerReading           apijson.Field
	PurchaseType              apijson.Field
	ServiceType               apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

// The type of fuel purchased.
type CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType string

const (
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegular                                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "regular"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus                                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper                                    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus2                                        CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_2"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper2                                   CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_2"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularEthanol5BlendNonUs                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "regular_ethanol_5_blend_non_us"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusEthanol5BlendNonUs                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_ethanol_5_blend_non_us"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperEthanol5BlendNonUs                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_ethanol_5_blend_non_us"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeEthanol7_7Blend                                   CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "ethanol_7_7_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs                      CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_2_ethanol_5_blend_non_us"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeGreenGasolineRegular                              CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "green_gasoline_regular"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeGreenGasolineMidOrPlus                            CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "green_gasoline_mid_or_plus"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeGreenGasolinePremiumOrSuper                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "green_gasoline_premium_or_super"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularDiesel2                                    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "regular_diesel_2"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumDiesel2                                    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_diesel_2"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularDiesel1                                    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "regular_diesel_1"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeCompressedNaturalGas                              CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "compressed_natural_gas"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeLiquidPropaneGas                                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "liquid_propane_gas"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeLiquidNaturalGas                                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "liquid_natural_gas"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeE85                                               CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "e85"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularReformulated                               CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "regular_reformulated"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusReformulated                             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_reformulated"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperReformulated                        CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_reformulated"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus2Reformulated                            CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_2_reformulated"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper2Reformulated                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_2_reformulated"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDieselOffRoad1_2NonTaxable                        CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "diesel_off_road_1_2_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDieselOffRoadNonTaxable                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "diesel_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlendOffRoadNonTaxable                   CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRacingFuel                                        CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "racing_fuel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus2Ethanol10Blend                          CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_2_ethanol_10_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper2Ethanol10Blend                     CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_2_ethanol_10_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusEthanol2_15Blend                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_ethanol_2_15_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperEthanol2_15Blend                    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_ethanol_2_15_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_2_ethanol_5_blend_non_us"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularEthanol10Blend                             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "regular_ethanol_10_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusEthanol10Blend                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_ethanol_10_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperEthanol10Blend                      CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_ethanol_10_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB2DieselBlend2Biodiesel                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b2_diesel_blend_2_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB5DieselBlend5Biodiesel                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b5_diesel_blend_5_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB10DieselBlend10Biodiesel                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b10_diesel_blend_10_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB11DieselBlend11Biodiesel                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b11_diesel_blend_11_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB15DieselBlend15Biodiesel                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b15_diesel_blend_15_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB20DieselBlend20Biodiesel                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b20_diesel_blend_20_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB100DieselBlend100Biodiesel                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b100_diesel_blend_100_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB1DieselBlend1Biodiesel                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b1_diesel_blend_1_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAdditizedDiesel2                                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "additized_diesel_2"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAdditizedDiesel3                                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "additized_diesel_3"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB7DieselBlend7BiodieselNonUs                      CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b7_diesel_blend_7_biodiesel_non_us"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs               CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b7_premium_diesel_blend_7_biodiesel_non_us"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselR95OrGreater                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "renewable_diesel_r95_or_greater"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselBiodiesel6To20                     CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "renewable_diesel_biodiesel_6_to_20"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDieselExhaustFluidPump                            CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "diesel_exhaust_fluid_pump"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumDiesel1                                    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_diesel_1"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularEthanol15Blend                             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "regular_ethanol_15_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusEthanol15Blend                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "mid_or_plus_ethanol_15_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperEthanol15Blend                      CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_or_super_ethanol_15_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumDieselBlendLessThan20Biodiesel             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_diesel_blend_less_than_20_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel               CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "premium_diesel_blend_20_or_more_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB75DieselBlend75Biodiesel                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b75_diesel_blend_75_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB99DieselBlend99Biodiesel                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "b99_diesel_blend_99_biodiesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeReservedForPreauthorizationUseOnly                CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "reserved_for_preauthorization_use_only"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeUndefinedFuelReservedForProprietaryUse            CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "undefined_fuel_reserved_for_proprietary_use"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMiscellaneousFuel                                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "miscellaneous_fuel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeJetFuel                                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "jet_fuel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuelRegular                               CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "aviation_fuel_regular"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuelPremium                               CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "aviation_fuel_premium"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuelJp8                                   CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "aviation_fuel_jp8"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuel4                                     CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "aviation_fuel_4"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuel5                                     CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "aviation_fuel_5"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiojetDiesel                                      CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biojet_diesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationBiofuelGasoline                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "aviation_biofuel_gasoline"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "undefined_aviation_fuel_reserved_for_proprietary_use"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMiscellaneousAviationFuel                         CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "miscellaneous_aviation_fuel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel1                                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "marine_fuel_1"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel2                                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "marine_fuel_2"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel3                                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "marine_fuel_3"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel4                                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "marine_fuel_4"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel5                                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "marine_fuel_5"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineOther                                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "marine_other"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineDiesel                                      CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "marine_diesel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMiscellaneousMarineFuel                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "miscellaneous_marine_fuel"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeKeroseneLowSulfur                                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "kerosene_low_sulfur"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeWhiteGas                                          CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "white_gas"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeHeatingOil                                        CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "heating_oil"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOtherFuelNonTaxable                               CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "other_fuel_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeKeroseneUltraLowSulfur                            CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "kerosene_ultra_low_sulfur"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeKeroseneLowSulfurNonTaxable                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "kerosene_low_sulfur_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeKeroseneUltraLowSulfurNonTaxable                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "kerosene_ultra_low_sulfur_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel1_110Volt             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "electric_vehicle_charging_level_1_110_volt"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel2_240Volt             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "electric_vehicle_charging_level_2_240_volt"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel3_480Volt             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "electric_vehicle_charging_level_3_480_volt"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend2OffRoadNonTaxable                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_2_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend5OffRoadNonTaxable                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_5_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend10OffRoadNonTaxable                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_10_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend11OffRoadNonTaxable                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_11_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend15OffRoadNonTaxable                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_15_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend20OffRoadNonTaxable                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_20_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDiesel1OffRoadNonTaxable                          CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "diesel_1_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDiesel2OffRoadNonTaxable                          CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "diesel_2_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDiesel1PremiumOffRoadNonTaxable                   CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "diesel_1_premium_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDiesel2PremiumOffRoadNonTaxable                   CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "diesel_2_premium_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAdditiveDosage                                    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "additive_dosage"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeEthanolBlendsE16ToE84                             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "ethanol_blends_e16_to_e84"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeLowOctaneUnleaded                                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "low_octane_unleaded"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBlendedDiesel1And2                                CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "blended_diesel_1_and_2"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadRegularNonTaxable                          CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "off_road_regular_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadMidOrPlusNonTaxable                        CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "off_road_mid_or_plus_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadPremiumOrSuperNonTaxable                   CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "off_road_premium_or_super_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadMidOrPlus2NonTaxable                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "off_road_mid_or_plus_2_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "off_road_premium_or_super_2_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRecreationalFuel90Octane                          CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "recreational_fuel_90_octane"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeHydrogenH35                                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "hydrogen_h35"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeHydrogenH70                                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "hydrogen_h70"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable      CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "renewable_diesel_r95_or_greater_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend1OffRoadNonTaxable                  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_1_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend75OffRoadNonTaxable                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_75_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend99OffRoadNonTaxable                 CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_99_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend100OffRoadNonTaxable                CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "biodiesel_blend_100_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "renewable_diesel_biodiesel_6_to_20_off_road_non_taxable"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "renewable_diesel_r25_hydrotreated_vegetable_oil_25_blend"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel4_800Volt             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "electric_vehicle_charging_level_4_800_volt"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel5Megawatt             CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "electric_vehicle_charging_level_5_megawatt"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeHydrotreatedVegetableOil100                       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "hydrotreated_vegetable_oil_100"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBioCompressedNaturalGas                           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "bio_compressed_natural_gas"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMiscellaneousOtherFuel                            CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType = "miscellaneous_other_fuel"
)

func (r CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegular, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus2, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper2, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularEthanol5BlendNonUs, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusEthanol5BlendNonUs, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperEthanol5BlendNonUs, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeEthanol7_7Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeGreenGasolineRegular, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeGreenGasolineMidOrPlus, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeGreenGasolinePremiumOrSuper, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularDiesel2, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumDiesel2, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularDiesel1, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeCompressedNaturalGas, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeLiquidPropaneGas, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeLiquidNaturalGas, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeE85, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularReformulated, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusReformulated, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperReformulated, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus2Reformulated, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper2Reformulated, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDieselOffRoad1_2NonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDieselOffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlendOffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRacingFuel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlus2Ethanol10Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper2Ethanol10Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusEthanol2_15Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperEthanol2_15Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularEthanol10Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusEthanol10Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperEthanol10Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB2DieselBlend2Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB5DieselBlend5Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB10DieselBlend10Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB11DieselBlend11Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB15DieselBlend15Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB20DieselBlend20Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB100DieselBlend100Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB1DieselBlend1Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAdditizedDiesel2, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAdditizedDiesel3, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB7DieselBlend7BiodieselNonUs, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselR95OrGreater, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselBiodiesel6To20, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDieselExhaustFluidPump, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumDiesel1, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRegularEthanol15Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMidOrPlusEthanol15Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumOrSuperEthanol15Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumDieselBlendLessThan20Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB75DieselBlend75Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeB99DieselBlend99Biodiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeReservedForPreauthorizationUseOnly, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeUndefinedFuelReservedForProprietaryUse, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMiscellaneousFuel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeJetFuel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuelRegular, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuelPremium, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuelJp8, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuel4, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationFuel5, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiojetDiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAviationBiofuelGasoline, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMiscellaneousAviationFuel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel1, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel2, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel3, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel4, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineFuel5, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineOther, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMarineDiesel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMiscellaneousMarineFuel, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeKeroseneLowSulfur, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeWhiteGas, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeHeatingOil, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOtherFuelNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeKeroseneUltraLowSulfur, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeKeroseneLowSulfurNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeKeroseneUltraLowSulfurNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel1_110Volt, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel2_240Volt, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel3_480Volt, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend2OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend5OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend10OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend11OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend15OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend20OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDiesel1OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDiesel2OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDiesel1PremiumOffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeDiesel2PremiumOffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeAdditiveDosage, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeEthanolBlendsE16ToE84, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeLowOctaneUnleaded, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBlendedDiesel1And2, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadRegularNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadMidOrPlusNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadPremiumOrSuperNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadMidOrPlus2NonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRecreationalFuel90Octane, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeHydrogenH35, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeHydrogenH70, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend1OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend75OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend99OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBiodieselBlend100OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel4_800Volt, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeElectricVehicleChargingLevel5Megawatt, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeHydrotreatedVegetableOil100, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeBioCompressedNaturalGas, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelTypeMiscellaneousOtherFuel:
		return true
	}
	return false
}

// The unit of measure for the fuel quantity.
type CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure string

const (
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureLiter           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure = "liter"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureUsGallon        CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure = "us_gallon"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureImperialGallon  CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure = "imperial_gallon"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureKilogram        CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure = "kilogram"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasurePound           CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure = "pound"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureChargingMinutes CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure = "charging_minutes"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureKilowattHour    CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure = "kilowatt_hour"
)

func (r CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasure) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureLiter, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureUsGallon, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureImperialGallon, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureKilogram, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasurePound, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureChargingMinutes, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetFuelUnitOfMeasureKilowattHour:
		return true
	}
	return false
}

// The type of fleet purchase.
type CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseType string

const (
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseTypeFuelPurchase                      CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseType = "fuel_purchase"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseTypeNonFuelPurchase                   CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseType = "non_fuel_purchase"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseTypeFuelAndNonFuelPurchase            CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseType = "fuel_and_non_fuel_purchase"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseType = "fuel_purchase_with_multiple_fuel_types"
)

func (r CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseTypeFuelPurchase, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseTypeNonFuelPurchase, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseTypeFuelAndNonFuelPurchase, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes:
		return true
	}
	return false
}

// The type of service provided.
type CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceType string

const (
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceTypeFullService       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceType = "full_service"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceTypeSelfService       CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceType = "self_service"
	CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceTypeHighSpeedDispense CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceType = "high_speed_dispense"
)

func (r CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceTypeFullService, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceTypeSelfService, CardPaymentElementsCardFuelConfirmationNetworkDetailsVisaFleetServiceTypeHighSpeedDispense:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type CardPaymentElementsCardFuelConfirmationNetworkIdentifiers struct {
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
	TransactionID string                                                        `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardFuelConfirmationNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardFuelConfirmationNetworkIdentifiersJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardFuelConfirmationNetworkIdentifiers]
type cardPaymentElementsCardFuelConfirmationNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardFuelConfirmationNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFuelConfirmationNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

type CardPaymentElementsCardFuelConfirmationSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                               `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardFuelConfirmationSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardFuelConfirmationSchemeFeeJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardFuelConfirmationSchemeFee]
type cardPaymentElementsCardFuelConfirmationSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardFuelConfirmationSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardFuelConfirmationSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency string

const (
	CardPaymentElementsCardFuelConfirmationSchemeFeesCurrencyUsd CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType string

const (
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_fuel_confirmation`.
type CardPaymentElementsCardFuelConfirmationType string

const (
	CardPaymentElementsCardFuelConfirmationTypeCardFuelConfirmation CardPaymentElementsCardFuelConfirmationType = "card_fuel_confirmation"
)

func (r CardPaymentElementsCardFuelConfirmationType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationTypeCardFuelConfirmation:
		return true
	}
	return false
}

// A Card Increment object. This field will be present in the JSON response if and
// only if `category` is equal to `card_increment`. Card Increments increase the
// pending amount of an authorized transaction.
type CardPaymentElementsCardIncrement struct {
	// The Card Increment identifier.
	ID string `json:"id" api:"required"`
	// Whether this authorization was approved by Increase, the card network through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardIncrementActioner `json:"actioner" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardIncrementAdditionalAmounts `json:"additional_amounts" api:"required"`
	// The amount of this increment in the minor unit of the transaction's currency.
	// For dollars, for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The identifier for the Card Authorization this increments.
	CardAuthorizationID string `json:"card_authorization_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the increment's
	// currency.
	Currency CardPaymentElementsCardIncrementCurrency `json:"currency" api:"required"`
	// The card network used to process this card authorization.
	Network CardPaymentElementsCardIncrementNetwork `json:"network" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardIncrementNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// The identifier of the Pending Transaction associated with this Card Increment.
	PendingTransactionID string `json:"pending_transaction_id" api:"required,nullable"`
	// The amount of this increment in the minor unit of the transaction's presentment
	// currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// incremental authorization.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The scheme fees associated with this card increment.
	SchemeFees []CardPaymentElementsCardIncrementSchemeFee `json:"scheme_fees" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_increment`.
	Type CardPaymentElementsCardIncrementType `json:"type" api:"required"`
	// The updated authorization amount after this increment, in the minor unit of the
	// transaction's currency. For dollars, for example, this is cents.
	UpdatedAuthorizationAmount int64                                `json:"updated_authorization_amount" api:"required"`
	ExtraFields                map[string]interface{}               `json:"-" api:"extrafields"`
	JSON                       cardPaymentElementsCardIncrementJSON `json:"-"`
}

// cardPaymentElementsCardIncrementJSON contains the JSON metadata for the struct
// [CardPaymentElementsCardIncrement]
type cardPaymentElementsCardIncrementJSON struct {
	ID                         apijson.Field
	Actioner                   apijson.Field
	AdditionalAmounts          apijson.Field
	Amount                     apijson.Field
	CardAuthorizationID        apijson.Field
	Currency                   apijson.Field
	Network                    apijson.Field
	NetworkIdentifiers         apijson.Field
	NetworkRiskScore           apijson.Field
	PendingTransactionID       apijson.Field
	PresentmentAmount          apijson.Field
	PresentmentCurrency        apijson.Field
	RealTimeDecisionID         apijson.Field
	SchemeFees                 apijson.Field
	Type                       apijson.Field
	UpdatedAuthorizationAmount apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementJSON) RawJSON() string {
	return r.raw
}

// Whether this authorization was approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardIncrementActioner string

const (
	CardPaymentElementsCardIncrementActionerUser     CardPaymentElementsCardIncrementActioner = "user"
	CardPaymentElementsCardIncrementActionerIncrease CardPaymentElementsCardIncrementActioner = "increase"
	CardPaymentElementsCardIncrementActionerNetwork  CardPaymentElementsCardIncrementActioner = "network"
)

func (r CardPaymentElementsCardIncrementActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementActionerUser, CardPaymentElementsCardIncrementActionerIncrease, CardPaymentElementsCardIncrementActionerNetwork:
		return true
	}
	return false
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type CardPaymentElementsCardIncrementAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic CardPaymentElementsCardIncrementAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental CardPaymentElementsCardIncrementAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original CardPaymentElementsCardIncrementAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription CardPaymentElementsCardIncrementAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge CardPaymentElementsCardIncrementAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative CardPaymentElementsCardIncrementAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare CardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit CardPaymentElementsCardIncrementAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown CardPaymentElementsCardIncrementAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision CardPaymentElementsCardIncrementAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   cardPaymentElementsCardIncrementAdditionalAmountsJSON   `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardIncrementAdditionalAmounts]
type cardPaymentElementsCardIncrementAdditionalAmountsJSON struct {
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

func (r *CardPaymentElementsCardIncrementAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type CardPaymentElementsCardIncrementAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                      `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsClinicJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsClinicJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsClinic]
type cardPaymentElementsCardIncrementAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type CardPaymentElementsCardIncrementAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                      `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsDentalJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsDentalJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsDental]
type cardPaymentElementsCardIncrementAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type CardPaymentElementsCardIncrementAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsOriginalJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsOriginalJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsOriginal]
type cardPaymentElementsCardIncrementAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardIncrementAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                            `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsPrescriptionJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsPrescriptionJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsPrescription]
type cardPaymentElementsCardIncrementAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type CardPaymentElementsCardIncrementAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                         `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsSurchargeJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsSurchargeJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsSurcharge]
type cardPaymentElementsCardIncrementAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardIncrementAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                               `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsTotalCumulativeJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsTotalCumulative]
type cardPaymentElementsCardIncrementAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type CardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                               `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcareJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcare]
type cardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type CardPaymentElementsCardIncrementAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsTransitJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsTransitJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsTransit]
type cardPaymentElementsCardIncrementAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type CardPaymentElementsCardIncrementAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsUnknownJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsUnknownJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsUnknown]
type cardPaymentElementsCardIncrementAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type CardPaymentElementsCardIncrementAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                      `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardIncrementAdditionalAmountsVisionJSON `json:"-"`
}

// cardPaymentElementsCardIncrementAdditionalAmountsVisionJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardIncrementAdditionalAmountsVision]
type cardPaymentElementsCardIncrementAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the increment's
// currency.
type CardPaymentElementsCardIncrementCurrency string

const (
	CardPaymentElementsCardIncrementCurrencyUsd CardPaymentElementsCardIncrementCurrency = "USD"
)

func (r CardPaymentElementsCardIncrementCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementCurrencyUsd:
		return true
	}
	return false
}

// The card network used to process this card authorization.
type CardPaymentElementsCardIncrementNetwork string

const (
	CardPaymentElementsCardIncrementNetworkVisa  CardPaymentElementsCardIncrementNetwork = "visa"
	CardPaymentElementsCardIncrementNetworkPulse CardPaymentElementsCardIncrementNetwork = "pulse"
)

func (r CardPaymentElementsCardIncrementNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementNetworkVisa, CardPaymentElementsCardIncrementNetworkPulse:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type CardPaymentElementsCardIncrementNetworkIdentifiers struct {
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
	TransactionID string                                                 `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardIncrementNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardIncrementNetworkIdentifiersJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardIncrementNetworkIdentifiers]
type cardPaymentElementsCardIncrementNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

type CardPaymentElementsCardIncrementSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardIncrementSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardIncrementSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                        `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardIncrementSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardIncrementSchemeFeeJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardIncrementSchemeFee]
type cardPaymentElementsCardIncrementSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardIncrementSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardIncrementSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardIncrementSchemeFeesCurrency string

const (
	CardPaymentElementsCardIncrementSchemeFeesCurrencyUsd CardPaymentElementsCardIncrementSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardIncrementSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardIncrementSchemeFeesFeeType string

const (
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardIncrementSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardIncrementSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardIncrementSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardIncrementSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardIncrementSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardIncrementSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_increment`.
type CardPaymentElementsCardIncrementType string

const (
	CardPaymentElementsCardIncrementTypeCardIncrement CardPaymentElementsCardIncrementType = "card_increment"
)

func (r CardPaymentElementsCardIncrementType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementTypeCardIncrement:
		return true
	}
	return false
}

// A Card Refund object. This field will be present in the JSON response if and
// only if `category` is equal to `card_refund`. Card Refunds move money back to
// the cardholder. While they are usually connected to a Card Settlement, an
// acquirer can also refund money directly to a card without relation to a
// transaction.
type CardPaymentElementsCardRefund struct {
	// The Card Refund identifier.
	ID string `json:"id" api:"required"`
	// The amount in the minor unit of the transaction's settlement currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// Cashback debited for this transaction, if eligible. Cashback is paid out in
	// aggregate, monthly.
	Cashback CardPaymentElementsCardRefundCashback `json:"cashback" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's settlement currency.
	Currency CardPaymentElementsCardRefundCurrency `json:"currency" api:"required"`
	// Interchange assessed as a part of this transaction.
	Interchange CardPaymentElementsCardRefundInterchange `json:"interchange" api:"required,nullable"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id" api:"required"`
	// The 4-digit MCC describing the merchant's business.
	MerchantCategoryCode string `json:"merchant_category_code" api:"required"`
	// The city the merchant resides in.
	MerchantCity string `json:"merchant_city" api:"required"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country" api:"required"`
	// The name of the merchant.
	MerchantName string `json:"merchant_name" api:"required"`
	// The merchant's postal code. For US merchants this is always a 5-digit ZIP code.
	MerchantPostalCode string `json:"merchant_postal_code" api:"required,nullable"`
	// The state the merchant resides in.
	MerchantState string `json:"merchant_state" api:"required,nullable"`
	// The card network on which this transaction was processed.
	Network CardPaymentElementsCardRefundNetwork `json:"network" api:"required"`
	// Network-specific identifiers for this refund.
	NetworkIdentifiers CardPaymentElementsCardRefundNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// Additional details about the card purchase, such as tax and industry-specific
	// fields.
	PurchaseDetails CardPaymentElementsCardRefundPurchaseDetails `json:"purchase_details" api:"required,nullable"`
	// The scheme fees associated with this card refund.
	SchemeFees []CardPaymentElementsCardRefundSchemeFee `json:"scheme_fees" api:"required"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_refund`.
	Type        CardPaymentElementsCardRefundType `json:"type" api:"required"`
	ExtraFields map[string]interface{}            `json:"-" api:"extrafields"`
	JSON        cardPaymentElementsCardRefundJSON `json:"-"`
}

// cardPaymentElementsCardRefundJSON contains the JSON metadata for the struct
// [CardPaymentElementsCardRefund]
type cardPaymentElementsCardRefundJSON struct {
	ID                   apijson.Field
	Amount               apijson.Field
	CardPaymentID        apijson.Field
	Cashback             apijson.Field
	Currency             apijson.Field
	Interchange          apijson.Field
	MerchantAcceptorID   apijson.Field
	MerchantCategoryCode apijson.Field
	MerchantCity         apijson.Field
	MerchantCountry      apijson.Field
	MerchantName         apijson.Field
	MerchantPostalCode   apijson.Field
	MerchantState        apijson.Field
	Network              apijson.Field
	NetworkIdentifiers   apijson.Field
	PresentmentAmount    apijson.Field
	PresentmentCurrency  apijson.Field
	PurchaseDetails      apijson.Field
	SchemeFees           apijson.Field
	TransactionID        apijson.Field
	Type                 apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefund) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundJSON) RawJSON() string {
	return r.raw
}

// Cashback debited for this transaction, if eligible. Cashback is paid out in
// aggregate, monthly.
type CardPaymentElementsCardRefundCashback struct {
	// The cashback amount given as a string containing a decimal number. The amount is
	// a positive number if it will be credited to you (e.g., settlements) and a
	// negative number if it will be debited (e.g., refunds).
	Amount string `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
	Currency CardPaymentElementsCardRefundCashbackCurrency `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardRefundCashbackJSON     `json:"-"`
}

// cardPaymentElementsCardRefundCashbackJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardRefundCashback]
type cardPaymentElementsCardRefundCashbackJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundCashback) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundCashbackJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
type CardPaymentElementsCardRefundCashbackCurrency string

const (
	CardPaymentElementsCardRefundCashbackCurrencyUsd CardPaymentElementsCardRefundCashbackCurrency = "USD"
)

func (r CardPaymentElementsCardRefundCashbackCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundCashbackCurrencyUsd:
		return true
	}
	return false
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's settlement currency.
type CardPaymentElementsCardRefundCurrency string

const (
	CardPaymentElementsCardRefundCurrencyUsd CardPaymentElementsCardRefundCurrency = "USD"
)

func (r CardPaymentElementsCardRefundCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundCurrencyUsd:
		return true
	}
	return false
}

// Interchange assessed as a part of this transaction.
type CardPaymentElementsCardRefundInterchange struct {
	// An adjustment the card network made to the interchange after this transaction
	// cleared, if any.
	Adjustment CardPaymentElementsCardRefundInterchangeAdjustment `json:"adjustment" api:"required,nullable"`
	// The interchange amount given as a string containing a decimal number in major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase (e.g., settlements) and a negative number if it is debited
	// (e.g., refunds).
	Amount string `json:"amount" api:"required"`
	// The card network specific interchange code.
	Code string `json:"code" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
	// reimbursement.
	Currency CardPaymentElementsCardRefundInterchangeCurrency `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardRefundInterchangeJSON     `json:"-"`
}

// cardPaymentElementsCardRefundInterchangeJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardRefundInterchange]
type cardPaymentElementsCardRefundInterchangeJSON struct {
	Adjustment  apijson.Field
	Amount      apijson.Field
	Code        apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundInterchange) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundInterchangeJSON) RawJSON() string {
	return r.raw
}

// An adjustment the card network made to the interchange after this transaction
// cleared, if any.
type CardPaymentElementsCardRefundInterchangeAdjustment struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the interchange was adjusted.
	AdjustedAt time.Time `json:"adjusted_at" api:"required" format:"date-time"`
	// The adjustment amount given as a string containing a decimal number in major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase and a negative number if it is debited.
	Amount string `json:"amount" api:"required"`
	// The card network specific interchange code that applies after the adjustment.
	Code string                                                 `json:"code" api:"required"`
	JSON cardPaymentElementsCardRefundInterchangeAdjustmentJSON `json:"-"`
}

// cardPaymentElementsCardRefundInterchangeAdjustmentJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardRefundInterchangeAdjustment]
type cardPaymentElementsCardRefundInterchangeAdjustmentJSON struct {
	AdjustedAt  apijson.Field
	Amount      apijson.Field
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundInterchangeAdjustment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundInterchangeAdjustmentJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
// reimbursement.
type CardPaymentElementsCardRefundInterchangeCurrency string

const (
	CardPaymentElementsCardRefundInterchangeCurrencyUsd CardPaymentElementsCardRefundInterchangeCurrency = "USD"
)

func (r CardPaymentElementsCardRefundInterchangeCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundInterchangeCurrencyUsd:
		return true
	}
	return false
}

// The card network on which this transaction was processed.
type CardPaymentElementsCardRefundNetwork string

const (
	CardPaymentElementsCardRefundNetworkVisa  CardPaymentElementsCardRefundNetwork = "visa"
	CardPaymentElementsCardRefundNetworkPulse CardPaymentElementsCardRefundNetwork = "pulse"
)

func (r CardPaymentElementsCardRefundNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundNetworkVisa, CardPaymentElementsCardRefundNetworkPulse:
		return true
	}
	return false
}

// Network-specific identifiers for this refund.
type CardPaymentElementsCardRefundNetworkIdentifiers struct {
	// A network assigned business ID that identifies the acquirer that processed this
	// transaction.
	AcquirerBusinessID string `json:"acquirer_business_id" api:"required"`
	// A globally unique identifier for this settlement.
	AcquirerReferenceNumber string `json:"acquirer_reference_number" api:"required"`
	// The randomly generated 6-character Authorization Identification Response code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse string `json:"authorization_identification_response" api:"required,nullable"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID string                                              `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardRefundNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardRefundNetworkIdentifiersJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardRefundNetworkIdentifiers]
type cardPaymentElementsCardRefundNetworkIdentifiersJSON struct {
	AcquirerBusinessID                  apijson.Field
	AcquirerReferenceNumber             apijson.Field
	AuthorizationIdentificationResponse apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// Additional details about the card purchase, such as tax and industry-specific
// fields.
type CardPaymentElementsCardRefundPurchaseDetails struct {
	// Fields specific to car rentals.
	CarRental CardPaymentElementsCardRefundPurchaseDetailsCarRental `json:"car_rental" api:"required,nullable"`
	// An identifier from the merchant for the customer or consumer.
	CustomerReferenceIdentifier string `json:"customer_reference_identifier" api:"required,nullable"`
	// Fields specific to fleet purchases.
	Fleet CardPaymentElementsCardRefundPurchaseDetailsFleet `json:"fleet" api:"required,nullable"`
	// The state or provincial tax amount in minor units.
	LocalTaxAmount int64 `json:"local_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local tax
	// assessed.
	LocalTaxCurrency string `json:"local_tax_currency" api:"required,nullable"`
	// Fields specific to lodging.
	Lodging CardPaymentElementsCardRefundPurchaseDetailsLodging `json:"lodging" api:"required,nullable"`
	// The national tax amount in minor units.
	NationalTaxAmount int64 `json:"national_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local tax
	// assessed.
	NationalTaxCurrency string `json:"national_tax_currency" api:"required,nullable"`
	// An identifier from the merchant for the purchase to the issuer and cardholder.
	PurchaseIdentifier string `json:"purchase_identifier" api:"required,nullable"`
	// The format of the purchase identifier.
	PurchaseIdentifierFormat CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat `json:"purchase_identifier_format" api:"required,nullable"`
	// Fields specific to travel.
	Travel CardPaymentElementsCardRefundPurchaseDetailsTravel `json:"travel" api:"required,nullable"`
	JSON   cardPaymentElementsCardRefundPurchaseDetailsJSON   `json:"-"`
}

// cardPaymentElementsCardRefundPurchaseDetailsJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardRefundPurchaseDetails]
type cardPaymentElementsCardRefundPurchaseDetailsJSON struct {
	CarRental                   apijson.Field
	CustomerReferenceIdentifier apijson.Field
	Fleet                       apijson.Field
	LocalTaxAmount              apijson.Field
	LocalTaxCurrency            apijson.Field
	Lodging                     apijson.Field
	NationalTaxAmount           apijson.Field
	NationalTaxCurrency         apijson.Field
	PurchaseIdentifier          apijson.Field
	PurchaseIdentifierFormat    apijson.Field
	Travel                      apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundPurchaseDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundPurchaseDetailsJSON) RawJSON() string {
	return r.raw
}

// Fields specific to car rentals.
type CardPaymentElementsCardRefundPurchaseDetailsCarRental struct {
	// Code indicating the vehicle's class.
	CarClassCode string `json:"car_class_code" api:"required,nullable"`
	// Date the customer picked up the car or, in the case of a no-show or pre-pay
	// transaction, the scheduled pick up date.
	CheckoutDate time.Time `json:"checkout_date" api:"required,nullable" format:"date"`
	// Daily rate being charged for the vehicle.
	DailyRentalRateAmount int64 `json:"daily_rental_rate_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily rental
	// rate.
	DailyRentalRateCurrency string `json:"daily_rental_rate_currency" api:"required,nullable"`
	// Number of days the vehicle was rented.
	DaysRented int64 `json:"days_rented" api:"required,nullable"`
	// Additional charges (gas, late fee, etc.) being billed.
	ExtraCharges CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges `json:"extra_charges" api:"required,nullable"`
	// Fuel charges for the vehicle.
	FuelChargesAmount int64 `json:"fuel_charges_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel charges
	// assessed.
	FuelChargesCurrency string `json:"fuel_charges_currency" api:"required,nullable"`
	// Any insurance being charged for the vehicle.
	InsuranceChargesAmount int64 `json:"insurance_charges_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the insurance
	// charges assessed.
	InsuranceChargesCurrency string `json:"insurance_charges_currency" api:"required,nullable"`
	// An indicator that the cardholder is being billed for a reserved vehicle that was
	// not actually rented (that is, a "no-show" charge).
	NoShowIndicator CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator `json:"no_show_indicator" api:"required,nullable"`
	// Charges for returning the vehicle at a different location than where it was
	// picked up.
	OneWayDropOffChargesAmount int64 `json:"one_way_drop_off_charges_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the one-way
	// drop-off charges assessed.
	OneWayDropOffChargesCurrency string `json:"one_way_drop_off_charges_currency" api:"required,nullable"`
	// Name of the person renting the vehicle.
	RenterName string `json:"renter_name" api:"required,nullable"`
	// Weekly rate being charged for the vehicle.
	WeeklyRentalRateAmount int64 `json:"weekly_rental_rate_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the weekly
	// rental rate.
	WeeklyRentalRateCurrency string                                                    `json:"weekly_rental_rate_currency" api:"required,nullable"`
	JSON                     cardPaymentElementsCardRefundPurchaseDetailsCarRentalJSON `json:"-"`
}

// cardPaymentElementsCardRefundPurchaseDetailsCarRentalJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardRefundPurchaseDetailsCarRental]
type cardPaymentElementsCardRefundPurchaseDetailsCarRentalJSON struct {
	CarClassCode                 apijson.Field
	CheckoutDate                 apijson.Field
	DailyRentalRateAmount        apijson.Field
	DailyRentalRateCurrency      apijson.Field
	DaysRented                   apijson.Field
	ExtraCharges                 apijson.Field
	FuelChargesAmount            apijson.Field
	FuelChargesCurrency          apijson.Field
	InsuranceChargesAmount       apijson.Field
	InsuranceChargesCurrency     apijson.Field
	NoShowIndicator              apijson.Field
	OneWayDropOffChargesAmount   apijson.Field
	OneWayDropOffChargesCurrency apijson.Field
	RenterName                   apijson.Field
	WeeklyRentalRateAmount       apijson.Field
	WeeklyRentalRateCurrency     apijson.Field
	raw                          string
	ExtraFields                  map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundPurchaseDetailsCarRental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundPurchaseDetailsCarRentalJSON) RawJSON() string {
	return r.raw
}

// Additional charges (gas, late fee, etc.) being billed.
type CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges string

const (
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesNoExtraCharge    CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "no_extra_charge"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesGas              CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "gas"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesExtraMileage     CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "extra_mileage"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesLateReturn       CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "late_return"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesOneWayServiceFee CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "one_way_service_fee"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesParkingViolation CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "parking_violation"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesNoExtraCharge, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesGas, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesExtraMileage, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesLateReturn, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesOneWayServiceFee, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesParkingViolation:
		return true
	}
	return false
}

// An indicator that the cardholder is being billed for a reserved vehicle that was
// not actually rented (that is, a "no-show" charge).
type CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicatorNotApplicable               CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator = "not_applicable"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator = "no_show_for_specialized_vehicle"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicatorNotApplicable, CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle:
		return true
	}
	return false
}

// Fields specific to fleet purchases.
type CardPaymentElementsCardRefundPurchaseDetailsFleet struct {
	// The fleet employee number.
	EmployeeNumber string `json:"employee_number" api:"required,nullable"`
	// The quantity of fuel purchased, given as a string containing a decimal number in
	// the indicated unit of measure.
	FuelQuantity string `json:"fuel_quantity" api:"required,nullable"`
	// The type of fuel purchased.
	FuelType CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType `json:"fuel_type" api:"required,nullable"`
	// The cost per unit of fuel in minor units.
	FuelUnitCostAmount int64 `json:"fuel_unit_cost_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel unit
	// cost.
	FuelUnitCostCurrency string `json:"fuel_unit_cost_currency" api:"required,nullable"`
	// The unit of measure for the fuel quantity.
	FuelUnitOfMeasure CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure `json:"fuel_unit_of_measure" api:"required,nullable"`
	// The gross fuel price in minor units.
	GrossFuelPriceAmount int64 `json:"gross_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the gross fuel
	// price.
	GrossFuelPriceCurrency string `json:"gross_fuel_price_currency" api:"required,nullable"`
	// The gross non-fuel price in minor units.
	GrossNonFuelPriceAmount int64 `json:"gross_non_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the gross
	// non-fuel price.
	GrossNonFuelPriceCurrency string `json:"gross_non_fuel_price_currency" api:"required,nullable"`
	// The net fuel price in minor units.
	NetFuelPriceAmount int64 `json:"net_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the net fuel
	// price.
	NetFuelPriceCurrency string `json:"net_fuel_price_currency" api:"required,nullable"`
	// The net non-fuel price in minor units.
	NetNonFuelPriceAmount int64 `json:"net_non_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the net non-fuel
	// price.
	NetNonFuelPriceCurrency string `json:"net_non_fuel_price_currency" api:"required,nullable"`
	// The non-fuel products and services purchased, as reported by the merchant.
	NonFuelProductCodes []CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode `json:"non_fuel_product_codes" api:"required,nullable"`
	// The odometer reading reported by the merchant.
	OdometerReading int64 `json:"odometer_reading" api:"required,nullable"`
	// The type of fleet purchase.
	PurchaseType CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseType `json:"purchase_type" api:"required,nullable"`
	// The type of service provided.
	ServiceType CardPaymentElementsCardRefundPurchaseDetailsFleetServiceType `json:"service_type" api:"required,nullable"`
	// The fleet trailer number.
	TrailerNumber string                                                `json:"trailer_number" api:"required,nullable"`
	JSON          cardPaymentElementsCardRefundPurchaseDetailsFleetJSON `json:"-"`
}

// cardPaymentElementsCardRefundPurchaseDetailsFleetJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardRefundPurchaseDetailsFleet]
type cardPaymentElementsCardRefundPurchaseDetailsFleetJSON struct {
	EmployeeNumber            apijson.Field
	FuelQuantity              apijson.Field
	FuelType                  apijson.Field
	FuelUnitCostAmount        apijson.Field
	FuelUnitCostCurrency      apijson.Field
	FuelUnitOfMeasure         apijson.Field
	GrossFuelPriceAmount      apijson.Field
	GrossFuelPriceCurrency    apijson.Field
	GrossNonFuelPriceAmount   apijson.Field
	GrossNonFuelPriceCurrency apijson.Field
	NetFuelPriceAmount        apijson.Field
	NetFuelPriceCurrency      apijson.Field
	NetNonFuelPriceAmount     apijson.Field
	NetNonFuelPriceCurrency   apijson.Field
	NonFuelProductCodes       apijson.Field
	OdometerReading           apijson.Field
	PurchaseType              apijson.Field
	ServiceType               apijson.Field
	TrailerNumber             apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundPurchaseDetailsFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundPurchaseDetailsFleetJSON) RawJSON() string {
	return r.raw
}

// The type of fuel purchased.
type CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType string

const (
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegular                                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "regular"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus                                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper                                    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2                                        CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_2"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2                                   CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_2"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol5BlendNonUs                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "regular_ethanol_5_blend_non_us"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol5BlendNonUs                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_5_blend_non_us"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol5BlendNonUs                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_5_blend_non_us"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeEthanol7_7Blend                                   CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "ethanol_7_7_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs                      CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_2_ethanol_5_blend_non_us"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeGreenGasolineRegular                              CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "green_gasoline_regular"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeGreenGasolineMidOrPlus                            CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "green_gasoline_mid_or_plus"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeGreenGasolinePremiumOrSuper                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "green_gasoline_premium_or_super"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularDiesel2                                    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "regular_diesel_2"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumDiesel2                                    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_diesel_2"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularDiesel1                                    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "regular_diesel_1"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeCompressedNaturalGas                              CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "compressed_natural_gas"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeLiquidPropaneGas                                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "liquid_propane_gas"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeLiquidNaturalGas                                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "liquid_natural_gas"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeE85                                               CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "e85"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularReformulated                               CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "regular_reformulated"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusReformulated                             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_reformulated"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperReformulated                        CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_reformulated"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Reformulated                            CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_2_reformulated"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Reformulated                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_2_reformulated"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDieselOffRoad1_2NonTaxable                        CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "diesel_off_road_1_2_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDieselOffRoadNonTaxable                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "diesel_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlendOffRoadNonTaxable                   CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRacingFuel                                        CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "racing_fuel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol10Blend                          CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_2_ethanol_10_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol10Blend                     CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_2_ethanol_10_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol2_15Blend                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_2_15_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol2_15Blend                    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_2_15_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_2_ethanol_5_blend_non_us"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol10Blend                             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "regular_ethanol_10_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol10Blend                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_10_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol10Blend                      CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_10_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB2DieselBlend2Biodiesel                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b2_diesel_blend_2_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB5DieselBlend5Biodiesel                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b5_diesel_blend_5_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB10DieselBlend10Biodiesel                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b10_diesel_blend_10_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB11DieselBlend11Biodiesel                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b11_diesel_blend_11_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB15DieselBlend15Biodiesel                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b15_diesel_blend_15_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB20DieselBlend20Biodiesel                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b20_diesel_blend_20_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB100DieselBlend100Biodiesel                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b100_diesel_blend_100_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB1DieselBlend1Biodiesel                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b1_diesel_blend_1_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAdditizedDiesel2                                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "additized_diesel_2"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAdditizedDiesel3                                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "additized_diesel_3"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB7DieselBlend7BiodieselNonUs                      CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b7_diesel_blend_7_biodiesel_non_us"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs               CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b7_premium_diesel_blend_7_biodiesel_non_us"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreater                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_r95_or_greater"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20                     CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_biodiesel_6_to_20"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDieselExhaustFluidPump                            CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "diesel_exhaust_fluid_pump"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumDiesel1                                    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_diesel_1"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol15Blend                             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "regular_ethanol_15_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol15Blend                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_15_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol15Blend                      CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_15_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumDieselBlendLessThan20Biodiesel             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_diesel_blend_less_than_20_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel               CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "premium_diesel_blend_20_or_more_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB75DieselBlend75Biodiesel                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b75_diesel_blend_75_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB99DieselBlend99Biodiesel                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "b99_diesel_blend_99_biodiesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeReservedForPreauthorizationUseOnly                CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "reserved_for_preauthorization_use_only"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeUndefinedFuelReservedForProprietaryUse            CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "undefined_fuel_reserved_for_proprietary_use"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousFuel                                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "miscellaneous_fuel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeJetFuel                                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "jet_fuel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuelRegular                               CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_regular"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuelPremium                               CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_premium"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuelJp8                                   CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_jp8"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuel4                                     CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_4"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuel5                                     CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_5"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiojetDiesel                                      CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biojet_diesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationBiofuelGasoline                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "aviation_biofuel_gasoline"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "undefined_aviation_fuel_reserved_for_proprietary_use"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousAviationFuel                         CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "miscellaneous_aviation_fuel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel1                                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_1"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel2                                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_2"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel3                                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_3"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel4                                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_4"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel5                                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_5"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineOther                                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "marine_other"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineDiesel                                      CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "marine_diesel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousMarineFuel                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "miscellaneous_marine_fuel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeKeroseneLowSulfur                                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "kerosene_low_sulfur"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeWhiteGas                                          CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "white_gas"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeHeatingOil                                        CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "heating_oil"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOtherFuelNonTaxable                               CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "other_fuel_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfur                            CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "kerosene_ultra_low_sulfur"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeKeroseneLowSulfurNonTaxable                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "kerosene_low_sulfur_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfurNonTaxable                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "kerosene_ultra_low_sulfur_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel1_110Volt             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_1_110_volt"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel2_240Volt             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_2_240_volt"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel3_480Volt             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_3_480_volt"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend2OffRoadNonTaxable                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_2_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend5OffRoadNonTaxable                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_5_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend10OffRoadNonTaxable                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_10_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend11OffRoadNonTaxable                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_11_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend15OffRoadNonTaxable                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_15_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend20OffRoadNonTaxable                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_20_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDiesel1OffRoadNonTaxable                          CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "diesel_1_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDiesel2OffRoadNonTaxable                          CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "diesel_2_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDiesel1PremiumOffRoadNonTaxable                   CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "diesel_1_premium_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDiesel2PremiumOffRoadNonTaxable                   CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "diesel_2_premium_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAdditiveDosage                                    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "additive_dosage"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeEthanolBlendsE16ToE84                             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "ethanol_blends_e16_to_e84"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeLowOctaneUnleaded                                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "low_octane_unleaded"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBlendedDiesel1And2                                CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "blended_diesel_1_and_2"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadRegularNonTaxable                          CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "off_road_regular_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadMidOrPlusNonTaxable                        CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "off_road_mid_or_plus_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuperNonTaxable                   CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "off_road_premium_or_super_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadMidOrPlus2NonTaxable                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "off_road_mid_or_plus_2_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "off_road_premium_or_super_2_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRecreationalFuel90Octane                          CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "recreational_fuel_90_octane"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeHydrogenH35                                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "hydrogen_h35"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeHydrogenH70                                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "hydrogen_h70"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable      CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_r95_or_greater_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend1OffRoadNonTaxable                  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_1_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend75OffRoadNonTaxable                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_75_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend99OffRoadNonTaxable                 CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_99_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend100OffRoadNonTaxable                CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_100_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_biodiesel_6_to_20_off_road_non_taxable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_r25_hydrotreated_vegetable_oil_25_blend"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel4_800Volt             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_4_800_volt"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel5Megawatt             CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_5_megawatt"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeHydrotreatedVegetableOil100                       CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "hydrotreated_vegetable_oil_100"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBioCompressedNaturalGas                           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "bio_compressed_natural_gas"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousOtherFuel                            CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType = "miscellaneous_other_fuel"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsFleetFuelType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegular, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol5BlendNonUs, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol5BlendNonUs, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol5BlendNonUs, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeEthanol7_7Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeGreenGasolineRegular, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeGreenGasolineMidOrPlus, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeGreenGasolinePremiumOrSuper, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularDiesel2, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumDiesel2, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularDiesel1, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeCompressedNaturalGas, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeLiquidPropaneGas, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeLiquidNaturalGas, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeE85, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularReformulated, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusReformulated, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperReformulated, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Reformulated, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Reformulated, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDieselOffRoad1_2NonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDieselOffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlendOffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRacingFuel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol10Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol10Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol2_15Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol2_15Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol10Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol10Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol10Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB2DieselBlend2Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB5DieselBlend5Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB10DieselBlend10Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB11DieselBlend11Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB15DieselBlend15Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB20DieselBlend20Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB100DieselBlend100Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB1DieselBlend1Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAdditizedDiesel2, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAdditizedDiesel3, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB7DieselBlend7BiodieselNonUs, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreater, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDieselExhaustFluidPump, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumDiesel1, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol15Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol15Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol15Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumDieselBlendLessThan20Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB75DieselBlend75Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeB99DieselBlend99Biodiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeReservedForPreauthorizationUseOnly, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeUndefinedFuelReservedForProprietaryUse, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousFuel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeJetFuel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuelRegular, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuelPremium, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuelJp8, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuel4, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationFuel5, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiojetDiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAviationBiofuelGasoline, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousAviationFuel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel1, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel2, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel3, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel4, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineFuel5, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineOther, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMarineDiesel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousMarineFuel, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeKeroseneLowSulfur, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeWhiteGas, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeHeatingOil, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOtherFuelNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfur, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeKeroseneLowSulfurNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfurNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel1_110Volt, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel2_240Volt, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel3_480Volt, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend2OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend5OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend10OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend11OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend15OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend20OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDiesel1OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDiesel2OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDiesel1PremiumOffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeDiesel2PremiumOffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeAdditiveDosage, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeEthanolBlendsE16ToE84, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeLowOctaneUnleaded, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBlendedDiesel1And2, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadRegularNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadMidOrPlusNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuperNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadMidOrPlus2NonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRecreationalFuel90Octane, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeHydrogenH35, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeHydrogenH70, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend1OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend75OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend99OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend100OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel4_800Volt, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel5Megawatt, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeHydrotreatedVegetableOil100, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeBioCompressedNaturalGas, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousOtherFuel:
		return true
	}
	return false
}

// The unit of measure for the fuel quantity.
type CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure string

const (
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureLiter           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "liter"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureUsGallon        CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "us_gallon"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureImperialGallon  CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "imperial_gallon"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureKilogram        CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "kilogram"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasurePound           CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "pound"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureChargingMinutes CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "charging_minutes"
	CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureKilowattHour    CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "kilowatt_hour"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasure) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureLiter, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureUsGallon, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureImperialGallon, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureKilogram, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasurePound, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureChargingMinutes, CardPaymentElementsCardRefundPurchaseDetailsFleetFuelUnitOfMeasureKilowattHour:
		return true
	}
	return false
}

type CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode string

const (
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMotorOil                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "motor_oil"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOilChange                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "oil_change"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeEngineService                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "engine_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTransmissionService                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "transmission_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBrakeService                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "brake_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRepairs                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "repairs"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTiresBatteriesAndAccessories                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "tires_batteries_and_accessories"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTires                                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "tires"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBatteries                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "batteries"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleAccessories                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_accessories"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleGlass                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_glass"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCarWash                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "car_wash"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDeIcing                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "de_icing"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "auxiliary_power_unit_or_aircraft_jump_seat"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeHangarFee                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "hangar_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLandingFee                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "landing_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRampFees                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "ramp_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCallOutFee                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "call_out_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftRental                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_rental"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeInstructionFee                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "instruction_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationProductsServices                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_aviation_products_services"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFlightPlanningFees                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "flight_planning_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWeatherFees                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "weather_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCharterFee                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "charter_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftGroundHauling                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_ground_hauling"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCommunicationFee                                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "communication_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftCleaning                                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_cleaning"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCargoHandling                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "cargo_handling"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftAccessories                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_accessories"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAvionics                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "avionics"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftMaintenance                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_maintenance"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftFuelAdditive                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_fuel_additive"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCatering                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "catering"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralHealthBeautyCare                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_health_beauty_care"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralGrocery                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_grocery"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSoda                                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "soda"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBeerAlcoholic                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "beer_alcoholic"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDairy                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_dairy"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneous                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSalesTax                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "sales_tax"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeStorage                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "storage"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftGroundPowerUnit                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_ground_power_unit"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftLabor                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_labor"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftWorkOrder                                              CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_work_order"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftService                                                CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTransportation                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "transportation"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFlightPlansWeatherBrief                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "flight_plans_weather_brief"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePilotSupplies                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "pilot_supplies"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftParkingFees                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_parking_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftTieDownFees                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_tie_down_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftSanitationFees                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_sanitation_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftParts                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_parts"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOxygen                                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "oxygen"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDeFuel                                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "de_fuel"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeReService                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "re_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeStaticDissipaterAdditive                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "static_dissipater_additive"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCorrosionInhibitor                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "corrosion_inhibitor"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAirportFees                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "airport_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOvertimeFees                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "overtime_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeItBladder                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "it_bladder"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGroundEquipmentServiceFees                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "ground_equipment_service_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSecureFees                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "secure_fees"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFlowFee                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "flow_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralAutomotiveMerchandise                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_automotive_merchandise"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOilFilter                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "oil_filter"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWorkOrder                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "work_order"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAntiFreeze                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "anti_freeze"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWasherFluid                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "washer_fluid"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBrakeFluid                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "brake_fluid"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFederalExciseTaxTires                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "federal_excise_tax_tires"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRotation                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "tire_rotation"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLube                                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lube"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeInspection                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "inspection"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLabor                                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "labor"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTowing                                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "towing"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRoadService                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "road_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleParts                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_parts"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePreventativeMaintenance                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "preventative_maintenance"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAirConditioningService                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "air_conditioning_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeExhaustService                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "exhaust_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBodyWork                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "body_work"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSyntheticOil                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "synthetic_oil"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLamps                                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lamps"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWipers                                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "wipers"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeHoses                                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "hoses"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "tire_related_wheel_balance_valve_stem"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeServicePackage                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "service_package"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleParking                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_parking"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTruckTankCleaning                                              CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "truck_tank_cleaning"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherLubricants                                                CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "other_lubricants"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_fuel_additives_treatment_injected"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleRental                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_rental"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAirFilter                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "air_filter"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehiclePreparation                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_preparation"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFuelSystem                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "fuel_system"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousVehicleProductsServices                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_vehicle_products_services"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDispensedBeverage                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_dispensed_beverage"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeHotDispensedBeverages                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "hot_dispensed_beverages"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeColdDispensedBeverages                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "cold_dispensed_beverages"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFrozenDispensedBeverages                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "frozen_dispensed_beverages"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherDispensedBeverages                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "other_dispensed_beverages"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralSnacks                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_snacks"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSaltySnacks                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "salty_snacks"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAlternativeSnacks                                              CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "alternative_snacks"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSweetSnacksPackaged                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "sweet_snacks_packaged"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralCandy                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_candy"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFluidMilkProducts                                              CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "fluid_milk_products"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedIceCreamNovelties                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_ice_cream_novelties"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherDairy                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "other_dairy"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesEdible                                                CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "groceries_edible"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesNonEdible                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "groceries_non_edible"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesPerishable                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "groceries_perishable"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBreadPackaged                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "bread_packaged"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFrozenFoods                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "frozen_foods"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralAlcohol                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_alcohol"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBeerNonAlcoholic                                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "beer_non_alcoholic"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWine                                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "wine"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLiquor                                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "liquor"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDeli                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_deli"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedSandwichesDeliProducts                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_sandwiches_deli_products"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePreparedFoods                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "prepared_foods"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDeliItems                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "deli_items"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralFoodservice                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_foodservice"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralLottery                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_lottery"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryInstant                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_instant"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryOnline                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_online"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryOther                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_other"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralMoneyOrder                                              CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_money_order"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderVendorPayment                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_vendor_payment"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderPayrollCheck                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_payroll_check"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderGiftCertificate                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_gift_certificate"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRefundCheck                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_refund_check"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderOfficialCheck                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_official_check"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRebateCheck                                          CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_rebate_check"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderDividendCheck                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_dividend_check"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderUtilityCheck                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_utility_check"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralStoreService                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_store_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeHomeDelivery                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "home_delivery"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePrepaidCardsPurchase                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "prepaid_cards_purchase"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePrepaidCardsActivationRecharge                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "prepaid_cards_activation_recharge"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMembershipLoyalty                                              CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "membership_loyalty"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPublications                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_publications"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePinActivatePrepaidCard                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "pin_activate_prepaid_card"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePinReturnPrepaidCard                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "pin_return_prepaid_card"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeEnableDeviceHandsetUnlock                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "enable_device_handset_unlock"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDisableDeviceHandsetLock                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "disable_device_handset_lock"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardActivate                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "third_party_prepaid_card_activate"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardReload                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "third_party_prepaid_card_reload"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardActivate                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "financial_prepaid_card_activate"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardReload                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "financial_prepaid_card_reload"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardActivate                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "proprietary_prepaid_card_activate"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardReload                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "proprietary_prepaid_card_reload"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeActivate                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_purpose_activate"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeReload                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_purpose_reload"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRealTimeRecharge                                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "real_time_recharge"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWirelessRealTimeRecharge                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "wireless_real_time_recharge"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSinglePayeeBillPay                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "single_payee_bill_pay"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMultiplePayeeBillPay                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "multiple_payee_bill_pay"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedDieselExhaustFluid                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_diesel_exhaust_fluid"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedB99                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_b99"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedB100                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_b100"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedAdditive                                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_additive"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedKerosene                                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_kerosene"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedPropane                                                CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_propane"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousPackagedFuels                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_packaged_fuels"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineService                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "marine_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineLabor                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "marine_labor"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineWorkOrder                                                CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "marine_work_order"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLaunchFee                                                      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "launch_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSlipRental                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "slip_rental"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousMarineProductsServices                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_marine_products_services"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeScales                                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "scales"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeShower                                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "shower"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRepair                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "tire_repair"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLodging                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lodging"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWashOut                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "wash_out"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTrailerWash                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "trailer_wash"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRecreationalVehicleDumpFee                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "recreational_vehicle_dump_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeElectricVehicleChargingFee                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "electric_vehicle_charging_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeElectricVehicleBatteryExchanges                                CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "electric_vehicle_battery_exchanges"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTollPayments                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "toll_payments"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSelfServiceCarWash                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "self_service_car_wash"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCarCareDetailing                                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "car_care_detailing"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCannabidiol                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "cannabidiol"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDiscount                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "discount"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCoupon                                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "coupon"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutInstant                                           CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_instant"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOnline                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_online"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOther                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_other"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSplitTender                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "split_tender"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTaxDiscountForgiven                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "tax_discount_forgiven"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLocalDiscount                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "local_discount"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "point_of_sale_loyalty_reserved_discount"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBottleDepositRefund                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "bottle_deposit_refund"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousNegativeAdministrative                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_negative_administrative"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTax                                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "tax"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCashBack                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "cash_back"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCashBackFee                                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "cash_back_fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFee                                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "fee"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationTax                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_aviation_tax"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "canadian_goods_and_services_tax_or_harmonized_sales_tax_or_value_added_tax"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax      CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "canadian_provincial_sales_tax_or_quebec_sales_tax_or_value_added_tax"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSwtRateCanadian                                                CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "swt_rate_canadian"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeJetFederalExciseTax                                            CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "jet_federal_excise_tax"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAviationGasolineFederalExciseTax                               CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "aviation_gasoline_federal_excise_tax"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCharity                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "charity"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGratuity                                                       CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "gratuity"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBottleDeposit                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "bottle_deposit"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAdministrative                                    CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_administrative"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralMerchandise                                             CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_merchandise"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralIce                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_ice"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralTobacco                                                 CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_tobacco"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCigarettes                                                     CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "cigarettes"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTobaccoOther                                                   CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "tobacco_other"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPackagedBeverage                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_packaged_beverage"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedBeveragesNonAlcoholic                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_beverages_non_alcoholic"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedJuice                                                  CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_juice"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherPackagedBeverages                                         CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "other_packaged_beverages"
	CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeUnknown                                                        CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode = "unknown"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMotorOil, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOilChange, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeEngineService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTransmissionService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBrakeService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRepairs, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTiresBatteriesAndAccessories, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTires, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBatteries, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleAccessories, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleGlass, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCarWash, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDeIcing, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeHangarFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLandingFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRampFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCallOutFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftRental, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeInstructionFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationProductsServices, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFlightPlanningFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWeatherFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCharterFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftGroundHauling, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCommunicationFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftCleaning, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCargoHandling, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftAccessories, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAvionics, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftMaintenance, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftFuelAdditive, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCatering, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralHealthBeautyCare, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralGrocery, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSoda, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBeerAlcoholic, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDairy, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneous, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSalesTax, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeStorage, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftGroundPowerUnit, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftLabor, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftWorkOrder, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTransportation, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFlightPlansWeatherBrief, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePilotSupplies, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftParkingFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftTieDownFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftSanitationFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftParts, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOxygen, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDeFuel, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeReService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeStaticDissipaterAdditive, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCorrosionInhibitor, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAirportFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOvertimeFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeItBladder, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGroundEquipmentServiceFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSecureFees, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFlowFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralAutomotiveMerchandise, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOilFilter, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWorkOrder, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAntiFreeze, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWasherFluid, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBrakeFluid, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFederalExciseTaxTires, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRotation, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLube, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeInspection, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLabor, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTowing, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRoadService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleParts, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePreventativeMaintenance, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAirConditioningService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeExhaustService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBodyWork, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSyntheticOil, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLamps, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWipers, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeHoses, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeServicePackage, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleParking, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTruckTankCleaning, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherLubricants, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleRental, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAirFilter, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeVehiclePreparation, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFuelSystem, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousVehicleProductsServices, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDispensedBeverage, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeHotDispensedBeverages, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeColdDispensedBeverages, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFrozenDispensedBeverages, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherDispensedBeverages, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralSnacks, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSaltySnacks, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAlternativeSnacks, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSweetSnacksPackaged, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralCandy, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFluidMilkProducts, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedIceCreamNovelties, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherDairy, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesEdible, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesNonEdible, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesPerishable, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBreadPackaged, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFrozenFoods, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralAlcohol, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBeerNonAlcoholic, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWine, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLiquor, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDeli, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedSandwichesDeliProducts, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePreparedFoods, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDeliItems, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralFoodservice, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralLottery, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryInstant, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryOnline, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryOther, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralMoneyOrder, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderVendorPayment, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderPayrollCheck, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderGiftCertificate, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRefundCheck, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderOfficialCheck, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRebateCheck, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderDividendCheck, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderUtilityCheck, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralStoreService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeHomeDelivery, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePrepaidCardsPurchase, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePrepaidCardsActivationRecharge, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMembershipLoyalty, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPublications, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePinActivatePrepaidCard, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePinReturnPrepaidCard, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeEnableDeviceHandsetUnlock, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDisableDeviceHandsetLock, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardActivate, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardReload, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardActivate, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardReload, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardActivate, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardReload, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeActivate, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeReload, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRealTimeRecharge, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWirelessRealTimeRecharge, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSinglePayeeBillPay, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMultiplePayeeBillPay, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedDieselExhaustFluid, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedB99, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedB100, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedAdditive, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedKerosene, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedPropane, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousPackagedFuels, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineService, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineLabor, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineWorkOrder, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLaunchFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSlipRental, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousMarineProductsServices, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeScales, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeShower, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRepair, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLodging, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeWashOut, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTrailerWash, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeRecreationalVehicleDumpFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeElectricVehicleChargingFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeElectricVehicleBatteryExchanges, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTollPayments, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSelfServiceCarWash, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCarCareDetailing, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCannabidiol, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeDiscount, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCoupon, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutInstant, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOnline, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOther, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSplitTender, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTaxDiscountForgiven, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeLocalDiscount, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBottleDepositRefund, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousNegativeAdministrative, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTax, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCashBack, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCashBackFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeFee, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationTax, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeSwtRateCanadian, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeJetFederalExciseTax, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeAviationGasolineFederalExciseTax, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCharity, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGratuity, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeBottleDeposit, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAdministrative, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralMerchandise, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralIce, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralTobacco, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeCigarettes, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeTobaccoOther, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPackagedBeverage, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedBeveragesNonAlcoholic, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedJuice, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherPackagedBeverages, CardPaymentElementsCardRefundPurchaseDetailsFleetNonFuelProductCodeUnknown:
		return true
	}
	return false
}

// The type of fleet purchase.
type CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseType string

const (
	CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseTypeFuelPurchase                      CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseType = "fuel_purchase"
	CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseTypeNonFuelPurchase                   CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseType = "non_fuel_purchase"
	CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseTypeFuelAndNonFuelPurchase            CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseType = "fuel_and_non_fuel_purchase"
	CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseType = "fuel_purchase_with_multiple_fuel_types"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseTypeFuelPurchase, CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseTypeNonFuelPurchase, CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseTypeFuelAndNonFuelPurchase, CardPaymentElementsCardRefundPurchaseDetailsFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes:
		return true
	}
	return false
}

// The type of service provided.
type CardPaymentElementsCardRefundPurchaseDetailsFleetServiceType string

const (
	CardPaymentElementsCardRefundPurchaseDetailsFleetServiceTypeFullService       CardPaymentElementsCardRefundPurchaseDetailsFleetServiceType = "full_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetServiceTypeSelfService       CardPaymentElementsCardRefundPurchaseDetailsFleetServiceType = "self_service"
	CardPaymentElementsCardRefundPurchaseDetailsFleetServiceTypeHighSpeedDispense CardPaymentElementsCardRefundPurchaseDetailsFleetServiceType = "high_speed_dispense"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsFleetServiceType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsFleetServiceTypeFullService, CardPaymentElementsCardRefundPurchaseDetailsFleetServiceTypeSelfService, CardPaymentElementsCardRefundPurchaseDetailsFleetServiceTypeHighSpeedDispense:
		return true
	}
	return false
}

// Fields specific to lodging.
type CardPaymentElementsCardRefundPurchaseDetailsLodging struct {
	// Date the customer checked in.
	CheckInDate time.Time `json:"check_in_date" api:"required,nullable" format:"date"`
	// Daily rate being charged for the room.
	DailyRoomRateAmount int64 `json:"daily_room_rate_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily room
	// rate.
	DailyRoomRateCurrency string `json:"daily_room_rate_currency" api:"required,nullable"`
	// Additional charges (phone, late check-out, etc.) being billed.
	ExtraCharges CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges `json:"extra_charges" api:"required,nullable"`
	// Folio cash advances for the room.
	FolioCashAdvancesAmount int64 `json:"folio_cash_advances_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the folio cash
	// advances.
	FolioCashAdvancesCurrency string `json:"folio_cash_advances_currency" api:"required,nullable"`
	// Food and beverage charges for the room.
	FoodBeverageChargesAmount int64 `json:"food_beverage_charges_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the food and
	// beverage charges.
	FoodBeverageChargesCurrency string `json:"food_beverage_charges_currency" api:"required,nullable"`
	// Indicator that the cardholder is being billed for a reserved room that was not
	// actually used.
	NoShowIndicator CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator `json:"no_show_indicator" api:"required,nullable"`
	// Prepaid expenses being charged for the room.
	PrepaidExpensesAmount int64 `json:"prepaid_expenses_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the prepaid
	// expenses.
	PrepaidExpensesCurrency string `json:"prepaid_expenses_currency" api:"required,nullable"`
	// Number of nights the room was rented.
	RoomNights int64 `json:"room_nights" api:"required,nullable"`
	// Total room tax being charged.
	TotalRoomTaxAmount int64 `json:"total_room_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total room
	// tax.
	TotalRoomTaxCurrency string `json:"total_room_tax_currency" api:"required,nullable"`
	// Total tax being charged for the room.
	TotalTaxAmount int64 `json:"total_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total tax
	// assessed.
	TotalTaxCurrency string                                                  `json:"total_tax_currency" api:"required,nullable"`
	JSON             cardPaymentElementsCardRefundPurchaseDetailsLodgingJSON `json:"-"`
}

// cardPaymentElementsCardRefundPurchaseDetailsLodgingJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardRefundPurchaseDetailsLodging]
type cardPaymentElementsCardRefundPurchaseDetailsLodgingJSON struct {
	CheckInDate                 apijson.Field
	DailyRoomRateAmount         apijson.Field
	DailyRoomRateCurrency       apijson.Field
	ExtraCharges                apijson.Field
	FolioCashAdvancesAmount     apijson.Field
	FolioCashAdvancesCurrency   apijson.Field
	FoodBeverageChargesAmount   apijson.Field
	FoodBeverageChargesCurrency apijson.Field
	NoShowIndicator             apijson.Field
	PrepaidExpensesAmount       apijson.Field
	PrepaidExpensesCurrency     apijson.Field
	RoomNights                  apijson.Field
	TotalRoomTaxAmount          apijson.Field
	TotalRoomTaxCurrency        apijson.Field
	TotalTaxAmount              apijson.Field
	TotalTaxCurrency            apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundPurchaseDetailsLodging) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundPurchaseDetailsLodgingJSON) RawJSON() string {
	return r.raw
}

// Additional charges (phone, late check-out, etc.) being billed.
type CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges string

const (
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesNoExtraCharge CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "no_extra_charge"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesRestaurant    CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "restaurant"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesGiftShop      CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "gift_shop"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesMiniBar       CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "mini_bar"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesTelephone     CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "telephone"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesOther         CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "other"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesLaundry       CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "laundry"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesNoExtraCharge, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesRestaurant, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesGiftShop, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesMiniBar, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesTelephone, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesOther, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesLaundry:
		return true
	}
	return false
}

// Indicator that the cardholder is being billed for a reserved room that was not
// actually used.
type CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicatorNotApplicable CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator = "not_applicable"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicatorNoShow        CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator = "no_show"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicatorNotApplicable, CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicatorNoShow:
		return true
	}
	return false
}

// The format of the purchase identifier.
type CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat string

const (
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatFreeText                         CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "free_text"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatOrderNumber                      CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "order_number"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber            CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "rental_agreement_number"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber                 CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "hotel_folio_number"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber                    CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "invoice_number"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatVisaRecurrentReferenceIdentifier CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "visa_recurrent_reference_identifier"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatFreeText, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatOrderNumber, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatVisaRecurrentReferenceIdentifier:
		return true
	}
	return false
}

// Fields specific to travel.
type CardPaymentElementsCardRefundPurchaseDetailsTravel struct {
	// Ancillary purchases in addition to the airfare.
	Ancillary CardPaymentElementsCardRefundPurchaseDetailsTravelAncillary `json:"ancillary" api:"required,nullable"`
	// Indicates the computerized reservation system used to book the ticket.
	ComputerizedReservationSystem string `json:"computerized_reservation_system" api:"required,nullable"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator `json:"credit_reason_indicator" api:"required,nullable"`
	// Date of departure.
	DepartureDate time.Time `json:"departure_date" api:"required,nullable" format:"date"`
	// Code for the originating city or airport.
	OriginationCityAirportCode string `json:"origination_city_airport_code" api:"required,nullable"`
	// Name of the passenger.
	PassengerName string `json:"passenger_name" api:"required,nullable"`
	// Indicates whether this ticket is non-refundable.
	RestrictedTicketIndicator CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator `json:"restricted_ticket_indicator" api:"required,nullable"`
	// Indicates why a ticket was changed.
	TicketChangeIndicator CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator `json:"ticket_change_indicator" api:"required,nullable"`
	// Ticket number.
	TicketNumber string `json:"ticket_number" api:"required,nullable"`
	// Code for the travel agency if the ticket was issued by a travel agency.
	TravelAgencyCode string `json:"travel_agency_code" api:"required,nullable"`
	// Name of the travel agency if the ticket was issued by a travel agency.
	TravelAgencyName string `json:"travel_agency_name" api:"required,nullable"`
	// Fields specific to each leg of the journey.
	TripLegs []CardPaymentElementsCardRefundPurchaseDetailsTravelTripLeg `json:"trip_legs" api:"required,nullable"`
	JSON     cardPaymentElementsCardRefundPurchaseDetailsTravelJSON      `json:"-"`
}

// cardPaymentElementsCardRefundPurchaseDetailsTravelJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardRefundPurchaseDetailsTravel]
type cardPaymentElementsCardRefundPurchaseDetailsTravelJSON struct {
	Ancillary                     apijson.Field
	ComputerizedReservationSystem apijson.Field
	CreditReasonIndicator         apijson.Field
	DepartureDate                 apijson.Field
	OriginationCityAirportCode    apijson.Field
	PassengerName                 apijson.Field
	RestrictedTicketIndicator     apijson.Field
	TicketChangeIndicator         apijson.Field
	TicketNumber                  apijson.Field
	TravelAgencyCode              apijson.Field
	TravelAgencyName              apijson.Field
	TripLegs                      apijson.Field
	raw                           string
	ExtraFields                   map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundPurchaseDetailsTravel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundPurchaseDetailsTravelJSON) RawJSON() string {
	return r.raw
}

// Ancillary purchases in addition to the airfare.
type CardPaymentElementsCardRefundPurchaseDetailsTravelAncillary struct {
	// If this purchase has a connection or relationship to another purchase, such as a
	// baggage fee for a passenger transport ticket, this field should contain the
	// ticket document number for the other purchase.
	ConnectedTicketDocumentNumber string `json:"connected_ticket_document_number" api:"required,nullable"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator `json:"credit_reason_indicator" api:"required,nullable"`
	// Name of the passenger or description of the ancillary purchase.
	PassengerNameOrDescription string `json:"passenger_name_or_description" api:"required,nullable"`
	// Additional travel charges, such as baggage fees.
	Services []CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryService `json:"services" api:"required"`
	// Ticket document number.
	TicketDocumentNumber string                                                          `json:"ticket_document_number" api:"required,nullable"`
	JSON                 cardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryJSON `json:"-"`
}

// cardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardRefundPurchaseDetailsTravelAncillary]
type cardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryJSON struct {
	ConnectedTicketDocumentNumber apijson.Field
	CreditReasonIndicator         apijson.Field
	PassengerNameOrDescription    apijson.Field
	Services                      apijson.Field
	TicketDocumentNumber          apijson.Field
	raw                           string
	ExtraFields                   map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundPurchaseDetailsTravelAncillary) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryJSON) RawJSON() string {
	return r.raw
}

// Indicates the reason for a credit to the cardholder.
type CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit                                                        CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "no_credit"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther                                                           CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "other"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther:
		return true
	}
	return false
}

type CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryService struct {
	// Category of the ancillary service.
	Category CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory `json:"category" api:"required,nullable"`
	// Sub-category of the ancillary service, free-form.
	SubCategory string                                                                 `json:"sub_category" api:"required,nullable"`
	JSON        cardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServiceJSON `json:"-"`
}

// cardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServiceJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryService]
type cardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServiceJSON struct {
	Category    apijson.Field
	SubCategory apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryService) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServiceJSON) RawJSON() string {
	return r.raw
}

// Category of the ancillary service.
type CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryNone                  CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "none"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBundledService        CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "bundled_service"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee            CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "baggage_fee"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryChangeFee             CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "change_fee"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCargo                 CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "cargo"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset          CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "carbon_offset"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer         CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "frequent_flyer"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGiftCard              CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "gift_card"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport       CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "ground_transport"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "in_flight_entertainment"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryLounge                CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "lounge"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMedical               CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "medical"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage          CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "meal_beverage"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryOther                 CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "other"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee    CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "passenger_assist_fee"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPets                  CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "pets"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategorySeatFees              CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "seat_fees"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStandby               CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "standby"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryServiceFee            CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "service_fee"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStore                 CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "store"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryTravelService         CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "travel_service"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel   CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "unaccompanied_travel"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUpgrades              CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "upgrades"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryWifi                  CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "wifi"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryNone, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBundledService, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryChangeFee, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCargo, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGiftCard, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryLounge, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMedical, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryOther, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPets, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategorySeatFees, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStandby, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryServiceFee, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStore, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryTravelService, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUpgrades, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryWifi:
		return true
	}
	return false
}

// Indicates the reason for a credit to the cardholder.
type CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorNoCredit                                                        CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "no_credit"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation                                       CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorOther                                                           CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "other"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket                                    CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "partial_refund_of_airline_ticket"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorNoCredit, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorOther, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket:
		return true
	}
	return false
}

// Indicates whether this ticket is non-refundable.
type CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions                CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator = "no_restrictions"
	CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator = "restricted_non_refundable_ticket"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions, CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket:
		return true
	}
	return false
}

// Indicates why a ticket was changed.
type CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorNone                   CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator = "none"
	CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator = "change_to_existing_ticket"
	CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorNewTicket              CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator = "new_ticket"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorNone, CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket, CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorNewTicket:
		return true
	}
	return false
}

type CardPaymentElementsCardRefundPurchaseDetailsTravelTripLeg struct {
	// Carrier code (e.g., United Airlines, Jet Blue, etc.).
	CarrierCode string `json:"carrier_code" api:"required,nullable"`
	// Code for the destination city or airport.
	DestinationCityAirportCode string `json:"destination_city_airport_code" api:"required,nullable"`
	// Fare basis code.
	FareBasisCode string `json:"fare_basis_code" api:"required,nullable"`
	// Flight number.
	FlightNumber string `json:"flight_number" api:"required,nullable"`
	// Service class (e.g., first class, business class, etc.).
	ServiceClass string `json:"service_class" api:"required,nullable"`
	// Indicates whether a stopover is allowed on this ticket.
	StopOverCode CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode `json:"stop_over_code" api:"required,nullable"`
	JSON         cardPaymentElementsCardRefundPurchaseDetailsTravelTripLegJSON          `json:"-"`
}

// cardPaymentElementsCardRefundPurchaseDetailsTravelTripLegJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardRefundPurchaseDetailsTravelTripLeg]
type cardPaymentElementsCardRefundPurchaseDetailsTravelTripLegJSON struct {
	CarrierCode                apijson.Field
	DestinationCityAirportCode apijson.Field
	FareBasisCode              apijson.Field
	FlightNumber               apijson.Field
	ServiceClass               apijson.Field
	StopOverCode               apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundPurchaseDetailsTravelTripLeg) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundPurchaseDetailsTravelTripLegJSON) RawJSON() string {
	return r.raw
}

// Indicates whether a stopover is allowed on this ticket.
type CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeNone               CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "none"
	CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed    CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_allowed"
	CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_not_allowed"
)

func (r CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeNone, CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed, CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed:
		return true
	}
	return false
}

type CardPaymentElementsCardRefundSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardRefundSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardRefundSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                     `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardRefundSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardRefundSchemeFeeJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardRefundSchemeFee]
type cardPaymentElementsCardRefundSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardRefundSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardRefundSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardRefundSchemeFeesCurrency string

const (
	CardPaymentElementsCardRefundSchemeFeesCurrencyUsd CardPaymentElementsCardRefundSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardRefundSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardRefundSchemeFeesFeeType string

const (
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardRefundSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardRefundSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardRefundSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardRefundSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardRefundSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardRefundSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardRefundSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardRefundSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardRefundSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_refund`.
type CardPaymentElementsCardRefundType string

const (
	CardPaymentElementsCardRefundTypeCardRefund CardPaymentElementsCardRefundType = "card_refund"
)

func (r CardPaymentElementsCardRefundType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundTypeCardRefund:
		return true
	}
	return false
}

// A Card Reversal object. This field will be present in the JSON response if and
// only if `category` is equal to `card_reversal`. Card Reversals cancel parts of
// or the entirety of an existing Card Authorization.
type CardPaymentElementsCardReversal struct {
	// The Card Reversal identifier.
	ID string `json:"id" api:"required"`
	// The identifier for the Card Authorization this reverses.
	CardAuthorizationID string `json:"card_authorization_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the reversal's
	// currency.
	Currency CardPaymentElementsCardReversalCurrency `json:"currency" api:"required"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id" api:"required"`
	// The Merchant Category Code (commonly abbreviated as MCC) of the merchant the
	// card is transacting with.
	MerchantCategoryCode string `json:"merchant_category_code" api:"required"`
	// The city the merchant resides in.
	MerchantCity string `json:"merchant_city" api:"required,nullable"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country" api:"required,nullable"`
	// The merchant descriptor of the merchant the card is transacting with.
	MerchantDescriptor string `json:"merchant_descriptor" api:"required"`
	// The merchant's postal code. For US merchants this is either a 5-digit or 9-digit
	// ZIP code, where the first 5 and last 4 are separated by a dash.
	MerchantPostalCode string `json:"merchant_postal_code" api:"required,nullable"`
	// The state the merchant resides in.
	MerchantState string `json:"merchant_state" api:"required,nullable"`
	// The card network used to process this card authorization.
	Network CardPaymentElementsCardReversalNetwork `json:"network" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardReversalNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The identifier of the Pending Transaction associated with this Card Reversal.
	PendingTransactionID string `json:"pending_transaction_id" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the reversal's
	// presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// The amount of this reversal in the minor unit of the transaction's currency. For
	// dollars, for example, this is cents.
	ReversalAmount int64 `json:"reversal_amount" api:"required"`
	// The amount of this reversal in the minor unit of the transaction's presentment
	// currency. For dollars, for example, this is cents.
	ReversalPresentmentAmount int64 `json:"reversal_presentment_amount" api:"required"`
	// Why this reversal was initiated.
	ReversalReason CardPaymentElementsCardReversalReversalReason `json:"reversal_reason" api:"required,nullable"`
	// The scheme fees associated with this card reversal.
	SchemeFees []CardPaymentElementsCardReversalSchemeFee `json:"scheme_fees" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `card_reversal`.
	Type CardPaymentElementsCardReversalType `json:"type" api:"required"`
	// The amount left pending on the Card Authorization in the minor unit of the
	// transaction's currency. For dollars, for example, this is cents.
	UpdatedAuthorizationAmount int64 `json:"updated_authorization_amount" api:"required"`
	// The amount left pending on the Card Authorization in the minor unit of the
	// transaction's presentment currency. For dollars, for example, this is cents.
	UpdatedAuthorizationPresentmentAmount int64                               `json:"updated_authorization_presentment_amount" api:"required"`
	ExtraFields                           map[string]interface{}              `json:"-" api:"extrafields"`
	JSON                                  cardPaymentElementsCardReversalJSON `json:"-"`
}

// cardPaymentElementsCardReversalJSON contains the JSON metadata for the struct
// [CardPaymentElementsCardReversal]
type cardPaymentElementsCardReversalJSON struct {
	ID                                    apijson.Field
	CardAuthorizationID                   apijson.Field
	Currency                              apijson.Field
	MerchantAcceptorID                    apijson.Field
	MerchantCategoryCode                  apijson.Field
	MerchantCity                          apijson.Field
	MerchantCountry                       apijson.Field
	MerchantDescriptor                    apijson.Field
	MerchantPostalCode                    apijson.Field
	MerchantState                         apijson.Field
	Network                               apijson.Field
	NetworkIdentifiers                    apijson.Field
	PendingTransactionID                  apijson.Field
	PresentmentCurrency                   apijson.Field
	ReversalAmount                        apijson.Field
	ReversalPresentmentAmount             apijson.Field
	ReversalReason                        apijson.Field
	SchemeFees                            apijson.Field
	TerminalID                            apijson.Field
	Type                                  apijson.Field
	UpdatedAuthorizationAmount            apijson.Field
	UpdatedAuthorizationPresentmentAmount apijson.Field
	raw                                   string
	ExtraFields                           map[string]apijson.Field
}

func (r *CardPaymentElementsCardReversal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardReversalJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the reversal's
// currency.
type CardPaymentElementsCardReversalCurrency string

const (
	CardPaymentElementsCardReversalCurrencyUsd CardPaymentElementsCardReversalCurrency = "USD"
)

func (r CardPaymentElementsCardReversalCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalCurrencyUsd:
		return true
	}
	return false
}

// The card network used to process this card authorization.
type CardPaymentElementsCardReversalNetwork string

const (
	CardPaymentElementsCardReversalNetworkVisa  CardPaymentElementsCardReversalNetwork = "visa"
	CardPaymentElementsCardReversalNetworkPulse CardPaymentElementsCardReversalNetwork = "pulse"
)

func (r CardPaymentElementsCardReversalNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalNetworkVisa, CardPaymentElementsCardReversalNetworkPulse:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type CardPaymentElementsCardReversalNetworkIdentifiers struct {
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
	TransactionID string                                                `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardReversalNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardReversalNetworkIdentifiersJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardReversalNetworkIdentifiers]
type cardPaymentElementsCardReversalNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardReversalNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardReversalNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// Why this reversal was initiated.
type CardPaymentElementsCardReversalReversalReason string

const (
	CardPaymentElementsCardReversalReversalReasonReversedByCustomer          CardPaymentElementsCardReversalReversalReason = "reversed_by_customer"
	CardPaymentElementsCardReversalReversalReasonReversedByNetworkOrAcquirer CardPaymentElementsCardReversalReversalReason = "reversed_by_network_or_acquirer"
	CardPaymentElementsCardReversalReversalReasonReversedByPointOfSale       CardPaymentElementsCardReversalReversalReason = "reversed_by_point_of_sale"
	CardPaymentElementsCardReversalReversalReasonPartialReversal             CardPaymentElementsCardReversalReversalReason = "partial_reversal"
)

func (r CardPaymentElementsCardReversalReversalReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalReversalReasonReversedByCustomer, CardPaymentElementsCardReversalReversalReasonReversedByNetworkOrAcquirer, CardPaymentElementsCardReversalReversalReasonReversedByPointOfSale, CardPaymentElementsCardReversalReversalReasonPartialReversal:
		return true
	}
	return false
}

type CardPaymentElementsCardReversalSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardReversalSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardReversalSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                       `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardReversalSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardReversalSchemeFeeJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardReversalSchemeFee]
type cardPaymentElementsCardReversalSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardReversalSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardReversalSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardReversalSchemeFeesCurrency string

const (
	CardPaymentElementsCardReversalSchemeFeesCurrencyUsd CardPaymentElementsCardReversalSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardReversalSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardReversalSchemeFeesFeeType string

const (
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardReversalSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardReversalSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardReversalSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardReversalSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardReversalSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardReversalSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardReversalSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardReversalSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardReversalSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_reversal`.
type CardPaymentElementsCardReversalType string

const (
	CardPaymentElementsCardReversalTypeCardReversal CardPaymentElementsCardReversalType = "card_reversal"
)

func (r CardPaymentElementsCardReversalType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalTypeCardReversal:
		return true
	}
	return false
}

// A Card Settlement object. This field will be present in the JSON response if and
// only if `category` is equal to `card_settlement`. Card Settlements are card
// transactions that have cleared and settled. While a settlement is usually
// preceded by an authorization, an acquirer can also directly clear a transaction
// without first authorizing it.
type CardPaymentElementsCardSettlement struct {
	// The Card Settlement identifier.
	ID string `json:"id" api:"required"`
	// The amount in the minor unit of the transaction's settlement currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The Card Authorization that was created prior to this Card Settlement, if one
	// exists.
	CardAuthorization string `json:"card_authorization" api:"required,nullable"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// Cashback earned on this transaction, if eligible. Cashback is paid out in
	// aggregate, monthly.
	Cashback CardPaymentElementsCardSettlementCashback `json:"cashback" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's settlement currency.
	Currency CardPaymentElementsCardSettlementCurrency `json:"currency" api:"required"`
	// Interchange assessed as a part of this transaction.
	Interchange CardPaymentElementsCardSettlementInterchange `json:"interchange" api:"required,nullable"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id" api:"required"`
	// The 4-digit MCC describing the merchant's business.
	MerchantCategoryCode string `json:"merchant_category_code" api:"required"`
	// The city the merchant resides in.
	MerchantCity string `json:"merchant_city" api:"required"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country" api:"required"`
	// The name of the merchant.
	MerchantName string `json:"merchant_name" api:"required"`
	// The merchant's postal code. For US merchants this is always a 5-digit ZIP code.
	MerchantPostalCode string `json:"merchant_postal_code" api:"required,nullable"`
	// The state the merchant resides in.
	MerchantState string `json:"merchant_state" api:"required,nullable"`
	// The card network on which this transaction was processed.
	Network CardPaymentElementsCardSettlementNetwork `json:"network" api:"required"`
	// Network-specific identifiers for this refund.
	NetworkIdentifiers CardPaymentElementsCardSettlementNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The identifier of the Pending Transaction associated with this Transaction.
	PendingTransactionID string `json:"pending_transaction_id" api:"required,nullable"`
	// The amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// Additional details about the card purchase, such as tax and industry-specific
	// fields.
	PurchaseDetails CardPaymentElementsCardSettlementPurchaseDetails `json:"purchase_details" api:"required,nullable"`
	// The scheme fees associated with this card settlement.
	SchemeFees []CardPaymentElementsCardSettlementSchemeFee `json:"scheme_fees" api:"required"`
	// Surcharge amount details, if applicable. The amount is positive if the surcharge
	// is added to the overall transaction amount (surcharge), and negative if the
	// surcharge is deducted from the overall transaction amount (discount).
	Surcharge CardPaymentElementsCardSettlementSurcharge `json:"surcharge" api:"required,nullable"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_settlement`.
	Type        CardPaymentElementsCardSettlementType `json:"type" api:"required"`
	ExtraFields map[string]interface{}                `json:"-" api:"extrafields"`
	JSON        cardPaymentElementsCardSettlementJSON `json:"-"`
}

// cardPaymentElementsCardSettlementJSON contains the JSON metadata for the struct
// [CardPaymentElementsCardSettlement]
type cardPaymentElementsCardSettlementJSON struct {
	ID                   apijson.Field
	Amount               apijson.Field
	CardAuthorization    apijson.Field
	CardPaymentID        apijson.Field
	Cashback             apijson.Field
	Currency             apijson.Field
	Interchange          apijson.Field
	MerchantAcceptorID   apijson.Field
	MerchantCategoryCode apijson.Field
	MerchantCity         apijson.Field
	MerchantCountry      apijson.Field
	MerchantName         apijson.Field
	MerchantPostalCode   apijson.Field
	MerchantState        apijson.Field
	Network              apijson.Field
	NetworkIdentifiers   apijson.Field
	PendingTransactionID apijson.Field
	PresentmentAmount    apijson.Field
	PresentmentCurrency  apijson.Field
	PurchaseDetails      apijson.Field
	SchemeFees           apijson.Field
	Surcharge            apijson.Field
	TransactionID        apijson.Field
	Type                 apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementJSON) RawJSON() string {
	return r.raw
}

// Cashback earned on this transaction, if eligible. Cashback is paid out in
// aggregate, monthly.
type CardPaymentElementsCardSettlementCashback struct {
	// The cashback amount given as a string containing a decimal number. The amount is
	// a positive number if it will be credited to you (e.g., settlements) and a
	// negative number if it will be debited (e.g., refunds).
	Amount string `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
	Currency CardPaymentElementsCardSettlementCashbackCurrency `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardSettlementCashbackJSON     `json:"-"`
}

// cardPaymentElementsCardSettlementCashbackJSON contains the JSON metadata for the
// struct [CardPaymentElementsCardSettlementCashback]
type cardPaymentElementsCardSettlementCashbackJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementCashback) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementCashbackJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
type CardPaymentElementsCardSettlementCashbackCurrency string

const (
	CardPaymentElementsCardSettlementCashbackCurrencyUsd CardPaymentElementsCardSettlementCashbackCurrency = "USD"
)

func (r CardPaymentElementsCardSettlementCashbackCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementCashbackCurrencyUsd:
		return true
	}
	return false
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's settlement currency.
type CardPaymentElementsCardSettlementCurrency string

const (
	CardPaymentElementsCardSettlementCurrencyUsd CardPaymentElementsCardSettlementCurrency = "USD"
)

func (r CardPaymentElementsCardSettlementCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementCurrencyUsd:
		return true
	}
	return false
}

// Interchange assessed as a part of this transaction.
type CardPaymentElementsCardSettlementInterchange struct {
	// An adjustment the card network made to the interchange after this transaction
	// cleared, if any.
	Adjustment CardPaymentElementsCardSettlementInterchangeAdjustment `json:"adjustment" api:"required,nullable"`
	// The interchange amount given as a string containing a decimal number in major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase (e.g., settlements) and a negative number if it is debited
	// (e.g., refunds).
	Amount string `json:"amount" api:"required"`
	// The card network specific interchange code.
	Code string `json:"code" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
	// reimbursement.
	Currency CardPaymentElementsCardSettlementInterchangeCurrency `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardSettlementInterchangeJSON     `json:"-"`
}

// cardPaymentElementsCardSettlementInterchangeJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardSettlementInterchange]
type cardPaymentElementsCardSettlementInterchangeJSON struct {
	Adjustment  apijson.Field
	Amount      apijson.Field
	Code        apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementInterchange) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementInterchangeJSON) RawJSON() string {
	return r.raw
}

// An adjustment the card network made to the interchange after this transaction
// cleared, if any.
type CardPaymentElementsCardSettlementInterchangeAdjustment struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the interchange was adjusted.
	AdjustedAt time.Time `json:"adjusted_at" api:"required" format:"date-time"`
	// The adjustment amount given as a string containing a decimal number in major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase and a negative number if it is debited.
	Amount string `json:"amount" api:"required"`
	// The card network specific interchange code that applies after the adjustment.
	Code string                                                     `json:"code" api:"required"`
	JSON cardPaymentElementsCardSettlementInterchangeAdjustmentJSON `json:"-"`
}

// cardPaymentElementsCardSettlementInterchangeAdjustmentJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardSettlementInterchangeAdjustment]
type cardPaymentElementsCardSettlementInterchangeAdjustmentJSON struct {
	AdjustedAt  apijson.Field
	Amount      apijson.Field
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementInterchangeAdjustment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementInterchangeAdjustmentJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
// reimbursement.
type CardPaymentElementsCardSettlementInterchangeCurrency string

const (
	CardPaymentElementsCardSettlementInterchangeCurrencyUsd CardPaymentElementsCardSettlementInterchangeCurrency = "USD"
)

func (r CardPaymentElementsCardSettlementInterchangeCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementInterchangeCurrencyUsd:
		return true
	}
	return false
}

// The card network on which this transaction was processed.
type CardPaymentElementsCardSettlementNetwork string

const (
	CardPaymentElementsCardSettlementNetworkVisa  CardPaymentElementsCardSettlementNetwork = "visa"
	CardPaymentElementsCardSettlementNetworkPulse CardPaymentElementsCardSettlementNetwork = "pulse"
)

func (r CardPaymentElementsCardSettlementNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementNetworkVisa, CardPaymentElementsCardSettlementNetworkPulse:
		return true
	}
	return false
}

// Network-specific identifiers for this refund.
type CardPaymentElementsCardSettlementNetworkIdentifiers struct {
	// A network assigned business ID that identifies the acquirer that processed this
	// transaction.
	AcquirerBusinessID string `json:"acquirer_business_id" api:"required"`
	// A globally unique identifier for this settlement.
	AcquirerReferenceNumber string `json:"acquirer_reference_number" api:"required"`
	// The randomly generated 6-character Authorization Identification Response code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse string `json:"authorization_identification_response" api:"required,nullable"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID string                                                  `json:"transaction_id" api:"required,nullable"`
	JSON          cardPaymentElementsCardSettlementNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardSettlementNetworkIdentifiersJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardSettlementNetworkIdentifiers]
type cardPaymentElementsCardSettlementNetworkIdentifiersJSON struct {
	AcquirerBusinessID                  apijson.Field
	AcquirerReferenceNumber             apijson.Field
	AuthorizationIdentificationResponse apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// Additional details about the card purchase, such as tax and industry-specific
// fields.
type CardPaymentElementsCardSettlementPurchaseDetails struct {
	// Fields specific to car rentals.
	CarRental CardPaymentElementsCardSettlementPurchaseDetailsCarRental `json:"car_rental" api:"required,nullable"`
	// An identifier from the merchant for the customer or consumer.
	CustomerReferenceIdentifier string `json:"customer_reference_identifier" api:"required,nullable"`
	// Fields specific to fleet purchases.
	Fleet CardPaymentElementsCardSettlementPurchaseDetailsFleet `json:"fleet" api:"required,nullable"`
	// The state or provincial tax amount in minor units.
	LocalTaxAmount int64 `json:"local_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local tax
	// assessed.
	LocalTaxCurrency string `json:"local_tax_currency" api:"required,nullable"`
	// Fields specific to lodging.
	Lodging CardPaymentElementsCardSettlementPurchaseDetailsLodging `json:"lodging" api:"required,nullable"`
	// The national tax amount in minor units.
	NationalTaxAmount int64 `json:"national_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local tax
	// assessed.
	NationalTaxCurrency string `json:"national_tax_currency" api:"required,nullable"`
	// An identifier from the merchant for the purchase to the issuer and cardholder.
	PurchaseIdentifier string `json:"purchase_identifier" api:"required,nullable"`
	// The format of the purchase identifier.
	PurchaseIdentifierFormat CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat `json:"purchase_identifier_format" api:"required,nullable"`
	// Fields specific to travel.
	Travel CardPaymentElementsCardSettlementPurchaseDetailsTravel `json:"travel" api:"required,nullable"`
	JSON   cardPaymentElementsCardSettlementPurchaseDetailsJSON   `json:"-"`
}

// cardPaymentElementsCardSettlementPurchaseDetailsJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardSettlementPurchaseDetails]
type cardPaymentElementsCardSettlementPurchaseDetailsJSON struct {
	CarRental                   apijson.Field
	CustomerReferenceIdentifier apijson.Field
	Fleet                       apijson.Field
	LocalTaxAmount              apijson.Field
	LocalTaxCurrency            apijson.Field
	Lodging                     apijson.Field
	NationalTaxAmount           apijson.Field
	NationalTaxCurrency         apijson.Field
	PurchaseIdentifier          apijson.Field
	PurchaseIdentifierFormat    apijson.Field
	Travel                      apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementPurchaseDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementPurchaseDetailsJSON) RawJSON() string {
	return r.raw
}

// Fields specific to car rentals.
type CardPaymentElementsCardSettlementPurchaseDetailsCarRental struct {
	// Code indicating the vehicle's class.
	CarClassCode string `json:"car_class_code" api:"required,nullable"`
	// Date the customer picked up the car or, in the case of a no-show or pre-pay
	// transaction, the scheduled pick up date.
	CheckoutDate time.Time `json:"checkout_date" api:"required,nullable" format:"date"`
	// Daily rate being charged for the vehicle.
	DailyRentalRateAmount int64 `json:"daily_rental_rate_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily rental
	// rate.
	DailyRentalRateCurrency string `json:"daily_rental_rate_currency" api:"required,nullable"`
	// Number of days the vehicle was rented.
	DaysRented int64 `json:"days_rented" api:"required,nullable"`
	// Additional charges (gas, late fee, etc.) being billed.
	ExtraCharges CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges `json:"extra_charges" api:"required,nullable"`
	// Fuel charges for the vehicle.
	FuelChargesAmount int64 `json:"fuel_charges_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel charges
	// assessed.
	FuelChargesCurrency string `json:"fuel_charges_currency" api:"required,nullable"`
	// Any insurance being charged for the vehicle.
	InsuranceChargesAmount int64 `json:"insurance_charges_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the insurance
	// charges assessed.
	InsuranceChargesCurrency string `json:"insurance_charges_currency" api:"required,nullable"`
	// An indicator that the cardholder is being billed for a reserved vehicle that was
	// not actually rented (that is, a "no-show" charge).
	NoShowIndicator CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator `json:"no_show_indicator" api:"required,nullable"`
	// Charges for returning the vehicle at a different location than where it was
	// picked up.
	OneWayDropOffChargesAmount int64 `json:"one_way_drop_off_charges_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the one-way
	// drop-off charges assessed.
	OneWayDropOffChargesCurrency string `json:"one_way_drop_off_charges_currency" api:"required,nullable"`
	// Name of the person renting the vehicle.
	RenterName string `json:"renter_name" api:"required,nullable"`
	// Weekly rate being charged for the vehicle.
	WeeklyRentalRateAmount int64 `json:"weekly_rental_rate_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the weekly
	// rental rate.
	WeeklyRentalRateCurrency string                                                        `json:"weekly_rental_rate_currency" api:"required,nullable"`
	JSON                     cardPaymentElementsCardSettlementPurchaseDetailsCarRentalJSON `json:"-"`
}

// cardPaymentElementsCardSettlementPurchaseDetailsCarRentalJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardSettlementPurchaseDetailsCarRental]
type cardPaymentElementsCardSettlementPurchaseDetailsCarRentalJSON struct {
	CarClassCode                 apijson.Field
	CheckoutDate                 apijson.Field
	DailyRentalRateAmount        apijson.Field
	DailyRentalRateCurrency      apijson.Field
	DaysRented                   apijson.Field
	ExtraCharges                 apijson.Field
	FuelChargesAmount            apijson.Field
	FuelChargesCurrency          apijson.Field
	InsuranceChargesAmount       apijson.Field
	InsuranceChargesCurrency     apijson.Field
	NoShowIndicator              apijson.Field
	OneWayDropOffChargesAmount   apijson.Field
	OneWayDropOffChargesCurrency apijson.Field
	RenterName                   apijson.Field
	WeeklyRentalRateAmount       apijson.Field
	WeeklyRentalRateCurrency     apijson.Field
	raw                          string
	ExtraFields                  map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementPurchaseDetailsCarRental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementPurchaseDetailsCarRentalJSON) RawJSON() string {
	return r.raw
}

// Additional charges (gas, late fee, etc.) being billed.
type CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesNoExtraCharge    CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "no_extra_charge"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesGas              CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "gas"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesExtraMileage     CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "extra_mileage"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesLateReturn       CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "late_return"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesOneWayServiceFee CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "one_way_service_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesParkingViolation CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "parking_violation"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesNoExtraCharge, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesGas, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesExtraMileage, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesLateReturn, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesOneWayServiceFee, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesParkingViolation:
		return true
	}
	return false
}

// An indicator that the cardholder is being billed for a reserved vehicle that was
// not actually rented (that is, a "no-show" charge).
type CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNotApplicable               CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator = "not_applicable"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator = "no_show_for_specialized_vehicle"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNotApplicable, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle:
		return true
	}
	return false
}

// Fields specific to fleet purchases.
type CardPaymentElementsCardSettlementPurchaseDetailsFleet struct {
	// The fleet employee number.
	EmployeeNumber string `json:"employee_number" api:"required,nullable"`
	// The quantity of fuel purchased, given as a string containing a decimal number in
	// the indicated unit of measure.
	FuelQuantity string `json:"fuel_quantity" api:"required,nullable"`
	// The type of fuel purchased.
	FuelType CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType `json:"fuel_type" api:"required,nullable"`
	// The cost per unit of fuel in minor units.
	FuelUnitCostAmount int64 `json:"fuel_unit_cost_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel unit
	// cost.
	FuelUnitCostCurrency string `json:"fuel_unit_cost_currency" api:"required,nullable"`
	// The unit of measure for the fuel quantity.
	FuelUnitOfMeasure CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure `json:"fuel_unit_of_measure" api:"required,nullable"`
	// The gross fuel price in minor units.
	GrossFuelPriceAmount int64 `json:"gross_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the gross fuel
	// price.
	GrossFuelPriceCurrency string `json:"gross_fuel_price_currency" api:"required,nullable"`
	// The gross non-fuel price in minor units.
	GrossNonFuelPriceAmount int64 `json:"gross_non_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the gross
	// non-fuel price.
	GrossNonFuelPriceCurrency string `json:"gross_non_fuel_price_currency" api:"required,nullable"`
	// The net fuel price in minor units.
	NetFuelPriceAmount int64 `json:"net_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the net fuel
	// price.
	NetFuelPriceCurrency string `json:"net_fuel_price_currency" api:"required,nullable"`
	// The net non-fuel price in minor units.
	NetNonFuelPriceAmount int64 `json:"net_non_fuel_price_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the net non-fuel
	// price.
	NetNonFuelPriceCurrency string `json:"net_non_fuel_price_currency" api:"required,nullable"`
	// The non-fuel products and services purchased, as reported by the merchant.
	NonFuelProductCodes []CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode `json:"non_fuel_product_codes" api:"required,nullable"`
	// The odometer reading reported by the merchant.
	OdometerReading int64 `json:"odometer_reading" api:"required,nullable"`
	// The type of fleet purchase.
	PurchaseType CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseType `json:"purchase_type" api:"required,nullable"`
	// The type of service provided.
	ServiceType CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceType `json:"service_type" api:"required,nullable"`
	// The fleet trailer number.
	TrailerNumber string                                                    `json:"trailer_number" api:"required,nullable"`
	JSON          cardPaymentElementsCardSettlementPurchaseDetailsFleetJSON `json:"-"`
}

// cardPaymentElementsCardSettlementPurchaseDetailsFleetJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardSettlementPurchaseDetailsFleet]
type cardPaymentElementsCardSettlementPurchaseDetailsFleetJSON struct {
	EmployeeNumber            apijson.Field
	FuelQuantity              apijson.Field
	FuelType                  apijson.Field
	FuelUnitCostAmount        apijson.Field
	FuelUnitCostCurrency      apijson.Field
	FuelUnitOfMeasure         apijson.Field
	GrossFuelPriceAmount      apijson.Field
	GrossFuelPriceCurrency    apijson.Field
	GrossNonFuelPriceAmount   apijson.Field
	GrossNonFuelPriceCurrency apijson.Field
	NetFuelPriceAmount        apijson.Field
	NetFuelPriceCurrency      apijson.Field
	NetNonFuelPriceAmount     apijson.Field
	NetNonFuelPriceCurrency   apijson.Field
	NonFuelProductCodes       apijson.Field
	OdometerReading           apijson.Field
	PurchaseType              apijson.Field
	ServiceType               apijson.Field
	TrailerNumber             apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementPurchaseDetailsFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementPurchaseDetailsFleetJSON) RawJSON() string {
	return r.raw
}

// The type of fuel purchased.
type CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegular                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "regular"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_2"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_2"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol5BlendNonUs                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "regular_ethanol_5_blend_non_us"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol5BlendNonUs                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_5_blend_non_us"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol5BlendNonUs                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_5_blend_non_us"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeEthanol7_7Blend                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "ethanol_7_7_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs                      CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_2_ethanol_5_blend_non_us"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolineRegular                              CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "green_gasoline_regular"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolineMidOrPlus                            CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "green_gasoline_mid_or_plus"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolinePremiumOrSuper                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "green_gasoline_premium_or_super"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularDiesel2                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "regular_diesel_2"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumDiesel2                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_diesel_2"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularDiesel1                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "regular_diesel_1"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeCompressedNaturalGas                              CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "compressed_natural_gas"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeLiquidPropaneGas                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "liquid_propane_gas"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeLiquidNaturalGas                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "liquid_natural_gas"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeE85                                               CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "e85"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularReformulated                               CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "regular_reformulated"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusReformulated                             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_reformulated"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperReformulated                        CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_reformulated"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Reformulated                            CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_2_reformulated"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Reformulated                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_2_reformulated"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDieselOffRoad1_2NonTaxable                        CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "diesel_off_road_1_2_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDieselOffRoadNonTaxable                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "diesel_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlendOffRoadNonTaxable                   CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRacingFuel                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "racing_fuel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol10Blend                          CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_2_ethanol_10_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol10Blend                     CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_2_ethanol_10_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol2_15Blend                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_2_15_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol2_15Blend                    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_2_15_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_2_ethanol_5_blend_non_us"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol10Blend                             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "regular_ethanol_10_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol10Blend                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_10_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol10Blend                      CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_10_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB2DieselBlend2Biodiesel                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b2_diesel_blend_2_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB5DieselBlend5Biodiesel                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b5_diesel_blend_5_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB10DieselBlend10Biodiesel                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b10_diesel_blend_10_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB11DieselBlend11Biodiesel                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b11_diesel_blend_11_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB15DieselBlend15Biodiesel                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b15_diesel_blend_15_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB20DieselBlend20Biodiesel                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b20_diesel_blend_20_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB100DieselBlend100Biodiesel                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b100_diesel_blend_100_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB1DieselBlend1Biodiesel                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b1_diesel_blend_1_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAdditizedDiesel2                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "additized_diesel_2"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAdditizedDiesel3                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "additized_diesel_3"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB7DieselBlend7BiodieselNonUs                      CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b7_diesel_blend_7_biodiesel_non_us"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs               CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b7_premium_diesel_blend_7_biodiesel_non_us"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreater                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_r95_or_greater"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20                     CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_biodiesel_6_to_20"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDieselExhaustFluidPump                            CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "diesel_exhaust_fluid_pump"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumDiesel1                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_diesel_1"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol15Blend                             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "regular_ethanol_15_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol15Blend                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_15_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol15Blend                      CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_15_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumDieselBlendLessThan20Biodiesel             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_diesel_blend_less_than_20_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel               CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "premium_diesel_blend_20_or_more_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB75DieselBlend75Biodiesel                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b75_diesel_blend_75_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB99DieselBlend99Biodiesel                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "b99_diesel_blend_99_biodiesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeReservedForPreauthorizationUseOnly                CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "reserved_for_preauthorization_use_only"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeUndefinedFuelReservedForProprietaryUse            CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "undefined_fuel_reserved_for_proprietary_use"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousFuel                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "miscellaneous_fuel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeJetFuel                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "jet_fuel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelRegular                               CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_regular"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelPremium                               CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_premium"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelJp8                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_jp8"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuel4                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_4"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuel5                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_5"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiojetDiesel                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biojet_diesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationBiofuelGasoline                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "aviation_biofuel_gasoline"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "undefined_aviation_fuel_reserved_for_proprietary_use"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousAviationFuel                         CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "miscellaneous_aviation_fuel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel1                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_1"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel2                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_2"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel3                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_3"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel4                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_4"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel5                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_5"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineOther                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "marine_other"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineDiesel                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "marine_diesel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousMarineFuel                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "miscellaneous_marine_fuel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeKeroseneLowSulfur                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "kerosene_low_sulfur"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeWhiteGas                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "white_gas"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeHeatingOil                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "heating_oil"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOtherFuelNonTaxable                               CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "other_fuel_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfur                            CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "kerosene_ultra_low_sulfur"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeKeroseneLowSulfurNonTaxable                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "kerosene_low_sulfur_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfurNonTaxable                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "kerosene_ultra_low_sulfur_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel1_110Volt             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_1_110_volt"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel2_240Volt             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_2_240_volt"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel3_480Volt             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_3_480_volt"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend2OffRoadNonTaxable                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_2_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend5OffRoadNonTaxable                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_5_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend10OffRoadNonTaxable                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_10_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend11OffRoadNonTaxable                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_11_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend15OffRoadNonTaxable                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_15_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend20OffRoadNonTaxable                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_20_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDiesel1OffRoadNonTaxable                          CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "diesel_1_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDiesel2OffRoadNonTaxable                          CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "diesel_2_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDiesel1PremiumOffRoadNonTaxable                   CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "diesel_1_premium_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDiesel2PremiumOffRoadNonTaxable                   CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "diesel_2_premium_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAdditiveDosage                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "additive_dosage"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeEthanolBlendsE16ToE84                             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "ethanol_blends_e16_to_e84"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeLowOctaneUnleaded                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "low_octane_unleaded"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBlendedDiesel1And2                                CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "blended_diesel_1_and_2"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadRegularNonTaxable                          CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "off_road_regular_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadMidOrPlusNonTaxable                        CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "off_road_mid_or_plus_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuperNonTaxable                   CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "off_road_premium_or_super_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadMidOrPlus2NonTaxable                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "off_road_mid_or_plus_2_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "off_road_premium_or_super_2_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRecreationalFuel90Octane                          CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "recreational_fuel_90_octane"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeHydrogenH35                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "hydrogen_h35"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeHydrogenH70                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "hydrogen_h70"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable      CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_r95_or_greater_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend1OffRoadNonTaxable                  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_1_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend75OffRoadNonTaxable                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_75_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend99OffRoadNonTaxable                 CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_99_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend100OffRoadNonTaxable                CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_100_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_biodiesel_6_to_20_off_road_non_taxable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_r25_hydrotreated_vegetable_oil_25_blend"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel4_800Volt             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_4_800_volt"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel5Megawatt             CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_5_megawatt"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeHydrotreatedVegetableOil100                       CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "hydrotreated_vegetable_oil_100"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBioCompressedNaturalGas                           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "bio_compressed_natural_gas"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousOtherFuel                            CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType = "miscellaneous_other_fuel"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegular, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol5BlendNonUs, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol5BlendNonUs, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol5BlendNonUs, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeEthanol7_7Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolineRegular, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolineMidOrPlus, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolinePremiumOrSuper, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularDiesel2, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumDiesel2, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularDiesel1, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeCompressedNaturalGas, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeLiquidPropaneGas, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeLiquidNaturalGas, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeE85, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularReformulated, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusReformulated, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperReformulated, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Reformulated, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Reformulated, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDieselOffRoad1_2NonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDieselOffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlendOffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRacingFuel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol10Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol10Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol2_15Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol2_15Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol10Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol10Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol10Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB2DieselBlend2Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB5DieselBlend5Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB10DieselBlend10Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB11DieselBlend11Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB15DieselBlend15Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB20DieselBlend20Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB100DieselBlend100Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB1DieselBlend1Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAdditizedDiesel2, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAdditizedDiesel3, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB7DieselBlend7BiodieselNonUs, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreater, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDieselExhaustFluidPump, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumDiesel1, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol15Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol15Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol15Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumDieselBlendLessThan20Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB75DieselBlend75Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeB99DieselBlend99Biodiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeReservedForPreauthorizationUseOnly, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeUndefinedFuelReservedForProprietaryUse, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousFuel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeJetFuel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelRegular, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelPremium, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelJp8, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuel4, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationFuel5, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiojetDiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAviationBiofuelGasoline, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousAviationFuel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel1, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel2, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel3, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel4, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel5, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineOther, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMarineDiesel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousMarineFuel, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeKeroseneLowSulfur, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeWhiteGas, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeHeatingOil, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOtherFuelNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfur, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeKeroseneLowSulfurNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfurNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel1_110Volt, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel2_240Volt, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel3_480Volt, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend2OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend5OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend10OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend11OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend15OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend20OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDiesel1OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDiesel2OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDiesel1PremiumOffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeDiesel2PremiumOffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeAdditiveDosage, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeEthanolBlendsE16ToE84, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeLowOctaneUnleaded, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBlendedDiesel1And2, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadRegularNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadMidOrPlusNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuperNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadMidOrPlus2NonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRecreationalFuel90Octane, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeHydrogenH35, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeHydrogenH70, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend1OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend75OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend99OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend100OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel4_800Volt, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel5Megawatt, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeHydrotreatedVegetableOil100, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeBioCompressedNaturalGas, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousOtherFuel:
		return true
	}
	return false
}

// The unit of measure for the fuel quantity.
type CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureLiter           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "liter"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureUsGallon        CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "us_gallon"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureImperialGallon  CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "imperial_gallon"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureKilogram        CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "kilogram"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasurePound           CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "pound"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureChargingMinutes CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "charging_minutes"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureKilowattHour    CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "kilowatt_hour"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureLiter, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureUsGallon, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureImperialGallon, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureKilogram, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasurePound, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureChargingMinutes, CardPaymentElementsCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureKilowattHour:
		return true
	}
	return false
}

type CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMotorOil                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "motor_oil"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOilChange                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "oil_change"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeEngineService                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "engine_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTransmissionService                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "transmission_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBrakeService                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "brake_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRepairs                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "repairs"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTiresBatteriesAndAccessories                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tires_batteries_and_accessories"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTires                                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tires"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBatteries                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "batteries"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleAccessories                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_accessories"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleGlass                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_glass"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCarWash                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "car_wash"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeIcing                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "de_icing"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "auxiliary_power_unit_or_aircraft_jump_seat"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeHangarFee                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "hangar_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLandingFee                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "landing_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRampFees                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "ramp_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCallOutFee                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "call_out_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftRental                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_rental"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeInstructionFee                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "instruction_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationProductsServices                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_aviation_products_services"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlightPlanningFees                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "flight_planning_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWeatherFees                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "weather_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCharterFee                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "charter_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftGroundHauling                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_ground_hauling"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCommunicationFee                                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "communication_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftCleaning                                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_cleaning"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCargoHandling                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cargo_handling"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftAccessories                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_accessories"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAvionics                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "avionics"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftMaintenance                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_maintenance"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftFuelAdditive                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_fuel_additive"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCatering                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "catering"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralHealthBeautyCare                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_health_beauty_care"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralGrocery                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_grocery"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSoda                                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "soda"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBeerAlcoholic                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "beer_alcoholic"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDairy                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_dairy"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneous                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSalesTax                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "sales_tax"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeStorage                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "storage"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftGroundPowerUnit                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_ground_power_unit"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftLabor                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_labor"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftWorkOrder                                              CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_work_order"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftService                                                CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTransportation                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "transportation"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlightPlansWeatherBrief                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "flight_plans_weather_brief"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePilotSupplies                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "pilot_supplies"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftParkingFees                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_parking_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftTieDownFees                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_tie_down_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftSanitationFees                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_sanitation_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftParts                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_parts"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOxygen                                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "oxygen"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeFuel                                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "de_fuel"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeReService                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "re_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeStaticDissipaterAdditive                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "static_dissipater_additive"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCorrosionInhibitor                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "corrosion_inhibitor"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirportFees                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "airport_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOvertimeFees                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "overtime_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeItBladder                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "it_bladder"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroundEquipmentServiceFees                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "ground_equipment_service_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSecureFees                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "secure_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlowFee                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "flow_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralAutomotiveMerchandise                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_automotive_merchandise"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOilFilter                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "oil_filter"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWorkOrder                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "work_order"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAntiFreeze                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "anti_freeze"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWasherFluid                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "washer_fluid"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBrakeFluid                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "brake_fluid"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFederalExciseTaxTires                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "federal_excise_tax_tires"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRotation                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tire_rotation"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLube                                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lube"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeInspection                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "inspection"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLabor                                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "labor"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTowing                                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "towing"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRoadService                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "road_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleParts                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_parts"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePreventativeMaintenance                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "preventative_maintenance"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirConditioningService                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "air_conditioning_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeExhaustService                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "exhaust_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBodyWork                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "body_work"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSyntheticOil                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "synthetic_oil"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLamps                                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lamps"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWipers                                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "wipers"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeHoses                                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "hoses"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tire_related_wheel_balance_valve_stem"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeServicePackage                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "service_package"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleParking                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_parking"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTruckTankCleaning                                              CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "truck_tank_cleaning"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherLubricants                                                CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "other_lubricants"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_fuel_additives_treatment_injected"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleRental                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_rental"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirFilter                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "air_filter"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehiclePreparation                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_preparation"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFuelSystem                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "fuel_system"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousVehicleProductsServices                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_vehicle_products_services"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDispensedBeverage                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_dispensed_beverage"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeHotDispensedBeverages                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "hot_dispensed_beverages"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeColdDispensedBeverages                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cold_dispensed_beverages"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFrozenDispensedBeverages                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "frozen_dispensed_beverages"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherDispensedBeverages                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "other_dispensed_beverages"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralSnacks                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_snacks"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSaltySnacks                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "salty_snacks"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAlternativeSnacks                                              CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "alternative_snacks"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSweetSnacksPackaged                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "sweet_snacks_packaged"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralCandy                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_candy"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFluidMilkProducts                                              CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "fluid_milk_products"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedIceCreamNovelties                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_ice_cream_novelties"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherDairy                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "other_dairy"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesEdible                                                CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "groceries_edible"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesNonEdible                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "groceries_non_edible"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesPerishable                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "groceries_perishable"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBreadPackaged                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "bread_packaged"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFrozenFoods                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "frozen_foods"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralAlcohol                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_alcohol"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBeerNonAlcoholic                                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "beer_non_alcoholic"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWine                                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "wine"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLiquor                                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "liquor"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDeli                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_deli"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedSandwichesDeliProducts                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_sandwiches_deli_products"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePreparedFoods                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "prepared_foods"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeliItems                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "deli_items"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralFoodservice                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_foodservice"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralLottery                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_lottery"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryInstant                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_instant"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryOnline                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_online"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryOther                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_other"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralMoneyOrder                                              CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_money_order"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderVendorPayment                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_vendor_payment"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderPayrollCheck                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_payroll_check"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderGiftCertificate                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_gift_certificate"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRefundCheck                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_refund_check"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderOfficialCheck                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_official_check"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRebateCheck                                          CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_rebate_check"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderDividendCheck                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_dividend_check"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderUtilityCheck                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_utility_check"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralStoreService                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_store_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeHomeDelivery                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "home_delivery"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePrepaidCardsPurchase                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "prepaid_cards_purchase"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePrepaidCardsActivationRecharge                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "prepaid_cards_activation_recharge"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMembershipLoyalty                                              CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "membership_loyalty"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPublications                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_publications"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePinActivatePrepaidCard                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "pin_activate_prepaid_card"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePinReturnPrepaidCard                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "pin_return_prepaid_card"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeEnableDeviceHandsetUnlock                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "enable_device_handset_unlock"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDisableDeviceHandsetLock                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "disable_device_handset_lock"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardActivate                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "third_party_prepaid_card_activate"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardReload                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "third_party_prepaid_card_reload"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardActivate                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "financial_prepaid_card_activate"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardReload                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "financial_prepaid_card_reload"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardActivate                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "proprietary_prepaid_card_activate"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardReload                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "proprietary_prepaid_card_reload"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeActivate                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_purpose_activate"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeReload                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_purpose_reload"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRealTimeRecharge                                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "real_time_recharge"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWirelessRealTimeRecharge                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "wireless_real_time_recharge"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSinglePayeeBillPay                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "single_payee_bill_pay"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMultiplePayeeBillPay                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "multiple_payee_bill_pay"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedDieselExhaustFluid                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_diesel_exhaust_fluid"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedB99                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_b99"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedB100                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_b100"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedAdditive                                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_additive"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedKerosene                                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_kerosene"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedPropane                                                CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_propane"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousPackagedFuels                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_packaged_fuels"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineService                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "marine_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineLabor                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "marine_labor"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineWorkOrder                                                CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "marine_work_order"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLaunchFee                                                      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "launch_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSlipRental                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "slip_rental"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousMarineProductsServices                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_marine_products_services"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeScales                                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "scales"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeShower                                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "shower"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRepair                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tire_repair"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLodging                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lodging"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWashOut                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "wash_out"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTrailerWash                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "trailer_wash"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRecreationalVehicleDumpFee                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "recreational_vehicle_dump_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeElectricVehicleChargingFee                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "electric_vehicle_charging_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeElectricVehicleBatteryExchanges                                CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "electric_vehicle_battery_exchanges"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTollPayments                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "toll_payments"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSelfServiceCarWash                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "self_service_car_wash"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCarCareDetailing                                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "car_care_detailing"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCannabidiol                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cannabidiol"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDiscount                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "discount"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCoupon                                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "coupon"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutInstant                                           CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_instant"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOnline                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_online"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOther                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_other"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSplitTender                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "split_tender"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTaxDiscountForgiven                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tax_discount_forgiven"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLocalDiscount                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "local_discount"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "point_of_sale_loyalty_reserved_discount"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBottleDepositRefund                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "bottle_deposit_refund"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousNegativeAdministrative                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_negative_administrative"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTax                                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tax"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCashBack                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cash_back"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCashBackFee                                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cash_back_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFee                                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "fee"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationTax                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_aviation_tax"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "canadian_goods_and_services_tax_or_harmonized_sales_tax_or_value_added_tax"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax      CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "canadian_provincial_sales_tax_or_quebec_sales_tax_or_value_added_tax"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSwtRateCanadian                                                CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "swt_rate_canadian"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeJetFederalExciseTax                                            CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "jet_federal_excise_tax"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAviationGasolineFederalExciseTax                               CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aviation_gasoline_federal_excise_tax"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCharity                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "charity"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGratuity                                                       CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "gratuity"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBottleDeposit                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "bottle_deposit"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAdministrative                                    CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_administrative"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralMerchandise                                             CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_merchandise"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralIce                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_ice"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralTobacco                                                 CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_tobacco"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCigarettes                                                     CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cigarettes"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTobaccoOther                                                   CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tobacco_other"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPackagedBeverage                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_packaged_beverage"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedBeveragesNonAlcoholic                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_beverages_non_alcoholic"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedJuice                                                  CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_juice"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherPackagedBeverages                                         CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "other_packaged_beverages"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeUnknown                                                        CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode = "unknown"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMotorOil, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOilChange, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeEngineService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTransmissionService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBrakeService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRepairs, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTiresBatteriesAndAccessories, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTires, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBatteries, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleAccessories, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleGlass, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCarWash, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeIcing, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeHangarFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLandingFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRampFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCallOutFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftRental, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeInstructionFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationProductsServices, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlightPlanningFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWeatherFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCharterFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftGroundHauling, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCommunicationFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftCleaning, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCargoHandling, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftAccessories, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAvionics, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftMaintenance, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftFuelAdditive, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCatering, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralHealthBeautyCare, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralGrocery, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSoda, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBeerAlcoholic, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDairy, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneous, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSalesTax, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeStorage, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftGroundPowerUnit, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftLabor, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftWorkOrder, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTransportation, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlightPlansWeatherBrief, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePilotSupplies, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftParkingFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftTieDownFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftSanitationFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftParts, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOxygen, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeFuel, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeReService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeStaticDissipaterAdditive, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCorrosionInhibitor, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirportFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOvertimeFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeItBladder, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroundEquipmentServiceFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSecureFees, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlowFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralAutomotiveMerchandise, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOilFilter, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWorkOrder, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAntiFreeze, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWasherFluid, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBrakeFluid, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFederalExciseTaxTires, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRotation, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLube, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeInspection, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLabor, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTowing, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRoadService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleParts, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePreventativeMaintenance, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirConditioningService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeExhaustService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBodyWork, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSyntheticOil, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLamps, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWipers, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeHoses, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeServicePackage, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleParking, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTruckTankCleaning, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherLubricants, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleRental, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirFilter, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehiclePreparation, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFuelSystem, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousVehicleProductsServices, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDispensedBeverage, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeHotDispensedBeverages, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeColdDispensedBeverages, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFrozenDispensedBeverages, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherDispensedBeverages, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralSnacks, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSaltySnacks, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAlternativeSnacks, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSweetSnacksPackaged, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralCandy, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFluidMilkProducts, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedIceCreamNovelties, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherDairy, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesEdible, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesNonEdible, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesPerishable, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBreadPackaged, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFrozenFoods, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralAlcohol, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBeerNonAlcoholic, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWine, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLiquor, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDeli, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedSandwichesDeliProducts, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePreparedFoods, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeliItems, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralFoodservice, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralLottery, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryInstant, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryOnline, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryOther, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralMoneyOrder, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderVendorPayment, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderPayrollCheck, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderGiftCertificate, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRefundCheck, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderOfficialCheck, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRebateCheck, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderDividendCheck, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderUtilityCheck, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralStoreService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeHomeDelivery, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePrepaidCardsPurchase, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePrepaidCardsActivationRecharge, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMembershipLoyalty, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPublications, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePinActivatePrepaidCard, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePinReturnPrepaidCard, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeEnableDeviceHandsetUnlock, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDisableDeviceHandsetLock, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardActivate, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardReload, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardActivate, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardReload, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardActivate, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardReload, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeActivate, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeReload, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRealTimeRecharge, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWirelessRealTimeRecharge, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSinglePayeeBillPay, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMultiplePayeeBillPay, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedDieselExhaustFluid, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedB99, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedB100, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedAdditive, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedKerosene, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedPropane, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousPackagedFuels, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineService, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineLabor, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineWorkOrder, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLaunchFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSlipRental, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousMarineProductsServices, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeScales, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeShower, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRepair, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLodging, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeWashOut, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTrailerWash, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeRecreationalVehicleDumpFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeElectricVehicleChargingFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeElectricVehicleBatteryExchanges, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTollPayments, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSelfServiceCarWash, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCarCareDetailing, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCannabidiol, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeDiscount, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCoupon, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutInstant, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOnline, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOther, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSplitTender, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTaxDiscountForgiven, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeLocalDiscount, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBottleDepositRefund, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousNegativeAdministrative, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTax, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCashBack, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCashBackFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeFee, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationTax, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeSwtRateCanadian, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeJetFederalExciseTax, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeAviationGasolineFederalExciseTax, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCharity, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGratuity, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeBottleDeposit, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAdministrative, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralMerchandise, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralIce, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralTobacco, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeCigarettes, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeTobaccoOther, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPackagedBeverage, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedBeveragesNonAlcoholic, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedJuice, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherPackagedBeverages, CardPaymentElementsCardSettlementPurchaseDetailsFleetNonFuelProductCodeUnknown:
		return true
	}
	return false
}

// The type of fleet purchase.
type CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseType string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseTypeFuelPurchase                      CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseType = "fuel_purchase"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseTypeNonFuelPurchase                   CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseType = "non_fuel_purchase"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseTypeFuelAndNonFuelPurchase            CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseType = "fuel_and_non_fuel_purchase"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseType = "fuel_purchase_with_multiple_fuel_types"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseTypeFuelPurchase, CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseTypeNonFuelPurchase, CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseTypeFuelAndNonFuelPurchase, CardPaymentElementsCardSettlementPurchaseDetailsFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes:
		return true
	}
	return false
}

// The type of service provided.
type CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceType string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceTypeFullService       CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceType = "full_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceTypeSelfService       CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceType = "self_service"
	CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceTypeHighSpeedDispense CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceType = "high_speed_dispense"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceTypeFullService, CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceTypeSelfService, CardPaymentElementsCardSettlementPurchaseDetailsFleetServiceTypeHighSpeedDispense:
		return true
	}
	return false
}

// Fields specific to lodging.
type CardPaymentElementsCardSettlementPurchaseDetailsLodging struct {
	// Date the customer checked in.
	CheckInDate time.Time `json:"check_in_date" api:"required,nullable" format:"date"`
	// Daily rate being charged for the room.
	DailyRoomRateAmount int64 `json:"daily_room_rate_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily room
	// rate.
	DailyRoomRateCurrency string `json:"daily_room_rate_currency" api:"required,nullable"`
	// Additional charges (phone, late check-out, etc.) being billed.
	ExtraCharges CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges `json:"extra_charges" api:"required,nullable"`
	// Folio cash advances for the room.
	FolioCashAdvancesAmount int64 `json:"folio_cash_advances_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the folio cash
	// advances.
	FolioCashAdvancesCurrency string `json:"folio_cash_advances_currency" api:"required,nullable"`
	// Food and beverage charges for the room.
	FoodBeverageChargesAmount int64 `json:"food_beverage_charges_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the food and
	// beverage charges.
	FoodBeverageChargesCurrency string `json:"food_beverage_charges_currency" api:"required,nullable"`
	// Indicator that the cardholder is being billed for a reserved room that was not
	// actually used.
	NoShowIndicator CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator `json:"no_show_indicator" api:"required,nullable"`
	// Prepaid expenses being charged for the room.
	PrepaidExpensesAmount int64 `json:"prepaid_expenses_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the prepaid
	// expenses.
	PrepaidExpensesCurrency string `json:"prepaid_expenses_currency" api:"required,nullable"`
	// Number of nights the room was rented.
	RoomNights int64 `json:"room_nights" api:"required,nullable"`
	// Total room tax being charged.
	TotalRoomTaxAmount int64 `json:"total_room_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total room
	// tax.
	TotalRoomTaxCurrency string `json:"total_room_tax_currency" api:"required,nullable"`
	// Total tax being charged for the room.
	TotalTaxAmount int64 `json:"total_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total tax
	// assessed.
	TotalTaxCurrency string                                                      `json:"total_tax_currency" api:"required,nullable"`
	JSON             cardPaymentElementsCardSettlementPurchaseDetailsLodgingJSON `json:"-"`
}

// cardPaymentElementsCardSettlementPurchaseDetailsLodgingJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardSettlementPurchaseDetailsLodging]
type cardPaymentElementsCardSettlementPurchaseDetailsLodgingJSON struct {
	CheckInDate                 apijson.Field
	DailyRoomRateAmount         apijson.Field
	DailyRoomRateCurrency       apijson.Field
	ExtraCharges                apijson.Field
	FolioCashAdvancesAmount     apijson.Field
	FolioCashAdvancesCurrency   apijson.Field
	FoodBeverageChargesAmount   apijson.Field
	FoodBeverageChargesCurrency apijson.Field
	NoShowIndicator             apijson.Field
	PrepaidExpensesAmount       apijson.Field
	PrepaidExpensesCurrency     apijson.Field
	RoomNights                  apijson.Field
	TotalRoomTaxAmount          apijson.Field
	TotalRoomTaxCurrency        apijson.Field
	TotalTaxAmount              apijson.Field
	TotalTaxCurrency            apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementPurchaseDetailsLodging) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementPurchaseDetailsLodgingJSON) RawJSON() string {
	return r.raw
}

// Additional charges (phone, late check-out, etc.) being billed.
type CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesNoExtraCharge CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "no_extra_charge"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesRestaurant    CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "restaurant"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesGiftShop      CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "gift_shop"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesMiniBar       CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "mini_bar"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesTelephone     CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "telephone"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesOther         CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "other"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesLaundry       CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "laundry"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesNoExtraCharge, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesRestaurant, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesGiftShop, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesMiniBar, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesTelephone, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesOther, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesLaundry:
		return true
	}
	return false
}

// Indicator that the cardholder is being billed for a reserved room that was not
// actually used.
type CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicatorNotApplicable CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator = "not_applicable"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicatorNoShow        CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator = "no_show"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicatorNotApplicable, CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicatorNoShow:
		return true
	}
	return false
}

// The format of the purchase identifier.
type CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatFreeText                         CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "free_text"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatOrderNumber                      CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "order_number"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber            CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "rental_agreement_number"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber                 CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "hotel_folio_number"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber                    CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "invoice_number"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatVisaRecurrentReferenceIdentifier CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "visa_recurrent_reference_identifier"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatFreeText, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatOrderNumber, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatVisaRecurrentReferenceIdentifier:
		return true
	}
	return false
}

// Fields specific to travel.
type CardPaymentElementsCardSettlementPurchaseDetailsTravel struct {
	// Ancillary purchases in addition to the airfare.
	Ancillary CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillary `json:"ancillary" api:"required,nullable"`
	// Indicates the computerized reservation system used to book the ticket.
	ComputerizedReservationSystem string `json:"computerized_reservation_system" api:"required,nullable"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator `json:"credit_reason_indicator" api:"required,nullable"`
	// Date of departure.
	DepartureDate time.Time `json:"departure_date" api:"required,nullable" format:"date"`
	// Code for the originating city or airport.
	OriginationCityAirportCode string `json:"origination_city_airport_code" api:"required,nullable"`
	// Name of the passenger.
	PassengerName string `json:"passenger_name" api:"required,nullable"`
	// Indicates whether this ticket is non-refundable.
	RestrictedTicketIndicator CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator `json:"restricted_ticket_indicator" api:"required,nullable"`
	// Indicates why a ticket was changed.
	TicketChangeIndicator CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator `json:"ticket_change_indicator" api:"required,nullable"`
	// Ticket number.
	TicketNumber string `json:"ticket_number" api:"required,nullable"`
	// Code for the travel agency if the ticket was issued by a travel agency.
	TravelAgencyCode string `json:"travel_agency_code" api:"required,nullable"`
	// Name of the travel agency if the ticket was issued by a travel agency.
	TravelAgencyName string `json:"travel_agency_name" api:"required,nullable"`
	// Fields specific to each leg of the journey.
	TripLegs []CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLeg `json:"trip_legs" api:"required,nullable"`
	JSON     cardPaymentElementsCardSettlementPurchaseDetailsTravelJSON      `json:"-"`
}

// cardPaymentElementsCardSettlementPurchaseDetailsTravelJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardSettlementPurchaseDetailsTravel]
type cardPaymentElementsCardSettlementPurchaseDetailsTravelJSON struct {
	Ancillary                     apijson.Field
	ComputerizedReservationSystem apijson.Field
	CreditReasonIndicator         apijson.Field
	DepartureDate                 apijson.Field
	OriginationCityAirportCode    apijson.Field
	PassengerName                 apijson.Field
	RestrictedTicketIndicator     apijson.Field
	TicketChangeIndicator         apijson.Field
	TicketNumber                  apijson.Field
	TravelAgencyCode              apijson.Field
	TravelAgencyName              apijson.Field
	TripLegs                      apijson.Field
	raw                           string
	ExtraFields                   map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementPurchaseDetailsTravel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementPurchaseDetailsTravelJSON) RawJSON() string {
	return r.raw
}

// Ancillary purchases in addition to the airfare.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillary struct {
	// If this purchase has a connection or relationship to another purchase, such as a
	// baggage fee for a passenger transport ticket, this field should contain the
	// ticket document number for the other purchase.
	ConnectedTicketDocumentNumber string `json:"connected_ticket_document_number" api:"required,nullable"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator `json:"credit_reason_indicator" api:"required,nullable"`
	// Name of the passenger or description of the ancillary purchase.
	PassengerNameOrDescription string `json:"passenger_name_or_description" api:"required,nullable"`
	// Additional travel charges, such as baggage fees.
	Services []CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryService `json:"services" api:"required"`
	// Ticket document number.
	TicketDocumentNumber string                                                              `json:"ticket_document_number" api:"required,nullable"`
	JSON                 cardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryJSON `json:"-"`
}

// cardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillary]
type cardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryJSON struct {
	ConnectedTicketDocumentNumber apijson.Field
	CreditReasonIndicator         apijson.Field
	PassengerNameOrDescription    apijson.Field
	Services                      apijson.Field
	TicketDocumentNumber          apijson.Field
	raw                           string
	ExtraFields                   map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillary) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryJSON) RawJSON() string {
	return r.raw
}

// Indicates the reason for a credit to the cardholder.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit                                                        CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "no_credit"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther                                                           CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "other"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther:
		return true
	}
	return false
}

type CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryService struct {
	// Category of the ancillary service.
	Category CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory `json:"category" api:"required,nullable"`
	// Sub-category of the ancillary service, free-form.
	SubCategory string                                                                     `json:"sub_category" api:"required,nullable"`
	JSON        cardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServiceJSON `json:"-"`
}

// cardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServiceJSON
// contains the JSON metadata for the struct
// [CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryService]
type cardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServiceJSON struct {
	Category    apijson.Field
	SubCategory apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryService) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServiceJSON) RawJSON() string {
	return r.raw
}

// Category of the ancillary service.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryNone                  CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "none"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBundledService        CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "bundled_service"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee            CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "baggage_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryChangeFee             CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "change_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCargo                 CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "cargo"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset          CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "carbon_offset"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer         CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "frequent_flyer"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGiftCard              CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "gift_card"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport       CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "ground_transport"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "in_flight_entertainment"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryLounge                CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "lounge"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMedical               CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "medical"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage          CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "meal_beverage"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryOther                 CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "other"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee    CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "passenger_assist_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPets                  CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "pets"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategorySeatFees              CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "seat_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStandby               CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "standby"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryServiceFee            CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "service_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStore                 CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "store"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryTravelService         CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "travel_service"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel   CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "unaccompanied_travel"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUpgrades              CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "upgrades"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryWifi                  CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "wifi"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryNone, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBundledService, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryChangeFee, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCargo, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGiftCard, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryLounge, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMedical, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryOther, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPets, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategorySeatFees, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStandby, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryServiceFee, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStore, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryTravelService, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUpgrades, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryWifi:
		return true
	}
	return false
}

// Indicates the reason for a credit to the cardholder.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorNoCredit                                                        CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "no_credit"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation                                       CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorOther                                                           CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "other"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket                                    CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "partial_refund_of_airline_ticket"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorNoCredit, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorOther, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket:
		return true
	}
	return false
}

// Indicates whether this ticket is non-refundable.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions                CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator = "no_restrictions"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator = "restricted_non_refundable_ticket"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions, CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket:
		return true
	}
	return false
}

// Indicates why a ticket was changed.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNone                   CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "none"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "change_to_existing_ticket"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNewTicket              CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "new_ticket"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNone, CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket, CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNewTicket:
		return true
	}
	return false
}

type CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLeg struct {
	// Carrier code (e.g., United Airlines, Jet Blue, etc.).
	CarrierCode string `json:"carrier_code" api:"required,nullable"`
	// Code for the destination city or airport.
	DestinationCityAirportCode string `json:"destination_city_airport_code" api:"required,nullable"`
	// Fare basis code.
	FareBasisCode string `json:"fare_basis_code" api:"required,nullable"`
	// Flight number.
	FlightNumber string `json:"flight_number" api:"required,nullable"`
	// Service class (e.g., first class, business class, etc.).
	ServiceClass string `json:"service_class" api:"required,nullable"`
	// Indicates whether a stopover is allowed on this ticket.
	StopOverCode CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode `json:"stop_over_code" api:"required,nullable"`
	JSON         cardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegJSON          `json:"-"`
}

// cardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLeg]
type cardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegJSON struct {
	CarrierCode                apijson.Field
	DestinationCityAirportCode apijson.Field
	FareBasisCode              apijson.Field
	FlightNumber               apijson.Field
	ServiceClass               apijson.Field
	StopOverCode               apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLeg) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegJSON) RawJSON() string {
	return r.raw
}

// Indicates whether a stopover is allowed on this ticket.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeNone               CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "none"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed    CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_allowed"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_not_allowed"
)

func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeNone, CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed, CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed:
		return true
	}
	return false
}

type CardPaymentElementsCardSettlementSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardSettlementSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardSettlementSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                         `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardSettlementSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardSettlementSchemeFeeJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardSettlementSchemeFee]
type cardPaymentElementsCardSettlementSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardSettlementSchemeFeesCurrency string

const (
	CardPaymentElementsCardSettlementSchemeFeesCurrencyUsd CardPaymentElementsCardSettlementSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardSettlementSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardSettlementSchemeFeesFeeType string

const (
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardSettlementSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardSettlementSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardSettlementSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardSettlementSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardSettlementSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardSettlementSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// Surcharge amount details, if applicable. The amount is positive if the surcharge
// is added to the overall transaction amount (surcharge), and negative if the
// surcharge is deducted from the overall transaction amount (discount).
type CardPaymentElementsCardSettlementSurcharge struct {
	// The surcharge amount in the minor unit of the transaction's settlement currency.
	Amount int64 `json:"amount" api:"required"`
	// The surcharge amount in the minor unit of the transaction's presentment
	// currency.
	PresentmentAmount int64                                          `json:"presentment_amount" api:"required"`
	JSON              cardPaymentElementsCardSettlementSurchargeJSON `json:"-"`
}

// cardPaymentElementsCardSettlementSurchargeJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardSettlementSurcharge]
type cardPaymentElementsCardSettlementSurchargeJSON struct {
	Amount            apijson.Field
	PresentmentAmount apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CardPaymentElementsCardSettlementSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardSettlementSurchargeJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `card_settlement`.
type CardPaymentElementsCardSettlementType string

const (
	CardPaymentElementsCardSettlementTypeCardSettlement CardPaymentElementsCardSettlementType = "card_settlement"
)

func (r CardPaymentElementsCardSettlementType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementTypeCardSettlement:
		return true
	}
	return false
}

// An Inbound Card Validation object. This field will be present in the JSON
// response if and only if `category` is equal to `card_validation`. Inbound Card
// Validations are requests from a merchant to verify that a card number and
// optionally its address and/or Card Verification Value are valid.
type CardPaymentElementsCardValidation struct {
	// The Card Validation identifier.
	ID string `json:"id" api:"required"`
	// Whether this authorization was approved by Increase, the card network through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardValidationActioner `json:"actioner" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardValidationAdditionalAmounts `json:"additional_amounts" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency CardPaymentElementsCardValidationCurrency `json:"currency" api:"required"`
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
	NetworkDetails CardPaymentElementsCardValidationNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardValidationNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// If the authorization was made in-person with a physical card, the Physical Card
	// that was used.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The scheme fees associated with this card validation.
	SchemeFees []CardPaymentElementsCardValidationSchemeFee `json:"scheme_fees" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `inbound_card_validation`.
	Type CardPaymentElementsCardValidationType `json:"type" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardValidationVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                        `json:"-" api:"extrafields"`
	JSON         cardPaymentElementsCardValidationJSON         `json:"-"`
}

// cardPaymentElementsCardValidationJSON contains the JSON metadata for the struct
// [CardPaymentElementsCardValidation]
type cardPaymentElementsCardValidationJSON struct {
	ID                   apijson.Field
	Actioner             apijson.Field
	AdditionalAmounts    apijson.Field
	CardPaymentID        apijson.Field
	Currency             apijson.Field
	DigitalWalletTokenID apijson.Field
	MerchantAcceptorID   apijson.Field
	MerchantCategoryCode apijson.Field
	MerchantCity         apijson.Field
	MerchantCountry      apijson.Field
	MerchantDescriptor   apijson.Field
	MerchantPostalCode   apijson.Field
	MerchantState        apijson.Field
	NetworkDetails       apijson.Field
	NetworkIdentifiers   apijson.Field
	NetworkRiskScore     apijson.Field
	PhysicalCardID       apijson.Field
	RealTimeDecisionID   apijson.Field
	SchemeFees           apijson.Field
	TerminalID           apijson.Field
	Type                 apijson.Field
	Verification         apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationJSON) RawJSON() string {
	return r.raw
}

// Whether this authorization was approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardValidationActioner string

const (
	CardPaymentElementsCardValidationActionerUser     CardPaymentElementsCardValidationActioner = "user"
	CardPaymentElementsCardValidationActionerIncrease CardPaymentElementsCardValidationActioner = "increase"
	CardPaymentElementsCardValidationActionerNetwork  CardPaymentElementsCardValidationActioner = "network"
)

func (r CardPaymentElementsCardValidationActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationActionerUser, CardPaymentElementsCardValidationActionerIncrease, CardPaymentElementsCardValidationActionerNetwork:
		return true
	}
	return false
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type CardPaymentElementsCardValidationAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic CardPaymentElementsCardValidationAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental CardPaymentElementsCardValidationAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original CardPaymentElementsCardValidationAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription CardPaymentElementsCardValidationAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge CardPaymentElementsCardValidationAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative CardPaymentElementsCardValidationAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare CardPaymentElementsCardValidationAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit CardPaymentElementsCardValidationAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown CardPaymentElementsCardValidationAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision CardPaymentElementsCardValidationAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   cardPaymentElementsCardValidationAdditionalAmountsJSON   `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardValidationAdditionalAmounts]
type cardPaymentElementsCardValidationAdditionalAmountsJSON struct {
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

func (r *CardPaymentElementsCardValidationAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type CardPaymentElementsCardValidationAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsClinicJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsClinicJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsClinic]
type cardPaymentElementsCardValidationAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type CardPaymentElementsCardValidationAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsDentalJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsDentalJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsDental]
type cardPaymentElementsCardValidationAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type CardPaymentElementsCardValidationAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                         `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsOriginalJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsOriginalJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsOriginal]
type cardPaymentElementsCardValidationAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardValidationAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                             `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsPrescriptionJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsPrescriptionJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsPrescription]
type cardPaymentElementsCardValidationAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type CardPaymentElementsCardValidationAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                          `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsSurchargeJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsSurchargeJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsSurcharge]
type cardPaymentElementsCardValidationAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardValidationAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsTotalCumulativeJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsTotalCumulative]
type cardPaymentElementsCardValidationAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type CardPaymentElementsCardValidationAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsTotalHealthcareJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsTotalHealthcare]
type cardPaymentElementsCardValidationAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type CardPaymentElementsCardValidationAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsTransitJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsTransitJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsTransit]
type cardPaymentElementsCardValidationAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type CardPaymentElementsCardValidationAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                        `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsUnknownJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsUnknownJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsUnknown]
type cardPaymentElementsCardValidationAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type CardPaymentElementsCardValidationAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     cardPaymentElementsCardValidationAdditionalAmountsVisionJSON `json:"-"`
}

// cardPaymentElementsCardValidationAdditionalAmountsVisionJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardValidationAdditionalAmountsVision]
type cardPaymentElementsCardValidationAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type CardPaymentElementsCardValidationCurrency string

const (
	CardPaymentElementsCardValidationCurrencyUsd CardPaymentElementsCardValidationCurrency = "USD"
)

func (r CardPaymentElementsCardValidationCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationCurrencyUsd:
		return true
	}
	return false
}

// Fields specific to the `network`.
type CardPaymentElementsCardValidationNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardValidationNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse CardPaymentElementsCardValidationNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa CardPaymentElementsCardValidationNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON cardPaymentElementsCardValidationNetworkDetailsJSON `json:"-"`
}

// cardPaymentElementsCardValidationNetworkDetailsJSON contains the JSON metadata
// for the struct [CardPaymentElementsCardValidationNetworkDetails]
type cardPaymentElementsCardValidationNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type CardPaymentElementsCardValidationNetworkDetailsCategory string

const (
	CardPaymentElementsCardValidationNetworkDetailsCategoryVisa  CardPaymentElementsCardValidationNetworkDetailsCategory = "visa"
	CardPaymentElementsCardValidationNetworkDetailsCategoryPulse CardPaymentElementsCardValidationNetworkDetailsCategory = "pulse"
)

func (r CardPaymentElementsCardValidationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsCategoryVisa, CardPaymentElementsCardValidationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type CardPaymentElementsCardValidationNetworkDetailsPulse struct {
	JSON cardPaymentElementsCardValidationNetworkDetailsPulseJSON `json:"-"`
}

// cardPaymentElementsCardValidationNetworkDetailsPulseJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardValidationNetworkDetailsPulse]
type cardPaymentElementsCardValidationNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type CardPaymentElementsCardValidationNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet CardPaymentElementsCardValidationNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    cardPaymentElementsCardValidationNetworkDetailsVisaJSON                    `json:"-"`
}

// cardPaymentElementsCardValidationNetworkDetailsVisaJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardValidationNetworkDetailsVisa]
type cardPaymentElementsCardValidationNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type CardPaymentElementsCardValidationNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                        `json:"odometer_reading" api:"required,nullable"`
	JSON            cardPaymentElementsCardValidationNetworkDetailsVisaFleetJSON `json:"-"`
}

// cardPaymentElementsCardValidationNetworkDetailsVisaFleetJSON contains the JSON
// metadata for the struct
// [CardPaymentElementsCardValidationNetworkDetailsVisaFleet]
type cardPaymentElementsCardValidationNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type CardPaymentElementsCardValidationNetworkIdentifiers struct {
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
	JSON          cardPaymentElementsCardValidationNetworkIdentifiersJSON `json:"-"`
}

// cardPaymentElementsCardValidationNetworkIdentifiersJSON contains the JSON
// metadata for the struct [CardPaymentElementsCardValidationNetworkIdentifiers]
type cardPaymentElementsCardValidationNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

type CardPaymentElementsCardValidationSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardValidationSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardValidationSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                         `json:"variable_rate" api:"required,nullable"`
	JSON         cardPaymentElementsCardValidationSchemeFeeJSON `json:"-"`
}

// cardPaymentElementsCardValidationSchemeFeeJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardValidationSchemeFee]
type cardPaymentElementsCardValidationSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardValidationSchemeFeesCurrency string

const (
	CardPaymentElementsCardValidationSchemeFeesCurrencyUsd CardPaymentElementsCardValidationSchemeFeesCurrency = "USD"
)

func (r CardPaymentElementsCardValidationSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type CardPaymentElementsCardValidationSchemeFeesFeeType string

const (
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	CardPaymentElementsCardValidationSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardValidationSchemeFeesFeeType = "pulse_switch_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypePulseSwitchFeeCredit                              CardPaymentElementsCardValidationSchemeFeesFeeType = "pulse_switch_fee_credit"
	CardPaymentElementsCardValidationSchemeFeesFeeTypePulseTokenizationFee                              CardPaymentElementsCardValidationSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r CardPaymentElementsCardValidationSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAtmCashDepositDomestic, CardPaymentElementsCardValidationSchemeFeesFeeTypePulseSwitchFee, CardPaymentElementsCardValidationSchemeFeesFeeTypePulseSwitchFeeCredit, CardPaymentElementsCardValidationSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `inbound_card_validation`.
type CardPaymentElementsCardValidationType string

const (
	CardPaymentElementsCardValidationTypeInboundCardValidation CardPaymentElementsCardValidationType = "inbound_card_validation"
)

func (r CardPaymentElementsCardValidationType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationTypeInboundCardValidation:
		return true
	}
	return false
}

// Fields related to verification of cardholder-provided values.
type CardPaymentElementsCardValidationVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardValidationVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardValidationVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName CardPaymentElementsCardValidationVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           cardPaymentElementsCardValidationVerificationJSON           `json:"-"`
}

// cardPaymentElementsCardValidationVerificationJSON contains the JSON metadata for
// the struct [CardPaymentElementsCardValidationVerification]
type cardPaymentElementsCardValidationVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardValidationVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardValidationVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardValidationVerificationCardVerificationCodeJSON   `json:"-"`
}

// cardPaymentElementsCardValidationVerificationCardVerificationCodeJSON contains
// the JSON metadata for the struct
// [CardPaymentElementsCardValidationVerificationCardVerificationCode]
type cardPaymentElementsCardValidationVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type CardPaymentElementsCardValidationVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardValidationVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardValidationVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardValidationVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardValidationVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardValidationVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardValidationVerificationCardVerificationCodeResult = "no_match"
)

func (r CardPaymentElementsCardValidationVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardValidationVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardValidationVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardValidationVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardValidationVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   cardPaymentElementsCardValidationVerificationCardholderAddressJSON   `json:"-"`
}

// cardPaymentElementsCardValidationVerificationCardholderAddressJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardValidationVerificationCardholderAddress]
type cardPaymentElementsCardValidationVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type CardPaymentElementsCardValidationVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardValidationVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardValidationVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardValidationVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardValidationVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultMatch                            CardPaymentElementsCardValidationVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardValidationVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardValidationVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r CardPaymentElementsCardValidationVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardValidationVerificationCardholderAddressResultMatch, CardPaymentElementsCardValidationVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type CardPaymentElementsCardValidationVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                          `json:"provided_middle_name" api:"required,nullable"`
	JSON               cardPaymentElementsCardValidationVerificationCardholderNameJSON `json:"-"`
}

// cardPaymentElementsCardValidationVerificationCardholderNameJSON contains the
// JSON metadata for the struct
// [CardPaymentElementsCardValidationVerificationCardholderName]
type cardPaymentElementsCardValidationVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CardPaymentElementsCardValidationVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsCardValidationVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// If the category of this Transaction source is equal to `other`, this field will
// contain an empty object, otherwise it will contain null.
type CardPaymentElementsOther struct {
	JSON cardPaymentElementsOtherJSON `json:"-"`
}

// cardPaymentElementsOtherJSON contains the JSON metadata for the struct
// [CardPaymentElementsOther]
type cardPaymentElementsOtherJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardPaymentElementsOther) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentElementsOtherJSON) RawJSON() string {
	return r.raw
}

// The summarized state of this card payment.
type CardPaymentState struct {
	// The total authorized amount in the minor unit of the transaction's currency. For
	// dollars, for example, this is cents.
	AuthorizedAmount int64 `json:"authorized_amount" api:"required"`
	// The total amount from fuel confirmations in the minor unit of the transaction's
	// currency. For dollars, for example, this is cents.
	FuelConfirmedAmount int64 `json:"fuel_confirmed_amount" api:"required"`
	// The total incrementally updated authorized amount in the minor unit of the
	// transaction's currency. For dollars, for example, this is cents.
	IncrementedAmount int64 `json:"incremented_amount" api:"required"`
	// The total refund authorized amount in the minor unit of the transaction's
	// currency. For dollars, for example, this is cents.
	RefundAuthorizedAmount int64 `json:"refund_authorized_amount" api:"required"`
	// The total refunded amount in the minor unit of the transaction's currency. For
	// dollars, for example, this is cents.
	RefundedAmount int64 `json:"refunded_amount" api:"required"`
	// The total reversed amount in the minor unit of the transaction's currency. For
	// dollars, for example, this is cents.
	ReversedAmount int64 `json:"reversed_amount" api:"required"`
	// The total settled amount in the minor unit of the transaction's currency. For
	// dollars, for example, this is cents.
	SettledAmount int64                `json:"settled_amount" api:"required"`
	JSON          cardPaymentStateJSON `json:"-"`
}

// cardPaymentStateJSON contains the JSON metadata for the struct
// [CardPaymentState]
type cardPaymentStateJSON struct {
	AuthorizedAmount       apijson.Field
	FuelConfirmedAmount    apijson.Field
	IncrementedAmount      apijson.Field
	RefundAuthorizedAmount apijson.Field
	RefundedAmount         apijson.Field
	ReversedAmount         apijson.Field
	SettledAmount          apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *CardPaymentState) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPaymentStateJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `card_payment`.
type CardPaymentType string

const (
	CardPaymentTypeCardPayment CardPaymentType = "card_payment"
)

func (r CardPaymentType) IsKnown() bool {
	switch r {
	case CardPaymentTypeCardPayment:
		return true
	}
	return false
}

type CardPaymentListParams struct {
	// Filter Card Payments to ones belonging to the specified Account.
	AccountID param.Field[string] `query:"account_id"`
	// Filter Card Payments to ones belonging to the specified Card.
	CardID    param.Field[string]                         `query:"card_id"`
	CreatedAt param.Field[CardPaymentListParamsCreatedAt] `query:"created_at"`
	// Return the page of entries after this one.
	Cursor param.Field[string] `query:"cursor"`
	// Limit the size of the list that is returned. The default (and maximum) is 100
	// objects.
	//
	// Defaults to `100`.
	Limit param.Field[int64] `query:"limit"`
}

// URLQuery serializes [CardPaymentListParams]'s query parameters as `url.Values`.
func (r CardPaymentListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type CardPaymentListParamsCreatedAt struct {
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

// URLQuery serializes [CardPaymentListParamsCreatedAt]'s query parameters as
// `url.Values`.
func (r CardPaymentListParamsCreatedAt) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}
