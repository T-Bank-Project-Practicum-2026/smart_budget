package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	app "smart_budget/internal/adapters/httpserver"
	"smart_budget/internal/adapters/rpc"
	"smart_budget/internal/app/notifications"
	"smart_budget/internal/domain/push"
	"strconv"
	"time"
)

// @Summary Подписка на push
// @Description Сохраните подписку, созданную браузером через PushManager. Сервер связывает её с текущей сессией.
// @Tags Push-уведомления
// @Accept json
// @Produce json
// @Security accessCookie
// @Param X-CSRF-Protection header string true "Защита от CSRF" Enums(1)
// @Param X-Account-ID header string false "ID пользователя. Если не совпадает с сессией — ошибка 409"
// @Param body body SubscriptionInput true "Push-подписка"
// @Success 200 {object} SuccessResponse "Подписка сохранена"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/push/subscription [put]
func (s *Server) subscribe(w http.ResponseWriter, r *http.Request) {
	s.subscription(w, r)
}

// @Summary Отписка от push
// @Description Удаляет подписку текущей сессии на сервере. Для отключения на устройстве также вызовите unsubscribe() в браузере.
// @Tags Push-уведомления
// @Accept json
// @Produce json
// @Security accessCookie
// @Param X-CSRF-Protection header string true "Защита от CSRF" Enums(1)
// @Param X-Account-ID header string false "ID пользователя. Если не совпадает с сессией — ошибка 409"
// @Param body body UnsubscribeInput true "Push-подписка"
// @Success 200 {object} SuccessResponse "Подписка удалена"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/push/subscription [delete]
func (s *Server) unsubscribe(w http.ResponseWriter, r *http.Request) {
	s.subscription(w, r)
}

// @Summary Публичный VAPID-ключ
// @Description Передайте ключ в PushManager.subscribe как applicationServerKey после получения разрешения на уведомления.
// @Tags Push-уведомления
// @Produce json
// @Success 200 {object} PublicKeySuccessResponse "Публичный ключ"
// @Router /api/v1/push/key [get]
func (s *Server) publicKey(w http.ResponseWriter, _ *http.Request) {
	writeSuccess(w, http.StatusOK, PublicKeyResponse{PublicKey: s.PublicKey})
}

type SubscriptionClient interface {
	Upsert(context.Context, push.Subscription) error
	Delete(context.Context, push.Subscription) error
}

func (s *Server) subscription(w http.ResponseWriter, r *http.Request) {
	identity, err := s.identity(r)
	if err != nil {
		respondError(w, err)

		return
	}

	var input SubscriptionInput

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, rpc.MaxMessageBytes))
	if decoder.Decode(&input) != nil || !errors.Is(decoder.Decode(&struct{}{}), io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_subscription")

		return
	}

	sub := push.Subscription{UserID: identity.UserID, SessionID: identity.ID, ExpiresAt: identity.ExpiresAt, Endpoint: input.Endpoint, P256dh: input.Keys.P256dh, Auth: input.Keys.Auth}
	if r.Method == http.MethodDelete {
		err = s.Subscriptions.Delete(r.Context(), sub)
	} else {
		err = s.Subscriptions.Upsert(r.Context(), sub)
	}

	if err == nil {
		writeSuccess(w, http.StatusOK, nil)

		return
	}

	switch {
	case errors.Is(err, push.ErrInvalidSubscription):
		writeError(w, http.StatusBadRequest, "invalid_subscription")

	case errors.Is(err, push.ErrSubscriptionConflict):
		writeError(w, http.StatusConflict, "subscription_conflict")

	default:
		app.LogError("subscriptions.rpc", err)
		writeError(w, http.StatusServiceUnavailable, "service_unavailable")
	}
}

// @Summary Тестовое уведомление
// @Description Добавляет уведомление в очередь, не чаще раза в 10 секунд. Повторный запрос с тем же Idempotency-Key возвращает тот же ID. Ответ 202 подтверждает запись в очередь. Доставка push в браузер происходит асинхронно.
// @Tags Уведомления
// @Produce json
// @Security accessCookie
// @Param X-CSRF-Protection header string true "Защита от CSRF" Enums(1)
// @Param X-Account-ID header string false "ID пользователя. Если не совпадает с сессией — ошибка 409"
// @Param Idempotency-Key header string true "Ключ идемпотентности" minLength(16) maxLength(100)
// @Success 202 {object} QueuedSuccessResponse "Уведомление в очереди"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/notifications/test [post]
func (s *Server) send(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	key := r.Header.Get("Idempotency-Key")
	if len(key) < notifications.MinRequestKeyBytes || len(key) > notifications.MaxRequestKeyBytes {
		writeError(w, http.StatusBadRequest, "invalid_idempotency_key")

		return
	}

	id, err := s.NotificationQueue.SendTest(ctx, user, key)
	if errors.Is(err, push.ErrRateLimited) {
		w.Header().Set("Retry-After", strconv.Itoa(int(notifications.TestCooldown/time.Second)))
		writeError(w, http.StatusTooManyRequests, "push_rate_limited")

		return
	}

	if err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusAccepted, QueuedResponse{ID: id, Status: "queued"})
}

// @Summary Последние 20 уведомлений
// @Description История для центра уведомлений. Данные читаются из PostgreSQL и доступны независимо от браузерной подписки. Сначала новые. Источники записей — пороги бюджета и тестовые уведомления.
// @Tags Уведомления
// @Produce json
// @Security accessCookie
// @Param X-Account-ID header string false "ID пользователя. Если не совпадает с сессией — ошибка 409"
// @Success 200 {object} NotificationsResponse "Список уведомлений"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/notifications [get]
func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	events, err := s.NotificationQueue.List(r.Context(), user)
	if err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusOK, events)
}
