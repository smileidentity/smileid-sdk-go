package usesmileid

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/smileidentity/smileid-sdk-go/v13/generated/operations"
)

func enrollParams(userID *string, allow *bool) RegistrationParams {
	return RegistrationParams{
		SelfieImage:    FromBytes(jpegBytes, "s.jpg"),
		LivenessImages: livenessSet(6),
		UserDetails:    validUserDetails(),
		Consent:        validConsent(),
		AllowNewEnroll: allow,
		UserID:         userID,
	}
}

func compareParams(userID *string, allow *bool) CompareParams {
	return CompareParams{
		SelfieImage:         FromBytes(jpegBytes, "s.jpg"),
		ComparisonImage:     FromBytes(jpegBytes, "c.jpg"),
		ComparisonImageType: "id_card",
		UserDetails:         validUserDetails(),
		Consent:             validConsent(),
		AllowNewEnroll:      allow,
		UserID:              userID,
	}
}

func allowNewEnrollJobs(userID *string, allow *bool) []struct {
	product string
	path    string
	call    func(c *Client) error
} {
	return []struct {
		product string
		path    string
		call    func(c *Client) error
	}{
		{"smart_selfie_registration", "/v3/registration", func(c *Client) error {
			_, err := c.Biometric.Enroll(context.Background(), enrollParams(userID, allow))
			return err
		}},
		{"smart_selfie_compare", "/v3/compare", func(c *Client) error {
			_, err := c.Biometric.Compare(context.Background(), compareParams(userID, allow))
			return err
		}},
	}
}

func TestAllowNewEnrollIsBoundToTheTokenNotTheJob(t *testing.T) {
	for _, job := range allowNewEnrollJobs(String("user-1"), Bool(true)) {
		t.Run(job.product, func(t *testing.T) {
			var tr tokenRecorder
			var cap captured
			c := testClient(t, tr.handler(func(w http.ResponseWriter, r *http.Request) {
				cap.path = r.URL.Path
				cap.header = r.Header.Clone()
				cap.contentType = r.Header.Get("Content-Type")
				cap.body = readBody(r)
				accepted(w, r)
			}))

			if err := job.call(c); err != nil {
				t.Fatalf("call: %v", err)
			}
			assertClaims(t, tr.lastClaims(t), map[string]string{
				"user_id":          "user-1",
				"product":          job.product,
				"allow_new_enroll": "true",
			})
			if cap.path != job.path {
				t.Errorf("path = %q, want %q", cap.path, job.path)
			}
			parts := parseMultipart(t, cap.contentType, cap.body)
			assertNoPart(t, parts, "allow_new_enroll")
			assertScalar(t, parts, "user_id", "user-1")
			if cap.header.Get("User-ID") != "" {
				t.Error("user_id must be in the body, not the User-ID header")
			}
		})
	}
}

func TestAllowNewEnrollFalseOrNilSendsNoGrant(t *testing.T) {
	for _, allow := range []*bool{nil, Bool(false)} {
		for _, job := range allowNewEnrollJobs(String("user-1"), allow) {
			t.Run(fmt.Sprintf("%s allow=%v", job.product, allow != nil), func(t *testing.T) {
				var tr tokenRecorder
				var cap captured
				c := testClient(t, tr.handler(func(w http.ResponseWriter, r *http.Request) {
					cap.contentType = r.Header.Get("Content-Type")
					cap.body = readBody(r)
					accepted(w, r)
				}))

				if err := job.call(c); err != nil {
					t.Fatalf("call: %v", err)
				}
				assertClaims(t, tr.lastClaims(t), map[string]string{"user_id": "user-1", "product": job.product})
				assertNoPart(t, parseMultipart(t, cap.contentType, cap.body), "allow_new_enroll")
			})
		}
	}
}

func TestAllowNewEnrollRequiresUserIDBeforeAnyRequest(t *testing.T) {
	for _, userID := range []*string{nil, String(""), String("  ")} {
		for _, job := range allowNewEnrollJobs(userID, Bool(true)) {
			t.Run(job.product, func(t *testing.T) {
				var calls int32
				c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
					atomic.AddInt32(&calls, 1)
				})
				err := job.call(c)
				assertValidationError(t, err)
				if err == nil || !strings.Contains(err.Error(), "user_id is required when allow_new_enroll is true") {
					t.Errorf("error should say user_id is required: %v", err)
				}
				if got := atomic.LoadInt32(&calls); got != 0 {
					t.Errorf("%d HTTP calls made, want 0", got)
				}
			})
		}
	}
}

func TestTransportRefusesBothGrants(t *testing.T) {
	var calls int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
	})
	req := &operations.Request{Method: "POST", Path: "/v3/biometric_kyc", Authenticated: true, Product: "biometric_kyc"}
	ctx := withAllowNewEnrollGrant(withEnrolledImageGrant(context.Background()))

	err := c.transport.Do(ctx, req, nil)
	assertValidationError(t, err)
	if err == nil || !strings.Contains(err.Error(), "use_enrolled_image and allow_new_enroll cannot both be true") {
		t.Errorf("error should refuse both grants: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Errorf("%d HTTP calls made, want 0", got)
	}
}

func TestTransportRefusesAllowNewEnrollWithoutAUser(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("no request expected")
	})
	req := &operations.Request{Method: "POST", Path: "/v3/registration", Authenticated: true}

	err := c.transport.Do(withAllowNewEnrollGrant(context.Background()), req, nil)
	assertValidationError(t, err)
	if err == nil || !strings.Contains(err.Error(), "user_id is required when allow_new_enroll is true") {
		t.Errorf("error should say user_id is required: %v", err)
	}
}

