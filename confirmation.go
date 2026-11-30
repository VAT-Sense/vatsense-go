// Confirmations: the signed record behind a confirmation number (December 2026).

package vatsense

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/VAT-Sense/vatsense-go/internal/apijson"
	"github.com/VAT-Sense/vatsense-go/internal/requestconfig"
	"github.com/VAT-Sense/vatsense-go/option"
	"github.com/VAT-Sense/vatsense-go/packages/respjson"
)

// Confirmation numbers: the signed record behind each answered check.
//
// ConfirmationService contains methods and other services that help with
// interacting with the vat-sense API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewConfirmationService] method instead.
type ConfirmationService struct {
	options []option.RequestOption
}

// NewConfirmationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewConfirmationService(opts ...option.RequestOption) (r ConfirmationService) {
	r = ConfirmationService{}
	r.options = opts
	return
}

// The full record behind one of your confirmation numbers, with its signature and
// Intact, which says whether the record still matches it. A lookup is never
// counted. A live key finds live records and a test key test ones; any other
// number is a 404.
func (r *ConfirmationService) Get(ctx context.Context, confirmationNumber string, opts ...option.RequestOption) (res *ConfirmationResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if confirmationNumber == "" {
		err = errors.New("missing required confirmation_number parameter")
		return nil, err
	}
	path := fmt.Sprintf("confirmations/%s", url.PathEscape(confirmationNumber))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// The signed record behind a confirmation number.
type Confirmation struct {
	// The confirmation number, `VS-` (or `VS-TEST-` for a test key) and three groups of four.
	ConfirmationNumber string `json:"confirmation_number"`
	// When the number was issued (UTC, ISO 8601 with microseconds).
	IssuedAt string `json:"issued_at" api:"nullable"`
	// Your account's id.
	AccountID int64 `json:"account_id"`
	// The checking request's id, as its `X-Request-Id` header gave it.
	RequestID string `json:"request_id" api:"nullable"`
	// Whether a test key made the check.
	Test bool `json:"test"`
	// `vat` or `eori`.
	Kind string `json:"kind" api:"nullable"`
	// The number checked, with its country code.
	Number string `json:"number" api:"nullable"`
	// The requester VAT number sent with the check, if any.
	RequesterNumber string `json:"requester_number" api:"nullable"`
	// The answer: whether the number was valid.
	Valid bool `json:"valid"`
	// The company name as the answer gave it.
	CompanyName string `json:"company_name" api:"nullable"`
	// The company address as the answer gave it.
	CompanyAddress string `json:"company_address" api:"nullable"`
	// The official consultation number, when the check had one.
	ConsultationNumber string `json:"consultation_number" api:"nullable"`
	// Which official service answered, such as `vies` or `gb`.
	Source string `json:"source" api:"nullable"`
	// How the source was reached, where recorded.
	Method string `json:"method" api:"nullable"`
	// The national register that answered, where one did.
	Register string `json:"register" api:"nullable"`
	// The date of the register's copy that answered, where one did.
	RegisterVersion string `json:"register_version" api:"nullable"`
	// When the source gave the answer (UTC, ISO 8601 with microseconds).
	SourceAnsweredAt string `json:"source_answered_at" api:"nullable"`
	// Whether the answer was served from a recent answer instead of a fresh call.
	ServedFromCache bool `json:"served_from_cache"`
	// The overall company details match result, when the check sent `match_` details.
	MatchResult string `json:"match_result" api:"nullable"`
	// The version of the signing key.
	KeyVersion int64 `json:"key_version"`
	// The record's format version.
	Format int64 `json:"format"`
	// Format 2: the salted digest of the account link.
	AccountCommitment string `json:"account_commitment" api:"nullable"`
	// Format 2: the salt of the account link (base64).
	AccountSalt string `json:"account_salt" api:"nullable"`
	// Format 2: the salted digest of the company name and address.
	CompanyDigest string `json:"company_digest" api:"nullable"`
	// Format 2: the salt of the company details (base64); null once they were removed.
	CompanySalt string `json:"company_salt" api:"nullable"`
	// The SHA-256 of the signed record (hex).
	Digest string `json:"digest" api:"nullable"`
	// The Ed25519 signature of the digest (base64).
	Signature string `json:"signature" api:"nullable"`
	// Whether the stored record still matches its signature.
	Intact bool `json:"intact"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfirmationNumber respjson.Field
		IssuedAt           respjson.Field
		AccountID          respjson.Field
		RequestID          respjson.Field
		Test               respjson.Field
		Kind               respjson.Field
		Number             respjson.Field
		RequesterNumber    respjson.Field
		Valid              respjson.Field
		CompanyName        respjson.Field
		CompanyAddress     respjson.Field
		ConsultationNumber respjson.Field
		Source             respjson.Field
		Method             respjson.Field
		Register           respjson.Field
		RegisterVersion    respjson.Field
		SourceAnsweredAt   respjson.Field
		ServedFromCache    respjson.Field
		MatchResult        respjson.Field
		KeyVersion         respjson.Field
		Format             respjson.Field
		AccountCommitment  respjson.Field
		AccountSalt        respjson.Field
		CompanyDigest      respjson.Field
		CompanySalt        respjson.Field
		Digest             respjson.Field
		Signature          respjson.Field
		Intact             respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Confirmation) RawJSON() string { return r.JSON.raw }
func (r *Confirmation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConfirmationResponse struct {
	Code    int64        `json:"code"`
	Data    Confirmation `json:"data"`
	Success bool         `json:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Data        respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConfirmationResponse) RawJSON() string { return r.JSON.raw }
func (r *ConfirmationResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
