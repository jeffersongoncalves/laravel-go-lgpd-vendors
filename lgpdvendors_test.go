package lgpdvendors_test

import (
	"slices"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/jeffersongoncalves/laravel-go-lgpd-vendors"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestIssuesFollowTheVendorLifecycle(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{lgpdvendors.New(func(cfg *lgpdvendors.Config) {
			cfg.Checklist = []lgpdvendors.ChecklistItem{{"instructions", "Instructions"}, {"audits", "Audits"}}
		})},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	vendors := lgpdvendors.From(ctx)
	issues := func(v lgpdvendors.Vendor, want ...lgpdvendors.Issue) {
		t.Helper()
		if got := vendors.Issues(ctx, v); !slices.Equal(got, want) {
			t.Errorf("%s issues = %v, want %v", v.Name, got, want)
		}
	}

	signed := must(date.Parse("2026-01-10"))
	checklist := db.NewJSON(map[string]bool{"instructions": true})
	stripe := lgpdvendors.Vendor{Name: "Stripe", Role: lgpdvendors.Processor, Country: "US", Risk: lgpdvendors.High,
		DpaSignedAt: &signed, DpaChecklist: &checklist}
	ok(t, model.Create(ctx, &stripe))
	if got := vendors.MissingChecklistItems(stripe); !slices.Equal(got, []string{"audits"}) {
		t.Errorf("missing = %v", got)
	}
	issues(stripe, lgpdvendors.AgreementIncomplete, lgpdvendors.TransferMechanismMissing)

	bank := lgpdvendors.Vendor{Name: "Bank", Role: lgpdvendors.Controller, CreatedAt: time.Now().AddDate(-4, 0, 0)}
	ok(t, model.Create(ctx, &bank))
	if bank.Risk != lgpdvendors.Medium || bank.Country != "BR" {
		t.Errorf("defaults = %s %s", bank.Risk, bank.Country)
	}
	issues(bank, lgpdvendors.ReviewDue) // controllers need no DPA

	clauses := lgpdvendors.TransferMechanism("standard_clauses")
	acme := lgpdvendors.Vendor{Name: "Acme", Role: lgpdvendors.JointController, Country: "PT", TransferMechanism: &clauses}
	ok(t, model.Create(ctx, &acme))
	issues(acme, lgpdvendors.AgreementMissing)
	if n := len(must(vendors.Report(ctx, true))); n != 3 {
		t.Errorf("report with issues = %d", n)
	}
	client.Command("lgpd:vendors --issues").AssertSuccessful().
		AssertOutputContains("Abroad without an international transfer mechanism").AssertOutputContains("3 vendor(s) with issues.")

	ok(t, lgpdvendors.Terminate(ctx, &stripe))
	issues(stripe, lgpdvendors.DataReturnPending)
	ok(t, lgpdvendors.ConfirmDataReturned(ctx, &stripe))
	issues(stripe)
	var names []string
	for _, v := range must(lgpdvendors.Active(ctx)) {
		names = append(names, v.Name)
	}
	if !slices.Equal(names, []string{"Acme", "Bank"}) {
		t.Errorf("active = %v", names)
	}

	ok(t, lgpdvendors.MarkReviewed(ctx, &acme))
	if !vendors.NextReviewAt(acme).After(time.Now().AddDate(0, 23, 0)) {
		t.Errorf("next review = %v", vendors.NextReviewAt(acme))
	}
	rows := must(vendors.Report(ctx, false))
	if len(rows) != 3 || rows[2].NextReview != "" {
		t.Errorf("rows = %+v: terminated vendors are not reviewed", rows)
	}
}
