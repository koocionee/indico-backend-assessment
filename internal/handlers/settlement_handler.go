package handlers

import (
	"github.com/ciwanridwan/indico-backend-assessment/internal/services"
)

type SettlementHandler struct {
	Service *services.SettlementService
}

func NewSettlementHandler(s *services.SettlementService) *SettlementHandler {
	return &SettlementHandler{Service: s}
}
