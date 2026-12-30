// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package increase

import (
	"github.com/Increase/increase-go/option"
)

// SimulationService contains methods and other services that help with interacting
// with the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSimulationService] method instead.
type SimulationService struct {
	Options                          []option.RequestOption
	InterestPayments                 *SimulationInterestPaymentService
	AccountRevenuePayments           *SimulationAccountRevenuePaymentService
	CardAuthorizations               *SimulationCardAuthorizationService
	CardBalanceInquiries             *SimulationCardBalanceInquiryService
	CardValidations                  *SimulationCardValidationService
	CardFinancials                   *SimulationCardFinancialService
	CardAuthorizationExpirations     *SimulationCardAuthorizationExpirationService
	CardSettlements                  *SimulationCardSettlementService
	CardReversals                    *SimulationCardReversalService
	CardIncrements                   *SimulationCardIncrementService
	CardFuelConfirmations            *SimulationCardFuelConfirmationService
	CardRefunds                      *SimulationCardRefundService
	CardAuthentications              *SimulationCardAuthenticationService
	CardPurchaseSupplements          *SimulationCardPurchaseSupplementService
	CardDisputes                     *SimulationCardDisputeService
	PhysicalCards                    *SimulationPhysicalCardService
	DigitalWalletTokenRequests       *SimulationDigitalWalletTokenRequestService
	PendingTransactions              *SimulationPendingTransactionService
	ACHTransfers                     *SimulationACHTransferService
	InboundACHTransfers              *SimulationInboundACHTransferService
	WireTransfers                    *SimulationWireTransferService
	InboundWireTransfers             *SimulationInboundWireTransferService
	WireDrawdownRequests             *SimulationWireDrawdownRequestService
	InboundWireDrawdownRequests      *SimulationInboundWireDrawdownRequestService
	CheckTransfers                   *SimulationCheckTransferService
	Checkbooks                       *SimulationCheckbookService
	InboundCheckDeposits             *SimulationInboundCheckDepositService
	RealTimePaymentsTransfers        *SimulationRealTimePaymentsTransferService
	InboundRealTimePaymentsTransfers *SimulationInboundRealTimePaymentsTransferService
	FednowTransfers                  *SimulationFednowTransferService
	InboundFednowTransfers           *SimulationInboundFednowTransferService
	CheckDeposits                    *SimulationCheckDepositService
	InboundMailItems                 *SimulationInboundMailItemService
	Entities                         *SimulationEntityService
	EntityOnboardingSessions         *SimulationEntityOnboardingSessionService
	Programs                         *SimulationProgramService
	AccountStatements                *SimulationAccountStatementService
	Exports                          *SimulationExportService
	SecurityAuditLogs                *SimulationSecurityAuditLogService
	CardTokens                       *SimulationCardTokenService
}

// NewSimulationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSimulationService(opts ...option.RequestOption) (r *SimulationService) {
	r = &SimulationService{}
	r.Options = opts
	r.InterestPayments = NewSimulationInterestPaymentService(opts...)
	r.AccountRevenuePayments = NewSimulationAccountRevenuePaymentService(opts...)
	r.CardAuthorizations = NewSimulationCardAuthorizationService(opts...)
	r.CardBalanceInquiries = NewSimulationCardBalanceInquiryService(opts...)
	r.CardValidations = NewSimulationCardValidationService(opts...)
	r.CardFinancials = NewSimulationCardFinancialService(opts...)
	r.CardAuthorizationExpirations = NewSimulationCardAuthorizationExpirationService(opts...)
	r.CardSettlements = NewSimulationCardSettlementService(opts...)
	r.CardReversals = NewSimulationCardReversalService(opts...)
	r.CardIncrements = NewSimulationCardIncrementService(opts...)
	r.CardFuelConfirmations = NewSimulationCardFuelConfirmationService(opts...)
	r.CardRefunds = NewSimulationCardRefundService(opts...)
	r.CardAuthentications = NewSimulationCardAuthenticationService(opts...)
	r.CardPurchaseSupplements = NewSimulationCardPurchaseSupplementService(opts...)
	r.CardDisputes = NewSimulationCardDisputeService(opts...)
	r.PhysicalCards = NewSimulationPhysicalCardService(opts...)
	r.DigitalWalletTokenRequests = NewSimulationDigitalWalletTokenRequestService(opts...)
	r.PendingTransactions = NewSimulationPendingTransactionService(opts...)
	r.ACHTransfers = NewSimulationACHTransferService(opts...)
	r.InboundACHTransfers = NewSimulationInboundACHTransferService(opts...)
	r.WireTransfers = NewSimulationWireTransferService(opts...)
	r.InboundWireTransfers = NewSimulationInboundWireTransferService(opts...)
	r.WireDrawdownRequests = NewSimulationWireDrawdownRequestService(opts...)
	r.InboundWireDrawdownRequests = NewSimulationInboundWireDrawdownRequestService(opts...)
	r.CheckTransfers = NewSimulationCheckTransferService(opts...)
	r.Checkbooks = NewSimulationCheckbookService(opts...)
	r.InboundCheckDeposits = NewSimulationInboundCheckDepositService(opts...)
	r.RealTimePaymentsTransfers = NewSimulationRealTimePaymentsTransferService(opts...)
	r.InboundRealTimePaymentsTransfers = NewSimulationInboundRealTimePaymentsTransferService(opts...)
	r.FednowTransfers = NewSimulationFednowTransferService(opts...)
	r.InboundFednowTransfers = NewSimulationInboundFednowTransferService(opts...)
	r.CheckDeposits = NewSimulationCheckDepositService(opts...)
	r.InboundMailItems = NewSimulationInboundMailItemService(opts...)
	r.Entities = NewSimulationEntityService(opts...)
	r.EntityOnboardingSessions = NewSimulationEntityOnboardingSessionService(opts...)
	r.Programs = NewSimulationProgramService(opts...)
	r.AccountStatements = NewSimulationAccountStatementService(opts...)
	r.Exports = NewSimulationExportService(opts...)
	r.SecurityAuditLogs = NewSimulationSecurityAuditLogService(opts...)
	r.CardTokens = NewSimulationCardTokenService(opts...)
	return
}
