package handlers

import (
	"net/http"
	"strconv"

	"warehouse/models"
	"warehouse/repositories"

	"github.com/labstack/echo/v4"
)

type CustomerHandler struct {
	repo *repositories.CustomerRepository
}

func NewCustomerHandler() *CustomerHandler {
	return &CustomerHandler{
		repo: repositories.NewCustomerRepository(),
	}
}

func (h *CustomerHandler) Create(c echo.Context) error {
	var data models.Customer
	if err := c.Bind(&data); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	err := h.repo.Create(&data)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, data)
}

func (h *CustomerHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	customer, err := h.repo.FindByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, "Not found")
	}

	if err := c.Bind(customer); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	err = h.repo.Update(customer)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, customer)
}

func (h *CustomerHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	err := h.repo.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, "Deleted")
}

func (h *CustomerHandler) GetAll(c echo.Context) error {
	list, err := h.repo.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, list)
}

func (h *CustomerHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	customer, err := h.repo.FindByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, "Not found")
	}
	return c.JSON(http.StatusOK, customer)
}
