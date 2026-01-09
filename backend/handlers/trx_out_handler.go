package handlers

import (
	"net/http"
	"time"

	"warehouse/models"
	"warehouse/repositories"

	"github.com/labstack/echo/v4"
)

type TrxOutHandler struct {
	headerRepo *repositories.TrxOutHeaderRepository
	detailRepo *repositories.TrxOutDetailRepository
}

func NewTrxOutHandler() *TrxOutHandler {
	return &TrxOutHandler{
		headerRepo: repositories.NewTrxOutHeaderRepository(),
		detailRepo: repositories.NewTrxOutDetailRepository(),
	}
}

type TrxOutRequest struct {
	WarehouseID uint                  `json:"warehouseId"`
	SupplierID  uint                  `json:"supplierId"`
	Notes       string                `json:"notes"`
	Details     []TrxOutDetailRequest `json:"details"`
}

type TrxOutDetailRequest struct {
	ProductID uint `json:"productId"`
	QtyDus    int  `json:"qtyDus"`
	QtyPcs    int  `json:"qtyPcs"`
}

func (h *TrxOutHandler) Create(c echo.Context) error {
	var req TrxOutRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	header := models.TrxOutHeader{
		Trxoutno:      "TRXOUT-" + time.Now().Format("20060102-150405"),
		Whsidf:        req.WarehouseID,
		Trxoutsuppidf: req.SupplierID,
		Trxoutdate:    time.Now().Format("2006-01-02"),
		Trxoutnotes:   req.Notes,
	}

	if err := h.headerRepo.Create(&header); err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	for _, d := range req.Details {
		detail := models.TrxOutDetail{
			Trxoutidf:         header.Trxoutpk,
			Trxoutdproductidf: d.ProductID,
			Trxoutdqtydus:     d.QtyDus,
			Trxoutdqtypcs:     d.QtyPcs,
		}
		if err := h.detailRepo.Create(&detail); err != nil {
			return c.JSON(http.StatusInternalServerError, err.Error())
		}
	}

	return c.JSON(http.StatusCreated, header)
}
