// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package increase

import (
	"context"
	"encoding/base64"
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
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

// EventService contains methods and other services that help with interacting with
// the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEventService] method instead.
type EventService struct {
	Options []option.RequestOption
}

// NewEventService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewEventService(opts ...option.RequestOption) (r *EventService) {
	r = &EventService{}
	r.Options = opts
	return
}

// Retrieve an Event
func (r *EventService) Get(ctx context.Context, eventID string, opts ...option.RequestOption) (res *Event, err error) {
	opts = slices.Concat(r.Options, opts)
	if eventID == "" {
		err = errors.New("missing required event_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("events/%s", eventID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List Events
func (r *EventService) List(ctx context.Context, query EventListParams, opts ...option.RequestOption) (res *pagination.Page[Event], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "events"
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

// List Events
func (r *EventService) ListAutoPaging(ctx context.Context, query EventListParams, opts ...option.RequestOption) *pagination.PageAutoPager[Event] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

func (r *EventService) Unwrap(payload []byte, headers http.Header, opts ...option.RequestOption) (*UnwrapWebhookEvent, error) {
	opts = slices.Concat(r.Options, opts)
	cfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	rawKey := cfg.WebhookSecret
	if rawKey == "" {
		return nil, errors.New("The WebhookSecret option must be set in order to verify webhook headers")
	}
	key := "whsec_" + base64.StdEncoding.EncodeToString([]byte(rawKey))
	wh, err := standardwebhooks.NewWebhook(key)
	if err != nil {
		return nil, err
	}
	err = wh.Verify(payload, headers)
	if err != nil {
		return nil, err
	}
	res := &UnwrapWebhookEvent{}
	err = res.UnmarshalJSON(payload)
	if err != nil {
		return res, err
	}
	return res, nil
}

// Events are records of things that happened to objects at Increase. Events are
// accessible via the List Events endpoint and can be delivered to your application
// via webhooks. For more information, see our
// [webhooks guide](https://increase.com/documentation/webhooks).
type Event struct {
	// The Event identifier.
	ID string `json:"id" api:"required"`
	// The identifier of the object that generated this Event.
	AssociatedObjectID string `json:"associated_object_id" api:"required"`
	// The type of the object that generated this Event.
	AssociatedObjectType string `json:"associated_object_type" api:"required"`
	// The category of the Event. We may add additional possible values for this enum
	// over time; your application should be able to handle such additions gracefully.
	Category EventCategory `json:"category" api:"required"`
	// The time the Event was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A constant representing the object's type. For this resource it will always be
	// `event`.
	Type EventType `json:"type" api:"required"`
	JSON eventJSON `json:"-"`
}

// eventJSON contains the JSON metadata for the struct [Event]
type eventJSON struct {
	ID                   apijson.Field
	AssociatedObjectID   apijson.Field
	AssociatedObjectType apijson.Field
	Category             apijson.Field
	CreatedAt            apijson.Field
	Type                 apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *Event) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r eventJSON) RawJSON() string {
	return r.raw
}

// The category of the Event. We may add additional possible values for this enum
// over time; your application should be able to handle such additions gracefully.
type EventCategory string

const (
	EventCategoryAccountCreated                                       EventCategory = "account.created"
	EventCategoryAccountUpdated                                       EventCategory = "account.updated"
	EventCategoryAccountNumberCreated                                 EventCategory = "account_number.created"
	EventCategoryAccountNumberUpdated                                 EventCategory = "account_number.updated"
	EventCategoryAccountStatementCreated                              EventCategory = "account_statement.created"
	EventCategoryAccountTransferCreated                               EventCategory = "account_transfer.created"
	EventCategoryAccountTransferUpdated                               EventCategory = "account_transfer.updated"
	EventCategoryACHPrenotificationCreated                            EventCategory = "ach_prenotification.created"
	EventCategoryACHPrenotificationUpdated                            EventCategory = "ach_prenotification.updated"
	EventCategoryACHTransferCreated                                   EventCategory = "ach_transfer.created"
	EventCategoryACHTransferUpdated                                   EventCategory = "ach_transfer.updated"
	EventCategoryBlockchainAddressCreated                             EventCategory = "blockchain_address.created"
	EventCategoryBlockchainAddressUpdated                             EventCategory = "blockchain_address.updated"
	EventCategoryBlockchainOfframpTransferCreated                     EventCategory = "blockchain_offramp_transfer.created"
	EventCategoryBlockchainOfframpTransferUpdated                     EventCategory = "blockchain_offramp_transfer.updated"
	EventCategoryBlockchainOnrampTransferCreated                      EventCategory = "blockchain_onramp_transfer.created"
	EventCategoryBlockchainOnrampTransferUpdated                      EventCategory = "blockchain_onramp_transfer.updated"
	EventCategoryBookkeepingAccountCreated                            EventCategory = "bookkeeping_account.created"
	EventCategoryBookkeepingAccountUpdated                            EventCategory = "bookkeeping_account.updated"
	EventCategoryBookkeepingEntrySetUpdated                           EventCategory = "bookkeeping_entry_set.updated"
	EventCategoryCardCreated                                          EventCategory = "card.created"
	EventCategoryCardUpdated                                          EventCategory = "card.updated"
	EventCategoryCardDisputeCreated                                   EventCategory = "card_dispute.created"
	EventCategoryCardDisputeUpdated                                   EventCategory = "card_dispute.updated"
	EventCategoryCardPaymentCreated                                   EventCategory = "card_payment.created"
	EventCategoryCardPaymentUpdated                                   EventCategory = "card_payment.updated"
	EventCategoryCardProfileCreated                                   EventCategory = "card_profile.created"
	EventCategoryCardProfileUpdated                                   EventCategory = "card_profile.updated"
	EventCategoryCardPurchaseSupplementCreated                        EventCategory = "card_purchase_supplement.created"
	EventCategoryCardPushTransferCreated                              EventCategory = "card_push_transfer.created"
	EventCategoryCardPushTransferUpdated                              EventCategory = "card_push_transfer.updated"
	EventCategoryCardValidationCreated                                EventCategory = "card_validation.created"
	EventCategoryCardValidationUpdated                                EventCategory = "card_validation.updated"
	EventCategoryCheckDepositCreated                                  EventCategory = "check_deposit.created"
	EventCategoryCheckDepositUpdated                                  EventCategory = "check_deposit.updated"
	EventCategoryCheckTransferCreated                                 EventCategory = "check_transfer.created"
	EventCategoryCheckTransferUpdated                                 EventCategory = "check_transfer.updated"
	EventCategoryCheckbookCreated                                     EventCategory = "checkbook.created"
	EventCategoryCheckbookUpdated                                     EventCategory = "checkbook.updated"
	EventCategoryDeclinedTransactionCreated                           EventCategory = "declined_transaction.created"
	EventCategoryDigitalCardProfileCreated                            EventCategory = "digital_card_profile.created"
	EventCategoryDigitalCardProfileUpdated                            EventCategory = "digital_card_profile.updated"
	EventCategoryDigitalWalletTokenCreated                            EventCategory = "digital_wallet_token.created"
	EventCategoryDigitalWalletTokenUpdated                            EventCategory = "digital_wallet_token.updated"
	EventCategoryDigitalWalletTokenRequestCreated                     EventCategory = "digital_wallet_token_request.created"
	EventCategoryEntityCreated                                        EventCategory = "entity.created"
	EventCategoryEntityUpdated                                        EventCategory = "entity.updated"
	EventCategoryEventSubscriptionCreated                             EventCategory = "event_subscription.created"
	EventCategoryEventSubscriptionUpdated                             EventCategory = "event_subscription.updated"
	EventCategoryExportCreated                                        EventCategory = "export.created"
	EventCategoryExportUpdated                                        EventCategory = "export.updated"
	EventCategoryExternalAccountCreated                               EventCategory = "external_account.created"
	EventCategoryExternalAccountUpdated                               EventCategory = "external_account.updated"
	EventCategoryFednowTransferCreated                                EventCategory = "fednow_transfer.created"
	EventCategoryFednowTransferUpdated                                EventCategory = "fednow_transfer.updated"
	EventCategoryFileCreated                                          EventCategory = "file.created"
	EventCategoryGroupHeartbeat                                       EventCategory = "group.heartbeat"
	EventCategoryGroupUpdated                                         EventCategory = "group.updated"
	EventCategoryInboundACHTransferCreated                            EventCategory = "inbound_ach_transfer.created"
	EventCategoryInboundACHTransferUpdated                            EventCategory = "inbound_ach_transfer.updated"
	EventCategoryInboundACHTransferReturnCreated                      EventCategory = "inbound_ach_transfer_return.created"
	EventCategoryInboundACHTransferReturnUpdated                      EventCategory = "inbound_ach_transfer_return.updated"
	EventCategoryInboundCheckDepositCreated                           EventCategory = "inbound_check_deposit.created"
	EventCategoryInboundCheckDepositUpdated                           EventCategory = "inbound_check_deposit.updated"
	EventCategoryInboundFednowTransferCreated                         EventCategory = "inbound_fednow_transfer.created"
	EventCategoryInboundFednowTransferUpdated                         EventCategory = "inbound_fednow_transfer.updated"
	EventCategoryInboundMailItemCreated                               EventCategory = "inbound_mail_item.created"
	EventCategoryInboundMailItemUpdated                               EventCategory = "inbound_mail_item.updated"
	EventCategoryInboundRealTimePaymentsRequestForPaymentCreated      EventCategory = "inbound_real_time_payments_request_for_payment.created"
	EventCategoryInboundRealTimePaymentsRequestForPaymentUpdated      EventCategory = "inbound_real_time_payments_request_for_payment.updated"
	EventCategoryInboundRealTimePaymentsTransferCreated               EventCategory = "inbound_real_time_payments_transfer.created"
	EventCategoryInboundRealTimePaymentsTransferUpdated               EventCategory = "inbound_real_time_payments_transfer.updated"
	EventCategoryInboundWireDrawdownRequestCreated                    EventCategory = "inbound_wire_drawdown_request.created"
	EventCategoryInboundWireTransferCreated                           EventCategory = "inbound_wire_transfer.created"
	EventCategoryInboundWireTransferUpdated                           EventCategory = "inbound_wire_transfer.updated"
	EventCategoryInterestRatePlanCreated                              EventCategory = "interest_rate_plan.created"
	EventCategoryInterestRatePlanUpdated                              EventCategory = "interest_rate_plan.updated"
	EventCategoryIntrafiAccountEnrollmentCreated                      EventCategory = "intrafi_account_enrollment.created"
	EventCategoryIntrafiAccountEnrollmentUpdated                      EventCategory = "intrafi_account_enrollment.updated"
	EventCategoryIntrafiExclusionCreated                              EventCategory = "intrafi_exclusion.created"
	EventCategoryIntrafiExclusionUpdated                              EventCategory = "intrafi_exclusion.updated"
	EventCategoryLoanApplicationCreated                               EventCategory = "loan_application.created"
	EventCategoryLoanApplicationUpdated                               EventCategory = "loan_application.updated"
	EventCategoryLoanDistributionCreated                              EventCategory = "loan_distribution.created"
	EventCategoryLoanDrawCreated                                      EventCategory = "loan_draw.created"
	EventCategoryLoanHoldCreated                                      EventCategory = "loan_hold.created"
	EventCategoryLoanHoldUpdated                                      EventCategory = "loan_hold.updated"
	EventCategoryLoanObligationCreated                                EventCategory = "loan_obligation.created"
	EventCategoryLoanOfferCreated                                     EventCategory = "loan_offer.created"
	EventCategoryLoanOfferUpdated                                     EventCategory = "loan_offer.updated"
	EventCategoryLoanPaymentCreated                                   EventCategory = "loan_payment.created"
	EventCategoryLoanPurchaseOfferCreated                             EventCategory = "loan_purchase_offer.created"
	EventCategoryLoanPurchaseOfferUpdated                             EventCategory = "loan_purchase_offer.updated"
	EventCategoryLoanStatementCreated                                 EventCategory = "loan_statement.created"
	EventCategoryLockboxCreated                                       EventCategory = "lockbox.created"
	EventCategoryLockboxUpdated                                       EventCategory = "lockbox.updated"
	EventCategoryLockboxAddressCreated                                EventCategory = "lockbox_address.created"
	EventCategoryLockboxAddressUpdated                                EventCategory = "lockbox_address.updated"
	EventCategoryOAuthConnectionCreated                               EventCategory = "oauth_connection.created"
	EventCategoryOAuthConnectionDeactivated                           EventCategory = "oauth_connection.deactivated"
	EventCategoryPendingTransactionCreated                            EventCategory = "pending_transaction.created"
	EventCategoryPendingTransactionUpdated                            EventCategory = "pending_transaction.updated"
	EventCategoryPhysicalCardCreated                                  EventCategory = "physical_card.created"
	EventCategoryPhysicalCardUpdated                                  EventCategory = "physical_card.updated"
	EventCategoryPhysicalCardProfileCreated                           EventCategory = "physical_card_profile.created"
	EventCategoryPhysicalCardProfileUpdated                           EventCategory = "physical_card_profile.updated"
	EventCategoryPhysicalCheckCreated                                 EventCategory = "physical_check.created"
	EventCategoryPhysicalCheckUpdated                                 EventCategory = "physical_check.updated"
	EventCategoryPlaidProcessorTokenCreated                           EventCategory = "plaid_processor_token.created"
	EventCategoryProgramCreated                                       EventCategory = "program.created"
	EventCategoryProgramUpdated                                       EventCategory = "program.updated"
	EventCategoryProofOfAuthorizationRequestCreated                   EventCategory = "proof_of_authorization_request.created"
	EventCategoryProofOfAuthorizationRequestUpdated                   EventCategory = "proof_of_authorization_request.updated"
	EventCategoryRealTimeDecisionCardAuthenticationChallengeRequested EventCategory = "real_time_decision.card_authentication_challenge_requested"
	EventCategoryRealTimeDecisionCardAuthenticationRequested          EventCategory = "real_time_decision.card_authentication_requested"
	EventCategoryRealTimeDecisionCardAuthorizationRequested           EventCategory = "real_time_decision.card_authorization_requested"
	EventCategoryRealTimeDecisionCardBalanceInquiryRequested          EventCategory = "real_time_decision.card_balance_inquiry_requested"
	EventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested EventCategory = "real_time_decision.digital_wallet_authentication_requested"
	EventCategoryRealTimeDecisionDigitalWalletTokenRequested          EventCategory = "real_time_decision.digital_wallet_token_requested"
	EventCategoryRealTimePaymentsRequestForPaymentCreated             EventCategory = "real_time_payments_request_for_payment.created"
	EventCategoryRealTimePaymentsRequestForPaymentUpdated             EventCategory = "real_time_payments_request_for_payment.updated"
	EventCategoryRealTimePaymentsTransferCreated                      EventCategory = "real_time_payments_transfer.created"
	EventCategoryRealTimePaymentsTransferUpdated                      EventCategory = "real_time_payments_transfer.updated"
	EventCategorySecurityAuditLogCreated                              EventCategory = "security_audit_log.created"
	EventCategorySepaInstantTransferCreated                           EventCategory = "sepa_instant_transfer.created"
	EventCategorySepaInstantTransferUpdated                           EventCategory = "sepa_instant_transfer.updated"
	EventCategorySwiftTransferCreated                                 EventCategory = "swift_transfer.created"
	EventCategorySwiftTransferUpdated                                 EventCategory = "swift_transfer.updated"
	EventCategoryTransactionCreated                                   EventCategory = "transaction.created"
	EventCategoryUkFasterPaymentSystemTransferCreated                 EventCategory = "uk_faster_payment_system_transfer.created"
	EventCategoryUkFasterPaymentSystemTransferUpdated                 EventCategory = "uk_faster_payment_system_transfer.updated"
	EventCategoryWireDrawdownRequestCreated                           EventCategory = "wire_drawdown_request.created"
	EventCategoryWireDrawdownRequestUpdated                           EventCategory = "wire_drawdown_request.updated"
	EventCategoryWireTransferCreated                                  EventCategory = "wire_transfer.created"
	EventCategoryWireTransferUpdated                                  EventCategory = "wire_transfer.updated"
)

func (r EventCategory) IsKnown() bool {
	switch r {
	case EventCategoryAccountCreated, EventCategoryAccountUpdated, EventCategoryAccountNumberCreated, EventCategoryAccountNumberUpdated, EventCategoryAccountStatementCreated, EventCategoryAccountTransferCreated, EventCategoryAccountTransferUpdated, EventCategoryACHPrenotificationCreated, EventCategoryACHPrenotificationUpdated, EventCategoryACHTransferCreated, EventCategoryACHTransferUpdated, EventCategoryBlockchainAddressCreated, EventCategoryBlockchainAddressUpdated, EventCategoryBlockchainOfframpTransferCreated, EventCategoryBlockchainOfframpTransferUpdated, EventCategoryBlockchainOnrampTransferCreated, EventCategoryBlockchainOnrampTransferUpdated, EventCategoryBookkeepingAccountCreated, EventCategoryBookkeepingAccountUpdated, EventCategoryBookkeepingEntrySetUpdated, EventCategoryCardCreated, EventCategoryCardUpdated, EventCategoryCardDisputeCreated, EventCategoryCardDisputeUpdated, EventCategoryCardPaymentCreated, EventCategoryCardPaymentUpdated, EventCategoryCardProfileCreated, EventCategoryCardProfileUpdated, EventCategoryCardPurchaseSupplementCreated, EventCategoryCardPushTransferCreated, EventCategoryCardPushTransferUpdated, EventCategoryCardValidationCreated, EventCategoryCardValidationUpdated, EventCategoryCheckDepositCreated, EventCategoryCheckDepositUpdated, EventCategoryCheckTransferCreated, EventCategoryCheckTransferUpdated, EventCategoryCheckbookCreated, EventCategoryCheckbookUpdated, EventCategoryDeclinedTransactionCreated, EventCategoryDigitalCardProfileCreated, EventCategoryDigitalCardProfileUpdated, EventCategoryDigitalWalletTokenCreated, EventCategoryDigitalWalletTokenUpdated, EventCategoryDigitalWalletTokenRequestCreated, EventCategoryEntityCreated, EventCategoryEntityUpdated, EventCategoryEventSubscriptionCreated, EventCategoryEventSubscriptionUpdated, EventCategoryExportCreated, EventCategoryExportUpdated, EventCategoryExternalAccountCreated, EventCategoryExternalAccountUpdated, EventCategoryFednowTransferCreated, EventCategoryFednowTransferUpdated, EventCategoryFileCreated, EventCategoryGroupHeartbeat, EventCategoryGroupUpdated, EventCategoryInboundACHTransferCreated, EventCategoryInboundACHTransferUpdated, EventCategoryInboundACHTransferReturnCreated, EventCategoryInboundACHTransferReturnUpdated, EventCategoryInboundCheckDepositCreated, EventCategoryInboundCheckDepositUpdated, EventCategoryInboundFednowTransferCreated, EventCategoryInboundFednowTransferUpdated, EventCategoryInboundMailItemCreated, EventCategoryInboundMailItemUpdated, EventCategoryInboundRealTimePaymentsRequestForPaymentCreated, EventCategoryInboundRealTimePaymentsRequestForPaymentUpdated, EventCategoryInboundRealTimePaymentsTransferCreated, EventCategoryInboundRealTimePaymentsTransferUpdated, EventCategoryInboundWireDrawdownRequestCreated, EventCategoryInboundWireTransferCreated, EventCategoryInboundWireTransferUpdated, EventCategoryInterestRatePlanCreated, EventCategoryInterestRatePlanUpdated, EventCategoryIntrafiAccountEnrollmentCreated, EventCategoryIntrafiAccountEnrollmentUpdated, EventCategoryIntrafiExclusionCreated, EventCategoryIntrafiExclusionUpdated, EventCategoryLoanApplicationCreated, EventCategoryLoanApplicationUpdated, EventCategoryLoanDistributionCreated, EventCategoryLoanDrawCreated, EventCategoryLoanHoldCreated, EventCategoryLoanHoldUpdated, EventCategoryLoanObligationCreated, EventCategoryLoanOfferCreated, EventCategoryLoanOfferUpdated, EventCategoryLoanPaymentCreated, EventCategoryLoanPurchaseOfferCreated, EventCategoryLoanPurchaseOfferUpdated, EventCategoryLoanStatementCreated, EventCategoryLockboxCreated, EventCategoryLockboxUpdated, EventCategoryLockboxAddressCreated, EventCategoryLockboxAddressUpdated, EventCategoryOAuthConnectionCreated, EventCategoryOAuthConnectionDeactivated, EventCategoryPendingTransactionCreated, EventCategoryPendingTransactionUpdated, EventCategoryPhysicalCardCreated, EventCategoryPhysicalCardUpdated, EventCategoryPhysicalCardProfileCreated, EventCategoryPhysicalCardProfileUpdated, EventCategoryPhysicalCheckCreated, EventCategoryPhysicalCheckUpdated, EventCategoryPlaidProcessorTokenCreated, EventCategoryProgramCreated, EventCategoryProgramUpdated, EventCategoryProofOfAuthorizationRequestCreated, EventCategoryProofOfAuthorizationRequestUpdated, EventCategoryRealTimeDecisionCardAuthenticationChallengeRequested, EventCategoryRealTimeDecisionCardAuthenticationRequested, EventCategoryRealTimeDecisionCardAuthorizationRequested, EventCategoryRealTimeDecisionCardBalanceInquiryRequested, EventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested, EventCategoryRealTimeDecisionDigitalWalletTokenRequested, EventCategoryRealTimePaymentsRequestForPaymentCreated, EventCategoryRealTimePaymentsRequestForPaymentUpdated, EventCategoryRealTimePaymentsTransferCreated, EventCategoryRealTimePaymentsTransferUpdated, EventCategorySecurityAuditLogCreated, EventCategorySepaInstantTransferCreated, EventCategorySepaInstantTransferUpdated, EventCategorySwiftTransferCreated, EventCategorySwiftTransferUpdated, EventCategoryTransactionCreated, EventCategoryUkFasterPaymentSystemTransferCreated, EventCategoryUkFasterPaymentSystemTransferUpdated, EventCategoryWireDrawdownRequestCreated, EventCategoryWireDrawdownRequestUpdated, EventCategoryWireTransferCreated, EventCategoryWireTransferUpdated:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `event`.
type EventType string

const (
	EventTypeEvent EventType = "event"
)

func (r EventType) IsKnown() bool {
	switch r {
	case EventTypeEvent:
		return true
	}
	return false
}

// Events are records of things that happened to objects at Increase. Events are
// accessible via the List Events endpoint and can be delivered to your application
// via webhooks. For more information, see our
// [webhooks guide](https://increase.com/documentation/webhooks).
type UnwrapWebhookEvent struct {
	// The Event identifier.
	ID string `json:"id" api:"required"`
	// The identifier of the object that generated this Event.
	AssociatedObjectID string `json:"associated_object_id" api:"required"`
	// The type of the object that generated this Event.
	AssociatedObjectType string `json:"associated_object_type" api:"required"`
	// The category of the Event. We may add additional possible values for this enum
	// over time; your application should be able to handle such additions gracefully.
	Category UnwrapWebhookEventCategory `json:"category" api:"required"`
	// The time the Event was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A constant representing the object's type. For this resource it will always be
	// `event`.
	Type UnwrapWebhookEventType `json:"type" api:"required"`
	JSON unwrapWebhookEventJSON `json:"-"`
}

// unwrapWebhookEventJSON contains the JSON metadata for the struct
// [UnwrapWebhookEvent]
type unwrapWebhookEventJSON struct {
	ID                   apijson.Field
	AssociatedObjectID   apijson.Field
	AssociatedObjectType apijson.Field
	Category             apijson.Field
	CreatedAt            apijson.Field
	Type                 apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *UnwrapWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r unwrapWebhookEventJSON) RawJSON() string {
	return r.raw
}

// The category of the Event. We may add additional possible values for this enum
// over time; your application should be able to handle such additions gracefully.
type UnwrapWebhookEventCategory string

const (
	UnwrapWebhookEventCategoryAccountCreated                                       UnwrapWebhookEventCategory = "account.created"
	UnwrapWebhookEventCategoryAccountUpdated                                       UnwrapWebhookEventCategory = "account.updated"
	UnwrapWebhookEventCategoryAccountNumberCreated                                 UnwrapWebhookEventCategory = "account_number.created"
	UnwrapWebhookEventCategoryAccountNumberUpdated                                 UnwrapWebhookEventCategory = "account_number.updated"
	UnwrapWebhookEventCategoryAccountStatementCreated                              UnwrapWebhookEventCategory = "account_statement.created"
	UnwrapWebhookEventCategoryAccountTransferCreated                               UnwrapWebhookEventCategory = "account_transfer.created"
	UnwrapWebhookEventCategoryAccountTransferUpdated                               UnwrapWebhookEventCategory = "account_transfer.updated"
	UnwrapWebhookEventCategoryACHPrenotificationCreated                            UnwrapWebhookEventCategory = "ach_prenotification.created"
	UnwrapWebhookEventCategoryACHPrenotificationUpdated                            UnwrapWebhookEventCategory = "ach_prenotification.updated"
	UnwrapWebhookEventCategoryACHTransferCreated                                   UnwrapWebhookEventCategory = "ach_transfer.created"
	UnwrapWebhookEventCategoryACHTransferUpdated                                   UnwrapWebhookEventCategory = "ach_transfer.updated"
	UnwrapWebhookEventCategoryBlockchainAddressCreated                             UnwrapWebhookEventCategory = "blockchain_address.created"
	UnwrapWebhookEventCategoryBlockchainAddressUpdated                             UnwrapWebhookEventCategory = "blockchain_address.updated"
	UnwrapWebhookEventCategoryBlockchainOfframpTransferCreated                     UnwrapWebhookEventCategory = "blockchain_offramp_transfer.created"
	UnwrapWebhookEventCategoryBlockchainOfframpTransferUpdated                     UnwrapWebhookEventCategory = "blockchain_offramp_transfer.updated"
	UnwrapWebhookEventCategoryBlockchainOnrampTransferCreated                      UnwrapWebhookEventCategory = "blockchain_onramp_transfer.created"
	UnwrapWebhookEventCategoryBlockchainOnrampTransferUpdated                      UnwrapWebhookEventCategory = "blockchain_onramp_transfer.updated"
	UnwrapWebhookEventCategoryBookkeepingAccountCreated                            UnwrapWebhookEventCategory = "bookkeeping_account.created"
	UnwrapWebhookEventCategoryBookkeepingAccountUpdated                            UnwrapWebhookEventCategory = "bookkeeping_account.updated"
	UnwrapWebhookEventCategoryBookkeepingEntrySetUpdated                           UnwrapWebhookEventCategory = "bookkeeping_entry_set.updated"
	UnwrapWebhookEventCategoryCardCreated                                          UnwrapWebhookEventCategory = "card.created"
	UnwrapWebhookEventCategoryCardUpdated                                          UnwrapWebhookEventCategory = "card.updated"
	UnwrapWebhookEventCategoryCardDisputeCreated                                   UnwrapWebhookEventCategory = "card_dispute.created"
	UnwrapWebhookEventCategoryCardDisputeUpdated                                   UnwrapWebhookEventCategory = "card_dispute.updated"
	UnwrapWebhookEventCategoryCardPaymentCreated                                   UnwrapWebhookEventCategory = "card_payment.created"
	UnwrapWebhookEventCategoryCardPaymentUpdated                                   UnwrapWebhookEventCategory = "card_payment.updated"
	UnwrapWebhookEventCategoryCardProfileCreated                                   UnwrapWebhookEventCategory = "card_profile.created"
	UnwrapWebhookEventCategoryCardProfileUpdated                                   UnwrapWebhookEventCategory = "card_profile.updated"
	UnwrapWebhookEventCategoryCardPurchaseSupplementCreated                        UnwrapWebhookEventCategory = "card_purchase_supplement.created"
	UnwrapWebhookEventCategoryCardPushTransferCreated                              UnwrapWebhookEventCategory = "card_push_transfer.created"
	UnwrapWebhookEventCategoryCardPushTransferUpdated                              UnwrapWebhookEventCategory = "card_push_transfer.updated"
	UnwrapWebhookEventCategoryCardValidationCreated                                UnwrapWebhookEventCategory = "card_validation.created"
	UnwrapWebhookEventCategoryCardValidationUpdated                                UnwrapWebhookEventCategory = "card_validation.updated"
	UnwrapWebhookEventCategoryCheckDepositCreated                                  UnwrapWebhookEventCategory = "check_deposit.created"
	UnwrapWebhookEventCategoryCheckDepositUpdated                                  UnwrapWebhookEventCategory = "check_deposit.updated"
	UnwrapWebhookEventCategoryCheckTransferCreated                                 UnwrapWebhookEventCategory = "check_transfer.created"
	UnwrapWebhookEventCategoryCheckTransferUpdated                                 UnwrapWebhookEventCategory = "check_transfer.updated"
	UnwrapWebhookEventCategoryCheckbookCreated                                     UnwrapWebhookEventCategory = "checkbook.created"
	UnwrapWebhookEventCategoryCheckbookUpdated                                     UnwrapWebhookEventCategory = "checkbook.updated"
	UnwrapWebhookEventCategoryDeclinedTransactionCreated                           UnwrapWebhookEventCategory = "declined_transaction.created"
	UnwrapWebhookEventCategoryDigitalCardProfileCreated                            UnwrapWebhookEventCategory = "digital_card_profile.created"
	UnwrapWebhookEventCategoryDigitalCardProfileUpdated                            UnwrapWebhookEventCategory = "digital_card_profile.updated"
	UnwrapWebhookEventCategoryDigitalWalletTokenCreated                            UnwrapWebhookEventCategory = "digital_wallet_token.created"
	UnwrapWebhookEventCategoryDigitalWalletTokenUpdated                            UnwrapWebhookEventCategory = "digital_wallet_token.updated"
	UnwrapWebhookEventCategoryDigitalWalletTokenRequestCreated                     UnwrapWebhookEventCategory = "digital_wallet_token_request.created"
	UnwrapWebhookEventCategoryEntityCreated                                        UnwrapWebhookEventCategory = "entity.created"
	UnwrapWebhookEventCategoryEntityUpdated                                        UnwrapWebhookEventCategory = "entity.updated"
	UnwrapWebhookEventCategoryEventSubscriptionCreated                             UnwrapWebhookEventCategory = "event_subscription.created"
	UnwrapWebhookEventCategoryEventSubscriptionUpdated                             UnwrapWebhookEventCategory = "event_subscription.updated"
	UnwrapWebhookEventCategoryExportCreated                                        UnwrapWebhookEventCategory = "export.created"
	UnwrapWebhookEventCategoryExportUpdated                                        UnwrapWebhookEventCategory = "export.updated"
	UnwrapWebhookEventCategoryExternalAccountCreated                               UnwrapWebhookEventCategory = "external_account.created"
	UnwrapWebhookEventCategoryExternalAccountUpdated                               UnwrapWebhookEventCategory = "external_account.updated"
	UnwrapWebhookEventCategoryFednowTransferCreated                                UnwrapWebhookEventCategory = "fednow_transfer.created"
	UnwrapWebhookEventCategoryFednowTransferUpdated                                UnwrapWebhookEventCategory = "fednow_transfer.updated"
	UnwrapWebhookEventCategoryFileCreated                                          UnwrapWebhookEventCategory = "file.created"
	UnwrapWebhookEventCategoryGroupHeartbeat                                       UnwrapWebhookEventCategory = "group.heartbeat"
	UnwrapWebhookEventCategoryGroupUpdated                                         UnwrapWebhookEventCategory = "group.updated"
	UnwrapWebhookEventCategoryInboundACHTransferCreated                            UnwrapWebhookEventCategory = "inbound_ach_transfer.created"
	UnwrapWebhookEventCategoryInboundACHTransferUpdated                            UnwrapWebhookEventCategory = "inbound_ach_transfer.updated"
	UnwrapWebhookEventCategoryInboundACHTransferReturnCreated                      UnwrapWebhookEventCategory = "inbound_ach_transfer_return.created"
	UnwrapWebhookEventCategoryInboundACHTransferReturnUpdated                      UnwrapWebhookEventCategory = "inbound_ach_transfer_return.updated"
	UnwrapWebhookEventCategoryInboundCheckDepositCreated                           UnwrapWebhookEventCategory = "inbound_check_deposit.created"
	UnwrapWebhookEventCategoryInboundCheckDepositUpdated                           UnwrapWebhookEventCategory = "inbound_check_deposit.updated"
	UnwrapWebhookEventCategoryInboundFednowTransferCreated                         UnwrapWebhookEventCategory = "inbound_fednow_transfer.created"
	UnwrapWebhookEventCategoryInboundFednowTransferUpdated                         UnwrapWebhookEventCategory = "inbound_fednow_transfer.updated"
	UnwrapWebhookEventCategoryInboundMailItemCreated                               UnwrapWebhookEventCategory = "inbound_mail_item.created"
	UnwrapWebhookEventCategoryInboundMailItemUpdated                               UnwrapWebhookEventCategory = "inbound_mail_item.updated"
	UnwrapWebhookEventCategoryInboundRealTimePaymentsRequestForPaymentCreated      UnwrapWebhookEventCategory = "inbound_real_time_payments_request_for_payment.created"
	UnwrapWebhookEventCategoryInboundRealTimePaymentsRequestForPaymentUpdated      UnwrapWebhookEventCategory = "inbound_real_time_payments_request_for_payment.updated"
	UnwrapWebhookEventCategoryInboundRealTimePaymentsTransferCreated               UnwrapWebhookEventCategory = "inbound_real_time_payments_transfer.created"
	UnwrapWebhookEventCategoryInboundRealTimePaymentsTransferUpdated               UnwrapWebhookEventCategory = "inbound_real_time_payments_transfer.updated"
	UnwrapWebhookEventCategoryInboundWireDrawdownRequestCreated                    UnwrapWebhookEventCategory = "inbound_wire_drawdown_request.created"
	UnwrapWebhookEventCategoryInboundWireTransferCreated                           UnwrapWebhookEventCategory = "inbound_wire_transfer.created"
	UnwrapWebhookEventCategoryInboundWireTransferUpdated                           UnwrapWebhookEventCategory = "inbound_wire_transfer.updated"
	UnwrapWebhookEventCategoryInterestRatePlanCreated                              UnwrapWebhookEventCategory = "interest_rate_plan.created"
	UnwrapWebhookEventCategoryInterestRatePlanUpdated                              UnwrapWebhookEventCategory = "interest_rate_plan.updated"
	UnwrapWebhookEventCategoryIntrafiAccountEnrollmentCreated                      UnwrapWebhookEventCategory = "intrafi_account_enrollment.created"
	UnwrapWebhookEventCategoryIntrafiAccountEnrollmentUpdated                      UnwrapWebhookEventCategory = "intrafi_account_enrollment.updated"
	UnwrapWebhookEventCategoryIntrafiExclusionCreated                              UnwrapWebhookEventCategory = "intrafi_exclusion.created"
	UnwrapWebhookEventCategoryIntrafiExclusionUpdated                              UnwrapWebhookEventCategory = "intrafi_exclusion.updated"
	UnwrapWebhookEventCategoryLoanApplicationCreated                               UnwrapWebhookEventCategory = "loan_application.created"
	UnwrapWebhookEventCategoryLoanApplicationUpdated                               UnwrapWebhookEventCategory = "loan_application.updated"
	UnwrapWebhookEventCategoryLoanDistributionCreated                              UnwrapWebhookEventCategory = "loan_distribution.created"
	UnwrapWebhookEventCategoryLoanDrawCreated                                      UnwrapWebhookEventCategory = "loan_draw.created"
	UnwrapWebhookEventCategoryLoanHoldCreated                                      UnwrapWebhookEventCategory = "loan_hold.created"
	UnwrapWebhookEventCategoryLoanHoldUpdated                                      UnwrapWebhookEventCategory = "loan_hold.updated"
	UnwrapWebhookEventCategoryLoanObligationCreated                                UnwrapWebhookEventCategory = "loan_obligation.created"
	UnwrapWebhookEventCategoryLoanOfferCreated                                     UnwrapWebhookEventCategory = "loan_offer.created"
	UnwrapWebhookEventCategoryLoanOfferUpdated                                     UnwrapWebhookEventCategory = "loan_offer.updated"
	UnwrapWebhookEventCategoryLoanPaymentCreated                                   UnwrapWebhookEventCategory = "loan_payment.created"
	UnwrapWebhookEventCategoryLoanPurchaseOfferCreated                             UnwrapWebhookEventCategory = "loan_purchase_offer.created"
	UnwrapWebhookEventCategoryLoanPurchaseOfferUpdated                             UnwrapWebhookEventCategory = "loan_purchase_offer.updated"
	UnwrapWebhookEventCategoryLoanStatementCreated                                 UnwrapWebhookEventCategory = "loan_statement.created"
	UnwrapWebhookEventCategoryLockboxCreated                                       UnwrapWebhookEventCategory = "lockbox.created"
	UnwrapWebhookEventCategoryLockboxUpdated                                       UnwrapWebhookEventCategory = "lockbox.updated"
	UnwrapWebhookEventCategoryLockboxAddressCreated                                UnwrapWebhookEventCategory = "lockbox_address.created"
	UnwrapWebhookEventCategoryLockboxAddressUpdated                                UnwrapWebhookEventCategory = "lockbox_address.updated"
	UnwrapWebhookEventCategoryOAuthConnectionCreated                               UnwrapWebhookEventCategory = "oauth_connection.created"
	UnwrapWebhookEventCategoryOAuthConnectionDeactivated                           UnwrapWebhookEventCategory = "oauth_connection.deactivated"
	UnwrapWebhookEventCategoryPendingTransactionCreated                            UnwrapWebhookEventCategory = "pending_transaction.created"
	UnwrapWebhookEventCategoryPendingTransactionUpdated                            UnwrapWebhookEventCategory = "pending_transaction.updated"
	UnwrapWebhookEventCategoryPhysicalCardCreated                                  UnwrapWebhookEventCategory = "physical_card.created"
	UnwrapWebhookEventCategoryPhysicalCardUpdated                                  UnwrapWebhookEventCategory = "physical_card.updated"
	UnwrapWebhookEventCategoryPhysicalCardProfileCreated                           UnwrapWebhookEventCategory = "physical_card_profile.created"
	UnwrapWebhookEventCategoryPhysicalCardProfileUpdated                           UnwrapWebhookEventCategory = "physical_card_profile.updated"
	UnwrapWebhookEventCategoryPhysicalCheckCreated                                 UnwrapWebhookEventCategory = "physical_check.created"
	UnwrapWebhookEventCategoryPhysicalCheckUpdated                                 UnwrapWebhookEventCategory = "physical_check.updated"
	UnwrapWebhookEventCategoryPlaidProcessorTokenCreated                           UnwrapWebhookEventCategory = "plaid_processor_token.created"
	UnwrapWebhookEventCategoryProgramCreated                                       UnwrapWebhookEventCategory = "program.created"
	UnwrapWebhookEventCategoryProgramUpdated                                       UnwrapWebhookEventCategory = "program.updated"
	UnwrapWebhookEventCategoryProofOfAuthorizationRequestCreated                   UnwrapWebhookEventCategory = "proof_of_authorization_request.created"
	UnwrapWebhookEventCategoryProofOfAuthorizationRequestUpdated                   UnwrapWebhookEventCategory = "proof_of_authorization_request.updated"
	UnwrapWebhookEventCategoryRealTimeDecisionCardAuthenticationChallengeRequested UnwrapWebhookEventCategory = "real_time_decision.card_authentication_challenge_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionCardAuthenticationRequested          UnwrapWebhookEventCategory = "real_time_decision.card_authentication_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionCardAuthorizationRequested           UnwrapWebhookEventCategory = "real_time_decision.card_authorization_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionCardBalanceInquiryRequested          UnwrapWebhookEventCategory = "real_time_decision.card_balance_inquiry_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested UnwrapWebhookEventCategory = "real_time_decision.digital_wallet_authentication_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionDigitalWalletTokenRequested          UnwrapWebhookEventCategory = "real_time_decision.digital_wallet_token_requested"
	UnwrapWebhookEventCategoryRealTimePaymentsRequestForPaymentCreated             UnwrapWebhookEventCategory = "real_time_payments_request_for_payment.created"
	UnwrapWebhookEventCategoryRealTimePaymentsRequestForPaymentUpdated             UnwrapWebhookEventCategory = "real_time_payments_request_for_payment.updated"
	UnwrapWebhookEventCategoryRealTimePaymentsTransferCreated                      UnwrapWebhookEventCategory = "real_time_payments_transfer.created"
	UnwrapWebhookEventCategoryRealTimePaymentsTransferUpdated                      UnwrapWebhookEventCategory = "real_time_payments_transfer.updated"
	UnwrapWebhookEventCategorySecurityAuditLogCreated                              UnwrapWebhookEventCategory = "security_audit_log.created"
	UnwrapWebhookEventCategorySepaInstantTransferCreated                           UnwrapWebhookEventCategory = "sepa_instant_transfer.created"
	UnwrapWebhookEventCategorySepaInstantTransferUpdated                           UnwrapWebhookEventCategory = "sepa_instant_transfer.updated"
	UnwrapWebhookEventCategorySwiftTransferCreated                                 UnwrapWebhookEventCategory = "swift_transfer.created"
	UnwrapWebhookEventCategorySwiftTransferUpdated                                 UnwrapWebhookEventCategory = "swift_transfer.updated"
	UnwrapWebhookEventCategoryTransactionCreated                                   UnwrapWebhookEventCategory = "transaction.created"
	UnwrapWebhookEventCategoryUkFasterPaymentSystemTransferCreated                 UnwrapWebhookEventCategory = "uk_faster_payment_system_transfer.created"
	UnwrapWebhookEventCategoryUkFasterPaymentSystemTransferUpdated                 UnwrapWebhookEventCategory = "uk_faster_payment_system_transfer.updated"
	UnwrapWebhookEventCategoryWireDrawdownRequestCreated                           UnwrapWebhookEventCategory = "wire_drawdown_request.created"
	UnwrapWebhookEventCategoryWireDrawdownRequestUpdated                           UnwrapWebhookEventCategory = "wire_drawdown_request.updated"
	UnwrapWebhookEventCategoryWireTransferCreated                                  UnwrapWebhookEventCategory = "wire_transfer.created"
	UnwrapWebhookEventCategoryWireTransferUpdated                                  UnwrapWebhookEventCategory = "wire_transfer.updated"
)

func (r UnwrapWebhookEventCategory) IsKnown() bool {
	switch r {
	case UnwrapWebhookEventCategoryAccountCreated, UnwrapWebhookEventCategoryAccountUpdated, UnwrapWebhookEventCategoryAccountNumberCreated, UnwrapWebhookEventCategoryAccountNumberUpdated, UnwrapWebhookEventCategoryAccountStatementCreated, UnwrapWebhookEventCategoryAccountTransferCreated, UnwrapWebhookEventCategoryAccountTransferUpdated, UnwrapWebhookEventCategoryACHPrenotificationCreated, UnwrapWebhookEventCategoryACHPrenotificationUpdated, UnwrapWebhookEventCategoryACHTransferCreated, UnwrapWebhookEventCategoryACHTransferUpdated, UnwrapWebhookEventCategoryBlockchainAddressCreated, UnwrapWebhookEventCategoryBlockchainAddressUpdated, UnwrapWebhookEventCategoryBlockchainOfframpTransferCreated, UnwrapWebhookEventCategoryBlockchainOfframpTransferUpdated, UnwrapWebhookEventCategoryBlockchainOnrampTransferCreated, UnwrapWebhookEventCategoryBlockchainOnrampTransferUpdated, UnwrapWebhookEventCategoryBookkeepingAccountCreated, UnwrapWebhookEventCategoryBookkeepingAccountUpdated, UnwrapWebhookEventCategoryBookkeepingEntrySetUpdated, UnwrapWebhookEventCategoryCardCreated, UnwrapWebhookEventCategoryCardUpdated, UnwrapWebhookEventCategoryCardDisputeCreated, UnwrapWebhookEventCategoryCardDisputeUpdated, UnwrapWebhookEventCategoryCardPaymentCreated, UnwrapWebhookEventCategoryCardPaymentUpdated, UnwrapWebhookEventCategoryCardProfileCreated, UnwrapWebhookEventCategoryCardProfileUpdated, UnwrapWebhookEventCategoryCardPurchaseSupplementCreated, UnwrapWebhookEventCategoryCardPushTransferCreated, UnwrapWebhookEventCategoryCardPushTransferUpdated, UnwrapWebhookEventCategoryCardValidationCreated, UnwrapWebhookEventCategoryCardValidationUpdated, UnwrapWebhookEventCategoryCheckDepositCreated, UnwrapWebhookEventCategoryCheckDepositUpdated, UnwrapWebhookEventCategoryCheckTransferCreated, UnwrapWebhookEventCategoryCheckTransferUpdated, UnwrapWebhookEventCategoryCheckbookCreated, UnwrapWebhookEventCategoryCheckbookUpdated, UnwrapWebhookEventCategoryDeclinedTransactionCreated, UnwrapWebhookEventCategoryDigitalCardProfileCreated, UnwrapWebhookEventCategoryDigitalCardProfileUpdated, UnwrapWebhookEventCategoryDigitalWalletTokenCreated, UnwrapWebhookEventCategoryDigitalWalletTokenUpdated, UnwrapWebhookEventCategoryDigitalWalletTokenRequestCreated, UnwrapWebhookEventCategoryEntityCreated, UnwrapWebhookEventCategoryEntityUpdated, UnwrapWebhookEventCategoryEventSubscriptionCreated, UnwrapWebhookEventCategoryEventSubscriptionUpdated, UnwrapWebhookEventCategoryExportCreated, UnwrapWebhookEventCategoryExportUpdated, UnwrapWebhookEventCategoryExternalAccountCreated, UnwrapWebhookEventCategoryExternalAccountUpdated, UnwrapWebhookEventCategoryFednowTransferCreated, UnwrapWebhookEventCategoryFednowTransferUpdated, UnwrapWebhookEventCategoryFileCreated, UnwrapWebhookEventCategoryGroupHeartbeat, UnwrapWebhookEventCategoryGroupUpdated, UnwrapWebhookEventCategoryInboundACHTransferCreated, UnwrapWebhookEventCategoryInboundACHTransferUpdated, UnwrapWebhookEventCategoryInboundACHTransferReturnCreated, UnwrapWebhookEventCategoryInboundACHTransferReturnUpdated, UnwrapWebhookEventCategoryInboundCheckDepositCreated, UnwrapWebhookEventCategoryInboundCheckDepositUpdated, UnwrapWebhookEventCategoryInboundFednowTransferCreated, UnwrapWebhookEventCategoryInboundFednowTransferUpdated, UnwrapWebhookEventCategoryInboundMailItemCreated, UnwrapWebhookEventCategoryInboundMailItemUpdated, UnwrapWebhookEventCategoryInboundRealTimePaymentsRequestForPaymentCreated, UnwrapWebhookEventCategoryInboundRealTimePaymentsRequestForPaymentUpdated, UnwrapWebhookEventCategoryInboundRealTimePaymentsTransferCreated, UnwrapWebhookEventCategoryInboundRealTimePaymentsTransferUpdated, UnwrapWebhookEventCategoryInboundWireDrawdownRequestCreated, UnwrapWebhookEventCategoryInboundWireTransferCreated, UnwrapWebhookEventCategoryInboundWireTransferUpdated, UnwrapWebhookEventCategoryInterestRatePlanCreated, UnwrapWebhookEventCategoryInterestRatePlanUpdated, UnwrapWebhookEventCategoryIntrafiAccountEnrollmentCreated, UnwrapWebhookEventCategoryIntrafiAccountEnrollmentUpdated, UnwrapWebhookEventCategoryIntrafiExclusionCreated, UnwrapWebhookEventCategoryIntrafiExclusionUpdated, UnwrapWebhookEventCategoryLoanApplicationCreated, UnwrapWebhookEventCategoryLoanApplicationUpdated, UnwrapWebhookEventCategoryLoanDistributionCreated, UnwrapWebhookEventCategoryLoanDrawCreated, UnwrapWebhookEventCategoryLoanHoldCreated, UnwrapWebhookEventCategoryLoanHoldUpdated, UnwrapWebhookEventCategoryLoanObligationCreated, UnwrapWebhookEventCategoryLoanOfferCreated, UnwrapWebhookEventCategoryLoanOfferUpdated, UnwrapWebhookEventCategoryLoanPaymentCreated, UnwrapWebhookEventCategoryLoanPurchaseOfferCreated, UnwrapWebhookEventCategoryLoanPurchaseOfferUpdated, UnwrapWebhookEventCategoryLoanStatementCreated, UnwrapWebhookEventCategoryLockboxCreated, UnwrapWebhookEventCategoryLockboxUpdated, UnwrapWebhookEventCategoryLockboxAddressCreated, UnwrapWebhookEventCategoryLockboxAddressUpdated, UnwrapWebhookEventCategoryOAuthConnectionCreated, UnwrapWebhookEventCategoryOAuthConnectionDeactivated, UnwrapWebhookEventCategoryPendingTransactionCreated, UnwrapWebhookEventCategoryPendingTransactionUpdated, UnwrapWebhookEventCategoryPhysicalCardCreated, UnwrapWebhookEventCategoryPhysicalCardUpdated, UnwrapWebhookEventCategoryPhysicalCardProfileCreated, UnwrapWebhookEventCategoryPhysicalCardProfileUpdated, UnwrapWebhookEventCategoryPhysicalCheckCreated, UnwrapWebhookEventCategoryPhysicalCheckUpdated, UnwrapWebhookEventCategoryPlaidProcessorTokenCreated, UnwrapWebhookEventCategoryProgramCreated, UnwrapWebhookEventCategoryProgramUpdated, UnwrapWebhookEventCategoryProofOfAuthorizationRequestCreated, UnwrapWebhookEventCategoryProofOfAuthorizationRequestUpdated, UnwrapWebhookEventCategoryRealTimeDecisionCardAuthenticationChallengeRequested, UnwrapWebhookEventCategoryRealTimeDecisionCardAuthenticationRequested, UnwrapWebhookEventCategoryRealTimeDecisionCardAuthorizationRequested, UnwrapWebhookEventCategoryRealTimeDecisionCardBalanceInquiryRequested, UnwrapWebhookEventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested, UnwrapWebhookEventCategoryRealTimeDecisionDigitalWalletTokenRequested, UnwrapWebhookEventCategoryRealTimePaymentsRequestForPaymentCreated, UnwrapWebhookEventCategoryRealTimePaymentsRequestForPaymentUpdated, UnwrapWebhookEventCategoryRealTimePaymentsTransferCreated, UnwrapWebhookEventCategoryRealTimePaymentsTransferUpdated, UnwrapWebhookEventCategorySecurityAuditLogCreated, UnwrapWebhookEventCategorySepaInstantTransferCreated, UnwrapWebhookEventCategorySepaInstantTransferUpdated, UnwrapWebhookEventCategorySwiftTransferCreated, UnwrapWebhookEventCategorySwiftTransferUpdated, UnwrapWebhookEventCategoryTransactionCreated, UnwrapWebhookEventCategoryUkFasterPaymentSystemTransferCreated, UnwrapWebhookEventCategoryUkFasterPaymentSystemTransferUpdated, UnwrapWebhookEventCategoryWireDrawdownRequestCreated, UnwrapWebhookEventCategoryWireDrawdownRequestUpdated, UnwrapWebhookEventCategoryWireTransferCreated, UnwrapWebhookEventCategoryWireTransferUpdated:
		return true
	}
	return false
}

// A constant representing the object's type. For this resource it will always be
// `event`.
type UnwrapWebhookEventType string

const (
	UnwrapWebhookEventTypeEvent UnwrapWebhookEventType = "event"
)

func (r UnwrapWebhookEventType) IsKnown() bool {
	switch r {
	case UnwrapWebhookEventTypeEvent:
		return true
	}
	return false
}

type EventListParams struct {
	// Filter Events to those belonging to the object with the provided identifier.
	AssociatedObjectID param.Field[string]                   `query:"associated_object_id"`
	Category           param.Field[EventListParamsCategory]  `query:"category"`
	CreatedAt          param.Field[EventListParamsCreatedAt] `query:"created_at"`
	// Return the page of entries after this one.
	Cursor param.Field[string] `query:"cursor"`
	// Limit the size of the list that is returned. The default is 100 objects and the
	// maximum is 1,000.
	//
	// Defaults to `100`.
	Limit   param.Field[int64]                  `query:"limit"`
	OrderBy param.Field[EventListParamsOrderBy] `query:"order_by"`
}

// URLQuery serializes [EventListParams]'s query parameters as `url.Values`.
func (r EventListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type EventListParamsCategory struct {
	// Filter Events for those with the specified category or categories. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In param.Field[[]EventListParamsCategoryIn] `query:"in"`
}

// URLQuery serializes [EventListParamsCategory]'s query parameters as
// `url.Values`.
func (r EventListParamsCategory) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type EventListParamsCategoryIn string

const (
	EventListParamsCategoryInAccountCreated                                       EventListParamsCategoryIn = "account.created"
	EventListParamsCategoryInAccountUpdated                                       EventListParamsCategoryIn = "account.updated"
	EventListParamsCategoryInAccountNumberCreated                                 EventListParamsCategoryIn = "account_number.created"
	EventListParamsCategoryInAccountNumberUpdated                                 EventListParamsCategoryIn = "account_number.updated"
	EventListParamsCategoryInAccountStatementCreated                              EventListParamsCategoryIn = "account_statement.created"
	EventListParamsCategoryInAccountTransferCreated                               EventListParamsCategoryIn = "account_transfer.created"
	EventListParamsCategoryInAccountTransferUpdated                               EventListParamsCategoryIn = "account_transfer.updated"
	EventListParamsCategoryInACHPrenotificationCreated                            EventListParamsCategoryIn = "ach_prenotification.created"
	EventListParamsCategoryInACHPrenotificationUpdated                            EventListParamsCategoryIn = "ach_prenotification.updated"
	EventListParamsCategoryInACHTransferCreated                                   EventListParamsCategoryIn = "ach_transfer.created"
	EventListParamsCategoryInACHTransferUpdated                                   EventListParamsCategoryIn = "ach_transfer.updated"
	EventListParamsCategoryInBlockchainAddressCreated                             EventListParamsCategoryIn = "blockchain_address.created"
	EventListParamsCategoryInBlockchainAddressUpdated                             EventListParamsCategoryIn = "blockchain_address.updated"
	EventListParamsCategoryInBlockchainOfframpTransferCreated                     EventListParamsCategoryIn = "blockchain_offramp_transfer.created"
	EventListParamsCategoryInBlockchainOfframpTransferUpdated                     EventListParamsCategoryIn = "blockchain_offramp_transfer.updated"
	EventListParamsCategoryInBlockchainOnrampTransferCreated                      EventListParamsCategoryIn = "blockchain_onramp_transfer.created"
	EventListParamsCategoryInBlockchainOnrampTransferUpdated                      EventListParamsCategoryIn = "blockchain_onramp_transfer.updated"
	EventListParamsCategoryInBookkeepingAccountCreated                            EventListParamsCategoryIn = "bookkeeping_account.created"
	EventListParamsCategoryInBookkeepingAccountUpdated                            EventListParamsCategoryIn = "bookkeeping_account.updated"
	EventListParamsCategoryInBookkeepingEntrySetUpdated                           EventListParamsCategoryIn = "bookkeeping_entry_set.updated"
	EventListParamsCategoryInCardCreated                                          EventListParamsCategoryIn = "card.created"
	EventListParamsCategoryInCardUpdated                                          EventListParamsCategoryIn = "card.updated"
	EventListParamsCategoryInCardDisputeCreated                                   EventListParamsCategoryIn = "card_dispute.created"
	EventListParamsCategoryInCardDisputeUpdated                                   EventListParamsCategoryIn = "card_dispute.updated"
	EventListParamsCategoryInCardPaymentCreated                                   EventListParamsCategoryIn = "card_payment.created"
	EventListParamsCategoryInCardPaymentUpdated                                   EventListParamsCategoryIn = "card_payment.updated"
	EventListParamsCategoryInCardProfileCreated                                   EventListParamsCategoryIn = "card_profile.created"
	EventListParamsCategoryInCardProfileUpdated                                   EventListParamsCategoryIn = "card_profile.updated"
	EventListParamsCategoryInCardPurchaseSupplementCreated                        EventListParamsCategoryIn = "card_purchase_supplement.created"
	EventListParamsCategoryInCardPushTransferCreated                              EventListParamsCategoryIn = "card_push_transfer.created"
	EventListParamsCategoryInCardPushTransferUpdated                              EventListParamsCategoryIn = "card_push_transfer.updated"
	EventListParamsCategoryInCardValidationCreated                                EventListParamsCategoryIn = "card_validation.created"
	EventListParamsCategoryInCardValidationUpdated                                EventListParamsCategoryIn = "card_validation.updated"
	EventListParamsCategoryInCheckDepositCreated                                  EventListParamsCategoryIn = "check_deposit.created"
	EventListParamsCategoryInCheckDepositUpdated                                  EventListParamsCategoryIn = "check_deposit.updated"
	EventListParamsCategoryInCheckTransferCreated                                 EventListParamsCategoryIn = "check_transfer.created"
	EventListParamsCategoryInCheckTransferUpdated                                 EventListParamsCategoryIn = "check_transfer.updated"
	EventListParamsCategoryInCheckbookCreated                                     EventListParamsCategoryIn = "checkbook.created"
	EventListParamsCategoryInCheckbookUpdated                                     EventListParamsCategoryIn = "checkbook.updated"
	EventListParamsCategoryInDeclinedTransactionCreated                           EventListParamsCategoryIn = "declined_transaction.created"
	EventListParamsCategoryInDigitalCardProfileCreated                            EventListParamsCategoryIn = "digital_card_profile.created"
	EventListParamsCategoryInDigitalCardProfileUpdated                            EventListParamsCategoryIn = "digital_card_profile.updated"
	EventListParamsCategoryInDigitalWalletTokenCreated                            EventListParamsCategoryIn = "digital_wallet_token.created"
	EventListParamsCategoryInDigitalWalletTokenUpdated                            EventListParamsCategoryIn = "digital_wallet_token.updated"
	EventListParamsCategoryInDigitalWalletTokenRequestCreated                     EventListParamsCategoryIn = "digital_wallet_token_request.created"
	EventListParamsCategoryInEntityCreated                                        EventListParamsCategoryIn = "entity.created"
	EventListParamsCategoryInEntityUpdated                                        EventListParamsCategoryIn = "entity.updated"
	EventListParamsCategoryInEventSubscriptionCreated                             EventListParamsCategoryIn = "event_subscription.created"
	EventListParamsCategoryInEventSubscriptionUpdated                             EventListParamsCategoryIn = "event_subscription.updated"
	EventListParamsCategoryInExportCreated                                        EventListParamsCategoryIn = "export.created"
	EventListParamsCategoryInExportUpdated                                        EventListParamsCategoryIn = "export.updated"
	EventListParamsCategoryInExternalAccountCreated                               EventListParamsCategoryIn = "external_account.created"
	EventListParamsCategoryInExternalAccountUpdated                               EventListParamsCategoryIn = "external_account.updated"
	EventListParamsCategoryInFednowTransferCreated                                EventListParamsCategoryIn = "fednow_transfer.created"
	EventListParamsCategoryInFednowTransferUpdated                                EventListParamsCategoryIn = "fednow_transfer.updated"
	EventListParamsCategoryInFileCreated                                          EventListParamsCategoryIn = "file.created"
	EventListParamsCategoryInGroupHeartbeat                                       EventListParamsCategoryIn = "group.heartbeat"
	EventListParamsCategoryInGroupUpdated                                         EventListParamsCategoryIn = "group.updated"
	EventListParamsCategoryInInboundACHTransferCreated                            EventListParamsCategoryIn = "inbound_ach_transfer.created"
	EventListParamsCategoryInInboundACHTransferUpdated                            EventListParamsCategoryIn = "inbound_ach_transfer.updated"
	EventListParamsCategoryInInboundACHTransferReturnCreated                      EventListParamsCategoryIn = "inbound_ach_transfer_return.created"
	EventListParamsCategoryInInboundACHTransferReturnUpdated                      EventListParamsCategoryIn = "inbound_ach_transfer_return.updated"
	EventListParamsCategoryInInboundCheckDepositCreated                           EventListParamsCategoryIn = "inbound_check_deposit.created"
	EventListParamsCategoryInInboundCheckDepositUpdated                           EventListParamsCategoryIn = "inbound_check_deposit.updated"
	EventListParamsCategoryInInboundFednowTransferCreated                         EventListParamsCategoryIn = "inbound_fednow_transfer.created"
	EventListParamsCategoryInInboundFednowTransferUpdated                         EventListParamsCategoryIn = "inbound_fednow_transfer.updated"
	EventListParamsCategoryInInboundMailItemCreated                               EventListParamsCategoryIn = "inbound_mail_item.created"
	EventListParamsCategoryInInboundMailItemUpdated                               EventListParamsCategoryIn = "inbound_mail_item.updated"
	EventListParamsCategoryInInboundRealTimePaymentsRequestForPaymentCreated      EventListParamsCategoryIn = "inbound_real_time_payments_request_for_payment.created"
	EventListParamsCategoryInInboundRealTimePaymentsRequestForPaymentUpdated      EventListParamsCategoryIn = "inbound_real_time_payments_request_for_payment.updated"
	EventListParamsCategoryInInboundRealTimePaymentsTransferCreated               EventListParamsCategoryIn = "inbound_real_time_payments_transfer.created"
	EventListParamsCategoryInInboundRealTimePaymentsTransferUpdated               EventListParamsCategoryIn = "inbound_real_time_payments_transfer.updated"
	EventListParamsCategoryInInboundWireDrawdownRequestCreated                    EventListParamsCategoryIn = "inbound_wire_drawdown_request.created"
	EventListParamsCategoryInInboundWireTransferCreated                           EventListParamsCategoryIn = "inbound_wire_transfer.created"
	EventListParamsCategoryInInboundWireTransferUpdated                           EventListParamsCategoryIn = "inbound_wire_transfer.updated"
	EventListParamsCategoryInInterestRatePlanCreated                              EventListParamsCategoryIn = "interest_rate_plan.created"
	EventListParamsCategoryInInterestRatePlanUpdated                              EventListParamsCategoryIn = "interest_rate_plan.updated"
	EventListParamsCategoryInIntrafiAccountEnrollmentCreated                      EventListParamsCategoryIn = "intrafi_account_enrollment.created"
	EventListParamsCategoryInIntrafiAccountEnrollmentUpdated                      EventListParamsCategoryIn = "intrafi_account_enrollment.updated"
	EventListParamsCategoryInIntrafiExclusionCreated                              EventListParamsCategoryIn = "intrafi_exclusion.created"
	EventListParamsCategoryInIntrafiExclusionUpdated                              EventListParamsCategoryIn = "intrafi_exclusion.updated"
	EventListParamsCategoryInLoanApplicationCreated                               EventListParamsCategoryIn = "loan_application.created"
	EventListParamsCategoryInLoanApplicationUpdated                               EventListParamsCategoryIn = "loan_application.updated"
	EventListParamsCategoryInLoanDistributionCreated                              EventListParamsCategoryIn = "loan_distribution.created"
	EventListParamsCategoryInLoanDrawCreated                                      EventListParamsCategoryIn = "loan_draw.created"
	EventListParamsCategoryInLoanHoldCreated                                      EventListParamsCategoryIn = "loan_hold.created"
	EventListParamsCategoryInLoanHoldUpdated                                      EventListParamsCategoryIn = "loan_hold.updated"
	EventListParamsCategoryInLoanObligationCreated                                EventListParamsCategoryIn = "loan_obligation.created"
	EventListParamsCategoryInLoanOfferCreated                                     EventListParamsCategoryIn = "loan_offer.created"
	EventListParamsCategoryInLoanOfferUpdated                                     EventListParamsCategoryIn = "loan_offer.updated"
	EventListParamsCategoryInLoanPaymentCreated                                   EventListParamsCategoryIn = "loan_payment.created"
	EventListParamsCategoryInLoanPurchaseOfferCreated                             EventListParamsCategoryIn = "loan_purchase_offer.created"
	EventListParamsCategoryInLoanPurchaseOfferUpdated                             EventListParamsCategoryIn = "loan_purchase_offer.updated"
	EventListParamsCategoryInLoanStatementCreated                                 EventListParamsCategoryIn = "loan_statement.created"
	EventListParamsCategoryInLockboxCreated                                       EventListParamsCategoryIn = "lockbox.created"
	EventListParamsCategoryInLockboxUpdated                                       EventListParamsCategoryIn = "lockbox.updated"
	EventListParamsCategoryInLockboxAddressCreated                                EventListParamsCategoryIn = "lockbox_address.created"
	EventListParamsCategoryInLockboxAddressUpdated                                EventListParamsCategoryIn = "lockbox_address.updated"
	EventListParamsCategoryInOAuthConnectionCreated                               EventListParamsCategoryIn = "oauth_connection.created"
	EventListParamsCategoryInOAuthConnectionDeactivated                           EventListParamsCategoryIn = "oauth_connection.deactivated"
	EventListParamsCategoryInPendingTransactionCreated                            EventListParamsCategoryIn = "pending_transaction.created"
	EventListParamsCategoryInPendingTransactionUpdated                            EventListParamsCategoryIn = "pending_transaction.updated"
	EventListParamsCategoryInPhysicalCardCreated                                  EventListParamsCategoryIn = "physical_card.created"
	EventListParamsCategoryInPhysicalCardUpdated                                  EventListParamsCategoryIn = "physical_card.updated"
	EventListParamsCategoryInPhysicalCardProfileCreated                           EventListParamsCategoryIn = "physical_card_profile.created"
	EventListParamsCategoryInPhysicalCardProfileUpdated                           EventListParamsCategoryIn = "physical_card_profile.updated"
	EventListParamsCategoryInPhysicalCheckCreated                                 EventListParamsCategoryIn = "physical_check.created"
	EventListParamsCategoryInPhysicalCheckUpdated                                 EventListParamsCategoryIn = "physical_check.updated"
	EventListParamsCategoryInPlaidProcessorTokenCreated                           EventListParamsCategoryIn = "plaid_processor_token.created"
	EventListParamsCategoryInProgramCreated                                       EventListParamsCategoryIn = "program.created"
	EventListParamsCategoryInProgramUpdated                                       EventListParamsCategoryIn = "program.updated"
	EventListParamsCategoryInProofOfAuthorizationRequestCreated                   EventListParamsCategoryIn = "proof_of_authorization_request.created"
	EventListParamsCategoryInProofOfAuthorizationRequestUpdated                   EventListParamsCategoryIn = "proof_of_authorization_request.updated"
	EventListParamsCategoryInRealTimeDecisionCardAuthenticationChallengeRequested EventListParamsCategoryIn = "real_time_decision.card_authentication_challenge_requested"
	EventListParamsCategoryInRealTimeDecisionCardAuthenticationRequested          EventListParamsCategoryIn = "real_time_decision.card_authentication_requested"
	EventListParamsCategoryInRealTimeDecisionCardAuthorizationRequested           EventListParamsCategoryIn = "real_time_decision.card_authorization_requested"
	EventListParamsCategoryInRealTimeDecisionCardBalanceInquiryRequested          EventListParamsCategoryIn = "real_time_decision.card_balance_inquiry_requested"
	EventListParamsCategoryInRealTimeDecisionDigitalWalletAuthenticationRequested EventListParamsCategoryIn = "real_time_decision.digital_wallet_authentication_requested"
	EventListParamsCategoryInRealTimeDecisionDigitalWalletTokenRequested          EventListParamsCategoryIn = "real_time_decision.digital_wallet_token_requested"
	EventListParamsCategoryInRealTimePaymentsRequestForPaymentCreated             EventListParamsCategoryIn = "real_time_payments_request_for_payment.created"
	EventListParamsCategoryInRealTimePaymentsRequestForPaymentUpdated             EventListParamsCategoryIn = "real_time_payments_request_for_payment.updated"
	EventListParamsCategoryInRealTimePaymentsTransferCreated                      EventListParamsCategoryIn = "real_time_payments_transfer.created"
	EventListParamsCategoryInRealTimePaymentsTransferUpdated                      EventListParamsCategoryIn = "real_time_payments_transfer.updated"
	EventListParamsCategoryInSecurityAuditLogCreated                              EventListParamsCategoryIn = "security_audit_log.created"
	EventListParamsCategoryInSepaInstantTransferCreated                           EventListParamsCategoryIn = "sepa_instant_transfer.created"
	EventListParamsCategoryInSepaInstantTransferUpdated                           EventListParamsCategoryIn = "sepa_instant_transfer.updated"
	EventListParamsCategoryInSwiftTransferCreated                                 EventListParamsCategoryIn = "swift_transfer.created"
	EventListParamsCategoryInSwiftTransferUpdated                                 EventListParamsCategoryIn = "swift_transfer.updated"
	EventListParamsCategoryInTransactionCreated                                   EventListParamsCategoryIn = "transaction.created"
	EventListParamsCategoryInUkFasterPaymentSystemTransferCreated                 EventListParamsCategoryIn = "uk_faster_payment_system_transfer.created"
	EventListParamsCategoryInUkFasterPaymentSystemTransferUpdated                 EventListParamsCategoryIn = "uk_faster_payment_system_transfer.updated"
	EventListParamsCategoryInWireDrawdownRequestCreated                           EventListParamsCategoryIn = "wire_drawdown_request.created"
	EventListParamsCategoryInWireDrawdownRequestUpdated                           EventListParamsCategoryIn = "wire_drawdown_request.updated"
	EventListParamsCategoryInWireTransferCreated                                  EventListParamsCategoryIn = "wire_transfer.created"
	EventListParamsCategoryInWireTransferUpdated                                  EventListParamsCategoryIn = "wire_transfer.updated"
)

func (r EventListParamsCategoryIn) IsKnown() bool {
	switch r {
	case EventListParamsCategoryInAccountCreated, EventListParamsCategoryInAccountUpdated, EventListParamsCategoryInAccountNumberCreated, EventListParamsCategoryInAccountNumberUpdated, EventListParamsCategoryInAccountStatementCreated, EventListParamsCategoryInAccountTransferCreated, EventListParamsCategoryInAccountTransferUpdated, EventListParamsCategoryInACHPrenotificationCreated, EventListParamsCategoryInACHPrenotificationUpdated, EventListParamsCategoryInACHTransferCreated, EventListParamsCategoryInACHTransferUpdated, EventListParamsCategoryInBlockchainAddressCreated, EventListParamsCategoryInBlockchainAddressUpdated, EventListParamsCategoryInBlockchainOfframpTransferCreated, EventListParamsCategoryInBlockchainOfframpTransferUpdated, EventListParamsCategoryInBlockchainOnrampTransferCreated, EventListParamsCategoryInBlockchainOnrampTransferUpdated, EventListParamsCategoryInBookkeepingAccountCreated, EventListParamsCategoryInBookkeepingAccountUpdated, EventListParamsCategoryInBookkeepingEntrySetUpdated, EventListParamsCategoryInCardCreated, EventListParamsCategoryInCardUpdated, EventListParamsCategoryInCardDisputeCreated, EventListParamsCategoryInCardDisputeUpdated, EventListParamsCategoryInCardPaymentCreated, EventListParamsCategoryInCardPaymentUpdated, EventListParamsCategoryInCardProfileCreated, EventListParamsCategoryInCardProfileUpdated, EventListParamsCategoryInCardPurchaseSupplementCreated, EventListParamsCategoryInCardPushTransferCreated, EventListParamsCategoryInCardPushTransferUpdated, EventListParamsCategoryInCardValidationCreated, EventListParamsCategoryInCardValidationUpdated, EventListParamsCategoryInCheckDepositCreated, EventListParamsCategoryInCheckDepositUpdated, EventListParamsCategoryInCheckTransferCreated, EventListParamsCategoryInCheckTransferUpdated, EventListParamsCategoryInCheckbookCreated, EventListParamsCategoryInCheckbookUpdated, EventListParamsCategoryInDeclinedTransactionCreated, EventListParamsCategoryInDigitalCardProfileCreated, EventListParamsCategoryInDigitalCardProfileUpdated, EventListParamsCategoryInDigitalWalletTokenCreated, EventListParamsCategoryInDigitalWalletTokenUpdated, EventListParamsCategoryInDigitalWalletTokenRequestCreated, EventListParamsCategoryInEntityCreated, EventListParamsCategoryInEntityUpdated, EventListParamsCategoryInEventSubscriptionCreated, EventListParamsCategoryInEventSubscriptionUpdated, EventListParamsCategoryInExportCreated, EventListParamsCategoryInExportUpdated, EventListParamsCategoryInExternalAccountCreated, EventListParamsCategoryInExternalAccountUpdated, EventListParamsCategoryInFednowTransferCreated, EventListParamsCategoryInFednowTransferUpdated, EventListParamsCategoryInFileCreated, EventListParamsCategoryInGroupHeartbeat, EventListParamsCategoryInGroupUpdated, EventListParamsCategoryInInboundACHTransferCreated, EventListParamsCategoryInInboundACHTransferUpdated, EventListParamsCategoryInInboundACHTransferReturnCreated, EventListParamsCategoryInInboundACHTransferReturnUpdated, EventListParamsCategoryInInboundCheckDepositCreated, EventListParamsCategoryInInboundCheckDepositUpdated, EventListParamsCategoryInInboundFednowTransferCreated, EventListParamsCategoryInInboundFednowTransferUpdated, EventListParamsCategoryInInboundMailItemCreated, EventListParamsCategoryInInboundMailItemUpdated, EventListParamsCategoryInInboundRealTimePaymentsRequestForPaymentCreated, EventListParamsCategoryInInboundRealTimePaymentsRequestForPaymentUpdated, EventListParamsCategoryInInboundRealTimePaymentsTransferCreated, EventListParamsCategoryInInboundRealTimePaymentsTransferUpdated, EventListParamsCategoryInInboundWireDrawdownRequestCreated, EventListParamsCategoryInInboundWireTransferCreated, EventListParamsCategoryInInboundWireTransferUpdated, EventListParamsCategoryInInterestRatePlanCreated, EventListParamsCategoryInInterestRatePlanUpdated, EventListParamsCategoryInIntrafiAccountEnrollmentCreated, EventListParamsCategoryInIntrafiAccountEnrollmentUpdated, EventListParamsCategoryInIntrafiExclusionCreated, EventListParamsCategoryInIntrafiExclusionUpdated, EventListParamsCategoryInLoanApplicationCreated, EventListParamsCategoryInLoanApplicationUpdated, EventListParamsCategoryInLoanDistributionCreated, EventListParamsCategoryInLoanDrawCreated, EventListParamsCategoryInLoanHoldCreated, EventListParamsCategoryInLoanHoldUpdated, EventListParamsCategoryInLoanObligationCreated, EventListParamsCategoryInLoanOfferCreated, EventListParamsCategoryInLoanOfferUpdated, EventListParamsCategoryInLoanPaymentCreated, EventListParamsCategoryInLoanPurchaseOfferCreated, EventListParamsCategoryInLoanPurchaseOfferUpdated, EventListParamsCategoryInLoanStatementCreated, EventListParamsCategoryInLockboxCreated, EventListParamsCategoryInLockboxUpdated, EventListParamsCategoryInLockboxAddressCreated, EventListParamsCategoryInLockboxAddressUpdated, EventListParamsCategoryInOAuthConnectionCreated, EventListParamsCategoryInOAuthConnectionDeactivated, EventListParamsCategoryInPendingTransactionCreated, EventListParamsCategoryInPendingTransactionUpdated, EventListParamsCategoryInPhysicalCardCreated, EventListParamsCategoryInPhysicalCardUpdated, EventListParamsCategoryInPhysicalCardProfileCreated, EventListParamsCategoryInPhysicalCardProfileUpdated, EventListParamsCategoryInPhysicalCheckCreated, EventListParamsCategoryInPhysicalCheckUpdated, EventListParamsCategoryInPlaidProcessorTokenCreated, EventListParamsCategoryInProgramCreated, EventListParamsCategoryInProgramUpdated, EventListParamsCategoryInProofOfAuthorizationRequestCreated, EventListParamsCategoryInProofOfAuthorizationRequestUpdated, EventListParamsCategoryInRealTimeDecisionCardAuthenticationChallengeRequested, EventListParamsCategoryInRealTimeDecisionCardAuthenticationRequested, EventListParamsCategoryInRealTimeDecisionCardAuthorizationRequested, EventListParamsCategoryInRealTimeDecisionCardBalanceInquiryRequested, EventListParamsCategoryInRealTimeDecisionDigitalWalletAuthenticationRequested, EventListParamsCategoryInRealTimeDecisionDigitalWalletTokenRequested, EventListParamsCategoryInRealTimePaymentsRequestForPaymentCreated, EventListParamsCategoryInRealTimePaymentsRequestForPaymentUpdated, EventListParamsCategoryInRealTimePaymentsTransferCreated, EventListParamsCategoryInRealTimePaymentsTransferUpdated, EventListParamsCategoryInSecurityAuditLogCreated, EventListParamsCategoryInSepaInstantTransferCreated, EventListParamsCategoryInSepaInstantTransferUpdated, EventListParamsCategoryInSwiftTransferCreated, EventListParamsCategoryInSwiftTransferUpdated, EventListParamsCategoryInTransactionCreated, EventListParamsCategoryInUkFasterPaymentSystemTransferCreated, EventListParamsCategoryInUkFasterPaymentSystemTransferUpdated, EventListParamsCategoryInWireDrawdownRequestCreated, EventListParamsCategoryInWireDrawdownRequestUpdated, EventListParamsCategoryInWireTransferCreated, EventListParamsCategoryInWireTransferUpdated:
		return true
	}
	return false
}

type EventListParamsCreatedAt struct {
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

// URLQuery serializes [EventListParamsCreatedAt]'s query parameters as
// `url.Values`.
func (r EventListParamsCreatedAt) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type EventListParamsOrderBy struct {
	// The direction to order in.
	//
	// Defaults to `ascending`.
	Direction param.Field[EventListParamsOrderByDirection] `query:"direction"`
	// The field to order by.
	Field param.Field[EventListParamsOrderByField] `query:"field"`
}

// URLQuery serializes [EventListParamsOrderBy]'s query parameters as `url.Values`.
func (r EventListParamsOrderBy) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// The direction to order in.
type EventListParamsOrderByDirection string

const (
	EventListParamsOrderByDirectionAscending  EventListParamsOrderByDirection = "ascending"
	EventListParamsOrderByDirectionDescending EventListParamsOrderByDirection = "descending"
)

func (r EventListParamsOrderByDirection) IsKnown() bool {
	switch r {
	case EventListParamsOrderByDirectionAscending, EventListParamsOrderByDirectionDescending:
		return true
	}
	return false
}

// The field to order by.
type EventListParamsOrderByField string

const (
	EventListParamsOrderByFieldCreatedAt EventListParamsOrderByField = "created_at"
)

func (r EventListParamsOrderByField) IsKnown() bool {
	switch r {
	case EventListParamsOrderByFieldCreatedAt:
		return true
	}
	return false
}
