package server

import (
	"encoding/json"
	"net/http"
	"smart_budget/internal/app/importer"
)

// @Summary Создать ручную операцию
// @Description Отрицательная сумма в копейках означает расход, положительная — доход. Валюта RUB. При повторе запроса с тем же ключом и данными возвращается операция с тем же ID.
// @Tags Операции
// @Accept json
// @Produce json
// @Security accessCookie
// @Param X-CSRF-Protection header string true "Защита от CSRF" Enums(1)
// @Param X-Account-ID header string false "ID отображаемого пользователя"
// @Param Idempotency-Key header string true "Ключ запроса длиной 16–100 байт"
// @Param body body importer.CreateOperationInput true "Ручная операция"
// @Success 201 {object} OperationResponse "Операция создана"
// @Success 200 {object} OperationResponse "Повтор запроса"
// @Failure 409 {object} ErrorResponse "Ключ уже использован для другого запроса или аккаунт сменился"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/operations [post]
func (s *Server) createOperation(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	var input importer.CreateOperationInput

	if err := decodeJSON(w, r, &input); err != nil {
		respondError(w, err)

		return
	}

	operation, replay, err := s.Imports.CreateOperation(r.Context(), user, r.Header.Get("Idempotency-Key"), input)
	if err != nil {
		respondError(w, err)

		return
	}

	status := http.StatusCreated
	if replay {
		status = http.StatusOK
	}

	writeSuccess(w, status, operation)
}

// @Summary Прочитать операцию
// @Tags Операции
// @Produce json
// @Security accessCookie
// @Param X-Account-ID header string false "ID отображаемого пользователя"
// @Param id path string true "ID операции"
// @Success 200 {object} OperationResponse "Операция"
// @Failure 404 {object} ErrorResponse "Операция не найдена"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/operations/{id} [get]
func (s *Server) getOperation(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	operation, err := s.Imports.GetOperation(r.Context(), user, r.PathValue("id"))
	if err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusOK, operation)
}

// @Summary Изменить операцию
// @Description Передайте только изменяемые поля. categoryId со значением null снимает категорию. ignored исключает операцию из расчёта или возвращает её. Ручные и импортированные операции редактируются одинаково.
// @Tags Операции
// @Accept json
// @Produce json
// @Security accessCookie
// @Param X-CSRF-Protection header string true "Защита от CSRF" Enums(1)
// @Param X-Account-ID header string false "ID отображаемого пользователя"
// @Param id path string true "ID операции"
// @Param body body OperationPatchInput true "Изменяемые поля"
// @Success 200 {object} OperationResponse "Операция обновлена"
// @Failure 404 {object} ErrorResponse "Операция не найдена"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/operations/{id} [patch]
func (s *Server) updateOperation(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	var input OperationPatchInput

	if err := decodeJSON(w, r, &input); err != nil {
		respondError(w, err)

		return
	}

	patch := importer.OperationPatch{
		OccurredAt: input.OccurredAt, Amount: input.Amount, Merchant: input.Merchant,
		MCC: input.MCC, Ignored: input.Ignored, SetCategory: len(input.CategoryID) != 0,
	}
	if patch.SetCategory && json.Unmarshal(input.CategoryID, &patch.CategoryID) != nil {
		respondError(w, errInvalidRequest)

		return
	}

	if patch == (importer.OperationPatch{}) {
		respondError(w, errInvalidRequest)

		return
	}

	operation, err := s.Imports.UpdateOperation(r.Context(), user, r.PathValue("id"), patch)
	if err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusOK, operation)
}

// @Summary Удалить операцию
// @Description Операция исчезает из списка и месячных расчётов. Повторный импорт исходной строки сохраняет удаление. Повторное удаление той же операции возвращает успех.
// @Tags Операции
// @Produce json
// @Security accessCookie
// @Param X-CSRF-Protection header string true "Защита от CSRF" Enums(1)
// @Param X-Account-ID header string false "ID отображаемого пользователя"
// @Param id path string true "ID операции"
// @Success 200 {object} SuccessResponse "Операция удалена"
// @Failure 404 {object} ErrorResponse "Операция не найдена"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/operations/{id} [delete]
func (s *Server) deleteOperation(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	if err := s.Imports.DeleteOperation(r.Context(), user, r.PathValue("id")); err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusOK, nil)
}
