package controller

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Todo struct {
	ID        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Completed bool               `json:"completed"`
	Task      string             `json:"task"`
}

type TodoPatch struct {
	Completed *bool   `json:"completed"`
	Task      *string `json:"task"`
}

func GetTodo(collection *mongo.Collection) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		objectId, err := primitive.ObjectIDFromHex(id)

		if err != nil {
			return c.Status(400).JSON(fiber.Map{"message": "Invalid Todo ID"})
		}

		var todo Todo

		cursor := collection.FindOne(c.Context(), bson.M{"_id": objectId})

		if err := cursor.Decode(&todo); err != nil {
			return c.Status(500).JSON(bson.M{"message": err.Error()})
		}

		return c.Status(200).JSON(todo)
	}
}

func ListTodos(collection *mongo.Collection) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		cursor, err := collection.Find(c.Context(), bson.M{})

		todos := []Todo{}

		if err != nil {
			return err
		}

		defer cursor.Close(c.Context())

		for cursor.Next(c.Context()) {
			var todo Todo
			if err := cursor.Decode(&todo); err != nil {
				return c.Status(400).JSON(fiber.Map{"message": "" + err.Error()})
			}
			todos = append(todos, todo)
		}

		err = cursor.Err()

		if err != nil {
			return c.Status(500).JSON(fiber.Map{"message": err.Error()})
		}

		return c.Status(200).JSON(todos)
	}
}

func CreateTodo(collection *mongo.Collection) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		todo := new(Todo)

		if err := c.BodyParser(todo); err != nil {
			return err
		}

		if todo.Task == "" {
			return c.Status(400).JSON(fiber.Map{"message": "Todo task can not be empty."})
		}

		insertResult, err := collection.InsertOne(c.Context(), todo)

		if err != nil {
			return err
		}

		todo.ID = insertResult.InsertedID.(primitive.ObjectID)

		return c.Status(201).JSON(todo)
	}
}

func UpdateTodo(collection *mongo.Collection) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		var patch TodoPatch
		err := c.BodyParser(&patch)

		if err != nil {
			return c.Status(400).JSON(fiber.Map{"message": err.Error()})
		}

		objectId, err := primitive.ObjectIDFromHex(id)

		if err != nil {
			return c.Status(400).JSON(fiber.Map{"message": "Invalid Todo ID"})
		}

		updates := bson.M{}

		if patch.Completed != nil {
			updates["completed"] = *patch.Completed
		}

		if patch.Task != nil {
			task := strings.TrimSpace(*patch.Task)
			if task == "" {
				return c.Status(400).JSON(fiber.Map{"message": "Todo task can not be empty."})
			}
			updates["task"] = task
		}

		if len(updates) == 0 {
			return c.Status(400).JSON(fiber.Map{"message": "Request body must include at least one updatable field."})
		}

		updateResult, err := collection.UpdateOne(c.Context(), bson.M{"_id": objectId}, bson.M{"$set": updates})

		if err != nil {
			return c.Status(500).JSON(fiber.Map{"message": err.Error()})
		}

		if updateResult.MatchedCount == 0 {
			return c.Status(404).JSON(fiber.Map{"message": "Todo not found"})
		}

		if updateResult.MatchedCount == 1 {
			return c.Status(200).JSON(fiber.Map{"success": true})
		}

		return c.Status(500).JSON(fiber.Map{"message": "An error occured."})
	}
}

func DeleteTodo(collection *mongo.Collection) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		objectId, err := primitive.ObjectIDFromHex(id)

		if err != nil {
			return c.Status(400).JSON(fiber.Map{"message": "Invalid Todo ID"})
		}

		deleteResult, err := collection.DeleteOne(c.Context(), bson.M{"_id": objectId})

		if err != nil {
			return c.Status(500).JSON(fiber.Map{"message": err.Error()})
		}

		if deleteResult.DeletedCount == 1 {
			return c.Status(200).JSON(fiber.Map{"status": true})
		} else {
			return c.Status(404).JSON(fiber.Map{"message": "Todo not found"})
		}
	}
}
