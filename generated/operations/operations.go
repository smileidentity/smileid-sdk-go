// Package operations holds one thin function per Smile ID V3 operation. Each
// function maps typed parameters onto a neutral [Request] and hands it to a
// [Doer] (the hand-written transport in the root package). This package is
// owned by the code generator; the transport, auth, error and helper logic
// lives outside it so a future generator run can own this tree without
// clobbering customization.
package operations

import (
	"context"
	"net/url"
	"strconv"

	"github.com/smileidentity/smileid-sdk-go/v13/generated/models"
)

// BodyKind describes how a request body is encoded.
type BodyKind int

const (
	// BodyNone is a request with no body (GETs).
	BodyNone BodyKind = iota
	// BodyMultipart is a multipart/form-data body (entry endpoints,
	// report_fraud, and replay when a callback override is present).
	BodyMultipart
)

// PartKind describes how a single multipart part is encoded.
type PartKind int

const (
	// PartScalar is a plain text part.
	PartScalar PartKind = iota
	// PartJSON is a JSON part with Content-Type: application/json.
	PartJSON
	// PartBinary is a single binary part with a filename.
	PartBinary
	// PartBinaryArray is a repeated binary part (one part per element).
	PartBinaryArray
)

// Part is a single multipart part.
type Part struct {
	Name   string
	Kind   PartKind
	Scalar string
	JSON   interface{}
	Binary *models.BinaryInput
	Array  []*models.BinaryInput
}

// Request is the neutral description of an HTTP operation that the transport
// executes.
type Request struct {
	Method               string
	Path                 string
	Query                url.Values
	Headers              map[string]string  // operation-specific header overrides
	UserIDHeader         *string            // sent as the User-ID header when set
	Authenticated        bool               // attach a bearer token
	Product              string             // x-smile-token-product: the product claim the token must carry
	Idempotent           bool               // eligible for automatic retries
	NeedsPartnerIDHeader bool               // send SmileID-Partner-ID
	NotFoundReturnsBody  bool               // decode a 404 body instead of raising
	ResponseHeaders      map[string]*string // on success, copy each named response header into its field of the result
	BodyKind             BodyKind
	Parts                []Part
}

// Doer executes a Request and decodes a successful response into out.
type Doer interface {
	Do(ctx context.Context, req *Request, out interface{}) error
}

func (r *Request) scalar(name, value string) {
	r.Parts = append(r.Parts, Part{Name: name, Kind: PartScalar, Scalar: value})
}

func (r *Request) jsonPart(name string, v interface{}) {
	r.Parts = append(r.Parts, Part{Name: name, Kind: PartJSON, JSON: v})
}

func (r *Request) binary(name string, b *models.BinaryInput) {
	r.Parts = append(r.Parts, Part{Name: name, Kind: PartBinary, Binary: b})
}

func (r *Request) binaryArray(name string, arr []*models.BinaryInput) {
	r.Parts = append(r.Parts, Part{Name: name, Kind: PartBinaryArray, Array: arr})
}

func boolStr(b bool) string { return strconv.FormatBool(b) }

