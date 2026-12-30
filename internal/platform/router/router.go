package router

import (
	authhandler "fintrack-api/internal/auth/handler"
	categoryhandler "fintrack-api/internal/category/handler"
	goalhandler "fintrack-api/internal/goal/handler"
	"fintrack-api/internal/health"
	moneyhandler "fintrack-api/internal/money/handler"
	"fintrack-api/internal/platform/middleware"
	profilehandler "fintrack-api/internal/profile/handler"
	reporthandler "fintrack-api/internal/report/handler"
	transactionhandler "fintrack-api/internal/transaction/handler"
	"log/slog"
	"net/http"
	"time"
)

type Deps struct {
	AdminKey       string
	ClientIPHeader string
	Auth           *authhandler.AuthHandler
	Categories     *categoryhandler.CategoryHandler
	Authenticator  middleware.Authenticator
	Transactions   *transactionhandler.TransactionHandler
	Money          *moneyhandler.MoneyHandler
	Goals          *goalhandler.GoalHandler
	Reports        *reporthandler.ReportHandler
	Health         *health.Handler
	Logger         *slog.Logger
	Profiles       *profilehandler.ProfileHandler
}

func New(deps Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", deps.Health.Check)

	admin := middleware.AdminKey(deps.AdminKey)
	mux.Handle("POST /api/v1/admin/profiles", admin(http.HandlerFunc(deps.Profiles.Create)))
	mux.Handle("GET /api/v1/admin/profiles", admin(http.HandlerFunc(deps.Profiles.List)))
	mux.Handle("GET /api/v1/admin/profiles/{id}", admin(http.HandlerFunc(deps.Profiles.GetById)))
	mux.Handle("GET /api/v1/admin/profiles/login/{login}", admin(http.HandlerFunc(deps.Profiles.GetByLogin)))
	mux.Handle("POST /api/v1/admin/profiles/{id}/reset-password", admin(http.HandlerFunc(deps.Profiles.UpdatePassword)))

	loginLimit := middleware.RateLimit(10, time.Minute, deps.ClientIPHeader)
	mux.Handle("POST /api/v1/auth/login", loginLimit(http.HandlerFunc(deps.Auth.Login)))

	authed := middleware.Auth(deps.Authenticator, deps.Logger)
	mux.Handle("GET /api/v1/profiles", authed(http.HandlerFunc(deps.Profiles.ListSummary)))
	mux.Handle("POST /api/v1/auth/logout", authed(http.HandlerFunc(deps.Auth.Logout)))
	mux.Handle("GET /api/v1/auth/me", authed(http.HandlerFunc(deps.Auth.Me)))

	mux.Handle("POST /api/v1/categories", authed(http.HandlerFunc(deps.Categories.Create)))
	mux.Handle("GET /api/v1/categories", authed(http.HandlerFunc(deps.Categories.List)))
	mux.Handle("GET /api/v1/categories/{id}", authed(http.HandlerFunc(deps.Categories.GetByID)))
	mux.Handle("PUT /api/v1/categories/{id}", authed(http.HandlerFunc(deps.Categories.Update)))
	mux.Handle("DELETE /api/v1/categories/{id}", authed(http.HandlerFunc(deps.Categories.Delete)))

	mux.Handle("POST /api/v1/transactions", authed(http.HandlerFunc(deps.Transactions.Create)))
	mux.Handle("GET /api/v1/transactions", authed(http.HandlerFunc(deps.Transactions.List)))
	mux.Handle("GET /api/v1/transactions/{id}", authed(http.HandlerFunc(deps.Transactions.GetByID)))
	mux.Handle("DELETE /api/v1/transactions/{id}", authed(http.HandlerFunc(deps.Transactions.Delete)))

	mux.Handle("GET /api/v1/reports/summary", authed(http.HandlerFunc(deps.Reports.Summary)))

	mux.Handle("GET /api/v1/savings", authed(http.HandlerFunc(deps.Money.GetSavings)))
	mux.Handle("GET /api/v1/savings/deposits", authed(http.HandlerFunc(deps.Money.ListSavingsDeposits)))
	mux.Handle("POST /api/v1/savings/deposit", authed(http.HandlerFunc(deps.Money.DepositSavings)))
	mux.Handle("POST /api/v1/savings/spend", authed(http.HandlerFunc(deps.Money.SpendSavings)))
	mux.Handle("POST /api/v1/savings/spends/{id}/cancel", authed(http.HandlerFunc(deps.Money.CancelSpend)))
	mux.Handle("POST /api/v1/savings/deposits/{id}/cancel", authed(http.HandlerFunc(deps.Money.CancelDeposit)))

	mux.Handle("POST /api/v1/goals", authed(http.HandlerFunc(deps.Goals.Create)))
	mux.Handle("GET /api/v1/goals", authed(http.HandlerFunc(deps.Goals.List)))
	mux.Handle("GET /api/v1/goals/{id}", authed(http.HandlerFunc(deps.Goals.GetByID)))
	mux.Handle("PUT /api/v1/goals/{id}", authed(http.HandlerFunc(deps.Goals.Update)))
	mux.Handle("DELETE /api/v1/goals/{id}", authed(http.HandlerFunc(deps.Goals.Delete)))
	mux.Handle("GET /api/v1/goals/{id}/deposits", authed(http.HandlerFunc(deps.Money.ListGoalDeposits)))
	mux.Handle("POST /api/v1/goals/{id}/deposit", authed(http.HandlerFunc(deps.Money.DepositGoal)))
	mux.Handle("POST /api/v1/goals/{id}/archive", authed(http.HandlerFunc(deps.Money.ArchiveGoal)))
	mux.Handle("POST /api/v1/goals/deposits/{id}/cancel", authed(http.HandlerFunc(deps.Money.CancelGoalDeposit)))

	mux.Handle("POST /api/v1/balances/opening", authed(http.HandlerFunc(deps.Money.OpeningBalance)))

	return jsonErrors(mux)
}
