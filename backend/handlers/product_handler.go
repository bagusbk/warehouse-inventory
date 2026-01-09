package handlers

import (
	"net/http"
	"strconv"

	"warehouse/models"
	"warehouse/repositories"

	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	repo *repositories.ProductRepository
}

func NewProductHandler() *ProductHandler {
	return &ProductHandler{
		repo: repositories.NewProductRepository(),
	}
}

func (h *ProductHandler) Create(c echo.Context) error {
	var data models.Product
	if err := c.Bind(&data); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	err := h.repo.Create(&data)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, data)
}

func (h *ProductHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	product, err := h.repo.FindByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, "Not found")
	}

	if err := c.Bind(product); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	err = h.repo.Update(product)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	err := h.repo.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, "Deleted")
}

func (h *ProductHandler) GetAll(c echo.Context) error {
	list, err := h.repo.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, list)
}

func (h *ProductHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	product, err := h.repo.FindByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, "Not found")
	}
	return c.JSON(http.StatusOK, product)
}
