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

// TransactionService contains methods and other services that help with
// interacting with the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTransactionService] method instead.
type TransactionService struct {
	Options []option.RequestOption
}

// NewTransactionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewTransactionService(opts ...option.RequestOption) (r *TransactionService) {
	r = &TransactionService{}
	r.Options = opts
	return
}

// Retrieve a Transaction
func (r *TransactionService) Get(ctx context.Context, transactionID string, opts ...option.RequestOption) (res *Transaction, err error) {
	opts = slices.Concat(r.Options, opts)
	if transactionID == "" {
		err = errors.New("missing required transaction_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("transactions/%s", transactionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List Transactions
func (r *TransactionService) List(ctx context.Context, query TransactionListParams, opts ...option.RequestOption) (res *pagination.Page[Transaction], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "transactions"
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

// List Transactions
func (r *TransactionService) ListAutoPaging(ctx context.Context, query TransactionListParams, opts ...option.RequestOption) *pagination.PageAutoPager[Transaction] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Transactions are the immutable additions and removals of money from your bank
// account. They're the equivalent of line items on your bank statement. To learn
// more, see [Transactions and Transfers](/documentation/transactions-transfers).
type Transaction struct {
	// The Transaction identifier.
	ID string `json:"id" api:"required"`
	// The identifier for the Account the Transaction belongs to.
	AccountID string `json:"account_id" api:"required"`
	// The Transaction amount in the minor unit of its currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Transaction occurred.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// Transaction's currency. This will match the currency on the Transaction's
	// Account.
	Currency TransactionCurrency `json:"currency" api:"required"`
	// An informational message describing this transaction. Use the fields in `source`
	// to get more detailed information. This field appears as the line-item on the
	// statement.
	Description string `json:"description" api:"required"`
	// The identifier for the route this Transaction came through. Routes are things
	// like cards and ACH details.
	RouteID string `json:"route_id" api:"required,nullable"`
	// The type of the route this Transaction came through.
	RouteType TransactionRouteType `json:"route_type" api:"required,nullable"`
	// This is an object giving more details on the network-level event that caused the
	// Transaction. Note that for backwards compatibility reasons, additional
	// undocumented keys may appear in this object. These should be treated as
	// deprecated and will be removed in the future.
	Source TransactionSource `json:"source" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `transaction`.
	Type        TransactionType        `json:"type" api:"required"`
	ExtraFields map[string]interface{} `json:"-" api:"extrafields"`
	JSON        transactionJSON        `json:"-"`
}

// transactionJSON contains the JSON metadata for the struct [Transaction]
type transactionJSON struct {
	ID          apijson.Field
	AccountID   apijson.Field
	Amount      apijson.Field
	CreatedAt   apijson.Field
	Currency    apijson.Field
	Description apijson.Field
	RouteID     apijson.Field
	RouteType   apijson.Field
	Source      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *Transaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// Transaction's currency. This will match the currency on the Transaction's
// Account.
type TransactionCurrency string

const (
	TransactionCurrencyUsd TransactionCurrency = "USD"
)

func (r TransactionCurrency) IsKnown() bool {
	switch r {
	case TransactionCurrencyUsd:
		return true
	}
	return false
}

// The type of the route this Transaction came through.
type TransactionRouteType string

const (
	TransactionRouteTypeAccountNumber TransactionRouteType = "account_number"
	TransactionRouteTypeCard          TransactionRouteType = "card"
	TransactionRouteTypeLockbox       TransactionRouteType = "lockbox"
)

func (r TransactionRouteType) IsKnown() bool {
	switch r {
	case TransactionRouteTypeAccountNumber, TransactionRouteTypeCard, TransactionRouteTypeLockbox:
		return true
	}
	return false
}

// This is an object giving more details on the network-level event that caused the
// Transaction. Note that for backwards compatibility reasons, additional
// undocumented keys may appear in this object. These should be treated as
// deprecated and will be removed in the future.
type TransactionSource struct {
	// The type of the resource. We may add additional possible values for this enum
	// over time; your application should be able to handle such additions gracefully.
	Category TransactionSourceCategory `json:"category" api:"required"`
	// An Account Revenue Payment object. This field will be present in the JSON
	// response if and only if `category` is equal to `account_revenue_payment`. An
	// Account Revenue Payment represents a payment made to an account from the bank.
	// Account revenue is a type of non-interest income.
	AccountRevenuePayment TransactionSourceAccountRevenuePayment `json:"account_revenue_payment" api:"nullable"`
	// An Account Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `account_transfer_intention`. Two
	// Account Transfer Intentions are created from each Account Transfer. One
	// decrements the source account, and the other increments the destination account.
	AccountTransferIntention TransactionSourceAccountTransferIntention `json:"account_transfer_intention" api:"nullable"`
	// An ACH Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `ach_transfer_intention`. An ACH
	// Transfer Intention is created from an ACH Transfer. It reflects the intention to
	// move money into or out of an Increase account via the ACH network.
	ACHTransferIntention TransactionSourceACHTransferIntention `json:"ach_transfer_intention" api:"nullable"`
	// An ACH Transfer Rejection object. This field will be present in the JSON
	// response if and only if `category` is equal to `ach_transfer_rejection`. An ACH
	// Transfer Rejection is created when an ACH Transfer is rejected by Increase. It
	// offsets the ACH Transfer Intention. These rejections are rare.
	ACHTransferRejection TransactionSourceACHTransferRejection `json:"ach_transfer_rejection" api:"nullable"`
	// An ACH Transfer Return object. This field will be present in the JSON response
	// if and only if `category` is equal to `ach_transfer_return`. An ACH Transfer
	// Return is created when an ACH Transfer is returned by the receiving bank. It
	// offsets the ACH Transfer Intention. ACH Transfer Returns usually occur within
	// the first two business days after the transfer is initiated, but can occur much
	// later. The return appears as a new posted Transaction; no Pending Transaction is
	// created.
	ACHTransferReturn TransactionSourceACHTransferReturn `json:"ach_transfer_return" api:"nullable"`
	// A Blockchain Off-Ramp Transfer Settlement object. This field will be present in
	// the JSON response if and only if `category` is equal to
	// `blockchain_offramp_transfer_settlement`.
	BlockchainOfframpTransferSettlement TransactionSourceBlockchainOfframpTransferSettlement `json:"blockchain_offramp_transfer_settlement" api:"nullable"`
	// A Blockchain On-Ramp Transfer Intention object. This field will be present in
	// the JSON response if and only if `category` is equal to
	// `blockchain_onramp_transfer_intention`.
	BlockchainOnrampTransferIntention TransactionSourceBlockchainOnrampTransferIntention `json:"blockchain_onramp_transfer_intention" api:"nullable"`
	// A Legacy Card Dispute Acceptance object. This field will be present in the JSON
	// response if and only if `category` is equal to `card_dispute_acceptance`.
	// Contains the details of a successful Card Dispute.
	CardDisputeAcceptance TransactionSourceCardDisputeAcceptance `json:"card_dispute_acceptance" api:"nullable"`
	// A Card Dispute Financial object. This field will be present in the JSON response
	// if and only if `category` is equal to `card_dispute_financial`. Financial event
	// related to a Card Dispute.
	CardDisputeFinancial TransactionSourceCardDisputeFinancial `json:"card_dispute_financial" api:"nullable"`
	// A Legacy Card Dispute Loss object. This field will be present in the JSON
	// response if and only if `category` is equal to `card_dispute_loss`. Contains the
	// details of a lost Card Dispute.
	CardDisputeLoss TransactionSourceCardDisputeLoss `json:"card_dispute_loss" api:"nullable"`
	// A Card Dispute Provisional Credit object. This field will be present in the JSON
	// response if and only if `category` is equal to
	// `card_dispute_provisional_credit`. A provisional credit given to the cardholder
	// while a Card Dispute is investigated, or its reversal. Two Transactions are
	// created: one on the cardholder's Account, and the other on the provisional
	// credit funding Account.
	CardDisputeProvisionalCredit TransactionSourceCardDisputeProvisionalCredit `json:"card_dispute_provisional_credit" api:"nullable"`
	// A Card Financial object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_financial`. Card Financials are card
	// transactions that have cleared and settled. Unlike a Card Settlement, which
	// clears a previous authorization, a Card Financial is usually authorized and
	// cleared in a single message. On single-message networks, an acquirer can instead
	// send an authorization followed by a non-declinable advice to complete it. In
	// that case, the Card Financial has an `actioner` of `network` and completes the
	// earlier Card Authorization on the same Card Payment.
	CardFinancial TransactionSourceCardFinancial `json:"card_financial" api:"nullable"`
	// A Card Push Transfer Acceptance object. This field will be present in the JSON
	// response if and only if `category` is equal to `card_push_transfer_acceptance`.
	// A Card Push Transfer Acceptance is created when an Outbound Card Push Transfer
	// sent from Increase is accepted by the receiving bank.
	CardPushTransferAcceptance TransactionSourceCardPushTransferAcceptance `json:"card_push_transfer_acceptance" api:"nullable"`
	// A Card Refund object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_refund`. Card Refunds move money back to
	// the cardholder. While they are usually connected to a Card Settlement, an
	// acquirer can also refund money directly to a card without relation to a
	// transaction.
	CardRefund TransactionSourceCardRefund `json:"card_refund" api:"nullable"`
	// A Card Revenue Payment object. This field will be present in the JSON response
	// if and only if `category` is equal to `card_revenue_payment`. Card Revenue
	// Payments reflect earnings from fees on card transactions.
	CardRevenuePayment TransactionSourceCardRevenuePayment `json:"card_revenue_payment" api:"nullable"`
	// A Card Settlement object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_settlement`. Card Settlements are card
	// transactions that have cleared and settled. While a settlement is usually
	// preceded by an authorization, an acquirer can also directly clear a transaction
	// without first authorizing it.
	CardSettlement TransactionSourceCardSettlement `json:"card_settlement" api:"nullable"`
	// A Cashback Payment object. This field will be present in the JSON response if
	// and only if `category` is equal to `cashback_payment`. A Cashback Payment
	// represents the cashback paid to a cardholder for a given period. Cashback is
	// usually paid monthly for the prior month's transactions.
	CashbackPayment TransactionSourceCashbackPayment `json:"cashback_payment" api:"nullable"`
	// A Check Deposit Acceptance object. This field will be present in the JSON
	// response if and only if `category` is equal to `check_deposit_acceptance`. A
	// Check Deposit Acceptance is created when a Check Deposit is processed and its
	// details confirmed. Check Deposits may be returned by the receiving bank, which
	// will appear as a Check Deposit Return.
	CheckDepositAcceptance TransactionSourceCheckDepositAcceptance `json:"check_deposit_acceptance" api:"nullable"`
	// A Check Deposit Return object. This field will be present in the JSON response
	// if and only if `category` is equal to `check_deposit_return`. A Check Deposit
	// Return is created when a Check Deposit is returned by the bank holding the
	// account it was drawn against. Check Deposits may be returned for a variety of
	// reasons, including insufficient funds or a mismatched account number. Usually,
	// checks are returned within the first 7 days after the deposit is made.
	CheckDepositReturn TransactionSourceCheckDepositReturn `json:"check_deposit_return" api:"nullable"`
	// A Check Transfer Deposit object. This field will be present in the JSON response
	// if and only if `category` is equal to `check_transfer_deposit`. An Inbound Check
	// is a check drawn on an Increase account that has been deposited by an external
	// bank account. These types of checks are not pre-registered.
	CheckTransferDeposit TransactionSourceCheckTransferDeposit `json:"check_transfer_deposit" api:"nullable"`
	// A FedNow Transfer Acknowledgement object. This field will be present in the JSON
	// response if and only if `category` is equal to
	// `fednow_transfer_acknowledgement`. A FedNow Transfer Acknowledgement is created
	// when a FedNow Transfer sent from Increase is acknowledged by the receiving bank.
	FednowTransferAcknowledgement TransactionSourceFednowTransferAcknowledgement `json:"fednow_transfer_acknowledgement" api:"nullable"`
	// A FedNow Transfer Return object. This field will be present in the JSON response
	// if and only if `category` is equal to `fednow_transfer_return`. A FedNow
	// Transfer Return is created when a FedNow Transfer sent from Increase is returned
	// by the recipient's bank.
	FednowTransferReturn TransactionSourceFednowTransferReturn `json:"fednow_transfer_return" api:"nullable"`
	// A Fee Payment object. This field will be present in the JSON response if and
	// only if `category` is equal to `fee_payment`. A Fee Payment represents a payment
	// made to Increase.
	FeePayment TransactionSourceFeePayment `json:"fee_payment" api:"nullable"`
	// An Inbound ACH Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `inbound_ach_transfer`. An
	// Inbound ACH Transfer Intention is created when an ACH transfer is initiated at
	// another bank and received by Increase.
	InboundACHTransfer TransactionSourceInboundACHTransfer `json:"inbound_ach_transfer" api:"nullable"`
	// An Inbound ACH Transfer Return Intention object. This field will be present in
	// the JSON response if and only if `category` is equal to
	// `inbound_ach_transfer_return_intention`. An Inbound ACH Transfer Return
	// Intention is created when an ACH transfer is initiated at another bank and
	// returned by Increase.
	InboundACHTransferReturnIntention TransactionSourceInboundACHTransferReturnIntention `json:"inbound_ach_transfer_return_intention" api:"nullable"`
	// An Inbound Check Adjustment object. This field will be present in the JSON
	// response if and only if `category` is equal to `inbound_check_adjustment`. An
	// Inbound Check Adjustment is created when Increase receives an adjustment for a
	// check or return deposited through Check 21.
	InboundCheckAdjustment TransactionSourceInboundCheckAdjustment `json:"inbound_check_adjustment" api:"nullable"`
	// An Inbound Check Deposit Return Intention object. This field will be present in
	// the JSON response if and only if `category` is equal to
	// `inbound_check_deposit_return_intention`. An Inbound Check Deposit Return
	// Intention is created when Increase receives an Inbound Check and the User
	// requests that it be returned.
	InboundCheckDepositReturnIntention TransactionSourceInboundCheckDepositReturnIntention `json:"inbound_check_deposit_return_intention" api:"nullable"`
	// An Inbound FedNow Transfer Confirmation object. This field will be present in
	// the JSON response if and only if `category` is equal to
	// `inbound_fednow_transfer_confirmation`. An Inbound FedNow Transfer Confirmation
	// is created when a FedNow transfer is initiated at another bank and received by
	// Increase.
	InboundFednowTransferConfirmation TransactionSourceInboundFednowTransferConfirmation `json:"inbound_fednow_transfer_confirmation" api:"nullable"`
	// An Inbound FedNow Transfer Return Acknowledgement object. This field will be
	// present in the JSON response if and only if `category` is equal to
	// `inbound_fednow_transfer_return_acknowledgement`. An Inbound FedNow Transfer
	// Return Acknowledgement is created when a return of an Inbound FedNow Transfer
	// has been accepted and settled by the FedNow Service.
	InboundFednowTransferReturnAcknowledgement TransactionSourceInboundFednowTransferReturnAcknowledgement `json:"inbound_fednow_transfer_return_acknowledgement" api:"nullable"`
	// An Inbound Real-Time Payments Transfer Confirmation object. This field will be
	// present in the JSON response if and only if `category` is equal to
	// `inbound_real_time_payments_transfer_confirmation`. An Inbound Real-Time
	// Payments Transfer Confirmation is created when a Real-Time Payments transfer is
	// initiated at another bank and received by Increase.
	InboundRealTimePaymentsTransferConfirmation TransactionSourceInboundRealTimePaymentsTransferConfirmation `json:"inbound_real_time_payments_transfer_confirmation" api:"nullable"`
	// An Inbound Wire Reversal object. This field will be present in the JSON response
	// if and only if `category` is equal to `inbound_wire_reversal`. An Inbound Wire
	// Reversal represents a reversal of a wire transfer that was initiated via
	// Increase. The other bank is sending the money back. This most often happens when
	// the original destination account details were incorrect.
	InboundWireReversal TransactionSourceInboundWireReversal `json:"inbound_wire_reversal" api:"nullable"`
	// An Inbound Wire Transfer Intention object. This field will be present in the
	// JSON response if and only if `category` is equal to `inbound_wire_transfer`. An
	// Inbound Wire Transfer Intention is created when a wire transfer is initiated at
	// another bank and received by Increase.
	InboundWireTransfer TransactionSourceInboundWireTransfer `json:"inbound_wire_transfer" api:"nullable"`
	// An Inbound Wire Transfer Reversal Intention object. This field will be present
	// in the JSON response if and only if `category` is equal to
	// `inbound_wire_transfer_reversal`. An Inbound Wire Transfer Reversal Intention is
	// created when Increase has received a wire and the User requests that it be
	// reversed.
	InboundWireTransferReversal TransactionSourceInboundWireTransferReversal `json:"inbound_wire_transfer_reversal" api:"nullable"`
	// An Interest Payment object. This field will be present in the JSON response if
	// and only if `category` is equal to `interest_payment`. An Interest Payment
	// represents a payment of interest on an account. Interest is usually paid
	// monthly.
	InterestPayment TransactionSourceInterestPayment `json:"interest_payment" api:"nullable"`
	// An Internal Source object. This field will be present in the JSON response if
	// and only if `category` is equal to `internal_source`. A transaction between the
	// user and Increase. See the `reason` attribute for more information.
	InternalSource TransactionSourceInternalSource `json:"internal_source" api:"nullable"`
	// A Loan Distribution object. This field will be present in the JSON response if
	// and only if `category` is equal to `loan_distribution`. A Loan Distribution
	// returns collected funds on purchased receivables to the owner of those
	// receivables.
	LoanDistribution TransactionSourceLoanDistribution `json:"loan_distribution" api:"nullable"`
	// A Loan Draw Account Settlement object. This field will be present in the JSON
	// response if and only if `category` is equal to `loan_draw`. A Loan Draw Account
	// Settlement is created when a Loan Draw deposits funds into an Account.
	LoanDraw map[string]interface{} `json:"loan_draw" api:"nullable"`
	// A Loan Payment Account Settlement object. This field will be present in the JSON
	// response if and only if `category` is equal to `loan_payment`. A Loan Payment
	// Account Settlement is created when a Loan Payment moves funds out of an Account.
	LoanPayment map[string]interface{} `json:"loan_payment" api:"nullable"`
	// A Loan Purchase Offer Purchase object. This field will be present in the JSON
	// response if and only if `category` is equal to `loan_purchase`. A Loan Purchase
	// Offer Purchase is created when a Loan Purchase Offer is purchased. Increase
	// moves the funds out of the source Account.
	LoanPurchase TransactionSourceLoanPurchase `json:"loan_purchase" api:"nullable"`
	// If the category of this object is equal to `other`, this field will contain an
	// empty object, otherwise it will contain null.
	Other TransactionSourceOther `json:"other" api:"nullable"`
	// A Real-Time Payments Transfer Acknowledgement object. This field will be present
	// in the JSON response if and only if `category` is equal to
	// `real_time_payments_transfer_acknowledgement`. A Real-Time Payments Transfer
	// Acknowledgement is created when a Real-Time Payments Transfer sent from Increase
	// is acknowledged by the receiving bank.
	RealTimePaymentsTransferAcknowledgement TransactionSourceRealTimePaymentsTransferAcknowledgement `json:"real_time_payments_transfer_acknowledgement" api:"nullable"`
	// A Sample Funds object. This field will be present in the JSON response if and
	// only if `category` is equal to `sample_funds`. Sample funds for testing
	// purposes.
	SampleFunds TransactionSourceSampleFunds `json:"sample_funds" api:"nullable"`
	// A SEPA Instant Transfer Acceptance object. This field will be present in the
	// JSON response if and only if `category` is equal to
	// `sepa_instant_transfer_acceptance`. A SEPA Instant Transfer Acceptance is
	// created when a SEPA Instant Transfer sent from Increase is accepted by the
	// recipient's bank.
	SepaInstantTransferAcceptance TransactionSourceSepaInstantTransferAcceptance `json:"sepa_instant_transfer_acceptance" api:"nullable"`
	// A Swift Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `swift_transfer_intention`. A
	// Swift Transfer initiated via Increase.
	SwiftTransferIntention TransactionSourceSwiftTransferIntention `json:"swift_transfer_intention" api:"nullable"`
	// A Swift Transfer Return object. This field will be present in the JSON response
	// if and only if `category` is equal to `swift_transfer_return`. A Swift Transfer
	// Return is created when a Swift Transfer is returned by the receiving bank.
	SwiftTransferReturn TransactionSourceSwiftTransferReturn `json:"swift_transfer_return" api:"nullable"`
	// An UK Faster Payment System Transfer Acceptance object. This field will be
	// present in the JSON response if and only if `category` is equal to
	// `uk_faster_payment_system_transfer_acceptance`. A UK Faster Payment System
	// Transfer Acceptance is created when a UK Faster Payment System Transfer sent
	// from Increase is accepted by the recipient's bank.
	UkFasterPaymentSystemTransferAcceptance TransactionSourceUkFasterPaymentSystemTransferAcceptance `json:"uk_faster_payment_system_transfer_acceptance" api:"nullable"`
	// An UK Faster Payment System Transfer Return object. This field will be present
	// in the JSON response if and only if `category` is equal to
	// `uk_faster_payment_system_transfer_return`. A UK Faster Payment System Transfer
	// Return is created when a UK Faster Payment System Transfer sent from Increase is
	// returned by the recipient's bank after it was accepted.
	UkFasterPaymentSystemTransferReturn TransactionSourceUkFasterPaymentSystemTransferReturn `json:"uk_faster_payment_system_transfer_return" api:"nullable"`
	// A Wire Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `wire_transfer_intention`. A Wire
	// Transfer initiated via Increase and sent to a different bank.
	WireTransferIntention TransactionSourceWireTransferIntention `json:"wire_transfer_intention" api:"nullable"`
	ExtraFields           map[string]interface{}                 `json:"-" api:"extrafields"`
	JSON                  transactionSourceJSON                  `json:"-"`
}

// transactionSourceJSON contains the JSON metadata for the struct
// [TransactionSource]
type transactionSourceJSON struct {
	Category                                    apijson.Field
	AccountRevenuePayment                       apijson.Field
	AccountTransferIntention                    apijson.Field
	ACHTransferIntention                        apijson.Field
	ACHTransferRejection                        apijson.Field
	ACHTransferReturn                           apijson.Field
	BlockchainOfframpTransferSettlement         apijson.Field
	BlockchainOnrampTransferIntention           apijson.Field
	CardDisputeAcceptance                       apijson.Field
	CardDisputeFinancial                        apijson.Field
	CardDisputeLoss                             apijson.Field
	CardDisputeProvisionalCredit                apijson.Field
	CardFinancial                               apijson.Field
	CardPushTransferAcceptance                  apijson.Field
	CardRefund                                  apijson.Field
	CardRevenuePayment                          apijson.Field
	CardSettlement                              apijson.Field
	CashbackPayment                             apijson.Field
	CheckDepositAcceptance                      apijson.Field
	CheckDepositReturn                          apijson.Field
	CheckTransferDeposit                        apijson.Field
	FednowTransferAcknowledgement               apijson.Field
	FednowTransferReturn                        apijson.Field
	FeePayment                                  apijson.Field
	InboundACHTransfer                          apijson.Field
	InboundACHTransferReturnIntention           apijson.Field
	InboundCheckAdjustment                      apijson.Field
	InboundCheckDepositReturnIntention          apijson.Field
	InboundFednowTransferConfirmation           apijson.Field
	InboundFednowTransferReturnAcknowledgement  apijson.Field
	InboundRealTimePaymentsTransferConfirmation apijson.Field
	InboundWireReversal                         apijson.Field
	InboundWireTransfer                         apijson.Field
	InboundWireTransferReversal                 apijson.Field
	InterestPayment                             apijson.Field
	InternalSource                              apijson.Field
	LoanDistribution                            apijson.Field
	LoanDraw                                    apijson.Field
	LoanPayment                                 apijson.Field
	LoanPurchase                                apijson.Field
	Other                                       apijson.Field
	RealTimePaymentsTransferAcknowledgement     apijson.Field
	SampleFunds                                 apijson.Field
	SepaInstantTransferAcceptance               apijson.Field
	SwiftTransferIntention                      apijson.Field
	SwiftTransferReturn                         apijson.Field
	UkFasterPaymentSystemTransferAcceptance     apijson.Field
	UkFasterPaymentSystemTransferReturn         apijson.Field
	WireTransferIntention                       apijson.Field
	raw                                         string
	ExtraFields                                 map[string]apijson.Field
}

func (r *TransactionSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceJSON) RawJSON() string {
	return r.raw
}

// The type of the resource. We may add additional possible values for this enum
// over time; your application should be able to handle such additions gracefully.
type TransactionSourceCategory string

const (
	TransactionSourceCategoryAccountTransferIntention                    TransactionSourceCategory = "account_transfer_intention"
	TransactionSourceCategoryACHTransferIntention                        TransactionSourceCategory = "ach_transfer_intention"
	TransactionSourceCategoryACHTransferRejection                        TransactionSourceCategory = "ach_transfer_rejection"
	TransactionSourceCategoryACHTransferReturn                           TransactionSourceCategory = "ach_transfer_return"
	TransactionSourceCategoryCashbackPayment                             TransactionSourceCategory = "cashback_payment"
	TransactionSourceCategoryCardDisputeAcceptance                       TransactionSourceCategory = "card_dispute_acceptance"
	TransactionSourceCategoryCardDisputeFinancial                        TransactionSourceCategory = "card_dispute_financial"
	TransactionSourceCategoryCardDisputeProvisionalCredit                TransactionSourceCategory = "card_dispute_provisional_credit"
	TransactionSourceCategoryCardDisputeLoss                             TransactionSourceCategory = "card_dispute_loss"
	TransactionSourceCategoryCardRefund                                  TransactionSourceCategory = "card_refund"
	TransactionSourceCategoryCardSettlement                              TransactionSourceCategory = "card_settlement"
	TransactionSourceCategoryCardFinancial                               TransactionSourceCategory = "card_financial"
	TransactionSourceCategoryCardRevenuePayment                          TransactionSourceCategory = "card_revenue_payment"
	TransactionSourceCategoryCheckDepositAcceptance                      TransactionSourceCategory = "check_deposit_acceptance"
	TransactionSourceCategoryCheckDepositReturn                          TransactionSourceCategory = "check_deposit_return"
	TransactionSourceCategoryFednowTransferAcknowledgement               TransactionSourceCategory = "fednow_transfer_acknowledgement"
	TransactionSourceCategoryFednowTransferReturn                        TransactionSourceCategory = "fednow_transfer_return"
	TransactionSourceCategoryCheckTransferDeposit                        TransactionSourceCategory = "check_transfer_deposit"
	TransactionSourceCategoryFeePayment                                  TransactionSourceCategory = "fee_payment"
	TransactionSourceCategoryInboundACHTransfer                          TransactionSourceCategory = "inbound_ach_transfer"
	TransactionSourceCategoryInboundACHTransferReturnIntention           TransactionSourceCategory = "inbound_ach_transfer_return_intention"
	TransactionSourceCategoryInboundCheckDepositReturnIntention          TransactionSourceCategory = "inbound_check_deposit_return_intention"
	TransactionSourceCategoryInboundCheckAdjustment                      TransactionSourceCategory = "inbound_check_adjustment"
	TransactionSourceCategoryInboundFednowTransferConfirmation           TransactionSourceCategory = "inbound_fednow_transfer_confirmation"
	TransactionSourceCategoryInboundFednowTransferReturnAcknowledgement  TransactionSourceCategory = "inbound_fednow_transfer_return_acknowledgement"
	TransactionSourceCategoryInboundRealTimePaymentsTransferConfirmation TransactionSourceCategory = "inbound_real_time_payments_transfer_confirmation"
	TransactionSourceCategoryInboundWireReversal                         TransactionSourceCategory = "inbound_wire_reversal"
	TransactionSourceCategoryInboundWireTransfer                         TransactionSourceCategory = "inbound_wire_transfer"
	TransactionSourceCategoryInboundWireTransferReversal                 TransactionSourceCategory = "inbound_wire_transfer_reversal"
	TransactionSourceCategoryInterestPayment                             TransactionSourceCategory = "interest_payment"
	TransactionSourceCategoryInternalSource                              TransactionSourceCategory = "internal_source"
	TransactionSourceCategoryRealTimePaymentsTransferAcknowledgement     TransactionSourceCategory = "real_time_payments_transfer_acknowledgement"
	TransactionSourceCategorySampleFunds                                 TransactionSourceCategory = "sample_funds"
	TransactionSourceCategoryWireTransferIntention                       TransactionSourceCategory = "wire_transfer_intention"
	TransactionSourceCategorySwiftTransferIntention                      TransactionSourceCategory = "swift_transfer_intention"
	TransactionSourceCategorySwiftTransferReturn                         TransactionSourceCategory = "swift_transfer_return"
	TransactionSourceCategoryCardPushTransferAcceptance                  TransactionSourceCategory = "card_push_transfer_acceptance"
	TransactionSourceCategoryAccountRevenuePayment                       TransactionSourceCategory = "account_revenue_payment"
	TransactionSourceCategoryBlockchainOnrampTransferIntention           TransactionSourceCategory = "blockchain_onramp_transfer_intention"
	TransactionSourceCategoryBlockchainOfframpTransferSettlement         TransactionSourceCategory = "blockchain_offramp_transfer_settlement"
	TransactionSourceCategoryUkFasterPaymentSystemTransferAcceptance     TransactionSourceCategory = "uk_faster_payment_system_transfer_acceptance"
	TransactionSourceCategorySepaInstantTransferAcceptance               TransactionSourceCategory = "sepa_instant_transfer_acceptance"
	TransactionSourceCategoryUkFasterPaymentSystemTransferReturn         TransactionSourceCategory = "uk_faster_payment_system_transfer_return"
	TransactionSourceCategoryLoanPurchase                                TransactionSourceCategory = "loan_purchase"
	TransactionSourceCategoryLoanDistribution                            TransactionSourceCategory = "loan_distribution"
	TransactionSourceCategoryLoanDraw                                    TransactionSourceCategory = "loan_draw"
	TransactionSourceCategoryLoanPayment                                 TransactionSourceCategory = "loan_payment"
	TransactionSourceCategoryOther                                       TransactionSourceCategory = "other"
)

func (r TransactionSourceCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCategoryAccountTransferIntention, TransactionSourceCategoryACHTransferIntention, TransactionSourceCategoryACHTransferRejection, TransactionSourceCategoryACHTransferReturn, TransactionSourceCategoryCashbackPayment, TransactionSourceCategoryCardDisputeAcceptance, TransactionSourceCategoryCardDisputeFinancial, TransactionSourceCategoryCardDisputeProvisionalCredit, TransactionSourceCategoryCardDisputeLoss, TransactionSourceCategoryCardRefund, TransactionSourceCategoryCardSettlement, TransactionSourceCategoryCardFinancial, TransactionSourceCategoryCardRevenuePayment, TransactionSourceCategoryCheckDepositAcceptance, TransactionSourceCategoryCheckDepositReturn, TransactionSourceCategoryFednowTransferAcknowledgement, TransactionSourceCategoryFednowTransferReturn, TransactionSourceCategoryCheckTransferDeposit, TransactionSourceCategoryFeePayment, TransactionSourceCategoryInboundACHTransfer, TransactionSourceCategoryInboundACHTransferReturnIntention, TransactionSourceCategoryInboundCheckDepositReturnIntention, TransactionSourceCategoryInboundCheckAdjustment, TransactionSourceCategoryInboundFednowTransferConfirmation, TransactionSourceCategoryInboundFednowTransferReturnAcknowledgement, TransactionSourceCategoryInboundRealTimePaymentsTransferConfirmation, TransactionSourceCategoryInboundWireReversal, TransactionSourceCategoryInboundWireTransfer, TransactionSourceCategoryInboundWireTransferReversal, TransactionSourceCategoryInterestPayment, TransactionSourceCategoryInternalSource, TransactionSourceCategoryRealTimePaymentsTransferAcknowledgement, TransactionSourceCategorySampleFunds, TransactionSourceCategoryWireTransferIntention, TransactionSourceCategorySwiftTransferIntention, TransactionSourceCategorySwiftTransferReturn, TransactionSourceCategoryCardPushTransferAcceptance, TransactionSourceCategoryAccountRevenuePayment, TransactionSourceCategoryBlockchainOnrampTransferIntention, TransactionSourceCategoryBlockchainOfframpTransferSettlement, TransactionSourceCategoryUkFasterPaymentSystemTransferAcceptance, TransactionSourceCategorySepaInstantTransferAcceptance, TransactionSourceCategoryUkFasterPaymentSystemTransferReturn, TransactionSourceCategoryLoanPurchase, TransactionSourceCategoryLoanDistribution, TransactionSourceCategoryLoanDraw, TransactionSourceCategoryLoanPayment, TransactionSourceCategoryOther:
		return true
	}
	return false
}

// An Account Revenue Payment object. This field will be present in the JSON
// response if and only if `category` is equal to `account_revenue_payment`. An
// Account Revenue Payment represents a payment made to an account from the bank.
// Account revenue is a type of non-interest income.
type TransactionSourceAccountRevenuePayment struct {
	// The account on which the account revenue was accrued.
	AccruedOnAccountID string `json:"accrued_on_account_id" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the end of the
	// period this payment covers. This is the last second of the month, 23:59:59 UTC,
	// and the period includes it.
	PeriodEnd time.Time `json:"period_end" api:"required" format:"date-time"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the start of the
	// period this payment covers. Periods are calendar months in UTC, so this is
	// midnight UTC on the first of the month.
	PeriodStart time.Time                                  `json:"period_start" api:"required" format:"date-time"`
	ExtraFields map[string]interface{}                     `json:"-" api:"extrafields"`
	JSON        transactionSourceAccountRevenuePaymentJSON `json:"-"`
}

// transactionSourceAccountRevenuePaymentJSON contains the JSON metadata for the
// struct [TransactionSourceAccountRevenuePayment]
type transactionSourceAccountRevenuePaymentJSON struct {
	AccruedOnAccountID apijson.Field
	PeriodEnd          apijson.Field
	PeriodStart        apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSourceAccountRevenuePayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceAccountRevenuePaymentJSON) RawJSON() string {
	return r.raw
}

// An Account Transfer Intention object. This field will be present in the JSON
// response if and only if `category` is equal to `account_transfer_intention`. Two
// Account Transfer Intentions are created from each Account Transfer. One
// decrements the source account, and the other increments the destination account.
type TransactionSourceAccountTransferIntention struct {
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
	// account currency.
	Currency TransactionSourceAccountTransferIntentionCurrency `json:"currency" api:"required"`
	// The description you chose to give the transfer.
	Description string `json:"description" api:"required"`
	// The identifier of the Account to where the Account Transfer was sent.
	DestinationAccountID string `json:"destination_account_id" api:"required"`
	// The identifier of the Account from where the Account Transfer was sent.
	SourceAccountID string `json:"source_account_id" api:"required"`
	// The identifier of the Account Transfer that led to this Transaction.
	TransferID  string                                        `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                        `json:"-" api:"extrafields"`
	JSON        transactionSourceAccountTransferIntentionJSON `json:"-"`
}

// transactionSourceAccountTransferIntentionJSON contains the JSON metadata for the
// struct [TransactionSourceAccountTransferIntention]
type transactionSourceAccountTransferIntentionJSON struct {
	Amount               apijson.Field
	Currency             apijson.Field
	Description          apijson.Field
	DestinationAccountID apijson.Field
	SourceAccountID      apijson.Field
	TransferID           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *TransactionSourceAccountTransferIntention) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceAccountTransferIntentionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
// account currency.
type TransactionSourceAccountTransferIntentionCurrency string

const (
	TransactionSourceAccountTransferIntentionCurrencyUsd TransactionSourceAccountTransferIntentionCurrency = "USD"
)

func (r TransactionSourceAccountTransferIntentionCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceAccountTransferIntentionCurrencyUsd:
		return true
	}
	return false
}

// An ACH Transfer Intention object. This field will be present in the JSON
// response if and only if `category` is equal to `ach_transfer_intention`. An ACH
// Transfer Intention is created from an ACH Transfer. It reflects the intention to
// move money into or out of an Increase account via the ACH network.
type TransactionSourceACHTransferIntention struct {
	// The account number for the destination account.
	AccountNumber string `json:"account_number" api:"required"`
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// destination account.
	RoutingNumber string `json:"routing_number" api:"required"`
	// A description set when the ACH Transfer was created.
	StatementDescriptor string `json:"statement_descriptor" api:"required,nullable"`
	// The identifier of the ACH Transfer that led to this Transaction.
	TransferID  string                                    `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                    `json:"-" api:"extrafields"`
	JSON        transactionSourceACHTransferIntentionJSON `json:"-"`
}

// transactionSourceACHTransferIntentionJSON contains the JSON metadata for the
// struct [TransactionSourceACHTransferIntention]
type transactionSourceACHTransferIntentionJSON struct {
	AccountNumber       apijson.Field
	Amount              apijson.Field
	RoutingNumber       apijson.Field
	StatementDescriptor apijson.Field
	TransferID          apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *TransactionSourceACHTransferIntention) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceACHTransferIntentionJSON) RawJSON() string {
	return r.raw
}

// An ACH Transfer Rejection object. This field will be present in the JSON
// response if and only if `category` is equal to `ach_transfer_rejection`. An ACH
// Transfer Rejection is created when an ACH Transfer is rejected by Increase. It
// offsets the ACH Transfer Intention. These rejections are rare.
type TransactionSourceACHTransferRejection struct {
	// The identifier of the ACH Transfer that led to this Transaction.
	TransferID  string                                    `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                    `json:"-" api:"extrafields"`
	JSON        transactionSourceACHTransferRejectionJSON `json:"-"`
}

// transactionSourceACHTransferRejectionJSON contains the JSON metadata for the
// struct [TransactionSourceACHTransferRejection]
type transactionSourceACHTransferRejectionJSON struct {
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceACHTransferRejection) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceACHTransferRejectionJSON) RawJSON() string {
	return r.raw
}

// An ACH Transfer Return object. This field will be present in the JSON response
// if and only if `category` is equal to `ach_transfer_return`. An ACH Transfer
// Return is created when an ACH Transfer is returned by the receiving bank. It
// offsets the ACH Transfer Intention. ACH Transfer Returns usually occur within
// the first two business days after the transfer is initiated, but can occur much
// later. The return appears as a new posted Transaction; no Pending Transaction is
// created.
type TransactionSourceACHTransferReturn struct {
	// Additional free-form information included by the receiving bank in the return's
	// addenda record. This is raw, uninterpreted text whose presence and format are
	// not guaranteed. For a `file_record_edit_criteria` (R17) return the receiving
	// bank may set this to `QUESTIONABLE` (optionally followed by more text) to
	// indicate it believes the transfer was initiated under questionable
	// circumstances.
	AddendaInformation string `json:"addenda_information" api:"required,nullable"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the return was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The three character ACH return code, in the range R01 to R85.
	RawReturnReasonCode string `json:"raw_return_reason_code" api:"required"`
	// Why the ACH Transfer was returned. This reason code is sent by the receiving
	// bank back to Increase.
	ReturnReasonCode TransactionSourceACHTransferReturnReturnReasonCode `json:"return_reason_code" api:"required"`
	// A 15 digit number that was generated by the bank that initiated the return. The
	// trace number of the return is different than that of the original transfer. ACH
	// trace numbers are not unique, but along with the amount and date this number can
	// be used to identify the ACH return at the bank that initiated it.
	TraceNumber string `json:"trace_number" api:"required"`
	// The identifier of the Transaction associated with this return.
	TransactionID string `json:"transaction_id" api:"required"`
	// The identifier of the ACH Transfer associated with this return. This matches the
	// original Transaction's `source.ach_transfer_intention.transfer_id`.
	TransferID  string                                 `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                 `json:"-" api:"extrafields"`
	JSON        transactionSourceACHTransferReturnJSON `json:"-"`
}

// transactionSourceACHTransferReturnJSON contains the JSON metadata for the struct
// [TransactionSourceACHTransferReturn]
type transactionSourceACHTransferReturnJSON struct {
	AddendaInformation  apijson.Field
	CreatedAt           apijson.Field
	RawReturnReasonCode apijson.Field
	ReturnReasonCode    apijson.Field
	TraceNumber         apijson.Field
	TransactionID       apijson.Field
	TransferID          apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *TransactionSourceACHTransferReturn) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceACHTransferReturnJSON) RawJSON() string {
	return r.raw
}

// Why the ACH Transfer was returned. This reason code is sent by the receiving
// bank back to Increase.
type TransactionSourceACHTransferReturnReturnReasonCode string

const (
	TransactionSourceACHTransferReturnReturnReasonCodeInsufficientFund                                            TransactionSourceACHTransferReturnReturnReasonCode = "insufficient_fund"
	TransactionSourceACHTransferReturnReturnReasonCodeNoAccount                                                   TransactionSourceACHTransferReturnReturnReasonCode = "no_account"
	TransactionSourceACHTransferReturnReturnReasonCodeAccountClosed                                               TransactionSourceACHTransferReturnReturnReasonCode = "account_closed"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidAccountNumberStructure                               TransactionSourceACHTransferReturnReturnReasonCode = "invalid_account_number_structure"
	TransactionSourceACHTransferReturnReturnReasonCodeAccountFrozenEntryReturnedPerOfacInstruction                TransactionSourceACHTransferReturnReturnReasonCode = "account_frozen_entry_returned_per_ofac_instruction"
	TransactionSourceACHTransferReturnReturnReasonCodeCreditEntryRefusedByReceiver                                TransactionSourceACHTransferReturnReturnReasonCode = "credit_entry_refused_by_receiver"
	TransactionSourceACHTransferReturnReturnReasonCodeUnauthorizedDebitToConsumerAccountUsingCorporateSecCode     TransactionSourceACHTransferReturnReturnReasonCode = "unauthorized_debit_to_consumer_account_using_corporate_sec_code"
	TransactionSourceACHTransferReturnReturnReasonCodeCorporateCustomerAdvisedNotAuthorized                       TransactionSourceACHTransferReturnReturnReasonCode = "corporate_customer_advised_not_authorized"
	TransactionSourceACHTransferReturnReturnReasonCodePaymentStopped                                              TransactionSourceACHTransferReturnReturnReasonCode = "payment_stopped"
	TransactionSourceACHTransferReturnReturnReasonCodeNonTransactionAccount                                       TransactionSourceACHTransferReturnReturnReasonCode = "non_transaction_account"
	TransactionSourceACHTransferReturnReturnReasonCodeUncollectedFunds                                            TransactionSourceACHTransferReturnReturnReasonCode = "uncollected_funds"
	TransactionSourceACHTransferReturnReturnReasonCodeRoutingNumberCheckDigitError                                TransactionSourceACHTransferReturnReturnReasonCode = "routing_number_check_digit_error"
	TransactionSourceACHTransferReturnReturnReasonCodeCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   TransactionSourceACHTransferReturnReturnReasonCode = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	TransactionSourceACHTransferReturnReturnReasonCodeAmountFieldError                                            TransactionSourceACHTransferReturnReturnReasonCode = "amount_field_error"
	TransactionSourceACHTransferReturnReturnReasonCodeAuthorizationRevokedByCustomer                              TransactionSourceACHTransferReturnReturnReasonCode = "authorization_revoked_by_customer"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidACHRoutingNumber                                     TransactionSourceACHTransferReturnReturnReasonCode = "invalid_ach_routing_number"
	TransactionSourceACHTransferReturnReturnReasonCodeFileRecordEditCriteria                                      TransactionSourceACHTransferReturnReturnReasonCode = "file_record_edit_criteria"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidIndividualName                                    TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_individual_name"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnedPerOdfiRequest                                      TransactionSourceACHTransferReturnReturnReasonCode = "returned_per_odfi_request"
	TransactionSourceACHTransferReturnReturnReasonCodeLimitedParticipationDfi                                     TransactionSourceACHTransferReturnReturnReasonCode = "limited_participation_dfi"
	TransactionSourceACHTransferReturnReturnReasonCodeIncorrectlyCodedOutboundInternationalPayment                TransactionSourceACHTransferReturnReturnReasonCode = "incorrectly_coded_outbound_international_payment"
	TransactionSourceACHTransferReturnReturnReasonCodeAccountSoldToAnotherDfi                                     TransactionSourceACHTransferReturnReturnReasonCode = "account_sold_to_another_dfi"
	TransactionSourceACHTransferReturnReturnReasonCodeAddendaError                                                TransactionSourceACHTransferReturnReturnReasonCode = "addenda_error"
	TransactionSourceACHTransferReturnReturnReasonCodeBeneficiaryOrAccountHolderDeceased                          TransactionSourceACHTransferReturnReturnReasonCode = "beneficiary_or_account_holder_deceased"
	TransactionSourceACHTransferReturnReturnReasonCodeCustomerAdvisedNotWithinAuthorizationTerms                  TransactionSourceACHTransferReturnReturnReasonCode = "customer_advised_not_within_authorization_terms"
	TransactionSourceACHTransferReturnReturnReasonCodeCorrectedReturn                                             TransactionSourceACHTransferReturnReturnReasonCode = "corrected_return"
	TransactionSourceACHTransferReturnReturnReasonCodeDuplicateEntry                                              TransactionSourceACHTransferReturnReturnReasonCode = "duplicate_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeDuplicateReturn                                             TransactionSourceACHTransferReturnReturnReasonCode = "duplicate_return"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrDuplicateEnrollment                                      TransactionSourceACHTransferReturnReturnReasonCode = "enr_duplicate_enrollment"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidDfiAccountNumber                                  TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_dfi_account_number"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidIndividualIDNumber                                TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_individual_id_number"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidRepresentativePayeeIndicator                      TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_representative_payee_indicator"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidTransactionCode                                   TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_transaction_code"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrReturnOfEnrEntry                                         TransactionSourceACHTransferReturnReturnReasonCode = "enr_return_of_enr_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrRoutingNumberCheckDigitError                             TransactionSourceACHTransferReturnReturnReasonCode = "enr_routing_number_check_digit_error"
	TransactionSourceACHTransferReturnReturnReasonCodeEntryNotProcessedByGateway                                  TransactionSourceACHTransferReturnReturnReasonCode = "entry_not_processed_by_gateway"
	TransactionSourceACHTransferReturnReturnReasonCodeFieldError                                                  TransactionSourceACHTransferReturnReturnReasonCode = "field_error"
	TransactionSourceACHTransferReturnReturnReasonCodeForeignReceivingDfiUnableToSettle                           TransactionSourceACHTransferReturnReturnReasonCode = "foreign_receiving_dfi_unable_to_settle"
	TransactionSourceACHTransferReturnReturnReasonCodeIatEntryCodingError                                         TransactionSourceACHTransferReturnReturnReasonCode = "iat_entry_coding_error"
	TransactionSourceACHTransferReturnReturnReasonCodeImproperEffectiveEntryDate                                  TransactionSourceACHTransferReturnReturnReasonCode = "improper_effective_entry_date"
	TransactionSourceACHTransferReturnReturnReasonCodeImproperSourceDocumentSourceDocumentPresented               TransactionSourceACHTransferReturnReturnReasonCode = "improper_source_document_source_document_presented"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidCompanyID                                            TransactionSourceACHTransferReturnReturnReasonCode = "invalid_company_id"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidForeignReceivingDfiIdentification                    TransactionSourceACHTransferReturnReturnReasonCode = "invalid_foreign_receiving_dfi_identification"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidIndividualIDNumber                                   TransactionSourceACHTransferReturnReturnReasonCode = "invalid_individual_id_number"
	TransactionSourceACHTransferReturnReturnReasonCodeItemAndRckEntryPresentedForPayment                          TransactionSourceACHTransferReturnReturnReasonCode = "item_and_rck_entry_presented_for_payment"
	TransactionSourceACHTransferReturnReturnReasonCodeItemRelatedToRckEntryIsIneligible                           TransactionSourceACHTransferReturnReturnReasonCode = "item_related_to_rck_entry_is_ineligible"
	TransactionSourceACHTransferReturnReturnReasonCodeMandatoryFieldError                                         TransactionSourceACHTransferReturnReturnReasonCode = "mandatory_field_error"
	TransactionSourceACHTransferReturnReturnReasonCodeMisroutedDishonoredReturn                                   TransactionSourceACHTransferReturnReturnReasonCode = "misrouted_dishonored_return"
	TransactionSourceACHTransferReturnReturnReasonCodeMisroutedReturn                                             TransactionSourceACHTransferReturnReturnReasonCode = "misrouted_return"
	TransactionSourceACHTransferReturnReturnReasonCodeNoErrorsFound                                               TransactionSourceACHTransferReturnReturnReasonCode = "no_errors_found"
	TransactionSourceACHTransferReturnReturnReasonCodeNonAcceptanceOfR62DishonoredReturn                          TransactionSourceACHTransferReturnReturnReasonCode = "non_acceptance_of_r62_dishonored_return"
	TransactionSourceACHTransferReturnReturnReasonCodeNonParticipantInIatProgram                                  TransactionSourceACHTransferReturnReturnReasonCode = "non_participant_in_iat_program"
	TransactionSourceACHTransferReturnReturnReasonCodePermissibleReturnEntry                                      TransactionSourceACHTransferReturnReturnReasonCode = "permissible_return_entry"
	TransactionSourceACHTransferReturnReturnReasonCodePermissibleReturnEntryNotAccepted                           TransactionSourceACHTransferReturnReturnReasonCode = "permissible_return_entry_not_accepted"
	TransactionSourceACHTransferReturnReturnReasonCodeRdfiNonSettlement                                           TransactionSourceACHTransferReturnReturnReasonCode = "rdfi_non_settlement"
	TransactionSourceACHTransferReturnReturnReasonCodeRdfiParticipantInCheckTruncationProgram                     TransactionSourceACHTransferReturnReturnReasonCode = "rdfi_participant_in_check_truncation_program"
	TransactionSourceACHTransferReturnReturnReasonCodeRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity TransactionSourceACHTransferReturnReturnReasonCode = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnNotADuplicate                                         TransactionSourceACHTransferReturnReturnReasonCode = "return_not_a_duplicate"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnOfErroneousOrReversingDebit                           TransactionSourceACHTransferReturnReturnReasonCode = "return_of_erroneous_or_reversing_debit"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnOfImproperCreditEntry                                 TransactionSourceACHTransferReturnReturnReasonCode = "return_of_improper_credit_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnOfImproperDebitEntry                                  TransactionSourceACHTransferReturnReturnReasonCode = "return_of_improper_debit_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnOfXckEntry                                            TransactionSourceACHTransferReturnReturnReasonCode = "return_of_xck_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeSourceDocumentPresentedForPayment                           TransactionSourceACHTransferReturnReturnReasonCode = "source_document_presented_for_payment"
	TransactionSourceACHTransferReturnReturnReasonCodeStateLawAffectingRckAcceptance                              TransactionSourceACHTransferReturnReturnReasonCode = "state_law_affecting_rck_acceptance"
	TransactionSourceACHTransferReturnReturnReasonCodeStopPaymentOnItemRelatedToRckEntry                          TransactionSourceACHTransferReturnReturnReasonCode = "stop_payment_on_item_related_to_rck_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeStopPaymentOnSourceDocument                                 TransactionSourceACHTransferReturnReturnReasonCode = "stop_payment_on_source_document"
	TransactionSourceACHTransferReturnReturnReasonCodeTimelyOriginalReturn                                        TransactionSourceACHTransferReturnReturnReasonCode = "timely_original_return"
	TransactionSourceACHTransferReturnReturnReasonCodeTraceNumberError                                            TransactionSourceACHTransferReturnReturnReasonCode = "trace_number_error"
	TransactionSourceACHTransferReturnReturnReasonCodeUntimelyDishonoredReturn                                    TransactionSourceACHTransferReturnReturnReasonCode = "untimely_dishonored_return"
	TransactionSourceACHTransferReturnReturnReasonCodeUntimelyReturn                                              TransactionSourceACHTransferReturnReturnReasonCode = "untimely_return"
)

func (r TransactionSourceACHTransferReturnReturnReasonCode) IsKnown() bool {
	switch r {
	case TransactionSourceACHTransferReturnReturnReasonCodeInsufficientFund, TransactionSourceACHTransferReturnReturnReasonCodeNoAccount, TransactionSourceACHTransferReturnReturnReasonCodeAccountClosed, TransactionSourceACHTransferReturnReturnReasonCodeInvalidAccountNumberStructure, TransactionSourceACHTransferReturnReturnReasonCodeAccountFrozenEntryReturnedPerOfacInstruction, TransactionSourceACHTransferReturnReturnReasonCodeCreditEntryRefusedByReceiver, TransactionSourceACHTransferReturnReturnReasonCodeUnauthorizedDebitToConsumerAccountUsingCorporateSecCode, TransactionSourceACHTransferReturnReturnReasonCodeCorporateCustomerAdvisedNotAuthorized, TransactionSourceACHTransferReturnReturnReasonCodePaymentStopped, TransactionSourceACHTransferReturnReturnReasonCodeNonTransactionAccount, TransactionSourceACHTransferReturnReturnReasonCodeUncollectedFunds, TransactionSourceACHTransferReturnReturnReasonCodeRoutingNumberCheckDigitError, TransactionSourceACHTransferReturnReturnReasonCodeCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, TransactionSourceACHTransferReturnReturnReasonCodeAmountFieldError, TransactionSourceACHTransferReturnReturnReasonCodeAuthorizationRevokedByCustomer, TransactionSourceACHTransferReturnReturnReasonCodeInvalidACHRoutingNumber, TransactionSourceACHTransferReturnReturnReasonCodeFileRecordEditCriteria, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidIndividualName, TransactionSourceACHTransferReturnReturnReasonCodeReturnedPerOdfiRequest, TransactionSourceACHTransferReturnReturnReasonCodeLimitedParticipationDfi, TransactionSourceACHTransferReturnReturnReasonCodeIncorrectlyCodedOutboundInternationalPayment, TransactionSourceACHTransferReturnReturnReasonCodeAccountSoldToAnotherDfi, TransactionSourceACHTransferReturnReturnReasonCodeAddendaError, TransactionSourceACHTransferReturnReturnReasonCodeBeneficiaryOrAccountHolderDeceased, TransactionSourceACHTransferReturnReturnReasonCodeCustomerAdvisedNotWithinAuthorizationTerms, TransactionSourceACHTransferReturnReturnReasonCodeCorrectedReturn, TransactionSourceACHTransferReturnReturnReasonCodeDuplicateEntry, TransactionSourceACHTransferReturnReturnReasonCodeDuplicateReturn, TransactionSourceACHTransferReturnReturnReasonCodeEnrDuplicateEnrollment, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidDfiAccountNumber, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidIndividualIDNumber, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidRepresentativePayeeIndicator, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidTransactionCode, TransactionSourceACHTransferReturnReturnReasonCodeEnrReturnOfEnrEntry, TransactionSourceACHTransferReturnReturnReasonCodeEnrRoutingNumberCheckDigitError, TransactionSourceACHTransferReturnReturnReasonCodeEntryNotProcessedByGateway, TransactionSourceACHTransferReturnReturnReasonCodeFieldError, TransactionSourceACHTransferReturnReturnReasonCodeForeignReceivingDfiUnableToSettle, TransactionSourceACHTransferReturnReturnReasonCodeIatEntryCodingError, TransactionSourceACHTransferReturnReturnReasonCodeImproperEffectiveEntryDate, TransactionSourceACHTransferReturnReturnReasonCodeImproperSourceDocumentSourceDocumentPresented, TransactionSourceACHTransferReturnReturnReasonCodeInvalidCompanyID, TransactionSourceACHTransferReturnReturnReasonCodeInvalidForeignReceivingDfiIdentification, TransactionSourceACHTransferReturnReturnReasonCodeInvalidIndividualIDNumber, TransactionSourceACHTransferReturnReturnReasonCodeItemAndRckEntryPresentedForPayment, TransactionSourceACHTransferReturnReturnReasonCodeItemRelatedToRckEntryIsIneligible, TransactionSourceACHTransferReturnReturnReasonCodeMandatoryFieldError, TransactionSourceACHTransferReturnReturnReasonCodeMisroutedDishonoredReturn, TransactionSourceACHTransferReturnReturnReasonCodeMisroutedReturn, TransactionSourceACHTransferReturnReturnReasonCodeNoErrorsFound, TransactionSourceACHTransferReturnReturnReasonCodeNonAcceptanceOfR62DishonoredReturn, TransactionSourceACHTransferReturnReturnReasonCodeNonParticipantInIatProgram, TransactionSourceACHTransferReturnReturnReasonCodePermissibleReturnEntry, TransactionSourceACHTransferReturnReturnReasonCodePermissibleReturnEntryNotAccepted, TransactionSourceACHTransferReturnReturnReasonCodeRdfiNonSettlement, TransactionSourceACHTransferReturnReturnReasonCodeRdfiParticipantInCheckTruncationProgram, TransactionSourceACHTransferReturnReturnReasonCodeRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, TransactionSourceACHTransferReturnReturnReasonCodeReturnNotADuplicate, TransactionSourceACHTransferReturnReturnReasonCodeReturnOfErroneousOrReversingDebit, TransactionSourceACHTransferReturnReturnReasonCodeReturnOfImproperCreditEntry, TransactionSourceACHTransferReturnReturnReasonCodeReturnOfImproperDebitEntry, TransactionSourceACHTransferReturnReturnReasonCodeReturnOfXckEntry, TransactionSourceACHTransferReturnReturnReasonCodeSourceDocumentPresentedForPayment, TransactionSourceACHTransferReturnReturnReasonCodeStateLawAffectingRckAcceptance, TransactionSourceACHTransferReturnReturnReasonCodeStopPaymentOnItemRelatedToRckEntry, TransactionSourceACHTransferReturnReturnReasonCodeStopPaymentOnSourceDocument, TransactionSourceACHTransferReturnReturnReasonCodeTimelyOriginalReturn, TransactionSourceACHTransferReturnReturnReasonCodeTraceNumberError, TransactionSourceACHTransferReturnReturnReasonCodeUntimelyDishonoredReturn, TransactionSourceACHTransferReturnReturnReasonCodeUntimelyReturn:
		return true
	}
	return false
}

// A Blockchain Off-Ramp Transfer Settlement object. This field will be present in
// the JSON response if and only if `category` is equal to
// `blockchain_offramp_transfer_settlement`.
type TransactionSourceBlockchainOfframpTransferSettlement struct {
	// The identifier of the Blockchain Address the funds were received at.
	SourceBlockchainAddressID string `json:"source_blockchain_address_id" api:"required"`
	// The identifier of the Blockchain Off-Ramp Transfer that led to this Transaction.
	TransferID  string                                                   `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                                   `json:"-" api:"extrafields"`
	JSON        transactionSourceBlockchainOfframpTransferSettlementJSON `json:"-"`
}

// transactionSourceBlockchainOfframpTransferSettlementJSON contains the JSON
// metadata for the struct [TransactionSourceBlockchainOfframpTransferSettlement]
type transactionSourceBlockchainOfframpTransferSettlementJSON struct {
	SourceBlockchainAddressID apijson.Field
	TransferID                apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *TransactionSourceBlockchainOfframpTransferSettlement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceBlockchainOfframpTransferSettlementJSON) RawJSON() string {
	return r.raw
}

// A Blockchain On-Ramp Transfer Intention object. This field will be present in
// the JSON response if and only if `category` is equal to
// `blockchain_onramp_transfer_intention`.
type TransactionSourceBlockchainOnrampTransferIntention struct {
	// The blockchain address the funds were sent to.
	DestinationBlockchainAddress string `json:"destination_blockchain_address" api:"required"`
	// The identifier of the Blockchain On-Ramp Transfer that led to this Transaction.
	TransferID  string                                                 `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                                 `json:"-" api:"extrafields"`
	JSON        transactionSourceBlockchainOnrampTransferIntentionJSON `json:"-"`
}

// transactionSourceBlockchainOnrampTransferIntentionJSON contains the JSON
// metadata for the struct [TransactionSourceBlockchainOnrampTransferIntention]
type transactionSourceBlockchainOnrampTransferIntentionJSON struct {
	DestinationBlockchainAddress apijson.Field
	TransferID                   apijson.Field
	raw                          string
	ExtraFields                  map[string]apijson.Field
}

func (r *TransactionSourceBlockchainOnrampTransferIntention) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceBlockchainOnrampTransferIntentionJSON) RawJSON() string {
	return r.raw
}

// A Legacy Card Dispute Acceptance object. This field will be present in the JSON
// response if and only if `category` is equal to `card_dispute_acceptance`.
// Contains the details of a successful Card Dispute.
type TransactionSourceCardDisputeAcceptance struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Card Dispute was accepted.
	AcceptedAt time.Time `json:"accepted_at" api:"required" format:"date-time"`
	// The identifier of the Transaction that was created to return the disputed funds
	// to your account.
	TransactionID string                                     `json:"transaction_id" api:"required"`
	ExtraFields   map[string]interface{}                     `json:"-" api:"extrafields"`
	JSON          transactionSourceCardDisputeAcceptanceJSON `json:"-"`
}

// transactionSourceCardDisputeAcceptanceJSON contains the JSON metadata for the
// struct [TransactionSourceCardDisputeAcceptance]
type transactionSourceCardDisputeAcceptanceJSON struct {
	AcceptedAt    apijson.Field
	TransactionID apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *TransactionSourceCardDisputeAcceptance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardDisputeAcceptanceJSON) RawJSON() string {
	return r.raw
}

// A Card Dispute Financial object. This field will be present in the JSON response
// if and only if `category` is equal to `card_dispute_financial`. Financial event
// related to a Card Dispute.
type TransactionSourceCardDisputeFinancial struct {
	// The amount of the financial event.
	Amount int64 `json:"amount" api:"required"`
	// The network that the Card Dispute is associated with.
	Network TransactionSourceCardDisputeFinancialNetwork `json:"network" api:"required"`
	// The identifier of the Transaction that was created to credit or debit the
	// disputed funds to or from your account.
	TransactionID string `json:"transaction_id" api:"required"`
	// Information for events related to card dispute for card payments processed over
	// Visa's network. This field will be present in the JSON response if and only if
	// `network` is equal to `visa`.
	Visa        TransactionSourceCardDisputeFinancialVisa `json:"visa" api:"required,nullable"`
	ExtraFields map[string]interface{}                    `json:"-" api:"extrafields"`
	JSON        transactionSourceCardDisputeFinancialJSON `json:"-"`
}

// transactionSourceCardDisputeFinancialJSON contains the JSON metadata for the
// struct [TransactionSourceCardDisputeFinancial]
type transactionSourceCardDisputeFinancialJSON struct {
	Amount        apijson.Field
	Network       apijson.Field
	TransactionID apijson.Field
	Visa          apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *TransactionSourceCardDisputeFinancial) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardDisputeFinancialJSON) RawJSON() string {
	return r.raw
}

// The network that the Card Dispute is associated with.
type TransactionSourceCardDisputeFinancialNetwork string

const (
	TransactionSourceCardDisputeFinancialNetworkVisa  TransactionSourceCardDisputeFinancialNetwork = "visa"
	TransactionSourceCardDisputeFinancialNetworkPulse TransactionSourceCardDisputeFinancialNetwork = "pulse"
)

func (r TransactionSourceCardDisputeFinancialNetwork) IsKnown() bool {
	switch r {
	case TransactionSourceCardDisputeFinancialNetworkVisa, TransactionSourceCardDisputeFinancialNetworkPulse:
		return true
	}
	return false
}

// Information for events related to card dispute for card payments processed over
// Visa's network. This field will be present in the JSON response if and only if
// `network` is equal to `visa`.
type TransactionSourceCardDisputeFinancialVisa struct {
	// The type of card dispute financial event.
	EventType TransactionSourceCardDisputeFinancialVisaEventType `json:"event_type" api:"required"`
	JSON      transactionSourceCardDisputeFinancialVisaJSON      `json:"-"`
}

// transactionSourceCardDisputeFinancialVisaJSON contains the JSON metadata for the
// struct [TransactionSourceCardDisputeFinancialVisa]
type transactionSourceCardDisputeFinancialVisaJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardDisputeFinancialVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardDisputeFinancialVisaJSON) RawJSON() string {
	return r.raw
}

// The type of card dispute financial event.
type TransactionSourceCardDisputeFinancialVisaEventType string

const (
	TransactionSourceCardDisputeFinancialVisaEventTypeChargebackSubmitted                    TransactionSourceCardDisputeFinancialVisaEventType = "chargeback_submitted"
	TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationAccepted         TransactionSourceCardDisputeFinancialVisaEventType = "merchant_prearbitration_accepted"
	TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationDeclineSubmitted TransactionSourceCardDisputeFinancialVisaEventType = "merchant_prearbitration_decline_submitted"
	TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationReceived         TransactionSourceCardDisputeFinancialVisaEventType = "merchant_prearbitration_received"
	TransactionSourceCardDisputeFinancialVisaEventTypeRepresented                            TransactionSourceCardDisputeFinancialVisaEventType = "represented"
	TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationAccepted             TransactionSourceCardDisputeFinancialVisaEventType = "user_prearbitration_accepted"
	TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationDeclineReceived      TransactionSourceCardDisputeFinancialVisaEventType = "user_prearbitration_decline_received"
	TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationSubmitted            TransactionSourceCardDisputeFinancialVisaEventType = "user_prearbitration_submitted"
	TransactionSourceCardDisputeFinancialVisaEventTypeUserWithdrawalSubmitted                TransactionSourceCardDisputeFinancialVisaEventType = "user_withdrawal_submitted"
)

func (r TransactionSourceCardDisputeFinancialVisaEventType) IsKnown() bool {
	switch r {
	case TransactionSourceCardDisputeFinancialVisaEventTypeChargebackSubmitted, TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationAccepted, TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationDeclineSubmitted, TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationReceived, TransactionSourceCardDisputeFinancialVisaEventTypeRepresented, TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationAccepted, TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationDeclineReceived, TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationSubmitted, TransactionSourceCardDisputeFinancialVisaEventTypeUserWithdrawalSubmitted:
		return true
	}
	return false
}

// A Legacy Card Dispute Loss object. This field will be present in the JSON
// response if and only if `category` is equal to `card_dispute_loss`. Contains the
// details of a lost Card Dispute.
type TransactionSourceCardDisputeLoss struct {
	// Why the Card Dispute was lost.
	Explanation string `json:"explanation" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Card Dispute was lost.
	LostAt time.Time `json:"lost_at" api:"required" format:"date-time"`
	// The identifier of the Transaction that was created to debit the disputed funds
	// from your account.
	TransactionID string                               `json:"transaction_id" api:"required"`
	ExtraFields   map[string]interface{}               `json:"-" api:"extrafields"`
	JSON          transactionSourceCardDisputeLossJSON `json:"-"`
}

// transactionSourceCardDisputeLossJSON contains the JSON metadata for the struct
// [TransactionSourceCardDisputeLoss]
type transactionSourceCardDisputeLossJSON struct {
	Explanation   apijson.Field
	LostAt        apijson.Field
	TransactionID apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *TransactionSourceCardDisputeLoss) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardDisputeLossJSON) RawJSON() string {
	return r.raw
}

// A Card Dispute Provisional Credit object. This field will be present in the JSON
// response if and only if `category` is equal to
// `card_dispute_provisional_credit`. A provisional credit given to the cardholder
// while a Card Dispute is investigated, or its reversal. Two Transactions are
// created: one on the cardholder's Account, and the other on the provisional
// credit funding Account.
type TransactionSourceCardDisputeProvisionalCredit struct {
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The identifier of the Card Dispute the provisional credit was given for.
	CardDisputeID string `json:"card_dispute_id" api:"required"`
	// The identifier of the cardholder's Account. It is credited when the provisional
	// credit is provided, and debited when it is reversed.
	CardholderAccountID string `json:"cardholder_account_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the provisional
	// credit's currency.
	Currency TransactionSourceCardDisputeProvisionalCreditCurrency `json:"currency" api:"required"`
	// Whether the provisional credit was provided or reversed.
	EventType TransactionSourceCardDisputeProvisionalCreditEventType `json:"event_type" api:"required"`
	// The identifier of the provisional credit funding Account, the Account that funds
	// the provisional credit. It is debited when the provisional credit is provided,
	// and credited when it is reversed.
	ProvisionalCreditFundingAccountID string                                            `json:"provisional_credit_funding_account_id" api:"required"`
	ExtraFields                       map[string]interface{}                            `json:"-" api:"extrafields"`
	JSON                              transactionSourceCardDisputeProvisionalCreditJSON `json:"-"`
}

// transactionSourceCardDisputeProvisionalCreditJSON contains the JSON metadata for
// the struct [TransactionSourceCardDisputeProvisionalCredit]
type transactionSourceCardDisputeProvisionalCreditJSON struct {
	Amount                            apijson.Field
	CardDisputeID                     apijson.Field
	CardholderAccountID               apijson.Field
	Currency                          apijson.Field
	EventType                         apijson.Field
	ProvisionalCreditFundingAccountID apijson.Field
	raw                               string
	ExtraFields                       map[string]apijson.Field
}

func (r *TransactionSourceCardDisputeProvisionalCredit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardDisputeProvisionalCreditJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the provisional
// credit's currency.
type TransactionSourceCardDisputeProvisionalCreditCurrency string

const (
	TransactionSourceCardDisputeProvisionalCreditCurrencyUsd TransactionSourceCardDisputeProvisionalCreditCurrency = "USD"
)

func (r TransactionSourceCardDisputeProvisionalCreditCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardDisputeProvisionalCreditCurrencyUsd:
		return true
	}
	return false
}

// Whether the provisional credit was provided or reversed.
type TransactionSourceCardDisputeProvisionalCreditEventType string

const (
	TransactionSourceCardDisputeProvisionalCreditEventTypeProvided TransactionSourceCardDisputeProvisionalCreditEventType = "provided"
	TransactionSourceCardDisputeProvisionalCreditEventTypeReversed TransactionSourceCardDisputeProvisionalCreditEventType = "reversed"
)

func (r TransactionSourceCardDisputeProvisionalCreditEventType) IsKnown() bool {
	switch r {
	case TransactionSourceCardDisputeProvisionalCreditEventTypeProvided, TransactionSourceCardDisputeProvisionalCreditEventTypeReversed:
		return true
	}
	return false
}

// A Card Financial object. This field will be present in the JSON response if and
// only if `category` is equal to `card_financial`. Card Financials are card
// transactions that have cleared and settled. Unlike a Card Settlement, which
// clears a previous authorization, a Card Financial is usually authorized and
// cleared in a single message. On single-message networks, an acquirer can instead
// send an authorization followed by a non-declinable advice to complete it. In
// that case, the Card Financial has an `actioner` of `network` and completes the
// earlier Card Authorization on the same Card Payment.
type TransactionSourceCardFinancial struct {
	// The Card Financial identifier.
	ID string `json:"id" api:"required"`
	// Whether this financial was approved by Increase, the card network through a
	// completion advice or through stand-in processing, or the user through a
	// real-time decision.
	Actioner TransactionSourceCardFinancialActioner `json:"actioner" api:"required"`
	// Additional amounts associated with the card authorization, such as ATM surcharge
	// fees. These are usually a subset of the `amount` field and are used to provide
	// more detailed information about the transaction.
	AdditionalAmounts TransactionSourceCardFinancialAdditionalAmounts `json:"additional_amounts" api:"required"`
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency TransactionSourceCardFinancialCurrency `json:"currency" api:"required"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID string `json:"digital_wallet_token_id" api:"required,nullable"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction TransactionSourceCardFinancialDirection `json:"direction" api:"required"`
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
	NetworkDetails TransactionSourceCardFinancialNetworkDetails `json:"network_details" api:"required"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers TransactionSourceCardFinancialNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The risk score generated by the card network. For Visa this is the Visa Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// If the authorization was made in-person with a physical card, the Physical Card
	// that was used.
	PhysicalCardID string `json:"physical_card_id" api:"required,nullable"`
	// The amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// The processing category describes the intent behind the financial, such as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory TransactionSourceCardFinancialProcessingCategory `json:"processing_category" api:"required"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID string `json:"real_time_decision_id" api:"required,nullable"`
	// The scheme fees associated with this card financial.
	SchemeFees []TransactionSourceCardFinancialSchemeFee `json:"scheme_fees" api:"required"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the card
	// is transacting with.
	TerminalID string `json:"terminal_id" api:"required,nullable"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_financial`.
	Type TransactionSourceCardFinancialType `json:"type" api:"required"`
	// Fields related to verification of cardholder-provided values.
	Verification TransactionSourceCardFinancialVerification `json:"verification" api:"required"`
	ExtraFields  map[string]interface{}                     `json:"-" api:"extrafields"`
	JSON         transactionSourceCardFinancialJSON         `json:"-"`
}

// transactionSourceCardFinancialJSON contains the JSON metadata for the struct
// [TransactionSourceCardFinancial]
type transactionSourceCardFinancialJSON struct {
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

func (r *TransactionSourceCardFinancial) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialJSON) RawJSON() string {
	return r.raw
}

// Whether this financial was approved by Increase, the card network through a
// completion advice or through stand-in processing, or the user through a
// real-time decision.
type TransactionSourceCardFinancialActioner string

const (
	TransactionSourceCardFinancialActionerUser     TransactionSourceCardFinancialActioner = "user"
	TransactionSourceCardFinancialActionerIncrease TransactionSourceCardFinancialActioner = "increase"
	TransactionSourceCardFinancialActionerNetwork  TransactionSourceCardFinancialActioner = "network"
)

func (r TransactionSourceCardFinancialActioner) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialActionerUser, TransactionSourceCardFinancialActionerIncrease, TransactionSourceCardFinancialActionerNetwork:
		return true
	}
	return false
}

// Additional amounts associated with the card authorization, such as ATM surcharge
// fees. These are usually a subset of the `amount` field and are used to provide
// more detailed information about the transaction.
type TransactionSourceCardFinancialAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic TransactionSourceCardFinancialAdditionalAmountsClinic `json:"clinic" api:"required,nullable"`
	// The part of this transaction amount that was for dental-related services.
	Dental TransactionSourceCardFinancialAdditionalAmountsDental `json:"dental" api:"required,nullable"`
	// The original pre-authorized amount.
	Original TransactionSourceCardFinancialAdditionalAmountsOriginal `json:"original" api:"required,nullable"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription TransactionSourceCardFinancialAdditionalAmountsPrescription `json:"prescription" api:"required,nullable"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge TransactionSourceCardFinancialAdditionalAmountsSurcharge `json:"surcharge" api:"required,nullable"`
	// The total amount of a series of incremental authorizations, optionally provided.
	TotalCumulative TransactionSourceCardFinancialAdditionalAmountsTotalCumulative `json:"total_cumulative" api:"required,nullable"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare TransactionSourceCardFinancialAdditionalAmountsTotalHealthcare `json:"total_healthcare" api:"required,nullable"`
	// The part of this transaction amount that was for transit-related services.
	Transit TransactionSourceCardFinancialAdditionalAmountsTransit `json:"transit" api:"required,nullable"`
	// An unknown additional amount.
	Unknown TransactionSourceCardFinancialAdditionalAmountsUnknown `json:"unknown" api:"required,nullable"`
	// The part of this transaction amount that was for vision-related services.
	Vision TransactionSourceCardFinancialAdditionalAmountsVision `json:"vision" api:"required,nullable"`
	JSON   transactionSourceCardFinancialAdditionalAmountsJSON   `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsJSON contains the JSON metadata
// for the struct [TransactionSourceCardFinancialAdditionalAmounts]
type transactionSourceCardFinancialAdditionalAmountsJSON struct {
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

func (r *TransactionSourceCardFinancialAdditionalAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for clinic-related services.
type TransactionSourceCardFinancialAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                    `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsClinicJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsClinicJSON contains the JSON
// metadata for the struct [TransactionSourceCardFinancialAdditionalAmountsClinic]
type transactionSourceCardFinancialAdditionalAmountsClinicJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsClinic) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsClinicJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for dental-related services.
type TransactionSourceCardFinancialAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                    `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsDentalJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsDentalJSON contains the JSON
// metadata for the struct [TransactionSourceCardFinancialAdditionalAmountsDental]
type transactionSourceCardFinancialAdditionalAmountsDentalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsDental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsDentalJSON) RawJSON() string {
	return r.raw
}

// The original pre-authorized amount.
type TransactionSourceCardFinancialAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                      `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsOriginalJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsOriginalJSON contains the JSON
// metadata for the struct
// [TransactionSourceCardFinancialAdditionalAmountsOriginal]
type transactionSourceCardFinancialAdditionalAmountsOriginalJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsOriginal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsOriginalJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for healthcare prescriptions.
type TransactionSourceCardFinancialAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                          `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsPrescriptionJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsPrescriptionJSON contains the
// JSON metadata for the struct
// [TransactionSourceCardFinancialAdditionalAmountsPrescription]
type transactionSourceCardFinancialAdditionalAmountsPrescriptionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsPrescription) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsPrescriptionJSON) RawJSON() string {
	return r.raw
}

// The surcharge amount charged for this transaction by the merchant.
type TransactionSourceCardFinancialAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                       `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsSurchargeJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsSurchargeJSON contains the JSON
// metadata for the struct
// [TransactionSourceCardFinancialAdditionalAmountsSurcharge]
type transactionSourceCardFinancialAdditionalAmountsSurchargeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsSurchargeJSON) RawJSON() string {
	return r.raw
}

