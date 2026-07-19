# St. Petersburg Library System recreation

A modern, accessible recreation of the public information at [splibraries.org](https://splibraries.org/), built as a single Go binary with [GoFastr](https://github.com/DonaldMurillo/gofastr).

**Live site:** [splibraries-alexvcs.onrender.com](https://splibraries-alexvcs.onrender.com/)

## Run locally

```bash
go run .
# http://localhost:8080
```

## Verify

```bash
go vet ./...
go test ./...
CGO_ENABLED=0 go build -o app .
```

The site is configured for a free Render web service through `render.yaml`.

## Content note

Public-facing text, documents, the logo, and photographs were preserved from the linked library website. Staff/intranet paths, obsolete mobile duplicates, broken files, tracking scripts, and nonworking form handlers are intentionally excluded. Legacy forms are display-only and collect no personal information.
