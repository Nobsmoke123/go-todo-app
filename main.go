package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Nobsmoke123/go-todo-app/controller"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var collection *mongo.Collection

func main() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	PORT := os.Getenv("PORT")
	MONGO_DB_URI := os.Getenv("MONGO_DB_URI")

	clientOptions := options.Client().ApplyURI(MONGO_DB_URI)
	client, err := mongo.Connect(context.Background(), clientOptions)

	defer client.Disconnect(context.Background())

	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to MongoDB Atlas.")

	DB_NAME := os.Getenv("DBNAME")
	COLLECTION := os.Getenv("COLLECTION")

	collection = client.Database(DB_NAME).Collection(COLLECTION)

	app := fiber.New()

	// Get all
	app.Get("/api/todos", controller.ListTodos(collection))

	// Get one
	app.Get("/api/todos/:id", controller.GetTodo(collection))

	// Post
	app.Post("/api/todos", controller.CreateTodo(collection))

	// Update todo
	app.Patch("/api/todos/:id", controller.UpdateTodo(collection))

	// Delete todo
	app.Delete("/api/todos/:id", controller.DeleteTodo(collection))

	log.Fatal(app.Listen(":" + PORT))
}