func floatStr(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func addOptionalCommon(r *Request, partnerParams map[string]string, metadata []models.MetadataEntry, deviceDetails []models.DeviceDetail) {
	if partnerParams != nil {
		r.jsonPart("partner_params", partnerParams)
	}
	if len(metadata) > 0 {
		r.jsonPart("metadata", metadata)
	}
	if len(deviceDetails) > 0 {
		r.jsonPart("device_details", deviceDetails)
	}
}

// EnhancedKYC builds and sends POST /v3/enhanced_kyc.
func EnhancedKYC(ctx context.Context, d Doer, p models.EnhancedKYCParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/enhanced_kyc", Authenticated: true, Product: "enhanced_kyc", BodyKind: BodyMultipart}
	buildEnhancedKYCParts(r, p)
	return d.Do(ctx, r, out)
}

// EnhancedKYCSync builds and sends POST /v3/enhanced_kyc/sync. It is not
// retried: a repeated submission would run and bill a second lookup. The
// SmileID-Job-ID and User-ID headers override the body's job_id and user_id
// when present, and the Response-Signature and Response-Timestamp headers are
// copied into the result.
func EnhancedKYCSync(ctx context.Context, d Doer, p models.EnhancedKYCParams, out *models.EnhancedKYCResult) error {
	r := &Request{Method: "POST", Path: "/v3/enhanced_kyc/sync", Authenticated: true, Product: "enhanced_kyc", BodyKind: BodyMultipart}
	r.ResponseHeaders = map[string]*string{
		"SmileID-Job-ID":     &out.JobID,
		"User-ID":            &out.UserID,
		"Response-Signature": &out.ResponseSignature,
		"Response-Timestamp": &out.ResponseTimestamp,
	}
	buildEnhancedKYCParts(r, p)
	return d.Do(ctx, r, out)
}

func buildEnhancedKYCParts(r *Request, p models.EnhancedKYCParams) {
	r.scalar("country", p.Country)
	r.scalar("id_type", p.IDType)
	r.scalar("id_number", p.IDNumber)
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	if p.BankCode != nil {
		r.scalar("bank_code", *p.BankCode)
	}
	if p.Operator != nil {
		r.scalar("operator", *p.Operator)
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	if p.UserID != nil {
		r.UserIDHeader = p.UserID
	}
}

func buildBasicKYCParts(r *Request, p models.BasicKYCParams) {
	r.scalar("country", p.Country)
	r.scalar("id_type", p.IDType)
	r.scalar("id_number", p.IDNumber)
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	if p.BankCode != nil {
		r.scalar("bank_code", *p.BankCode)
	}
	if p.Operator != nil {
		r.scalar("operator", *p.Operator)
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
}

// BasicKYC builds and sends POST /v3/basic_kyc.
func BasicKYC(ctx context.Context, d Doer, p models.BasicKYCParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/basic_kyc", Authenticated: true, Product: "basic_kyc", BodyKind: BodyMultipart}
	buildBasicKYCParts(r, p)
	return d.Do(ctx, r, out)
}

// BasicKYCSync builds and sends POST /v3/basic_kyc/sync. It is not retried: a
// repeated submission would run and bill a second lookup.
func BasicKYCSync(ctx context.Context, d Doer, p models.BasicKYCParams, out *models.BasicKYCResult) error {
	r := &Request{Method: "POST", Path: "/v3/basic_kyc/sync", Authenticated: true, Product: "basic_kyc", BodyKind: BodyMultipart}
	r.ResponseHeaders = map[string]*string{
		"SmileID-Job-ID":     &out.JobID,
		"User-ID":            &out.UserID,
		"Response-Signature": &out.ResponseSignature,
		"Response-Timestamp": &out.ResponseTimestamp,
	}
	buildBasicKYCParts(r, p)
	return d.Do(ctx, r, out)
}

// DocumentVerification builds and sends POST /v3/document_verification.
func DocumentVerification(ctx context.Context, d Doer, p models.DocumentVerificationParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/document_verification", Authenticated: true, Product: "document_verification", NeedsPartnerIDHeader: true, BodyKind: BodyMultipart}
	buildDocParts(r, p)
	return d.Do(ctx, r, out)
}

// EnhancedDocumentVerification builds and sends POST /v3/enhanced_document_verification.
func EnhancedDocumentVerification(ctx context.Context, d Doer, p models.DocumentVerificationParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/enhanced_document_verification", Authenticated: true, Product: "enhanced_document_verification", NeedsPartnerIDHeader: true, BodyKind: BodyMultipart}
	buildDocParts(r, p)
	return d.Do(ctx, r, out)
}

// ResidencyDocumentVerification builds and sends POST /v3/residency_document_verification.
func ResidencyDocumentVerification(ctx context.Context, d Doer, p models.ResidencyDocumentVerificationParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/residency_document_verification", Authenticated: true, Product: "residency_document_verification", NeedsPartnerIDHeader: true, BodyKind: BodyMultipart}
	buildDocParts(r, models.DocumentVerificationParams{
		SelfieImage: p.SelfieImage, LivenessImages: p.LivenessImages, Document: p.Document,
		DocumentBack: p.DocumentBack, Consent: p.Consent, Country: p.Country, IDType: &p.IDType,
		UserDetails: p.UserDetails, CallbackURL: p.CallbackURL, PartnerParams: p.PartnerParams,
		Metadata: p.Metadata, DeviceDetails: p.DeviceDetails, UserID: p.UserID,
	})
	r.binary("visa", p.Visa)
	return d.Do(ctx, r, out)
}

func buildDocParts(r *Request, p models.DocumentVerificationParams) {
	r.scalar("country", p.Country)
	if p.IDType != nil {
		r.scalar("id_type", *p.IDType)
	}
	r.binary("selfie_image", p.SelfieImage)
	r.binaryArray("liveness_images", p.LivenessImages)
	r.binary("document", p.Document)
	if p.DocumentBack != nil {
		r.binary("document_back", p.DocumentBack)
	}
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	if p.UserID != nil {
		r.UserIDHeader = p.UserID
	}
}

// BiometricKYC builds and sends POST /v3/biometric_kyc.
func BiometricKYC(ctx context.Context, d Doer, p models.BiometricKYCParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/biometric_kyc", Authenticated: true, Product: "biometric_kyc", NeedsPartnerIDHeader: true, BodyKind: BodyMultipart}
	r.scalar("country", p.Country)
	r.scalar("id_type", p.IDType)
	r.scalar("id_number", p.IDNumber)
	if p.SelfieImage != nil {
		r.binary("selfie_image", p.SelfieImage)
	}
	if len(p.LivenessImages) > 0 {
		r.binaryArray("liveness_images", p.LivenessImages)
	}
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	if p.SandboxResult != nil {
		r.scalar("sandbox_result", floatStr(*p.SandboxResult))
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	if p.UserID != nil {
		r.UserIDHeader = p.UserID
	}
	return d.Do(ctx, r, out)
}

// Registration builds and sends POST /v3/registration.
func Registration(ctx context.Context, d Doer, p models.RegistrationParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/registration", Authenticated: true, Product: "smart_selfie_registration", BodyKind: BodyMultipart}
	r.binary("selfie_image", p.SelfieImage)
	r.binaryArray("liveness_images", p.LivenessImages)
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.AllowNewEnroll != nil {
		r.scalar("allow_new_enroll", boolStr(*p.AllowNewEnroll))
	}
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	if p.SandboxResult != nil {
		r.scalar("sandbox_result", floatStr(*p.SandboxResult))
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	if p.UserID != nil {
		r.UserIDHeader = p.UserID
	}
	return d.Do(ctx, r, out)
}

// Authentication builds and sends POST /v3/authentication. The user_id is a
// body field for this operation, not the User-ID header.
func Authentication(ctx context.Context, d Doer, p models.AuthenticationParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/authentication", Authenticated: true, Product: "smart_selfie_authentication", BodyKind: BodyMultipart}
	r.scalar("user_id", p.UserID)
	r.binary("selfie_image", p.SelfieImage)
	r.binaryArray("liveness_images", p.LivenessImages)
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	if p.SandboxResult != nil {
		r.scalar("sandbox_result", floatStr(*p.SandboxResult))
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	return d.Do(ctx, r, out)
}

// Compare builds and sends POST /v3/compare. The optional user_id is a body field.
func Compare(ctx context.Context, d Doer, p models.CompareParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/compare", Authenticated: true, Product: "smart_selfie_compare", BodyKind: BodyMultipart}
	r.binary("selfie_image", p.SelfieImage)
	r.binary("comparison_image", p.ComparisonImage)
	r.scalar("comparison_image_type", p.ComparisonImageType)
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if len(p.LivenessImages) > 0 {
		r.binaryArray("liveness_images", p.LivenessImages)
	}
	if p.AllowNewEnroll != nil {
		r.scalar("allow_new_enroll", boolStr(*p.AllowNewEnroll))
	}
	if p.UserID != nil {
		r.scalar("user_id", *p.UserID)
	}
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	if p.SandboxResult != nil {
		r.scalar("sandbox_result", floatStr(*p.SandboxResult))
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	return d.Do(ctx, r, out)
}

// RetrieveStatus builds and sends GET /v3/status/{jobId}. A 404 is decoded
// into the JobStatus body (status "not_found") rather than raising.
func RetrieveStatus(ctx context.Context, d Doer, jobID string, out *models.JobStatus) error {
	r := &Request{
		Method:              "GET",
		Path:                "/v3/status/" + url.PathEscape(jobID),
		Authenticated:       true,
		Idempotent:          true,
		NotFoundReturnsBody: true,
	}
	return d.Do(ctx, r, out)
}

// Replay builds and sends POST /v3/replay/{job_id}. A callback override is
// sent as a multipart body with one callback_url text part; with no override
// no body is sent at all.
func Replay(ctx context.Context, d Doer, jobID string, p models.ReplayParams, out *models.ReplayCallbackResponse) error {
	r := &Request{
		Method:        "POST",
		Path:          "/v3/replay/" + url.PathEscape(jobID),
		Authenticated: true,
	}
	if p.CallbackURL != nil {
		r.BodyKind = BodyMultipart
		r.scalar("callback_url", *p.CallbackURL)
	}
	return d.Do(ctx, r, out)
}

// ReportFraud builds and sends POST /v3/users/{user_id}/report_fraud.
func ReportFraud(ctx context.Context, d Doer, userID string, p models.ReportFraudParams, out *models.ReportUserFraudResponse) error {
	r := &Request{
		Method:        "POST",
		Path:          "/v3/users/" + url.PathEscape(userID) + "/report_fraud",
		Authenticated: true,
		BodyKind:      BodyMultipart,
	}
	r.scalar("is_fraud", boolStr(p.IsFraud))
	r.scalar("reported_by", p.ReportedBy)
	if p.Reason != nil {
		r.scalar("reason", *p.Reason)
	}
	if p.Notes != nil {
		r.scalar("notes", *p.Notes)
	}
	return d.Do(ctx, r, out)
}

// BankCodes builds and sends GET /v3/services/bank_codes (unauthenticated).
func BankCodes(ctx context.Context, d Doer, p models.BankCodesParams, out *models.BankCodesResponse) error {
	r := &Request{Method: "GET", Path: "/v3/services/bank_codes", Idempotent: true, Query: url.Values{}}
	if p.Country != nil {
		r.Query.Set("country", *p.Country)
	}
	return d.Do(ctx, r, out)
}

// SupportedIDTypes builds and sends GET /v3/services/supported_id_types (unauthenticated).
func SupportedIDTypes(ctx context.Context, d Doer, p models.SupportedIDTypesParams, out *models.SupportedIDTypesResponse) error {
	r := &Request{Method: "GET", Path: "/v3/services/supported_id_types", Idempotent: true, Query: url.Values{}}
	if p.Country != nil {
		r.Query.Set("country", *p.Country)
	}
	return d.Do(ctx, r, out)
}

// SupportedDocuments builds and sends GET /v3/services/supported_documents (unauthenticated).
func SupportedDocuments(ctx context.Context, d Doer, p models.SupportedDocumentsParams, out *models.SupportedDocumentsResponse) error {
	r := &Request{Method: "GET", Path: "/v3/services/supported_documents", Idempotent: true, Query: url.Values{}}
	if p.Continent != nil {
		r.Query.Set("continent", *p.Continent)
	}
	if p.CountryCode != nil {
		r.Query.Set("country_code", *p.CountryCode)
	}
	if p.Locale != nil {
		r.Query.Set("locale", *p.Locale)
	}
	return d.Do(ctx, r, out)
}

// IDStatus builds and sends GET /v3/services/id_status (authenticated).
func IDStatus(ctx context.Context, d Doer, p models.IDStatusParams, out *models.IDStatusResponse) error {
	r := &Request{Method: "GET", Path: "/v3/services/id_status", Authenticated: true, Idempotent: true, Query: url.Values{}}
	r.Query.Set("country", p.Country)
	r.Query.Set("id_type", p.IDType)
	return d.Do(ctx, r, out)
}

// ResetIDNumberRateLimit builds and sends POST /v3/services/id_number_rate_limit_reset.
// The token carries no product claim. The call is not retried.
func ResetIDNumberRateLimit(ctx context.Context, d Doer, p models.RateLimitResetParams, out *models.RateLimitResetResponse) error {
	r := &Request{Method: "POST", Path: "/v3/services/id_number_rate_limit_reset", Authenticated: true, BodyKind: BodyMultipart}
	r.scalar("country", p.Country)
	r.scalar("id_type", p.IDType)
	r.scalar("id_number", p.IDNumber)
	return d.Do(ctx, r, out)
}

func buildAMLParts(r *Request, p models.OneTimeAMLParams) {
	r.jsonPart("countries", p.Countries)
	r.scalar("full_name", p.FullName)
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.BirthYear != nil {
		r.scalar("birth_year", *p.BirthYear)
	}
	if p.StrictMatch != nil {
		r.scalar("strict_match", boolStr(*p.StrictMatch))
	}
	if p.Aliases != nil {
		r.jsonPart("aliases", p.Aliases)
	}
	if p.SearchExistingUser != nil {
		r.scalar("search_existing_user", boolStr(*p.SearchExistingUser))
	}
	if p.UserID != nil {
		r.scalar("user_id", *p.UserID)
	}
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
}

// OneTimeAML builds and sends POST /v3/aml. The user_id is a body field.
func OneTimeAML(ctx context.Context, d Doer, p models.OneTimeAMLParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/aml", Authenticated: true, Product: "one_time_aml", BodyKind: BodyMultipart}
	buildAMLParts(r, p)
	return d.Do(ctx, r, out)
}

// OneTimeAMLSync builds and sends POST /v3/aml/sync. The SmileID-Idempotency-Key
// header is sent when set, and makes the call safe to retry.
func OneTimeAMLSync(ctx context.Context, d Doer, p models.OneTimeAMLSyncParams, out *models.OneTimeAMLResult) error {
	r := &Request{Method: "POST", Path: "/v3/aml/sync", Authenticated: true, Product: "one_time_aml", BodyKind: BodyMultipart}
	r.ResponseHeaders = map[string]*string{
		"SmileID-Job-ID":     &out.JobID,
		"User-ID":            &out.UserID,
		"Response-Signature": &out.ResponseSignature,
		"Response-Timestamp": &out.ResponseTimestamp,
	}
	buildAMLParts(r, p.OneTimeAMLParams)
	if p.IdempotencyKey != nil {
		r.Headers = map[string]string{"SmileID-Idempotency-Key": *p.IdempotencyKey}
		r.Idempotent = true
	}
	return d.Do(ctx, r, out)
}

// AMLMonitoring builds and sends POST /v3/aml/monitoring. The user_id is a body field.
func AMLMonitoring(ctx context.Context, d Doer, p models.AMLMonitoringParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/aml/monitoring", Authenticated: true, Product: "aml", BodyKind: BodyMultipart}
	r.jsonPart("countries", p.Countries)
	if p.FullName != nil {
		r.scalar("full_name", *p.FullName)
	}
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.BirthYear != nil {
		r.scalar("birth_year", *p.BirthYear)
	}
	if p.StrictMatch != nil {
		r.scalar("strict_match", boolStr(*p.StrictMatch))
	}
	if p.Aliases != nil {
		r.jsonPart("aliases", p.Aliases)
	}
	if p.SearchExistingUser != nil {
		r.scalar("search_existing_user", boolStr(*p.SearchExistingUser))
	}
	if p.UserID != nil {
		r.scalar("user_id", *p.UserID)
	}
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	return d.Do(ctx, r, out)
}

// AMLMonitoringNews builds and sends GET /v3/aml/monitoring/{job_id}/news/{reference}.
func AMLMonitoringNews(ctx context.Context, d Doer, jobID, reference string, p models.AMLMonitoringNewsParams, out *models.AMLMonitoringNewsResponse) error {
	r := &Request{
		Method:        "GET",
		Path:          "/v3/aml/monitoring/" + url.PathEscape(jobID) + "/news/" + url.PathEscape(reference),
		Authenticated: true,
		Product:       "aml",
		Idempotent:    true,
		Query:         url.Values{},
	}
	r.Query.Set("news_category", p.NewsCategory)
	if p.Page != nil {
		r.Query.Set("page", strconv.Itoa(*p.Page))
	}
	if p.Limit != nil {
		r.Query.Set("limit", strconv.Itoa(*p.Limit))
	}
	return d.Do(ctx, r, out)
}

// PhoneVerification builds and sends POST /v3/phone. The user_id is a body field.
func PhoneVerification(ctx context.Context, d Doer, p models.PhoneVerificationParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/phone", Authenticated: true, Product: "phone_number_verification", BodyKind: BodyMultipart}
	r.scalar("country", p.Country)
	r.scalar("phone_number", p.PhoneNumber)
	if p.Operator != nil {
		r.scalar("operator", *p.Operator)
	}
	if p.IDNumber != nil {
		r.scalar("id_number", *p.IDNumber)
	}
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.UserID != nil {
		r.scalar("user_id", *p.UserID)
	}
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	return d.Do(ctx, r, out)
}

// AddressVerification builds and sends POST /v3/address. The user_id is a body field.
func AddressVerification(ctx context.Context, d Doer, p models.AddressVerificationParams, out *models.AcceptedResponse) error {
	r := &Request{Method: "POST", Path: "/v3/address", Authenticated: true, Product: "address_verification", BodyKind: BodyMultipart}
	r.scalar("address", p.Address)
	r.scalar("country", p.Country)
	if p.IDNumber != nil {
		r.scalar("id_number", *p.IDNumber)
	}
	if p.UtilityNumber != nil {
		r.scalar("utility_number", *p.UtilityNumber)
	}
	if p.UtilityProvider != nil {
		r.scalar("utility_provider", *p.UtilityProvider)
	}
	if p.UtilityType != nil {
		r.scalar("utility_type", *p.UtilityType)
	}
	r.jsonPart("user_details", p.UserDetails)
	r.jsonPart("consent", p.Consent)
	if p.UserID != nil {
		r.scalar("user_id", *p.UserID)
	}
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	addOptionalCommon(r, p.PartnerParams, p.Metadata, p.DeviceDetails)
	return d.Do(ctx, r, out)
}

// CreateSmileLink builds and sends POST /v3/smile_links. The token carries no
// product claim. The call is not retried: a repeated submission would create
// a second link.
func CreateSmileLink(ctx context.Context, d Doer, p models.CreateSmileLinkParams, out *models.SmileLinkCreated) error {
	r := &Request{Method: "POST", Path: "/v3/smile_links", Authenticated: true, BodyKind: BodyMultipart}
	r.jsonPart("id_types", p.IDTypes)
	r.scalar("name", p.Name)
	if p.CompanyName != nil {
		r.scalar("company_name", *p.CompanyName)
	}
	if p.Description != nil {
		r.scalar("description", *p.Description)
	}
	r.scalar("notice_privacy_policy_url", p.NoticePrivacyPolicyURL)
	r.scalar("is_single_use", boolStr(p.IsSingleUse))
	if p.CallbackURL != nil {
		r.scalar("callback_url", *p.CallbackURL)
	}
	if p.ExpiresAt != nil {
		r.scalar("expires_at", *p.ExpiresAt)
	}
	if p.LogoURL != nil {
		r.scalar("logo_url", *p.LogoURL)
	}
	if p.RedirectURL != nil {
		r.scalar("redirect_url", *p.RedirectURL)
	}
	if p.ThemeColor != nil {
		r.scalar("theme_color", *p.ThemeColor)
	}
	if p.PartnerParams != nil {
		r.jsonPart("partner_params", p.PartnerParams)
	}
	if p.UserID != nil {
		r.scalar("user_id", *p.UserID)
	}
	return d.Do(ctx, r, out)
}

// ListSmileLinks builds and sends GET /v3/smile_links.
func ListSmileLinks(ctx context.Context, d Doer, p models.ListSmileLinksParams, out *models.SmileLinkListResponse) error {
	r := &Request{Method: "GET", Path: "/v3/smile_links", Authenticated: true, Idempotent: true, Query: url.Values{}}
	if p.Limit != nil {
		r.Query.Set("limit", strconv.Itoa(*p.Limit))
	}
	if p.Page != nil {
		r.Query.Set("page", strconv.Itoa(*p.Page))
	}
	if p.SingleUse != nil {
		r.Query.Set("single_use", boolStr(*p.SingleUse))
	}
	return d.Do(ctx, r, out)
}

// GetSmileLink builds and sends GET /v3/smile_links/{refId}.
func GetSmileLink(ctx context.Context, d Doer, refID string, out *models.SmileLink) error {
	r := &Request{
		Method:        "GET",
		Path:          "/v3/smile_links/" + url.PathEscape(refID),
		Authenticated: true,
		Idempotent:    true,
	}
	return d.Do(ctx, r, out)
}

// UpdateSmileLink builds and sends PUT /v3/smile_links/{refId}. Only the
// fields that are set are sent. The call is retried: the update sends no
// emails or webhooks and bills nothing, so a repeat is safe.
func UpdateSmileLink(ctx context.Context, d Doer, refID string, p models.UpdateSmileLinkParams, out *models.SmileLink) error {
	r := &Request{
		Method:        "PUT",
		Path:          "/v3/smile_links/" + url.PathEscape(refID),
		Authenticated: true,
		Idempotent:    true,
		BodyKind:      BodyMultipart,
	}
	if p.IDTypes != nil {
		r.jsonPart("id_types", p.IDTypes)
	}
	if p.IsDisabled != nil {
		r.scalar("is_disabled", boolStr(*p.IsDisabled))
	}
	return d.Do(ctx, r, out)
}
