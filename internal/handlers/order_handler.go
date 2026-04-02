package handlers

import (
	"net/http"
	"strconv"

	"github.com/ciwanridwan/indico-backend-assessment/internal/services"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	OrderService *services.OrderService
}

type CreateOrderRequest struct {
	ProductID int    `json:"product_id"`
	Quantity  int    `json:"quantity"`
	BuyerID   string `json:"buyer_id"`
}

func NewOrderHandler(orderService *services.OrderService) *OrderHandler {
	return &OrderHandler{OrderService: orderService}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST"})
		return
	}

	orderId, err := h.OrderService.CreateOrder(req.ProductID, req.Quantity, req.BuyerID)
	if err != nil {
		if err == services.ErrOutOfStock {
			c.JSON(http.StatusBadRequest, gin.H{"error": "OUT_OF_STOCK"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"orderId": orderId})
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	orderIDStr := c.Param("orderId")

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	productId, quantity, buyerId, err := h.OrderService.GetOrderById(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "NOT_FOUND"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orderId":   orderID,
		"productId": productId,
		"quantity":  quantity,
		"buyerId":   buyerId,
	})
}
