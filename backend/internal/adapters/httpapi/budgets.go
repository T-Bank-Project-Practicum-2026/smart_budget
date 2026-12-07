package server

import (
	"net/http"
	"smart_budget/internal/app/budget"
)

// @Summary Сводка месячного бюджета
// @Description Возвращает план, факт, остатки и топ категорий по расходу. До настройки бюджета план равен null. Денежные значения передаются строками в копейках.
// @Tags Бюджет
// @Produce json
// @Security accessCookie
// @Param X-Account-ID header string false "ID отображаемого пользователя"
// @Param month path string true "Месяц в часовом поясе пользователя, YYYY-MM" example(2026-11)
// @Success 200 {object} BudgetResponse "Месячный бюджет"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/budgets/{month} [get]
func (s *Server) getBudget(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	month, err := parseMonth(r.PathValue("month"))
	if err != nil {
		respondError(w, err)

		return
	}

	summary, err := s.Budget.Get(r.Context(), user, month)
	if err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusOK, summary)
}

// @Summary Сохранить план на месяц
// @Description Заменяет весь план месяца. В режиме fixed передайте limitKopecks. В режиме percent передайте shareBps: сумма долей равна 10000. Сохранение проверяет пороги по текущим расходам.
// @Tags Бюджет
// @Accept json
// @Produce json
// @Security accessCookie
// @Param X-CSRF-Protection header string true "Защита от CSRF" Enums(1)
// @Param X-Account-ID header string false "ID отображаемого пользователя"
// @Param month path string true "Месяц в часовом поясе пользователя, YYYY-MM" example(2026-11)
// @Param body body budget.Input true "План и лимиты"
// @Success 200 {object} BudgetResponse "Бюджет сохранён"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/budgets/{month} [put]
func (s *Server) saveBudget(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	month, err := parseMonth(r.PathValue("month"))
	if err != nil {
		respondError(w, err)

		return
	}

	var input budget.Input

	if err := decodeJSON(w, r, &input); err != nil {
		respondError(w, err)

		return
	}

	summary, err := s.Budget.Save(r.Context(), user, month, input)
	if err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusOK, summary)
}
