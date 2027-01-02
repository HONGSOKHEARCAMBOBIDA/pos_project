// Package router creates the Gin engine and registers all routes.
package router

import (
	"net/http"

	"scaffold/internal/config"
	"scaffold/internal/handler"
	"scaffold/internal/middleware"
	"scaffold/internal/response"
	"scaffold/internal/service"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// New builds the engine with middleware and routes.
func New(cfg *config.Config, db *gorm.DB) *gin.Engine {
	r := gin.New()
	_ = r.SetTrustedProxies(nil) // we are not behind a proxy; avoids a Gin warning

	r.Use(
		middleware.Logger(),
		middleware.Recovery(),
		middleware.CORS(cfg.FrontendOrigin),
		// middleware.SecurityHeaders(),
	)
	r.Use(ginhelmet.Default())

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Route not found")
	})
	const storageDir = "./storage"
	health := handler.NewHealthHandler(db)
	authSvc := service.NewAuthService(db)
	authHandler := handler.NewAuthHandler(authSvc)
	userSvc := service.NewUserService(db)
	userHandler := handler.NewUserHandler(userSvc)
	categorySvc := service.NewCategoryService(db)
	categoryHandler := handler.NewCategoryHandler(categorySvc)
	productSvc := service.NewProductService(db)
	productHandler := handler.NewProductHandler(productSvc, storageDir)
	customerSvc := service.NewCustomerService(db)
	customerHandler := handler.NewCustomerHandler(customerSvc)
	saleSvc := service.NewSaleService(db)
	saleHandler := handler.NewSaleHandler(saleSvc)
	branchSvc := service.NewBranchService(db)
	branchHandler := handler.NewBranchHandler(branchSvc)
	settingSvc := service.NewSettingService(db)
	settingHandler := handler.NewSettingHandler(settingSvc)
	supplierSvc := service.NewSupplierService(db)
	supplierHandler := handler.NewSupplierHandler(supplierSvc)
	purchaseHandler := handler.NewPurchaseHandler(service.NewPurchaseService(db))
	stockHandler := handler.NewStockHandler(service.NewStockService(db))
	unitHandler := handler.NewUnitHandler(service.NewUnitService(db))
	productunitHandler := handler.NewProductUnitHandler(service.NewProductUnitService(db))
	productunitpriceHandler := handler.NewProductUnitPriceHandler(service.NewProductUnitPriceService(db))
	paymentHandler := handler.NewPaymentHandler(service.NewPaymentService(db))
	exchangerateHandler := handler.NewExchangeRateHandler(service.NewExchangeRateService(db))
	v1 := r.Group("/api/v1")
	v1.GET("/health", health.Check)
	r.Static("/files", storageDir)
	protected := v1.Group("")
	protected.POST("login", authHandler.Login)
	protected.Use(middleware.APIKeyAuth(cfg.APIKeySecret), middleware.AuthMiddleware(db))
	{
		protected.POST("add.user", userHandler.AddUser)
		protected.PUT("update.user/:id", userHandler.UpdateUser)
		protected.GET("view.user", userHandler.GetUser)
		protected.GET("view.role", userHandler.GetRole)
		protected.POST("add.category", categoryHandler.AddCategory)
		protected.PUT("update.category/:id", categoryHandler.UpdateCategory)
		protected.GET("view.category", categoryHandler.GetCategory)
		protected.POST("add.product", productHandler.AddProduct)
		protected.PUT("update.product/:id", productHandler.Update)
		protected.GET("view.product", productHandler.GetProduct)
		protected.POST("add.customer", customerHandler.AddCustomer)
		protected.PUT("update.customer/:id", customerHandler.UpdateCustomer)
		protected.GET("view.customer", customerHandler.GetCustomer)
		protected.GET("sales", saleHandler.GetSales)
		protected.GET("sales.pending", saleHandler.GetSalesPending)
		protected.GET("sales/:id", saleHandler.GetSale)
		protected.GET("sale.daily", saleHandler.GetSaleDailyReport)
		protected.GET("sale.monthly", saleHandler.GetSaleMonthlyReport)
		protected.GET("sale.yearly", saleHandler.GetSaleYearReport)
		protected.GET("top.sale.product", saleHandler.GetTopSellingProducts)
		protected.GET("slow.sale.product", saleHandler.GetSlowSellingProducts)
		protected.GET("top.revenue", saleHandler.GetTopRevenueProducts)
		protected.GET("top.profit", saleHandler.GetTopProfitProducts)
		protected.GET("top.sale.category", saleHandler.GetTopSellingCategories)
		protected.POST("sales", saleHandler.CreateSale)
		protected.POST("sales/:id/payments", saleHandler.AddPayment)
		protected.PUT("sales/:id/void", saleHandler.VoidSale)
		protected.POST("sales/:id/items", saleHandler.AddItems)
		protected.POST("branch", branchHandler.AddBranch)
		protected.PUT("branch/:id", branchHandler.UpdateBranch)
		protected.GET("branch", branchHandler.GetBranch)
		protected.POST("setting", settingHandler.AddSetting)
		protected.PUT("setting/:id", settingHandler.UpdateSetting)
		protected.GET("setting", settingHandler.GetSetting)
		protected.GET("supplier", supplierHandler.GetSupplier)
		protected.POST("supplier", supplierHandler.AddSupplier)
		protected.PUT("supplier/:id", supplierHandler.UpdateSupplier)
		protected.GET("/purchase", purchaseHandler.GetPurchases)
		protected.GET("/purchase/:id", purchaseHandler.GetPurchase)
		protected.POST("/purchase", purchaseHandler.CreatePurchase)
		protected.PUT("/purchase/:id/void", purchaseHandler.VoidPurchase)
		protected.GET("/stock-movement", stockHandler.GetMovements)
		protected.POST("/stock/adjust", stockHandler.AdjustStock)
		protected.GET("unit", unitHandler.GetUnit)
		protected.POST("product.unit", productunitHandler.AddProductUnit)
		protected.GET("product.unit/:id", productunitHandler.GetProductUnit)
		protected.PUT("product.unit/:id", productunitHandler.UpdateProductUnit)
		protected.GET("product.unit.price/:id", productunitpriceHandler.GetProductUnitPrices)
		protected.POST("product.unit.price", productunitpriceHandler.AddProductUnitPrice)
		protected.PUT("product.unit.price/:id", productunitpriceHandler.UpdateProductUnitPrice)
		protected.GET("payment", paymentHandler.GetPayments)
		protected.POST("exchange.rate", exchangerateHandler.AddExchangeRate)
		protected.GET("exchange.rate", exchangerateHandler.GetExchangeRate)
	}
	return r
}
