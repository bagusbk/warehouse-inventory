package handlers

import (
	"net/http"

	"warehouse/config"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type StockHandler struct{}

func NewStockHandler() *StockHandler {
	return &StockHandler{}
}

type StockReportResponse struct {
	Warehouse string `json:"warehouse"`
	Product   string `json:"product"`
	QtyDus    int    `json:"qtyDus"`
	QtyPcs    int    `json:"qtyPcs"`
}

func (h *StockHandler) GetStockReport(c echo.Context) error {
	db := config.DBInit()

	var result []StockReportResponse

	query := `
SELECT 
    w.name AS warehouse,
    p.name AS product,
    IFNULL(SUM(ti.qty_dus), 0) - IFNULL(SUM(toi.qty_dus), 0) AS qtyDus,
    IFNULL(SUM(ti.qty_pcs), 0) - IFNULL(SUM(toi.qty_pcs), 0) AS qtyPcs
FROM products p
CROSS JOIN warehouses w
LEFT JOIN trx_in_headers tih ON tih.warehouse_id = w.id
LEFT JOIN trx_in_details ti ON ti.product_id = p.id AND ti.header_id = tih.id
LEFT JOIN trx_out_headers toh ON toh.warehouse_id = w.id
LEFT JOIN trx_out_details toi ON toi.product_id = p.id AND toi.header_id = toh.id
GROUP BY w.id, p.id
ORDER BY w.id, p.id;
`

	err := db.Raw(query).Scan(&result).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, result)
}
