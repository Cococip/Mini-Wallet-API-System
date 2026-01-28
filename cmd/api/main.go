package main
import (
	"mini-wallet-api/internal/config"
	"mini-wallet-api/internal/handler"
	"mini-wallet-api/internal/repository"
	"mini-wallet-api/internal/service"
	"os"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)
func main() {
	db := config.InitDB()
	walletRepo := repository.NewWalletRepository()
	transactionRepo := repository.NewTransactionRepository()
	walletService := service.NewWalletService(db, walletRepo, transactionRepo)
	walletHandler := handler.NewWalletHandler(walletService)
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	api := e.Group("/api")
	{
		api.POST("/topup", walletHandler.TopUp)
		api.POST("/transfer", walletHandler.Transfer)
		api.GET("/history/:user_id", walletHandler.History)
	}
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
