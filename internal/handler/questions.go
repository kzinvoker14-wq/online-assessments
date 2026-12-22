package handler

import (
	"fmt"
	"net/http"

	"github.com/kzinvoker14-wq/online-assessment/internal/dto"
)

func (h *Handler) listQuestions(w http.ResponseWriter, r *http.Request) {
	examID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	qs, err := h.questions.ListByExam(r.Context(), principalFrom(r.Context()), examID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewQuestions(qs))
}

func (h *Handler) createQuestion(w http.ResponseWriter, r *http.Request) {
	examID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var req dto.QuestionRequest
	if err := decode(r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	q, err := h.questions.Create(r.Context(), principalFrom(r.Context()), examID, req.ToInput())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeCreated(w, fmt.Sprintf("/api/questions/%d", q.ID), dto.NewQuestion(q))
}

func (h *Handler) getQuestion(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	q, err := h.questions.Get(r.Context(), principalFrom(r.Context()), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewQuestion(q))
}

func (h *Handler) updateQuestion(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var req dto.QuestionRequest
	if err := decode(r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	q, err := h.questions.Update(r.Context(), principalFrom(r.Context()), id, req.ToInput())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewQuestion(q))
}

func (h *Handler) deleteQuestion(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.questions.Delete(r.Context(), principalFrom(r.Context()), id); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