// The total amount of a series of incremental authorizations, optionally provided.
type TransactionSourceCardFinancialAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                             `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsTotalCumulativeJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsTotalCumulativeJSON contains the
// JSON metadata for the struct
// [TransactionSourceCardFinancialAdditionalAmountsTotalCumulative]
type transactionSourceCardFinancialAdditionalAmountsTotalCumulativeJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsTotalCumulative) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsTotalCumulativeJSON) RawJSON() string {
	return r.raw
}

// The total amount of healthcare-related additional amounts.
type TransactionSourceCardFinancialAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                             `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsTotalHealthcareJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsTotalHealthcareJSON contains the
// JSON metadata for the struct
// [TransactionSourceCardFinancialAdditionalAmountsTotalHealthcare]
type transactionSourceCardFinancialAdditionalAmountsTotalHealthcareJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsTotalHealthcare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsTotalHealthcareJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for transit-related services.
type TransactionSourceCardFinancialAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                     `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsTransitJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsTransitJSON contains the JSON
// metadata for the struct [TransactionSourceCardFinancialAdditionalAmountsTransit]
type transactionSourceCardFinancialAdditionalAmountsTransitJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsTransit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsTransitJSON) RawJSON() string {
	return r.raw
}

// An unknown additional amount.
type TransactionSourceCardFinancialAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                     `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsUnknownJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsUnknownJSON contains the JSON
// metadata for the struct [TransactionSourceCardFinancialAdditionalAmountsUnknown]
type transactionSourceCardFinancialAdditionalAmountsUnknownJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsUnknown) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsUnknownJSON) RawJSON() string {
	return r.raw
}

