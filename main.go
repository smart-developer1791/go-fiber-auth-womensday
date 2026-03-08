package main

import (
	"log"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/template/html/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primarykey"`
	Email     string         `gorm:"uniqueIndex;size:255"`
	Phone     string         `gorm:"size:20"`
	Password  string         `gorm:"size:255"`
	Name      string         `gorm:"size:100"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type ValidationResponse struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message"`
	Field   string `json:"field"`
}

type AuthResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Redirect string `json:"redirect,omitempty"`
}

var (
	db    *gorm.DB
	store *session.Store
)

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("womensday_auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	db.AutoMigrate(&User{})
	seedDemoUser()

	store = session.New(session.Config{
		Expiration:     24 * time.Hour,
		CookieSecure:   false,
		CookieHTTPOnly: true,
	})

	engine := html.New("./templates", ".html")
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Use(logger.New())

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/login")
	})

	app.Get("/login", authRedirect, func(c *fiber.Ctx) error {
		return c.Render("login", fiber.Map{})
	})

	app.Get("/register", authRedirect, func(c *fiber.Ctx) error {
		return c.Render("register", fiber.Map{})
	})

	app.Get("/dashboard", requireAuth, func(c *fiber.Ctx) error {
		sess, _ := store.Get(c)
		return c.Render("dashboard", fiber.Map{
			"email": sess.Get("email"),
			"name":  sess.Get("name"),
		})
	})

	app.Post("/api/validate/email", validateEmail)
	app.Post("/api/validate/password", validatePassword)
	app.Post("/api/login", handleLogin)
	app.Post("/api/register", handleRegister)
	app.Post("/api/logout", handleLogout)

	log.Println("Server starting on :3000")
	log.Fatal(app.Listen(":3000"))
}

func seedDemoUser() {
	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("demo123456"), bcrypt.DefaultCost)
		demoUser := User{
			Email:    "demo@womensday.com",
			Phone:    "+1 (555) 867-5309",
			Password: string(hashedPassword),
			Name:     "Demo User",
		}
		db.Create(&demoUser)
		log.Println("Demo user created: demo@womensday.com / demo123456")
	}
}

func authRedirect(c *fiber.Ctx) error {
	sess, err := store.Get(c)
	if err == nil && sess.Get("userID") != nil {
		return c.Redirect("/dashboard")
	}
	return c.Next()
}

func requireAuth(c *fiber.Ctx) error {
	sess, err := store.Get(c)
	if err != nil || sess.Get("userID") == nil {
		return c.Redirect("/login")
	}
	return c.Next()
}

func validateEmail(c *fiber.Ctx) error {
	type Request struct {
		Email    string `json:"email"`
		IsLogin  bool   `json:"isLogin"`
	}
	
	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(ValidationResponse{Valid: false, Message: "Invalid request", Field: "email"})
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))

	if email == "" {
		return c.JSON(ValidationResponse{Valid: false, Message: "Email is required", Field: "email"})
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return c.JSON(ValidationResponse{Valid: false, Message: "Please enter a valid email address", Field: "email"})
	}

	var existingUser User
	result := db.Where("email = ?", email).First(&existingUser)

	if req.IsLogin {
		if result.Error != nil {
			return c.JSON(ValidationResponse{Valid: false, Message: "No account found with this email", Field: "email"})
		}
		return c.JSON(ValidationResponse{Valid: true, Message: "Account found", Field: "email"})
	}

	if result.Error == nil {
		return c.JSON(ValidationResponse{Valid: false, Message: "This email is already registered", Field: "email"})
	}

	return c.JSON(ValidationResponse{Valid: true, Message: "Email is available", Field: "email"})
}

func validatePassword(c *fiber.Ctx) error {
	type Request struct {
		Password string `json:"password"`
	}
	
	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(ValidationResponse{Valid: false, Message: "Invalid request", Field: "password"})
	}

	password := req.Password

	if len(password) == 0 {
		return c.JSON(ValidationResponse{Valid: false, Message: "Password is required", Field: "password"})
	}

	if len(password) < 8 {
		return c.JSON(ValidationResponse{Valid: false, Message: "Password must be at least 8 characters", Field: "password"})
	}

	var hasUpper, hasLower, hasNumber bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		}
	}

	if !hasUpper {
		return c.JSON(ValidationResponse{Valid: false, Message: "Password needs at least one uppercase letter", Field: "password"})
	}
	if !hasLower {
		return c.JSON(ValidationResponse{Valid: false, Message: "Password needs at least one lowercase letter", Field: "password"})
	}
	if !hasNumber {
		return c.JSON(ValidationResponse{Valid: false, Message: "Password needs at least one number", Field: "password"})
	}

	return c.JSON(ValidationResponse{Valid: true, Message: "Strong password", Field: "password"})
}

func handleLogin(c *fiber.Ctx) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Invalid request format"})
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))

	var user User
	if err := db.Where("email = ?", email).First(&user).Error; err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Invalid email or password"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Invalid email or password"})
	}

	sess, err := store.Get(c)
	if err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Session error"})
	}

	sess.Set("userID", user.ID)
	sess.Set("email", user.Email)
	sess.Set("name", user.Name)
	sess.Save()

	return c.JSON(AuthResponse{Success: true, Message: "Welcome back!", Redirect: "/dashboard"})
}

func handleRegister(c *fiber.Ctx) error {
	type RegisterRequest struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Invalid request format"})
	}

	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	password := req.Password

	if name == "" || len(name) < 2 {
		return c.JSON(AuthResponse{Success: false, Message: "Name must be at least 2 characters"})
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return c.JSON(AuthResponse{Success: false, Message: "Please enter a valid email"})
	}

	if len(password) < 8 {
		return c.JSON(AuthResponse{Success: false, Message: "Password must be at least 8 characters"})
	}

	var existingUser User
	if err := db.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return c.JSON(AuthResponse{Success: false, Message: "This email is already registered"})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Error processing registration"})
	}

	user := User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := db.Create(&user).Error; err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Error creating account"})
	}

	sess, _ := store.Get(c)
	sess.Set("userID", user.ID)
	sess.Set("email", user.Email)
	sess.Set("name", user.Name)
	sess.Save()

	return c.JSON(AuthResponse{Success: true, Message: "Account created successfully!", Redirect: "/dashboard"})
}

func handleLogout(c *fiber.Ctx) error {
	sess, err := store.Get(c)
	if err != nil {
		return c.Redirect("/login")
	}
	sess.Destroy()
	return c.JSON(AuthResponse{Success: true, Redirect: "/login"})
}
