package main

import (
	"golang-restful-api/application"
	"golang-restful-api/controller"
	"golang-restful-api/helper"
	"golang-restful-api/middleware"
	"golang-restful-api/repository"
	"golang-restful-api/service"
	"net/http"

	"github.com/go-playground/validator"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	db := application.NewDB()
	defer db.Close()
	validate := validator.New()

	categoryRepository := repository.NewCategoryRepository()
	categoryService := service.NewCategoryService(categoryRepository, db, validate)
	categoryController := controller.NewCategoryController(categoryService)

	router := application.NewRouter(categoryController)

	server := http.Server{
		Addr: "localhost:3030",
		Handler: middleware.NewAuthMiddleware(router),
	}

	err := server.ListenAndServe()
	helper.PanicIfError(err)
}