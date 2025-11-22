package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/spf13/viper"
)

func main() {
	// Initialize Viper
	viper.SetConfigFile(".env")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	// Get database configuration from Viper
	appPort := viper.GetString("APP_PORT")
	dbHost := viper.GetString("DB_HOST")
	dbPort := viper.GetInt("DB_PORT")
	dbUser := viper.GetString("DB_USER")
	dbPassword := viper.GetString("DB_PASSWORD")
	dbName := viper.GetString("DB_NAME")

	// Create MySQL connection string
	config := mysql.Config{
		User:                 dbUser,
		Passwd:               dbPassword,
		Net:                  "tcp",
		Addr:                 fmt.Sprintf("%s:%d", dbHost, dbPort),
		DBName:               dbName,
		AllowNativePasswords: true,
	}

	// Connect to the database
	db, err := sqlx.Connect("mysql", config.FormatDSN())
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()

	// Initialize Echo
	e := echo.New()

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		if err := db.Ping(); err != nil {
			return c.String(http.StatusInternalServerError, "Database connection failed")
		}
		return c.String(http.StatusOK, "Database connection successful")
	})

	// Start the server
	e.Logger.Fatal(e.Start(fmt.Sprintf(":%s", appPort)))
}

