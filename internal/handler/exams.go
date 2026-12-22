package handler

import (
	"fmt"
	"net/http"

	"github.com/kzinvoker14-wq/online-assessment/internal/dto"
)

func (h *Handler) listExams(w http.ResponseWriter, r *http.Request) {
	exams, err := h.exams.List(r.Context(), principalFrom(r.Context()))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewExams(exams))
}

func (h *Handler) createExam(w http.ResponseWriter, r *http.Request) {
	var req dto.ExamRequest
	if err := decode(r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	e, err := h.exams.Create(r.Context(), principalFrom(r.Context()), req.ToInput())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeCreated(w, fmt.Sprintf("/api/exams/%d", e.ID), dto.NewExam(e))
}

func (h *Handler) getExam(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	e, err := h.exams.Get(r.Context(), principalFrom(r.Context()), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewExam(e))
}

func (h *Handler) updateExam(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var req dto.ExamRequest
	if err := decode(r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	e, err := h.exams.Update(r.Context(), principalFrom(r.Context()), id, req.ToInput())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewExam(e))
}

func (h *Handler) publishExam(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	e, err := h.exams.Publish(r.Context(), principalFrom(r.Context()), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewExam(e))
}

func (h *Handler) deleteExam(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.exams.Delete(r.Context(), principalFrom(r.Context()), id); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
