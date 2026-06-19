package main

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type menu struct {
	ID    int32   `json:"id"`
	Item  string  `json:"item"`
	Price float64 `json:"price"`
}

var menuItems = []menu{
	{ID: 1, Item: "Burger", Price: 5.99},
	{ID: 2, Item: "Pizza", Price: 8.99},
	{ID: 3, Item: "Salad", Price: 4.99},
}

func findMenuItem(idParam string) (int, *menu, error) { // I noticed repeat code in the original crud methods, so I created a helper function to avoid repetition
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return -1, nil, fiber.NewError(fiber.StatusBadRequest, "Invalid ID")
	}

	for i, item := range menuItems {
		if item.ID == int32(id) {
			return i, &menuItems[i], nil
		}
	}
	return -1, nil, fiber.NewError(fiber.StatusNotFound, "Item Not Found")
}

func addMenuItem(c fiber.Ctx) error {
	var newItem menu
	if err := c.Bind().Body(&newItem); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Request Body"})
	}
	menuItems = append(menuItems, newItem)
	return c.Status(fiber.StatusCreated).JSON(newItem)
}

func getMenuItems(c fiber.Ctx) error {
	return c.JSON(menuItems)
}

func getMenuItemByID(c fiber.Ctx) error {
	_, item, err := findMenuItem(c.Params("id"))
	if err != nil {
		return err
	}
	return c.JSON(item)
}

func changeItemPrice(c fiber.Ctx) error {
	var req struct {
		Price float64 `json:"price"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid price"})
	}
	index, item, err := findMenuItem(c.Params("id"))
	if err != nil {
		return err
	}

	item.Price = req.Price
	menuItems[index] = *item
	return c.JSON(item)
}

func deleteMenuItem(c fiber.Ctx) error {
	index, item, err := findMenuItem(c.Params("id"))
	if err != nil {
		return err
	}

	deleted := *item
	menuItems = append(menuItems[:index], menuItems[index+1:]...)
	return c.JSON(deleted)
}

func main() {
	app := fiber.New()
	app.Post("/menu", addMenuItem)
	app.Get("/menu", getMenuItems)
	app.Get("/menu/:id", getMenuItemByID)
	app.Put("/menu/:id", changeItemPrice)
	app.Delete("/menu/:id", deleteMenuItem)

	app.Listen(":1010")
}
