package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
)

type transaction struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Sum   int    `json:"sum"`
}

type transactionRequest struct {
	Title string `json:"title"`
	Sum   int    `json:"sum"`
}

var trasactions = []transaction{}

func getTransactions(c echo.Context) error {
	return c.JSON(http.StatusOK, trasactions)
}

func postTransaction(c echo.Context) error {
	var req transactionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	newTransaction := transaction{
		ID:    uuid.New().String(),
		Title: req.Title,
		Sum:   req.Sum,
	}
	trasactions = append(trasactions, newTransaction)

	return c.JSON(http.StatusCreated, newTransaction)
}

func patchTransaction(c echo.Context) error {
	id := c.Param("id")

	var req transactionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	for i, _ := range trasactions {
		if trasactions[i].ID == id {
			trasactions[i].Title = req.Title
			trasactions[i].Sum = req.Sum
			return c.JSON(http.StatusOK, trasactions[i])
		}
	}
	return c.JSON(http.StatusNotFound, map[string]string{
		"error": "Transaction not found",
	})
}

func deleteTransaction(c echo.Context) error {
	id := c.Param("id")

	for i, _ := range trasactions {
		if trasactions[i].ID == id {
			trasactions = append(trasactions[:i], trasactions[i+1:]...)
			return c.NoContent(http.StatusNoContent)
		}
	}

	return c.JSON(http.StatusNotFound, map[string]string{
		"error": "Transaction not found",
	})
}

func main() {
	u := echo.New()

	u.Use(middleware.Logger())

	u.GET("/transactions", getTransactions)
	u.POST("/transactions", postTransaction)
	u.PATCH("/transactions/:id", patchTransaction)
	u.DELETE("/transactions/:id", deleteTransaction)

	u.Start(":8080")
}
