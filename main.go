package main

import (
	"log"

	"github.com/DVT1609/Bai_Luyen_Tap_Bai_2.git/database/mysql"
	"github.com/DVT1609/Bai_Luyen_Tap_Bai_2.git/handlers"
	"github.com/DVT1609/Bai_Luyen_Tap_Bai_2.git/models"
	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()

	db, err := mysql.ConnectMysql()
	if err != nil {
		log.Printf("Lỗi kết nối cơ sở dữ liệu 2: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Printf("Lỗi tạo bảng: %v", err)
	}

	userHandlers := &handlers.UserHandler{DB: db}

	app.Get("/getuser", userHandlers.GetAllUser)

	app.Get("/getuser/:id", userHandlers.GetUserById)

	app.Post("/createuser", userHandlers.CreateUser)

	app.Listen(":3000")

}
