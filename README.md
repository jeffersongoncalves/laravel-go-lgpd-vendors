![Laravel Go LGPD Vendors](banners/laravel-go-lgpd-vendors.png)

# Laravel Go LGPD Vendors

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-lgpd-vendors?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-lgpd-vendors/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-lgpd-vendors/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-lgpd-vendors/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-lgpd-vendors?style=flat-square)](LICENSE.md)

LGPD vendor register for [Laravel for Go](https://go.laravel.com): the third parties you share personal data with, their data processing agreements (DPA), international transfers (art. 33), periodic reviews and offboarding (art. 16). `Issues` tells what each vendor still owes.

Go port of [jeffersongoncalves/laravel-lgpd-vendors](https://github.com/jeffersongoncalves/laravel-lgpd-vendors).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-lgpd-vendors
```

```go
import "github.com/jeffersongoncalves/laravel-go-lgpd-vendors"

laravel.Options{
	Packages: []laravel.Package{lgpdvendors.New()}, // lgpd_vendors migration + lgpd:vendors
}
```

| Env | Default | |
|---|---|---|
| `LGPD_VENDORS_HOME_COUNTRY` | `BR` | Vendors elsewhere need a transfer mechanism |

`lgpdvendors.New(func(cfg *lgpdvendors.Config){ ... })` changes the DPA checklist (9 items: instructions, confidentiality, security measures, sub-processors, data subject rights, incident notification, international transfers, deletion on termination, audits) or the review intervals (`ReviewMonths`: low 36, medium 24, high 12).

## Usage

```go
signed := must(date.Parse("2026-01-10"))
checklist := db.NewJSON(map[string]bool{"instructions": true, "audits": true})
stripe := lgpdvendors.Vendor{Name: "Stripe", Role: lgpdvendors.Processor, Country: "US",
	Risk: lgpdvendors.High, DpaSignedAt: &signed, DpaChecklist: &checklist}
model.Create(ctx, &stripe)

vendors := lgpdvendors.From(ctx)
vendors.Issues(ctx, stripe)                // [agreement_incomplete transfer_mechanism_missing]
vendors.MissingChecklistItems(stripe)      // keys not ticked
vendors.NextReviewAt(stripe)

lgpdvendors.MarkReviewed(ctx, &stripe)
lgpdvendors.Terminate(ctx, &stripe)        // then it only owes the data return
lgpdvendors.ConfirmDataReturned(ctx, &stripe)
lgpdvendors.Active(ctx)
vendors.Report(ctx, true)                  // only vendors with issues
```

```bash
your-app lgpd:vendors [--issues] [--json]
```

Errors come back as `error` (query errors). Differences from the PHP package: no notifications; the checks are methods of the registered package (they need its config).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
