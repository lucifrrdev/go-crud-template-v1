package main

import (
	"fmt"
	"go-crud-articles/models"
	"go-crud-articles/routes"
	"html/template"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// Koneksi database MySQL
	dsn := "ical:secret123@tcp(127.0.0.1:3306)/databasegolang?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Database connection error")
	}

	db.AutoMigrate(&models.Article{})

	r := gin.Default()
	r.Static("/static", "./static")

	// Parse main + partials
	tmpl := template.Must(template.ParseFiles(
		"templates/pages/index.html",
		"templates/pages/users.html",
		"templates/partials/head.html",
		"templates/partials/sidebar-main.html",
		"templates/partials/navbar-top.html",
		"templates/partials/settings-modal.html",
		"templates/partials/scripts.html",
		"templates/partials/onboarding-modal.html",
	))
	r.SetHTMLTemplate(tmpl)

	pwd, _ := os.Getwd()
	fmt.Println("Current working directory:", pwd)

	routes.AdminRoutes(r)

	r.Run(":3000")
}
