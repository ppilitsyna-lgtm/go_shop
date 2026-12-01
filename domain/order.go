package domain

import "time"

type OrderItem struct {
	ProductId int
	Name      string
	Price     int
	Quantity  int
	Image     string
	Sum       int
}

type Order struct {
	Id        int
	UserId    int
	Login     string
	Status    string
	CreatedAt time.Time
	Total     int
	Items     []OrderItem
}
