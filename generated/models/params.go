package models

// EnhancedKYCParams holds the request fields for enhanced KYC verification.
type EnhancedKYCParams struct {
	Country       string
	IDType        string
	IDNumber      string
	UserDetails   UserDetails
	Consent       Consent
	CallbackURL   *string
	BankCode      *string
	Operator      *string
	PartnerParams map[string]string
	Metadata      []MetadataEntry
	DeviceDetails []DeviceDetail
	UserID        *string // sent in the request body
}

// BasicKYCParams holds the request fields for Basic KYC verification
// (POST /v3/basic_kyc and POST /v3/basic_kyc/sync). The user details need
// given names, a last name, and an email or a phone number. CallbackURL is
// optional. When the async operation omits it, the result goes to the
// partner's default callback. The sync operation ignores it.
type BasicKYCParams struct {
	Country       string
	IDType        string
	IDNumber      string
	UserDetails   UserDetails
	Consent       Consent
	CallbackURL   *string
	BankCode      *string
	Operator      *string
	PartnerParams map[string]string
	Metadata      []MetadataEntry
	DeviceDetails []DeviceDetail
}

// DocumentVerificationParams holds the request fields for document
// verification and enhanced document verification. IDType is optional for
// documents.Verify and required for documents.VerifyEnhanced.
type DocumentVerificationParams struct {
	SelfieImage    *BinaryInput
	LivenessImages []*BinaryInput
	Document       *BinaryInput
	DocumentBack   *BinaryInput
	Consent        Consent
	Country        string
	IDType         *string
	UserDetails    UserDetails
	CallbackURL    *string
	PartnerParams  map[string]string
	Metadata       []MetadataEntry
	DeviceDetails  []DeviceDetail
	UserID         *string // sent in the request body
}

// ResidencyDocumentVerificationParams holds the request fields for residency
// document verification (POST /v3/residency_document_verification). Visa is
// required. IDType defaults to "PASSPORT" when empty; any other value is rejected.
type ResidencyDocumentVerificationParams struct {
	SelfieImage    *BinaryInput
	LivenessImages []*BinaryInput
	Document       *BinaryInput
	DocumentBack   *BinaryInput
	Visa           *BinaryInput
	Consent        Consent
	Country        string
	IDType         string
	UserDetails    UserDetails
	CallbackURL    *string
	PartnerParams  map[string]string
	Metadata       []MetadataEntry
	DeviceDetails  []DeviceDetail
	UserID         *string // sent in the request body
}

// BiometricKYCParams holds the request fields for biometric KYC verification.
// SelfieImage and LivenessImages are required unless the call passes
// usesmileid.WithEnrolledImage.
type BiometricKYCParams struct {
	SelfieImage    *BinaryInput
	LivenessImages []*BinaryInput
	Consent        Consent
	Country        string
	IDType         string
	IDNumber       string
	UserDetails    UserDetails
	CallbackURL    *string
	SandboxResult  *float64
	PartnerParams  map[string]string
	Metadata       []MetadataEntry
	DeviceDetails  []DeviceDetail
	UserID         *string // sent in the request body
}

// RegistrationParams holds the request fields for biometric enrollment.
// AllowNewEnroll true lets a passing job replace the enrolled user's selfie. It
// needs UserID and is sent on the token request, never in the job body.
type RegistrationParams struct {
	SelfieImage    *BinaryInput
	LivenessImages []*BinaryInput
	Consent        Consent
	UserDetails    UserDetails
	AllowNewEnroll *bool
	CallbackURL    *string
	SandboxResult  *float64
	PartnerParams  map[string]string
	Metadata       []MetadataEntry
	DeviceDetails  []DeviceDetail
	UserID         *string // sent in the request body
}

// AuthenticationParams holds the request fields for biometric authentication.
// UserID is required and routed to the request body (not the User-ID header).
type AuthenticationParams struct {
	UserID         string
	SelfieImage    *BinaryInput
	LivenessImages []*BinaryInput
	Consent        Consent
	UserDetails    UserDetails
	CallbackURL    *string
	SandboxResult  *float64
	PartnerParams  map[string]string
	Metadata       []MetadataEntry
	DeviceDetails  []DeviceDetail
}

// CompareParams holds the request fields for the smart selfie compare
// operation. UserID is optional and routed to the request body. AllowNewEnroll
// works as for RegistrationParams: it is sent on the token request and needs
// UserID.
type CompareParams struct {
	SelfieImage         *BinaryInput
	ComparisonImage     *BinaryInput
	ComparisonImageType string
	Consent             Consent
	UserDetails         UserDetails
	LivenessImages      []*BinaryInput
	AllowNewEnroll      *bool
	UserID              *string
	CallbackURL         *string
	SandboxResult       *float64
	PartnerParams       map[string]string
	Metadata            []MetadataEntry
	DeviceDetails       []DeviceDetail
}

// ReplayParams holds the optional fields for a callback replay.
type ReplayParams struct {
	CallbackURL *string
}

// ReportFraudParams holds the request fields for reporting user fraud.
type ReportFraudParams struct {
	IsFraud    bool
	ReportedBy string
	Reason     *string
	Notes      *string
}

// FlagFraudParams holds the fields for the FlagFraud convenience wrapper.
type FlagFraudParams struct {
	Reason     string
	Notes      *string
	ReportedBy string
}

// ClearFraudParams holds the fields for the ClearFraud convenience wrapper.
type ClearFraudParams struct {
	Notes      string
	ReportedBy string
}

