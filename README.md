# Smile ID Go SDK

The official Go server-side SDK for the [Smile ID](https://smileidentity.com) V3 APIs. It covers every V3 operation, manages authentication for you, and depends only on the Go standard library.

## Requirements

- Go 1.21 or later.

## Installation

```bash
go get github.com/smileidentity/smileid-sdk-go/v13
```

Import the root package:

```go
import "github.com/smileidentity/smileid-sdk-go/v13"
```

The import path ends in `/v13` because the module is at major version 13. In code you refer to the package as `usesmileid`.

## Authentication

Construct a client with your partner ID and API key. Before each request the SDK fetches a short-lived token from the Smile ID API. A verification job's token is bound to that job's product and, when the job names one, its user; other calls get a token with neither. You never handle a token directly.

```go
client, err := usesmileid.NewClient(usesmileid.Config{
    PartnerID: "1234",
    APIKey:    os.Getenv("SMILE_API_KEY"),
})
if err != nil {
    log.Fatal(err)
}
```

Partner ids are displayed zero-padded (for example 002) but must be passed without leading zeros (2).

Keep your API key out of source control. Read it from the environment or a secret manager.

## Environment selection

The client uses the sandbox by default. Set `Environment` to switch to production.

```go
client, err := usesmileid.NewClient(usesmileid.Config{
    PartnerID:   "1234",
    APIKey:      os.Getenv("SMILE_API_KEY"),
    Environment: usesmileid.Production,
})
```

`Environment` accepts only `usesmileid.Sandbox` or `usesmileid.Production` (or the empty zero value, which means sandbox); anything else fails at construction.

Those are the only two named environments. To reach any other host, set `BaseURL`. It wins over `Environment`.

```go
client, err := usesmileid.NewClient(usesmileid.Config{
    PartnerID: "2",
    APIKey:    os.Getenv("SMILE_API_KEY"),
    BaseURL:   "https://your-environment.example.com",
})
```

`Config` also accepts:

- `DefaultCallbackURL` — used when a call omits a callback URL.
- `Timeout` — the per-request timeout (default 30s), enforced through the context.
- `MaxRetries` — retries for idempotent operations (default 2; a negative value disables them).
- `HTTPClient` — an injected `*http.Client` for testing or proxies.

Every method takes a `context.Context` as its first argument and accepts optional per-request options, such as `usesmileid.WithTimeout` and `usesmileid.WithCallbackURL`.

### URLs must be https

`BaseURL` must be an absolute `https` URL with no query or fragment; there is no insecure override. Callback URLs — `DefaultCallbackURL`, the `CallbackURL` params field, and `WithCallbackURL` — must also be absolute `https` URLs. An insecure URL returns a `*ValidationError` before any request is sent.

## Building consent and user details

Every entry endpoint needs consent and user details. Use the `GrantConsent` helper, and set at least one of email or phone number on user details — the SDK checks this before sending.

```go
consent := usesmileid.GrantConsent(time.Now(), "EN", "https://example.com/privacy")

userDetails := usesmileid.UserDetails{
    GivenNames: "Amina Fatou",
    LastName:   "Clearwater",
    Email:      usesmileid.String("amina.clearwater@example.com"),
}
```

Non-production environments match test identities on given names, last name and email. The identity above resolves to `clear`; an unrecognised identity resolves to `block`.

`usesmileid.String`, `usesmileid.Bool`, `usesmileid.Float64` and the generic `usesmileid.Ptr` return pointers for the optional fields on params structs.

## Supplying images

Image fields accept a file path, a byte slice or a reader:

```go
usesmileid.FromFile("selfie.jpg")
usesmileid.FromBytes(buf, "selfie.jpg")
usesmileid.FromReader(r, "selfie.jpg")
```

The SDK sends `image/jpeg` for selfie, liveness and comparison images. For the document and document back it detects PNG by file extension or magic bytes. To force a type, call `WithContentType` on the input.

## Usage

### Enhanced KYC

```go
accepted, err := client.EnhancedKYC.Verify(ctx, usesmileid.EnhancedKYCParams{
    Country:     "NG",
    IDType:      "NIN",
    IDNumber:    "12345678901",
    UserDetails: userDetails,
    Consent:     consent,
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(accepted.JobID, accepted.IsAccepted())
```

### Enhanced KYC sync

`VerifySync` runs the same Enhanced KYC verification as `Verify` and returns the result in the response instead of delivering it to your callback URL. The result is the payload the webhook would have carried.

```go
result, err := client.EnhancedKYC.VerifySync(ctx, usesmileid.EnhancedKYCParams{
    Country:     "NG",
    IDType:      "NIN",
    IDNumber:    "12345678901",
    UserDetails: userDetails,
    Consent:     consent,
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(result.JobID, result.Status)
if result.Reason != nil {
    fmt.Println(*result.Reason)
}
```

`result.JobID` is the Smile job ID, from the `SmileID-Job-ID` response header, or from the body's `job_id` when the header is absent. `result.UserID` comes from the `User-ID` header or the body's `user_id` in the same way. `result.Raw` holds the whole response body, including the ID authority's data that has no typed field. The sync endpoint ignores `callback_url`, so `VerifySync` never sends the client's default callback URL.

The result carries the response's `Response-Signature` and `Response-Timestamp` headers in `result.ResponseSignature` and `result.ResponseTimestamp`, so you can check them with your own webhook verification code. The SDK does not verify them.

`VerifySync` is not retried. If the ID authority does not answer in time (408) or is unavailable (424), or the call fails after the job was created (500), the error's `JobID` names the recorded job. The job may still have run, and resubmitting runs and bills a second lookup, so don't resubmit. Read the outcome with `Verifications.Retrieve`, exactly as for Basic KYC sync below. A 500 with no `JobID` means the job wasn't created.

### Basic KYC

Basic KYC checks the details you submit against the ID authority's record and reports a match verdict per field. It never returns the record itself. `Verify` returns an accepted job and delivers the result to your callback URL. `VerifySync` returns the result in the response.

```go
params := usesmileid.BasicKYCParams{
    Country:     "NG",
    IDType:      "NIN",
    IDNumber:    "12345678901",
    UserDetails: userDetails,
    Consent:     consent,
}

accepted, err := client.BasicKYC.Verify(ctx, params)

result, err := client.BasicKYC.VerifySync(ctx, params)
fmt.Println(result.Status)
if result.MatchResults != nil {
    fmt.Println(result.MatchResults.Overall)
}
```

`result.JobID` is the Smile job ID, from the `SmileID-Job-ID` response header. `result.UserID`, `result.ResponseSignature` and `result.ResponseTimestamp` hold the `User-ID`, `Response-Signature` and `Response-Timestamp` response headers, for checking with your own webhook verification code. The SDK does not verify them, and they are empty on a callback payload. `MatchResults` is nil when the check produced no verdict. The sync endpoint ignores `callback_url`, so `VerifySync` never sends the client's default callback URL.

`VerifySync` is not retried. If the ID authority does not answer in time (408) or is unavailable (424), the call returns an `*Error` whose `JobID` names the recorded job. The job may still have run, and resubmitting runs and bills a second lookup, so don't resubmit automatically. Read the outcome with `Verifications.Retrieve` instead:

```go
result, err := client.BasicKYC.VerifySync(ctx, params)
var jobID string
var httpErr *usesmileid.Error   // 408 and 424
var apiErr *usesmileid.APIError // 500
switch {
case errors.As(err, &httpErr) && (httpErr.StatusCode == 408 || httpErr.StatusCode == 424):
    jobID = httpErr.JobID
case errors.As(err, &apiErr) && apiErr.StatusCode == 500:
    jobID = apiErr.JobID
}
if jobID != "" {
    status, err := client.Verifications.Retrieve(ctx, jobID)
    if err == nil {
        fmt.Println(status.Status)
    }
}
```

A 500 (`*APIError`) with a `JobID` failed after the job was created, so it is handled the same way. If it has no `JobID`, the job wasn't created. Other errors, such as a 400 (`*InvalidRequestError`) or 401 (`*AuthenticationError`), are not matched and never reach `Retrieve`.

### Document verification

```go
accepted, err := client.Documents.Verify(ctx, usesmileid.DocumentVerificationParams{
    Country:        "NG",
    SelfieImage:    usesmileid.FromFile("selfie.jpg"),
    LivenessImages: []*usesmileid.BinaryInput{usesmileid.FromFile("live1.jpg"), usesmileid.FromFile("live2.jpg")},
    Document:       usesmileid.FromFile("document.jpg"),
    UserDetails:    userDetails,
    Consent:        consent,
})
```

### Enhanced document verification

`VerifyEnhanced` requires `IDType`.

```go
accepted, err := client.Documents.VerifyEnhanced(ctx, usesmileid.DocumentVerificationParams{
    Country:        "NG",
    IDType:         usesmileid.String("PASSPORT"),
    SelfieImage:    usesmileid.FromFile("selfie.jpg"),
    LivenessImages: liveness,
    Document:       usesmileid.FromFile("document.jpg"),
    UserDetails:    userDetails,
    Consent:        consent,
})
```

### Residency document verification

`VerifyResidency` reads the visa endorsed in a passport. `Visa` is required. `IDType` is optional and defaults to `PASSPORT`; any other value returns a `*ValidationError` before the request is sent.

```go
accepted, err := client.Documents.VerifyResidency(ctx, usesmileid.ResidencyDocumentVerificationParams{
    Country:        "ZA",
    SelfieImage:    usesmileid.FromFile("selfie.jpg"),
    LivenessImages: liveness,
    Document:       usesmileid.FromFile("passport.jpg"),
    Visa:           usesmileid.FromFile("visa.jpg"),
    UserDetails:    userDetails,
    Consent:        consent,
})
```

#### Compare a document with the enrolled selfie

To compare the document with a user's enrolled selfie instead of a fresh capture, pass `usesmileid.WithEnrolledImage()` and the enrolled `UserID` to `Verify`, `VerifyEnhanced` or `VerifyResidency`. Without a `UserID`, the call returns a `*ValidationError` before anything is sent. The SDK does not send `SelfieImage`, because the API ignores it. `LivenessImages` may be omitted, or sent to be checked against the enrolled selfie. If the user has no enrolled selfie, the job ends with status `error`.

```go
accepted, err := client.Documents.Verify(ctx, usesmileid.DocumentVerificationParams{
    UserID:      usesmileid.String("user_123"),
    Country:     "NG",
    Document:    usesmileid.FromFile("document.jpg"),
    UserDetails: userDetails,
    Consent:     consent,
}, usesmileid.WithEnrolledImage())
```

### Biometric KYC

```go
accepted, err := client.BiometricKYC.Verify(ctx, usesmileid.BiometricKYCParams{
    Country:        "NG",
    IDType:         "NIN",
    IDNumber:       "12345678901",
    SelfieImage:    usesmileid.FromFile("selfie.jpg"),
    LivenessImages: liveness,
    UserDetails:    userDetails,
    Consent:        consent,
})
```

To verify against a user's enrolled selfie instead of a fresh capture, pass `usesmileid.WithEnrolledImage()` and the enrolled `UserID`; the selfie and liveness images may then be omitted.

```go
accepted, err := client.BiometricKYC.Verify(ctx, usesmileid.BiometricKYCParams{
    UserID:      usesmileid.String("user_123"),
    Country:     "NG",
    IDType:      "NIN",
    IDNumber:    "12345678901",
    UserDetails: userDetails,
    Consent:     consent,
}, usesmileid.WithEnrolledImage())
```

### Biometric enrollment

```go
accepted, err := client.Biometric.Enroll(ctx, usesmileid.RegistrationParams{
    SelfieImage:    usesmileid.FromFile("selfie.jpg"),
    LivenessImages: liveness,
    UserDetails:    userDetails,
    Consent:        consent,
})
```

To let a passing job replace the selfie of a user who is already enrolled, set `AllowNewEnroll: usesmileid.Bool(true)` and pass that user's `UserID`. `Biometric.Compare` takes the same field. Without a `UserID`, the call returns a `*ValidationError` before anything is sent. The SDK sends it on the token request, the only place the API accepts it.

### Biometric authentication

`UserID`, `SelfieImage` and `LivenessImages` are required.

```go
accepted, err := client.Biometric.Authenticate(ctx, usesmileid.AuthenticationParams{
    UserID:         "user_123",
    SelfieImage:    usesmileid.FromFile("selfie.jpg"),
    LivenessImages: liveness,
    UserDetails:    userDetails,
    Consent:        consent,
})
```

### Biometric compare

```go
accepted, err := client.Biometric.Compare(ctx, usesmileid.CompareParams{
    SelfieImage:         usesmileid.FromFile("selfie.jpg"),
    ComparisonImage:     usesmileid.FromFile("id_photo.jpg"),
    ComparisonImageType: usesmileid.ComparisonImageTypeIDPhoto,
    UserDetails:         userDetails,
    Consent:             consent,
})
```

### Retrieve a verification

`Retrieve` returns a `JobStatus`. A job that is not found comes back with status `not_found` rather than as an error, so polling can tell the two apart.

```go
status, err := client.Verifications.Retrieve(ctx, "job_...")
if err != nil {
    log.Fatal(err)
}
fmt.Println(status.Status, status.Message)
// clear Job completed
```

`status.CreatedAt` is when the API generated the response, for example `2026-07-07T12:34:56.000Z`.

`Status` is `processing` while the job runs, `not_found` for an unknown job, and otherwise the decision itself: `clear`, `block`, `attention` or `error`. `Message` is human-readable text, not the decision. `status.IsComplete()` reports whether the job reached a decision.

### Wait for completion

```go
status, err := client.Verifications.WaitUntilComplete(ctx, "job_...", usesmileid.WaitOptions{
    Interval: 2 * time.Second,
    Timeout:  60 * time.Second,
})
```

`WaitUntilComplete` polls while the status is `processing` and returns as soon as the job reaches a decision, whichever one it is.

`WaitOptions` defaults to a 2s interval, a 60s timeout, and treating a not-found job as still pending. Set `TreatNotFoundAsPending: usesmileid.Bool(false)` to return a not-found status straight away. On timeout the method returns a `*usesmileid.TimeoutError`.

### Replay a callback

```go
replay, err := client.Verifications.Replay(ctx, "job_...", usesmileid.ReplayParams{
    CallbackURL: usesmileid.String("https://partner.example.com/webhook"),
})
```

### Report, flag and clear fraud

```go
_, err := client.Users.ReportFraud(ctx, "user_123", usesmileid.ReportFraudParams{
    IsFraud:    true,
    Reason:     usesmileid.String(usesmileid.ReasonAccountTakeover),
    ReportedBy: "risk@partner.example",
})

_, err = client.Users.FlagFraud(ctx, "user_123", usesmileid.FlagFraudParams{
    Reason:     usesmileid.ReasonFirstPartyFraud,
    ReportedBy: "risk@partner.example",
})

_, err = client.Users.ClearFraud(ctx, "user_123", usesmileid.ClearFraudParams{
    Notes:      "Cleared by appeals review",
    ReportedBy: "risk@partner.example",
})
```

A fraud report needs a reason when `IsFraud` is true, and notes when it is false or the reason is `OTHER`. The SDK enforces these rules before sending.

### AML screening and monitoring

One-Time AML screens a name against sanctions, PEP and adverse-media lists. `Screen` returns an accepted job and delivers the result to your callback URL. `ScreenSync` returns the terminal result in the response. Set `IdempotencyKey` (16 to 128 characters of `A-Z a-z 0-9 - _`) so a retry returns the original result instead of a second, billed screening.

```go
params := usesmileid.OneTimeAMLParams{
    Countries:   []string{"NG", "KE"},
    FullName:    "John Doe",
    UserDetails: userDetails,
    Consent:     consent,
}

accepted, err := client.AML.Screen(ctx, params)

result, err := client.AML.ScreenSync(ctx, usesmileid.OneTimeAMLSyncParams{
    OneTimeAMLParams: params,
    IdempotencyKey:   usesmileid.String("onboarding-8f14e45fceea167a"),
})
fmt.Println(result.JobID, result.Status, result.NoOfPersonsFound)
```

`result.JobID` is the Smile job ID, from the `SmileID-Job-ID` response header. `result.UserID`, `result.ResponseSignature` and `result.ResponseTimestamp` hold the `User-ID`, `Response-Signature` and `Response-Timestamp` response headers, for checking with your own webhook verification code. The SDK does not verify them. If the screening provider does not answer in time (408), nothing is billed and the job is final in `error`, so the status endpoint will only ever return that error: resubmit rather than poll, with the same `IdempotencyKey`. With `IdempotencyKey` set, the SDK already resubmits a 408 or 500 up to `MaxRetries` times; without one, it never resubmits. If the screening fails (500) and the `*APIError` has a `JobID`, read the outcome with `Verifications.Retrieve`.

AML Monitoring enrols the entity for ongoing monitoring. `FullName` is required unless `SearchExistingUser` is true, which in turn needs `UserID`. `MonitoringNews` reads the adverse-media articles for one person reference in the result.

```go
accepted, err := client.AML.Monitor(ctx, usesmileid.AMLMonitoringParams{
    Countries:   []string{"NG", "GH"},
    FullName:    usesmileid.String("Jane Doe"),
    UserDetails: userDetails,
    Consent:     consent,
})

news, err := client.AML.MonitoringNews(ctx, "job_...", "ref_001", usesmileid.AMLMonitoringNewsParams{
    NewsCategory: "financial_crime",
    Page:         usesmileid.Ptr(1),
})
```

### Phone number verification

`Phone.Verify` verifies a phone number and delivers the result to your callback URL. `Operator` is required for Ghana (`MTN`, `VODAFONE` or `AIRTELTIGO`) and `IDNumber` for Kenya.

```go
accepted, err := client.Phone.Verify(ctx, usesmileid.PhoneVerificationParams{
    Country:     "GH",
    PhoneNumber: "+233201234567",
    Operator:    usesmileid.String("MTN"),
    UserDetails: userDetails,
    Consent:     consent,
})
```

### Address verification

`Address.Verify` checks an address against the records for an ID or utility account and delivers the result to your callback URL. Nigeria (`NG`) needs `UtilityNumber`, `UtilityProvider` and `UtilityType` (`PrePaid` or `PostPaid`). South Africa (`ZA`) needs `IDNumber`.

```go
accepted, err := client.Address.Verify(ctx, usesmileid.AddressVerificationParams{
    Address:         "1 Marina Road, Lagos",
    Country:         "NG",
    UtilityNumber:   usesmileid.String("04123456789"),
    UtilityProvider: usesmileid.String("ikeja-electric"),
    UtilityType:     usesmileid.String("PrePaid"),
    UserDetails:     userDetails,
    Consent:         consent,
})
```

### Smile Links

Smile Links are hosted verification links you hand to end users. `Create` returns the link's URL and `RefID`. `Get` and `Update` take the `RefID`. `List` returns your links, newest first, each with its job outcome stats. `Update` changes a link's `IDTypes` and disables or re-enables it (`IsDisabled`); set at least one of the two.

```go
created, err := client.SmileLinks.Create(ctx, usesmileid.CreateSmileLinkParams{
    IDTypes: []usesmileid.SmileLinkIDType{
        {Country: "NG", IDType: "NIN", VerificationMethod: "enhanced_kyc"},
    },
    Name:                   "Onboarding",
    NoticePrivacyPolicyURL: "https://example.com/privacy",
    IsSingleUse:            true,
})
fmt.Println(created.Link, created.RefID)

link, err := client.SmileLinks.Get(ctx, created.RefID)

link, err = client.SmileLinks.Update(ctx, created.RefID, usesmileid.UpdateSmileLinkParams{
    IsDisabled: usesmileid.Bool(true),
})

page, err := client.SmileLinks.List(ctx, usesmileid.ListSmileLinksParams{
    Limit:     usesmileid.Ptr(20),
    SingleUse: usesmileid.Bool(true),
})
for _, item := range page.Links {
    fmt.Println(item.Name, item.TotalJobs)
}
```

When `CallbackURL` is empty, `Create` sends the client's default callback URL, and with none the API uses your configured callback. `Create` is not retried automatically. `Update` is retried like `Get` and `List`, because a repeated update sends nothing and bills nothing. `Get` returns a `*NotFoundError` for an unknown link.

### Services

The bank codes, supported ID types and supported documents endpoints need no authentication. The ID status endpoint does.

```go
banks, err := client.Services.BankCodes(ctx, usesmileid.BankCodesParams{
    Country: usesmileid.String("NG"),
})

idTypes, err := client.Services.SupportedIDTypes(ctx, usesmileid.SupportedIDTypesParams{
    Country: usesmileid.String("NG"),
})

docs, err := client.Services.SupportedDocuments(ctx, usesmileid.SupportedDocumentsParams{
    CountryCode: usesmileid.String("NG"),
})

idStatus, err := client.Services.IDStatus(ctx, usesmileid.IDStatusParams{
    Country: "NG",
    IDType:  "NIN",
})
```

In the sandbox only, set `SandboxStatus` to fake the provider's state: `online` (the default), `interruption`, `offline` or `no_data` (a 400 no-data error). Production ignores it but still rejects a value not on that list.

```go
idStatus, err := client.Services.IDStatus(ctx, usesmileid.IDStatusParams{
    Country:       "NG",
    IDType:        "NIN",
    SandboxStatus: usesmileid.String("offline"),
})
```

When requests for one ID number are blocked with a rate limit error, clear the block with `ResetIDNumberRateLimit`. It resets your own account's count only.

```go
reset, err := client.Services.ResetIDNumberRateLimit(ctx, usesmileid.RateLimitResetParams{
    Country:  "NG",
    IDType:   "BVN",
    IDNumber: "00000000000",
})
```

## Error handling

Every failure returns a typed error over a shared base. Match a specific type with `errors.As` and read the fields you need.

```go
accepted, err := client.EnhancedKYC.Verify(ctx, params)
if err != nil {
    var invalid *usesmileid.InvalidRequestError
    var auth *usesmileid.AuthenticationError
    var rateLimit *usesmileid.RateLimitError
    switch {
    case errors.As(err, &invalid):
        log.Printf("bad request: %s (HTTP %d)", invalid.Message, invalid.StatusCode)
    case errors.As(err, &auth):
        log.Printf("authentication failed: %s", auth.Message)
    case errors.As(err, &rateLimit):
        log.Printf("rate limited: %s", rateLimit.Message)
    default:
        log.Printf("request failed: %v", err)
    }
}
```

The error types are:

| Type | Raised for |
|------|------------|
| `InvalidRequestError` | HTTP 400 and 415 |
| `AuthenticationError` | HTTP 401 |
| `PaymentRequiredError` | HTTP 402 |
| `PermissionError` | HTTP 403, including the services `{error, code}` shape |
| `NotFoundError` | HTTP 404 (never raised by `Retrieve`) |
| `ConflictError` | HTTP 409 (for example a replay of a job still processing) |
| `PayloadTooLargeError` | HTTP 413 |
| `RateLimitError` | HTTP 429 |
| `APIError` | HTTP 5xx |
| `Error` (base) | any other unmapped status |
| `UnexpectedResponseError` | a success (2xx) response whose body is not a JSON object |
| `ConnectionError` | network failure, timeout or context cancellation |
| `ValidationError` | client-side validation, before any request is sent |
| `TimeoutError` | `WaitUntilComplete` exceeding its timeout |

Every error exposes `StatusCode`, `Status`, `Message`, `Code`, `RequestID`, `JobID` and `RawBody`. `Code` is populated only on the services `{error, code}` responses. `JobID` comes from the `SmileID-Job-ID` response header and is empty when the response has none.

## Telemetry

The SDK sends `SmileID-Source-SDK: go`, `SmileID-Source-SDK-Version` and a `User-Agent` header on every request. These are observability signals, never authentication. There is no way to disable them.

## Licence

[MIT](LICENSE).
