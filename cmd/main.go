package main

import (
    "miniProject/database"
    "miniProject/handlers"
    "miniProject/middlewares"
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
    database.ConnectDB()
    app := fiber.New()

    app.Use(cors.New())

    app.Post("/auth/register", handlers.Register)
    app.Post("/auth/login", handlers.Login)

    app.Get("/category", handlers.ListCategories)
    app.Get("/category/:id", handlers.GetCategory)
    
    api := app.Group("/api", middlewares.Protected())
    
    api.Get("/users/me", handlers.GetMe)
    api.Patch("/users/me", handlers.UpdateMe)

    api.Get("/addresses", handlers.ListAddresses)
    api.Post("/addresses", handlers.ListAddresses)

    api.Get("/shops", handlers.ListShops)
    api.Get("/shops/:id", handlers.GetShop)
    api.Post("/shops", handlers.CreateShop)
    api.Patch("/shops/:id", handlers.UpdateShop)
    api.Delete("/shops/:id", handlers.DeleteShop)

    admin := app.Group("/api", middlewares.Protected(), middlewares.AdminOnly())
    admin.Post("/category", handlers.CreateCategory)
    admin.Patch("/category/:id", handlers.UpdateCategory)
    admin.Delete("/category/:id", handlers.DeleteCategory)

    api.Get("/products", handlers.ListProducts)
    api.Get("/products/:id", handlers.GetProduct)
    api.Post("/products", handlers.CreateProduct)
    api.Patch("/products/:id", handlers.UpdateProduct)
    api.Delete("/products/:id", handlers.DeleteProduct)

    api.Post("/transactions", handlers.CreateTransaction)
    api.Get("/transactions", handlers.ListTransactions)
    api.Get("/transactions/:id", handlers.GetTransaction)

    api.Post("/upload", handlers.UploadFile)

    app.Listen(":3000")
}