// The part of this transaction amount that was for vision-related services.
type TransactionSourceCardFinancialAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the additional
	// amount's currency.
	Currency string                                                    `json:"currency" api:"required"`
	JSON     transactionSourceCardFinancialAdditionalAmountsVisionJSON `json:"-"`
}

// transactionSourceCardFinancialAdditionalAmountsVisionJSON contains the JSON
// metadata for the struct [TransactionSourceCardFinancialAdditionalAmountsVision]
type transactionSourceCardFinancialAdditionalAmountsVisionJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialAdditionalAmountsVision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialAdditionalAmountsVisionJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type TransactionSourceCardFinancialCurrency string

const (
	TransactionSourceCardFinancialCurrencyUsd TransactionSourceCardFinancialCurrency = "USD"
)

func (r TransactionSourceCardFinancialCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialCurrencyUsd:
		return true
	}
	return false
}

// The direction describes the direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type TransactionSourceCardFinancialDirection string

const (
	TransactionSourceCardFinancialDirectionSettlement TransactionSourceCardFinancialDirection = "settlement"
	TransactionSourceCardFinancialDirectionRefund     TransactionSourceCardFinancialDirection = "refund"
)

func (r TransactionSourceCardFinancialDirection) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialDirectionSettlement, TransactionSourceCardFinancialDirectionRefund:
		return true
	}
	return false
}

// Fields specific to the `network`.
type TransactionSourceCardFinancialNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category TransactionSourceCardFinancialNetworkDetailsCategory `json:"category" api:"required"`
	// Fields specific to the `pulse` network.
	Pulse TransactionSourceCardFinancialNetworkDetailsPulse `json:"pulse" api:"required,nullable"`
	// Fields specific to the `visa` network.
	Visa TransactionSourceCardFinancialNetworkDetailsVisa `json:"visa" api:"required,nullable"`
	JSON transactionSourceCardFinancialNetworkDetailsJSON `json:"-"`
}

// transactionSourceCardFinancialNetworkDetailsJSON contains the JSON metadata for
// the struct [TransactionSourceCardFinancialNetworkDetails]
type transactionSourceCardFinancialNetworkDetailsJSON struct {
	Category    apijson.Field
	Pulse       apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialNetworkDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialNetworkDetailsJSON) RawJSON() string {
	return r.raw
}

// The payment network used to process this card authorization.
type TransactionSourceCardFinancialNetworkDetailsCategory string

const (
	TransactionSourceCardFinancialNetworkDetailsCategoryVisa  TransactionSourceCardFinancialNetworkDetailsCategory = "visa"
	TransactionSourceCardFinancialNetworkDetailsCategoryPulse TransactionSourceCardFinancialNetworkDetailsCategory = "pulse"
)

func (r TransactionSourceCardFinancialNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsCategoryVisa, TransactionSourceCardFinancialNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// Fields specific to the `pulse` network.
type TransactionSourceCardFinancialNetworkDetailsPulse struct {
	JSON transactionSourceCardFinancialNetworkDetailsPulseJSON `json:"-"`
}

// transactionSourceCardFinancialNetworkDetailsPulseJSON contains the JSON metadata
// for the struct [TransactionSourceCardFinancialNetworkDetailsPulse]
type transactionSourceCardFinancialNetworkDetailsPulseJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialNetworkDetailsPulse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialNetworkDetailsPulseJSON) RawJSON() string {
	return r.raw
}

// Fields specific to the `visa` network.
type TransactionSourceCardFinancialNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator" api:"required,nullable"`
	// Fleet details reported by the merchant with the authorization request. The
	// quantity and type of fuel are not known until fueling completes and are reported
	// on the Card Fuel Confirmation and Card Settlement.
	Fleet TransactionSourceCardFinancialNetworkDetailsVisaFleet `json:"fleet" api:"required,nullable"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode" api:"required,nullable"`
	// Only present when `actioner: network`. Describes why a card authorization was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason" api:"required,nullable"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability" api:"required,nullable"`
	JSON                    transactionSourceCardFinancialNetworkDetailsVisaJSON                    `json:"-"`
}

// transactionSourceCardFinancialNetworkDetailsVisaJSON contains the JSON metadata
// for the struct [TransactionSourceCardFinancialNetworkDetailsVisa]
type transactionSourceCardFinancialNetworkDetailsVisaJSON struct {
	ElectronicCommerceIndicator apijson.Field
	Fleet                       apijson.Field
	PointOfServiceEntryMode     apijson.Field
	StandInProcessingReason     apijson.Field
	TerminalEntryCapability     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialNetworkDetailsVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialNetworkDetailsVisaJSON) RawJSON() string {
	return r.raw
}

// For electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

func (r TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorRecurring, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorInstallment, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// Fleet details reported by the merchant with the authorization request. The
// quantity and type of fuel are not known until fueling completes and are reported
// on the Card Fuel Confirmation and Card Settlement.
type TransactionSourceCardFinancialNetworkDetailsVisaFleet struct {
	// The driver or vehicle identifier entered at the terminal.
	DriverOrVehicleIdentifier string `json:"driver_or_vehicle_identifier" api:"required,nullable"`
	// The non-fuel products and services in the purchase, as reported by the merchant.
	NonFuelProductCodes []TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode `json:"non_fuel_product_codes" api:"required,nullable"`
	// The odometer reading entered at the terminal.
	OdometerReading int64                                                     `json:"odometer_reading" api:"required,nullable"`
	JSON            transactionSourceCardFinancialNetworkDetailsVisaFleetJSON `json:"-"`
}

// transactionSourceCardFinancialNetworkDetailsVisaFleetJSON contains the JSON
// metadata for the struct [TransactionSourceCardFinancialNetworkDetailsVisaFleet]
type transactionSourceCardFinancialNetworkDetailsVisaFleetJSON struct {
	DriverOrVehicleIdentifier apijson.Field
	NonFuelProductCodes       apijson.Field
	OdometerReading           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialNetworkDetailsVisaFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialNetworkDetailsVisaFleetJSON) RawJSON() string {
	return r.raw
}

type TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMotorOil                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "motor_oil"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOilChange                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "oil_change"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeEngineService                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "engine_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTransmissionService                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "transmission_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBrakeService                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "brake_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRepairs                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "repairs"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTiresBatteriesAndAccessories                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "tires_batteries_and_accessories"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTires                                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "tires"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBatteries                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "batteries"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleAccessories                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_accessories"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleGlass                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_glass"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCarWash                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "car_wash"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDeIcing                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "de_icing"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "auxiliary_power_unit_or_aircraft_jump_seat"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeHangarFee                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "hangar_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLandingFee                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "landing_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRampFees                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "ramp_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCallOutFee                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "call_out_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftRental                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_rental"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeInstructionFee                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "instruction_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationProductsServices                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_aviation_products_services"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFlightPlanningFees                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "flight_planning_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWeatherFees                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "weather_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCharterFee                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "charter_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundHauling                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_ground_hauling"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCommunicationFee                                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "communication_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftCleaning                                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_cleaning"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCargoHandling                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "cargo_handling"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftAccessories                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_accessories"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAvionics                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "avionics"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftMaintenance                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_maintenance"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftFuelAdditive                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_fuel_additive"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCatering                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "catering"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralHealthBeautyCare                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_health_beauty_care"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralGrocery                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_grocery"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSoda                                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "soda"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBeerAlcoholic                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "beer_alcoholic"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralDairy                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_dairy"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneous                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSalesTax                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "sales_tax"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeStorage                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "storage"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundPowerUnit                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_ground_power_unit"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftLabor                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_labor"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftWorkOrder                                              TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_work_order"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftService                                                TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTransportation                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "transportation"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFlightPlansWeatherBrief                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "flight_plans_weather_brief"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePilotSupplies                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "pilot_supplies"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftParkingFees                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_parking_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftTieDownFees                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_tie_down_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftSanitationFees                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_sanitation_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftParts                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aircraft_parts"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOxygen                                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "oxygen"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDeFuel                                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "de_fuel"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeReService                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "re_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeStaticDissipaterAdditive                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "static_dissipater_additive"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCorrosionInhibitor                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "corrosion_inhibitor"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAirportFees                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "airport_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOvertimeFees                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "overtime_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeItBladder                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "it_bladder"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGroundEquipmentServiceFees                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "ground_equipment_service_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSecureFees                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "secure_fees"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFlowFee                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "flow_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralAutomotiveMerchandise                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_automotive_merchandise"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOilFilter                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "oil_filter"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWorkOrder                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "work_order"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAntiFreeze                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "anti_freeze"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWasherFluid                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "washer_fluid"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBrakeFluid                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "brake_fluid"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFederalExciseTaxTires                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "federal_excise_tax_tires"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTireRotation                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "tire_rotation"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLube                                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lube"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeInspection                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "inspection"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLabor                                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "labor"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTowing                                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "towing"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRoadService                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "road_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleParts                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_parts"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePreventativeMaintenance                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "preventative_maintenance"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAirConditioningService                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "air_conditioning_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeExhaustService                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "exhaust_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBodyWork                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "body_work"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSyntheticOil                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "synthetic_oil"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLamps                                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lamps"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWipers                                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "wipers"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeHoses                                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "hoses"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "tire_related_wheel_balance_valve_stem"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeServicePackage                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "service_package"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleParking                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_parking"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTruckTankCleaning                                              TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "truck_tank_cleaning"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOtherLubricants                                                TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "other_lubricants"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_fuel_additives_treatment_injected"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleRental                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_rental"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAirFilter                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "air_filter"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehiclePreparation                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "vehicle_preparation"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFuelSystem                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "fuel_system"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousVehicleProductsServices                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_vehicle_products_services"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralDispensedBeverage                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_dispensed_beverage"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeHotDispensedBeverages                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "hot_dispensed_beverages"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeColdDispensedBeverages                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "cold_dispensed_beverages"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFrozenDispensedBeverages                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "frozen_dispensed_beverages"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOtherDispensedBeverages                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "other_dispensed_beverages"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralSnacks                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_snacks"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSaltySnacks                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "salty_snacks"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAlternativeSnacks                                              TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "alternative_snacks"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSweetSnacksPackaged                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "sweet_snacks_packaged"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralCandy                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_candy"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFluidMilkProducts                                              TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "fluid_milk_products"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedIceCreamNovelties                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_ice_cream_novelties"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOtherDairy                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "other_dairy"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGroceriesEdible                                                TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "groceries_edible"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGroceriesNonEdible                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "groceries_non_edible"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGroceriesPerishable                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "groceries_perishable"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBreadPackaged                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "bread_packaged"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFrozenFoods                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "frozen_foods"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralAlcohol                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_alcohol"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBeerNonAlcoholic                                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "beer_non_alcoholic"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWine                                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "wine"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLiquor                                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "liquor"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralDeli                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_deli"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedSandwichesDeliProducts                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_sandwiches_deli_products"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePreparedFoods                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "prepared_foods"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDeliItems                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "deli_items"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralFoodservice                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_foodservice"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralLottery                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_lottery"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryInstant                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lottery_instant"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryOnline                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lottery_online"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryOther                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lottery_other"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralMoneyOrder                                              TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_money_order"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderVendorPayment                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "money_order_vendor_payment"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderPayrollCheck                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "money_order_payroll_check"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderGiftCertificate                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "money_order_gift_certificate"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRefundCheck                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "money_order_refund_check"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderOfficialCheck                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "money_order_official_check"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRebateCheck                                          TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "money_order_rebate_check"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderDividendCheck                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "money_order_dividend_check"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderUtilityCheck                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "money_order_utility_check"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralStoreService                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_store_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeHomeDelivery                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "home_delivery"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsPurchase                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "prepaid_cards_purchase"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsActivationRecharge                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "prepaid_cards_activation_recharge"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMembershipLoyalty                                              TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "membership_loyalty"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralPublications                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_publications"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePinActivatePrepaidCard                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "pin_activate_prepaid_card"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePinReturnPrepaidCard                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "pin_return_prepaid_card"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeEnableDeviceHandsetUnlock                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "enable_device_handset_unlock"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDisableDeviceHandsetLock                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "disable_device_handset_lock"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardActivate                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "third_party_prepaid_card_activate"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardReload                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "third_party_prepaid_card_reload"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardActivate                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "financial_prepaid_card_activate"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardReload                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "financial_prepaid_card_reload"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardActivate                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "proprietary_prepaid_card_activate"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardReload                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "proprietary_prepaid_card_reload"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeActivate                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_purpose_activate"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeReload                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_purpose_reload"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRealTimeRecharge                                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "real_time_recharge"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWirelessRealTimeRecharge                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "wireless_real_time_recharge"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSinglePayeeBillPay                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "single_payee_bill_pay"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMultiplePayeeBillPay                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "multiple_payee_bill_pay"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedDieselExhaustFluid                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_diesel_exhaust_fluid"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedB99                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_b99"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedB100                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_b100"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedAdditive                                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_additive"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedKerosene                                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_kerosene"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedPropane                                                TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_propane"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousPackagedFuels                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_packaged_fuels"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMarineService                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "marine_service"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMarineLabor                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "marine_labor"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMarineWorkOrder                                                TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "marine_work_order"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLaunchFee                                                      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "launch_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSlipRental                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "slip_rental"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousMarineProductsServices                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_marine_products_services"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeScales                                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "scales"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeShower                                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "shower"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTireRepair                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "tire_repair"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLodging                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lodging"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWashOut                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "wash_out"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTrailerWash                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "trailer_wash"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRecreationalVehicleDumpFee                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "recreational_vehicle_dump_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleChargingFee                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "electric_vehicle_charging_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleBatteryExchanges                                TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "electric_vehicle_battery_exchanges"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTollPayments                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "toll_payments"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSelfServiceCarWash                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "self_service_car_wash"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCarCareDetailing                                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "car_care_detailing"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCannabidiol                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "cannabidiol"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDiscount                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "discount"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCoupon                                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "coupon"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutInstant                                           TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_instant"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOnline                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_online"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOther                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "lottery_pay_out_other"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSplitTender                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "split_tender"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTaxDiscountForgiven                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "tax_discount_forgiven"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLocalDiscount                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "local_discount"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "point_of_sale_loyalty_reserved_discount"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBottleDepositRefund                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "bottle_deposit_refund"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousNegativeAdministrative                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_negative_administrative"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTax                                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "tax"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCashBack                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "cash_back"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCashBackFee                                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "cash_back_fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFee                                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "fee"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationTax                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_aviation_tax"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "canadian_goods_and_services_tax_or_harmonized_sales_tax_or_value_added_tax"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax      TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "canadian_provincial_sales_tax_or_quebec_sales_tax_or_value_added_tax"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSwtRateCanadian                                                TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "swt_rate_canadian"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeJetFederalExciseTax                                            TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "jet_federal_excise_tax"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAviationGasolineFederalExciseTax                               TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "aviation_gasoline_federal_excise_tax"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCharity                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "charity"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGratuity                                                       TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "gratuity"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBottleDeposit                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "bottle_deposit"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAdministrative                                    TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "miscellaneous_administrative"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralMerchandise                                             TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_merchandise"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralIce                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_ice"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralTobacco                                                 TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_tobacco"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCigarettes                                                     TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "cigarettes"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTobaccoOther                                                   TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "tobacco_other"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralPackagedBeverage                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "general_packaged_beverage"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedBeveragesNonAlcoholic                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_beverages_non_alcoholic"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedJuice                                                  TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "packaged_juice"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOtherPackagedBeverages                                         TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "other_packaged_beverages"
	TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeUnknown                                                        TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode = "unknown"
)

func (r TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCode) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMotorOil, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOilChange, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeEngineService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTransmissionService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBrakeService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRepairs, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTiresBatteriesAndAccessories, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTires, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBatteries, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleAccessories, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleGlass, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCarWash, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDeIcing, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeHangarFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLandingFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRampFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCallOutFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftRental, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeInstructionFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationProductsServices, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFlightPlanningFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWeatherFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCharterFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundHauling, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCommunicationFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftCleaning, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCargoHandling, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftAccessories, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAvionics, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftMaintenance, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftFuelAdditive, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCatering, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralHealthBeautyCare, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralGrocery, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSoda, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBeerAlcoholic, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralDairy, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneous, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSalesTax, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeStorage, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftGroundPowerUnit, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftLabor, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftWorkOrder, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTransportation, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFlightPlansWeatherBrief, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePilotSupplies, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftParkingFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftTieDownFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftSanitationFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAircraftParts, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOxygen, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDeFuel, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeReService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeStaticDissipaterAdditive, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCorrosionInhibitor, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAirportFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOvertimeFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeItBladder, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGroundEquipmentServiceFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSecureFees, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFlowFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralAutomotiveMerchandise, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOilFilter, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWorkOrder, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAntiFreeze, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWasherFluid, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBrakeFluid, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFederalExciseTaxTires, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTireRotation, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLube, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeInspection, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLabor, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTowing, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRoadService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleParts, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePreventativeMaintenance, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAirConditioningService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeExhaustService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBodyWork, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSyntheticOil, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLamps, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWipers, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeHoses, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeServicePackage, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleParking, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTruckTankCleaning, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOtherLubricants, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehicleRental, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAirFilter, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeVehiclePreparation, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFuelSystem, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousVehicleProductsServices, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralDispensedBeverage, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeHotDispensedBeverages, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeColdDispensedBeverages, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFrozenDispensedBeverages, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOtherDispensedBeverages, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralSnacks, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSaltySnacks, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAlternativeSnacks, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSweetSnacksPackaged, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralCandy, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFluidMilkProducts, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedIceCreamNovelties, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOtherDairy, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGroceriesEdible, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGroceriesNonEdible, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGroceriesPerishable, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBreadPackaged, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFrozenFoods, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralAlcohol, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBeerNonAlcoholic, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWine, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLiquor, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralDeli, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedSandwichesDeliProducts, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePreparedFoods, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDeliItems, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralFoodservice, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralLottery, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryInstant, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryOnline, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryOther, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralMoneyOrder, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderVendorPayment, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderPayrollCheck, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderGiftCertificate, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRefundCheck, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderOfficialCheck, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderRebateCheck, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderDividendCheck, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMoneyOrderUtilityCheck, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralStoreService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeHomeDelivery, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsPurchase, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePrepaidCardsActivationRecharge, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMembershipLoyalty, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralPublications, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePinActivatePrepaidCard, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePinReturnPrepaidCard, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeEnableDeviceHandsetUnlock, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDisableDeviceHandsetLock, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardActivate, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeThirdPartyPrepaidCardReload, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardActivate, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFinancialPrepaidCardReload, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardActivate, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeProprietaryPrepaidCardReload, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeActivate, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralPurposeReload, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRealTimeRecharge, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWirelessRealTimeRecharge, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSinglePayeeBillPay, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMultiplePayeeBillPay, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedDieselExhaustFluid, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedB99, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedB100, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedAdditive, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedKerosene, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedPropane, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousPackagedFuels, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMarineService, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMarineLabor, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMarineWorkOrder, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLaunchFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSlipRental, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousMarineProductsServices, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeScales, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeShower, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTireRepair, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLodging, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeWashOut, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTrailerWash, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeRecreationalVehicleDumpFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleChargingFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeElectricVehicleBatteryExchanges, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTollPayments, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSelfServiceCarWash, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCarCareDetailing, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCannabidiol, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeDiscount, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCoupon, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutInstant, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOnline, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLotteryPayOutOther, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSplitTender, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTaxDiscountForgiven, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeLocalDiscount, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBottleDepositRefund, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousNegativeAdministrative, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTax, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCashBack, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCashBackFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeFee, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAviationTax, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeSwtRateCanadian, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeJetFederalExciseTax, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeAviationGasolineFederalExciseTax, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCharity, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGratuity, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeBottleDeposit, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeMiscellaneousAdministrative, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralMerchandise, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralIce, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralTobacco, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeCigarettes, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeTobaccoOther, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeGeneralPackagedBeverage, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedBeveragesNonAlcoholic, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodePackagedJuice, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeOtherPackagedBeverages, TransactionSourceCardFinancialNetworkDetailsVisaFleetNonFuelProductCodeUnknown:
		return true
	}
	return false
}

// The method used to enter the cardholder's primary account number and card
// expiration date.
type TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeUnknown                    TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeManual                     TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactless                TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

func (r TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeUnknown, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeManual, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactless, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// Only present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonIssuerError                                              TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonOther                                                    TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "other"
)

func (r TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonIssuerError, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInternalVisaError, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// The capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityUnknown                     TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "unknown"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityBarcode                     TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "barcode"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityNoCapability                TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

func (r TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityUnknown, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityBarcode, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// Network-specific identifiers for a specific request or transaction.
type TransactionSourceCardFinancialNetworkIdentifiers struct {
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
	JSON          transactionSourceCardFinancialNetworkIdentifiersJSON `json:"-"`
}

// transactionSourceCardFinancialNetworkIdentifiersJSON contains the JSON metadata
// for the struct [TransactionSourceCardFinancialNetworkIdentifiers]
type transactionSourceCardFinancialNetworkIdentifiersJSON struct {
	AuthorizationIdentificationResponse apijson.Field
	RetrievalReferenceNumber            apijson.Field
	TraceNumber                         apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// The processing category describes the intent behind the financial, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type TransactionSourceCardFinancialProcessingCategory string

const (
	TransactionSourceCardFinancialProcessingCategoryAccountFunding         TransactionSourceCardFinancialProcessingCategory = "account_funding"
	TransactionSourceCardFinancialProcessingCategoryAutomaticFuelDispenser TransactionSourceCardFinancialProcessingCategory = "automatic_fuel_dispenser"
	TransactionSourceCardFinancialProcessingCategoryBillPayment            TransactionSourceCardFinancialProcessingCategory = "bill_payment"
	TransactionSourceCardFinancialProcessingCategoryOriginalCredit         TransactionSourceCardFinancialProcessingCategory = "original_credit"
	TransactionSourceCardFinancialProcessingCategoryPurchase               TransactionSourceCardFinancialProcessingCategory = "purchase"
	TransactionSourceCardFinancialProcessingCategoryQuasiCash              TransactionSourceCardFinancialProcessingCategory = "quasi_cash"
	TransactionSourceCardFinancialProcessingCategoryRefund                 TransactionSourceCardFinancialProcessingCategory = "refund"
	TransactionSourceCardFinancialProcessingCategoryCashDisbursement       TransactionSourceCardFinancialProcessingCategory = "cash_disbursement"
	TransactionSourceCardFinancialProcessingCategoryCashDeposit            TransactionSourceCardFinancialProcessingCategory = "cash_deposit"
	TransactionSourceCardFinancialProcessingCategoryBalanceInquiry         TransactionSourceCardFinancialProcessingCategory = "balance_inquiry"
	TransactionSourceCardFinancialProcessingCategoryUnknown                TransactionSourceCardFinancialProcessingCategory = "unknown"
)

func (r TransactionSourceCardFinancialProcessingCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialProcessingCategoryAccountFunding, TransactionSourceCardFinancialProcessingCategoryAutomaticFuelDispenser, TransactionSourceCardFinancialProcessingCategoryBillPayment, TransactionSourceCardFinancialProcessingCategoryOriginalCredit, TransactionSourceCardFinancialProcessingCategoryPurchase, TransactionSourceCardFinancialProcessingCategoryQuasiCash, TransactionSourceCardFinancialProcessingCategoryRefund, TransactionSourceCardFinancialProcessingCategoryCashDisbursement, TransactionSourceCardFinancialProcessingCategoryCashDeposit, TransactionSourceCardFinancialProcessingCategoryBalanceInquiry, TransactionSourceCardFinancialProcessingCategoryUnknown:
		return true
	}
	return false
}

type TransactionSourceCardFinancialSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee's
	// currency.
	Currency TransactionSourceCardFinancialSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType TransactionSourceCardFinancialSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                      `json:"variable_rate" api:"required,nullable"`
	JSON         transactionSourceCardFinancialSchemeFeeJSON `json:"-"`
}

// transactionSourceCardFinancialSchemeFeeJSON contains the JSON metadata for the
// struct [TransactionSourceCardFinancialSchemeFee]
type transactionSourceCardFinancialSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee's
// currency.
type TransactionSourceCardFinancialSchemeFeesCurrency string

const (
	TransactionSourceCardFinancialSchemeFeesCurrencyUsd TransactionSourceCardFinancialSchemeFeesCurrency = "USD"
)

func (r TransactionSourceCardFinancialSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type TransactionSourceCardFinancialSchemeFeesFeeType string

const (
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  TransactionSourceCardFinancialSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   TransactionSourceCardFinancialSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_address_verification_service"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAdvancedAuthorization                         TransactionSourceCardFinancialSchemeFeesFeeType = "visa_advanced_authorization"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaMessageTransmission                           TransactionSourceCardFinancialSchemeFeesFeeType = "visa_message_transmission"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationDomestic                   TransactionSourceCardFinancialSchemeFeesFeeType = "visa_account_verification_domestic"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationInternational              TransactionSourceCardFinancialSchemeFeesFeeType = "visa_account_verification_international"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationCanada                     TransactionSourceCardFinancialSchemeFeesFeeType = "visa_account_verification_canada"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        TransactionSourceCardFinancialSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    TransactionSourceCardFinancialSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    TransactionSourceCardFinancialSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   TransactionSourceCardFinancialSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       TransactionSourceCardFinancialSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchaseDomestic                              TransactionSourceCardFinancialSchemeFeesFeeType = "visa_purchase_domestic"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchaseInternational                         TransactionSourceCardFinancialSchemeFeesFeeType = "visa_purchase_international"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCreditPurchaseToken                           TransactionSourceCardFinancialSchemeFeesFeeType = "visa_credit_purchase_token"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDebitPurchaseToken                            TransactionSourceCardFinancialSchemeFeesFeeType = "visa_debit_purchase_token"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaClearingTransmission                          TransactionSourceCardFinancialSchemeFeesFeeType = "visa_clearing_transmission"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDirectAuthorization                           TransactionSourceCardFinancialSchemeFeesFeeType = "visa_direct_authorization"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDirectTransactionDomestic                     TransactionSourceCardFinancialSchemeFeesFeeType = "visa_direct_transaction_domestic"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaServiceCommercialCredit                       TransactionSourceCardFinancialSchemeFeesFeeType = "visa_service_commercial_credit"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            TransactionSourceCardFinancialSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            TransactionSourceCardFinancialSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           TransactionSourceCardFinancialSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     TransactionSourceCardFinancialSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                TransactionSourceCardFinancialSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        TransactionSourceCardFinancialSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	TransactionSourceCardFinancialSchemeFeesFeeTypePulseSwitchFee                                    TransactionSourceCardFinancialSchemeFeesFeeType = "pulse_switch_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypePulseSwitchFeeCredit                              TransactionSourceCardFinancialSchemeFeesFeeType = "pulse_switch_fee_credit"
	TransactionSourceCardFinancialSchemeFeesFeeTypePulseTokenizationFee                              TransactionSourceCardFinancialSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r TransactionSourceCardFinancialSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAdvancedAuthorization, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaMessageTransmission, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationDomestic, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationInternational, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationCanada, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCorporateAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchaseDomestic, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchaseInternational, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCreditPurchaseToken, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDebitPurchaseToken, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaClearingTransmission, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDirectAuthorization, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDirectTransactionDomestic, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaServiceCommercialCredit, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAtmCashDepositDomestic, TransactionSourceCardFinancialSchemeFeesFeeTypePulseSwitchFee, TransactionSourceCardFinancialSchemeFeesFeeTypePulseSwitchFeeCredit, TransactionSourceCardFinancialSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_financial`.
type TransactionSourceCardFinancialType string

const (
	TransactionSourceCardFinancialTypeCardFinancial TransactionSourceCardFinancialType = "card_financial"
)

func (r TransactionSourceCardFinancialType) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialTypeCardFinancial:
		return true
	}
	return false
}

// Fields related to verification of cardholder-provided values.
type TransactionSourceCardFinancialVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code on
	// the back of the card.
	CardVerificationCode TransactionSourceCardFinancialVerificationCardVerificationCode `json:"card_verification_code" api:"required"`
	// Cardholder address provided in the authorization request and the address on file
	// we verified it against.
	CardholderAddress TransactionSourceCardFinancialVerificationCardholderAddress `json:"cardholder_address" api:"required"`
	// Cardholder name provided in the authorization request.
	CardholderName TransactionSourceCardFinancialVerificationCardholderName `json:"cardholder_name" api:"required,nullable"`
	JSON           transactionSourceCardFinancialVerificationJSON           `json:"-"`
}

// transactionSourceCardFinancialVerificationJSON contains the JSON metadata for
// the struct [TransactionSourceCardFinancialVerification]
type transactionSourceCardFinancialVerificationJSON struct {
	CardVerificationCode apijson.Field
	CardholderAddress    apijson.Field
	CardholderName       apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialVerification) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialVerificationJSON) RawJSON() string {
	return r.raw
}

// Fields related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type TransactionSourceCardFinancialVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result TransactionSourceCardFinancialVerificationCardVerificationCodeResult `json:"result" api:"required"`
	JSON   transactionSourceCardFinancialVerificationCardVerificationCodeJSON   `json:"-"`
}

// transactionSourceCardFinancialVerificationCardVerificationCodeJSON contains the
// JSON metadata for the struct
// [TransactionSourceCardFinancialVerificationCardVerificationCode]
type transactionSourceCardFinancialVerificationCardVerificationCodeJSON struct {
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialVerificationCardVerificationCode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialVerificationCardVerificationCodeJSON) RawJSON() string {
	return r.raw
}

// The result of verifying the Card Verification Code.
type TransactionSourceCardFinancialVerificationCardVerificationCodeResult string

const (
	TransactionSourceCardFinancialVerificationCardVerificationCodeResultNotChecked TransactionSourceCardFinancialVerificationCardVerificationCodeResult = "not_checked"
	TransactionSourceCardFinancialVerificationCardVerificationCodeResultMatch      TransactionSourceCardFinancialVerificationCardVerificationCodeResult = "match"
	TransactionSourceCardFinancialVerificationCardVerificationCodeResultNoMatch    TransactionSourceCardFinancialVerificationCardVerificationCodeResult = "no_match"
)

func (r TransactionSourceCardFinancialVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialVerificationCardVerificationCodeResultNotChecked, TransactionSourceCardFinancialVerificationCardVerificationCodeResultMatch, TransactionSourceCardFinancialVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// Cardholder address provided in the authorization request and the address on file
// we verified it against.
type TransactionSourceCardFinancialVerificationCardholderAddress struct {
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
	Result TransactionSourceCardFinancialVerificationCardholderAddressResult `json:"result" api:"required"`
	JSON   transactionSourceCardFinancialVerificationCardholderAddressJSON   `json:"-"`
}

// transactionSourceCardFinancialVerificationCardholderAddressJSON contains the
// JSON metadata for the struct
// [TransactionSourceCardFinancialVerificationCardholderAddress]
type transactionSourceCardFinancialVerificationCardholderAddressJSON struct {
	ActualLine1        apijson.Field
	ActualPostalCode   apijson.Field
	ProvidedLine1      apijson.Field
	ProvidedPostalCode apijson.Field
	Result             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialVerificationCardholderAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialVerificationCardholderAddressJSON) RawJSON() string {
	return r.raw
}

// The address verification result returned to the card network.
type TransactionSourceCardFinancialVerificationCardholderAddressResult string

const (
	TransactionSourceCardFinancialVerificationCardholderAddressResultNotChecked                       TransactionSourceCardFinancialVerificationCardholderAddressResult = "not_checked"
	TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    TransactionSourceCardFinancialVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    TransactionSourceCardFinancialVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	TransactionSourceCardFinancialVerificationCardholderAddressResultMatch                            TransactionSourceCardFinancialVerificationCardholderAddressResult = "match"
	TransactionSourceCardFinancialVerificationCardholderAddressResultNoMatch                          TransactionSourceCardFinancialVerificationCardholderAddressResult = "no_match"
	TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked TransactionSourceCardFinancialVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

func (r TransactionSourceCardFinancialVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialVerificationCardholderAddressResultNotChecked, TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, TransactionSourceCardFinancialVerificationCardholderAddressResultMatch, TransactionSourceCardFinancialVerificationCardholderAddressResultNoMatch, TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// Cardholder name provided in the authorization request.
type TransactionSourceCardFinancialVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName string `json:"provided_first_name" api:"required,nullable"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName string `json:"provided_last_name" api:"required,nullable"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName string                                                       `json:"provided_middle_name" api:"required,nullable"`
	JSON               transactionSourceCardFinancialVerificationCardholderNameJSON `json:"-"`
}

// transactionSourceCardFinancialVerificationCardholderNameJSON contains the JSON
// metadata for the struct
// [TransactionSourceCardFinancialVerificationCardholderName]
type transactionSourceCardFinancialVerificationCardholderNameJSON struct {
	ProvidedFirstName  apijson.Field
	ProvidedLastName   apijson.Field
	ProvidedMiddleName apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSourceCardFinancialVerificationCardholderName) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardFinancialVerificationCardholderNameJSON) RawJSON() string {
	return r.raw
}

// A Card Push Transfer Acceptance object. This field will be present in the JSON
// response if and only if `category` is equal to `card_push_transfer_acceptance`.
// A Card Push Transfer Acceptance is created when an Outbound Card Push Transfer
// sent from Increase is accepted by the receiving bank.
type TransactionSourceCardPushTransferAcceptance struct {
	// The transfer amount in USD cents.
	SettlementAmount int64 `json:"settlement_amount" api:"required"`
	// The identifier of the Card Push Transfer that led to this Transaction.
	TransferID  string                                          `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                          `json:"-" api:"extrafields"`
	JSON        transactionSourceCardPushTransferAcceptanceJSON `json:"-"`
}

// transactionSourceCardPushTransferAcceptanceJSON contains the JSON metadata for
// the struct [TransactionSourceCardPushTransferAcceptance]
type transactionSourceCardPushTransferAcceptanceJSON struct {
	SettlementAmount apijson.Field
	TransferID       apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *TransactionSourceCardPushTransferAcceptance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardPushTransferAcceptanceJSON) RawJSON() string {
	return r.raw
}

// A Card Refund object. This field will be present in the JSON response if and
// only if `category` is equal to `card_refund`. Card Refunds move money back to
// the cardholder. While they are usually connected to a Card Settlement, an
// acquirer can also refund money directly to a card without relation to a
// transaction.
type TransactionSourceCardRefund struct {
	// The Card Refund identifier.
	ID string `json:"id" api:"required"`
	// The amount in the minor unit of the transaction's settlement currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id" api:"required"`
	// Cashback debited for this transaction, if eligible. Cashback is paid out in
	// aggregate, monthly.
	Cashback TransactionSourceCardRefundCashback `json:"cashback" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's settlement currency.
	Currency TransactionSourceCardRefundCurrency `json:"currency" api:"required"`
	// Interchange assessed as a part of this transaction.
	Interchange TransactionSourceCardRefundInterchange `json:"interchange" api:"required,nullable"`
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
	Network TransactionSourceCardRefundNetwork `json:"network" api:"required"`
	// Network-specific identifiers for this refund.
	NetworkIdentifiers TransactionSourceCardRefundNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// Additional details about the card purchase, such as tax and industry-specific
	// fields.
	PurchaseDetails TransactionSourceCardRefundPurchaseDetails `json:"purchase_details" api:"required,nullable"`
	// The scheme fees associated with this card refund.
	SchemeFees []TransactionSourceCardRefundSchemeFee `json:"scheme_fees" api:"required"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_refund`.
	Type        TransactionSourceCardRefundType `json:"type" api:"required"`
	ExtraFields map[string]interface{}          `json:"-" api:"extrafields"`
	JSON        transactionSourceCardRefundJSON `json:"-"`
}

// transactionSourceCardRefundJSON contains the JSON metadata for the struct
// [TransactionSourceCardRefund]
type transactionSourceCardRefundJSON struct {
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

func (r *TransactionSourceCardRefund) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundJSON) RawJSON() string {
	return r.raw
}

// Cashback debited for this transaction, if eligible. Cashback is paid out in
// aggregate, monthly.
type TransactionSourceCardRefundCashback struct {
	// The cashback amount given as a string containing a decimal number. The amount is
	// a positive number if it will be credited to you (e.g., settlements) and a
	// negative number if it will be debited (e.g., refunds).
	Amount string `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
	Currency TransactionSourceCardRefundCashbackCurrency `json:"currency" api:"required"`
	JSON     transactionSourceCardRefundCashbackJSON     `json:"-"`
}

// transactionSourceCardRefundCashbackJSON contains the JSON metadata for the
// struct [TransactionSourceCardRefundCashback]
type transactionSourceCardRefundCashbackJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardRefundCashback) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundCashbackJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
type TransactionSourceCardRefundCashbackCurrency string

const (
	TransactionSourceCardRefundCashbackCurrencyUsd TransactionSourceCardRefundCashbackCurrency = "USD"
)

func (r TransactionSourceCardRefundCashbackCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundCashbackCurrencyUsd:
		return true
	}
	return false
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's settlement currency.
type TransactionSourceCardRefundCurrency string

const (
	TransactionSourceCardRefundCurrencyUsd TransactionSourceCardRefundCurrency = "USD"
)

func (r TransactionSourceCardRefundCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundCurrencyUsd:
		return true
	}
	return false
}

