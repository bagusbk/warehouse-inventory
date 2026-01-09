package handlers

import (
	"net/http"
	"strconv"

	"warehouse/models"
	"warehouse/repositories"

	"github.com/labstack/echo/v4"
)

type SupplierHandler struct {
	repo *repositories.SupplierRepository
}

func NewSupplierHandler() *SupplierHandler {
	return &SupplierHandler{
		repo: repositories.NewSupplierRepository(),
	}
}

func (h *SupplierHandler) Create(c echo.Context) error {
	var supplier models.Supplier
	if err := c.Bind(&supplier); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	err := h.repo.Create(&supplier)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, supplier)
}

func (h *SupplierHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	supplier, err := h.repo.FindByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, "Supplier not found")
	}

	if err := c.Bind(supplier); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	err = h.repo.Update(supplier)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, supplier)
}

func (h *SupplierHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	err := h.repo.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, "Deleted")
}

func (h *SupplierHandler) GetAll(c echo.Context) error {
	list, err := h.repo.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, list)
}

func (h *SupplierHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	supplier, err := h.repo.FindByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, "Supplier not found")
	}
	return c.JSON(http.StatusOK, supplier)
}
