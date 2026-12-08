package usesmileid

import (
	"context"
	"strings"

	"github.com/smileidentity/smileid-sdk-go/v13/generated/operations"
)

// EnhancedKYCResource covers enhanced KYC verification.
type EnhancedKYCResource struct{ c *Client }

// Verify submits an enhanced KYC verification (POST /v3/enhanced_kyc).
func (r *EnhancedKYCResource) Verify(ctx context.Context, params EnhancedKYCParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out AcceptedResponse
	if err := operations.EnhancedKYC(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerifySync submits an enhanced KYC verification and returns the terminal
// result inline (POST /v3/enhanced_kyc/sync). The endpoint ignores
// callback_url, so the client's default callback URL is never sent; a callback
// URL set on the call is sent but never receives a webhook. The result's JobID
// comes from the SmileID-Job-ID response header, or from the body's job_id
// when the header is absent. A verification that could not be completed
// returns an error (408, 424 or 500). The job may still have run, and
// resubmitting runs and bills a second lookup, so don't resubmit
// automatically: read the outcome with Verifications.Retrieve using the
// error's JobID. A 500 with no JobID means the job was not created.
func (r *EnhancedKYCResource) VerifySync(ctx context.Context, params EnhancedKYCParams, opts ...RequestOption) (*EnhancedKYCResult, error) {
	ro := resolveOptions(opts)
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	cb, err := resolveExplicitCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out EnhancedKYCResult
	if err := operations.EnhancedKYCSync(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BasicKYCResource covers Basic KYC verification, which reports a match
// verdict per submitted field.
type BasicKYCResource struct{ c *Client }

// Verify submits a Basic KYC verification (POST /v3/basic_kyc). The result is
// delivered to the callback URL.
func (r *BasicKYCResource) Verify(ctx context.Context, params BasicKYCParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out AcceptedResponse
	if err := operations.BasicKYC(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerifySync submits a Basic KYC verification and returns the terminal result
// inline (POST /v3/basic_kyc/sync). The endpoint ignores callback_url, so the
// client's default callback URL is never sent; a callback URL set on the call
// is sent but never receives a webhook. The result's JobID comes from the
// SmileID-Job-ID response header. A verification that could not be completed
// returns an error (408, 424 or 500). The job may still have run, and
// resubmitting runs and bills a second lookup, so don't resubmit
// automatically: read the outcome with Verifications.Retrieve using the
// error's JobID. A 500 with no JobID means the job was not created.
func (r *BasicKYCResource) VerifySync(ctx context.Context, params BasicKYCParams, opts ...RequestOption) (*BasicKYCResult, error) {
	ro := resolveOptions(opts)
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	cb, err := resolveExplicitCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out BasicKYCResult
	if err := operations.BasicKYCSync(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DocumentsResource covers document verification, enhanced document
// verification and residency document verification.
type DocumentsResource struct{ c *Client }

// Verify submits a document verification (POST /v3/document_verification).
// With WithEnrolledImage, the document is compared against the enrolled selfie
// of UserID, which is then required: SelfieImage is not sent, and
// LivenessImages may be omitted or sent to be checked against the enrolled
// selfie.
func (r *DocumentsResource) Verify(ctx context.Context, params DocumentVerificationParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	if ro.enrolledImage {
		if err := validateEnrolledUser(params.UserID); err != nil {
			return nil, err
		}
		// The API compares the document against the enrolled selfie and
		// ignores a selfie_image, so none is sent.
		params.SelfieImage = nil
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()
	ctx = withGrant(ctx, ro)

	var out AcceptedResponse
	if err := operations.DocumentVerification(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerifyResidency submits a residency document verification
// (POST /v3/residency_document_verification). id_type defaults to PASSPORT, any
// other value is rejected, and the visa image is required. WithEnrolledImage
// works as for Verify.
func (r *DocumentsResource) VerifyResidency(ctx context.Context, params ResidencyDocumentVerificationParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if params.IDType == "" {
		params.IDType = "PASSPORT"
	}
	if params.IDType != "PASSPORT" {
		return nil, validationErrorf("id_type must be PASSPORT for residency document verification")
	}
	if params.Visa == nil {
		return nil, validationErrorf("visa is required for residency document verification")
	}
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	if ro.enrolledImage {
		if err := validateEnrolledUser(params.UserID); err != nil {
			return nil, err
		}
		// The API compares the document against the enrolled selfie and
		// ignores a selfie_image, so none is sent.
		params.SelfieImage = nil
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()
	ctx = withGrant(ctx, ro)

	var out AcceptedResponse
	if err := operations.ResidencyDocumentVerification(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerifyEnhanced submits an enhanced document verification
// (POST /v3/enhanced_document_verification). id_type is required.
// WithEnrolledImage works as for Verify.
func (r *DocumentsResource) VerifyEnhanced(ctx context.Context, params DocumentVerificationParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if params.IDType == nil || *params.IDType == "" {
		return nil, validationErrorf("id_type is required for enhanced document verification")
	}
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	if ro.enrolledImage {
		if err := validateEnrolledUser(params.UserID); err != nil {
			return nil, err
		}
		// The API compares the document against the enrolled selfie and
		// ignores a selfie_image, so none is sent.
		params.SelfieImage = nil
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()
	ctx = withGrant(ctx, ro)

	var out AcceptedResponse
	if err := operations.EnhancedDocumentVerification(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// withGrant binds the use_enrolled_image grant into the job's token when the
// call passed WithEnrolledImage.
func withGrant(ctx context.Context, ro *requestOptions) context.Context {
	if ro.enrolledImage {
		return withEnrolledImageGrant(ctx)
	}
	return ctx
}

// withAllowNewEnroll binds the allow_new_enroll grant into the job's token when
// the caller set it to true. False and nil send nothing.
func withAllowNewEnroll(ctx context.Context, allow *bool) context.Context {
	if allow != nil && *allow {
		return withAllowNewEnrollGrant(ctx)
	}
	return ctx
}

// BiometricKYCResource covers biometric KYC verification.
type BiometricKYCResource struct{ c *Client }

// Verify submits a biometric KYC verification (POST /v3/biometric_kyc).
func (r *BiometricKYCResource) Verify(ctx context.Context, params BiometricKYCParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateBiometricKYC(params, ro.enrolledImage); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()
	ctx = withGrant(ctx, ro)

	var out AcceptedResponse
	if err := operations.BiometricKYC(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BiometricResource covers enrollment, authentication and compare.
type BiometricResource struct{ c *Client }

// Enroll submits a biometric enrollment (POST /v3/registration). With
// AllowNewEnroll true, a passing job replaces the enrolled user's selfie. That
// needs UserID, and the grant is sent on the token request, not in the job.
func (r *BiometricResource) Enroll(ctx context.Context, params RegistrationParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	if err := validateAllowNewEnroll(params.AllowNewEnroll, params.UserID); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()
	ctx = withAllowNewEnroll(ctx, params.AllowNewEnroll)

	var out AcceptedResponse
	if err := operations.Registration(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Authenticate submits a biometric authentication (POST /v3/authentication).
func (r *BiometricResource) Authenticate(ctx context.Context, params AuthenticationParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateAuthentication(params); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out AcceptedResponse
	if err := operations.Authentication(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Compare submits a smart selfie compare (POST /v3/compare). AllowNewEnroll
// works as for Enroll.
func (r *BiometricResource) Compare(ctx context.Context, params CompareParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateUserDetails(params.UserDetails); err != nil {
		return nil, err
	}
	if err := validateAllowNewEnroll(params.AllowNewEnroll, params.UserID); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()
	ctx = withAllowNewEnroll(ctx, params.AllowNewEnroll)

	var out AcceptedResponse
	if err := operations.Compare(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerificationsResource covers status retrieval, polling and replay.
type VerificationsResource struct{ c *Client }

// Retrieve fetches a job's status (GET /v3/status/{jobId}). A not-found job is
// returned as a JobStatus with Status "not_found", not as an error.
func (r *VerificationsResource) Retrieve(ctx context.Context, jobID string, opts ...RequestOption) (*JobStatus, error) {
	ro := resolveOptions(opts)
	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out JobStatus
	if err := operations.RetrieveStatus(ctx, r.c.transport, jobID, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Replay re-sends the callback for a completed verification
// (POST /v3/replay/{job_id}).
func (r *VerificationsResource) Replay(ctx context.Context, jobID string, params ReplayParams, opts ...RequestOption) (*ReplayCallbackResponse, error) {
	ro := resolveOptions(opts)
	if ro.callbackURL != nil {
		params.CallbackURL = ro.callbackURL
	}
	if params.CallbackURL != nil {
		if err := validateHTTPSURL("callback_url", *params.CallbackURL); err != nil {
			return nil, err
		}
	}

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out ReplayCallbackResponse
	if err := operations.Replay(ctx, r.c.transport, jobID, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UsersResource covers fraud reporting.
type UsersResource struct{ c *Client }

// ReportFraud reports (or clears) fraud for a user
// (POST /v3/users/{user_id}/report_fraud).
func (r *UsersResource) ReportFraud(ctx context.Context, userID string, params ReportFraudParams, opts ...RequestOption) (*ReportUserFraudResponse, error) {
	ro := resolveOptions(opts)
	if err := validateReportFraud(params); err != nil {
		return nil, err
	}

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out ReportUserFraudResponse
	if err := operations.ReportFraud(ctx, r.c.transport, userID, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FlagFraud flags a user as fraudulent (is_fraud=true).
func (r *UsersResource) FlagFraud(ctx context.Context, userID string, params FlagFraudParams, opts ...RequestOption) (*ReportUserFraudResponse, error) {
	reason := params.Reason
	return r.ReportFraud(ctx, userID, ReportFraudParams{
		IsFraud:    true,
		Reason:     &reason,
		Notes:      params.Notes,
		ReportedBy: params.ReportedBy,
	}, opts...)
}

// ClearFraud clears a previous fraud flag (is_fraud=false).
func (r *UsersResource) ClearFraud(ctx context.Context, userID string, params ClearFraudParams, opts ...RequestOption) (*ReportUserFraudResponse, error) {
	notes := params.Notes
	return r.ReportFraud(ctx, userID, ReportFraudParams{
		IsFraud:    false,
		Notes:      &notes,
		ReportedBy: params.ReportedBy,
	}, opts...)
}

// ServicesResource covers the four services endpoints.
type ServicesResource struct{ c *Client }

// BankCodes lists supported bank codes (GET /v3/services/bank_codes,
// unauthenticated).
func (r *ServicesResource) BankCodes(ctx context.Context, params BankCodesParams, opts ...RequestOption) (*BankCodesResponse, error) {
	ctx, cancel := r.c.withTimeout(ctx, resolveOptions(opts))
	defer cancel()

	var out BankCodesResponse
	if err := operations.BankCodes(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SupportedIDTypes lists supported ID types (GET /v3/services/supported_id_types,
// unauthenticated).
func (r *ServicesResource) SupportedIDTypes(ctx context.Context, params SupportedIDTypesParams, opts ...RequestOption) (*SupportedIDTypesResponse, error) {
	ctx, cancel := r.c.withTimeout(ctx, resolveOptions(opts))
	defer cancel()

	var out SupportedIDTypesResponse
	if err := operations.SupportedIDTypes(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SupportedDocuments lists supported documents
// (GET /v3/services/supported_documents, unauthenticated).
func (r *ServicesResource) SupportedDocuments(ctx context.Context, params SupportedDocumentsParams, opts ...RequestOption) (*SupportedDocumentsResponse, error) {
	ctx, cancel := r.c.withTimeout(ctx, resolveOptions(opts))
	defer cancel()

	var out SupportedDocumentsResponse
	if err := operations.SupportedDocuments(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// IDStatus reports the status of an ID type (GET /v3/services/id_status,
// authenticated). SandboxStatus is sandbox only and fakes the provider's state.
func (r *ServicesResource) IDStatus(ctx context.Context, params IDStatusParams, opts ...RequestOption) (*IDStatusResponse, error) {
	ctx, cancel := r.c.withTimeout(ctx, resolveOptions(opts))
	defer cancel()

	var out IDStatusResponse
	if err := operations.IDStatus(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResetIDNumberRateLimit clears the rate limit block on one ID number
// (POST /v3/services/id_number_rate_limit_reset). The token must not be bound
// to a product. The call is not retried.
func (r *ServicesResource) ResetIDNumberRateLimit(ctx context.Context, params RateLimitResetParams, opts ...RequestOption) (*RateLimitResetResponse, error) {
	ctx, cancel := r.c.withTimeout(ctx, resolveOptions(opts))
	defer cancel()

	var out RateLimitResetResponse
	if err := operations.ResetIDNumberRateLimit(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AMLResource covers One-Time AML screening and AML Monitoring.
type AMLResource struct{ c *Client }

// Screen submits a One-Time AML screening (POST /v3/aml). The result is
// delivered to the callback URL.
func (r *AMLResource) Screen(ctx context.Context, params OneTimeAMLParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateOneTimeAML(params); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out AcceptedResponse
	if err := operations.OneTimeAML(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ScreenSync submits a One-Time AML screening and returns the terminal result
// inline (POST /v3/aml/sync). The callback URL is optional and never receives a
// webhook. Set IdempotencyKey so a repeated submission returns the original
// result instead of running a second, separately billed screening. The
// result's JobID comes from the SmileID-Job-ID response header. A 408 is final
// in error and is not billed, so resubmit. A 500 with a JobID on the error can
// be read with Verifications.Retrieve.
func (r *AMLResource) ScreenSync(ctx context.Context, params OneTimeAMLSyncParams, opts ...RequestOption) (*OneTimeAMLResult, error) {
	ro := resolveOptions(opts)
	if err := validateOneTimeAML(params.OneTimeAMLParams); err != nil {
		return nil, err
	}
	if params.IdempotencyKey != nil && !idempotencyKeyPattern.MatchString(*params.IdempotencyKey) {
		return nil, validationErrorf("idempotency_key must be 16 to 128 characters of A-Z a-z 0-9 - _")
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out OneTimeAMLResult
	if err := operations.OneTimeAMLSync(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Monitor submits an AML Monitoring screening and enrols the entity for
// ongoing monitoring (POST /v3/aml/monitoring).
func (r *AMLResource) Monitor(ctx context.Context, params AMLMonitoringParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateAMLMonitoring(params); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out AcceptedResponse
	if err := operations.AMLMonitoring(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MonitoringNews fetches the adverse-media articles for a person reference in
// an AML Monitoring result (GET /v3/aml/monitoring/{job_id}/news/{reference}).
func (r *AMLResource) MonitoringNews(ctx context.Context, jobID, reference string, params AMLMonitoringNewsParams, opts ...RequestOption) (*AMLMonitoringNewsResponse, error) {
	ro := resolveOptions(opts)
	if err := validateAMLMonitoringNews(jobID, reference, params); err != nil {
		return nil, err
	}

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out AMLMonitoringNewsResponse
	if err := operations.AMLMonitoringNews(ctx, r.c.transport, jobID, reference, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PhoneResource covers phone number verification.
type PhoneResource struct{ c *Client }

// Verify submits a phone number verification (POST /v3/phone). The result is
// delivered to the callback URL. Operator is required for Ghana and IDNumber
// for Kenya.
func (r *PhoneResource) Verify(ctx context.Context, params PhoneVerificationParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validatePhoneVerification(params); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out AcceptedResponse
	if err := operations.PhoneVerification(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddressResource covers address verification.
type AddressResource struct{ c *Client }

// Verify submits an address verification (POST /v3/address). The result is
// delivered to the callback URL. Nigeria requires UtilityNumber,
// UtilityProvider and UtilityType, and South Africa requires IDNumber.
func (r *AddressResource) Verify(ctx context.Context, params AddressVerificationParams, opts ...RequestOption) (*AcceptedResponse, error) {
	ro := resolveOptions(opts)
	if err := validateAddressVerification(params); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out AcceptedResponse
	if err := operations.AddressVerification(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SmileLinksResource covers Smile Links, the hosted verification links you
// hand to end users.
type SmileLinksResource struct{ c *Client }

// Create creates a Smile Link (POST /v3/smile_links). It returns the link's
// URL and RefID; read the full link with Get. When CallbackURL is empty, the
// client's default callback URL is sent, and with none the API falls back to
// the partner's configured callback. A callback URL set with WithCallbackURL
// replaces the one in the params. The call is not retried automatically.
func (r *SmileLinksResource) Create(ctx context.Context, params CreateSmileLinkParams, opts ...RequestOption) (*SmileLinkCreated, error) {
	ro := resolveOptions(opts)
	if err := validateCreateSmileLink(params); err != nil {
		return nil, err
	}
	cb, err := r.c.resolveCallback(params.CallbackURL, ro)
	if err != nil {
		return nil, err
	}
	params.CallbackURL = cb

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out SmileLinkCreated
	if err := operations.CreateSmileLink(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List lists the partner's Smile Links, newest first, each with its job
// outcome stats (GET /v3/smile_links).
func (r *SmileLinksResource) List(ctx context.Context, params ListSmileLinksParams, opts ...RequestOption) (*SmileLinkListResponse, error) {
	ro := resolveOptions(opts)
	if err := validateListSmileLinks(params); err != nil {
		return nil, err
	}

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out SmileLinkListResponse
	if err := operations.ListSmileLinks(ctx, r.c.transport, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get fetches a Smile Link by the RefID returned when it was created
// (GET /v3/smile_links/{refId}). An unknown link is a *NotFoundError.
func (r *SmileLinksResource) Get(ctx context.Context, refID string, opts ...RequestOption) (*SmileLink, error) {
	ro := resolveOptions(opts)
	if strings.TrimSpace(refID) == "" {
		return nil, validationErrorf("ref_id is required")
	}

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out SmileLink
	if err := operations.GetSmileLink(ctx, r.c.transport, refID, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes a Smile Link's IDTypes and/or disables or re-enables it
// (PUT /v3/smile_links/{refId}). Set at least one field. It returns the full,
// updated link. The API rejects an IDTypes change to a single-use link that
// has been used (409) and any change to an expired link (410). The call is
// retried automatically, because a repeated update is safe.
func (r *SmileLinksResource) Update(ctx context.Context, refID string, params UpdateSmileLinkParams, opts ...RequestOption) (*SmileLink, error) {
	ro := resolveOptions(opts)
	if err := validateUpdateSmileLink(refID, params); err != nil {
		return nil, err
	}

	ctx, cancel := r.c.withTimeout(ctx, ro)
	defer cancel()

	var out SmileLink
	if err := operations.UpdateSmileLink(ctx, r.c.transport, refID, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