// Interchange assessed as a part of this transaction.
type TransactionSourceCardRefundInterchange struct {
	// An adjustment the card network made to the interchange after this transaction
	// cleared, if any.
	Adjustment TransactionSourceCardRefundInterchangeAdjustment `json:"adjustment" api:"required,nullable"`
	// The interchange amount given as a string containing a decimal number in major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase (e.g., settlements) and a negative number if it is debited
	// (e.g., refunds).
	Amount string `json:"amount" api:"required"`
	// The card network specific interchange code.
	Code string `json:"code" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
	// reimbursement.
	Currency TransactionSourceCardRefundInterchangeCurrency `json:"currency" api:"required"`
	JSON     transactionSourceCardRefundInterchangeJSON     `json:"-"`
}

// transactionSourceCardRefundInterchangeJSON contains the JSON metadata for the
// struct [TransactionSourceCardRefundInterchange]
type transactionSourceCardRefundInterchangeJSON struct {
	Adjustment  apijson.Field
	Amount      apijson.Field
	Code        apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardRefundInterchange) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundInterchangeJSON) RawJSON() string {
	return r.raw
}

// An adjustment the card network made to the interchange after this transaction
// cleared, if any.
type TransactionSourceCardRefundInterchangeAdjustment struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the interchange was adjusted.
	AdjustedAt time.Time `json:"adjusted_at" api:"required" format:"date-time"`
	// The adjustment amount given as a string containing a decimal number in major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase and a negative number if it is debited.
	Amount string `json:"amount" api:"required"`
	// The card network specific interchange code that applies after the adjustment.
	Code string                                               `json:"code" api:"required"`
	JSON transactionSourceCardRefundInterchangeAdjustmentJSON `json:"-"`
}

// transactionSourceCardRefundInterchangeAdjustmentJSON contains the JSON metadata
// for the struct [TransactionSourceCardRefundInterchangeAdjustment]
type transactionSourceCardRefundInterchangeAdjustmentJSON struct {
	AdjustedAt  apijson.Field
	Amount      apijson.Field
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardRefundInterchangeAdjustment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundInterchangeAdjustmentJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
// reimbursement.
type TransactionSourceCardRefundInterchangeCurrency string

const (
	TransactionSourceCardRefundInterchangeCurrencyUsd TransactionSourceCardRefundInterchangeCurrency = "USD"
)

func (r TransactionSourceCardRefundInterchangeCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundInterchangeCurrencyUsd:
		return true
	}
	return false
}

// The card network on which this transaction was processed.
type TransactionSourceCardRefundNetwork string

const (
	TransactionSourceCardRefundNetworkVisa  TransactionSourceCardRefundNetwork = "visa"
	TransactionSourceCardRefundNetworkPulse TransactionSourceCardRefundNetwork = "pulse"
)

func (r TransactionSourceCardRefundNetwork) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundNetworkVisa, TransactionSourceCardRefundNetworkPulse:
		return true
	}
	return false
}

// Network-specific identifiers for this refund.
type TransactionSourceCardRefundNetworkIdentifiers struct {
	// A network assigned business ID that identifies the acquirer that processed this
	// transaction.
	AcquirerBusinessID string `json:"acquirer_business_id" api:"required"`
	// A globally unique identifier for this refund.
	AcquirerReferenceNumber string `json:"acquirer_reference_number" api:"required"`
	// The randomly generated 6-character Authorization Identification Response code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse string `json:"authorization_identification_response" api:"required,nullable"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID string                                            `json:"transaction_id" api:"required,nullable"`
	JSON          transactionSourceCardRefundNetworkIdentifiersJSON `json:"-"`
}

// transactionSourceCardRefundNetworkIdentifiersJSON contains the JSON metadata for
// the struct [TransactionSourceCardRefundNetworkIdentifiers]
type transactionSourceCardRefundNetworkIdentifiersJSON struct {
	AcquirerBusinessID                  apijson.Field
	AcquirerReferenceNumber             apijson.Field
	AuthorizationIdentificationResponse apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *TransactionSourceCardRefundNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// Additional details about the card purchase, such as tax and industry-specific
// fields.
type TransactionSourceCardRefundPurchaseDetails struct {
	// Fields specific to car rentals.
	CarRental TransactionSourceCardRefundPurchaseDetailsCarRental `json:"car_rental" api:"required,nullable"`
	// An identifier from the merchant for the customer or consumer.
	CustomerReferenceIdentifier string `json:"customer_reference_identifier" api:"required,nullable"`
	// Fields specific to fleet purchases.
	Fleet TransactionSourceCardRefundPurchaseDetailsFleet `json:"fleet" api:"required,nullable"`
	// The state or provincial tax amount in minor units.
	LocalTaxAmount int64 `json:"local_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local tax
	// assessed.
	LocalTaxCurrency string `json:"local_tax_currency" api:"required,nullable"`
	// Fields specific to lodging.
	Lodging TransactionSourceCardRefundPurchaseDetailsLodging `json:"lodging" api:"required,nullable"`
	// The national tax amount in minor units.
	NationalTaxAmount int64 `json:"national_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the national tax
	// assessed.
	NationalTaxCurrency string `json:"national_tax_currency" api:"required,nullable"`
	// An identifier from the merchant for the purchase to the issuer and cardholder.
	PurchaseIdentifier string `json:"purchase_identifier" api:"required,nullable"`
	// The format of the purchase identifier.
	PurchaseIdentifierFormat TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat `json:"purchase_identifier_format" api:"required,nullable"`
	// Fields specific to travel.
	Travel TransactionSourceCardRefundPurchaseDetailsTravel `json:"travel" api:"required,nullable"`
	JSON   transactionSourceCardRefundPurchaseDetailsJSON   `json:"-"`
}

// transactionSourceCardRefundPurchaseDetailsJSON contains the JSON metadata for
// the struct [TransactionSourceCardRefundPurchaseDetails]
type transactionSourceCardRefundPurchaseDetailsJSON struct {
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

func (r *TransactionSourceCardRefundPurchaseDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundPurchaseDetailsJSON) RawJSON() string {
	return r.raw
}

// Fields specific to car rentals.
type TransactionSourceCardRefundPurchaseDetailsCarRental struct {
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
	ExtraCharges TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges `json:"extra_charges" api:"required,nullable"`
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
	NoShowIndicator TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator `json:"no_show_indicator" api:"required,nullable"`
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
	WeeklyRentalRateCurrency string                                                  `json:"weekly_rental_rate_currency" api:"required,nullable"`
	JSON                     transactionSourceCardRefundPurchaseDetailsCarRentalJSON `json:"-"`
}

// transactionSourceCardRefundPurchaseDetailsCarRentalJSON contains the JSON
// metadata for the struct [TransactionSourceCardRefundPurchaseDetailsCarRental]
type transactionSourceCardRefundPurchaseDetailsCarRentalJSON struct {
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

func (r *TransactionSourceCardRefundPurchaseDetailsCarRental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundPurchaseDetailsCarRentalJSON) RawJSON() string {
	return r.raw
}

// Additional charges (gas, late fee, etc.) being billed.
type TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges string

const (
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesNoExtraCharge    TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "no_extra_charge"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesGas              TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "gas"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesExtraMileage     TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "extra_mileage"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesLateReturn       TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "late_return"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesOneWayServiceFee TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "one_way_service_fee"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesParkingViolation TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "parking_violation"
)

func (r TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesNoExtraCharge, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesGas, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesExtraMileage, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesLateReturn, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesOneWayServiceFee, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesParkingViolation:
		return true
	}
	return false
}

// An indicator that the cardholder is being billed for a reserved vehicle that was
// not actually rented (that is, a "no-show" charge).
type TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicatorNotApplicable               TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator = "not_applicable"
	TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator = "no_show_for_specialized_vehicle"
)

func (r TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicatorNotApplicable, TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle:
		return true
	}
	return false
}

// Fields specific to fleet purchases.
type TransactionSourceCardRefundPurchaseDetailsFleet struct {
	// The fleet employee number.
	EmployeeNumber string `json:"employee_number" api:"required,nullable"`
	// The quantity of fuel purchased, given as a string containing a decimal number in
	// the indicated unit of measure.
	FuelQuantity string `json:"fuel_quantity" api:"required,nullable"`
	// The type of fuel purchased.
	FuelType TransactionSourceCardRefundPurchaseDetailsFleetFuelType `json:"fuel_type" api:"required,nullable"`
	// The cost per unit of fuel in minor units.
	FuelUnitCostAmount int64 `json:"fuel_unit_cost_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel unit
	// cost.
	FuelUnitCostCurrency string `json:"fuel_unit_cost_currency" api:"required,nullable"`
	// The unit of measure for the fuel quantity.
	FuelUnitOfMeasure TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure `json:"fuel_unit_of_measure" api:"required,nullable"`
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
	NonFuelProductCodes []TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode `json:"non_fuel_product_codes" api:"required,nullable"`
	// The odometer reading reported by the merchant.
	OdometerReading int64 `json:"odometer_reading" api:"required,nullable"`
	// The type of fleet purchase.
	PurchaseType TransactionSourceCardRefundPurchaseDetailsFleetPurchaseType `json:"purchase_type" api:"required,nullable"`
	// The type of service provided.
	ServiceType TransactionSourceCardRefundPurchaseDetailsFleetServiceType `json:"service_type" api:"required,nullable"`
	// The fleet trailer number.
	TrailerNumber string                                              `json:"trailer_number" api:"required,nullable"`
	JSON          transactionSourceCardRefundPurchaseDetailsFleetJSON `json:"-"`
}

// transactionSourceCardRefundPurchaseDetailsFleetJSON contains the JSON metadata
// for the struct [TransactionSourceCardRefundPurchaseDetailsFleet]
type transactionSourceCardRefundPurchaseDetailsFleetJSON struct {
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

func (r *TransactionSourceCardRefundPurchaseDetailsFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundPurchaseDetailsFleetJSON) RawJSON() string {
	return r.raw
}

// The type of fuel purchased.
type TransactionSourceCardRefundPurchaseDetailsFleetFuelType string

const (
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegular                                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "regular"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus                                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper                                    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2                                        TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_2"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2                                   TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_2"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol5BlendNonUs                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "regular_ethanol_5_blend_non_us"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol5BlendNonUs                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_5_blend_non_us"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol5BlendNonUs                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_5_blend_non_us"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeEthanol7_7Blend                                   TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "ethanol_7_7_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs                      TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_2_ethanol_5_blend_non_us"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeGreenGasolineRegular                              TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "green_gasoline_regular"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeGreenGasolineMidOrPlus                            TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "green_gasoline_mid_or_plus"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeGreenGasolinePremiumOrSuper                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "green_gasoline_premium_or_super"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularDiesel2                                    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "regular_diesel_2"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumDiesel2                                    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_diesel_2"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularDiesel1                                    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "regular_diesel_1"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeCompressedNaturalGas                              TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "compressed_natural_gas"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeLiquidPropaneGas                                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "liquid_propane_gas"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeLiquidNaturalGas                                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "liquid_natural_gas"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeE85                                               TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "e85"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularReformulated                               TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "regular_reformulated"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusReformulated                             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_reformulated"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperReformulated                        TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_reformulated"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Reformulated                            TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_2_reformulated"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Reformulated                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_2_reformulated"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDieselOffRoad1_2NonTaxable                        TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "diesel_off_road_1_2_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDieselOffRoadNonTaxable                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "diesel_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlendOffRoadNonTaxable                   TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRacingFuel                                        TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "racing_fuel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol10Blend                          TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_2_ethanol_10_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol10Blend                     TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_2_ethanol_10_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol2_15Blend                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_2_15_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol2_15Blend                    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_2_15_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_2_ethanol_5_blend_non_us"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol10Blend                             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "regular_ethanol_10_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol10Blend                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_10_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol10Blend                      TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_10_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB2DieselBlend2Biodiesel                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b2_diesel_blend_2_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB5DieselBlend5Biodiesel                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b5_diesel_blend_5_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB10DieselBlend10Biodiesel                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b10_diesel_blend_10_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB11DieselBlend11Biodiesel                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b11_diesel_blend_11_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB15DieselBlend15Biodiesel                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b15_diesel_blend_15_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB20DieselBlend20Biodiesel                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b20_diesel_blend_20_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB100DieselBlend100Biodiesel                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b100_diesel_blend_100_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB1DieselBlend1Biodiesel                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b1_diesel_blend_1_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAdditizedDiesel2                                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "additized_diesel_2"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAdditizedDiesel3                                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "additized_diesel_3"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB7DieselBlend7BiodieselNonUs                      TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b7_diesel_blend_7_biodiesel_non_us"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs               TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b7_premium_diesel_blend_7_biodiesel_non_us"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreater                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_r95_or_greater"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20                     TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_biodiesel_6_to_20"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDieselExhaustFluidPump                            TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "diesel_exhaust_fluid_pump"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumDiesel1                                    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_diesel_1"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol15Blend                             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "regular_ethanol_15_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol15Blend                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_15_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol15Blend                      TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_15_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumDieselBlendLessThan20Biodiesel             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_diesel_blend_less_than_20_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel               TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "premium_diesel_blend_20_or_more_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB75DieselBlend75Biodiesel                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b75_diesel_blend_75_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB99DieselBlend99Biodiesel                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "b99_diesel_blend_99_biodiesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeReservedForPreauthorizationUseOnly                TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "reserved_for_preauthorization_use_only"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeUndefinedFuelReservedForProprietaryUse            TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "undefined_fuel_reserved_for_proprietary_use"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousFuel                                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "miscellaneous_fuel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeJetFuel                                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "jet_fuel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuelRegular                               TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_regular"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuelPremium                               TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_premium"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuelJp8                                   TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_jp8"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuel4                                     TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_4"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuel5                                     TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "aviation_fuel_5"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiojetDiesel                                      TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biojet_diesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationBiofuelGasoline                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "aviation_biofuel_gasoline"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "undefined_aviation_fuel_reserved_for_proprietary_use"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousAviationFuel                         TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "miscellaneous_aviation_fuel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel1                                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_1"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel2                                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_2"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel3                                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_3"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel4                                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_4"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel5                                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "marine_fuel_5"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineOther                                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "marine_other"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineDiesel                                      TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "marine_diesel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousMarineFuel                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "miscellaneous_marine_fuel"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeKeroseneLowSulfur                                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "kerosene_low_sulfur"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeWhiteGas                                          TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "white_gas"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeHeatingOil                                        TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "heating_oil"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOtherFuelNonTaxable                               TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "other_fuel_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfur                            TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "kerosene_ultra_low_sulfur"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeKeroseneLowSulfurNonTaxable                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "kerosene_low_sulfur_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfurNonTaxable                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "kerosene_ultra_low_sulfur_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel1_110Volt             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_1_110_volt"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel2_240Volt             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_2_240_volt"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel3_480Volt             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_3_480_volt"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend2OffRoadNonTaxable                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_2_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend5OffRoadNonTaxable                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_5_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend10OffRoadNonTaxable                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_10_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend11OffRoadNonTaxable                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_11_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend15OffRoadNonTaxable                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_15_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend20OffRoadNonTaxable                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_20_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDiesel1OffRoadNonTaxable                          TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "diesel_1_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDiesel2OffRoadNonTaxable                          TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "diesel_2_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDiesel1PremiumOffRoadNonTaxable                   TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "diesel_1_premium_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDiesel2PremiumOffRoadNonTaxable                   TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "diesel_2_premium_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAdditiveDosage                                    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "additive_dosage"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeEthanolBlendsE16ToE84                             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "ethanol_blends_e16_to_e84"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeLowOctaneUnleaded                                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "low_octane_unleaded"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBlendedDiesel1And2                                TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "blended_diesel_1_and_2"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadRegularNonTaxable                          TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "off_road_regular_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadMidOrPlusNonTaxable                        TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "off_road_mid_or_plus_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuperNonTaxable                   TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "off_road_premium_or_super_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadMidOrPlus2NonTaxable                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "off_road_mid_or_plus_2_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "off_road_premium_or_super_2_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRecreationalFuel90Octane                          TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "recreational_fuel_90_octane"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeHydrogenH35                                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "hydrogen_h35"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeHydrogenH70                                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "hydrogen_h70"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable      TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_r95_or_greater_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend1OffRoadNonTaxable                  TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_1_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend75OffRoadNonTaxable                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_75_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend99OffRoadNonTaxable                 TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_99_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend100OffRoadNonTaxable                TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "biodiesel_blend_100_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable    TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_biodiesel_6_to_20_off_road_non_taxable"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "renewable_diesel_r25_hydrotreated_vegetable_oil_25_blend"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel4_800Volt             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_4_800_volt"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel5Megawatt             TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_5_megawatt"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeHydrotreatedVegetableOil100                       TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "hydrotreated_vegetable_oil_100"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBioCompressedNaturalGas                           TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "bio_compressed_natural_gas"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousOtherFuel                            TransactionSourceCardRefundPurchaseDetailsFleetFuelType = "miscellaneous_other_fuel"
)

func (r TransactionSourceCardRefundPurchaseDetailsFleetFuelType) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegular, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol5BlendNonUs, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol5BlendNonUs, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol5BlendNonUs, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeEthanol7_7Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeGreenGasolineRegular, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeGreenGasolineMidOrPlus, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeGreenGasolinePremiumOrSuper, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularDiesel2, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumDiesel2, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularDiesel1, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeCompressedNaturalGas, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeLiquidPropaneGas, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeLiquidNaturalGas, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeE85, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularReformulated, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusReformulated, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperReformulated, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Reformulated, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Reformulated, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDieselOffRoad1_2NonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDieselOffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlendOffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRacingFuel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol10Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol10Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol2_15Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol2_15Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol10Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol10Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol10Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB2DieselBlend2Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB5DieselBlend5Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB10DieselBlend10Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB11DieselBlend11Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB15DieselBlend15Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB20DieselBlend20Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB100DieselBlend100Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB1DieselBlend1Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAdditizedDiesel2, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAdditizedDiesel3, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB7DieselBlend7BiodieselNonUs, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreater, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDieselExhaustFluidPump, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumDiesel1, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRegularEthanol15Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMidOrPlusEthanol15Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol15Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumDieselBlendLessThan20Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB75DieselBlend75Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeB99DieselBlend99Biodiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeReservedForPreauthorizationUseOnly, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeUndefinedFuelReservedForProprietaryUse, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousFuel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeJetFuel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuelRegular, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuelPremium, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuelJp8, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuel4, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationFuel5, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiojetDiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAviationBiofuelGasoline, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousAviationFuel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel1, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel2, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel3, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel4, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineFuel5, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineOther, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMarineDiesel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousMarineFuel, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeKeroseneLowSulfur, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeWhiteGas, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeHeatingOil, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOtherFuelNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfur, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeKeroseneLowSulfurNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfurNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel1_110Volt, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel2_240Volt, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel3_480Volt, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend2OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend5OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend10OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend11OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend15OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend20OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDiesel1OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDiesel2OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDiesel1PremiumOffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeDiesel2PremiumOffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeAdditiveDosage, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeEthanolBlendsE16ToE84, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeLowOctaneUnleaded, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBlendedDiesel1And2, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadRegularNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadMidOrPlusNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuperNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadMidOrPlus2NonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRecreationalFuel90Octane, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeHydrogenH35, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeHydrogenH70, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend1OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend75OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend99OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBiodieselBlend100OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel4_800Volt, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel5Megawatt, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeHydrotreatedVegetableOil100, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeBioCompressedNaturalGas, TransactionSourceCardRefundPurchaseDetailsFleetFuelTypeMiscellaneousOtherFuel:
		return true
	}
	return false
}

// The unit of measure for the fuel quantity.
type TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure string

const (
	TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureLiter           TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "liter"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureUsGallon        TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "us_gallon"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureImperialGallon  TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "imperial_gallon"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureKilogram        TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "kilogram"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasurePound           TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "pound"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureChargingMinutes TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "charging_minutes"
	TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureKilowattHour    TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure = "kilowatt_hour"
)

func (r TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasure) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureLiter, TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureUsGallon, TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureImperialGallon, TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureKilogram, TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasurePound, TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureChargingMinutes, TransactionSourceCardRefundPurchaseDetailsFleetFuelUnitOfMeasureKilowattHour:
		return true
	}
	return false
}

type TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode string

const (
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMotorOil                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "motor_oil"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOilChange                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "oil_change"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeEngineService                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "engine_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTransmissionService                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "transmission_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBrakeService                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "brake_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRepairs                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "repairs"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTiresBatteriesAndAccessories                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "tires_batteries_and_accessories"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTires                                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "tires"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBatteries                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "batteries"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleAccessories                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_accessories"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleGlass                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_glass"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCarWash                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "car_wash"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDeIcing                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "de_icing"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "auxiliary_power_unit_or_aircraft_jump_seat"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeHangarFee                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "hangar_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLandingFee                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "landing_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRampFees                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "ramp_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCallOutFee                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "call_out_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftRental                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_rental"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeInstructionFee                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "instruction_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationProductsServices                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_aviation_products_services"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFlightPlanningFees                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "flight_planning_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWeatherFees                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "weather_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCharterFee                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "charter_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftGroundHauling                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_ground_hauling"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCommunicationFee                                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "communication_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftCleaning                                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_cleaning"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCargoHandling                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "cargo_handling"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftAccessories                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_accessories"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAvionics                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "avionics"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftMaintenance                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_maintenance"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftFuelAdditive                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_fuel_additive"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCatering                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "catering"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralHealthBeautyCare                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_health_beauty_care"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralGrocery                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_grocery"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSoda                                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "soda"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBeerAlcoholic                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "beer_alcoholic"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDairy                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_dairy"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneous                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSalesTax                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "sales_tax"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeStorage                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "storage"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftGroundPowerUnit                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_ground_power_unit"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftLabor                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_labor"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftWorkOrder                                              TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_work_order"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftService                                                TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTransportation                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "transportation"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFlightPlansWeatherBrief                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "flight_plans_weather_brief"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePilotSupplies                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "pilot_supplies"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftParkingFees                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_parking_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftTieDownFees                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_tie_down_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftSanitationFees                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_sanitation_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftParts                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aircraft_parts"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOxygen                                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "oxygen"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDeFuel                                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "de_fuel"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeReService                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "re_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeStaticDissipaterAdditive                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "static_dissipater_additive"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCorrosionInhibitor                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "corrosion_inhibitor"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAirportFees                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "airport_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOvertimeFees                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "overtime_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeItBladder                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "it_bladder"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGroundEquipmentServiceFees                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "ground_equipment_service_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSecureFees                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "secure_fees"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFlowFee                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "flow_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralAutomotiveMerchandise                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_automotive_merchandise"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOilFilter                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "oil_filter"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWorkOrder                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "work_order"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAntiFreeze                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "anti_freeze"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWasherFluid                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "washer_fluid"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBrakeFluid                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "brake_fluid"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFederalExciseTaxTires                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "federal_excise_tax_tires"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRotation                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "tire_rotation"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLube                                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lube"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeInspection                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "inspection"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLabor                                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "labor"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTowing                                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "towing"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRoadService                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "road_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleParts                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_parts"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePreventativeMaintenance                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "preventative_maintenance"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAirConditioningService                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "air_conditioning_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeExhaustService                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "exhaust_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBodyWork                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "body_work"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSyntheticOil                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "synthetic_oil"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLamps                                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lamps"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWipers                                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "wipers"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeHoses                                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "hoses"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "tire_related_wheel_balance_valve_stem"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeServicePackage                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "service_package"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleParking                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_parking"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTruckTankCleaning                                              TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "truck_tank_cleaning"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherLubricants                                                TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "other_lubricants"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_fuel_additives_treatment_injected"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleRental                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_rental"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAirFilter                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "air_filter"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehiclePreparation                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "vehicle_preparation"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFuelSystem                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "fuel_system"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousVehicleProductsServices                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_vehicle_products_services"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDispensedBeverage                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_dispensed_beverage"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeHotDispensedBeverages                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "hot_dispensed_beverages"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeColdDispensedBeverages                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "cold_dispensed_beverages"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFrozenDispensedBeverages                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "frozen_dispensed_beverages"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherDispensedBeverages                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "other_dispensed_beverages"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralSnacks                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_snacks"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSaltySnacks                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "salty_snacks"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAlternativeSnacks                                              TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "alternative_snacks"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSweetSnacksPackaged                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "sweet_snacks_packaged"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralCandy                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_candy"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFluidMilkProducts                                              TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "fluid_milk_products"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedIceCreamNovelties                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_ice_cream_novelties"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherDairy                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "other_dairy"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesEdible                                                TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "groceries_edible"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesNonEdible                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "groceries_non_edible"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesPerishable                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "groceries_perishable"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBreadPackaged                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "bread_packaged"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFrozenFoods                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "frozen_foods"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralAlcohol                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_alcohol"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBeerNonAlcoholic                                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "beer_non_alcoholic"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWine                                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "wine"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLiquor                                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "liquor"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDeli                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_deli"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedSandwichesDeliProducts                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_sandwiches_deli_products"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePreparedFoods                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "prepared_foods"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDeliItems                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "deli_items"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralFoodservice                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_foodservice"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralLottery                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_lottery"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryInstant                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_instant"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryOnline                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_online"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryOther                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_other"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralMoneyOrder                                              TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_money_order"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderVendorPayment                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_vendor_payment"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderPayrollCheck                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_payroll_check"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderGiftCertificate                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_gift_certificate"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRefundCheck                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_refund_check"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderOfficialCheck                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_official_check"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRebateCheck                                          TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_rebate_check"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderDividendCheck                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_dividend_check"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderUtilityCheck                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "money_order_utility_check"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralStoreService                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_store_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeHomeDelivery                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "home_delivery"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePrepaidCardsPurchase                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "prepaid_cards_purchase"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePrepaidCardsActivationRecharge                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "prepaid_cards_activation_recharge"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMembershipLoyalty                                              TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "membership_loyalty"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPublications                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_publications"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePinActivatePrepaidCard                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "pin_activate_prepaid_card"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePinReturnPrepaidCard                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "pin_return_prepaid_card"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeEnableDeviceHandsetUnlock                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "enable_device_handset_unlock"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDisableDeviceHandsetLock                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "disable_device_handset_lock"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardActivate                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "third_party_prepaid_card_activate"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardReload                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "third_party_prepaid_card_reload"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardActivate                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "financial_prepaid_card_activate"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardReload                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "financial_prepaid_card_reload"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardActivate                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "proprietary_prepaid_card_activate"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardReload                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "proprietary_prepaid_card_reload"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeActivate                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_purpose_activate"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeReload                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_purpose_reload"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRealTimeRecharge                                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "real_time_recharge"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWirelessRealTimeRecharge                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "wireless_real_time_recharge"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSinglePayeeBillPay                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "single_payee_bill_pay"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMultiplePayeeBillPay                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "multiple_payee_bill_pay"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedDieselExhaustFluid                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_diesel_exhaust_fluid"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedB99                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_b99"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedB100                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_b100"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedAdditive                                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_additive"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedKerosene                                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_kerosene"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedPropane                                                TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_propane"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousPackagedFuels                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_packaged_fuels"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineService                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "marine_service"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineLabor                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "marine_labor"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineWorkOrder                                                TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "marine_work_order"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLaunchFee                                                      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "launch_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSlipRental                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "slip_rental"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousMarineProductsServices                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_marine_products_services"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeScales                                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "scales"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeShower                                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "shower"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRepair                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "tire_repair"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLodging                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lodging"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWashOut                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "wash_out"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTrailerWash                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "trailer_wash"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRecreationalVehicleDumpFee                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "recreational_vehicle_dump_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeElectricVehicleChargingFee                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "electric_vehicle_charging_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeElectricVehicleBatteryExchanges                                TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "electric_vehicle_battery_exchanges"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTollPayments                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "toll_payments"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSelfServiceCarWash                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "self_service_car_wash"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCarCareDetailing                                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "car_care_detailing"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCannabidiol                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "cannabidiol"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDiscount                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "discount"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCoupon                                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "coupon"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutInstant                                           TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_instant"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOnline                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_online"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOther                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_other"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSplitTender                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "split_tender"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTaxDiscountForgiven                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "tax_discount_forgiven"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLocalDiscount                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "local_discount"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "point_of_sale_loyalty_reserved_discount"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBottleDepositRefund                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "bottle_deposit_refund"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousNegativeAdministrative                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_negative_administrative"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTax                                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "tax"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCashBack                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "cash_back"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCashBackFee                                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "cash_back_fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFee                                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "fee"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationTax                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_aviation_tax"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "canadian_goods_and_services_tax_or_harmonized_sales_tax_or_value_added_tax"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax      TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "canadian_provincial_sales_tax_or_quebec_sales_tax_or_value_added_tax"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSwtRateCanadian                                                TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "swt_rate_canadian"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeJetFederalExciseTax                                            TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "jet_federal_excise_tax"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAviationGasolineFederalExciseTax                               TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "aviation_gasoline_federal_excise_tax"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCharity                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "charity"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGratuity                                                       TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "gratuity"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBottleDeposit                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "bottle_deposit"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAdministrative                                    TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_administrative"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralMerchandise                                             TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_merchandise"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralIce                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_ice"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralTobacco                                                 TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_tobacco"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCigarettes                                                     TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "cigarettes"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTobaccoOther                                                   TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "tobacco_other"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPackagedBeverage                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "general_packaged_beverage"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedBeveragesNonAlcoholic                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_beverages_non_alcoholic"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedJuice                                                  TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "packaged_juice"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherPackagedBeverages                                         TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "other_packaged_beverages"
	TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeUnknown                                                        TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode = "unknown"
)

func (r TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCode) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMotorOil, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOilChange, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeEngineService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTransmissionService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBrakeService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRepairs, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTiresBatteriesAndAccessories, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTires, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBatteries, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleAccessories, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleGlass, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCarWash, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDeIcing, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeHangarFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLandingFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRampFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCallOutFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftRental, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeInstructionFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationProductsServices, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFlightPlanningFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWeatherFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCharterFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftGroundHauling, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCommunicationFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftCleaning, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCargoHandling, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftAccessories, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAvionics, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftMaintenance, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftFuelAdditive, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCatering, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralHealthBeautyCare, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralGrocery, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSoda, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBeerAlcoholic, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDairy, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneous, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSalesTax, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeStorage, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftGroundPowerUnit, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftLabor, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftWorkOrder, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTransportation, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFlightPlansWeatherBrief, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePilotSupplies, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftParkingFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftTieDownFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftSanitationFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAircraftParts, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOxygen, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDeFuel, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeReService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeStaticDissipaterAdditive, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCorrosionInhibitor, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAirportFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOvertimeFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeItBladder, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGroundEquipmentServiceFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSecureFees, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFlowFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralAutomotiveMerchandise, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOilFilter, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWorkOrder, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAntiFreeze, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWasherFluid, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBrakeFluid, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFederalExciseTaxTires, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRotation, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLube, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeInspection, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLabor, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTowing, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRoadService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleParts, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePreventativeMaintenance, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAirConditioningService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeExhaustService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBodyWork, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSyntheticOil, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLamps, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWipers, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeHoses, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeServicePackage, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleParking, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTruckTankCleaning, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherLubricants, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehicleRental, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAirFilter, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeVehiclePreparation, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFuelSystem, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousVehicleProductsServices, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDispensedBeverage, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeHotDispensedBeverages, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeColdDispensedBeverages, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFrozenDispensedBeverages, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherDispensedBeverages, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralSnacks, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSaltySnacks, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAlternativeSnacks, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSweetSnacksPackaged, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralCandy, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFluidMilkProducts, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedIceCreamNovelties, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherDairy, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesEdible, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesNonEdible, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGroceriesPerishable, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBreadPackaged, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFrozenFoods, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralAlcohol, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBeerNonAlcoholic, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWine, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLiquor, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralDeli, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedSandwichesDeliProducts, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePreparedFoods, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDeliItems, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralFoodservice, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralLottery, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryInstant, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryOnline, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryOther, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralMoneyOrder, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderVendorPayment, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderPayrollCheck, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderGiftCertificate, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRefundCheck, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderOfficialCheck, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRebateCheck, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderDividendCheck, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMoneyOrderUtilityCheck, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralStoreService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeHomeDelivery, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePrepaidCardsPurchase, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePrepaidCardsActivationRecharge, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMembershipLoyalty, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPublications, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePinActivatePrepaidCard, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePinReturnPrepaidCard, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeEnableDeviceHandsetUnlock, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDisableDeviceHandsetLock, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardActivate, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardReload, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardActivate, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardReload, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardActivate, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardReload, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeActivate, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeReload, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRealTimeRecharge, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWirelessRealTimeRecharge, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSinglePayeeBillPay, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMultiplePayeeBillPay, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedDieselExhaustFluid, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedB99, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedB100, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedAdditive, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedKerosene, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedPropane, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousPackagedFuels, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineService, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineLabor, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMarineWorkOrder, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLaunchFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSlipRental, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousMarineProductsServices, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeScales, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeShower, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTireRepair, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLodging, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeWashOut, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTrailerWash, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeRecreationalVehicleDumpFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeElectricVehicleChargingFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeElectricVehicleBatteryExchanges, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTollPayments, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSelfServiceCarWash, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCarCareDetailing, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCannabidiol, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeDiscount, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCoupon, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutInstant, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOnline, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOther, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSplitTender, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTaxDiscountForgiven, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeLocalDiscount, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBottleDepositRefund, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousNegativeAdministrative, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTax, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCashBack, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCashBackFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeFee, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationTax, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeSwtRateCanadian, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeJetFederalExciseTax, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeAviationGasolineFederalExciseTax, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCharity, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGratuity, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeBottleDeposit, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAdministrative, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralMerchandise, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralIce, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralTobacco, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeCigarettes, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeTobaccoOther, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeGeneralPackagedBeverage, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedBeveragesNonAlcoholic, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodePackagedJuice, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeOtherPackagedBeverages, TransactionSourceCardRefundPurchaseDetailsFleetNonFuelProductCodeUnknown:
		return true
	}
	return false
}

// The type of fleet purchase.
type TransactionSourceCardRefundPurchaseDetailsFleetPurchaseType string

const (
	TransactionSourceCardRefundPurchaseDetailsFleetPurchaseTypeFuelPurchase                      TransactionSourceCardRefundPurchaseDetailsFleetPurchaseType = "fuel_purchase"
	TransactionSourceCardRefundPurchaseDetailsFleetPurchaseTypeNonFuelPurchase                   TransactionSourceCardRefundPurchaseDetailsFleetPurchaseType = "non_fuel_purchase"
	TransactionSourceCardRefundPurchaseDetailsFleetPurchaseTypeFuelAndNonFuelPurchase            TransactionSourceCardRefundPurchaseDetailsFleetPurchaseType = "fuel_and_non_fuel_purchase"
	TransactionSourceCardRefundPurchaseDetailsFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes TransactionSourceCardRefundPurchaseDetailsFleetPurchaseType = "fuel_purchase_with_multiple_fuel_types"
)

func (r TransactionSourceCardRefundPurchaseDetailsFleetPurchaseType) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsFleetPurchaseTypeFuelPurchase, TransactionSourceCardRefundPurchaseDetailsFleetPurchaseTypeNonFuelPurchase, TransactionSourceCardRefundPurchaseDetailsFleetPurchaseTypeFuelAndNonFuelPurchase, TransactionSourceCardRefundPurchaseDetailsFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes:
		return true
	}
	return false
}

// The type of service provided.
type TransactionSourceCardRefundPurchaseDetailsFleetServiceType string

const (
	TransactionSourceCardRefundPurchaseDetailsFleetServiceTypeFullService       TransactionSourceCardRefundPurchaseDetailsFleetServiceType = "full_service"
	TransactionSourceCardRefundPurchaseDetailsFleetServiceTypeSelfService       TransactionSourceCardRefundPurchaseDetailsFleetServiceType = "self_service"
	TransactionSourceCardRefundPurchaseDetailsFleetServiceTypeHighSpeedDispense TransactionSourceCardRefundPurchaseDetailsFleetServiceType = "high_speed_dispense"
)

func (r TransactionSourceCardRefundPurchaseDetailsFleetServiceType) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsFleetServiceTypeFullService, TransactionSourceCardRefundPurchaseDetailsFleetServiceTypeSelfService, TransactionSourceCardRefundPurchaseDetailsFleetServiceTypeHighSpeedDispense:
		return true
	}
	return false
}

// Fields specific to lodging.
type TransactionSourceCardRefundPurchaseDetailsLodging struct {
	// Date the customer checked in.
	CheckInDate time.Time `json:"check_in_date" api:"required,nullable" format:"date"`
	// Daily rate being charged for the room.
	DailyRoomRateAmount int64 `json:"daily_room_rate_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily room
	// rate.
	DailyRoomRateCurrency string `json:"daily_room_rate_currency" api:"required,nullable"`
	// Additional charges (phone, late check-out, etc.) being billed.
	ExtraCharges TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges `json:"extra_charges" api:"required,nullable"`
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
	NoShowIndicator TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator `json:"no_show_indicator" api:"required,nullable"`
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
	TotalTaxCurrency string                                                `json:"total_tax_currency" api:"required,nullable"`
	JSON             transactionSourceCardRefundPurchaseDetailsLodgingJSON `json:"-"`
}

