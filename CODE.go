package main
import (
	"strconv"
	"time"
	"github.com/gofiber/fiber/v2"
)
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  int    `json:"age,omitempty"`
}
var users = []User{
	{
		ID:   1,
		Name: "Junaid Faruky",
		Dob:  "2005-01-02",
	},
}
var idCounter = 2
func calculateAge(dob string) int {
	d, _ := time.Parse("2006-01-02", dob)
	now := time.Now()
	age := now.Year() - d.Year()
	if now.YearDay() < d.YearDay() {
		age--
	}
	return age
}
func main() {
	app := fiber.New()

	app.Post("/users", func(c *fiber.Ctx) error {
		var u User
		if err := c.BodyParser(&u); err != nil {
			return c.Status(400).SendString("Invalid input")
		}
		u.ID = idCounter
		idCounter++
		users = append(users, u)
		return c.JSON(u)
	})
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		for _, u := range users {
			if u.ID == id {
				u.Age = calculateAge(u.Dob)
				return c.JSON(u)
			}
		}
		return c.Status(404).SendString("User not found")
	})
	app.Get("/users", func(c *fiber.Ctx) error {
		var result []User

		for _, u := range users {
			u.Age = calculateAge(u.Dob)
			result = append(result, u)
		}
		return c.JSON(result)
	})
	app.Put("/users/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		var updated User
		if err := c.BodyParser(&updated); err != nil {
			return c.Status(400).SendString("Invalid input")
		}
		for i, u := range users {
			if u.ID == id {
				users[i].Name = updated.Name
				users[i].Dob = updated.Dob
				return c.JSON(users[i])
			}
		}
		return c.Status(404).SendString("User not found")
	})
	app.Delete("/users/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))

		for i, u := range users {
			if u.ID == id {
				users = append(users[:i], users[i+1:]...)
				return c.SendStatus(204)
			}
		}
		return c.Status(404).SendString("User not found")
	})
	app.Listen(":3000")
}
