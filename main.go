package main

import (
	"log"
	"net/http"
	"shop/handles"
	"shop/middle"
	"shop/repo"
	"shop/secret"
)

func main() {
	r := repo.New()
	tokens := secret.New()
	h := handles.New(r, tokens)
	m := middle.New(tokens)

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Страницы, доступные всем
	mux.Handle("GET /{$}", m.Auth("*", m.Panic(m.Route(h.Home))))
	mux.Handle("GET /login", m.Auth("*", m.Panic(m.Route(h.LoginPage))))
	mux.Handle("POST /login", m.Auth("*", m.Panic(m.Route(h.Login))))
	mux.Handle("GET /register", m.Auth("*", m.Panic(m.Route(h.RegisterPage))))
	mux.Handle("POST /register", m.Auth("*", m.Panic(m.Route(h.Register))))
	mux.Handle("GET /logout", m.Auth("*", m.Panic(m.Route(h.Logout))))

	// Страницы, доступные пользователям, которые вошли в аккаунт
	mux.Handle("GET /cart", m.Auth("user", m.Panic(m.Route(h.Cart))))
	mux.Handle("POST /cart/add/{id}", m.Auth("user", m.Panic(m.Route(h.CartAdd))))
	mux.Handle("POST /cart/remove/{id}", m.Auth("user", m.Panic(m.Route(h.CartRemove))))
	mux.Handle("POST /cart/checkout", m.Auth("user", m.Panic(m.Route(h.CartCheckout))))
	mux.Handle("GET /product/{id}", m.Auth("*", m.Panic(m.Route(h.ProductDetail))))
	mux.Handle("GET /orders", m.Auth("user", m.Panic(m.Route(h.OrderList))))

	// Управление товарами, только для админа
	mux.Handle("GET /admin/products", m.Auth("admin", m.Panic(m.Route(h.ProductList))))
	mux.Handle("GET /admin/orders", m.Auth("admin", m.Panic(m.Route(h.AdminOrderList))))
	mux.Handle("POST /admin/orders/status/{id}", m.Auth("admin", m.Panic(m.Route(h.AdminOrderStatus))))
	mux.Handle("GET /admin/products/{id}", m.Auth("admin", m.Panic(m.Route(h.ProductGet))))
	mux.Handle("POST /admin/products/create", m.Auth("admin", m.Panic(m.Route(h.ProductCreate))))
	mux.Handle("POST /admin/products/update/{id}", m.Auth("admin", m.Panic(m.Route(h.ProductUpdate))))
	mux.Handle("POST /admin/products/delete/{id}", m.Auth("admin", m.Panic(m.Route(h.ProductDelete))))

	// Управление категориями, только для админа
	mux.Handle("GET /admin/categories", m.Auth("admin", m.Panic(m.Route(h.CategoryList))))
	mux.Handle("GET /admin/categories/{id}", m.Auth("admin", m.Panic(m.Route(h.CategoryGet))))
	mux.Handle("POST /admin/categories/create", m.Auth("admin", m.Panic(m.Route(h.CategoryCreate))))
	mux.Handle("POST /admin/categories/update/{id}", m.Auth("admin", m.Panic(m.Route(h.CategoryUpdate))))
	mux.Handle("POST /admin/categories/delete/{id}", m.Auth("admin", m.Panic(m.Route(h.CategoryDelete))))

	srv := &http.Server{Addr: ":8080", Handler: mux}
	log.Println("Сайт запущен: http://localhost:8080")
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