// transactionSourceCardRefundPurchaseDetailsLodgingJSON contains the JSON metadata
// for the struct [TransactionSourceCardRefundPurchaseDetailsLodging]
type transactionSourceCardRefundPurchaseDetailsLodgingJSON struct {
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

func (r *TransactionSourceCardRefundPurchaseDetailsLodging) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundPurchaseDetailsLodgingJSON) RawJSON() string {
	return r.raw
}

// Additional charges (phone, late check-out, etc.) being billed.
type TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges string

const (
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesNoExtraCharge TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "no_extra_charge"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesRestaurant    TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "restaurant"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesGiftShop      TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "gift_shop"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesMiniBar       TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "mini_bar"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesTelephone     TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "telephone"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesOther         TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "other"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesLaundry       TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "laundry"
)

func (r TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesNoExtraCharge, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesRestaurant, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesGiftShop, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesMiniBar, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesTelephone, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesOther, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesLaundry:
		return true
	}
	return false
}

// Indicator that the cardholder is being billed for a reserved room that was not
// actually used.
type TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicatorNotApplicable TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator = "not_applicable"
	TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicatorNoShow        TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator = "no_show"
)

func (r TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicatorNotApplicable, TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicatorNoShow:
		return true
	}
	return false
}

// The format of the purchase identifier.
type TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat string

const (
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatFreeText                         TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "free_text"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatOrderNumber                      TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "order_number"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber            TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "rental_agreement_number"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber                 TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "hotel_folio_number"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber                    TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "invoice_number"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatVisaRecurrentReferenceIdentifier TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "visa_recurrent_reference_identifier"
)

func (r TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatFreeText, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatOrderNumber, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatVisaRecurrentReferenceIdentifier:
		return true
	}
	return false
}

// Fields specific to travel.
type TransactionSourceCardRefundPurchaseDetailsTravel struct {
	// Ancillary purchases in addition to the airfare.
	Ancillary TransactionSourceCardRefundPurchaseDetailsTravelAncillary `json:"ancillary" api:"required,nullable"`
	// Indicates the computerized reservation system used to book the ticket.
	ComputerizedReservationSystem string `json:"computerized_reservation_system" api:"required,nullable"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator `json:"credit_reason_indicator" api:"required,nullable"`
	// Date of departure.
	DepartureDate time.Time `json:"departure_date" api:"required,nullable" format:"date"`
	// Code for the originating city or airport.
	OriginationCityAirportCode string `json:"origination_city_airport_code" api:"required,nullable"`
	// Name of the passenger.
	PassengerName string `json:"passenger_name" api:"required,nullable"`
	// Indicates whether this ticket is non-refundable.
	RestrictedTicketIndicator TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator `json:"restricted_ticket_indicator" api:"required,nullable"`
	// Indicates why a ticket was changed.
	TicketChangeIndicator TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator `json:"ticket_change_indicator" api:"required,nullable"`
	// Ticket number.
	TicketNumber string `json:"ticket_number" api:"required,nullable"`
	// Code for the travel agency if the ticket was issued by a travel agency.
	TravelAgencyCode string `json:"travel_agency_code" api:"required,nullable"`
	// Name of the travel agency if the ticket was issued by a travel agency.
	TravelAgencyName string `json:"travel_agency_name" api:"required,nullable"`
	// Fields specific to each leg of the journey.
	TripLegs []TransactionSourceCardRefundPurchaseDetailsTravelTripLeg `json:"trip_legs" api:"required,nullable"`
	JSON     transactionSourceCardRefundPurchaseDetailsTravelJSON      `json:"-"`
}

// transactionSourceCardRefundPurchaseDetailsTravelJSON contains the JSON metadata
// for the struct [TransactionSourceCardRefundPurchaseDetailsTravel]
type transactionSourceCardRefundPurchaseDetailsTravelJSON struct {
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

func (r *TransactionSourceCardRefundPurchaseDetailsTravel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundPurchaseDetailsTravelJSON) RawJSON() string {
	return r.raw
}

// Ancillary purchases in addition to the airfare.
type TransactionSourceCardRefundPurchaseDetailsTravelAncillary struct {
	// If this purchase has a connection or relationship to another purchase, such as a
	// baggage fee for a passenger transport ticket, this field should contain the
	// ticket document number for the other purchase.
	ConnectedTicketDocumentNumber string `json:"connected_ticket_document_number" api:"required,nullable"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator `json:"credit_reason_indicator" api:"required,nullable"`
	// Name of the passenger or description of the ancillary purchase.
	PassengerNameOrDescription string `json:"passenger_name_or_description" api:"required,nullable"`
	// Additional travel charges, such as baggage fees.
	Services []TransactionSourceCardRefundPurchaseDetailsTravelAncillaryService `json:"services" api:"required"`
	// Ticket document number.
	TicketDocumentNumber string                                                        `json:"ticket_document_number" api:"required,nullable"`
	JSON                 transactionSourceCardRefundPurchaseDetailsTravelAncillaryJSON `json:"-"`
}

// transactionSourceCardRefundPurchaseDetailsTravelAncillaryJSON contains the JSON
// metadata for the struct
// [TransactionSourceCardRefundPurchaseDetailsTravelAncillary]
type transactionSourceCardRefundPurchaseDetailsTravelAncillaryJSON struct {
	ConnectedTicketDocumentNumber apijson.Field
	CreditReasonIndicator         apijson.Field
	PassengerNameOrDescription    apijson.Field
	Services                      apijson.Field
	TicketDocumentNumber          apijson.Field
	raw                           string
	ExtraFields                   map[string]apijson.Field
}

func (r *TransactionSourceCardRefundPurchaseDetailsTravelAncillary) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundPurchaseDetailsTravelAncillaryJSON) RawJSON() string {
	return r.raw
}

// Indicates the reason for a credit to the cardholder.
type TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit                                                        TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "no_credit"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther                                                           TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "other"
)

func (r TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther:
		return true
	}
	return false
}

type TransactionSourceCardRefundPurchaseDetailsTravelAncillaryService struct {
	// Category of the ancillary service.
	Category TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory `json:"category" api:"required,nullable"`
	// Sub-category of the ancillary service, free-form.
	SubCategory string                                                               `json:"sub_category" api:"required,nullable"`
	JSON        transactionSourceCardRefundPurchaseDetailsTravelAncillaryServiceJSON `json:"-"`
}

// transactionSourceCardRefundPurchaseDetailsTravelAncillaryServiceJSON contains
// the JSON metadata for the struct
// [TransactionSourceCardRefundPurchaseDetailsTravelAncillaryService]
type transactionSourceCardRefundPurchaseDetailsTravelAncillaryServiceJSON struct {
	Category    apijson.Field
	SubCategory apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardRefundPurchaseDetailsTravelAncillaryService) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundPurchaseDetailsTravelAncillaryServiceJSON) RawJSON() string {
	return r.raw
}

// Category of the ancillary service.
type TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryNone                  TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "none"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBundledService        TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "bundled_service"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee            TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "baggage_fee"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryChangeFee             TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "change_fee"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCargo                 TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "cargo"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset          TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "carbon_offset"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer         TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "frequent_flyer"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGiftCard              TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "gift_card"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport       TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "ground_transport"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "in_flight_entertainment"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryLounge                TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "lounge"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMedical               TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "medical"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage          TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "meal_beverage"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryOther                 TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "other"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee    TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "passenger_assist_fee"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPets                  TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "pets"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategorySeatFees              TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "seat_fees"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStandby               TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "standby"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryServiceFee            TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "service_fee"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStore                 TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "store"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryTravelService         TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "travel_service"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel   TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "unaccompanied_travel"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUpgrades              TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "upgrades"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryWifi                  TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "wifi"
)

func (r TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryNone, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBundledService, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryChangeFee, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCargo, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGiftCard, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryLounge, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMedical, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryOther, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPets, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategorySeatFees, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStandby, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryServiceFee, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStore, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryTravelService, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUpgrades, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryWifi:
		return true
	}
	return false
}

// Indicates the reason for a credit to the cardholder.
type TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorNoCredit                                                        TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "no_credit"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation                                       TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorOther                                                           TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "other"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket                                    TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "partial_refund_of_airline_ticket"
)

func (r TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorNoCredit, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorOther, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket:
		return true
	}
	return false
}

// Indicates whether this ticket is non-refundable.
type TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions                TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator = "no_restrictions"
	TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator = "restricted_non_refundable_ticket"
)

func (r TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions, TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket:
		return true
	}
	return false
}

// Indicates why a ticket was changed.
type TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorNone                   TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator = "none"
	TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator = "change_to_existing_ticket"
	TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorNewTicket              TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator = "new_ticket"
)

func (r TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorNone, TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket, TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorNewTicket:
		return true
	}
	return false
}

type TransactionSourceCardRefundPurchaseDetailsTravelTripLeg struct {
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
	StopOverCode TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode `json:"stop_over_code" api:"required,nullable"`
	JSON         transactionSourceCardRefundPurchaseDetailsTravelTripLegJSON          `json:"-"`
}

// transactionSourceCardRefundPurchaseDetailsTravelTripLegJSON contains the JSON
// metadata for the struct
// [TransactionSourceCardRefundPurchaseDetailsTravelTripLeg]
type transactionSourceCardRefundPurchaseDetailsTravelTripLegJSON struct {
	CarrierCode                apijson.Field
	DestinationCityAirportCode apijson.Field
	FareBasisCode              apijson.Field
	FlightNumber               apijson.Field
	ServiceClass               apijson.Field
	StopOverCode               apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *TransactionSourceCardRefundPurchaseDetailsTravelTripLeg) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundPurchaseDetailsTravelTripLegJSON) RawJSON() string {
	return r.raw
}

// Indicates whether a stopover is allowed on this ticket.
type TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeNone               TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "none"
	TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed    TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_allowed"
	TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_not_allowed"
)

func (r TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeNone, TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed, TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed:
		return true
	}
	return false
}

type TransactionSourceCardRefundSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee's
	// currency.
	Currency TransactionSourceCardRefundSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType TransactionSourceCardRefundSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                   `json:"variable_rate" api:"required,nullable"`
	JSON         transactionSourceCardRefundSchemeFeeJSON `json:"-"`
}

// transactionSourceCardRefundSchemeFeeJSON contains the JSON metadata for the
// struct [TransactionSourceCardRefundSchemeFee]
type transactionSourceCardRefundSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionSourceCardRefundSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRefundSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee's
// currency.
type TransactionSourceCardRefundSchemeFeesCurrency string

const (
	TransactionSourceCardRefundSchemeFeesCurrencyUsd TransactionSourceCardRefundSchemeFeesCurrency = "USD"
)

func (r TransactionSourceCardRefundSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type TransactionSourceCardRefundSchemeFeesFeeType string

const (
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  TransactionSourceCardRefundSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   TransactionSourceCardRefundSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_address_verification_service"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAdvancedAuthorization                         TransactionSourceCardRefundSchemeFeesFeeType = "visa_advanced_authorization"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaMessageTransmission                           TransactionSourceCardRefundSchemeFeesFeeType = "visa_message_transmission"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationDomestic                   TransactionSourceCardRefundSchemeFeesFeeType = "visa_account_verification_domestic"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationInternational              TransactionSourceCardRefundSchemeFeesFeeType = "visa_account_verification_international"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationCanada                     TransactionSourceCardRefundSchemeFeesFeeType = "visa_account_verification_canada"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        TransactionSourceCardRefundSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    TransactionSourceCardRefundSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    TransactionSourceCardRefundSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   TransactionSourceCardRefundSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       TransactionSourceCardRefundSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchaseDomestic                              TransactionSourceCardRefundSchemeFeesFeeType = "visa_purchase_domestic"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchaseInternational                         TransactionSourceCardRefundSchemeFeesFeeType = "visa_purchase_international"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaCreditPurchaseToken                           TransactionSourceCardRefundSchemeFeesFeeType = "visa_credit_purchase_token"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaDebitPurchaseToken                            TransactionSourceCardRefundSchemeFeesFeeType = "visa_debit_purchase_token"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaClearingTransmission                          TransactionSourceCardRefundSchemeFeesFeeType = "visa_clearing_transmission"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaDirectAuthorization                           TransactionSourceCardRefundSchemeFeesFeeType = "visa_direct_authorization"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaDirectTransactionDomestic                     TransactionSourceCardRefundSchemeFeesFeeType = "visa_direct_transaction_domestic"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaServiceCommercialCredit                       TransactionSourceCardRefundSchemeFeesFeeType = "visa_service_commercial_credit"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            TransactionSourceCardRefundSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            TransactionSourceCardRefundSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           TransactionSourceCardRefundSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     TransactionSourceCardRefundSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                TransactionSourceCardRefundSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        TransactionSourceCardRefundSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	TransactionSourceCardRefundSchemeFeesFeeTypePulseSwitchFee                                    TransactionSourceCardRefundSchemeFeesFeeType = "pulse_switch_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypePulseSwitchFeeCredit                              TransactionSourceCardRefundSchemeFeesFeeType = "pulse_switch_fee_credit"
	TransactionSourceCardRefundSchemeFeesFeeTypePulseTokenizationFee                              TransactionSourceCardRefundSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r TransactionSourceCardRefundSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, TransactionSourceCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAdvancedAuthorization, TransactionSourceCardRefundSchemeFeesFeeTypeVisaMessageTransmission, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationDomestic, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationInternational, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationCanada, TransactionSourceCardRefundSchemeFeesFeeTypeVisaCorporateAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchaseDomestic, TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchaseInternational, TransactionSourceCardRefundSchemeFeesFeeTypeVisaCreditPurchaseToken, TransactionSourceCardRefundSchemeFeesFeeTypeVisaDebitPurchaseToken, TransactionSourceCardRefundSchemeFeesFeeTypeVisaClearingTransmission, TransactionSourceCardRefundSchemeFeesFeeTypeVisaDirectAuthorization, TransactionSourceCardRefundSchemeFeesFeeTypeVisaDirectTransactionDomestic, TransactionSourceCardRefundSchemeFeesFeeTypeVisaServiceCommercialCredit, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, TransactionSourceCardRefundSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, TransactionSourceCardRefundSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAtmCashDepositDomestic, TransactionSourceCardRefundSchemeFeesFeeTypePulseSwitchFee, TransactionSourceCardRefundSchemeFeesFeeTypePulseSwitchFeeCredit, TransactionSourceCardRefundSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `card_refund`.
type TransactionSourceCardRefundType string

const (
	TransactionSourceCardRefundTypeCardRefund TransactionSourceCardRefundType = "card_refund"
)

func (r TransactionSourceCardRefundType) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundTypeCardRefund:
		return true
	}
	return false
}

// A Card Revenue Payment object. This field will be present in the JSON response
// if and only if `category` is equal to `card_revenue_payment`. Card Revenue
// Payments reflect earnings from fees on card transactions.
type TransactionSourceCardRevenuePayment struct {
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
	// currency.
	Currency TransactionSourceCardRevenuePaymentCurrency `json:"currency" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the end of the
	// period this payment covers. The period runs up to, but not including, this time,
	// which is midnight UTC on the first of the following month.
	PeriodEnd time.Time `json:"period_end" api:"required" format:"date-time"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the start of the
	// period this payment covers. Periods are calendar months in UTC, so this is
	// midnight UTC on the first of the month.
	PeriodStart time.Time `json:"period_start" api:"required" format:"date-time"`
	// The account the card belonged to.
	TransactedOnAccountID string                                  `json:"transacted_on_account_id" api:"required,nullable"`
	ExtraFields           map[string]interface{}                  `json:"-" api:"extrafields"`
	JSON                  transactionSourceCardRevenuePaymentJSON `json:"-"`
}

// transactionSourceCardRevenuePaymentJSON contains the JSON metadata for the
// struct [TransactionSourceCardRevenuePayment]
type transactionSourceCardRevenuePaymentJSON struct {
	Amount                apijson.Field
	Currency              apijson.Field
	PeriodEnd             apijson.Field
	PeriodStart           apijson.Field
	TransactedOnAccountID apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *TransactionSourceCardRevenuePayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardRevenuePaymentJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceCardRevenuePaymentCurrency string

const (
	TransactionSourceCardRevenuePaymentCurrencyUsd TransactionSourceCardRevenuePaymentCurrency = "USD"
)

func (r TransactionSourceCardRevenuePaymentCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardRevenuePaymentCurrencyUsd:
		return true
	}
	return false
}

// A Card Settlement object. This field will be present in the JSON response if and
// only if `category` is equal to `card_settlement`. Card Settlements are card
// transactions that have cleared and settled. While a settlement is usually
// preceded by an authorization, an acquirer can also directly clear a transaction
// without first authorizing it.
type TransactionSourceCardSettlement struct {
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
	Cashback TransactionSourceCardSettlementCashback `json:"cashback" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's settlement currency.
	Currency TransactionSourceCardSettlementCurrency `json:"currency" api:"required"`
	// Interchange assessed as a part of this transaction.
	Interchange TransactionSourceCardSettlementInterchange `json:"interchange" api:"required,nullable"`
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
	Network TransactionSourceCardSettlementNetwork `json:"network" api:"required"`
	// Network-specific identifiers for this settlement.
	NetworkIdentifiers TransactionSourceCardSettlementNetworkIdentifiers `json:"network_identifiers" api:"required"`
	// The identifier of the Pending Transaction associated with this Transaction.
	PendingTransactionID string `json:"pending_transaction_id" api:"required,nullable"`
	// The amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency" api:"required"`
	// Additional details about the card purchase, such as tax and industry-specific
	// fields.
	PurchaseDetails TransactionSourceCardSettlementPurchaseDetails `json:"purchase_details" api:"required,nullable"`
	// The scheme fees associated with this card settlement.
	SchemeFees []TransactionSourceCardSettlementSchemeFee `json:"scheme_fees" api:"required"`
	// Surcharge amount details, if applicable. The amount is positive if the surcharge
	// is added to the overall transaction amount (surcharge), and negative if the
	// surcharge is deducted from the overall transaction amount (discount).
	Surcharge TransactionSourceCardSettlementSurcharge `json:"surcharge" api:"required,nullable"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id" api:"required"`
	// A constant representing the object's type. For this resource it will always be
	// `card_settlement`.
	Type        TransactionSourceCardSettlementType `json:"type" api:"required"`
	ExtraFields map[string]interface{}              `json:"-" api:"extrafields"`
	JSON        transactionSourceCardSettlementJSON `json:"-"`
}

// transactionSourceCardSettlementJSON contains the JSON metadata for the struct
// [TransactionSourceCardSettlement]
type transactionSourceCardSettlementJSON struct {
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

func (r *TransactionSourceCardSettlement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementJSON) RawJSON() string {
	return r.raw
}

// Cashback earned on this transaction, if eligible. Cashback is paid out in
// aggregate, monthly.
type TransactionSourceCardSettlementCashback struct {
	// The cashback amount given as a string containing a decimal number. The amount is
	// a positive number if it will be credited to you (e.g., settlements) and a
	// negative number if it will be debited (e.g., refunds).
	Amount string `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
	Currency TransactionSourceCardSettlementCashbackCurrency `json:"currency" api:"required"`
	JSON     transactionSourceCardSettlementCashbackJSON     `json:"-"`
}

// transactionSourceCardSettlementCashbackJSON contains the JSON metadata for the
// struct [TransactionSourceCardSettlementCashback]
type transactionSourceCardSettlementCashbackJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementCashback) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementCashbackJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
type TransactionSourceCardSettlementCashbackCurrency string

const (
	TransactionSourceCardSettlementCashbackCurrencyUsd TransactionSourceCardSettlementCashbackCurrency = "USD"
)

func (r TransactionSourceCardSettlementCashbackCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementCashbackCurrencyUsd:
		return true
	}
	return false
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's settlement currency.
type TransactionSourceCardSettlementCurrency string

const (
	TransactionSourceCardSettlementCurrencyUsd TransactionSourceCardSettlementCurrency = "USD"
)

func (r TransactionSourceCardSettlementCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementCurrencyUsd:
		return true
	}
	return false
}

// Interchange assessed as a part of this transaction.
type TransactionSourceCardSettlementInterchange struct {
	// An adjustment the card network made to the interchange after this transaction
	// cleared, if any.
	Adjustment TransactionSourceCardSettlementInterchangeAdjustment `json:"adjustment" api:"required,nullable"`
	// The interchange amount given as a string containing a decimal number in major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase (e.g., settlements) and a negative number if it is debited
	// (e.g., refunds).
	Amount string `json:"amount" api:"required"`
	// The card network specific interchange code.
	Code string `json:"code" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
	// reimbursement.
	Currency TransactionSourceCardSettlementInterchangeCurrency `json:"currency" api:"required"`
	JSON     transactionSourceCardSettlementInterchangeJSON     `json:"-"`
}

// transactionSourceCardSettlementInterchangeJSON contains the JSON metadata for
// the struct [TransactionSourceCardSettlementInterchange]
type transactionSourceCardSettlementInterchangeJSON struct {
	Adjustment  apijson.Field
	Amount      apijson.Field
	Code        apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementInterchange) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementInterchangeJSON) RawJSON() string {
	return r.raw
}

// An adjustment the card network made to the interchange after this transaction
// cleared, if any.
type TransactionSourceCardSettlementInterchangeAdjustment struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the interchange was adjusted.
	AdjustedAt time.Time `json:"adjusted_at" api:"required" format:"date-time"`
	// The adjustment amount given as a string containing a decimal number in major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase and a negative number if it is debited.
	Amount string `json:"amount" api:"required"`
	// The card network specific interchange code that applies after the adjustment.
	Code string                                                   `json:"code" api:"required"`
	JSON transactionSourceCardSettlementInterchangeAdjustmentJSON `json:"-"`
}

// transactionSourceCardSettlementInterchangeAdjustmentJSON contains the JSON
// metadata for the struct [TransactionSourceCardSettlementInterchangeAdjustment]
type transactionSourceCardSettlementInterchangeAdjustmentJSON struct {
	AdjustedAt  apijson.Field
	Amount      apijson.Field
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementInterchangeAdjustment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementInterchangeAdjustmentJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
// reimbursement.
type TransactionSourceCardSettlementInterchangeCurrency string

const (
	TransactionSourceCardSettlementInterchangeCurrencyUsd TransactionSourceCardSettlementInterchangeCurrency = "USD"
)

func (r TransactionSourceCardSettlementInterchangeCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementInterchangeCurrencyUsd:
		return true
	}
	return false
}

// The card network on which this transaction was processed.
type TransactionSourceCardSettlementNetwork string

const (
	TransactionSourceCardSettlementNetworkVisa  TransactionSourceCardSettlementNetwork = "visa"
	TransactionSourceCardSettlementNetworkPulse TransactionSourceCardSettlementNetwork = "pulse"
)

func (r TransactionSourceCardSettlementNetwork) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementNetworkVisa, TransactionSourceCardSettlementNetworkPulse:
		return true
	}
	return false
}

// Network-specific identifiers for this settlement.
type TransactionSourceCardSettlementNetworkIdentifiers struct {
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
	TransactionID string                                                `json:"transaction_id" api:"required,nullable"`
	JSON          transactionSourceCardSettlementNetworkIdentifiersJSON `json:"-"`
}

// transactionSourceCardSettlementNetworkIdentifiersJSON contains the JSON metadata
// for the struct [TransactionSourceCardSettlementNetworkIdentifiers]
type transactionSourceCardSettlementNetworkIdentifiersJSON struct {
	AcquirerBusinessID                  apijson.Field
	AcquirerReferenceNumber             apijson.Field
	AuthorizationIdentificationResponse apijson.Field
	TransactionID                       apijson.Field
	raw                                 string
	ExtraFields                         map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementNetworkIdentifiers) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementNetworkIdentifiersJSON) RawJSON() string {
	return r.raw
}

// Additional details about the card purchase, such as tax and industry-specific
// fields.
type TransactionSourceCardSettlementPurchaseDetails struct {
	// Fields specific to car rentals.
	CarRental TransactionSourceCardSettlementPurchaseDetailsCarRental `json:"car_rental" api:"required,nullable"`
	// An identifier from the merchant for the customer or consumer.
	CustomerReferenceIdentifier string `json:"customer_reference_identifier" api:"required,nullable"`
	// Fields specific to fleet purchases.
	Fleet TransactionSourceCardSettlementPurchaseDetailsFleet `json:"fleet" api:"required,nullable"`
	// The state or provincial tax amount in minor units.
	LocalTaxAmount int64 `json:"local_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local tax
	// assessed.
	LocalTaxCurrency string `json:"local_tax_currency" api:"required,nullable"`
	// Fields specific to lodging.
	Lodging TransactionSourceCardSettlementPurchaseDetailsLodging `json:"lodging" api:"required,nullable"`
	// The national tax amount in minor units.
	NationalTaxAmount int64 `json:"national_tax_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the national tax
	// assessed.
	NationalTaxCurrency string `json:"national_tax_currency" api:"required,nullable"`
	// An identifier from the merchant for the purchase to the issuer and cardholder.
	PurchaseIdentifier string `json:"purchase_identifier" api:"required,nullable"`
	// The format of the purchase identifier.
	PurchaseIdentifierFormat TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat `json:"purchase_identifier_format" api:"required,nullable"`
	// Fields specific to travel.
	Travel TransactionSourceCardSettlementPurchaseDetailsTravel `json:"travel" api:"required,nullable"`
	JSON   transactionSourceCardSettlementPurchaseDetailsJSON   `json:"-"`
}

// transactionSourceCardSettlementPurchaseDetailsJSON contains the JSON metadata
// for the struct [TransactionSourceCardSettlementPurchaseDetails]
type transactionSourceCardSettlementPurchaseDetailsJSON struct {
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

func (r *TransactionSourceCardSettlementPurchaseDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementPurchaseDetailsJSON) RawJSON() string {
	return r.raw
}

// Fields specific to car rentals.
type TransactionSourceCardSettlementPurchaseDetailsCarRental struct {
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
	ExtraCharges TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges `json:"extra_charges" api:"required,nullable"`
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
	NoShowIndicator TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator `json:"no_show_indicator" api:"required,nullable"`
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
	WeeklyRentalRateCurrency string                                                      `json:"weekly_rental_rate_currency" api:"required,nullable"`
	JSON                     transactionSourceCardSettlementPurchaseDetailsCarRentalJSON `json:"-"`
}

// transactionSourceCardSettlementPurchaseDetailsCarRentalJSON contains the JSON
// metadata for the struct
// [TransactionSourceCardSettlementPurchaseDetailsCarRental]
type transactionSourceCardSettlementPurchaseDetailsCarRentalJSON struct {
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

func (r *TransactionSourceCardSettlementPurchaseDetailsCarRental) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementPurchaseDetailsCarRentalJSON) RawJSON() string {
	return r.raw
}

// Additional charges (gas, late fee, etc.) being billed.
type TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges string

const (
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesNoExtraCharge    TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "no_extra_charge"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesGas              TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "gas"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesExtraMileage     TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "extra_mileage"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesLateReturn       TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "late_return"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesOneWayServiceFee TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "one_way_service_fee"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesParkingViolation TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "parking_violation"
)

func (r TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesNoExtraCharge, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesGas, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesExtraMileage, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesLateReturn, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesOneWayServiceFee, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesParkingViolation:
		return true
	}
	return false
}

// An indicator that the cardholder is being billed for a reserved vehicle that was
// not actually rented (that is, a "no-show" charge).
type TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNotApplicable               TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator = "not_applicable"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator = "no_show_for_specialized_vehicle"
)

func (r TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNotApplicable, TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle:
		return true
	}
	return false
}

