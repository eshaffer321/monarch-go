# Code Review Guidelines

Focus reviews on real bugs, missed reuse, API compatibility, and AI-generated code slop rather than speculative edge cases.

## Flag Aggressively (High Signal)

### 1. Missed Reuse & Code Clones
- **Service & GraphQL plumbing:** New services and methods must reuse `Client.loadQuery`, `Client.executeGraphQL`, `internal/graphql/queries/<service>/*.graphql` (`//go:embed`), and `github.com/pkg/errors` wrapping (see `pkg/monarch/household.go`, `pkg/monarch/business_entities.go`). Flag custom HTTP/GraphQL plumbing or inline query strings.
- **Date & timestamp parsing:** Reuse `Date` (`pkg/monarch/date.go`) for Monarch date-only (`YYYY-MM-DD`) or mixed date/timestamp fields instead of writing ad-hoc `time.Parse` helpers.
- **Tri-state optional inputs:** For nullable GraphQL mutation inputs where `nil` = omit, `""` = JSON `null`, and non-empty = ID, follow the `ownerUserIDInput` pattern in `pkg/monarch/transactions.go`.

### 2. AI-isms & Code Slop
- **Speculative surface:** Flag unused exported types, fields, options, or helper functions added "for future use," as well as thin single-caller wrappers that add indirection without clarity.
- **Swallowed or generic errors:** Flag ignored errors, bare `errors.New` where sentinel errors in `pkg/monarch/errors.go` (`ErrNotFound`, `ErrInvalidRequest`, etc.) apply, or error wrapping that breaks `errors.Is`.
- **Hollow tests:** Flag tests that:
  - Pass `mock.Anything` for query and variables without asserting the GraphQL selection/variables actually sent.
  - Pass `""` instead of `nil` as the first return value of `MockTransport.Execute` on error-path tests (`MockTransport.Execute` unmarshals any non-nil string first, masking the intended transport error with a JSON EOF error).
  - Test only happy paths while skipping nullable GraphQL fields, empty/`null` slices, or error paths.
- **Unverified GraphQL assumptions:** Flag new GraphQL fields, input types, or non-null (`!`) variables (especially `omitempty` on required boolean inputs) that aren't backed by Monarch's schema or live verification.

### 3. Backward Compatibility (`v2.x`)
- Flag breaking changes to exported interfaces in `pkg/monarch/interfaces.go` (prefer adding a new top-level service on `Client` over expanding existing interfaces unless intentional) or changing exported field types in `pkg/monarch/types.go` (e.g., changing `*time.Time` to `*Date` breaks callers; use custom `UnmarshalJSON` instead).
- Flag missing `omitempty` / accidental `omitempty` on integer count fields where `0` is a meaningful value (e.g., `AccountsCount`, `TransactionsCount`).

## Skip as Low-Signal Noise

- **Permissive JSON decoding on API DTOs:** Types in `pkg/monarch/types.go` represent unofficial Monarch GraphQL API responses, not strict user-input validators. Do not flag custom `UnmarshalJSON` methods for bypassing `json.Decoder.DisallowUnknownFields` or for not preserving prior field values during partial re-unmarshaling into a reused struct.
- **Intentional partial hydration on embedded structs:** Embedded GraphQL projections (such as `Transaction.Account` or `Account.BusinessEntity` on `Accounts.List`) intentionally select a lean subset of fields. Do not flag unset fields on embedded projections when documented in GoDoc.
- **Speculative upstream availability regressions:** Do not flag adding verified Monarch GraphQL fields to existing queries (such as `accounts/list.graphql`) as hypothetical availability or post-write lookup regressions.
