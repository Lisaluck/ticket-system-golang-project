package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"ticket-system/internal/middleware"
	"ticket-system/internal/models"
	"ticket-system/internal/store"
)

type TicketHandler struct {
	store *store.Store
}

func NewTicketHandler(s *store.Store) *TicketHandler {
	return &TicketHandler{store: s}
}

type createTicketRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

func (h *TicketHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTicketRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	userID := middleware.GetUserID(r)
	ticket, err := h.store.CreateTicket(userID, req.Title, req.Description)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create ticket")
		return
	}

	writeJSON(w, http.StatusCreated, ticket)
}

func (h *TicketHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	tickets, err := h.store.GetTicketsByUserID(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list tickets")
		return
	}

	writeJSON(w, http.StatusOK, tickets)
}

func (h *TicketHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	ticketID, err := parseTicketID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}

	ticket, err := h.store.GetTicketByID(ticketID)
	if err != nil {
		if err == store.ErrTicketNotFound {
			writeError(w, http.StatusNotFound, "ticket not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to fetch ticket")
		return
	}

	userID := middleware.GetUserID(r)
	if ticket.UserID != userID {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	writeJSON(w, http.StatusOK, ticket)
}

func (h *TicketHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	ticketID, err := parseTicketID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}

	var req updateStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.Status = strings.TrimSpace(req.Status)
	if req.Status == "" {
		writeError(w, http.StatusBadRequest, "status is required")
		return
	}

	ticket, err := h.store.GetTicketByID(ticketID)
	if err != nil {
		if err == store.ErrTicketNotFound {
			writeError(w, http.StatusNotFound, "ticket not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to fetch ticket")
		return
	}

	userID := middleware.GetUserID(r)
	if ticket.UserID != userID {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	if err := validateStatusTransition(ticket.Status, req.Status); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := h.store.UpdateTicketStatus(ticketID, req.Status)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update ticket status")
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func validateStatusTransition(current, next string) error {
	validStatuses := map[string]bool{
		models.StatusOpen:       true,
		models.StatusInProgress: true,
		models.StatusClosed:     true,
	}
	if !validStatuses[next] {
		return errInvalidStatus
	}

	if current == models.StatusClosed {
		return errCannotReopen
	}

	switch current {
	case models.StatusOpen:
		if next != models.StatusInProgress {
			return errInvalidTransition
		}
	case models.StatusInProgress:
		if next != models.StatusClosed {
			return errInvalidTransition
		}
	}

	return nil
}

var (
	errInvalidStatus     = statusError("invalid status value")
	errCannotReopen      = statusError("closed tickets cannot be reopened")
	errInvalidTransition = statusError("invalid status transition")
)

type statusError string

func (e statusError) Error() string {
	return string(e)
}

func parseTicketID(idStr string) (int64, error) {
	return strconv.ParseInt(idStr, 10, 64)
}