// Fields specific to fleet purchases.
type TransactionSourceCardSettlementPurchaseDetailsFleet struct {
	// The fleet employee number.
	EmployeeNumber string `json:"employee_number" api:"required,nullable"`
	// The quantity of fuel purchased, given as a string containing a decimal number in
	// the indicated unit of measure.
	FuelQuantity string `json:"fuel_quantity" api:"required,nullable"`
	// The type of fuel purchased.
	FuelType TransactionSourceCardSettlementPurchaseDetailsFleetFuelType `json:"fuel_type" api:"required,nullable"`
	// The cost per unit of fuel in minor units.
	FuelUnitCostAmount int64 `json:"fuel_unit_cost_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel unit
	// cost.
	FuelUnitCostCurrency string `json:"fuel_unit_cost_currency" api:"required,nullable"`
	// The unit of measure for the fuel quantity.
	FuelUnitOfMeasure TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure `json:"fuel_unit_of_measure" api:"required,nullable"`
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
	NonFuelProductCodes []TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode `json:"non_fuel_product_codes" api:"required,nullable"`
	// The odometer reading reported by the merchant.
	OdometerReading int64 `json:"odometer_reading" api:"required,nullable"`
	// The type of fleet purchase.
	PurchaseType TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseType `json:"purchase_type" api:"required,nullable"`
	// The type of service provided.
	ServiceType TransactionSourceCardSettlementPurchaseDetailsFleetServiceType `json:"service_type" api:"required,nullable"`
	// The fleet trailer number.
	TrailerNumber string                                                  `json:"trailer_number" api:"required,nullable"`
	JSON          transactionSourceCardSettlementPurchaseDetailsFleetJSON `json:"-"`
}

// transactionSourceCardSettlementPurchaseDetailsFleetJSON contains the JSON
// metadata for the struct [TransactionSourceCardSettlementPurchaseDetailsFleet]
type transactionSourceCardSettlementPurchaseDetailsFleetJSON struct {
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

func (r *TransactionSourceCardSettlementPurchaseDetailsFleet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementPurchaseDetailsFleetJSON) RawJSON() string {
	return r.raw
}

// The type of fuel purchased.
type TransactionSourceCardSettlementPurchaseDetailsFleetFuelType string

const (
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegular                                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "regular"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus                                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper                                    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2                                        TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_2"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2                                   TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_2"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol5BlendNonUs                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "regular_ethanol_5_blend_non_us"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol5BlendNonUs                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_5_blend_non_us"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol5BlendNonUs                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_5_blend_non_us"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeEthanol7_7Blend                                   TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "ethanol_7_7_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs                      TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_2_ethanol_5_blend_non_us"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolineRegular                              TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "green_gasoline_regular"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolineMidOrPlus                            TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "green_gasoline_mid_or_plus"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolinePremiumOrSuper                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "green_gasoline_premium_or_super"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularDiesel2                                    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "regular_diesel_2"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumDiesel2                                    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_diesel_2"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularDiesel1                                    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "regular_diesel_1"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeCompressedNaturalGas                              TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "compressed_natural_gas"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeLiquidPropaneGas                                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "liquid_propane_gas"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeLiquidNaturalGas                                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "liquid_natural_gas"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeE85                                               TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "e85"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularReformulated                               TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "regular_reformulated"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusReformulated                             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_reformulated"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperReformulated                        TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_reformulated"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Reformulated                            TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_2_reformulated"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Reformulated                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_2_reformulated"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDieselOffRoad1_2NonTaxable                        TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "diesel_off_road_1_2_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDieselOffRoadNonTaxable                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "diesel_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlendOffRoadNonTaxable                   TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRacingFuel                                        TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "racing_fuel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol10Blend                          TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_2_ethanol_10_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol10Blend                     TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_2_ethanol_10_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol2_15Blend                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_2_15_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol2_15Blend                    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_2_15_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_2_ethanol_5_blend_non_us"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol10Blend                             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "regular_ethanol_10_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol10Blend                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_10_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol10Blend                      TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_10_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB2DieselBlend2Biodiesel                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b2_diesel_blend_2_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB5DieselBlend5Biodiesel                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b5_diesel_blend_5_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB10DieselBlend10Biodiesel                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b10_diesel_blend_10_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB11DieselBlend11Biodiesel                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b11_diesel_blend_11_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB15DieselBlend15Biodiesel                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b15_diesel_blend_15_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB20DieselBlend20Biodiesel                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b20_diesel_blend_20_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB100DieselBlend100Biodiesel                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b100_diesel_blend_100_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB1DieselBlend1Biodiesel                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b1_diesel_blend_1_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAdditizedDiesel2                                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "additized_diesel_2"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAdditizedDiesel3                                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "additized_diesel_3"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB7DieselBlend7BiodieselNonUs                      TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b7_diesel_blend_7_biodiesel_non_us"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs               TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b7_premium_diesel_blend_7_biodiesel_non_us"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreater                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_r95_or_greater"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20                     TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_biodiesel_6_to_20"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDieselExhaustFluidPump                            TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "diesel_exhaust_fluid_pump"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumDiesel1                                    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_diesel_1"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol15Blend                             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "regular_ethanol_15_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol15Blend                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "mid_or_plus_ethanol_15_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol15Blend                      TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_or_super_ethanol_15_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumDieselBlendLessThan20Biodiesel             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_diesel_blend_less_than_20_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel               TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "premium_diesel_blend_20_or_more_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB75DieselBlend75Biodiesel                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b75_diesel_blend_75_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB99DieselBlend99Biodiesel                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "b99_diesel_blend_99_biodiesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeReservedForPreauthorizationUseOnly                TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "reserved_for_preauthorization_use_only"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeUndefinedFuelReservedForProprietaryUse            TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "undefined_fuel_reserved_for_proprietary_use"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousFuel                                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "miscellaneous_fuel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeJetFuel                                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "jet_fuel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelRegular                               TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_regular"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelPremium                               TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_premium"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelJp8                                   TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_jp8"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuel4                                     TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_4"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuel5                                     TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "aviation_fuel_5"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiojetDiesel                                      TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biojet_diesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationBiofuelGasoline                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "aviation_biofuel_gasoline"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "undefined_aviation_fuel_reserved_for_proprietary_use"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousAviationFuel                         TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "miscellaneous_aviation_fuel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel1                                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_1"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel2                                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_2"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel3                                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_3"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel4                                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_4"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel5                                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "marine_fuel_5"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineOther                                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "marine_other"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineDiesel                                      TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "marine_diesel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousMarineFuel                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "miscellaneous_marine_fuel"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeKeroseneLowSulfur                                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "kerosene_low_sulfur"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeWhiteGas                                          TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "white_gas"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeHeatingOil                                        TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "heating_oil"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOtherFuelNonTaxable                               TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "other_fuel_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfur                            TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "kerosene_ultra_low_sulfur"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeKeroseneLowSulfurNonTaxable                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "kerosene_low_sulfur_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfurNonTaxable                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "kerosene_ultra_low_sulfur_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel1_110Volt             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_1_110_volt"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel2_240Volt             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_2_240_volt"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel3_480Volt             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_3_480_volt"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend2OffRoadNonTaxable                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_2_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend5OffRoadNonTaxable                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_5_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend10OffRoadNonTaxable                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_10_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend11OffRoadNonTaxable                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_11_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend15OffRoadNonTaxable                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_15_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend20OffRoadNonTaxable                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_20_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDiesel1OffRoadNonTaxable                          TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "diesel_1_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDiesel2OffRoadNonTaxable                          TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "diesel_2_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDiesel1PremiumOffRoadNonTaxable                   TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "diesel_1_premium_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDiesel2PremiumOffRoadNonTaxable                   TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "diesel_2_premium_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAdditiveDosage                                    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "additive_dosage"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeEthanolBlendsE16ToE84                             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "ethanol_blends_e16_to_e84"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeLowOctaneUnleaded                                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "low_octane_unleaded"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBlendedDiesel1And2                                TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "blended_diesel_1_and_2"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadRegularNonTaxable                          TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "off_road_regular_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadMidOrPlusNonTaxable                        TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "off_road_mid_or_plus_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuperNonTaxable                   TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "off_road_premium_or_super_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadMidOrPlus2NonTaxable                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "off_road_mid_or_plus_2_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "off_road_premium_or_super_2_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRecreationalFuel90Octane                          TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "recreational_fuel_90_octane"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeHydrogenH35                                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "hydrogen_h35"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeHydrogenH70                                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "hydrogen_h70"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable      TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_r95_or_greater_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend1OffRoadNonTaxable                  TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_1_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend75OffRoadNonTaxable                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_75_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend99OffRoadNonTaxable                 TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_99_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend100OffRoadNonTaxable                TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "biodiesel_blend_100_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable    TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_biodiesel_6_to_20_off_road_non_taxable"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "renewable_diesel_r25_hydrotreated_vegetable_oil_25_blend"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel4_800Volt             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_4_800_volt"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel5Megawatt             TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "electric_vehicle_charging_level_5_megawatt"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeHydrotreatedVegetableOil100                       TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "hydrotreated_vegetable_oil_100"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBioCompressedNaturalGas                           TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "bio_compressed_natural_gas"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousOtherFuel                            TransactionSourceCardSettlementPurchaseDetailsFleetFuelType = "miscellaneous_other_fuel"
)

func (r TransactionSourceCardSettlementPurchaseDetailsFleetFuelType) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegular, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol5BlendNonUs, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol5BlendNonUs, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol5BlendNonUs, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeEthanol7_7Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol5BlendNonUs, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolineRegular, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolineMidOrPlus, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeGreenGasolinePremiumOrSuper, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularDiesel2, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumDiesel2, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularDiesel1, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeCompressedNaturalGas, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeLiquidPropaneGas, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeLiquidNaturalGas, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeE85, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularReformulated, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusReformulated, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperReformulated, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Reformulated, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Reformulated, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDieselOffRoad1_2NonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDieselOffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlendOffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRacingFuel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlus2Ethanol10Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol10Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol2_15Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol2_15Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuper2Ethanol5BlendNonUs, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol10Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol10Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol10Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB2DieselBlend2Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB5DieselBlend5Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB10DieselBlend10Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB11DieselBlend11Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB15DieselBlend15Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB20DieselBlend20Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB100DieselBlend100Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB1DieselBlend1Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAdditizedDiesel2, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAdditizedDiesel3, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB7DieselBlend7BiodieselNonUs, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB7PremiumDieselBlend7BiodieselNonUs, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreater, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDieselExhaustFluidPump, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumDiesel1, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRegularEthanol15Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMidOrPlusEthanol15Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumOrSuperEthanol15Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumDieselBlendLessThan20Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypePremiumDieselBlend20OrMoreBiodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB75DieselBlend75Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeB99DieselBlend99Biodiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeReservedForPreauthorizationUseOnly, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeUndefinedFuelReservedForProprietaryUse, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousFuel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeJetFuel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelRegular, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelPremium, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuelJp8, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuel4, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationFuel5, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiojetDiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAviationBiofuelGasoline, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeUndefinedAviationFuelReservedForProprietaryUse, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousAviationFuel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel1, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel2, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel3, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel4, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineFuel5, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineOther, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMarineDiesel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousMarineFuel, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeKeroseneLowSulfur, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeWhiteGas, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeHeatingOil, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOtherFuelNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfur, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeKeroseneLowSulfurNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeKeroseneUltraLowSulfurNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel1_110Volt, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel2_240Volt, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel3_480Volt, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend2OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend5OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend10OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend11OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend15OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend20OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDiesel1OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDiesel2OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDiesel1PremiumOffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeDiesel2PremiumOffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeAdditiveDosage, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeEthanolBlendsE16ToE84, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeLowOctaneUnleaded, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBlendedDiesel1And2, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadRegularNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadMidOrPlusNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuperNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadMidOrPlus2NonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeOffRoadPremiumOrSuper2NonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRecreationalFuel90Octane, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeHydrogenH35, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeHydrogenH70, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR95OrGreaterOffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend1OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend75OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend99OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBiodieselBlend100OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselBiodiesel6To20OffRoadNonTaxable, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeRenewableDieselR25HydrotreatedVegetableOil25Blend, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel4_800Volt, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeElectricVehicleChargingLevel5Megawatt, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeHydrotreatedVegetableOil100, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeBioCompressedNaturalGas, TransactionSourceCardSettlementPurchaseDetailsFleetFuelTypeMiscellaneousOtherFuel:
		return true
	}
	return false
}

// The unit of measure for the fuel quantity.
type TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure string

const (
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureLiter           TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "liter"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureUsGallon        TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "us_gallon"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureImperialGallon  TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "imperial_gallon"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureKilogram        TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "kilogram"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasurePound           TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "pound"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureChargingMinutes TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "charging_minutes"
	TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureKilowattHour    TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure = "kilowatt_hour"
)

func (r TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasure) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureLiter, TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureUsGallon, TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureImperialGallon, TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureKilogram, TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasurePound, TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureChargingMinutes, TransactionSourceCardSettlementPurchaseDetailsFleetFuelUnitOfMeasureKilowattHour:
		return true
	}
	return false
}

type TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode string

const (
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMotorOil                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "motor_oil"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOilChange                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "oil_change"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeEngineService                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "engine_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTransmissionService                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "transmission_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBrakeService                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "brake_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRepairs                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "repairs"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTiresBatteriesAndAccessories                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tires_batteries_and_accessories"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTires                                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tires"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBatteries                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "batteries"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleAccessories                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_accessories"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleGlass                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_glass"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCarWash                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "car_wash"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeIcing                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "de_icing"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "auxiliary_power_unit_or_aircraft_jump_seat"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeHangarFee                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "hangar_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLandingFee                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "landing_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRampFees                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "ramp_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCallOutFee                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "call_out_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftRental                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_rental"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeInstructionFee                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "instruction_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationProductsServices                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_aviation_products_services"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlightPlanningFees                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "flight_planning_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWeatherFees                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "weather_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCharterFee                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "charter_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftGroundHauling                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_ground_hauling"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCommunicationFee                                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "communication_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftCleaning                                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_cleaning"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCargoHandling                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cargo_handling"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftAccessories                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_accessories"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAvionics                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "avionics"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftMaintenance                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_maintenance"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftFuelAdditive                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_fuel_additive"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCatering                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "catering"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralHealthBeautyCare                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_health_beauty_care"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralGrocery                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_grocery"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSoda                                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "soda"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBeerAlcoholic                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "beer_alcoholic"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDairy                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_dairy"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneous                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSalesTax                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "sales_tax"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeStorage                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "storage"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftGroundPowerUnit                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_ground_power_unit"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftLabor                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_labor"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftWorkOrder                                              TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_work_order"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftService                                                TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTransportation                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "transportation"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlightPlansWeatherBrief                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "flight_plans_weather_brief"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePilotSupplies                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "pilot_supplies"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftParkingFees                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_parking_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftTieDownFees                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_tie_down_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftSanitationFees                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_sanitation_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftParts                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aircraft_parts"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOxygen                                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "oxygen"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeFuel                                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "de_fuel"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeReService                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "re_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeStaticDissipaterAdditive                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "static_dissipater_additive"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCorrosionInhibitor                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "corrosion_inhibitor"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirportFees                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "airport_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOvertimeFees                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "overtime_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeItBladder                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "it_bladder"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroundEquipmentServiceFees                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "ground_equipment_service_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSecureFees                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "secure_fees"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlowFee                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "flow_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralAutomotiveMerchandise                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_automotive_merchandise"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOilFilter                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "oil_filter"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWorkOrder                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "work_order"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAntiFreeze                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "anti_freeze"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWasherFluid                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "washer_fluid"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBrakeFluid                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "brake_fluid"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFederalExciseTaxTires                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "federal_excise_tax_tires"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRotation                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tire_rotation"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLube                                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lube"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeInspection                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "inspection"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLabor                                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "labor"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTowing                                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "towing"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRoadService                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "road_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleParts                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_parts"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePreventativeMaintenance                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "preventative_maintenance"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirConditioningService                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "air_conditioning_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeExhaustService                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "exhaust_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBodyWork                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "body_work"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSyntheticOil                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "synthetic_oil"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLamps                                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lamps"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWipers                                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "wipers"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeHoses                                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "hoses"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tire_related_wheel_balance_valve_stem"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeServicePackage                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "service_package"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleParking                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_parking"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTruckTankCleaning                                              TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "truck_tank_cleaning"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherLubricants                                                TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "other_lubricants"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_fuel_additives_treatment_injected"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleRental                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_rental"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirFilter                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "air_filter"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehiclePreparation                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "vehicle_preparation"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFuelSystem                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "fuel_system"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousVehicleProductsServices                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_vehicle_products_services"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDispensedBeverage                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_dispensed_beverage"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeHotDispensedBeverages                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "hot_dispensed_beverages"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeColdDispensedBeverages                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cold_dispensed_beverages"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFrozenDispensedBeverages                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "frozen_dispensed_beverages"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherDispensedBeverages                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "other_dispensed_beverages"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralSnacks                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_snacks"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSaltySnacks                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "salty_snacks"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAlternativeSnacks                                              TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "alternative_snacks"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSweetSnacksPackaged                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "sweet_snacks_packaged"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralCandy                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_candy"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFluidMilkProducts                                              TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "fluid_milk_products"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedIceCreamNovelties                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_ice_cream_novelties"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherDairy                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "other_dairy"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesEdible                                                TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "groceries_edible"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesNonEdible                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "groceries_non_edible"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesPerishable                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "groceries_perishable"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBreadPackaged                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "bread_packaged"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFrozenFoods                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "frozen_foods"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralAlcohol                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_alcohol"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBeerNonAlcoholic                                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "beer_non_alcoholic"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWine                                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "wine"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLiquor                                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "liquor"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDeli                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_deli"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedSandwichesDeliProducts                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_sandwiches_deli_products"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePreparedFoods                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "prepared_foods"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeliItems                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "deli_items"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralFoodservice                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_foodservice"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralLottery                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_lottery"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryInstant                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_instant"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryOnline                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_online"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryOther                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_other"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralMoneyOrder                                              TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_money_order"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderVendorPayment                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_vendor_payment"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderPayrollCheck                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_payroll_check"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderGiftCertificate                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_gift_certificate"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRefundCheck                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_refund_check"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderOfficialCheck                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_official_check"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRebateCheck                                          TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_rebate_check"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderDividendCheck                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_dividend_check"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderUtilityCheck                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "money_order_utility_check"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralStoreService                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_store_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeHomeDelivery                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "home_delivery"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePrepaidCardsPurchase                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "prepaid_cards_purchase"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePrepaidCardsActivationRecharge                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "prepaid_cards_activation_recharge"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMembershipLoyalty                                              TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "membership_loyalty"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPublications                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_publications"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePinActivatePrepaidCard                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "pin_activate_prepaid_card"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePinReturnPrepaidCard                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "pin_return_prepaid_card"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeEnableDeviceHandsetUnlock                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "enable_device_handset_unlock"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDisableDeviceHandsetLock                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "disable_device_handset_lock"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardActivate                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "third_party_prepaid_card_activate"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardReload                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "third_party_prepaid_card_reload"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardActivate                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "financial_prepaid_card_activate"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardReload                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "financial_prepaid_card_reload"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardActivate                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "proprietary_prepaid_card_activate"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardReload                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "proprietary_prepaid_card_reload"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeActivate                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_purpose_activate"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeReload                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_purpose_reload"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRealTimeRecharge                                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "real_time_recharge"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWirelessRealTimeRecharge                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "wireless_real_time_recharge"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSinglePayeeBillPay                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "single_payee_bill_pay"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMultiplePayeeBillPay                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "multiple_payee_bill_pay"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedDieselExhaustFluid                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_diesel_exhaust_fluid"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedB99                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_b99"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedB100                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_b100"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedAdditive                                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_additive"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedKerosene                                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_kerosene"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedPropane                                                TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_propane"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousPackagedFuels                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_packaged_fuels"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineService                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "marine_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineLabor                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "marine_labor"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineWorkOrder                                                TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "marine_work_order"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLaunchFee                                                      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "launch_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSlipRental                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "slip_rental"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousMarineProductsServices                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_marine_products_services"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeScales                                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "scales"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeShower                                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "shower"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRepair                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tire_repair"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLodging                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lodging"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWashOut                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "wash_out"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTrailerWash                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "trailer_wash"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRecreationalVehicleDumpFee                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "recreational_vehicle_dump_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeElectricVehicleChargingFee                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "electric_vehicle_charging_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeElectricVehicleBatteryExchanges                                TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "electric_vehicle_battery_exchanges"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTollPayments                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "toll_payments"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSelfServiceCarWash                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "self_service_car_wash"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCarCareDetailing                                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "car_care_detailing"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCannabidiol                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cannabidiol"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDiscount                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "discount"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCoupon                                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "coupon"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutInstant                                           TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_instant"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOnline                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_online"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOther                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "lottery_pay_out_other"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSplitTender                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "split_tender"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTaxDiscountForgiven                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tax_discount_forgiven"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLocalDiscount                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "local_discount"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "point_of_sale_loyalty_reserved_discount"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBottleDepositRefund                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "bottle_deposit_refund"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousNegativeAdministrative                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_negative_administrative"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTax                                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tax"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCashBack                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cash_back"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCashBackFee                                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cash_back_fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFee                                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "fee"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationTax                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_aviation_tax"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "canadian_goods_and_services_tax_or_harmonized_sales_tax_or_value_added_tax"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax      TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "canadian_provincial_sales_tax_or_quebec_sales_tax_or_value_added_tax"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSwtRateCanadian                                                TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "swt_rate_canadian"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeJetFederalExciseTax                                            TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "jet_federal_excise_tax"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAviationGasolineFederalExciseTax                               TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "aviation_gasoline_federal_excise_tax"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCharity                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "charity"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGratuity                                                       TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "gratuity"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBottleDeposit                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "bottle_deposit"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAdministrative                                    TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "miscellaneous_administrative"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralMerchandise                                             TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_merchandise"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralIce                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_ice"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralTobacco                                                 TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_tobacco"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCigarettes                                                     TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "cigarettes"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTobaccoOther                                                   TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "tobacco_other"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPackagedBeverage                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "general_packaged_beverage"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedBeveragesNonAlcoholic                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_beverages_non_alcoholic"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedJuice                                                  TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "packaged_juice"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherPackagedBeverages                                         TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "other_packaged_beverages"
	TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeUnknown                                                        TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode = "unknown"
)

func (r TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCode) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMotorOil, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOilChange, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeEngineService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTransmissionService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBrakeService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRepairs, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTiresBatteriesAndAccessories, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTires, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBatteries, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleAccessories, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleGlass, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCarWash, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeIcing, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAuxiliaryPowerUnitOrAircraftJumpSeat, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeHangarFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLandingFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRampFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCallOutFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftRental, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeInstructionFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationProductsServices, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlightPlanningFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWeatherFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCharterFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftGroundHauling, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCommunicationFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftCleaning, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCargoHandling, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftAccessories, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAvionics, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftMaintenance, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftFuelAdditive, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCatering, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralHealthBeautyCare, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralGrocery, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSoda, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBeerAlcoholic, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDairy, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneous, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSalesTax, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeStorage, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftGroundPowerUnit, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftLabor, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftWorkOrder, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTransportation, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlightPlansWeatherBrief, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePilotSupplies, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftParkingFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftTieDownFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftSanitationFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAircraftParts, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOxygen, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeFuel, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeReService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeStaticDissipaterAdditive, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCorrosionInhibitor, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirportFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOvertimeFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeItBladder, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroundEquipmentServiceFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSecureFees, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFlowFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralAutomotiveMerchandise, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOilFilter, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWorkOrder, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAntiFreeze, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWasherFluid, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBrakeFluid, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFederalExciseTaxTires, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRotation, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLube, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeInspection, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLabor, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTowing, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRoadService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleParts, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePreventativeMaintenance, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirConditioningService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeExhaustService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBodyWork, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSyntheticOil, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLamps, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWipers, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeHoses, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRelatedWheelBalanceValveStem, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeServicePackage, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleParking, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTruckTankCleaning, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherLubricants, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleFuelAdditivesTreatmentInjected, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehicleRental, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAirFilter, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeVehiclePreparation, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFuelSystem, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousVehicleProductsServices, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDispensedBeverage, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeHotDispensedBeverages, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeColdDispensedBeverages, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFrozenDispensedBeverages, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherDispensedBeverages, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralSnacks, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSaltySnacks, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAlternativeSnacks, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSweetSnacksPackaged, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralCandy, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFluidMilkProducts, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedIceCreamNovelties, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherDairy, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesEdible, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesNonEdible, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGroceriesPerishable, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBreadPackaged, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFrozenFoods, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralAlcohol, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBeerNonAlcoholic, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWine, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLiquor, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralDeli, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedSandwichesDeliProducts, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePreparedFoods, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDeliItems, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralFoodservice, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralLottery, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryInstant, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryOnline, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryOther, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralMoneyOrder, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderVendorPayment, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderPayrollCheck, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderGiftCertificate, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRefundCheck, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderOfficialCheck, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderRebateCheck, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderDividendCheck, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMoneyOrderUtilityCheck, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralStoreService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeHomeDelivery, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePrepaidCardsPurchase, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePrepaidCardsActivationRecharge, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMembershipLoyalty, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPublications, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePinActivatePrepaidCard, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePinReturnPrepaidCard, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeEnableDeviceHandsetUnlock, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDisableDeviceHandsetLock, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardActivate, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeThirdPartyPrepaidCardReload, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardActivate, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFinancialPrepaidCardReload, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardActivate, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeProprietaryPrepaidCardReload, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeActivate, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPurposeReload, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRealTimeRecharge, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWirelessRealTimeRecharge, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSinglePayeeBillPay, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMultiplePayeeBillPay, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedDieselExhaustFluid, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedB99, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedB100, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedAdditive, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedKerosene, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedPropane, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousPackagedFuels, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineService, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineLabor, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMarineWorkOrder, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLaunchFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSlipRental, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousMarineProductsServices, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeScales, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeShower, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTireRepair, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLodging, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeWashOut, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTrailerWash, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeRecreationalVehicleDumpFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeElectricVehicleChargingFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeElectricVehicleBatteryExchanges, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTollPayments, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSelfServiceCarWash, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCarCareDetailing, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCannabidiol, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeDiscount, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCoupon, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutInstant, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOnline, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLotteryPayOutOther, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSplitTender, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTaxDiscountForgiven, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeLocalDiscount, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePointOfSaleLoyaltyReservedDiscount, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBottleDepositRefund, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousNegativeAdministrative, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTax, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCashBack, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCashBackFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeFee, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAviationTax, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCanadianGoodsAndServicesTaxOrHarmonizedSalesTaxOrValueAddedTax, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCanadianProvincialSalesTaxOrQuebecSalesTaxOrValueAddedTax, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeSwtRateCanadian, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeJetFederalExciseTax, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeAviationGasolineFederalExciseTax, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCharity, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGratuity, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeBottleDeposit, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeMiscellaneousAdministrative, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralMerchandise, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralIce, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralTobacco, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeCigarettes, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeTobaccoOther, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeGeneralPackagedBeverage, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedBeveragesNonAlcoholic, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodePackagedJuice, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeOtherPackagedBeverages, TransactionSourceCardSettlementPurchaseDetailsFleetNonFuelProductCodeUnknown:
		return true
	}
	return false
}

// The type of fleet purchase.
type TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseType string

const (
	TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseTypeFuelPurchase                      TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseType = "fuel_purchase"
	TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseTypeNonFuelPurchase                   TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseType = "non_fuel_purchase"
	TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseTypeFuelAndNonFuelPurchase            TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseType = "fuel_and_non_fuel_purchase"
	TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseType = "fuel_purchase_with_multiple_fuel_types"
)

func (r TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseType) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseTypeFuelPurchase, TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseTypeNonFuelPurchase, TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseTypeFuelAndNonFuelPurchase, TransactionSourceCardSettlementPurchaseDetailsFleetPurchaseTypeFuelPurchaseWithMultipleFuelTypes:
		return true
	}
	return false
}

// The type of service provided.
type TransactionSourceCardSettlementPurchaseDetailsFleetServiceType string

const (
	TransactionSourceCardSettlementPurchaseDetailsFleetServiceTypeFullService       TransactionSourceCardSettlementPurchaseDetailsFleetServiceType = "full_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetServiceTypeSelfService       TransactionSourceCardSettlementPurchaseDetailsFleetServiceType = "self_service"
	TransactionSourceCardSettlementPurchaseDetailsFleetServiceTypeHighSpeedDispense TransactionSourceCardSettlementPurchaseDetailsFleetServiceType = "high_speed_dispense"
)

func (r TransactionSourceCardSettlementPurchaseDetailsFleetServiceType) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsFleetServiceTypeFullService, TransactionSourceCardSettlementPurchaseDetailsFleetServiceTypeSelfService, TransactionSourceCardSettlementPurchaseDetailsFleetServiceTypeHighSpeedDispense:
		return true
	}
	return false
}

// Fields specific to lodging.
type TransactionSourceCardSettlementPurchaseDetailsLodging struct {
	// Date the customer checked in.
	CheckInDate time.Time `json:"check_in_date" api:"required,nullable" format:"date"`
	// Daily rate being charged for the room.
	DailyRoomRateAmount int64 `json:"daily_room_rate_amount" api:"required,nullable"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily room
	// rate.
	DailyRoomRateCurrency string `json:"daily_room_rate_currency" api:"required,nullable"`
	// Additional charges (phone, late check-out, etc.) being billed.
	ExtraCharges TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges `json:"extra_charges" api:"required,nullable"`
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
	NoShowIndicator TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator `json:"no_show_indicator" api:"required,nullable"`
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
	TotalTaxCurrency string                                                    `json:"total_tax_currency" api:"required,nullable"`
	JSON             transactionSourceCardSettlementPurchaseDetailsLodgingJSON `json:"-"`
}

// transactionSourceCardSettlementPurchaseDetailsLodgingJSON contains the JSON
// metadata for the struct [TransactionSourceCardSettlementPurchaseDetailsLodging]
type transactionSourceCardSettlementPurchaseDetailsLodgingJSON struct {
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

func (r *TransactionSourceCardSettlementPurchaseDetailsLodging) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementPurchaseDetailsLodgingJSON) RawJSON() string {
	return r.raw
}

// Additional charges (phone, late check-out, etc.) being billed.
type TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges string

const (
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesNoExtraCharge TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "no_extra_charge"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesRestaurant    TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "restaurant"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesGiftShop      TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "gift_shop"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesMiniBar       TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "mini_bar"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesTelephone     TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "telephone"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesOther         TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "other"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesLaundry       TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "laundry"
)

func (r TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesNoExtraCharge, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesRestaurant, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesGiftShop, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesMiniBar, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesTelephone, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesOther, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesLaundry:
		return true
	}
	return false
}

// Indicator that the cardholder is being billed for a reserved room that was not
// actually used.
type TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicatorNotApplicable TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator = "not_applicable"
	TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicatorNoShow        TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator = "no_show"
)

func (r TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicatorNotApplicable, TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicatorNoShow:
		return true
	}
	return false
}

// The format of the purchase identifier.
type TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat string

const (
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatFreeText                         TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "free_text"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatOrderNumber                      TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "order_number"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber            TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "rental_agreement_number"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber                 TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "hotel_folio_number"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber                    TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "invoice_number"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatVisaRecurrentReferenceIdentifier TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "visa_recurrent_reference_identifier"
)

func (r TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatFreeText, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatOrderNumber, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatVisaRecurrentReferenceIdentifier:
		return true
	}
	return false
}

// Fields specific to travel.
type TransactionSourceCardSettlementPurchaseDetailsTravel struct {
	// Ancillary purchases in addition to the airfare.
	Ancillary TransactionSourceCardSettlementPurchaseDetailsTravelAncillary `json:"ancillary" api:"required,nullable"`
	// Indicates the computerized reservation system used to book the ticket.
	ComputerizedReservationSystem string `json:"computerized_reservation_system" api:"required,nullable"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator `json:"credit_reason_indicator" api:"required,nullable"`
	// Date of departure.
	DepartureDate time.Time `json:"departure_date" api:"required,nullable" format:"date"`
	// Code for the originating city or airport.
	OriginationCityAirportCode string `json:"origination_city_airport_code" api:"required,nullable"`
	// Name of the passenger.
	PassengerName string `json:"passenger_name" api:"required,nullable"`
	// Indicates whether this ticket is non-refundable.
	RestrictedTicketIndicator TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator `json:"restricted_ticket_indicator" api:"required,nullable"`
	// Indicates why a ticket was changed.
	TicketChangeIndicator TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator `json:"ticket_change_indicator" api:"required,nullable"`
	// Ticket number.
	TicketNumber string `json:"ticket_number" api:"required,nullable"`
	// Code for the travel agency if the ticket was issued by a travel agency.
	TravelAgencyCode string `json:"travel_agency_code" api:"required,nullable"`
	// Name of the travel agency if the ticket was issued by a travel agency.
	TravelAgencyName string `json:"travel_agency_name" api:"required,nullable"`
	// Fields specific to each leg of the journey.
	TripLegs []TransactionSourceCardSettlementPurchaseDetailsTravelTripLeg `json:"trip_legs" api:"required,nullable"`
	JSON     transactionSourceCardSettlementPurchaseDetailsTravelJSON      `json:"-"`
}

// transactionSourceCardSettlementPurchaseDetailsTravelJSON contains the JSON
// metadata for the struct [TransactionSourceCardSettlementPurchaseDetailsTravel]
type transactionSourceCardSettlementPurchaseDetailsTravelJSON struct {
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

func (r *TransactionSourceCardSettlementPurchaseDetailsTravel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementPurchaseDetailsTravelJSON) RawJSON() string {
	return r.raw
}

// Ancillary purchases in addition to the airfare.
type TransactionSourceCardSettlementPurchaseDetailsTravelAncillary struct {
	// If this purchase has a connection or relationship to another purchase, such as a
	// baggage fee for a passenger transport ticket, this field should contain the
	// ticket document number for the other purchase.
	ConnectedTicketDocumentNumber string `json:"connected_ticket_document_number" api:"required,nullable"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator `json:"credit_reason_indicator" api:"required,nullable"`
	// Name of the passenger or description of the ancillary purchase.
	PassengerNameOrDescription string `json:"passenger_name_or_description" api:"required,nullable"`
	// Additional travel charges, such as baggage fees.
	Services []TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryService `json:"services" api:"required"`
	// Ticket document number.
	TicketDocumentNumber string                                                            `json:"ticket_document_number" api:"required,nullable"`
	JSON                 transactionSourceCardSettlementPurchaseDetailsTravelAncillaryJSON `json:"-"`
}

// transactionSourceCardSettlementPurchaseDetailsTravelAncillaryJSON contains the
// JSON metadata for the struct
// [TransactionSourceCardSettlementPurchaseDetailsTravelAncillary]
type transactionSourceCardSettlementPurchaseDetailsTravelAncillaryJSON struct {
	ConnectedTicketDocumentNumber apijson.Field
	CreditReasonIndicator         apijson.Field
	PassengerNameOrDescription    apijson.Field
	Services                      apijson.Field
	TicketDocumentNumber          apijson.Field
	raw                           string
	ExtraFields                   map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementPurchaseDetailsTravelAncillary) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementPurchaseDetailsTravelAncillaryJSON) RawJSON() string {
	return r.raw
}

// Indicates the reason for a credit to the cardholder.
type TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit                                                        TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "no_credit"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther                                                           TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "other"
)

func (r TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther:
		return true
	}
	return false
}

type TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryService struct {
	// Category of the ancillary service.
	Category TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory `json:"category" api:"required,nullable"`
	// Sub-category of the ancillary service, free-form.
	SubCategory string                                                                   `json:"sub_category" api:"required,nullable"`
	JSON        transactionSourceCardSettlementPurchaseDetailsTravelAncillaryServiceJSON `json:"-"`
}

// transactionSourceCardSettlementPurchaseDetailsTravelAncillaryServiceJSON
// contains the JSON metadata for the struct
// [TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryService]
type transactionSourceCardSettlementPurchaseDetailsTravelAncillaryServiceJSON struct {
	Category    apijson.Field
	SubCategory apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryService) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementPurchaseDetailsTravelAncillaryServiceJSON) RawJSON() string {
	return r.raw
}

// Category of the ancillary service.
type TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryNone                  TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "none"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBundledService        TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "bundled_service"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee            TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "baggage_fee"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryChangeFee             TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "change_fee"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCargo                 TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "cargo"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset          TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "carbon_offset"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer         TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "frequent_flyer"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGiftCard              TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "gift_card"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport       TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "ground_transport"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "in_flight_entertainment"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryLounge                TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "lounge"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMedical               TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "medical"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage          TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "meal_beverage"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryOther                 TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "other"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee    TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "passenger_assist_fee"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPets                  TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "pets"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategorySeatFees              TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "seat_fees"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStandby               TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "standby"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryServiceFee            TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "service_fee"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStore                 TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "store"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryTravelService         TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "travel_service"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel   TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "unaccompanied_travel"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUpgrades              TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "upgrades"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryWifi                  TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "wifi"
)

func (r TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryNone, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBundledService, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryChangeFee, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCargo, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGiftCard, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryLounge, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMedical, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryOther, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPets, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategorySeatFees, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStandby, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryServiceFee, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStore, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryTravelService, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUpgrades, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryWifi:
		return true
	}
	return false
}

// Indicates the reason for a credit to the cardholder.
type TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorNoCredit                                                        TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "no_credit"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation                                       TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorOther                                                           TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "other"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket                                    TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "partial_refund_of_airline_ticket"
)

func (r TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorNoCredit, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorOther, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket:
		return true
	}
	return false
}

// Indicates whether this ticket is non-refundable.
type TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions                TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator = "no_restrictions"
	TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator = "restricted_non_refundable_ticket"
)

func (r TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions, TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket:
		return true
	}
	return false
}

// Indicates why a ticket was changed.
type TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNone                   TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "none"
	TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "change_to_existing_ticket"
	TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNewTicket              TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "new_ticket"
)

func (r TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNone, TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket, TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNewTicket:
		return true
	}
	return false
}

type TransactionSourceCardSettlementPurchaseDetailsTravelTripLeg struct {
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
	StopOverCode TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode `json:"stop_over_code" api:"required,nullable"`
	JSON         transactionSourceCardSettlementPurchaseDetailsTravelTripLegJSON          `json:"-"`
}

// transactionSourceCardSettlementPurchaseDetailsTravelTripLegJSON contains the
// JSON metadata for the struct
// [TransactionSourceCardSettlementPurchaseDetailsTravelTripLeg]
type transactionSourceCardSettlementPurchaseDetailsTravelTripLegJSON struct {
	CarrierCode                apijson.Field
	DestinationCityAirportCode apijson.Field
	FareBasisCode              apijson.Field
	FlightNumber               apijson.Field
	ServiceClass               apijson.Field
	StopOverCode               apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementPurchaseDetailsTravelTripLeg) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementPurchaseDetailsTravelTripLegJSON) RawJSON() string {
	return r.raw
}

// Indicates whether a stopover is allowed on this ticket.
type TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeNone               TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "none"
	TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed    TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_allowed"
	TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_not_allowed"
)

func (r TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeNone, TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed, TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed:
		return true
	}
	return false
}

type TransactionSourceCardSettlementSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee was
	// created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee's
	// currency.
	Currency TransactionSourceCardSettlementSchemeFeesCurrency `json:"currency" api:"required"`
	// The type of fee being assessed.
	FeeType TransactionSourceCardSettlementSchemeFeesFeeType `json:"fee_type" api:"required"`
	// The fixed component of the fee, if applicable, given in major units of the fee
	// amount.
	FixedComponent string `json:"fixed_component" api:"required,nullable"`
	// The variable rate component of the fee, if applicable, given as a decimal (e.g.,
	// 0.015 for 1.5%).
	VariableRate string                                       `json:"variable_rate" api:"required,nullable"`
	JSON         transactionSourceCardSettlementSchemeFeeJSON `json:"-"`
}

// transactionSourceCardSettlementSchemeFeeJSON contains the JSON metadata for the
// struct [TransactionSourceCardSettlementSchemeFee]
type transactionSourceCardSettlementSchemeFeeJSON struct {
	Amount         apijson.Field
	CreatedAt      apijson.Field
	Currency       apijson.Field
	FeeType        apijson.Field
	FixedComponent apijson.Field
	VariableRate   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementSchemeFee) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementSchemeFeeJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee's
// currency.
type TransactionSourceCardSettlementSchemeFeesCurrency string

const (
	TransactionSourceCardSettlementSchemeFeesCurrencyUsd TransactionSourceCardSettlementSchemeFeesCurrency = "USD"
)

func (r TransactionSourceCardSettlementSchemeFeesCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementSchemeFeesCurrencyUsd:
		return true
	}
	return false
}

// The type of fee being assessed.
type TransactionSourceCardSettlementSchemeFeesFeeType string

const (
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  TransactionSourceCardSettlementSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   TransactionSourceCardSettlementSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_address_verification_service"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAdvancedAuthorization                         TransactionSourceCardSettlementSchemeFeesFeeType = "visa_advanced_authorization"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaMessageTransmission                           TransactionSourceCardSettlementSchemeFeesFeeType = "visa_message_transmission"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationDomestic                   TransactionSourceCardSettlementSchemeFeesFeeType = "visa_account_verification_domestic"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationInternational              TransactionSourceCardSettlementSchemeFeesFeeType = "visa_account_verification_international"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationCanada                     TransactionSourceCardSettlementSchemeFeesFeeType = "visa_account_verification_canada"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        TransactionSourceCardSettlementSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    TransactionSourceCardSettlementSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    TransactionSourceCardSettlementSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee                   TransactionSourceCardSettlementSchemeFeesFeeType = "visa_business_credit_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       TransactionSourceCardSettlementSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchaseDomestic                              TransactionSourceCardSettlementSchemeFeesFeeType = "visa_purchase_domestic"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchaseInternational                         TransactionSourceCardSettlementSchemeFeesFeeType = "visa_purchase_international"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCreditPurchaseToken                           TransactionSourceCardSettlementSchemeFeesFeeType = "visa_credit_purchase_token"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDebitPurchaseToken                            TransactionSourceCardSettlementSchemeFeesFeeType = "visa_debit_purchase_token"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaClearingTransmission                          TransactionSourceCardSettlementSchemeFeesFeeType = "visa_clearing_transmission"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDirectAuthorization                           TransactionSourceCardSettlementSchemeFeesFeeType = "visa_direct_authorization"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDirectTransactionDomestic                     TransactionSourceCardSettlementSchemeFeesFeeType = "visa_direct_transaction_domestic"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaServiceCommercialCredit                       TransactionSourceCardSettlementSchemeFeesFeeType = "visa_service_commercial_credit"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            TransactionSourceCardSettlementSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            TransactionSourceCardSettlementSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           TransactionSourceCardSettlementSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic                     TransactionSourceCardSettlementSchemeFeesFeeType = "visa_atm_cash_withdrawal_domestic"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational                TransactionSourceCardSettlementSchemeFeesFeeType = "visa_atm_cash_withdrawal_international"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAtmCashDepositDomestic                        TransactionSourceCardSettlementSchemeFeesFeeType = "visa_atm_cash_deposit_domestic"
	TransactionSourceCardSettlementSchemeFeesFeeTypePulseSwitchFee                                    TransactionSourceCardSettlementSchemeFeesFeeType = "pulse_switch_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypePulseSwitchFeeCredit                              TransactionSourceCardSettlementSchemeFeesFeeType = "pulse_switch_fee_credit"
	TransactionSourceCardSettlementSchemeFeesFeeTypePulseTokenizationFee                              TransactionSourceCardSettlementSchemeFeesFeeType = "pulse_tokenization_fee"
)

func (r TransactionSourceCardSettlementSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAdvancedAuthorization, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaMessageTransmission, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationDomestic, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationInternational, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationCanada, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCorporateAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaBusinessCreditAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchaseDomestic, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchaseInternational, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCreditPurchaseToken, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDebitPurchaseToken, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaClearingTransmission, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDirectAuthorization, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDirectTransactionDomestic, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaServiceCommercialCredit, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAtmCashWithdrawalDomestic, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAtmCashWithdrawalInternational, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAtmCashDepositDomestic, TransactionSourceCardSettlementSchemeFeesFeeTypePulseSwitchFee, TransactionSourceCardSettlementSchemeFeesFeeTypePulseSwitchFeeCredit, TransactionSourceCardSettlementSchemeFeesFeeTypePulseTokenizationFee:
		return true
	}
	return false
}

// Surcharge amount details, if applicable. The amount is positive if the surcharge
// is added to the overall transaction amount (surcharge), and negative if the
// surcharge is deducted from the overall transaction amount (discount).
type TransactionSourceCardSettlementSurcharge struct {
	// The surcharge amount in the minor unit of the transaction's settlement currency.
	Amount int64 `json:"amount" api:"required"`
	// The surcharge amount in the minor unit of the transaction's presentment
	// currency.
	PresentmentAmount int64                                        `json:"presentment_amount" api:"required"`
	JSON              transactionSourceCardSettlementSurchargeJSON `json:"-"`
}

// transactionSourceCardSettlementSurchargeJSON contains the JSON metadata for the
// struct [TransactionSourceCardSettlementSurcharge]
type transactionSourceCardSettlementSurchargeJSON struct {
	Amount            apijson.Field
	PresentmentAmount apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *TransactionSourceCardSettlementSurcharge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCardSettlementSurchargeJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `card_settlement`.
type TransactionSourceCardSettlementType string

const (
	TransactionSourceCardSettlementTypeCardSettlement TransactionSourceCardSettlementType = "card_settlement"
)

func (r TransactionSourceCardSettlementType) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementTypeCardSettlement:
		return true
	}
	return false
}

// A Cashback Payment object. This field will be present in the JSON response if
// and only if `category` is equal to `cashback_payment`. A Cashback Payment
// represents the cashback paid to a cardholder for a given period. Cashback is
// usually paid monthly for the prior month's transactions.
type TransactionSourceCashbackPayment struct {
	// The card on which the cashback was accrued.
	AccruedOnCardID string `json:"accrued_on_card_id" api:"required,nullable"`
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
	// currency.
	Currency TransactionSourceCashbackPaymentCurrency `json:"currency" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the end of the
	// period this payment covers. This is the last second of the month, 23:59:59 UTC,
	// and the period includes it.
	PeriodEnd time.Time `json:"period_end" api:"required" format:"date-time"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the start of the
	// period this payment covers. Periods are calendar months in UTC, so this is
	// midnight UTC on the first of the month.
	PeriodStart time.Time                            `json:"period_start" api:"required" format:"date-time"`
	ExtraFields map[string]interface{}               `json:"-" api:"extrafields"`
	JSON        transactionSourceCashbackPaymentJSON `json:"-"`
}

// transactionSourceCashbackPaymentJSON contains the JSON metadata for the struct
// [TransactionSourceCashbackPayment]
type transactionSourceCashbackPaymentJSON struct {
	AccruedOnCardID apijson.Field
	Amount          apijson.Field
	Currency        apijson.Field
	PeriodEnd       apijson.Field
	PeriodStart     apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *TransactionSourceCashbackPayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCashbackPaymentJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceCashbackPaymentCurrency string

const (
	TransactionSourceCashbackPaymentCurrencyUsd TransactionSourceCashbackPaymentCurrency = "USD"
)

func (r TransactionSourceCashbackPaymentCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCashbackPaymentCurrencyUsd:
		return true
	}
	return false
}

