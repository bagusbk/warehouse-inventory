package handlers

import (
	"net/http"
	"time"

	"warehouse/models"
	"warehouse/repositories"

	"github.com/labstack/echo/v4"
)

type TrxInHandler struct {
	headerRepo *repositories.TrxInHeaderRepository
	detailRepo *repositories.TrxInDetailRepository
}

func NewTrxInHandler() *TrxInHandler {
	return &TrxInHandler{
		headerRepo: repositories.NewTrxInHeaderRepository(),
		detailRepo: repositories.NewTrxInDetailRepository(),
	}
}

type TrxInRequest struct {
	WarehouseID uint                 `json:"warehouseId"`
	SupplierID  uint                 `json:"supplierId"`
	Notes       string               `json:"notes"`
	Details     []TrxInDetailRequest `json:"details"`
}

type TrxInDetailRequest struct {
	ProductID uint `json:"productId"`
	QtyDus    int  `json:"qtyDus"`
	QtyPcs    int  `json:"qtyPcs"`
}

func (h *TrxInHandler) Create(c echo.Context) error {
	var req TrxInRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	header := models.TrxInHeader{
		Trxinno:      "TRXIN-" + time.Now().Format("20060102-150405"),
		Whsidf:       req.WarehouseID,
		Trxinsuppidf: req.SupplierID,
		Trxindate:    time.Now().Format("2006-01-02"),
		Trxinnotes:   req.Notes,
	}

	if err := h.headerRepo.Create(&header); err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	for _, d := range req.Details {
		detail := models.TrxInDetail{
			Trxindf:          header.Trxinpk,
			Trxindproductidf: d.ProductID,
			Trxindqtydus:     d.QtyDus,
			Trxindqtypcs:     d.QtyPcs,
		}
		if err := h.detailRepo.Create(&detail); err != nil {
			return c.JSON(http.StatusInternalServerError, err.Error())
		}
	}

	return c.JSON(http.StatusCreated, header)
}
