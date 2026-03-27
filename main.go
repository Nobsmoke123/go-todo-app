package main

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Todo struct {
	ID        int    `json:"id"`
	Completed bool   `json:"completed"`
	Task      string `json:"task"`
}

func main() {
	fmt.Println("Hello Worlds")

	todos := []Todo{}

	app := fiber.New()

	// Get all
	app.Get("/api/todos", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(todos)
	})

	// Get one
	app.Get("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		todo_id, _ := strconv.Atoi(id)

		for i, todo := range todos {
			if todo.ID == todo_id {
				return c.Status(200).JSON(todos[i])
			}
		}

		return c.Status(404).JSON(fiber.Map{"message": fmt.Sprintf("Todo with id #%d not found.", todo_id)})
	})

	// Post
	app.Post("/api/todos", func(c *fiber.Ctx) error {
		todo := &Todo{}

		if err := c.BodyParser(todo); err != nil {
			return err
		}

		if todo.Task == "" {
			return c.Status(400).JSON(fiber.Map{"message": "Todo task can not be empty."})
		}

		todo.ID = len(todos) + 1
		todos = append(todos, *todo)

		return c.Status(201).JSON(todo)
	})

	// Update todo
	app.Patch("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		todo_id, _ := strconv.Atoi(id)

		for i, todo := range todos {
			if todo.ID == todo_id {
				todos[i].Completed = true
				return c.Status(203).JSON(todos[i])
			}
		}
		return c.Status(404).JSON(fiber.Map{"message": fmt.Sprintf("Todo with id #%d not found", todo_id)})
	})

	// Delete todo
	app.Delete("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		todo_id, _ := strconv.Atoi(id)

		for i, todo := range todos {
			if todo.ID == todo_id {
				todos = append(todos[:i], todos[i+1:]...)
				return c.Status(203).JSON(todo)
			}
		}
		return c.Status(404).JSON(fiber.Map{"message": fmt.Sprintf("Todo with id #%d not found", todo_id)})
	})

	app.Listen(":4000")
}
