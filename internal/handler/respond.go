package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
	"github.com/kzinvoker14-wq/online-assessment/internal/dto"
)

const maxBodyBytes = 1 << 20

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeCreated(w http.ResponseWriter, location string, body any) {
	w.Header().Set("Location", location)
	writeJSON(w, http.StatusCreated, body)
}

func writeErrorBody(w http.ResponseWriter, status int, code, msg string, fields map[string]string) {
	writeJSON(w, status, dto.ErrorResponse{Error: dto.ErrorBody{Code: code, Message: msg, Fields: fields}})
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var validation *domain.ValidationError
	var rule *domain.RuleError
	var badReq *badRequestError

	switch {
	case errors.As(err, &badReq):
		writeErrorBody(w, http.StatusBadRequest, "bad_request", badReq.msg, nil)
	case errors.As(err, &validation):
		writeErrorBody(w, http.StatusBadRequest, "validation_failed", "некорректные данные запроса", validation.Fields)
	case errors.As(err, &rule):
		writeErrorBody(w, http.StatusConflict, "conflict", rule.Message, nil)
	case errors.Is(err, domain.ErrNotFound):
		writeErrorBody(w, http.StatusNotFound, "not_found", "ресурс не найден", nil)
	case errors.Is(err, domain.ErrUnauthorized):
		writeErrorBody(w, http.StatusUnauthorized, "unauthorized", "требуется вход или неверные учётные данные", nil)
	case errors.Is(err, domain.ErrForbidden):
		writeErrorBody(w, http.StatusForbidden, "forbidden", "недостаточно прав", nil)
	case errors.Is(err, domain.ErrConflict):
		writeErrorBody(w, http.StatusConflict, "conflict", "конфликт с текущим состоянием данных", nil)
	default:
		h.log.ErrorContext(r.Context(), "unhandled error", "err", err, "method", r.Method, "path", r.URL.Path)
		writeErrorBody(w, http.StatusInternalServerError, "internal", "внутренняя ошибка сервера", nil)
	}
}

type badRequestError struct{ msg string }

func (e *badRequestError) Error() string { return e.msg }

type validator interface{ Validate() error }

func decode(r *http.Request, dst validator) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.Is(err, io.EOF):
			return &badRequestError{"пустое тело запроса"}
		case errors.As(err, &typeErr):
			return &badRequestError{fmt.Sprintf("поле %q имеет неверный тип", typeErr.Field)}
		default:
			return &badRequestError{"некорректный JSON: " + err.Error()}
		}
	}
	if dec.More() {
		return &badRequestError{"в теле запроса больше одного JSON-объекта"}
	}
	return dst.Validate()
}

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, &badRequestError{fmt.Sprintf("параметр %s должен быть положительным целым числом", name)}
	}
	return id, nil
}
