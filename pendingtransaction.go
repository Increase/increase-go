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

// PendingTransactionService contains methods and other services that help with
// interacting with the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPendingTransactionService] method instead.
type PendingTransactionService struct {
	Options []option.RequestOption
}

// NewPendingTransactionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewPendingTransactionService(opts ...option.RequestOption) (r *PendingTransactionService) {
	r = &PendingTransactionService{}
	r.Options = opts
	return
}

// Creates a pending transaction on an account. This can be useful to hold funds
// for an external payment or known future transaction outside of Increase (only
// negative amounts are supported). The resulting Pending Transaction will have a
// `category` of `user_initiated_hold` and can be released via the API to unlock
// the held funds.
func (r *PendingTransactionService) New(ctx context.Context, body PendingTransactionNewParams, opts ...option.RequestOption) (res *PendingTransaction, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "pending_transactions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a Pending Transaction
func (r *PendingTransactionService) Get(ctx context.Context, pendingTransactionID string, opts ...option.RequestOption) (res *PendingTransaction, err error) {
	opts = slices.Concat(r.Options, opts)
	if pendingTransactionID == "" {
		err = errors.New("missing required pending_transaction_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("pending_transactions/%s", pendingTransactionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List Pending Transactions
func (r *PendingTransactionService) List(ctx context.Context, query PendingTransactionListParams, opts ...option.RequestOption) (res *pagination.Page[PendingTransaction], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "pending_transactions"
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

// List Pending Transactions
func (r *PendingTransactionService) ListAutoPaging(ctx context.Context, query PendingTransactionListParams, opts ...option.RequestOption) *pagination.PageAutoPager[PendingTransaction] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Release a Pending Transaction you had previously created. The Pending
// Transaction must have a `category` of `user_initiated_hold` and a `status` of
// `pending`. This will unlock the held funds and mark the Pending Transaction as
// complete.
func (r *PendingTransactionService) Release(ctx context.Context, pendingTransactionID string, opts ...option.RequestOption) (res *PendingTransaction, err error) {
	opts = slices.Concat(r.Options, opts)
	if pendingTransactionID == "" {
		err = errors.New("missing required pending_transaction_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("pending_transactions/%s/release", pendingTransactionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Pending Transactions are potential future additions and removals of money from
// your bank account. They impact your available balance, but not your current
// balance. To learn more, see
// [Transactions and Transfers](/documentation/transactions-transfers).
type PendingTransaction struct {
	// The Pending Transaction identifier.
	ID string `json:"id" api:"required"`
	// The identifier for the account this Pending Transaction belongs to.
	AccountID string `json:"account_id" api:"required"`
	// The Pending Transaction amount in the minor unit of its currency. For dollars,
	// for example, this is cents. For a card authorization this is the amount still
	// held: it decreases when the merchant reverses or partially settles the
	// authorization. The amount that settled is available on the resulting Transaction
	// and on the Card Payment's `state.settled_amount`.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date on which the Pending
	// Transaction was completed.
	CompletedAt time.Time `json:"completed_at" api:"required,nullable" format:"date-time"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date on which the Pending
	// Transaction occurred.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the Pending
	// Transaction's currency. This will match the currency on the Pending
	// Transaction's Account.
	Currency PendingTransactionCurrency `json:"currency" api:"required"`
	// For a Pending Transaction related to a transfer, this is the description you
	// provide. For a Pending Transaction related to a payment, this is the description
	// the vendor provides.
	Description string `json:"description" api:"required"`
	// The amount that this Pending Transaction decrements the available balance of its
	// Account. This is usually the same as `amount`, but will differ if the amount is
	// positive.
	HeldAmount int64 `json:"held_amount" api:"required"`
	// The identifier for the route this Pending Transaction came through. Routes are
	// things like cards and ACH details.
	RouteID string `json:"route_id" api:"required,nullable"`
	// The type of the route this Pending Transaction came through.
	RouteType PendingTransactionRouteType `json:"route_type" api:"required,nullable"`
	// This is an object giving more details on the network-level event that caused the
	// Pending Transaction. For example, for a card transaction this lists the
	// merchant's industry and location.
	Source PendingTransactionSource `json:"source" api:"required"`
	// Whether the Pending Transaction has been confirmed and has an associated
	// Transaction.
	Status PendingTransactionStatus `json:"status" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `pending_transaction`.
	Type        PendingTransactionType `json:"type" api:"required"`
	ExtraFields map[string]interface{} `json:"-" api:"extrafields"`
	JSON        pendingTransactionJSON `json:"-"`
}

// pendingTransactionJSON contains the JSON metadata for the struct
// [PendingTransaction]
type pendingTransactionJSON struct {
	ID          apijson.Field
	AccountID   apijson.Field
	Amount      apijson.Field
	CompletedAt apijson.Field
	CreatedAt   apijson.Field
	Currency    apijson.Field
	Description apijson.Field
	HeldAmount  apijson.Field
	RouteID     apijson.Field
	RouteType   apijson.Field
	Source      apijson.Field
	Status      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the Pending
// Transaction's currency. This will match the currency on the Pending
// Transaction's Account.
type PendingTransactionCurrency string

const (
	PendingTransactionCurrencyUsd PendingTransactionCurrency = "USD"
)

func (r PendingTransactionCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionCurrencyUsd:
		return true
	}
	return false
}

// The type of the route this Pending Transaction came through.
type PendingTransactionRouteType string

const (
	PendingTransactionRouteTypeAccountNumber PendingTransactionRouteType = "account_number"
	PendingTransactionRouteTypeCard          PendingTransactionRouteType = "card"
	PendingTransactionRouteTypeLockbox       PendingTransactionRouteType = "lockbox"
)

func (r PendingTransactionRouteType) IsKnown() bool {
	switch r {
	case PendingTransactionRouteTypeAccountNumber, PendingTransactionRouteTypeCard, PendingTransactionRouteTypeLockbox:
		return true
	}
	return false
}

// This is an object giving more details on the network-level event that caused the
// Pending Transaction. For example, for a card transaction this lists the
// merchant's industry and location.
type PendingTransactionSource struct {
	// The type of the resource. We may add additional possible values for this enum
	// over time; your application should be able to handle such additions gracefully.
	Category PendingTransactionSourceCategory `json:"category" api:"required"`
	// An Account Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `account_transfer_instruction`.
	AccountTransferInstruction PendingTransactionSourceAccountTransferInstruction `json:"account_transfer_instruction" api:"nullable"`
	// An ACH Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `ach_transfer_instruction`.
	ACHTransferInstruction PendingTransactionSourceACHTransferInstruction `json:"ach_transfer_instruction" api:"nullable"`
	// A Blockchain Off-Ramp Transfer object. This field will be present in the JSON
	// response if and only if `category` is equal to `blockchain_offramp_transfer`.
	// Blockchain Off-Ramp Transfers move funds from a Blockchain Address to an
	// Account. They're automatically created when funds land in a Blockchain Address.
	BlockchainOfframpTransfer PendingTransactionSourceBlockchainOfframpTransfer `json:"blockchain_offramp_transfer" api:"nullable"`
	// A Blockchain On-Ramp Transfer Instruction object. This field will be present in
	// the JSON response if and only if `category` is equal to
	// `blockchain_onramp_transfer_instruction`.
	BlockchainOnrampTransferInstruction PendingTransactionSourceBlockchainOnrampTransferInstruction `json:"blockchain_onramp_transfer_instruction" api:"nullable"`
	// A Card Authorization object. This field will be present in the JSON response if
	// and only if `category` is equal to `card_authorization`. Card Authorizations are
	// temporary holds placed on a customer's funds with the intent to later clear a
	// transaction.
	CardAuthorization PendingTransactionSourceCardAuthorization `json:"card_authorization" api:"nullable"`
	// A Card Push Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `card_push_transfer_instruction`.
	CardPushTransferInstruction PendingTransactionSourceCardPushTransferInstruction `json:"card_push_transfer_instruction" api:"nullable"`
	// A Check Deposit Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `check_deposit_instruction`.
	CheckDepositInstruction PendingTransactionSourceCheckDepositInstruction `json:"check_deposit_instruction" api:"nullable"`
	// A Check Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `check_transfer_instruction`.
	CheckTransferInstruction PendingTransactionSourceCheckTransferInstruction `json:"check_transfer_instruction" api:"nullable"`
	// A FedNow Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `fednow_transfer_instruction`.
	FednowTransferInstruction PendingTransactionSourceFednowTransferInstruction `json:"fednow_transfer_instruction" api:"nullable"`
	// An Inbound FedNow Transfer Return object. This field will be present in the JSON
	// response if and only if `category` is equal to `inbound_fednow_transfer_return`.
	// An Inbound FedNow Transfer Return is created when Increase has received a FedNow
	// transfer and the User requests that it be returned.
	InboundFednowTransferReturn PendingTransactionSourceInboundFednowTransferReturn `json:"inbound_fednow_transfer_return" api:"nullable"`
	// An Inbound Funds Hold object. This field will be present in the JSON response if
	// and only if `category` is equal to `inbound_funds_hold`. We hold funds for
	// certain transaction types to account for return windows where funds might still
	// be clawed back by the sending institution.
	InboundFundsHold PendingTransactionSourceInboundFundsHold `json:"inbound_funds_hold" api:"nullable"`
	// An Inbound Wire Transfer Reversal object. This field will be present in the JSON
	// response if and only if `category` is equal to `inbound_wire_transfer_reversal`.
	// An Inbound Wire Transfer Reversal is created when Increase has received a wire
	// and the User requests that it be reversed.
	InboundWireTransferReversal PendingTransactionSourceInboundWireTransferReversal `json:"inbound_wire_transfer_reversal" api:"nullable"`
	// If the category of this object is equal to `other`, this field will contain an
	// empty object, otherwise it will contain null.
	Other PendingTransactionSourceOther `json:"other" api:"nullable"`
	// A Real-Time Payments Transfer Instruction object. This field will be present in
	// the JSON response if and only if `category` is equal to
	// `real_time_payments_transfer_instruction`.
	RealTimePaymentsTransferInstruction PendingTransactionSourceRealTimePaymentsTransferInstruction `json:"real_time_payments_transfer_instruction" api:"nullable"`
	// A SEPA Instant Transfer Instruction object. This field will be present in the
	// JSON response if and only if `category` is equal to
	// `sepa_instant_transfer_instruction`.
	SepaInstantTransferInstruction PendingTransactionSourceSepaInstantTransferInstruction `json:"sepa_instant_transfer_instruction" api:"nullable"`
	// A Swift Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `swift_transfer_instruction`.
	SwiftTransferInstruction PendingTransactionSourceSwiftTransferInstruction `json:"swift_transfer_instruction" api:"nullable"`
	// An UK Faster Payment System Transfer Instruction object. This field will be
	// present in the JSON response if and only if `category` is equal to
	// `uk_faster_payment_system_transfer_instruction`.
	UkFasterPaymentSystemTransferInstruction PendingTransactionSourceUkFasterPaymentSystemTransferInstruction `json:"uk_faster_payment_system_transfer_instruction" api:"nullable"`
	// An User Initiated Hold object. This field will be present in the JSON response
	// if and only if `category` is equal to `user_initiated_hold`. Created when a user
	// initiates a hold on funds in their account.
	UserInitiatedHold map[string]interface{} `json:"user_initiated_hold" api:"nullable"`
	// A Wire Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `wire_transfer_instruction`.
	WireTransferInstruction PendingTransactionSourceWireTransferInstruction `json:"wire_transfer_instruction" api:"nullable"`
	ExtraFields             map[string]interface{}                          `json:"-" api:"extrafields"`
	JSON                    pendingTransactionSourceJSON                    `json:"-"`
}

// pendingTransactionSourceJSON contains the JSON metadata for the struct
// [PendingTransactionSource]
type pendingTransactionSourceJSON struct {
	Category                                 apijson.Field
	AccountTransferInstruction               apijson.Field
	ACHTransferInstruction                   apijson.Field
	BlockchainOfframpTransfer                apijson.Field
	BlockchainOnrampTransferInstruction      apijson.Field
	CardAuthorization                        apijson.Field
	CardPushTransferInstruction              apijson.Field
	CheckDepositInstruction                  apijson.Field
	CheckTransferInstruction                 apijson.Field
	FednowTransferInstruction                apijson.Field
	InboundFednowTransferReturn              apijson.Field
	InboundFundsHold                         apijson.Field
	InboundWireTransferReversal              apijson.Field
	Other                                    apijson.Field
	RealTimePaymentsTransferInstruction      apijson.Field
	SepaInstantTransferInstruction           apijson.Field
	SwiftTransferInstruction                 apijson.Field
	UkFasterPaymentSystemTransferInstruction apijson.Field
	UserInitiatedHold                        apijson.Field
	WireTransferInstruction                  apijson.Field
	raw                                      string
	ExtraFields                              map[string]apijson.Field
}

func (r *PendingTransactionSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceJSON) RawJSON() string {
	return r.raw
}

// The type of the resource. We may add additional possible values for this enum
// over time; your application should be able to handle such additions gracefully.
type PendingTransactionSourceCategory string

const (
	PendingTransactionSourceCategoryAccountTransferInstruction               PendingTransactionSourceCategory = "account_transfer_instruction"
	PendingTransactionSourceCategoryACHTransferInstruction                   PendingTransactionSourceCategory = "ach_transfer_instruction"
	PendingTransactionSourceCategoryCardAuthorization                        PendingTransactionSourceCategory = "card_authorization"
	PendingTransactionSourceCategoryCheckDepositInstruction                  PendingTransactionSourceCategory = "check_deposit_instruction"
	PendingTransactionSourceCategoryCheckTransferInstruction                 PendingTransactionSourceCategory = "check_transfer_instruction"
	PendingTransactionSourceCategoryFednowTransferInstruction                PendingTransactionSourceCategory = "fednow_transfer_instruction"
	PendingTransactionSourceCategoryInboundFednowTransferReturn              PendingTransactionSourceCategory = "inbound_fednow_transfer_return"
	PendingTransactionSourceCategoryInboundFundsHold                         PendingTransactionSourceCategory = "inbound_funds_hold"
	PendingTransactionSourceCategoryUserInitiatedHold                        PendingTransactionSourceCategory = "user_initiated_hold"
	PendingTransactionSourceCategoryRealTimePaymentsTransferInstruction      PendingTransactionSourceCategory = "real_time_payments_transfer_instruction"
	PendingTransactionSourceCategoryWireTransferInstruction                  PendingTransactionSourceCategory = "wire_transfer_instruction"
	PendingTransactionSourceCategoryInboundWireTransferReversal              PendingTransactionSourceCategory = "inbound_wire_transfer_reversal"
	PendingTransactionSourceCategorySwiftTransferInstruction                 PendingTransactionSourceCategory = "swift_transfer_instruction"
	PendingTransactionSourceCategoryCardPushTransferInstruction              PendingTransactionSourceCategory = "card_push_transfer_instruction"
	PendingTransactionSourceCategoryBlockchainOnrampTransferInstruction      PendingTransactionSourceCategory = "blockchain_onramp_transfer_instruction"
	PendingTransactionSourceCategoryBlockchainOfframpTransfer                PendingTransactionSourceCategory = "blockchain_offramp_transfer"
	PendingTransactionSourceCategoryUkFasterPaymentSystemTransferInstruction PendingTransactionSourceCategory = "uk_faster_payment_system_transfer_instruction"
	PendingTransactionSourceCategorySepaInstantTransferInstruction           PendingTransactionSourceCategory = "sepa_instant_transfer_instruction"
	PendingTransactionSourceCategoryOther                                    PendingTransactionSourceCategory = "other"
)

func (r PendingTransactionSourceCategory) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCategoryAccountTransferInstruction, PendingTransactionSourceCategoryACHTransferInstruction, PendingTransactionSourceCategoryCardAuthorization, PendingTransactionSourceCategoryCheckDepositInstruction, PendingTransactionSourceCategoryCheckTransferInstruction, PendingTransactionSourceCategoryFednowTransferInstruction, PendingTransactionSourceCategoryInboundFednowTransferReturn, PendingTransactionSourceCategoryInboundFundsHold, PendingTransactionSourceCategoryUserInitiatedHold, PendingTransactionSourceCategoryRealTimePaymentsTransferInstruction, PendingTransactionSourceCategoryWireTransferInstruction, PendingTransactionSourceCategoryInboundWireTransferReversal, PendingTransactionSourceCategorySwiftTransferInstruction, PendingTransactionSourceCategoryCardPushTransferInstruction, PendingTransactionSourceCategoryBlockchainOnrampTransferInstruction, PendingTransactionSourceCategoryBlockchainOfframpTransfer, PendingTransactionSourceCategoryUkFasterPaymentSystemTransferInstruction, PendingTransactionSourceCategorySepaInstantTransferInstruction, PendingTransactionSourceCategoryOther:
		return true
	}
	return false
}

// An Account Transfer Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `account_transfer_instruction`.
type PendingTransactionSourceAccountTransferInstruction struct {
	// The pending amount in the minor unit of the transaction's currency. For dollars,
	// for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
	// account currency.
	Currency PendingTransactionSourceAccountTransferInstructionCurrency `json:"currency" api:"required"`
	// The identifier of the Account Transfer that led to this Pending Transaction.
	TransferID  string                                                 `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                                 `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceAccountTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceAccountTransferInstructionJSON contains the JSON
// metadata for the struct [PendingTransactionSourceAccountTransferInstruction]
type pendingTransactionSourceAccountTransferInstructionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceAccountTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceAccountTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
// account currency.
type PendingTransactionSourceAccountTransferInstructionCurrency string

const (
	PendingTransactionSourceAccountTransferInstructionCurrencyUsd PendingTransactionSourceAccountTransferInstructionCurrency = "USD"
)

func (r PendingTransactionSourceAccountTransferInstructionCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionSourceAccountTransferInstructionCurrencyUsd:
		return true
	}
	return false
}

// An ACH Transfer Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `ach_transfer_instruction`.
type PendingTransactionSourceACHTransferInstruction struct {
	// The pending amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The identifier of the ACH Transfer that led to this Pending Transaction.
	TransferID  string                                             `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                             `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceACHTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceACHTransferInstructionJSON contains the JSON metadata
// for the struct [PendingTransactionSourceACHTransferInstruction]
type pendingTransactionSourceACHTransferInstructionJSON struct {
	Amount      apijson.Field
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceACHTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceACHTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// A Blockchain Off-Ramp Transfer object. This field will be present in the JSON
// response if and only if `category` is equal to `blockchain_offramp_transfer`.
// Blockchain Off-Ramp Transfers move funds from a Blockchain Address to an
// Account. They're automatically created when funds land in a Blockchain Address.
type PendingTransactionSourceBlockchainOfframpTransfer struct {
	// The Blockchain Off-Ramp Transfer's identifier.
	ID string `json:"id" api:"required"`
	// The token that was received.
	Token PendingTransactionSourceBlockchainOfframpTransferToken `json:"token" api:"required"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The Account the funds were transferred into.
	DestinationAccountID string `json:"destination_account_id" api:"required"`
	// The transaction hash of the blockchain transaction that initiated this transfer.
	InitiatingTransactionHash string `json:"initiating_transaction_hash" api:"required"`
	// The Blockchain Address from which the transfer originated.
	SourceBlockchainAddressID string `json:"source_blockchain_address_id" api:"required"`
	// The lifecycle status of the transfer.
	Status PendingTransactionSourceBlockchainOfframpTransferStatus `json:"status" api:"required"`
	// The Transaction crediting the Account once the transfer is settled.
	TransactionID string `json:"transaction_id" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `blockchain_offramp_transfer`.
	Type PendingTransactionSourceBlockchainOfframpTransferType `json:"type" api:"required"`
	JSON pendingTransactionSourceBlockchainOfframpTransferJSON `json:"-"`
}

// pendingTransactionSourceBlockchainOfframpTransferJSON contains the JSON metadata
// for the struct [PendingTransactionSourceBlockchainOfframpTransfer]
type pendingTransactionSourceBlockchainOfframpTransferJSON struct {
	ID                        apijson.Field
	Token                     apijson.Field
	Amount                    apijson.Field
	CreatedAt                 apijson.Field
	DestinationAccountID      apijson.Field
	InitiatingTransactionHash apijson.Field
	SourceBlockchainAddressID apijson.Field
	Status                    apijson.Field
	TransactionID             apijson.Field
	Type                      apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *PendingTransactionSourceBlockchainOfframpTransfer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceBlockchainOfframpTransferJSON) RawJSON() string {
	return r.raw
}

// The token that was received.
type PendingTransactionSourceBlockchainOfframpTransferToken string

const (
	PendingTransactionSourceBlockchainOfframpTransferTokenUsdc PendingTransactionSourceBlockchainOfframpTransferToken = "usdc"
)

func (r PendingTransactionSourceBlockchainOfframpTransferToken) IsKnown() bool {
	switch r {
	case PendingTransactionSourceBlockchainOfframpTransferTokenUsdc:
		return true
	}
	return false
}

// The lifecycle status of the transfer.
type PendingTransactionSourceBlockchainOfframpTransferStatus string

const (
	PendingTransactionSourceBlockchainOfframpTransferStatusPendingSettlement PendingTransactionSourceBlockchainOfframpTransferStatus = "pending_settlement"
	PendingTransactionSourceBlockchainOfframpTransferStatusSettled           PendingTransactionSourceBlockchainOfframpTransferStatus = "settled"
)

func (r PendingTransactionSourceBlockchainOfframpTransferStatus) IsKnown() bool {
	switch r {
	case PendingTransactionSourceBlockchainOfframpTransferStatusPendingSettlement, PendingTransactionSourceBlockchainOfframpTransferStatusSettled:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `blockchain_offramp_transfer`.
type PendingTransactionSourceBlockchainOfframpTransferType string

const (
	PendingTransactionSourceBlockchainOfframpTransferTypeBlockchainOfframpTransfer PendingTransactionSourceBlockchainOfframpTransferType = "blockchain_offramp_transfer"
)

func (r PendingTransactionSourceBlockchainOfframpTransferType) IsKnown() bool {
	switch r {
	case PendingTransactionSourceBlockchainOfframpTransferTypeBlockchainOfframpTransfer:
		return true
	}
	return false
}

// A Blockchain On-Ramp Transfer Instruction object. This field will be present in
// the JSON response if and only if `category` is equal to
// `blockchain_onramp_transfer_instruction`.
type PendingTransactionSourceBlockchainOnrampTransferInstruction struct {
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The blockchain address the funds are being sent to.
	DestinationBlockchainAddress string `json:"destination_blockchain_address" api:"required"`
	// The identifier of the Blockchain On-Ramp Transfer that led to this Pending
	// Transaction.
	TransferID string                                                          `json:"transfer_id" api:"required"`
	JSON       pendingTransactionSourceBlockchainOnrampTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceBlockchainOnrampTransferInstructionJSON contains the
// JSON metadata for the struct
// [PendingTransactionSourceBlockchainOnrampTransferInstruction]
type pendingTransactionSourceBlockchainOnrampTransferInstructionJSON struct {
	Amount                       apijson.Field
	DestinationBlockchainAddress apijson.Field
	TransferID                   apijson.Field
	raw                          string
	ExtraFields                  map[string]apijson.Field
}

func (r *PendingTransactionSourceBlockchainOnrampTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceBlockchainOnrampTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// A Card Authorization object. This field will be present in the JSON response if
// and only if `category` is equal to `card_authorization`. Card Authorizations are
// temporary holds placed on a customer's funds with the intent to later clear a
// transaction.
type PendingTransactionSourceCardAuthorization struct {
	// The Card Authorization identifier.
	ID string `json:"id" api:"required"`
	// Whether this authorization was approved by Increase, the card network through
	// stand-in processing, or the user through a real-time decision.
	Actioner PendingTransactionSourceCardAuthorizationActioner `json:"actioner" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts PendingTransactionSourceCardAuthorizationAdditionalAmounts `json:"additional_amounts" api:"required"`
	// The pending amount in the minor unit of the transaction's currency. For dollars,
	// for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency PendingTransactionSourceCardAuthorizationCurrency `json:"currency" api:"required"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID string `json:"digital_wallet_token_id" api:"required,nullable"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction PendingTransactionSourceCardAuthorizationDirection `json:"direction" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which this
	// authorization will expire and the pending transaction will be released.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// The healthcare-related fields for this authorization. Only present for specific
	// programs.
	Healthcare PendingTransactionSourceCardAuthorizationHealthcare `json:"healthcare" api:"required,nullable"`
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
	NetworkDetails PendingTransactionSourceCardAuthorizationNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers PendingTransactionSourceCardAuthorizationNetworkIdentifiers `json:"network_identifiers" api:"required"`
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
	ProcessingCategory PendingTransactionSourceCardAuthorizationProcessingCategory `json:"processing_category" api:"required"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The scheme fees associated with this card authorization.
	SchemeFees []PendingTransactionSourceCardAuthorizationSchemeFee `json:"scheme_fees" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `card_authorization`.
	Type PendingTransactionSourceCardAuthorizationType `json:"type" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification PendingTransactionSourceCardAuthorizationVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                                `json:"-" api:"extrafields"`
	JSON         pendingTransactionSourceCardAuthorizationJSON         `json:"-"`
}

// pendingTransactionSourceCardAuthorizationJSON contains the JSON metadata for the
// struct [PendingTransactionSourceCardAuthorization]
type pendingTransactionSourceCardAuthorizationJSON struct {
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

func (r *PendingTransactionSourceCardAuthorization) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationJSON) RawJSON() string {
	return r.raw
}

// Whether this authorization was approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type PendingTransactionSourceCardAuthorizationActioner string

const (
	PendingTransactionSourceCardAuthorizationActionerUser     PendingTransactionSourceCardAuthorizationActioner = "user"
	PendingTransactionSourceCardAuthorizationActionerIncrease PendingTransactionSourceCardAuthorizationActioner = "increase"
	PendingTransactionSourceCardAuthorizationActionerNetwork  PendingTransactionSourceCardAuthorizationActioner = "network"
)

func (r PendingTransactionSourceCardAuthorizationActioner) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationActionerUser, PendingTransactionSourceCardAuthorizationActionerIncrease, PendingTransactionSourceCardAuthorizationActionerNetwork:
		return true
	}
	return false
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type PendingTransactionSourceCardAuthorizationAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic PendingTransactionSourceCardAuthorizationAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental PendingTransactionSourceCardAuthorizationAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original PendingTransactionSourceCardAuthorizationAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription PendingTransactionSourceCardAuthorizationAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge PendingTransactionSourceCardAuthorizationAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit PendingTransactionSourceCardAuthorizationAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown PendingTransactionSourceCardAuthorizationAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision PendingTransactionSourceCardAuthorizationAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   pendingTransactionSourceCardAuthorizationAdditionalAmountsJSON   `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsJSON contains the JSON
// metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmounts]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsJSON struct {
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

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                               `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsClinicJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsClinicJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsClinic]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                               `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsDentalJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsDentalJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsDental]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                 `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsOriginalJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsOriginalJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsOriginal]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                     `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsPrescriptionJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsPrescriptionJSON
// contains the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsPrescription]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                  `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsSurchargeJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsSurchargeJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsSurcharge]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                        `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulativeJSON
// contains the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulative]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                        `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcareJSON
// contains the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcare]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsTransitJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsTransitJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsTransit]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                                `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsUnknownJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsUnknownJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsUnknown]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                               `json:"currency" api:"required"`
	JSON     pendingTransactionSourceCardAuthorizationAdditionalAmountsVisionJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationAdditionalAmountsVisionJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationAdditionalAmountsVision]
type pendingTransactionSourceCardAuthorizationAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type PendingTransactionSourceCardAuthorizationCurrency string

const (
	PendingTransactionSourceCardAuthorizationCurrencyUsd PendingTransactionSourceCardAuthorizationCurrency = "USD"
)

func (r PendingTransactionSourceCardAuthorizationCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationCurrencyUsd:
		return true
	}
	return false
}

// The direction describes the direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type PendingTransactionSourceCardAuthorizationDirection string

const (
	PendingTransactionSourceCardAuthorizationDirectionSettlement PendingTransactionSourceCardAuthorizationDirection = "settlement"
	PendingTransactionSourceCardAuthorizationDirectionRefund     PendingTransactionSourceCardAuthorizationDirection = "refund"
)

func (r PendingTransactionSourceCardAuthorizationDirection) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationDirectionSettlement, PendingTransactionSourceCardAuthorizationDirectionRefund:
		return true
	}
	return false
}

// The healthcare-related fields for this authorization. Only present for specific
// programs.
type PendingTransactionSourceCardAuthorizationHealthcare struct {
	// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
	// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
	// products. The eligibility is determined based on the list of merchants
	// maintained by the Special Interest Group for IIAS Standards (SIGIS).
	MerchantNinetyPercentEligibility PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility `json:"merchant_ninety_percent_eligibility" api:"required"`
	JSON                             pendingTransactionSourceCardAuthorizationHealthcareJSON                             `json:"-"`
}

// pendingTransactionSourceCardAuthorizationHealthcareJSON contains the JSON
// metadata for the struct [PendingTransactionSourceCardAuthorizationHealthcare]
type pendingTransactionSourceCardAuthorizationHealthcareJSON struct {
	MerchantNinetyPercentEligibility apijson.Field
	raw                              string
	ExtraFields                      map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationHealthcareJSON) RawJSON() string {
	return r.raw
}

// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
// products. The eligibility is determined based on the list of merchants
// maintained by the Special Interest Group for IIAS Standards (SIGIS).
type PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility string

const (
	PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible    PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "eligible"
	PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "not_eligible"
)

func (r PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible, PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible:
		return true
	}
	return false
}

// Fields specific to the `network`.
type PendingTransactionSourceCardAuthorizationNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category PendingTransactionSourceCardAuthorizationNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse PendingTransactionSourceCardAuthorizationNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa PendingTransactionSourceCardAuthorizationNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON pendingTransactionSourceCardAuthorizationNetworkDetailsJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationNetworkDetailsJSON contains the JSON
// metadata for the struct
// [PendingTransactionSourceCardAuthorizationNetworkDetails]
type pendingTransactionSourceCardAuthorizationNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type PendingTransactionSourceCardAuthorizationNetworkDetailsCategory string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsCategoryVisa  PendingTransactionSourceCardAuthorizationNetworkDetailsCategory = "visa"
	PendingTransactionSourceCardAuthorizationNetworkDetailsCategoryPulse PendingTransactionSourceCardAuthorizationNetworkDetailsCategory = "pulse"
)

func (r PendingTransactionSourceCardAuthorizationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsCategoryVisa, PendingTransactionSourceCardAuthorizationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type PendingTransactionSourceCardAuthorizationNetworkDetailsPulse struct {
	JSON pendingTransactionSourceCardAuthorizationNetworkDetailsPulseJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationNetworkDetailsPulseJSON contains the
// JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationNetworkDetailsPulse]
type pendingTransactionSourceCardAuthorizationNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    pendingTransactionSourceCardAuthorizationNetworkDetailsVisaJSON                    `json:"-"`
}

// pendingTransactionSourceCardAuthorizationNetworkDetailsVisaJSON contains the
// JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationNetworkDetailsVisa]
type pendingTransactionSourceCardAuthorizationNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The non-fuel products and services in the purchase, as reported by the merchant.
	NonFuelProductCodes []PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode `json:"non_fuel_product_codes" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                                `json:"odometer_reading" api:"required,nullable"`
	JSON            pendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleet]
type pendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	NonFuelProductCodes       apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMotorOil                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "motor_oil"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOilChange                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "oil_change"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeEngineService                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "engine_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTransmissionService                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "transmission_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBrakeService                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "brake_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRepairs                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "repairs"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTiresBatteriesAndAccessories                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tires_batteries_and_accessories"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTires                                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tires"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBatteries                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "batteries"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleAccessories                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_accessories"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleGlass                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_glass"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCarWash                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "car_wash"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeIcing                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "de_icing"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "auxiliary_power_unit_or_aircraft_jump_seat"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHangarFee                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "hangar_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLandingFee                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "landing_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRampFees                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "ramp_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCallOutFee                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "call_out_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftRental                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_rental"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeInstructionFee                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "instruction_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationProductsServices                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_aviation_products_services"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlightPlanningFees                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "flight_planning_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWeatherFees                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "weather_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCharterFee                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "charter_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundHauling                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_ground_hauling"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCommunicationFee                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "communication_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftCleaning                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_cleaning"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCargoHandling                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cargo_handling"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftAccessories                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_accessories"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAvionics                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "avionics"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftMaintenance                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_maintenance"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftFuelAdditive                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_fuel_additive"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCatering                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "catering"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralHealthBeautyCare                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_health_beauty_care"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralGrocery                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_grocery"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSoda                                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "soda"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBeerAlcoholic                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "beer_alcoholic"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDairy                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_dairy"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneous                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSalesTax                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "sales_tax"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeStorage                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "storage"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundPowerUnit                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_ground_power_unit"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftLabor                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_labor"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftWorkOrder                                              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_work_order"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftService                                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTransportation                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "transportation"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlightPlansWeatherBrief                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "flight_plans_weather_brief"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePilotSupplies                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "pilot_supplies"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftParkingFees                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_parking_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftTieDownFees                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_tie_down_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftSanitationFees                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_sanitation_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftParts                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_parts"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOxygen                                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "oxygen"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeFuel                                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "de_fuel"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeReService                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "re_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeStaticDissipaterAdditive                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "static_dissipater_additive"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCorrosionInhibitor                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "corrosion_inhibitor"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirportFees                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "airport_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOvertimeFees                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "overtime_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeItBladder                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "it_bladder"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroundEquipmentServiceFees                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "ground_equipment_service_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSecureFees                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "secure_fees"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlowFee                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "flow_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralAutomotiveMerchandise                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_automotive_merchandise"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOilFilter                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "oil_filter"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWorkOrder                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "work_order"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAntiFreeze                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "anti_freeze"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWasherFluid                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "washer_fluid"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBrakeFluid                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "brake_fluid"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFederalExciseTaxTires                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "federal_excise_tax_tires"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRotation                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tire_rotation"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLube                                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lube"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeInspection                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "inspection"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLabor                                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "labor"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTowing                                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "towing"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRoadService                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "road_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleParts                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_parts"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePreventativeMaintenance                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "preventative_maintenance"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirConditioningService                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "air_conditioning_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeExhaustService                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "exhaust_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBodyWork                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "body_work"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSyntheticOil                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "synthetic_oil"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLamps                                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lamps"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWipers                                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "wipers"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHoses                                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "hoses"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tire_related_wheel_balance_valve_stem"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeServicePackage                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "service_package"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleParking                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_parking"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTruckTankCleaning                                              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "truck_tank_cleaning"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherLubricants                                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "other_lubricants"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_fuel_additives_treatment_injected"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleRental                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_rental"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirFilter                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "air_filter"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehiclePreparation                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_preparation"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFuelSystem                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "fuel_system"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousVehicleProductsServices                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_vehicle_products_services"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDispensedBeverage                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_dispensed_beverage"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHotDispensedBeverages                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "hot_dispensed_beverages"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeColdDispensedBeverages                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cold_dispensed_beverages"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFrozenDispensedBeverages                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "frozen_dispensed_beverages"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherDispensedBeverages                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "other_dispensed_beverages"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralSnacks                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_snacks"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSaltySnacks                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "salty_snacks"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAlternativeSnacks                                              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "alternative_snacks"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSweetSnacksPackaged                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "sweet_snacks_packaged"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralCandy                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_candy"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFluidMilkProducts                                              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "fluid_milk_products"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedIceCreamNovelties                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_ice_cream_novelties"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherDairy                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "other_dairy"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesEdible                                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "groceries_edible"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesNonEdible                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "groceries_non_edible"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesPerishable                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "groceries_perishable"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBreadPackaged                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "bread_packaged"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFrozenFoods                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "frozen_foods"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralAlcohol                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_alcohol"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBeerNonAlcoholic                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "beer_non_alcoholic"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWine                                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "wine"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLiquor                                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "liquor"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDeli                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_deli"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedSandwichesDeliProducts                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_sandwiches_deli_products"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePreparedFoods                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "prepared_foods"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeliItems                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "deli_items"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralFoodservice                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_foodservice"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralLottery                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_lottery"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryInstant                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_instant"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryOnline                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_online"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryOther                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_other"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralMoneyOrder                                              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_money_order"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderVendorPayment                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_vendor_payment"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderPayrollCheck                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_payroll_check"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderGiftCertificate                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_gift_certificate"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRefundCheck                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_refund_check"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderOfficialCheck                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_official_check"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRebateCheck                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_rebate_check"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderDividendCheck                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_dividend_check"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderUtilityCheck                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "money_order_utility_check"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralStoreService                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_store_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHomeDelivery                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "home_delivery"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsPurchase                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "prepaid_cards_purchase"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsActivationRecharge                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "prepaid_cards_activation_recharge"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMembershipLoyalty                                              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "membership_loyalty"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPublications                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_publications"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePinActivatePrepaidCard                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "pin_activate_prepaid_card"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePinReturnPrepaidCard                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "pin_return_prepaid_card"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeEnableDeviceHandsetUnlock                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "enable_device_handset_unlock"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDisableDeviceHandsetLock                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "disable_device_handset_lock"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardActivate                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "third_party_prepaid_card_activate"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardReload                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "third_party_prepaid_card_reload"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardActivate                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "financial_prepaid_card_activate"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardReload                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "financial_prepaid_card_reload"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardActivate                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "proprietary_prepaid_card_activate"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardReload                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "proprietary_prepaid_card_reload"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeActivate                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_purpose_activate"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeReload                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_purpose_reload"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRealTimeRecharge                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "real_time_recharge"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWirelessRealTimeRecharge                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "wireless_real_time_recharge"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSinglePayeeBillPay                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "single_payee_bill_pay"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMultiplePayeeBillPay                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "multiple_payee_bill_pay"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedDieselExhaustFluid                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_diesel_exhaust_fluid"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedB99                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_b99"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedB100                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_b100"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedAdditive                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_additive"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedKerosene                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_kerosene"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedPropane                                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_propane"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousPackagedFuels                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_packaged_fuels"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineService                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "marine_service"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineLabor                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "marine_labor"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineWorkOrder                                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "marine_work_order"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLaunchFee                                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "launch_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSlipRental                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "slip_rental"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousMarineProductsServices                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_marine_products_services"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeScales                                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "scales"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeShower                                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "shower"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRepair                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tire_repair"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLodging                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lodging"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWashOut                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "wash_out"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTrailerWash                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "trailer_wash"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRecreationalVehicleDumpFee                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "recreational_vehicle_dump_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleChargingFee                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "electric_vehicle_charging_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleBatteryExchanges                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "electric_vehicle_battery_exchanges"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTollPayments                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "toll_payments"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSelfServiceCarWash                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "self_service_car_wash"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCarCareDetailing                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "car_care_detailing"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCannabidiol                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cannabidiol"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDiscount                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "discount"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCoupon                                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "coupon"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutInstant                                           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_instant"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOnline                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_online"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOther                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_other"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSplitTender                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "split_tender"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTaxDiscountForgiven                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tax_discount_forgiven"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLocalDiscount                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "local_discount"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "point_of_sale_loyalty_reserved_discount"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBottleDepositRefund                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "bottle_deposit_refund"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousNegativeAdministrative                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_negative_administrative"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTax                                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tax"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCashBack                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cash_back"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCashBackFee                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cash_back_fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFee                                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "fee"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationTax                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_aviation_tax"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "canadian_goods_and_services_tax_or_harmonized_sales_tax_or_value_added_tax"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "canadian_provincial_sales_tax_or_quebec_sales_tax_or_value_added_tax"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSwtRateCanadian                                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "swt_rate_canadian"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeJetFederalExciseTax                                            PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "jet_federal_excise_tax"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAviationGasolineFederalExciseTax                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "aviation_gasoline_federal_excise_tax"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCharity                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "charity"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGratuity                                                       PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "gratuity"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBottleDeposit                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "bottle_deposit"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAdministrative                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_administrative"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralMerchandise                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_merchandise"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralIce                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_ice"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralTobacco                                                 PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_tobacco"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCigarettes                                                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "cigarettes"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTobaccoOther                                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "tobacco_other"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPackagedBeverage                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "general_packaged_beverage"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedBeveragesNonAlcoholic                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_beverages_non_alcoholic"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedJuice                                                  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "packaged_juice"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherPackagedBeverages                                         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "other_packaged_beverages"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeUnknown                                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode = "unknown"
)

func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCode) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMotorOil, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOilChange, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeEngineService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTransmissionService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBrakeService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRepairs, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTiresBatteriesAndAccessories, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTires, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBatteries, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleAccessories, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleGlass, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCarWash, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeIcing, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHangarFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLandingFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRampFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCallOutFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftRental, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeInstructionFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationProductsServices, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlightPlanningFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWeatherFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCharterFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundHauling, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCommunicationFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftCleaning, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCargoHandling, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftAccessories, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAvionics, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftMaintenance, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftFuelAdditive, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCatering, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralHealthBeautyCare, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralGrocery, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSoda, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBeerAlcoholic, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDairy, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneous, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSalesTax, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeStorage, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundPowerUnit, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftLabor, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftWorkOrder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTransportation, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlightPlansWeatherBrief, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePilotSupplies, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftParkingFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftTieDownFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftSanitationFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAircraftParts, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOxygen, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeFuel, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeReService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeStaticDissipaterAdditive, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCorrosionInhibitor, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirportFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOvertimeFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeItBladder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroundEquipmentServiceFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSecureFees, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFlowFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralAutomotiveMerchandise, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOilFilter, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWorkOrder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAntiFreeze, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWasherFluid, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBrakeFluid, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFederalExciseTaxTires, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRotation, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLube, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeInspection, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLabor, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTowing, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRoadService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleParts, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePreventativeMaintenance, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirConditioningService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeExhaustService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBodyWork, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSyntheticOil, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLamps, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWipers, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHoses, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeServicePackage, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleParking, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTruckTankCleaning, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherLubricants, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehicleRental, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAirFilter, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeVehiclePreparation, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFuelSystem, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousVehicleProductsServices, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDispensedBeverage, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHotDispensedBeverages, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeColdDispensedBeverages, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFrozenDispensedBeverages, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherDispensedBeverages, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralSnacks, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSaltySnacks, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAlternativeSnacks, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSweetSnacksPackaged, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralCandy, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFluidMilkProducts, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedIceCreamNovelties, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherDairy, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesEdible, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesNonEdible, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGroceriesPerishable, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBreadPackaged, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFrozenFoods, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralAlcohol, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBeerNonAlcoholic, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWine, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLiquor, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralDeli, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedSandwichesDeliProducts, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePreparedFoods, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDeliItems, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralFoodservice, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralLottery, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryInstant, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryOnline, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryOther, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralMoneyOrder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderVendorPayment, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderPayrollCheck, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderGiftCertificate, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRefundCheck, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderOfficialCheck, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRebateCheck, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderDividendCheck, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderUtilityCheck, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralStoreService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeHomeDelivery, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsPurchase, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsActivationRecharge, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMembershipLoyalty, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPublications, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePinActivatePrepaidCard, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePinReturnPrepaidCard, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeEnableDeviceHandsetUnlock, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDisableDeviceHandsetLock, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardActivate, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardReload, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardActivate, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardReload, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardActivate, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardReload, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeActivate, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeReload, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRealTimeRecharge, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWirelessRealTimeRecharge, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSinglePayeeBillPay, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMultiplePayeeBillPay, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedDieselExhaustFluid, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedB99, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedB100, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedAdditive, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedKerosene, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedPropane, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousPackagedFuels, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineService, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineLabor, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMarineWorkOrder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLaunchFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSlipRental, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousMarineProductsServices, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeScales, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeShower, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTireRepair, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLodging, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeWashOut, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTrailerWash, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeRecreationalVehicleDumpFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleChargingFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleBatteryExchanges, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTollPayments, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSelfServiceCarWash, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCarCareDetailing, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCannabidiol, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeDiscount, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCoupon, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutInstant, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOnline, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOther, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSplitTender, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTaxDiscountForgiven, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeLocalDiscount, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBottleDepositRefund, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousNegativeAdministrative, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTax, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCashBack, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCashBackFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeFee, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationTax, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeSwtRateCanadian, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeJetFederalExciseTax, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeAviationGasolineFederalExciseTax, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCharity, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGratuity, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeBottleDeposit, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAdministrative, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralMerchandise, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralIce, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralTobacco, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeCigarettes, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeTobaccoOther, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeGeneralPackagedBeverage, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedBeveragesNonAlcoholic, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodePackagedJuice, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeOtherPackagedBeverages, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaFleetNonFuelProductCodeUnknown:
		return true
	}
	return false
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError                                              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "unknown"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "barcode"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type PendingTransactionSourceCardAuthorizationNetworkIdentifiers struct {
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
	TransactionID string                                                          `json:"transaction_id" api:"required,nullable"`
	JSON          pendingTransactionSourceCardAuthorizationNetworkIdentifiersJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationNetworkIdentifiersJSON contains the
// JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationNetworkIdentifiers]
type pendingTransactionSourceCardAuthorizationNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// The processing category describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type PendingTransactionSourceCardAuthorizationProcessingCategory string

const (
	PendingTransactionSourceCardAuthorizationProcessingCategoryAccountFunding         PendingTransactionSourceCardAuthorizationProcessingCategory = "account_funding"
	PendingTransactionSourceCardAuthorizationProcessingCategoryAutomaticFuelDispenser PendingTransactionSourceCardAuthorizationProcessingCategory = "automatic_fuel_dispenser"
	PendingTransactionSourceCardAuthorizationProcessingCategoryBillPayment            PendingTransactionSourceCardAuthorizationProcessingCategory = "bill_payment"
	PendingTransactionSourceCardAuthorizationProcessingCategoryOriginalCredit         PendingTransactionSourceCardAuthorizationProcessingCategory = "original_credit"
	PendingTransactionSourceCardAuthorizationProcessingCategoryPurchase               PendingTransactionSourceCardAuthorizationProcessingCategory = "purchase"
	PendingTransactionSourceCardAuthorizationProcessingCategoryQuasiCash              PendingTransactionSourceCardAuthorizationProcessingCategory = "quasi_cash"
	PendingTransactionSourceCardAuthorizationProcessingCategoryRefund                 PendingTransactionSourceCardAuthorizationProcessingCategory = "refund"
	PendingTransactionSourceCardAuthorizationProcessingCategoryCashDisbursement       PendingTransactionSourceCardAuthorizationProcessingCategory = "cash_disbursement"
	PendingTransactionSourceCardAuthorizationProcessingCategoryCashDeposit            PendingTransactionSourceCardAuthorizationProcessingCategory = "cash_deposit"
	PendingTransactionSourceCardAuthorizationProcessingCategoryBalanceInquiry         PendingTransactionSourceCardAuthorizationProcessingCategory = "balance_inquiry"
	PendingTransactionSourceCardAuthorizationProcessingCategoryUnknown                PendingTransactionSourceCardAuthorizationProcessingCategory = "unknown"
)

func (r PendingTransactionSourceCardAuthorizationProcessingCategory) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationProcessingCategoryAccountFunding, PendingTransactionSourceCardAuthorizationProcessingCategoryAutomaticFuelDispenser, PendingTransactionSourceCardAuthorizationProcessingCategoryBillPayment, PendingTransactionSourceCardAuthorizationProcessingCategoryOriginalCredit, PendingTransactionSourceCardAuthorizationProcessingCategoryPurchase, PendingTransactionSourceCardAuthorizationProcessingCategoryQuasiCash, PendingTransactionSourceCardAuthorizationProcessingCategoryRefund, PendingTransactionSourceCardAuthorizationProcessingCategoryCashDisbursement, PendingTransactionSourceCardAuthorizationProcessingCategoryCashDeposit, PendingTransactionSourceCardAuthorizationProcessingCategoryBalanceInquiry, PendingTransactionSourceCardAuthorizationProcessingCategoryUnknown:
		return true
	}
	return false
}

type PendingTransactionSourceCardAuthorizationSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee's
	// currency.
	Currency PendingTransactionSourceCardAuthorizationSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType PendingTransactionSourceCardAuthorizationSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                                 `json:"variable_rate" api:"required,nullable"`
	JSON         pendingTransactionSourceCardAuthorizationSchemeFeeJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationSchemeFeeJSON contains the JSON
// metadata for the struct [PendingTransactionSourceCardAuthorizationSchemeFee]
type pendingTransactionSourceCardAuthorizationSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee's
// currency.
type PendingTransactionSourceCardAuthorizationSchemeFeesCurrency string

const (
	PendingTransactionSourceCardAuthorizationSchemeFeesCurrencyUsd PendingTransactionSourceCardAuthorizationSchemeFeesCurrency = "USD"
)

func (r PendingTransactionSourceCardAuthorizationSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type PendingTransactionSourceCardAuthorizationSchemeFeesFeeType string

const (
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_address_verification_service"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAdvancedAuthorization                         PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_advanced_authorization"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaMessageTransmission                           PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_message_transmission"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationDomestic                   PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_account_verification_domestic"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationInternational              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_account_verification_international"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationCanada                     PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_account_verification_canada"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchaseDomestic                              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_purchase_domestic"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchaseInternational                         PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_purchase_international"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCreditPurchaseToken                           PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_credit_purchase_token"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDebitPurchaseToken                            PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_debit_purchase_token"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaClearingTransmission                          PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_clearing_transmission"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDirectAuthorization                           PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_direct_authorization"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDirectTransactionDomestic                     PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_direct_transaction_domestic"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaServiceCommercialCredit                       PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_service_commercial_credit"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypePulseSwitchFee                                    PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "pulse_switch_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypePulseSwitchFeeCredit                              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "pulse_switch_fee_credit"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypePulseTokenizationFee                              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r PendingTransactionSourceCardAuthorizationSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAdvancedAuthorization, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaMessageTransmission, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationDomestic, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationInternational, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationCanada, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCorporateAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchaseDomestic, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchaseInternational, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCreditPurchaseToken, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDebitPurchaseToken, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaClearingTransmission, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDirectAuthorization, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDirectTransactionDomestic, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaServiceCommercialCredit, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAtmCashDepositDomestic, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypePulseSwitchFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypePulseSwitchFeeCredit, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_authorization`.
type PendingTransactionSourceCardAuthorizationType string

const (
	PendingTransactionSourceCardAuthorizationTypeCardAuthorization PendingTransactionSourceCardAuthorizationType = "card_authorization"
)

func (r PendingTransactionSourceCardAuthorizationType) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationTypeCardAuthorization:
		return true
	}
	return false
}

// Fields related to verification of cardholder-provided values.
type PendingTransactionSourceCardAuthorizationVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode PendingTransactionSourceCardAuthorizationVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress PendingTransactionSourceCardAuthorizationVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName PendingTransactionSourceCardAuthorizationVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           pendingTransactionSourceCardAuthorizationVerificationJSON           `json:"-"`
}

// pendingTransactionSourceCardAuthorizationVerificationJSON contains the JSON
// metadata for the struct [PendingTransactionSourceCardAuthorizationVerification]
type pendingTransactionSourceCardAuthorizationVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type PendingTransactionSourceCardAuthorizationVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   pendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeJSON   `json:"-"`
}

// pendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeJSON
// contains the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationVerificationCardVerificationCode]
type pendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult string

const (
	PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultNotChecked PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult = "not_checked"
	PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultMatch      PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult = "match"
	PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultNoMatch    PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult = "no_match"
)

func (r PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultNotChecked, PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultMatch, PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type PendingTransactionSourceCardAuthorizationVerificationCardholderAddress struct {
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
	Result PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   pendingTransactionSourceCardAuthorizationVerificationCardholderAddressJSON   `json:"-"`
}

// pendingTransactionSourceCardAuthorizationVerificationCardholderAddressJSON
// contains the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationVerificationCardholderAddress]
type pendingTransactionSourceCardAuthorizationVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult string

const (
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultNotChecked                       PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "not_checked"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultMatch                            PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "match"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultNoMatch                          PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "no_match"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultNotChecked, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultMatch, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultNoMatch, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type PendingTransactionSourceCardAuthorizationVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                                  `json:"provided_middle_name" api:"required,nullable"`
	JSON               pendingTransactionSourceCardAuthorizationVerificationCardholderNameJSON `json:"-"`
}

// pendingTransactionSourceCardAuthorizationVerificationCardholderNameJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceCardAuthorizationVerificationCardholderName]
type pendingTransactionSourceCardAuthorizationVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *PendingTransactionSourceCardAuthorizationVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardAuthorizationVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// A Card Push Transfer Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `card_push_transfer_instruction`.
type PendingTransactionSourceCardPushTransferInstruction struct {
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The identifier of the Card Push Transfer that led to this Pending Transaction.
	TransferID string                                                  `json:"transfer_id" api:"required"`
	JSON       pendingTransactionSourceCardPushTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceCardPushTransferInstructionJSON contains the JSON
// metadata for the struct [PendingTransactionSourceCardPushTransferInstruction]
type pendingTransactionSourceCardPushTransferInstructionJSON struct {
	Amount      apijson.Field
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCardPushTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCardPushTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// A Check Deposit Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `check_deposit_instruction`.
type PendingTransactionSourceCheckDepositInstruction struct {
	// The pending amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The identifier of the File containing the image of the back of the check that
	// was deposited.
	BackImageFileID string `json:"back_image_file_id" api:"required,nullable"`
	// The identifier of the Check Deposit.
	CheckDepositID string `json:"check_deposit_id" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency PendingTransactionSourceCheckDepositInstructionCurrency `json:"currency" api:"required"`
	// The identifier of the File containing the image of the front of the check that
	// was deposited.
	FrontImageFileID string                                              `json:"front_image_file_id" api:"required"`
	ExtraFields      map[string]interface{}                              `json:"-" api:"extrafields"`
	JSON             pendingTransactionSourceCheckDepositInstructionJSON `json:"-"`
}

// pendingTransactionSourceCheckDepositInstructionJSON contains the JSON metadata
// for the struct [PendingTransactionSourceCheckDepositInstruction]
type pendingTransactionSourceCheckDepositInstructionJSON struct {
	Amount           apijson.Field
	BackImageFileID  apijson.Field
	CheckDepositID   apijson.Field
	Currency         apijson.Field
	FrontImageFileID apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *PendingTransactionSourceCheckDepositInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCheckDepositInstructionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type PendingTransactionSourceCheckDepositInstructionCurrency string

const (
	PendingTransactionSourceCheckDepositInstructionCurrencyUsd PendingTransactionSourceCheckDepositInstructionCurrency = "USD"
)

func (r PendingTransactionSourceCheckDepositInstructionCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCheckDepositInstructionCurrencyUsd:
		return true
	}
	return false
}

// A Check Transfer Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `check_transfer_instruction`.
type PendingTransactionSourceCheckTransferInstruction struct {
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
	// currency.
	Currency PendingTransactionSourceCheckTransferInstructionCurrency `json:"currency" api:"required"`
	// The identifier of the Check Transfer that led to this Pending Transaction.
	TransferID  string                                               `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                               `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceCheckTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceCheckTransferInstructionJSON contains the JSON metadata
// for the struct [PendingTransactionSourceCheckTransferInstruction]
type pendingTransactionSourceCheckTransferInstructionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceCheckTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceCheckTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
// currency.
type PendingTransactionSourceCheckTransferInstructionCurrency string

const (
	PendingTransactionSourceCheckTransferInstructionCurrencyUsd PendingTransactionSourceCheckTransferInstructionCurrency = "USD"
)

func (r PendingTransactionSourceCheckTransferInstructionCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCheckTransferInstructionCurrencyUsd:
		return true
	}
	return false
}

// A FedNow Transfer Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `fednow_transfer_instruction`.
type PendingTransactionSourceFednowTransferInstruction struct {
	// The identifier of the FedNow Transfer that led to this Pending Transaction.
	TransferID  string                                                `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                                `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceFednowTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceFednowTransferInstructionJSON contains the JSON metadata
// for the struct [PendingTransactionSourceFednowTransferInstruction]
type pendingTransactionSourceFednowTransferInstructionJSON struct {
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceFednowTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceFednowTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// An Inbound FedNow Transfer Return object. This field will be present in the JSON
// response if and only if `category` is equal to `inbound_fednow_transfer_return`.
// An Inbound FedNow Transfer Return is created when Increase has received a FedNow
// transfer and the User requests that it be returned.
type PendingTransactionSourceInboundFednowTransferReturn struct {
	// The identifier of the Inbound FedNow Transfer that is being returned.
	InboundFednowTransferID string `json:"inbound_fednow_transfer_id" api:"required"`
	// The reason for the return.
	Reason      PendingTransactionSourceInboundFednowTransferReturnReason `json:"reason" api:"required"`
	ExtraFields map[string]interface{}                                    `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceInboundFednowTransferReturnJSON   `json:"-"`
}

// pendingTransactionSourceInboundFednowTransferReturnJSON contains the JSON
// metadata for the struct [PendingTransactionSourceInboundFednowTransferReturn]
type pendingTransactionSourceInboundFednowTransferReturnJSON struct {
	InboundFednowTransferID apijson.Field
	Reason                  apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *PendingTransactionSourceInboundFednowTransferReturn) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceInboundFednowTransferReturnJSON) RawJSON() string {
	return r.raw
}

// The reason for the return.
type PendingTransactionSourceInboundFednowTransferReturnReason string

const (
	PendingTransactionSourceInboundFednowTransferReturnReasonDuplicate       PendingTransactionSourceInboundFednowTransferReturnReason = "duplicate"
	PendingTransactionSourceInboundFednowTransferReturnReasonCreditorRequest PendingTransactionSourceInboundFednowTransferReturnReason = "creditor_request"
	PendingTransactionSourceInboundFednowTransferReturnReasonWrongAmount     PendingTransactionSourceInboundFednowTransferReturnReason = "wrong_amount"
	PendingTransactionSourceInboundFednowTransferReturnReasonUnduePayment    PendingTransactionSourceInboundFednowTransferReturnReason = "undue_payment"
	PendingTransactionSourceInboundFednowTransferReturnReasonFraud           PendingTransactionSourceInboundFednowTransferReturnReason = "fraud"
)

func (r PendingTransactionSourceInboundFednowTransferReturnReason) IsKnown() bool {
	switch r {
	case PendingTransactionSourceInboundFednowTransferReturnReasonDuplicate, PendingTransactionSourceInboundFednowTransferReturnReasonCreditorRequest, PendingTransactionSourceInboundFednowTransferReturnReasonWrongAmount, PendingTransactionSourceInboundFednowTransferReturnReasonUnduePayment, PendingTransactionSourceInboundFednowTransferReturnReasonFraud:
		return true
	}
	return false
}

// An Inbound Funds Hold object. This field will be present in the JSON response if
// and only if `category` is equal to `inbound_funds_hold`. We hold funds for
// certain transaction types to account for return windows where funds might still
// be clawed back by the sending institution.
type PendingTransactionSourceInboundFundsHold struct {
	// The held amount in the minor unit of the account's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// When the hold will be released automatically. Certain conditions may cause it to
	// be released before this time.
	AutomaticallyReleasesAt time.Time `json:"automatically_releases_at" api:"required" format:"date-time"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the hold
	// was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the hold's
	// currency.
	Currency PendingTransactionSourceInboundFundsHoldCurrency `json:"currency" api:"required"`
	// The ID of the Transaction for which funds were held.
	HeldTransactionID string `json:"held_transaction_id" api:"required,nullable"`
	// The ID of the Pending Transaction representing the held funds.
	PendingTransactionID string `json:"pending_transaction_id" api:"required,nullable"`
	// When the hold was released (if it has been released).
	ReleasedAt time.Time `json:"released_at" api:"required,nullable" format:"date-time"`
	// The status of the hold.
	Status PendingTransactionSourceInboundFundsHoldStatus `json:"status" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `inbound_funds_hold`.
	Type        PendingTransactionSourceInboundFundsHoldType `json:"type" api:"required"`
	ExtraFields map[string]interface{}                       `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceInboundFundsHoldJSON `json:"-"`
}

// pendingTransactionSourceInboundFundsHoldJSON contains the JSON metadata for the
// struct [PendingTransactionSourceInboundFundsHold]
type pendingTransactionSourceInboundFundsHoldJSON struct {
	Amount                  apijson.Field
	AutomaticallyReleasesAt apijson.Field
	CreatedAt               apijson.Field
	Currency                apijson.Field
	HeldTransactionID       apijson.Field
	PendingTransactionID    apijson.Field
	ReleasedAt              apijson.Field
	Status                  apijson.Field
	Type                    apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *PendingTransactionSourceInboundFundsHold) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceInboundFundsHoldJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the hold's
// currency.
type PendingTransactionSourceInboundFundsHoldCurrency string

const (
	PendingTransactionSourceInboundFundsHoldCurrencyUsd PendingTransactionSourceInboundFundsHoldCurrency = "USD"
)

func (r PendingTransactionSourceInboundFundsHoldCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionSourceInboundFundsHoldCurrencyUsd:
		return true
	}
	return false
}

// The status of the hold.
type PendingTransactionSourceInboundFundsHoldStatus string

const (
	PendingTransactionSourceInboundFundsHoldStatusHeld     PendingTransactionSourceInboundFundsHoldStatus = "held"
	PendingTransactionSourceInboundFundsHoldStatusComplete PendingTransactionSourceInboundFundsHoldStatus = "complete"
)

func (r PendingTransactionSourceInboundFundsHoldStatus) IsKnown() bool {
	switch r {
	case PendingTransactionSourceInboundFundsHoldStatusHeld, PendingTransactionSourceInboundFundsHoldStatusComplete:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `inbound_funds_hold`.
type PendingTransactionSourceInboundFundsHoldType string

const (
	PendingTransactionSourceInboundFundsHoldTypeInboundFundsHold PendingTransactionSourceInboundFundsHoldType = "inbound_funds_hold"
)

func (r PendingTransactionSourceInboundFundsHoldType) IsKnown() bool {
	switch r {
	case PendingTransactionSourceInboundFundsHoldTypeInboundFundsHold:
		return true
	}
	return false
}

// An Inbound Wire Transfer Reversal object. This field will be present in the JSON
// response if and only if `category` is equal to `inbound_wire_transfer_reversal`.
// An Inbound Wire Transfer Reversal is created when Increase has received a wire
// and the User requests that it be reversed.
type PendingTransactionSourceInboundWireTransferReversal struct {
	// The ID of the Inbound Wire Transfer that is being reversed.
	InboundWireTransferID string                                                  `json:"inbound_wire_transfer_id" api:"required"`
	ExtraFields           map[string]interface{}                                  `json:"-" api:"extrafields"`
	JSON                  pendingTransactionSourceInboundWireTransferReversalJSON `json:"-"`
}

// pendingTransactionSourceInboundWireTransferReversalJSON contains the JSON
// metadata for the struct [PendingTransactionSourceInboundWireTransferReversal]
type pendingTransactionSourceInboundWireTransferReversalJSON struct {
	InboundWireTransferID apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *PendingTransactionSourceInboundWireTransferReversal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceInboundWireTransferReversalJSON) RawJSON() string {
	return r.raw
}

// If the category of this object is equal to `other`, this field will contain an
// empty object, otherwise it will contain null.
type PendingTransactionSourceOther struct {
	JSON pendingTransactionSourceOtherJSON `json:"-"`
}

// pendingTransactionSourceOtherJSON contains the JSON metadata for the struct
// [PendingTransactionSourceOther]
type pendingTransactionSourceOtherJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceOther) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceOtherJSON) RawJSON() string {
	return r.raw
}

// A Real-Time Payments Transfer Instruction object. This field will be present in
// the JSON response if and only if `category` is equal to
// `real_time_payments_transfer_instruction`.
type PendingTransactionSourceRealTimePaymentsTransferInstruction struct {
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The identifier of the Real-Time Payments Transfer that led to this Pending
	// Transaction.
	TransferID string                                                          `json:"transfer_id" api:"required"`
	JSON       pendingTransactionSourceRealTimePaymentsTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceRealTimePaymentsTransferInstructionJSON contains the
// JSON metadata for the struct
// [PendingTransactionSourceRealTimePaymentsTransferInstruction]
type pendingTransactionSourceRealTimePaymentsTransferInstructionJSON struct {
	Amount      apijson.Field
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceRealTimePaymentsTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceRealTimePaymentsTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// A SEPA Instant Transfer Instruction object. This field will be present in the
// JSON response if and only if `category` is equal to
// `sepa_instant_transfer_instruction`.
type PendingTransactionSourceSepaInstantTransferInstruction struct {
	// The transfer amount in EUR cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code for the
	// transfer's currency. This is always `EUR`.
	Currency    PendingTransactionSourceSepaInstantTransferInstructionCurrency `json:"currency" api:"required"`
	ExtraFields map[string]interface{}                                         `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceSepaInstantTransferInstructionJSON     `json:"-"`
}

// pendingTransactionSourceSepaInstantTransferInstructionJSON contains the JSON
// metadata for the struct [PendingTransactionSourceSepaInstantTransferInstruction]
type pendingTransactionSourceSepaInstantTransferInstructionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceSepaInstantTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceSepaInstantTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code for the
// transfer's currency. This is always `EUR`.
type PendingTransactionSourceSepaInstantTransferInstructionCurrency string

const (
	PendingTransactionSourceSepaInstantTransferInstructionCurrencyEur PendingTransactionSourceSepaInstantTransferInstructionCurrency = "EUR"
)

func (r PendingTransactionSourceSepaInstantTransferInstructionCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionSourceSepaInstantTransferInstructionCurrencyEur:
		return true
	}
	return false
}

// A Swift Transfer Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `swift_transfer_instruction`.
type PendingTransactionSourceSwiftTransferInstruction struct {
	// The identifier of the Swift Transfer that led to this Pending Transaction.
	TransferID  string                                               `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                               `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceSwiftTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceSwiftTransferInstructionJSON contains the JSON metadata
// for the struct [PendingTransactionSourceSwiftTransferInstruction]
type pendingTransactionSourceSwiftTransferInstructionJSON struct {
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceSwiftTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceSwiftTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// An UK Faster Payment System Transfer Instruction object. This field will be
// present in the JSON response if and only if `category` is equal to
// `uk_faster_payment_system_transfer_instruction`.
type PendingTransactionSourceUkFasterPaymentSystemTransferInstruction struct {
	// The transfer amount in GBP pence.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code for the
	// transfer's currency. This is always `GBP`.
	Currency    PendingTransactionSourceUkFasterPaymentSystemTransferInstructionCurrency `json:"currency" api:"required"`
	ExtraFields map[string]interface{}                                                   `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceUkFasterPaymentSystemTransferInstructionJSON     `json:"-"`
}

// pendingTransactionSourceUkFasterPaymentSystemTransferInstructionJSON contains
// the JSON metadata for the struct
// [PendingTransactionSourceUkFasterPaymentSystemTransferInstruction]
type pendingTransactionSourceUkFasterPaymentSystemTransferInstructionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PendingTransactionSourceUkFasterPaymentSystemTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceUkFasterPaymentSystemTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code for the
// transfer's currency. This is always `GBP`.
type PendingTransactionSourceUkFasterPaymentSystemTransferInstructionCurrency string

const (
	PendingTransactionSourceUkFasterPaymentSystemTransferInstructionCurrencyGbp PendingTransactionSourceUkFasterPaymentSystemTransferInstructionCurrency = "GBP"
)

func (r PendingTransactionSourceUkFasterPaymentSystemTransferInstructionCurrency) IsKnown() bool {
	switch r {
	case PendingTransactionSourceUkFasterPaymentSystemTransferInstructionCurrencyGbp:
		return true
	}
	return false
}

// A Wire Transfer Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `wire_transfer_instruction`.
type PendingTransactionSourceWireTransferInstruction struct {
	// The account number for the destination account.
	AccountNumber string `json:"account_number" api:"required"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The message that will show on the recipient's bank statement.
	MessageToRecipient string `json:"message_to_recipient" api:"required"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// destination account.
	RoutingNumber string `json:"routing_number" api:"required"`
	// The identifier of the Wire Transfer that led to this Pending Transaction.
	TransferID  string                                              `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                              `json:"-" api:"extrafields"`
	JSON        pendingTransactionSourceWireTransferInstructionJSON `json:"-"`
}

// pendingTransactionSourceWireTransferInstructionJSON contains the JSON metadata
// for the struct [PendingTransactionSourceWireTransferInstruction]
type pendingTransactionSourceWireTransferInstructionJSON struct {
	AccountNumber      apijson.Field
	Amount             apijson.Field
	MessageToRecipient apijson.Field
	RoutingNumber      apijson.Field
	TransferID         apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *PendingTransactionSourceWireTransferInstruction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r pendingTransactionSourceWireTransferInstructionJSON) RawJSON() string {
	return r.raw
}

// Whether the Pending Transaction has been confirmed and has an associated
// Transaction.
type PendingTransactionStatus string

const (
	PendingTransactionStatusPending  PendingTransactionStatus = "pending"
	PendingTransactionStatusComplete PendingTransactionStatus = "complete"
)

func (r PendingTransactionStatus) IsKnown() bool {
	switch r {
	case PendingTransactionStatusPending, PendingTransactionStatusComplete:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `pending_transaction`.
type PendingTransactionType string

const (
	PendingTransactionTypePendingTransaction PendingTransactionType = "pending_transaction"
)

func (r PendingTransactionType) IsKnown() bool {
	switch r {
	case PendingTransactionTypePendingTransaction:
		return true
	}
	return false
}

type PendingTransactionNewParams struct {
	// The Account to place the hold on.
	AccountID param.Field[string] `json:"account_id" api:"required"`
	// The amount to hold in the minor unit of the account's currency. For dollars, for
	// example, this is cents. This should be a negative amount: To hold $1.00 from the
	// account, pass -100 as `amount`.
	Amount param.Field[int64] `json:"amount" api:"required"`
	// The description you choose to give the hold.
	Description param.Field[string] `json:"description"`
}

func (r PendingTransactionNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PendingTransactionListParams struct {
	// Filter pending transactions to those belonging to the specified Account.
	AccountID param.Field[string]                                `query:"account_id"`
	Category  param.Field[PendingTransactionListParamsCategory]  `query:"category"`
	CreatedAt param.Field[PendingTransactionListParamsCreatedAt] `query:"created_at"`
	// Return the page of entries after this one.
	Cursor param.Field[string] `query:"cursor"`
	// Limit the size of the list that is returned. The default (and maximum) is 100
	// objects.
	//
	// Defaults to `100`.
	Limit param.Field[int64] `query:"limit"`
	// Filter pending transactions to those belonging to the specified Route.
	RouteID param.Field[string]                             `query:"route_id"`
	Status  param.Field[PendingTransactionListParamsStatus] `query:"status"`
}

// URLQuery serializes [PendingTransactionListParams]'s query parameters as
// `url.Values`.
func (r PendingTransactionListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type PendingTransactionListParamsCategory struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In param.Field[[]PendingTransactionListParamsCategoryIn] `query:"in"`
}

// URLQuery serializes [PendingTransactionListParamsCategory]'s query parameters as
// `url.Values`.
func (r PendingTransactionListParamsCategory) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type PendingTransactionListParamsCategoryIn string

const (
	PendingTransactionListParamsCategoryInAccountTransferInstruction               PendingTransactionListParamsCategoryIn = "account_transfer_instruction"
	PendingTransactionListParamsCategoryInACHTransferInstruction                   PendingTransactionListParamsCategoryIn = "ach_transfer_instruction"
	PendingTransactionListParamsCategoryInCardAuthorization                        PendingTransactionListParamsCategoryIn = "card_authorization"
	PendingTransactionListParamsCategoryInCheckDepositInstruction                  PendingTransactionListParamsCategoryIn = "check_deposit_instruction"
	PendingTransactionListParamsCategoryInCheckTransferInstruction                 PendingTransactionListParamsCategoryIn = "check_transfer_instruction"
	PendingTransactionListParamsCategoryInFednowTransferInstruction                PendingTransactionListParamsCategoryIn = "fednow_transfer_instruction"
	PendingTransactionListParamsCategoryInInboundFednowTransferReturn              PendingTransactionListParamsCategoryIn = "inbound_fednow_transfer_return"
	PendingTransactionListParamsCategoryInInboundFundsHold                         PendingTransactionListParamsCategoryIn = "inbound_funds_hold"
	PendingTransactionListParamsCategoryInUserInitiatedHold                        PendingTransactionListParamsCategoryIn = "user_initiated_hold"
	PendingTransactionListParamsCategoryInRealTimePaymentsTransferInstruction      PendingTransactionListParamsCategoryIn = "real_time_payments_transfer_instruction"
	PendingTransactionListParamsCategoryInWireTransferInstruction                  PendingTransactionListParamsCategoryIn = "wire_transfer_instruction"
	PendingTransactionListParamsCategoryInInboundWireTransferReversal              PendingTransactionListParamsCategoryIn = "inbound_wire_transfer_reversal"
	PendingTransactionListParamsCategoryInSwiftTransferInstruction                 PendingTransactionListParamsCategoryIn = "swift_transfer_instruction"
	PendingTransactionListParamsCategoryInCardPushTransferInstruction              PendingTransactionListParamsCategoryIn = "card_push_transfer_instruction"
	PendingTransactionListParamsCategoryInBlockchainOnrampTransferInstruction      PendingTransactionListParamsCategoryIn = "blockchain_onramp_transfer_instruction"
	PendingTransactionListParamsCategoryInBlockchainOfframpTransfer                PendingTransactionListParamsCategoryIn = "blockchain_offramp_transfer"
	PendingTransactionListParamsCategoryInUkFasterPaymentSystemTransferInstruction PendingTransactionListParamsCategoryIn = "uk_faster_payment_system_transfer_instruction"
	PendingTransactionListParamsCategoryInSepaInstantTransferInstruction           PendingTransactionListParamsCategoryIn = "sepa_instant_transfer_instruction"
	PendingTransactionListParamsCategoryInOther                                    PendingTransactionListParamsCategoryIn = "other"
)

func (r PendingTransactionListParamsCategoryIn) IsKnown() bool {
	switch r {
	case PendingTransactionListParamsCategoryInAccountTransferInstruction, PendingTransactionListParamsCategoryInACHTransferInstruction, PendingTransactionListParamsCategoryInCardAuthorization, PendingTransactionListParamsCategoryInCheckDepositInstruction, PendingTransactionListParamsCategoryInCheckTransferInstruction, PendingTransactionListParamsCategoryInFednowTransferInstruction, PendingTransactionListParamsCategoryInInboundFednowTransferReturn, PendingTransactionListParamsCategoryInInboundFundsHold, PendingTransactionListParamsCategoryInUserInitiatedHold, PendingTransactionListParamsCategoryInRealTimePaymentsTransferInstruction, PendingTransactionListParamsCategoryInWireTransferInstruction, PendingTransactionListParamsCategoryInInboundWireTransferReversal, PendingTransactionListParamsCategoryInSwiftTransferInstruction, PendingTransactionListParamsCategoryInCardPushTransferInstruction, PendingTransactionListParamsCategoryInBlockchainOnrampTransferInstruction, PendingTransactionListParamsCategoryInBlockchainOfframpTransfer, PendingTransactionListParamsCategoryInUkFasterPaymentSystemTransferInstruction, PendingTransactionListParamsCategoryInSepaInstantTransferInstruction, PendingTransactionListParamsCategoryInOther:
		return true
	}
	return false
}

type PendingTransactionListParamsCreatedAt struct {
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

// URLQuery serializes [PendingTransactionListParamsCreatedAt]'s query parameters
// as `url.Values`.
func (r PendingTransactionListParamsCreatedAt) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type PendingTransactionListParamsStatus struct {
	// Filter Pending Transactions for those with the specified status. By default only
	// Pending Transactions with status `pending` will be returned. For GET requests,
	// this should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In param.Field[[]PendingTransactionListParamsStatusIn] `query:"in"`
}

// URLQuery serializes [PendingTransactionListParamsStatus]'s query parameters as
// `url.Values`.
func (r PendingTransactionListParamsStatus) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type PendingTransactionListParamsStatusIn string

const (
	PendingTransactionListParamsStatusInPending  PendingTransactionListParamsStatusIn = "pending"
	PendingTransactionListParamsStatusInComplete PendingTransactionListParamsStatusIn = "complete"
)

func (r PendingTransactionListParamsStatusIn) IsKnown() bool {
	switch r {
	case PendingTransactionListParamsStatusInPending, PendingTransactionListParamsStatusInComplete:
		return true
	}
	return false
}
