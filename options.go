package usesmileid

import (
	"context"
	"time"
)

// RequestOption customizes a single request. Pass options as the final,
// variadic argument to any resource method.
type RequestOption func(*requestOptions)

type requestOptions struct {
	timeout       *time.Duration
	callbackURL   *string
	enrolledImage bool
}

// WithTimeout overrides the client's per-request timeout for this call.
func WithTimeout(d time.Duration) RequestOption {
	return func(ro *requestOptions) { ro.timeout = &d }
}

// WithCallbackURL sets the callback URL for this call, overriding both the
// value in params and the client's default callback URL.
func WithCallbackURL(u string) RequestOption {
	return func(ro *requestOptions) { ro.callbackURL = &u }
}

// WithEnrolledImage verifies a biometric KYC or document verification job
// (Documents.Verify, VerifyEnhanced and VerifyResidency) against the enrolled
// selfie of its UserID, which is then required. The grant is bound into that
// job's token. Biometric KYC may then omit the selfie and liveness images. A
// document job is compared against the enrolled selfie: its SelfieImage is not
// sent, and LivenessImages may be omitted or sent to be checked against the
// enrolled selfie. Other methods ignore it.
func WithEnrolledImage() RequestOption {
	return func(ro *requestOptions) { ro.enrolledImage = true }
}

func resolveOptions(opts []RequestOption) *requestOptions {
	ro := &requestOptions{}
	for _, o := range opts {
		o(ro)
	}
	return ro
}

func (c *Client) withTimeout(ctx context.Context, ro *requestOptions) (context.Context, context.CancelFunc) {
	d := c.cfg.timeout
	if ro.timeout != nil {
		d = *ro.timeout
	}
	if d <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, d)
}

// resolveCallback applies, in order of precedence, a per-request override, the
// value already in params, then the client default. The resolved value must be
// an absolute https URL; anything else returns a *ValidationError before any
// request is made.
func (c *Client) resolveCallback(explicit *string, ro *requestOptions) (*string, error) {
	var cb *string
	switch {
	case ro.callbackURL != nil:
		cb = ro.callbackURL
	case explicit != nil:
		cb = explicit
	case c.cfg.defaultCallbackURL != "":
		d := c.cfg.defaultCallbackURL
		cb = &d
	}
	if cb != nil {
		if err := validateHTTPSURL("callback_url", *cb); err != nil {
			return nil, err
		}
	}
	return cb, nil
}

// resolveExplicitCallback is resolveCallback without the client's default
// callback URL, for operations that ignore callback_url. It returns a callback
// URL only when the caller set one on the params or with WithCallbackURL.
func resolveExplicitCallback(explicit *string, ro *requestOptions) (*string, error) {
	cb := explicit
	if ro.callbackURL != nil {
		cb = ro.callbackURL
	}
	if cb == nil {
		return nil, nil
	}
	if err := validateHTTPSURL("callback_url", *cb); err != nil {
		return nil, err
	}
	return cb, nil
}

type enrolledImageKey struct{}

type allowNewEnrollKey struct{}

func withEnrolledImageGrant(ctx context.Context) context.Context {
	return context.WithValue(ctx, enrolledImageKey{}, true)
}

func withAllowNewEnrollGrant(ctx context.Context) context.Context {
	return context.WithValue(ctx, allowNewEnrollKey{}, true)
}

// tokenGrants lists the grants the call asks to bind into its token, in the
// order the token request sends them.
func tokenGrants(ctx context.Context) []string {
	var grants []string
	if granted, _ := ctx.Value(enrolledImageKey{}).(bool); granted {
		grants = append(grants, "use_enrolled_image")
	}
	if granted, _ := ctx.Value(allowNewEnrollKey{}).(bool); granted {
		grants = append(grants, "allow_new_enroll")
	}
	return grants
}
