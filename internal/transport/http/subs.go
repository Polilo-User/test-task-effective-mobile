package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Polilo-User/test-task-effective-mobile/internal/core/logging"
	"github.com/Polilo-User/test-task-effective-mobile/internal/service/subs/model"
	"go.uber.org/zap"
)

// CreateSubscription godoc
// @Summary Создание подписки
// @Description Создает новую подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body model.CreateSubscriptionRequest true "Request body"
// @Success 200 {object} model.Sub
// @Router /v1/subs [post]
func (s *Server) createSub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")

	var c model.Sub
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		logging.From(ctx).Error("failed to decode request body", zap.Error(err))
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	createdSub, err := s.subs.CreateSubscription(ctx, &c)
	if err != nil {
		logging.From(ctx).Error("failed to create subscription", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": createdSub,
	})
}

// GetSubscription godoc
// @Summary Получить подписку по ID
// @Description Получить подписку
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} model.Sub
// @Router /v1/subs/{id} [get]
func (s *Server) getSub(w http.ResponseWriter, r *http.Request) {
	zap.L().Info("getSub called")
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")

	id, err := extractID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error":"invalid sub id"}`, http.StatusBadRequest)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	var limit int64 = 20
	if limitStr != "" {
		limit, err = strconv.ParseInt(limitStr, 10, 64)
		if err != nil || limit < 0 {
			http.Error(w, `{"error":"invalid limit parameter"}`, http.StatusBadRequest)
			return
		}
	}

	sub, err := s.subs.GetSubscription(ctx, id)
	if err != nil {
		logging.From(ctx).Error("failed to get subscription", zap.Error(err))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": sub,
	})
}

// DeleteSubscription godoc
// @Summary Удалить подписку по ID
// @Description Удалить подписку
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} model.DeleteSubscriptionResponse
// @Router /v1/subs/{id} [delete]
func (s *Server) deleteSub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")

	id, err := extractID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error":"invalid sub id"}`, http.StatusBadRequest)
		return
	}

	err = s.subs.DeleteSubscription(ctx, id)
	if err != nil {
		logging.From(ctx).Error("failed to delete subscription", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"data": "deleted",
	})
}

// UpdateSubscription godoc
// @Summary Обновить по ID
// @Description Обновить по ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param input body model.UpdateSubscriptionRequest true "Request body"
// @Success 200 {object} model.Sub
// @Router /v1/subs/{id} [patch]
func (s *Server) updateSub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")

	id, err := extractID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error":"invalid sub id"}`, http.StatusBadRequest)
		return
	}

	var c model.Sub
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		logging.From(ctx).Error("failed to decode request body", zap.Error(err))
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	newSub, err := s.subs.UpdateSubscription(ctx, id, &c)
	if err != nil {
		logging.From(ctx).Error("failed to update subscription", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": newSub,
	})
}

// GetTotalSubscription godoc
// @Summary Получить сумму всех подписок
// @Description Получить сумму всех подписок
// @Tags subscriptions
// @Produce json
// @Param input body model.GetTotalCostRequest true "Request body"
// @Success 200 {object} model.Sub
// @Router /v1/subs/metrics/total-cost [post]
func (s *Server) getTotalCost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")

	var c model.GetTotalCostRequest
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		logging.From(ctx).Error("failed to decode request body", zap.Error(err))
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	totalCost, err := s.subs.GetTotalCostByPeriod(ctx, c)
	if err != nil {
		logging.From(ctx).Error("failed to get total cost", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": totalCost,
	})
}

func extractID(path string) (string, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")

	for i := 0; i < len(parts)-1; i++ {
		if parts[i] == "subs" {
			return parts[i+1], nil
		}
	}

	return "", errors.New("ID not found in path")
}