// A product-less operation still reads the user_id body part for a grant.
func TestAllowNewEnrollReadsUserIDWithoutAProduct(t *testing.T) {
	var tr tokenRecorder
	c := testClient(t, tr.handler(accepted))
	req := &operations.Request{
		Method: "POST", Path: "/v3/replay/job_x", Authenticated: true, BodyKind: operations.BodyMultipart,
		Parts: []operations.Part{scalarPart("user_id", "user-1")},
	}

	if err := c.transport.Do(withAllowNewEnrollGrant(context.Background()), req, &AcceptedResponse{}); err != nil {
		t.Fatalf("Do: %v", err)
	}
	assertClaims(t, tr.lastClaims(t), map[string]string{"user_id": "user-1", "allow_new_enroll": "true"})
}

func TestLegacyHeadersStillSentWhenARequestAsksForThem(t *testing.T) {
	var cap captured
	var tr tokenRecorder
	c := testClient(t, tr.handler(func(w http.ResponseWriter, r *http.Request) {
		cap.header = r.Header.Clone()
		accepted(w, r)
	}))
	req := &operations.Request{
		Method: "POST", Path: "/v3/enhanced_kyc", Authenticated: true, Product: "enhanced_kyc",
		UserIDHeader: String("user-1"), NeedsPartnerIDHeader: true,
	}

	if err := c.transport.Do(context.Background(), req, &AcceptedResponse{}); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if cap.header.Get("User-ID") != "user-1" || cap.header.Get("SmileID-Partner-ID") != "1234" {
		t.Errorf("User-ID = %q, SmileID-Partner-ID = %q", cap.header.Get("User-ID"), cap.header.Get("SmileID-Partner-ID"))
	}
	assertClaims(t, tr.lastClaims(t), map[string]string{"user_id": "user-1", "product": "enhanced_kyc"})
}

func TestUserIDIsInTheBodyForEveryEntryJob(t *testing.T) {
	user := String("user-1")
	jobs := []struct {
		product string
		call    func(c *Client) error
	}{
		{"enhanced_kyc", func(c *Client) error {
			_, err := c.EnhancedKYC.Verify(context.Background(), enhancedKYCParams(user))
			return err
		}},
		{"document_verification", func(c *Client) error {
			_, err := c.Documents.Verify(context.Background(), documentGrantJobsParams(user))
			return err
		}},
		{"biometric_kyc", func(c *Client) error {
			_, err := c.BiometricKYC.Verify(context.Background(), selfieKYCParams())
			return err
		}},
		{"smart_selfie_registration", func(c *Client) error {
			_, err := c.Biometric.Enroll(context.Background(), enrollParams(user, nil))
			return err
		}},
	}
	for _, job := range jobs {
		t.Run(job.product, func(t *testing.T) {
			var cap captured
			var tr tokenRecorder
			c := testClient(t, tr.handler(func(w http.ResponseWriter, r *http.Request) {
				cap.header = r.Header.Clone()
				cap.contentType = r.Header.Get("Content-Type")
				cap.body = readBody(r)
				accepted(w, r)
			}))
			if err := job.call(c); err != nil {
				t.Fatalf("call: %v", err)
			}
			assertScalar(t, parseMultipart(t, cap.contentType, cap.body), "user_id", "user-1")
			if cap.header.Get("User-ID") != "" || cap.header.Get("SmileID-Partner-ID") != "" {
				t.Errorf("User-ID = %q, SmileID-Partner-ID = %q, want neither", cap.header.Get("User-ID"), cap.header.Get("SmileID-Partner-ID"))
			}
			assertClaims(t, tr.lastClaims(t), map[string]string{"user_id": "user-1", "product": job.product})
		})
	}
}

func documentGrantJobsParams(userID *string) DocumentVerificationParams {
	return DocumentVerificationParams{
		Country:        "NG",
		SelfieImage:    FromBytes(jpegBytes, "s.jpg"),
		LivenessImages: livenessSet(6),
		Document:       FromBytes(jpegBytes, "d.jpg"),
		UserDetails:    validUserDetails(),
		Consent:        validConsent(),
		UserID:         userID,
	}
}

func TestIDStatusSandboxStatusQuery(t *testing.T) {
	var cap captured
	c := testClient(t, captureHandler(&cap, http.StatusOK,
		`{"last_checked":"2026-04-14T12:30:00.000Z","last_check_status":"failure","last_hour_success_rate":"0%","last_known_status":"offline","last_check_success_rate":"0%"}`))

	res, err := c.Services.IDStatus(context.Background(), IDStatusParams{Country: "NG", IDType: "BVN", SandboxStatus: String("offline")})
	if err != nil {
		t.Fatalf("IDStatus: %v", err)
	}
	if cap.query != "country=NG&id_type=BVN&sandbox_status=offline" {
		t.Errorf("query = %q", cap.query)
	}
	if res.LastKnownStatus != "offline" {
		t.Errorf("LastKnownStatus = %q", res.LastKnownStatus)
	}
}

func TestJobStatusCreatedAt(t *testing.T) {
	c := testClient(t, captureHandler(&captured{}, http.StatusOK,
		`{"status":"clear","job_id":"job_x","user_id":"user-1","message":"Job completed","created_at":"2026-07-07T12:34:56.000Z"}`))

	st, err := c.Verifications.Retrieve(context.Background(), "job_x")
	if err != nil {
		t.Fatalf("Retrieve: %v", err)
	}
	if st.CreatedAt != "2026-07-07T12:34:56.000Z" {
		t.Errorf("CreatedAt = %q", st.CreatedAt)
	}
}
