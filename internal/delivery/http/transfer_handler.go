package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ramailh/money-transfer-project/internal/domain"
	"github.com/ramailh/money-transfer-project/internal/usecase"
)

type TransferHandler struct {
	usecase usecase.TransferUseCase
}

func NewTransferHandler(uc usecase.TransferUseCase) *TransferHandler {
	return &TransferHandler{usecase: uc}
}

func (h *TransferHandler) HandleTransfer(c *gin.Context) {
	var req usecase.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Hardcoded merchant_id = 1 for simplicity
	req.MerchantID = 1

	resp, err := h.usecase.Transfer(c.Request.Context(), req)
	if err != nil {
		if err == domain.ErrInsufficientBalance {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, resp)
}
