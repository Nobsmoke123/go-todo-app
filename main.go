package main

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func main(){
 fmt.Println("Hello Worlds")



 app := fiber.New()

 app.Get("/api/todos", func (c *fiber.Ctx) error {
	return c.Status(200).JSON(fiber.Map{"message": "Hello World!"});
 })

 app.Listen(":4000")
}