// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package increase

import (
	"context"
	"net/http"
	"slices"

	"github.com/Increase/increase-go/internal/requestconfig"
	"github.com/Increase/increase-go/option"
)

// SimulationSecurityAuditLogService contains methods and other services that help
// with interacting with the increase API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSimulationSecurityAuditLogService] method instead.
type SimulationSecurityAuditLogService struct {
	Options []option.RequestOption
}

// NewSimulationSecurityAuditLogService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewSimulationSecurityAuditLogService(opts ...option.RequestOption) (r *SimulationSecurityAuditLogService) {
	r = &SimulationSecurityAuditLogService{}
	r.Options = opts
	return
}

// Simulate a [Security Audit Log](#security-audit-logs) in Sandbox, which are
// otherwise not created in that environment. This creates a `changed_password`
// audit log. It does not actually change any user's password.
func (r *SimulationSecurityAuditLogService) New(ctx context.Context, opts ...option.RequestOption) (res *SecurityAuditLog, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "simulations/security_audit_logs"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}
