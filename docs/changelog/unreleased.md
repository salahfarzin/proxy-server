# Unreleased

Changes merged into `dev` since [v1.0.0](v1.0.0.md). When tagging, rename this file to the
new version, set the heading and date, and start a fresh `unreleased.md`.

## Changes

- The proxy forwards the request's query string and headers to `REMOTE_URL`. It used to
  rebuild each request from the path and `Authorization` alone, so the license routes
  (`/v1/licenses/*`) lost their `?nonce=` and `X-License-Token` and the remote refused
  them (400 `nonce: 16 to 128 hex characters`, then 401 `X-License-Token is required`).
  Hop-by-hop headers and `Accept-Encoding` aren't forwarded; `Accept` and `Content-Type`
  are still set to `application/json` by the proxy.
- Logging uses the shared `github.com/salahfarzin/logger` (v1.0.0) instead of `utils-go`'s,
  which `go.mod` pointed at a local checkout with a `replace`. It is set up in `main.go`
  once `.env` is loaded.
- **Config:** `LOG_OUTPUT` is replaced by `LOG_PATH`, a folder the log is written to,
  one file per day (`storage/logs/2026-12-04.log`). `.env.dist` sets
  `LOG_PATH=storage/logs`; unset, the logger's default folder is used. Rename the
  setting in each `.env`.
- Each response log line carries the remote's `StatusCode` and `Message`, so a failed
  call says why instead of only `"Response":"Error"`.
- Go 1.27.4.

## Fixes

- `/v1/licenses/*` is passed through untouched: the remote's status, headers and body
  reach the client byte for byte. `/v1/licenses/status` answers with a body signed in
  `X-Lock-Signature`, which the platform verifies byte for byte, but the proxy rewrote
  every reply into `{statusCode, success, message, return, errors}` and dropped response
  headers. The license fields were lost and the signature never arrived, so a valid
  answer (200) reached the client as an empty error.
- A remote reply that isn't JSON (a plain-text validation error, an HTML error page) is
  passed on to the client as `message` with the remote's status code. It was dropped, and
  the client got an empty error.
- `downloadPdf` and `getUpdates` replies without a `link` (an error, or no file) are
  passed on to the client as they are. The proxy assumed every reply had one and
  panicked (`interface conversion: interface {} is nil, not string`), so the PDF viewer
  got no answer at all.
- When the remote can't be reached, the proxy answers 502 with the error as `message`. It
  panicked on the missing response, and the client's connection was closed with no answer.
