package handler

import (
	"fmt"
	"net/http"

	"github.com/kzinvoker14-wq/online-assessment/internal/dto"
)

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := decode(r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	u, err := h.auth.Register(r.Context(), req.ToInput())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeCreated(w, fmt.Sprintf("/api/users/%d", u.ID), dto.NewUser(u))
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := decode(r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	res, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.LoginResponse{Token: res.Token, ExpiresAt: res.ExpiresAt, User: dto.NewUser(res.User)})
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	u, err := h.auth.GetUser(r.Context(), principalFrom(r.Context()), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewUser(u))
}
