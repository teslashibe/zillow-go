# zillow-go

A Go client + MCP tool surface for [Zillow](https://www.zillow.com),
covering the consumer surface (search, property details, saved homes,
inbox) and the Rental Manager surface (listings, applications, tenant
messaging) using cookie-based session authentication.

```go
import "github.com/teslashibe/zillow-go"
```

## Architecture

Zillow doesn't publish a developer API for the consumer or Rental
Manager surface. This package therefore drives the same web endpoints
your browser calls, with cookie-based session auth and realistic
browser headers. There are three layers:

```
┌──────────────────────────────┐
│ MCP tools (zillow_*)         │   thin wrappers over Client methods
├──────────────────────────────┤
│ Client                       │   typed methods (Search, Inbox, …)
├──────────────────────────────┤
│ internal/transport.Doer      │   cookie jar, browser headers,
│                              │   PerimeterX-aware retry, JSON helpers
└──────────────────────────────┘
            │
            ▼
       Zillow web
```

Endpoints fall into two confidence buckets:

- **High confidence (verified):** the public search + property-detail
  endpoints (`async-create-search-page-state`, `graphql/?queryId=…`).
- **Best-known (may need a network-tab pin):** saved homes, inbox,
  rental manager. These are private session endpoints; URL/payload
  shapes are encoded as overridable defaults so you can pin them
  against your own logged-in network trace via `Config.Endpoints`
  without a code change.

## Authentication

Zillow uses cookie-based sessions. You give zillow-go a cookie jar
loaded from one of:

1. **Netscape cookie file** (the format browsers and `curl` export):

   ```go
   client, err := zillow.New(zillow.Config{CookieFile: "cookies.txt"})
   ```

2. **Header string** (paste from DevTools → "Copy as cURL"):

   ```go
   client, err := zillow.New(zillow.Config{CookieHeader: os.Getenv("ZILLOW_COOKIE")})
   ```

3. **Env var** (zero-config default):

   ```bash
   export ZILLOW_COOKIE="ZILLOW_SID=...; ZILLOW_SSID=...; loginmemento=...; userid=..."
   ```

The minimum required cookies for an authenticated session are usually:

| Cookie | Source | Purpose |
|---|---|---|
| `ZILLOW_SID` | login | session id (server-bound) |
| `ZILLOW_SSID` | login | secure session id |
| `loginmemento` | login | "remember me" token |
| `userid` | login | encoded user id (the `X|3|…` value) |
| `zguid` | first visit | session guid |
| `_px3` | PerimeterX | bot-protection token; rotates frequently |

> **Security:** never commit cookies. The `.gitignore` here excludes
> `cookies.txt`, `cookies.json`, `.zillow.cookies`, `.env`. If you ever
> paste cookies into a chat, IM, or screenshot, **rotate them
> immediately** by signing out of Zillow on all devices and signing
> back in.

## Quick start

```go
client, err := zillow.New(zillow.Config{CookieFile: "cookies.txt"},
    zillow.WithRequireConfirm(true),
)
defer client.Close()

status, _ := client.Status(ctx)
fmt.Printf("authenticated as ZUID=%s\n", status.ZUID)

results, _ := client.Search(ctx, zillow.SearchParams{
    Query: "Austin, TX",
    Filter: zillow.SearchFilter{
        ListingStatus: zillow.StatusForSale,
        MinPrice:      400_000,
        MaxPrice:      900_000,
        MinBedrooms:   3,
    },
    Page: 1,
})

threads, _ := client.InboxListThreads(ctx, zillow.InboxListParams{Limit: 20})
_ = client.InboxSendMessage(ctx, zillow.InboxSendParams{
    ThreadID: threads[0].ID,
    Body:     "Hi! Following up on the listing.",
    Confirm:  true,
})
```

## Capability surface

### V1 (read)
| Method | Tool |
|---|---|
| `Status` | `zillow_status` |
| `Search` | `zillow_search` |
| `GetProperty` | `zillow_get_property` |
| `GetZestimate` | `zillow_get_zestimate` |
| `SavedHomes` | `zillow_saved_homes` |
| `SavedSearches` | `zillow_saved_searches` |
| `InboxListThreads` | `zillow_inbox_list_threads` |
| `InboxGetThread` | `zillow_inbox_get_thread` |
| `RentalListListings` | `zillow_rental_list_listings` |
| `RentalListApplications` | `zillow_rental_list_applications` |
| `RentalInboxListThreads` | `zillow_rental_inbox_list_threads` |
| `RentalInboxGetThread` | `zillow_rental_inbox_get_thread` |

### V1 (write — confirm-gated)
| Method | Tool |
|---|---|
| `SaveHome` / `UnsaveHome` | `zillow_save_home`, `zillow_unsave_home` |
| `CreateSavedSearch` / `DeleteSavedSearch` | `zillow_create_saved_search`, `zillow_delete_saved_search` |
| `InboxSendMessage` | `zillow_inbox_send_message` |
| `InboxMarkRead` | `zillow_inbox_mark_read` |
| `ContactAgent` | `zillow_contact_agent` |
| `RentalApplicationDecision` | `zillow_rental_application_decision` |
| `RentalInboxSendMessage` | `zillow_rental_inbox_send_message` |

## Safety knobs

- `WithRequireConfirm(true)` (default) — every write tool requires
  `confirm=true` from the caller.
- `WithDryRun(true)` — write tools log the would-be request and return
  success without hitting the network. Useful for agent dev.
- `WithRequestRate(n)` — token-bucket rate limit (default 1 req / 750ms)
  to keep PerimeterX from challenging us.
- `WithEndpoints(map[string]string)` — override any private URL if
  Zillow has rotated it; lets you fix discovery drift without a release.

## Drift prevention

`mcp/mcp_test.go` runs `mcptool.Coverage` over `*zillow.Client`. Any
new exported method that isn't wrapped by an MCP tool or listed in
`mcp.Excluded` (with a reason) fails the build.

## Limitations & known follow-ups

- Inbox + rental endpoints encoded here are the best-known shapes
  inferred from Zillow's web app. If you see `ErrEndpointDrift`, capture
  the corresponding request from your browser's Network tab and pass it
  via `WithEndpoints`.
- PerimeterX (`_px3`) tokens rotate frequently; a long-lived process
  may need to refresh cookies periodically.
- Zillow ToS prohibits scraping. This package is intended for personal
  account automation only.

## License

MIT.
