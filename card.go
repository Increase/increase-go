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

// CardService contains methods and other services that help with interacting with
// the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCardService] method instead.
type CardService struct {
	Options []option.RequestOption
}

// NewCardService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewCardService(opts ...option.RequestOption) (r *CardService) {
	r = &CardService{}
	r.Options = opts
	return
}

// Create a Card
func (r *CardService) New(ctx context.Context, body CardNewParams, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "cards"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a Card
func (r *CardService) Get(ctx context.Context, cardID string, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardID == "" {
		err = errors.New("missing required card_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update a Card
func (r *CardService) Update(ctx context.Context, cardID string, body CardUpdateParams, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardID == "" {
		err = errors.New("missing required card_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List Cards
func (r *CardService) List(ctx context.Context, query CardListParams, opts ...option.RequestOption) (res *pagination.Page[Card], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "cards"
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

// List Cards
func (r *CardService) ListAutoPaging(ctx context.Context, query CardListParams, opts ...option.RequestOption) *pagination.PageAutoPager[Card] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Create an iframe URL for a Card to display the card details. More details about
// styling and usage can be found in the
// [documentation](/documentation/embedded-card-component).
func (r *CardService) NewDetailsIframe(ctx context.Context, cardID string, body CardNewDetailsIframeParams, opts ...option.RequestOption) (res *CardIframeURL, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardID == "" {
		err = errors.New("missing required card_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/create_details_iframe", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Create a short-lived token that authorizes
// [Card Elements](/documentation/card-elements) to render the details of a Card in
// your frontend. Mint the token on your server and pass it to the browser; the
// token is valid for one hour and is scoped to a single Card.
func (r *CardService) NewDetailsToken(ctx context.Context, cardID string, opts ...option.RequestOption) (res *CardDetailsToken, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardID == "" {
		err = errors.New("missing required card_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/create_details_token", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Sensitive details for a Card include the primary account number, expiration,
// card verification code, and PIN.
func (r *CardService) Details(ctx context.Context, cardID string, opts ...option.RequestOption) (res *CardDetails, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardID == "" {
		err = errors.New("missing required card_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/details", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Renew a Card in place. The Card keeps its identifier, card number, PIN, and
// Physical Cards, and receives a new expiration date in the current month four
// years from now along with a new verification code, which the Card's details will
// return afterwards. Physical Cards that have already shipped keep working until
// they are canceled.
func (r *CardService) Renew(ctx context.Context, cardID string, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardID == "" {
		err = errors.New("missing required card_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/renew", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Set a Card's PIN from a PIN that was encrypted in your end user's browser, so
// that the plaintext PIN never passes through your systems. Use the
// [Card PIN encryption library](/documentation/card-pin-encryption) to produce the
// `encrypted_pin`, passing it the identifier of this Card. Each `encrypted_pin`
// can only be submitted once, can only be used with the Card it was encrypted for,
// and expires 15 minutes after it is created. This returns the Card rather than
// its details, so that the PIN is not sent back to you.
func (r *CardService) UpdateEncryptedPin(ctx context.Context, cardID string, body CardUpdateEncryptedPinParams, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardID == "" {
		err = errors.New("missing required card_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/update_encrypted_pin", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint is deprecated. Use
// [Update a Card's PIN from an encrypted PIN](/documentation/api/cards#update-a-card-s-pin-from-an-encrypted-pin)
// instead, which accepts a PIN encrypted in your end user's browser with the
// [Card PIN encryption library](/documentation/card-pin-encryption), so the
// plaintext PIN never passes through your systems.
func (r *CardService) UpdatePin(ctx context.Context, cardID string, body CardUpdatePinParams, opts ...option.RequestOption) (res *CardDetails, err error) {
	opts = slices.Concat(r.Options, opts)
	if cardID == "" {
		err = errors.New("missing required card_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/update_pin", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Cards may operate on credit, debit, or prepaid BINs. They’ll immediately work
// for online purchases after you create them. All cards work on a good funds
// model, and maintain a maximum limit of 100% of the Account’s available balance
// at the time of transaction. Funds are deducted from the Account upon transaction
// settlement. For more information, see our guide on
// [managing cards](https://increase.com/documentation/managing-cards).
type Card struct {
	// The card identifier.
	ID string `json:"id" api:"required"`
	// The identifier for the account this card belongs to.
	AccountID string `json:"account_id" api:"required"`
	// Controls that restrict how this card can be used.
	AuthorizationControls CardAuthorizationControls `json:"authorization_controls" api:"required,nullable"`
	// The Card's billing address.
	BillingAddress CardBillingAddress `json:"billing_address" api:"required"`
	// The Bank Identification Number (BIN) of the Card.
	Bin string `json:"bin" api:"required"`
	// Details about the specific type of card program the Card was created with.
	CardProgram CardCardProgram `json:"card_program" api:"required"`
	// The name of the cardholder. Used to respond to Account Name Inquiry requests
	// from acquirers in Card Validations.
	CardholderName CardCardholderName `json:"cardholder_name" api:"required,nullable"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Card was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The card's description for display purposes.
	Description string `json:"description" api:"required,nullable"`
	// The contact information used in the two-factor steps for digital wallet card
	// creation. At least one field must be present to complete the digital wallet
	// steps.
	DigitalWallet CardDigitalWallet `json:"digital_wallet" api:"required,nullable"`
	// The identifier for the entity associated with this card.
	EntityID string `json:"entity_id" api:"required,nullable"`
	// The month the card expires in M format (e.g., August is 8).
	ExpirationMonth int64 `json:"expiration_month" api:"required"`
	// The year the card expires in YYYY format (e.g., 2025).
	ExpirationYear int64 `json:"expiration_year" api:"required"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey string `json:"idempotency_key" api:"required,nullable"`
	// The last 4 digits of the Card's Primary Account Number.
	Last4 string `json:"last4" api:"required"`
	// Completed renewals of this Card, sorted by `renewed_at` in ascending order. Each
	// renewal records the expiration date the Card had before it was renewed.
	Renewals []CardRenewal `json:"renewals" api:"required"`
	// Details about the Card this Card replaces, if it was created as a replacement.
	ReplacementFor CardReplacementFor `json:"replacement_for" api:"required,nullable"`
	// This indicates if payments can be made with the card.
	Status CardStatus `json:"status" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card`.
	Type        CardType               `json:"type" api:"required"`
	ExtraFields map[string]interface{} `json:"-" api:"extrafields"`
	JSON        cardJSON               `json:"-"`
}

// cardJSON contains the JSON metadata for the struct [Card]
type cardJSON struct {
	ID                    apijson.Field
	AccountID             apijson.Field
	AuthorizationControls apijson.Field
	BillingAddress        apijson.Field
	Bin                   apijson.Field
	CardProgram           apijson.Field
	CardholderName        apijson.Field
	CreatedAt             apijson.Field
	Description           apijson.Field
	DigitalWallet         apijson.Field
	EntityID              apijson.Field
	ExpirationMonth       apijson.Field
	ExpirationYear        apijson.Field
	IdempotencyKey        apijson.Field
	Last4                 apijson.Field
	Renewals              apijson.Field
	ReplacementFor        apijson.Field
	Status                apijson.Field
	Type                  apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *Card) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardJSON) RawJSON() string {
	return r.raw
}

// Controls that restrict how this card can be used.
type CardAuthorizationControls struct {
	// Restricts which Merchant Acceptor IDs are allowed or blocked for authorizations
	// on this card.
	MerchantAcceptorIdentifier CardAuthorizationControlsMerchantAcceptorIdentifier `json:"merchant_acceptor_identifier" api:"required,nullable"`
	// Restricts which Merchant Category Codes are allowed or blocked for
	// authorizations on this card.
	MerchantCategoryCode CardAuthorizationControlsMerchantCategoryCode `json:"merchant_category_code" api:"required,nullable"`
	// Restricts which merchant countries are allowed or blocked for authorizations on
	// this card.
	MerchantCountry CardAuthorizationControlsMerchantCountry `json:"merchant_country" api:"required,nullable"`
	// Controls how many times this card can be used.
	Usage       CardAuthorizationControlsUsage `json:"usage" api:"required,nullable"`
	ExtraFields map[string]interface{}         `json:"-" api:"extrafields"`
	JSON        cardAuthorizationControlsJSON  `json:"-"`
}

// cardAuthorizationControlsJSON contains the JSON metadata for the struct
// [CardAuthorizationControls]
type cardAuthorizationControlsJSON struct {
	MerchantAcceptorIdentifier apijson.Field
	MerchantCategoryCode       apijson.Field
	MerchantCountry            apijson.Field
	Usage                      apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CardAuthorizationControls) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsJSON) RawJSON() string {
	return r.raw
}

// Restricts which Merchant Acceptor IDs are allowed or blocked for authorizations
// on this card.
type CardAuthorizationControlsMerchantAcceptorIdentifier struct {
	// The Merchant Acceptor IDs that are allowed for authorizations on this card.
	Allowed []CardAuthorizationControlsMerchantAcceptorIdentifierAllowed `json:"allowed" api:"required,nullable"`
	// The Merchant Acceptor IDs that are blocked for authorizations on this card.
	Blocked []CardAuthorizationControlsMerchantAcceptorIdentifierBlocked `json:"blocked" api:"required,nullable"`
	JSON    cardAuthorizationControlsMerchantAcceptorIdentifierJSON      `json:"-"`
}

// cardAuthorizationControlsMerchantAcceptorIdentifierJSON contains the JSON
// metadata for the struct [CardAuthorizationControlsMerchantAcceptorIdentifier]
type cardAuthorizationControlsMerchantAcceptorIdentifierJSON struct {
	Allowed     apijson.Field
	Blocked     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantAcceptorIdentifier) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantAcceptorIdentifierJSON) RawJSON() string {
	return r.raw
}

type CardAuthorizationControlsMerchantAcceptorIdentifierAllowed struct {
	// The Merchant Acceptor ID.
	Identifier string                                                         `json:"identifier" api:"required"`
	JSON       cardAuthorizationControlsMerchantAcceptorIdentifierAllowedJSON `json:"-"`
}

// cardAuthorizationControlsMerchantAcceptorIdentifierAllowedJSON contains the JSON
// metadata for the struct
// [CardAuthorizationControlsMerchantAcceptorIdentifierAllowed]
type cardAuthorizationControlsMerchantAcceptorIdentifierAllowedJSON struct {
	Identifier  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantAcceptorIdentifierAllowed) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantAcceptorIdentifierAllowedJSON) RawJSON() string {
	return r.raw
}

type CardAuthorizationControlsMerchantAcceptorIdentifierBlocked struct {
	// The Merchant Acceptor ID.
	Identifier string                                                         `json:"identifier" api:"required"`
	JSON       cardAuthorizationControlsMerchantAcceptorIdentifierBlockedJSON `json:"-"`
}

// cardAuthorizationControlsMerchantAcceptorIdentifierBlockedJSON contains the JSON
// metadata for the struct
// [CardAuthorizationControlsMerchantAcceptorIdentifierBlocked]
type cardAuthorizationControlsMerchantAcceptorIdentifierBlockedJSON struct {
	Identifier  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantAcceptorIdentifierBlocked) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantAcceptorIdentifierBlockedJSON) RawJSON() string {
	return r.raw
}

// Restricts which Merchant Category Codes are allowed or blocked for
// authorizations on this card.
type CardAuthorizationControlsMerchantCategoryCode struct {
	// The Merchant Category Codes that are allowed for authorizations on this card.
	Allowed []CardAuthorizationControlsMerchantCategoryCodeAllowed `json:"allowed" api:"required,nullable"`
	// The Merchant Category Codes that are blocked for authorizations on this card.
	Blocked []CardAuthorizationControlsMerchantCategoryCodeBlocked `json:"blocked" api:"required,nullable"`
	JSON    cardAuthorizationControlsMerchantCategoryCodeJSON      `json:"-"`
}

// cardAuthorizationControlsMerchantCategoryCodeJSON contains the JSON metadata for
// the struct [CardAuthorizationControlsMerchantCategoryCode]
type cardAuthorizationControlsMerchantCategoryCodeJSON struct {
	Allowed     apijson.Field
	Blocked     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantCategoryCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantCategoryCodeJSON) RawJSON() string {
	return r.raw
}

type CardAuthorizationControlsMerchantCategoryCodeAllowed struct {
	// The Merchant Category Code (MCC).
	Code string                                                   `json:"code" api:"required"`
	JSON cardAuthorizationControlsMerchantCategoryCodeAllowedJSON `json:"-"`
}

// cardAuthorizationControlsMerchantCategoryCodeAllowedJSON contains the JSON
// metadata for the struct [CardAuthorizationControlsMerchantCategoryCodeAllowed]
type cardAuthorizationControlsMerchantCategoryCodeAllowedJSON struct {
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantCategoryCodeAllowed) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantCategoryCodeAllowedJSON) RawJSON() string {
	return r.raw
}

type CardAuthorizationControlsMerchantCategoryCodeBlocked struct {
	// The Merchant Category Code (MCC).
	Code string                                                   `json:"code" api:"required"`
	JSON cardAuthorizationControlsMerchantCategoryCodeBlockedJSON `json:"-"`
}

// cardAuthorizationControlsMerchantCategoryCodeBlockedJSON contains the JSON
// metadata for the struct [CardAuthorizationControlsMerchantCategoryCodeBlocked]
type cardAuthorizationControlsMerchantCategoryCodeBlockedJSON struct {
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantCategoryCodeBlocked) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantCategoryCodeBlockedJSON) RawJSON() string {
	return r.raw
}

// Restricts which merchant countries are allowed or blocked for authorizations on
// this card.
type CardAuthorizationControlsMerchantCountry struct {
	// The merchant countries that are allowed for authorizations on this card.
	Allowed []CardAuthorizationControlsMerchantCountryAllowed `json:"allowed" api:"required,nullable"`
	// The merchant countries that are blocked for authorizations on this card.
	Blocked []CardAuthorizationControlsMerchantCountryBlocked `json:"blocked" api:"required,nullable"`
	JSON    cardAuthorizationControlsMerchantCountryJSON      `json:"-"`
}

// cardAuthorizationControlsMerchantCountryJSON contains the JSON metadata for the
// struct [CardAuthorizationControlsMerchantCountry]
type cardAuthorizationControlsMerchantCountryJSON struct {
	Allowed     apijson.Field
	Blocked     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantCountry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantCountryJSON) RawJSON() string {
	return r.raw
}

type CardAuthorizationControlsMerchantCountryAllowed struct {
	// The ISO 3166-1 alpha-2 country code.
	Country string                                              `json:"country" api:"required"`
	JSON    cardAuthorizationControlsMerchantCountryAllowedJSON `json:"-"`
}

// cardAuthorizationControlsMerchantCountryAllowedJSON contains the JSON metadata
// for the struct [CardAuthorizationControlsMerchantCountryAllowed]
type cardAuthorizationControlsMerchantCountryAllowedJSON struct {
	Country     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantCountryAllowed) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantCountryAllowedJSON) RawJSON() string {
	return r.raw
}

type CardAuthorizationControlsMerchantCountryBlocked struct {
	// The ISO 3166-1 alpha-2 country code.
	Country string                                              `json:"country" api:"required"`
	JSON    cardAuthorizationControlsMerchantCountryBlockedJSON `json:"-"`
}

// cardAuthorizationControlsMerchantCountryBlockedJSON contains the JSON metadata
// for the struct [CardAuthorizationControlsMerchantCountryBlocked]
type cardAuthorizationControlsMerchantCountryBlockedJSON struct {
	Country     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsMerchantCountryBlocked) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsMerchantCountryBlockedJSON) RawJSON() string {
	return r.raw
}

// Controls how many times this card can be used.
type CardAuthorizationControlsUsage struct {
	// Whether the card is for a single use or multiple uses.
	Category CardAuthorizationControlsUsageCategory `json:"category" api:"required"`
	// Controls for multi-use cards. Required if and only if `category` is `multi_use`.
	MultiUse CardAuthorizationControlsUsageMultiUse `json:"multi_use" api:"required,nullable"`
	// Controls for single-use cards. Required if and only if `category` is
	// `single_use`.
	SingleUse CardAuthorizationControlsUsageSingleUse `json:"single_use" api:"required,nullable"`
	JSON      cardAuthorizationControlsUsageJSON      `json:"-"`
}

// cardAuthorizationControlsUsageJSON contains the JSON metadata for the struct
// [CardAuthorizationControlsUsage]
type cardAuthorizationControlsUsageJSON struct {
	Category    apijson.Field
	MultiUse    apijson.Field
	SingleUse   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsUsage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsUsageJSON) RawJSON() string {
	return r.raw
}

// Whether the card is for a single use or multiple uses.
type CardAuthorizationControlsUsageCategory string

const (
	CardAuthorizationControlsUsageCategorySingleUse CardAuthorizationControlsUsageCategory = "single_use"
	CardAuthorizationControlsUsageCategoryMultiUse  CardAuthorizationControlsUsageCategory = "multi_use"
)

func (r CardAuthorizationControlsUsageCategory) IsKnown() bool {
	switch r {
	case CardAuthorizationControlsUsageCategorySingleUse, CardAuthorizationControlsUsageCategoryMultiUse:
		return true
	}
	return false
}

// Controls for multi-use cards. Required if and only if `category` is `multi_use`.
type CardAuthorizationControlsUsageMultiUse struct {
	// Spending limits for this card. The most restrictive limit applies if multiple
	// limits match.
	SpendingLimits []CardAuthorizationControlsUsageMultiUseSpendingLimit `json:"spending_limits" api:"required,nullable"`
	JSON           cardAuthorizationControlsUsageMultiUseJSON            `json:"-"`
}

// cardAuthorizationControlsUsageMultiUseJSON contains the JSON metadata for the
// struct [CardAuthorizationControlsUsageMultiUse]
type cardAuthorizationControlsUsageMultiUseJSON struct {
	SpendingLimits apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardAuthorizationControlsUsageMultiUse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsUsageMultiUseJSON) RawJSON() string {
	return r.raw
}

type CardAuthorizationControlsUsageMultiUseSpendingLimit struct {
	// The interval at which the spending limit is enforced.
	Interval CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval `json:"interval" api:"required"`
	// The Merchant Category Codes (MCCs) this spending limit applies to. If not set,
	// the limit applies to all transactions.
	MerchantCategoryCodes []CardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode `json:"merchant_category_codes" api:"required,nullable"`
	// The maximum settlement amount permitted in the given interval.
	SettlementAmount int64                                                   `json:"settlement_amount" api:"required"`
	JSON             cardAuthorizationControlsUsageMultiUseSpendingLimitJSON `json:"-"`
}

// cardAuthorizationControlsUsageMultiUseSpendingLimitJSON contains the JSON
// metadata for the struct [CardAuthorizationControlsUsageMultiUseSpendingLimit]
type cardAuthorizationControlsUsageMultiUseSpendingLimitJSON struct {
	Interval              apijson.Field
	MerchantCategoryCodes apijson.Field
	SettlementAmount      apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *CardAuthorizationControlsUsageMultiUseSpendingLimit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsUsageMultiUseSpendingLimitJSON) RawJSON() string {
	return r.raw
}

// The interval at which the spending limit is enforced.
type CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval string

const (
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime        CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "all_time"
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_transaction"
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay         CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_day"
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek        CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_week"
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth       CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_month"
)

func (r CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval) IsKnown() bool {
	switch r {
	case CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime, CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction, CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay, CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek, CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth:
		return true
	}
	return false
}

type CardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode struct {
	// The Merchant Category Code (MCC).
	Code string                                                                       `json:"code" api:"required"`
	JSON cardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCodeJSON `json:"-"`
}

// cardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCodeJSON
// contains the JSON metadata for the struct
// [CardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode]
type cardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCodeJSON struct {
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCodeJSON) RawJSON() string {
	return r.raw
}

// Controls for single-use cards. Required if and only if `category` is
// `single_use`.
type CardAuthorizationControlsUsageSingleUse struct {
	// The settlement amount constraint for this single-use card.
	SettlementAmount CardAuthorizationControlsUsageSingleUseSettlementAmount `json:"settlement_amount" api:"required"`
	JSON             cardAuthorizationControlsUsageSingleUseJSON             `json:"-"`
}

// cardAuthorizationControlsUsageSingleUseJSON contains the JSON metadata for the
// struct [CardAuthorizationControlsUsageSingleUse]
type cardAuthorizationControlsUsageSingleUseJSON struct {
	SettlementAmount apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CardAuthorizationControlsUsageSingleUse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsUsageSingleUseJSON) RawJSON() string {
	return r.raw
}

// The settlement amount constraint for this single-use card.
type CardAuthorizationControlsUsageSingleUseSettlementAmount struct {
	// The operator used to compare the settlement amount.
	Comparison CardAuthorizationControlsUsageSingleUseSettlementAmountComparison `json:"comparison" api:"required"`
	// The settlement amount value.
	Value int64                                                       `json:"value" api:"required"`
	JSON  cardAuthorizationControlsUsageSingleUseSettlementAmountJSON `json:"-"`
}

// cardAuthorizationControlsUsageSingleUseSettlementAmountJSON contains the JSON
// metadata for the struct
// [CardAuthorizationControlsUsageSingleUseSettlementAmount]
type cardAuthorizationControlsUsageSingleUseSettlementAmountJSON struct {
	Comparison  apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationControlsUsageSingleUseSettlementAmount) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationControlsUsageSingleUseSettlementAmountJSON) RawJSON() string {
	return r.raw
}

// The operator used to compare the settlement amount.
type CardAuthorizationControlsUsageSingleUseSettlementAmountComparison string

const (
	CardAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals           CardAuthorizationControlsUsageSingleUseSettlementAmountComparison = "equals"
	CardAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals CardAuthorizationControlsUsageSingleUseSettlementAmountComparison = "less_than_or_equals"
)

func (r CardAuthorizationControlsUsageSingleUseSettlementAmountComparison) IsKnown() bool {
	switch r {
	case CardAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals, CardAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals:
		return true
	}
	return false
}

// The Card's billing address.
type CardBillingAddress struct {
	// The city of the billing address.
	City string `json:"city" api:"required,nullable"`
	// The first line of the billing address.
	Line1 string `json:"line1" api:"required,nullable"`
	// The second line of the billing address.
	Line2 string `json:"line2" api:"required,nullable"`
	// The postal code of the billing address.
	PostalCode string `json:"postal_code" api:"required,nullable"`
	// The US state of the billing address.
	State string                 `json:"state" api:"required,nullable"`
	JSON  cardBillingAddressJSON `json:"-"`
}

// cardBillingAddressJSON contains the JSON metadata for the struct
// [CardBillingAddress]
type cardBillingAddressJSON struct {
	City        apijson.Field
	Line1       apijson.Field
	Line2       apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardBillingAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardBillingAddressJSON) RawJSON() string {
	return r.raw
}

// Details about the specific type of card program the Card was created with.
type CardCardProgram struct {
	// Details for a Commercial Choice Omni card. Present if and only if `program_type`
	// is equal to `commercial_choice_omni`.
	CommercialChoiceOmni CardCardProgramCommercialChoiceOmni `json:"commercial_choice_omni" api:"required,nullable"`
	// Details for a fleet card. Present if and only if `program_type` is equal to
	// `fleet`.
	Fleet CardCardProgramFleet `json:"fleet" api:"required,nullable"`
	// The type of card.
	ProgramType CardCardProgramProgramType `json:"program_type" api:"required"`
	JSON        cardCardProgramJSON        `json:"-"`
}

// cardCardProgramJSON contains the JSON metadata for the struct [CardCardProgram]
type cardCardProgramJSON struct {
	CommercialChoiceOmni apijson.Field
	Fleet                apijson.Field
	ProgramType          apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardCardProgram) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCardProgramJSON) RawJSON() string {
	return r.raw
}

// Details for a Commercial Choice Omni card. Present if and only if `program_type`
// is equal to `commercial_choice_omni`.
type CardCardProgramCommercialChoiceOmni struct {
	// The interchange rate for the card as a string containing a decimal number. For
	// example, 2.5% would be represented as "0.025".
	Rate string                                  `json:"rate" api:"required,nullable"`
	JSON cardCardProgramCommercialChoiceOmniJSON `json:"-"`
}

// cardCardProgramCommercialChoiceOmniJSON contains the JSON metadata for the
// struct [CardCardProgramCommercialChoiceOmni]
type cardCardProgramCommercialChoiceOmniJSON struct {
	Rate        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardCardProgramCommercialChoiceOmni) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCardProgramCommercialChoiceOmniJSON) RawJSON() string {
	return r.raw
}

// Details for a fleet card. Present if and only if `program_type` is equal to
// `fleet`.
type CardCardProgramFleet struct {
	// The data the terminal prompts the cardholder for when the card is used, in
	// order. If not present, the cardholder is not prompted.
	Prompts []CardCardProgramFleetPrompt `json:"prompts" api:"required,nullable"`
	// Restricts what the card can be used to purchase at fuel merchants. If not
	// present, the card is not restricted.
	PurchaseRestrictions CardCardProgramFleetPurchaseRestrictions `json:"purchase_restrictions" api:"required,nullable"`
	JSON                 cardCardProgramFleetJSON                 `json:"-"`
}

// cardCardProgramFleetJSON contains the JSON metadata for the struct
// [CardCardProgramFleet]
type cardCardProgramFleetJSON struct {
	Prompts              apijson.Field
	PurchaseRestrictions apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardCardProgramFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCardProgramFleetJSON) RawJSON() string {
	return r.raw
}

type CardCardProgramFleetPrompt struct {
	// The data to prompt for.
	Category CardCardProgramFleetPromptsCategory `json:"category" api:"required"`
	JSON     cardCardProgramFleetPromptJSON      `json:"-"`
}

// cardCardProgramFleetPromptJSON contains the JSON metadata for the struct
// [CardCardProgramFleetPrompt]
type cardCardProgramFleetPromptJSON struct {
	Category    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardCardProgramFleetPrompt) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCardProgramFleetPromptJSON) RawJSON() string {
	return r.raw
}

// The data to prompt for.
type CardCardProgramFleetPromptsCategory string

const (
	CardCardProgramFleetPromptsCategoryGenericIdentifier              CardCardProgramFleetPromptsCategory = "generic_identifier"
	CardCardProgramFleetPromptsCategoryVehicleIdentifier              CardCardProgramFleetPromptsCategory = "vehicle_identifier"
	CardCardProgramFleetPromptsCategoryDriverIdentifier               CardCardProgramFleetPromptsCategory = "driver_identifier"
	CardCardProgramFleetPromptsCategoryOdometerReading                CardCardProgramFleetPromptsCategory = "odometer_reading"
	CardCardProgramFleetPromptsCategoryTrailerNumber                  CardCardProgramFleetPromptsCategory = "trailer_number"
	CardCardProgramFleetPromptsCategoryEmployeeNumber                 CardCardProgramFleetPromptsCategory = "employee_number"
	CardCardProgramFleetPromptsCategoryWorkOrderOrPurchaseOrderNumber CardCardProgramFleetPromptsCategory = "work_order_or_purchase_order_number"
)

func (r CardCardProgramFleetPromptsCategory) IsKnown() bool {
	switch r {
	case CardCardProgramFleetPromptsCategoryGenericIdentifier, CardCardProgramFleetPromptsCategoryVehicleIdentifier, CardCardProgramFleetPromptsCategoryDriverIdentifier, CardCardProgramFleetPromptsCategoryOdometerReading, CardCardProgramFleetPromptsCategoryTrailerNumber, CardCardProgramFleetPromptsCategoryEmployeeNumber, CardCardProgramFleetPromptsCategoryWorkOrderOrPurchaseOrderNumber:
		return true
	}
	return false
}

// Restricts what the card can be used to purchase at fuel merchants. If not
// present, the card is not restricted.
type CardCardProgramFleetPurchaseRestrictions struct {
	// The categories of products and services the card can be used to purchase.
	// Purchases in every other category are restricted.
	AllowedCategories []CardCardProgramFleetPurchaseRestrictionsAllowedCategory `json:"allowed_categories" api:"required"`
	// The grades of gasoline the card can be used to purchase. If not present, every
	// grade is allowed.
	AllowedGasolineGrades []CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGrade `json:"allowed_gasoline_grades" api:"required,nullable"`
	JSON                  cardCardProgramFleetPurchaseRestrictionsJSON                   `json:"-"`
}

// cardCardProgramFleetPurchaseRestrictionsJSON contains the JSON metadata for the
// struct [CardCardProgramFleetPurchaseRestrictions]
type cardCardProgramFleetPurchaseRestrictionsJSON struct {
	AllowedCategories     apijson.Field
	AllowedGasolineGrades apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *CardCardProgramFleetPurchaseRestrictions) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCardProgramFleetPurchaseRestrictionsJSON) RawJSON() string {
	return r.raw
}

type CardCardProgramFleetPurchaseRestrictionsAllowedCategory struct {
	// The category that is allowed.
	Category CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory `json:"category" api:"required"`
	JSON     cardCardProgramFleetPurchaseRestrictionsAllowedCategoryJSON       `json:"-"`
}

// cardCardProgramFleetPurchaseRestrictionsAllowedCategoryJSON contains the JSON
// metadata for the struct
// [CardCardProgramFleetPurchaseRestrictionsAllowedCategory]
type cardCardProgramFleetPurchaseRestrictionsAllowedCategoryJSON struct {
	Category    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardCardProgramFleetPurchaseRestrictionsAllowedCategory) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCardProgramFleetPurchaseRestrictionsAllowedCategoryJSON) RawJSON() string {
	return r.raw
}

// The category that is allowed.
type CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory string

const (
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryGasoline                    CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "gasoline"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryDiesel                      CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "diesel"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryOffRoadFuel                 CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "off_road_fuel"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryElectricVehicleCharging     CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "electric_vehicle_charging"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryNaturalGas                  CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "natural_gas"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryKerosene                    CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "kerosene"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAviationFuel                CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "aviation_fuel"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMarineFuel                  CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "marine_fuel"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryPackagedFuel                CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "packaged_fuel"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryVehicleProductsAndServices  CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "vehicle_products_and_services"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAviationProductsAndServices CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "aviation_products_and_services"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMarineProductsAndServices   CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "marine_products_and_services"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMerchandise                 CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "merchandise"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryStoreServices               CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "store_services"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryTobacco                     CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "tobacco"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAlcohol                     CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "alcohol"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryFood                        CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "food"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryLottery                     CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "lottery"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMoneyOrders                 CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "money_orders"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryHealthAndBeauty             CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "health_and_beauty"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryGeneralPublications         CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "general_publications"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryPrepaidAndBillPay           CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "prepaid_and_bill_pay"
	CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryCannabinoids                CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "cannabinoids"
)

func (r CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory) IsKnown() bool {
	switch r {
	case CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryGasoline, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryDiesel, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryOffRoadFuel, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryElectricVehicleCharging, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryNaturalGas, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryKerosene, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAviationFuel, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMarineFuel, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryPackagedFuel, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryVehicleProductsAndServices, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAviationProductsAndServices, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMarineProductsAndServices, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMerchandise, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryStoreServices, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryTobacco, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAlcohol, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryFood, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryLottery, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMoneyOrders, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryHealthAndBeauty, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryGeneralPublications, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryPrepaidAndBillPay, CardCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryCannabinoids:
		return true
	}
	return false
}

type CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGrade struct {
	// The grade of gasoline that is allowed.
	Grade CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade `json:"grade" api:"required"`
	JSON  cardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradeJSON   `json:"-"`
}

// cardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradeJSON contains the
// JSON metadata for the struct
// [CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGrade]
type cardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradeJSON struct {
	Grade       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGrade) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradeJSON) RawJSON() string {
	return r.raw
}

// The grade of gasoline that is allowed.
type CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade string

const (
	CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradeRegular        CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade = "regular"
	CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradeMidOrPlus      CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade = "mid_or_plus"
	CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradePremiumOrSuper CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade = "premium_or_super"
)

func (r CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade) IsKnown() bool {
	switch r {
	case CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradeRegular, CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradeMidOrPlus, CardCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradePremiumOrSuper:
		return true
	}
	return false
}

// The type of card.
type CardCardProgramProgramType string

const (
	CardCardProgramProgramTypeCorporateCredit          CardCardProgramProgramType = "corporate_credit"
	CardCardProgramProgramTypeCorporatePrepaid         CardCardProgramProgramType = "corporate_prepaid"
	CardCardProgramProgramTypeBusinessCredit           CardCardProgramProgramType = "business_credit"
	CardCardProgramProgramTypeBusinessDebit            CardCardProgramProgramType = "business_debit"
	CardCardProgramProgramTypeConsumerCredit           CardCardProgramProgramType = "consumer_credit"
	CardCardProgramProgramTypeConsumerDebit            CardCardProgramProgramType = "consumer_debit"
	CardCardProgramProgramTypeWorkplaceBenefitsPrepaid CardCardProgramProgramType = "workplace_benefits_prepaid"
	CardCardProgramProgramTypeFleet                    CardCardProgramProgramType = "fleet"
	CardCardProgramProgramTypeCommercialChoiceOmni     CardCardProgramProgramType = "commercial_choice_omni"
	CardCardProgramProgramTypeEmployeeBenefitsPrepaid  CardCardProgramProgramType = "employee_benefits_prepaid"
)

func (r CardCardProgramProgramType) IsKnown() bool {
	switch r {
	case CardCardProgramProgramTypeCorporateCredit, CardCardProgramProgramTypeCorporatePrepaid, CardCardProgramProgramTypeBusinessCredit, CardCardProgramProgramTypeBusinessDebit, CardCardProgramProgramTypeConsumerCredit, CardCardProgramProgramTypeConsumerDebit, CardCardProgramProgramTypeWorkplaceBenefitsPrepaid, CardCardProgramProgramTypeFleet, CardCardProgramProgramTypeCommercialChoiceOmni, CardCardProgramProgramTypeEmployeeBenefitsPrepaid:
		return true
	}
	return false
}

// The name of the cardholder. Used to respond to Account Name Inquiry requests
// from acquirers in Card Validations.
type CardCardholderName struct {
	// The cardholder's first name.
	First string `json:"first" api:"required"`
	// The cardholder's last name.
	Last string `json:"last" api:"required"`
	// The cardholder's middle name.
	Middle string                 `json:"middle" api:"required,nullable"`
	JSON   cardCardholderNameJSON `json:"-"`
}

// cardCardholderNameJSON contains the JSON metadata for the struct
// [CardCardholderName]
type cardCardholderNameJSON struct {
	First       apijson.Field
	Last        apijson.Field
	Middle      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCardholderNameJSON) RawJSON() string {
	return r.raw
}

// The contact information used in the two-factor steps for digital wallet card
// creation. At least one field must be present to complete the digital wallet
// steps.
type CardDigitalWallet struct {
	// The digital card profile assigned to this digital card. Card profiles may also
	// be assigned at the program level.
	DigitalCardProfileID string `json:"digital_card_profile_id" api:"required,nullable"`
	// An email address that can be used to verify the cardholder via one-time passcode
	// over email.
	Email string `json:"email" api:"required,nullable"`
	// A phone number that can be used to verify the cardholder via one-time passcode
	// over SMS. Returned in [E.164](https://en.wikipedia.org/wiki/E.164) format, for
	// example `+14155550123`.
	Phone string                `json:"phone" api:"required,nullable"`
	JSON  cardDigitalWalletJSON `json:"-"`
}

// cardDigitalWalletJSON contains the JSON metadata for the struct
// [CardDigitalWallet]
type cardDigitalWalletJSON struct {
	DigitalCardProfileID apijson.Field
	Email                apijson.Field
	Phone                apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardDigitalWallet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardDigitalWalletJSON) RawJSON() string {
	return r.raw
}

type CardRenewal struct {
	// The month the Card expired in before this renewal, in M format (e.g., August is
	// 8).
	PreviousExpirationMonth int64 `json:"previous_expiration_month" api:"required"`
	// The year the Card expired in before this renewal, in YYYY format (e.g., 2025).
	PreviousExpirationYear int64 `json:"previous_expiration_year" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Card was renewed.
	RenewedAt time.Time       `json:"renewed_at" api:"required" format:"date-time"`
	JSON      cardRenewalJSON `json:"-"`
}

// cardRenewalJSON contains the JSON metadata for the struct [CardRenewal]
type cardRenewalJSON struct {
	PreviousExpirationMonth apijson.Field
	PreviousExpirationYear  apijson.Field
	RenewedAt               apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *CardRenewal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardRenewalJSON) RawJSON() string {
	return r.raw
}

// Details about the Card this Card replaces, if it was created as a replacement.
type CardReplacementFor struct {
	// The identifier of the replaced Card.
	CardID string `json:"card_id" api:"required"`
	// Why the Card was replaced. Only `expiring` notifies merchants that have the
	// replaced Card on file of the new Card and moves Digital Wallet Tokens on the
	// replaced Card that have not been deactivated to the new Card.
	Reason CardReplacementForReason `json:"reason" api:"required"`
	JSON   cardReplacementForJSON   `json:"-"`
}

// cardReplacementForJSON contains the JSON metadata for the struct
// [CardReplacementFor]
type cardReplacementForJSON struct {
	CardID      apijson.Field
	Reason      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardReplacementFor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardReplacementForJSON) RawJSON() string {
	return r.raw
}

// Why the Card was replaced. Only `expiring` notifies merchants that have the
// replaced Card on file of the new Card and moves Digital Wallet Tokens on the
// replaced Card that have not been deactivated to the new Card.
type CardReplacementForReason string

const (
	CardReplacementForReasonExpiring CardReplacementForReason = "expiring"
	CardReplacementForReasonLost     CardReplacementForReason = "lost"
	CardReplacementForReasonStolen   CardReplacementForReason = "stolen"
	CardReplacementForReasonFraud    CardReplacementForReason = "fraud"
)

func (r CardReplacementForReason) IsKnown() bool {
	switch r {
	case CardReplacementForReasonExpiring, CardReplacementForReasonLost, CardReplacementForReasonStolen, CardReplacementForReasonFraud:
		return true
	}
	return false
}

// This indicates if payments can be made with the card.
type CardStatus string

const (
	CardStatusActive   CardStatus = "active"
	CardStatusDisabled CardStatus = "disabled"
	CardStatusCanceled CardStatus = "canceled"
)

func (r CardStatus) IsKnown() bool {
	switch r {
	case CardStatusActive, CardStatusDisabled, CardStatusCanceled:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card`.
type CardType string

const (
	CardTypeCard CardType = "card"
)

func (r CardType) IsKnown() bool {
	switch r {
	case CardTypeCard:
		return true
	}
	return false
}

// An object containing the sensitive details (card number, CVC, PIN, etc) for a
// Card. These details are not included in the Card object. If you'd prefer to
// never access these details directly, you can use the
// [embedded iframe](/documentation/embedded-card-component) to display the
// information to your users.
type CardDetails struct {
	// The identifier for the Card for which sensitive details have been returned.
	CardID string `json:"card_id" api:"required"`
	// The month the card expires in M format (e.g., August is 8).
	ExpirationMonth int64 `json:"expiration_month" api:"required"`
	// The year the card expires in YYYY format (e.g., 2025).
	ExpirationYear int64 `json:"expiration_year" api:"required"`
	// The 4-digit PIN for the card, for use with ATMs.
	Pin string `json:"pin" api:"required"`
	// The card number.
	PrimaryAccountNumber string `json:"primary_account_number" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_details`.
	Type CardDetailsType `json:"type" api:"required"`
	// The three-digit verification code for the card. It's also known as the Card
	// Verification Code (CVC), the Card Verification Value (CVV), or the Card
	// Identification (CID).
	VerificationCode string          `json:"verification_code" api:"required"`
	JSON             cardDetailsJSON `json:"-"`
}

// cardDetailsJSON contains the JSON metadata for the struct [CardDetails]
type cardDetailsJSON struct {
	CardID               apijson.Field
	ExpirationMonth      apijson.Field
	ExpirationYear       apijson.Field
	Pin                  apijson.Field
	PrimaryAccountNumber apijson.Field
	Type                 apijson.Field
	VerificationCode     apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CardDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardDetailsJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `card_details`.
type CardDetailsType string

const (
	CardDetailsTypeCardDetails CardDetailsType = "card_details"
)

func (r CardDetailsType) IsKnown() bool {
	switch r {
	case CardDetailsTypeCardDetails:
		return true
	}
	return false
}

// A short-lived token that authorizes Increase Card Elements to render the details
// of a single Card.
type CardDetailsToken struct {
	// The token. Pass this to the `@increasebank/card-elements` library in your
	// frontend. Treat it as a credential: it authorizes anyone holding it to read the
	// Card's details until it expires.
	Token string `json:"token" api:"required"`
	// The time the token will expire. Tokens are valid for one hour.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// A constant representing the object's type. For this resource it will always be
	// `card_details_token`.
	Type CardDetailsTokenType `json:"type" api:"required"`
	JSON cardDetailsTokenJSON `json:"-"`
}

// cardDetailsTokenJSON contains the JSON metadata for the struct
// [CardDetailsToken]
type cardDetailsTokenJSON struct {
	Token       apijson.Field
	ExpiresAt   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardDetailsToken) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardDetailsTokenJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `card_details_token`.
type CardDetailsTokenType string

const (
	CardDetailsTokenTypeCardDetailsToken CardDetailsTokenType = "card_details_token"
)

func (r CardDetailsTokenType) IsKnown() bool {
	switch r {
	case CardDetailsTokenTypeCardDetailsToken:
		return true
	}
	return false
}

// An object containing the iframe URL for a Card.
type CardIframeURL struct {
	// The time the iframe URL will expire.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// The iframe URL for the Card. Treat this as an opaque URL.
	IframeURL string `json:"iframe_url" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_iframe_url`.
	Type CardIframeURLType `json:"type" api:"required"`
	JSON cardIframeURLJSON `json:"-"`
}

// cardIframeURLJSON contains the JSON metadata for the struct [CardIframeURL]
type cardIframeURLJSON struct {
	ExpiresAt   apijson.Field
	IframeURL   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardIframeURL) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardIframeURLJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `card_iframe_url`.
type CardIframeURLType string

const (
	CardIframeURLTypeCardIframeURL CardIframeURLType = "card_iframe_url"
)

func (r CardIframeURLType) IsKnown() bool {
	switch r {
	case CardIframeURLTypeCardIframeURL:
		return true
	}
	return false
}

type CardNewParams struct {
	// The Account the card should belong to.
	AccountID param.Field[string] `json:"account_id" api:"required"`
	// Controls that restrict how this card can be used.
	AuthorizationControls param.Field[CardNewParamsAuthorizationControls] `json:"authorization_controls"`
	// The card's billing address. This is used in card authorizations to
	// [validate the address provided by the acquirer](/documentation/address-verification-system-codes-and-overrides).
	// If not provided, the address associated with the account's entity will be used.
	BillingAddress param.Field[CardNewParamsBillingAddress] `json:"billing_address"`
	// Details about the specific type of card program being created.
	CardProgram param.Field[CardNewParamsCardProgram] `json:"card_program"`
	// The name of the cardholder. Used to respond to Account Name Inquiry requests
	// from acquirers in Card Validations.
	CardholderName param.Field[CardNewParamsCardholderName] `json:"cardholder_name"`
	// The description you choose to give the card.
	Description param.Field[string] `json:"description"`
	// The contact information used in the two-factor steps for digital wallet card
	// creation. To add the card to a digital wallet, you may supply an email or phone
	// number with this request. Otherwise, subscribe and then action a Real Time
	// Decision with the category `digital_wallet_token_requested` or
	// `digital_wallet_authentication_requested`.
	DigitalWallet param.Field[CardNewParamsDigitalWallet] `json:"digital_wallet"`
	// The Entity the card belongs to. You only need to supply this in rare situations
	// when the card is not for the Account holder.
	EntityID param.Field[string] `json:"entity_id"`
	// Details about the Card this Card replaces. Supply this when issuing a new Card
	// to take over from an existing one. The replaced Card is not canceled.
	ReplacementFor param.Field[CardNewParamsReplacementFor] `json:"replacement_for"`
}

func (r CardNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Controls that restrict how this card can be used.
type CardNewParamsAuthorizationControls struct {
	// Restricts which Merchant Acceptor IDs are allowed or blocked for authorizations
	// on this card.
	MerchantAcceptorIdentifier param.Field[CardNewParamsAuthorizationControlsMerchantAcceptorIdentifier] `json:"merchant_acceptor_identifier"`
	// Restricts which Merchant Category Codes are allowed or blocked for
	// authorizations on this card.
	MerchantCategoryCode param.Field[CardNewParamsAuthorizationControlsMerchantCategoryCode] `json:"merchant_category_code"`
	// Restricts which merchant countries are allowed or blocked for authorizations on
	// this card.
	MerchantCountry param.Field[CardNewParamsAuthorizationControlsMerchantCountry] `json:"merchant_country"`
	// Controls how many times this card can be used.
	Usage       param.Field[CardNewParamsAuthorizationControlsUsage] `json:"usage"`
	ExtraFields map[string]interface{}                               `json:"-,extras"`
}

func (r CardNewParamsAuthorizationControls) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Restricts which Merchant Acceptor IDs are allowed or blocked for authorizations
// on this card.
type CardNewParamsAuthorizationControlsMerchantAcceptorIdentifier struct {
	// The Merchant Acceptor IDs that are allowed for authorizations on this card.
	// Authorizations with Merchant Acceptor IDs not in this list will be declined.
	Allowed param.Field[[]CardNewParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed] `json:"allowed"`
	// The Merchant Acceptor IDs that are blocked for authorizations on this card.
	// Authorizations with Merchant Acceptor IDs in this list will be declined.
	Blocked param.Field[[]CardNewParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked] `json:"blocked"`
}

func (r CardNewParamsAuthorizationControlsMerchantAcceptorIdentifier) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed struct {
	// The Merchant Acceptor ID.
	Identifier param.Field[string] `json:"identifier" api:"required"`
}

func (r CardNewParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked struct {
	// The Merchant Acceptor ID.
	Identifier param.Field[string] `json:"identifier" api:"required"`
}

func (r CardNewParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Restricts which Merchant Category Codes are allowed or blocked for
// authorizations on this card.
type CardNewParamsAuthorizationControlsMerchantCategoryCode struct {
	// The Merchant Category Codes that are allowed for authorizations on this card.
	// Authorizations with Merchant Category Codes not in this list will be declined.
	Allowed param.Field[[]CardNewParamsAuthorizationControlsMerchantCategoryCodeAllowed] `json:"allowed"`
	// The Merchant Category Codes that are blocked for authorizations on this card.
	// Authorizations with Merchant Category Codes in this list will be declined.
	Blocked param.Field[[]CardNewParamsAuthorizationControlsMerchantCategoryCodeBlocked] `json:"blocked"`
}

func (r CardNewParamsAuthorizationControlsMerchantCategoryCode) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsAuthorizationControlsMerchantCategoryCodeAllowed struct {
	// The Merchant Category Code.
	Code param.Field[string] `json:"code" api:"required"`
}

func (r CardNewParamsAuthorizationControlsMerchantCategoryCodeAllowed) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsAuthorizationControlsMerchantCategoryCodeBlocked struct {
	// The Merchant Category Code.
	Code param.Field[string] `json:"code" api:"required"`
}

func (r CardNewParamsAuthorizationControlsMerchantCategoryCodeBlocked) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Restricts which merchant countries are allowed or blocked for authorizations on
// this card.
type CardNewParamsAuthorizationControlsMerchantCountry struct {
	// The merchant countries that are allowed for authorizations on this card.
	// Authorizations with merchant countries not in this list will be declined.
	Allowed param.Field[[]CardNewParamsAuthorizationControlsMerchantCountryAllowed] `json:"allowed"`
	// The merchant countries that are blocked for authorizations on this card.
	// Authorizations with merchant countries in this list will be declined.
	Blocked param.Field[[]CardNewParamsAuthorizationControlsMerchantCountryBlocked] `json:"blocked"`
}

func (r CardNewParamsAuthorizationControlsMerchantCountry) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsAuthorizationControlsMerchantCountryAllowed struct {
	// The ISO 3166-1 alpha-2 country code.
	Country param.Field[string] `json:"country" api:"required"`
}

func (r CardNewParamsAuthorizationControlsMerchantCountryAllowed) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsAuthorizationControlsMerchantCountryBlocked struct {
	// The ISO 3166-1 alpha-2 country code.
	Country param.Field[string] `json:"country" api:"required"`
}

func (r CardNewParamsAuthorizationControlsMerchantCountryBlocked) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Controls how many times this card can be used.
type CardNewParamsAuthorizationControlsUsage struct {
	// Whether the card is for a single use or multiple uses.
	Category param.Field[CardNewParamsAuthorizationControlsUsageCategory] `json:"category" api:"required"`
	// Controls for multi-use cards. Required if and only if `category` is `multi_use`.
	MultiUse param.Field[CardNewParamsAuthorizationControlsUsageMultiUse] `json:"multi_use"`
	// Controls for single-use cards. Required if and only if `category` is
	// `single_use`.
	SingleUse param.Field[CardNewParamsAuthorizationControlsUsageSingleUse] `json:"single_use"`
}

func (r CardNewParamsAuthorizationControlsUsage) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether the card is for a single use or multiple uses.
type CardNewParamsAuthorizationControlsUsageCategory string

const (
	CardNewParamsAuthorizationControlsUsageCategorySingleUse CardNewParamsAuthorizationControlsUsageCategory = "single_use"
	CardNewParamsAuthorizationControlsUsageCategoryMultiUse  CardNewParamsAuthorizationControlsUsageCategory = "multi_use"
)

func (r CardNewParamsAuthorizationControlsUsageCategory) IsKnown() bool {
	switch r {
	case CardNewParamsAuthorizationControlsUsageCategorySingleUse, CardNewParamsAuthorizationControlsUsageCategoryMultiUse:
		return true
	}
	return false
}

// Controls for multi-use cards. Required if and only if `category` is `multi_use`.
type CardNewParamsAuthorizationControlsUsageMultiUse struct {
	// Spending limits for this card. The most restrictive limit applies if multiple
	// limits match.
	SpendingLimits param.Field[[]CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimit] `json:"spending_limits"`
}

func (r CardNewParamsAuthorizationControlsUsageMultiUse) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimit struct {
	// The interval at which the spending limit is enforced.
	Interval param.Field[CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval] `json:"interval" api:"required"`
	// The maximum settlement amount permitted in the given interval.
	SettlementAmount param.Field[int64] `json:"settlement_amount" api:"required"`
	// The Merchant Category Codes this spending limit applies to. If not set, the
	// limit applies to all transactions.
	MerchantCategoryCodes param.Field[[]CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode] `json:"merchant_category_codes"`
}

func (r CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimit) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The interval at which the spending limit is enforced.
type CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval string

const (
	CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime        CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "all_time"
	CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_transaction"
	CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay         CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_day"
	CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek        CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_week"
	CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth       CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_month"
)

func (r CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval) IsKnown() bool {
	switch r {
	case CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime, CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction, CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay, CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek, CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth:
		return true
	}
	return false
}

type CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode struct {
	// The Merchant Category Code.
	Code param.Field[string] `json:"code" api:"required"`
}

func (r CardNewParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Controls for single-use cards. Required if and only if `category` is
// `single_use`.
type CardNewParamsAuthorizationControlsUsageSingleUse struct {
	// The settlement amount constraint for this single-use card.
	SettlementAmount param.Field[CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmount] `json:"settlement_amount" api:"required"`
}

func (r CardNewParamsAuthorizationControlsUsageSingleUse) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The settlement amount constraint for this single-use card.
type CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmount struct {
	// The operator used to compare the settlement amount.
	Comparison param.Field[CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison] `json:"comparison" api:"required"`
	// The settlement amount value.
	Value param.Field[int64] `json:"value" api:"required"`
}

func (r CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmount) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The operator used to compare the settlement amount.
type CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison string

const (
	CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals           CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison = "equals"
	CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison = "less_than_or_equals"
)

func (r CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison) IsKnown() bool {
	switch r {
	case CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals, CardNewParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals:
		return true
	}
	return false
}

// The card's billing address. This is used in card authorizations to
// [validate the address provided by the acquirer](/documentation/address-verification-system-codes-and-overrides).
// If not provided, the address associated with the account's entity will be used.
type CardNewParamsBillingAddress struct {
	// The city of the billing address.
	City param.Field[string] `json:"city" api:"required"`
	// The first line of the billing address.
	Line1 param.Field[string] `json:"line1" api:"required"`
	// The postal code of the billing address.
	PostalCode param.Field[string] `json:"postal_code" api:"required"`
	// The US state of the billing address.
	State param.Field[string] `json:"state" api:"required"`
	// The second line of the billing address.
	Line2 param.Field[string] `json:"line2"`
}

func (r CardNewParamsBillingAddress) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Details about the specific type of card program being created.
type CardNewParamsCardProgram struct {
	// The type of card to create.
	ProgramType param.Field[CardNewParamsCardProgramProgramType] `json:"program_type" api:"required"`
	// Details for a Commercial Choice Omni card. Required if `program_type` is equal
	// to `commercial_choice_omni`.
	CommercialChoiceOmni param.Field[CardNewParamsCardProgramCommercialChoiceOmni] `json:"commercial_choice_omni"`
	// Details for a fleet card. Required if `program_type` is equal to `fleet`.
	Fleet param.Field[CardNewParamsCardProgramFleet] `json:"fleet"`
}

func (r CardNewParamsCardProgram) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of card to create.
type CardNewParamsCardProgramProgramType string

const (
	CardNewParamsCardProgramProgramTypeCorporateCredit          CardNewParamsCardProgramProgramType = "corporate_credit"
	CardNewParamsCardProgramProgramTypeCorporatePrepaid         CardNewParamsCardProgramProgramType = "corporate_prepaid"
	CardNewParamsCardProgramProgramTypeBusinessCredit           CardNewParamsCardProgramProgramType = "business_credit"
	CardNewParamsCardProgramProgramTypeBusinessDebit            CardNewParamsCardProgramProgramType = "business_debit"
	CardNewParamsCardProgramProgramTypeConsumerCredit           CardNewParamsCardProgramProgramType = "consumer_credit"
	CardNewParamsCardProgramProgramTypeConsumerDebit            CardNewParamsCardProgramProgramType = "consumer_debit"
	CardNewParamsCardProgramProgramTypeWorkplaceBenefitsPrepaid CardNewParamsCardProgramProgramType = "workplace_benefits_prepaid"
	CardNewParamsCardProgramProgramTypeFleet                    CardNewParamsCardProgramProgramType = "fleet"
	CardNewParamsCardProgramProgramTypeCommercialChoiceOmni     CardNewParamsCardProgramProgramType = "commercial_choice_omni"
	CardNewParamsCardProgramProgramTypeEmployeeBenefitsPrepaid  CardNewParamsCardProgramProgramType = "employee_benefits_prepaid"
)

func (r CardNewParamsCardProgramProgramType) IsKnown() bool {
	switch r {
	case CardNewParamsCardProgramProgramTypeCorporateCredit, CardNewParamsCardProgramProgramTypeCorporatePrepaid, CardNewParamsCardProgramProgramTypeBusinessCredit, CardNewParamsCardProgramProgramTypeBusinessDebit, CardNewParamsCardProgramProgramTypeConsumerCredit, CardNewParamsCardProgramProgramTypeConsumerDebit, CardNewParamsCardProgramProgramTypeWorkplaceBenefitsPrepaid, CardNewParamsCardProgramProgramTypeFleet, CardNewParamsCardProgramProgramTypeCommercialChoiceOmni, CardNewParamsCardProgramProgramTypeEmployeeBenefitsPrepaid:
		return true
	}
	return false
}

// Details for a Commercial Choice Omni card. Required if `program_type` is equal
// to `commercial_choice_omni`.
type CardNewParamsCardProgramCommercialChoiceOmni struct {
	// The interchange rate for the card as a string containing a decimal number. For
	// example, 2.5% would be represented as "0.025". The rate must be one of the rates
	// set up for your program, and is required if your program has more than one.
	Rate param.Field[string] `json:"rate"`
}

func (r CardNewParamsCardProgramCommercialChoiceOmni) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Details for a fleet card. Required if `program_type` is equal to `fleet`.
type CardNewParamsCardProgramFleet struct {
	// The data the terminal prompts the cardholder for when the card is used, in
	// order. The cardholder enters each value as digits and can skip a prompt. If not
	// provided, the cardholder is not prompted.
	Prompts param.Field[[]CardNewParamsCardProgramFleetPrompt] `json:"prompts"`
	// Restricts what the card can be used to purchase at fuel merchants. The
	// restrictions are enforced by terminals that support Visa Fleet chip cards. If
	// not provided, the card is not restricted.
	PurchaseRestrictions param.Field[CardNewParamsCardProgramFleetPurchaseRestrictions] `json:"purchase_restrictions"`
}

func (r CardNewParamsCardProgramFleet) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsCardProgramFleetPrompt struct {
	// The data to prompt for. Each category can only be prompted for once, and only
	// one of `generic_identifier`, `vehicle_identifier`, and `driver_identifier` can
	// be prompted for.
	Category param.Field[CardNewParamsCardProgramFleetPromptsCategory] `json:"category" api:"required"`
}

func (r CardNewParamsCardProgramFleetPrompt) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The data to prompt for. Each category can only be prompted for once, and only
// one of `generic_identifier`, `vehicle_identifier`, and `driver_identifier` can
// be prompted for.
type CardNewParamsCardProgramFleetPromptsCategory string

const (
	CardNewParamsCardProgramFleetPromptsCategoryGenericIdentifier              CardNewParamsCardProgramFleetPromptsCategory = "generic_identifier"
	CardNewParamsCardProgramFleetPromptsCategoryVehicleIdentifier              CardNewParamsCardProgramFleetPromptsCategory = "vehicle_identifier"
	CardNewParamsCardProgramFleetPromptsCategoryDriverIdentifier               CardNewParamsCardProgramFleetPromptsCategory = "driver_identifier"
	CardNewParamsCardProgramFleetPromptsCategoryOdometerReading                CardNewParamsCardProgramFleetPromptsCategory = "odometer_reading"
	CardNewParamsCardProgramFleetPromptsCategoryTrailerNumber                  CardNewParamsCardProgramFleetPromptsCategory = "trailer_number"
	CardNewParamsCardProgramFleetPromptsCategoryEmployeeNumber                 CardNewParamsCardProgramFleetPromptsCategory = "employee_number"
	CardNewParamsCardProgramFleetPromptsCategoryWorkOrderOrPurchaseOrderNumber CardNewParamsCardProgramFleetPromptsCategory = "work_order_or_purchase_order_number"
)

func (r CardNewParamsCardProgramFleetPromptsCategory) IsKnown() bool {
	switch r {
	case CardNewParamsCardProgramFleetPromptsCategoryGenericIdentifier, CardNewParamsCardProgramFleetPromptsCategoryVehicleIdentifier, CardNewParamsCardProgramFleetPromptsCategoryDriverIdentifier, CardNewParamsCardProgramFleetPromptsCategoryOdometerReading, CardNewParamsCardProgramFleetPromptsCategoryTrailerNumber, CardNewParamsCardProgramFleetPromptsCategoryEmployeeNumber, CardNewParamsCardProgramFleetPromptsCategoryWorkOrderOrPurchaseOrderNumber:
		return true
	}
	return false
}

// Restricts what the card can be used to purchase at fuel merchants. The
// restrictions are enforced by terminals that support Visa Fleet chip cards. If
// not provided, the card is not restricted.
type CardNewParamsCardProgramFleetPurchaseRestrictions struct {
	// The categories of products and services the card can be used to purchase.
	// Purchases in every other category are restricted.
	AllowedCategories param.Field[[]CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategory] `json:"allowed_categories" api:"required"`
	// The grades of gasoline the card can be used to purchase. Requires `gasoline` to
	// be an allowed category. If not provided, every grade is allowed.
	AllowedGasolineGrades param.Field[[]CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGrade] `json:"allowed_gasoline_grades"`
}

func (r CardNewParamsCardProgramFleetPurchaseRestrictions) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategory struct {
	// The category that is allowed.
	Category param.Field[CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory] `json:"category" api:"required"`
}

func (r CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategory) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The category that is allowed.
type CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory string

const (
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryGasoline                    CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "gasoline"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryDiesel                      CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "diesel"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryOffRoadFuel                 CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "off_road_fuel"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryElectricVehicleCharging     CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "electric_vehicle_charging"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryNaturalGas                  CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "natural_gas"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryKerosene                    CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "kerosene"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAviationFuel                CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "aviation_fuel"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMarineFuel                  CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "marine_fuel"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryPackagedFuel                CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "packaged_fuel"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryVehicleProductsAndServices  CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "vehicle_products_and_services"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAviationProductsAndServices CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "aviation_products_and_services"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMarineProductsAndServices   CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "marine_products_and_services"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMerchandise                 CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "merchandise"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryStoreServices               CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "store_services"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryTobacco                     CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "tobacco"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAlcohol                     CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "alcohol"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryFood                        CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "food"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryLottery                     CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "lottery"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMoneyOrders                 CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "money_orders"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryHealthAndBeauty             CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "health_and_beauty"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryGeneralPublications         CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "general_publications"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryPrepaidAndBillPay           CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "prepaid_and_bill_pay"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryCannabinoids                CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory = "cannabinoids"
)

func (r CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategory) IsKnown() bool {
	switch r {
	case CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryGasoline, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryDiesel, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryOffRoadFuel, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryElectricVehicleCharging, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryNaturalGas, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryKerosene, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAviationFuel, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMarineFuel, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryPackagedFuel, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryVehicleProductsAndServices, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAviationProductsAndServices, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMarineProductsAndServices, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMerchandise, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryStoreServices, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryTobacco, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryAlcohol, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryFood, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryLottery, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryMoneyOrders, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryHealthAndBeauty, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryGeneralPublications, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryPrepaidAndBillPay, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedCategoriesCategoryCannabinoids:
		return true
	}
	return false
}

type CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGrade struct {
	// The grade of gasoline that is allowed.
	Grade param.Field[CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade] `json:"grade" api:"required"`
}

func (r CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGrade) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The grade of gasoline that is allowed.
type CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade string

const (
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradeRegular        CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade = "regular"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradeMidOrPlus      CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade = "mid_or_plus"
	CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradePremiumOrSuper CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade = "premium_or_super"
)

func (r CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGrade) IsKnown() bool {
	switch r {
	case CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradeRegular, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradeMidOrPlus, CardNewParamsCardProgramFleetPurchaseRestrictionsAllowedGasolineGradesGradePremiumOrSuper:
		return true
	}
	return false
}

// The name of the cardholder. Used to respond to Account Name Inquiry requests
// from acquirers in Card Validations.
type CardNewParamsCardholderName struct {
	// The cardholder's first name.
	First param.Field[string] `json:"first" api:"required"`
	// The cardholder's last name.
	Last param.Field[string] `json:"last" api:"required"`
	// The cardholder's middle name.
	Middle param.Field[string] `json:"middle"`
}

func (r CardNewParamsCardholderName) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The contact information used in the two-factor steps for digital wallet card
// creation. To add the card to a digital wallet, you may supply an email or phone
// number with this request. Otherwise, subscribe and then action a Real Time
// Decision with the category `digital_wallet_token_requested` or
// `digital_wallet_authentication_requested`.
type CardNewParamsDigitalWallet struct {
	// The digital card profile assigned to this digital card.
	DigitalCardProfileID param.Field[string] `json:"digital_card_profile_id"`
	// An email address that can be used to contact and verify the cardholder via
	// one-time passcode over email.
	Email param.Field[string] `json:"email" format:"email"`
	// A phone number that can be used to contact and verify the cardholder via
	// one-time passcode over SMS. Accepts formats like `+14155550123`, `4155550123`,
	// `415-555-0123`, or `(415) 555-0123`.
	Phone param.Field[string] `json:"phone"`
}

func (r CardNewParamsDigitalWallet) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Details about the Card this Card replaces. Supply this when issuing a new Card
// to take over from an existing one. The replaced Card is not canceled.
type CardNewParamsReplacementFor struct {
	// The identifier of the Card being replaced.
	CardID param.Field[string] `json:"card_id" api:"required"`
	// Why the Card is being replaced. Only `expiring` notifies merchants that have the
	// replaced Card on file of the new Card and moves Digital Wallet Tokens on the
	// replaced Card that have not been deactivated to the new Card.
	Reason param.Field[CardNewParamsReplacementForReason] `json:"reason" api:"required"`
}

func (r CardNewParamsReplacementFor) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Why the Card is being replaced. Only `expiring` notifies merchants that have the
// replaced Card on file of the new Card and moves Digital Wallet Tokens on the
// replaced Card that have not been deactivated to the new Card.
type CardNewParamsReplacementForReason string

const (
	CardNewParamsReplacementForReasonExpiring CardNewParamsReplacementForReason = "expiring"
	CardNewParamsReplacementForReasonLost     CardNewParamsReplacementForReason = "lost"
	CardNewParamsReplacementForReasonStolen   CardNewParamsReplacementForReason = "stolen"
	CardNewParamsReplacementForReasonFraud    CardNewParamsReplacementForReason = "fraud"
)

func (r CardNewParamsReplacementForReason) IsKnown() bool {
	switch r {
	case CardNewParamsReplacementForReasonExpiring, CardNewParamsReplacementForReasonLost, CardNewParamsReplacementForReasonStolen, CardNewParamsReplacementForReasonFraud:
		return true
	}
	return false
}

type CardUpdateParams struct {
	// Controls that restrict how this card can be used.
	AuthorizationControls param.Field[CardUpdateParamsAuthorizationControls] `json:"authorization_controls"`
	// The card's billing address. This is used in card authorizations to
	// [validate the address provided by the acquirer](/documentation/address-verification-system-codes-and-overrides).
	// If not provided, the address associated with the account's entity will be used.
	BillingAddress param.Field[CardUpdateParamsBillingAddress] `json:"billing_address"`
	// The description you choose to give the card.
	Description param.Field[string] `json:"description"`
	// The contact information used in the two-factor steps for digital wallet card
	// creation. At least one field must be present to complete the digital wallet
	// steps.
	DigitalWallet param.Field[CardUpdateParamsDigitalWallet] `json:"digital_wallet"`
	// The Entity the card belongs to. You only need to supply this in rare situations
	// when the card is not for the Account holder.
	EntityID param.Field[string] `json:"entity_id"`
	// The status to update the Card with.
	Status param.Field[CardUpdateParamsStatus] `json:"status"`
}

func (r CardUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Controls that restrict how this card can be used.
type CardUpdateParamsAuthorizationControls struct {
	// Restricts which Merchant Acceptor IDs are allowed or blocked for authorizations
	// on this card.
	MerchantAcceptorIdentifier param.Field[CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifier] `json:"merchant_acceptor_identifier"`
	// Restricts which Merchant Category Codes are allowed or blocked for
	// authorizations on this card.
	MerchantCategoryCode param.Field[CardUpdateParamsAuthorizationControlsMerchantCategoryCode] `json:"merchant_category_code"`
	// Restricts which merchant countries are allowed or blocked for authorizations on
	// this card.
	MerchantCountry param.Field[CardUpdateParamsAuthorizationControlsMerchantCountry] `json:"merchant_country"`
	// Controls how many times this card can be used.
	Usage       param.Field[CardUpdateParamsAuthorizationControlsUsage] `json:"usage"`
	ExtraFields map[string]interface{}                                  `json:"-,extras"`
}

func (r CardUpdateParamsAuthorizationControls) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Restricts which Merchant Acceptor IDs are allowed or blocked for authorizations
// on this card.
type CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifier struct {
	// The Merchant Acceptor IDs that are allowed for authorizations on this card.
	// Authorizations with Merchant Acceptor IDs not in this list will be declined.
	Allowed param.Field[[]CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed] `json:"allowed"`
	// The Merchant Acceptor IDs that are blocked for authorizations on this card.
	// Authorizations with Merchant Acceptor IDs in this list will be declined.
	Blocked param.Field[[]CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked] `json:"blocked"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifier) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed struct {
	// The Merchant Acceptor ID.
	Identifier param.Field[string] `json:"identifier" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked struct {
	// The Merchant Acceptor ID.
	Identifier param.Field[string] `json:"identifier" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Restricts which Merchant Category Codes are allowed or blocked for
// authorizations on this card.
type CardUpdateParamsAuthorizationControlsMerchantCategoryCode struct {
	// The Merchant Category Codes that are allowed for authorizations on this card.
	// Authorizations with Merchant Category Codes not in this list will be declined.
	Allowed param.Field[[]CardUpdateParamsAuthorizationControlsMerchantCategoryCodeAllowed] `json:"allowed"`
	// The Merchant Category Codes that are blocked for authorizations on this card.
	// Authorizations with Merchant Category Codes in this list will be declined.
	Blocked param.Field[[]CardUpdateParamsAuthorizationControlsMerchantCategoryCodeBlocked] `json:"blocked"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantCategoryCode) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdateParamsAuthorizationControlsMerchantCategoryCodeAllowed struct {
	// The Merchant Category Code.
	Code param.Field[string] `json:"code" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantCategoryCodeAllowed) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdateParamsAuthorizationControlsMerchantCategoryCodeBlocked struct {
	// The Merchant Category Code.
	Code param.Field[string] `json:"code" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantCategoryCodeBlocked) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Restricts which merchant countries are allowed or blocked for authorizations on
// this card.
type CardUpdateParamsAuthorizationControlsMerchantCountry struct {
	// The merchant countries that are allowed for authorizations on this card.
	// Authorizations with merchant countries not in this list will be declined.
	Allowed param.Field[[]CardUpdateParamsAuthorizationControlsMerchantCountryAllowed] `json:"allowed"`
	// The merchant countries that are blocked for authorizations on this card.
	// Authorizations with merchant countries in this list will be declined.
	Blocked param.Field[[]CardUpdateParamsAuthorizationControlsMerchantCountryBlocked] `json:"blocked"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantCountry) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdateParamsAuthorizationControlsMerchantCountryAllowed struct {
	// The ISO 3166-1 alpha-2 country code.
	Country param.Field[string] `json:"country" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantCountryAllowed) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdateParamsAuthorizationControlsMerchantCountryBlocked struct {
	// The ISO 3166-1 alpha-2 country code.
	Country param.Field[string] `json:"country" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsMerchantCountryBlocked) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Controls how many times this card can be used.
type CardUpdateParamsAuthorizationControlsUsage struct {
	// Whether the card is for a single use or multiple uses.
	Category param.Field[CardUpdateParamsAuthorizationControlsUsageCategory] `json:"category" api:"required"`
	// Controls for multi-use cards. Required if and only if `category` is `multi_use`.
	MultiUse param.Field[CardUpdateParamsAuthorizationControlsUsageMultiUse] `json:"multi_use"`
	// Controls for single-use cards. Required if and only if `category` is
	// `single_use`.
	SingleUse param.Field[CardUpdateParamsAuthorizationControlsUsageSingleUse] `json:"single_use"`
}

func (r CardUpdateParamsAuthorizationControlsUsage) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether the card is for a single use or multiple uses.
type CardUpdateParamsAuthorizationControlsUsageCategory string

const (
	CardUpdateParamsAuthorizationControlsUsageCategorySingleUse CardUpdateParamsAuthorizationControlsUsageCategory = "single_use"
	CardUpdateParamsAuthorizationControlsUsageCategoryMultiUse  CardUpdateParamsAuthorizationControlsUsageCategory = "multi_use"
)

func (r CardUpdateParamsAuthorizationControlsUsageCategory) IsKnown() bool {
	switch r {
	case CardUpdateParamsAuthorizationControlsUsageCategorySingleUse, CardUpdateParamsAuthorizationControlsUsageCategoryMultiUse:
		return true
	}
	return false
}

// Controls for multi-use cards. Required if and only if `category` is `multi_use`.
type CardUpdateParamsAuthorizationControlsUsageMultiUse struct {
	// Spending limits for this card. The most restrictive limit applies if multiple
	// limits match.
	SpendingLimits param.Field[[]CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimit] `json:"spending_limits"`
}

func (r CardUpdateParamsAuthorizationControlsUsageMultiUse) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimit struct {
	// The interval at which the spending limit is enforced.
	Interval param.Field[CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval] `json:"interval" api:"required"`
	// The maximum settlement amount permitted in the given interval.
	SettlementAmount param.Field[int64] `json:"settlement_amount" api:"required"`
	// The Merchant Category Codes this spending limit applies to. If not set, the
	// limit applies to all transactions.
	MerchantCategoryCodes param.Field[[]CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode] `json:"merchant_category_codes"`
}

func (r CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimit) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The interval at which the spending limit is enforced.
type CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval string

const (
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime        CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "all_time"
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_transaction"
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay         CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_day"
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek        CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_week"
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth       CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_month"
)

func (r CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval) IsKnown() bool {
	switch r {
	case CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime, CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction, CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay, CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek, CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth:
		return true
	}
	return false
}

type CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode struct {
	// The Merchant Category Code.
	Code param.Field[string] `json:"code" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Controls for single-use cards. Required if and only if `category` is
// `single_use`.
type CardUpdateParamsAuthorizationControlsUsageSingleUse struct {
	// The settlement amount constraint for this single-use card.
	SettlementAmount param.Field[CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmount] `json:"settlement_amount" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsUsageSingleUse) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The settlement amount constraint for this single-use card.
type CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmount struct {
	// The operator used to compare the settlement amount.
	Comparison param.Field[CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison] `json:"comparison" api:"required"`
	// The settlement amount value.
	Value param.Field[int64] `json:"value" api:"required"`
}

func (r CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmount) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The operator used to compare the settlement amount.
type CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison string

const (
	CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals           CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison = "equals"
	CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison = "less_than_or_equals"
)

func (r CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison) IsKnown() bool {
	switch r {
	case CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals, CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals:
		return true
	}
	return false
}

// The card's billing address. This is used in card authorizations to
// [validate the address provided by the acquirer](/documentation/address-verification-system-codes-and-overrides).
// If not provided, the address associated with the account's entity will be used.
type CardUpdateParamsBillingAddress struct {
	// The city of the billing address.
	City param.Field[string] `json:"city" api:"required"`
	// The first line of the billing address.
	Line1 param.Field[string] `json:"line1" api:"required"`
	// The postal code of the billing address.
	PostalCode param.Field[string] `json:"postal_code" api:"required"`
	// The US state of the billing address.
	State param.Field[string] `json:"state" api:"required"`
	// The second line of the billing address.
	Line2 param.Field[string] `json:"line2"`
}

func (r CardUpdateParamsBillingAddress) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The contact information used in the two-factor steps for digital wallet card
// creation. At least one field must be present to complete the digital wallet
// steps.
type CardUpdateParamsDigitalWallet struct {
	// The digital card profile assigned to this digital card.
	DigitalCardProfileID param.Field[string] `json:"digital_card_profile_id"`
	// An email address that can be used to verify the cardholder via one-time passcode
	// over email. Send `null` to clear the email address. Omit this field to leave it
	// unchanged.
	Email param.Field[string] `json:"email" format:"email"`
	// A phone number that can be used to verify the cardholder via one-time passcode
	// over SMS. Accepts formats like `+14155550123`, `4155550123`, `415-555-0123`, or
	// `(415) 555-0123`. Send `null` to clear the phone number. Omit this field to
	// leave it unchanged.
	Phone param.Field[string] `json:"phone"`
}

func (r CardUpdateParamsDigitalWallet) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The status to update the Card with.
type CardUpdateParamsStatus string

const (
	CardUpdateParamsStatusActive   CardUpdateParamsStatus = "active"
	CardUpdateParamsStatusDisabled CardUpdateParamsStatus = "disabled"
	CardUpdateParamsStatusCanceled CardUpdateParamsStatus = "canceled"
)

func (r CardUpdateParamsStatus) IsKnown() bool {
	switch r {
	case CardUpdateParamsStatusActive, CardUpdateParamsStatusDisabled, CardUpdateParamsStatusCanceled:
		return true
	}
	return false
}

type CardListParams struct {
	// Filter Cards to ones belonging to the specified Account.
	AccountID param.Field[string]                  `query:"account_id"`
	CreatedAt param.Field[CardListParamsCreatedAt] `query:"created_at"`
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
	Limit  param.Field[int64]                `query:"limit"`
	Status param.Field[CardListParamsStatus] `query:"status"`
}

// URLQuery serializes [CardListParams]'s query parameters as `url.Values`.
func (r CardListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type CardListParamsCreatedAt struct {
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

// URLQuery serializes [CardListParamsCreatedAt]'s query parameters as
// `url.Values`.
func (r CardListParamsCreatedAt) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type CardListParamsStatus struct {
	// Filter Cards by status. For GET requests, this should be encoded as a
	// comma-delimited string, such as `?in=one,two,three`.
	In param.Field[[]CardListParamsStatusIn] `query:"in"`
}

// URLQuery serializes [CardListParamsStatus]'s query parameters as `url.Values`.
func (r CardListParamsStatus) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type CardListParamsStatusIn string

const (
	CardListParamsStatusInActive   CardListParamsStatusIn = "active"
	CardListParamsStatusInDisabled CardListParamsStatusIn = "disabled"
	CardListParamsStatusInCanceled CardListParamsStatusIn = "canceled"
)

func (r CardListParamsStatusIn) IsKnown() bool {
	switch r {
	case CardListParamsStatusInActive, CardListParamsStatusInDisabled, CardListParamsStatusInCanceled:
		return true
	}
	return false
}

type CardNewDetailsIframeParams struct {
	// The identifier of the Physical Card to create an iframe for. This will inform
	// the appearance of the card rendered in the iframe.
	PhysicalCardID param.Field[string] `json:"physical_card_id"`
}

func (r CardNewDetailsIframeParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdateEncryptedPinParams struct {
	// The PIN, encrypted in your end user's browser with the Card PIN encryption
	// library for this Card. Treat this as an opaque string.
	EncryptedPin param.Field[string] `json:"encrypted_pin" api:"required"`
}

func (r CardUpdateEncryptedPinParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CardUpdatePinParams struct {
	// The 4-digit PIN for the card, for use with ATMs.
	Pin param.Field[string] `json:"pin" api:"required"`
}

func (r CardUpdatePinParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
