package handlers

import (
	"github.com/DVT1609/Bai_Luyen_Tap_Bai_2.git/models"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB *gorm.DB
}

func (d *UserHandler) GetAllUser(c fiber.Ctx) error {
	var users []models.User
	d.DB.Find(&users)
	return c.JSON(users)
}

func (d *UserHandler) GetUserById(c fiber.Ctx) error {
	id := c.Params("id")
	var users models.User

	if err := d.DB.First(&users, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Không tìm thấy user"})
	}

	return c.JSON(users)
}

func (d *UserHandler) CreateUser(c fiber.Ctx) error {
	var user models.User

	if err := c.Bind().Body(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Lỗi khi chuyển đổi dạng dữ liệu: " + err.Error()})
	}

	if err := d.DB.Create(&user).Error; err != nil {
		return c.JSON(fiber.Map{"error": "Lỗi khi insert dữ liệu" + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":    user.Id,
		"name":  user.Name,
		"phone": user.Phone,
	})
}