// A Check Deposit Acceptance object. This field will be present in the JSON
// response if and only if `category` is equal to `check_deposit_acceptance`. A
// Check Deposit Acceptance is created when a Check Deposit is processed and its
// details confirmed. Check Deposits may be returned by the receiving bank, which
// will appear as a Check Deposit Return.
type TransactionSourceCheckDepositAcceptance struct {
	// The account number printed on the check. This is an account at the bank that
	// issued the check.
	AccountNumber string `json:"account_number" api:"required"`
	// The amount to be deposited in the minor unit of the transaction's currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// An additional line of metadata printed on the check. This typically includes the
	// check number for business checks.
	AuxiliaryOnUs string `json:"auxiliary_on_us" api:"required,nullable"`
	// The ID of the Check Deposit that was accepted.
	CheckDepositID string `json:"check_deposit_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency TransactionSourceCheckDepositAcceptanceCurrency `json:"currency" api:"required"`
	// The routing number printed on the check. This is a routing number for the bank
	// that issued the check.
	RoutingNumber string `json:"routing_number" api:"required"`
	// The check serial number, if present, for consumer checks. For business checks,
	// the serial number is usually in the `auxiliary_on_us` field.
	SerialNumber string                                      `json:"serial_number" api:"required,nullable"`
	ExtraFields  map[string]interface{}                      `json:"-" api:"extrafields"`
	JSON         transactionSourceCheckDepositAcceptanceJSON `json:"-"`
}

// transactionSourceCheckDepositAcceptanceJSON contains the JSON metadata for the
// struct [TransactionSourceCheckDepositAcceptance]
type transactionSourceCheckDepositAcceptanceJSON struct {
	AccountNumber  apijson.Field
	Amount         apijson.Field
	AuxiliaryOnUs  apijson.Field
	CheckDepositID apijson.Field
	Currency       apijson.Field
	RoutingNumber  apijson.Field
	SerialNumber   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionSourceCheckDepositAcceptance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCheckDepositAcceptanceJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type TransactionSourceCheckDepositAcceptanceCurrency string

const (
	TransactionSourceCheckDepositAcceptanceCurrencyUsd TransactionSourceCheckDepositAcceptanceCurrency = "USD"
)

func (r TransactionSourceCheckDepositAcceptanceCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCheckDepositAcceptanceCurrencyUsd:
		return true
	}
	return false
}

// A Check Deposit Return object. This field will be present in the JSON response
// if and only if `category` is equal to `check_deposit_return`. A Check Deposit
// Return is created when a Check Deposit is returned by the bank holding the
// account it was drawn against. Check Deposits may be returned for a variety of
// reasons, including insufficient funds or a mismatched account number. Usually,
// checks are returned within the first 7 days after the deposit is made.
type TransactionSourceCheckDepositReturn struct {
	// The returned amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The identifier of the Check Deposit that was returned.
	CheckDepositID string `json:"check_deposit_id" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency TransactionSourceCheckDepositReturnCurrency `json:"currency" api:"required"`
	// Why this check was returned by the bank holding the account it was drawn
	// against.
	ReturnReason TransactionSourceCheckDepositReturnReturnReason `json:"return_reason" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the check deposit was returned.
	ReturnedAt time.Time `json:"returned_at" api:"required" format:"date-time"`
	// The identifier of the transaction that reversed the original check deposit
	// transaction.
	TransactionID string                                  `json:"transaction_id" api:"required"`
	ExtraFields   map[string]interface{}                  `json:"-" api:"extrafields"`
	JSON          transactionSourceCheckDepositReturnJSON `json:"-"`
}

// transactionSourceCheckDepositReturnJSON contains the JSON metadata for the
// struct [TransactionSourceCheckDepositReturn]
type transactionSourceCheckDepositReturnJSON struct {
	Amount         apijson.Field
	CheckDepositID apijson.Field
	Currency       apijson.Field
	ReturnReason   apijson.Field
	ReturnedAt     apijson.Field
	TransactionID  apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionSourceCheckDepositReturn) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCheckDepositReturnJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type TransactionSourceCheckDepositReturnCurrency string

const (
	TransactionSourceCheckDepositReturnCurrencyUsd TransactionSourceCheckDepositReturnCurrency = "USD"
)

func (r TransactionSourceCheckDepositReturnCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceCheckDepositReturnCurrencyUsd:
		return true
	}
	return false
}

// Why this check was returned by the bank holding the account it was drawn
// against.
type TransactionSourceCheckDepositReturnReturnReason string

const (
	TransactionSourceCheckDepositReturnReturnReasonACHConversionNotSupported TransactionSourceCheckDepositReturnReturnReason = "ach_conversion_not_supported"
	TransactionSourceCheckDepositReturnReturnReasonClosedAccount             TransactionSourceCheckDepositReturnReturnReason = "closed_account"
	TransactionSourceCheckDepositReturnReturnReasonDuplicateSubmission       TransactionSourceCheckDepositReturnReturnReason = "duplicate_submission"
	TransactionSourceCheckDepositReturnReturnReasonInsufficientFunds         TransactionSourceCheckDepositReturnReturnReason = "insufficient_funds"
	TransactionSourceCheckDepositReturnReturnReasonNoAccount                 TransactionSourceCheckDepositReturnReturnReason = "no_account"
	TransactionSourceCheckDepositReturnReturnReasonNotAuthorized             TransactionSourceCheckDepositReturnReturnReason = "not_authorized"
	TransactionSourceCheckDepositReturnReturnReasonStaleDated                TransactionSourceCheckDepositReturnReturnReason = "stale_dated"
	TransactionSourceCheckDepositReturnReturnReasonStopPayment               TransactionSourceCheckDepositReturnReturnReason = "stop_payment"
	TransactionSourceCheckDepositReturnReturnReasonUnknownReason             TransactionSourceCheckDepositReturnReturnReason = "unknown_reason"
	TransactionSourceCheckDepositReturnReturnReasonUnmatchedDetails          TransactionSourceCheckDepositReturnReturnReason = "unmatched_details"
	TransactionSourceCheckDepositReturnReturnReasonUnreadableImage           TransactionSourceCheckDepositReturnReturnReason = "unreadable_image"
	TransactionSourceCheckDepositReturnReturnReasonEndorsementIrregular      TransactionSourceCheckDepositReturnReturnReason = "endorsement_irregular"
	TransactionSourceCheckDepositReturnReturnReasonAlteredOrFictitiousItem   TransactionSourceCheckDepositReturnReturnReason = "altered_or_fictitious_item"
	TransactionSourceCheckDepositReturnReturnReasonFrozenOrBlockedAccount    TransactionSourceCheckDepositReturnReturnReason = "frozen_or_blocked_account"
	TransactionSourceCheckDepositReturnReturnReasonPostDated                 TransactionSourceCheckDepositReturnReturnReason = "post_dated"
	TransactionSourceCheckDepositReturnReturnReasonEndorsementMissing        TransactionSourceCheckDepositReturnReturnReason = "endorsement_missing"
	TransactionSourceCheckDepositReturnReturnReasonSignatureMissing          TransactionSourceCheckDepositReturnReturnReason = "signature_missing"
	TransactionSourceCheckDepositReturnReturnReasonStopPaymentSuspect        TransactionSourceCheckDepositReturnReturnReason = "stop_payment_suspect"
	TransactionSourceCheckDepositReturnReturnReasonUnusableImage             TransactionSourceCheckDepositReturnReturnReason = "unusable_image"
	TransactionSourceCheckDepositReturnReturnReasonImageFailsSecurityCheck   TransactionSourceCheckDepositReturnReturnReason = "image_fails_security_check"
	TransactionSourceCheckDepositReturnReturnReasonCannotDetermineAmount     TransactionSourceCheckDepositReturnReturnReason = "cannot_determine_amount"
	TransactionSourceCheckDepositReturnReturnReasonSignatureIrregular        TransactionSourceCheckDepositReturnReturnReason = "signature_irregular"
	TransactionSourceCheckDepositReturnReturnReasonNonCashItem               TransactionSourceCheckDepositReturnReturnReason = "non_cash_item"
	TransactionSourceCheckDepositReturnReturnReasonUnableToProcess           TransactionSourceCheckDepositReturnReturnReason = "unable_to_process"
	TransactionSourceCheckDepositReturnReturnReasonItemExceedsDollarLimit    TransactionSourceCheckDepositReturnReturnReason = "item_exceeds_dollar_limit"
	TransactionSourceCheckDepositReturnReturnReasonBranchOrAccountSold       TransactionSourceCheckDepositReturnReturnReason = "branch_or_account_sold"
)

func (r TransactionSourceCheckDepositReturnReturnReason) IsKnown() bool {
	switch r {
	case TransactionSourceCheckDepositReturnReturnReasonACHConversionNotSupported, TransactionSourceCheckDepositReturnReturnReasonClosedAccount, TransactionSourceCheckDepositReturnReturnReasonDuplicateSubmission, TransactionSourceCheckDepositReturnReturnReasonInsufficientFunds, TransactionSourceCheckDepositReturnReturnReasonNoAccount, TransactionSourceCheckDepositReturnReturnReasonNotAuthorized, TransactionSourceCheckDepositReturnReturnReasonStaleDated, TransactionSourceCheckDepositReturnReturnReasonStopPayment, TransactionSourceCheckDepositReturnReturnReasonUnknownReason, TransactionSourceCheckDepositReturnReturnReasonUnmatchedDetails, TransactionSourceCheckDepositReturnReturnReasonUnreadableImage, TransactionSourceCheckDepositReturnReturnReasonEndorsementIrregular, TransactionSourceCheckDepositReturnReturnReasonAlteredOrFictitiousItem, TransactionSourceCheckDepositReturnReturnReasonFrozenOrBlockedAccount, TransactionSourceCheckDepositReturnReturnReasonPostDated, TransactionSourceCheckDepositReturnReturnReasonEndorsementMissing, TransactionSourceCheckDepositReturnReturnReasonSignatureMissing, TransactionSourceCheckDepositReturnReturnReasonStopPaymentSuspect, TransactionSourceCheckDepositReturnReturnReasonUnusableImage, TransactionSourceCheckDepositReturnReturnReasonImageFailsSecurityCheck, TransactionSourceCheckDepositReturnReturnReasonCannotDetermineAmount, TransactionSourceCheckDepositReturnReturnReasonSignatureIrregular, TransactionSourceCheckDepositReturnReturnReasonNonCashItem, TransactionSourceCheckDepositReturnReturnReasonUnableToProcess, TransactionSourceCheckDepositReturnReturnReasonItemExceedsDollarLimit, TransactionSourceCheckDepositReturnReturnReasonBranchOrAccountSold:
		return true
	}
	return false
}

// A Check Transfer Deposit object. This field will be present in the JSON response
// if and only if `category` is equal to `check_transfer_deposit`. An Inbound Check
// is a check drawn on an Increase account that has been deposited by an external
// bank account. These types of checks are not pre-registered.
type TransactionSourceCheckTransferDeposit struct {
	// The identifier of the API File object containing an image of the back of the
	// deposited check.
	BackImageFileID string `json:"back_image_file_id" api:"required,nullable"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// bank depositing this check. In some rare cases, this is not transmitted via
	// Check 21 and the value will be null.
	BankOfFirstDepositRoutingNumber string `json:"bank_of_first_deposit_routing_number" api:"required,nullable"`
	// The identifier of the Checkbook Check object that was deposited.
	CheckbookCheckID string `json:"checkbook_check_id" api:"required,nullable"`
	// When the check was deposited.
	DepositedAt time.Time `json:"deposited_at" api:"required" format:"date-time"`
	// The identifier of the API File object containing an image of the front of the
	// deposited check.
	FrontImageFileID string `json:"front_image_file_id" api:"required,nullable"`
	// The identifier of the Inbound Check Deposit object associated with this
	// transaction.
	InboundCheckDepositID string `json:"inbound_check_deposit_id" api:"required,nullable"`
	// The identifier of the Transaction object created when the check was deposited.
	TransactionID string `json:"transaction_id" api:"required,nullable"`
	// The identifier of the Check Transfer object that was deposited.
	TransferID string `json:"transfer_id" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `check_transfer_deposit`.
	Type        TransactionSourceCheckTransferDepositType `json:"type" api:"required"`
	ExtraFields map[string]interface{}                    `json:"-" api:"extrafields"`
	JSON        transactionSourceCheckTransferDepositJSON `json:"-"`
}

// transactionSourceCheckTransferDepositJSON contains the JSON metadata for the
// struct [TransactionSourceCheckTransferDeposit]
type transactionSourceCheckTransferDepositJSON struct {
	BackImageFileID                 apijson.Field
	BankOfFirstDepositRoutingNumber apijson.Field
	CheckbookCheckID                apijson.Field
	DepositedAt                     apijson.Field
	FrontImageFileID                apijson.Field
	InboundCheckDepositID           apijson.Field
	TransactionID                   apijson.Field
	TransferID                      apijson.Field
	Type                            apijson.Field
	raw                             string
	ExtraFields                     map[string]apijson.Field
}

func (r *TransactionSourceCheckTransferDeposit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceCheckTransferDepositJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `check_transfer_deposit`.
type TransactionSourceCheckTransferDepositType string

const (
	TransactionSourceCheckTransferDepositTypeCheckTransferDeposit TransactionSourceCheckTransferDepositType = "check_transfer_deposit"
)

func (r TransactionSourceCheckTransferDepositType) IsKnown() bool {
	switch r {
	case TransactionSourceCheckTransferDepositTypeCheckTransferDeposit:
		return true
	}
	return false
}

// A FedNow Transfer Acknowledgement object. This field will be present in the JSON
// response if and only if `category` is equal to
// `fednow_transfer_acknowledgement`. A FedNow Transfer Acknowledgement is created
// when a FedNow Transfer sent from Increase is acknowledged by the receiving bank.
type TransactionSourceFednowTransferAcknowledgement struct {
	// The identifier of the FedNow Transfer that led to this Transaction.
	TransferID  string                                             `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                             `json:"-" api:"extrafields"`
	JSON        transactionSourceFednowTransferAcknowledgementJSON `json:"-"`
}

// transactionSourceFednowTransferAcknowledgementJSON contains the JSON metadata
// for the struct [TransactionSourceFednowTransferAcknowledgement]
type transactionSourceFednowTransferAcknowledgementJSON struct {
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceFednowTransferAcknowledgement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceFednowTransferAcknowledgementJSON) RawJSON() string {
	return r.raw
}

// A FedNow Transfer Return object. This field will be present in the JSON response
// if and only if `category` is equal to `fednow_transfer_return`. A FedNow
// Transfer Return is created when a FedNow Transfer sent from Increase is returned
// by the recipient's bank.
type TransactionSourceFednowTransferReturn struct {
	// The returned amount in USD cents. This is always a positive number.
	Amount int64 `json:"amount" api:"required"`
	// Additional information about the return provided by the recipient's bank.
	ReturnReasonAdditionalInformation string `json:"return_reason_additional_information" api:"required,nullable"`
	// The reason the transfer was returned as provided by the recipient's bank.
	ReturnReasonCode TransactionSourceFednowTransferReturnReturnReasonCode `json:"return_reason_code" api:"required"`
	// The identifier of the FedNow Transfer that led to this Transaction.
	TransferID  string                                    `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                    `json:"-" api:"extrafields"`
	JSON        transactionSourceFednowTransferReturnJSON `json:"-"`
}

// transactionSourceFednowTransferReturnJSON contains the JSON metadata for the
// struct [TransactionSourceFednowTransferReturn]
type transactionSourceFednowTransferReturnJSON struct {
	Amount                            apijson.Field
	ReturnReasonAdditionalInformation apijson.Field
	ReturnReasonCode                  apijson.Field
	TransferID                        apijson.Field
	raw                               string
	ExtraFields                       map[string]apijson.Field
}

func (r *TransactionSourceFednowTransferReturn) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceFednowTransferReturnJSON) RawJSON() string {
	return r.raw
}

// The reason the transfer was returned as provided by the recipient's bank.
type TransactionSourceFednowTransferReturnReturnReasonCode string

const (
	TransactionSourceFednowTransferReturnReturnReasonCodeAccountClosed                TransactionSourceFednowTransferReturnReturnReasonCode = "account_closed"
	TransactionSourceFednowTransferReturnReturnReasonCodeAccountBlocked               TransactionSourceFednowTransferReturnReturnReasonCode = "account_blocked"
	TransactionSourceFednowTransferReturnReturnReasonCodeInvalidAgent                 TransactionSourceFednowTransferReturnReturnReasonCode = "invalid_agent"
	TransactionSourceFednowTransferReturnReturnReasonCodeInvalidCreditorAccountNumber TransactionSourceFednowTransferReturnReturnReasonCode = "invalid_creditor_account_number"
	TransactionSourceFednowTransferReturnReturnReasonCodeIncorrectAccountNumber       TransactionSourceFednowTransferReturnReturnReasonCode = "incorrect_account_number"
	TransactionSourceFednowTransferReturnReturnReasonCodeEndCustomerDeceased          TransactionSourceFednowTransferReturnReturnReasonCode = "end_customer_deceased"
	TransactionSourceFednowTransferReturnReturnReasonCodeTransactionForbidden         TransactionSourceFednowTransferReturnReturnReasonCode = "transaction_forbidden"
	TransactionSourceFednowTransferReturnReturnReasonCodeRegulatoryReason             TransactionSourceFednowTransferReturnReturnReasonCode = "regulatory_reason"
	TransactionSourceFednowTransferReturnReturnReasonCodeFraud                        TransactionSourceFednowTransferReturnReturnReasonCode = "fraud"
	TransactionSourceFednowTransferReturnReturnReasonCodeDuplication                  TransactionSourceFednowTransferReturnReturnReasonCode = "duplication"
	TransactionSourceFednowTransferReturnReturnReasonCodeWrongAmount                  TransactionSourceFednowTransferReturnReturnReasonCode = "wrong_amount"
	TransactionSourceFednowTransferReturnReturnReasonCodeRequestedByCustomer          TransactionSourceFednowTransferReturnReturnReasonCode = "requested_by_customer"
	TransactionSourceFednowTransferReturnReturnReasonCodeUnableToApply                TransactionSourceFednowTransferReturnReturnReasonCode = "unable_to_apply"
	TransactionSourceFednowTransferReturnReturnReasonCodeNotSpecified                 TransactionSourceFednowTransferReturnReturnReasonCode = "not_specified"
	TransactionSourceFednowTransferReturnReturnReasonCodeNarrative                    TransactionSourceFednowTransferReturnReturnReasonCode = "narrative"
	TransactionSourceFednowTransferReturnReturnReasonCodeOther                        TransactionSourceFednowTransferReturnReturnReasonCode = "other"
)

func (r TransactionSourceFednowTransferReturnReturnReasonCode) IsKnown() bool {
	switch r {
	case TransactionSourceFednowTransferReturnReturnReasonCodeAccountClosed, TransactionSourceFednowTransferReturnReturnReasonCodeAccountBlocked, TransactionSourceFednowTransferReturnReturnReasonCodeInvalidAgent, TransactionSourceFednowTransferReturnReturnReasonCodeInvalidCreditorAccountNumber, TransactionSourceFednowTransferReturnReturnReasonCodeIncorrectAccountNumber, TransactionSourceFednowTransferReturnReturnReasonCodeEndCustomerDeceased, TransactionSourceFednowTransferReturnReturnReasonCodeTransactionForbidden, TransactionSourceFednowTransferReturnReturnReasonCodeRegulatoryReason, TransactionSourceFednowTransferReturnReturnReasonCodeFraud, TransactionSourceFednowTransferReturnReturnReasonCodeDuplication, TransactionSourceFednowTransferReturnReturnReasonCodeWrongAmount, TransactionSourceFednowTransferReturnReturnReasonCodeRequestedByCustomer, TransactionSourceFednowTransferReturnReturnReasonCodeUnableToApply, TransactionSourceFednowTransferReturnReturnReasonCodeNotSpecified, TransactionSourceFednowTransferReturnReturnReasonCodeNarrative, TransactionSourceFednowTransferReturnReturnReasonCodeOther:
		return true
	}
	return false
}

// A Fee Payment object. This field will be present in the JSON response if and
// only if `category` is equal to `fee_payment`. A Fee Payment represents a payment
// made to Increase.
type TransactionSourceFeePayment struct {
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
	// currency.
	Currency TransactionSourceFeePaymentCurrency `json:"currency" api:"required"`
	// The start of this payment's fee period, usually the first day of a month.
	FeePeriodStart time.Time `json:"fee_period_start" api:"required" format:"date"`
	// The Program for which this fee was incurred.
	ProgramID   string                          `json:"program_id" api:"required,nullable"`
	ExtraFields map[string]interface{}          `json:"-" api:"extrafields"`
	JSON        transactionSourceFeePaymentJSON `json:"-"`
}

// transactionSourceFeePaymentJSON contains the JSON metadata for the struct
// [TransactionSourceFeePayment]
type transactionSourceFeePaymentJSON struct {
	Amount         apijson.Field
	Currency       apijson.Field
	FeePeriodStart apijson.Field
	ProgramID      apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionSourceFeePayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceFeePaymentJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceFeePaymentCurrency string

const (
	TransactionSourceFeePaymentCurrencyUsd TransactionSourceFeePaymentCurrency = "USD"
)

func (r TransactionSourceFeePaymentCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceFeePaymentCurrencyUsd:
		return true
	}
	return false
}

// An Inbound ACH Transfer Intention object. This field will be present in the JSON
// response if and only if `category` is equal to `inbound_ach_transfer`. An
// Inbound ACH Transfer Intention is created when an ACH transfer is initiated at
// another bank and received by Increase.
type TransactionSourceInboundACHTransfer struct {
	// Additional information sent from the originator.
	Addenda TransactionSourceInboundACHTransferAddenda `json:"addenda" api:"required,nullable"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The description of the date of the transfer, usually in the format `YYMMDD`.
	OriginatorCompanyDescriptiveDate string `json:"originator_company_descriptive_date" api:"required,nullable"`
	// Data set by the originator.
	OriginatorCompanyDiscretionaryData string `json:"originator_company_discretionary_data" api:"required,nullable"`
	// An informational description of the transfer.
	OriginatorCompanyEntryDescription string `json:"originator_company_entry_description" api:"required"`
	// An identifier for the originating company. This is generally, but not always, a
	// stable identifier across multiple transfers.
	OriginatorCompanyID string `json:"originator_company_id" api:"required"`
	// A name set by the originator to identify themselves.
	OriginatorCompanyName string `json:"originator_company_name" api:"required"`
	// The originator's identifier for the transfer recipient.
	ReceiverIDNumber string `json:"receiver_id_number" api:"required,nullable"`
	// The name of the transfer recipient. This value is informational and not verified
	// by Increase.
	ReceiverName string `json:"receiver_name" api:"required,nullable"`
	// A 15 digit number recorded in the Nacha file and available to both the
	// originating and receiving bank. Along with the amount, date, and originating
	// routing number, this can be used to identify the ACH transfer at either bank.
	// ACH trace numbers are not unique, but are
	// [used to correlate returns](https://increase.com/documentation/ach-returns#ach-returns).
	TraceNumber string `json:"trace_number" api:"required"`
	// The Inbound ACH Transfer's identifier.
	TransferID  string                                  `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                  `json:"-" api:"extrafields"`
	JSON        transactionSourceInboundACHTransferJSON `json:"-"`
}

// transactionSourceInboundACHTransferJSON contains the JSON metadata for the
// struct [TransactionSourceInboundACHTransfer]
type transactionSourceInboundACHTransferJSON struct {
	Addenda                            apijson.Field
	Amount                             apijson.Field
	OriginatorCompanyDescriptiveDate   apijson.Field
	OriginatorCompanyDiscretionaryData apijson.Field
	OriginatorCompanyEntryDescription  apijson.Field
	OriginatorCompanyID                apijson.Field
	OriginatorCompanyName              apijson.Field
	ReceiverIDNumber                   apijson.Field
	ReceiverName                       apijson.Field
	TraceNumber                        apijson.Field
	TransferID                         apijson.Field
	raw                                string
	ExtraFields                        map[string]apijson.Field
}

func (r *TransactionSourceInboundACHTransfer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundACHTransferJSON) RawJSON() string {
	return r.raw
}

// Additional information sent from the originator.
type TransactionSourceInboundACHTransferAddenda struct {
	// The type of addendum.
	Category TransactionSourceInboundACHTransferAddendaCategory `json:"category" api:"required"`
	// Unstructured `payment_related_information` passed through by the originator.
	Freeform TransactionSourceInboundACHTransferAddendaFreeform `json:"freeform" api:"required,nullable"`
	JSON     transactionSourceInboundACHTransferAddendaJSON     `json:"-"`
}

// transactionSourceInboundACHTransferAddendaJSON contains the JSON metadata for
// the struct [TransactionSourceInboundACHTransferAddenda]
type transactionSourceInboundACHTransferAddendaJSON struct {
	Category    apijson.Field
	Freeform    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceInboundACHTransferAddenda) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundACHTransferAddendaJSON) RawJSON() string {
	return r.raw
}

// The type of addendum.
type TransactionSourceInboundACHTransferAddendaCategory string

const (
	TransactionSourceInboundACHTransferAddendaCategoryFreeform TransactionSourceInboundACHTransferAddendaCategory = "freeform"
)

func (r TransactionSourceInboundACHTransferAddendaCategory) IsKnown() bool {
	switch r {
	case TransactionSourceInboundACHTransferAddendaCategoryFreeform:
		return true
	}
	return false
}

// Unstructured `payment_related_information` passed through by the originator.
type TransactionSourceInboundACHTransferAddendaFreeform struct {
	// Each entry represents an addendum received from the originator.
	Entries []TransactionSourceInboundACHTransferAddendaFreeformEntry `json:"entries" api:"required"`
	JSON    transactionSourceInboundACHTransferAddendaFreeformJSON    `json:"-"`
}

// transactionSourceInboundACHTransferAddendaFreeformJSON contains the JSON
// metadata for the struct [TransactionSourceInboundACHTransferAddendaFreeform]
type transactionSourceInboundACHTransferAddendaFreeformJSON struct {
	Entries     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceInboundACHTransferAddendaFreeform) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundACHTransferAddendaFreeformJSON) RawJSON() string {
	return r.raw
}

type TransactionSourceInboundACHTransferAddendaFreeformEntry struct {
	// The payment related information passed in the addendum.
	PaymentRelatedInformation string                                                      `json:"payment_related_information" api:"required"`
	JSON                      transactionSourceInboundACHTransferAddendaFreeformEntryJSON `json:"-"`
}

// transactionSourceInboundACHTransferAddendaFreeformEntryJSON contains the JSON
// metadata for the struct
// [TransactionSourceInboundACHTransferAddendaFreeformEntry]
type transactionSourceInboundACHTransferAddendaFreeformEntryJSON struct {
	PaymentRelatedInformation apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *TransactionSourceInboundACHTransferAddendaFreeformEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundACHTransferAddendaFreeformEntryJSON) RawJSON() string {
	return r.raw
}

// An Inbound ACH Transfer Return Intention object. This field will be present in
// the JSON response if and only if `category` is equal to
// `inbound_ach_transfer_return_intention`. An Inbound ACH Transfer Return
// Intention is created when an ACH transfer is initiated at another bank and
// returned by Increase.
type TransactionSourceInboundACHTransferReturnIntention struct {
	// The ID of the Inbound ACH Transfer that is being returned.
	InboundACHTransferID string                                                 `json:"inbound_ach_transfer_id" api:"required"`
	ExtraFields          map[string]interface{}                                 `json:"-" api:"extrafields"`
	JSON                 transactionSourceInboundACHTransferReturnIntentionJSON `json:"-"`
}

// transactionSourceInboundACHTransferReturnIntentionJSON contains the JSON
// metadata for the struct [TransactionSourceInboundACHTransferReturnIntention]
type transactionSourceInboundACHTransferReturnIntentionJSON struct {
	InboundACHTransferID apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *TransactionSourceInboundACHTransferReturnIntention) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundACHTransferReturnIntentionJSON) RawJSON() string {
	return r.raw
}

// An Inbound Check Adjustment object. This field will be present in the JSON
// response if and only if `category` is equal to `inbound_check_adjustment`. An
// Inbound Check Adjustment is created when Increase receives an adjustment for a
// check or return deposited through Check 21.
type TransactionSourceInboundCheckAdjustment struct {
	// The ID of the transaction that was adjusted.
	AdjustedTransactionID string `json:"adjusted_transaction_id" api:"required"`
	// The amount of the check adjustment in USD cents. A positive amount is a credit
	// to your account and a negative amount is a debit.
	Amount int64 `json:"amount" api:"required"`
	// The reason for the adjustment.
	Reason      TransactionSourceInboundCheckAdjustmentReason `json:"reason" api:"required"`
	ExtraFields map[string]interface{}                        `json:"-" api:"extrafields"`
	JSON        transactionSourceInboundCheckAdjustmentJSON   `json:"-"`
}

// transactionSourceInboundCheckAdjustmentJSON contains the JSON metadata for the
// struct [TransactionSourceInboundCheckAdjustment]
type transactionSourceInboundCheckAdjustmentJSON struct {
	AdjustedTransactionID apijson.Field
	Amount                apijson.Field
	Reason                apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *TransactionSourceInboundCheckAdjustment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundCheckAdjustmentJSON) RawJSON() string {
	return r.raw
}

// The reason for the adjustment.
type TransactionSourceInboundCheckAdjustmentReason string

const (
	TransactionSourceInboundCheckAdjustmentReasonLateReturn        TransactionSourceInboundCheckAdjustmentReason = "late_return"
	TransactionSourceInboundCheckAdjustmentReasonWrongPayeeCredit  TransactionSourceInboundCheckAdjustmentReason = "wrong_payee_credit"
	TransactionSourceInboundCheckAdjustmentReasonAdjustedAmount    TransactionSourceInboundCheckAdjustmentReason = "adjusted_amount"
	TransactionSourceInboundCheckAdjustmentReasonNonConformingItem TransactionSourceInboundCheckAdjustmentReason = "non_conforming_item"
	TransactionSourceInboundCheckAdjustmentReasonPaid              TransactionSourceInboundCheckAdjustmentReason = "paid"
	TransactionSourceInboundCheckAdjustmentReasonDuplicateEntry    TransactionSourceInboundCheckAdjustmentReason = "duplicate_entry"
)

func (r TransactionSourceInboundCheckAdjustmentReason) IsKnown() bool {
	switch r {
	case TransactionSourceInboundCheckAdjustmentReasonLateReturn, TransactionSourceInboundCheckAdjustmentReasonWrongPayeeCredit, TransactionSourceInboundCheckAdjustmentReasonAdjustedAmount, TransactionSourceInboundCheckAdjustmentReasonNonConformingItem, TransactionSourceInboundCheckAdjustmentReasonPaid, TransactionSourceInboundCheckAdjustmentReasonDuplicateEntry:
		return true
	}
	return false
}

// An Inbound Check Deposit Return Intention object. This field will be present in
// the JSON response if and only if `category` is equal to
// `inbound_check_deposit_return_intention`. An Inbound Check Deposit Return
// Intention is created when Increase receives an Inbound Check and the User
// requests that it be returned.
type TransactionSourceInboundCheckDepositReturnIntention struct {
	// The identifier of the Checkbook Check object that was deposited.
	CheckbookCheckID string `json:"checkbook_check_id" api:"required,nullable"`
	// The ID of the Inbound Check Deposit that is being returned.
	InboundCheckDepositID string `json:"inbound_check_deposit_id" api:"required"`
	// The identifier of the Check Transfer object that was deposited.
	TransferID  string                                                  `json:"transfer_id" api:"required,nullable"`
	ExtraFields map[string]interface{}                                  `json:"-" api:"extrafields"`
	JSON        transactionSourceInboundCheckDepositReturnIntentionJSON `json:"-"`
}

// transactionSourceInboundCheckDepositReturnIntentionJSON contains the JSON
// metadata for the struct [TransactionSourceInboundCheckDepositReturnIntention]
type transactionSourceInboundCheckDepositReturnIntentionJSON struct {
	CheckbookCheckID      apijson.Field
	InboundCheckDepositID apijson.Field
	TransferID            apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *TransactionSourceInboundCheckDepositReturnIntention) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundCheckDepositReturnIntentionJSON) RawJSON() string {
	return r.raw
}

// An Inbound FedNow Transfer Confirmation object. This field will be present in
// the JSON response if and only if `category` is equal to
// `inbound_fednow_transfer_confirmation`. An Inbound FedNow Transfer Confirmation
// is created when a FedNow transfer is initiated at another bank and received by
// Increase.
type TransactionSourceInboundFednowTransferConfirmation struct {
	// The identifier of the FedNow Transfer that led to this Transaction.
	TransferID  string                                                 `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                                 `json:"-" api:"extrafields"`
	JSON        transactionSourceInboundFednowTransferConfirmationJSON `json:"-"`
}

// transactionSourceInboundFednowTransferConfirmationJSON contains the JSON
// metadata for the struct [TransactionSourceInboundFednowTransferConfirmation]
type transactionSourceInboundFednowTransferConfirmationJSON struct {
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceInboundFednowTransferConfirmation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundFednowTransferConfirmationJSON) RawJSON() string {
	return r.raw
}

// An Inbound FedNow Transfer Return Acknowledgement object. This field will be
// present in the JSON response if and only if `category` is equal to
// `inbound_fednow_transfer_return_acknowledgement`. An Inbound FedNow Transfer
// Return Acknowledgement is created when a return of an Inbound FedNow Transfer
// has been accepted and settled by the FedNow Service.
type TransactionSourceInboundFednowTransferReturnAcknowledgement struct {
	// The identifier of the Inbound FedNow Transfer that was returned.
	InboundFednowTransferID string `json:"inbound_fednow_transfer_id" api:"required"`
	// The reason for the return.
	Reason      TransactionSourceInboundFednowTransferReturnAcknowledgementReason `json:"reason" api:"required"`
	ExtraFields map[string]interface{}                                            `json:"-" api:"extrafields"`
	JSON        transactionSourceInboundFednowTransferReturnAcknowledgementJSON   `json:"-"`
}

// transactionSourceInboundFednowTransferReturnAcknowledgementJSON contains the
// JSON metadata for the struct
// [TransactionSourceInboundFednowTransferReturnAcknowledgement]
type transactionSourceInboundFednowTransferReturnAcknowledgementJSON struct {
	InboundFednowTransferID apijson.Field
	Reason                  apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *TransactionSourceInboundFednowTransferReturnAcknowledgement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundFednowTransferReturnAcknowledgementJSON) RawJSON() string {
	return r.raw
}

// The reason for the return.
type TransactionSourceInboundFednowTransferReturnAcknowledgementReason string

const (
	TransactionSourceInboundFednowTransferReturnAcknowledgementReasonDuplicate       TransactionSourceInboundFednowTransferReturnAcknowledgementReason = "duplicate"
	TransactionSourceInboundFednowTransferReturnAcknowledgementReasonCreditorRequest TransactionSourceInboundFednowTransferReturnAcknowledgementReason = "creditor_request"
	TransactionSourceInboundFednowTransferReturnAcknowledgementReasonWrongAmount     TransactionSourceInboundFednowTransferReturnAcknowledgementReason = "wrong_amount"
	TransactionSourceInboundFednowTransferReturnAcknowledgementReasonUnduePayment    TransactionSourceInboundFednowTransferReturnAcknowledgementReason = "undue_payment"
	TransactionSourceInboundFednowTransferReturnAcknowledgementReasonFraud           TransactionSourceInboundFednowTransferReturnAcknowledgementReason = "fraud"
)

func (r TransactionSourceInboundFednowTransferReturnAcknowledgementReason) IsKnown() bool {
	switch r {
	case TransactionSourceInboundFednowTransferReturnAcknowledgementReasonDuplicate, TransactionSourceInboundFednowTransferReturnAcknowledgementReasonCreditorRequest, TransactionSourceInboundFednowTransferReturnAcknowledgementReasonWrongAmount, TransactionSourceInboundFednowTransferReturnAcknowledgementReasonUnduePayment, TransactionSourceInboundFednowTransferReturnAcknowledgementReasonFraud:
		return true
	}
	return false
}

