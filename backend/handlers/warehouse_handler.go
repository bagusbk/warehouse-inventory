package handlers

import (
	"net/http"
	"strconv"

	"warehouse/models"
	"warehouse/repositories"

	"github.com/labstack/echo/v4"
)

type WarehouseHandler struct {
	repo *repositories.WarehouseRepository
}

func NewWarehouseHandler() *WarehouseHandler {
	return &WarehouseHandler{
		repo: repositories.NewWarehouseRepository(),
	}
}

func (h *WarehouseHandler) Create(c echo.Context) error {
	var data models.Warehouse
	if err := c.Bind(&data); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	err := h.repo.Create(&data)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, data)
}

func (h *WarehouseHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	wh, err := h.repo.FindByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, "Not found")
	}

	if err := c.Bind(wh); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	err = h.repo.Update(wh)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, wh)
}

func (h *WarehouseHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	err := h.repo.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, "Deleted")
}

func (h *WarehouseHandler) GetAll(c echo.Context) error {
	list, err := h.repo.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, list)
}

func (h *WarehouseHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	wh, err := h.repo.FindByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, "Not found")
	}
	return c.JSON(http.StatusOK, wh)
}
