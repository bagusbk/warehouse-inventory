package routes

import (
	"warehouse/handlers"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo) {

	// ==========================
	// CORS FOR FRONTEND NEXT.JS
	// ==========================
	// e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
	// 	AllowOrigins: []string{"http://localhost:3000"},
	// 	AllowMethods: []string{
	// 		echo.GET, echo.POST, echo.PUT, echo.DELETE,
	// 	},
	// }))

	// ==========================
	// MASTER CRUD HANDLERS
	// ==========================
	supplierHandler := handlers.NewSupplierHandler()
	customerHandler := handlers.NewCustomerHandler()
	productHandler := handlers.NewProductHandler()
	warehouseHandler := handlers.NewWarehouseHandler()

	// Supplier
	e.GET("/suppliers", supplierHandler.GetAll)
	e.GET("/suppliers/:id", supplierHandler.GetByID)
	e.POST("/suppliers", supplierHandler.Create)
	e.PUT("/suppliers/:id", supplierHandler.Update)
	e.DELETE("/suppliers/:id", supplierHandler.Delete)

	// Customer
	e.GET("/customers", customerHandler.GetAll)
	e.GET("/customers/:id", customerHandler.GetByID)
	e.POST("/customers", customerHandler.Create)
	e.PUT("/customers/:id", customerHandler.Update)
	e.DELETE("/customers/:id", customerHandler.Delete)

	// Product
	e.GET("/products", productHandler.GetAll)
	e.GET("/products/:id", productHandler.GetByID)
	e.POST("/products", productHandler.Create)
	e.PUT("/products/:id", productHandler.Update)
	e.DELETE("/products/:id", productHandler.Delete)

	// Warehouse
	e.GET("/warehouses", warehouseHandler.GetAll)
	e.GET("/warehouses/:id", warehouseHandler.GetByID)
	e.POST("/warehouses", warehouseHandler.Create)
	e.PUT("/warehouses/:id", warehouseHandler.Update)
	e.DELETE("/warehouses/:id", warehouseHandler.Delete)

	// ==========================
	// TRANSACTION HANDLERS
	// ==========================
	trxInHandler := handlers.NewTrxInHandler()
	trxOutHandler := handlers.NewTrxOutHandler()

	// Penerimaan Barang
	e.POST("/trx-in", trxInHandler.Create)

	// Pengeluaran Barang
	e.POST("/trx-out", trxOutHandler.Create)

	// ==========================
	// STOCK REPORT
	// ==========================
	stockHandler := handlers.NewStockHandler()

	e.GET("/reports/stock", stockHandler.GetStockReport)
}
