package main

import (
	"log"
	"net/http"

	"finances/controllers"
	"finances/db"
	"finances/services"
)

func main() {
	// Initialize database
	database := db.InitDB("data/finances.db")

	// Initialize services
	personSvc := services.NewManagedPersonService(database)
	accountSvc := services.NewAccountService(database)
	categorySvc := services.NewCategoryService(database)
	merchantSvc := services.NewMerchantService(database)
	tagSvc := services.NewTagService(database)
	unitSvc := services.NewUnitService(database)
	productCatSvc := services.NewProductCategoryService(database)
	productSvc := services.NewProductService(database)
	txnSvc := services.NewFinancialTransactionService(database)
	recurringSvc := services.NewRecurringRuleService(database)
	creditCardSvc := services.NewCreditCardService(database)
	priceAlertSvc := services.NewProductPriceAlertService(database)
	dashboardSvc := services.NewDashboardService(database)

	unifiedSvc := services.NewUnifiedService(database)
	invoiceSvc := services.NewInvoiceService(database)

	// Initialize controllers
	personCtrl := controllers.NewManagedPersonController(personSvc)
	accountCtrl := controllers.NewAccountController(accountSvc, personSvc)
	categoryCtrl := controllers.NewCategoryController(categorySvc)
	merchantCtrl := controllers.NewMerchantController(merchantSvc)
	tagCtrl := controllers.NewTagController(tagSvc)
	unitCtrl := controllers.NewUnitController(unitSvc)
	productCatCtrl := controllers.NewProductCategoryController(productCatSvc)
	productCtrl := controllers.NewProductController(productSvc, productCatSvc, unitSvc)
	txnCtrl := controllers.NewFinancialTransactionController(txnSvc, personSvc, accountSvc, categorySvc, merchantSvc, unifiedSvc, creditCardSvc, productSvc)
	recurringCtrl := controllers.NewRecurringRuleController(recurringSvc, personSvc, accountSvc, categorySvc)
	creditCardCtrl := controllers.NewCreditCardController(creditCardSvc, personSvc, accountSvc, txnSvc)
	priceAlertCtrl := controllers.NewProductPriceAlertController(priceAlertSvc, personSvc, productSvc)
	dashboardCtrl := controllers.NewDashboardController(dashboardSvc, personSvc)
	invoiceCtrl := controllers.NewInvoiceController(invoiceSvc, personSvc, accountSvc)
	cardCtrl := controllers.NewCardController(creditCardSvc, personSvc, accountSvc)

	// Setup router
	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	// Register all routes (before catch-all dashboard)
	personCtrl.RegisterRoutes(mux)
	accountCtrl.RegisterRoutes(mux)
	categoryCtrl.RegisterRoutes(mux)
	merchantCtrl.RegisterRoutes(mux)
	tagCtrl.RegisterRoutes(mux)
	unitCtrl.RegisterRoutes(mux)
	productCatCtrl.RegisterRoutes(mux)
	productCtrl.RegisterRoutes(mux)
	txnCtrl.RegisterRoutes(mux)
	recurringCtrl.RegisterRoutes(mux)
	creditCardCtrl.RegisterRoutes(mux)
	cardCtrl.RegisterRoutes(mux)
	priceAlertCtrl.RegisterRoutes(mux)
	invoiceCtrl.RegisterRoutes(mux)

	// Dashboard (must be last)
	dashboardCtrl.RegisterRoutes(mux)

	log.Println("Servidor rodando em http://localhost:7070")
	if err := http.ListenAndServe(":7070", mux); err != nil {
		log.Fatal(err)
	}
}