// IDStatusParams holds the query fields for GET /v3/services/id_status.
//
// SandboxStatus is sandbox only. It fakes the provider's state: "online" (the
// default), "interruption", "offline" or "no_data" (a 400 no-data error).
// Production ignores it but still rejects a value not on that list.
type IDStatusParams struct {
	Country       string
	IDType        string
	SandboxStatus *string
}

// RateLimitResetParams holds the multipart fields for
// POST /v3/services/id_number_rate_limit_reset.
type RateLimitResetParams struct {
	Country  string
	IDType   string
	IDNumber string
}

// BankCodesParams holds the optional query for GET /v3/services/bank_codes.
type BankCodesParams struct {
	Country *string
}

// SupportedIDTypesParams holds the optional query for GET
// /v3/services/supported_id_types.
type SupportedIDTypesParams struct {
	Country *string
}

// SupportedDocumentsParams holds the optional query for GET
// /v3/services/supported_documents.
type SupportedDocumentsParams struct {
	Continent   *string
	CountryCode *string
	Locale      *string
}

// OneTimeAMLParams holds the request fields for One-Time AML screening
// (POST /v3/aml and POST /v3/aml/sync). Countries and FullName are required.
// Countries and Aliases are sent as JSON-encoded array strings. UserID is a
// body field and is required when SearchExistingUser is true.
type OneTimeAMLParams struct {
	Countries          []string
	FullName           string
	Consent            Consent
	UserDetails        UserDetails
	BirthYear          *string
	StrictMatch        *bool
	Aliases            []string
	SearchExistingUser *bool
	UserID             *string
	CallbackURL        *string
	PartnerParams      map[string]string
	Metadata           []MetadataEntry
	DeviceDetails      []DeviceDetail
}

// OneTimeAMLSyncParams holds the request fields for the synchronous One-Time
// AML screening. CallbackURL is optional and never triggers a webhook.
// IdempotencyKey, when set, is sent as the SmileID-Idempotency-Key header so a
// repeated submission returns the original result instead of a second,
// separately billed screening.
type OneTimeAMLSyncParams struct {
	OneTimeAMLParams
	IdempotencyKey *string
}

// AMLMonitoringParams holds the request fields for AML Monitoring screening
// (POST /v3/aml/monitoring). Countries is required. FullName is required
// unless SearchExistingUser is true, and UserID is then required.
type AMLMonitoringParams struct {
	Countries          []string
	FullName           *string
	Consent            Consent
	UserDetails        UserDetails
	BirthYear          *string
	StrictMatch        *bool
	Aliases            []string
	SearchExistingUser *bool
	UserID             *string
	CallbackURL        *string
	PartnerParams      map[string]string
	Metadata           []MetadataEntry
	DeviceDetails      []DeviceDetail
}

// AMLMonitoringNewsParams holds the query fields for
// GET /v3/aml/monitoring/{job_id}/news/{reference}. NewsCategory is required;
// Page and Limit default to 1 and 25 on the server.
type AMLMonitoringNewsParams struct {
	NewsCategory string
	Page         *int
	Limit        *int
}

// PhoneVerificationParams holds the request fields for phone number
// verification (POST /v3/phone). Country is a two-letter code. PhoneNumber is
// in E.164 format. Operator is required for Ghana ("MTN", "VODAFONE" or
// "AIRTELTIGO") and ignored elsewhere. IDNumber is required for Kenya. UserID
// is a body field.
type PhoneVerificationParams struct {
	Country       string
	PhoneNumber   string
	Operator      *string
	IDNumber      *string
	Consent       Consent
	UserDetails   UserDetails
	UserID        *string
	CallbackURL   *string
	PartnerParams map[string]string
	Metadata      []MetadataEntry
	DeviceDetails []DeviceDetail
}

// AddressVerificationParams holds the request fields for address verification
// (POST /v3/address). Country is "NG" or "ZA". Provide IDNumber or
// UtilityNumber: Nigeria requires UtilityNumber, UtilityProvider and
// UtilityType ("PrePaid" or "PostPaid"), and South Africa requires IDNumber.
// UserID is a body field.
type AddressVerificationParams struct {
	Address         string
	Country         string
	IDNumber        *string
	UtilityNumber   *string
	UtilityProvider *string
	UtilityType     *string
	Consent         Consent
	UserDetails     UserDetails
	UserID          *string
	CallbackURL     *string
	PartnerParams   map[string]string
	Metadata        []MetadataEntry
	DeviceDetails   []DeviceDetail
}

// CreateSmileLinkParams holds the request fields for creating a Smile Link
// (POST /v3/smile_links). IDTypes, Name, NoticePrivacyPolicyURL and
// IsSingleUse are required. IDTypes is sent as a JSON-encoded array.
type CreateSmileLinkParams struct {
	IDTypes                []SmileLinkIDType
	Name                   string
	CompanyName            *string
	Description            *string
	NoticePrivacyPolicyURL string
	IsSingleUse            bool
	CallbackURL            *string
	ExpiresAt              *string // RFC 3339 date-time
	LogoURL                *string
	RedirectURL            *string
	ThemeColor             *string
	PartnerParams          map[string]interface{}
	UserID                 *string
}

// UpdateSmileLinkParams holds the fields for updating a Smile Link
// (PUT /v3/smile_links/{refId}). At least one field must be set. IDTypes
// replaces the link's current id_types.
type UpdateSmileLinkParams struct {
	IDTypes    []SmileLinkIDType
	IsDisabled *bool
}

// ListSmileLinksParams holds the optional query for GET /v3/smile_links.
// Limit defaults to 20 (maximum 100) and Page to 1 on the server. SingleUse
// filters to single-use (true) or reusable (false) links.
type ListSmileLinksParams struct {
	Limit     *int
	Page      *int
	SingleUse *bool
}
