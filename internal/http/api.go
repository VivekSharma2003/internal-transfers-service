package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"internal-transfers/internal/db"
	"internal-transfers/internal/domain"
)

// Server wraps the HTTP handlers and dependencies.
type Server struct {
	repo *db.Repository
}

// NewServer constructs a Server with the given repository.
func NewServer(repo *db.Repository) *Server {
	return &Server{repo: repo}
}

// Router returns an http.Handler with all endpoints registered.
func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/accounts", s.handleAccounts)
	mux.HandleFunc("/accounts/", s.handleAccountByID)
	mux.HandleFunc("/transactions", s.handleTransactions)
	return mux
}

type createAccountRequest struct {
	AccountID      int64  `json:"account_id"`
	InitialBalance string `json:"initial_balance"`
}

type accountResponse struct {
	AccountID int64  `json:"account_id"`
	Balance   string `json:"balance"`
}

type createTransactionRequest struct {
	SourceAccountID      int64  `json:"source_account_id"`
	DestinationAccountID int64  `json:"destination_account_id"`
	Amount               string `json:"amount"`
}

func (s *Server) handleAccounts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleCreateAccount(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req createAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.AccountID <= 0 {
		writeError(w, http.StatusBadRequest, "account_id must be positive")
		return
	}

	amountCents, err := domain.ParseAmount(req.InitialBalance)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid initial_balance: "+err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := s.repo.CreateAccount(ctx, req.AccountID, amountCents); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create account")
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (s *Server) handleAccountByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/accounts/")
	if idStr == "" {
		writeError(w, http.StatusBadRequest, "account_id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	acc, err := s.repo.GetAccount(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load account")
		return
	}
	if acc == nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}

	resp := accountResponse{
		AccountID: acc.ID,
		Balance:   domain.FormatAmount(acc.BalanceCents),
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()

	var req createTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.SourceAccountID <= 0 || req.DestinationAccountID <= 0 {
		writeError(w, http.StatusBadRequest, "account IDs must be positive")
		return
	}

	amountCents, err := domain.ParseAmount(req.Amount)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid amount: "+err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	err = s.repo.Transfer(ctx, req.SourceAccountID, req.DestinationAccountID, amountCents)
	if err != nil {
		status := http.StatusInternalServerError
		msg := "failed to process transaction"

		if errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
			msg = "transaction timed out"
		} else if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
			msg = err.Error()
		} else if strings.Contains(err.Error(), "insufficient funds") {
			status = http.StatusUnprocessableEntity
			msg = "insufficient funds"
		}

		writeError(w, status, msg)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}


