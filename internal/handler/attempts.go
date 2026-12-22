package handler

import (
	"fmt"
	"net/http"

	"github.com/kzinvoker14-wq/online-assessment/internal/dto"
)

func (h *Handler) startAttempt(w http.ResponseWriter, r *http.Request) {
	examID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	v, err := h.attempts.Start(r.Context(), principalFrom(r.Context()), examID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeCreated(w, fmt.Sprintf("/api/attempts/%d", v.Attempt.ID), dto.NewAttempt(v))
}

func (h *Handler) getAttempt(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	v, err := h.attempts.Get(r.Context(), principalFrom(r.Context()), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewAttempt(v))
}

func (h *Handler) saveAnswer(w http.ResponseWriter, r *http.Request) {
	attemptID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	questionID, err := pathID(r, "questionId")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var req dto.AnswerRequest
	if err := decode(r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.attempts.SaveAnswer(r.Context(), principalFrom(r.Context()), attemptID, questionID, req.OptionIDs); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) submitAttempt(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	v, err := h.attempts.Submit(r.Context(), principalFrom(r.Context()), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewAttempt(v))
}

func (h *Handler) examResults(w http.ResponseWriter, r *http.Request) {
	examID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	res, err := h.attempts.Results(r.Context(), principalFrom(r.Context()), examID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewResults(res))
}