// An Inbound Real-Time Payments Transfer Confirmation object. This field will be
// present in the JSON response if and only if `category` is equal to
// `inbound_real_time_payments_transfer_confirmation`. An Inbound Real-Time
// Payments Transfer Confirmation is created when a Real-Time Payments transfer is
// initiated at another bank and received by Increase.
type TransactionSourceInboundRealTimePaymentsTransferConfirmation struct {
	// The amount in the minor unit of the transfer's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The name the sender of the transfer specified as the recipient of the transfer.
	CreditorName string `json:"creditor_name" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the transfer's
	// currency. This will always be "USD" for a Real-Time Payments transfer.
	Currency TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency `json:"currency" api:"required"`
	// The account number of the account that sent the transfer.
	DebtorAccountNumber string `json:"debtor_account_number" api:"required"`
	// The name provided by the sender of the transfer.
	DebtorName string `json:"debtor_name" api:"required"`
	// The routing number of the account that sent the transfer.
	DebtorRoutingNumber string `json:"debtor_routing_number" api:"required"`
	// The Real-Time Payments network identification of the transfer.
	TransactionIdentification string `json:"transaction_identification" api:"required"`
	// The identifier of the Real-Time Payments Transfer that led to this Transaction.
	TransferID string `json:"transfer_id" api:"required"`
	// Additional information included with the transfer.
	UnstructuredRemittanceInformation string                                                           `json:"unstructured_remittance_information" api:"required,nullable"`
	ExtraFields                       map[string]interface{}                                           `json:"-" api:"extrafields"`
	JSON                              transactionSourceInboundRealTimePaymentsTransferConfirmationJSON `json:"-"`
}

// transactionSourceInboundRealTimePaymentsTransferConfirmationJSON contains the
// JSON metadata for the struct
// [TransactionSourceInboundRealTimePaymentsTransferConfirmation]
type transactionSourceInboundRealTimePaymentsTransferConfirmationJSON struct {
	Amount                            apijson.Field
	CreditorName                      apijson.Field
	Currency                          apijson.Field
	DebtorAccountNumber               apijson.Field
	DebtorName                        apijson.Field
	DebtorRoutingNumber               apijson.Field
	TransactionIdentification         apijson.Field
	TransferID                        apijson.Field
	UnstructuredRemittanceInformation apijson.Field
	raw                               string
	ExtraFields                       map[string]apijson.Field
}

func (r *TransactionSourceInboundRealTimePaymentsTransferConfirmation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundRealTimePaymentsTransferConfirmationJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the transfer's
// currency. This will always be "USD" for a Real-Time Payments transfer.
type TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency string

const (
	TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrencyUsd TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency = "USD"
)

func (r TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrencyUsd:
		return true
	}
	return false
}

// An Inbound Wire Reversal object. This field will be present in the JSON response
// if and only if `category` is equal to `inbound_wire_reversal`. An Inbound Wire
// Reversal represents a reversal of a wire transfer that was initiated via
// Increase. The other bank is sending the money back. This most often happens when
// the original destination account details were incorrect.
type TransactionSourceInboundWireReversal struct {
	// The amount that was reversed in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the reversal was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The debtor's routing number.
	DebtorRoutingNumber string `json:"debtor_routing_number" api:"required,nullable"`
	// The description on the reversal message from Fedwire, set by the reversing bank.
	Description string `json:"description" api:"required"`
	// The Fedwire cycle date for the wire reversal. The "Fedwire day" begins at 9:00
	// PM Eastern Time on the evening before the `cycle date`.
	InputCycleDate time.Time `json:"input_cycle_date" api:"required" format:"date"`
	// The Fedwire transaction identifier.
	InputMessageAccountabilityData string `json:"input_message_accountability_data" api:"required"`
	// The Fedwire sequence number.
	InputSequenceNumber string `json:"input_sequence_number" api:"required"`
	// The Fedwire input source identifier.
	InputSource string `json:"input_source" api:"required"`
	// The sending bank's identifier for the reversal.
	InstructionIdentification string `json:"instruction_identification" api:"required,nullable"`
	// Additional information about the reason for the reversal.
	ReturnReasonAdditionalInformation string `json:"return_reason_additional_information" api:"required,nullable"`
	// A code provided by the sending bank giving a reason for the reversal. The common
	// return reason codes are
	// [documented here](/documentation/wire-reversals#reversal-reason-codes).
	ReturnReasonCode string `json:"return_reason_code" api:"required,nullable"`
	// An Increase-generated description of the `return_reason_code`.
	ReturnReasonCodeDescription string `json:"return_reason_code_description" api:"required,nullable"`
	// The ID for the Transaction associated with the transfer reversal.
	TransactionID string `json:"transaction_id" api:"required"`
	// The ID for the Wire Transfer that is being reversed.
	WireTransferID string                                   `json:"wire_transfer_id" api:"required"`
	ExtraFields    map[string]interface{}                   `json:"-" api:"extrafields"`
	JSON           transactionSourceInboundWireReversalJSON `json:"-"`
}

// transactionSourceInboundWireReversalJSON contains the JSON metadata for the
// struct [TransactionSourceInboundWireReversal]
type transactionSourceInboundWireReversalJSON struct {
	Amount                            apijson.Field
	CreatedAt                         apijson.Field
	DebtorRoutingNumber               apijson.Field
	Description                       apijson.Field
	InputCycleDate                    apijson.Field
	InputMessageAccountabilityData    apijson.Field
	InputSequenceNumber               apijson.Field
	InputSource                       apijson.Field
	InstructionIdentification         apijson.Field
	ReturnReasonAdditionalInformation apijson.Field
	ReturnReasonCode                  apijson.Field
	ReturnReasonCodeDescription       apijson.Field
	TransactionID                     apijson.Field
	WireTransferID                    apijson.Field
	raw                               string
	ExtraFields                       map[string]apijson.Field
}

func (r *TransactionSourceInboundWireReversal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundWireReversalJSON) RawJSON() string {
	return r.raw
}

// An Inbound Wire Transfer Intention object. This field will be present in the
// JSON response if and only if `category` is equal to `inbound_wire_transfer`. An
// Inbound Wire Transfer Intention is created when a wire transfer is initiated at
// another bank and received by Increase.
type TransactionSourceInboundWireTransfer struct {
	// The amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// A free-form address field set by the sender.
	CreditorAddressLine1 string `json:"creditor_address_line1" api:"required,nullable"`
	// A free-form address field set by the sender.
	CreditorAddressLine2 string `json:"creditor_address_line2" api:"required,nullable"`
	// A free-form address field set by the sender.
	CreditorAddressLine3 string `json:"creditor_address_line3" api:"required,nullable"`
	// A name set by the sender.
	CreditorName string `json:"creditor_name" api:"required,nullable"`
	// A free-form address field set by the sender.
	DebtorAddressLine1 string `json:"debtor_address_line1" api:"required,nullable"`
	// A free-form address field set by the sender.
	DebtorAddressLine2 string `json:"debtor_address_line2" api:"required,nullable"`
	// A free-form address field set by the sender.
	DebtorAddressLine3 string `json:"debtor_address_line3" api:"required,nullable"`
	// A name set by the sender.
	DebtorName string `json:"debtor_name" api:"required,nullable"`
	// An Increase-constructed description of the transfer.
	Description string `json:"description" api:"required"`
	// A free-form reference string set by the sender, to help identify the transfer.
	EndToEndIdentification string `json:"end_to_end_identification" api:"required,nullable"`
	// A unique identifier available to the originating and receiving banks, commonly
	// abbreviated as IMAD. It is created when the wire is submitted to the Fedwire
	// service and is helpful when debugging wires with the originating bank.
	InputMessageAccountabilityData string `json:"input_message_accountability_data" api:"required,nullable"`
	// The American Bankers' Association (ABA) routing number of the bank that sent the
	// wire.
	InstructingAgentRoutingNumber string `json:"instructing_agent_routing_number" api:"required,nullable"`
	// A free-form instruction for the receiving bank set by the sender.
	InstructionForCreditorAgent string `json:"instruction_for_creditor_agent" api:"required,nullable"`
	// The sending bank's identifier for the wire transfer.
	InstructionIdentification string `json:"instruction_identification" api:"required,nullable"`
	// The reason for the wire transfer, as set by the sender.
	Purpose string `json:"purpose" api:"required,nullable"`
	// The ID of the Inbound Wire Transfer object that resulted in this Transaction.
	TransferID string `json:"transfer_id" api:"required"`
	// The Unique End-to-end Transaction Reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the transfer.
	UniqueEndToEndTransactionReference string `json:"unique_end_to_end_transaction_reference" api:"required,nullable"`
	// A free-form message set by the sender.
	UnstructuredRemittanceInformation string                                   `json:"unstructured_remittance_information" api:"required,nullable"`
	ExtraFields                       map[string]interface{}                   `json:"-" api:"extrafields"`
	JSON                              transactionSourceInboundWireTransferJSON `json:"-"`
}

// transactionSourceInboundWireTransferJSON contains the JSON metadata for the
// struct [TransactionSourceInboundWireTransfer]
type transactionSourceInboundWireTransferJSON struct {
	Amount                             apijson.Field
	CreditorAddressLine1               apijson.Field
	CreditorAddressLine2               apijson.Field
	CreditorAddressLine3               apijson.Field
	CreditorName                       apijson.Field
	DebtorAddressLine1                 apijson.Field
	DebtorAddressLine2                 apijson.Field
	DebtorAddressLine3                 apijson.Field
	DebtorName                         apijson.Field
	Description                        apijson.Field
	EndToEndIdentification             apijson.Field
	InputMessageAccountabilityData     apijson.Field
	InstructingAgentRoutingNumber      apijson.Field
	InstructionForCreditorAgent        apijson.Field
	InstructionIdentification          apijson.Field
	Purpose                            apijson.Field
	TransferID                         apijson.Field
	UniqueEndToEndTransactionReference apijson.Field
	UnstructuredRemittanceInformation  apijson.Field
	raw                                string
	ExtraFields                        map[string]apijson.Field
}

func (r *TransactionSourceInboundWireTransfer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundWireTransferJSON) RawJSON() string {
	return r.raw
}

// An Inbound Wire Transfer Reversal Intention object. This field will be present
// in the JSON response if and only if `category` is equal to
// `inbound_wire_transfer_reversal`. An Inbound Wire Transfer Reversal Intention is
// created when Increase has received a wire and the User requests that it be
// reversed.
type TransactionSourceInboundWireTransferReversal struct {
	// The ID of the Inbound Wire Transfer that is being reversed.
	InboundWireTransferID string                                           `json:"inbound_wire_transfer_id" api:"required"`
	ExtraFields           map[string]interface{}                           `json:"-" api:"extrafields"`
	JSON                  transactionSourceInboundWireTransferReversalJSON `json:"-"`
}

// transactionSourceInboundWireTransferReversalJSON contains the JSON metadata for
// the struct [TransactionSourceInboundWireTransferReversal]
type transactionSourceInboundWireTransferReversalJSON struct {
	InboundWireTransferID apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *TransactionSourceInboundWireTransferReversal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInboundWireTransferReversalJSON) RawJSON() string {
	return r.raw
}

// An Interest Payment object. This field will be present in the JSON response if
// and only if `category` is equal to `interest_payment`. An Interest Payment
// represents a payment of interest on an account. Interest is usually paid
// monthly.
type TransactionSourceInterestPayment struct {
	// The account on which the interest was accrued.
	AccruedOnAccountID string `json:"accrued_on_account_id" api:"required"`
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
	// currency.
	Currency TransactionSourceInterestPaymentCurrency `json:"currency" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the end of the
	// period this payment covers. This is the last second of the month, 23:59:59 UTC,
	// and the period includes it.
	PeriodEnd time.Time `json:"period_end" api:"required" format:"date-time"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the start of the
	// period this payment covers. Periods are calendar months in UTC, so this is
	// midnight UTC on the first of the month.
	PeriodStart time.Time                            `json:"period_start" api:"required" format:"date-time"`
	ExtraFields map[string]interface{}               `json:"-" api:"extrafields"`
	JSON        transactionSourceInterestPaymentJSON `json:"-"`
}

// transactionSourceInterestPaymentJSON contains the JSON metadata for the struct
// [TransactionSourceInterestPayment]
type transactionSourceInterestPaymentJSON struct {
	AccruedOnAccountID apijson.Field
	Amount             apijson.Field
	Currency           apijson.Field
	PeriodEnd          apijson.Field
	PeriodStart        apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSourceInterestPayment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInterestPaymentJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceInterestPaymentCurrency string

const (
	TransactionSourceInterestPaymentCurrencyUsd TransactionSourceInterestPaymentCurrency = "USD"
)

func (r TransactionSourceInterestPaymentCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceInterestPaymentCurrencyUsd:
		return true
	}
	return false
}

// An Internal Source object. This field will be present in the JSON response if
// and only if `category` is equal to `internal_source`. A transaction between the
// user and Increase. See the `reason` attribute for more information.
type TransactionSourceInternalSource struct {
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
	// currency.
	Currency TransactionSourceInternalSourceCurrency `json:"currency" api:"required"`
	// An Internal Source is a transaction between you and Increase. This describes the
	// reason for the transaction.
	Reason      TransactionSourceInternalSourceReason `json:"reason" api:"required"`
	ExtraFields map[string]interface{}                `json:"-" api:"extrafields"`
	JSON        transactionSourceInternalSourceJSON   `json:"-"`
}

// transactionSourceInternalSourceJSON contains the JSON metadata for the struct
// [TransactionSourceInternalSource]
type transactionSourceInternalSourceJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	Reason      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceInternalSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceInternalSourceJSON) RawJSON() string {
	return r.raw
}

// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceInternalSourceCurrency string

const (
	TransactionSourceInternalSourceCurrencyUsd TransactionSourceInternalSourceCurrency = "USD"
)

func (r TransactionSourceInternalSourceCurrency) IsKnown() bool {
	switch r {
	case TransactionSourceInternalSourceCurrencyUsd:
		return true
	}
	return false
}

// An Internal Source is a transaction between you and Increase. This describes the
// reason for the transaction.
type TransactionSourceInternalSourceReason string

const (
	TransactionSourceInternalSourceReasonAccountClosure                    TransactionSourceInternalSourceReason = "account_closure"
	TransactionSourceInternalSourceReasonAccountRevenuePaymentDistribution TransactionSourceInternalSourceReason = "account_revenue_payment_distribution"
	TransactionSourceInternalSourceReasonBankDrawnCheck                    TransactionSourceInternalSourceReason = "bank_drawn_check"
	TransactionSourceInternalSourceReasonBankDrawnCheckCredit              TransactionSourceInternalSourceReason = "bank_drawn_check_credit"
	TransactionSourceInternalSourceReasonBankMigration                     TransactionSourceInternalSourceReason = "bank_migration"
	TransactionSourceInternalSourceReasonCheckAdjustment                   TransactionSourceInternalSourceReason = "check_adjustment"
	TransactionSourceInternalSourceReasonCollectionPayment                 TransactionSourceInternalSourceReason = "collection_payment"
	TransactionSourceInternalSourceReasonCollectionReceivable              TransactionSourceInternalSourceReason = "collection_receivable"
	TransactionSourceInternalSourceReasonDishonoredACHReturn               TransactionSourceInternalSourceReason = "dishonored_ach_return"
	TransactionSourceInternalSourceReasonEmpyrealAdjustment                TransactionSourceInternalSourceReason = "empyreal_adjustment"
	TransactionSourceInternalSourceReasonError                             TransactionSourceInternalSourceReason = "error"
	TransactionSourceInternalSourceReasonErrorCorrection                   TransactionSourceInternalSourceReason = "error_correction"
	TransactionSourceInternalSourceReasonFees                              TransactionSourceInternalSourceReason = "fees"
	TransactionSourceInternalSourceReasonGeneralLedgerTransfer             TransactionSourceInternalSourceReason = "general_ledger_transfer"
	TransactionSourceInternalSourceReasonInterest                          TransactionSourceInternalSourceReason = "interest"
	TransactionSourceInternalSourceReasonNegativeBalanceForgiveness        TransactionSourceInternalSourceReason = "negative_balance_forgiveness"
	TransactionSourceInternalSourceReasonSampleFunds                       TransactionSourceInternalSourceReason = "sample_funds"
	TransactionSourceInternalSourceReasonSampleFundsReturn                 TransactionSourceInternalSourceReason = "sample_funds_return"
)

func (r TransactionSourceInternalSourceReason) IsKnown() bool {
	switch r {
	case TransactionSourceInternalSourceReasonAccountClosure, TransactionSourceInternalSourceReasonAccountRevenuePaymentDistribution, TransactionSourceInternalSourceReasonBankDrawnCheck, TransactionSourceInternalSourceReasonBankDrawnCheckCredit, TransactionSourceInternalSourceReasonBankMigration, TransactionSourceInternalSourceReasonCheckAdjustment, TransactionSourceInternalSourceReasonCollectionPayment, TransactionSourceInternalSourceReasonCollectionReceivable, TransactionSourceInternalSourceReasonDishonoredACHReturn, TransactionSourceInternalSourceReasonEmpyrealAdjustment, TransactionSourceInternalSourceReasonError, TransactionSourceInternalSourceReasonErrorCorrection, TransactionSourceInternalSourceReasonFees, TransactionSourceInternalSourceReasonGeneralLedgerTransfer, TransactionSourceInternalSourceReasonInterest, TransactionSourceInternalSourceReasonNegativeBalanceForgiveness, TransactionSourceInternalSourceReasonSampleFunds, TransactionSourceInternalSourceReasonSampleFundsReturn:
		return true
	}
	return false
}

// A Loan Distribution object. This field will be present in the JSON response if
// and only if `category` is equal to `loan_distribution`. A Loan Distribution
// returns collected funds on purchased receivables to the owner of those
// receivables.
type TransactionSourceLoanDistribution struct {
	// The Loan Distribution identifier.
	ID string `json:"id" api:"required"`
	// The amount of the distribution in the minor unit of the currency. For dollars,
	// this is cents.
	Amount int64 `json:"amount" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Loan Distribution was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The identifier of the Account the funds were distributed to.
	DestinationAccountID string `json:"destination_account_id" api:"required"`
	// The identifier of the loan Account the distribution relates to.
	LoanAccountID string `json:"loan_account_id" api:"required"`
	// The identifier of the Transaction created on the destination Account.
	TransactionID string `json:"transaction_id" api:"required,nullable"`
	// A constant representing the object's type. For this resource it will always be
	// `loan_distribution`.
	Type        TransactionSourceLoanDistributionType `json:"type" api:"required"`
	ExtraFields map[string]interface{}                `json:"-" api:"extrafields"`
	JSON        transactionSourceLoanDistributionJSON `json:"-"`
}

// transactionSourceLoanDistributionJSON contains the JSON metadata for the struct
// [TransactionSourceLoanDistribution]
type transactionSourceLoanDistributionJSON struct {
	ID                   apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	DestinationAccountID apijson.Field
	LoanAccountID        apijson.Field
	TransactionID        apijson.Field
	Type                 apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *TransactionSourceLoanDistribution) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceLoanDistributionJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `loan_distribution`.
type TransactionSourceLoanDistributionType string

const (
	TransactionSourceLoanDistributionTypeLoanDistribution TransactionSourceLoanDistributionType = "loan_distribution"
)

func (r TransactionSourceLoanDistributionType) IsKnown() bool {
	switch r {
	case TransactionSourceLoanDistributionTypeLoanDistribution:
		return true
	}
	return false
}

// A Loan Purchase Offer Purchase object. This field will be present in the JSON
// response if and only if `category` is equal to `loan_purchase`. A Loan Purchase
// Offer Purchase is created when a Loan Purchase Offer is purchased. Increase
// moves the funds out of the source Account.
type TransactionSourceLoanPurchase struct {
	// The identifier of the Loan Purchase Offer that was purchased.
	LoanPurchaseOfferID string `json:"loan_purchase_offer_id" api:"required"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the Loan Purchase Offer was purchased.
	PurchasedAt time.Time `json:"purchased_at" api:"required" format:"date-time"`
	// The identifier of the Account that funded the purchase.
	SourceAccountID string `json:"source_account_id" api:"required"`
	// The identifier of the Transaction created on the source Account.
	TransactionID string                            `json:"transaction_id" api:"required"`
	ExtraFields   map[string]interface{}            `json:"-" api:"extrafields"`
	JSON          transactionSourceLoanPurchaseJSON `json:"-"`
}

// transactionSourceLoanPurchaseJSON contains the JSON metadata for the struct
// [TransactionSourceLoanPurchase]
type transactionSourceLoanPurchaseJSON struct {
	LoanPurchaseOfferID apijson.Field
	PurchasedAt         apijson.Field
	SourceAccountID     apijson.Field
	TransactionID       apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *TransactionSourceLoanPurchase) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceLoanPurchaseJSON) RawJSON() string {
	return r.raw
}

// If the category of this object is equal to `other`, this field will contain an
// empty object, otherwise it will contain null.
type TransactionSourceOther struct {
	JSON transactionSourceOtherJSON `json:"-"`
}

// transactionSourceOtherJSON contains the JSON metadata for the struct
// [TransactionSourceOther]
type transactionSourceOtherJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceOther) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceOtherJSON) RawJSON() string {
	return r.raw
}

// A Real-Time Payments Transfer Acknowledgement object. This field will be present
// in the JSON response if and only if `category` is equal to
// `real_time_payments_transfer_acknowledgement`. A Real-Time Payments Transfer
// Acknowledgement is created when a Real-Time Payments Transfer sent from Increase
// is acknowledged by the receiving bank.
type TransactionSourceRealTimePaymentsTransferAcknowledgement struct {
	// The destination account number.
	AccountNumber string `json:"account_number" api:"required"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN).
	RoutingNumber string `json:"routing_number" api:"required"`
	// The identifier of the Real-Time Payments Transfer that led to this Transaction.
	TransferID string `json:"transfer_id" api:"required"`
	// Unstructured information that will show on the recipient's bank statement.
	UnstructuredRemittanceInformation string                                                       `json:"unstructured_remittance_information" api:"required"`
	ExtraFields                       map[string]interface{}                                       `json:"-" api:"extrafields"`
	JSON                              transactionSourceRealTimePaymentsTransferAcknowledgementJSON `json:"-"`
}

// transactionSourceRealTimePaymentsTransferAcknowledgementJSON contains the JSON
// metadata for the struct
// [TransactionSourceRealTimePaymentsTransferAcknowledgement]
type transactionSourceRealTimePaymentsTransferAcknowledgementJSON struct {
	AccountNumber                     apijson.Field
	Amount                            apijson.Field
	RoutingNumber                     apijson.Field
	TransferID                        apijson.Field
	UnstructuredRemittanceInformation apijson.Field
	raw                               string
	ExtraFields                       map[string]apijson.Field
}

func (r *TransactionSourceRealTimePaymentsTransferAcknowledgement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceRealTimePaymentsTransferAcknowledgementJSON) RawJSON() string {
	return r.raw
}

// A Sample Funds object. This field will be present in the JSON response if and
// only if `category` is equal to `sample_funds`. Sample funds for testing
// purposes.
type TransactionSourceSampleFunds struct {
	// Where the sample funds came from.
	Originator  string                           `json:"originator" api:"required"`
	ExtraFields map[string]interface{}           `json:"-" api:"extrafields"`
	JSON        transactionSourceSampleFundsJSON `json:"-"`
}

// transactionSourceSampleFundsJSON contains the JSON metadata for the struct
// [TransactionSourceSampleFunds]
type transactionSourceSampleFundsJSON struct {
	Originator  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceSampleFunds) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceSampleFundsJSON) RawJSON() string {
	return r.raw
}

// A SEPA Instant Transfer Acceptance object. This field will be present in the
// JSON response if and only if `category` is equal to
// `sepa_instant_transfer_acceptance`. A SEPA Instant Transfer Acceptance is
// created when a SEPA Instant Transfer sent from Increase is accepted by the
// recipient's bank.
type TransactionSourceSepaInstantTransferAcceptance struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the recipient's bank accepted the transfer.
	AcceptedAt time.Time `json:"accepted_at" api:"required" format:"date-time"`
	// The transfer amount in USD cents.
	SettlementAmount int64                                              `json:"settlement_amount" api:"required"`
	ExtraFields      map[string]interface{}                             `json:"-" api:"extrafields"`
	JSON             transactionSourceSepaInstantTransferAcceptanceJSON `json:"-"`
}

// transactionSourceSepaInstantTransferAcceptanceJSON contains the JSON metadata
// for the struct [TransactionSourceSepaInstantTransferAcceptance]
type transactionSourceSepaInstantTransferAcceptanceJSON struct {
	AcceptedAt       apijson.Field
	SettlementAmount apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *TransactionSourceSepaInstantTransferAcceptance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceSepaInstantTransferAcceptanceJSON) RawJSON() string {
	return r.raw
}

// A Swift Transfer Intention object. This field will be present in the JSON
// response if and only if `category` is equal to `swift_transfer_intention`. A
// Swift Transfer initiated via Increase.
type TransactionSourceSwiftTransferIntention struct {
	// The identifier of the Swift Transfer that led to this Transaction.
	TransferID  string                                      `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                      `json:"-" api:"extrafields"`
	JSON        transactionSourceSwiftTransferIntentionJSON `json:"-"`
}

// transactionSourceSwiftTransferIntentionJSON contains the JSON metadata for the
// struct [TransactionSourceSwiftTransferIntention]
type transactionSourceSwiftTransferIntentionJSON struct {
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceSwiftTransferIntention) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceSwiftTransferIntentionJSON) RawJSON() string {
	return r.raw
}

// A Swift Transfer Return object. This field will be present in the JSON response
// if and only if `category` is equal to `swift_transfer_return`. A Swift Transfer
// Return is created when a Swift Transfer is returned by the receiving bank.
type TransactionSourceSwiftTransferReturn struct {
	// The identifier of the Swift Transfer that led to this Transaction.
	TransferID  string                                   `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                   `json:"-" api:"extrafields"`
	JSON        transactionSourceSwiftTransferReturnJSON `json:"-"`
}

// transactionSourceSwiftTransferReturnJSON contains the JSON metadata for the
// struct [TransactionSourceSwiftTransferReturn]
type transactionSourceSwiftTransferReturnJSON struct {
	TransferID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionSourceSwiftTransferReturn) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceSwiftTransferReturnJSON) RawJSON() string {
	return r.raw
}

// An UK Faster Payment System Transfer Acceptance object. This field will be
// present in the JSON response if and only if `category` is equal to
// `uk_faster_payment_system_transfer_acceptance`. A UK Faster Payment System
// Transfer Acceptance is created when a UK Faster Payment System Transfer sent
// from Increase is accepted by the recipient's bank.
type TransactionSourceUkFasterPaymentSystemTransferAcceptance struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the recipient's bank accepted the transfer.
	AcceptedAt time.Time `json:"accepted_at" api:"required" format:"date-time"`
	// The transfer amount in USD cents.
	SettlementAmount int64                                                        `json:"settlement_amount" api:"required"`
	ExtraFields      map[string]interface{}                                       `json:"-" api:"extrafields"`
	JSON             transactionSourceUkFasterPaymentSystemTransferAcceptanceJSON `json:"-"`
}

// transactionSourceUkFasterPaymentSystemTransferAcceptanceJSON contains the JSON
// metadata for the struct
// [TransactionSourceUkFasterPaymentSystemTransferAcceptance]
type transactionSourceUkFasterPaymentSystemTransferAcceptanceJSON struct {
	AcceptedAt       apijson.Field
	SettlementAmount apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *TransactionSourceUkFasterPaymentSystemTransferAcceptance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceUkFasterPaymentSystemTransferAcceptanceJSON) RawJSON() string {
	return r.raw
}

// An UK Faster Payment System Transfer Return object. This field will be present
// in the JSON response if and only if `category` is equal to
// `uk_faster_payment_system_transfer_return`. A UK Faster Payment System Transfer
// Return is created when a UK Faster Payment System Transfer sent from Increase is
// returned by the recipient's bank after it was accepted.
type TransactionSourceUkFasterPaymentSystemTransferReturn struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// the recipient's bank returned the transfer.
	ReturnedAt time.Time `json:"returned_at" api:"required" format:"date-time"`
	// The returned amount in USD cents.
	SettlementAmount int64                                                    `json:"settlement_amount" api:"required"`
	ExtraFields      map[string]interface{}                                   `json:"-" api:"extrafields"`
	JSON             transactionSourceUkFasterPaymentSystemTransferReturnJSON `json:"-"`
}

// transactionSourceUkFasterPaymentSystemTransferReturnJSON contains the JSON
// metadata for the struct [TransactionSourceUkFasterPaymentSystemTransferReturn]
type transactionSourceUkFasterPaymentSystemTransferReturnJSON struct {
	ReturnedAt       apijson.Field
	SettlementAmount apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *TransactionSourceUkFasterPaymentSystemTransferReturn) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceUkFasterPaymentSystemTransferReturnJSON) RawJSON() string {
	return r.raw
}

// A Wire Transfer Intention object. This field will be present in the JSON
// response if and only if `category` is equal to `wire_transfer_intention`. A Wire
// Transfer initiated via Increase and sent to a different bank.
type TransactionSourceWireTransferIntention struct {
	// The destination account number.
	AccountNumber string `json:"account_number" api:"required"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount" api:"required"`
	// The message that will show on the recipient's bank statement.
	MessageToRecipient string `json:"message_to_recipient" api:"required"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN).
	RoutingNumber string `json:"routing_number" api:"required"`
	// The identifier of the Wire Transfer that led to this Transaction.
	TransferID  string                                     `json:"transfer_id" api:"required"`
	ExtraFields map[string]interface{}                     `json:"-" api:"extrafields"`
	JSON        transactionSourceWireTransferIntentionJSON `json:"-"`
}

// transactionSourceWireTransferIntentionJSON contains the JSON metadata for the
// struct [TransactionSourceWireTransferIntention]
type transactionSourceWireTransferIntentionJSON struct {
	AccountNumber      apijson.Field
	Amount             apijson.Field
	MessageToRecipient apijson.Field
	RoutingNumber      apijson.Field
	TransferID         apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSourceWireTransferIntention) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSourceWireTransferIntentionJSON) RawJSON() string {
	return r.raw
}

// A constant representing the object's type. For this resource it will always be
// `transaction`.
type TransactionType string

const (
	TransactionTypeTransaction TransactionType = "transaction"
)

func (r TransactionType) IsKnown() bool {
	switch r {
	case TransactionTypeTransaction:
		return true
	}
	return false
}

type TransactionListParams struct {
	// Filter Transactions for those belonging to the specified Account.
	AccountID param.Field[string]                         `query:"account_id"`
	Category  param.Field[TransactionListParamsCategory]  `query:"category"`
	CreatedAt param.Field[TransactionListParamsCreatedAt] `query:"created_at"`
	// Return the page of entries after this one.
	Cursor param.Field[string] `query:"cursor"`
	// Limit the size of the list that is returned. The default (and maximum) is 100
	// objects.
	//
	// Defaults to `100`.
	Limit param.Field[int64] `query:"limit"`
	// Filter Transactions for those belonging to the specified route. This could be a
	// Card ID or an Account Number ID.
	RouteID param.Field[string] `query:"route_id"`
}

// URLQuery serializes [TransactionListParams]'s query parameters as `url.Values`.
func (r TransactionListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type TransactionListParamsCategory struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In param.Field[[]TransactionListParamsCategoryIn] `query:"in"`
}

// URLQuery serializes [TransactionListParamsCategory]'s query parameters as
// `url.Values`.
func (r TransactionListParamsCategory) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type TransactionListParamsCategoryIn string

const (
	TransactionListParamsCategoryInAccountTransferIntention                    TransactionListParamsCategoryIn = "account_transfer_intention"
	TransactionListParamsCategoryInACHTransferIntention                        TransactionListParamsCategoryIn = "ach_transfer_intention"
	TransactionListParamsCategoryInACHTransferRejection                        TransactionListParamsCategoryIn = "ach_transfer_rejection"
	TransactionListParamsCategoryInACHTransferReturn                           TransactionListParamsCategoryIn = "ach_transfer_return"
	TransactionListParamsCategoryInCashbackPayment                             TransactionListParamsCategoryIn = "cashback_payment"
	TransactionListParamsCategoryInCardDisputeAcceptance                       TransactionListParamsCategoryIn = "card_dispute_acceptance"
	TransactionListParamsCategoryInCardDisputeFinancial                        TransactionListParamsCategoryIn = "card_dispute_financial"
	TransactionListParamsCategoryInCardDisputeProvisionalCredit                TransactionListParamsCategoryIn = "card_dispute_provisional_credit"
	TransactionListParamsCategoryInCardDisputeLoss                             TransactionListParamsCategoryIn = "card_dispute_loss"
	TransactionListParamsCategoryInCardRefund                                  TransactionListParamsCategoryIn = "card_refund"
	TransactionListParamsCategoryInCardSettlement                              TransactionListParamsCategoryIn = "card_settlement"
	TransactionListParamsCategoryInCardFinancial                               TransactionListParamsCategoryIn = "card_financial"
	TransactionListParamsCategoryInCardRevenuePayment                          TransactionListParamsCategoryIn = "card_revenue_payment"
	TransactionListParamsCategoryInCheckDepositAcceptance                      TransactionListParamsCategoryIn = "check_deposit_acceptance"
	TransactionListParamsCategoryInCheckDepositReturn                          TransactionListParamsCategoryIn = "check_deposit_return"
	TransactionListParamsCategoryInFednowTransferAcknowledgement               TransactionListParamsCategoryIn = "fednow_transfer_acknowledgement"
	TransactionListParamsCategoryInFednowTransferReturn                        TransactionListParamsCategoryIn = "fednow_transfer_return"
	TransactionListParamsCategoryInCheckTransferDeposit                        TransactionListParamsCategoryIn = "check_transfer_deposit"
	TransactionListParamsCategoryInFeePayment                                  TransactionListParamsCategoryIn = "fee_payment"
	TransactionListParamsCategoryInInboundACHTransfer                          TransactionListParamsCategoryIn = "inbound_ach_transfer"
	TransactionListParamsCategoryInInboundACHTransferReturnIntention           TransactionListParamsCategoryIn = "inbound_ach_transfer_return_intention"
	TransactionListParamsCategoryInInboundCheckDepositReturnIntention          TransactionListParamsCategoryIn = "inbound_check_deposit_return_intention"
	TransactionListParamsCategoryInInboundCheckAdjustment                      TransactionListParamsCategoryIn = "inbound_check_adjustment"
	TransactionListParamsCategoryInInboundFednowTransferConfirmation           TransactionListParamsCategoryIn = "inbound_fednow_transfer_confirmation"
	TransactionListParamsCategoryInInboundFednowTransferReturnAcknowledgement  TransactionListParamsCategoryIn = "inbound_fednow_transfer_return_acknowledgement"
	TransactionListParamsCategoryInInboundRealTimePaymentsTransferConfirmation TransactionListParamsCategoryIn = "inbound_real_time_payments_transfer_confirmation"
	TransactionListParamsCategoryInInboundWireReversal                         TransactionListParamsCategoryIn = "inbound_wire_reversal"
	TransactionListParamsCategoryInInboundWireTransfer                         TransactionListParamsCategoryIn = "inbound_wire_transfer"
	TransactionListParamsCategoryInInboundWireTransferReversal                 TransactionListParamsCategoryIn = "inbound_wire_transfer_reversal"
	TransactionListParamsCategoryInInterestPayment                             TransactionListParamsCategoryIn = "interest_payment"
	TransactionListParamsCategoryInInternalSource                              TransactionListParamsCategoryIn = "internal_source"
	TransactionListParamsCategoryInRealTimePaymentsTransferAcknowledgement     TransactionListParamsCategoryIn = "real_time_payments_transfer_acknowledgement"
	TransactionListParamsCategoryInSampleFunds                                 TransactionListParamsCategoryIn = "sample_funds"
	TransactionListParamsCategoryInWireTransferIntention                       TransactionListParamsCategoryIn = "wire_transfer_intention"
	TransactionListParamsCategoryInSwiftTransferIntention                      TransactionListParamsCategoryIn = "swift_transfer_intention"
	TransactionListParamsCategoryInSwiftTransferReturn                         TransactionListParamsCategoryIn = "swift_transfer_return"
	TransactionListParamsCategoryInCardPushTransferAcceptance                  TransactionListParamsCategoryIn = "card_push_transfer_acceptance"
	TransactionListParamsCategoryInAccountRevenuePayment                       TransactionListParamsCategoryIn = "account_revenue_payment"
	TransactionListParamsCategoryInBlockchainOnrampTransferIntention           TransactionListParamsCategoryIn = "blockchain_onramp_transfer_intention"
	TransactionListParamsCategoryInBlockchainOfframpTransferSettlement         TransactionListParamsCategoryIn = "blockchain_offramp_transfer_settlement"
	TransactionListParamsCategoryInUkFasterPaymentSystemTransferAcceptance     TransactionListParamsCategoryIn = "uk_faster_payment_system_transfer_acceptance"
	TransactionListParamsCategoryInSepaInstantTransferAcceptance               TransactionListParamsCategoryIn = "sepa_instant_transfer_acceptance"
	TransactionListParamsCategoryInUkFasterPaymentSystemTransferReturn         TransactionListParamsCategoryIn = "uk_faster_payment_system_transfer_return"
	TransactionListParamsCategoryInLoanPurchase                                TransactionListParamsCategoryIn = "loan_purchase"
	TransactionListParamsCategoryInLoanDistribution                            TransactionListParamsCategoryIn = "loan_distribution"
	TransactionListParamsCategoryInLoanDraw                                    TransactionListParamsCategoryIn = "loan_draw"
	TransactionListParamsCategoryInLoanPayment                                 TransactionListParamsCategoryIn = "loan_payment"
	TransactionListParamsCategoryInOther                                       TransactionListParamsCategoryIn = "other"
)

func (r TransactionListParamsCategoryIn) IsKnown() bool {
	switch r {
	case TransactionListParamsCategoryInAccountTransferIntention, TransactionListParamsCategoryInACHTransferIntention, TransactionListParamsCategoryInACHTransferRejection, TransactionListParamsCategoryInACHTransferReturn, TransactionListParamsCategoryInCashbackPayment, TransactionListParamsCategoryInCardDisputeAcceptance, TransactionListParamsCategoryInCardDisputeFinancial, TransactionListParamsCategoryInCardDisputeProvisionalCredit, TransactionListParamsCategoryInCardDisputeLoss, TransactionListParamsCategoryInCardRefund, TransactionListParamsCategoryInCardSettlement, TransactionListParamsCategoryInCardFinancial, TransactionListParamsCategoryInCardRevenuePayment, TransactionListParamsCategoryInCheckDepositAcceptance, TransactionListParamsCategoryInCheckDepositReturn, TransactionListParamsCategoryInFednowTransferAcknowledgement, TransactionListParamsCategoryInFednowTransferReturn, TransactionListParamsCategoryInCheckTransferDeposit, TransactionListParamsCategoryInFeePayment, TransactionListParamsCategoryInInboundACHTransfer, TransactionListParamsCategoryInInboundACHTransferReturnIntention, TransactionListParamsCategoryInInboundCheckDepositReturnIntention, TransactionListParamsCategoryInInboundCheckAdjustment, TransactionListParamsCategoryInInboundFednowTransferConfirmation, TransactionListParamsCategoryInInboundFednowTransferReturnAcknowledgement, TransactionListParamsCategoryInInboundRealTimePaymentsTransferConfirmation, TransactionListParamsCategoryInInboundWireReversal, TransactionListParamsCategoryInInboundWireTransfer, TransactionListParamsCategoryInInboundWireTransferReversal, TransactionListParamsCategoryInInterestPayment, TransactionListParamsCategoryInInternalSource, TransactionListParamsCategoryInRealTimePaymentsTransferAcknowledgement, TransactionListParamsCategoryInSampleFunds, TransactionListParamsCategoryInWireTransferIntention, TransactionListParamsCategoryInSwiftTransferIntention, TransactionListParamsCategoryInSwiftTransferReturn, TransactionListParamsCategoryInCardPushTransferAcceptance, TransactionListParamsCategoryInAccountRevenuePayment, TransactionListParamsCategoryInBlockchainOnrampTransferIntention, TransactionListParamsCategoryInBlockchainOfframpTransferSettlement, TransactionListParamsCategoryInUkFasterPaymentSystemTransferAcceptance, TransactionListParamsCategoryInSepaInstantTransferAcceptance, TransactionListParamsCategoryInUkFasterPaymentSystemTransferReturn, TransactionListParamsCategoryInLoanPurchase, TransactionListParamsCategoryInLoanDistribution, TransactionListParamsCategoryInLoanDraw, TransactionListParamsCategoryInLoanPayment, TransactionListParamsCategoryInOther:
		return true
	}
	return false
}

type TransactionListParamsCreatedAt struct {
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

// URLQuery serializes [TransactionListParamsCreatedAt]'s query parameters as
// `url.Values`.
func (r TransactionListParamsCreatedAt) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}
